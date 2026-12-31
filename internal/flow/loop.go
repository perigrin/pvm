// ABOUTME: The loop: facts that only grow, each worked out again when one it has read has grown.
// ABOUTME: A fact is worked out when it is first asked for, so what nobody reads costs nothing.

package flow

import (
	"math/rand"
	"slices"
)

type factID int32

// about is what a fact says something of.
type about uint8

const (
	resultFact  about = iota // a: the operation whose result it is
	reachedFact              // a: the block that is entered; the type is Void then
	saysFact                 // a: the block; what `wantarray` says there
	entryFact                // a: the block, v: the place, as the block finds it
	afterFact                // a: the operation, v: the place, as the operation that names it leaves it
	struckFact               // a: the operation, v: the place, as an operation that does not name it leaves it
	hitFact                  // a: the operation, v: the path; what the operation may put there without naming it
	allFact                  // a: the operation, v: the path; whether hitFact is all that any may have put there
	targetsFact              // a: the operation; the places of the arrays, hashes and scalars that it picks from by a reference
	othersFact               // a: the body, v: the variable; what others may write to it while a's code runs
	wholeFact                // v: the variable; everything it ever has
	duringFact               // a: which of the statements in twice[v], v: the variable; what it is given as that runs
	loadFact                 // a: the operation; the subs that perl calls for it by overloads
	heldFact                 // a: the key, v: the place; what was put there other than by the name of a variable
	stirredFact              // v: the array; whether anything writes it but the sub that made it, by its name
	outFact                  // v: the place; whether outside code can reach it
	blessedFact              // v: the place; whether something blesses it. a: 1 for what may do so after a test of it
	ranFact                  // a: the body; the subs that run while it does
	openFact                 // whether outside code runs at all
	wantedFact               // a: the sub; what `wantarray` says in it, by each of its calls
	argsFact                 // a: the sub; the list of its arguments, of every call
	givenFact                // a: the sub; a reference to each place that stands among them
	missedFact               // a: the key, v: the hash of what the calls of a sub give by name; whether one may leave it out
	returnFact               // a: the sub, v: the context; what it gives
	anyOfFact                // a: the place in run.sets of many subs, v: the context; what any of them gives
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

// indexed is a fact, and a part of the hash of its question: a slot that has another mostly needs no look at the fact.
type indexed struct {
	fact factID
	hash uint32
}

// run is one run of the loop over a program.
type run struct {
	*Program
	// sets are those of many subs that are called for one kind of object, and setAt where each is.
	sets  []called
	setAt map[setOf]int32
	facts []fact
	// index finds the facts about variables: at the slot of a question, or after it, is its fact, and 0 ends the search.
	// A map took a third of the time. The results come first in facts, by operation, then the blocks.
	index []indexed
	queue []factID
	// leaked is whether a place was leaked, as many are again and again.
	leaked []bool
	// gave is what each call has given its subs, which has no need to be given again, and codes the subs at some places.
	gave  map[gift]handed
	codes map[places]subsAt
	now   factID
	// asking is whether all that the program does is worked out, and what is left is only asked. That writes nothing, so
	// it gives outside code nothing to reach.
	asking bool
	// shuffle, where it is set, picks what to work out next, so that a test can show that the order does not matter.
	shuffle *rand.Rand
	// steps is the work done, and limit that after which it is given up. depth is how many facts are being worked out.
	steps, limit, depth int
	// back is set while why goes back over the finished types, and givers is who gives to each fact, for that.
	back   *lookBack
	givers map[factID][]factID
	// exposures is, for each variable, where it is exposed, and keepers what keeps an answer about some, in a sub: see guarded.
	exposures []exposure
	keepers   map[string]map[varID]map[answer]bool
	traced    map[trace]traced
	// ending is the subs that may end the program or die, by their code, for mayEnd. blocksOf is the blocks of each body,
	// and waysOn where a run may go from each block, see lay.
	ending   map[varID]bool
	blocksOf [][]blockID
	waysOn   [][]blockID
	// walked is the work on what the subs ask of their parameters and on what guards a report, which no limit holds: a test
	// sees how it grows.
	walked int
	// uncalled is the bodies that nothing in the file calls, and that are called with anything.
	uncalled map[int32]bool
}

const (
	// maxSteps is how much work a file may take. The most that a file of perl's library takes is 1.9 million.
	maxSteps = 5_000_000
	// maxWaiting is how many facts wait for one another before one is left for later, or the stack would grow without end.
	maxWaiting = 2000
)

// gaveUp is whether the work was too much. What the facts say is then too narrow, and nobody may read them.
func (r *run) gaveUp() bool { return r.steps > r.limit }

// step counts a small piece of work, and is whether that was too much. Each loop that may grow with the file has it, and
// each function that leads back to itself.
func (r *run) step() bool {
	r.halt.step()
	r.steps++
	return r.gaveUp()
}

// walk counts a small piece of the work that walked is of. It only asks whether to stop.
func (r *run) walk() {
	r.halt.step()
	r.walked++
}

// solve runs p until no fact grows.
func solve(p *Program, shuffle *rand.Rand) *run {
	r := &run{Program: p, uncalled: map[int32]bool{}, index: make([]indexed, 64), leaked: make([]bool, len(p.vars)), gave: map[gift]handed{}, setAt: map[setOf]int32{}, codes: map[places]subsAt{}, now: none, shuffle: shuffle, steps: p.work, limit: maxSteps}
	r.facts = make([]fact, len(p.ops)+len(p.blocks), 4*len(p.ops)+len(p.blocks)) // most files come to three or four for each
	for i := range p.ops {
		r.facts[i].question = question{about: resultFact, a: int32(i)}
	}
	for i := range p.blocks {
		r.facts[len(p.ops)+i].question = question{about: reachedFact, a: int32(i)}
	}
	r.loop()
	return r
}

// loop works out the program first and then the questions. So these change nothing of it: who asks more, or in another
// place, has the same types.
func (r *run) loop() {
	for i := range r.ops {
		if !r.ops[i].looks {
			r.start(factID(i))
		}
	}
	for v := range r.vars { // what is out has all that it leads to out, and its answer is what says so
		if x := &r.vars[v]; x.named() || x.topic && r.topics {
			r.start(r.about(question{outFact, 0, varID(v)}))
		}
	}
	for r.empty(); r.callUnused(); {
		r.empty()
	}
	r.asking = true
	for i := range r.ops {
		r.start(factID(i))
	}
	r.empty()
}

// empty works out all that waits.
func (r *run) empty() {
	for len(r.queue) > 0 && !r.gaveUp() {
		f := r.lowest()
		r.facts[f].queued = false
		r.workOut(f)
	}
}

// callUnused has each sub that nothing calls called with anything, as a sub has types before there is a call of it. It is
// whether there are any. All of them are found before one is called, so that the end is the same in any order.
func (r *run) callUnused() bool {
	if r.gaveUp() {
		return false
	}
	var unused []int32
	for b := range r.bodies {
		if r.bodies[b].code != 0 && r.ask(question{argsFact, int32(b), 0}).none() {
			unused = append(unused, int32(b))
		}
	}
	for _, b := range unused {
		r.callWithAnything(b)
	}
	return len(unused) > 0
}

func (r *run) callWithAnything(b int32) {
	r.uncalled[b] = true
	r.give(question{argsFact, b, 0}, anyList)
	r.give(question{givenFact, b, 0}, one(ScalarRef))
	r.give(question{wantedFact, b, 0}, one(Boolean|Undef))
}

// start works f out if nobody has, or leaves it for later where the order is shuffled.
func (r *run) start(f factID) {
	if r.facts[f].begun {
		return
	}
	if r.shuffle != nil || r.depth > maxWaiting {
		r.push(f)
		return
	}
	r.workOut(f)
}

func (r *run) push(f factID) {
	if !r.facts[f].queued {
		r.facts[f].queued = true
		r.queue = append(r.queue, f)
		for i := len(r.queue) - 1; i > 0 && r.queue[i] < r.queue[(i-1)/2]; i = (i - 1) / 2 {
			r.queue[i], r.queue[(i-1)/2] = r.queue[(i-1)/2], r.queue[i]
		}
	}
}

// lowest takes the lowest fact out of the queue, which is a heap: what comes first in the program mostly has to be known
// first, and is worked out again less often so. Where the order is shuffled it takes any.
func (r *run) lowest() factID {
	last := len(r.queue) - 1
	i := 0
	if r.shuffle != nil {
		i = r.shuffle.Intn(last + 1)
	}
	f := r.queue[i]
	r.queue[i] = r.queue[last]
	r.queue = r.queue[:last]
	for r.shuffle == nil {
		low := i
		for _, child := range []int{2*i + 1, 2*i + 2} {
			if child < last && r.queue[child] < r.queue[low] {
				low = child
			}
		}
		if low == i {
			break
		}
		r.queue[i], r.queue[low] = r.queue[low], r.queue[i]
		i = low
	}
	return f
}

// workOut joins what f's question has for an answer now with what it had.
func (r *run) workOut(f factID) {
	if r.step() {
		return
	}
	r.depth++
	defer func() { r.depth-- }()
	r.facts[f].begun = true
	before := r.now
	r.now = f
	t := r.answer(r.facts[f].question)
	r.now = before
	r.grow(f, t)
}

// grow joins t with what f had, and has its readers worked out again if that is more.
func (r *run) grow(f factID, t Type) bool {
	if t.none() || same(t, r.facts[f].typ) { // as most are that are worked out again
		return false
	}
	if t = r.few(join(r.facts[f].typ, t)); same(t, r.facts[f].typ) {
		return false
	}
	r.facts[f].typ = t
	readers := r.facts[f].readers
	r.facts[f].readers = nil // each asks again
	for _, d := range readers {
		r.push(d)
	}
	return true
}

// maxPlaces is how many places a value may lead to before it is said to lead anywhere.
const maxPlaces = 30

// few is t with no more than maxPlaces to a value. What it says less of may be reached by anybody then, and a value says
// that it did so, by manyPlaces: what is joined with it does so too. The count has those that outside code reaches anyway,
// which a value has or has not by the order of the work, so near the limit another order may end elsewhere.
func (r *run) few(t Type) Type {
	many := func(v value) bool { return v.to.len() > r.most || v.to.len() > 2 && v.to.at(1) == manyPlaces }
	cut := func(v value) value {
		if many(v) {
			r.leak(v)
			v.to = placeOf(0, manyPlaces)
		}
		return v
	}
	if t.list == nil {
		t.value = cut(t.value)
		return t
	}
	if !many(t.list.rest) && !slices.ContainsFunc(t.list.at, many) {
		return t
	}
	l := *t.list
	l.at, l.rest = slices.Clone(l.at), cut(l.rest)
	for i := range l.at {
		l.at[i] = cut(l.at[i])
	}
	return Type{list: &l}
}

// read is what fact f has now. The fact that is being worked out hears when it grows.
func (r *run) read(f factID) Type {
	if r.back != nil {
		return r.back.see(f, r.facts[f].typ)
	}
	r.start(f)
	x := &r.facts[f]
	if n := len(x.readers); r.now != none && (n == 0 || x.readers[n-1] != r.now) {
		x.readers = append(x.readers, r.now)
	}
	return x.typ
}

func (r *run) ask(q question) Type { return r.read(r.about(q)) }

func (r *run) about(q question) factID {
	at, hash := r.slot(q)
	if r.index[at].fact == 0 {
		if 2*(len(r.facts)-len(r.ops)-len(r.blocks)) >= len(r.index) {
			r.index = make([]indexed, 2*len(r.index))
			for f := len(r.ops) + len(r.blocks); f < len(r.facts); f++ {
				at, hash := r.slot(r.facts[f].question)
				r.index[at] = indexed{factID(f), hash}
			}
			at, hash = r.slot(q)
		}
		r.index[at] = indexed{factID(len(r.facts)), hash}
		r.facts = append(r.facts, fact{question: q})
	}
	return r.index[at].fact
}

// slot is where index has q, or has room for it. The size of index is a power of two.
func (r *run) slot(q question) (at int, hash uint32) {
	h := (uint64(uint32(q.v))<<32 | uint64(uint32(q.a))) * 0x9e3779b97f4a7c15
	h = (h ^ h>>32 ^ uint64(q.about)) * 0x9e3779b97f4a7c15
	hash = uint32(h)
	for at = int(h>>32) & (len(r.index) - 1); ; at = (at + 1) & (len(r.index) - 1) {
		if x := r.index[at]; x.fact == 0 || x.hash == hash && r.facts[x.fact].question == q {
			return at, hash
		}
	}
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
		t := rules[op.Kind](r, OpID(q.a), op)
		if !op.looks {
			r.hides(OpID(q.a), op, t)
			r.stirs(op)
		}
		return t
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
	case saysFact:
		b := &r.blocks[q.a]
		if b.entry {
			return r.ask(question{wantedFact, int32(b.body), 0})
		}
		var out Members
		for _, e := range b.preds {
			if r.taken(e) {
				out |= r.wantedBy(e)
			}
		}
		return one(out)
	case entryFact:
		return r.entry(blockID(q.a), q.v)
	case afterFact:
		return r.after(OpID(q.a), q.v)
	case struckFact:
		return r.struck(OpID(q.a), q.v)
	case hitFact:
		t, done := r.hitPath(OpID(q.a), &r.ops[q.a], q.v)
		if done {
			r.give(question{allFact, q.a, q.v}, one(Void))
		}
		return t
	case targetsFact:
		p := &r.ops[q.a]
		if to := r.leadsTo(r.arg(p, OpID(q.a), 0), p.elem); to != "" {
			return single(value{Members: ScalarRef, to: to})
		}
	case anyOfFact:
		var out Type
		for of, i := r.sets[q.a], 0; i < len(of.bodies) && !r.step(); i++ {
			out = join(out, r.ofCall(r.ask(question{returnFact, int32(of.bodies[i]), q.v}), of.bodies[i], of.on))
		}
		return out
	case othersFact:
		return r.others(bodyID(q.a), q.v, nowhere)
	case ranFact:
		return single(r.ran(bodyID(q.a)))
	case duringFact:
		return r.during(r.twice[q.v][q.a], q.v)
	case loadFact:
		all, _, other, _ := r.loads(OpID(q.a), &r.ops[q.a])
		if other {
			return single(value{Members: CodeRef, to: nowhere})
		}
		var to places
		for _, l := range all {
			to = to.and(l.code.to)
		}
		if to == "" {
			return Type{}
		}
		return single(value{Members: CodeRef, to: to})
	case wholeFact:
		return single(r.whole(q.v))
	case heldFact:
		return single(r.held(keyID(q.a), q.v))
	case outFact:
		return r.spill(q.v)
	case openFact:
		return isTrue(r.Program.open && q.a == 0)
	case wantedFact:
		if !r.called(bodyID(q.a)) {
			return one(Boolean | Undef)
		}
	case argsFact:
		if b := &r.bodies[q.a]; b.parent == none || !r.called(bodyID(q.a)) {
			return anyList
		}
	case givenFact:
		if !r.called(bodyID(q.a)) {
			return one(ScalarRef)
		}
	}
	return Type{} // what others put there, and nothing by itself
}

func isTrue(b bool) Type {
	if b {
		return one(Void)
	}
	return Type{}
}

// taken is whether e is ever passed: its test comes out that way for some value its operand has.
func (r *run) taken(e edge) bool {
	if r.back != nil {
		defer r.back.whole()()
	}
	if !r.reached(e.from) {
		return false
	}
	told := r.back != nil && r.back.told
	if told {
		for at := e; ; at = r.blocks[at.from].preds[0] { // it was reached, so this comes to an end
			if at.arm == survives || at.arm == strays && at.test == none {
				return false
			}
			if len(r.blocks[at.from].preds) != 1 {
				break
			}
		}
	}
	if e.arm == survives {
		return true
	}
	if e.test == none {
		return true
	}
	op := &r.ops[e.test]
	switch op.Kind {
	case opCall:
		if e.arm == strays {
			return op.ends() || !told && (r.Program.strays || r.ranBy(e.test, op).has(0))
		}
		return !r.result(e.test).none()
	case opFailed:
		some := false
		r.deaths(op, func(OpID) bool { some = true; return false })
		return some
	}
	if op.Name == "grown" { // whether the turn before may have put more there
		a := op.Args[0]
		return a.kind == resultOf && slices.ContainsFunc(r.ops[a.op].names.refs, func(ref OpID) bool {
			p := &r.ops[ref]
			return p.elem == '@' && (r.changed(p.cell, ref, e.test) || r.changed(p.list, ref, e.test))
		})
	}
	t := r.typeOf(op.Args[0], e.test)
	if op.Kind == opTurns {
		if t.none() {
			return false
		}
		if op.in != 0 {
			if !r.called(r.blocks[op.block].body) {
				return true
			}
			if e.arm == 0 {
				return !r.holds(op.in, op.key).none()
			}
			return !r.ask(question{missedFact, int32(op.key), op.in}).none()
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
	return !r.left(op, e.arm, r.scalar(t)).none()
}

// wantedBy is what `wantarray` says where e leads to: where its test asked that, what this let through.
func (r *run) wantedBy(e edge) Members {
	m := r.wantedAt(e.from)
	if e.test == none || r.ops[e.test].Kind != opTest {
		return m
	}
	op := &r.ops[e.test]
	if a := op.Args[0]; a.kind == resultOf && r.ops[a.op].asksCaller() {
		return m & op.Keep[e.arm]
	}
	return m
}

// wantedAt is what `wantarray` says in block b, of the sub.
func (r *run) wantedAt(b blockID) Members {
	return r.ask(question{saysFact, int32(b), 0}).Members
}

// asksCaller is whether op is a `wantarray` that says what the sub was called in, and nothing else.
func (op *Op) asksCaller() bool {
	return op.Kind == opBuiltin && op.Name == "wantarray" && op.Step == 1 && op.Type.none()
}

// typeOf is what operand o has when operation at runs. What is another name for a place is read now, and not where the
// place was picked or its arms met: what was written in between counts.
func (r *run) typeOf(o Operand, at OpID) Type {
	switch o.kind {
	case literal:
		return single(value{Members: o.fixed.members(), is: o.fixed.class})
	case variable:
		return single(r.variable(o.v, at))
	}
	t := r.result(o.op)
	op := &r.ops[o.op]
	if t.none() || o.op+1 >= at {
		return t
	}
	to := max(at, r.ops[at].until)
	for _, v := range op.names.vars {
		if r.changed(v, o.op, to) {
			t = t.withAll(r.variable(v, at))
		}
	}
	for _, ref := range op.names.refs {
		p := &r.ops[ref]
		if !r.changed(p.cell, ref, to) && !r.changed(p.list, ref, to) {
			continue
		}
		if ref == o.op && p.elem != '@' && r.kept(p, ref, to) {
			now := r.picked(p, ref, at)
			if !p.made && t.Members&Undef != 0 { // there was none, and the undef is not a name for the one there is now
				now = now.withAll(value{Members: Undef})
			}
			return now
		}
		t = t.withAll(r.elements(r.targets(p, ref), p.elem, p.key))
	}
	return t
}

// changed is whether anything between the operations from and to, which follow each other in one statement or loop, may
// write v, a place with versions.
func (r *run) changed(v varID, from, to OpID) bool {
	x := &r.vars[v]
	if v == 0 || !x.tracked {
		return false
	}
	if lastIn(x.defs, from+1, to) != none {
		return true
	}
	if x.shared || x.base != 0 {
		for m := lastIn(*x.strikes, from+1, to); m != none && !r.step(); m = lastIn(*x.strikes, from+1, m) {
			if t, _ := r.hit(m, v); !t.none() {
				return true
			}
		}
	}
	return false
}

// kept is whether the place that p, the operation id, picked still has the name it had when operation at runs: what the
// name starts from is the same, and no element has moved.
func (r *run) kept(p *Op, id, at OpID) bool {
	for v := p.cell; v != 0 && r.vars[v].base != 0; v = r.vars[v].base {
		x := &r.vars[v]
		if !x.tracked && !r.anytime && !r.ties && x.by == 0 && r.vars[x.base].sigil != '$' {
			break // it starts from a name, by a constant
		}
		if !x.tracked || r.changed(x.by, id, at) || r.vars[x.base].sigil == '$' && r.changed(x.base, id, at) {
			return false
		}
	}
	return r.steady(p, id, at)
}

// steady is whether the element that p, the operation id, picked is still at that index when operation at runs.
func (r *run) steady(p *Op, id, at OpID) bool {
	for d := lastIn(r.vars[p.list].defs, id+1, at); p.list != 0 && d != none; d = lastIn(r.vars[p.list].defs, id+1, d) {
		if k := r.ops[d].Kind; k != opWrite && k != opMake && k != opMakeContainer {
			return false
		}
	}
	if x := &r.vars[p.list]; p.list != 0 && x.shared {
		for m := lastIn(*x.strikes, id+1, at); m != none && !r.step(); m = lastIn(*x.strikes, id+1, m) {
			if t, _ := r.hit(m, p.list); !t.none() {
				return false
			}
		}
	}
	return true
}

// variable is what the scalar v has when operation at runs.
func (r *run) variable(v varID, at OpID) value {
	if i, ok := r.twiceIn(v, at); ok && r.twice[v][i].start < at { // each read sees what any of the writes left
		s := r.twice[v][i]
		return r.before(r.ops[s.start].block, s.start, v).or(r.ask(question{duringFact, int32(i), v}).value)
	}
	return r.before(r.ops[at].block, at, v).value
}

// loose is what an array has whose list is not known.
var loose = Type{list: &list{loose: true}}

// before is what v has in block b where the next operation is at: a value, or the list of an array.
func (r *run) before(b blockID, at OpID, v varID) Type {
	x := &r.vars[v]
	switch {
	case x.sigil == '@':
		if x.any || x.loosely || (r.weakens || r.ties) && r.out(v) || x.anytime || !x.tracked {
			return loose
		}
	case x.any || (r.weakens && len(x.lentBy) > 0 && r.lent(v, at) && (x.lentBy[0] != at || r.mayRepeat(v, at)) || r.tiesOne && r.lent(v, at)) && r.out(v):
		return one(Scalar)
	case x.loosely:
		return single(r.ask(question{wholeFact, 0, v}).with(Undef))
	case !x.tracked:
		return single(r.elements(r.leads(v, b, at), x.kind, x.key))
	}
	r.marked(v)
	for {
		if r.step() {
			return Type{}
		}
		q := r.version(v, b, at)
		if q.about != entryFact || r.over[b] == none || r.meet(v, b) {
			return r.ask(q)
		}
		b = r.next(v, b)
		at = r.blocks[b].end
	}
}

// meet is whether versions of v meet at block b, or a test says something of it there.
func (r *run) meet(v varID, b blockID) bool {
	x := &r.vars[v]
	if _, ok := slices.BinarySearch(x.meets, b); ok || !x.shared && x.base == 0 {
		return ok
	}
	_, ok := slices.BinarySearch(r.struckAt[r.kindOf(x)], b)
	return ok
}

// kindOf is which of the lists in Program.strikes x has.
func (r *run) kindOf(x *cell) int {
	for k := range r.strikes {
		if x.strikes == &r.strikes[k] {
			return k
		}
	}
	return atAny
}

// marked has v's marks worked out.
func (r *run) marked(v varID) {
	x := &r.vars[v]
	where := func(ids []OpID, proved []blockID) ([]blockID, *marks) {
		var from []blockID
		for _, id := range ids {
			if b := r.ops[id].block; len(from) == 0 || from[len(from)-1] != b {
				from = append(from, b)
			}
		}
		meets := r.meeting(slices.Clone(from), proved)
		return meets, r.mark(append(from, meets...))
	}
	if x.marks == nil {
		x.meets, x.marks = where(x.defs, x.proved)
	}
	if k := r.kindOf(x); (x.shared || x.base != 0) && r.struckBy[k] == nil {
		r.struckAt[k], r.struckBy[k] = where(r.strikes[k], nil)
	}
}

// next is the first block over b, of those that every way to b leads through, in which v may have got a version, or the
// first of them all.
func (r *run) next(v varID, b blockID) blockID {
	x := &r.vars[v]
	to := r.above(x.marks, b)
	if x.shared || x.base != 0 {
		if by := r.above(r.struckBy[r.kindOf(x)], b); r.first[by] > r.first[to] && r.reaches(r.blocks[by].end, v) {
			return by
		}
	}
	return to
}

// version is what made the version of v that block b has before operation at: another operation, or the block's entry.
func (r *run) version(v varID, b blockID, at OpID) question {
	x := &r.vars[v]
	from := r.blocks[b].start
	d := lastIn(x.defs, from, at)
	if x.shared || x.base != 0 {
		if m := lastIn(*x.strikes, max(from, d+1), at); m != none && r.reaches(m, v) {
			return question{struckFact, int32(m), v}
		}
	}
	if d == none {
		return question{entryFact, int32(b), v}
	}
	return question{afterFact, int32(d), v}
}

// origin is the version that gave the scalar v what it has in block b where the next operation is at, seen through the
// copies of it: two variables have the same value where that is the same version. ok is whether it is known.
func (r *run) origin(v varID, b blockID, at OpID) (q question, ok bool) {
	for {
		x := &r.vars[v]
		_, twice := r.twiceIn(v, at)
		if r.step() || twice || x.sigil != '$' || x.base != 0 || x.any || x.loosely || x.anytime || x.group > 0 && r.anytime || r.ties || r.tiesOne {
			return q, false
		}
		r.marked(v)
		if q = r.version(v, b, at); q.about == entryFact {
			if r.over[b] == none || r.meet(v, b) {
				return q, true
			}
			b = r.next(v, b)
			at = r.blocks[b].end
			continue
		}
		op := &r.ops[q.a]
		switch {
		case q.about == struckFact:
			if t, _ := r.hit(OpID(q.a), v); !t.none() {
				return q, true
			}
			at = OpID(q.a)
		case op.copies() == v:
			v, at = op.Args[1].v, OpID(q.a)
		case op.Kind == opMakeContainer && op.Args[0].kind == variable && op.Args[0].v == v:
			if t := r.asIs(op, OpID(q.a)); t.Members&Undef != 0 || t.Members&Blessed != 0 && r.overloads {
				return q, true
			}
			at = OpID(q.a)
		default:
			return q, true
		}
	}
}

// copies is the variable to which op copies the whole value of another, or 0.
func (op *Op) copies() varID {
	if op.Kind == opWrite && op.sure && !op.part && op.Args[0].kind == variable && op.Args[1].kind == variable {
		return op.Args[0].v
	}
	return 0
}

// same is whether the path w at operation atW and v at atV are one place: they start from one value, by one key.
func (r *run) same(w varID, atW OpID, v varID, atV OpID) bool {
	x, y := &r.vars[w], &r.vars[v]
	if w == 0 || v == 0 || x.base == 0 || y.base == 0 || x.kind != y.kind || x.key != y.key || (x.by == 0) != (y.by == 0) {
		return false
	}
	if (x.kind == '[' || x.kind == '{') && x.key == anyKey && x.by == 0 {
		return false
	}
	one := func(w, v varID) bool {
		p, ok := r.origin(w, r.ops[atW].block, atW)
		q, too := r.origin(v, r.ops[atV].block, atV)
		return ok && too && p == q
	}
	return one(x.base, y.base) && (x.by == 0 || one(x.by, y.by))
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
	x := r.scalar(r.result(id))
	if r.inPart(&r.ops[id]) {
		x = x.with(Str)
	}
	return x
}

// inPart is whether op may write a part of a string, which it or a reference names.
func (r *run) inPart(op *Op) bool {
	if op.part {
		return true
	}
	for _, ref := range op.onto.refs {
		to := r.targets(&r.ops[ref], ref)
		for i := range to.len() {
			if r.vars[to.at(i)].part {
				return true
			}
		}
	}
	return false
}

// during is what v is given while s runs, by its operations and by the code that they run.
func (r *run) during(s span, v varID) Type {
	x := &r.vars[v]
	var out value
	for _, d := range x.defs {
		if s.start <= d && d < s.end && r.ops[d].Kind != opFailed {
			out = out.or(r.written(d))
		}
	}
	if x.shared {
		for m := lastIn(*x.strikes, s.start, s.end); m != none && !r.step(); m = lastIn(*x.strikes, s.start, m) {
			t, _ := r.hit(m, v)
			out = out.or(t.value)
		}
	}
	return single(out.or(r.between(r.blocks[r.ops[s.start].block].body, v)))
}

// between is what code that may run between any two operations of b may put in v.
func (r *run) between(b bodyID, v varID) value {
	x := &r.vars[v]
	if !x.anytime {
		return value{}
	}
	out := r.ask(question{othersFact, int32(b), v}).value
	if len(x.lentBy) > 0 {
		out = out.or(r.ask(question{heldFact, int32(anyKey), v}).value)
	}
	if x.sigil == '$' && x.standsFor.some() {
		if by := r.passed(r.standing(v)); by != x.self {
			out = out.or(r.elements(by, '$', 0))
		}
	}
	return out
}

func (r *run) entry(b blockID, v varID) Type {
	x := &r.blocks[b]
	var out Type
	if x.entry {
		out = r.outside(b, v)
	}
	for _, e := range x.preds {
		if !r.taken(e) {
			continue
		}
		t := r.before(e.from, r.blocks[e.from].end, v)
		if e.test != none && slices.Contains(r.tested(&r.ops[e.test], e.test), v) {
			test := &r.ops[e.test]
			runs := r.overloads && r.runsCode(e.test, test)
			switch {
			case runs && (t.list != nil || r.vars[v].base != 0): // which may write it, so nothing is proved
			case runs:
				wrote, _ := r.hit(e.test, v)
				t.value = r.proved(test, e.arm, t.value).or(wrote.value).or(r.between(x.body, v))
			case t.list == nil:
				t.value = r.proved(test, e.arm, t.value).or(r.between(x.body, v)) // which a test proves nothing of
			default:
				t = t.list.keepAt(r.ops[test.Args[0].op].index, test.Keep[e.arm], func(v value) value { return r.left(test, e.arm, v) })
			}
		}
		out = join(out, t)
	}
	return out
}

// outside is what v has where block e is entered from outside, or where a `my` of it did not run: anything it ever has.
// Undef too, unless the variable is there before the body can run, with what it was made with.
func (r *run) outside(e blockID, v varID) Type {
	x := &r.vars[v]
	b := r.blocks[e].body
	if x.base != 0 {
		if x.sigil == '@' {
			return loose
		}
		return single(r.elements(r.leads(v, e, r.blocks[e].start), x.kind, x.key))
	}
	if x.group > 0 {
		if b == 0 && len(r.blocks[e].preds) == 0 && !r.gotos && !r.required { // the first of the program
			return one(Undef)
		}
		return r.callers(v)
	}
	if x.argsOf != none && x.argsOf == b && (e == 0 || r.blocks[e-1].body != b) && len(r.blocks[e].preds) == 0 {
		return r.calledOn(b, r.ask(question{argsFact, int32(b), 0}))
	}
	if x.sigil == '@' {
		return loose
	}
	w := r.ask(question{wholeFact, 0, v}).value
	if x.global {
		if b == 0 && len(r.blocks[e].preds) == 0 && !r.gotos && !slices.ContainsFunc(r.bodies, func(b body) bool { return b.early }) {
			return single(value{Members: Undef}.or(r.ask(question{heldFact, int32(anyKey), v}).value)) // the first of the program
		}
		return single(w.with(Undef))
	}
	if x.field {
		return single(w)
	}
	for ; b != x.body; b = r.bodies[b].parent {
		if r.bodies[b].parent == none {
			return one(Scalar) // not reached: a variable is only seen inside its body
		}
		if r.bodies[b].named {
			return single(w.with(Undef))
		}
		if r.bodies[b].parent == x.body {
			return single(w)
		}
	}
	return single(w.with(Undef))
}

// after is what v has once operation id, which names it, has run.
func (r *run) after(id OpID, v varID) Type {
	op, x := &r.ops[id], &r.vars[v]
	b := r.blocks[op.block].body
	if !r.reached(op.block) {
		return Type{}
	}
	if x.group > 0 {
		return r.group(id, op, v)
	}
	if op.Kind == opFailed {
		return r.failed(op, v)
	}
	names := func(ref OpID) bool { return r.ops[ref].cell == v }
	if op.Kind == opMakeContainer && x.base != 0 && !slices.ContainsFunc(op.onto.refs, names) {
		t := r.asIs(op, id)
		if t.none() {
			return Type{}
		}
		was := r.before(op.block, id, v) // it leads where it did, unless that was undef
		switch {
		case x.sigil == '$' && (t.Members&Undef != 0 || r.runsCode(id, op)):
			return join(was, single(r.pathAfter(id, op, v)))
		case x.sigil == '$' || was.none():
			return was
		case t.Members&Undef == 0 && !r.runsCode(id, op):
			if l := r.arrayAfter(id, op, v); l.list != nil && !l.list.loose { // the undef of the element may be known in was alone so far
				return l
			}
			return was
		}
	}
	switch {
	case x.sigil == '@':
		return r.arrayAfter(id, op, v)
	case x.base != 0:
		return single(r.pathAfter(id, op, v))
	}
	if op.Kind == opDeclare && (x.state || x.before) { // one call finds what the last one wrote, or what a sub did before it
		whole := r.ask(question{wholeFact, 0, v})
		if x.rounds {
			return single(whole.or(r.written(id)))
		}
		return whole
	}
	if i, ok := r.twiceIn(v, id); ok {
		s := r.twice[v][i]
		out := r.ask(question{duringFact, int32(i), v}).value
		for d := lastIn(x.defs, r.blocks[op.block].start, id+1); d >= s.start; d = lastIn(x.defs, r.blocks[op.block].start, d) {
			if r.ops[d].sure && r.ops[d].writes[0] == v { // nothing is left of what it had before the statement
				return single(out)
			}
		}
		return single(out.or(r.before(r.ops[s.start].block, s.start, v).value))
	}
	out := r.written(id)
	if !op.sure || op.writes[0] != v || op.Kind == opMakeContainer && r.runsCode(id, op) {
		out = out.or(r.variable(v, id))
		if x.shared {
			t, _ := r.hit(id, v)
			out = out.or(t.value)
		}
	}
	return single(out.or(r.between(b, v)))
}

// failed is what v has where the operations of op stopped at one that dies: what it had there, and what that one left.
func (r *run) failed(op *Op, v varID) Type {
	x := &r.vars[v]
	var out Type
	last := OpID(none) // the one after it, to which nothing between may have been new
	r.deaths(op, func(d OpID) bool {
		b := r.ops[d].block
		if last == none || r.ops[last].block != b || r.named(v, d, last) {
			if x.sigil == '$' && x.base == 0 {
				out = join(out, single(r.variable(v, d)))
			} else {
				out = join(out, r.before(b, d, v))
			}
		}
		last = d
		if !r.named(v, d, d+1) {
			return true
		}
		switch t, _ := r.hit(d, v); {
		case x.sigil == '@':
			out = loose
		case x.base != 0:
			out = join(out, single(r.elements(r.leads(v, b, d), x.kind, x.key)))
		case lastIn(x.defs, d, d+1) == d:
			out = join(out, r.ask(question{afterFact, int32(d), v}))
		default:
			out = join(out, t)
		}
		return true
	})
	return out
}

// named is whether an operation from from to before to may write v, by its name or another, whatever they turn out to do.
func (r *run) named(v varID, from, to OpID) bool {
	x := &r.vars[v]
	return lastIn(x.defs, from, to) != none || (x.shared || x.base != 0) && lastIn(*x.strikes, from, to) != none
}

// deaths calls each with the operations at which those of op, an opFailed, may stop, from the last on, until it says no.
// What dies in an eval among them stops there, but a jump or a return in it may leave them all.
func (r *run) deaths(op *Op, each func(OpID) bool) {
	for d := OpID(op.Step) - 1; d >= OpID(op.Index); d-- {
		x, leaving := &r.ops[d], op.Name == "leaving"
		if x.Kind == opFailed && !leaving {
			d = OpID(x.Index)
		} else if x.Kind != opFailed && (r.mayDie(d, x) || leaving && x.Name == "leave" && r.reached(x.block)) && !each(d) {
			return
		}
	}
}

// renamed is whether v may be another name for a place, which may be read-only.
func (r *run) renamed(v varID) bool {
	x := &r.vars[v]
	return x.any || x.aliased || x.standsFor.some() || slices.ContainsFunc(x.defs, func(d OpID) bool { return r.ops[d].Kind == opTurn })
}

// mayDie is whether operation id may die, or a handler while it runs.
func (r *run) mayDie(id OpID, op *Op) bool {
	return !op.looks && r.reached(op.block) && (r.anytime || r.strangers || r.opened() || r.diesItself(id, op))
}

// diesItself is whether operation id, which is reached, may die with no handler running. What only copies does not, nor a
// write to a variable by a name that is no other's.
func (r *run) diesItself(id OpID, op *Op) bool {
	leadsThere := func(o Operand, kind Members) bool {
		for _, k := range kinds {
			if kind&k.plain == k.plain && !r.overloads {
				kind |= k.blessed
			}
		}
		return r.scalar(r.typeOf(o, id)).Members&^kind == 0
	}
	switch op.Kind {
	case opArm, opChoice, opList, opTake, opTurns, opDeclare, opReturn, opTook, opPutBack:
		return false
	case opTest:
		return op.Keep[1] == 0 || r.runsCode(id, op)
	case opMade:
		m := op.Type.Members
		if op.Type.list != nil {
			m = op.Type.list.all().Members
		}
		return op.runs != runsNothing || m&^(Undef|Boolean|Str|Void) != 0
	case opNew:
		switch op.Name {
		case "[", "sub":
			return false
		case "{": // which perl may warn of
			t := r.listOf(op.Args[0], id)
			if t.none() {
				return false
			}
			l := t.values()
			for i := 0; i < len(l.at); i += 2 {
				if l.at[i].Members&^Str != 0 {
					return true
				}
			}
			return len(l.at) != l.sure || l.sure%2 != 0 || !l.rest.none()
		}
	case opWrite:
		if op.Args[0].kind == variable {
			return r.renamed(op.Args[0].v) || r.vars[op.Args[0].v].group > 0 // `$1 = 2`
		}
	case opMakeContainer:
		if o := op.Args[0]; o.kind == variable && !r.renamed(o.v) {
			kind := op.Type.Members
			if op.Step == 1 {
				kind |= Undef
			}
			return !leadsThere(o, kind)
		}
	case opPlace:
		if (op.elem == '[' || op.elem == '{') && op.key == anyKey {
			return true
		}
		if op.in != 0 {
			return false
		}
		switch op.elem {
		case '$':
			return !leadsThere(op.Args[0], ScalarRef)
		case '@', '[':
			return !leadsThere(op.Args[0], ArrayRef)
		case '%', '{':
			return !leadsThere(op.Args[0], HashRef)
		}
	case opBuiltin:
		return op.Name != "leave" && op.Name != "defined" && op.Name != "ref" && op.Name != "wantarray"
	}
	return true
}

// arrayAfter is the list of the array v once operation id has run.
func (r *run) arrayAfter(id OpID, op *Op, v varID) Type {
	x := &r.vars[v]
	if from := r.copied(op, v); from != 0 {
		return r.before(op.block, id, from)
	}
	if op.Kind == opDeclare {
		for x.base != 0 {
			x = &r.vars[x.base]
		}
		if x.state || x.before { // one call finds what the last one wrote, or what was written before
			return loose
		}
		return list{}.typ()
	}
	if op.Kind == opNotDone || op.Kind == opTurn {
		return loose
	}
	if !op.writesTo() {
		return loose
	}
	if x.base != 0 && slices.Contains(op.writes, x.base) || x.base != 0 && op.direct && r.ops[op.Args[0].op].cell == x.base {
		if made := op.Args[len(op.Args)-1]; op.Kind == opWrite && op.exact() && made.kind == resultOf && r.ops[made.op].Kind == opNew && r.ops[made.op].Name == "[" {
			return r.typeOf(r.ops[made.op].Args[0], made.op)
		}
		return loose
	}
	return r.listAfter(id, op, v, v)
}

// listAfter is the list of the array v once op, the operation id, has written to it or its elements by the name as.
func (r *run) listAfter(id OpID, op *Op, v, as varID) Type {
	x := &r.vars[v]
	var only *Op
	var ref0 OpID
	for _, ref := range op.onto.refs {
		if t := &r.ops[ref]; t.list == as || t.elem == '@' && t.cell == as {
			if only != nil {
				return loose
			}
			only, ref0 = t, ref
		}
	}
	if only == nil {
		return loose
	}
	was := r.before(op.block, id, v)
	if was.none() {
		return was
	}
	exact := op.direct
	if only.elem == '@' {
		switch {
		case !exact || op.Kind == opWrite:
			if was.list.loose || op.Kind != opWrite {
				return loose
			}
			return was.withAll(r.written(id)) // each of its elements may be written
		case op.Kind == opFill:
			return r.listOf(op.Args[1], id)
		}
		_, after := r.moves(id, op, was)
		return after
	}
	if was.list.loose || op.Kind == opMove || only.index < 0 || only.index >= maxPositions {
		return loose
	}
	x0 := r.written(id)
	switch {
	case v == as && !r.kept(only, ref0, id) || !r.steady(only, ref0, id): // the element may be anywhere by now, or gone
		if only.index >= was.list.sure {
			return loose
		}
		if op.Kind == opMake { // it is there
			return was
		}
		return was.withAll(x0)
	case op.Kind == opMake:
		if x0 = was.list.position(only.index); only.index >= was.list.sure {
			x0 = x0.with(Undef)
		}
	case x.argsOf != none: // another may be the same place
		was = was.withAll(x0)
	}
	put := was.list.put(only.index, x0)
	if !exact || op.Kind == opMakeContainer && !op.sure {
		put = join(was, put)
	}
	return put
}

// unnamed is whether op writes a place that outside code can reach.
func (op *Op) unnamed() bool { return op.onto.other || op.runs == runsPlace }

// exact is whether op writes one place that it names, each time it runs.
func (op *Op) exact() bool {
	return op.direct || op.sure && op.Args[0].kind == variable
}

// pathAfter is what is where the path v leads once operation id has run, which writes that or what it starts from.
func (r *run) pathAfter(id OpID, op *Op, v varID) value {
	x := &r.vars[v]
	if from := r.copied(op, v); from != 0 {
		return r.before(op.block, id, from).value
	}
	for _, ref := range op.onto.refs {
		if r.ops[ref].cell != v {
			continue
		}
		out := r.written(id)
		if op.Kind == opMove {
			out = value{Members: Undef}
		}
		if !r.kept(&r.ops[ref], ref, id) { // it is the name of another place by now
			if now := r.leads(v, op.block, id); x.kind != '$' && !r.mayMeet(r.targets(&r.ops[ref], ref), now) {
				return r.before(op.block, id, v).value
			}
			return out.or(r.elements(r.leads(v, op.block, id+1), x.kind, x.key)).or(r.before(op.block, id, v).value)
		}
		if op.Kind == opMake {
			return r.before(op.block, id, v).value
		}
		if !op.direct || op.Kind == opMakeContainer && !op.sure {
			out = out.or(r.before(op.block, id, v).value)
		}
		return out
	}
	if op.Kind == opDeclare && slices.Contains(op.writes, x.base) && r.vars[x.base].sigil != '$' && !r.vars[x.base].state && !r.vars[x.base].before {
		return value{Members: Undef}
	}
	return r.elements(r.leads(v, op.block, id+1), x.kind, x.key)
}

// copied is the path that has what the path v leads to after op, which copies a variable to what v starts from, or 0.
func (r *run) copied(op *Op, v varID) varID {
	x := &r.vars[v]
	if x.base == 0 || op.copies() != x.base || x.by == x.base {
		return 0
	}
	from := r.paths[path{base: op.Args[1].v, by: x.by, key: x.key, kind: x.kind}]
	if from == 0 || !r.vars[from].tracked {
		return 0
	}
	return from
}

// struck is what v has once operation id has run, which may write it by another name.
func (r *run) struck(id OpID, v varID) Type {
	b := r.ops[id].block
	if !r.reached(b) {
		return Type{}
	}
	if op := &r.ops[id]; op.writesTo() && op.direct && r.vars[v].base != 0 && op.runs == runsNothing {
		ref := op.Args[0].op // the one place that it writes may be v by a name that has the same value
		switch p := &r.ops[ref]; {
		case r.vars[v].sigil == '@' && p.elem == '@' && r.same(p.cell, ref, v, id):
			return r.listAfter(id, op, v, p.cell)
		case r.vars[v].sigil == '@' && p.elem == '[' && r.same(p.list, ref, v, id):
			return r.listAfter(id, op, v, p.list)
		case op.Kind == opWrite && r.same(p.cell, ref, v, id) && r.steady(p, ref, id):
			return single(r.written(id))
		}
	}
	t, done := r.hit(id, v)
	if t.list != nil && t.list.loose {
		return t
	}
	if !done {
		return join(t, r.before(b, id, v))
	}
	// Those before it wrote nothing that t lacks.
	start := r.blocks[b].start
	if d := lastIn(r.vars[v].defs, start, id); d != none {
		return join(t, r.ask(question{afterFact, int32(d), v}))
	}
	return join(t, r.before(b, start, v))
}

// hit is what operation id may put in v without naming it. done is whether that is all that any may.
func (r *run) hit(id OpID, v varID) (t Type, done bool) {
	op, x := &r.ops[id], &r.vars[v]
	if r.step() || op.looks || !r.reached(op.block) {
		return Type{}, false
	}
	b := r.blocks[op.block].body
	if op.Kind == opFailed {
		return r.failed(op, v), false
	}
	if x.base != 0 {
		// Each path asks this of the one below it, and more than once: it is worked out once.
		t := r.ask(question{hitFact, int32(id), v})
		return t, !r.ask(question{allFact, int32(id), v}).none()
	}
	runs := r.runsCode(id, op)
	if x.sigil == '@' {
		if x.argsOf != none {
			if op.Kind == opTook || op.Kind == opPutBack {
				if !slices.ContainsFunc(op.writes, r.given(x.argsOf).has) {
					return Type{}, false
				}
				return loose, true
			}
			if runs || op.Kind != opTurn && (op.runs != runsObject || op.writesTo()) {
				return loose, true
			}
			return Type{}, false
		}
		if runs && x.shared {
			if x.global || x.state || x.foreign || r.out(v) || !r.ask(question{stirredFact, 0, v}).none() {
				return loose, true
			}
			return Type{}, false
		}
		for _, ref := range op.onto.refs {
			if r.mayMeet(r.reaching(op, ref), x.self) {
				return loose, true
			}
		}
		if op.unnamed() && r.out(v) {
			return loose, true
		}
		return Type{}, false
	}
	var out value
	mine := r.passed(r.standing(v))
	if runs {
		by := nowhere
		if op.Kind == opCall && !x.anytime {
			by = r.ranBy(id, op)
		}
		if !by.has(0) {
			out = r.others(b, v, by).value
		} else {
			out = r.ask(question{othersFact, int32(b), v}).value
		}
		if r.lent(v, id) {
			out = out.or(r.ask(question{heldFact, int32(anyKey), v}).value)
		}
		if mine != x.self {
			out = out.or(r.elements(mine, '$', 0))
		}
		return single(out), by.has(0)
	}
	if op.unnamed() && r.lent(v, id) && (mine.has(0) || r.out(v)) {
		return one(Scalar), r.out(v) // what the others wrote there is out too, or else it is to be told
	}
	there := r.lent(v, id) || mine != x.self // whether anything can lead to it by now
	for _, ref := range op.onto.refs {
		if op.Kind == opMove && op.Name == "push" { // which leaves the elements that are there
			break
		}
		if to := r.reaching(op, ref); there && r.mayMeet(to, mine) {
			out = out.or(r.stored(id, op))
		}
	}
	for _, ref := range op.onto.taken {
		if meets(r.takenFrom(ref), mine) {
			out = out.or(r.stored(id, op))
		}
	}
	if mine != x.self {
		for _, w := range op.writes {
			if op.Kind != opTurn && op.Kind != opDeclare && w != v && mine.has(w) {
				out = out.or(r.written(id))
			}
		}
	}
	return single(out), false
}

// reaching is the places that op may write where it writes to the pick ref. One that makes or moves elements, or puts others in
// their place, writes to no other name of them.
func (r *run) reaching(op *Op, ref OpID) places {
	to := r.targets(&r.ops[ref], ref)
	if op.Kind == opFill || op.Kind == opMove || op.Kind == opMake {
		return to
	}
	return r.passed(to)
}

// mayMeet is whether one of the places a may be one of b: the same, or outside code reaches both.
func (r *run) mayMeet(a, b places) bool {
	return meets(a, b) || a.has(0) && r.anyOut(b) || b.has(0) && r.anyOut(a)
}

func (r *run) anyOut(to places) bool {
	for i := range to.len() {
		if r.out(to.at(i)) {
			return true
		}
	}
	return false
}

// stored is what op puts in an element that it writes: any value of a list.
func (r *run) stored(id OpID, op *Op) value {
	if op.Kind == opMake {
		return value{Members: Undef}
	}
	if op.Kind == opFill || op.Kind == opMove {
		out := value{Members: Undef}
		for _, a := range op.Args[1:] {
			if l := r.listOf(a, id); !l.none() {
				out = out.or(l.values().all())
			}
		}
		return out
	}
	return r.written(id)
}

func (r *run) hitPath(id OpID, op *Op, v varID) (Type, bool) {
	x := &r.vars[v]
	all := func() (Type, bool) {
		if x.sigil == '@' {
			return loose, true
		}
		return single(r.elements(r.leads(v, op.block, id+1), x.kind, x.key)), true
	}
	if r.runsCode(id, op) {
		if x.shared {
			return all()
		}
		return Type{}, false
	}
	if base := &r.vars[x.base]; (base.shared || base.base != 0) && base.sigil == '$' {
		if t, _ := r.hit(id, x.base); !t.none() {
			return all()
		}
	}
	mine := r.leads(v, op.block, id)
	if op.unnamed() && x.shared || r.oneTwice(mine) {
		return all()
	}
	var out value
	names := mine
	if x.kind != '@' && x.kind != '%' {
		names = r.passed(mine)
	}
	for _, ref := range op.onto.refs {
		t := &r.ops[ref]
		if t.cell == v {
			continue // it names it
		}
		to := r.targets(t, ref)
		if more := r.reaching(op, ref).minus(to); more != "" && x.kind != '$' && r.mayMeet(more, r.passed(mine)) { // by an element of another kind
			if x.sigil == '@' {
				return all()
			}
			out = out.or(r.stored(id, op))
		}
		switch {
		case x.kind == '$' || t.elem == '$':
			to = r.reaching(op, ref)
		case (t.elem == '[' || t.elem == '@') != (x.kind == '[' || x.kind == '@'):
			continue
		case t.elem == x.kind && t.key != anyKey && x.key != anyKey && t.key != x.key && !r.oneTwice(mine):
			continue
		}
		if !r.mayMeet(to, names) {
			continue
		}
		if x.sigil == '@' || op.Kind == opFill || op.Kind == opMove && t.elem != '{' || to.has(0) { // that may be a `$#a`
			return all()
		}
		if op.Kind == opMove {
			out = out.with(Undef)
			continue
		}
		out = out.or(r.stored(id, op))
	}
	for _, ref := range op.onto.taken {
		if meets(r.takenFrom(ref), mine) {
			return all()
		}
	}
	if op.Kind != opTurn && op.Kind != opDeclare {
		for _, w := range op.writes {
			if names.has(w) && r.vars[w].sigil == '$' {
				out = out.or(r.written(id))
			}
		}
	}
	return single(out), false
}

// oneTwice is whether to has something two elements of which may be one place, by a refalias of an element.
func (r *run) oneTwice(to places) bool {
	for i := range to.len() {
		x := &r.vars[to.at(i)]
		for _, ref := range x.renamed {
			of := r.targets(&r.ops[ref], ref)
			for j := range of.len() {
				if r.vars[of.at(j)].sigil != '$' {
					return true
				}
			}
		}
	}
	return false
}

// runsCode is whether op runs code that is not its own.
func (r *run) runsCode(id OpID, op *Op) bool {
	if r.back != nil {
		defer r.back.whole()()
	}
	if op.runs != runsObject {
		return op.runs == runsAny
	}
	object := Blessed
	if r.overloads && !r.ask(question{loadFact, int32(id), 0}).none() {
		return true
	}
	if r.overloads || !r.strangers { // but for the code in a pattern
		object = Regex
	}
	for _, a := range op.Args {
		t := r.typeOf(a, id)
		if t.Members&object != 0 || t.list != nil && t.list.all().Members&object != 0 {
			return true
		}
	}
	return false
}

// ran is the subs that run while body b does, or anywhere where it may be any code.
func (r *run) ran(b bodyID) value {
	var to places
	for _, id := range r.bodies[b].runs {
		if to = to.and(r.ranBy(id, &r.ops[id])); to.has(0) || to.len() > maxPlaces {
			return value{Members: CodeRef, to: nowhere}
		}
	}
	if to == "" {
		return value{}
	}
	return value{Members: CodeRef, to: to}
}

// ranBy is the subs that run while operation id does, which runs code.
func (r *run) ranBy(id OpID, op *Op) places {
	if !r.reached(op.block) || !r.runsCode(id, op) {
		return ""
	}
	if r.anytime {
		return nowhere
	}
	var out places
	var codes []value
	switch {
	case op.Kind == opCall:
		all, _, handle := r.callees(id, op)
		if handle && op.declares != nil && r.tied {
			return nowhere
		}
		for _, c := range all {
			codes = append(codes, c.code)
		}
		if r.overloads {
			codes = append(codes, r.ask(question{loadFact, int32(id), 0}).value)
		}
	case op.runs == runsObject && r.overloads:
		if slices.ContainsFunc(op.Args, func(a Operand) bool {
			t := r.typeOf(a, id)
			return t.Members&Regex != 0 || t.list != nil && t.list.all().Members&Regex != 0
		}) {
			return nowhere
		}
		codes = append(codes, r.ask(question{loadFact, int32(id), 0}).value)
	default:
		return nowhere
	}
	for _, code := range codes {
		bodies, other := r.bodiesOf(code)
		if other {
			return nowhere
		}
		for _, b := range bodies {
			out = out.and(placeOf(r.bodies[b].code)).and(r.ask(question{ranFact, int32(b), 0}).to)
		}
	}
	return out
}

// others is what may be written to v by the subs by while b's own code runs: by every body but b where that is anywhere,
// and by b too where it is not the body that made v, since another call of it may run.
func (r *run) others(b bodyID, v varID, by places) Type {
	x := &r.vars[v]
	var out value
	for _, d := range x.defs {
		if w := r.blocks[r.ops[d].block].body; r.ops[d].Kind != opFailed && (w != b || b != x.body) && (by.has(0) || by.has(r.bodies[w].code)) {
			out = out.or(r.written(d))
		}
	}
	return single(r.settled(out))
}

// scalar is t as the value of one scalar.
func (r *run) scalar(t Type) value {
	if t.list != nil {
		return t.list.last()
	}
	if t.Members == Void {
		return value{Members: Undef}
	}
	return t.of(t.Members &^ Void)
}
