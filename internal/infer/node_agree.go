// ABOUTME: What AnalyzeNode does where several readings of a node are left: whether they agree, the warning where they
// ABOUTME: do not (G8), the bound on nested readings, and the CST built from the readings the walk settles on.

package infer

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// CodeAmbiguous is the note at a node whose readings left disagree, or that lies past maxCombinations: G8.
const CodeAmbiguous = "ambiguous"

// maxCombinations is how many combinations of readings a node is walked in at most, over the nodes of several readings
// around it and itself. The most met in chalk's 1,217 files (b425f556) is 2, and in T1's 1,527 and the 764 modules of
// perl 5.42.0's library 8, so nothing is cut in them.
const maxCombinations = 64

// unsettled stands in nodeFacts.settled for a node settled on no reading.
const unsettled = -1

// walkState is what a walk changes that is neither in the symbol table nor found of a node. Two readings are compared on
// all of it.
type walkState struct {
	// pkg is the package in force where the walk is.
	pkg string
	// strict is the strict pragma in force where the walk is.
	strict strictness
	// warningsOff is the warning categories a `no warnings` has turned off where the walk is.
	warningsOff warningsOff
	// bitwise is whether the bitwise feature is on where the walk is.
	bitwise featureState
	// elems is what a condition proves here of an element of a named array read by a literal index, `$a[0]`, by that name
	// in the scope that holds the array. It is replaced, never written in.
	elems map[scopedName]types.Type
	// subs is each declaration of a package sub this file makes, with a body or without, by its qualified name.
	subs map[string][]declared
	// useVars is the variables `use vars` declares, `$main::x`. Only checkGlobal and namesPackage read them: they are no
	// lexicals, so the symbol table does not hold them.
	useVars map[string]bool
	// match is the pattern whose groups `$1` and on are, "" where it is not known. Readings that leave two agree: it is
	// not known after them.
	match string
}

// add adds d to the declarations of its sub.
func (s *walkState) add(d declared) {
	s.subs[d.name] = append(slices.Clip(s.subs[d.name]), d)
}

// declareSub declares d. Inside a reading the maps of the state are those the other readings start from, so a new one is
// made to write in; sameMap then tells at no cost that a reading wrote in none.
func (w *nodeWalk[N]) declareSub(d declared) {
	if len(w.weighing) > 0 {
		w.subs = maps.Clone(w.subs)
	}
	w.add(d)
}

// declareVar declares v, `$main::x`, as `use vars` does.
func (w *nodeWalk[N]) declareVar(v string) {
	if len(w.weighing) > 0 {
		w.useVars = maps.Clone(w.useVars)
	}
	w.useVars[v] = true
}

// sameMap is whether a and b are one map.
func sameMap[K comparable, V any](a, b map[K]V) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

// sameSubs is whether two lists of a sub's declarations say the same, wherever they are written.
func sameSubs(a, b []declared) bool {
	return slices.EqualFunc(a, b, func(x, y declared) bool {
		x.pos, y.pos = 0, 0
		return x == y
	})
}

// same is whether two states say the same, wherever their subs are declared.
func (s walkState) same(t walkState) bool {
	subs := sameMap(s.subs, t.subs) || maps.EqualFunc(s.subs, t.subs, sameSubs)
	s.subs, t.subs = nil, nil
	s.match, t.match = "", ""
	return subs && reflect.DeepEqual(s, t)
}

// joinStates is the state after a node that ends at byte end, whose readings kept leave states: the first's, with what
// any declares. A sub two leave differently is one perl may have or not from there.
func joinStates(states []walkState, end int) walkState {
	out := states[0]
	for _, s := range states[1:] {
		if s.match != out.match {
			out.match = ""
		}
		out.elems = factsInBoth(out.elems, s.elems)
		if !sameMap(out.useVars, s.useVars) {
			out.useVars = maps.Clone(out.useVars)
			maps.Copy(out.useVars, s.useVars)
		}
		if sameMap(out.subs, s.subs) {
			continue
		}
		names := maps.Clone(out.subs)
		maps.Copy(names, s.subs)
		out.subs = maps.Clone(out.subs)
		for q := range names {
			if !sameSubs(out.subs[q], s.subs[q]) {
				out.add(declared{name: q, pos: end, body: true, maybe: true})
			}
		}
	}
	return out
}

// joinRest is a where another reading kept leaves the same name b: what the two may have otherwise, but for the types arms
// joins, is not known of it, since perl has one of the two.
func joinRest(a, b Symbol) Symbol {
	c := &comparison{full: true}
	c.symbols(scopedName{}, entry{a, true}, entry{b, true})
	if c.full {
		return a
	}
	return Symbol{Name: a.Name, Type: a.Type, ElemType: a.ElemType, Kind: a.Kind, StartByte: a.StartByte,
		EndByte: a.EndByte, decl: a.decl, body: a.body, our: a.our, written: a.written, was: a.was, PossibleUndef: a.PossibleUndef, undefAt: a.undefAt,
		earlierTurn: a.earlierTurn, carried: a.carried, opened: a.opened}
}

// walkedReading is one reading as it was walked: its type, its frame, what it found of the nodes under it, what it left
// the returns of the sub around it, and the state it left.
type walkedReading struct {
	t       types.Type
	frame   *readingFrame
	facts   nodeFacts
	returns subReturns
	state   walkState
}

// agreement is how the readings kept of a node compare: full where they agree in all the walk finds, and what they
// differ in, as a warning says it. Neither is where they differ only in what one of them does not know.
type agreement struct {
	full   bool
	differ []string
}

// comparison is what two readings of a node have been found to differ in.
type comparison struct {
	full                              bool
	typ, errs, vars, returns, declare bool
}

// same compares a known thing of two readings, whose zero value is that it is not known: that differs from nothing, but
// does not agree fully with what is known either.
func same[T comparable](c *comparison, differ *bool, a, b T) {
	var unknown T
	if a != b {
		c.full = false
		*differ = *differ || a != unknown && b != unknown
	}
}

// sameList is same for two lists, of which an empty one says nothing.
func sameList(c *comparison, differ *bool, a, b listReturn) {
	if !slices.Equal(a, b) {
		c.full = false
		*differ = *differ || len(a) > 0 && len(b) > 0
	}
}

// symbols compares what two readings leave a name. What the comparison takes as unknown, and what is no part of what a
// name is, is evened out first, and then the two are compared whole, so a field Symbol gains is compared too.
func (c *comparison) symbols(v scopedName, a, b entry) {
	if a.held != b.held {
		c.full, c.declare = false, true
		return
	}
	same(c, &c.vars, knownOf(v, a.Type), knownOf(v, b.Type))
	same(c, &c.vars, a.ElemType, b.ElemType)
	same(c, &c.declare, a.ReturnType, b.ReturnType)
	sameList(c, &c.declare, a.list, b.list)
	same(c, &c.vars, a.ClassType, b.ClassType)
	for k := range a.KeyTypes {
		same(c, &c.vars, a.KeyTypes[k], b.KeyTypes[k])
	}
	for k := range b.KeyTypes {
		same(c, &c.vars, a.KeyTypes[k], b.KeyTypes[k])
	}
	b.Type, b.ElemType, b.ReturnType, b.list, b.ClassType, b.KeyTypes = a.Type, a.ElemType, a.ReturnType, a.list, a.ClassType, a.KeyTypes
	// Where it is declared and as what, what a `my sub` of its name was before, and the marks that only a warning reads.
	b.StartByte, b.EndByte, b.decl, b.written, b.was = a.StartByte, a.EndByte, a.decl, a.written, a.was
	b.PossibleUndef, b.undefAt, b.earlierTurn, b.carried, b.opened, b.number = a.PossibleUndef, a.undefAt, a.earlierTurn, a.carried, a.opened, a.number
	if !reflect.DeepEqual(a.Symbol, b.Symbol) {
		c.full, c.declare = false, true
	}
}

// agree compares the readings kept, by index in walked, whose ends are what each left the names it wrote. An unknown type
// differs from none, but does not agree fully with a known one either. One unknown of a node under them counts at that
// node, not here. Strict errors and warnings are left out: the first are held, and an option turns the second on.
func agree(kept []int, walked []walkedReading, ends armEnds) agreement {
	c := &comparison{full: true}
	for i, r := range kept {
		for _, s := range kept[:i] {
			a, b := walked[s], walked[r]
			same(c, &c.typ, a.t, b.t)
			for id, t := range a.facts.types {
				if u := b.facts.types[id]; t != types.Unknown && u != types.Unknown {
					same(c, &c.typ, t, u)
				}
			}
			c.errs = c.errs || !sameErrors(a.frame, b.frame)
			for v, x := range ends[s] {
				c.symbols(v, x, ends[r][v])
			}
			c.declare = c.declare || !a.state.same(b.state)
			if a.returns.known && b.returns.known {
				same(c, &c.returns, a.returns.t, b.returns.t)
				sameList(c, &c.returns, a.returns.list, b.returns.list)
			} else if !reflect.DeepEqual(a.returns, b.returns) {
				c.full = false
			}
		}
	}
	var differ []string
	for _, d := range []struct {
		in   bool
		what string
	}{{c.typ, "type"}, {c.errs, "their errors"}, {c.vars, "what they leave a variable"},
		{c.returns, "what the sub returns"}, {c.declare, "what they declare"}} {
		if d.in {
			differ = append(differ, d.what)
		}
	}
	return agreement{full: c.full && len(differ) == 0, differ: differ}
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
// with the warning. What it may change is not known after it: each variable it names, assigned, passed to a call or
// declared, may hold anything of its sigil, a sub it returns from gives what is not known, and each sub declared in it is declared, of no known type.
func (w *nodeWalk[N]) cut(n N, k int) types.Type {
	id := n.ID()
	w.readingTypes[id], w.kept[id], w.settled[id] = make([]types.Type, k), allReadings(k), unsettled
	w.each(n, func(c N) {
		sigil, name, ok := w.variable(c)
		if !ok {
			return
		}
		if agg, ok := w.aggregate[c.ID()]; ok {
			sigil = agg
		}
		typ := sigilTypes[sigil]
		if !w.st.update(sigil+name, func(s *Symbol) { s.Type, s.ElemType, s.KeyTypes, s.ClassType = typ, types.Unknown, nil, "" }) &&
			strings.HasPrefix(c.Symbol(), "my") {
			w.st.Define(Symbol{Name: sigil + name, Type: typ, Kind: SymVariable})
		}
	})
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
	items := w.items(list)
	if w.text(n.Child(r, 2)) == "if" { // its condition brings nothing
		items = items[min(1, len(items)):]
	}
	w.noteImports(n.Span().End, items)
	for _, item := range w.items(list) {
		if _, rule := w.unwrap(item); rule != "term ::= QWLIST" && rule != "term ::= THING" {
			return
		}
	}
	if m := n.Child(r, 2); wordStart(w.src[m.Span().Start]) {
		w.uses[n.Span().End] = w.text(m)
	}
}

// noteImports notes in w.brings the subs the literal words of the import list items name, for the statement that ends at
// end, as Exporter reads it on perl 5.42.0: `!bar` takes bar back, and so may a negated tag or pattern. What a tag or a
// pattern brings is not known here. A list with an item that is no literal, `'b'.'ar'`, is noted in w.partly.
func (w *nodeWalk[N]) noteImports(end int, items []N) {
	var out []string
	for _, item := range items {
		words, ok := w.words(item)
		if !ok {
			w.partly[end] = true
		}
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
	w.brings[end] = append(w.brings[end], out...)
}

// noteBegin notes in w.brings what the `X->import(LIST)` and `import X LIST` calls in n, a BEGIN block, name.
func (w *nodeWalk[N]) noteBegin(n N) {
	end := n.Span().End
	w.each(n, func(c N) {
		for r := range c.Readings() {
			indirect := c.Children(r) > 0 && strings.HasPrefix(c.Child(r, 0).Symbol(), "METHCALL") && w.text(c.Child(r, 0)) == "import"
			if !indirect && (nodeRules[ruleText(c.Rule(r))] != rMethod || !w.calls(c, r, "import")) {
				continue
			}
			for i := 1; i < c.Children(r); i++ {
				if a := c.Child(r, i); strings.HasSuffix(a.Symbol(), "expr") {
					w.noteImports(end, w.items(a))
				}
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

// declareUnder declares each package sub declared under n, which is not walked, for the calls after it. What one gives is
// not known, nor is its package where a package statement is under n too: it may be in any of them.
func (w *nodeWalk[N]) declareUnder(n N) {
	pkgs := []string{w.pkg}
	var subs []declared
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rPackage:
				pkgs = append(pkgs, w.text(c.Child(r, 1)))
			case rSub:
				if h := w.subHead(c, r); h.name != "" && !h.lexical && !h.method {
					subs = append(subs, declared{proto: h.proto, name: h.name, pos: c.Span().End, body: h.hasBody, parens: h.parens})
				}
			}
		}
	})
	for _, d := range subs {
		names := map[string]bool{}
		for _, p := range pkgs {
			names[qualify(d.name, p)] = true
		}
		written := d.name
		w.st.update("&"+d.name, func(s *Symbol) { s.ReturnType, s.proto = types.Unknown, "" }) // a `my sub` it completes
		for q := range names {
			d.name, d.maybe = q, len(names) > 1
			w.declareSub(d)
			w.st.put(scopedName{w.st.root, q}, Symbol{Name: subSymbol(q), Type: types.Code, Kind: SymSubroutine, StartByte: uint32(d.pos), EndByte: uint32(d.pos), written: written})
		}
	}
}

// ambiguous reports msg at n as G8, once for each stretch of source, however many nodes span it and readings reach it.
func (w *nodeWalk[N]) ambiguous(n N, msg string) {
	sp := n.Span()
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Info, Code: CodeAmbiguous,
		Message: msg, Suggestion: w.deciding(n),
	})
}

// ambiguousAt is whether the stretch of source d is about has a G8 reported already.
func (w *nodeWalk[N]) ambiguousAt(d Diagnostic) bool {
	for s := range w.said {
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
