// ABOUTME: Tests of the syntax errors an editor is sent: didOpen and didChange in, publishDiagnostics out.
// ABOUTME: One break is one error, and the type errors elsewhere in the file are reported with it.

package psc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	reports "tamarou.com/pvm/internal/source"
)

const untitledURI = "untitled:Untitled-1"

// lspSession is a handler with no debounce, driven through its message
// handling as an editor drives it.
type lspSession struct {
	t   *testing.T
	h   *handler
	out *bytes.Buffer
}

func newLSPSession(t *testing.T) *lspSession {
	h, out := newTestHandler(t)
	h.initialized = true
	return &lspSession{t: t, h: h, out: out}
}

func (s *lspSession) notify(method string, params any) {
	raw, err := json.Marshal(params)
	require.NoError(s.t, err)
	require.NoError(s.t, s.h.handle(&jsonRPCMessage{JSONRPC: "2.0", Method: method, Params: raw}))
}

// published is the last publishDiagnostics notification for uri sent since the
// last call, once its parse has landed.
func (s *lspSession) published(uri string) lspPublishDiagnosticsParams {
	s.t.Helper()
	settle(s.h, uri)
	all := publications(s.t, s.out, uri)
	require.NotEmpty(s.t, all, "no publishDiagnostics for %s", uri)
	return all[len(all)-1]
}

// publications are the publishDiagnostics notifications for uri in out, which it empties.
func publications(t *testing.T, out *bytes.Buffer, uri string) (all []lspPublishDiagnosticsParams) {
	t.Helper()
	tr := newTransport(out, io.Discard) // which reads ahead, so one reads all
	for {
		msg, err := tr.readMessage()
		if err != nil {
			return all
		}
		if msg.Method != "textDocument/publishDiagnostics" {
			continue
		}
		var p lspPublishDiagnosticsParams
		require.NoError(t, json.Unmarshal(msg.Params, &p))
		if p.URI == uri {
			all = append(all, p)
		}
	}
}

func (s *lspSession) open(uri, text string) []lspDiagnostic {
	s.t.Helper()
	s.notify("textDocument/didOpen", lspDidOpenParams{TextDocument: lspTextDocumentItem{URI: uri, LanguageID: "perl", Version: 1, Text: text}})
	return s.published(uri).Diagnostics
}

// publishedFor opens text as an untitled buffer and returns what was published.
func publishedFor(t *testing.T, text string) []lspDiagnostic {
	t.Helper()
	return newLSPSession(t).open(untitledURI, text)
}

func codes(diags []lspDiagnostic) []string {
	out := make([]string, len(diags))
	for i, d := range diags {
		out[i] = d.Code
	}
	return out
}

// tenSubs is ten named subs after an opening line, each clean Perl.
func tenSubs(indent string) string {
	var b strings.Builder
	for i := range 10 {
		fmt.Fprintf(&b, "%ssub b%d { my @a; push(@a, %d); return scalar @a }\n", indent, i, i)
	}
	return b.String()
}

func TestParseDiagnosticsMissingBraceOneTotal(t *testing.T) {
	for _, src := range []string{
		"sub a {\n  my $x = 1;\n",
		"my $x;\nif ($x) { print \"a\";\n",
		"sub f {\n  if (1) {\n    print 1;\n",
	} {
		got := publishedFor(t, src)
		if assert.Len(t, got, 1, "%q: %v", src, codes(got)) {
			assert.Equal(t, CodeSyntax, got[0].Code, src)
		}
	}
}

func TestParseDiagnosticsClearedWhenFixed(t *testing.T) {
	s := newLSPSession(t)
	require.Len(t, s.open(untitledURI, "my $x = ;\n"), 1)
	s.notify("textDocument/didChange", lspDidChangeParams{
		TextDocument:   lspVersionedTextDocumentIdentifier{URI: untitledURI, Version: 2},
		ContentChanges: []lspTextDocumentContentChangeEvent{{Text: "my $x = 1;\n"}},
	})
	settle(s.h, untitledURI)
	raw := s.out.String()
	assert.Contains(t, raw, `"diagnostics":[]`, "an empty list is published, not null: %s", raw)
	assert.Empty(t, s.published(untitledURI).Diagnostics)
}

func TestTypeDiagnosticsGatedOnParseErrors(t *testing.T) {
	const undef = "my $u = undef;\n"
	const typeErr = "my $w = $u + 1;\n"
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"operand missing after a mistyped operand", undef + "my $y = $u + 1 + ;\n", []string{CodeSyntax}},
		{"elsewhere is still checked", undef + typeErr + "my $y = 1 + ;\n", []string{reports.CodeCoercionMismatch, CodeSyntax}},
		{"what the broken statement names is not", undef + typeErr + "my $y = $u + 1 + ;\n", []string{CodeSyntax}},
		// The indentation says that the sub ends on its first line, so the two statements are outside it.
		{"after a sub with an unclosed brace", "package P {\n  sub a {\n" + undef + typeErr + "\n" + tenSubs("  ") + "}\n", []string{reports.CodeCoercionMismatch, CodeSyntax}},
		{"inside a sub with an unclosed brace", "package P {\n  sub a {\n    " + undef + "    " + typeErr + "\n" + tenSubs("  ") + "}\n", []string{CodeSyntax}},
		{"control: no parse error", undef + typeErr, []string{reports.CodeCoercionMismatch}},
	} {
		assert.Equal(t, c.want, codes(publishedFor(t, c.src)), c.name)
	}
}

func TestTypeDiagnosticsGatedAtSpanEdges(t *testing.T) {
	// Through the LSP: the type error ends at the `;` before the broken
	// statement, which starts right after it, and is kept.
	got := publishedFor(t, "my $u = undef; my $w = $u + 1;my $y = ;\n")
	assert.Equal(t, []string{reports.CodeCoercionMismatch, CodeSyntax}, codes(got))
}

// TestParseDiagnosticsMissingOperandOneDiagnostic: a missing operand is one error, at the place psc check prints, which is
// where perl stops. Where that is the end of the file, an editor is given the character before it, to have one to mark.
func TestParseDiagnosticsMissingOperandOneDiagnostic(t *testing.T) {
	for src, place := range map[string]struct{ at, column int }{
		"my $x = ;\n":     {8, 9},
		"sub f { 2 * }\n": {12, 13},
		"my $x = 2 *":     {10, 12},
		"f(1 +":           {4, 6},
	} {
		got := publishedFor(t, src)
		require.Len(t, got, 1, "%q: %v", src, codes(got))
		assert.Equal(t, CodeSyntax, got[0].Code, src)
		assert.Equal(t, lspRange{Start: lspPosition{Character: place.at}, End: lspPosition{Character: place.at + 1}}, got[0].Range, src)

		c, _ := newChartChecker("x.pl", nil, Options{})
		checked, err := c.check("x.pl", []byte(src))
		require.NoError(t, err)
		require.Len(t, checked, 1, src)
		assert.Contains(t, reports.FormatDiagnostic("x.pl", []byte(src), checked[0]), fmt.Sprintf("x.pl:1:%d: ", place.column), src)
	}
}

func TestParseDiagnosticMissingAtEOFRange(t *testing.T) {
	for _, src := range []string{
		"my $s = \"é😀\"; my $x = 1 +",
		"sub a {\n  my $s = \"é😀\";",
		"my $s = \"é😀\";\nmy $x = (1,",
	} {
		got := publishedFor(t, src)
		require.Len(t, got, 1, "%q: %v", src, codes(got))
		lines := strings.Split(src, "\n")
		last := lspPosition{Line: len(lines) - 1, Character: len(utf16.Encode([]rune(lines[len(lines)-1])))}
		r := got[0].Range
		assert.False(t, after(r.Start, r.End), "%q: start %v after end %v", src, r.Start, r.End)
		assert.False(t, after(r.End, last), "%q: end %v past the document's end %v", src, r.End, last)
		assert.Equal(t, last, r.End, "%q: the error reaches end of input, in UTF-16 columns", src)
	}
}

func after(a, b lspPosition) bool {
	return a.Line > b.Line || a.Line == b.Line && a.Character > b.Character
}
