// ABOUTME: Tests of what the editor still answers while a file does not parse.
// ABOUTME: Each answer is placed in the text as it is now, and what an edit touched has none.

package psc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// eagerHandler is a handler that waits for nothing. `<<broken>>` in its tests is a here-document with no end, which the
// chart refuses as perl does.
func eagerHandler(t *testing.T) (*handler, *bytes.Buffer) {
	t.Helper()
	h, out := newTestHandler(t)
	h.initialized = true
	h.server.parseDelay, h.server.diagDelay = 0, 0
	t.Cleanup(h.server.Shutdown)
	return h, out
}

const keptURI = "untitled:kept.pl"

// kept is a handler's document as a test edits it.
type kept struct {
	t       *testing.T
	h       *handler
	out     *bytes.Buffer
	text    string
	version int
}

func openKept(t *testing.T, text string) *kept {
	h, out := eagerHandler(t)
	k := &kept{t: t, h: h, out: out, text: text, version: 1}
	h.server.open(keptURI, 1, []byte(text))
	settle(h, keptURI)
	return k
}

// replace makes one edit, old to text at its only place, and is what is then published.
func (k *kept) replace(old, text string) []lspDiagnostic {
	k.t.Helper()
	require.Equal(k.t, 1, strings.Count(k.text, old), "%q in %q", old, k.text)
	k.text = strings.Replace(k.text, old, text, 1)
	k.version++
	k.out.Reset()
	change(k.t, k.h, keptURI, k.version, k.text)
	settle(k.h, keptURI)
	var params lspPublishDiagnosticsParams
	require.NoError(k.t, json.Unmarshal(readResponse(k.t, k.out).Params, &params))
	return params.Diagnostics
}

// at is the byte offset of mark's only place in the text.
func (k *kept) at(mark string) uint32 {
	k.t.Helper()
	require.Equal(k.t, 1, strings.Count(k.text, mark), "%q in %q", mark, k.text)
	return uint32(strings.Index(k.text, mark))
}

// hover is the type an editor shows on mark, empty for none.
func (k *kept) hover(mark string) string {
	k.t.Helper()
	k.out.Reset()
	resp := sendRequest(k.t, k.h, k.out, 1, "textDocument/hover", lspTextDocumentPositionParams{
		TextDocument: lspTextDocumentIdentifier{URI: keptURI}, Position: NewDocument([]byte(k.text)).ByteToPosition(k.at(mark)),
	})
	var hover lspHover
	require.NoError(k.t, json.Unmarshal(resp.Result, &hover))
	return strings.TrimSuffix(strings.TrimPrefix(hover.Contents.Value, "**Type:** `"), "`")
}

// definition is the text an editor goes to from mark, empty for none.
func (k *kept) definition(mark string) string {
	k.t.Helper()
	k.out.Reset()
	resp := sendRequest(k.t, k.h, k.out, 1, "textDocument/definition", lspTextDocumentPositionParams{
		TextDocument: lspTextDocumentIdentifier{URI: keptURI}, Position: NewDocument([]byte(k.text)).ByteToPosition(k.at(mark)),
	})
	var loc *lspLocation
	require.NoError(k.t, json.Unmarshal(resp.Result, &loc))
	if loc == nil {
		return ""
	}
	return k.in(loc.Range)
}

func (k *kept) in(r lspRange) string {
	d := NewDocument([]byte(k.text))
	return k.text[d.PositionToByte(r.Start):d.PositionToByte(r.End)]
}

// outline is each symbol an editor lists, as its name and the text it covers.
func (k *kept) outline() map[string]string {
	k.t.Helper()
	k.out.Reset()
	resp := sendRequest(k.t, k.h, k.out, 1, "textDocument/documentSymbol", lspDocumentSymbolParams{
		TextDocument: lspTextDocumentIdentifier{URI: keptURI},
	})
	var syms []lspDocumentSymbol
	require.NoError(k.t, json.Unmarshal(resp.Result, &syms))
	got := map[string]string{}
	for _, s := range syms {
		got[s.Name] = k.in(s.Range)
	}
	return got
}

const keptSource = "my $foo = 1;\nsub greet {\n    my $in = 'a';\n    return $in;\n}\nmy $bad = 'abc' + 1;\nprint $foo;\ngreet(2);\n"

func TestEditorKeepsLastParsedAnalysis(t *testing.T) {
	k := openKept(t, keptSource)
	foo, in, declared := k.hover("$foo;"), k.hover("$in;"), k.definition("$foo;")
	require.NotEmpty(t, foo)
	require.NotEmpty(t, in)
	require.Contains(t, declared, "$foo")
	whole := k.outline()

	diags := k.replace("my $foo", "# new\n\n<<broken>>;\nmy $foo")
	require.Len(t, diags, 2, "the refusal, and the error the last version that parsed has")
	assert.Contains(t, diags[0].Message, "syntax error: ")
	assert.Contains(t, diags[0].Message, "; other results are from the last version psc could read")
	assert.NotContains(t, diags[0].Message, "nothing else")
	assert.Equal(t, "'abc'", k.in(diags[1].Range), "it is where its text is now")
	assert.Equal(t, foo, k.hover("$foo;"))
	assert.Equal(t, in, k.hover("$in;"))
	assert.Equal(t, declared, k.definition("$foo;"))
	assert.Equal(t, whole["greet"], k.definition("greet(2)"))
	assert.Equal(t, whole, k.outline(), "nothing it lists was touched")
}

func TestEditorKeepsLastParsedAcrossBrokenEdits(t *testing.T) {
	k := openKept(t, keptSource)
	in, declared := k.hover("$in;"), k.definition("$in;")
	k.replace("my $foo", "<<broken>>;\nmy $foo")
	k.replace("    return", "    # more\n    return")
	k.replace("print $foo;\n", "")
	diags := k.replace("<<broken>>;\n", "<<broken>>;\n\n")

	require.Len(t, diags, 2)
	assert.Equal(t, "'abc'", k.in(diags[1].Range))
	assert.Equal(t, in, k.hover("$in;"))
	assert.Equal(t, declared, k.definition("$in;"))
	assert.Equal(t, "sub greet {\n    my $in = 'a';\n    # more\n    return $in;\n}", k.outline()["greet"], "a sub grows with its body")
}

func TestEditorRecoversAfterFix(t *testing.T) {
	k := openKept(t, keptSource)
	k.replace("my $foo", "<<broken>>;\nmy $foo")
	diags := k.replace("<<broken>>;", "my @more = (1);")

	require.Len(t, diags, 1, "the refusal is gone")
	assert.Equal(t, "'abc'", k.in(diags[0].Range))
	assert.Contains(t, k.outline(), "@more")
	assert.Empty(t, k.h.server.snapshot(keptURI).edits, "a version that parses is what the next edit counts from")
}

func TestEditorFirstBufferBroken(t *testing.T) {
	h, out := eagerHandler(t)
	k := &kept{t: t, h: h, out: out, text: "my $x = 1;\n<<broken>>;\n", version: 1}
	h.server.open(keptURI, 1, []byte(k.text))
	settle(h, keptURI)
	assert.Contains(t, out.String(), "nothing else in the file was checked")
	assert.Empty(t, k.hover("$x"))
	assert.Empty(t, k.definition("$x"))
	assert.Empty(t, k.outline())
	k.replace("<<broken>>", "print 2")
	assert.NotEmpty(t, k.hover("$x"))
}

// TestTouchedTextHasNoAnswer edits a file that then does not parse, and asks for what the edit touched.
func TestTouchedTextHasNoAnswer(t *testing.T) {
	const src = "my $foo = 1;\nmy @foo = ('a');\nsub greet { return 1 }\nprint $foo, 9;\ndie  $foo ;\nwarn ${foo};\ngreet();\n"
	for _, c := range []struct{ name, old, text, mark string }{
		{"a longer name", "$foo, 9", "$foox, 9", "$foox"},
		{"a longer name, at its end", "$foo, 9", "$foox, 9", "foox"},
		{"a shorter name", "$foo, 9", "$fo, 9", "$fo,"},
		{"another sigil", "$foo, 9", "$#foo, 9", "foo, 9"},
		{"now an element", "$foo, 9", "$foo[0, 9", "$foo["},
		{"now an element, past a space", "$foo ;", "$foo [0;", "$foo ["},
		{"now an element, past a brace", "${foo}", "${foo}[0", "foo}["},
		{"now a declaration", "die  $foo", "die my $foo", "$foo ;"},
		{"text the edit put there", "print $foo, 9", "print $foo, $foo, 9", "$foo, 9"},
		{"a value on a line that changed", "$foo, 9", "$foox, 9", "9;"},
	} {
		t.Run(c.name, func(t *testing.T) {
			k := openKept(t, src+"\n1;\n")
			k.replace("\n\n1;", "\n\n<<broken>>;\n1;")
			for _, m := range []string{"$foo, 9", "9;", "$foo ;", "foo}"} {
				require.NotEmpty(t, k.hover(m), "%s has an answer before the edit", m)
			}
			k.replace(c.old, c.text)
			assert.Empty(t, k.hover(c.mark))
			assert.Empty(t, k.definition(c.mark))
		})
	}
}

func TestEditedDeclarationIsNotListed(t *testing.T) {
	k := openKept(t, keptSource)
	k.replace("greet(2)", "greet(<<broken>>")
	assert.NotEmpty(t, k.definition("greet(<"), "its arguments are not its name")

	k.replace("sub greet", "sub greets")
	assert.Empty(t, k.definition("greet(<"), "no `greet` is declared now")
	assert.NotContains(t, k.outline(), "greet")

	k.replace("my $foo = 1;\n", "")
	assert.Empty(t, k.definition("$foo;"))
	assert.NotContains(t, k.outline(), "$foo")
	assert.Contains(t, k.outline(), "$bad", "what was not touched is still listed")
}

func TestDeclarationWithoutItsEndIsListed(t *testing.T) {
	for _, gone := range []string{"}", "}\nmy"} {
		k := openKept(t, keptSource+"\n1;\n")
		k.replace("\n\n1;", "\n\n<<broken>>;\n1;")
		k.replace("$in;\n"+gone, "$in;\n")
		assert.Equal(t, "sub greet {\n    my $in = 'a';\n    return $in;\n", k.outline()["greet"], "without %q", gone)
	}
}

func TestErrorOnChangedLineDisappears(t *testing.T) {
	k := openKept(t, keptSource+"\n1;\n")
	require.Len(t, k.replace("\n\n1;", "\n\n<<broken>>;\n1;"), 2)
	assert.Len(t, k.replace("print $foo;", "print  $foo;"), 2, "the next line is not the error's")
	assert.Len(t, k.replace("my $bad", "say 1;\nmy $bad"), 2, "nor is a line put before it")
	assert.Len(t, k.replace("+ 1;", "+ 12;"), 1, "one byte on its line is enough")
	assert.Len(t, k.replace("+ 12;", "+ 1;"), 1, "and it stays gone until the file parses")
	assert.Len(t, k.replace("<<broken>>;\n", ""), 1, "when the error is found again and the refusal is gone")
}

// TestMovedWordsAreTheSameText makes random edits and asks of every word that still has a position whether it is the
// word it was, from both sides.
func TestMovedWordsAreTheSameText(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	pieces := []string{"$x", "@x", "x", "é", "è", " ", "\n", ";", "[", "{", "}", "0", "my ", "$x = 1;\n", "->", "::"}
	random := func(n int) string {
		var b strings.Builder
		for range r.Intn(n) {
			b.WriteString(pieces[r.Intn(len(pieces))])
		}
		return b.String()
	}
	words, moved := 0, 0
	for range 3000 {
		old := []byte(random(30))
		d := &document{of: old, analysis: &infer.NodeFileAnalysis{}}
		text := old
		for range 1 + r.Intn(4) {
			start := r.Intn(len(text) + 1)
			end := start + r.Intn(min(len(text)-start, 6)+1)
			next := slices.Concat(text[:start], []byte(random(4)), text[end:])
			if e, ok := newTextEdit(text, next); ok {
				d.edits = append(d.edits, e)
			}
			text = next
		}
		for off := range old {
			w := wordAt(old, off)
			if w.start == w.end || off < w.start {
				continue
			}
			words++
			sp, ok := d.moved(w, untouchedWord)
			if !ok {
				continue
			}
			moved++
			require.Equal(t, string(old[w.start:w.end]), string(text[sp.start:sp.end]), "%q to %q", old, text)
			require.Equal(t, sp, wordAt(text, sp.start+off-w.start), "%q to %q: it is a whole word still", old, text)
			if len(d.edits) > 0 {
				back, _, ok := d.was(sp.start + off - w.start)
				require.True(t, ok && back == off, "%q to %q: %d came back as %d", old, text, off, back)
			}
		}
	}
	assert.Greater(t, moved, words/10, "%d of %d words moved", moved, words)
	assert.Less(t, moved, words)
}

func TestNameInDeclaration(t *testing.T) {
	for _, c := range []struct {
		text, name string
		kind       infer.SymbolKind
		want       string
	}{
		{"my $my = 1", "$my", infer.SymVariable, "$my"},
		{"my ($a, $ab)", "$ab", infer.SymVariable, "$ab"},
		{"sub greet { greet() }", "greet", infer.SymSubroutine, "greet"},
		{"sub s2 { s2() }", "s2", infer.SymSubroutine, "s2"},
		{"my ${ x } = 1", "$x", infer.SymVariable, "my ${ x } = 1"},
		{"package Foo::Bar", "Foo::Bar", infer.SymPackage, "Foo::Bar"},
	} {
		sp := nameIn([]byte(c.text), byteSpan{0, len(c.text)}, infer.Symbol{Name: c.name, Kind: c.kind})
		assert.Equal(t, c.want, c.text[sp.start:sp.end])
	}
}

func TestNewTextEdit(t *testing.T) {
	for _, c := range []struct {
		old, text             string
		start, oldEnd, newLen int
	}{
		{"abc", "xyz", 0, 3, 3},
		{"", "abc", 0, 0, 3},
		{"abc", "", 0, 3, 0},
		{"aaa", "aa", 2, 3, 0},
		{"aa", "aaa", 2, 2, 1},
		{"abab", "ab", 2, 4, 0},
		{"xaax", "xaaax", 3, 3, 1},
		{"é", "è", 1, 2, 1},
		{"say 1;\n", "say 12;\n", 5, 5, 1},
	} {
		e, ok := newTextEdit([]byte(c.old), []byte(c.text))
		assert.True(t, ok && e.start == c.start && e.oldEnd == c.oldEnd && e.newLen == c.newLen, "%q to %q: %+v", c.old, c.text, e)
		assert.Equal(t, c.text, c.old[:e.start]+c.text[e.start:e.start+e.newLen]+c.old[e.oldEnd:], "%q to %q: applying the edit", c.old, c.text)
	}
	_, ok := newTextEdit([]byte("same"), []byte("same"))
	assert.False(t, ok)
}

// TestCursorInUnsettledNodeReportsJoin: `f g (1)` is f(g(1)) or g->f(1), and nothing read says which. The hover is the
// join of the two, which is infer's type of the node, and not that of the first reading, which knows none.
func TestCursorInUnsettledNodeReportsJoin(t *testing.T) {
	k := openKept(t, "use Unknown::Thing;\nsub f { 'a' }\nmy $x = f g (1);\n")
	a := k.h.server.snapshot(keptURI).analysis
	unsettled := 0
	for id, kept := range a.Kept {
		if _, ok := a.Settled[id]; !ok && len(kept) == 2 && a.Types[id] == types.Str {
			unsettled++
			assert.Equal(t, types.Unknown, a.Readings[id][0])
		}
	}
	require.Equal(t, 1, unsettled, "one node keeps two readings and has their join")
	assert.Equal(t, "Str", k.hover("f g"))
}

// TestEditorServesFromGoodToBroken: after an edit that breaks a file, each request at each byte is answered, and one
// about the text is about the text as it is now.
func TestEditorServesFromGoodToBroken(t *testing.T) {
	k := openKept(t, "my $x = 42;\nprint $x;\n")
	diags := k.replace("print $x;", "if ($x) {")
	require.Len(t, diags, 1)
	assert.Contains(t, diags[0].Message, "syntax error: ")
	for off := range k.text {
		k.h.server.TypeAtByte(keptURI, uint32(off))
		k.h.server.DefinitionAtByte(keptURI, uint32(off))
	}
	assert.Equal(t, k.text, string(k.h.server.Source(keptURI)))
	assert.Equal(t, map[string]string{"$x": "$x"}, k.outline())
	assert.NotEmpty(t, k.hover("$x ="))
	assert.Empty(t, k.replace("if ($x) {", "if ($x) { }"), "and the next edit mends it")
}

// TestEditGivesWhatOpeningGives: after each of a run of edits, the file has the types, declarations, outline and errors
// it has when the edited text is opened afresh. The edits change what a line elsewhere means: a sub's return, a
// prototype, a file-wide variable, a package, an import, and an error made and mended.
func TestEditGivesWhatOpeningGives(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Mod.pm"),
		[]byte("package Mod;\nour @EXPORT = qw(block);\nuse Exporter 'import';\nsub block { return [] }\n1;\n"), 0o644))
	uri := FileURI(filepath.Join(dir, "t.pl"))
	h, _ := eagerHandler(t)
	h.server.Include = []string{dir}
	text := "use strict;\nour $p = 1;\nsub f { return 1 }\nsub g { return f() }\nmy $x = g() + $p;\nmy $y = length(f());\n"
	require.NoError(t, h.server.OpenDocument(uri, []byte(text)))
	all := func(s *LSPServer) (out []string) {
		doc := s.snapshot(uri)
		require.NotNil(t, doc)
		for _, d := range doc.diagnostics() {
			out = append(out, fmt.Sprint(d.StartByte, d.EndByte, d.Code, d.Message))
		}
		for _, sym := range doc.symbols() {
			out = append(out, fmt.Sprint(sym.StartByte, sym.EndByte, sym.Name))
		}
		for off := range doc.text.Text {
			typ, ok := s.TypeAtByte(uri, uint32(off))
			def, _ := s.DefinitionAtByte(uri, uint32(off))
			if def == nil {
				def = &infer.Symbol{}
			}
			out = append(out, fmt.Sprint(off, typ, ok, def.StartByte, def.Name))
		}
		return out
	}
	var before []string
	for i, e := range [][2]string{
		{"sub f { return 1 }", "sub f { return [] }"},
		{"sub f {", "sub f () {"},
		{"our $p = 1", "our $p = undef"},
		{"sub g { return f() }", "sub g { $p = 'a'; return f() }"},
		{"use strict;", "use strict;\nuse Mod;"},
		{"length(f())", "length(block())"},
		{"my $y", "package Other;\nmy $y"},
		{"sub f () {", "sub f () "},
		{"sub f () ", "sub f () {"},
		{"sub g { $p = 'a'; return f() }\n", ""},
	} {
		require.Contains(t, text, e[0])
		text = strings.Replace(text, e[0], e[1], 1)
		h.server.change(uri, i+2, []byte(text))
		if i == 7 {
			require.NotEmpty(t, h.server.snapshot(uri).edits, "the edit breaks the file")
			continue
		}
		fresh := NewLSPServer()
		fresh.Include = []string{dir}
		require.NoError(t, fresh.OpenDocument(uri, []byte(text)))
		got, want := all(h.server), all(fresh)
		fresh.Shutdown()
		assert.Equal(t, want, got, "after edit %d, %q to %q", i, e[0], e[1])
		if i != 8 { // it takes back edit 7
			assert.NotEqual(t, before, got, "control: edit %d changes something", i)
		}
		before = got
	}
}

// TestImportErrorShownOnce: perl gives an import's error before a syntax error after it, so the refusal brings it, and
// so do the results kept.
func TestImportErrorShownOnce(t *testing.T) {
	h, out := eagerHandler(t)
	missing := infer.Diagnostic{StartByte: 0, EndByte: 1, Severity: infer.Error, Code: CodeMissingModule, Message: "missing"}
	syntax := infer.Diagnostic{StartByte: 20, EndByte: 21, Severity: infer.Error, Code: CodeSyntax, Message: "syntax error"}
	doc := &document{uri: keptURI, text: NewDocument([]byte("use Nope;\nmy $x = ;\n")), analysis: &infer.NodeFileAnalysis{},
		diags: []infer.Diagnostic{missing}}
	h.published(doc, &refusedError{[]infer.Diagnostic{missing, syntax}})
	var params lspPublishDiagnosticsParams
	require.NoError(t, json.Unmarshal(readResponse(t, out).Params, &params))
	require.Len(t, params.Diagnostics, 2)
	assert.Equal(t, CodeMissingModule, params.Diagnostics[0].Code)
	assert.Equal(t, CodeSyntax, params.Diagnostics[1].Code)
}
