// ABOUTME: Decides the blanks between two tokens on one line, by perlstyle and, where it is silent, by the design.
// ABOUTME: Each rule reads the tokens' symbols and places in the tree, not the words themselves.

package format

import (
	"strings"
)

// prefixes are the symbols that stand right before what they apply to, by the rule they do it in.
var prefixes = map[string]string{"PERLY_MINUS": "termunop", "PERLY_PLUS": "termunop", "PERLY_EXCLAMATION_MARK": "termunop",
	"PERLY_TILDE": "termunop", "PREINC": "termunop", "PREDEC": "termunop", "REFGEN": "", "PERLY_AMPERSAND": "", "PERLY_STAR": "",
	"CAST_DOLLAR": "", "CAST_SNAIL": "", "CAST_PERCENT_SIGN": "", "CAST_DOLSHARP": ""}

func (t token) prefix() bool {
	rule, ok := prefixes[t.sym]
	return ok && (rule == "" || rule == t.rule) && (t.at == 0 || t.sym == "REFGEN" || t.rule == "listop")
}

// blank is how many blanks stand between token i-1 and token i where both are on one line.
func (p *printer) blank(i int) int {
	a, b := p.toks[i-1], p.toks[i]
	was := p.was(i)
	if n := p.pads[i]; n > 0 {
		return n
	}
	switch {
	case combine(a.text, b.text), p.glued(i):
		return min(was, 1)
	case a.kind != noBracket && p.lined(i-1):
		return was
	case b.text == "," || b.text == ";" || a.sym == "PERLY_PAREN_OPEN" || b.sym == "PERLY_PAREN_CLOSE":
		return 0
	case b.text == "=>" && i != p.op && p.in[i] >= 0 && p.table[p.in[i]] && !p.leads(i):
		return max(1, was) // a table laid out by hand
	case b.sym == "ASSIGNOP" && p.rows[i] >= 0:
		return max(1, was)
	case b.text == "=>" || b.sym == "ASSIGNOP":
		return 1
	case a.kind != noBracket && a.kind != list && a.mate == i:
		return 0
	case p.rows[i] >= 0 && (a.choice || b.choice && b.sym == "PERLY_QUESTION_MARK"):
		return max(1, was) // as above
	case a.kind != noBracket:
		return p.inside(i-1, was)
	case b.closes:
		return p.inside(b.mate, was)
	case a.text == "," && p.in[i] >= 0 && p.table[p.in[i]]:
		return max(1, was) // as above
	case a.text == "," || a.text == ";":
		return 1
	case a.sym == "ARROW" || b.sym == "ARROW":
		return 0
	case p.peeked(i), p.peeked(i - 1), a.unsure, p.unknown(i - 1), i > 1 && p.toks[i-2].unsure && a.kind == noBracket && !isWord(a.text), p.unknown(i-2) && a.operator(), a.text == "$" && a.sym == "PERLY_DOLLAR", a.text == "$#", a.text == "$$":
		// Nothing says what the word is, and `foo -1` and `foo - 1` can be two programs. A signature's `$=` is one
		// word to its reader, and neither `$# {` nor `$$ {` is the same without the blank.
		return min(was, 1)
	case b.sym == "PERLY_COLON" && b.rule == "labfullstmt":
		return 0
	case b.sym == "PERLY_PAREN_OPEN" && (a.handle || p.name(i-1)):
		// `sort f (@x)` sorts by f, and `sort f(@x)` what f gives.
		return min(was, 1)
	case b.at > 0 && b.sym == "PERLY_PAREN_OPEN" && (b.rule == "term" || b.rule == "listop" || b.rule == "subscripted" || b.rule == "attr"),
		b.kind == subscript, a.sym == "ATTRLIST" && b.sym == "PROTOTYPE":
		return 0
	case a.prefix():
		return joined(a, b, was)
	case b.sym == "POSTINC" || b.sym == "POSTDEC":
		return joined(a, b, was)
	case tight(a) || tight(b):
		return joined(a, b, was)
	}
	return 1
}

// glued is whether token i touches the one before it in what starts with ~ and a dot, up to a blank or another operator. Where
// the bitwise operators are on, perl reads `~.0x1f` as ~. and 0x1f, and psc as ~, .0, x and 1.
func (p *program) glued(i int) bool {
	for ; i > 0 && len(p.before(i)) == 0; i-- {
		if c := p.toks[i].text[0]; p.toks[i-1].text == "~" && c == '.' {
			return true
		} else if c != '.' && (c < '0' || c > '9') && !isWord(p.toks[i].text) {
			return false
		}
	}
	return false
}

// was is the blanks the author wrote before token i, by column, since a tab may be among them.
func (p *program) was(i int) int {
	if p.led(i) {
		return 1 // a { that moves up
	}
	return p.cols[p.toks[i].raw] - p.cols[p.toks[i-1].raw+1]
}

// leads is whether the => at i belongs to the first item of a list over several lines, on the line the list opens on. The
// items below it stand in another column, so it cannot line up with theirs.
func (p *printer) leads(i int) bool {
	open := i - 2
	return open >= 0 && open == p.in[i] && p.wide[open] && !p.breaks[open+1] && !p.lined(open)
}

// peeked is whether token i is an operator with a blank before it and none after, behind a scalar that may be print's
// filehandle: there perl tells an operator from the start of a term by just those blanks (toke.c, yyl_dollar).
func (p *program) peeked(i int) bool {
	if i < 1 || i+1 >= len(p.toks) || !p.scalar(i-1) || isWord(p.toks[i].text) || p.toks[i].kind == subscript {
		return false
	}
	at := p.raw[p.toks[i].raw]
	return p.raw[p.toks[i-1].raw].End < at.Start && strings.IndexByte(" \t\r\n\f", p.src[at.End]) < 0
}

// scalar is whether token i ends a scalar that may be print's filehandle, or what a word nothing gives a meaning is called
// on: perl reads `foo $x *y` as $x->foo(*y).
func (p *program) scalar(i int) bool {
	k := i - 1
	if k > 0 && p.toks[k].sym == "PERLY_PAREN_OPEN" {
		k--
	}
	return k >= 0 && (p.toks[k].handle || strings.HasPrefix(p.toks[k].sym, "METHCALL")) && p.toks[i].text[0] == '$'
}

// unknown is whether token i is a word nothing gives a meaning, or the class that the method before it is called on: perl
// reads `x Foo .2` as Foo->x(.2).
func (p *program) unknown(i int) bool {
	return i >= 0 && p.toks[i].sym == "BAREWORD" && (p.toks[i].rule == "term" || i > 0 && strings.HasPrefix(p.toks[i-1].sym, "METHCALL"))
}

// operator is whether t is one that stands between two terms.
func (t token) operator() bool {
	return t.at == 1 && (t.rule == "termbinop" || t.rule == "termrelop" || t.rule == "relopchain" || t.rule == "termeqop" || t.rule == "eqopchain")
}

// tight is whether t is an operator with no blanks around it.
func tight(t token) bool { return t.sym == "POWOP" || t.sym == "DOTDOT" && !t.loose }

// combine is whether text a and then b may be read as other tokens without a blank between them, or with one: `$x |.5`
// is $x |. 5 where the bitwise operators are on, and `foo **=~ 1` the glob ** and =~ after a sub's name.
func combine(a, b string) bool {
	last, first := a[len(a)-1], b[0]
	return strings.IndexByte("+-*.&|^~<>/=:", last) >= 0 && last == first || strings.IndexByte("|&^~", last) >= 0 && first == '.' ||
		last == '=' && first == '~' || last == '!' && (first == '~' || first == '=') || last == '&' && first == '*' || first == '=' && len(a) == 1 && strings.IndexByte("+-*/%.|&^<>", last) >= 0
}

// joined is 0 where a and b stay two tokens with nothing between them, and otherwise the blanks there were, at most 1.
func joined(a, b token, was int) int {
	switch {
	case a.sym == "PERLY_MINUS" && isWord(b.text), // `- e` is no file test
		a.text == "~." && b.text[0] <= '9',
		strings.IndexByte("*&@%", a.text[len(a.text)-1]) >= 0 && len(b.text) > 1 && b.text[0] == '$' && !isWord(b.text[1:]): // `* $+` is no *$ and +
		return min(was, 1)
	}
	return 0
}

// name is whether token i is a name that something before it may make another thing of than a call, or a file test.
func (p *program) name(i int) bool {
	t := p.toks[i]
	if t.text[0] == '-' {
		return true
	}
	if !isWord(t.text) || strings.HasPrefix(t.sym, "KW_") {
		return false
	}
	if i > 0 && p.toks[i-1].sym == "PERLY_PAREN_OPEN" {
		i--
	}
	return i > 0 && t.sym != "LSTOP" && isWord(p.toks[i-1].text) && !strings.HasPrefix(p.toks[i-1].sym, "KW_")
}

// isWord is whether text starts as a name does, with or without the package.
func isWord(text string) bool {
	c := text[0]
	return c == ':' && len(text) > 2 || c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c >= 0x80
}

// inside is the blanks after the bracket at open, and before its mate, with something between them and was blanks there.
func (p *program) inside(open, was int) int {
	t := p.toks[open]
	if t.handle {
		return min(was, 1)
	}
	if t.kind == list || t.kind != hash && t.kind != block && p.simple(open) {
		return 0
	}
	return 1
}

// simple is whether what the brackets at open hold is a single word, number, string or variable, signs aside. A word in
// @{ shift } is not: without the blanks it would be a name.
func (p *program) simple(open int) bool {
	i, last := open+1, p.toks[open].mate-1
	for i < last && p.toks[i].prefix() {
		i++
	}
	return i == last && (p.toks[open].kind == subscript || !isWord(p.toks[i].text))
}

// column is the column of the byte at in the source, from 0, with a tab stop every eight.
func (p *program) column(at int) int { return width(string(p.src[p.lineStart(at):at]), 0) }

// width is the column text ends at that starts at column col.
func width(text string, col int) int {
	for _, c := range text {
		if c == '\t' {
			col += 8 - col%8
		} else {
			col++
		}
	}
	return col
}
