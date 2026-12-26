// ABOUTME: Tests of what the editor still answers while a file does not parse, with a stand-in parser that refuses.
// ABOUTME: Each answer is placed in the text as it is now, and what an edit touched has none.

package psc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/parse"
)

// refusingHandler is a handler whose parser refuses a text that holds "<<broken>>", and which waits for nothing.
func refusingHandler(t *testing.T) (*handler, *bytes.Buffer) {
	t.Helper()
	h, out := newTestHandler(t)
	h.initialized = true
	h.server.parseDelay, h.server.diagDelay = 0, 0
	h.server.compute = func(ctx context.Context, uri string, text []byte, prev *document, cache *parse.ModuleCache) (*document, error) {
		if bytes.Contains(text, []byte("<<broken>>")) {
			return nil, errors.New("refused")
		}
		return h.server.analyze(ctx, uri, text, prev, cache)
	}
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
	h, out := refusingHandler(t)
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
	assert.Equal(t, "refused", diags[0].Message)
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
	h, out := refusingHandler(t)
	k := &kept{t: t, h: h, out: out, text: "my $x = 1;\n<<broken>>;\n", version: 1}
	h.server.open(keptURI, 1, []byte(k.text))
	settle(h, keptURI)
	assert.Contains(t, out.String(), "refused")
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

func TestRangeEditsMoveTheKeptAnalysis(t *testing.T) {
	k := openKept(t, keptSource)
	want, declared := k.hover("$in;"), k.definition("$in;")
	// Two changes in one message, the second at a position the first one left.
	k.h.server.changes(keptURI, 2, []lspTextDocumentContentChangeEvent{
		{Range: &lspRange{}, Text: "# é\n<<broken>>;\n"},
		{Range: &lspRange{Start: lspPosition{Line: 0, Character: 2}, End: lspPosition{Line: 0, Character: 3}}, Text: "è\n"},
	})
	settle(k.h, keptURI)
	k.text = "# è\n\n<<broken>>;\n" + keptSource
	require.Equal(t, k.text, string(k.h.server.Text(keptURI).Text))
	assert.Equal(t, want, k.hover("$in;"))
	assert.Equal(t, declared, k.definition("$in;"))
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
		d := &document{of: old}
		text := old
		for range 1 + r.Intn(4) {
			start := r.Intn(len(text) + 1)
			end := start + r.Intn(min(len(text)-start, 6)+1)
			put := []byte(random(4))
			if e, ok := newTextEdit(text, start, end, put); ok {
				d.edits = append(d.edits, e)
			}
			text = slices.Concat(text[:start], put, text[end:])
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

// TestRenamedArrayIsNotListed: `@a1` renamed is gone though `$a1` beside it is not.
func TestRenamedArrayIsNotListed(t *testing.T) {
	k := openKept(t, "my ($a1, @a1) = (1, 2);\nprint @a1;\nprint $a1;\n")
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
				ed, ok := newTextEdit([]byte(e.old), 0, len(e.old), []byte(e.text))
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
	e, _ := newTextEdit([]byte("my $x;\n"), 0, 7, []byte("my $xx;\n"))
	assert.Equal(t, 5, e.start)
	e, _ = newTextEdit([]byte("a $x;\n"), 0, 6, []byte("a a $x;\n"))
	assert.True(t, e.touches(byteSpan{2, 4}), "what is put before $x on its line touches it")
}

// TestDeclarationStartsAtItsOwnWord: a line typed key by key above a declaration that begins as it does leaves the
// declaration on its own line at every key, though the keyword typed first is the same as its own.
func TestDeclarationStartsAtItsOwnWord(t *testing.T) {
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
		k := openKept(t, "say 0;\n"+c.declaration+"\n"+c.use+"\n<<here>>\n")
		k.replace("<<here>>", "<<broken>>")
		whole, answers := k.outline(), 0
		for i := range c.typed {
			k.replace(c.typed[:i]+c.declaration, c.typed[:i+1]+c.declaration)
			for name, is := range k.outline() {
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
		assert.Greater(t, answers, len(c.typed)/2, "%q: it is listed at most keys", c.declaration)
	}
}

// TestDeclarationWithChangedStart: where what stands before a declared name was edited, the name is the start.
func TestDeclarationWithChangedStart(t *testing.T) {
	k := openKept(t, "my ($c, $d) = 1;\nprint $d;\n")
	k.replace("print $d;", "print $d; <<broken>>")
	require.Equal(t, "my ($c, $d) = 1;", k.definition("$d;"))
	k.replace("$c,", "$cc,")
	assert.Equal(t, "$d) = 1;", k.definition("$d;"))
	assert.NotContains(t, k.outline(), "$c")
}
