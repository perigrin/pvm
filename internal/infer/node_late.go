// ABOUTME: A `my` in the rest of its own statement, where perl still reads the variable of that name declared before it.
// ABOUTME: While the statement is walked such a variable is held by a name of its own, and by its real one after it.

package infer

import (
	"cmp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
)

// pendingMark ends the name a variable is held by until the statement declaring it ends. No perl name has it.
const pendingMark = "\x00"

// lateName is a variable a statement declares: where its name starts, the name, and whether by `our`.
type lateName struct {
	at   int
	name string
	our  bool
}

// spanned is a node and its span.
type spanned struct {
	id cst.ID
	cst.Span
}

// usedVar is a variable node, by the sigil and name it writes.
type usedVar struct {
	spanned
	sigil, name string
}

// lateDecls is what wordPlaces finds of a file's declarations: the nodes only after which a name they declare is in
// force, every variable written, and each declared.
type lateDecls struct {
	around []spanned
	vars   []usedVar
	names  []lateName
}

// late is, by the innermost node of around it is in, each declaration whose name that node writes elsewhere too. Any
// other needs no care.
func (d *lateDecls) late(aggregate map[cst.ID]string) map[cst.ID][]lateName {
	uses := map[string][]int{}
	for _, v := range d.vars {
		name := cmp.Or(aggregate[v.id], v.sigil) + v.name
		uses[name] = append(uses[name], v.Start)
	}
	slices.SortFunc(d.around, func(a, b spanned) int { return cmp.Or(a.Start-b.Start, b.End-a.End) })
	out := map[cst.ID][]lateName{}
	for _, n := range d.names {
		if len(uses[n.name]) < 2 {
			continue
		}
		after, _ := slices.BinarySearchFunc(d.around, n.at+1, func(a spanned, at int) int { return a.Start - at })
		for _, a := range slices.Backward(d.around[:after]) {
			if n.at >= a.End {
				continue
			}
			if !slices.Contains(out[a.id], n) && slices.ContainsFunc(uses[n.name], func(at int) bool {
				return at != n.at && a.Start <= at && at < a.End
			}) {
				out[a.id] = append(out[a.id], n)
			}
			break
		}
	}
	return out
}

// declareLate has the walk hold the variables names declares by their pending names, until the func it returns puts
// them in force. An `our` is in force at once where nothing else has the name, as in `our $x = 1 unless defined $x`.
func (w *nodeWalk[N]) declareLate(names []lateName) func() {
	var held []lateName
	for _, n := range names {
		if _, ok := w.st.Lookup(n.name); ok || !n.our {
			w.pending[n.at] = true
			held = append(held, n)
		}
	}
	return func() {
		for _, n := range held {
			delete(w.pending, n.at)
			w.st.inForce(n.name)
		}
	}
}

// inForce gives the variable held by name's pending name its own, in the scope that declares it, in place of what the
// scope has by that name.
func (st *SymbolTable) inForce(name string) {
	late := name + pendingMark
	s := st.scopeOf(late)
	if s == nil {
		return
	}
	sym := s.symbols[late]
	sym.Name = name
	st.drop(scopedName{s, late})
	st.put(scopedName{s, name}, sym)
	// Nothing is undone or put back under the pending name once it is gone.
	for _, f := range st.frames {
		delete(f.vars, scopedName{s, late})
	}
	for _, l := range st.logs {
		delete(l, scopedName{s, late})
	}
	for key := range s.symbols { // what a guard of the statement found of its elements
		if strings.Contains(key, pendingMark) {
			st.drop(scopedName{s, key})
		}
	}
}
