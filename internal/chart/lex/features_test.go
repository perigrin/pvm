// ABOUTME: Tests the features chart/lex tracks, each on or off, from the file's own statements and from the loader's hint calls.
// ABOUTME: Tests that a use the lexer cannot read changes none, that a hint ends with its block, and isa's, say's and class's readings.

package lex

import (
	"slices"
	"strings"
	"testing"
)

// featuresAt lexes src under the committed table and gives the features in force at its first token spelling at.
func featuresAt(t *testing.T, src, at string, hints ...Hint) Features {
	t.Helper()
	tt, _ := committed(t)
	s, _ := Lex([]byte(src), tt, hints...)
	for k, tk := range s.Tokens {
		if r := s.Raw[tk.Index]; src[r.Start:r.End] == at {
			return s.FeaturesAt(k)
		}
	}
	t.Fatalf("%q: no token %q", src, at)
	return Features{}
}

// readings is the names of the terminals the committed table gives src's first token spelling word.
func wordReadings(t *testing.T, src, word string, hints ...Hint) []string {
	t.Helper()
	tt, _ := committed(t)
	s, _ := Lex([]byte(src), tt, hints...)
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

// TestFeaturesUnreadUseChangesNone: a use the lexer cannot read and a BEGIN block leave each feature as it was, on or
// off: what they change comes from the loader's hints, and what the loader could not read is taken as absent.
func TestFeaturesUnreadUseChangesNone(t *testing.T) {
	for _, before := range []string{"", "use v5.36; ", "use feature 'say'; "} {
		want := featuresAt(t, before+"$x;", "$x")
		for _, src := range []string{"use M; ", "use Mojo::Base -signatures; ", "BEGIN { 1 } ", "use feature @f; ", "no M; ",
			"use strict; use warnings; ", "no strict 'refs'; use constant X => 1; use parent -norequire, 'B'; "} {
			if got := featuresAt(t, before+src+"$x;", "$x"); got != want {
				t.Errorf("%q: %+v; want %+v, as before it", before+src, got, want)
			}
		}
	}
}

// TestFeaturesListForms: a feature list's quoted names are read in parentheses and after a version too, up to the first
// item that is no quoted name; an empty list calls no import, and only a bare `no feature` returns to the default
// bundle. perl 5.42.0 agrees on each: `use v5.36; no feature (); say 1;` prints 1, and without the () is an error.
func TestFeaturesListForms(t *testing.T) {
	for src, on := range map[string]bool{
		"use feature ('say'); $x;":              true,
		"use feature ('state', ('say')); $x;":   true,
		"use feature 1.80 'say'; $x;":           true,
		"use feature 1.80; $x;":                 false,
		"use feature 'say', @f; $x;":            true,
		"use feature @f, 'say'; $x;":            false,
		"{ use feature 'say' } $x;":             false,
		"{ use feature 'say'; $x }":             true,
		"use v5.36; no feature (); $x;":         true,
		"use v5.36; no feature qw(); $x;":       true,
		"use v5.36; no feature; $x;":            false,
		"use v5.36; no feature ('say'); $x;":    false,
		"use v5.36; { no feature } $x;":         true,
		"use v5.36; { no feature; $x }":         false,
		"use v5.36; no feature 1.80; $x;":       false,
		"use v5.36; no feature 'say', @f; $x;":  false,
		"use v5.36; no experimental 'isa'; $x;": true,
	} {
		if got := featuresAt(t, src, "$x").On&FeatureSay != 0; got != on {
			t.Errorf("%q: say on %v, want %v", src, got, on)
		}
	}
}

// TestMapAppliesHints: a hint call applies from the first token at or after its Pos to the end of the block that token
// is in, over what the file's own statements set before it and under what they set after.
func TestMapAppliesHints(t *testing.T) {
	on := func(pos int, names ...string) Hint { return Hint{On: true, Features: names, Pos: pos} }
	off := func(pos int, names ...string) Hint { return Hint{Features: names, Pos: pos} }
	for _, c := range []struct {
		src   string
		hints []Hint
		want  bool // say on at $x
	}{
		{"use M; $x;", []Hint{on(6, "say")}, true},
		{"use M; $x;", []Hint{on(6, ":5.36")}, true},
		{"use M; $x;", []Hint{on(6, "say"), off(6, "say")}, false},
		{"$x; use M;", []Hint{on(10, "say")}, false},
		{"{ use M; $x }", []Hint{on(8, "say")}, true},
		{"{ use M; } $x;", []Hint{on(8, "say")}, false},
		{"{ use M } $x;", []Hint{on(8, "say")}, false},
		{"BEGIN { 1 } $x;", []Hint{on(11, "say")}, true},
		{"use v5.36; use M; $x;", []Hint{off(17, "say")}, false},
		{"use v5.36; use M; $x;", []Hint{off(17)}, false},
		{"use v5.36; { use M; } $x;", []Hint{off(19, "say")}, true},
		{"use M; no feature 'say'; $x;", []Hint{on(6, "say")}, false},
		{"use M; use feature 'say'; $x;", []Hint{off(6, "say")}, true},
	} {
		if got := featuresAt(t, c.src, "$x", c.hints...).On&FeatureSay != 0; got != c.want {
			t.Errorf("%q under %+v: say on %v, want %v", c.src, c.hints, got, c.want)
		}
	}
	if got := wordReadings(t, `use M; say "x";`, "say", on(6, "say")); !slices.Equal(got, []string{"LSTOP"}) {
		t.Errorf("say straight after the hint reads %v; want [LSTOP]", got)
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

// TestLexClassMakesAStash: a class statement makes its package's stash with the feature on, by the file's own use or by
// a hint, so a typed my naming it drops the class name as toke.c does; with the feature off it makes none, and the
// name stays.
func TestLexClassMakesAStash(t *testing.T) {
	tt, _ := committed(t)
	hint := Hint{On: true, Features: []string{"class"}, Pos: 6}
	for _, c := range []struct {
		src   string
		hints []Hint
		want  int
	}{
		{"use feature 'class'; class Foo; my Foo $x;", nil, 1},
		{"use M; class Foo; my Foo $x;", []Hint{hint}, 1},
		{"use M; class Foo; my Foo $x;", nil, 2},
		{"class Foo; my Foo $x;", nil, 2},
	} {
		s, _ := Lex([]byte(c.src), tt, c.hints...)
		n := 0
		for _, lt := range texts(c.src, s) {
			if strings.HasSuffix(lt, "|Foo") {
				n++
			}
		}
		if n != c.want {
			t.Errorf("%q under %+v: %d tokens spell Foo, want %d", c.src, c.hints, n, c.want)
		}
	}
}

// TestLexTracksFeaturesP7: indirect, bareword_filehandles, say, smartmatch and apostrophe_as_package_separator, and
// the utf8 pragma, are tracked on and off, from perl 5.42.0's feature bundles (`perl -e 'require feature;
// print "@{$feature::feature_bundle{default}}"'` prints the default bundle).
func TestLexTracksFeaturesP7(t *testing.T) {
	for name, f := range map[string]Feature{"indirect": FeatureIndirect, "bareword_filehandles": FeatureBarewordFilehandles,
		"say": FeatureSay, "smartmatch": FeatureSmartmatch, "apostrophe_as_package_separator": FeatureApostrophe} {
		if got := featuresAt(t, "use feature '"+name+"'; $x;", "$x"); got.On&f == 0 {
			t.Errorf("%s after use feature: %+v; want on", name, got)
		}
		if got := featuresAt(t, "use feature '"+name+"'; no feature '"+name+"'; $x;", "$x"); got.On&f != 0 {
			t.Errorf("%s after no feature: %+v; want off", name, got)
		}
		if got := featuresAt(t, "use feature '"+name+"'; use M; $x;", "$x"); got.On&f == 0 {
			t.Errorf("%s after use M: %+v; want on", name, got)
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
		if got := featuresAt(t, c.src, "$x"); got.On&c.on != c.on || got.On&c.off != 0 {
			t.Errorf("%q: %+v; want on %#x, off %#x", c.src, got, c.on, c.off)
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

// TestLexGatedWordBeforeFatCommaIsAString: toke.c reads a word before => as a string before it looks the word up
// (yyl_keylookup), so isa or say there is BAREWORD whatever the feature. perl 5.42.0 deparses
// `use Test::More; my %h = (a => 1, isa => 2, say => 3);` as `my(%h) = ('a', 1, 'isa', 2, 'say', 3);`.
func TestLexGatedWordBeforeFatCommaIsAString(t *testing.T) {
	for src, words := range map[string][]string{
		"use Test::More; my %h = (a => 1, isa => 2, say => 3);": {"isa", "say"},
		"use Test::More; my $h = {isa # c\n => 1};":             {"isa"},
		"use v5.36; my %h = (a => 1, isa => 2, say => 3);":      {"isa", "say"},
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
