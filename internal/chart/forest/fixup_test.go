// ABOUTME: Tests the fix-up: each branch point decided by resolve's lookup and the features in force at its byte.
// ABOUTME: Readings are held to constructs.txt's perl 5.42.0 table, the census's points and hand cases probed on 5.42.0.

package forest

import (
	"bufio"
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// decided is src's fix-up under scope, given at every point: the decided path's significant tokens' texts, its
// decisions, by byte whether the path had a derivation when the point was decided, and its forest and refusal from Parse.
type decided struct {
	toks []string
	ds   []Decision
	held map[int]bool
	f    *Forest
	ref  Refusal
	path lex.Path
}

func decideSrc(t *testing.T, src string, scope Scope) decided {
	t.Helper()
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	b := []byte(src)
	held := map[int]bool{}
	p, _, _, ds := fixup(tab, r, lex.LexChoices(b, false, tab.Tokens), b, func(at int, _ lex.Path, f func() *Forest) Scope {
		held[at] = f() != nil
		return scope
	})
	out := decided{ds: ds, held: held, path: p}
	for _, tk := range p.Stream.Tokens {
		x := p.Stream.Raw[tk.Index]
		out.toks = append(out.toks, src[x.Start:x.End])
	}
	out.f, out.ref = ParseWith(tab, r, b, scope)
	return out
}

// at is the decision at byte at, and whether there is one.
func (d decided) at(at int) (Decision, bool) {
	i := slices.IndexFunc(d.ds, func(x Decision) bool { return x.Byte == at })
	if i < 0 {
		return Decision{}, false
	}
	return d.ds[i], true
}

// mainImport is a sub imported into main from byte 0 with prototype proto, "" for none.
func mainImport(name, proto string) Scope {
	return Scope{Imports: []Import{{Name: name, Prototype: proto, PrototypeKnown: true, Package: "main"}}}
}

// constructLine is one declaration state of a constructs.txt row: the row, the state, perl's reading, and the source
// of its probe.
type constructLine struct {
	row, disposition, state, reading, src string
}

// constructLines are testdata/branching/constructs.txt's lines.
func constructLines(t *testing.T) []constructLine {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", "branching", "constructs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	arg := regexp.MustCompile(`-e '([^']*)'`)
	var out []constructLine
	var row, disp string
	for _, l := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(l, "row "):
			row = strings.TrimPrefix(l, "row ")
		case strings.HasPrefix(l, "disposition: "):
			disp = strings.TrimPrefix(l, "disposition: ")
		case l == "", strings.HasPrefix(l, "note: "):
		default:
			head, _, _ := strings.Cut(l, " | ")
			cmdAt := strings.LastIndex(l, " | ")
			state, reading, ok := strings.Cut(head, ": ")
			if !ok || cmdAt < 0 {
				t.Fatalf("constructs.txt: unreadable line %q", l)
			}
			var parts []string
			for _, m := range arg.FindAllStringSubmatch(l[cmdAt:], -1) {
				parts = append(parts, m[1])
			}
			out = append(out, constructLine{row, disp, state, reading, strings.Join(parts, "\n") + "\n"})
		}
	}
	return out
}

// readingOf is the lexer reading a constructs.txt reading names.
var readingOf = map[string]lexer.Reading{"operator": lexer.ReadOperator, "term": lexer.ReadList, "block": lexer.ReadBlock, "call": lexer.ReadList}

// TestFixupPerConstructRule: for every line of constructs.txt, perl 5.42.0's reading of a word under each declaration
// state, the fix-up decides the word as perl reads it. A declared state's sub is given through a Scope import into
// main, its declaration taken out of the source; with it left in, the lexer holds the name, and no point arises at the
// word. A row the census disposes as the same segmentation, the library :infix word's among them, has no point at the
// word in any state. Where perl reports a syntax error, toke.c has left an operator expected after the word, where
// the next token begins no term, so the fix-up keeps the operator reading.
func TestFixupPerConstructRule(t *testing.T) {
	decl := regexp.MustCompile(`^sub (\w+)(\([^)]*\))?; ?`)
	word := regexp.MustCompile(`\b(foo|equ)\b`)
	checked := 0
	for _, c := range constructLines(t) {
		name := c.row + " / " + c.state
		src, scope := c.src, Scope{}
		if m := decl.FindStringSubmatch(src); m != nil {
			src, scope = src[len(m[0]):], mainImport(m[1], m[2])
			// the declaration in the source decides in the lexer: no point at the word
			own := decideSrc(t, c.src, Scope{})
			if d, ok := own.at(word.FindStringIndex(c.src)[0]); ok {
				t.Errorf("%s: %q declares the word, yet the fix-up decides it (%+v)", name, c.src, d)
			}
		}
		at := word.FindStringIndex(src)[0]
		got := decideSrc(t, src, scope)
		d, ok := got.at(at)
		checked++
		switch want, known := readingOf[c.reading]; {
		case !strings.HasPrefix(c.disposition, "branched"):
			if ok {
				t.Errorf("%s: %q: the census disposes the row %q, yet the fix-up decides a point (%+v)", name, src, c.disposition, d)
			}
		case !ok:
			t.Errorf("%s: %q: no point at the word; the decisions are %+v", name, src, got.ds)
		case c.reading == "syntax-error" && d.Reading != lexer.ReadOperator:
			t.Errorf("%s: %q: perl refuses after the word; the fix-up keeps %v, want the operator reading", name, src, d.Reading)
		case known && d.Reading != want:
			t.Errorf("%s: %q: the fix-up keeps %v, perl 5.42.0 reads %s (%v)", name, src, d.Reading, c.reading, want)
		case !known && c.reading != "syntax-error":
			t.Errorf("%s: constructs.txt names a reading %q the test does not know", name, c.reading)
		}
	}
	if checked < 80 {
		t.Fatalf("checked %d constructs.txt lines; the table has more", checked)
	}
}

// TestFixupIndirectFeature: an undeclared word before { is decided by the indirect feature in force at it. On perl
// 5.42.0 `use feature "indirect"; foo { 1 };` compiles with { as foo's indirect object block, and `no feature
// "indirect"; foo { 1 };` is a syntax error near "foo {": the word is a value, an operator expected after it.
func TestFixupIndirectFeature(t *testing.T) {
	for _, c := range []struct {
		src  string
		want lexer.Reading
	}{
		{`use feature "indirect"; foo { 1 };` + "\n", lexer.ReadBlock},
		{`foo { 1 };` + "\n", lexer.ReadBlock}, // the default bundle has indirect on
		{`no feature "indirect"; foo { 1 };` + "\n", lexer.ReadOperator},
		{`no feature "indirect"; { use feature "indirect"; } foo { 1 };` + "\n", lexer.ReadOperator},
		{`use v5.36; foo { 1 };` + "\n", lexer.ReadOperator}, // the 5.36 bundle turns indirect off
	} {
		got := decideSrc(t, c.src, Scope{})
		d, ok := got.at(strings.Index(c.src, "foo"))
		if !ok || d.Reading != c.want {
			t.Errorf("%q: decided %+v (point %v), want %v", c.src, d, ok, c.want)
		}
	}
}

// braceOpens is whether the decided path's { after the word at byte at opens a block.
func (d decided) braceOpens(at int) bool {
	s := d.path.Stream
	for _, tk := range s.Tokens {
		if x := s.Raw[tk.Index]; x.Start > at && x.Kind != lexer.Word {
			return x.OpensBlock
		}
	}
	return false
}

// TestFixupBracePrototype: a declared word before { is decided by its prototype's leading &. On perl 5.42.0, with
// `sub foo(&@)`, `foo { 1 };` deparses to `&foo(sub { 1; })`, the block an anonymous sub; with `sub foo($)` to
// `&foo({1})`, an anonymous hash; with `sub foo(;&)` the block again, the & after the ;.
func TestFixupBracePrototype(t *testing.T) {
	src := "foo { 1 };\n"
	for _, c := range []struct {
		proto string
		want  lexer.Reading
		block bool
	}{
		{"(&@)", lexer.ReadBlock, true},
		{"(&)", lexer.ReadBlock, true},
		{"(;&)", lexer.ReadBlock, true},
		{"($)", lexer.ReadList, false},
		{"(@)", lexer.ReadList, false},
		{"", lexer.ReadList, false},
	} {
		got := decideSrc(t, src, mainImport("foo", c.proto))
		d, ok := got.at(0)
		if !ok || d.Reading != c.want {
			t.Errorf("sub foo%s: decided %+v (point %v), want %v", c.proto, d, ok, c.want)
			continue
		}
		if got.braceOpens(0) != c.block {
			t.Errorf("sub foo%s: the decided path's { opens a block %v, want %v", c.proto, !c.block, c.block)
		}
	}
}

// TestFixupImportedConstantBitAnd: as T1 fcntl_accmode.t has them, O_RDONLY and O_ACCMODE imported with the empty
// prototype through a Scope make & a bitwise and: perl 5.42.0 deparses `use Fcntl qw(O_ACCMODE O_RDONLY); O_RDONLY
// & O_ACCMODE;` to `(0 & 3)`. Without the imports the plain lex reads &O_ACCMODE as a call, and the fix-up the
// undeclared word as a value, an operator after it, too.
func TestFixupImportedConstantBitAnd(t *testing.T) {
	src := "is(O_RDONLY & O_ACCMODE, O_RDONLY, 'read-only');\n"
	at := strings.Index(src, "O_RDONLY")
	scope := Scope{Imports: []Import{
		{Name: "O_ACCMODE", Prototype: "()", PrototypeKnown: true, Package: "main"},
		{Name: "O_RDONLY", Prototype: "()", PrototypeKnown: true, Package: "main"},
	}}
	got := decideSrc(t, src, scope)
	d, ok := got.at(at)
	if !ok || d.Reading != lexer.ReadOperator {
		t.Fatalf("decided %+v (point %v), want the operator reading", d, ok)
	}
	if want := []string{"is", "(", "O_RDONLY", "&", "O_ACCMODE", ",", "O_RDONLY", ",", "'read-only'", ")", ";"}; !slices.Equal(got.toks, want) {
		t.Errorf("decided path %q, want %q", got.toks, want)
	}
	if amp := got.path.Stream.Raw[got.path.Stream.Tokens[3].Index]; amp.Kind != lexer.Operator {
		t.Errorf("& is a %v on the decided path, want an operator", amp.Kind)
	}
	if got.f == nil {
		t.Errorf("the decided path is refused: %+v", got.ref)
	}
}

// TestFixupNestedPoints: perl 5.42.0 deparses `foo / bar / 2; #/` to `(('foo' / 'bar') / 2)`: foo is decided a value,
// and bar, a point inside foo's operator reading and off the plain path, is decided within that kept branch. And
// `foo { bar / 2; #/` then `};` deparses to `foo {('bar' / 2)};`: foo's block is the plain path's, and bar inside it is a
// point nested in foo's span on the plain path, decided there.
func TestFixupNestedPoints(t *testing.T) {
	got := decideSrc(t, "foo / bar / 2; #/\n", Scope{})
	want := []Decision{{0, lexer.ReadOperator}, {6, lexer.ReadOperator}}
	if !slices.Equal(got.ds, want) {
		t.Errorf("decisions %+v, want %+v", got.ds, want)
	}
	if got.held[0] || !got.held[6] {
		t.Errorf("a derivation held at %v, want one at bar alone", got.held)
	}
	if w := []string{"foo", "/", "bar", "/", "2", ";"}; !slices.Equal(got.toks, w) {
		t.Errorf("decided path %q, want %q", got.toks, w)
	}
	if got.f == nil {
		t.Errorf("the decided path is refused: %+v", got.ref)
	}

	src := "foo { bar / 2; #/\n};\n"
	got = decideSrc(t, src, Scope{})
	want = []Decision{{0, lexer.ReadBlock}, {6, lexer.ReadOperator}}
	if !slices.Equal(got.ds, want) {
		t.Errorf("%q: decisions %+v, want %+v", src, got.ds, want)
	}
	if !got.held[0] || !got.held[6] {
		t.Errorf("%q: a derivation held at %v, want one at both points", src, got.held)
	}
	if w := []string{"foo", "{", "bar", "/", "2", ";", "}", ";"}; !slices.Equal(got.toks, w) {
		t.Errorf("%q: decided path %q, want %q", src, got.toks, w)
	}
}

// lookupCase is a hand source and its scope for TestFixupUsesResolveLookup.
type lookupCase struct {
	src   string
	scope Scope
}

// lookupCases are hand sources whose points resolve's lookup decides by position, package, lexical scope and import.
var lookupCases = []lookupCase{
	{"foo / 2; #/;\nsub foo;\n", Scope{}},
	{"package P; sub foo; package main; foo / 2; #/\n", Scope{}},
	// a lexical import in a block: the point inside it is in its scope, the one after its } is not
	{"{ foo / 2; #/\n}\nfoo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "main", Lexical: true, Pos: 1}}}},
	{"package P; foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P", Pos: 10}}}},
	{"foo / 2; #/\nfoo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "main", Pos: 12}}}},
	{"P::foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P"}}}},
	{"foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", Package: "main"}}}},
}

// TestFixupUsesResolveLookup: the fix-up's decision at every census point it decides (points/ over T1, perl.git t/ and
// chalk, each file under the empty scope) and at every point of the hand cases equals what resolve's lookup and
// features give the word at the same byte of the decided path, read by the rule. A decision taken where the path
// decided so far had no derivation is counted apart (TestFixupNoForestReadsPackageInForce).
func TestFixupUsesResolveLookup(t *testing.T) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	checked, noForest := 0, 0
	check := func(name, src string, scope Scope) {
		b := []byte(src)
		held := map[int]bool{}
		p, f, _, ds := fixup(tab, r, lex.LexChoices(b, false, tab.Tokens), b, func(at int, _ lex.Path, f func() *Forest) Scope {
			held[at] = f() != nil
			return scope
		})
		res := fixupResolver(tab, f, p.Stream, b, scope, nil)
		for _, d := range ds {
			if !held[d.Byte] || f == nil {
				noForest++
				continue
			}
			k, _ := wordToken(p.Stream, d.Byte)
			sb, st := res.lookup(res.text(k), k)
			if want := res.rule(k, st == declared, sb.proto); d.Reading != want {
				t.Errorf("%s byte %d (%s): the fix-up keeps %v; resolve's lookup gives %v", name, d.Byte, res.text(k), d.Reading, want)
			}
			checked++
		}
	}
	for _, c := range lookupCases {
		check(strconv.Quote(c.src), c.src, c.scope)
	}
	hand := checked
	for corpus, root := range censusRoots(t) {
		for _, name := range censusFiles(t, corpus) {
			b, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			check(corpus+" "+name, string(b), Scope{})
		}
	}
	if hand == 0 || checked == hand {
		t.Fatalf("checked %d hand decisions and %d census decisions: the check checked nothing", hand, checked-hand)
	}
	t.Logf("%d hand and %d census decisions are resolve's lookup; %d decided without a forest", hand, checked-hand, noForest)
}

// censusRoots are the census corpora's roots, as chart.BranchCorpora finds them; the test skips without T1_CORPUS.
func censusRoots(t *testing.T) map[string]string {
	t.Helper()
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t.Skip("T1_CORPUS is not set; the check reads the census's points over T1, perl.git t/ and chalk")
	}
	out := map[string]string{"t1": t1, "perlgit": filepath.Join(cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5"), "t"),
		"chalk": cmp.Or(os.Getenv("CHALK_DIR"), "/home/user/perigrin/chalk")}
	for c, root := range out {
		if _, err := os.Stat(root); err != nil {
			t.Skipf("census corpus %s: %v", c, err)
		}
	}
	return out
}

// censusFiles are the files points/<corpus>.txt lists a point in.
func censusFiles(t *testing.T, corpus string) []string {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "testdata", "branching", "points", corpus+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if name, _, _ := strings.Cut(sc.Text(), "\t"); !strings.HasPrefix(name, "#") && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestFixupLaterDeclarationDoesNotApply: a declaration after a point decides nothing there. On perl 5.42.0 `foo / 2;
// #/;` then `sub foo;` deparses foo as 'foo' / 2 (either reading of it parses, so the decision is taken with a forest),
// and an import of foo whose use ends after the point is no sub at it
// either; the same import before the point makes the / a pattern's.
func TestFixupLaterDeclarationDoesNotApply(t *testing.T) {
	src := "foo / 2; #/;\nfoo / 2; #/;\n"
	second := strings.LastIndex(src, "foo")
	for _, c := range []struct {
		name  string
		src   string
		scope Scope
		want  map[int]lexer.Reading
	}{
		{"sub foo after the point", "foo / 2; #/;\nsub foo;\n", Scope{}, map[int]lexer.Reading{0: lexer.ReadOperator}},
		{"an import from the second line", src, Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "main", Pos: second}}},
			map[int]lexer.Reading{0: lexer.ReadOperator, second: lexer.ReadList}},
	} {
		got := decideSrc(t, c.src, c.scope)
		for at, want := range c.want {
			if d, ok := got.at(at); !ok || d.Reading != want || !got.held[at] {
				t.Errorf("%s: byte %d decided %+v (point %v), want %v with a forest", c.name, at, d, ok, want)
			}
		}
	}
}

// TestFixupOtherPackageDeclarationDoesNotApply: a sub declared in another package decides nothing in this one. On perl
// 5.42.0 `package P; sub foo; package main; foo / 2; #/` deparses foo as 'foo' / 2, and so does an import of foo into P;
// the same import into main makes the / a pattern's.
func TestFixupOtherPackageDeclarationDoesNotApply(t *testing.T) {
	for _, c := range []struct {
		src   string
		scope Scope
		want  lexer.Reading
	}{
		{"package P; sub foo; package main; foo / 2; #/\n", Scope{}, lexer.ReadOperator},
		{"package P; package main; foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P", Pos: 10}}}, lexer.ReadOperator},
		{"package P; package main; foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "main", Pos: 10}}}, lexer.ReadList},
		{"package P; foo / 2; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P", Pos: 10}}}, lexer.ReadList},
	} {
		got := decideSrc(t, c.src, c.scope)
		d, ok := got.at(strings.LastIndex(c.src, "foo"))
		if !ok || d.Reading != c.want {
			t.Errorf("%q %+v: decided %+v (point %v), want %v", c.src, c.scope.Imports, d, ok, c.want)
		}
	}
}

// TestFixupLexicalSubScoped: a lexical sub decides the points in its scope and stops at its block's }. Inside the
// block the lexer holds `my sub foo`, so no point arises and foo's / opens a pattern, as on perl 5.42.0, which
// deparses `{ my sub foo; foo / 2; #/` then `}` to a call of foo with that match; after the }, foo is undeclared and
// decided a value. A lexical export, a lexical import, behaves alike: in scope inside its block, a term follows the
// word; after the }, an operator.
func TestFixupLexicalSubScoped(t *testing.T) {
	src := "{ my sub foo; foo / 2; #/\n}\nfoo / 2; #/\n"
	got := decideSrc(t, src, Scope{})
	if _, ok := got.at(strings.Index(src, "foo /")); ok {
		t.Errorf("a point inside my sub foo's scope: %+v", got.ds)
	}
	if !slices.Contains(got.toks, "/ 2; #/\n}") && !slices.Contains(got.toks, "/ 2; #/") {
		t.Errorf("inside its scope foo is not followed by a pattern: %q", got.toks)
	}
	if d, ok := got.at(strings.LastIndex(src, "foo")); !ok || d.Reading != lexer.ReadOperator {
		t.Errorf("after the }: decided %+v (point %v), want the operator reading", d, ok)
	}

	src = "{ foo / 2; #/\n}\nfoo / 2; #/\n"
	scope := Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "main", Lexical: true, Pos: 1}}}
	got = decideSrc(t, src, scope)
	for at, want := range map[int]lexer.Reading{strings.Index(src, "foo"): lexer.ReadList, strings.LastIndex(src, "foo"): lexer.ReadOperator} {
		if d, ok := got.at(at); !ok || d.Reading != want {
			t.Errorf("a lexical import: byte %d decided %+v (point %v), want %v", at, d, ok, want)
		}
	}
}

// TestFixupDecidedPointKeepsOneBranch: the decided parse is of one linear path, one span per token, and at the point
// only the kept reading's tokens follow the word.
func TestFixupDecidedPointKeepsOneBranch(t *testing.T) {
	for _, c := range []struct {
		src   string
		scope Scope
		want  []string
	}{
		{"foo / 2; #/\n", Scope{}, []string{"foo", "/", "2", ";"}},
		{"foo / 2; #/\n", mainImport("foo", ""), []string{"foo", "/ 2; #/"}},
	} {
		got := decideSrc(t, c.src, c.scope)
		if len(got.ds) != 1 {
			t.Errorf("%q: decisions %+v, want one", c.src, got.ds)
		}
		if !slices.Equal(got.toks, c.want) {
			t.Errorf("%q: decided path %q, want %q", c.src, got.toks, c.want)
		}
		if got.f == nil {
			t.Errorf("%q: refused %+v", c.src, got.ref)
			continue
		}
		if len(got.f.Spans) != len(got.path.Stream.Tokens) {
			t.Errorf("%q: the forest is not one path's: %d spans for %d tokens", c.src, len(got.f.Spans), len(got.path.Stream.Tokens))
		}
	}
}

// TestFixupNoForestReadsPackageInForce: `package P; foo / 25; use M; 1 / 2;` with foo imported into P: its plain path,
// reading foo's / as a pattern's up to `1 /`, has no derivation, so the package is read from what it holds before the
// token it dies at. Perl 5.42.0 reads foo as P's sub, a term after it.
func TestFixupNoForestReadsPackageInForce(t *testing.T) {
	src := "package P; foo / 25; use M; 1 / 2;\n"
	at := strings.Index(src, "foo")
	got := decideSrc(t, src, Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P", Pos: 10}}})
	d, ok := got.at(at)
	if !ok || got.held[at] || d.Reading != lexer.ReadList {
		t.Errorf("decided %+v (point %v); want the term reading, decided without a derivation", d, ok)
	}
	// as with a derivation
	got = decideSrc(t, "package P; foo / 25; #/\n", Scope{Imports: []Import{{Name: "foo", PrototypeKnown: true, Package: "P", Pos: 10}}})
	if d, ok := got.at(at); !ok || !got.held[at] || d.Reading != lexer.ReadList {
		t.Errorf("with a forest: decided %+v (point %v), want the term reading", d, ok)
	}
}

// TestFixupDenseFileCost times the fix-up over a file whose every point's decision changes the path, so each re-parses
// the whole file (residual D4 of the compile-order amendment's assessment): n such points cost n+1 builds of the
// file's forest, which it checks, and the time is logged for comparison with one plain parse.
func TestFixupDenseFileCost(t *testing.T) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	const n = 40
	var b strings.Builder
	for i := range n {
		b.WriteString("O_" + strconv.Itoa(i) + " & $x;\n")
	}
	src := []byte(b.String())
	var scope Scope
	for i := range n {
		scope.Imports = append(scope.Imports, Import{Name: "O_" + strconv.Itoa(i), Prototype: "()", PrototypeKnown: true, Package: "main"})
	}
	before := fixupParses.Load()
	start := time.Now()
	f, ref := ParseWith(tab, r, src, scope)
	decide := time.Since(start)
	if f == nil {
		t.Fatalf("refused: %+v", ref)
	}
	if got := fixupParses.Load() - before; got != n+1 {
		t.Errorf("%d builds for %d changing decisions, want %d", got, n, n+1)
	}
	start = time.Now()
	ParseWithOptions(tab, r, src, scope, Options{Linear: true})
	t.Logf("%d changing points in %d bytes: decided parse %v, plain parse %v", n, len(src), decide, time.Since(start))
}

// TestFixupDefaultParseDecides: plain forest.Parse, with no option and no scope, decides the branch point of an
// undeclared word as perl does: perl 5.42.0 deparses `foo / 25;` as `('foo' / 25)`, a division, where the plain lex
// reads a term after the word and opens a pattern at the `/`, up to the one closing the comment.
func TestFixupDefaultParseDecides(t *testing.T) {
	src := "foo / 25; #/;\n"
	f, ref := Parse(committedTables(t), []byte(src), Scope{})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	var got []string
	for _, sp := range f.Spans {
		got = append(got, src[sp.Start:sp.End])
	}
	if want := []string{"foo", "/", "25", ";"}; !slices.Equal(got, want) {
		t.Errorf("%q parses over %q, want perl's division %q", src, got, want)
	}
}

// TestFixupClassSlotTerm: an undeclared word in the class slot of an undeclared method word is decided a term, as
// toke.c's intuit_method takes it, so the { after it opens an anonymous hash: perl 5.42.0 deparses `new Foo { a => 1 };`
// as `'Foo'->new({'a', 1})`, and the decided file parses. A keyword before the word leaves no class slot, and a
// declared word before it is a call, not a method, so the word's own rule decides it: `sub new; new Foo { 1 }` is
// `new(Foo {1})` on 5.42.0, an indirect object's block. intuit_method consumes the class word itself, so the word after
// a class is no class, and in a longer chain the slots alternate; each row's perl 5.42.0 reading is quoted.
func TestFixupClassSlotTerm(t *testing.T) {
	for _, c := range []struct {
		src, at string
		want    lexer.Reading
	}{
		{"new Foo { a => 1 };\n", "Foo", lexer.ReadList},
		{"sub new; new Foo { 1 };\n", "Foo", lexer.ReadBlock},
		{"foo bar baz / 2; #/;\n", "baz", lexer.ReadOperator},    // 'bar'->foo('baz' / 2)
		{"foo bar baz < 2; #>;\n", "baz", lexer.ReadOperator},    // 'bar'->foo('baz' < 2)
		{"foo bar baz & 1;\n", "baz", lexer.ReadOperator},        // 'bar'->foo('baz' & 1)
		{"new Foo bar { a => 1 };\n", "bar", lexer.ReadBlock},    // 'Foo'->new((bar {'a', 1}))
		{"foo bar baz { 1 };\n", "baz", lexer.ReadBlock},         // 'bar'->foo((baz {1}))
		{"foo bar baz qux { a => 1 };\n", "qux", lexer.ReadList}, // 'bar'->foo('qux'->baz({'a', 1}))
		{"foo bar baz qux / 2; #/;\n", "qux", lexer.ReadList},    // 'bar'->foo('qux'->baz(/ 2; #/))
		// intuit_method refuses a word naming a filehandle first (GvIO), so the word after one is no class (perl 5.42.0)
		{"print STDERR foo { a => 1 };\n", "foo", lexer.ReadBlock}, // print STDERR (foo {'a', 1})
		{"print STDERR foo / 2; #/;\n", "foo", lexer.ReadOperator}, // print STDERR 'foo' / 2
		{"print STDERR foo < 2; #>;\n", "foo", lexer.ReadOperator}, // print STDERR 'foo' < 2
		{"printf STDERR foo { a => 1 };\n", "foo", lexer.ReadBlock},
		{"package Foo; print ARGV foo { a => 1 };\n", "foo", lexer.ReadBlock}, // print ARGV (foo {'a', 1})           // printf STDERR (foo {'a', 1})
		{"package Foo; print stdin foo { a => 1 };\n", "foo", lexer.ReadList}, // print 'foo'->stdin({'a', 1}): stdin is main's only
		{"print FH foo { a => 1 };\n", "foo", lexer.ReadList},                 // print 'foo'->FH({'a', 1}): no open, so FH has no IO
	} {
		got := decideSrc(t, c.src, Scope{})
		d, ok := got.at(strings.Index(c.src, c.at))
		if !ok || d.Reading != c.want {
			t.Errorf("%q: decided %+v at %s (point %v), want reading %d", c.src, d, c.at, ok, c.want)
		}
		if got.f == nil {
			t.Errorf("%q: Parse refuses it: %+v", c.src, got.ref)
		}
	}
}

// TestFixupIndirectObjectScalarParses: an undeclared word before a scalar is decided a term, and the decided path keeps
// its method-call reading: perl 5.42.0 deparses `STDOUT $foo bar();` as `$foo->STDOUT(bar())`, which needs the word
// mapped to METHCALL0 before a scalar the list reading lexes as TermFollows.
func TestFixupIndirectObjectScalarParses(t *testing.T) {
	src := "STDOUT $foo bar();\n"
	got := decideSrc(t, src, Scope{})
	if d, ok := got.at(0); !ok || d.Reading != lexer.ReadList {
		t.Errorf("decided %+v (point %v), want the term reading", d, ok)
	}
	if got.f == nil {
		t.Errorf("%q: Parse refuses it: %+v", src, got.ref)
	}
}

// TestFixupLexesAgainDropsDecisions: a caller that gives a hint only after points past its byte are decided has the
// file lexed again, and those decisions made again: HD, main's sub that takes a term while class P is no package, is then
// a word nothing declares in P and an operator's left side; FOO in the block is then in a string, no point, and its decision goes to no other word. The
// decision before the hint's byte is kept, and its scope not asked for again.
func TestFixupLexesAgainDropsDecisions(t *testing.T) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	foo := Import{Name: "FOO", Prototype: "()", PrototypeKnown: true, Package: "main"}
	hd := Import{Name: "HD", Prototype: "($)", PrototypeKnown: true, Package: "main"}
	for _, c := range []struct {
		src, feature, late string // the hint, for the byte past use M;, comes with the first point past late
		want               []string
	}{
		{"my $a = FOO / 3; use M; class P { my $z = HD / 25; my $q = 1 / 2; } my $b = FOO / 4;", "class", "HD / 25",
			[]string{"FOO / 3 operator", "HD / 25 operator", "FOO / 4 operator"}},
		{"my $a = FOO / 3; use M; sub f ($x = \"a) { FOO / 2 }\", $y = 1) { $x } my $b = FOO / 5;", "signatures", "FOO / 2",
			[]string{"FOO / 3 operator", "FOO / 5 operator"}},
	} {
		src, late := []byte(c.src), strings.Index(c.src, c.late)
		hint := Hint{On: true, Features: []string{c.feature}, Pos: strings.Index(c.src, "use M;") + len("use M;")}
		told, seen, first := false, false, 0
		p, _, _, ds := fixup(tab, r, lex.LexChoices(src, false, tab.Tokens), src, func(at int, _ lex.Path, _ func() *Forest) Scope {
			told = told || at > late
			seen = seen || at == late
			if at == strings.Index(c.src, "FOO") {
				first++
			}
			s := Scope{Imports: []Import{foo, hd}, Loaded: &Loaded{}}
			if told {
				s.Hints = []Hint{hint}
			}
			return s
		})
		if !seen || first != 1 {
			t.Errorf("%q: the point at %q asked: %v, the first point asked %d times, want once", c.src, c.late, seen, first)
		}
		var got []string
		for _, d := range ds {
			got = append(got, c.src[d.Byte:d.Byte+len("FOO / 3")]+map[bool]string{true: " operator", false: " term"}[d.Reading == lexer.ReadOperator])
			if _, ok := wordToken(p.Stream, d.Byte); !ok {
				t.Errorf("%q: decided a word at %d the path does not hold", c.src, d.Byte)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: decided %q, want %q", c.src, got, c.want)
		}
	}
}
