// ABOUTME: Holds the fix-up to give what it gives with no word guessed, as the loader drives it and as Parse does.
// ABOUTME: Over programs that mix uses of a few words with whatever may change how one reads.

package forest_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// guessModules give W's words a sub or a constant at import, turn a feature on or off for their caller, or hold uses of
// their own.
var guessModules = map[string]string{
	"Mfoo.pm": "package Mfoo; use Exporter 'import'; our @EXPORT = qw(foo); our @EXPORT_OK = qw(bar); sub foo {1} sub bar () {1} 1;\n",
	"Mbar.pm": "package Mbar; use Exporter 'import'; our @EXPORT = qw(bar foo); sub bar (&@) {1} sub foo () {1} 1;\n",
	"Say.pm":  "package Say; use feature (); sub import { feature->import('say', 'isa') } 1;\n",
	"Sig.pm":  "package Sig; use feature (); sub import { feature->import('signatures') } sub unimport { feature->unimport('signatures', 'indirect') } 1;\n",
	"Use.pm":  "package Use; use Exporter 'import'; our @EXPORT = 'foo'; $x = foo / 2; #/;\nformat F =\n.\nBEGIN { *bar = sub {1} }\n$x = bar / 2; #/;\nsub foo ($) { foo / 3 } #/;\n1;\n",
}

// guessUses use a word W, most of them where the readings part, and guessTurns are what may change how it reads.
var (
	guessUses = []string{
		"W / 2; #/;\n", "$y = W / 2; #/;\n", "print W / 2; #/;\n", "$y = W % h; #\n", "$y = W & foo;\n", "W // 1; #/;\n", "W ? 1 : 2; #?;\n",
		"W { 1 };\n", "W { a => 1 };\n", "new W { a => 1 };\n", "W { a => W / 2 }; #/;\n", "W W / 2; #/;\n", "W $x / 2; #/;\n", "$h{W} / 5; #/;\n",
		"$y = W / 1 + W / 2 + W / 3;\n", "W / 2 } #/;\n", "W / '; #/;\n' ;\n", "W / q{/; sub foo; } / 1;\n", "$x = W / 2; $y = \"/\"; W / 4;\n",
		"W <<A; #\nfoo / 2 ' \"\nA\n", "W <<A, 1;\n$x / W {\nA\n", "W << 2;\n", "$y = W < 1 && $z > 3;\n", "if (W /^a b/) { 1 }\n", "if (W / 2) { 1 }\n", "W::x / 2;\n",
	}
	guessTurns = []string{
		"sub W;\n", "sub W ();\n", "sub W ($) {1}\n", "sub W (&@);\n", "my sub W;\n", "{ my sub W () {1}\nW / 2; #/;\n}\n", "use subs 'W';\n", "use constant W => 1 / 2;\n",
		"use Mfoo;\n", "use Mfoo 'bar';\n", "use Mbar;\n", "use Say;\n", "use Sig;\n", "no Sig;\n", "use Use;\n", "use NoSuch;\n",
		"package P;\n", "package main;\n", "package P { W / 2; #/;\n}\n", "use feature 'class'; class C :isa(Mfoo);\n", "no feature 'indirect';\n", "use feature 'indirect';\n", "use feature 'say';\n", "use v5.36;\n",
		"BEGIN { *W = sub {1} }\n", "BEGIN { *W = sub () {1} }\n", "BEGIN { require feature; feature->import('say') }\n", "BEGIN { require feature; feature->import('isa') }\n",
		"BEGIN { require Mfoo; Mfoo->import }\n", "BEGIN { $x = W / 2; } #/;\n",
		"format STDOUT =\n@<< / {\nW / 2\n.\nBEGIN { *W = sub {1} }\n", "format STDOUT =\n.\nBEGIN { require feature; feature->import('say') }\n",
	}
)

// guessProgram is a program of guessUses and guessTurns, most of its words one.
func guessProgram(r *rand.Rand) string {
	words := []string{"foo", "bar", "baz", "P::foo"}
	own := words[r.IntN(2)]
	var b strings.Builder
	for range 3 + r.IntN(9) {
		from := guessUses
		if r.IntN(3) == 0 {
			from = guessTurns
		}
		s := strings.Split(from[r.IntN(len(from))], "W")
		for k, part := range s {
			if k > 0 {
				w := own
				if r.IntN(4) == 0 {
					w = words[r.IntN(len(words))]
				}
				b.WriteString(w)
			}
			b.WriteString(part)
		}
	}
	return b.String()
}

// TestGuessChangesNothing: whatever a word is guessed to be, the loader's result, the decisions and the forest are those
// of a run that guesses none, and the decided path, its points and the decisions belong together: the path is the one
// the decisions alone take, and its points are the words decided.
func TestGuessChangesNothing(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	defer forest.SetUnguessed(false)
	dir := t.TempDir()
	for name, src := range guessModules {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	type result struct {
		res  *load.Result
		raw  []lexer.Token
		ds   []forest.Decision
		f    *forest.Forest
		ref  forest.Refusal
		toks []lex.Token
	}
	run := func(src []byte, unguessed bool) (out result, err error) {
		defer func() {
			if x := recover(); x != nil {
				err = fmt.Errorf("panic: %v", x)
			}
		}()
		forest.SetUnguessed(unguessed)
		res := load.LoadINC(src, load.INC{Include: []string{dir}, Known: true})
		scope := res.Scope()
		p, ds := forest.Decide(tab, src, false, func(at int, _ lex.Path, _ func() *forest.Forest) forest.Scope {
			s := scope
			s.Hints = slices.DeleteFunc(slices.Clone(s.Hints), func(h forest.Hint) bool { return h.Pos > at })
			return s
		}, nil)
		dec, at := map[int]lexer.Reading{}, []int(nil)
		for _, d := range ds {
			dec[d.Byte] = d.Reading
			at = append(at, d.Byte)
		}
		q, points := lex.LexChoices(src, false, tab.Tokens, scope.Hints...).Path(dec, scope.Hints...)
		var on []int
		for _, x := range points {
			on = append(on, x.Byte)
		}
		if !slices.Equal(q.Stream.Raw, p.Stream.Raw) || !slices.Equal(on, at) {
			return out, fmt.Errorf("the decisions at %v take a path with points at %v, or not the decided one", at, on)
		}
		out = result{res: res, ds: ds, raw: p.Stream.Raw, toks: p.Stream.Tokens}
		out.f, out.ref = forest.Parse(tab, src, scope)
		return out, nil
	}
	compare := func(src string) string {
		want, err := run([]byte(src), true)
		if err != nil {
			return "with no guess: " + err.Error()
		}
		got, err := run([]byte(src), false)
		if err != nil {
			return err.Error()
		}
		// what loading leaves on a Result beside its answers: the files' own state, and the decided path's
		wr, gr := *want.res, *got.res
		if wf, gf := wr.File, gr.File; wf != nil && gf != nil && (!reflect.DeepEqual(wf.Forest, gf.Forest) || !reflect.DeepEqual(wf.Stream, gf.Stream) || !reflect.DeepEqual(wf.Refusal, gf.Refusal)) {
			return "the loader's file differs"
		}
		wr.File, gr.File = nil, nil
		switch {
		case !reflect.DeepEqual(wr, gr):
			return fmt.Sprintf("the loader gives\n%+v\nwith no guess\n%+v", gr, wr)
		case !slices.Equal(want.ds, got.ds) || !slices.Equal(want.raw, got.raw) || !slices.Equal(want.toks, got.toks):
			return fmt.Sprintf("decided %v, with no guess %v", got.ds, want.ds)
		case !reflect.DeepEqual(want.ref, got.ref) || !reflect.DeepEqual(want.f, got.f):
			return fmt.Sprintf("another forest, or refused %+v, with no guess %+v", got.ref, want.ref)
		}
		return ""
	}
	hint := "foo { 1 };\nBEGIN { require feature; feature->import('say') }\nfoo { 2 };\nnew foo { a => 1 };\n"
	for _, src := range []string{hint, hint + "new foo { b => 1 };\n",
		"$y = foo / 2;\nformat STDOUT =\n@<<\n$y\n.\nBEGIN { *foo = sub { 1 } }\nif (foo /^a b/) { 1 }\n"} {
		if why := compare(src); why != "" {
			t.Errorf("%q: %s", src, why)
		}
		if f, ref := forest.Parse(tab, []byte(src), load.LoadINC([]byte(src), load.INC{Include: []string{dir}}).Scope()); f == nil {
			t.Errorf("%q: refused %+v; perl 5.42.0 compiles it", src, ref)
		}
	}
	accepted := 0
	const programs = 500
	for i := range programs {
		src := guessProgram(rand.New(rand.NewPCG(1, uint64(i))))
		if why := compare(src); why != "" {
			t.Errorf("program %d, %q: %.1500s", i, src, why)
		}
		if f, _ := forest.Parse(tab, []byte(src), load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Known: true}).Scope()); f != nil {
			accepted++
		}
	}
	t.Logf("%d programs, %d accepted", programs, accepted)
	if accepted < programs/10 {
		t.Errorf("%d of %d programs accepted: the check checks little", accepted, programs)
	}
}
