// ABOUTME: What AnalyzeNode does where several readings of a node are left: whether they agree, the warning where they
// ABOUTME: do not (G8), the bound on nested readings, and the CST built from the readings the walk settles on.

package infer

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// CodeAmbiguous is the warning at a node whose readings left disagree, or that lies past maxCombinations: G8.
const CodeAmbiguous = "ambiguous"

// maxCombinations is how many combinations of readings a node is walked in at most, over the nodes of several readings
// around it and itself.
const maxCombinations = 64

// unsettled stands in nodeFacts.settled for a node settled on no reading.
const unsettled = -1

// walkedReading is one reading as it was walked: its type, its frame, what it found of the nodes under it, and what it
// left the returns of the sub around it.
type walkedReading struct {
	t       types.Type
	frame   *readingFrame
	facts   nodeFacts
	returns subReturns
}

// agreement is how the readings kept of a node compare: full where they agree in all the walk finds, and what they
// differ in, as a warning says it. Neither is where they differ only in a type one of them does not know.
type agreement struct {
	full   bool
	differ []string
}

// agree compares the readings kept, by index in walked, whose ends are what each left the variables. An unknown type
// differs from none, but does not agree fully with a known one either. One unknown of a node under them counts at that
// node, not here. Strict errors and warnings are left out: the first are held, and an option turns the second on.
func agree(kept []int, walked []walkedReading, ends armEnds) agreement {
	full := true
	var typ, errs, vars, returns bool // what two of them differ in
	same := func(differ *bool, a, b types.Type) {
		if a != b {
			full = false
			*differ = *differ || a != types.Unknown && b != types.Unknown
		}
	}
	for i, r := range kept {
		for _, s := range kept[:i] {
			a, b := walked[s], walked[r]
			same(&typ, a.t, b.t)
			for id, t := range a.facts.types {
				if u := b.facts.types[id]; t != types.Unknown && u != types.Unknown {
					same(&typ, t, u)
				}
			}
			errs = errs || !sameErrors(a.frame, b.frame)
			for v, x := range ends[s] {
				if y := ends[r][v]; v.scope.open {
					same(&vars, knownOf(v, x.Type), knownOf(v, y.Type))
					same(&vars, x.ElemType, y.ElemType)
					same(&vars, x.ReturnType, y.ReturnType)
					if x.ClassType != y.ClassType {
						full = false
						vars = vars || x.ClassType != "" && y.ClassType != ""
					}
				}
			}
			if a.returns.known && b.returns.known {
				same(&returns, a.returns.t, b.returns.t)
			} else if a.returns != b.returns {
				full = false
			}
		}
	}
	var differ []string
	for _, d := range []struct {
		in   bool
		what string
	}{{typ, "type"}, {errs, "their errors"}, {vars, "what they leave a variable"}, {returns, "what the sub returns"}} {
		if d.in {
			differ = append(differ, d.what)
		}
	}
	return agreement{full: full && len(differ) == 0, differ: differ}
}

// knownOf is t, the type of variable v, or Unknown where it is the sigil's: an assignment of what is not known leaves it so.
func knownOf(v scopedName, t types.Type) types.Type {
	if v.name != "" && sigilTypes[v.name[:1]] == t {
		return types.Unknown
	}
	return t
}

// sameErrors is whether two readings have the same errors, strict ones aside.
func sameErrors(a, b *readingFrame) bool {
	errs := func(f *readingFrame) map[Diagnostic]bool {
		out := map[Diagnostic]bool{}
		for d := range f.seen {
			if d.Severity == Error && !strictError(d) {
				out[d] = true
			}
		}
		return out
	}
	return maps.Equal(errs(a), errs(b))
}

// cut records n, of k readings, past maxCombinations: it is not walked. It is typed Any and settled on no reading,
// with the warning; each variable assigned in it may hold anything of its sigil after it, a sub it returns from gives
// what is not known, and each sub declared in it is declared after it.
func (w *nodeWalk[N]) cut(n N, k int) types.Type {
	id := n.ID()
	w.readingTypes[id], w.kept[id], w.settled[id] = make([]types.Type, k), allReadings(k), unsettled
	for name := range w.assignedNames(n) {
		w.st.UpdateType(name, sigilTypes[name[:1]])
		w.st.update(name, func(s *Symbol) { s.ElemType, s.KeyTypes, s.ClassType = types.Unknown, nil, "" })
	}
	if w.returns != nil {
		w.returns.known = false
	}
	w.declareUnder(n)
	w.ambiguous(n, "this is nested in more than "+strconv.Itoa(maxCombinations)+" combinations of readings, so its "+
		strconv.Itoa(k)+" readings are not told apart")
	return types.Any
}

// deciding is a hint for the warning at n: where one module's import is all that is unread of the word a reading of n
// turns on, and it has no .tpm, that a .tpm of it would decide the word. It is "" elsewhere.
func (w *nodeWalk[N]) deciding(n N) string {
	for r := range n.Readings() {
		op, word, next, ok := w.slot(n, r)
		if !ok {
			continue
		}
		name := w.text(word)
		if w.opts.Loaded == nil || strings.Contains(name, "::") || w.slotReads(op, word, next, false) != slotUnknown {
			return ""
		}
		module := ""
		for _, u := range w.unread(name, -1, word.Span().Start) {
			f, _, ok := load.ModuleFacts(u.Module, load.INC{}) // of an empty @INC, so its .tpm or nothing
			if w.uses[u.Pos] != u.Module || u.Package != w.pkg || ok && f.Declared || module != "" && u.Module != module {
				return "" // no import into this package, one its .tpm does not decide, or a second module's
			}
			module = u.Module
		}
		if module == "" {
			return ""
		}
		return "declare in " + module + ".tpm what its import brings in, so that \"" + name + "\" is known to be a sub or not"
	}
	return ""
}

// noteUse notes in w.uses the use n, reading r, where its list is literal, so that a .tpm would say what it brings.
func (w *nodeWalk[N]) noteUse(n N, r int) {
	if w.text(n.Child(r, 0)) != "use" {
		return
	}
	list := n.Child(r, n.Children(r)-2)
	w.brings[n.Span().End] = append(w.brings[n.Span().End], w.importNames(list)...)
	for _, item := range w.items(list) {
		if _, rule := w.unwrap(item); rule != "term ::= QWLIST" && rule != "term ::= THING" {
			return
		}
	}
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Symbol() == "BAREWORD" && wordStart(w.src[c.Span().Start]) {
			w.uses[n.Span().End] = w.text(c)
		}
	}
}

// importNames is the subs the literal words of the import list n name, as Exporter reads it on perl 5.42.0: `!bar` takes
// bar back, and so may a negated tag or pattern. What a tag or a pattern brings is not known here.
func (w *nodeWalk[N]) importNames(n N) []string {
	var out []string
	for _, item := range w.items(n) {
		words, _ := w.words(item)
		for _, word := range words {
			not, negated := strings.CutPrefix(word, "!")
			switch name := strings.TrimPrefix(word, "&"); {
			case negated && not != "" && wordStart(not[0]):
				out = slices.DeleteFunc(out, func(s string) bool { return s == not })
			case negated:
				out = nil
			case name != "" && wordStart(name[0]):
				out = append(out, name)
			}
		}
	}
	return out
}

// noteBegin notes in w.brings what the `X->import(LIST)` calls in n, a BEGIN block, name.
func (w *nodeWalk[N]) noteBegin(n N) {
	end := n.Span().End
	w.each(n, func(c N) {
		for r := range c.Readings() {
			if nodeRules[ruleText(c.Rule(r))] != rMethod || !w.calls(c, r, "import") {
				continue
			}
			for i := 1; i < c.Children(r); i++ {
				w.brings[end] = append(w.brings[end], w.importNames(c.Child(r, i))...)
			}
		}
	})
}

// calls is whether reading r of n, a method call, names the method name.
func (w *nodeWalk[N]) calls(n N, r int, name string) bool {
	for i := 1; i < n.Children(r); i++ {
		if w.text(n.Child(r, i)) == name {
			return true
		}
	}
	return false
}

// declareUnder declares each package sub declared under n, which is not walked, for the calls after it. Under a
// package statement a sub's package is not known here, so none is declared.
func (w *nodeWalk[N]) declareUnder(n N) {
	var subs []declared
	packages := false
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rPackage:
				packages = true
			case rSub:
				if h := w.subHead(c, r); h.name != "" && !h.lexical && !h.method {
					subs = append(subs, declared{proto: h.proto, name: qualify(h.name, w.pkg), pos: c.Span().End, body: h.hasBody})
				}
			}
		}
	})
	if !packages {
		for _, d := range subs {
			w.subs[d.name] = append(w.subs[d.name], d)
		}
	}
}

// ambiguous reports msg at n as G8, once for each stretch of source, however many nodes span it and readings reach it.
func (w *nodeWalk[N]) ambiguous(n N, msg string) {
	sp := n.Span()
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Warning, Code: CodeAmbiguous,
		Message: msg, Suggestion: w.deciding(n),
	})
}

// ambiguousAt is whether the stretch of source d is about has a G8 already, where d would be reported.
func (w *nodeWalk[N]) ambiguousAt(d Diagnostic) bool {
	seen := w.said
	if k := len(w.weighing); k > 0 {
		seen = w.weighing[k-1].seen
	}
	for s := range seen {
		if s.Code == CodeAmbiguous && s.StartByte == d.StartByte && s.EndByte == d.EndByte {
			return true
		}
	}
	return false
}

// CST is the parse s with the reading the analysis settled on at each node of several, and an unsettled node, which has
// none, where it settled on none. s is the parse the analysis read.
func (a *NodeAnalysis) CST(s *cst.SPPF) (*cst.CST, error) {
	kept := map[cst.SPPFNode][]int{}
	seen := map[cst.SPPFNode]bool{}
	var visit func(n cst.SPPFNode)
	visit = func(n cst.SPPFNode) {
		if seen[n] {
			return
		}
		seen[n] = true
		if n.Readings() > 1 {
			kept[n] = nil
			if r, ok := a.Settled[n.ID()]; ok {
				kept[n] = []int{r}
			}
		}
		for r := range n.Readings() {
			for i := range n.Children(r) {
				visit(n.Child(r, i))
			}
		}
	}
	visit(s.Root())
	return cst.NewCST(s, kept)
}
