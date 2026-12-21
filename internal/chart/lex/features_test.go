// ABOUTME: Tests the features chart/lex tracks, each on, off or maybe, with maybe running both ways and ending with its block.
// ABOUTME: Tests that a quiet pragma leaves nothing maybe, that a maybe isa or say takes both readings, and a maybe class's stash.

package lex

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// featuresAt lexes src under the committed table and gives the features in force at its first token spelling at.
func featuresAt(t *testing.T, src, at string) Features {
	t.Helper()
	tt, _ := committed(t)
	s, _ := Lex([]byte(src), tt)
	for k, tk := range s.Tokens {
		if r := s.Raw[tk.Index]; src[r.Start:r.End] == at {
			return s.FeaturesAt(k)
		}
	}
	t.Fatalf("%q: no token %q", src, at)
	return Features{}
}

// readings is the names of the terminals the committed table gives src's first token spelling word.
func wordReadings(t *testing.T, src, word string) []string {
	t.Helper()
	tt, _ := committed(t)
	s, _ := Lex([]byte(src), tt)
	for _, tk := range s.Tokens {
		if r := s.Raw[tk.Index]; src[r.Start:r.End] == word {
			var names []string
			for _, x := range tt.Sets[tk.TerminalSet] {
				names = append(names, committedTab.Symbols[x].Name)
			}
			return names
		}
	}
	t.Fatalf("%q: no token %q", src, word)
	return nil
}

// TestFeaturesMaybeOff: a hint the lexer cannot read marks a feature maybe whichever way it was, so one known on
// before it (isa, signatures and state, from use v5.36) is maybe after it, not left on: the import may turn it off.
func TestFeaturesMaybeOff(t *testing.T) {
	for _, src := range []string{
		"use v5.36; use M; $x;",
		"use v5.36; use Mojo::Base -signatures; $x;",
		"use v5.36; BEGIN { 1 } $x;",
		"use v5.36; use feature @f; $x;",
	} {
		if got := featuresAt(t, src, "$x"); got.Maybe&(FeatureIsa|FeatureSignatures|FeatureState) != FeatureIsa|FeatureSignatures|FeatureState {
			t.Errorf("%q: %+v; want isa, signatures and state maybe", src, got)
		}
	}
}

// TestFeaturesQuietPragmaNoMaybe: a quiet pragma's import turns no feature on or off, so it leaves none maybe and the
// forest does not widen.
func TestFeaturesQuietPragmaNoMaybe(t *testing.T) {
	want := featuresAt(t, "use v5.36; $x;", "$x")
	for _, src := range []string{
		"use v5.36; use strict; use warnings; $x;",
		"use v5.36; no strict 'refs'; no warnings 'once'; use constant X => 1; use parent -norequire, 'B'; $x;",
	} {
		if got := featuresAt(t, src, "$x"); got != want || got.Maybe != 0 {
			t.Errorf("%q: %+v; want %+v, nothing maybe", src, got, want)
		}
	}
}

// TestFeaturesMaybeEndsAtBlock: a maybe a use inside a block sets is a hint, lexical, so it ends at the block's }.
func TestFeaturesMaybeEndsAtBlock(t *testing.T) {
	src := "use v5.36; { use M; $y; } $x;"
	if got := featuresAt(t, src, "$y"); got.Maybe&FeatureIsa == 0 {
		t.Errorf("inside the block: %+v; want isa maybe", got)
	}
	if got, want := featuresAt(t, src, "$x"), featuresAt(t, "use v5.36; $x;", "$x"); got != want {
		t.Errorf("after the block: %+v; want %+v, as before the use", got, want)
	}
}

// TestLexBothReadingsUnderMaybeIsa: under maybe isa, isa is emitted as the infix (NCRELOP) and as a word, whichever
// hint left it maybe.
func TestLexBothReadingsUnderMaybeIsa(t *testing.T) {
	for _, src := range []string{"use v5.36; use M; $x isa Foo;", "BEGIN { 1 } $x isa Foo;"} {
		if got := wordReadings(t, src, "isa"); !slices.Contains(got, "NCRELOP") || !slices.Contains(got, "BAREWORD") {
			t.Errorf("%q: isa reads %v; want the infix NCRELOP and the word BAREWORD", src, got)
		}
	}
}

// TestLexOneReadingWhenFeatureKnown: with isa known on, isa is the infix alone; known off, the word alone.
func TestLexOneReadingWhenFeatureKnown(t *testing.T) {
	if got := wordReadings(t, "use v5.36; $x isa Foo;", "isa"); !slices.Equal(got, []string{"NCRELOP"}) {
		t.Errorf("isa on: %v; want [NCRELOP]", got)
	}
	if got := wordReadings(t, "$x isa Foo;", "isa"); slices.Contains(got, "NCRELOP") {
		t.Errorf("isa off: %v; want no NCRELOP", got)
	}
}

// TestLexBothReadingsUnderMaybeClass: under maybe class, class keeps its keyword and its word readings, and a class
// statement makes its package's stash, so a typed my naming it drops the class name as toke.c does with the feature
// on (N11: the stash is added unconditionally); with the feature known off it makes none, and the name stays.
func TestLexBothReadingsUnderMaybeClass(t *testing.T) {
	tt, _ := committed(t)
	src := "use M; class Foo; my Foo $x;"
	if got := wordReadings(t, src, "class"); !slices.Contains(got, "KW_CLASS") || !slices.Contains(got, "BAREWORD") {
		t.Errorf("class reads %v; want KW_CLASS and BAREWORD", got)
	}
	for src, want := range map[string]int{src: 1, "class Foo; my Foo $x;": 2} {
		s, _ := Lex([]byte(src), tt)
		n := 0
		for _, lt := range texts(src, s) {
			if strings.HasSuffix(lt, "|Foo") {
				n++
			}
		}
		if n != want {
			t.Errorf("%q: %d tokens spell Foo, want %d", src, n, want)
		}
	}
}

// TestLexTracksFeaturesP7: indirect, bareword_filehandles, say, smartmatch and apostrophe_as_package_separator, and
// the utf8 pragma, are tracked on, off and maybe, from perl 5.42.0's feature bundles (`perl -e 'require feature;
// print "@{$feature::feature_bundle{default}}"'` prints the default bundle).
func TestLexTracksFeaturesP7(t *testing.T) {
	for name, f := range map[string]Feature{"indirect": FeatureIndirect, "bareword_filehandles": FeatureBarewordFilehandles,
		"say": FeatureSay, "smartmatch": FeatureSmartmatch, "apostrophe_as_package_separator": FeatureApostrophe} {
		if got := featuresAt(t, "use feature '"+name+"'; $x;", "$x"); got.On&f == 0 || got.Maybe&f != 0 {
			t.Errorf("%s after use feature: %+v; want on", name, got)
		}
		if got := featuresAt(t, "use feature '"+name+"'; no feature '"+name+"'; $x;", "$x"); got.On&f != 0 || got.Maybe&f != 0 {
			t.Errorf("%s after no feature: %+v; want off", name, got)
		}
		if got := featuresAt(t, "use feature '"+name+"'; use M; $x;", "$x"); got.Maybe&f == 0 {
			t.Errorf("%s after use M: %+v; want maybe", name, got)
		}
	}
	for _, c := range []struct {
		src     string
		on, off Feature
	}{
		{"$x;", FeatureIndirect | FeatureBarewordFilehandles | FeatureSmartmatch | FeatureApostrophe, FeatureSay | FeatureUTF8},
		{"use v5.10; $x;", FeatureIndirect | FeatureSay | FeatureSmartmatch, 0},
		{"use v5.36; $x;", FeatureBarewordFilehandles | FeatureSay | FeatureSmartmatch | FeatureApostrophe, FeatureIndirect},
		{"use v5.42; $x;", FeatureSay, FeatureIndirect | FeatureBarewordFilehandles | FeatureSmartmatch | FeatureApostrophe},
		{"use v5.36; no feature; $x;", FeatureIndirect | FeatureBarewordFilehandles, FeatureSay},
		{"use utf8; $x;", FeatureUTF8, 0},
		{"use utf8; use v5.36; $x;", FeatureUTF8, 0},
		{"use utf8; no utf8; $x;", 0, FeatureUTF8},
		{"use utf8 (); $x;", 0, FeatureUTF8},
	} {
		if got := featuresAt(t, c.src, "$x"); got.On&c.on != c.on || got.On&c.off != 0 || got.Maybe&(c.on|c.off) != 0 {
			t.Errorf("%q: %+v; want on %#x, off %#x", c.src, got, c.on, c.off)
		}
	}
	if got := featuresAt(t, "use utf8; use M; $x;", "$x"); got.Maybe&FeatureUTF8 == 0 {
		t.Errorf("utf8 after use M: %+v; want maybe", got)
	}
}

// TestLexBothReadingsUnderMaybeOffSay: after use v5.36 say is on and reads as the list operator alone; a use of a
// module that may turn it off leaves it maybe, and say is emitted as the list operator and as a word.
func TestLexBothReadingsUnderMaybeOffSay(t *testing.T) {
	if got := wordReadings(t, `use v5.36; say "x";`, "say"); !slices.Equal(got, []string{"LSTOP"}) {
		t.Errorf("say on: %v; want [LSTOP]", got)
	}
	if got := wordReadings(t, `use v5.36; use M; say "x";`, "say"); !slices.Contains(got, "LSTOP") || !slices.Contains(got, "BAREWORD") {
		t.Errorf("say maybe: %v; want LSTOP and BAREWORD", got)
	}
}

// TestFeaturesAtReadersHandleMaybeOff (N10): a feature a hint may have turned off is neither on nor off. It is in
// Maybe and not in On, so a reader that tests On does not read it as on; and every reader of the features, each
// FeaturesAt caller under internal/chart (hashScopes among them) and each function of this package that reads On,
// reads Maybe too, so none reads it as off.
func TestFeaturesAtReadersHandleMaybeOff(t *testing.T) {
	known := featuresAt(t, "use v5.36; $x;", "$x").On
	if got := featuresAt(t, "use v5.36; use M; $x;", "$x"); got.On&known != 0 || got.Maybe&known != known {
		t.Errorf("after use M: %+v; want each of %#x maybe and none on", got, known)
	}
	readers := 0
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		lexPkg := filepath.Dir(path) == filepath.Join("..", "lex")
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var calls, on, maybe bool
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok { // featureReading reads Maybe and is itself checked here
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "featureReading" {
						maybe = true
					}
				}
				if sel, ok := n.(*ast.SelectorExpr); ok {
					switch sel.Sel.Name {
					case "FeaturesAt":
						calls = true
					case "On":
						on = on || lexPkg
					case "Maybe":
						maybe = true
					}
				}
				return true
			})
			if calls || on {
				readers++
				if !maybe {
					t.Errorf("%s: %s reads the features but never Maybe", path, fn.Name.Name)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if readers < 5 {
		t.Errorf("%d readers found: the walk proves nothing", readers)
	}
}

// TestLexSuccessorOfMaybeWordTakesBothContexts: the token after a maybe isa or say takes the classes it has after the
// keyword and those it has after a plain word (perigrin's ruling of 2026-12-16, "Union in eb5c"). perl 5.42.0 reads
// T1's `ok(isa Local::Child('Local::Child'), …)` under `use Test::More` with isa off, Local::Child as a BAREWORD.
func TestLexSuccessorOfMaybeWordTakesBothContexts(t *testing.T) {
	for _, c := range []struct{ maybe, on, plain, next string }{
		{"use Test::More; ok(isa Local::Child('x'), 1);", "use v5.36; ok(isa Local::Child('x'), 1);", "ok(foo Local::Child('x'), 1);", "Local::Child"},
		{"use v5.36; use M; say Foo(1);", "use v5.36; say Foo(1);", "foo Foo(1);", "Foo"},
	} {
		got := wordReadings(t, c.maybe, c.next)
		if !slices.Contains(got, "BAREWORD") {
			t.Errorf("%q: %s reads %v; want BAREWORD, a plain word's successor", c.maybe, c.next, got)
		}
		for _, src := range []string{c.on, c.plain} {
			for _, x := range wordReadings(t, src, c.next) {
				if !slices.Contains(got, x) {
					t.Errorf("%q: %s reads %v; want %s, which it has in %q", c.maybe, c.next, got, x, src)
				}
			}
		}
	}
}

// TestLexSuccessorOfKnownWordKeepsOneContext: with isa or say known on, the token after it takes the keyword's
// successor classes alone, not a plain word's; with isa known off, a plain word's alone.
func TestLexSuccessorOfKnownWordKeepsOneContext(t *testing.T) {
	for _, src := range []string{"use v5.36; ok(isa Local::Child('x'), 1);", "use v5.36; say Local::Child(1);"} {
		if got := wordReadings(t, src, "Local::Child"); slices.Contains(got, "BAREWORD") || slices.Contains(got, "ATTRLIST") {
			t.Errorf("%q: Local::Child reads %v; want the keyword's successor alone, no BAREWORD or ATTRLIST", src, got)
		}
	}
	if got, want := wordReadings(t, "ok(isa Local::Child('x'), 1);", "Local::Child"), wordReadings(t, "ok(foo Local::Child('x'), 1);", "Local::Child"); !slices.Equal(got, want) {
		t.Errorf("isa off: Local::Child reads %v; want a plain word's successor %v", got, want)
	}
}

// TestLexMaybeWordBeforeFatCommaIsAString: toke.c reads a word before => as a string before it looks the word up
// (yyl_keylookup), so a maybe isa or say there is BAREWORD whatever the feature. perl 5.42.0 deparses
// `use Test::More; my %h = (a => 1, isa => 2, say => 3);` as `my(%h) = ('a', 1, 'isa', 2, 'say', 3);`.
func TestLexMaybeWordBeforeFatCommaIsAString(t *testing.T) {
	for src, words := range map[string][]string{
		"use Test::More; my %h = (a => 1, isa => 2, say => 3);": {"isa", "say"},
		"use Test::More; my $h = {isa # c\n => 1};":             {"isa"},
		"use Moose; has x => (is => 'ro', isa => 'Str');":       {"isa"},
	} {
		for _, w := range words {
			if got := wordReadings(t, src, w); !slices.Equal(got, []string{"BAREWORD"}) {
				t.Errorf("%q: %s reads %v; want [BAREWORD]", src, w, got)
			}
		}
	}
}

// TestLexKnownOffSayIsPlainWord: with say known off (the default, `no feature "say"`, a version below 5.10) toke.c
// reads it as a plain word (keywords.c), so its readings and its successor's are a plain word's. perl 5.42.0 deparses
// `no feature "say"; say Foo(1);` as `'Foo'->say(1);` and `my $x; say $x;` as `$x->say;`.
func TestLexKnownOffSayIsPlainWord(t *testing.T) {
	for _, c := range []struct{ off, plain, next string }{
		{`no feature "say"; say Foo(1);`, `no feature "say"; foo Foo(1);`, "Foo"},
		{`say Foo(1);`, `foo Foo(1);`, "Foo"},
		{`use v5.8; my $x; say $x;`, `use v5.8; my $x; foo $x;`, "$x"},
	} {
		if got, want := wordReadings(t, c.off, "say"), wordReadings(t, c.plain, "foo"); !slices.Equal(got, want) || slices.Contains(got, "LSTOP") {
			t.Errorf("%q: say reads %v; want a plain word's %v, no LSTOP", c.off, got, want)
		}
		if got, want := wordReadings(t, c.off, c.next), wordReadings(t, c.plain, c.next); !slices.Equal(got, want) {
			t.Errorf("%q: %s reads %v; want a plain word's successor %v", c.off, c.next, got, want)
		}
	}
}

// TestLexKnownOnSayKeeps: with say known on, say keeps its keyword's reading alone.
func TestLexKnownOnSayKeeps(t *testing.T) {
	for _, src := range []string{`use v5.10; say Foo(1);`, `use feature "say"; say $x;`} {
		if got := wordReadings(t, src, "say"); slices.Contains(got, "BAREWORD") || !slices.Contains(got, "LSTOP") {
			t.Errorf("%q: say reads %v; want the keyword's LSTOP alone", src, got)
		}
	}
}
