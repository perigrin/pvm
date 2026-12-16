// ABOUTME: Tests the features chart/lex tracks, each on, off or maybe, with maybe running both ways and ending with its block.
// ABOUTME: Tests that a quiet pragma leaves nothing maybe.

package lex

import "testing"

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
