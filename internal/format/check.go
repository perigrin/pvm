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
	for i := 1; i < len(a.toks); i++ {
		if a.dereferences(i) != b.dereferences(i) {
			return fmt.Errorf("%q and %q are read together with no blank between them", a.toks[i-1].text, a.toks[i].text)
		}
	}
	return sameTree(a.tree.Root(), b.tree.Root(), map[cst.ID]bool{})
}

// dereferences is whether perl reads token i as what the $ or $# that the variable before it ends with is applied to: `$$ x`
// is $$ and x, and `$$x` what $x points to. psc's reading of it is not asked, since the same mistake may be in both.
func (p *program) dereferences(i int) bool {
	a, b := p.toks[i-1], p.toks[i]
	return (a.sym == "PERLY_DOLLAR" || a.sym == "PERLY_SNAIL" || a.sym == "PERLY_PERCENT_SIGN") &&
		(strings.HasSuffix(a.text, "$") || strings.HasSuffix(a.text, "$#")) && len(p.before(i)) == 0 &&
		(isWord(b.text) || b.text[0] == '$' || b.text[0] == '{')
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
			l.directive = directive.MatchString(l.text) && p.column(t.Start) == 0
		}
		out = append(out, l)
	}
	return out
}

// trimmed is a comment without the blanks at its end.
func trimmed(comment string) string { return strings.TrimRight(comment, " \t\r\f\v") }

// sameTree says where the trees of a and b differ in their readings. A rule names its own symbol and its children's, so with
// the same lexemes below them nothing else can differ. seen are the nodes compared, each once however many readings hold it.
func sameTree(a, b cst.SPPFNode, seen map[cst.ID]bool) error {
	if seen[a.ID()] {
		return nil
	}
	seen[a.ID()] = true
	at := a.Span().Start
	if a.Readings() != b.Readings() {
		return fmt.Errorf("%s at byte %d had %d readings and has %d", a.Symbol(), at, a.Readings(), b.Readings())
	}
	for r := range a.Readings() {
		if a.Rule(r) != b.Rule(r) {
			return fmt.Errorf("the text at byte %d was read by the rule %q and is by %q", at, a.Rule(r), b.Rule(r))
		}
		for i := range a.Children(r) {
			if err := sameTree(a.Child(r, i), b.Child(r, i), seen); err != nil {
				return err
			}
		}
	}
	return nil
}
