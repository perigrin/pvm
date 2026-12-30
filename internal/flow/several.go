// ABOUTME: Where several readings of a node are left: whether they say the same, and the note where they do not.
// ABOUTME: Also the parse as one tree, with the reading of each node that this settles on.

package flow

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/source"
)

// weighed is what the walk of the names finds of the readings that are left of a node.
type weighed struct {
	differ []string // what they differ in, as the note says it
	either bool     // nothing says which of them perl takes
	pick   int      // of those that say the same, the one to take, by its place among them
	bare   bool     // nothing in the file brings a package
	alone  bool     // take it though they differ: only a package that nothing shows would make it another
}

// weigh compares the readings kept of live, those of n that no declaration rules out, which leave left on top of before.
func weigh(n node, live, kept []int, frames []*frame, left []compiling, before compiling) weighed {
	w := weighed{pick: max(0, slices.IndexFunc(kept, func(r int) bool { return !frames[r].unlikely }))}
	// shortcut: the errors of the names alone, as no type is an error yet; add those when operands are checked
	errors := func(f *frame) []string {
		var out []string
		for _, d := range f.diags {
			if d.Severity == source.Error && !strictError(d) {
				out = append(out, fmt.Sprint(d.StartByte, d.EndByte, d.Code, d.Message))
			}
		}
		slices.Sort(out)
		return out
	}
	declares := func(x, end *lexical) []string {
		var out []string
		for _, l := range since(x, end) {
			out = append(out, l.name)
		}
		return out
	}
	same := func(a, b declaration) bool { a.pos, b.pos = 0, 0; return a == b }
	makesSub := func(r int) bool {
		return slices.ContainsFunc(kids(n, live[r]), func(k node) bool { return k.Symbol() == "startanonsub" })
	}
	typ, errs, decls := false, false, false
	for i, r := range kept {
		f, x, y := frames[r], left[i], left[0]
		w.either = w.either || f.either
		w.alone, w.bare = w.alone || f.alone, w.bare || f.bare
		typ = typ || makesSub(r) != makesSub(kept[0]) // a block is one's sub, and another runs it
		errs = errs || !slices.Equal(errors(f), errors(frames[kept[0]]))
		decls = decls || x.pkg != y.pkg || x.strict != y.strict || x.quiet != y.quiet ||
			!slices.Equal(declares(x.scope, before.scope), declares(y.scope, before.scope)) ||
			!slices.Equal(declares(x.pending, before.pending), declares(y.pending, before.pending)) ||
			!maps.EqualFunc(x.subs, y.subs, func(a, b []declaration) bool { return slices.EqualFunc(a, b, same) })
	}
	if typ {
		w.differ = append(w.differ, "type")
	}
	if errs {
		w.differ = append(w.differ, "their errors")
	}
	if decls {
		w.differ = append(w.differ, "what they declare")
	}
	return w
}

// settle finds the reading of each node of several that perl takes or that says the same as it, and notes each stretch
// of the source where the readings that are left differ.
func (a *Analysis) settle() {
	a.settled = map[node]int{}
	var forks []int // where the nodes with several readings start: what has none in it has nothing to settle
	for n := range a.names.kept {
		forks = append(forks, n.Span().Start)
	}
	slices.Sort(forks)
	noted, seen := map[cst.Span]bool{}, map[node]bool{}
	var visit func(n node)
	visit = func(n node) {
		if at, _ := slices.BinarySearch(forks, n.Span().Start); at == len(forks) || forks[at] > n.Span().End || seen[n] {
			return
		}
		seen[n] = true
		left := a.names.left(n)
		if n.Readings() > 1 {
			switch pick, ok, differ := a.agree(n, left); {
			case ok:
				a.settled[n] = left[pick]
				left = left[pick : pick+1]
			case len(differ) > 0 && !noted[n.Span()]:
				noted[n.Span()] = true
				a.ambiguous(n, fmt.Sprintf("this has %d readings left, and they differ in %s", len(left), strings.Join(differ, " and ")))
			case a.names.passed[n] && !noted[n.Span()]:
				noted[n.Span()] = true
				a.ambiguous(n, fmt.Sprintf("this is nested in more than %d combinations of readings, so its %d readings are not told apart", maxCombinations, len(left)))
				return
			}
		}
		for _, r := range left {
			for _, k := range kids(n, r) {
				visit(k)
			}
		}
	}
	visit(a.SPPF.Root())
}

func (a *Analysis) ambiguous(n node, message string) {
	a.Diagnostics = append(a.Diagnostics, source.Diagnostic{StartByte: uint32(n.Span().Start), EndByte: uint32(n.Span().End),
		Severity: source.Info, Code: source.CodeAmbiguous, Message: message})
}

// agree is which of the readings left of n to take, by its place among them, or what they differ in. Neither is where they
// differ only in what is not known of one.
func (a *Analysis) agree(n node, left []int) (pick int, ok bool, differ []string) {
	if len(left) == 1 {
		return 0, true, nil
	}
	w, met := a.names.forked[n]
	switch {
	case !met:
		return 0, false, nil
	case n.Symbol() == "indirob", n.Symbol() == "subname": // the same name, whichever token it is
		return 0, true, nil
	case len(w.differ) == 0 && n.Symbol() == "fullstmt": // what it gives is said of what is in it
		return w.pick, !w.either, nil
	}
	known, typ := false, w.alone && (w.bare ||
		slices.ContainsFunc(left, func(r int) bool { return rule(n, r) == "term ::= termbinop" })) // `ok f(1) eq 2`
	if arms := a.run.forks[n]; !a.GaveUp() && len(arms) == len(left) {
		same, other := a.sameTypes(arms)
		known, typ = same, typ || other
		known = known || !typ && n.Symbol() == "listop" && !slices.ContainsFunc(left, func(r int) bool {
			op, _, _, ok := a.names.slot(n, r)
			return !ok || a.names.text(op) != "new" // it gives an object
		})
	}
	differ = w.differ
	if typ && !slices.Contains(differ, "type") {
		differ = append([]string{"type"}, differ...)
	}
	if len(differ) > 0 {
		return w.pick, w.alone, differ
	}
	return w.pick, known && !w.either, nil
}

// sameTypes is whether what arms give is known and the same, and whether two of them surely give two types.
func (a *Analysis) sameTypes(arms []Operand) (same, differ bool) {
	var types []string
	same = true
	for _, x := range arms {
		t := a.run.result(x.op)
		same = same && t.list == nil // of a list, how the words are grouped may be another thing
		if t = only(t); t.list != nil || t.none() || t.Members&Scalar == Scalar {
			same = false
			continue
		}
		types = append(types, t.String())
	}
	differ = slices.ContainsFunc(types, func(t string) bool { return t != types[0] })
	return same && !differ, differ
}

// CST is the parse as one tree: of a node of several readings it has the one that is settled on, or a mark that none is.
func (a *Analysis) CST() (*cst.CST, error) {
	kept, seen := map[cst.SPPFNode][]int{}, map[node]bool{}
	var visit func(n node)
	visit = func(n node) {
		if seen[n] {
			return
		}
		seen[n] = true
		if n.Readings() > 1 {
			kept[n] = nil
			if r, ok := a.settled[n]; ok {
				kept[n] = []int{r}
			}
		}
		for r := range n.Readings() {
			for _, k := range kids(n, r) {
				visit(k)
			}
		}
	}
	visit(a.SPPF.Root())
	return cst.NewCST(a.SPPF, kept)
}
