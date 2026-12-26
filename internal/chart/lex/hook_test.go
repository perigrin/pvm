// ABOUTME: Tests what the chart tells the lexer of signatures, class and state: the file's own statements, then the hints.
// ABOUTME: And which hints have a file lexed again: those that turn either on or off where they apply.

package lex_test

import (
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// TestTokenizeUnderHints: a sub's parentheses are a prototype or a signature as the statements before it and the hints
// have signatures, in each of their blocks, whether the file opens with a byte order mark or not, and on the path
// LexChoices takes as in Tokenize.
func TestTokenizeUnderHints(t *testing.T) {
	tab := embedded(t)
	sg := func(on bool, pos int) lex.Hint { return lex.Hint{On: on, Features: []string{"signatures"}, Pos: pos} }
	for _, c := range []struct {
		src   string
		hints []lex.Hint
		want  string // P for a prototype, S for a signature
	}{
		{"sub f ($a) {1}", nil, "P"},
		{"use v5.36; sub f ($a) {1}", nil, "S"},
		{"{ use v5.36; } sub f ($a) {1}", nil, "P"},
		{"{ use v5.36; sub f ($a) {1} no feature; sub g ($a) {1} }", nil, "SP"},
		{"use M; sub f ($a) {1}", []lex.Hint{sg(true, 6)}, "S"},
		{"use M; { no M; sub f ($a) {1} } sub g ($a) {1}", []lex.Hint{sg(true, 6), sg(false, 14)}, "PS"},
		{"use M; sub f ($a) {1}", []lex.Hint{sg(true, 6), sg(false, 6)}, "P"},
		{"BEGIN { M->import } sub f ($a) {1}", []lex.Hint{sg(true, 19)}, "S"},
		{"foo / 1; # /;\nuse M; sub f ($a) {1}", []lex.Hint{sg(true, 20)}, "S"},
	} {
		for _, bom := range []string{"", "\xef\xbb\xbf"} {
			src, hints := []byte(bom+c.src), append([]lex.Hint(nil), c.hints...)
			for i := range hints {
				hints[i].Pos += len(bom)
			}
			p, _ := lex.LexChoices(src, false, tab.Tokens, hints...).Path(nil, hints...)
			for from, toks := range map[string][]lexer.Token{"Tokenize": lex.Tokenize(src, hints...), "LexChoices": p.Stream.Raw} {
				got := ""
				for _, tk := range toks {
					if text := string(src[tk.Start:tk.End]); tk.Kind == lexer.Prototype {
						got += "P"
					} else if text == "(" {
						got += "S"
					}
				}
				if got != c.want {
					t.Errorf("%s(%q): %s, want %s", from, src, got, c.want)
				}
			}
		}
	}
}

// TestRetold: a file is lexed again from the first hint that turns signatures, class or state on or off where it applies, and
// not for one that changes nothing there, that stands at the end, or that is of another feature.
func TestRetold(t *testing.T) {
	tab := embedded(t)
	for _, c := range []struct {
		src  string
		at   string // each hint applies past it
		on   bool
		name string
		want bool
	}{
		{"use M; $x;", "use M;", true, "signatures", true},
		{"use M; $x;", "use M;", true, "class", true},
		{"use M; $x;", "use M;", true, ":all", true},
		{"use M; $x;", "use M;", true, "say", false},
		{"use M; $x;", "use M;", false, "signatures", false},
		{"use M;", "use M;", true, "signatures", false},
		{"use v5.36; use M; $x;", "use M;", true, "signatures", false},
		{"use v5.36; use M; $x;", "use M;", false, "signatures", true},
		{"{ use v5.36; } use M; $x;", "use M;", true, "signatures", true},
	} {
		s, _ := lex.Lex([]byte(c.src), tab.Tokens)
		pos := strings.Index(c.src, c.at) + len(c.at)
		want := -1
		if c.want {
			want = pos
		}
		other := lex.Hint{On: true, Features: []string{"fc"}, Pos: 1}
		if got := s.Retold([]byte(c.src), tab.Tokens, []lex.Hint{other, {On: c.on, Features: []string{c.name}, Pos: pos}}); got != want {
			t.Errorf("%q, %s %v: retold at %d, want %d", c.src, c.name, c.on, got, want)
		}
	}
}

// TestRetoldBySub: a sub in a word's place has the file lexed again only where the word is spelled after it, on its own,
// even inside what the path so far takes for a string, and never for a word no sub replaces.
func TestRetoldBySub(t *testing.T) {
	tab := embedded(t)
	for _, c := range []struct {
		src, name string
		want      bool
	}{
		{"use M; time / 3;", "main::time", true},
		{"use M; P::time / 3;", "P::time", true},
		{"use M; '; time / 3;", "main::time", true},
		{"time; use M; 1;", "main::time", false},
		{"use M; $runtime; timed(); time_it(); time2();", "main::time", false},
		{"use M; $runtime; time", "main::time", true},
		{"use M; try { 1 }", "main::try", false},
	} {
		s, _ := lex.Lex([]byte(c.src), tab.Tokens)
		pos := strings.Index(c.src, "use M;") + len("use M;")
		if got := s.Retold([]byte(c.src), tab.Tokens, []lex.Hint{{On: true, Replaced: []string{c.name}, Pos: pos}}); (got == pos) != c.want || !c.want && got != -1 {
			t.Errorf("%q, %s: retold at %d, want %v", c.src, c.name, got, c.want)
		}
	}
}
