// ABOUTME: Multi selection: which of a name's typed signatures a call picks, by arity and argument types.
// ABOUTME: Three outcomes -- a selected candidate, an undecided join of candidates, a failure.

package types

import (
	"fmt"
	"slices"
	"strings"
)

// Outcome is what selection over a name's candidates concluded.
type Outcome int

const (
	// Failed: no candidate accepts the call. It has no type.
	Failed Outcome = iota

	// Selected: one candidate is the call's.
	Selected

	// Undecided: the call site cannot decide between candidates, so its
	// type is the join of theirs.
	Undecided
)

// Selection is the result of Select. Candidate is the selected candidate's
// index, -1 unless the outcome is Selected; Returns is the call's type,
// Unknown on failure.
type Selection struct {
	Outcome   Outcome
	Candidate int
	Returns   Type
}

// Select picks the candidate for a call in context ctx with arguments of
// types args, RFC 0001 "Multi declarations". Of the candidates the call
// fits, those whose return type answers ctx are taken ("Context selects by
// return type"; see Taking). Of those, the most specific wins (perigrin,
// 2026-10-02): the one whose parameters are all subtypes of every other's,
// as multi dispatch does in Raku, CLOS and Julia. When the call site cannot decide
// -- an argument of unknown type fits more than one candidate, or none is
// most specific -- the call's type is the join of theirs. Argument types
// only decide between candidates: a single candidate whose arity fits is
// selected whatever its arguments' types, and an argument fitting none of
// several leaves the call undecided. A call whose arity no candidate takes
// fails, and is never joined.
//
// ctx is the context the call is in: ScalarCtx (BooleanCtx is the same),
// ListCtx or VoidCtx, or UnknownCtx when the call site has not determined
// it. An undetermined context rules nothing out: the call is what each
// determined context would select, and when they differ, the call site
// cannot decide, so it is the join of theirs.
func Select(cands []Signature, args []Type, ctx Context) Selection {
	return SelectShaped(cands, args, "", ctx)
}

// SelectShaped is Select for a call whose operands' shapes the call site
// states, RFC 0001 "Operators that fork": shapes[i] is `@` when the i'th
// operand is a parenthesised list, `(1,2) x 2`, and `$` otherwise. The
// parenthesis is a parse fact, so types cannot stand in for it. A `@`
// parameter takes only a `@` operand. A `$` parameter takes either, as perl
// evaluates a parenthesised list in scalar context: `my $x = (1,2) x 2` is
// `22`. Candidates taking every `@` operand as a list rule out those taking
// one as a scalar, before the most specific is sought. With no shapes
// stated, as for a call to a sub, none is ruled out by shape.
func SelectShaped(cands []Signature, args []Type, shapes string, ctx Context) Selection {
	if ctx == UnknownCtx {
		return selectAnyContext(cands, args, shapes)
	}
	fit := Taking(cands, args, shapes, ctx)
	if len(fit) == 0 {
		// A parameter type is its argument's coercion target (RFC 0001,
		// "What a parameter type means"), so argument types decide only
		// between candidates and never rule a call out: when none fits,
		// the call is taken as one whose argument types are unknown, and
		// the call site reports the coercion. A backslashed container
		// coerces nothing, so a mismatch there still rules a candidate out,
		// before context chooses among those left.
		//
		// Only the arguments coercedArgs finds unfit for every coercing
		// candidate are taken as Unknown: one that already fits some of
		// them keeps its own type, so it can still decide most-specific
		// below -- IO/Handle.pm's `qualify($_[0], caller)`, where $_[0] is
		// proven a Ref and `caller`'s List fits neither candidate's
		// `Optional[Str] $pkg`, still selects qualify's Ref candidate.
		var kept []int
		var coercing []Signature
		for i, c := range cands {
			if c.fitsContainers(args) {
				kept, coercing = append(kept, i), append(coercing, c)
			}
		}
		kept, coercing = coercibleTo(kept, coercing, args)
		args = coercedArgs(coercing, args)
		for _, j := range Taking(coercing, args, shapes, ctx) {
			fit = append(fit, kept[j])
		}
	}
	if len(fit) == 0 {
		return Selection{Outcome: Failed, Candidate: -1}
	}
	if len(fit) == 1 || !unknownDiscriminates(cands, fit, args) {
		if best, ok := mostSpecific(cands, fit, len(args)); ok {
			return Selection{Outcome: Selected, Candidate: best, Returns: cands[best].Returns}
		}
	}
	joined := Unknown
	for _, i := range fit {
		joined = Join(joined, cands[i].Returns)
	}
	return Selection{Outcome: Undecided, Candidate: -1, Returns: joined}
}

// coercibleTo narrows the coercion retry's candidates, coercing at the
// indexes kept, to those every misfit argument coerces to: an argument
// that fits none of them is converted to the parameter that can take it,
// so Cwd::chdir's `Optional[Str]` candidate takes a HashRef, which
// stringifies, and its handle candidate does not. A union parameter
// takes what coerces to any member that is a coercion target, as
// coercesToMember says. When no candidate takes every misfit, every one
// is kept.
func coercibleTo(kept []int, coercing []Signature, args []Type) ([]int, []Signature) {
	misfit := coercedArgs(coercing, args)
	var keptTo []int
	var to []Signature
	for j, c := range coercing {
		takes := c.accepts(len(args))
		for i, a := range misfit {
			takes = takes && (a != Unknown || args[i] == Unknown || coercesToMember(args[i], c.paramType(i)))
		}
		if takes {
			keptTo, to = append(keptTo, kept[j]), append(to, c)
		}
	}
	if len(to) == 0 {
		return kept, coercing
	}
	return keptTo, to
}

// coercesToMember reports whether from coerces to to or to one of its
// members that is a coercion target: Str|Undef takes a Scalar as Str
// does, Str|FileHandle takes a HashRef as its Str, and FileHandle, with
// no coercion target among its members, takes none. Nor does BlessedRef,
// for the Regex it holds: perl makes no object of a string there.
func coercesToMember(from, to Type) bool {
	if IsCoercible(from, to) {
		return true
	}
	for target, domain := range coercionTargets {
		if to&target == target && IsSubtype(from, domain) && !(target == Regex && to&BlessedRef == BlessedRef) {
			return true
		}
	}
	return false
}

// coercedArgs is args for the coercion retry: a position whose argument
// already fits some candidate of coercing keeps that argument's own
// type, and only a position fitting none of them is taken as Unknown.
// A candidate coercedArgs reached only through fitsContainers's vacuous
// "no aliased parameter to rule it out" -- a zero-parameter one beside
// arguments its arity alone will exclude -- has no opinion on any
// position, and is skipped rather than consulted. So is one whose arity
// does not accept the call at all: paramType(i) clamps past its last
// parameter, so a one-argument candidate would otherwise vouch for
// position 1 of a two-argument call it cannot take (Socket's
// `sockaddr_in`, a two-arg `(Int, Str)` beside a one-arg `(Str)`
// overload for the packed form).
func coercedArgs(coercing []Signature, args []Type) []Type {
	out := slices.Clone(args)
	for i, a := range out {
		if a == Unknown {
			continue
		}
		fits := false
		for _, c := range coercing {
			if len(c.Params) > 0 && c.accepts(len(args)) && IsSubtype(a, c.paramType(i)) {
				fits = true
				break
			}
		}
		if !fits {
			out[i] = Unknown
		}
	}
	return out
}

// unknownDiscriminates reports whether args has an Unknown argument at a
// position where fit's candidates' parameter types actually differ: only
// there can the missing information change which candidate is most
// specific. An Unknown at a position every fit candidate takes the same
// way -- Encode::encode's $encoding, `Str|BlessedRef` on both candidates --
// cannot: whichever type the argument turns out to be, every fit
// candidate takes it identically, so it decides nothing between them.
func unknownDiscriminates(cands []Signature, fit []int, args []Type) bool {
	for i, a := range args {
		if a != Unknown {
			continue
		}
		first := cands[fit[0]].paramType(i)
		for _, j := range fit[1:] {
			if cands[j].paramType(i) != first {
				return true
			}
		}
	}
	return false
}

// SelectInvoked is SelectShaped for a call that writes an invocant, the
// first of args: sort's comparison routine, `sort byname @x`. Only the
// candidates that take an invocant take it, as byInvocant views them, and
// Candidate indexes cands.
func SelectInvoked(cands []Signature, args []Type, shapes string, ctx Context) Selection {
	view, orig := byInvocant(cands, true)
	sel := SelectShaped(view, args, shapes, ctx)
	if sel.Outcome == Selected {
		sel.Candidate = orig[sel.Candidate]
	}
	return sel
}

// selectAnyContext is SelectShaped in a context the call site has not
// determined: the candidate every determined context selects, if they
// agree, and otherwise the join of what each takes.
func selectAnyContext(cands []Signature, args []Type, shapes string) Selection {
	var taken []Selection
	for _, ctx := range []Context{ScalarCtx, ListCtx, VoidCtx} {
		if sel := SelectShaped(cands, args, shapes, ctx); sel.Outcome != Failed {
			taken = append(taken, sel)
		}
	}
	if len(taken) == 0 {
		return Selection{Outcome: Failed, Candidate: -1}
	}
	if !slices.ContainsFunc(taken, func(sel Selection) bool { return sel != taken[0] }) && taken[0].Outcome == Selected {
		return taken[0]
	}
	joined := Unknown
	for _, sel := range taken {
		joined = Join(joined, sel.Returns)
	}
	return Selection{Outcome: Undecided, Candidate: -1, Returns: joined}
}

// Taking is the candidates of cands, by index, a call in context ctx with
// arguments of types args and operands of the given shapes can be, before
// the most specific is sought: those that take its arity, argument types
// and shapes, then of those the ones Answering ctx, then of those the ones
// taking every `@` operand as a list, if any do. Context comes before
// shape: `my $x = (1,2) x 2` is `22`, the Str candidate's, though the List
// one takes the parenthesised operand as a list.
func Taking(cands []Signature, args []Type, shapes string, ctx Context) []int {
	var fit []int
	for i, c := range cands {
		if takes, _ := c.takesShapes(shapes); takes && c.accepts(len(args)) && c.fits(args) {
			fit = append(fit, i)
		}
	}
	fit = answering(cands, fit, ctx)
	asLists := slices.DeleteFunc(slices.Clone(fit), func(i int) bool {
		_, lists := cands[i].takesShapes(shapes)
		return !lists
	})
	if len(asLists) > 0 {
		return asLists
	}
	return fit
}

// Answering is the candidates of cands, by index, that answer a call in
// context ctx, RFC 0001 "Context selects by return type": those whose
// return type answers ctx (see Signature.Answers), or, when none does,
// every one, whose result the context coerces as it coerces any value --
// grep's List is a count in scalar context. Void context is a form of
// scalar context (perlglossary, "void context"), so with no Void candidate
// it is answered as scalar context is. No candidate answers UnknownCtx, a
// context the call site has not determined.
func Answering(cands []Signature, ctx Context) []int {
	all := make([]int, len(cands))
	for i := range cands {
		all[i] = i
	}
	return answering(cands, all, ctx)
}

// answering is Answering over the candidates among.
func answering(cands []Signature, among []int, ctx Context) []int {
	if ctx == UnknownCtx {
		return nil
	}
	wants := []Context{ctx}
	if ctx == VoidCtx {
		wants = append(wants, ScalarCtx)
	}
	for _, want := range wants {
		matched := slices.DeleteFunc(slices.Clone(among), func(i int) bool { return cands[i].Answers() != want })
		if len(matched) > 0 {
			return matched
		}
	}
	return among
}

// Answers is the calling context s's return type answers: VoidCtx for
// Void, ListCtx for a list -- a return holding an Array or a Hash, as
// List, List[...], Array and Hash do -- and ScalarCtx for any other
// stated return. A list is not a subtype test: Scalar <: List, so every
// scalar return is under List too. UnknownCtx when s states no return.
func (s Signature) Answers() Context {
	switch {
	case s.Returns == Void:
		return VoidCtx
	case s.Returns&(Array|Hash) != 0:
		return ListCtx
	case s.Returns == Unknown:
		return UnknownCtx
	}
	return ScalarCtx
}

// mostSpecific is the candidate of fit as specific as every other, if one
// is, for a call of n arguments.
func mostSpecific(cands []Signature, fit []int, n int) (int, bool) {
	for _, i := range fit {
		if !slices.ContainsFunc(fit, func(j int) bool { return !cands[i].asSpecific(cands[j], n) }) {
			return i, true
		}
	}
	return -1, false
}

// asSpecific reports whether, for a call of n arguments, each of s's
// parameter types is a subtype of o's.
func (s Signature) asSpecific(o Signature, n int) bool {
	for i := range n {
		if !IsSubtype(s.paramType(i), o.paramType(i)) {
			return false
		}
	}
	return true
}

// Arity is the number of arguments s's own Params take: least is its
// required parameter count, and unbounded is whether a slurpy parameter
// admits any count past that. It excludes Invocant, as a call's
// comma-separated arguments do.
func (s Signature) Arity() (least int, unbounded bool) {
	for _, p := range s.Params {
		if p.Required {
			least++
		}
		if p.Slurpy() {
			unbounded = true
		}
	}
	return least, unbounded
}

// accepts reports whether s takes n arguments: at least its required
// parameters, and no more than it has unless one is a slurpy. A required
// slurpy, `List @list = die`, takes at least one. The n arguments are a
// call's comma-separated ones, which write no invocant, so a candidate
// whose invocant is required takes none.
func (s Signature) accepts(n int) bool {
	if s.Invocant != nil && s.Invocant.Required {
		return false
	}
	least, slurpy := s.Arity()
	return n >= least && (slurpy || n <= len(s.Params))
}

// Accepts reports whether some candidate takes a call of n arguments, in
// any context: the arity half of Select. A call that writes an invocant
// counts it among its n, as Ambiguity's byInvocant does.
func Accepts(cands []Signature, n int) bool {
	for _, written := range []bool{false, true} {
		view, _ := byInvocant(cands, written)
		if slices.ContainsFunc(view, func(c Signature) bool { return c.accepts(n) }) {
			return true
		}
	}
	return false
}

// fits reports whether every argument's type is a subtype of its
// parameter's (RFC 0001, "What a parameter type means"). A parameter that
// states no type takes any argument, and an argument of unknown type may be
// any parameter's; arguments past the last parameter are the slurpy's.
func (s Signature) fits(args []Type) bool {
	for i, a := range args {
		if a != Unknown && !IsSubtype(a, s.paramType(i)) {
			return false
		}
	}
	return true
}

// fitsContainers is fits over s's backslashed container parameters only,
// `Hash \%h`: perl takes the container the caller writes and coerces
// nothing, refusing `each $x` at compile time. A candidate with no
// parameters has no container; its arity rules it out.
func (s Signature) fitsContainers(args []Type) bool {
	if len(s.Params) == 0 {
		return true
	}
	for i, a := range args {
		if s.Params[min(i, len(s.Params)-1)].Alias && a != Unknown && !IsSubtype(a, s.paramType(i)) {
			return false
		}
	}
	return true
}

// takesShapes reports whether s takes operands of the given shapes, a `@`
// parameter only a `@` operand, and whether it takes every `@` operand as
// a list.
func (s Signature) takesShapes(shapes string) (takes, asLists bool) {
	asLists = true
	for i, shape := range shapes {
		list := len(s.Params) > 0 && s.Params[min(i, len(s.Params)-1)].Sigil == '@'
		if list && shape != '@' {
			return false, false
		}
		asLists = asLists && (list || shape != '@')
	}
	return true, asLists
}

// paramType is the type the i'th argument is taken as: its parameter's,
// the slurpy's past the end, and Any where no type is stated.
func (s Signature) paramType(i int) Type {
	p := s.Params[min(i, len(s.Params)-1)]
	if p.Type == Unknown {
		return Any
	}
	return p.Type
}

// Ambiguity reports a pair of candidates with no single most specific one
// for some call, RFC 0001 "Multi declarations": `(Int $a, Num $b)` beside
// `(Num $a, Int $b)`, both fitting two Ints. A pair is ambiguous for n
// arguments when both take n, every parameter's types overlap, neither is
// strictly more specific, and no third candidate takes exactly the overlap
// -- `(Int $a, Int $b)` decides the call above. Identical candidates are
// ambiguous: each is as specific as the other, and neither is more.
//
// A call either writes an invocant or does not (RFC 0001, "Builtins that
// keep their own parse"), so candidates are compared over each kind of
// call apart: sort's `(Code|Str $by: List @list)` and `(List @list = die)`
// share none.
func Ambiguity(cands []Signature) error {
	for _, written := range []bool{false, true} {
		view, orig := byInvocant(cands, written)
		most := 0
		for _, c := range view {
			most = max(most, len(c.Params))
		}
		for i := range view {
			for j := i + 1; j < len(view); j++ {
				// A slurpy takes any count past its parameters, so one past
				// the longest stands for them all.
				for n := range most + 2 {
					if overlap, ok := ambiguous(view, i, j, n); ok {
						return fmt.Errorf("candidates %s and %s are ambiguous for (%s)", cands[orig[i]].params(), cands[orig[j]].params(), overlap)
					}
				}
			}
		}
	}
	return nil
}

// byInvocant is the candidates that take a call which writes an invocant,
// or which writes none, each as a signature over that call's arguments,
// with the index in cands of the candidate it stands for. A written
// invocant is the call's first argument. A required invocant takes only a
// call that writes one; one with a default, print's, takes either.
func byInvocant(cands []Signature, written bool) (view []Signature, orig []int) {
	for i, c := range cands {
		switch {
		case written && c.Invocant != nil:
			inv := *c.Invocant
			inv.Required = true
			c.Params = append([]Param{inv}, c.Params...)
		case !written && (c.Invocant == nil || !c.Invocant.Required):
		default:
			continue
		}
		c.Invocant = nil
		view, orig = append(view, c), append(orig, i)
	}
	return view, orig
}

// ambiguous reports whether candidates i and j are ambiguous for n
// arguments, and the argument types both fit. Only a third candidate
// answering the same context can decide between them. Candidates whose
// return types answer different contexts share no call: context selects
// between them.
func ambiguous(cands []Signature, i, j, n int) (string, bool) {
	a, b := cands[i], cands[j]
	if !a.accepts(n) || !b.accepts(n) || a.Answers() != b.Answers() {
		return "", false
	}
	if a.asSpecific(b, n) != b.asSpecific(a, n) {
		return "", false
	}
	overlap := make([]Type, n)
	names := make([]string, n)
	for k := range n {
		overlap[k] = a.paramType(k) & b.paramType(k)
		if overlap[k] == 0 {
			return "", false
		}
		names[k] = overlap[k].String()
	}
	for k, c := range cands {
		if k != i && k != j && c.accepts(n) && c.takesExactly(overlap) && c.Answers() == a.Answers() {
			return "", false
		}
	}
	return strings.Join(names, ", "), true
}

// takesExactly reports whether s's parameter types are exactly ts.
func (s Signature) takesExactly(ts []Type) bool {
	for i, t := range ts {
		if s.paramType(i) != t {
			return false
		}
	}
	return true
}

// params renders s's parameter list as a .tpm states it, `(Int $a, Num $b)`
// or, with an invocant, `(Code $c: List @l)`.
func (s Signature) params() string {
	ps := make([]string, len(s.Params))
	for i, p := range s.Params {
		ps[i] = p.decl()
	}
	if s.Invocant != nil {
		return "(" + s.Invocant.decl() + ": " + strings.Join(ps, ", ") + ")"
	}
	return "(" + strings.Join(ps, ", ") + ")"
}

// decl renders p as a .tpm states it, without its default: `Int $a`, or
// `Array \@a` for an aliased parameter.
func (p Param) decl() string {
	if p.Type == Unknown {
		return p.Variable()
	}
	return p.Type.String() + " " + p.Variable()
}
