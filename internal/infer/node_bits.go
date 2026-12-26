// ABOUTME: Which form of `&`, `|`, `^` and `~` perl runs, the one on numbers or the one on strings, as the walk can tell.
// ABOUTME: It reads how each operand was made and the bitwise feature; CORE.tpm says what each form takes and gives.

package infer

import (
	"slices"

	"tamarou.com/pvm/internal/types"
)

// bitForms is the candidates sigs of a bit operator, the one on numbers and the one on strings; false for the
// candidates of any other operator.
func bitForms(sigs []types.Signature) (num, str []types.Signature, ok bool) {
	for i, s := range sigs {
		switch s.Params[len(s.Params)-1].Type {
		case types.Int:
			num = sigs[i : i+1]
		case types.Str:
			str = sigs[i : i+1]
		}
	}
	return num, str, len(sigs) == 2 && num != nil && str != nil
}

// bitForm is the one of sigs, the candidates of an operator over operands, that perl runs. perl 5.42.0 combines two
// strings, `"12" | "3"` being "32", and takes both operands as numbers where one is a number, or under the bitwise
// feature. Where it cannot be told, known is false and sigs are both; an operator with no such forms keeps its sigs.
func (w *nodeWalk[N]) bitForm(sigs []types.Signature, operands ...N) (taken []types.Signature, known bool) {
	num, str, ok := bitForms(sigs)
	switch {
	case !ok:
		return sigs, true
	case w.bitwise == featureOn || slices.ContainsFunc(operands, w.madeNumber):
		return num, true
	case w.bitwise == featureOff && !slices.ContainsFunc(operands, func(n N) bool { return !w.madeString(n) }):
		return str, true
	}
	return sigs, false
}

// numberType is whether t is a number's type, a Boolean's too: perl reads one as a number here.
func numberType(t types.Type) bool {
	return t != types.Unknown && types.IsSubtype(t, types.Num|types.NaN|types.Inf|types.Boolean)
}

// madeNumber is whether perl made what n gives as a number. Its type does not say: a string of digits is an Int where
// a guard or a pattern found them, `$1` of `(\d+)`, and stays a string to the bit operators.
func (w *nodeWalk[N]) madeNumber(n N) bool {
	if items, ok := w.parenthesized(n); ok {
		return len(items) == 1 && w.madeNumber(items[0])
	}
	u, rule := w.unwrap(n)
	switch nodeRules[rule] {
	case rVariable:
		sigil, name, ok := w.variable(u)
		if ok && sigil == "$" {
			sym, held := w.st.Lookup(sigil + name)
			return held && sym.number
		}
		return ok // the count of an array or a hash
	case rAssign:
		_, _, plain := w.assignment(u)
		_, list := w.lists[u.ID()]
		return plain && list // the count of a list assignment
	case rArylen, rThing:
		return numberType(w.typeOf(u))
	case rBinop:
		return !w.core.yieldsOperand(w.text(u.Child(0, 1))) && numberType(w.typeOf(u))
	case rPrefix:
		if op := w.text(u.Child(0, 0)); op == "-" || op == "+" {
			return w.madeNumber(u.Child(0, 1)) // `-"foo"` is "-foo", and `+"12"` a string still
		}
		return numberType(w.typeOf(u))
	case rBuiltin:
		name, _, _ := w.builtinCall(u)
		_, overridden := w.overriding(name, u.Span().Start)
		// By what CORE.tpm says it gives: `sprintf("%d", 5)` is typed an Int, and scalar gives what it is given.
		return !overridden && numberType(builtinReturns(w.core.builtin(name), types.UnknownCtx))
	}
	return false
}

// madeString is whether perl made what n gives as a string, and nothing has used it as a number since: a literal or an
// operator's string. A variable is never known to, since any use of it as a number changes what `|` does with it.
func (w *nodeWalk[N]) madeString(n N) bool {
	if items, ok := w.parenthesized(n); ok {
		return len(items) == 1 && w.madeString(items[0])
	}
	u, rule := w.unwrap(n)
	if w.typeOf(u) != types.Str {
		return false
	}
	switch nodeRules[rule] {
	case rThing, rPrefix:
		return true
	case rBinop:
		return builtinReturns(w.core.operator(w.text(u.Child(0, 1)), "infix"), types.UnknownCtx) == types.Str
	case rBuiltin:
		return u.Children(0) == 1 && w.thing(w.text(u.Child(0, 0))) == types.Str // a string that interpolates
	}
	return false
}
