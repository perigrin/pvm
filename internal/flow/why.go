// ABOUTME: Why a value may have what it has: the operations that a member of its type came from, and how each made it.
// ABOUTME: No rule reads this. It is worked out for a report, by going back from an operand once the types are finished.

package flow

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"tamarou.com/pvm/internal/chart/tpm"
)

// reason is how a member came into a type.
type reason uint8

const (
	written  reason = iota // the program says it: `undef`, `my $x;`, a group that a known pattern may pass over
	input                  // a text from outside the program, or taken out of a text
	declares               // what a builtin or a module is declared to give
	computed               // what an operator or a builtin makes
	absent                 // an element that may not be there
	unseen                 // from code that is not read, or that is not followed
	ruledOut               // a test had ruled it out, and code that ran since may have brought it back
	started                // a package variable has it as the program starts, and code that reads the file may have given it another
	cut                    // of a list of more than maxPositions values, whose last ones are not told apart
)

// cause is where a member came from: the bytes of the file that made it, both 0 where no one place did, and how.
type cause struct {
	reason
	start, end int
	v          varID // that has it from the start
	empty      bool  // whether that declares the array or hash, whose element is not there yet
}

// position is one of what a fact says: the value itself, or of a list what is at that index, or at maxPositions its
// rest.
type position struct {
	fact factID
	at   int
}

// trace is a position, and the members that are looked for there.
type trace struct {
	position
	of   Members
	told bool
}

// traced is where these came from: causes, and what else is to be looked at. Many reports ask for the same.
type traced struct {
	own    []factID // those that gave the members themselves
	causes []cause
	from   []position
	given  map[bodyID]bool // see whence
}

func (t Type) members(at int) Members {
	if t.list == nil {
		return t.Members
	}
	return t.list.position(at).Members
}

// lookBack is a second answer to a question, after the loop. What it reads lacks the members of, but for what it keeps: where
// the answer has them then, they came by what was kept, or, where nothing was, the rule itself made them.
type lookBack struct {
	of    Members
	keep  position
	all   bool // keep everything
	bare  bool // an element that may not be there says nothing of that
	reads []position
	// to is the fact that is looked at where the answer is to another question and only gives to it; given is what it gave.
	to    factID
	given Type
	tells func(factID) // called with each fact that is given anything
	told  bool         // see why
}

func (b *lookBack) has(m Members) bool { return m&b.of != 0 }

// see is what a read of f, which has t, finds.
func (b *lookBack) see(f factID, t Type) Type {
	hide := func(v value, at int) value {
		if !b.has(v.Members) {
			return v
		}
		p := position{f, at}
		if !slices.Contains(b.reads, p) {
			b.reads = append(b.reads, p)
		}
		if b.all || b.keep == p {
			return v
		}
		if v.Members &^= b.of; v.Members == 0 { // there is a value, whichever
			if v.Members = Undef; b.of&Undef != 0 {
				v.Members = Int
			}
		}
		return v
	}
	if b.of == everything { // what has nothing is read too
		b.reads = append(b.reads, position{f, 0})
	}
	if t.list == nil {
		return single(hide(t.value, 0))
	}
	l := *t.list
	l.at, l.rest = slices.Clone(l.at), hide(l.rest, maxPositions)
	for i, v := range l.at {
		l.at[i] = hide(v, i)
	}
	return Type{list: &l}
}

// whole has what is read until the function it gives is called read as it is: which way a branch goes, where a
// reference leads and what code runs is no value that comes through.
func (b *lookBack) whole() func() {
	was := *b
	b.all = true
	return func() { b.all, b.reads = was.all, was.reads }
}

// asIs is what the first operand of op is, for what turns on it and is not made of it.
func (r *run) asIs(op *Op, id OpID) value {
	if r.back != nil {
		defer r.back.whole()()
	}
	return r.arg(op, id, 0)
}

// maxCauses is how many parts are looked at for one report. What is past them is not said, so a report says less.
const maxCauses = 2000

// why is where the members of that operand o has for operation at came from, in the order of the file. If told, only what
// a program that takes that path is sure to read: no element that is one of several, of which another may be read, and no
// group, whose match is mostly known to have been made by what the program did since; and nothing by a way that is there
// only because code that is not read may leave a loop or have replaced `die`.
func (r *run) why(o Operand, at OpID, of Members, told bool) []cause {
	out, _ := r.whence(o, at, of, told, false)
	return out
}

// whence is why, and, if asked who, the subs whose arguments or variables the members came through, on the way into another.
func (r *run) whence(o Operand, at OpID, of Members, told, who bool) (out []cause, given map[bodyID]bool) {
	if o.kind == literal {
		if o.fixed.members()&of == 0 {
			return nil, nil
		}
		return []cause{{reason: written, start: o.start, end: o.end}}, nil
	}
	r.typeOf(o, at) // so that what it reads is worked out
	steps := r.steps
	r.steps = 0
	b := &lookBack{of: of, to: none, told: told}
	r.back = b
	defer func() { r.back, r.now, r.steps = nil, none, steps }()
	if r.givers == nil {
		r.findGivers()
		r.traced = map[trace]traced{}
	}

	given = map[bodyID]bool{}
	read := func() Type { return single(r.scalar(r.typeOf(o, at))) }
	todo, own := r.sources(read, 0)
	if own {
		out = append(out, cause{reason: absent, start: o.start, end: o.end})
		if who {
			r.turnsOn(read, r.blocks[r.ops[at].block].body, given)
		}
	}
	in := map[position]bodyID{} // that reads it
	for _, p := range todo {
		in[p] = r.blocks[r.ops[at].block].body
	}
	seen := map[position]bool{}
	for len(todo) > 0 && len(seen) < maxCauses {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[p] {
			continue
		}
		seen[p] = true
		q := r.facts[p.fact].question
		if told && (q.about == heldFact && q.a <= int32(anyKey) || r.vars[q.v].group > 0) {
			continue
		}
		b := r.comesIn(q, in[p], given)
		x, ok := r.traced[trace{p, of, told}]
		if !ok {
			r.halt.step()
			for _, f := range append([]factID{p.fact}, r.givers[p.fact]...) {
				if c, ok := r.stops(f, p); ok {
					x.causes = append(x.causes, c)
					continue
				}
				from, own := r.sources(func() Type { return r.gives(f, p.fact) }, p.at)
				if own {
					x.causes = append(x.causes, r.made(f, p))
					x.own = append(x.own, f)
				}
				x.from = append(x.from, from...)
			}
			r.traced[trace{p, of, told}] = x
		}
		if who && x.given == nil && len(x.own) > 0 {
			x.given = map[bodyID]bool{}
			for _, f := range x.own {
				r.turnsOn(func() Type { return r.gives(f, p.fact) }, b, x.given)
			}
			r.traced[trace{p, of, told}] = x
		}
		out, todo = append(out, x.causes...), append(todo, x.from...)
		maps.Copy(given, x.given)
		for _, from := range x.from {
			if _, ok := in[from]; !ok {
				in[from] = b
			}
		}
	}
	slices.SortFunc(out, func(a, b cause) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return int(a.reason) - int(b.reason)
	})
	return slices.Compact(out), given
}

// comesIn adds to given the sub whose arguments the answer to q is of, or that has the variable of q, where in, another,
// reads it as it was when it was called. It is the body that q is asked of.
func (r *run) comesIn(q question, in bodyID, given map[bodyID]bool) bodyID {
	switch q.about {
	case argsFact, givenFact:
		given[bodyID(q.a)] = true
		return bodyID(q.a)
	case entryFact:
		in = r.blocks[q.a].body
	case othersFact:
		in = bodyID(q.a)
	case afterFact, struckFact, hitFact, resultFact:
		return r.blocks[r.ops[q.a].block].body
	}
	v := q.v
	for r.vars[v].base != 0 {
		v = r.vars[v].base
	}
	x := &r.vars[v]
	home := x.body
	if x.global {
		home = 0
	}
	if v != 0 && home != none && home != in {
		given[home] = true
	}
	return in
}

// turnsOn adds to given, as comesIn does, for all that answer, asked in a body, reads, whatever it has: that a value is
// not there is because of what is.
func (r *run) turnsOn(answer func() Type, in bodyID, given map[bodyID]bool) {
	b := r.back
	was := *b
	b.of, b.all, b.bare, b.reads = everything, true, false, nil
	defer func() { *b = was }()
	type read struct {
		fact factID
		in   bodyID
	}
	var todo []read
	seen := map[factID]bool{}
	asks := func(answer func() Type, in bodyID) {
		b.reads = nil
		answer()
		for _, p := range b.reads {
			if !seen[p.fact] {
				seen[p.fact] = true
				todo = append(todo, read{p.fact, in})
			}
		}
	}
	for asks(answer, in); len(todo) > 0 && len(seen) < maxCauses; {
		f := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		in := r.comesIn(r.facts[f.fact].question, f.in, given)
		for _, g := range append([]factID{f.fact}, r.givers[f.fact]...) {
			asks(func() Type { return r.gives(g, f.fact) }, in)
		}
	}
}

// byCall is whether o, which has the members of at each of the operations at, has them of what comes into the sub that reads
// it, as an argument by any way that it reads those or in a variable of the code around it, where not each run of what gave
// it comes to the operations: a test may keep the very run away that has them. The operations may be in another sub that
// it calls.
func (r *run) byCall(o Operand, of Members, at ...OpID) bool {
	if r.bodies[r.blocks[r.ops[at[0]].block].body].code == 0 {
		return false
	}
	_, given := r.whence(o, at[0], of, false, true)
	if len(given) == 0 {
		return false
	}
	comes := func(b bodyID) bool { // whether it came into b, or into a sub around it
		for ; b != none; b = r.bodies[b].parent {
			if given[b] {
				return true
			}
		}
		return false
	}
	type step struct {
		body bodyID
		past bool // whether a run may pass by what comes after
		out  bool // whether what is above has not come yet to the sub whose variable it is
	}
	seen := map[step]bool{}
	var climb func(at []OpID, past, out bool) bool
	climb = func(at []OpID, past, out bool) bool {
		b := r.blocks[r.ops[at[0]].block].body
		past = past || !r.always(at)
		if out = !given[b] && (out || comes(b)); past && (out || given[b]) {
			return true
		}
		if seen[step{b, past, out}] || r.bodies[b].code == 0 {
			return false
		}
		seen[step{b, past, out}] = true
		called := false
		for i := range r.ops {
			id, op := OpID(i), &r.ops[i]
			if op.Kind != opCall || !r.reached(op.block) {
				continue
			}
			var calls places
			all, _, _ := r.callees(id, op)
			for _, c := range all {
				calls = calls.and(c.code.to)
			}
			if !calls.has(0) && !calls.has(r.bodies[b].code) {
				continue
			}
			another := calls.len() > 1
			if another && comes(b) || climb([]OpID{id}, past || another, out) {
				return true
			}
			called = true
		}
		return !(called && r.called(b)) && comes(b) // nothing in the file says when it runs
	}
	return climb(at, false, false)
}

// guarded is whether a call that is given a variable of o, or an `exists` where o is an element, stands before the operations
// at, which read o, and may tell of it: a test asks what it gave, or it may end the program, and then not each run comes to them.
// So may a call that ends the program and stands behind a test of the variable, and a test of what a variable has kept of such
// an answer, until that or what was asked of is written again. None does where a test of o itself lets the runs in that read it.
func (r *run) guarded(o Operand, at []OpID) bool {
	var each func(o Operand, does func(Operand))
	each = func(o Operand, does func(Operand)) { // o, and all that it is made of
		if does(o); o.kind == resultOf {
			for _, x := range r.ops[o.op].Args {
				each(x, does)
			}
		}
	}
	held := map[varID]bool{}
	each(o, func(x Operand) { held[r.varOf(x)] = true })
	delete(held, 0)
	ofHeld := func(a Operand) (is bool) {
		each(a, func(x Operand) { is = is || held[r.varOf(x)] })
		return is
	}
	guard := func(id OpID) bool {
		op := &r.ops[id]
		return (op.Kind == opCall || op.Name == "exists" && o.kind == resultOf) && slices.ContainsFunc(op.Args, ofHeld)
	}
	behind := func(b blockID) bool { // whether a test of a variable of o lets a run into b
		for ; len(r.blocks[b].preds) == 1; b = r.blocks[b].preds[0].from {
			if t := r.blocks[b].preds[0].test; t != none && r.ops[t].Kind == opTest && held[r.varOf(r.ops[t].Args[0])] {
				return true
			}
		}
		return false
	}
	// let is the first of the tests of o itself that let in the runs which read it: nothing before that guards them.
	let, itself := OpID(math.MaxInt32), r.cellOf(o)
	letIn := func(id OpID) OpID {
		b := r.ops[id].block
		for ; itself != 0 && len(r.blocks[b].preds) == 1; b = r.blocks[b].preds[0].from {
			for i := r.blocks[b].start; i < min(id, r.blocks[b].end); i++ {
				if slices.ContainsFunc(r.ops[i].writes, func(v varID) bool { return held[v] }) {
					return none
				}
			}
			if t := r.blocks[b].preds[0].test; t != none && r.ops[t].Kind == opTest && r.cellOf(r.ops[t].Args[0]) == itself {
				return t
			}
		}
		return none
	}
	for _, id := range at {
		let = min(let, letIn(id))
	}
	asks := func(a Operand) (is bool) { // whether a is made of what an operation finds out of a variable of o
		each(a, func(x Operand) {
			if x.kind == resultOf {
				switch op := &r.ops[x.op]; op.Kind {
				case opCall, opBuiltin, opOperator, opMade:
					is = is || slices.ContainsFunc(op.Args, ofHeld)
				case opArm: // of `defined $u ? 'set' : 'unset'`, and not of `$u // 0`, which gives $u itself
					is = is || behind(op.block) && !ofHeld(a)
				}
			}
		})
		return is
	}
	version := func(v varID, id OpID) OpID { // the operation that wrote what v has before id, where that is known
		if q, ok := r.origin(v, r.ops[id].block, id); ok && q.about == afterFact {
			return OpID(q.a)
		}
		return none
	}
	r.lay()
	body := r.blocks[r.ops[at[0]].block].body
	// kept is what those have that keep an answer, as $ok does in `my $ok = defined $u;` or `$ok = 1 if defined $u;`. It is
	// the same for each read of these variables in this sub.
	about := fmt.Sprint(body, slices.Sorted(maps.Keys(held)))
	kept, more := r.keepers[about], false // more is whether one was added
	if kept == nil {
		if r.keepers == nil {
			r.keepers = map[string]map[varID]map[answer]bool{}
		}
		kept, more = map[varID]map[answer]bool{}, true
		r.keepers[about] = kept
	}
	keep := func(v varID, k answer) {
		if kept[v] == nil {
			kept[v] = map[answer]bool{}
		}
		more = more || !kept[v][k]
		kept[v][k] = true
	}
	// keeper is whether operation id reads a out of a variable that keeps an answer, one that holds for that variable.
	var keeper func(a Operand, id OpID, holds func(varID, answer) bool) bool
	keeper = func(a Operand, id OpID, holds func(varID, answer) bool) bool {
		v, key := r.readBy(a)
		for k := range kept[v] {
			if r.walk(); (key == anyKey || k.key == anyKey || key == k.key || r.exposed(v, id)) && holds(v, k) {
				return true
			}
		}
		if a.kind != resultOf {
			return false
		}
		args := r.ops[a.op].Args
		for r.ops[a.op].Kind == opPlace && r.ops[a.op].in == 0 && len(args) > 0 { // its first is what readBy went through
			if slices.ContainsFunc(args[1:], func(x Operand) bool { return keeper(x, id, holds) }) {
				return true
			}
			if a = args[0]; a.kind != resultOf {
				return false
			}
			args = r.ops[a.op].Args
		}
		return slices.ContainsFunc(args, func(x Operand) bool { return keeper(x, id, holds) })
	}
	keeps := func(a Operand, id OpID) bool { // whether a has one before id that still holds of o
		return keeper(a, id, func(v varID, k answer) bool {
			if by := version(v, id); by != none && by != k.by && len(r.ops[k.by].writes) > 0 { // and not into what v holds or leads to
				return false
			}
			w := OpID(none)
			if o.kind == variable {
				w = version(o.v, at[0])
			}
			return w == none || w == version(o.v, k.by)
		})
	}
	last := OpID(none) // what wrote o before let: a test in a loop that comes to it again asks about another value
	if o.kind == variable && let != none {
		last = version(o.v, let)
	}
	blocks := r.blocksOf[body]
	for more { // a test may stand before what is written, in a loop or in `$ok ||= defined $u`
		more = false
		for _, b := range blocks {
			for id := r.blocks[b].start; id < r.blocks[b].end; id++ {
				r.walk()
				op := &r.ops[id]
				if to, _ := r.target(op); op.Kind == opWrite && len(kept[to]) > 0 { // what is put there under the one name is there under the other
					from := op.Args[1]
					if from.kind == resultOf && r.ops[from.op].Kind == opNew && r.ops[from.op].Name == "\\" {
						from = r.ops[from.op].Args[0]
					}
					if v, _ := r.readBy(from); v != 0 && v != to && !held[v] {
						for k := range kept[to] {
							if r.walk(); len(r.ops[k.by].writes) > 0 {
								continue
							}
							if op.copies() == 0 { // else both lead to the same
								k.key = anyKey
							}
							keep(v, k)
						}
					}
				}
				if op.Kind == opCall && len(op.lends) > 0 && slices.ContainsFunc(op.Args, func(a Operand) bool {
					return asks(a) || keeper(a, id, func(v varID, _ answer) bool { return !slices.Contains(op.lends, v) })
				}) { // which may put it there
					for _, v := range op.lends {
						if !held[v] {
							keep(v, answer{id, anyKey})
						}
					}
				}
				if of := op.copies(); of != 0 && len(kept[op.Args[1].v]) > 0 { // which `version` sees through
					for k := range kept[op.Args[1].v] {
						r.walk()
						keep(of, k)
					}
				} else if to, key := r.target(op); to != 0 && !held[to] && !kept[to][answer{id, key}] {
					tells := behind(b)
					for i, a := range op.Args { // the first is what it writes to
						tells = tells || r.varOf(a) != to && asks(a) || keeper(a, id, func(v varID, _ answer) bool { return i > 0 || v != to })
					}
					if tells {
						keep(to, answer{id, key})
					}
				}
			}
		}
	}
	for _, b := range blocks {
		for id := r.blocks[b].start; id < r.blocks[b].end; id++ {
			r.walk()
			op := &r.ops[id]
			if id <= let { // but what keeps the runs away from that test keeps them from the read
				if op.Kind != opTest || op.Args[0].kind != resultOf || !guard(op.Args[0].op) {
					continue
				}
			} else if last != none && id > slices.Max(at) {
				if some, _ := r.comesTo(id, b, []OpID{last}, true); some {
					continue
				}
			}
			tells := r.mayEnd(id) && (guard(id) || behind(b))
			if op.Kind == opTest && !tells && r.reached(b) {
				each(op.Args[0], func(x Operand) { tells = tells || x.kind == resultOf && guard(x.op) })
				tells = tells || keeps(op.Args[0], id)
			}
			if tells {
				if some, all := r.comesTo(id, b, at, true); some && !all {
					return true
				}
			}
		}
	}
	return false
}

// varOf is the variable that x is, or the array or hash that it is a place of or says how many of.
func (r *run) varOf(x Operand) varID {
	switch {
	case x.kind == variable:
		return x.v
	case x.kind == resultOf && (r.ops[x.op].Kind == opPlace || r.ops[x.op].Kind == opMade):
		return r.ops[x.op].in
	}
	return 0
}

// readBy is the variable that x is read by, the array, the hash or the reference, and the first key after it, where that is a
// constant one of a hash. An index is none: a shift gives an element another.
func (r *run) readBy(x Operand) (v varID, key keyID) {
	for x.kind == resultOf && r.ops[x.op].Kind == opPlace {
		p := &r.ops[x.op]
		if key = anyKey; p.elem == '{' {
			key = max(p.key, anyKey)
		}
		if p.in != 0 || len(p.Args) == 0 {
			return p.in, key
		}
		x = p.Args[0]
	}
	if x.kind != variable {
		key = anyKey
	}
	return r.varOf(x), key
}

// target is the variable that op writes, or the array, the hash or the reference that it writes to, and under which key. To
// make a reference for `$s->{a} = 1` writes nothing yet.
func (r *run) target(op *Op) (varID, keyID) {
	switch {
	case op.Kind == opMakeContainer:
	case len(op.writes) > 0:
		return op.writes[0], anyKey
	case op.Kind == opWrite || op.Kind == opFill || op.Kind == opMove:
		return r.readBy(op.Args[0])
	}
	return 0, anyKey
}

// answer is what a variable keeps of a test: the operation that wrote it, and the key it is under.
type answer struct {
	by  OpID
	key keyID
}

// exposure is where what a variable has or leads to gets another name: the operations that do it, and whether that is not known.
type exposure struct {
	by     []OpID
	always bool
	// after is the blocks that a run can come to from there, once somebody asked, and first the first of by in its block.
	after map[blockID]bool
	first map[blockID]OpID
}

// exposed is whether what v has or leads to may have been written by another name than v before operation id, so that nobody
// knows under which key: a run may come there after v is handed to a call, copied, or lent to a reference or a loop, or it is
// written in two subs.
func (r *run) exposed(v varID, id OpID) bool {
	if r.exposures == nil {
		r.findExposures()
	}
	x, at := &r.exposures[v], r.ops[id].block
	if x.always || len(x.by) == 0 {
		return x.always
	}
	body, of := r.blocks[at].body, &r.vars[v]
	if r.blocks[r.ops[x.by[0]].block].body != body || body != 0 && (of.global || of.state || of.body != body) {
		return true // nothing says when the other sub runs, and the variable is there still when this one runs again
	}
	if x.after == nil {
		r.lay()
		x.after, x.first = map[blockID]bool{}, map[blockID]OpID{}
		var todo []blockID
		for _, by := range x.by {
			b := r.ops[by].block
			if r.blocks[b].body != body {
				x.always = true
				return true
			}
			if was, ok := x.first[b]; !ok || by < was {
				x.first[b] = by
			}
			todo = append(todo, r.waysOn[b]...)
		}
		for len(todo) > 0 {
			b := todo[len(todo)-1]
			if todo = todo[:len(todo)-1]; !x.after[b] {
				r.walk()
				x.after[b] = true
				todo = append(todo, r.waysOn[b]...)
			}
		}
	}
	first, ok := x.first[at]
	return x.after[at] || ok && first < id
}

func (r *run) findExposures() {
	r.exposures = make([]exposure, len(r.vars))
	in := map[varID]bodyID{} // that writes it
	used := make([]bool, len(r.ops))
	for i := range r.ops {
		for _, a := range r.ops[i].Args {
			if a.kind == resultOf {
				used[a.op] = true
			}
		}
	}
	by := func(v varID, id OpID) { r.exposures[v].by = append(r.exposures[v].by, id) }
	for i := range r.ops {
		op, id := &r.ops[i], OpID(i)
		if to, _ := r.target(op); to != 0 {
			b := r.blocks[op.block].body
			if was, ok := in[to]; ok && was != b {
				r.exposures[to].always = true
			}
			in[to] = b
		}
		writes := op.Kind == opWrite || op.Kind == opFill || op.Kind == opMove
		if writes || op.Kind == opNew || op.Kind == opList && used[i] { // else it is the `my ($s)` that is written to
			for j, a := range op.Args {
				if a.kind == variable && (j > 0 || !writes) {
					by(a.v, id)
				}
			}
		}
		if op.Kind == opTurn {
			names := r.vars[op.writes[0]].standsFor
			for _, v := range names.vars {
				by(v, id)
			}
			for _, ref := range names.refs {
				by(r.ops[ref].in, id)
			}
		}
	}
	for w := range r.vars {
		x := &r.vars[w]
		for _, id := range x.lentBy {
			if r.ops[id].Kind != opTest {
				by(varID(w), id)
			}
		}
		if len(x.defs) > 0 && r.ops[x.defs[0]].Kind == opTurn {
			continue
		}
		for _, v := range x.standsFor.vars { // what a glob or a refalias gave
			r.exposures[v].always = true
		}
		for _, ref := range x.standsFor.refs {
			r.exposures[r.ops[ref].in].always = true
		}
	}
}

// isThere is whether operation at runs only where `exists` found the element that o is.
func (r *run) isThere(o Operand, at OpID) bool {
	cell := func(o Operand) varID {
		if o.kind != resultOf || r.ops[o.op].Kind != opPlace {
			return 0
		}
		return r.ops[o.op].cell
	}
	for b := r.ops[at].block; len(r.blocks[b].preds) == 1; b = r.blocks[b].preds[0].from {
		e := r.blocks[b].preds[0]
		if e.test == none || e.arm != 0 || r.ops[e.test].Kind != opTest {
			continue
		}
		if x := r.ops[e.test].Args[0]; x.kind == resultOf && r.ops[x.op].Name == "exists" && cell(o) != 0 && cell(r.ops[x.op].Args[0]) == cell(o) {
			return true
		}
	}
	return false
}

// findGivers notes who gives to each fact, which its own answer does not say.
func (r *run) findGivers() {
	r.givers = map[factID][]factID{}
	r.back.all = true
	for f := range factID(len(r.facts)) {
		if !r.facts[f].begun {
			continue
		}
		r.back.tells = func(to factID) {
			if g := r.givers[to]; to != f && (len(g) == 0 || g[len(g)-1] != f) {
				r.givers[to] = append(g, f)
			}
		}
		r.now, r.back.reads = f, nil
		r.answer(r.facts[f].question)
	}
	r.back.all, r.back.tells = false, nil
}

// gives is what answering f says to the question to: its answer, or what it gives there.
func (r *run) gives(f, to factID) Type {
	r.now, r.back.to, r.back.given = f, to, Type{}
	if t := r.answer(r.facts[f].question); f == to {
		return join(t, r.back.given)
	}
	return r.back.given
}

// sources is what answer reads that position at of it has the members from, and whether it has them by itself.
func (r *run) sources(answer func() Type, at int) (from []position, own bool) {
	b := r.back
	b.bare, b.all, b.reads = false, true, nil
	if !b.has(answer().members(at)) {
		return nil, false
	}
	reads := b.reads
	b.all, b.keep = false, position{fact: none}
	if own = b.has(answer().members(at)); own {
		b.bare = true // to tell what is there from what may not be
	}
	if own && b.has(answer().members(at)) {
		return nil, true
	}
	for _, p := range reads {
		if b.keep = p; b.has(answer().members(at)) {
			from = append(from, p)
		}
	}
	return from, own
}

// stops is the cause of p by f where what f reads is not worth following.
func (r *run) stops(f factID, p position) (cause, bool) {
	r.back.bare, r.back.all = false, true
	switch q := r.facts[f].question; q.about {
	case resultFact:
		op := &r.ops[q.a]
		args := op.Args
		if op.Kind == opCall && op.Index == 1 && op.code == 0 {
			args = args[1:]
		}
		if op.Kind != opList && op.Kind != opCall || p.at != maxPositions || len(args) <= maxPositions || p.fact == f && op.Kind == opCall {
			break
		}
		if !slices.ContainsFunc(args[:maxPositions], func(a Operand) bool { return r.typeOf(a, OpID(q.a)).list != nil }) {
			return cause{reason: cut, start: op.Start, end: op.End}, true
		}
	case argsFact, givenFact, wantedFact:
		return cause{reason: unseen}, r.uncalled[q.a] // nothing in the file gave it that
	case entryFact: // what may be written at any time is there after each test
		out, tests := cause{reason: ruledOut}, false
		for _, e := range r.blocks[q.a].preds {
			if !r.taken(e) || !r.back.has(r.before(e.from, r.blocks[e.from].end, q.v).Members) {
				continue
			}
			if !r.says(e, q.v) || r.back.has(r.ops[e.test].Keep[e.arm]) {
				return cause{}, false
			}
			op := &r.ops[e.test]
			out.start, out.end, tests = op.Start, op.End, true
		}
		return out, tests && !r.blocks[q.a].entry
	case struckFact:
		id := OpID(q.a)
		op := &r.ops[id]
		if op.runs != runsNothing && !r.back.has(r.before(op.block, id, q.v).Members) && r.wasRuledOut(q.v, op.block, id) {
			return cause{reason: ruledOut, start: op.Start, end: op.End}, true
		}
		if t, _ := r.hit(id, q.v); t.Members&Scalar == Scalar { // it may have been written or not, by code that is not read
			return cause{reason: unseen, start: op.Start, end: op.End}, true
		}
	case wholeFact, othersFact: // whether it is there yet, or no longer, as other code reads it is not known
		return cause{reason: unseen}, r.back.of == Undef && r.vars[q.v].group == 0
	case afterFact:
		op := &r.ops[q.a]
		if r.back.of == Undef && op.Kind == opWrite && op.perhaps && r.ops[op.Args[1].op].Name == "outside" { // what a `read` that fails leaves
			return cause{reason: declares, start: op.Start, end: op.End}, true
		}
	}
	return cause{}, false
}

// says is whether the test of e, if it has one, says something of v. That of an object with an overload does not
// say it alone: the sub of it is given the variable, and may write it.
func (r *run) says(e edge, v varID) bool {
	return e.test != none && slices.Contains(r.tested(&r.ops[e.test], e.test), v) && !(r.overloads && r.runsCode(e.test, &r.ops[e.test]))
}

// wasRuledOut is whether a test is why v lacks the members in block b where the next operation is at.
func (r *run) wasRuledOut(v varID, b blockID, at OpID) bool {
	seen := map[blockID]bool{}
	var from func(b blockID, at OpID) bool
	from = func(b blockID, at OpID) bool {
		q := r.version(v, b, at)
		for q.about == struckFact {
			q = r.version(v, b, OpID(q.a))
		}
		if q.about == afterFact || seen[b] {
			return false
		}
		seen[b] = true
		return slices.ContainsFunc(r.blocks[b].preds, func(e edge) bool {
			if !r.taken(e) {
				return false
			}
			end := r.blocks[e.from].end
			if r.back.has(r.before(e.from, end, v).Members) { // and b has none of it
				return r.says(e, v)
			}
			return from(e.from, end)
		})
	}
	return from(b, at)
}

// pick is position i of l, of which got is what may be there; or where that is looked away from, what is.
func (r *run) pick(l list, i int, got value) value {
	if r.back != nil && r.back.bare && i >= 0 {
		return l.position(i)
	}
	return got
}

// made is how fact f made the members of p by itself.
func (r *run) made(f factID, p position) cause {
	q := r.facts[f].question
	undef := r.back.of&Undef != 0
	switch q.about {
	case entryFact:
		if r.vars[q.v].group == 0 && (q.a == 0 || undef && r.fromStart(Operand{kind: variable, v: q.v}) != 0) { // what a package variable has as the program starts
			return cause{reason: started, v: q.v}
		}
		return cause{reason: unseen}
	case resultFact, afterFact, struckFact:
	default:
		if x := &r.vars[q.v]; (q.about == wholeFact || q.about == heldFact) && x.input && !r.out(q.v) && !undef {
			return cause{reason: input}
		}
		return cause{reason: unseen}
	}
	id := OpID(q.a)
	op := &r.ops[id]
	c := cause{reason: unseen, start: op.Start, end: op.End}
	if q.about != resultFact {
		x := &r.vars[q.v]
		switch {
		case op.Kind == opTook && x.group > 0:
			c.reason = ofGroup(op.Type, undef)
		case op.Kind == opDeclare:
			c.reason, c.empty = written, x.base != 0
		case undef && x.base != 0 && (x.kind == '[' || x.kind == '{') && !r.leads(q.v, op.block, id+1).has(0):
			c.reason = absent
		}
		return c
	}
	switch op.Kind {
	case opWrite, opFill, opMove, opList, opReturn, opChoice, opArm, opTurn, opTake, opAsk, opCall:
		if op.Kind == opCall && p.fact == f { // what it gives, and not what it hands on
			break
		}
		for _, a := range op.Args {
			if a.kind == literal && r.back.has(a.fixed.members()) {
				return cause{reason: written, start: a.start, end: a.end}
			}
		}
	}
	switch op.Kind {
	case opMade:
		switch {
		case op.Name == "$#" || op.Name == "text":
			c.reason = computed
		case op.Name == "outside": // what a builtin read
			c.reason = input
		case op.Name == "groups":
			c.reason = ofGroup(op.Type, undef)
		case op.Name == "some": // of a list, whose length is not known
		case !op.loses && op.Type.values().all().Members != Scalar:
			c.reason = written
		}
	case opDeclare, opNew, opReturn: // a `return;` too
		c.reason = written
	case opOperator:
		if !undef {
			c.reason = computed
		}
	case opCall:
		if p.fact == f && (len(op.declares) > 0 || !op.Type.none()) {
			c.reason = declares
			if op.method && r.isOwn(id, op) { // it is not known that the class is one of handles too, which the declaration is of
				c.reason = unseen
			}
		}
	case opBuiltin:
		switch {
		case op.Name == "=~":
			c.reason = ofGroup(op.Type, undef)
		case !undef && op.taints():
			c.reason = input
		case undef && op.Name == "[]":
			c.reason = absent
		case undef:
			c.reason = declares
		default:
			c.reason = computed
		}
	case opPlace:
		if undef && !r.targets(op, id).has(0) {
			if c.reason, c.v = absent, r.fromStart(result(id)); c.v != 0 {
				c.reason = started
			}
		} else if op.elem == '%' {
			c.reason = computed // a key
		}
	case opWrite, opFill, opMake, opMakeContainer, opMove, opTake, opTurn:
		if undef {
			c.reason = absent
		}
	}
	return c
}

// fromStart is the package variable that o is, or is an element of, where nothing in the file gives that a value as a
// whole.
func (r *run) fromStart(o Operand) varID {
	for o.kind == resultOf {
		switch op := &r.ops[o.op]; {
		case op.Kind == opPlace && op.in != 0:
			o = Operand{kind: variable, v: op.in}
		case (op.Kind == opPlace || op.Kind == opMake || op.Kind == opMakeContainer) && len(op.Args) > 0:
			o = op.Args[0]
		default:
			return 0
		}
	}
	if x := &r.vars[o.v]; o.kind != variable || !x.global || x.input || slices.ContainsFunc(x.defs, func(d OpID) bool {
		k := r.ops[d].Kind
		return k != opMake && k != opMakeContainer && (k != opWrite || x.sigil == '$')
	}) {
		return 0
	}
	return o.v
}

// taints is whether op, a builtin, gives what comes from outside the program, as CORE.tpm says.
func (op *Op) taints() bool {
	where := coreSubs().Tainted[op.Name]
	return slices.Contains(where, tpm.TaintedResult) || op.Context == ListContext && slices.Contains(where, tpm.TaintedList)
}

// ofGroup is the reason of what a group has after a match that leaves t.
func ofGroup(t Type, undef bool) reason {
	switch {
	case !undef:
		return input
	case t.values().rest.none():
		return written
	}
	return unseen // the pattern is not known
}
