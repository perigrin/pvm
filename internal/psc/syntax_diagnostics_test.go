// ABOUTME: Tests of the syntax errors an editor is sent: didOpen and didChange in, publishDiagnostics out.
// ABOUTME: Those that need more than one error of a broken file are skipped until recovery, listed in testdata/recovery-skips.txt.

package psc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
)

// recoveryReason is why a test of what the chart says past a syntax error is skipped (design §5.3).
const recoveryReason = "error recovery, milestone B"

// TestRecoverySkipsCarryReason: the tests that skip for recoveryReason are those testdata/recovery-skips.txt lists.
func TestRecoverySkipsCarryReason(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	require.NoError(t, err)
	var skipped []string
	for _, f := range files {
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		require.NoError(t, err)
		for _, d := range tree.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "Skip") && sel.Sel.Name != "Skipped" {
					assert.True(t, len(call.Args) > 0, "%s skips without a reason", fn.Name.Name)
					if len(call.Args) == 1 && isRecoveryReason(call.Args[0]) {
						skipped = append(skipped, fn.Name.Name)
					}
				}
				return true
			})
		}
	}
	listed, err := os.ReadFile(filepath.Join("testdata", "recovery-skips.txt"))
	require.NoError(t, err)
	assert.ElementsMatch(t, strings.Fields(string(listed)), skipped)
	assert.NotEmpty(t, skipped)
}

func isRecoveryReason(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name == "recoveryReason"
	case *ast.BasicLit:
		return e.Value == strconv.Quote(recoveryReason)
	}
	return false
}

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

// published is the publishDiagnostics notification for uri sent since the
// last call, once its parse has landed.
func (s *lspSession) published(uri string) lspPublishDiagnosticsParams {
	s.t.Helper()
	settle(s.h, uri)
	for s.out.Len() > 0 {
		msg := readResponse(s.t, s.out)
		if msg.Method != "textDocument/publishDiagnostics" {
			continue
		}
		var p lspPublishDiagnosticsParams
		require.NoError(s.t, json.Unmarshal(msg.Params, &p))
		if p.URI == uri {
			return p
		}
	}
	s.t.Fatalf("no publishDiagnostics for %s", uri)
	return lspPublishDiagnosticsParams{}
}

func (s *lspSession) open(uri, text string) []lspDiagnostic {
	s.t.Helper()
	s.notify("textDocument/didOpen", lspDidOpenParams{TextDocument: lspTextDocumentItem{URI: uri, LanguageID: "perl", Version: 1, Text: text}})
	return s.published(uri).Diagnostics
}

func (s *lspSession) change(uri string, version int, text string) []lspDiagnostic {
	s.t.Helper()
	s.notify("textDocument/didChange", lspDidChangeParams{
		TextDocument:   lspVersionedTextDocumentIdentifier{URI: uri, Version: version},
		ContentChanges: []lspTextDocumentContentChangeEvent{{Text: text}},
	})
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
	t.Skip(recoveryReason)
	for _, src := range []string{
		"sub a {\n  my $x = 1;\n",
		"my $x;\nif ($x) { print \"a\";\n",
		"sub f {\n  if (1) {\n    print 1;\n",
	} {
		got := publishedFor(t, src)
		if assert.Len(t, got, 1, "%q: %v", src, codes(got)) {
			assert.Contains(t, []string{"unclosed_brace", "unclosed_opener", "missing_token"}, got[0].Code, src)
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
	t.Skip(recoveryReason)
	const undef = "my $u = undef;\n"
	const typeErr = "my $w = $u + 1;\n"
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"operand missing after a mistyped operand", undef + "my $y = $u + 1 + ;\n", []string{"missing_operand"}},
		{"elsewhere is still checked", undef + typeErr + "my $y = $u + 1 + ;\n", []string{infer.CodeCoercionMismatch, "missing_operand"}},
		{"inside a sub with an unclosed brace", "package P {\n  sub a {\n" + undef + typeErr + "\n" + tenSubs("  ") + "}\n", []string{"unclosed_opener"}},
		{"control: no parse error", undef + typeErr, []string{infer.CodeCoercionMismatch}},
	} {
		assert.Equal(t, c.want, codes(publishedFor(t, c.src)), c.name)
	}
}

func TestTypeDiagnosticsGatedAtSpanEdges(t *testing.T) {
	t.Skip(recoveryReason)
	// Through the LSP: the type error ends at the `;` before the broken
	// statement, which starts right after it, and is kept.
	got := publishedFor(t, "my $u = undef; my $w = $u + 1;my $y = ;\n")
	assert.Equal(t, []string{infer.CodeCoercionMismatch, "missing_operand"}, codes(got))
}

func TestParseDiagnosticsMissingOperandOneDiagnostic(t *testing.T) {
	t.Skip(recoveryReason)
	for _, src := range []string{
		"my $x = ;\n",
		"sub f { 2 * }\n",
		"my $x = 2 *",
		"f(1 +",
	} {
		got := publishedFor(t, src)
		if assert.Len(t, got, 1, "%q: %v", src, codes(got)) && src != "f(1 +" {
			assert.Equal(t, "missing_operand", got[0].Code, src)
			assert.Equal(t, got[0].Range.Start, got[0].Range.End, "%q: zero-width", src)
		}
	}
	// `f(1 +` is one unclosed_opener holding the operand's Missing node.
	assert.Equal(t, []string{"unclosed_opener"}, codes(publishedFor(t, "f(1 +")))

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
