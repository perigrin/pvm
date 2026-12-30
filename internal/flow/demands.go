// ABOUTME: What a sub of the file asks of its parameters: what its text reads them as, for a report at the call.
// ABOUTME: A parameter that is only handed on to another sub is asked what that one asks.

package flow

import (
	"bytes"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// demand is a want of a parameter, by the operation that reads it.
type demand struct {
	want
	param
	line int     // where it is read
	how  string  // and with what
	sees Members // what the parameter may be there: a test may have ruled the rest out
	sure bool    // each call of the sub comes there
}

// param is the parameter of a sub that has the argument at a position.
type param struct {
	body bodyID
	at   int
}

// findDemands goes through all that reads a parameter as it was given. A call that hands one on asks what the sub it
// calls asks, so it goes on until nothing is added. It gives what each of the operations wants.
func (a *Analysis) findDemands() [][]want {
	r := a.run
	a.demands, a.methods = map[bodyID][]demand{}, map[bodyID]bool{}
	type key struct {
		param
		at   OpID
		says wording
	}
	seen := map[key]bool{}
	type place struct { // what a sub ends with is lowered for each context that a caller may want
		body       bodyID
		start, end int
		kind       Kind
		name       string
	}
	placeOf := func(id OpID) place {
		x := &r.ops[id]
		return place{r.blocks[x.block].body, x.Start, x.End, x.Kind, x.Name}
	}
	last, was := map[int]OpID{}, make([]OpID, len(r.ops)) // the operations that start where one does, each after the one before it
	for i := range r.ops {
		at := r.ops[i].Start
		was[i], last[at] = last[at]-1, OpID(i)+1
	}
	copies := func(id OpID) (out []OpID) {
		p := placeOf(id)
		for x := last[p.start] - 1; x >= 0; x = was[x] {
			if placeOf(x) == p {
				out = append(out, x)
			}
		}
		return out
	}
	add := func(id OpID, d demand) bool {
		r.walk()
		w := d.want
		p, from, ok := r.param(w.Operand, id)
		if !ok || seen[key{p, id, w.says}] {
			return false
		}
		seen[key{p, id, w.says}] = true
		t := r.typeOf(w.Operand, from)
		if t.list != nil {
			return false
		}
		if r.vars[w.v].reads == 0 { // else its type is what it is read as, and nothing tests it
			d.sees &= t.Members
		}
		d.param, d.sure = p, d.sure && !w.open && r.always(copies(id))
		a.demands[p.body] = append(a.demands[p.body], d)
		return true
	}
	wants := make([][]want, len(a.operations()))
	for i, id := range a.operations() {
		op := &r.ops[id]
		wants[i] = a.wants(id, op)
		for _, w := range wants[i] {
			if _, _, ok := r.param(w.Operand, id); !ok {
				continue
			}
			if off := a.names.quietAt(w.start); !w.says.dies { // what perl does not say there is no matter at a call
				if off.uninitialized {
					w.fits |= Undef
				}
				if off.numeric && w.of&types.Num != 0 {
					w.fits |= Str | Glob
				}
				w.may &^= w.fits
			}
			add(id, demand{want: w, line: a.lineOf(op.Start), how: readText(w.says, a.around(op, w)), sees: everything, sure: true})
		}
	}
	type call struct {
		id   OpID
		b    bodyID
		args []Operand
		told int // how many of the demands of b it has handed on
	}
	var calls []call
	for _, id := range a.operations() {
		op := &r.ops[id]
		if b, args := r.ownSub(id, op); b != none {
			calls = append(calls, call{id, b, args, 0})
			a.methods[b] = a.methods[b] || op.method && !r.bodies[b].ofClass
		}
	}
	for more := true; more; {
		more = false
		for i := range calls {
			c := &calls[i]
			id, args, asked := c.id, c.args, a.demands[c.b][c.told:]
			c.told += len(asked)
			for _, d := range asked {
				if d.at < len(args) && !slices.ContainsFunc(args[:d.at], func(o Operand) bool { return r.typeOf(o, id).list != nil }) {
					d.want.Operand = args[d.at]
					more = add(id, d) || more
				}
			}
		}
	}
	for _, all := range a.demands { // the first that is sure says the most
		slices.SortStableFunc(all, func(x, y demand) int {
			switch {
			case x.sure == y.sure:
				return 0
			case x.sure:
				return -1
			}
			return 1
		})
	}
	return wants
}

func (a *Analysis) lineOf(at int) int { return 1 + bytes.Count(a.names.src[:at], []byte("\n")) }

// around is what the source has of op around the operand of w.
func (a *Analysis) around(op *Op, w want) string {
	if name, _ := op.spelled(); op.Kind == opOperator || op.Kind == opBuiltin {
		return name
	} else if op.Kind == opCall && op.Name != "" {
		return op.Name
	}
	if w.start < op.Start || w.end > op.End {
		return perlsNames[w.says.kind]
	}
	src := a.names.src
	s := strings.TrimSpace(string(src[op.Start:w.start]) + string(src[w.end:op.End]))
	if i := strings.IndexAny(s, "[{"); i >= 0 && len(s) > 12 { // a long key says nothing here
		s = s[:i+1] + "..." + map[byte]string{'[': "]", '{': "}"}[s[i]]
	}
	return s
}

// atCalls is whether w, of operation id, is said at the calls of the sub instead: the operand is a parameter as it was
// given, and all that calls the sub is known. What a method is called on is no argument there.
func (a *Analysis) atCalls(w want, id OpID) bool {
	p, _, ok := a.run.param(w.Operand, id)
	return ok && a.run.called(p.body) && !(p.at == 0 && a.methods[p.body])
}

// ownSub is the one sub of the file that op calls, and with what, or none.
func (r *run) ownSub(id OpID, op *Op) (b bodyID, args []Operand) {
	if op.Kind != opCall || op.compares != 0 || op.code != 0 && (r.vars[op.code].unknown || r.vars[op.code].proto && !op.shaped) {
		return none, nil
	}
	all, gives, handle := r.callees(id, op)
	if len(all) != 1 || !gives.none() || handle {
		return none, nil
	}
	bodies, other := r.bodiesOf(all[0].code)
	if other || len(bodies) != 1 {
		return none, nil
	}
	args = op.Args
	if op.code == 0 && op.Index == 1 {
		args = args[1:]
	}
	if r.bodies[bodies[0]].ofClass {
		if len(args) == 0 || r.typeOf(args[0], id).list != nil {
			return none, nil
		}
		args = args[1:]
	}
	return bodies[0], args
}

// numberOf is what argument i of op, a call of b, is called: an object that a method is called on is none.
func (r *run) numberOf(b bodyID, op *Op, i int) int {
	return i + 1 - btoi(op.method && !r.bodies[b].ofClass)
}

// nameOf is what op, a call of b, calls it.
func (a *Analysis) nameOf(b bodyID, op *Op) string {
	switch {
	case op.Name != "":
		return strings.TrimPrefix(op.Name, "->")
	case op.code == 0 && op.Index == 1: // it is in a variable
		return string(a.names.src[op.Args[0].start:op.Args[0].end])
	}
	name := strings.TrimPrefix(a.run.vars[a.run.bodies[b].code].name, "&")
	return name[1+strings.LastIndex(name, ":"):]
}

// ofCall is what of the arguments of op, a call to a sub of the file, does not fit what that reads them as.
func (a *Analysis) ofCall(id OpID, op *Op) (out []finding) {
	r := a.run
	b, args := r.ownSub(id, op)
	if b == none {
		return nil
	}
	name := a.nameOf(b, op)
	for _, d := range a.demands[b] {
		if d.at == 0 && a.methods[b] {
			continue
		}
		w, at := d.want, d.at
		w.may |= (everything &^ d.sees) &^ (w.fits | w.lost)
		w.fits |= w.may &^ d.want.may
		w.lost &= d.sees
		if w.says = ownArgument(name, r.numberOf(b, op, d.at), d); w.of == types.Unknown {
			w.of = refTypes[d.says.kind]
		}
		var f finding
		found := false
		for i, o := range args {
			t := r.typeOf(o, id)
			if t.list == nil {
				if at == 0 {
					if w.Operand = args[i]; o.kind == literal {
						f, found = r.meets(w, id)
					} else {
						f, found = w.judge(r.scalar(t).Members), true
					}
					break
				}
				at--
				continue
			}
			if at < min(t.list.sure, len(t.list.at)) {
				w.Operand = args[i]
				f, found = w.judge(t.list.at[at].Members), true
				if found = f.certain; !found { // what gives one element of a list is not known
					at = -1
				}
				break
			}
			if t.list.sure != len(t.list.at) || !t.list.rest.none() {
				at = -1
				break
			}
			at -= t.list.sure
		}
		if !found && at >= 0 && len(args) <= d.at && !r.bodies[b].signed && w.fits&Undef == 0 {
			w.Operand = Operand{start: op.Start, end: op.End}
			f = w.judge(Undef)
			f.missing, found = true, true
		}
		if !found || f.got == 0 || !f.missing && a.atCalls(f.want, id) { // the caller's calls are told
			continue
		}
		f.at, f.unsure = id, !d.sure
		out = append(out, f)
	}
	return out
}

var refTypes = map[Members]types.Type{ScalarRef: types.ScalarRef, ArrayRef: types.ArrayRef, HashRef: types.HashRef, CodeRef: types.CodeRef, GlobRef: types.GlobRef}

// param is the parameter that o is, where it still has what the call gave, and from the operation that first looks into
// it: what it has after that is only what that one takes.
func (r *run) param(o Operand, at OpID) (p param, from OpID, ok bool) {
	p.body, from = none, at
	if o.kind != variable {
		return p, from, false
	}
	seen := map[blockID]bool{}
	var walk func(v varID, b blockID, at OpID) bool
	walk = func(v varID, b blockID, to OpID) bool {
		q, ok := r.origin(v, b, to)
		if !ok {
			return false
		}
		if q.about == entryFact {
			b := blockID(q.a)
			if seen[b] {
				return true
			}
			seen[b] = true
			if r.blocks[b].entry || len(r.blocks[b].preds) == 0 {
				return false
			}
			return !slices.ContainsFunc(r.blocks[b].preds, func(e edge) bool { return r.taken(e) && !walk(q.v, e.from, r.blocks[e.from].end) })
		}
		op := &r.ops[q.a]
		if q.about == afterFact && op.Kind == opMakeContainer { // it has made something of an undef, and left what is there
			if from == at && q.v == o.v {
				from = OpID(q.a)
			}
			return walk(q.v, op.block, OpID(q.a))
		}
		if q.about != afterFact || op.Kind != opWrite || op.Index == 0 || op.Index > noPosition || op.Step != 0 || op.Args[0].v != q.v {
			return false
		}
		is := param{r.blocks[op.block].body, op.Index - 1}
		if p.body != none && p != is || !r.bodies[is.body].byPlace || r.bodies[is.body].early {
			return false
		}
		p = is
		return true
	}
	ok = walk(o.v, r.ops[at].block, at) && p.body != none
	return p, from, ok
}

// lay notes the blocks of each body, in order, and where a run may go from each block.
func (r *run) lay() {
	if r.waysOn != nil {
		return
	}
	r.blocksOf, r.waysOn = make([][]blockID, len(r.bodies)), make([][]blockID, len(r.blocks))
	for i := range r.blocks {
		x := &r.blocks[i]
		r.blocksOf[x.body] = append(r.blocksOf[x.body], blockID(i))
		for _, e := range x.preds {
			if r.taken(e) {
				r.waysOn[e.from] = append(r.waysOn[e.from], blockID(i))
			}
		}
	}
}

// always is whether each run of their sub comes to one of the operations. A sub of the file that is called on the way may
// end the program or die.
func (r *run) always(at []OpID) bool {
	r.lay()
	start := r.blocksOf[r.blocks[r.ops[at[0]].block].body][0]
	_, all := r.comesTo(r.blocks[start].start, start, at, false)
	return all
}

// comesTo is whether some run that is at operation from, in block start, comes to one of the operations at of the same sub,
// and whether all do. If not asked for some, it says that only as far as it had to look. The nearest block is first: mostly
// a way out is near.
func (r *run) comesTo(from OpID, start blockID, at []OpID, forSome bool) (some, all bool) {
	r.lay()
	stops := map[blockID]OpID{}
	for _, id := range at {
		b := r.ops[id].block
		if was, ok := stops[b]; !ok || id < was {
			stops[b] = id
		}
	}
	all = true
	seen, todo := map[blockID]bool{}, []blockID{start}
	for first := from; len(todo) > 0 && (all || forSome && !some); first = none {
		x := todo[0]
		if todo = todo[1:]; seen[x] {
			continue
		}
		seen[x] = true
		if first == none {
			first = r.blocks[x].start
		}
		end, stop := stops[x]
		if stop = stop && end >= first; !stop {
			end = r.blocks[x].end
		}
		r.walk()
		for id := first; id < end && all; id++ {
			r.walk()
			all = !r.mayEnd(id)
		}
		if stop {
			some = true
			continue
		}
		all = all && len(r.waysOn[x]) > 0
		todo = append(todo, r.waysOn[x]...)
	}
	return some, all
}

// mayEnd is whether operation id calls a sub of the file that has an `exit` or a `die` or a call that never comes back, or calls
// one that has, or one in the place of these. Of code that is not read it is not asked, or nothing after a call of a module
// would be certain.
func (r *run) mayEnd(id OpID) bool {
	op := &r.ops[id]
	itself := op.mayEndIt()
	if !itself && op.Kind != opCall || !r.reached(op.block) {
		return false
	}
	if itself {
		return true
	}
	if r.ending == nil {
		r.findEnding()
	}
	return slices.ContainsFunc(r.ranBy(id, op).all(), func(c varID) bool { return r.ending[c] })
}

// mayEndIt is whether op may end the program or die by itself.
func (op *Op) mayEndIt() bool {
	switch op.Kind {
	case opBuiltin:
		if coreSubs().MayExit[op.Name] || op.loses && slices.ContainsFunc(coreSubs().Signatures[op.Name], ends) {
			return true
		}
	case opCall:
		if op.Name == "exit" || op.Name == "die" { // a sub in its place, which may do the same
			return true
		}
	}
	return op.mayExit || op.ends()
}

// findEnding notes the subs that may end the program or die, by themselves or by a sub that they call.
func (r *run) findEnding() {
	r.ending = map[varID]bool{}
	by := map[varID][]varID{} // the subs whose calls may run each
	var todo []varID
	for i := range r.ops {
		id, op := OpID(i), &r.ops[i]
		c := r.bodies[r.blocks[op.block].body].code
		if c == 0 || !r.reached(op.block) {
			continue
		}
		if op.Kind != opCall {
			if r.mayEnd(id) {
				todo = append(todo, c)
			}
			continue
		}
		if op.mayEndIt() || r.result(id).none() {
			todo = append(todo, c)
		}
		for _, to := range r.ranBy(id, op).all() {
			by[to] = append(by[to], c)
		}
	}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		if todo = todo[:len(todo)-1]; !r.ending[c] {
			r.ending[c] = true
			todo = append(todo, by[c]...)
		}
	}
}
