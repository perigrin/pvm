// ABOUTME: The fix-up as the loader drives it: each branch point decided in compile order, under what the loader read.
// ABOUTME: An external test package, so the loader (which imports forest) gives each scope; every case probed on perl 5.42.0.

package forest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

// fixupModules are the modules the loader-backed cases load, each in pure Perl: Foo exports foo with no prototype,
// Bar exports blk with (&), Hsh exports blk with none, Xs exports xfoo from C (XSLoader, no .xs and no .tpm, so its
// prototype is not read), Dyn computes its export list, and Pm and Pn hold a point of their own before a use of a
// module that does not exist, Pn after importing foo; Cc exports C1, a constant whose name it computes, and Cp
// one a string eval defines with (&;@); X exports foo as Foo does.
var fixupModules = map[string]string{
	"Foo.pm": "package Foo; use Exporter \"import\"; our @EXPORT = (\"foo\"); sub foo {} 1;\n",
	"Bar.pm": "package Bar; use Exporter \"import\"; our @EXPORT = (\"blk\"); sub blk(&) {} 1;\n",
	"Hsh.pm": "package Hsh; use Exporter \"import\"; our @EXPORT = (\"blk\"); sub blk {} 1;\n",
	"Xs.pm":  "package Xs; require XSLoader; XSLoader::load(); use Exporter \"import\"; our @EXPORT = (\"xfoo\"); 1;\n",
	"Dyn.pm": "package Dyn; use Exporter \"import\"; our @EXPORT = map { \"dfoo\" } 1; sub dfoo {} 1;\n",
	"Pm.pm":  "package Pm;\nfoo / 2; use NoSuchModule; #/;\n1;\n",
	"Pn.pm":  "package Pn;\nuse Foo;\nfoo / 2; use NoSuchModule; #/;\n1;\n",
	"Cc.pm":  "package Cc; use Exporter \"import\"; our @EXPORT = (\"C1\"); my $n; BEGIN { $n = \"C1\" } use constant $n => 1; 1;\n",
	"Cp.pm":  "package Cp; use Exporter \"import\"; our @EXPORT = (\"C1\"); my $n = \"C1\"; eval \"sub $n (&;@) {1}\"; 1;\n",
	"X.pm":   "package X; use Exporter \"import\"; our @EXPORT = (\"foo\"); sub foo {} 1;\n",
}

// fixupDir is a directory holding fixupModules.
func fixupDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range fixupModules {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// compiled is src loaded on dir as perl's whole @INC (Known), so a module not found is perl's Can't locate.
func compiled(t *testing.T, dir, src string) *load.Result {
	t.Helper()
	res := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Known: true})
	if res.File == nil || res.File.Stream == nil {
		t.Fatalf("%q: the loader kept no decided file", src)
	}
	return res
}

// decidedTokens are the texts of the significant tokens of the file as the loader decided it.
func decidedTokens(res *load.Result, src string) []string {
	s := res.File.Stream
	var out []string
	for _, tk := range s.Tokens {
		x := s.Raw[tk.Index]
		out = append(out, src[x.Start:x.End])
	}
	return out
}

// named is whether module is loaded, or named by an unread import or a compile error, by res.
func named(res *load.Result, module string) bool {
	if slices.Contains(res.Loaded, module) || res.Error != nil && res.Error.Module == module {
		return true
	}
	return slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return u.Module == module || strings.Contains(u.Reason, module) })
}

// TestFixupCompileOrderDiscardedBranch: a use on a discarded branch is never compiled, and one on the kept branch is.
// On perl 5.42.0, `foo / 2; use M; #/;` with foo undeclared deparses `('foo' / 2); use M;` and fails "Can't locate
// M.pm"; with foo imported (`use Foo;`) or forward-declared (`sub foo;`) it deparses `foo(/ 2; use M; #/)`, compiles,
// and loads no M; and `use Foo; foo / 2; use Bar; #/;` then `blk { 1 };` compiles with no blk declared, Bar never
// loaded.
func TestFixupCompileOrderDiscardedBranch(t *testing.T) {
	dir := fixupDir(t)
	res := compiled(t, dir, "foo / 2; use M; #/;")
	if res.Error == nil || res.Error.Module != "M" || !strings.HasPrefix(res.Error.Message, "Can't locate M.pm") {
		t.Errorf("foo undeclared: compile error %+v, want Can't locate M.pm", res.Error)
	}
	for _, src := range []string{"use Foo; foo / 2; use M; #/;", "sub foo; foo / 2; use M; #/;"} {
		res := compiled(t, dir, src)
		if named(res, "M") {
			t.Errorf("%q: M is compiled from the discarded branch: error %+v, loaded %v, unread %+v", src, res.Error, res.Loaded, res.Unread)
		}
		if toks := decidedTokens(res, src); !slices.Contains(toks, "/ 2; use M; #/") {
			t.Errorf("%q: decided %q, want foo's / a pattern's", src, toks)
		}
	}
	src := "use Foo; foo / 2; use Bar; #/;\nblk { 1 };\n"
	res = compiled(t, dir, src)
	if named(res, "Bar") || slices.ContainsFunc(res.Decls, func(d load.Decl) bool { return d.Name == "blk" }) {
		t.Errorf("%q: a declaration from the discarded branch applies: loaded %v, decls %+v", src, res.Loaded, res.Decls)
	}
}

// TestFixupUseInsideKeptBranchApplies: a use the plain lex does not see, inside the kept reading, applies from its end.
// The plain lex reads an undeclared foo's / as a pattern's; perl 5.42.0 deparses `foo / 2; use Bar; #/;` then `blk {
// 1 };` to `('foo' / 2); use Bar; &blk(sub { 1; });`, blk Bar's (&) export from the end of the use.
func TestFixupUseInsideKeptBranchApplies(t *testing.T) {
	src := "foo / 2; use Bar; #/;\nblk { 1 };\n"
	res := compiled(t, fixupDir(t), src)
	end := strings.Index(src, "use Bar;") + len("use Bar;")
	if !slices.ContainsFunc(res.Decls, func(d load.Decl) bool { return d.Name == "blk" && d.Prototype == "(&)" && d.Pos == end }) {
		t.Errorf("blk from the end of use Bar (byte %d): decls %+v, loaded %v", end, res.Decls, res.Loaded)
	}
	if toks := decidedTokens(res, src); !slices.Equal(toks[:4], []string{"foo", "/", "2", ";"}) {
		t.Errorf("decided %q, want foo a value", toks)
	}
}

// TestFixupDiscardedBranchModuleNotLoaded: a module named only by a use on a discarded branch is not loaded, and gives
// no Can't locate and no loader gap, though it does not exist: on perl 5.42.0 `use Foo; foo / 2; use NoSuch; #/;`
// compiles. Under an @INC the loader does not know whole, a module not found would be a gap, so neither may name it.
func TestFixupDiscardedBranchModuleNotLoaded(t *testing.T) {
	dir := fixupDir(t)
	src := "use Foo; foo / 2; use NoSuch; #/;\n"
	for _, res := range []*load.Result{compiled(t, dir, src), load.Load([]byte(src), dir)} {
		if named(res, "NoSuch") {
			t.Errorf("NoSuch is named: error %+v, loaded %v, unread %+v", res.Error, res.Loaded, res.Unread)
		}
		if !slices.Contains(res.Loaded, "Foo") {
			t.Errorf("Foo, before the point, is not loaded: %v", res.Loaded)
		}
	}
}

// TestFixupUndetectedFactTakenAbsent: a deciding fact the loader cannot read is taken as absent, and its gap sits at
// the use that brings it, never on the point. Xs exports xfoo from C with no .tpm, so xfoo's prototype is not read: it
// is declared with none, a list operator, as perl 5.42.0 reads such an export (`use Pfoo; xfoo / 2; #/;`, Pfoo's xfoo
// having no prototype, deparses `xfoo(/ 2; #/)`), and the gap is unread at the end of `use Xs;`.
func TestFixupUndetectedFactTakenAbsent(t *testing.T) {
	src := "use Xs; xfoo / 2; #/;\n"
	res := compiled(t, fixupDir(t), src)
	end := len("use Xs;")
	if !slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return u.Module == "Xs" && u.Name == "xfoo" && u.Pos == end }) {
		t.Errorf("no gap for xfoo at the end of use Xs (byte %d): %+v", end, res.Unread)
	}
	if toks := decidedTokens(res, src); !slices.Equal(toks, []string{"use", "Xs", ";", "xfoo", "/ 2; #/", ";"}) {
		t.Errorf("decided %q, want xfoo a list operator, its / a pattern's", toks)
	}
	at := strings.Index(src, "xfoo")
	if slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return u.Pos == at }) {
		t.Errorf("a gap at the point: %+v", res.Unread)
	}
}

// TestFixupGapFactKeepsOneBranch: where the loader cannot read whether a word is declared, the point keeps the one
// branch perl takes with the word absent, never both. Dyn's export list is computed, so dfoo is not known: the point
// is decided as perl 5.42.0 reads an undeclared dfoo (`dfoo / 2; #/;` deparses `('dfoo' / 2)`), the gap is at the end
// of `use Dyn;`, and the file's forest is one linear path's.
func TestFixupGapFactKeepsOneBranch(t *testing.T) {
	src := "use Dyn; dfoo / 2; #/;\n"
	res := compiled(t, fixupDir(t), src)
	if toks := decidedTokens(res, src); !slices.Equal(toks, []string{"use", "Dyn", ";", "dfoo", "/", "2", ";"}) {
		t.Errorf("decided %q, want dfoo a value", toks)
	}
	if !slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return u.Module == "Dyn" && u.Pos == len("use Dyn;") }) {
		t.Errorf("no gap at the end of use Dyn: %+v", res.Unread)
	}
	if res.File.Forest == nil {
		t.Errorf("the decided file has no forest")
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	f, ref := forest.Parse(tab, []byte(src), res.Scope())
	if f == nil || len(f.Spans) != len(res.File.Stream.Tokens) {
		t.Errorf("the file decided under the loader's scope: %+v", ref)
	}
}

// TestFixupImportedPrototypeDecidesBrace: an export the loader read with an & prototype makes a following { a block,
// and the same export with no prototype an anonymous hash: on perl 5.42.0 `use Bar; blk { 1 };` deparses to
// `&blk(sub { 1; })` and `use Hsh; blk { 1 };` to `blk({1})`.
func TestFixupImportedPrototypeDecidesBrace(t *testing.T) {
	dir := fixupDir(t)
	for module, block := range map[string]bool{"Bar": true, "Hsh": false} {
		src := "use " + module + "; blk { 1 };\n"
		res := compiled(t, dir, src)
		s := res.File.Stream
		brace := -1
		for k, tk := range s.Tokens {
			if x := s.Raw[tk.Index]; src[x.Start:x.End] == "{" {
				brace = k
				break
			}
		}
		if brace < 0 {
			t.Fatalf("%q: no { on the decided path: %q", src, decidedTokens(res, src))
		}
		if got := s.Raw[s.Tokens[brace].Index].OpensBlock; got != block {
			t.Errorf("%q: the { opens a block %v, want %v", src, got, block)
		}
	}
}

// TestFixupUnknownPrototypeRefusesNothing: an export whose prototype is not known is read as a list operator, and as a
// sub of no arguments, or one taking a block, where the file is refused with that: on perl 5.42.0 each compiles but
// `C1 /2/, 1;` and `C1 "a", 1;` with Cc, whose C1 takes no arguments, which the chart does not know.
func TestFixupUnknownPrototypeRefusesNothing(t *testing.T) {
	dir := fixupDir(t)
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for src, after := range map[string]string{
		"use Cc; $y = C1 / 2; $w = 1 / 3;\n":                "/",
		"use Cc; $y = C1 / 2; foo / 3; $z = C1 / C1 / 2;\n": "/",
		"use Cc; $y = C1 < 2;\n":                            "<",
		"use Cc; $y = C1 x 2;\n":                            "x",
		"use Cc; $y = C1 /2/, 1;\n":                         "/2/",
		"use Cc; $y = C1 \"a\", 1;\n":                       "\"a\"",
		"use Cp; $y = C1 { $_ > 1 } @l;\n":                  "{",
		"use Cp; C1 { $_ => 1 } 1;\n":                       "{",
		"use Cp; C1 { $_ } sort { 1 } @l;\n":                "{",
		"use Cp; C1 { $_ } -1;\n":                           "{",
	} {
		res := compiled(t, dir, src)
		if toks := decidedTokens(res, src); toks[slices.Index(toks, "C1")+1] != after {
			t.Errorf("%q: decided %q, want %s after C1", src, toks, after)
		}
		if f, ref := forest.Parse(tab, []byte(src), res.Scope()); f == nil {
			t.Errorf("%q is refused: %+v", src, ref)
		}
		if !slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return (u.Module == "Cc" || u.Module == "Cp") && u.Name == "C1" }) {
			t.Errorf("%q: no gap for C1: %+v", src, res.Unread)
		}
	}
}

// TestFixupModulePointDecided: a point inside a module is decided as the use compiles the module, under what the
// module has brought in before it. On perl 5.42.0 `use Pm;` fails "Can't locate NoSuchModule.pm" at Pm.pm line 2, Pm's
// undeclared foo a value, and `use Pn;` compiles, Pn having imported foo first, so its / opens a pattern.
func TestFixupModulePointDecided(t *testing.T) {
	dir := fixupDir(t)
	if res := compiled(t, dir, "use Pm;\n"); !named(res, "NoSuchModule") {
		t.Errorf("use Pm: NoSuchModule, on Pm's kept branch, is not named: %+v", res.Unread)
	}
	if res := compiled(t, dir, "use Pn;\n"); named(res, "NoSuchModule") {
		t.Errorf("use Pn: NoSuchModule, on Pn's discarded branch, is named: %+v", res.Unread)
	}
}

// TestFixupCompileOrderNestedStatements: a point is decided under exactly the compile-time code that ends before its
// byte, at the granularity of each use and BEGIN block, nested ones included, and none that a decision discards.
// Each want is perl 5.42.0's -MO=Deparse,-p reading at the point: a value (operator) or foo taking the pattern (term).
func TestFixupCompileOrderNestedStatements(t *testing.T) {
	dir := fixupDir(t)
	for _, c := range []struct {
		src, word string
		term      bool
	}{
		// a BEGIN in the middle of the point's statement applies from its own }: `foo(/ 2; #/)`; without it 'foo' / 2
		{"my $x = do { BEGIN { *main::foo = sub { 7 } } 1 } + foo / 2; #/;\n", "foo", true},
		{"my $x = do { 1 } + foo / 2; #/;\n", "foo", false},
		// the same for a BEGIN that requires and imports, and for a use nested in an expression
		{"my $x = do { BEGIN { require X; X->import } 1 } + foo / 1; #/;\n", "foo", true},
		{"my $y = do { use Foo; 1 } + foo / 2; #/;\n", "foo", true},
		// a use inside a BEGIN block that holds the point applies before it: `foo(/ 2; #/)`; without it 'foo' / 2
		{"BEGIN { use Foo; foo / 2; #/;\n}\n", "foo", true},
		{"BEGIN { foo / 2; #/;\n}\n", "foo", false},
		// a BEGIN on the discarded branch (foo a value, the block in a comment) never runs: (('bar' / 2) / 1)
		{"foo /1;#/; BEGIN { *bar = sub { @_ } }\nbar /2/ +1;\n", "bar", false},
		// a use only the kept reading holds is loaded: O_RDONLY is (), so `use Data::Dumper;` compiles
		{"use Fcntl qw(O_RDONLY); O_RDONLY /1; use Data::Dumper; #/;\n", "O_RDONLY", false},
	} {
		res := compiled(t, dir, c.src)
		toks := decidedTokens(res, c.src)
		i := slices.Index(toks, c.word)
		if i < 0 || i+1 == len(toks) {
			t.Errorf("%q: no %s on the decided path %q", c.src, c.word, toks)
			continue
		}
		if term := strings.HasPrefix(toks[i+1], "/") && len(toks[i+1]) > 1; term != c.term {
			t.Errorf("%q: %s takes a pattern %v on the decided path %q, perl %v", c.src, c.word, term, toks, c.term)
		}
	}
	if res := compiled(t, dir, "use Fcntl qw(O_RDONLY); O_RDONLY /1; use Data::Dumper; #/;\n"); !named(res, "Data::Dumper") {
		t.Errorf("Data::Dumper, on the kept reading, is not loaded: %v %+v", res.Loaded, res.Unread)
	}
}

// TestFixupAttributeHandlerTakenAbsent: an attributed declaration whose handler perl calls as it compiles (an
// implicit use attributes) is code the loader does not run: its gap sits at the declaration's end and what the handler
// defines is taken as absent at a later point. Perl 5.42.0 deparses `sub MODIFY_CODE_ATTRIBUTES { *main::bar = sub
// {}; () } sub foo :X {} bar / 2; #/;` to `bar(/ 2; #/)`, the handler having defined bar; the loader, not running it,
// keeps bar a value, on one branch, and records why.
func TestFixupAttributeHandlerTakenAbsent(t *testing.T) {
	src := "sub MODIFY_CODE_ATTRIBUTES { *main::bar = sub {}; () } sub foo :X {} bar / 2; #/;\n"
	res := compiled(t, fixupDir(t), src)
	end := strings.Index(src, "{} bar") + len("{}")
	if !slices.ContainsFunc(res.Unread, func(u load.Unread) bool { return u.Module == "attribute" && u.Pos == end }) {
		t.Errorf("no gap at the end of the attributed declaration (byte %d): %+v", end, res.Unread)
	}
	if toks := decidedTokens(res, src); !slices.Equal(toks[len(toks)-4:], []string{"bar", "/", "2", ";"}) {
		t.Errorf("decided %q, want bar a value", toks)
	}
}
