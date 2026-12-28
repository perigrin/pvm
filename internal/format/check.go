// ABOUTME: The check each result passes before it is given out: read again, it must be the program it was.
// ABOUTME: The same tokens, comments, POD and here-documents in the same order, and the same readings.

package format

import (
	"fmt"
	"regexp"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/lexer"
)

// same says where b, a's formatted text read again, is not the program a is, and is nil where they differ in blanks
// alone.
func same(a, b *program) error {
	x, y := a.lexemes(), b.lexemes()
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return fmt.Errorf("%q has become %q", x[i].text, y[i].text)
		}
	}
	if len(x) != len(y) {
		return fmt.Errorf("%d lexemes have become %d", len(x), len(y))
	}
	if len(a.toks) != len(b.toks) {
		return fmt.Errorf("%d tokens have become %d", len(a.toks), len(b.toks))
	}
	c := comparison{a: a.tokenAt(), b: b.tokenAt(), seen: map[cst.ID]bool{}}
	return c.nodes(a.tree.Root(), b.tree.Root())
}

// lexeme is what must not change of a stretch of source.
type lexeme struct {
	text      string
	directive bool // a comment that sets the line number, which it does only at the start of a line
}

// directive is a comment perl takes for a line number (perlsyn, "Plain Old Comments (Not!)").
var directive = regexp.MustCompile(`^#[ \t]*line[ \t]+\d`)

// lexemes are p's but for its blanks, a comment without those at its end.
func (p *program) lexemes() []lexeme {
	var out []lexeme
	for _, t := range p.raw {
		if t.Kind == lexer.Whitespace {
			continue
		}
		l := lexeme{text: p.textOf(t)}
		if t.Kind == lexer.Comment {
			l.text = trimmed(l.text)
			l.directive = directive.MatchString(l.text) && column(p.src, t.Start) == 0
		}
		out = append(out, l)
	}
	return out
}

// trimmed is a comment without the blanks at its end.
func trimmed(comment string) string { return strings.TrimRight(comment, " \t\r\f\v") }

// tokenAt is the number of the token that starts at each byte.
func (p *program) tokenAt() map[int]int {
	at := map[int]int{}
	for i, t := range p.toks {
		at[p.raw[t.raw].Start] = i
	}
	return at
}

// comparison walks two trees side by side, each node once however many readings hold it.
type comparison struct {
	a, b map[int]int // tokenAt
	seen map[cst.ID]bool
}

func (c *comparison) nodes(a, b cst.SPPFNode) error {
	if c.seen[a.ID()] {
		return nil
	}
	c.seen[a.ID()] = true
	x, y := a.Span(), b.Span()
	if a.Symbol() != b.Symbol() || (x.Start == x.End) != (y.Start == y.End) || x.Start < x.End && c.a[x.Start] != c.b[y.Start] {
		return fmt.Errorf("%s at byte %d is read as %s at byte %d", a.Symbol(), x.Start, b.Symbol(), y.Start)
	}
	if a.Readings() != b.Readings() {
		return fmt.Errorf("%s at byte %d had %d readings and has %d", a.Symbol(), x.Start, a.Readings(), b.Readings())
	}
	for r := range a.Readings() {
		if a.Rule(r) != b.Rule(r) {
			return fmt.Errorf("the text at byte %d was read by the rule %q and is by %q", x.Start, a.Rule(r), b.Rule(r))
		}
		for i := range a.Children(r) {
			if err := c.nodes(a.Child(r, i), b.Child(r, i)); err != nil {
				return err
			}
		}
	}
	return nil
}
