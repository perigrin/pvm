// ABOUTME: Tests Map over a branch point's readings: each reading's tokens are mapped as a stream of their own.
// ABOUTME: A token's set reads its own branch's neighbours, and trivia, heredoc bodies and features index its own tokens.

package lex

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/lexer"
)

// readings is src's stream read the plain way and with the word at byte at read each way in reads (lexer.Cursor.Fork),
// each reading's tokens mapped by tt as a whole file is.
func readings(t *testing.T, src string, at int, reads ...lexer.Reading) []*Stream {
	t.Helper()
	tt, _ := committed(t)
	b := []byte(src)
	k := slices.IndexFunc(lexer.Tokenize(b), func(tk lexer.Token) bool { return tk.Start == at && tk.Kind == lexer.Word })
	if k < 0 {
		t.Fatalf("%q: no word at byte %d", src, at)
	}
	var out []*Stream
	for _, r := range append([]lexer.Reading{lexer.ReadDefault}, reads...) {
		c := lexer.NewCursor(b, lexer.StartState())
		for len(c.Tokens()) < k {
			c.Step()
		}
		f := c.Fork(at, r)
		for f.Step() {
		}
		s, _ := Map(b, f.Tokens(), tt)
		out = append(out, s)
	}
	return out
}

// tokenAt is the index of s's significant token starting at byte at, or -1.
func tokenAt(s *Stream, at int) int {
	return slices.IndexFunc(s.Tokens, func(t Token) bool { return s.Raw[t.Index].Start == at })
}

// TestLexMapNeighbourClassesPerBranch: Map reads two tokens back and one ahead, so where a branch point's readings lex
// on differently, a token both share, the word itself, maps by its own branch's neighbours, and every index Map keeps
// (trivia, heredoc bodies, feature changes) is into its own branch's tokens. A branching lattice therefore maps each
// branch's whole token sequence as a stream of its own, never one branch's tokens beside another's neighbours:
//   - `foo %h;` read as an operator and as a list operator: the word's set differs by the token after it, a modulus
//     on one branch and a hash on the other (`foo $x -1;`'s readings no longer differ in the word's set: its METHCALL0
//     class reads the scalar after it marked TermFollows or not, as toke.c's indirect object does);
//   - `foo <<EOT;` read as a shift and as a list operator: only the list operator's << opens a heredoc, whose body
//     is its own opener's;
//   - `foo / 1; use feature 'isa'; ... #/` read as a division and as a match: only the division's isa is a keyword,
//     with the feature on at its own index.
//
// Each stream gives back the source, its trivia attached to its own tokens.
func TestLexMapNeighbourClassesPerBranch(t *testing.T) {
	tt, _ := committed(t)
	srcs := []string{"foo %h;\n", "foo <<EOT;\nx\nEOT\n", "foo / 1; use feature 'isa'; $y isa Foo; #/\n"}
	for _, src := range srcs {
		for i, s := range readings(t, src, 0, lexer.ReadOperator, lexer.ReadList) {
			if got := s.Text([]byte(src)); !bytes.Equal(got, []byte(src)) {
				t.Errorf("%q reading %d: Text gives back %q", src, i, got)
			}
		}
	}

	// The word's set reads the token after it, which each reading lexes for itself.
	src := srcs[0]
	ss := readings(t, src, 0, lexer.ReadOperator, lexer.ReadList)
	op, list := ss[1], ss[2]
	if op.Tokens[0].TerminalSet == list.Tokens[0].TerminalSet {
		t.Errorf("%q: the word maps to set %v in both readings; want its own branch's", src, tt.Sets[op.Tokens[0].TerminalSet])
	}
	for _, s := range ss[1:] {
		if again, _ := Map([]byte(src), s.Raw, tt); !slices.Equal(again.Tokens, s.Tokens) {
			t.Errorf("%q: a reading's stream maps otherwise mapped again", src)
		}
	}

	// The heredoc body belongs to the list operator's opener, at its own index, and the shift has none.
	src = srcs[1]
	ss = readings(t, src, 0, lexer.ReadOperator, lexer.ReadList)
	op, list = ss[1], ss[2]
	o := tokenAt(list, strings.Index(src, "<<"))
	if o < 0 || len(list.Body(o)) == 0 || len(list.Bodies) != 1 {
		t.Errorf("%q read as a list operator: the opener at %d has body %v of %d", src, o, list.Body(o), len(list.Bodies))
	}
	if len(op.Bodies) != 0 {
		t.Errorf("%q read as a shift has %d heredoc bodies, want none", src, len(op.Bodies))
	}

	// isa is a keyword only on the division's branch, where the use statement is code, at that branch's index.
	src = srcs[2]
	ss = readings(t, src, 0, lexer.ReadOperator, lexer.ReadList)
	op, list = ss[1], ss[2]
	k := tokenAt(op, strings.Index(src, "isa Foo"))
	if k < 0 || op.FeaturesAt(k).On&FeatureIsa == 0 {
		t.Errorf("%q read as a division: isa at token %d has features %+v, want isa on", src, k, op.FeaturesAt(max(k, 0)))
	}
	if tokenAt(list, strings.Index(src, "isa Foo")) >= 0 || len(list.Features) != 0 {
		t.Errorf("%q read as a match: isa is a token of its own or a feature changes (%v)", src, list.Features)
	}
}
