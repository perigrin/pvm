// ABOUTME: What does not fit, judged by the finished types: the operands of an operator, an argument, what is looked into.
// ABOUTME: How each is said and how much it weighs is in texts.go.

package flow

import (
	"bytes"
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// want is what an operation asks of one of its operands.
type want struct {
	Operand
	of types.Type // as a declaration says it, and what the text says is expected
	// fits is what is taken as it is, or converted without a loss. Of may some values fit, and of lost none, and perl does
	// not say so. Each other member is refused.
	fits, may, lost Members
	// handle is whether it is a handle: that it may be undef is not said, as an undef that perl puts one in comes from
	// the program too.
	handle bool
	// open is whether an object that may be the other operand may do without it.
	open bool
	says wording
}

// finding is a want that may not be met. Each time that the source is lowered may have its own answer.
type finding struct {
	want
	at  OpID
	got Members // all that the operand may be
	bad Members // what of it does not fit
	// certain is whether that is so each time that the line runs.
	certain bool
	// missing is whether the call has no such argument.
	missing bool
	// unsure is whether the sub that is called reads it only on some of its ways.
	unsure bool
}

// takes is what fits where a declaration says t. ok is false where anything does.
func takes(t types.Type) (w want, ok bool) {
	if t == types.Unknown || t&types.Scalar == types.Scalar || t&(types.Array|types.Hash) != 0 {
		return w, false
	}
	w.of, w.fits = t, members(t)
	w.may = Blessed | refLeaf // which may have an overload, or be of the kind that is wanted
	anyRef := t&types.Ref == types.Ref
	number, words := w.fits&Num != 0, w.fits&dirty != 0
	w.handle = w.fits&(Glob|GlobRef) != 0 && !anyRef
	switch {
	case words:
		w.fits |= Str | Boolean | Glob
		w.may |= DualVar
	case number:
		w.fits |= numeric | Boolean
		w.may |= dirty | DualVar
	}
	if number || words {
		w.lost = Ref &^ (w.may | w.fits)
	}
	if w.handle { // a handle, or its name
		w.fits |= Glob | GlobRef
		w.may |= (Str | DualVar | Boolean) &^ w.fits
		w.lost = 0
	}
	if anyRef {
		return w, true
	}
	if t&types.Regex != 0 { // a text is a pattern
		w.fits |= Str | Boolean | DualVar | Glob
		w.of = types.Str
	}
	if t&types.Code == types.Code {
		w.fits |= CodeRef
	}
	if w.fits&CodeRef != 0 || w.fits&(ScalarRef|ArrayRef|HashRef) != 0 {
		w.fits |= Glob | GlobRef
	}
	return w, true
}

// wants is what op asks of its operands.
func (a *Analysis) wants(id OpID, op *Op) (out []want) {
	add := func(o Operand, t types.Type, says wording) {
		if w, ok := takes(t); ok {
			w.Operand, w.says = o, says
			out = append(out, w)
		}
	}
	switch op.Kind {
	case opOperator:
		for i, o := range op.Args {
			if i == 0 && op.Step == 1 || o.start == op.Start && o.end == op.End { // the source does not write it
				continue
			}
			if add(o, op.declaredOperand(i), op.operandText(i)); op.Name == "neg" || op.Name == "integer neg" { // -"abc" is "-abc"
				out[len(out)-1].fits |= Str
				out[len(out)-1].may &^= Str
			}
			if len(op.Args) == 2 && a.run.scalar(a.run.typeOf(op.Args[1-i], id)).Members&(Blessed&^Regex) != 0 { // which may have an operator of its own
				for j := range out {
					out[j].open = out[j].open || out[j].Operand == o
				}
			}
			if n := len(out) - 1; n >= 0 && out[n].Operand == o && converts(op, i) { // an undef is no value to convert
				out[n].fits, out[n].may, out[n].lost = everything&^Undef, 0, 0
			}
		}
	case opBuiltin:
		switch {
		case op.Name == "=~" && len(op.Args) > 0:
			add(op.Args[0], types.Str, sideOf("left", "=~"))
			if len(op.Args) == 2 && op.Args[1].end == op.End { // the pattern is a value, and not written with parts in it
				add(op.Args[1], types.Str, sideOf("right", "=~"))
			}
		case op.Name == ".." && op.Context == ListContext: // its declaration says Str, as `'a' .. 'e'` is one
			for i, o := range op.Args {
				w, _ := takes(types.Str)
				w.Operand, w.of, w.says = o, types.Int, [2]wording{startOfRange, endOfRange}[i]
				out = append(out, w)
			}
		}
		fallthrough
	case opNotDone:
		for i, t := range op.wants {
			if i < len(op.Args) && !slices.Contains(coreSubs().Writes[op.Name], i) { // it makes a handle in an undef
				add(op.Args[i], t, argumentOf(op.Name, i, source.CodeTypeMismatch))
			}
		}
	case opMade:
		if (op.Name == "defined" || op.Name == "exists") && len(op.Args) > 0 { // `defined &$x`
			return []want{{Operand: op.Args[0], of: types.CodeRef, fits: everything &^ Undef, says: askedOfCode}}
		}
	case opTest:
		if op.Name == "&" {
			return []want{a.wantOfCode(op)}
		} else if name := op.finds(); name != "" {
			return []want{wantOfMethod(op.Args[0], name)}
		}
	case opCall:
		if name := op.finds(); name != "" {
			out = append(out, wantOfMethod(op.Args[0], name))
		}
		if op.asCode && op.code == 0 && op.Index == 1 {
			out = append(out, a.wantOfCode(op))
		}
		if a.names.other[op.Start] != nil { // a builtin, unless code that was not read has put a sub in its place
			for i, t := range op.wants {
				if a.run.typeOf(op.Args[i], id).list != nil || slices.Contains(coreSubs().Writes[op.Name], i) {
					break
				}
				add(op.Args[i], t, argumentOf(op.Name, i, source.CodeTypeMismatch))
			}
		}
		if len(op.declares) == 0 || slices.ContainsFunc(op.declares, func(s types.Signature) bool { return s.Invocant != nil }) {
			break
		}
		if all, _, _ := a.run.callees(id, op); slices.ContainsFunc(all, func(c callee) bool { bodies, _ := a.run.bodiesOf(c.code); return len(bodies) > 0 }) {
			break // the file has one of its own
		}
		for i, t := range wantedOf(op.declares, len(op.Args)) {
			if a.run.typeOf(op.Args[i], id).list != nil { // where the next ones come in is not known
				break
			}
			add(op.Args[i], t, argumentOf(op.Name, i, source.CodeCoercionMismatch))
		}
	case opMakeContainer:
		if op.Step == 0 && a.names.quietAt(op.Start).refs {
			out = append(out, want{Operand: op.Args[0], fits: Scalar &^ Undef, says: undefinedAs(op.Type.Members)})
		}
	case opPlace:
		out = append(out, a.wantsOfPlace(op)...)
	case opFill:
		if a.run.fillsHash(op) {
			return a.wantsOfKeys(op.Args[1], id)
		}
	case opNew:
		if op.Name == "{" && len(op.Args) == 1 {
			return a.wantsOfKeys(op.Args[0], id)
		}
	}
	return out
}

// finds is the name of the method that perl looks for in op, a call of it or the test before that, or nothing.
func (op *Op) finds() string {
	if op.Kind == opTest && op.proves.how == mayCall {
		return op.proves.name
	} else if op.Kind == opCall && op.method && op.pkg != 0 && op.Index == 0 && op.Name != "->DESTROY" { // that and the `isa` of the operator, which has no package, perl calls itself, where there is one
		return strings.TrimPrefix(op.Name, "->")
	}
	return ""
}

// wantOfMethod is what a call of the method name asks of what it is called on, o.
func wantOfMethod(o Operand, name string) want {
	return want{Operand: o, of: types.BlessedRef, fits: callable | False | emptyLeaf, may: refLeaf, says: calledOn(name[strings.LastIndex(name, ":")+1:])}
}

// wantOfCode is what op, a call of what is in its first operand, or the test before it, asks of that.
func (a *Analysis) wantOfCode(op *Op) want {
	w := want{Operand: op.Args[0], fits: CodeRef | Glob, may: Blessed&^Regex | refLeaf, says: notA(CodeRef)}
	if !a.names.quietAt(op.Start).refs {
		w.may |= Str | Boolean | DualVar
	}
	return w
}

// wantsOfKeys is what a hash asks of the keys in the list from, up to the first value of which the number is not known.
func (a *Analysis) wantsOfKeys(from Operand, at OpID) (out []want) {
	r := a.run
	if from.kind != resultOf || r.ops[from.op].Kind != opList || r.ties || r.tied {
		return nil
	}
	n := 0
	for _, o := range r.ops[from.op].Args {
		least, most := r.number(o, at)
		if least != most {
			break
		}
		if n%2 == 0 && r.typeOf(o, at).list == nil && o.kind != literal {
			w, _ := takes(types.Str)
			w.Operand, w.says = o, keyText
			out = append(out, w)
		}
		n += most
	}
	return out
}

// wantsOfPlace is what op, which picks a place, asks of what it looks into and of its key.
func (a *Analysis) wantsOfPlace(op *Op) (out []want) {
	r, strict := a.run, a.names.quietAt(op.Start).refs
	args := op.Args
	if op.elem == 0 {
		return nil
	}
	if op.in == 0 && len(args) > 0 {
		kind, w := kindOfElem[op.elem], want{Operand: args[0]}
		w.fits, w.may = kind|Glob|GlobRef|Undef, Blessed&^Regex|refLeaf
		if kind == ScalarRef { // `$$r` of a qr// is its text
			w.fits |= Regex
		}
		if !strict {
			w.may |= Str | Boolean | DualVar
		}
		if strict && args[0].kind == resultOf && len(r.operand(args[0]).vars)+len(r.operand(args[0]).refs) == 0 { // nothing makes a container of it
			w.fits &^= Undef
		}
		w.says = notA(kind)
		out, args = append(out, w), args[1:]
	}
	if op.elem != '[' && op.elem != '{' || r.ties || r.tied {
		return out
	}
	for _, o := range args {
		t, says := types.Num, indexText
		if op.elem == '{' {
			t, says = types.Str, keyText
		}
		w, _ := takes(t)
		w.Operand, w.says = o, says
		if op.elem == '[' { // perl warns of a reference as an index, and of no other number
			if w.lost = 0; a.names.quietAt(op.Start).misc {
				w.fits |= Ref
			}
		}
		out = append(out, w)
	}
	return out
}

var kindOfElem = map[byte]Members{'$': ScalarRef, '@': ArrayRef, '%': HashRef, '[': ArrayRef, '{': HashRef}

// declaredOperand is what CORE.tpm says that operand i of an operator is.
func (op *Op) declaredOperand(i int) types.Type {
	name, fixity := op.spelled()
	var t types.Type
	for _, o := range coreSubs().Operators {
		if o.Name == name && o.Fixity == fixity && i < len(o.Sig.Params) && (name != "x" || o.Sig.Params[0].Type&types.List != types.List) { // that `x` repeats a list
			t |= o.Sig.Params[i].Type
		}
	}
	return t
}

// converts is whether the operator only asks that operand i be converted, as `0 + $x` does.
func converts(op *Op, i int) bool {
	if len(op.Args) != 2 || op.Args[1-i].kind != literal {
		return false
	}
	other := op.Args[1-i].fixed
	n, _ := other.numeric()
	switch name, _ := op.spelled(); name {
	case ".":
		return other.text == "" && other.kind == aString
	case "+":
		return n == 0 && other.kind == aNumber
	case "-":
		return i == 0 && n == 0 && other.kind == aNumber
	case "*":
		return n == 1 && other.kind == aNumber
	case "/":
		return i == 0 && n == 1 && other.kind == aNumber
	}
	return false
}

// looksNumeric is a string that perl reads as a number without a warning.
var looksNumeric = regexp.MustCompile(`^[\s\v]*(?:[+-]?(?:(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?|(?i:inf(?:inity)?|nan))|0 but true|-[\s\v])[\s\v]*$`)

// judge reports each operand that does not fit what reads it.
func (a *Analysis) judge(o Options) {
	if a.GaveUp() {
		return
	}
	r := a.run
	type place struct {
		start, end int
		says       wording
	}
	found, order := map[place][]finding{}, []place(nil)
	wants := a.findDemands()
	for i, id := range a.operations() {
		op := &r.ops[id]
		for _, f := range a.ofCall(id, op) {
			p := place{f.start, f.end, f.says}
			if found[p] == nil {
				order = append(order, p)
			}
			found[p] = append(found[p], f)
		}
		for _, w := range wants[i] {
			if a.atCalls(w, id) || a.noValue(w.Operand) {
				continue
			}
			f, ok := r.meets(w, id)
			if !ok {
				continue
			}
			p := place{w.start, w.end, w.says}
			if found[p] == nil {
				order = append(order, p)
			}
			found[p] = append(found[p], f)
		}
	}
	told := map[[2]int]bool{} // the arguments of which something is said: one coercion is one report
	for _, p := range order {
		if at := [2]int{p.start, p.end}; !p.says.own {
			a.report(o, found[p])
		} else if n := len(a.Diagnostics); !told[at] {
			a.report(o, found[p])
			told[at] = len(a.Diagnostics) > n
		}
	}
}

// noValue is whether o is an element of what surely has none, as `$r->{a}` of an array: perl dies there, which is all to say.
// An object of a `class` has none either.
func (a *Analysis) noValue(o Operand) bool {
	if o.kind != resultOf || a.run.ops[o.op].Kind != opPlace {
		return false
	}
	op := &a.run.ops[o.op]
	wants := a.wantsOfPlace(op)
	if op.in != 0 || len(wants) == 0 {
		return false
	}
	f, ok := a.run.meets(wants[0], o.op)
	return ok && (f.certain || f.got&^Object == 0) || a.noValue(op.Args[0])
}

// operations are those of the program that a run comes to, in a reading that perl takes.
func (a *Analysis) operations() []OpID {
	if a.live == nil {
		a.live = make([]OpID, 0, len(a.run.ops))
		for i := range a.run.ops {
			if op := &a.run.ops[i]; !op.looks && a.run.reached(op.block) && !a.leftOut(OpID(i), op) {
				a.live = append(a.live, OpID(i))
			}
		}
	}
	return a.live
}

// leftOut is whether op is in a reading that perl does not take, or in one of several that nothing settles.
func (a *Analysis) leftOut(id OpID, op *Op) bool {
	for n, arms := range a.run.forks {
		s := n.Span()
		if op.Start < s.Start || op.End > s.End || id > arms[len(arms)-1].op {
			continue
		}
		arm := slices.IndexFunc(arms, func(x Operand) bool { return id <= x.op })
		pick, ok := a.settled[n]
		if left := a.names.left(n); !ok || arm >= len(left) || left[arm] != pick {
			return true
		}
	}
	return false
}

// meets is what of the operand of w, for the operation at, does not fit. ok is false where no value arrives. Of a list,
// one that surely is there and fits nowhere is enough.
func (r *run) meets(w want, at OpID) (f finding, ok bool) {
	if w.kind == literal {
		f = w.judge(w.fixed.members())
	} else if t := r.typeOf(w.Operand, at); t.list != nil {
		for i := range min(t.list.sure, len(t.list.at)) {
			if f = w.judge(t.list.at[i].Members); f.certain && f.got != 0 {
				f.at = at
				return f, true
			}
		}
		f = w.judge(t.list.all().Members)
		f.certain = false
	} else {
		got := r.scalar(t).Members
		if w.kind == resultOf && r.ops[w.op].Kind == opNew && r.ops[w.op].Type.Members&(ArrayRef|HashRef|CodeRef) != 0 { // no code has it yet to bless it
			got &^= Blessed
		}
		v := w.v
		if w.kind == resultOf && r.ops[w.op].elem == '[' {
			v = r.ops[w.op].in // the array that it is an element of
		}
		if v > 0 && got&Undef != 0 && r.vars[v].rounds && r.firstRound(v, r.ops[at].block, at, map[blockID]bool{}) && r.eachRound(v, at) {
			got = Undef
		}
		f = w.judge(got)
	}
	f.at = at
	return f, f.got != 0
}

// firstRound is whether on each way to operation at, in block b, v has only what its `my` gave it, so that it surely is undef
// there the first time. seen is the blocks that are done.
func (r *run) firstRound(v varID, b blockID, at OpID, seen map[blockID]bool) bool {
	if q := r.version(v, b, at); q.about != entryFact {
		return q.about == afterFact && r.ops[q.a].Kind == opDeclare
	}
	for _, e := range r.blocks[b].preds {
		if r.reached(e.from) && !seen[e.from] {
			seen[e.from] = true
			if !r.firstRound(v, e.from, r.blocks[e.from].end, seen) {
				return false
			}
		}
	}
	return len(r.blocks[b].preds) > 0
}

// eachRound is whether a sub that declares v without a value cannot come back, and so be run again, without running operation id.
func (r *run) eachRound(v varID, id OpID) bool {
	seen := map[blockID]bool{r.ops[id].block: true}
	var skips func(at blockID) bool // whether a way that leaves its block out leads there from the `my`
	skips = func(at blockID) bool {
		if seen[at] || !r.reached(at) {
			return false
		}
		seen[at] = true
		return slices.ContainsFunc(r.vars[v].defs, func(d OpID) bool { return r.ops[d].Kind == opDeclare && r.ops[d].block == at }) ||
			slices.ContainsFunc(r.blocks[at].preds, func(e edge) bool {
				if e.test == none || r.ops[e.test].Kind != opFailed {
					return skips(e.from)
				}
				before := false // whether something has stopped the eval that had not come by
				r.deaths(&r.ops[e.test], func(d OpID) bool {
					in := r.ops[d].block
					before = (r.anytime || r.diesItself(d, &r.ops[d])) && (in == r.ops[id].block && d < id || skips(in))
					return !before
				})
				return before
			})
	}
	for i := range r.ops {
		if op := &r.ops[i]; op.Kind == opReturn && bodyID(op.Index) == r.vars[v].body && skips(op.block) {
			return false
		}
	}
	return true
}

// judge is what does not fit where a value is any of got.
func (w want) judge(got Members) finding {
	is := widestOf(got)
	return finding{want: w, got: got, bad: is &^ (w.fits | w.may), certain: !w.open && is&(w.fits|w.may) == 0}
}

// widestOf is m without what is there only as a part of a wider member. A reference to a scalar keeps that it may be one to a glob.
func widestOf(m Members) Members {
	for _, f := range [...]struct{ leaf, family Members }{
		{refLeaf, Ref}, {blessedLeaf, Blessed}, {strLeaf, Str}, {numericLeaf, numeric}, {numLeaf, Num}, {intLeaf, Int},
	} {
		if m&f.leaf != 0 {
			m = m&^f.family | f.leaf
		}
	}
	return m
}

// said is a value that was reported, by what gave it, where it fits nothing that wants an of. An undef fits none.
type said struct {
	what question
	of   types.Type
}

// again is whether the fault f, which has bad, is one that was reported on every way to it: a value that does not fit is
// one fault however often it is read.
func (a *Analysis) again(f finding, bad Members) bool {
	r, o := a.run, f.Operand
	if o.kind != variable {
		return false
	}
	at := r.ops[f.at].block
	q, ok := r.origin(o.v, at, f.at)
	if !ok {
		return false
	}
	key := said{q, f.of}
	if bad == Undef {
		key.of = types.Unknown
	}
	for b := at; ; b = r.over[b] {
		if slices.Contains(a.reported[key], b) {
			return true
		}
		if b == 0 || r.over[b] == none || r.over[b] == b {
			break
		}
	}
	if a.reported == nil {
		a.reported = map[said][]blockID{}
	}
	a.reported[key] = append(a.reported[key], at)
	return false
}

// report says what is wrong at one place, if anything is and it is worth saying.
func (a *Analysis) report(o Options, all []finding) {
	r, f := a.run, all[0]
	for _, x := range all[1:] {
		f.got, f.bad, f.certain = f.got|x.got, f.bad|x.bad, f.certain && x.certain
	}
	if f.certain && f.bad != 0 && r.inOneContext(all) {
		f.certain = false
	}
	unsure := Members(0) // a text that may be no number
	if f.of&types.Num != 0 {
		unsure = f.got & f.may & dirty
	}
	refused, lost := f.bad&^f.lost, f.bad&f.lost
	quiet := a.names.quietAt(f.start)
	if !f.says.dies && !f.says.own { // of an argument, the sub that reads it has the say
		if quiet.uninitialized {
			refused &^= Undef
		}
		if quiet.numeric && f.of&types.Num != 0 {
			refused &^= Str | Glob
			unsure = 0
		}
	}
	if f.unsure {
		if refused != 0 && f.certain && lost == 0 {
			a.say(f, refused, 0, "")
		}
		return
	}
	at := make([]OpID, len(all))
	for i, x := range all {
		at[i] = x.at
	}
	if refused != 0 && f.certain && lost == 0 {
		f.unsure = r.byCall(f.Operand, refused, at...) || r.guarded(f.Operand, at)
		a.say(f, refused, 0, "")
		return
	}
	if given := r.givenAt(f.Operand); given != 0 {
		refused, unsure = refused&(given|Undef), unsure&given
	}
	for _, m := range [...]Members{refused & Undef, refused &^ Undef, unsure} {
		if m == 0 {
			continue
		}
		asked := o.WarnPossibleMismatch
		if m == Undef {
			asked = o.WarnPossibleUndef
		}
		var from []cause
		worth := asked || m == Undef && !f.open && f.got&Scalar != Scalar // to be said if one line gives it
		for _, x := range all {
			if worth && x.got&m != 0 {
				why := r.why(x.Operand, x.at, x.got&m, !asked)
				if m == Undef && r.isThere(x.Operand, x.at) {
					why = slices.DeleteFunc(why, func(c cause) bool { return c.empty })
				}
				from = append(from, why...)
			}
		}
		if m == unsure && f.got&^dirty == 0 && !f.open {
			f.unsure = r.byCall(f.Operand, m, at...) || r.guarded(f.Operand, at)
			a.say(f, m, 0, "")
			return
		}
		if worth && m == refused&^Undef { // what gives both what fits and what does not only leaves open which
			for _, x := range all {
				open := r.why(x.Operand, x.at, x.got&x.fits, false)
				from = slices.DeleteFunc(from, func(c cause) bool { return slices.Contains(open, c) })
			}
		}
		if m == Undef && f.handle && (!asked || f.of&types.Str == 0) {
			continue
		}
		if i := slices.IndexFunc(from, func(c cause) bool { return c.reason == written && c.end > 0 }); i >= 0 {
			a.say(f, m, 1+from[i].start, a.guard(f, m))
			return
		}
		if asked && len(from) > 0 && f.got&Scalar != Scalar && !slices.ContainsFunc(from, func(c cause) bool { return c.reason == unseen }) {
			a.say(f, m, 0, a.guard(f, m))
			return
		}
	}
	if lost != 0 && o.WarnLossyCoercion {
		a.lossy(f)
	}
}

// givenAt is what the callers give at the place in `@_` that o reads, as the type of `$_[0]{x}` does not tell the
// elements of `@_` apart, or 0 where o is no such read, or where something may change `@_`.
func (r *run) givenAt(o Operand) Members {
	if o.kind != resultOf {
		return 0
	}
	p := &r.ops[o.op]
	if p.Kind != opPlace || p.in == 0 || p.index < 0 || r.vars[p.in].argsOf == none || slices.ContainsFunc(r.ops, func(op Op) bool {
		return slices.Contains(op.writes, p.in) || slices.Contains(op.lends, p.in) ||
			(op.Kind == opWrite || op.Kind == opFill || op.Kind == opMove) && op.Args[0].kind == resultOf && r.ops[op.Args[0].op].in == p.in
	}) {
		return 0
	}
	given := r.ask(question{argsFact, int32(r.vars[p.in].argsOf), 0})
	if given.none() {
		return 0
	}
	return given.values().position(p.index).Members
}

// guard is the test that rules bad out of an argument that is a variable, or nothing.
func (a *Analysis) guard(f finding, bad Members) string {
	name := string(a.names.src[f.start:f.end])
	switch {
	case !f.says.call && !f.says.own || !aScalar.MatchString(name):
	case bad == Undef && f.bad == Undef:
		return fmt.Sprintf(guarded, "defined", name)
	case bad&Ref == 0 && f.got&Ref != 0 && f.got&Ref&^f.fits == 0:
		return fmt.Sprintf(guarded, "ref", name)
	}
	return ""
}

var aScalar = regexp.MustCompile(`^\$\w+$`)

// typeName is what m is called in a report.
func typeName(m Members) string {
	var t types.Type
	if m&Scalar == Scalar {
		return types.Scalar.String()
	}
	for _, d := range memberNames {
		if m&d.is == d.is {
			t |= d.of
		}
	}
	return t.String()
}

// memberNames is each member as types.Type has it, which knows of an object only that it is one.
var memberNames = []struct {
	of types.Type
	is Members
}{
	{types.Undef, Undef}, {types.Boolean, False}, {types.Str, strLeaf}, {types.Str, numericLeaf}, {types.Str, emptyLeaf}, {types.Num, numLeaf}, {types.Int, intLeaf},
	{types.Inf, Inf}, {types.NaN, NaN}, {types.DualVar, DualVar}, {types.Glob, Glob}, {types.Ref, refLeaf},
	{types.ScalarRef, scalarRefLeaf}, {types.GlobRef, GlobRef}, {types.ArrayRef, ArrayRef}, {types.HashRef, HashRef}, {types.CodeRef, CodeRef},
	{types.Regex, Regex}, {types.BlessedRef, BlessedScalar}, {types.BlessedRef, BlessedArray}, {types.BlessedRef, BlessedHash},
	{types.BlessedRef, BlessedCode}, {types.BlessedRef, BlessedGlob}, {types.BlessedRef, Object}, {types.BlessedRef, blessedLeaf},
}

// say reports f, of which bad is what is wrong. undefAt is 1 + the byte that gives it, where only one way there does.
func (a *Analysis) say(f finding, bad Members, from int, hint string) {
	if a.again(f, bad) {
		return
	}
	d := source.Diagnostic{StartByte: uint32(f.start), EndByte: uint32(f.end), Code: f.says.code, Severity: f.says.weight(f, bad),
		Message: f.says.message(f, bad), Suggestion: hint, UndefAt: from}
	if f.unsure {
		d.Message += onlySome
	}
	if f.says.call {
		if rests := a.names.other[a.run.ops[f.at].Start]; rests != nil {
			if rests.Module == "" {
				return
			}
			d.Unread = *rests
			d = resting(d)
		}
	}
	if f.unsure {
		d.Severity, d.Kept = source.Info, cmp.Or(d.Kept, strings.TrimSuffix(d.Message, onlySome))
	}
	if bad&Undef != 0 && from == 0 && !f.missing {
		causes := a.run.why(f.Operand, f.at, Undef, false)
		if i := slices.IndexFunc(causes, func(c cause) bool { return c.reason == started }); i >= 0 {
			d.Severity = source.Info
			d.Message += fmt.Sprintf(unlessGiven, a.run.vars[causes[i].v].name)
		}
	}
	if from > 0 {
		d.Severity, d.Kept = source.Info, cmp.Or(d.Kept, d.Message)
		d.Message += onOnePath(1+bytes.Count(a.names.src[:from-1], []byte("\n")), bad)
		if bad == Undef {
			d.Suggestion = testItsUndef
		}
	}
	a.Diagnostics = append(a.Diagnostics, d)
}

func (a *Analysis) lossy(f finding) {
	a.Diagnostics = append(a.Diagnostics, source.Diagnostic{StartByte: uint32(f.start), EndByte: uint32(f.end), Code: source.CodeLossyCoercion,
		Severity: source.Warning, Message: lossyText(f)})
}

// spelled is how the operator is written, and whether it stands before its operand.
func (op *Op) spelled() (name, fixity string) {
	name = cmp.Or(operatorNames[op.Name], op.Name)
	if len(op.Args) == 1 && op.Name != "text" {
		return name, "prefix"
	}
	return name, "infix"
}

// operatorNames are those of the operators that lowering calls otherwise.
var operatorNames = map[string]string{"text": ".", "neg": "-", "integer neg": "-", "integer +": "+", "integer -": "-", "integer *": "*",
	"integer /": "/", "integer %": "%", "integer <=>": "<=>", "old++": "++", "old--": "--"}
