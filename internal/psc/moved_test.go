// ABOUTME: Tests of what the editor still answers while a file does not parse.
// ABOUTME: Each answer is placed in the text as it is now, and what an edit touched has none.

package psc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	h.server.waitLimit = time.Hour // a slow machine changes nothing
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

// openKept opens text in an editor that never reads past a syntax error, as where recovery fails.
func openKept(t *testing.T, text string) *kept {
	h, out := eagerHandler(t)
	analyze := h.server.compute
	h.server.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
		doc, err := analyze(ctx, uri, text)
		var refused *refusedError
		if errors.As(err, &refused) {
			refused.rest = nil
		}
		return doc, err
	}
	return openIn(t, h, out, text)
}

// eachWay runs test in an editor that reads past a syntax error, and in one where that fails.
func eachWay(t *testing.T, test func(t *testing.T, open func(*testing.T, string) *kept, recovers bool)) {
	t.Run("recovery fails", func(t *testing.T) { test(t, openKept, false) })
	t.Run("recovers", func(t *testing.T) {
		test(t, func(t *testing.T, text string) *kept {
			h, out := eagerHandler(t)
			return openIn(t, h, out, text)
		}, true)
	})
}

func openIn(t *testing.T, h *handler, out *bytes.Buffer, text string) *kept {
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
	all := publications(k.t, k.out, keptURI)
	return all[len(all)-1].Diagnostics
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

// TestKeptMessageNamesNoLine: the lines a message names are those of the text analysed, so one kept past it names none.
func TestKeptMessageNamesNoLine(t *testing.T) { eachWay(t, keptMessageNamesNoLine) }

func keptMessageNamesNoLine(t *testing.T, open func(*testing.T, string) *kept, _ bool) {
	for _, c := range []struct{ name, src, whole, kept string }{
		{"a BEGIN block", "my $y = 1;\nBEGIN { *{'main::' . $y} = 1 }\nuse strict;\nprint foo(1);\n", "the BEGIN block at line 4, which", "it may come from the BEGIN block, which psc cannot follow"},
		{"a BEGIN block that brings three", "my $y = 1;\nBEGIN { require Nope::X; Nope::X->import; require Nope::Y; Nope::Y->import; require Nope::Z; Nope::Z->import }\nprint foo(1);\n", "the BEGIN block that ends on line 4, which", "the BEGIN block, which psc cannot follow"},
		{"an @INC edit", "my $y = 1;\nBEGIN { @INC = grep { $_ ne '.' } @INC, $ENV{X} }\nuse Nope::X;\n", "line 4: an @INC edit", "Nope::X is not found"},
		{"an undef on one path", "my $y = 1;\nmy $p = 'x';\n$p = undef if @ARGV;\nprint $p . 'a';\n", "line 5 gives the undef", "expected Str, got Undef"},
		{"an undef on one path, past an import", "my $y = 1;\nuse Nope::X;\nmy $p = undef;\n$p = {} if @ARGV;\nbless($p, 'F');\n", "line 5 gives the undef", "unless Nope::X, which is not found, changes that"},
	} {
		k := open(t, c.src)
		diags := k.replace("my $y", "\n<<broken>>;\nmy $y")
		require.Len(t, diags, 2, "%s: the refusal and the note", c.name)
		assert.Contains(t, diags[1].Message, c.kept, c.name)
		assert.NotRegexp(t, `\blines? [0-9]`, diags[1].Message, c.name)
		assert.Contains(t, k.replace("<<broken>>;", "# two")[0].Message, c.whole, "%s: a text that parses names its own", c.name)
	}
}

// askedParse is a parse's context that counts how often it is asked, and calls then when it is asked the at-th time.
type askedParse struct {
	context.Context
	asked, at int
	then      func()
}

func (c *askedParse) Err() error {
	if c.asked++; c.asked == c.at {
		c.then()
	}
	return c.Context.Err()
}

// TestOldParseStopsPartway: an edit that comes while the text before it is parsed ends that parse at its next ask,
// however much of it is left, and the text after the edit is analysed whole.
func TestOldParseStopsPartway(t *testing.T) {
	const uri = "untitled:x.pl"
	old := []byte(strings.Repeat("$x = $x + 1;\n", 300))
	whole := &askedParse{Context: context.Background()}
	_, err := NewLSPServer().analyze(whole, uri, old)
	require.NoError(t, err)
	for _, at := range []int{1, whole.asked / 3, whole.asked * 2 / 3, whole.asked} {
		s := NewLSPServer()
		s.parseDelay, s.diagDelay = 0, 0
		ended := make(chan error, 1)
		c := &askedParse{at: at, then: func() { s.change(uri, 2, []byte("my $new = 1;\n")) }}
		s.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
			if string(text) != string(old) {
				return s.analyze(ctx, uri, text)
			}
			c.Context = ctx
			doc, err := s.analyze(c, uri, text)
			ended <- err
			return doc, err
		}
		s.open(uri, 1, old)
		require.ErrorIs(t, <-ended, context.Canceled)
		assert.Equal(t, at, c.asked, "of %d", whole.asked)
		doc := s.snapshot(uri)
		require.NotNil(t, doc.analysis)
		assert.Equal(t, "my $new = 1;\n", string(doc.of))
		s.Shutdown()
	}
	assert.Greater(t, whole.asked, 50, "a parse asks all through it")
}

const keptSource = "my $foo = 1;\nsub greet {\n    my $in = 'a';\n    return $in;\n}\nmy $bad = 'abc' + 1;\nprint $foo;\ngreet(2);\n"

func TestEditorKeepsLastParsedAnalysis(t *testing.T) { eachWay(t, editorKeepsLastParsedAnalysis) }

func editorKeepsLastParsedAnalysis(t *testing.T, open func(*testing.T, string) *kept, _ bool) {
	k := open(t, keptSource)
	foo, in, declared := k.hover("$foo;"), k.hover("$in;"), k.definition("$foo;")
	require.NotEmpty(t, foo)
	require.NotEmpty(t, in)
	require.Contains(t, declared, "$foo")
	whole := k.outline()

	diags := k.replace("my $foo", "\n\n<<broken>>;\nmy $foo")
	require.Len(t, diags, 2, "the refusal, and the error the last version that parsed has")
	assert.Contains(t, diags[0].Message, "syntax error: ")
	assert.Contains(t, diags[0].Message, " results are from the last version psc could read")
	assert.Equal(t, "'abc'", k.in(diags[1].Range), "it is where its text is now")
	assert.Equal(t, foo, k.hover("$foo;"))
	assert.Equal(t, in, k.hover("$in;"))
	assert.Equal(t, declared, k.definition("$foo;"))
	assert.Equal(t, whole["greet"], k.definition("greet(2)"))
	assert.Equal(t, whole, k.outline(), "nothing it lists was touched")
}

func TestEditorKeepsLastParsedAcrossBrokenEdits(t *testing.T) {
	eachWay(t, editorKeepsLastParsedAcrossBrokenEdits)
}

func editorKeepsLastParsedAcrossBrokenEdits(t *testing.T, open func(*testing.T, string) *kept, recovers bool) {
	k := open(t, keptSource)
	in, declared := k.hover("$in;"), k.definition("$in;")
	k.replace("my $foo", "<<broken>>;\nmy $foo")
	k.replace("    return", "    # more\n    return")
	k.replace("print $foo;\n", "")
	diags := k.replace("<<broken>>;\n", "<<broken>>;\n\n")

	if recovers {
		require.Len(t, diags, 1, "what changed elsewhere may have settled the other")
	} else {
		require.Len(t, diags, 2)
		assert.Equal(t, "'abc'", k.in(diags[1].Range))
	}
	assert.Equal(t, in, k.hover("$in;"))
	assert.Equal(t, declared, k.definition("$in;"))
	assert.Equal(t, "sub greet {\n    my $in = 'a';\n    # more\n    return $in;\n}", k.outline()["greet"], "a sub grows with its body")
}

func TestEditorRecoversAfterFix(t *testing.T) { eachWay(t, editorRecoversAfterFix) }

func editorRecoversAfterFix(t *testing.T, open func(*testing.T, string) *kept, _ bool) {
	k := open(t, keptSource)
	k.replace("my $foo", "<<broken>>;\nmy $foo")
	diags := k.replace("<<broken>>;", "my @more = (1);")

	require.Len(t, diags, 1, "the refusal is gone")
	assert.Equal(t, "'abc'", k.in(diags[0].Range))
	assert.Contains(t, k.outline(), "@more")
	assert.Empty(t, k.h.server.snapshot(keptURI).edits, "a version that parses is what the next edit counts from")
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

func TestEditedDeclarationIsNotListed(t *testing.T) { eachWay(t, editedDeclarationIsNotListed) }

func editedDeclarationIsNotListed(t *testing.T, open func(*testing.T, string) *kept, _ bool) {
	k := open(t, keptSource)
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
		{"my ($a, @a)", "@a", infer.SymVariable, "@a"},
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

// TestCursorInUnsettledNodeReportsJoin: `new Foo (1), 2` is Foo->new(1) or new(Foo(1), 2), and nothing read says which.
// The hover is infer's join of the two, which is no type where they differ, and not the first reading's. Where the
// readings agree, it is the type they give.
func TestCursorInUnsettledNodeReportsJoin(t *testing.T) {
	k := openKept(t, "my $x = new Foo (1), 2;\nmy $y = new Bar (1);\n")
	a := k.h.server.snapshot(keptURI).analysis
	unsettled := 0
	for id, kept := range a.Kept {
		if _, ok := a.Settled[id]; !ok && len(kept) == 2 && a.Readings[id][0] == types.BlessedRef {
			unsettled++
			assert.Equal(t, types.Unknown, a.Types[id])
		}
	}
	require.Equal(t, 1, unsettled, "one node keeps two readings that differ")
	assert.Empty(t, k.hover("new Foo"))
	assert.Equal(t, "BlessedRef", k.hover("new Bar"))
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
			require.NotNil(t, h.server.snapshot(uri).rec, "the edit breaks the file")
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
	h.published(doc, &refusedError{diags: []infer.Diagnostic{missing, syntax}})
	var params lspPublishDiagnosticsParams
	require.NoError(t, json.Unmarshal(readResponse(t, out).Params, &params))
	require.Len(t, params.Diagnostics, 2)
	assert.Equal(t, CodeMissingModule, params.Diagnostics[0].Code)
	assert.Equal(t, CodeSyntax, params.Diagnostics[1].Code)
}

// TestRenamedArrayIsNotListed: `@a1` renamed is gone though `$a1` beside it is not.
func TestRenamedArrayIsNotListed(t *testing.T) { eachWay(t, renamedArrayIsNotListed) }

func renamedArrayIsNotListed(t *testing.T, open func(*testing.T, string) *kept, _ bool) {
	k := open(t, "my ($a1, @a1) = (1, 2);\nprint @a1;\nprint $a1;\n")
	k.replace("(1, 2);\n", "(1, 2);\n<<broken>>\n")
	k.replace("$a1, @a1", "$a1, @b1")
	assert.NotContains(t, k.outline(), "@a1")
	assert.Contains(t, k.outline(), "$a1", "control: it is untouched")
	assert.Empty(t, k.definition("@a1;"))
}

// TestWholeLinesTouchNoOther: lines put in or taken out above lines that begin as they do, or are the same, leave every
// name of the others where it is, though the two texts first differ inside a line.
func TestWholeLinesTouchNoOther(t *testing.T) {
	const x, foo = "my $x = 1;\n", "sub foo { 1 }\n"
	for _, c := range []struct{ name, lines, before string }{
		{"a line", "my $y = 2;\n", x},
		{"a sub", "sub new { 2 }\n", foo},
		{"several lines", "my $y = 2;\nsay 1;\nmy $z = 3;\n", x},
		{"the same line", x, x},
		{"the same line twice", x + x, x},
		{"unlike the next", "say 2;\n", x},
		{"at the end of the file", "my $z = 3;\n", ""},
	} {
		for _, crlf := range []bool{false, true} {
			with, without := "say 0;\n"+c.lines+c.before, "say 0;\n"+c.before
			lines, before := c.lines, c.before
			if crlf {
				crlf := strings.NewReplacer("\n", "\r\n").Replace
				with, without, lines, before = crlf(with), crlf(without), crlf(lines), crlf(before)
			}
			for _, e := range []struct{ what, old, text string }{{"paste", without, with}, {"delete", with, without}} {
				ed, ok := newTextEdit([]byte(e.old), []byte(e.text))
				require.True(t, ok)
				msg := fmt.Sprintf("%s %s, CRLF %v: %+v", e.what, c.name, crlf, ed)
				assert.Equal(t, e.text, e.old[:ed.start]+e.text[ed.start:ed.start+ed.newLen]+e.old[ed.oldEnd:], msg)
				assert.Equal(t, len(lines), max(ed.newLen, ed.oldEnd-ed.start), msg)
				assert.True(t, e.old[ed.start-1] == '\n', "%s: it starts a line", msg)
				if i := strings.IndexAny(before, "$f"); i >= 0 {
					at := len(e.old) - len(before) + i
					if strings.HasPrefix(lines, before) { // of equal lines, the first is the one left
						at = strings.Index(e.old, before) + i
					}
					assert.False(t, ed.touches(byteSpan{at, at + 2}), "%s: the next line's name", msg)
					assert.False(t, ed.onLineOf(byteSpan{at, at + 2}), "%s: the next line", msg)
				}
				assert.False(t, ed.onLineOf(byteSpan{0, 6}), "%s: the line before", msg)
			}
		}
	}
	// Control: inside a line, the edit is where the texts differ.
	e, _ := newTextEdit([]byte("my $x;\n"), []byte("my $xx;\n"))
	assert.Equal(t, 5, e.start)
	e, _ = newTextEdit([]byte("a $x;\n"), []byte("a a $x;\n"))
	assert.True(t, e.touches(byteSpan{2, 4}), "what is put before $x on its line touches it")
}

// TestDeclarationStartsAtItsOwnWord: a line typed key by key above a declaration that begins as it does leaves the
// declaration on its own line at every key, though the keyword typed first is the same as its own.
func TestDeclarationStartsAtItsOwnWord(t *testing.T) { eachWay(t, declarationStartsAtItsOwnWord) }

func declarationStartsAtItsOwnWord(t *testing.T, open func(*testing.T, string) *kept, recovers bool) {
	for _, c := range []struct{ typed, declaration, use string }{
		{"my $n = 1;\n", "my @names = (1);", "@names;"},
		{"our $n = 1;\n", "our @names = (1);", "@names;"},
		{"sub new { 2 }\n", "sub foo { 1 }", "foo;"},
		{"sub foo2 { 2 }\n", "sub foo { 1 }", "foo;"},
		{"package A;\n", "package B;", ""},
		{"my ($a, $b) = 1;\n", "my ($c, $d) = 1;", "$d;"},
		{"my ($a, $b) = 1;\n", "my ($c, $d) = 1;", "$c;"},
		{"my (\n  $a) = 1;\n", "my (\n  $c,\n  $d) = 1;", "$d;"},
		{"sub\n  new { 2 }\n", "sub\n  foo { 1 }", "foo;"},
	} {
		k := open(t, "print 0;\n"+c.declaration+"\n"+c.use+"\n# end\n")
		k.replace("# end", "<<broken>>")
		whole, answers := k.outline(), 0
		for i := range c.typed {
			k.replace(c.typed[:i]+c.declaration, c.typed[:i+1]+c.declaration)
			for name, is := range k.outline() {
				if _, old := whole[name]; recovers && !old {
					continue // it is what is typed
				}
				require.Equal(t, whole[name], is, "%q typed: %s in the outline", c.typed[:i+1], name)
				answers++
			}
			if c.use != "" {
				if def := k.definition("\n" + c.use); def != "" {
					require.Contains(t, whole, strings.TrimSuffix(c.use, ";"))
					require.Equal(t, whole[strings.TrimSuffix(c.use, ";")], def, "%q typed", c.typed[:i+1])
				}
			}
		}
		if recovers { // each key is read as what it makes of the two
			assert.NotZero(t, answers, c.declaration)
			continue
		}
		assert.Greater(t, answers, len(c.typed)/2, "%q: it is listed at most keys", c.declaration)
	}
}

// TestDeclarationWithChangedStart: where what stands before a declared name was edited, the name is the start.
func TestDeclarationWithChangedStart(t *testing.T) {
	k := openKept(t, "sub # a b\n  foo { 1 }\nfoo;\n")
	k.replace("foo;\n", "foo; <<broken>>\n")
	require.Equal(t, "sub # a b\n  foo { 1 }", k.definition("foo;"))
	k.replace("# a b", "# c b")
	assert.Equal(t, "foo { 1 }", k.definition("foo;"))
}
