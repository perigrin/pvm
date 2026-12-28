// ABOUTME: The form of the type inference engine's findings, which internal/source declares, and SuggestGuard.
// ABOUTME: SuggestGuard says which test would make a value fit where it does not.

package infer

import (
	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// Severity, Diagnostic and Undeclared are source's, under the names this package's callers know.
type (
	Severity   = source.Severity
	Diagnostic = source.Diagnostic
	Undeclared = source.Undeclared
)

const (
	Error   = source.Error
	Warning = source.Warning
	Info    = source.Info

	CodeArityMismatch    = source.CodeArityMismatch
	CodeTypeMismatch     = source.CodeTypeMismatch
	CodeCoercionMismatch = source.CodeCoercionMismatch
	CodeUnknownBuiltin   = source.CodeUnknownBuiltin
	CodeLossyCoercion    = source.CodeLossyCoercion

	CodeCallArity     = source.CodeCallArity
	CodeRefScalarSlot = source.CodeRefScalarSlot
	CodeStrictSubs    = source.CodeStrictSubs // listed in NodeAnalysis.Strict, and never used to rule a reading out
	CodeStrictVars    = source.CodeStrictVars
	CodeAmbiguous     = source.CodeAmbiguous
)

// FormatDiagnostic is source's.
var FormatDiagnostic = source.FormatDiagnostic

// SuggestGuard returns a guard suggestion string for a type mismatch where
// actual is the variable's current type and expected is what the callee
// requires. Returns empty string when no guard can help.
//
// Each candidate guard is tried in priority order. A guard is only suggested
// if applying its narrowing to actual would make the result compatible with
// expected. Compatibility is checked two ways:
//   - types.TypeSatisfies(narrowed, expected) — standard subtype/polymorphic check
//   - types.IsSubtype(expected, narrowed) — "expected fits within narrowed",
//     handles cases where narrowed is a broad union that lost polymorphic status
//     (e.g. Scalar &^ Undef is not in polymorphicMasks but still contains Int)
//
// Priority order (first match wins):
//  1. defined() guard — narrows by removing Undef bit
//  2. ref() guard — narrows to Ref mask
//  3. builtin::is_bool() guard — narrows to Bool
//  4. No match → empty string
func SuggestGuard(varName string, actual, expected types.Type) string {
	if varName == "" {
		return ""
	}

	// Priority 1: defined() — would removing Undef make actual compatible?
	// Skip when narrowing would produce an empty set (pure Undef with no
	// other type bits cannot become the expected type by removing Undef).
	if actual&types.Undef != 0 && expected&types.Undef == 0 {
		narrowed := actual &^ types.Undef
		if narrowed != 0 && guardNarrowingSatisfies(narrowed, expected) {
			return "Add guard: if (defined(" + varName + ")) { ... }"
		}
	}

	// Priority 2: ref() — would narrowing to Ref make actual compatible?
	if actual&types.Ref != 0 {
		narrowed := actual & types.Ref
		if guardNarrowingSatisfies(narrowed, expected) {
			return "Add guard: if (ref(" + varName + ")) { ... }"
		}
	}

	// Priority 3: builtin::is_bool() — would narrowing to Bool help?
	if actual&types.Boolean != 0 {
		narrowed := actual & types.Boolean
		if guardNarrowingSatisfies(narrowed, expected) {
			return "Add guard: if (builtin::is_bool(" + varName + ")) { ... }"
		}
	}

	return ""
}

// guardNarrowingSatisfies checks whether a narrowed type is compatible with
// the expected type. It uses TypeSatisfies first (handles polymorphic types
// and standard subtype checks), then falls back to checking if expected is
// a subtype of narrowed. The fallback handles cases like Scalar &^ Undef:
// a broad union that lost its polymorphic status in polymorphicMasks but
// still contains the expected type's bits (e.g. Int is a subtype of
// Scalar &^ Undef).
//
// This is a best-effort heuristic. The IsSubtype fallback can suggest
// guards that do not fully resolve the mismatch when the narrowed type is
// a non-polymorphic union broader than expected (e.g. Num|Undef narrowed
// to Num still fails TypeSatisfies(Num, Int)). Today this is rare because
// most variables are typed Scalar (polymorphic). As the type system gains
// precision, consider extending polymorphicMasks to cover common narrowed
// unions so both SuggestGuard and the inference engine agree.
func guardNarrowingSatisfies(narrowed, expected types.Type) bool {
	if types.TypeSatisfies(narrowed, expected) {
		return true
	}
	return types.IsSubtype(expected, narrowed)
}
