// ABOUTME: Tests the lexer's opt-in branching mode: off for Tokenize and RD, both segmentations at each branch point,
// ABOUTME: a rejoin that reads the tokens behind the cursor, and a bound on how far a branch is followed before it is closed.

package lexer

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// modeOffCorpus is one corpus the mode-off golden covers: its files, by path
// under its root.
type modeOffCorpus struct {
	name, root string
	files      []string
}

// modeOffCorpora are internal/chart's census corpora: T1 (every .t under
// T1_CORPUS), perl.git t/ (every .t under $PERL5_CORPUS/t) and chalk (every
// file under $CHALK_DIR's lib/ and script/). It skips t when T1_CORPUS is
// unset or a root is missing.
func modeOffCorpora(t *testing.T) []modeOffCorpus {
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t.Skip("T1_CORPUS is not set")
	}
	perl5 := os.Getenv("PERL5_CORPUS")
	if perl5 == "" {
		perl5 = "/opt/corpora/perl5"
	}
	chalk := os.Getenv("CHALK_DIR")
	if chalk == "" {
		chalk = "/home/user/perigrin/chalk"
	}
	var out []modeOffCorpus
	for _, c := range []struct {
		name, root string
		dirs       []string
		onlyT      bool
	}{
		{"t1", t1, []string{"."}, true},
		{"perlgit", filepath.Join(perl5, "t"), []string{"."}, true},
		{"chalk", chalk, []string{"lib", "script"}, false},
	} {
		if _, err := os.Stat(c.root); err != nil {
			t.Skipf("corpus %s: %v", c.name, err)
		}
		mc := modeOffCorpus{name: c.name, root: c.root}
		for _, d := range c.dirs {
			err := filepath.WalkDir(filepath.Join(c.root, d), func(p string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !e.IsDir() && (!c.onlyT || strings.HasSuffix(p, ".t")) {
					rel, _ := filepath.Rel(c.root, p)
					mc.files = append(mc.files, rel)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("corpus %s: %v", c.name, err)
			}
		}
		sort.Strings(mc.files)
		out = append(out, mc)
	}
	return out
}

// tokenDigest is a short hash of every field of every token.
func tokenDigest(toks []Token) string {
	h := sha256.New()
	for _, k := range toks {
		fmt.Fprintf(h, "%d %d %d %t %t %t %t\n", k.Kind, k.Start, k.End, k.OpensBlock, k.TermFollows, k.LexSub, k.AttrName)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// rdBarewordOps is the bareword operators RD lexes with, CORE.tpm's `=>`:
// internal/parse's coreBarewordOperators, which internal/chart/tpm's
// TestLexerBarewordOperatorsAreCores holds BarewordOperators to.
var rdBarewordOps = BarewordOperators

// rdDigests are the digests of RD's lexes of src, with rdBarewordOps:
// TokenizeBarewords (Parse's), Checkpoints' tokens and checkpoint bytes
// (NewTokenCache's, incremental parsing's), and Resume from the middle
// checkpoint.
func rdDigests(src []byte) string {
	toks, cps := Checkpoints(src, StartStateBarewords(rdBarewordOps))
	var at []int
	for _, cp := range cps {
		at = append(at, cp.Byte)
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s %v", tokenDigest(toks), at)
	return tokenDigest(TokenizeBarewords(src, rdBarewordOps)) + "\t" + hex.EncodeToString(h.Sum(nil))[:16] + "\t" +
		tokenDigest(Resume(src, cps[len(cps)/2]))
}

// TestLexerModeOffTokensUnchanged: with the branching mode off, Tokenize,
// TokenizeTyped and RD's lexes (rdDigests) give every file of the three
// corpora the tokens they gave at 100d59c8, before the mode existed.
// TokenCache.Edit's re-lex is not held. testdata/mode-off-tokens.golden was
// written at 100d59c8 by this file's digests over the same corpora; it is
// never regenerated from a later lexer, since that would compare the lexer
// with itself.
func TestLexerModeOffTokensUnchanged(t *testing.T) {
	cs := modeOffCorpora(t)
	raw, err := os.ReadFile("testdata/mode-off-tokens.golden")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		want[f[0]+"\t"+f[1]] = strings.Join(f[2:], "\t")
	}
	n := 0
	for _, c := range cs {
		for _, f := range c.files {
			src, err := os.ReadFile(filepath.Join(c.root, f))
			if err != nil {
				t.Fatal(err)
			}
			key := c.name + "\t" + f
			w, ok := want[key]
			if !ok {
				t.Errorf("%s/%s: not in the golden", c.name, f)
				continue
			}
			delete(want, key)
			n++
			if got := tokenDigest(Tokenize(src)) + "\t" + tokenDigest(TokenizeTyped(src)) + "\t" + rdDigests(src); got != w {
				t.Errorf("%s/%s: mode-off tokens differ from 100d59c8's (Tokenize, TokenizeTyped, TokenizeBarewords, Checkpoints, Resume digests %s, want %s)", c.name, f, got, w)
			}
		}
	}
	for k := range want {
		t.Errorf("%s: in the golden, not in the corpus", strings.Replace(k, "\t", "/", 1))
	}
	if n == 0 {
		t.Fatal("compared no files")
	}
	t.Logf("%d files compared", n)
}

// branchCase is a branched row of internal/chart's constructs.txt at its
// minimal case: the undeclared column's one-liner, and the readings perl
// 5.42.0 gives the word across the row's declaration columns.
type branchCase struct {
	row      string
	src      []byte
	readings []Reading
}

// branchFiller follows each minimal case, so its branches can rejoin: two
// readings rejoin only once the tokens a scanner reads behind the cursor
// are the same again.
const branchFiller = "1;\n2;\n3;\n4;\n"

// branchCases reads constructs.txt's branched rows.
func branchCases(t *testing.T) []branchCase {
	f, err := os.Open("../chart/testdata/branching/constructs.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reading := map[string]Reading{"operator": ReadOperator, "term": ReadList, "block": ReadBlock}
	arg := regexp.MustCompile(`-e '([^']*)'`)
	var out []branchCase
	var cur *branchCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		switch label, rest, _ := strings.Cut(l, ": "); {
		case strings.HasPrefix(l, "row "):
			out = append(out, branchCase{row: l[len("row "):]})
			cur = &out[len(out)-1]
		case label == "disposition" && rest != "branched":
			out, cur = out[:len(out)-1], nil
		case cur == nil || label == "note" || label == "disposition" || !strings.Contains(rest, " | "):
		default:
			col, _, _ := strings.Cut(rest, " | ")
			r, ok := reading[strings.TrimSpace(col)]
			if ok && !slices.Contains(cur.readings, r) {
				cur.readings = append(cur.readings, r)
			}
			if label == "undeclared" {
				var lines []string
				for _, m := range arg.FindAllStringSubmatch(rest[strings.LastIndex(rest, "| perl "):], -1) {
					lines = append(lines, m[1])
				}
				cur.src = []byte(strings.Join(lines, "\n") + "\n" + branchFiller)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// cursorAtWord steps a Cursor over src from start to the first word spelled
// w, and returns it with the word.
func cursorAtWord(t *testing.T, src []byte, start State, w string) (*Cursor, Token) {
	t.Helper()
	plain := Tokenize(src)
	c := NewCursor(src, start)
	for n := 0; n < len(plain); n = len(c.Tokens()) {
		if tok := plain[n]; tok.Kind == Word && string(src[tok.Start:tok.End]) == w {
			return c, tok
		}
		if !c.Step() {
			break
		}
	}
	t.Fatalf("%q has no word %q", src, w)
	return nil, Token{}
}

// emitted are the token streams the mode emits at p, each whole: the plain
// lex, and for each branch the plain lex with the branch's tokens in place
// of the default reading's.
func emitted(plain []Token, k int, p Point) [][]Token {
	out := [][]Token{plain}
	for _, b := range p.Branches {
		out = append(out, slices.Concat(plain[:k], b.Toks, plain[k+len(b.Default):]))
	}
	return out
}

// TestBranchModeEmitsBothSegmentations: at every branched row of
// constructs.txt, the segmentation each reading perl gives the word lexes
// to is among those the mode emits, and the mode emits a branch wherever
// two of those readings lex differently, which at a branched row they do:
// a row whose readings differ only in the grammar is same segmentation
// (internal/chart's TestBranchConstructDispositionsLex).
func TestBranchModeEmitsBothSegmentations(t *testing.T) {
	cases := branchCases(t)
	if len(cases) < 10 {
		t.Fatalf("constructs.txt gave %d branched rows", len(cases))
	}
	for _, bc := range cases {
		c, w := cursorAtWord(t, bc.src, StartState(), "foo")
		k := len(c.Tokens())
		plain := Tokenize(bc.src)
		p, ok := c.Branch(w)
		segs := emitted(plain, k, p)
		var full [][]Token
		for _, r := range bc.readings {
			full = append(full, stepAll(c.Fork(w.Start, r)))
		}
		differ := false
		for _, f := range full {
			differ = differ || !reflect.DeepEqual(f, plain)
			if !slices.ContainsFunc(segs, func(s []Token) bool { return reflect.DeepEqual(s, f) }) {
				t.Errorf("row %s: a reading's segmentation of %q is not emitted", bc.row, bc.src)
			}
		}
		if ok != differ {
			t.Errorf("row %s: point reported %v, readings lex differently %v", bc.row, ok, differ)
		}
		for _, b := range p.Branches {
			if !b.Rejoined {
				t.Errorf("row %s: reading %d does not rejoin within %q", bc.row, b.Reading, bc.src)
			}
		}
		if !ok {
			t.Errorf("row %s is branched, but no reading lexes %q otherwise than the default", bc.row, bc.src)
		}
	}
}

// TestBranchRejoinReadsLookBehind: the operator and term readings of `foo`
// in `foo / 2 / 1;` reach the `;` with Equal states and different tokens
// behind it, so the branch does not rejoin there, but after `a;`, where the
// four significant tokens behind are the same.
func TestBranchRejoinReadsLookBehind(t *testing.T) {
	src := []byte("foo / 2 / 1; a; b; c; d;")
	c, w := cursorAtWord(t, src, StartState(), "foo")
	op, def := c.Fork(w.Start, ReadOperator), c.Fork(w.Start, ReadDefault)
	semi := bytes.IndexByte(src, ';') + 1
	for op.Pos() < semi && op.Step() {
	}
	for def.Pos() < semi && def.Step() {
	}
	if op.Pos() != semi || def.Pos() != semi || !(State{op.l}).Equal(State{def.l}) {
		t.Fatal("the readings do not reach the `;` with Equal states; the fixture no longer shows the look-behind")
	}
	p, ok := c.Branch(w)
	if !ok || len(p.Branches) != 1 || p.Branches[0].Reading != ReadOperator {
		t.Fatalf("want one operator branch at foo, got %+v", p)
	}
	b := p.Branches[0]
	end := b.Toks[len(b.Toks)-1].End
	if !b.Rejoined || string(src[:end]) != "foo / 2 / 1; a;" {
		t.Errorf("the branch rejoins (%v) after %q, want after the second statement's `;`", b.Rejoined, src[:end])
	}
	if dEnd := b.Default[len(b.Default)-1].End; dEnd != end {
		t.Errorf("the default reading's tokens end at %d, the branch's at %d", dEnd, end)
	}
}

// TestBranchRejoinVerified: a rejoin on the look-behind window is verified
// by lexing both readings on to the end of input. In `foo /1/ x x x x x*%y;`
// the readings meet after the fourth `x` with Equal states and the same four
// tokens behind, but afterUserWord at the `*` reads back through the run of
// `x` words (endsTerm) to the `/1/` the readings split, so the operator
// reading lexes `%y` and the default `%` then `y;...`. That window is no
// rejoin, and Branch never reports one where the readings go on to differ.
func TestBranchRejoinVerified(t *testing.T) {
	src := []byte("foo /1/ x x x x x*%y;\n" + branchFiller)
	c, w := cursorAtWord(t, src, StartState(), "foo")
	op, def := c.Fork(w.Start, ReadOperator), c.Fork(w.Start, ReadDefault)
	window := bytes.Index(src, []byte("x x x x")) + len("x x x x")
	for op.Pos() < window && op.Step() {
	}
	for def.Pos() < window && def.Step() {
	}
	if !op.Rejoins(def, rejoinBehind) || op.sameToEnd(def) {
		t.Fatal("the readings do not falsely rejoin after the fourth `x`; the fixture no longer shows the gap")
	}
	p, ok := c.Branch(w)
	if !ok || len(p.Branches) != 1 || p.Branches[0].Reading != ReadOperator {
		t.Fatalf("want one operator branch at foo, got %+v", p)
	}
	b := p.Branches[0]
	if end := b.Toks[len(b.Toks)-1].End; b.Rejoined && end <= bytes.IndexByte(src, ';') {
		t.Errorf("the branch rejoins after %q, before the readings stop differing", src[:end])
	}
}

// longHeredoc is a heredoc whose body lexes, as code, to more than
// BranchBound significant tokens: the operator reading of the word before
// `<<EOT` reads the body as code, the default reading as one token.
var longHeredoc = "<<EOT;\n" + strings.Repeat("x;\n", BranchBound) + "EOT\n" + branchFiller

// longer is the significant tokens on the longer side of b.
func longer(b Branch) int { return max(significantCount(b.Toks), significantCount(b.Default)) }

// TestBranchLengthBounded: a branch is followed for at most BranchBound
// significant tokens past its word, and one that has not rejoined there, or
// by the end of input, is closed and reported unrejoined. A short heredoc
// branch still rejoins.
func TestBranchLengthBounded(t *testing.T) {
	src := []byte("foo " + longHeredoc)
	c, w := cursorAtWord(t, src, StartState(), "foo")
	p, ok := c.Branch(w)
	if !ok || len(p.Branches) != 1 {
		t.Fatalf("want one branch at foo, got %+v", p)
	}
	if b := p.Branches[0]; b.Rejoined || longer(b) != BranchBound+1 {
		t.Errorf("the heredoc branch: rejoined %v after %d significant tokens, want closed unrejoined at %d", b.Rejoined, longer(b), BranchBound+1)
	}

	short := []byte("foo <<EOT;\nx;\nEOT\n" + branchFiller)
	c, w = cursorAtWord(t, short, StartState(), "foo")
	if p, ok := c.Branch(w); !ok || !p.Branches[0].Rejoined {
		t.Errorf("a short heredoc branch does not rejoin: %+v", p)
	}

	eof := []byte("foo / $x;\n")
	c, w = cursorAtWord(t, eof, StartState(), "foo")
	p, ok = c.Branch(w)
	if !ok || len(p.Branches) != 1 {
		t.Fatalf("want one branch at foo in %q, got %+v", eof, p)
	}
	b := p.Branches[0]
	if b.Rejoined || longer(b) > BranchBound {
		t.Errorf("the branch at the end of input: rejoined %v after %d tokens, want closed unrejoined", b.Rejoined, longer(b))
	}
	if b.Toks[len(b.Toks)-1].End != len(eof) || b.Default[len(b.Default)-1].End != len(eof) {
		t.Error("the branch closed before the end of input")
	}
}

// TestBranchNestedWithinBound: `bar` in the operator reading of `foo / bar
// <<EOT` is a point inside foo's branch, which the default reading's
// unterminated pattern keeps open to the end of input. Branch at bar, on a
// cursor forked with foo's reading, follows bar's own readings within their
// own bound and reports the one closed there, as it does an outer point's.
func TestBranchNestedWithinBound(t *testing.T) {
	src := []byte("foo / bar " + longHeredoc)
	c, w := cursorAtWord(t, src, StartState(), "foo")
	k := len(c.Tokens())
	outer, ok := c.Branch(w)
	if !ok {
		t.Fatal("foo is no point")
	}
	ob, ok := outer.branch(ReadOperator)
	if !ok || ob.Rejoined {
		t.Fatalf("foo's operator branch: %v, rejoined %v, want closed unrejoined at the end of input", ok, ob.Rejoined)
	}
	i := slices.IndexFunc(ob.Toks, func(tok Token) bool { return string(src[tok.Start:tok.End]) == "bar" })
	f := c.Fork(w.Start, ReadOperator)
	for len(f.Tokens()) < k+i && f.Step() {
	}
	inner, ok := f.Branch(ob.Toks[i])
	if !ok || len(inner.Branches) != 1 {
		t.Fatalf("bar inside foo's operator branch is no point: %+v", inner)
	}
	if b := inner.Branches[0]; b.Rejoined || longer(b) != BranchBound+1 || b.Toks[0].Start != ob.Toks[i].Start {
		t.Errorf("bar's branch: rejoined %v after %d tokens from byte %d, want closed unrejoined at %d from %d",
			b.Rejoined, longer(b), b.Toks[0].Start, BranchBound+1, ob.Toks[i].Start)
	}
}

// branch is p's branch with reading r, if it has one.
func (p Point) branch(r Reading) (Branch, bool) {
	for _, b := range p.Branches {
		if b.Reading == r {
			return b, true
		}
	}
	return Branch{}, false
}

// modeOn lexes src from start with the branching mode on: a Cursor that
// asks Branch at every word. It returns the Cursor's tokens and the points.
func modeOn(src []byte, start State) ([]Token, []Point) {
	c := NewCursor(src, start)
	var pts []Point
	plain := Tokenize(src)
	for n := 0; n < len(plain); n = len(c.Tokens()) {
		if plain[n].Kind == Word {
			if p, ok := c.Branch(plain[n]); ok {
				pts = append(pts, p)
			}
		}
		if !c.Step() {
			break
		}
	}
	return c.Tokens(), pts
}

// TestBranchModeNoPointsEqualsModeOff: with the mode on, a file with no
// branch point yields exactly the tokens Tokenize gives it.
func TestBranchModeNoPointsEqualsModeOff(t *testing.T) {
	for _, s := range []string{
		"use strict;\nmy $x = foo(1);\nprint $x, \"\\n\";\n",
		"sub foo { return $_[0] * 2 }\nif (foo(3) > 1) { bar(); } else { baz(4, 5) }\n",
		"package Foo;\nuse parent -norequire, 'Bar';\nsub new { my ($c, %a) = @_; bless {%a}, $c }\n1;\n",
		"my @a = map { $_ + 1 } grep { defined } @b;\nprint <<EOT;\nbody\nEOT\nexit 0;\n",
	} {
		src := []byte(s)
		toks, pts := modeOn(src, StartState())
		if len(pts) != 0 {
			t.Errorf("%q has %d points, want none", s, len(pts))
		}
		if !reflect.DeepEqual(toks, Tokenize(src)) {
			t.Errorf("%q: the mode on lexes otherwise than Tokenize", s)
		}
	}
}

// TestLexerBranchModeOffByDefault: the zero value of the lexer, and every
// start state an entry point lexes from, reads each word as ReadDefault, the
// zero Reading: the mode is on only in a Cursor's fork.
func TestLexerBranchModeOffByDefault(t *testing.T) {
	var zero lexer
	if ReadDefault != 0 || zero.branch != (branch{}) || zero.listSlot {
		t.Error("the zero-value lexer has the branching mode on")
	}
	for name, s := range map[string]State{
		"StartState": StartState(), "StartStateTyped": StartStateTyped(), "StartStateBarewords": StartStateBarewords(nil),
	} {
		if s.l.branch != (branch{}) || s.l.listSlot {
			t.Errorf("%s has the branching mode on", name)
		}
	}
}

// shifted is toks with every offset moved by d.
func shifted(toks []Token, d int) []Token {
	out := slices.Clone(toks)
	for i := range out {
		out[i].Start, out[i].End = out[i].Start+d, out[i].End+d
	}
	return out
}

// TestBranchModeDecidesNothing: Branch takes no declarations, and supplying
// one through the lexer's state changes nothing it emits at a branched
// point: neither a CORE.tpm-style set of bareword operators (the
// StartStateBarewords door) nor subs of other names declared before the
// point with each prototype constructs.txt tells apart.
func TestBranchModeDecidesNothing(t *testing.T) {
	const decls = "sub bar(); sub baz; sub qux($); sub quux(&@);\n"
	n := 0
	for _, bc := range branchCases(t) {
		c, w := cursorAtWord(t, bc.src, StartState(), "foo")
		want, ok := c.Branch(w)
		if !ok {
			continue
		}
		n++
		c, w = cursorAtWord(t, bc.src, StartStateBarewords(append(slices.Clone(BarewordOperators), "lt2", "eq2")), "foo")
		if got, _ := c.Branch(w); !reflect.DeepEqual(got, want) {
			t.Errorf("row %s: a bareword-operator set changes what the mode emits", bc.row)
		}
		src := []byte(decls + string(bc.src))
		c, w = cursorAtWord(t, src, StartState(), "foo")
		got, _ := c.Branch(w)
		for i := range got.Branches {
			b := &got.Branches[i]
			b.Toks, b.Default = shifted(b.Toks, -len(decls)), shifted(b.Default, -len(decls))
		}
		got.Word = shifted([]Token{got.Word}, -len(decls))[0]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("row %s: declarations of other names change what the mode emits", bc.row)
		}
	}
	if n < 10 {
		t.Fatalf("only %d rows branch", n)
	}
}

// TestBranchModeCensusCounts: the mode, asked at every word of the census
// corpora, finds the points internal/chart's census records in
// testdata/branching/census.txt (its `corpus` and `unrejoined` lines), with
// the rejoins Branch verifies to the end of input.
func TestBranchModeCensusCounts(t *testing.T) {
	want := map[string][2]int{"t1": {46, 0}, "perlgit": {229, 16}, "chalk": {0, 0}}
	for _, c := range modeOffCorpora(t) {
		var points, unrejoined int
		for _, f := range c.files {
			src, err := os.ReadFile(filepath.Join(c.root, f))
			if err != nil {
				t.Fatal(err)
			}
			_, pts := modeOn(src, StartState())
			points += len(pts)
			for _, p := range pts {
				if slices.ContainsFunc(p.Branches, func(b Branch) bool { return !b.Rejoined }) {
					unrejoined++
				}
			}
		}
		if got := [2]int{points, unrejoined}; got != want[c.name] {
			t.Errorf("%s: %d points, %d unrejoined; the census records %d and %d", c.name, points, unrejoined, want[c.name][0], want[c.name][1])
		}
	}
}
