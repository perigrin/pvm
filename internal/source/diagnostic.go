// ABOUTME: What a check of a Perl file reports: Severity, Diagnostic, the codes, and FormatDiagnostic.
// ABOUTME: Shared by the analyses of internal/infer and internal/flow, and by what prints their findings.

// Package source is what the analyses of a Perl file share: the form of a finding, the refusal of a file, and the parse
// of one under what the chart's loader found for it.
package source

import (
	"bytes"
	"fmt"

	"tamarou.com/pvm/internal/chart/load"
)

// Severity represents the importance level of a diagnostic message.
type Severity int

const (
	// Error indicates a definite problem that prevents correct analysis.
	Error Severity = iota
	// Warning indicates a potential problem that may not be an error.
	Warning
	// Info indicates a purely informational diagnostic.
	Info
)

// String returns the lowercase name of the severity level.
func (s Severity) String() string {
	switch s {
	case Error:
		return "error"
	case Warning:
		return "warning"
	case Info:
		return "info"
	default:
		return "unknown"
	}
}

// Diagnostic holds a single analysis finding with its source location.
type Diagnostic struct {
	StartByte  uint32
	EndByte    uint32
	Severity   Severity
	Message    string
	Code       string // machine-readable identifier, e.g. "arity-mismatch"
	Suggestion string // guard suggestion text, e.g. "Add guard: if (defined($x)) { ... }"
	// Unread is the import a note rests on that would be an error, had the loader read all of it; the zero Unread elsewhere.
	Unread load.Unread
	// Kept is what Message says without naming a line, for an editor whose text has changed since; "" where Message
	// names none.
	Kept string
	// UndefAt is 1 + the byte where the undef a note rests on is given, where only one path of several gives it, 0 elsewhere.
	UndefAt int
	// Names are the names a note on an import is about, each in backticks, "" where it is about the import itself.
	Names string
}

// Machine-readable diagnostic code constants.
const (
	CodeArityMismatch    = "arity-mismatch"
	CodeValueCount       = "value-count"
	CodeTypeMismatch     = "type-mismatch"
	CodeCoercionMismatch = "coercion-mismatch"
	CodeUnknownBuiltin   = "unknown-builtin"
	CodeLossyCoercion    = "lossy-coercion"

	// CodeCallArity is the refusal code of a call its declared prototype does not take, and CodeRefScalarSlot that of an
	// operand that is no scalar lvalue where perl takes a reference to one.
	CodeCallArity     = "call_arity"
	CodeRefScalarSlot = "ref_scalar_slot"

	// CodeStrictSubs and CodeStrictVars are perl's own compile errors under strict.
	CodeStrictSubs = "strict-subs"
	CodeStrictVars = "strict-vars"

	// CodeAmbiguous is the note at a node whose readings left disagree, or are too many to tell apart.
	CodeAmbiguous = "ambiguous"
)

// Undeclared is a use, at byte Byte, of a name nothing read declares: Name as the file writes it, with a variable's
// sigil, and Package, the package it is in. From is what the loader could not read before it that may bring it: those
// whose import list names it, or, where none does, each.
type Undeclared struct {
	Name, Package string
	Byte          int
	From          []load.Unread
}

// FormatDiagnostic converts byte offsets to 1-based line:col positions using
// the source text and returns a human-readable diagnostic string.
//
// Output format: filename:line:col: severity: message [code]
// When Suggestion is non-empty, a hint line is appended.
func FormatDiagnostic(filename string, source []byte, d Diagnostic) string {
	line, col := byteOffsetToLineCol(source, d.StartByte)
	result := fmt.Sprintf("%s:%d:%d: %s: %s [%s]", filename, line, col, d.Severity, d.Message, d.Code)
	if d.Suggestion != "" {
		result += "\n  hint: " + d.Suggestion
	}
	return result
}

// byteOffsetToLineCol converts a byte offset into 1-based line and column
// numbers by counting newlines in the prefix of source up to the offset.
// Column is byte-based (not character or UTF-16 code unit count),
// matching the byte spans diagnostics carry.
func byteOffsetToLineCol(source []byte, offset uint32) (line, col int) {
	if int(offset) > len(source) {
		offset = uint32(len(source))
	}
	prefix := source[:offset]
	line = bytes.Count(prefix, []byte{'\n'}) + 1
	lastNewline := bytes.LastIndexByte(prefix, '\n')
	if lastNewline < 0 {
		col = int(offset) + 1
	} else {
		col = int(offset) - lastNewline
	}
	return line, col
}
