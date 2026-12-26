// ABOUTME: The codes a corpus case may record for a refusal: the chart's reasons, and infer's codes for what the chart accepts.
// ABOUTME: refusalCodes is our parser's answer about a source, which the runner, the ratchet and the citation check read.

package conformance

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// RefusalCode names why our parser refuses a source: a reason of the chart's (forest.Refusal's Reason), or the code of
// an infer error that stands for a refusal perl makes and the chart does not.
type RefusalCode string

// chartReasons are the reasons the chart refuses a source with, each with what it says.
// TestRefusalCodesHoldEveryChartReason reads them back from the chart's source.
var chartReasons = map[RefusalCode]string{
	"lex-unmapped": "a token that is no terminal of perl's grammar where it stands",
	"grammar":      "no rule of perl's grammar takes the token there",
	"scope":        "a reading exists only if a word nothing declares, or a feature not on, is taken as there",
	"precedence":   "every reading breaks an operator's precedence or associativity",
}

// inferCodes are the infer errors that count as refusals. Its other errors are findings about a program that parses.
var inferCodes = map[RefusalCode]string{
	infer.CodeCallArity:     "a call with a count of arguments its prototype, or the builtin, does not take",
	infer.CodeRefScalarSlot: "an operand that is no scalar lvalue where perl takes a reference to one",
}

// knownCode is whether a corpus case may record code.
func knownCode(code RefusalCode) bool {
	return chartReasons[code] != "" || inferCodes[code] != ""
}

// refusalCodes is every code our parser refuses src with, in source order for infer's: the chart's one reason, or the
// codes of infer's errors where the chart accepts. No perl is resolved, so the answer is the same on every machine. An
// error is our parser failing to judge src at all, which is no refusal: the chart gives a table that does not build as a
// reason too, and that is no code.
func refusalCodes(src string) ([]RefusalCode, error) {
	a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeSource("case.pl", []byte(src))
	if refused := (*infer.NodeRefusal)(nil); errors.As(err, &refused) {
		code := RefusalCode(refused.Reason)
		if chartReasons[code] == "" {
			return nil, fmt.Errorf("%w, which is no reason in chartReasons", err)
		}
		return []RefusalCode{code}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []RefusalCode
	for _, d := range a.Diagnostics {
		if code := RefusalCode(d.Code); d.Severity == infer.Error && inferCodes[code] != "" {
			out = append(out, code)
		}
	}
	return out, nil
}

// joinCodes renders refusal codes for a message, each named once and in
// order, so a file refusing four times for one reason does not print it
// four times.
func joinCodes(codes []RefusalCode) string {
	if len(codes) == 0 {
		return "no refusal"
	}
	var seen []string
	for _, c := range codes {
		if !slices.Contains(seen, string(c)) {
			seen = append(seen, string(c))
		}
	}
	return strings.Join(seen, ", ")
}

// citationErrors is what is wrong with the refusal f records, given the codes our parser refuses its source with. A
// recorded refusal carries its reason (`refuses:`, an issue or "unfiled") and its code, and the code is one our parser
// gives. A refusal by token fact alone has no code to name: the facts are its record, and naming a code would claim a
// refusal the parser does not make.
func citationErrors(f *File, codes []RefusalCode) []string {
	if f.Refuses == "" {
		if f.RefusalCode != "" {
			return []string{fmt.Sprintf("names refusal %s and records no reason", f.RefusalCode)}
		}
		return nil
	}
	switch {
	case f.RefusalCode != "" && !knownCode(f.RefusalCode):
		return []string{fmt.Sprintf("names refusal %s, which is neither a reason of the chart nor an infer refusal code", f.RefusalCode)}
	case f.RefusalCode != "" && !slices.Contains(codes, f.RefusalCode):
		return []string{fmt.Sprintf("names refusal %s, but our parser gives %s", f.RefusalCode, joinCodes(codes))}
	case f.RefusalCode == "" && len(codes) > 0:
		return []string{fmt.Sprintf("refuses (%s) with %s and names no code", f.Refuses, joinCodes(codes))}
	case len(codes) == 0 && len(f.TokenFacts) == 0:
		return []string{fmt.Sprintf("refuses (%s), but our parser accepts it and it has no token fact", f.Refuses)}
	}
	return nil
}
