// ABOUTME: Overloads: which subs an operator, a conversion or a dereference calls where an operand is an object, what they
// ABOUTME: are given, and what comes of that.

package flow

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

var (
	// overloadsLater is what may give a class overloads as the program runs, and noOverload, after a `no`, takes them.
	overloadsLater = regexp.MustCompile(`\boverload(?:\s*->|::\s*->|::(?:OVERLOAD|import)\b)|["']overload(?:::)?["']|\bimport\s+overload\b`)
	noOverload     = regexp.MustCompile(`^\s+overload\b`)
	// asksOverloads is what hands out the sub of an overload.
	asksOverloads = regexp.MustCompile(`\boverload::(?:Method|ov_method|mycan)\b`)
)

// overloaded is an overload that a class of the file has: a sub, or the name of a method.
type overloaded struct {
	v, code varID
	method  string
}

// fallback is what a class says of the operations that it has no overload for.
type fallback uint8

const (
	notSaid fallback = iota // nor is it known
	saysUndef
	saysFalse
	saysTrue
)

// overloading notes what a `use overload` with args gives the package around it, as the methods that perl keeps for that.
// It is false where the source does not say it.
func (l *lowerer) overloading(args []Operand) bool {
	flat := l.Program.flat(args)
	var out []overloaded
	back := l.fallback[l.pkg]
	for i := 0; i < len(flat); i += 2 {
		if key := flat[i]; key.kind != literal || i+1 == len(flat) {
			return false
		} else if key.fixed.text == "fallback" {
			switch x := flat[i+1]; {
			case x.kind != literal:
				back = notSaid
			case x.fixed.members()&Undef != 0:
				back = saysUndef
			default:
				back = map[bool]fallback{true: saysTrue, false: saysFalse}[x.fixed.truth()]
			}
			continue
		}
		x := overloaded{}
		switch code := flat[i+1]; {
		case code.kind == literal && followed.MatchString(code.fixed.text):
			x.method = code.fixed.text
		case code.kind == resultOf && l.ops[code.op].Kind == opNew && l.ops[code.op].Name == "sub":
			x.code = l.ops[code.op].site
		default:
			return false
		}
		if !l.quiet {
			l.overlooks = l.overlooks || strings.HasSuffix(flat[i].fixed.text, "{}")
			x.v = l.codeIn(l.pkg + "::(" + flat[i].fixed.text)
			out = append(out, x)
		}
	}
	if l.loading = append(l.loading, out...); !l.quiet {
		l.fallback[l.pkg] = max(back, saysUndef)
	}
	return true
}

// settleOverloads has each overload be the subs that it was given, which perl calls.
func (l *lowerer) settleOverloads() {
	for _, o := range l.loading {
		x := &l.Program.vars[o.v]
		if x.written, x.unknown = true, x.written && x.unknown; o.code == 0 {
			x.calls = append(x.calls, o.method)
			continue
		}
		y := &l.Program.vars[o.code]
		x.codes, x.unknown = append(slices.Clip(x.codes), y.codes...), x.unknown || y.unknown
	}
}

// perlsCall is a sub that perl may call for an operation, and what it does with what that gives.
type perlsCall struct {
	callee
	name string // of the overload
	arg  int    // which operand the object is
	how  outcome
}

type outcome uint8

const (
	itsResult outcome = iota // what the operation gives
	orItsOwn                 // it is what the operation gives, unless a conversion of the object is there
	itsTruth                 // the operation gives whether it holds
	itsValue                 // the operation works on it, in place of the object
	itsCopy                  // the operation works on it, and the variable has it from then on
	itself                   // the operation gives the object, as its sub has left it
	itsPlace                 // the operation looks into what it leads to
	nothing                  // it is dropped
	orObject                 // it is what the operation gives, or else the object is
)

// step is an overload that perl looks for.
type step struct {
	name string
	how  outcome
}

// conversions are the overloads that make an object a string, a number, a truth or a pattern. Each stands in for one that
// is not there.
var conversions = []step{{`""`, itsValue}, {"0+", itsValue}, {"bool", itsValue}, {"qr", itsValue}, {"nomethod", itsValue}}

// copies are the overloads that copy an object before one of `++`, or of an operator that assigns, writes to it.
var copies = []step{{"=", itsCopy}, {"nomethod", itsCopy}}

// standsIn is what perl makes an overload out of that a class does not have.
var standsIn = map[string][]step{
	"neg": {{"-", itsResult}},
	"abs": {{"<", nothing}, {"<=>", nothing}, {"neg", orObject}, {"-", orObject}},
	"++":  {{"+=", itself}, {"+", itsResult}},
	"--":  {{"-=", itself}, {"-", itsResult}},
	// A sort takes only how the two compare.
	"sort": {{"cmp", nothing}, {"nomethod", nothing}},
}

// looksFor is what perl looks for as it runs op, in order: each stands for those after it.
func (r *run) looksFor(op *Op) (out []step) {
	name := strings.TrimPrefix(op.Name, "integer ")
	switch {
	case name == "text", name == "xor", name == "^^", name == "isa":
		return nil
	case op.Kind == opBuiltin && name == "readline":
		name = "<>"
	case op.Kind == opBuiltin && len(name) == 2 && name[0] == '-':
		name = "-X"
	case op.Kind == opOperator && op.Step == 1:
		out = append(out, step{name + "=", itsResult})
	}
	numeric := op.Kind == opOperator || slices.ContainsFunc(coreSubs().Signatures[name], func(s types.Signature) bool {
		return len(s.Params) > 0 && members(s.Params[0].Type)&(Num|strLeaf) == Num
	})
	switch {
	case name == "++" || name == "--":
		out = append(out, step{name, itself})
	case numeric || name == "<>" || name == "-X": // no other builtin has an overload of its name
		out = append(out, step{name, itsResult})
	}
	out = append(out, standsIn[name]...)
	switch name {
	case "==", "!=", "<", ">", "<=", ">=":
		out = append(out, step{"<=>", itsTruth})
	case "eq", "ne", "lt", "gt", "le", "ge":
		out = append(out, step{"cmp", itsTruth})
	}
	if numeric {
		how := itsResult
		if name == "." || name == "x" || name == "!" || op.Kind == opBuiltin {
			how = orItsOwn
		} else if name == "++" || name == "--" {
			how = itself
		}
		out = append(out, step{"nomethod", how})
	}
	return out
}

// opened is the overload by which an object is looked into for elem.
func opened(elem byte) string {
	switch elem {
	case '$':
		return "${}"
	case '@', '[':
		return "@{}"
	case '%', '{':
		return "%{}"
	case '&':
		return "&{}"
	}
	return ""
}

// loaded is what perl may call of steps for the objects among v, which is operand arg. some is whether one of them may
// have none that stands for the rest, and other whether that may be a sub that is not known.
func (r *run) loaded(v value, arg int, steps []step) (out []perlsCall, some, other bool) {
	if v = v.keep(Blessed &^ Regex); v.none() || len(steps) == 0 {
		return nil, true, false
	}
	add := func(s step, subs places, on value) {
		if subs != "" && !on.none() {
			out = append(out, perlsCall{callee{value{Members: CodeRef, to: subs}, on}, s.name, arg, s.how})
		}
	}
	of, any := r.classesOf(v)
	if any {
		for _, s := range steps {
			subs := r.subsNamed("(" + s.name)
			for _, w := range subs.all() {
				for _, name := range r.vars[w].calls { // which the class of the object may have or not
					subs, other = subs.and(r.subsNamed(name)), true
				}
			}
			add(s, subs, v)
		}
		return out, true, other || r.moreCode()
	}
	type group struct {
		step
		subs places
		of   []varID
	}
	var groups []group
	known := false
	for i := range of.len() {
		c := of.at(i)
		if c <= numbers {
			continue
		}
		known = true
		sure := false
		for _, s := range steps {
			f := r.method(c, "("+s.name, false)
			for _, w := range f.subs.all() {
				for _, name := range r.vars[w].calls { // it is looked for in the class of the object
					named := r.method(c, name, false)
					f.subs, f.other = f.subs.and(named.subs), f.other || named.other || !named.sure
				}
			}
			other = other || f.other
			if f.subs != "" {
				at := slices.IndexFunc(groups, func(g group) bool { return g.step == s && g.subs == f.subs })
				if at < 0 {
					at = len(groups)
					groups = append(groups, group{step: s, subs: f.subs})
				}
				groups[at].of = append(groups[at].of, c)
			}
			if sure = sure || f.sure && s.how != nothing && s.how != orObject && s.how != orItsOwn; sure && s.how != itsValue {
				break
			}
		}
		some = some || !sure
	}
	for _, g := range groups {
		add(g.step, g.subs, r.among(v, func(c varID) bool { return slices.Contains(g.of, c) }))
	}
	return out, some || !known, other
}

// loads is what perl may call for operation id. plain is whether the operation may do its own work, on what the calls of
// itsValue give, and on an object as it is for each operand that bare says.
func (r *run) loads(id OpID, op *Op) (out []perlsCall, plain, other bool, bare []bool) {
	if r.back != nil {
		defer r.back.whole()()
	}
	bare = make([]bool, len(op.Args))
	object := func(i int) value { return r.anyArg(op, id, i).keep(Blessed) }
	add := func(i int, steps []step) bool {
		more, some, unknown := r.loaded(object(i), i, steps)
		out, other = append(out, more...), other || unknown
		return some
	}
	open := func(name string, i int) {
		add(i, []step{{name, itsPlace}})
		for next, n := out, 0; len(next) > 0 && n < 4; n++ { // what that gives may have one too
			got, _ := r.places(next)
			next, _, _ = r.loaded(got, i, []step{{name, itsPlace}})
			next = slices.DeleteFunc(next, func(l perlsCall) bool {
				return slices.ContainsFunc(out, func(o perlsCall) bool { return o.code.to == l.code.to && o.on.is == l.on.is })
			})
			out = append(out, next...)
		}
	}
	plain = true
	switch op.Kind {
	case opOperator, opBuiltin:
		if strings.HasPrefix(op.Name, "old") {
			return nil, true, false, bare
		}
		if strings.HasSuffix(op.Name, "{}") { // the builtin that only looks into it
			open(op.Name, 0)
			return out, true, other, bare
		}
		steps := r.looksFor(op)
		if op.Name == "++" || op.Name == "--" || op.Step == 1 && op.Kind == opOperator {
			add(0, copies)
		}
		if op.Kind == opBuiltin && takesHandle(op.Name) {
			for i := range op.Args {
				open("*{}", i)
			}
		}
		if op.Name == "sort" {
			for i := range op.Args {
				add(i, steps)
			}
			break
		}
		if len(op.Args) == 2 && r.typeOf(op.Args[0], id).none() { // not run yet, and the one on the left may have the only say
			return nil, false, false, bare
		}
		if op.Name == "." && r.comesFrom(op.Args[0], func(of *Op) bool { return of.Kind == opOperator && of.Name == "." }) {
			add(0, copies) // `$x . $y . $z` is `.=` from the second on, but where a string or a block ends in between
			add(0, []step{{".=", itsResult}})
		}
		for i := range min(len(op.Args), 2) {
			if i == 1 && op.Step == 1 && op.Kind == opOperator { // only what is on the left has a `+=`
				steps = steps[1:]
			}
			some := add(i, steps)
			if x := r.typeOf(op.Args[i], id); !some && x.list == nil && x.Members&^Blessed == 0 && (op.Kind == opOperator || len(op.Args) == 1) {
				plain = false
				break
			}
		}
	case opTest:
		if op.Keep == isDefined {
			return nil, true, false, bare
		}
	case opFill:
		if t := op.Args[0]; t.kind == resultOf && r.ops[t.op].elem == '@' {
			return nil, true, false, bare
		}
	case opCall:
		if op.Name == "~~" { // the operator beside it says that
			return nil, true, false, bare
		}
		if op.Index == 1 && !op.method || op.Index == 1 && len(op.Args) > 1 {
			open("&{}", 0)
		}
		if name := strings.TrimPrefix(op.Name, "->"); op.method && op.Index == 1 {
			add(0, conversions)
		} else if op.method && perlsMethods[name[strings.LastIndex(name, ":")+1:]] != 0 { // its own takes the name of a class or a method
			for i := range op.Args {
				add(i, conversions)
			}
		}
		return out, true, other, bare
	case opPlace, opMakeContainer:
		if name := opened(op.elem); op.Kind == opPlace && op.in == 0 && name != "" {
			open(name, 0)
		} else if op.Kind == opMakeContainer {
			open(opened(map[Members]byte{ArrayRef: '@', HashRef: '%', ScalarRef: '$'}[op.Type.Members]), 0)
			return out, true, other, bare
		}
	}
	if plain {
		for i := range op.Args {
			if op.Kind != opPlace || i > 0 || op.in != 0 {
				bare[i] = add(i, conversions)
			}
		}
	}
	return out, plain, other, bare
}

// anyArg is any value that operand i of op has.
func (r *run) anyArg(op *Op, id OpID, i int) value {
	t := r.typeOf(op.Args[i], id)
	if t.list != nil {
		return t.list.all()
	}
	return t.value
}

// takesHandle is whether the builtin name works on a handle, which an object may give it.
func takesHandle(name string) bool {
	return name == "readline" || slices.ContainsFunc(coreSubs().Signatures[name], func(s types.Signature) bool {
		return s.Invocant != nil || slices.ContainsFunc(s.Params, func(p types.Param) bool { return p.Sigil == '*' })
	})
}

// behind is the operands args, with those of a list or of a part of one in its place.
func (p *Program) behind(args []Operand) (out []Operand) {
	for _, a := range args {
		if a.kind == resultOf {
			if op := &p.ops[a.op]; op.Kind == opList || op.Kind == opTake || op.Kind == opBuiltin && (op.Name == "[]" || op.Name == "()") {
				out = append(out, p.behind(op.Args)...)
				continue
			}
		}
		out = append(out, a)
	}
	return out
}

// calledFor is what the call of l gives, which perl makes for operation id.
func (r *run) calledFor(id OpID, op *Op, l perlsCall, on value) Type {
	list := list{at: []value{on, {Members: Undef}, {Members: Boolean | Undef}}, sure: 3}
	switch direct := l.how != itsValue && l.how != itsCopy; {
	case op.Name == "sort": // any two of the values
		for i := range op.Args {
			list.at[1] = list.at[1].or(r.anyArg(op, id, i))
		}
	case direct && len(op.Args) == 2 && op.Kind != opPlace:
		list.at[1] = r.arg(op, id, 1-l.arg)
	case direct && len(op.Args) == 1 && op.Kind == opOperator && l.name != strings.TrimPrefix(op.Name, "integer "): // 0 or 1
		list.at[1] = list.at[1].with(Int)
	}
	if l.name == "-X" || l.name == "nomethod" {
		list.at[1] = list.at[1].with(Str)
	}
	if l.name == "nomethod" {
		list.at, list.sure = append(list.at, value{Members: Str}), 4
	}
	switch op.Name {
	case "|", "&", "^", "~", "<<", ">>", "|.", "&.", "^.", "~.": // what these say of the `bitwise` feature
		list.rest = value{Members: Undef | Boolean}
	}
	var to places
	for _, a := range r.behind(op.Args) {
		to = to.and(r.passed(r.placesOf(r.operand(a))))
	}
	if op.Kind == opTest { // what is held of a value without a name
		for _, v := range op.lends {
			if r.vars[v].sigil == '$' {
				to = to.and(r.standing(v))
			}
		}
	}
	asked := wanted(ScalarContext)
	if l.how == itself {
		asked |= wanted(VoidContext)
	} else if l.name == "<>" {
		asked = wanted(op.Context)
	}
	o := &Op{Kind: opCall, Context: ScalarContext, block: op.block, Step: l.arg + 1}
	if l.name == "<>" {
		o.Context = op.Context
	}
	return r.calls(id, o, callee{code: l.code}, nil, list.typ(), to, asked)
}

// comesFrom is whether x may be the result of an operation that is what, as it is or by a choice.
func (r *run) comesFrom(x Operand, what func(*Op) bool) bool {
	if x.kind != resultOf {
		return false
	}
	op := &r.ops[x.op]
	return what(op) || (op.Kind == opArm || op.Kind == opChoice) && slices.ContainsFunc(op.Args, func(a Operand) bool { return r.comesFrom(a, what) })
}

// overload makes the calls that perl does for operation id. out is what they give as its result, and plain whether it may
// have its own, for operands that as says: what an object is made there.
func (r *run) overload(id OpID, op *Op) (out Type, as []Members, plain bool) {
	all, plain, other, bare := r.loads(id, op)
	as = make([]Members, len(op.Args))
	for i := range as {
		if t := r.typeOf(op.Args[i], id); t.list != nil {
			as[i] = t.list.all().Members
		} else {
			as[i] = t.Members
		}
	}
	made := make([]Members, len(op.Args))
	var copied value
	slices.SortStableFunc(all, func(a, b perlsCall) int { // what it copies comes first
		return btoi(b.how == itsCopy) - btoi(a.how == itsCopy)
	})
	for _, l := range all {
		on := l.on
		if l.arg == 0 && l.how != itsCopy {
			on = on.or(copied)
		}
		t := r.calledFor(id, op, l, on)
		if t.none() {
			continue
		}
		x := r.scalar(t)
		switch l.how {
		case itsResult, orItsOwn:
			out = join(out, t)
		case itsTruth:
			out = join(out, one(Boolean))
		case orObject:
			out = join(out, join(t, single(on)))
		case itself:
			v := on
			for _, p := range r.placesOf(r.operand(op.Args[0])).all() { // the sub may have written to the variable
				v = v.or(r.ask(question{heldFact, int32(anyKey), p}).value)
			}
			out = join(out, single(v))
		case itsCopy:
			copied = copied.or(x.keep(Ref))
			r.putAll(r.placesOf(r.operand(op.Args[0])), anyKey, x.keep(Ref)) // perl dies of anything else
		case itsValue:
			if x.Members&Ref != 0 {
				x.Members = Scalar &^ Ref
			}
			made[l.arg] |= x.Members
		}
	}
	for i, m := range as {
		if m&Blessed != 0 && !other {
			if as[i] = whole(m &^ Blessed); bare[i] {
				as[i] |= ArrayRef // its address, or its name
			}
		}
		as[i] |= made[i]
	}
	if other && r.anyClass {
		out = join(out, one(Scalar))
	}
	return out, as, plain
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// places is what the calls of all, of overloads for a dereference, give.
func (r *run) places(all []perlsCall) (got value, other bool) {
	for _, l := range all {
		bodies, unknown := r.bodiesOf(l.code)
		other = other || unknown
		if len(bodies) > maxPlaces {
			got = got.or(r.scalar(r.anyOf(bodies, ScalarContext, l.on)))
			continue
		}
		for _, b := range bodies {
			got = got.or(r.scalar(r.ofCall(r.ask(question{returnFact, int32(b), varID(ScalarContext)}), b, l.on)))
		}
	}
	return got, other
}

// through is where v leads as it is looked into by the overload name, and by itself where it has none.
func (r *run) through(v value, name string) places {
	to := v.to
	if v.Members&leading != 0 && v.anywhere() {
		to = to.and(nowhere)
	}
	if !r.overloads || v.Members&Blessed == 0 {
		return to
	}
	next := v
	for i := range 4 { // what an overload gives may have one too
		all, some, _ := r.loaded(next, 0, []step{{name, itsPlace}})
		if i == 0 && !some && v.Members&^Blessed == 0 {
			to = ""
		}
		got, other := r.places(all)
		if other {
			return to.and(nowhere)
		}
		if got.Members&Ref == 0 {
			return to
		}
		if to = to.and(got.to); got.anywhere() {
			return to.and(nowhere)
		}
		if got.Members&Blessed == 0 {
			return to
		}
		next = got
	}
	return to.and(nowhere)
}

// arithmetics are the operators whose result is a number, or an object that stands for one.
var arithmetics = []string{"+", "-", "*", "/", "%", "**", "neg", "abs", "+=", "-=", "*=", "/=", "%=", "**="}

// misgiven reports the overloads that give an operation what it does not promise, of which perl says nothing: a reference
// for a text or a number, which is then its address, and something other than a number for a sum.
func (a *Analysis) misgiven(o Options) {
	r := a.run
	if !r.overloads {
		return
	}
	each := func(code string, of func(op *Op, l perlsCall, got Members) string) {
		a.agreed(code, func(id OpID, op *Op, say func(start, end int, how source.Severity, text string)) {
			if op.Kind != opOperator && op.Kind != opBuiltin && op.Kind != opPlace || op.negates() {
				return
			}
			all, _, _, _ := r.loads(id, op)
			for _, l := range all {
				if op.Kind == opBuiltin { // that only its declaration says to convert it
					if l.arg >= len(op.wants) {
						continue
					} else if w, ok := takes(op.wants[l.arg]); !ok || w.of&(types.Str|types.Num) == 0 || w.fits&Ref == Ref {
						continue
					}
				}
				got, other := r.places([]perlsCall{l})
				classes, any := r.classesOf(l.on)
				if other || got.none() || any || classes.len() != 1 || classes.at(0) <= numbers {
					continue
				}
				if text := of(op, l, got.Members); text != "" {
					x := op.Args[l.arg]
					say(x.start, x.end, source.Warning, fmt.Sprintf(text, l.name, r.vars[classes.at(0)].class.name, typeName(got.Members)))
				}
			}
		})
	}
	if o.WarnLossyCoercion {
		each(source.CodeLossyCoercion, func(op *Op, l perlsCall, got Members) string {
			if l.how != itsValue || got&^(Ref&^Blessed) != 0 || !r.onlyWay(op, l) {
				return ""
			}
			return textGivesReference
		})
	}
	if o.WarnPossibleMismatch {
		each(source.CodeCoercionMismatch, func(op *Op, l perlsCall, got Members) string {
			if l.how != itsResult || !slices.Contains(arithmetics, l.name) || got&(numeric|Boolean|Blessed|DualVar) != 0 {
				return ""
			}
			return textGivesNoNumber
		})
	}
}

// onlyWay is whether l, which turns an object of one class into a value for op, is what perl calls there whenever op runs. It
// may call another, or die, by what else the class has.
func (r *run) onlyWay(op *Op, l perlsCall) bool {
	of, _ := r.classesOf(l.on)
	c := of.at(0)
	has := func(name string) bool {
		f := r.method(c, "("+name, false)
		return f.subs != "" || f.other
	}
	text := op.Name == "text" || op.Kind == opPlace && (op.elem == '%' || op.elem == '{') ||
		op.Kind == opBuiltin && l.arg < len(op.wants) && members(op.wants[l.arg])&strLeaf != 0
	back := r.fallback[r.vars[c].class.name]
	switch {
	case l.name == `""` && (text || (op.Name == "." || op.Name == "x" && l.arg == 0) && (back == saysUndef || back == saysTrue)):
		return true
	case back != saysTrue || has("nomethod"):
		return false
	case l.name == `""`:
		return slices.Contains([]string{"eq", "ne", "lt", "gt", "le", "ge", "cmp"}, op.Name) || !has("0+")
	}
	return l.name == "0+" && !has(`""`)
}

// negates is whether op only asks whether its operands hold.
func (op *Op) negates() bool {
	return op.Name == "!" || op.Name == "not" || op.Name == "xor" || op.Name == "^^" || op.Name == "~~" || op.Name == "isa"
}
