// ABOUTME: The §6.8.4 anti-cascade rule: one syntax error, at most one diagnostic.
// ABOUTME: parseErrors finds the reported errors, diagFilter cools down and caps them, gateTypes drops type diagnostics inside them.

package psc

import (
	"slices"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/parse"
)

const (
	maxParseDiagnostics = 20 // hard cap per publication
	errorCooldownBytes  = 40 // suppress an error starting this close to the last one's end
)

// CodeMissingToken is the code of a diagnostic for a token the parser
// synthesized because the source did not supply it: a `}`, `)`, `]`, `;` or
// identifier (a Missing node with no refusal code).
const CodeMissingToken = "missing_token"

// diagFilter admits syntax diagnostics in source order (§6.8.4). One is made
// per analysis, so its count and cooldown never carry over between
// publications or documents.
type diagFilter struct {
	lastErrorEnd uint32
	count        int
}

// admit reports whether d is published: not past the cap, and, after the
// first, starting at least errorCooldownBytes after the last admitted end.
func (f *diagFilter) admit(d infer.Diagnostic) bool {
	if f.count >= maxParseDiagnostics {
		return false
	}
	if f.count > 0 && d.StartByte < f.lastErrorEnd+errorCooldownBytes {
		return false
	}
	f.lastErrorEnd = d.EndByte
	f.count++
	return true
}

// span is a byte range [start, end) of the source.
type span struct{ start, end uint32 }

// parseErrors is every reported syntax error in root's tree, in source
// order: each refusal perl shares (perlRefuses), each Missing node for a
// token, and each Error or Missing node whose code is not catch-all,
// missing_operand among them (R-g). A catch-all node is structure only and
// reports nothing (R-a′); any other refusal is a gap in the parser and
// reports nothing either. Nothing inside a refusal is reported again: a
// Missing `}` inside an unclosed_brace Unknown, or a refusal surfaced under
// a catch-all Error, is part of that one error.
//
// gates holds, per error, the span no type diagnostic may come from: the
// innermost statement holding it, so `$u + 1` in `my $y = $u + 1 + ;` is
// gated though the Missing operand is zero-width after it, or the error's
// own span where that reaches further.
func parseErrors(root *parse.Node) (errs []infer.Diagnostic, gates []span) {
	var walk func(n, stmt *parse.Node)
	walk = func(n, stmt *parse.Node) {
		if n.Kind == parse.Statement {
			stmt = n
		}
		var d infer.Diagnostic
		switch {
		case n.Refused():
			if parse.CatchAll(n.Refusal) || n.Kind == parse.Unknown && !perlRefuses[n.Refusal] {
				return
			}
			d = infer.Diagnostic{Code: string(n.Refusal), Message: "perl refuses this: " + parse.RefusalSites[n.Refusal].What}
		case n.Kind == parse.Missing:
			what := "an identifier"
			if n.Text != "" {
				what = "`" + n.Text + "`"
			}
			d = infer.Diagnostic{Code: CodeMissingToken, Message: "missing " + what}
		default:
			for _, c := range n.Children {
				walk(c, stmt)
			}
			return
		}
		d.StartByte, d.EndByte, d.Severity = uint32(n.Start), uint32(n.End), infer.Error
		errs = append(errs, d)
		g := span{d.StartByte, d.EndByte}
		if stmt != nil {
			g = span{min(g.start, uint32(stmt.Start)), max(g.end, uint32(stmt.End))}
		}
		gates = append(gates, g)
	}
	walk(root, nil)
	return errs, gates
}

// filterParse is what diagFilter admits of errs, which are in source order.
func filterParse(errs []infer.Diagnostic) []infer.Diagnostic {
	var f diagFilter
	var out []infer.Diagnostic
	for _, d := range errs {
		if f.admit(d) {
			out = append(out, d)
		}
	}
	return out
}

// gateTypes drops each type diagnostic overlapping a gate (parseErrors),
// its error suppressed by the filter or not: a type error from a tree the
// parser knows is wrong is noise (§6.8.4, PSC gating). A zero-width gate at
// p overlaps a diagnostic holding the byte at p; a diagnostic ending exactly
// where a gate starts is kept.
func gateTypes(diags []infer.Diagnostic, gates []span) []infer.Diagnostic {
	var out []infer.Diagnostic
	for _, d := range diags {
		if !slices.ContainsFunc(gates, func(g span) bool { return g.overlaps(d) }) {
			out = append(out, d)
		}
	}
	return out
}

// overlaps reports whether d holds a byte of g, or, for a zero-width g at p,
// the byte at p.
func (g span) overlaps(d infer.Diagnostic) bool {
	return g.start < d.EndByte && d.StartByte < max(g.end, g.start+1)
}

// perlRefuses holds the refusal codes that always mean perl refuses to
// compile the source too. Measured: every string literal in
// internal/parse's tests that parses to an Unknown was run through perl
// 5.42 -c, and a code is here only if perl refused every one carrying it:
//
//	call_arity 138/138, unclosed_opener 44/44, ref_scalar_slot 24/24,
//	chain_class_mismatch 10/10, format_not_terminated 5/5,
//	nonassoc_repeated 3/3, unclosed_brace 3/3, empty_deref 2/2,
//	ternary_no_colon 2/2
//
// Left out, because perl compiled some of theirs: trailing_tokens (299 of
// 2130 compiled), missing_operand (6 of 85: `state`, `field`, `infix
// isa`), not_a_term (3 of 170). Re-measured 2026-10-27 on 5.44.0, 7 literals
// reaching missing_operand compile -- those three and trailing commas at
// end of input -- and perigrin's R-g′ exempts all 7: none builds a
// missing_operand now. ambiguous_sigil's 6 were all refused, but
// `A &q(x);` compiles and the parser refuses it. unimplemented_statement
// and not_an_expression have no source that reaches them to measure.
var perlRefuses = map[parse.RefusalCode]bool{
	parse.CallArity:           true,
	parse.UnclosedOpener:      true,
	parse.RefScalarSlot:       true,
	parse.ChainClassMismatch:  true,
	parse.FormatNotTerminated: true,
	parse.NonassocRepeated:    true,
	parse.UnclosedBrace:       true,
	parse.EmptyDeref:          true,
	parse.TernaryNoColon:      true,
}
