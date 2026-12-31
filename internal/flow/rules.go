// ABOUTME: One rule to a kind of operation: the type of its result, from the types of its operands.
// ABOUTME: A rule must never give less where an operand has more, or the order of the loop would show in the types.

package flow

import (
	"math"
	"math/bits"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

var rules [opAsk + 1]func(*run, OpID, *Op) Type

func init() { // the rules read the table through run
	rules = [...]func(*run, OpID, *Op) Type{
		opNotDone:       notDone,
		opCall:          call,
		opMade:          made,
		opDeclare:       func(_ *run, _ OpID, op *Op) Type { return op.Type },
		opPlace:         place,
		opOperator:      operated,
		opBuiltin:       builtin,
		opList:          inOrder,
		opTake:          take,
		opTurn:          turn,
		opArm:           arm,
		opChoice:        choice,
		opWrite:         write,
		opFill:          fill,
		opMove:          move,
		opMake:          makeElement,
		opNew:           makeNew,
		opReturn:        giveBack,
		opFailed:        passes,
		opMakeContainer: makeContainer,
		opTest:          passes,
		opTurns:         passes,
		opTook:          setGroups,
		opPutBack:       setGroups,
		opAsk:           asked,
	}
}

// made is a value the source gives by itself.
func made(r *run, id OpID, op *Op) Type {
	if op.loses {
		r.lose(id, op)
	}
	if op.Name == "defined *{}" && r.scalar(r.typeOf(op.Args[0], id)).Members&^(Undef|Ref|Glob) != 0 { // by a name, which nothing may have; it dies of an undef
		return one(Undef | Glob)
	}
	if op.Type.list == nil {
		return single(r.shared(op.Type.value))
	}
	l := list{sure: op.Type.list.sure, rest: r.shared(op.Type.list.rest)}
	for _, v := range op.Type.list.at {
		l.at = append(l.at, r.shared(v))
	}
	return Type{list: &l}
}

// shared is v, a reference that was just made, as it is when others that lead to the same place have done what they do:
// that may be blessed, or tied.
func (r *run) shared(v value) value {
	if r.reblesses && v.Members&Regex != 0 && v.Members&^Ref == 0 {
		v = v.with(Blessed)
	}
	if v.Members&^Ref != 0 || v.Members&leading == 0 {
		return v
	}
	return r.asBlessed(v, r.blesses(0, v))
}

// blessed notes that p may be of the class that by says, or of any, by what runs now: that is one bless alone, where by leads
// to its site. again is 1 where a test of it may have come before, and else 0.
func (r *run) blessed(again int32, p varID, by value) {
	by.Members = Blessed
	for a := range again + 1 {
		r.give(question{blessedFact, a, p}, single(r.settled(by)))
	}
}

// blesses is an object of each class that something blesses into what v leads to, or with again, that something does which
// a test of it may have come before.
func (r *run) blesses(again int32, v value) (as value) {
	to := v.to
	if v.anywhere() {
		if to = to.and(nowhere); again == 0 {
			return value{Members: Blessed}
		}
	}
	for i := range to.len() {
		p := to.at(i)
		as = as.or(r.ask(question{blessedFact, again, p}).value)
		if p == 0 || r.out(p) {
			if as = as.or(r.ask(question{blessedFact, again, 0}).value); r.strangers {
				as = as.with(Blessed)
			}
		}
	}
	return as
}

// proved is what the test op leaves of v on its way arm, with what it is once another reference to the same place has it
// blessed: that is no write to what was tested.
func (r *run) proved(op *Op, arm uint8, v value) value {
	v = r.left(op, arm, v)
	if op.Keep[arm]&Blessed == Blessed || v.Members&leading == 0 {
		return v
	}
	return r.asBlessed(v, r.blesses(1, v))
}

// asBlessed is v with what its references are if they may be blessed as an object as is, or tied.
func (r *run) asBlessed(v, as value) value {
	if r.ties && (v.Members&ArrayRef != 0 || v.Members&HashRef != 0) {
		return v.or(value{Members: Ref, to: v.to})
	}
	if as.none() {
		return v
	}
	var m Members
	for _, k := range kinds {
		if v.Members&k.plain == k.plain {
			m |= k.blessed
		}
	}
	if m == 0 {
		return v
	}
	return v.or(value{Members: m, to: v.to, is: as.is})
}

// makeNew is a reference to a new array, hash or sub, or, for `\`, to what its operand names.
func makeNew(r *run, id OpID, op *Op) Type {
	v := value{Members: op.Type.Members, to: r.vars[op.site].self}
	if op.Type.list != nil {
		v.Members = op.Type.list.rest.Members
	}
	switch op.Name {
	case "[", "{":
		if t := r.listOf(op.Args[0], id); t.none() {
			return t
		}
		r.fill(v.to, id, 0, op.Args[0])
	case "\\":
		t := r.typeOf(op.Args[0], id)
		if t.none() {
			return t
		}
		to := r.placesOf(r.operand(op.Args[0]))
		if a := op.Args[0]; a.kind == literal || a.kind == resultOf && r.ops[a.op].Kind != opPlace { // or one to a value
			r.put(op.site, anyKey, t.values().all())
			v.to = v.to.and(to)
		} else if v.to = to; to == "" { // it dies
			return Type{}
		}
		if v.Members&ScalarRef != 0 && v.anywhere() { // `\${qr/a/}` is the pattern again
			v.Members |= Regex
		}
	case "object":
		v.is = placeOf(op.pkg)
	case "\\&":
		x := r.arg(op, id, 0)
		if x.none() {
			return Type{}
		}
		if v.to = x.to; x.anywhere() || x.Members&^CodeRef != 0 {
			v.to = v.to.and(nowhere)
		}
	}
	v = r.shared(v)
	if op.Type.list != nil {
		return anyOf(v)
	}
	return single(v)
}

func notDone(r *run, id OpID, op *Op) Type {
	r.lose(id, op)
	return notKnown(r, id, op)
}

// call is what the subs that a call may run give. Each hears of its arguments, and one that is not known gets them.
func call(r *run, id OpID, op *Op) Type {
	args := op.Args
	all, out, handle := r.callees(id, op)
	if len(all) == 0 && out.none() && !handle {
		return Type{}
	}
	if op.code == 0 && op.Index == 1 {
		args = args[1:]
	}
	given := make([]Type, len(args))
	var to places
	for i, a := range args {
		if given[i] = r.typeOf(a, id); given[i].none() {
			return Type{}
		}
		r.makes(r.operand(a))
		for _, ref := range r.operand(a).refs { // perl takes a missing `$a[-2]` for the element before it, and drops that
			if p := &r.ops[ref]; p.elem == '[' && p.index < 0 && p.index != noIndex && r.arg(op, id, i+len(op.Args)-len(args)).Members&Undef != 0 {
				for to, j := r.targets(p, ref), 0; j < to.len(); j++ {
					r.give(question{stirredFact, 0, to.at(j)}, one(Void))
				}
			}
		}
		if s := r.operand(a); len(s.vars) > 0 || len(s.refs) > 0 || len(s.taken) > 0 || s.other {
			to = to.and(r.passed(r.placesOf(s)))
			if s.part {
				r.putAll(r.placesOf(s), anyKey, value{Members: Str})
			}
		}
	}
	list := inARow(given...)
	if handle {
		out = join(out, r.ofHandle(op, args, given))
	}
	asked := wanted(op.Context)
	if op.Step == 1 {
		asked |= r.wantedAt(op.block)
	}
	for _, c := range all {
		out = join(out, r.calls(id, op, c, args, list, to, asked))
	}
	if op.method && !op.Type.none() {
		out = op.Type
	}
	if !slices.ContainsFunc(all, func(c callee) bool { _, other := r.bodiesOf(c.code); return other }) {
		return out
	}
	r.leakAll(list)
	r.leak(value{to: to})
	if op.Name == "~~" {
		r.leak(r.arg(op, id, 0))
	}
	r.openUp()
	r.blessed(1, 0, value{})
	if op.Type.none() && !op.method {
		return join(out, r.declared(op, given))
	} else if op.Type.none() {
		return join(out, notKnown(r, id, op))
	}
	return join(out, op.Type)
}

// gift is a call of the subs that a value leads to, and handed what it gave them.
type gift struct {
	id       OpID
	arg      int // the operand whose overload it is, plus one
	code     places
	compares comparing
}

type handed struct {
	bodies []bodyID // more where an overload of the code turns up
	list   Type
	to     places
	asked  Members
}

// calls is what the subs that c may be give op, a call with args, which are list and stand for the places to, where
// `wantarray` says asked.
func (r *run) calls(id OpID, op *Op, c callee, args []Operand, list Type, to places, asked Members) (out Type) {
	bodies, other := r.bodiesOf(c.code)
	if op.method && !c.on.none() && r.back == nil { // which is one value
		l := *list.list
		l.at = slices.Clone(l.at)
		l.at[0] = c.on
		list = l.typ()
	}
	if op.shares != 0 { // what a sub puts in the @_ it was handed on is in that of its caller
		for _, b := range bodies {
			if v := r.bodies[b].args; v != 0 {
				held := r.ask(question{heldFact, int32(allKeys), v}).value
				r.put(op.shares, allKeys, held)
			}
		}
		if other {
			r.put(op.shares, allKeys, value{Members: Scalar})
		}
	}
	unknown := false
	if op.code != 0 && r.vars[op.code].proto && !op.shaped && (len(op.Args) == 0 || slices.ContainsFunc(op.Args, func(a Operand) bool { return a.kind != literal })) { // it may be given references, or counts
		r.leakAll(list)
		r.leak(value{to: to})
		list, to, unknown = anyList, to.and(nowhere), true
	}
	if other {
		r.leak(c.code)
	}
	call, now := gift{id, op.Step, c.code.to, op.compares}, handed{bodies, r.settledList(list), to, asked}
	last := r.gave[call]
	news := r.back != nil || !slices.Equal(last.bodies, bodies) || !same(last.list, now.list) || last.to != to || last.asked != asked
	if r.back == nil {
		r.gave[call] = now // what is not news they have
	}
	ctx, on := op.Context, list.values().position(0)
	if ctx == VoidContext {
		ctx = ScalarContext
	}
	for _, b := range bodies {
		if by := r.bodies[b].compares; op.compares != 0 && by != 0 && by != op.compares {
			out = join(out, one(Scalar)) // the sort calls it the other way, and goes on
			continue
		}
		if news {
			r.give(question{argsFact, int32(b), 0}, now.list)
			r.give(question{wantedFact, int32(b), 0}, one(asked))
			if to != "" {
				r.give(question{givenFact, int32(b), 0}, single(value{Members: ScalarRef, to: to}))
			}
		}
		if x := &r.bodies[b]; x.byName != 0 {
			var named []keyID
			ok := unknown
			if !unknown {
				named, ok = r.fill(r.vars[x.byName].self, id, x.before, args...)
			} else {
				r.put(x.byName, anyKey, list.values().all())
			}
			for _, key := range x.names {
				if ok && !slices.Contains(named, key) {
					r.give(question{missedFact, int32(key), x.byName}, one(Void))
				}
			}
		}
		if len(bodies) <= maxPlaces || op.compares != 0 {
			out = join(out, r.ofCall(r.ask(question{returnFact, int32(b), varID(ctx)}), b, on))
		}
	}
	if len(bodies) > maxPlaces && op.compares == 0 {
		out = r.anyOf(bodies, ctx, on)
	}
	return out
}

// called is subs that are called on a value of which only the classes say something.
type called struct {
	bodies []bodyID
	on     value
}

// setOf tells one of run.sets from the others: by where its bodies stand in run.codes, which has them once.
type setOf struct {
	bodies  *bodyID
	Members // whether the value names a class or is a number
	is      places
}

// anyOf is what any of bodies, which are many, gives where it is called on that value. Where a class that is not known has a
// method that each class of the file has, each of these methods may make such a call: what they all give is joined once and
// not by each.
func (r *run) anyOf(bodies []bodyID, ctx Context, on value) Type {
	key := setOf{&bodies[0], on.Members & (asNames | asNumbers), on.is}
	at, ok := r.setAt[key]
	if !ok {
		at = int32(len(r.sets))
		r.setAt[key], r.sets = at, append(r.sets, called{bodies, on})
	}
	return r.ask(question{anyOfFact, at, varID(ctx)})
}

// giveBack has the sub that op leaves give op's operands, for the contexts that it says.
func giveBack(r *run, id OpID, op *Op) Type {
	body := int32(op.Index)
	t := r.typeOf(op.Args[0], id)
	if t.none() {
		return Type{}
	}
	asked := r.wantedAt(op.block)
	if r.blocks[op.block].body != bodyID(body) { // of a constant, which was worked out before anyone asked
		asked = Boolean | Undef
	}
	if op.Context != ScalarContext && asked&True != 0 {
		r.give(question{returnFact, body, varID(ListContext)}, t.values().typ())
	}
	if op.Context != ListContext && asked&(False|Undef) != 0 {
		r.give(question{returnFact, body, varID(ScalarContext)}, single(r.scalar(t)))
	}
	return one(Void)
}

// write is what op writes, and puts it in each place that has no name of its own there.
func write(r *run, id OpID, op *Op) Type {
	x := r.arg(op, id, 1)
	if op.Index > 0 {
		x = r.readAs(op.Args[0].v, x)
	}
	return single(r.store(id, op, x))
}

func (r *run) store(id OpID, op *Op, x value) value {
	if x.none() {
		return x
	}
	if r.inPart(op) {
		x = x.with(Str)
	}
	if op.looks { // a question changes nothing
		return x
	}
	if op.onto.other || op.onto.glob || slices.ContainsFunc(op.writes, func(v varID) bool { return r.vars[v].any }) { // or a STORE gets it
		r.leak(x)
	}
	for _, ref := range op.onto.taken {
		r.putAll(r.takenFrom(ref), anyKey, x)
	}
	for _, ref := range op.onto.refs {
		p := &r.ops[ref]
		if r.typeOf(Operand{kind: resultOf, op: ref}, ref).none() {
			continue
		}
		to := r.targets(p, ref)
		r.putAll(to, p.key, x)
		if more := r.passed(to); more != to {
			r.putAll(more, anyKey, x)
		}
		if p.elem == '[' && p.index != 0 && (op.Kind != opMakeContainer || op.Step != 0) { // it may leave a hole
			if t := r.listAt(p, id); !t.none() && (t.list.loose || p.index == noIndex || p.index < 0 && t.list.sure == 0 || p.index > t.list.sure) {
				r.putAll(to, p.key, value{Members: Undef})
			}
		}
	}
	return x
}

// listAt is the list of the array that p is an element of when operation at runs.
func (r *run) listAt(p *Op, at OpID) Type {
	if p.list == 0 {
		return loose
	}
	return r.before(r.ops[at].block, at, p.list)
}

func fill(r *run, id OpID, op *Op) Type {
	t := r.listOf(op.Args[1], id)
	if t.none() {
		return t
	}
	if op.onto.other || op.onto.glob {
		r.leakAll(t)
	}
	for _, ref := range op.onto.refs {
		r.fill(r.targets(&r.ops[ref], ref), id, 0, op.Args[1])
	}
	return t
}

// move is what a builtin that moves the elements of an array or a hash gives.
func move(r *run, id OpID, op *Op) Type {
	was := loose
	if len(op.onto.refs) == 1 && op.direct {
		if p := &r.ops[op.onto.refs[0]]; p.elem == '@' && p.cell != 0 {
			was = r.before(op.block, id, p.cell)
		} else if p.elem == '[' || p.elem == '{' { // delete $h{a}
			t := r.typeOf(op.Args[0], id)
			r.makes(op.onto)
			if t.none() {
				return t
			}
			if t.list != nil && op.Context == ListContext {
				return t.withAll(value{Members: Undef})
			}
			return single(r.scalar(t).with(Undef))
		}
	}
	if was.none() {
		return was
	}
	t, _ := r.moves(id, op, was)
	if t.none() {
		return t
	}
	if len(op.Args) > 1 {
		x := r.stored(id, op)
		if op.Name == "push" || op.Name == "unshift" {
			x = value{}
			for _, a := range op.Args[1:] {
				x = x.or(r.listOf(a, id).list.all())
			}
		}
		if op.onto.other {
			r.leak(x)
		}
		for _, ref := range op.onto.refs {
			r.putAll(r.targets(&r.ops[ref], ref), anyKey, x)
		}
	} else if op.Name == "$#" || op.Name == "delete" {
		for _, ref := range op.onto.refs {
			r.putAll(r.targets(&r.ops[ref], ref), anyKey, value{Members: Undef})
		}
	}
	if op.onto.other && op.Name != "$#" {
		return notKnown(r, id, op)
	}
	return t
}

func makeElement(r *run, _ OpID, op *Op) Type {
	r.makes(op.onto)
	return one(Undef)
}

// kinds is each kind of plain reference, and what `bless` makes of it.
var kinds = [...]struct{ plain, blessed Members }{
	{ArrayRef, BlessedArray}, {HashRef, BlessedHash}, {CodeRef, BlessedCode}, {GlobRef, BlessedGlob}, {ScalarRef, BlessedScalar},
}

// place is what a place that was picked has.
func place(r *run, id OpID, op *Op) Type {
	switch {
	case op.elem == 0:
		return notKnown(r, id, op)
	case op.in == 0:
		if x := r.arg(op, id, 0); x.none() {
			return Type{}
		}
	}
	if op.elem == '{' && r.tied && r.tiedAmong(r.targets(op, id)) { // a FETCH gets the key
		for _, a := range op.Args {
			r.leakAll(r.typeOf(a, id))
		}
	}
	t := r.picked(op, id, id)
	if op.Context == ListContext && t.list == nil && !t.none() { // a slice
		t = anyOf(t.value)
	}
	return t
}

// arg is what operand i of op is as one scalar.
func (r *run) arg(op *Op, id OpID, i int) value { return r.scalar(r.typeOf(op.Args[i], id)) }

// notKnown is the widest type.
func notKnown(_ *run, _ OpID, op *Op) Type {
	if op.Context == ListContext {
		return anyList
	}
	return one(Scalar)
}

// setGroups is what another name for a group has from then on.
func setGroups(_ *run, _ OpID, _ *Op) Type { return one(maybeText) }

// passes is for an operation whose result nobody reads.
func passes(_ *run, _ OpID, _ *Op) Type { return one(Void) }

func asked(r *run, id OpID, op *Op) Type {
	if op.Context == ListContext {
		return inOrder(r, id, op)
	}
	return single(r.arg(op, id, 0))
}

func inOrder(r *run, id OpID, op *Op) Type {
	parts := make([]Type, len(op.Args))
	for i, a := range op.Args {
		parts[i] = r.typeOf(a, id)
	}
	return inARow(parts...)
}

func take(r *run, id OpID, op *Op) Type {
	t := r.typeOf(op.Args[0], id)
	if t.none() {
		return t
	}
	if op.in != 0 { // what is given by a name
		v := r.holds(op.in, op.key)
		if !r.called(r.blocks[op.block].body) { // others may give it anything as well
			v = v.with(Scalar)
		}
		return single(v)
	}
	l := t.values()
	switch {
	case op.Context == ListContext: // all from there on, or some of them
		if op.Step == 2 {
			return anyOf(list{at: l.at[min(op.Index, len(l.at)):], rest: l.rest}.all())
		}
		l.at, l.sure = l.at[min(op.Index, len(l.at)):], max(0, l.sure-op.Index)
		return l.typ()
	case op.Step == 2: // any of those from there on
		l.at = l.at[min(op.Index, len(l.at)):]
		return single(l.all())
	case op.Step == 1: // it is there
		return single(l.position(op.Index))
	}
	return single(r.pick(l, op.Index, l.take(op.Index)))
}

// turn is what variable op.Index of op.Step has in any turn over the list of op's operands. The variables among them are
// read as the turn starts.
func turn(r *run, id OpID, op *Op) Type {
	t := inOrder(r, id, op)
	if t.none() {
		return t
	}
	l := t.values()
	var out value
	for i := 0; i < len(l.at); i += op.Step {
		if op.Index == 0 { // the turn is there only if its first value is
			out = out.or(l.at[i])
		} else {
			out = out.or(l.take(i + op.Index))
		}
	}
	if !l.rest.none() {
		out = out.or(l.rest)
		if op.Index > 0 {
			out = out.with(Undef)
		}
	}
	return single(out)
}

func arm(r *run, id OpID, op *Op) Type {
	t := r.typeOf(op.Args[0], id)
	if a := op.Args[0]; r.anytime && (a.kind == variable && (r.vars[a.v].any || r.vars[a.v].tied) || a.kind == resultOf && r.ops[a.op].Kind == opPlace) {
		return t // it may be tied, and is read once more after the test
	}
	if op.Context == ListContext || t.none() {
		if t.list == nil {
			t.value = t.keep(op.Keep[0])
		}
		return t
	}
	v := r.scalar(t).keep(op.Keep[0])
	if test := OpID(op.Index - 1); r.overloads && test >= 0 && r.runsCode(test, &r.ops[test]) {
		if op.Args[0].kind != variable {
			return t
		}
		wrote, _ := r.hit(test, op.Args[0].v)
		v = v.or(wrote.value)
	}
	return single(v)
}

func choice(r *run, id OpID, op *Op) Type {
	var t Type
	for _, a := range op.Args {
		t = join(t, r.typeOf(a, id))
	}
	return t
}

func makeContainer(r *run, id OpID, op *Op) Type {
	v := r.arg(op, id, 0)
	if v.none() {
		return Type{}
	}
	if v.Members&Undef != 0 {
		if r.vars[op.site].sigil == '$' {
			r.put(op.site, anyKey, value{Members: Undef})
		}
		v = v.of(v.Members &^ Undef).or(r.shared(value{Members: op.Type.Members, to: r.vars[op.site].self}))
	}
	return single(r.store(id, op, v))
}

// What each test lets through, first where it holds. An object may say anything of its truth.
var (
	truth     = [2]Members{^(Undef | False | emptyLeaf), ^(True | Ref | strLeaf | numericLeaf) | Blessed} // "0" is an Int
	isDefined = [2]Members{^Undef, Undef}
	isRef     = [2]Members{Ref, ^Ref | Blessed} // `ref` gives a class, and "0" is false
	// isNumber is what looks_like_number proves, and a pattern that only a number matches. A string stays one, and converts
	// without a warning.
	isNumber  = [2]Members{^(Undef | False | dirty | Glob | refLeaf | ScalarRef | ArrayRef | HashRef | CodeRef), ^(Num | Inf | NaN)}
	isObject  = [2]Members{Blessed, ^Regex}
	isBoolean = [2]Members{Boolean, ^Boolean}
)

// isKind is what `reftype($x) eq NAME` and, where a class may have the name too, `ref $x eq NAME` let through. What
// refLeaf stands for may be tied, so it stays.
func isKind(name string, class bool) ([2]Members, bool) {
	k, ok := map[string][2]Members{
		"ARRAY": {ArrayRef, BlessedArray}, "HASH": {HashRef, BlessedHash}, "CODE": {CodeRef, BlessedCode},
	}[name]
	if class {
		return [2]Members{k[0] | Blessed&^Regex | refLeaf, ^Members(0)}, ok
	}
	return [2]Members{k[0] | k[1] | refLeaf | blessedLeaf, ^(k[0] | k[1])}, ok
}

// isPerlsKind is whether `ref` gives name for a reference that is no object. An object made of such a thing is a name's too.
func isPerlsKind(name string) bool {
	return slices.Contains([]string{"ARRAY", "HASH", "CODE", "SCALAR", "REF", "LVALUE", "VSTRING", "GLOB", "FORMAT", "IO", "OBJECT", "Regexp"}, name)
}

// asNumber is what m's values are as numbers, and object is whether one may be an object with an overload.
func asNumber(m Members) (n Members, object bool) {
	n = m & (intLeaf | numLeaf | Inf | NaN)
	if m&(Undef|Boolean|Glob|Ref) != 0 {
		n |= Int
	}
	if m&(dirty|numericLeaf|DualVar) != 0 {
		n |= Num | Inf | NaN
	}
	return whole(n), m&Blessed != 0
}

// anyObject is whether an operand of op may be an object.
func (r *run) anyObject(id OpID, op *Op) bool {
	if r.back != nil {
		defer r.back.whole()()
	}
	for i := range op.Args {
		if r.arg(op, id, i).Members&Blessed != 0 {
			return true
		}
	}
	return false
}

// overloaded is what an operator may give besides its own result where an operand is an object. One whose class is not
// known is taken to keep to what its operator promises, own, or to give an object. What those of the file give is said by
// overload.
func (r *run) overloaded(m, own Members) Members {
	switch {
	case m&Blessed == 0, m&blessedLeaf == 0:
		return 0
	}
	return own | Blessed
}

func operator(r *run, id OpID, op *Op) (out Type) {
	var x, y Members
	x = r.arg(op, id, 0).Members
	if len(op.Args) == 2 {
		y = r.arg(op, id, 1).Members
		if y == 0 {
			return Type{}
		}
	}
	if x == 0 {
		return Type{}
	}
	if r.overloads && r.anyObject(id, op) && !strings.HasPrefix(op.Name, "old") { // which copies the reference
		given, as, plain := r.overload(id, op)
		if !plain {
			return given
		}
		if x = as[0]; len(as) == 2 {
			y = as[1]
		}
		if x == 0 || len(as) == 2 && y == 0 { // the conversion has given nothing yet
			return given
		}
		defer func() { out = join(out, given) }()
	}
	switch op.Name {
	case "!", "not":
		return one(negated(x))
	case "xor", "^^", "isa":
		return one(Boolean)
	case "~~":
		return one(Boolean | r.overloaded(x|y, 0))
	case "==", "!=", "<", ">", "<=", ">=", "eq", "ne", "lt", "gt", "le", "ge":
		return one(Boolean | r.overloaded(x|y, Int))
	case "<=>":
		return one(Int | Undef | r.overloaded(x|y, 0))
	case "cmp":
		return one(Int | r.overloaded(x|y, 0))
	case ".", "x", "|.", "&.", "^.", "~.":
		return one(Str | r.overloaded(x|y, 0))
	case "text": // one value in quotes is made a string, whatever its class says of `.`
		if r.typeOf(op.Args[0], id).list != nil { // of a list all are joined
			return one(Str)
		}
		return one(asText(x))
	case "|", "&", "^", "~", "<<", ">>":
		if op.Index != 0 { // no `bitwise` feature: two strings give a string
			return one(Str | r.overloaded(x|y, 0))
		}
		return one(Int | r.overloaded(x|y, 0))
	}
	switch op.Name {
	case "integer neg": // -"abc" is "-abc" there too
		return one(Int | arithmetic("neg", x, 0, 0) | r.overloaded(x, 0))
	case "integer +", "integer -", "integer *", "integer /", "integer %":
		return one(Int | r.overloaded(x|y, 0))
	case "integer <=>":
		return one(Int | r.overloaded(x|y, Undef))
	case "++", "--":
		return one(stepped(x, op.Name, "prefix") | r.overloaded(x, 0))
	case "old++", "old--": // what `$x++` hands on: a copy
		return single(r.arg(op, id, 0).of(stepped(x, op.Name[len("old"):], "postfix")))
	}
	a, _ := asNumber(x)
	b, _ := asNumber(y)
	if c := op.Args[len(op.Args)-1].fixed; op.Name == "%" && c != nil && c.kind == aNumber && math.Abs(c.number) < exact {
		a &^= numLeaf // with a right side that is no whole number of 64 bits perl divides as in C
	}
	return one(arithmetic(op.Name, x, a, b) | r.overloaded(x|y, 0))
}

// stepped is what `++` or `--` before or behind an operand gives where it had one of m: for each member what the
// candidate that takes the least besides it returns. One behind that may return what it takes hands on that itself.
func stepped(m Members, name, fixity string) (out Members) {
	for ; m != 0; m &= m - 1 {
		had := m & -m
		var takes, gives Members
		for _, op := range coreSubs().Operators {
			if op.Name != name || op.Fixity != fixity {
				continue
			}
			if t := members(op.Sig.Params[0].Type); t&had != 0 && (takes == 0 || bits.OnesCount32(uint32(t)) < bits.OnesCount32(uint32(takes))) {
				takes, gives = t, members(op.Sig.Returns)
			}
		}
		if fixity == "postfix" && gives&had != 0 {
			gives = had
		}
		out |= gives
	}
	return out
}

// asText is what the values m are as strings.
func asText(m Members) Members {
	out := m & (dirty | numericLeaf | True)
	if m&(Undef|False) != 0 {
		out |= emptyLeaf
	}
	if m&(Num|Inf|NaN) != 0 {
		out |= numeric
	}
	if m&(DualVar|Glob|Ref) != 0 {
		out |= Str
	}
	return out
}

// negated is what `!` gives of m.
func negated(m Members) Members {
	var out Members
	if whole(m&truth[0]) != 0 {
		out |= False
	}
	if whole(m&truth[1]) != 0 {
		out |= True
	}
	return out
}

// arithmetic is what operator name gives for numbers a and b; x is its first operand before it was made one.
func arithmetic(name string, x, a, b Members) Members {
	finite := func(m Members) bool { return m&Num != 0 }
	var out Members
	switch name {
	case "neg":
		out = a
		if x&(dirty|numericLeaf|DualVar) != 0 { // -"abc" is "-abc"
			out |= Str
		}
		return out
	case "**":
		return Num | Inf | NaN
	case "%":
		out = whole(Int | a&Num)
		if (a|b)&(Inf|NaN) != 0 {
			out |= Num | Inf | NaN
		}
		return out
	}
	if (a|b)&NaN != 0 {
		out |= NaN
	}
	if finite(a) && finite(b) {
		out |= Inf
		if out |= whole(a & b & Num); name == "/" || (a|b)&numLeaf != 0 {
			out |= Num
		}
	}
	if (a|b)&Inf != 0 {
		out |= Inf
		switch {
		case name == "*", a&Inf != 0 && b&Inf != 0:
			out |= NaN
		}
		if name == "/" && b&Inf != 0 { // 1 / Inf is 0
			out |= Num
		}
	}
	return out
}

// builtin is what the builtin op gives, or an overload in its place.
func builtin(r *run, id OpID, op *Op) Type {
	if !r.overloads || op.runs != runsObject {
		return givesItself(r, id, op)
	}
	out, _, plain := r.overload(id, op)
	if !plain {
		return out
	}
	return join(givesItself(r, id, op), out)
}

// givesItself is what builtin op.Name gives by itself.
func givesItself(r *run, id OpID, op *Op) Type {
	var x Members
	if op.Name == "map" { // of what a turn gives; there may be none
		if op.Context != ListContext {
			return one(Int)
		}
		t := r.typeOf(op.Args[0], id).values()
		return anyOf(t.all())
	}
	for i, a := range op.Args[:len(op.Args)-op.Index] {
		t := r.typeOf(a, id)
		if t.none() {
			return t
		}
		if i == 0 {
			x = r.scalar(t).Members
		}
	}
	if len(op.Args) == 0 {
		x = Scalar
	}
	if op.Name == "wantarray" {
		x = op.Type.Members
		if op.Step == 1 {
			x |= r.wantedAt(op.block)
		}
		return one(x)
	}
	if len(op.Name) == 2 && op.Name[0] == '-' {
		t := one(op.Type.Members | r.overloaded(x, 0))
		// `-d -r $o` gives what `-r` does, and so does `-d (0 || -r $o)`, which perl makes the same of
		if r.comesFrom(op.Args[0], func(of *Op) bool { return of.Kind == opBuiltin && of.Name[0] == '-' }) {
			t = join(t, r.typeOf(op.Args[0], id))
		}

		return t
	}
	switch op.Name {
	case "keys", "values", "each", "bless":
		if len(op.Args) == 0 { // no program
			return notKnown(r, id, op)
		}
	}
	switch op.Name {
	case "s///r": // a copy, where nothing is replaced
		return one(Str | x)
	// shortcut: CORE.tpm says Str of these two, and of chop, by which psc reports; it says the rest too, and they go, once
	// the old analysis does.
	case "substr": // past the end there is nothing, and four operands die there
		if len(op.Args) < 4 {
			return one(Str | Undef)
		}
	case "select": // a handle that has no name comes as its glob
		if len(op.Args) < 4 {
			return one(Str | GlobRef)
		}
	case "readline":
		if x&Blessed != 0 && r.overloads {
			return notKnown(r, id, op)
		}
	case "ref":
		var m Members
		if x&Ref != 0 {
			m |= Str
		}
		if x&^Ref != 0 {
			m |= False
		}
		return single(value{Members: m, is: r.refs(r.arg(op, id, 0))})
	case "length":
		m := x & Undef
		if x&^Undef != 0 {
			m |= Int
		}
		if x&Blessed != 0 && r.overloads {
			m |= Undef
		}
		return one(m)
	case "int", "abs":
		if r.overloads && r.anyObject(id, op) {
			_, as, _ := r.overload(id, op)
			x = as[0]
		}
		n, _ := asNumber(x)
		if op.Name == "int" && n&numLeaf != 0 {
			n = n&^numLeaf | Int
		}
		return one(n | r.overloaded(x, 0))
	case "bless":
		var m Members
		for _, k := range kinds {
			if x&(k.plain&^GlobRef|k.blessed) != 0 || k.plain == GlobRef && x&GlobRef != 0 {
				m |= k.blessed
			}
		}
		m |= x & Object
		if x&(refLeaf|blessedLeaf|Regex) != 0 {
			m |= Blessed
		}
		v := r.arg(op, id, 0)
		again, by := int32(1), value{Members: Blessed, is: r.classOf(r.arg(op, id, 1)), to: nowhere}
		if r.fresh(id, op) {
			by.to = r.vars[op.site].self
		}
		if a := op.Args[0]; a.kind == resultOf && r.ops[a.op].Kind == opNew && (r.ops[a.op].Name == "[" || r.ops[a.op].Name == "{") { // nothing else has it yet
			again = 0
		}
		if v.anywhere() {
			r.blessed(again, 0, by)
		}
		for i := range v.to.len() {
			r.blessed(again, v.to.at(i), by)
		}
		return single(value{Members: m, to: v.to, is: by.is})
	case "keys", "values":
		if op.Context != ListContext {
			return one(Int)
		}
		if op.Name == "values" {
			return r.within(op)
		}
		return anyOf(value{Members: r.keysOf(op)})
	case "each":
		if op.Context == ListContext {
			if t := r.within(op); !t.none() {
				return list{at: []value{{Members: r.keysOf(op)}, t.list.rest}}.typ()
			}
			return list{}.typ()
		}
		return one(r.keysOf(op) | Undef)
	case "reverse", "sort", "grep": // the last op.Index operands are what code made of the values of those before them
		if op.Context != ListContext && op.Name == "grep" {
			return one(Int)
		}
		if op.Context == ListContext {
			own := len(op.Args) - op.Index
			parts := make([]Type, own)
			for i, a := range op.Args[:own] {
				parts[i] = r.typeOf(a, id)
			}
			l := inARow(parts...).values()
			v := l.all()
			for _, a := range op.Args[own:] { // none where that code does not run
				v = v.or(r.typeOf(a, id).values().all())
			}
			if op.Name == "grep" {
				if op.Keep[0] != 0 {
					v.Members &= op.Keep[0]
				}
				return anyOf(v)
			}
			l.at = slices.Repeat([]value{v}, len(l.at)) // as many, in any order
			if !l.rest.none() {
				l.rest = v
			}
			return l.typ()
		}
	case "[]": // a slice of a list, with the positions where they are known
		l := r.typeOf(op.Args[0], id).values()
		if len(op.Args) > 1 && op.Context == ListContext {
			var out list
			first := map[int]int{}
			for i, a := range op.Args[1:] {
				v := l.all().with(Undef)
				if at, ok := a.fixed.numeric(); ok && at >= 0 && at < 1<<20 {
					v = r.pick(l, int(at), l.take(int(at)))
					if j, twice := first[int(at)]; twice { // an assignment of one may take the string out of the other
						v = v.with(Undef)
						out.at[j] = v
					} else {
						first[int(at)] = i
					}
				}
				out.at = append(out.at, v)
			}
			if l.sure > 0 {
				out.sure = len(out.at)
			} else if l.all().none() { // that of an empty list is empty
				out.at = nil
			}
			return out.typ()
		}
		if op.Context == ListContext {
			return anyOf(l.all().with(Undef))
		}
		return single(l.all().with(Undef))
	case "()": // a list, where each value may be one of those before it
		last := len(op.Args) - 1
		l := r.typeOf(op.Args[last], id).values()
		l.at = slices.Clone(l.at)
		for _, a := range op.Args[:last] {
			v := r.typeOf(a, id).values().all()
			for i := range l.at {
				l.at[i] = l.at[i].or(v)
			}
			if !l.rest.none() {
				l.rest = l.rest.or(v)
			}
		}
		return l.typ()
	case "..":
		return rangeOf(op, x, r.arg(op, id, 1).Members)
	}
	if ofNumbers(op.Name) {
		for i := range op.Args {
			x |= r.arg(op, id, i).Members
		}
		return one(op.Type.Members | r.overloaded(x, 0))
	}
	return op.Type
}

// within is any number of what the array or hash that op's operand picks holds.
func (r *run) within(op *Op) Type {
	return anyOf(r.valuesIn(op.Args[0]))
}

// valuesIn is what the arrays and hashes hold that o picks.
func (r *run) valuesIn(o Operand) value {
	var v value
	s := r.operand(o)
	for _, ref := range s.refs {
		v = v.or(r.elements(r.targets(&r.ops[ref], ref), r.ops[ref].elem, allKeys))
	}
	if s.other || len(s.refs) == 0 {
		v.Members = Scalar
	}
	return v
}

// keysOf is what the keys are of what op's operand picks: the indexes of an array, and the strings of a hash, but those of
// a tied one are what its class says.
func (r *run) keysOf(op *Op) Members {
	var m Members
	for _, ref := range r.operand(op.Args[0]).refs {
		switch {
		case r.ops[ref].elem == '@':
			m |= Int
		case r.tiedAmong(r.targets(&r.ops[ref], ref)):
			return Scalar
		default:
			m |= Str
		}
	}
	switch {
	case m != 0:
		return m
	case r.tied:
		return Scalar
	}
	return Str
}

// tiedAmong is whether the program may tie one of the arrays and hashes to.
func (r *run) tiedAmong(to places) bool {
	for i := range to.len() {
		if p := to.at(i); r.ties || p == 0 && r.tied || p != 0 && r.vars[p].any {
			return true
		}
	}
	return false
}

// ofNumbers is whether CORE.tpm says that builtin name takes numbers and nothing else: an object may have its own.
func ofNumbers(name string) bool {
	sigs := coreSubs().Signatures[name]
	return len(sigs) == 1 && len(sigs[0].Params) > 0 && !slices.ContainsFunc(sigs[0].Params, func(p types.Param) bool { return p.Type != types.Num })
}

// rangeOf is what `..` gives: perl counts, or steps the text of from on as `++` does.
func rangeOf(op *Op, from, to Members) Type {
	switch {
	case op.Context != ListContext:
		return one(Str | False)
	case from&^Int == 0, (from|to)&(dirty|numericLeaf|DualVar|Undef|False|Ref|Glob) == 0:
		return anyOf(value{Members: Int})
	case from&^numeric == 0:
		return anyOf(value{Members: numeric})
	}
	return anyOf(value{Members: Str})
}

// ends is whether a sub never comes back. One without parameters may be a constant that this system lacks, as O_SHLOCK is
// on Linux, and another has.
func ends(sig types.Signature) bool { return sig.Returns == types.None && len(sig.Params) > 0 }

// ends is whether op calls a declared sub that may not come back: by a die, or by a `last` as Test::More's skip does.
func (op *Op) ends() bool { return slices.ContainsFunc(op.declares, ends) }

// declared is what the module of the sub that op calls says that it gives for args: what the candidates do that take an
// only argument, up to one that takes all it may be, or all of them where none takes some of that.
func (r *run) declared(op *Op, args []Type) Type {
	var is Members // of the only argument
	if op.plain {
		is = args[0].values().all().Members
	}
	var fit, all Type
	left, covered := is, false
	for _, sig := range op.declares {
		t := declared(sig.Returns, sig.ReturnElement, op.Context)
		if ends(sig) {
			t = Type{}
		}
		all = join(all, t)
		if covered {
			continue
		}
		if op.plain && len(sig.Params) == 1 && !sig.Params[0].Slurpy() {
			takes := members(sig.Params[0].Type)
			if is&takes == 0 {
				continue
			}
			left, covered = left&^takes, is&^takes == 0
		}
		fit = join(fit, t)
	}
	t := fit
	if left != 0 || t.none() { // to say less of an argument that is taken by none would not be monotone
		t = all
	}
	if t.none() && len(op.declares) == 0 {
		return notKnown(nil, 0, op)
	}
	// A module says Num too of a string that reads as a number, "0 but true", which perl converts without a warning, and the
	// text of a DualVar is any.
	switch m := t.values().all().Members; {
	case m&DualVar != 0:
		t = t.withAll(value{Members: Str})
	case m&numLeaf != 0:
		t = t.withAll(value{Members: numeric})
	}
	return t
}

// coreSubs is what CORE.tpm says of the builtins.
func coreSubs() *tpm.Package {
	core, err := tpm.CORE()
	if err != nil {
		panic(err) // the build embeds it, and its tests read it
	}
	return core
}

// builtinDeclared is what CORE.tpm says a call of builtin name with args gives in ctx, all of its candidates that may be
// meant. An argument is types.Unknown where it is no container.
func builtinDeclared(name string, ctx Context, args ...types.Type) Type {
	sigs := coreSubs().Signatures[name]
	at := types.ScalarCtx
	if ctx == ListContext {
		at = types.ListCtx
	}
	fit := types.Taking(sigs, args, "", at)
	if len(fit) == 0 { // a list among args may stand for several
		fit = types.Answering(sigs, at)
	}
	t := Type{}
	for _, i := range fit {
		t = join(t, declared(sigs[i].Returns, sigs[i].ReturnElement, ctx))
	}
	if t.none() {
		return notKnown(nil, 0, &Op{Context: ctx})
	}
	return t
}
