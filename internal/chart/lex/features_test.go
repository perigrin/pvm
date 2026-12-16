// ABOUTME: Tests the features chart/lex tracks, each on, off or maybe, with maybe running both ways and ending with its block.
// ABOUTME: Tests that a quiet pragma leaves nothing maybe, that a maybe isa takes both readings, and a maybe class's stash.

package lex

import (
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
func readings(t *testing.T, src, word string) []string {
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
		if got := readings(t, src, "isa"); !slices.Contains(got, "NCRELOP") || !slices.Contains(got, "BAREWORD") {
			t.Errorf("%q: isa reads %v; want the infix NCRELOP and the word BAREWORD", src, got)
		}
	}
}

// TestLexOneReadingWhenFeatureKnown: with isa known on, isa is the infix alone; known off, the word alone.
func TestLexOneReadingWhenFeatureKnown(t *testing.T) {
	if got := readings(t, "use v5.36; $x isa Foo;", "isa"); !slices.Equal(got, []string{"NCRELOP"}) {
		t.Errorf("isa on: %v; want [NCRELOP]", got)
	}
	if got := readings(t, "$x isa Foo;", "isa"); slices.Contains(got, "NCRELOP") {
		t.Errorf("isa off: %v; want no NCRELOP", got)
	}
}

// TestLexBothReadingsUnderMaybeClass: under maybe class, class keeps its keyword and its word readings, and a class
// statement makes its package's stash, so a typed my naming it drops the class name as toke.c does with the feature
// on (N11: the stash is added unconditionally); with the feature known off it makes none, and the name stays.
func TestLexBothReadingsUnderMaybeClass(t *testing.T) {
	tt, _ := committed(t)
	src := "use M; class Foo; my Foo $x;"
	if got := readings(t, src, "class"); !slices.Contains(got, "KW_CLASS") || !slices.Contains(got, "BAREWORD") {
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
