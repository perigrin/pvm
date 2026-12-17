// ABOUTME: The guard on lexing on demand: its lattice, read as points, equals verified fork-and-rejoin over the corpora.
// ABOUTME: A merge on demand is final and unverified, so this catches a key missing a token; branching accepts as linear does.

package chart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// branchCorpora is BranchCorpora, or the test skipped where a corpus is not on this machine, as CI has none.
func branchCorpora(t *testing.T) []BranchCorpus {
	t.Helper()
	if os.Getenv("T1_CORPUS") == "" {
		t.Skip("T1_CORPUS is not set; the check reads T1, perl.git t/ and chalk")
	}
	cs, err := BranchCorpora()
	if errors.Is(err, ErrNoCorpus) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// forkRejoinPoints is the lexer's verified fork-and-rejoin mode over src: Cursor.Branch at each word of the plain lex,
// each rejoin checked by lexing both readings on to the end of input.
func forkRejoinPoints(src []byte) []lexer.Point {
	plain := lexer.Tokenize(src)
	c := lexer.NewCursor(src, lexer.StartState())
	var pts []lexer.Point
	for n := 0; n < len(plain); n = len(c.Tokens()) {
		if plain[n].Kind == lexer.Word {
			if p, ok := c.Branch(plain[n]); ok {
				pts = append(pts, p)
			}
		}
		if !c.Step() {
			break
		}
	}
	return pts
}

// onDemandPoints is the on-demand lattice of src read as points (lexer.Lattice.Points).
func onDemandPoints(src []byte) []lexer.Point {
	return lexer.NewCursor(src, lexer.StartState()).OnDemand().Points()
}

// lateRejoins are the points where lexing on demand rejoins later than fork-and-rejoin, by one shared token, as the
// on-demand spike recorded (docs/assessments/chart-consumer-api/on-demand-lex-spike.md): an `x` in the memo key's
// window holds the readings apart one token longer. Corpus, file and the word's byte.
var lateRejoins = []string{"perlgit op/lexsub.t 9913", "perlgit op/lexsub.t 20164", "perlgit op/lvref.t 10532"}

// TestOnDemandAgreesWithForkRejoin: over T1, perl.git t/ and chalk, every point the on-demand lattice gives is the
// verified fork-and-rejoin mode's, reading for reading and token for token, but for the three recorded late rejoins,
// each one shared token later. bea2's `x`-run fixture is held too: there the readings meet after the fourth `x` with
// equal states and the four tokens behind equal, and part ways at `%y`, so a memo key without the `x` run merges them.
// The declared-subs fixture holds the copy a fork makes before it writes the sets it shares (lexer's ownDecls): there
// `sub bar;` declares bar on one reading only, and a shared set would declare it on the plain path too.
func TestOnDemandAgreesWithForkRejoin(t *testing.T) {
	for _, f := range []struct{ name, src string }{
		{"x-run", "foo /1/ x x x x x*%y;\n1;\n2;\n3;\n4;\n"},
		{"declared-subs", "foo {sub bar(); foo %y ; 1 sub bar; ; ;\n1;\n2;\n3;\n4;\n5;\n"},
	} {
		src := []byte(f.src)
		if d := pointsDiff(src, forkRejoinPoints(src), onDemandPoints(src)); d != "" {
			t.Errorf("the %s fixture %q: %s", f.name, src, d)
		}
	}
	corpora := branchCorpora(t)
	var late []string
	points := 0
	for _, c := range corpora {
		for _, name := range c.Files {
			src, err := os.ReadFile(filepath.Join(c.Root, name))
			if err != nil {
				t.Fatal(err)
			}
			src = src[lex.BOM(src):]
			want := forkRejoinPoints(src)
			points += len(want)
			d := pointsDiff(src, want, onDemandPoints(src))
			if d == "" {
				continue
			}
			for _, x := range strings.Split(d, "; ") {
				at, isLate := strings.CutSuffix(x, " late")
				if isLate && slices.Contains(lateRejoins, c.Name+" "+name+" "+at) {
					late = append(late, c.Name+" "+name+" "+at)
					continue
				}
				t.Errorf("%s %s: %s", c.Name, name, x)
			}
		}
	}
	slices.Sort(late)
	if want := slices.Sorted(slices.Values(lateRejoins)); !slices.Equal(late, want) {
		t.Errorf("late rejoins %q, recorded %q: a recorded one no longer happens, so the record is stale", late, want)
	}
	if points == 0 {
		t.Fatal("no fork-and-rejoin point over the corpora: the comparison compared nothing")
	}
	t.Logf("%d points agree; late rejoins %q", points, late)
}

// pointsDiff is where got's points differ from want's, each "<byte>" with " late" where got's reading rejoins later
// by tokens both readings share, else "<byte> <how>", joined by "; "; "" where they agree. An unrejoined reading is
// compared on the tokens both lexed.
func pointsDiff(src []byte, want, got []lexer.Point) string {
	var out []string
	idx := map[int]lexer.Point{}
	for _, p := range got {
		idx[p.Word.Start] = p
	}
	for _, p := range want {
		q, ok := idx[p.Word.Start]
		delete(idx, p.Word.Start)
		at := p.Word.Start
		if !ok {
			out = append(out, fmt.Sprintf("%d missing %q", at, src[p.Word.Start:p.Word.End]))
			continue
		}
		if len(p.Branches) != len(q.Branches) {
			out = append(out, fmt.Sprintf("%d %d readings, want %d", at, len(q.Branches), len(p.Branches)))
			continue
		}
		for i, x := range p.Branches {
			y := q.Branches[i]
			switch {
			case x.Reading != y.Reading || x.Rejoined != y.Rejoined:
				out = append(out, fmt.Sprintf("%d reading %d rejoined %v, want %d %v", at, y.Reading, y.Rejoined, x.Reading, x.Rejoined))
			case x.Rejoined && (!slices.Equal(x.Toks, y.Toks) || !slices.Equal(x.Default, y.Default)):
				if len(y.Toks) > len(x.Toks) && len(y.Default) > len(x.Default) && slices.Equal(y.Toks[:len(x.Toks)], x.Toks) &&
					slices.Equal(y.Default[:len(x.Default)], x.Default) && slices.Equal(y.Toks[len(x.Toks):], y.Default[len(x.Default):]) {
					out = append(out, fmt.Sprintf("%d late", at))
					continue
				}
				out = append(out, fmt.Sprintf("%d reading %d: tokens %d/%d, want %d/%d", at, x.Reading, len(y.Toks), len(y.Default), len(x.Toks), len(x.Default)))
			case !x.Rejoined:
				if n := min(len(x.Toks), len(y.Toks)); !slices.Equal(x.Toks[:n], y.Toks[:n]) {
					out = append(out, fmt.Sprintf("%d reading %d unrejoined: tokens differ", at, x.Reading))
				}
			}
		}
	}
	for at := range idx {
		out = append(out, fmt.Sprintf("%d extra point", at))
	}
	slices.Sort(out)
	return strings.Join(out, "; ")
}

// TestChartBranchingAcceptsAsLinear: with the branching option on, every census corpus file the linear parse accepts
// is accepted, each under the scope the ratchet gives T1 and perl.git t/, its loader on the empty @INC. A file with no
// branch point lexes in plain mode, so only the files whose lattice branches are parsed both ways; and there are such
// files, so the comparison compares something.
func TestChartBranchingAcceptsAsLinear(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	corpora := branchCorpora(t)
	r := recognize.New(tab, recognize.Options{})
	branched, accepted := 0, 0
	for _, c := range corpora {
		for _, name := range c.Files {
			src, err := os.ReadFile(filepath.Join(c.Root, name))
			if err != nil {
				t.Fatal(err)
			}
			if _, _, paths := lex.Chart(src, false, tab.Tokens, lex.Options{Branching: true}); len(paths) == 1 {
				continue
			}
			branched++
			var sc forest.Scope // cmd/ratchet's chartScope
			res := load.LoadINC(src, load.INC{})
			for _, d := range res.Decls {
				sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
					Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
			}
			for _, op := range res.Operators {
				sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos, Off: op.Off})
			}
			if f, _ := forest.ParseWith(tab, r, src, sc); f == nil {
				continue
			}
			accepted++
			if f, ref := forest.ParseWithOptions(tab, r, src, sc, forest.Options{Branching: true}); f == nil {
				t.Errorf("%s %s: the linear parse accepts it, the branching one refuses it: %+v", c.Name, name, ref)
			}
		}
	}
	if accepted == 0 {
		t.Fatal("no branching file the linear parse accepts: the comparison compared nothing")
	}
	t.Logf("%d files branch, %d of them accepted linearly, each accepted branching", branched, accepted)
}

// plainCheck compares the plain pre-check on src with the on-demand lex: plain exactly where it asks no reading at any
// word, and then Tokenize's tokens. It gives what differs, "" where nothing does, and whether src was plain.
func plainCheck(src []byte) (string, bool) {
	toks, plain := lexer.NewCursor(src, lexer.StartState()).PlainUnlessCandidate()
	g := lexer.NewCursor(src, lexer.StartState()).OnDemand()
	reads := slices.ContainsFunc(g.Nodes, func(n lexer.LatticeNode) bool { return n.Plain && len(n.Out) > 1 })
	switch {
	case plain == reads:
		return fmt.Sprintf("plain %v, but the on-demand lex asks readings %v", plain, reads), plain
	case plain && !slices.Equal(toks, lexer.Tokenize(src)):
		return "plain mode's tokens are not Tokenize's", plain
	}
	return "", plain
}

// TestPlainModeExactlyWithoutReadings: over T1, perl.git t/ and chalk, the plain pre-check (lexer.Cursor.
// PlainUnlessCandidate) calls a file plain exactly where the on-demand lex asks no reading at any word, and its tokens
// are then the plain lex's, so plain mode drops no point and lexes no token otherwise. The fixtures hold the pre-check's
// copy of the declared-subs sets: a `use constant` name's own step declares it, and the state before the word, which
// Candidate reads, must not see that, as a fork's does not.
func TestPlainModeExactlyWithoutReadings(t *testing.T) {
	for _, src := range []string{"use constant FOO => 1;\n", "use constant FOO;\n", "BEGIN { use constant FOO => 1 } FOO /1/;\n"} {
		if d, _ := plainCheck([]byte(src)); d != "" {
			t.Errorf("%q: %s", src, d)
		}
	}
	corpora := branchCorpora(t)
	plainFiles, files := 0, 0
	for _, c := range corpora {
		for _, name := range c.Files {
			src, err := os.ReadFile(filepath.Join(c.Root, name))
			if err != nil {
				t.Fatal(err)
			}
			files++
			d, plain := plainCheck(src[lex.BOM(src):])
			if d != "" {
				t.Errorf("%s %s: %s", c.Name, name, d)
			}
			if plain {
				plainFiles++
			}
		}
	}
	if plainFiles == 0 {
		t.Fatal("no file is plain: the check checks nothing")
	}
	t.Logf("%d of %d files plain", plainFiles, files)
}
