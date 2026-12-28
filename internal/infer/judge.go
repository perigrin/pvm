// ABOUTME: The judgements of the walk that need no tree, over types and CORE.tpm's signatures alone: options, operand checks, returns.
// ABOUTME: Nothing here reads a tree: the walk over the chart's Node hands them types.

package infer

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// sigilTypes is a declared variable's type before anything narrows it.
var sigilTypes = map[string]types.Type{"$": types.Scalar, "@": types.Array, "%": types.Hash}

// Options controls how analysis reports what it could not determine.
type Options struct {
	// Strict makes an un-inferred value satisfy nothing rather than
	// everything. By default Unknown behaves as TypeScript's `any` — it
	// passes every check, so the checker goes quiet exactly where it knows
	// least. Under Strict it behaves as TypeScript's `unknown`: a value whose
	// type could not be determined must be narrowed before it is used.
	//
	// There is ONE Unknown, and it is a status rather than a diagnosis. A
	// value reaches it by two quite different routes:
	//
	//   the question was never asked — `unlink` has no entry in the builtin
	//   signature table, so nothing was consulted and nothing came back. That
	//   is a gap in PSC's knowledge and it is fixable by adding the entry.
	//
	//   the question was asked and has no answer — `my $line = <$T>` was
	//   analysed and Perl does not determine the type statically. No table
	//   will fix that; it is a property of the language.
	//
	// Inference can distinguish these AT THE POINT IT RUNS, because it knows
	// whether it consulted anything. The stored Unknown cannot: once written
	// it carries no record of the route, and every consumer sees the same
	// value. Strict mode operates on the stored status, so it reports both
	// alike — correctly, since for the purpose of "must this be narrowed
	// before use?" the answer is yes either way.
	//
	// Telling the two apart in REPORTING would mean recording the route at
	// inference time rather than splitting the type. That is worth doing —
	// it separates a PSC to-do list from an irreducible property of Perl —
	// and it is not what this flag does.
	Strict bool

	// WarnLossyCoercion reports a coercion perl makes silently but that
	// loses the value: a reference or an object where a Str or a number is
	// expected, whose string HASH(0x...) or address does not give the
	// referent back, and a Str of unknown content where a number is
	// expected. By default they are accepted, as perl 5.42 -w accepts
	// `print $hashref`, `$hashref + 1` and `"$]" < 5.016`. A string
	// literal known not to be numeric is reported either way, as perl warns
	// on `"abc" + 1`.
	WarnLossyCoercion bool

	// WarnPossibleUndef reports an Undef from a declared call's return
	// that the call's own arguments do not prove (perigrin, 2026-10-20,
	// "possible-undef unless proven"): any Undef a declaration states as
	// one of several outcomes -- a single candidate's own union return
	// (Scalar::Util::blessed's `(Any $ref) Str|Undef`, so `blessed($obj)
	// eq 'Foo'` is silent by default whatever $obj is) exactly as a
	// multi's widest, catch-all candidate (Scalar::Util::reftype,
	// refaddr) -- is accepted rather than reported by default, the same
	// way an Unknown argument itself is. Under WarnPossibleUndef it is
	// reported as an ordinary coercion mismatch. Only a resolved return
	// the call's own arguments force outright, with no other outcome
	// left at all (List::Util::sum's `()` candidate, the only one zero
	// arguments admit), is not this: it reports either way, as it
	// always has, since the declaration alone did not decide it -- the
	// call did.
	WarnPossibleUndef bool

	// WarnPossibleMismatch reports an argument whose union type has a
	// member that fits the parameter, beside one that does not
	// (perigrin, 2026-10-21): the same loss of precision
	// WarnPossibleUndef forgives for a declared call's Undef, extended
	// to a declared call's non-Undef union return. Symbol::qualify's
	// Ref candidate returns the reference it was given, unchanged
	// (ScalarRef, ArrayRef, HashRef, CodeRef or BlessedRef alongside
	// GlobRef), so IO/Handle.pm:516's `tell qualify($_[0], caller) if
	// ref($_[0])` sees a Ref where tell's Glob-only parameter wants a
	// GlobRef -- psc knows only that the value is some reference, never
	// which kind, though it is in fact always a GlobRef there. By
	// default this is accepted, the same way an Unknown argument itself
	// is; under WarnPossibleMismatch it is reported as an ordinary
	// mismatch. An argument whose union has no fitting member at all is
	// not this, and still reports either way, as it always has: Undef
	// is never a fitting member on its own, so a union whose only
	// problem bit is Undef is WarnPossibleUndef's business, not this
	// one's -- Sys::Syslog.pm:562's Undef|Boolean argument, with Undef
	// removed already a Boolean fitting Boolean|Int, still reports.
	WarnPossibleMismatch bool

	// Loaded is what the chart's loader found for the file AnalyzeNode
	// types: the declarations its use statements bring, by position. Nil
	// where the file was parsed without the loader, as if it imported
	// nothing. Only AnalyzeNode reads it.
	Loaded *load.Result

	// Index is the project index AnalyzeNode types a call into another
	// module through; nil for none. Only AnalyzeNode reads it.
	Index *NodeProjectIndex

	// Untrusted is the names, without sigil or package, that text taken
	// out of the file may assign or declare. No type is known of what
	// has one: a variable is any its sigil allows, and a call has none.
	Untrusted map[string]bool
}

// satisfies reports whether actual satisfies required under opts.
//
// This is the single place strictness is applied, so the difference between
// the two modes stays one function rather than a flag threaded through every
// walk site.
func (o Options) satisfies(actual, required types.Type) bool {
	if o.Strict {
		return types.TypeSatisfiesStrict(actual, required)
	}
	return types.TypeSatisfies(actual, required)
}

// skipUnknownOperand reports whether an operand of the given type should be
// passed over without checking. Permissively an un-inferred operand is skipped
// to avoid false positives; strictly it is exactly what we want to report.
func (o Options) skipUnknownOperand(actual types.Type) bool {
	return actual == types.Unknown && !o.Strict
}

// operandMismatch is the judgement checkOperand makes of one operand
// of op, whose type is actual where the operator expects expected: the
// severity and message of the coercion mismatch to report, and whether
// there is one. side is "left" or "right".
func operandMismatch(opts Options, actual, expected types.Type, op, side string) (Severity, string, bool) {
	// A scalar-context operator imposes that context on its operand, and an
	// aggregate in scalar context is its element count: `@fields == 3` and
	// `while (@_ > 1)` are the ordinary idiom, not type errors. Apply the
	// context before judging the operand.
	//
	// This narrows ONLY the aggregate bits — a reference is one value in any
	// context and still cannot be a number, so `$hashref + 1` is unaffected.
	//
	// The test is whether the operator wants an AGGREGATE, not whether its
	// expected type intersects List: under the arity ordering Scalar <: List,
	// so List contains Num's bits and `expected & List` is non-zero for every
	// scalar operator. Only an operator whose expected type is List itself
	// takes an aggregate without imposing scalar context.
	// Narrow only a genuine aggregate. Applying this to a broad type such as
	// Any would strip its Array and Hash bits and hand back the remaining
	// union, which then satisfies nothing — turning a type that accepted
	// everything into one that accepts nothing.
	if expected != types.List && (actual == types.Array || actual == types.Hash || actual == types.List) {
		if narrowed, ok := types.NarrowByContext(actual, types.ScalarCtx); ok {
			actual = numified(narrowed, expected)
		}
	}

	if opts.skipUnknownOperand(actual) {
		return 0, "", false
	}

	// Skip logical and assignment operators — they accept any type.
	if expected == types.Any {
		return 0, "", false
	}

	if opts.satisfies(actual, expected) {
		return 0, "", false
	}

	// Severity follows the COERCION, not the operator.
	//
	// If perl will convert the value and the conversion is defined, the code
	// runs and does something specific — `0 .. 3.7` is (0 1 2 3), `"ab" x 2.9`
	// is "abab", `$level / 8` really is 2.5 and `"\t" x 2.5` is two tabs. The
	// paper calls Num -> Int a coercion that truncates toward zero, not a
	// failure, and perl emits no warning of its own. Calling that an error
	// claims the program is broken when the language defines the behaviour.
	//
	// A REFERENCE is the other case, and IsCoercible alone does not separate
	// it: perl numifies a reference too, but to its ADDRESS. `$hashref + 1`
	// measured 94453646558489 — not a numeric interpretation of the value, the
	// way 3.7 -> 3 is, but a fact about where it happens to live. This is the
	// paper's own argument for references not being in Str, applied to Num.
	// So the conversion has to preserve a value, which means both sides must
	// be in the non-reference scalar family.
	//
	// Undef is excluded from that family here, and perl's own diagnostics are
	// the reason: it warns "Use of uninitialized value" for `undef + 1` and
	// says NOTHING for `0 .. 3.7` or `"ab" x 2.9`. Undef is not a value being
	// converted, it is the absence of one, so it keeps Error severity while
	// truncation drops to Warning.
	//
	// An OBJECT is included, and it is the one case where the answer depends
	// on code PSC cannot see. A class declaring `use overload '0+'` has a
	// real conversion — measured, `$money + 1` is 6 — while a plain blessed
	// hashref numifies to its address like any other reference. Resolving
	// which requires finding the class, so the honest severity is the one
	// that does not assert the conversion is impossible. The paper is equally
	// careful here: an overloaded object is still NOT a Num, because the
	// conversion runs out of the type and nothing converts back, so this
	// stays a diagnostic either way.
	//
	// Comparison operators stay a warning regardless, since they execute via
	// coercion in every case.
	severity := Error
	valueLike := types.Boolean | types.Str | types.DualVar | types.BlessedRef
	if types.IsCoercible(actual, expected) &&
		types.IsSubtype(actual, valueLike) && types.IsSubtype(expected, valueLike) {
		severity = Warning
	}
	switch op {
	case "==", "!=", "<", ">", "<=", ">=", "<=>":
		severity = Warning
	}

	return severity, fmt.Sprintf("%s operand of %q: expected %s, got %s", side, op, expected, actual), true
}

// builtinArgType returns the expected type for the i-th argument of a builtin
// whose CORE.tpm candidates are sigs: the join of what each candidate taking
// an i-th argument takes there. Choosing one candidate is RFC 0001 "Call
// sites"', so an argument some candidate takes is not a mismatch. A slurpy
// takes every trailing argument, and one stating an element type, `List[Str]
// @args`, takes each as that element. A slot that may be absent takes a
// written argument as its type less Void. Any where no candidate says.
func builtinArgType(sigs []types.Signature, i int) types.Type {
	t := types.Unknown
	for _, s := range sigs {
		if len(s.Params) == 0 {
			continue
		}
		p := s.Params[min(i, len(s.Params)-1)]
		if i >= len(s.Params) && !p.Slurpy() {
			continue
		}
		pt := p.Type
		if p.Element != types.Unknown {
			pt = p.Element
		}
		// An argument that is written is never absent, so an
		// `Optional[Int]` slot holds it to Int. Any is the permissive top,
		// not a union with Void, and stays Any.
		if !p.Slurpy() && pt != types.Any {
			pt &^= types.Void
		}
		if pt == types.Unknown {
			return types.Any
		}
		t = types.Join(t, pt)
	}
	if t == types.Unknown {
		return types.Any
	}
	return t
}

// shapedCallReturns is a call's type in context ctx from the candidates sigs
// that take arguments of types args and of the given shapes, one "$" or "@"
// each, falling back to builtinReturns when none does. The arguments' types
// choose between candidates and never rule one out, as types.Select says.
func shapedCallReturns(sigs []types.Signature, args []types.Type, shapes string, ctx types.Context) types.Type {
	for _, sh := range []string{shapes, ""} {
		if sel := types.SelectShaped(sigs, args, sh, ctx); sel.Outcome != types.Failed {
			return sel.Returns
		}
	}
	return builtinReturns(sigs, ctx)
}

// builtinReturns is a builtin call's type in context ctx from its
// candidates' declared return types: the join of those answering ctx, RFC
// 0001 "Context selects by return type", or of all of them when ctx is
// UnknownCtx. reverse is why: measured, `my @r = reverse "ab", "cd"` is
// ("cd","ab") and `my $s = reverse "ab", "cd"` is "dcba", where a list in
// scalar context would be a count. Selecting by argument types is RFC 0001
// "Call sites"', so a multi's call is otherwise the join of its
// candidates', as for a call site that cannot decide.
func builtinReturns(sigs []types.Signature, ctx types.Context) types.Type {
	t := types.Unknown
	if ctx == types.UnknownCtx {
		for _, s := range sigs {
			t = types.Join(t, s.Returns)
		}
		return t
	}
	for _, i := range types.Answering(sigs, ctx) {
		t = types.Join(t, sigs[i].Returns)
	}
	return t
}

// typeMismatchMessage produces a human-readable type mismatch message.
func typeMismatchMessage(name string, argIdx int, expected, actual types.Type) string {
	return "call to " + name + ": argument " + strconv.Itoa(argIdx+1) +
		" expects " + expected.String() + ", got " + actual.String()
}

// numericString is perl's looks_like_number for a string literal, as
// perl 5.42 -w measures it: silent on "3", " 3.5e2 ", "1.", "+.5", "inf",
// "-nan" and "0 but true", and warning on "abc", "", " ", "1e", "1abc",
// "0x10", "0b1" and "1_000".
var numericString = regexp.MustCompile(`^\s*(?:[+-]?(?:(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?|(?i:inf(?:inity)?|nan))|0 but true)\s*$`)

// numified is actual as a slot expecting expected judges it. perl numifies
// a Boolean to 1 or 0 without a warning: perl 5.42 -w, `"-" x (3 > 2)` is
// "-" and `(3 > 2) / 1` is 1. So where an Int or a Num is expected, a
// Boolean is the Int it becomes. It stringifies to "1" or "" as silently:
// `"" . (1 == 2)` is "", so where a Str is expected it is a Str, and so
// where a union holding Str is: `split((3 > 2), "a1b")` is ("a", "b"),
// as readLeg says. Where an
// Int is expected, perl truncates any number to one silently: perl 5.42
// -w is silent on `"ab" x 2.9`, `splice @h, 0, 2.5` and `1 << (20 / 8)`,
// so a Num there is the Int it becomes. A glob stringifies to its name
// as silently: perl 5.42 -w, `"" . *STDIN` is "*main::STDIN", so where a
// Str is expected a Glob is a Str. It is no number: `*STDIN + 0` warns,
// so where a Num is expected, which is a Str too, it is kept. Where a
// Regex is expected perl compiles the string, and loses nothing: perl
// 5.42.0 -w is silent on `"a" =~ "a"`, and warns of an undef there. A type
// that satisfies expected as it is, such as Scalar or Any,
// is kept whole. Elsewhere actual is returned as it is.
func numified(actual, expected types.Type) types.Type {
	if expected == types.Unknown || types.TypeSatisfies(actual, expected) {
		return actual
	}
	actual = readLeg(actual, expected, types.Boolean, types.Int)
	if actual&types.Glob != 0 && (types.IsSubtype(expected, types.Str) && !types.IsSubtype(expected, types.Num) || expected == types.Regex) {
		actual = actual&^types.Glob | types.Str
	}
	if expected == types.Regex && actual&types.Str != 0 {
		actual = actual&^types.Str | types.Regex
	}
	if expected&types.Num == types.Int && actual&types.Num != 0 {
		actual = actual&^types.Num | types.Int
	}
	return actual
}

// lostRef is the references a slot expecting expected turns into text that
// does not give them back. A Regex slot takes an object's overloaded qr,
// which loses nothing, and psc cannot see most overloads.
func lostRef(expected types.Type) types.Type {
	switch {
	case expected == types.Regex:
		return types.Ref &^ types.BlessedRef
	case types.IsSubtype(expected, types.Str):
		return types.Ref
	}
	return types.Unknown
}

// readLeg is actual with its member bit, a scalar perl reads as a string
// or as a number, replaced by what a slot expecting expected reads from
// it: a Str where expected admits a plain string, whether a Str or a
// union holding one, such as stat's Str|Glob, or where it is a Regex; num
// where expected admits only numbers, NaN and Inf among them, such as
// POSIX isinf's Num|NaN|Inf or select's Undef|Num; and bit as it is
// where expected admits neither. perl 5.42 -w is silent on
// `isinf(dualvar(5, "x"))` and `isfinite((3 > 2))`.
func readLeg(actual, expected, bit, num types.Type) types.Type {
	if actual&bit == 0 {
		return actual
	}
	switch {
	case expected == types.Regex, expected&(types.Str&^(types.Num|types.NaN|types.Inf)) != 0:
		return actual&^bit | types.Str
	case expected&types.Num != 0:
		return actual&^bit | num
	}
	return actual
}

// finite is actual checked as a finite value. Arithmetic is typed Num|Inf,
// and `**` Num|NaN|Inf, because it can overflow, but a value that only
// might be Inf or NaN is checked as the number it almost always is: perl
// 5.42 -w is silent on `my $q = 20 / 8; $q + 1`, on `"\t" x (20 / 8)` and
// on `2 ** 0.5 + 1`. Only a value known to be Inf or NaN, with no other
// numeric bit, is kept as it is, and so is still reported where a number
// is expected.
func finite(actual types.Type) types.Type {
	if actual&types.Num == 0 {
		return actual
	}
	return actual &^ (types.Inf | types.NaN)
}

// derefTypes is what a dereference yields: `@$r` and `$r->@*` the whole
// array, `%$r` and `$r->%*` the whole hash, and `$#$r` and `$#{$r}` the
// last index, an Int. Any other dereference, `$$r` included, is not typed.
var derefTypes = map[string]types.Type{"@": types.Array, "%": types.Hash, "$#": types.Int}

// refTypes is the reference `\` takes to a variable of each sigil: `\$x` is
// a ScalarRef, `\@a` an ArrayRef, `\%h` a HashRef, `\&f` a CodeRef and
// `\*FH` a GlobRef.
var refTypes = map[string]types.Type{
	"$": types.ScalarRef,
	"@": types.ArrayRef,
	"%": types.HashRef,
	"&": types.CodeRef,
	"*": types.GlobRef,
}

// spaceshipResult is `<=>`'s type, result, over operands typed l and r.
// CORE.tpm declares it Int|Undef, as perl gives undef when an operand is
// NaN, but a value that only might be NaN is compared as finite says:
// perl 5.42 -w is silent on `$sgn * ($re1 <=> $re2)`. Only an operand
// known to be NaN, or Inf|NaN, with no other numeric bit, keeps the Undef.
func spaceshipResult(l, r, result types.Type) types.Type {
	for _, t := range []types.Type{l, r} {
		if t&types.Num == 0 && t&types.NaN != 0 {
			return result
		}
	}
	return result &^ types.Undef
}

// compoundOf is compoundResult with sigs, op's CORE.tpm infix candidates, given: the walks read them each from
// where they read CORE.tpm.
func compoundOf(op string, old, r types.Type, sigs []types.Signature) types.Type {
	switch op {
	case "//=":
		if old != types.Unknown && old&types.Undef == 0 {
			return old
		}
		return types.Join(lessUndef(old), r)
	case "||=":
		return types.Join(lessUndef(old), r)
	case "&&=":
		return types.Join(old, r)
	}
	if len(sigs) > 0 {
		return builtinReturns(sigs, types.UnknownCtx)
	}
	return r
}

// lessUndef is t without its Undef. Any says that nothing is known of the value, so it stays: less one member it would
// say that the value may be any of the others, a Code and an IO too, which no slot takes. perl 5.42.0 -w is silent on
// `my $v = eval $s; my $w = $v || 1; $w + 1`.
func lessUndef(t types.Type) types.Type {
	if t == types.Any {
		return t
	}
	return t &^ types.Undef
}

// oneElement is one element of a container whose elements are elem.
func oneElement(elem types.Type) types.Type {
	if elem == types.Unknown || elem == types.Any {
		return types.Scalar
	}
	// An element is one value: an element of a List is not a List.
	if narrowed, ok := types.NarrowByContext(elem, types.ScalarCtx); ok {
		return narrowed
	}
	return elem
}

// argDirectedReturn is the type of a call to int, abs or scalar with nargs
// arguments, the first of type argType, which follows the argument rather
// than the signature; false for any other call.
func argDirectedReturn(name string, nargs int, argType types.Type) (types.Type, bool) {
	// int() truncates toward zero, so the result is an Int whatever went in —
	// measured, int(3.9) and int(-3.9) are both Int. This one does not depend
	// on the argument and could be a signature, except that Int is currently
	// spelled Num there.
	if name == "int" {
		return types.Int, true
	}

	// abs() follows its ARGUMENT: abs(-5) is Int and abs(-5.5) is Num.
	if name == "abs" && nargs == 1 {
		if argType == types.Unknown {
			return types.Unknown, false
		}
		if types.IsSubtype(argType, types.Num) {
			return argType, true
		}
		return types.Num, true
	}

	if name != "scalar" || nargs != 1 {
		return types.Unknown, false
	}
	if argType == types.Unknown {
		return types.Unknown, false
	}
	if narrowed, ok := types.NarrowByContext(argType, types.ScalarCtx); ok {
		return narrowed, true
	}
	return argType, true
}

// slotContext is the context the i-th argument of a builtin whose CORE.tpm
// candidates are sigs is evaluated in: list context when every candidate
// takes it into a slurpy, UnknownCtx otherwise.
//
// A `$` slot is left UnknownCtx, not scalar context, so an aggregate in
// one reaches checkArg as it is, which counts it as counted says or
// reports it where perl does, a ternary's arm included: perl 5.42 -w,
// `length(1 ? @a : "x")` warns "length() used on @a (did you mean
// "scalar(@a)"?)".
func slotContext(sigs []types.Signature, i int) types.Context {
	ctx := types.UnknownCtx
	for _, s := range sigs {
		if len(s.Params) == 0 {
			continue
		}
		p := s.Params[min(i, len(s.Params)-1)]
		if i >= len(s.Params) && !p.Slurpy() {
			continue
		}
		if !p.Slurpy() {
			return types.UnknownCtx
		}
		ctx = types.ListCtx
	}
	return ctx
}

// aliasedSlot reports whether one of sigs aliases argument i, as chomp's `\(@args)` and shift's `\@array` do, so
// the builtin may write it.
func aliasedSlot(sigs []types.Signature, i int) bool {
	return slices.ContainsFunc(sigs, func(s types.Signature) bool {
		return len(s.Params) > 0 && s.Params[min(i, len(s.Params)-1)].Alias
	})
}

// counted is actual, the type of an argument in a `$` slot of a builtin,
// as perl evaluates it there: in scalar context, where an array or a hash
// is its count. perl 5.42 -w is silent on `int(rand(@m))` and `my @e;
// srand(@e)`, "0 but true". An aggregate in a slot that refuses one keeps
// its type. Elsewhere actual is returned as it is.
func counted(refused bool, actual types.Type) types.Type {
	if (actual == types.Array || actual == types.Hash) && !refused {
		if narrowed, ok := types.NarrowByContext(actual, types.ScalarCtx); ok {
			return narrowed
		}
	}
	return actual
}

// flattenedSelect is types.Select for a call in context ctx with at least
// least arguments, an array or a hash among them holding the rest: the
// join of what each count the call may have selects, its arguments' types
// unknown, since a flattened list moves those after it. It fails only when
// no count does. A slurpy takes any count past its parameters, so one past
// the longest, or least if it is more, stands for them all.
func flattenedSelect(sigs []types.Signature, least int, ctx types.Context) types.Selection {
	joined, taken := types.Unknown, false
	for count := least; count <= flattenedMost(sigs, least); count++ {
		if sel := types.Select(sigs, make([]types.Type, count), ctx); sel.Outcome != types.Failed {
			joined, taken = types.Join(joined, sel.Returns), true
		}
	}
	if !taken {
		return types.Selection{Outcome: types.Failed, Candidate: -1}
	}
	return types.Selection{Outcome: types.Undecided, Candidate: -1, Returns: joined}
}

// flattenedMost is the largest count flattenedSelect tries for a call
// with at least least arguments: one past the longest candidate, which
// stands for every count a slurpy takes, or least if it is more.
func flattenedMost(sigs []types.Signature, least int) int {
	most := 0
	for _, s := range sigs {
		most = max(most, len(s.Params))
	}
	return max(least, most+1)
}

// placedCandidate is the one candidate a call with at least least
// arguments selects at every count flattenedSelect tries, its leading
// arguments of the types placed and the rest unknown; false when no
// count selects one, or two counts select different ones, or a count
// cannot decide.
func placedCandidate(sigs []types.Signature, placed []types.Type, least int, ctx types.Context) (int, bool) {
	chosen := -1
	for count := least; count <= flattenedMost(sigs, least); count++ {
		args := make([]types.Type, count)
		copy(args, placed)
		sel := types.Select(sigs, args, ctx)
		switch {
		case sel.Outcome == types.Failed:
		case sel.Outcome == types.Undecided || chosen >= 0 && chosen != sel.Candidate:
			return -1, false
		default:
			chosen = sel.Candidate
		}
	}
	return chosen, chosen >= 0
}

// handleSatisfies reports whether actual may be the handle a filehandle
// slot -- one whose expected type holds Glob -- takes. A handle is a Glob,
// a GlobRef (`open my $fh` gives one), or an IO handle object such as an
// IO::File, and a Scalar may hold either of the last two. perl 5.42 -w is
// silent on a lexical handle and an IO::File in seek, read, stat and
// close. A value that cannot be a handle, a HashRef or an Int, is not one.
func (o Options) handleSatisfies(actual, expected types.Type) bool {
	if expected&types.Glob == 0 {
		return false
	}
	handle := expected | types.FileHandle | types.BlessedRef
	return o.satisfies(actual, handle) || o.satisfies(actual, handle&types.Scalar)
}

// builtinArgActual is an argument's type as the builtin name takes it.
// scalar's argument is in the scalar context the builtin exists to impose,
// so an aggregate there is its count: measured, `scalar(@a)` on (1,2,3) is
// 3. Another `$` slot takes an aggregate as the mistake perl calls it:
// `length(@a)` warns "did you mean scalar(@a)?" and `defined(@a)` does not
// compile. As in operandMismatch, only a genuine aggregate narrows.
func builtinArgActual(name string, actual types.Type) types.Type {
	if name != "scalar" || (actual != types.Array && actual != types.Hash && actual != types.List) {
		return actual
	}
	if narrowed, ok := types.NarrowByContext(actual, types.ScalarCtx); ok {
		return narrowed
	}
	return actual
}

// argumentSeverity mirrors the operator rule for builtin arguments: a
// conversion that is defined and preserves a value is a warning, and one that
// cannot happen at all is an error.
//
// An OBJECT is the case this exists for. A class declaring `use overload '0+'`
// has a real numeric conversion — `int($money)` is a defined operation — and
// PSC cannot see whether a given class declares one without resolving it
// across files. Reporting an error asserts the conversion is impossible.
func argumentSeverity(actual, expected types.Type) Severity {
	valueLike := types.Boolean | types.Str | types.DualVar | types.BlessedRef
	if types.IsCoercible(actual, expected) &&
		types.IsSubtype(actual, valueLike) && types.IsSubtype(expected, valueLike) {
		return Warning
	}
	return Error
}

// argSatisfies reports whether a builtin argument of type actual may fill
// a slot expecting expected: as it is, as a handle, or as finite and
// numified judge it. An Unknown one is not checked unless Strict.
func (o Options) argSatisfies(actual, expected types.Type) bool {
	return o.skipUnknownOperand(actual) || o.satisfies(actual, expected) || o.handleSatisfies(actual, expected) ||
		o.satisfies(numified(finite(actual), expected), expected)
}

// possibleMismatch reports whether actual, in a slot expecting expected,
// is accepted by default under WarnPossibleMismatch (perigrin,
// 2026-10-21): "an argument whose union type has at least one member
// that fits the parameter is a possible mismatch." It never excuses a
// Undef bit itself: that is the possible-undef rule's own narrower
// business, and a fitting member elsewhere must never hide an Undef
// that rule alone would not forgive (perigrin, 2026-10-21, "a fitting
// member must never hide Undef"). Its one caller, excusesMismatch,
// hands it actual with that bit already removed, and only once actual
// as a whole fails expected.
//
// Then a single bit of it fitting on its own -- Symbol::qualify's Ref return,
// with its ScalarRef, ArrayRef, HashRef, CodeRef and BlessedRef members
// beside the GlobRef that fits -- counts as a possible mismatch: psc
// knows only that the value is some reference, never which kind, the
// same loss of precision possible-undef forgives for a declared call's
// Undef. A union with no fitting member at all, by the same bit-by-bit
// test, is still an outright coercion mismatch.
//
// A bit that is itself a subtype of Str is never a member for this
// purpose, whatever expected is: Str's own bits (Int, a bare numLeaf, a
// bare strLeaf, NaN, Inf) are a hierarchy, not alternative kinds the way
// Ref's are, and Str is excluded from the polymorphic, might-secretly-
// be-narrower treatment for exactly the same reason (types.go's
// polymorphicMasks comment) -- treating them as members would turn
// `abs("abc")` silent, since Str's own Int bit trivially fits Num.
func (o Options) possibleMismatch(actual, expected types.Type) bool {
	if o.WarnPossibleMismatch || actual == types.Unknown || expected == types.Unknown {
		return false
	}
	for bit := types.Type(1); bit != 0; bit <<= 1 {
		if bit == types.None || types.IsSubtype(bit, types.Str) {
			continue
		}
		if actual&bit != 0 && o.argSatisfies(bit, expected) {
			return true
		}
	}
	return false
}

// warningsOff is the warning categories PSC maps a diagnostic to that a
// `no warnings` has turned off. perl 5.42 -w, measured: `no warnings
// "uninitialized"` silences "Use of uninitialized value" in `"x" . $u`,
// `$u + 1`, `lc($u)` and `waitpid($u, 0)`, and `no warnings "numeric"`
// silences "Argument isn't numeric" for `"abc" + 1`, `"abc" < 5` and
// `*STDOUT + 1`. Neither silences "Not a GLOB reference" for close({}),
// which perl dies with.
type warningsOff struct {
	uninitialized, numeric bool
}

// set turns the categories words names off, for `no warnings`, or back on,
// for `use warnings`. No word, "all", or FATAL or NONFATAL alone names
// both, and a use turns `-category` off, as perl 5.42.0's warnings.pm has
// it. No other category holds either: `no warnings "io"` changes nothing.
func (w *warningsOff) set(off bool, words []string) {
	if len(words) == 0 || len(words) == 1 && (words[0] == "FATAL" || words[0] == "NONFATAL") {
		words = []string{"all"}
	}
	for _, c := range words {
		off := off
		if rest, ok := strings.CutPrefix(c, "-"); ok {
			c, off = rest, true
		}
		switch c {
		case "all":
			w.uninitialized, w.numeric = off, off
		case "uninitialized":
			w.uninitialized = off
		case "numeric":
			w.numeric = off
		}
	}
}

// silenced reports whether a `no warnings` in force turns off the warning
// perl gives for a value of type actual where expected is wanted: once
// the parts of actual its categories cover are taken away, Undef for
// uninitialized and a string or a glob in a numeric slot for numeric,
// what is left satisfies expected. A dualvar in what is left is read as
// lossyCoercion reads it, as readLeg says: perl 5.42 -w is silent on
// `no warnings 'uninitialized'; $x + 1` for $x a dualvar or undef. A
// mismatch with any other part is still reported.
func (o Options) silenced(off warningsOff, actual, expected types.Type) bool {
	if !off.uninitialized && !off.numeric {
		return false
	}
	rest := numified(readLeg(finite(actual), expected, types.DualVar, types.Num), expected)
	if off.uninitialized {
		rest &^= types.Undef
	}
	if off.numeric && types.IsSubtype(expected, types.Num) {
		rest &^= types.Str&^types.Num | types.Glob
	}
	return rest == types.Unknown || o.satisfies(rest, expected) || o.handleSatisfies(rest, expected)
}

// quotePattern is the pattern inside a match, substitution or qr quote
// token: `(\d+)` from `/(\d+)/`, `m{(\d+)}x` and `s/(\d+)/x/g` alike. A
// bracketing delimiter nests, and a backslash escapes the character after
// it. "" when tok is not such a token.
func quotePattern(tok string) string {
	body := []rune(strings.TrimLeft(strings.TrimLeft(tok, "mqrs"), " \t\n"))
	if len(body) == 0 {
		return ""
	}
	open := body[0]
	closer := map[rune]rune{'(': ')', '[': ']', '{': '}', '<': '>'}[open]
	if closer == 0 {
		closer = open
	}
	depth := 0
	for i := 1; i < len(body); i++ {
		switch r := body[i]; {
		case r == '\\':
			i++
		case r == open && closer != open:
			depth++
		case r == closer && depth > 0:
			depth--
		case r == closer:
			return string(body[1:i])
		}
	}
	return ""
}

// numericFormatType reports the type of a format string that consists of
// exactly one numeric conversion and nothing else.
func numericFormatType(format string) (types.Type, bool) {
	if len(format) < 2 || format[0] != '%' {
		return types.Unknown, false
	}
	body := format[1:]

	// Flags that do not introduce non-numeric characters. "-" is excluded:
	// left-justification pads with TRAILING SPACES, so the result is not a
	// bare number even though it still numifies.
	for len(body) > 0 && (body[0] == '0' || body[0] == '+' || body[0] == ' ') {
		body = body[1:]
	}
	// Width and precision.
	for len(body) > 0 && (body[0] >= '0' && body[0] <= '9' || body[0] == '.') {
		body = body[1:]
	}
	if len(body) != 1 {
		return types.Unknown, false
	}

	switch body[0] {
	case 'd', 'i', 'u':
		return types.Int, true
	case 'f', 'e', 'g':
		return types.Num, true
	}
	return types.Unknown, false
}

// captureGroups returns the body of each top-level capture group in a pattern,
// in order. Non-capturing groups (?:...) and lookarounds are skipped, since
// they do not consume a $N.
func captureGroups(pattern string) []string {
	var groups []string
	depth := 0
	var current []rune
	capturing := []bool{}

	runes := []rune(pattern)
	for i := 0; i < len(runes); i++ {
		c := runes[i]

		if c == '\\' && i+1 < len(runes) {
			if depth > 0 {
				current = append(current, c, runes[i+1])
			}
			i++
			continue
		}

		switch c {
		case '(':
			isCap := !(i+1 < len(runes) && runes[i+1] == '?')
			capturing = append(capturing, isCap)
			depth++
			if depth == 1 && isCap {
				current = nil
			} else if depth > 1 {
				current = append(current, c)
			}
		case ')':
			if depth > 0 {
				depth--
				wasCap := capturing[len(capturing)-1]
				capturing = capturing[:len(capturing)-1]
				if depth == 0 && wasCap {
					groups = append(groups, string(current))
					current = nil
				} else if depth > 0 {
					current = append(current, c)
				}
			}
		default:
			if depth > 0 {
				current = append(current, c)
			}
		}
	}
	return groups
}

// isNumericOnlyGroup reports whether a capture group's body can match nothing
// but digits.
//
// Deliberately narrow: only \d and [0-9] with the usual quantifiers. Anything
// it does not recognise stays Str, because a wrong Int here would claim a
// capture is numeric when it can hold letters — and unlike the reverse, that
// is a claim perl contradicts.
func isNumericOnlyGroup(body string) bool {
	if body == "" {
		return false
	}
	rest := body
	saw := false
	for len(rest) > 0 {
		switch {
		case strings.HasPrefix(rest, `\d`):
			rest = rest[2:]
			saw = true
		case strings.HasPrefix(rest, "[0-9]"):
			rest = rest[5:]
			saw = true
		case strings.HasPrefix(rest, "+"), strings.HasPrefix(rest, "*"),
			strings.HasPrefix(rest, "?"):
			rest = rest[1:]
		case strings.HasPrefix(rest, "{"):
			end := strings.Index(rest, "}")
			if end < 0 {
				return false
			}
			rest = rest[end+1:]
		default:
			return false
		}
	}
	return saw
}
