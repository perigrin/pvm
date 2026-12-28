// ABOUTME: One rule to a kind of operation: the type of its result, from the types of its operands.
// ABOUTME: A rule must never give less where an operand has more, or the order of the loop would show in the types.

package flow

import (
	"math"
	"math/bits"
	"slices"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

var rules [opAsk + 1]func(*run, OpID, *Op) Type

func init() { // the rules read the table through run
	rules = [...]func(*run, OpID, *Op) Type{
		opNotDone:       notKnown,
		opCall:          notKnown, // shortcut: no call is followed yet, stage 2 does
		opMade:          made,
		opDeclare:       func(_ *run, _ OpID, op *Op) Type { return op.Type },
		opPlace:         place,
		opOperator:      operator,
		opBuiltin:       builtin,
		opList:          inOrder,
		opTake:          take,
		opTurn:          turn,
		opArm:           arm,
		opChoice:        choice,
		opNow:           now,
		opWrite:         func(r *run, id OpID, op *Op) Type { return single(r.arg(op, id, 1)) },
		opMakeContainer: makeContainer,
		opTest:          passes,
		opTurns:         passes,
		opAsk:           asked,
	}
}

// made is a value the source gives by itself. What a reference leads to may have been blessed by another that leads
// there too, or tied.
func made(r *run, _ OpID, op *Op) Type {
	if op.Type.list == nil {
		return single(r.shared(op.Type.value))
	}
	l := list{sure: op.Type.list.sure, rest: r.shared(op.Type.list.rest)}
	for _, v := range op.Type.list.at {
		l.at = append(l.at, r.shared(v))
	}
	return Type{list: &l}
}

func (r *run) shared(v value) value {
	if r.reblesses && v.Members&Regex != 0 && v.Members&^Ref == 0 {
		v = v.with(Blessed)
	}
	for _, k := range kinds {
		switch {
		case v.Members&^Ref != 0 || v.Members&k.plain != k.plain:
		case r.ties && k.plain&(ArrayRef|HashRef) != 0:
			return value{Ref}
		case r.reblesses:
			v = v.with(k.blessed)
		}
	}
	return v
}

// kinds is each kind of plain reference, and what `bless` makes of it.
var kinds = [...]struct{ plain, blessed Members }{
	{ArrayRef, BlessedArray}, {HashRef, BlessedHash}, {CodeRef, BlessedCode}, {GlobRef, BlessedGlob}, {ScalarRef, BlessedScalar},
}

// place is what a place that was picked has. shortcut: any value, but where perl fills it with strings; stage 2 gives
// each place its versions.
func place(r *run, _ OpID, op *Op) Type {
	if op.Name == input && !r.input {
		return op.Type
	}
	return notKnown(r, 0, op)
}

// input is the name of a place in @ARGV or %ENV.
const input = "input"

// arg is what operand i of op is as one scalar.
func (r *run) arg(op *Op, id OpID, i int) value { return r.scalar(r.typeOf(op.Args[i], id)) }

// notKnown is the widest type.
func notKnown(_ *run, _ OpID, op *Op) Type {
	if op.Context == ListContext {
		return anyList
	}
	return one(Scalar)
}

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
	return single(t.values().take(op.Index))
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
	if a := op.Args[0]; r.anytime && (a.kind == variable && r.vars[a.v].any || a.kind == resultOf && r.ops[a.op].Kind == opPlace) {
		return t // it may be tied, and is read once more after the test
	}
	if op.Context == ListContext || t.none() {
		if t.list == nil {
			t.value = t.keep(op.Keep[0])
		}
		return t
	}
	return single(r.scalar(t).keep(op.Keep[0]))
}

// now is what opNow gives.
func now(r *run, id OpID, op *Op) Type {
	t := r.typeOf(op.Args[0], id)
	for _, v := range op.Args[1:] {
		t = t.orEach(r.scalar(r.typeOf(v, id)))
	}
	return t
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
	if v.Members&Blessed != 0 && r.overloads { // one for `@{}` is given the value itself
		return one(Scalar)
	}
	if v.Members&Undef != 0 {
		v = value{v.Members &^ Undef}.or(op.Type.value)
	}
	return single(v)
}

// What each test lets through, first where it holds. An object may say anything of its truth.
var (
	truth     = [2]Members{^(Undef | False), ^(True | Ref) | Blessed}
	isDefined = [2]Members{^Undef, Undef}
	isRef     = [2]Members{Ref, ^Ref | Blessed} // a class may be named 0
	isObject  = [2]Members{Blessed, ^Regex}
	isBoolean = [2]Members{Boolean, ^Boolean}
)

// isKind is what `reftype($x) eq NAME` and, where a class may have the name too, `ref $x eq NAME` let through. What
// refLeaf stands for may be tied, so it stays.
func isKind(name string, class bool) ([2]Members, bool) {
	k, ok := map[string][2]Members{
		"ARRAY": {ArrayRef, BlessedArray}, "HASH": {HashRef, BlessedHash}, "CODE": {CodeRef, BlessedCode},
	}[name]
	if class && !ok { // of an object alone, but where perl gives the name itself
		return [2]Members{Blessed, everything}, name != "" && !slices.Contains(perlsKinds, name)
	}
	if class {
		return [2]Members{k[0] | Blessed | refLeaf, ^Members(0)}, ok
	}
	return [2]Members{k[0] | k[1] | refLeaf | blessedLeaf, ^(k[0] | k[1])}, ok
}

// perlsKinds is what `ref` gives of references that are no objects, besides those that isKind knows.
var perlsKinds = []string{"SCALAR", "REF", "LVALUE", "VSTRING", "GLOB", "FORMAT", "IO", "OBJECT", "Regexp"}

// asNumber is what m's values are as numbers, and object is whether one may be an object with an overload.
func asNumber(m Members) (n Members, object bool) {
	n = m & (intLeaf | numLeaf | Inf | NaN)
	if m&(Undef|Boolean|Glob|Ref) != 0 {
		n |= Int
	}
	if m&(strLeaf|DualVar) != 0 {
		n |= Num | Inf | NaN
	}
	return whole(n), m&Blessed != 0
}

// overloaded is what an operator may give besides its own result where an operand is an object. One whose class is not
// known is taken to keep to what its operator promises, own, or to give an object; but one of the file's may give
// anything.
func (r *run) overloaded(m, own Members) Members {
	switch {
	case m&Blessed == 0:
		return 0
	case r.overloads:
		return Scalar
	case m&blessedLeaf == 0:
		return 0
	}
	return own | Blessed
}

func operator(r *run, id OpID, op *Op) Type {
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
	switch op.Name {
	case "!", "not":
		if x&Blessed != 0 && r.overloads {
			return one(Scalar)
		}
		return one(negated(x))
	case "xor", "^^", "isa":
		return one(Boolean)
	case "==", "!=", "<", ">", "<=", ">=", "eq", "ne", "lt", "gt", "le", "ge":
		return one(Boolean | r.overloaded(x|y, Int))
	case "<=>":
		return one(Int | Undef | r.overloaded(x|y, 0))
	case "cmp":
		return one(Int | r.overloaded(x|y, 0))
	case ".", "x", "|.", "&.", "^.", "~.":
		return one(Str | r.overloaded(x|y, 0))
	case "text": // one value in quotes is made a string, whatever its class says of `.`
		return one(Str)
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
		return one(stepped(x, op.Name[len("old"):], "postfix") | r.overloaded(x, 0))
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
		if x&(strLeaf|DualVar) != 0 { // -"abc" is "-abc"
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

// builtin is what builtin op.Name gives.
func builtin(r *run, id OpID, op *Op) Type {
	var x Members
	if op.Name == "map" { // of what a turn gives; there may be none
		if op.Context != ListContext {
			return one(Int)
		}
		t := r.typeOf(op.Args[0], id).values()
		return anyOf(t.all())
	}
	for i, a := range op.Args {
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
	if len(op.Name) == 2 && op.Name[0] == '-' {
		return one(op.Type.Members | r.overloaded(x, 0))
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
		return one(m)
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
		return one(m)
	case "reverse", "sort", "grep":
		if op.Context != ListContext && op.Name == "grep" {
			return one(Int)
		}
		if op.Context == ListContext {
			t := inOrder(r, id, op)
			if !t.none() {
				if l := t.values(); !l.all().none() {
					return anyOf(l.all())
				}
			}
			return t
		}
	case "[]": // a slice of a list
		l := r.typeOf(op.Args[0], id).values()
		if op.Context == ListContext {
			return anyOf(l.all().with(Undef))
		}
		return single(l.all().with(Undef))
	case "..":
		return rangeOf(op, x|r.arg(op, id, 1).Members)
	}
	if ofNumbers(op.Name) {
		for i := range op.Args {
			x |= r.arg(op, id, i).Members
		}
		return one(op.Type.Members | r.overloaded(x, 0))
	}
	return op.Type
}

// ofNumbers is whether CORE.tpm says that builtin name takes numbers and nothing else: an object may have its own.
func ofNumbers(name string) bool {
	sigs := coreSubs().Signatures[name]
	return len(sigs) == 1 && len(sigs[0].Params) > 0 && !slices.ContainsFunc(sigs[0].Params, func(p types.Param) bool { return p.Type != types.Num })
}

// rangeOf is what `..` gives between two values that are m together.
func rangeOf(op *Op, m Members) Type {
	if op.Context != ListContext {
		return one(Str | False)
	}
	if m&(strLeaf|DualVar|Undef|False|Ref|Glob) == 0 {
		return anyOf(value{Int})
	}
	return anyOf(value{Str})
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
