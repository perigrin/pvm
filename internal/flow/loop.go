// ABOUTME: The loop: facts that only grow, each worked out again when one it has read has grown.
// ABOUTME: A fact is worked out when it is first asked for, so what nobody reads costs nothing.

package flow

import "math/rand"

type factID int32

// about is what a fact says something of.
type about uint8

const (
	resultFact  about = iota // a: the operation whose result it is
	reachedFact              // a: the block that is entered; the type is Void then
	entryFact                // a: the block, v: the variable, as the block finds it
	afterFact                // a: the operation, v: the variable, as the operation leaves it
	othersFact               // a: the body, v: the variable; what others may write to it while a's code runs
	wholeFact                // v: the variable; everything it ever has
	duringFact               // a: which of the statements in twice[v], v: the variable; what it is given as that runs
	handsFact                // a: the operation; what it writes to its operands by an overload
)

type question struct {
	about about
	a     int32
	v     varID
}

type fact struct {
	question
	typ     Type
	readers []factID // to be worked out again when typ grows
	begun   bool     // worked out once, or being so
	queued  bool
}

// run is one run of the loop over a program.
type run struct {
	*Program
	facts []fact
	// index finds the facts about variables. The results come first in facts, by operation, then the blocks.
	index map[question]factID
	queue []factID
	now   factID
	// shuffle, where it is set, picks what to work out next, so that a test can show that the order does not matter.
	shuffle *rand.Rand
	steps   int
}

// solve runs p until no fact grows.
func solve(p *Program, shuffle *rand.Rand) *run {
	r := &run{Program: p, index: map[question]factID{}, now: none, shuffle: shuffle}
	r.facts = make([]fact, len(p.ops)+len(p.blocks), 2*len(p.ops)+len(p.blocks))
	for i := range p.ops {
		r.facts[i].question = question{about: resultFact, a: int32(i)}
	}
	for i := range p.blocks {
		r.facts[len(p.ops)+i].question = question{about: reachedFact, a: int32(i)}
	}
	for i := range p.ops {
		r.start(factID(i))
	}
	for len(r.queue) > 0 {
		i := 0
		if r.shuffle != nil {
			i = r.shuffle.Intn(len(r.queue))
			r.queue[0], r.queue[i] = r.queue[i], r.queue[0]
		}
		f := r.queue[0]
		r.queue = r.queue[1:]
		r.facts[f].queued = false
		r.workOut(f)
	}
	return r
}

// start works f out if nobody has, or leaves it for later where the order is shuffled.
func (r *run) start(f factID) {
	if r.facts[f].begun {
		return
	}
	if r.shuffle != nil {
		r.push(f)
		return
	}
	r.workOut(f)
}

func (r *run) push(f factID) {
	if !r.facts[f].queued {
		r.facts[f].queued = true
		r.queue = append(r.queue, f)
	}
}

// workOut joins what f's question has for an answer now with what it had, and has its readers worked out again if that
// is more.
func (r *run) workOut(f factID) {
	r.steps++
	r.facts[f].begun = true
	before := r.now
	r.now = f
	t := join(r.facts[f].typ, r.answer(r.facts[f].question))
	r.now = before
	if same(t, r.facts[f].typ) {
		return
	}
	r.facts[f].typ = t
	readers := r.facts[f].readers
	r.facts[f].readers = nil // each asks again
	for _, d := range readers {
		r.push(d)
	}
}

// read is what fact f has now. The fact that is being worked out hears when it grows.
func (r *run) read(f factID) Type {
	r.start(f)
	x := &r.facts[f]
	if n := len(x.readers); r.now != none && (n == 0 || x.readers[n-1] != r.now) {
		x.readers = append(x.readers, r.now)
	}
	return x.typ
}

func (r *run) ask(q question) Type {
	f, ok := r.index[q]
	if !ok {
		f = factID(len(r.facts))
		r.facts = append(r.facts, fact{question: q})
		r.index[q] = f
	}
	return r.read(f)
}

func (r *run) result(op OpID) Type    { return r.read(factID(op)) }
func (r *run) reached(b blockID) bool { return !r.read(factID(len(r.ops) + int(b))).none() }

func (r *run) answer(q question) Type {
	switch q.about {
	case resultFact:
		op := &r.ops[q.a]
		if !r.reached(op.block) {
			return Type{}
		}
		return rules[op.Kind](r, OpID(q.a), op)
	case reachedFact:
		b := &r.blocks[q.a]
		if b.entry {
			return one(Void)
		}
		for _, e := range b.preds {
			if r.taken(e) {
				return one(Void)
			}
		}
		return Type{}
	case entryFact:
		return r.entry(blockID(q.a), q.v)
	case afterFact:
		return r.after(OpID(q.a), q.v)
	case othersFact:
		return r.others(bodyID(q.a), q.v)
	case duringFact:
		return r.during(r.twice[q.v][q.a], q.v)
	case handsFact:
		if op := &r.ops[q.a]; r.reached(op.block) && r.runsCode(OpID(q.a), op) {
			return one(Scalar)
		}
		return Type{}
	}
	return r.whole(q.v)
}

// taken is whether e is ever passed: its test comes out that way for some value its operand has.
func (r *run) taken(e edge) bool {
	if !r.reached(e.from) {
		return false
	}
	if e.test == none {
		return true
	}
	op := &r.ops[e.test]
	t := r.typeOf(op.Args[0], e.test)
	if op.Kind == opTurns {
		if t.none() {
			return false
		}
		l := t.values()
		if e.arm == 0 {
			return !l.rest.none() || len(l.at) >= op.Index
		}
		return l.sure < op.Index
	}
	if c := op.Args[0].fixed; c != nil && op.Keep == truth {
		return c.truth() == (e.arm == 0)
	}
	return !r.scalar(t).keep(op.Keep[e.arm]).none()
}

// typeOf is what operand o has when operation at runs.
func (r *run) typeOf(o Operand, at OpID) Type {
	switch o.kind {
	case literal:
		return one(o.fixed.members())
	case variable:
		return single(r.variable(o.v, at))
	}
	t := r.result(o.op)
	op := &r.ops[o.op]
	if t.none() || op.Kind != opChoice {
		return t
	}
	// It is read now, and not where its arms met: what was written in between counts.
	for _, v := range op.names.vars {
		if r.version(v, op.block, o.op) != r.version(v, r.ops[at].block, at) {
			t = join(t, single(r.variable(v, at)))
		}
	}
	return t
}

// variable is what v has when operation at runs.
func (r *run) variable(v varID, at OpID) value {
	if i, ok := r.twiceIn(v, at); ok && r.twice[v][i].start < at { // each read sees what any of the writes left
		s := r.twice[v][i]
		return r.before(r.ops[s.start].block, s.start, v).or(r.ask(question{duringFact, int32(i), v}).value)
	}
	return r.before(r.ops[at].block, at, v)
}

// before is what v has in block b where the next operation is at.
func (r *run) before(b blockID, at OpID, v varID) value {
	if r.vars[v].any {
		return value{Scalar}
	}
	for {
		q := r.version(v, b, at)
		if q.about == afterFact {
			return r.ask(q).value
		}
		// A block that is entered one way, over a test that does not name v, has it from the block before.
		x := &r.blocks[b]
		if x.entry || len(x.preds) != 1 || r.proves(x.preds[0], v) {
			return r.ask(q).value
		}
		b = x.preds[0].from
		at = r.blocks[b].end
	}
}

// version is what made the version of v that block b has before operation at: another operation, or the block's entry.
func (r *run) version(v varID, b blockID, at OpID) question {
	x := &r.vars[v]
	from := r.blocks[b].start
	d := lastIn(x.defs, from, at)
	if x.shared {
		for m := lastIn(r.runs, max(from, d), at); m > d; m = lastIn(r.runs, max(from, d), m) {
			if r.ops[m].runs != runsPlace || r.lent(v, m) {
				d = m
			}
		}
	}
	if d == none {
		return question{entryFact, int32(b), v}
	}
	return question{afterFact, int32(d), v}
}

// twiceIn is which of v's statements that change it more than once is around at, if there is one.
func (r *run) twiceIn(v varID, at OpID) (int, bool) {
	for i, s := range r.twice[v] {
		if s.start <= at && at < s.end {
			return i, true
		}
	}
	return 0, false
}

// written is what operation id writes.
func (r *run) written(id OpID) value {
	if r.ops[id].hands {
		return r.ask(question{handsFact, int32(id), 0}).value
	}
	x := r.scalar(r.result(id))
	if r.ops[id].part {
		x = x.with(Str)
	}
	return x
}

// during is what v is given while s runs, by its operations and by the code that they run.
func (r *run) during(s span, v varID) Type {
	x := &r.vars[v]
	var out value
	for _, d := range x.defs {
		if s.start <= d && d < s.end {
			out = out.or(r.written(d))
		}
	}
	for m := lastIn(r.runs, s.start, s.end); x.shared && m != none; m = lastIn(r.runs, s.start, m) {
		if op := &r.ops[m]; r.reached(op.block) && r.runsCode(m, op) {
			if r.lent(v, m) {
				return one(Scalar)
			}
			out = out.or(r.ask(question{othersFact, int32(r.blocks[op.block].body), v}).value)
		}
	}
	if x.anytime {
		out = out.or(r.ask(question{othersFact, int32(r.blocks[r.ops[s.start].block].body), v}).value)
	}
	return single(out)
}

// proves is whether passing e says something of v.
func (r *run) proves(e edge, v varID) bool {
	if e.test == none {
		return false
	}
	op := &r.ops[e.test]
	return op.Kind == opTest && op.Args[0].kind == variable && op.Args[0].v == v && !op.hands
}

func (r *run) entry(b blockID, v varID) Type {
	x := &r.blocks[b]
	var out value
	if x.entry {
		out = r.outside(x.body, v)
	}
	for _, e := range x.preds {
		if !r.taken(e) {
			continue
		}
		t := r.before(e.from, r.blocks[e.from].end, v)
		if r.proves(e, v) {
			t = t.keep(r.ops[e.test].Keep[e.arm])
		}
		out = out.or(t)
	}
	return single(out)
}

// outside is what v has where a body is entered from outside, or where a `my` of it did not run: anything it ever has.
// Undef too, unless the variable is there before the body can run, with what it was made with.
func (r *run) outside(b bodyID, v varID) value {
	w := r.ask(question{wholeFact, 0, v}).value
	for ; b != r.vars[v].body; b = r.bodies[b].parent {
		if r.bodies[b].parent == none {
			return value{Scalar} // not reached: a variable is only seen inside its body
		}
		if r.bodies[b].named {
			return w.with(Undef)
		}
		if r.bodies[b].parent == r.vars[v].body {
			return w
		}
	}
	return w.with(Undef)
}

// after is what v has once operation id has run.
func (r *run) after(id OpID, v varID) Type {
	if !r.reached(r.ops[id].block) {
		return Type{}
	}
	op, x := &r.ops[id], &r.vars[v]
	b := r.blocks[op.block].body
	if op.Kind == opDeclare && x.state { // it keeps what an earlier call left
		return r.ask(question{wholeFact, 0, v})
	}
	if i, ok := r.twiceIn(v, id); ok {
		s := r.twice[v][i]
		out := r.ask(question{duringFact, int32(i), v}).value
		for d := lastIn(x.defs, r.blocks[op.block].start, id+1); d >= s.start; d = lastIn(x.defs, r.blocks[op.block].start, d) {
			if r.ops[d].sure && r.ops[d].writes[0] == v { // nothing is left of what it had before the statement
				return single(out)
			}
		}
		return single(out.or(r.before(r.ops[s.start].block, s.start, v)))
	}
	var out value
	writes := lastIn(x.defs, id, id+1) == id
	if writes {
		out = r.written(id)
	}
	if !writes || !op.sure || op.writes[0] != v {
		out = out.or(r.variable(v, id))
		if x.shared && r.runsCode(id, op) {
			if r.lent(v, id) {
				return one(Scalar)
			}
			out = out.or(r.ask(question{othersFact, int32(b), v}).value)
		}
	}
	if x.anytime {
		out = out.or(r.ask(question{othersFact, int32(b), v}).value)
	}
	return single(out)
}

// runsCode is whether op runs code that is not its own.
func (r *run) runsCode(id OpID, op *Op) bool {
	if op.runs != runsObject {
		return op.runs != runsNothing
	}
	for _, a := range op.Args {
		t := r.typeOf(a, id)
		if t.Members&Blessed != 0 || t.list != nil && t.list.all().Members&Blessed != 0 {
			return true
		}
	}
	return false
}

// others is what may be written to v by other code while b's own runs: by every body but b, and by b too where it is
// not the body that made v, since another call of it may run.
func (r *run) others(b bodyID, v varID) Type {
	x := &r.vars[v]
	var out value
	for _, d := range x.defs {
		if w := r.blocks[r.ops[d].block].body; w != b || b != x.body {
			out = out.or(r.written(d))
		}
	}
	return single(out)
}

func (r *run) whole(v varID) Type {
	x := &r.vars[v]
	if len(x.lentBy) > 0 {
		return one(Scalar)
	}
	var out value
	for _, d := range x.defs {
		out = out.or(r.written(d))
	}
	return single(out)
}

// scalar is t as the value of one scalar.
func (r *run) scalar(t Type) value {
	if t.list != nil {
		return t.list.last()
	}
	if t.Members == Void {
		return value{Undef}
	}
	return value{t.Members &^ Void}
}
