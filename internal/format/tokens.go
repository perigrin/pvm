// ABOUTME: The tokens of a program with what the layout needs to know of each, read off the tree around them.
// ABOUTME: What has several readings is marked, since only its indentation may change.

package format

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// bracket is what a pair of brackets holds.
type bracket int

const (
	noBracket bracket = iota
	list              // ( ) and [ ]
	hash              // { } of an anonymous hash
	subscript         // [ ] and { } after what they index
	deref             // { } of @{ ... }
	block             // { } of statements, the block of map, sort and print among them
)

// token is a token of the program, with its place in the tree.
type token struct {
	raw  int    // its index in program.raw
	text string // its bytes
	sym  string // its symbol
	rule string // the left side of the rule it stands in
	at   int    // its place on that rule's right side

	starts bool    // whether it is the first of a statement
	kind   bracket // of an opening bracket
	mate   int     // the other bracket of the pair, by index in program.toks
	closes bool    // whether it is a closing bracket
	bare   bool    // of a block's {: whether the block is a statement of its own
	head   int     // of a block's {: the token its condition starts at, -1 for none
	do     bool    // of a block's {: whether it is a do's
	handle bool    // of a word: whether it takes a filehandle, or the like, with no comma; of a block's {: whether it is after one
	choice bool    // whether it is the ? or : of a choice
	unsure bool    // of a word: whether a module psc has not read in full may give it a meaning
	loose  bool    // of a .. or ...: whether a side of it is more than one token, or a pattern
	hold   int     // of an operator: how deep in the tree it stands, 0 for none; the outermost holds weakest
	deep   int     // of a map, grep or sort without brackets: how deep in the tree it stands, as hold; 0 for none
	frozen int     // the piece with several readings that the gap before it lies in, 0 for none
}

// walker reads the tokens off a tree.
type walker struct {
	p     *program
	spans []cst.Span // the tokens' bytes
	last  int        // the last frozen piece
	open  []int      // the brackets open
	err   error
}

// codeBlocks are the rules with the braces of a block of statements on their right side.
var codeBlocks = map[string]bool{"block": true, "mblock": true, "subbody": true, "sigsubbody": true,
	"bare_statement_class_definition": true, "bare_statement_package_definition": true}

// handles are the builtins whose first argument may stand without a comma after it, print's filehandle and sort's sub
// among them.
var handles = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	core, err := tpm.CORE()
	if err != nil {
		panic(err) // it is built in
	}
	for name, sigs := range core.Signatures {
		out[name] = slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Invocant != nil })
	}
	return out
})

// findTokens sets p's tokens, the leaves of its tree that have bytes.
func (p *program) findTokens() error {
	w := walker{p: p}
	w.walk(p.tree.Root(), nil)
	if w.err != nil {
		return w.err
	}
	p.findChains()
	return p.merge(w.spans)
}

// merge sets p's lexemes to its tokens, at spans, and what the loader's stream has between them. The stream splits a
// text otherwise here and there, since it was read before all that the file's imports bring was known: `%x` where the
// tree has `%` and `x`.
func (p *program) merge(spans []cst.Span) error {
	if len(p.raw) == 0 {
		return nil
	}
	var out []lexer.Token
	i, at := 0, p.raw[0].Start
	for _, t := range p.raw {
		for ; i < len(spans) && spans[i].Start < t.End; i++ {
			sp := spans[i]
			l := lexer.Token{Kind: lexer.Word, Start: sp.Start, End: sp.End}
			if t.Start == sp.Start && t.End == sp.End {
				l.Kind = t.Kind
			}
			if sp.Start != at {
				return fmt.Errorf("psc reads the text at byte %d in two ways", at)
			}
			p.toks[i].raw, at = len(out), sp.End
			out = append(out, l)
		}
		if t.Start == at {
			out, at = append(out, t), t.End
		}
		if at < t.End {
			return fmt.Errorf("psc reads the text at byte %d in two ways", at)
		}
	}
	p.raw = out
	return nil
}

// place is a node on the way down to a token: its rule's left side, and the place of the child the way goes on to.
type place struct {
	rule string
	at   int
	head int    // the token of the rule's keyword, -1 for none so far
	op   string // the symbol of the rule's operator, "" for none
	hold int    // the operator's hold
}

// operators are the rules with an operator in second place, that a line may be broken at.
var operators = map[string]bool{"sideff": true, "expr": true, "listexpr": true, "termbinop": true, "termrelop": true, "relopchain": true,
	"termeqop": true, "eqopchain": true, "fielddecl": true, "term": true}

// operator is the operator of n's rule and its hold, where n stands below the place in. A chain of one operator, as in
// $x . $y . $z, has one hold, however deep each stands.
func operator(n cst.SPPFNode, in place, depth int) (string, int) {
	if n.Children(0) == 1 {
		return in.op, in.hold
	}
	for i := 1; i < n.Children(0) && operators[n.Symbol()]; i++ {
		c := n.Child(0, i)
		sym := c.Symbol()
		switch {
		case c.Readings() > 0, n.Symbol() == "term" && sym != "PERLY_QUESTION_MARK":
		case sym == in.op:
			return sym, in.hold
		default:
			return sym, depth
		}
	}
	return "", 0
}

func (w *walker) walk(n cst.SPPFNode, above []place) {
	p := w.p
	readings := n.Readings()
	if readings == 0 {
		if sp := n.Span(); sp.Start < sp.End {
			w.leaf(n.Symbol(), sp, above)
		}
		return
	}
	first, name := len(p.toks), n.Symbol()
	next := place{rule: name, head: -1}
	if len(above) > 0 {
		next.op, next.hold = operator(n, above[len(above)-1], len(above))
	}
	above = append(above, next)
	here, dots := &above[len(above)-1], -1
	for i := range n.Children(0) {
		here.at = i
		c, at := n.Child(0, i), len(p.toks)
		w.walk(c, above)
		if sym := c.Symbol(); strings.HasPrefix(sym, "KW_") && c.Readings() == 0 && (here.head < 0 || sym == "KW_CATCH") {
			here.head = at
		}
		if sym := c.Symbol(); sym == "DOTDOT" {
			dots = at
		}
	}
	if in := above[max(0, len(above)-2)].op; here.op == "PERLY_QUESTION_MARK" && in != here.op &&
		p.lineAt(w.spans[first].Start) < p.lineAt(w.spans[len(w.spans)-1].End) {
		p.choices = append(p.choices, span{first, len(p.toks)})
	}
	if dots >= 0 {
		p.toks[dots].loose = dots-first != 1 || len(p.toks)-dots != 2 || p.toks[first].sym == "PMFUNC" || p.toks[dots+1].sym == "PMFUNC"
	}
	if len(p.toks) > first && (name == "fullstmt" || name == "barestmt") {
		p.toks[first].starts = true
	}
	if readings > 1 {
		w.freeze(n, first)
	}
}

// freeze marks the gaps between the tokens from first on, those of n, which has several readings. The readings have the
// same tokens, and nothing between them is touched, but inside a block that is in every reading.
func (w *walker) freeze(n cst.SPPFNode, first int) {
	w.last++
	free := blocks(n)
	for i := first + 1; i < len(w.p.toks); i++ {
		in := false
		for _, b := range free {
			in = in || b.Start <= w.spans[i-1].Start && w.spans[i].End <= b.End
		}
		if !in {
			w.p.toks[i].frozen = w.last
		}
	}
}

// blocks is the outermost blocks of statements that are in every reading of n.
func blocks(n cst.SPPFNode) map[cst.ID]cst.Span {
	var out map[cst.ID]cst.Span
	for r := range n.Readings() {
		in := map[cst.ID]cst.Span{}
		for i := range n.Children(r) {
			c := n.Child(r, i)
			if codeBlocks[c.Symbol()] {
				in[c.ID()] = c.Span()
			} else {
				maps.Copy(in, blocks(c))
			}
		}
		if out == nil {
			out = in
		}
		maps.DeleteFunc(out, func(id cst.ID, _ cst.Span) bool { _, ok := in[id]; return !ok })
	}
	return out
}

// leaf adds the token of symbol sym at sp.
func (w *walker) leaf(sym string, sp cst.Span, above []place) {
	p, i := w.p, len(w.p.toks)
	in := above[len(above)-1]
	t := token{text: string(p.src[sp.Start:sp.End]), sym: sym, rule: in.rule, at: in.at, mate: -1, head: -1}
	if in.at > 0 && (sym == in.op || in.op == "PERLY_QUESTION_MARK" && sym == "PERLY_COLON") {
		t.hold = in.hold
		t.choice = in.op == "PERLY_QUESTION_MARK"
	}
	t.handle = in.rule == "listop" && isWord(t.text) && handles()[t.text]
	if sym == "LSTOP" && chained[t.text] {
		t.deep = len(above) - 1
	}
	switch sym { // not the text: *( is a glob
	case "PERLY_PAREN_OPEN", "PERLY_BRACKET_OPEN", "PERLY_BRACE_OPEN", "HASHBRACK":
		t.kind = list
		switch {
		case sym == "HASHBRACK":
			t.kind = hash
		case t.text == "{" && codeBlocks[in.rule]:
			t.kind = block
			w.block(&t, above[:len(above)-1])
		case t.text != "(" && in.at > 0:
			t.kind = subscript
		}
		w.open = append(w.open, i)
	case "PERLY_PAREN_CLOSE", "PERLY_BRACKET_CLOSE", "PERLY_BRACE_CLOSE":
		if len(w.open) == 0 {
			w.err = fmt.Errorf("the bracket at byte %d closes nothing", sp.Start)
			break
		}
		t.closes, t.mate = true, w.open[len(w.open)-1]
		p.toks[t.mate].mate = i
		w.open = w.open[:len(w.open)-1]
	}
	p.toks, w.spans = append(p.toks, t), append(w.spans, sp)
}

// block says what the block that t opens belongs to, from the nodes above it.
func (w *walker) block(t *token, above []place) {
	if t.rule != "block" && t.rule != "mblock" {
		return // a sub's, a class's or a package's
	}
	in := above[len(above)-1]
	switch {
	case in.rule == "indirob" && above[len(above)-2].rule != "listop":
		t.kind = deref
	case in.rule == "indirob":
		last := len(w.p.toks) - 1
		if last > 0 && w.p.toks[last].sym == "PERLY_PAREN_OPEN" {
			last--
		}
		t.handle = last >= 0 && w.p.toks[last].handle && w.p.toks[last].text != "sort"
	case in.rule == "bare_statement_block" && in.at == 0:
		t.bare = true
	case in.rule == "termdo":
		t.do = true
	case strings.HasPrefix(in.rule, "bare_statement_") || in.rule == "else":
		t.head = in.head
	}
}

// before is the lexemes between token i-1 and token i, or after the last where i is their number.
func (p *program) before(i int) []lexer.Token {
	from, to := 0, len(p.raw)
	if i > 0 {
		from = p.toks[i-1].raw + 1
	}
	if i < len(p.toks) {
		to = p.toks[i].raw
	}
	return p.raw[from:to]
}

// lineAt is the number of the line of p.src that the byte at stands on, from 0.
func (p *program) lineAt(at int) int {
	n, _ := slices.BinarySearch(p.ends, at)
	return n
}

// lineStart is where that line starts.
func (p *program) lineStart(at int) int {
	if n := p.lineAt(at); n > 0 {
		return p.ends[n-1] + 1
	}
	return 0
}

// textOf is the bytes of a lexeme.
func (p *program) textOf(t lexer.Token) string { return string(p.src[t.Start:t.End]) }
