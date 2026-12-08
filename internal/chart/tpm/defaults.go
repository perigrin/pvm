// ABOUTME: The chart's reader for a signature default: the expression language RD's typedParam reads, over tpm tokens.
// ABOUTME: Where a default ends, the node it is, and whether a \$ slot refuses it, as readDeclaration decides each.

package tpm

import (
	"strings"
	"sync"

	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/parse"
)

// The language of a default, ported from RD's typedParam (internal/parse) by construction rather than by example.
//
// typedParam reads a default with parseExpr(infix[","].BP): one expression, every infix operator binding tighter than
// the comma. It then holds a `\$` slot's default to notScalarLvalue, and only after that requires a `,`, a `)` or an
// invocant `:` to follow (parseTypedSignature), else "parameter $x is not followed by `,` or `)`". The tpm grammar's
// `default` is the balanced token run up to that `,` or `)`, so a default is in error exactly when the expression
// below ends before the run does. The forms, each with the RD function it is read from:
//
//	expr     := term { infix term }                        parseExpr, parseInfix: an operator binds while its binding
//	                                                       power exceeds the caller's; the comma's is the floor
//	term     := literal | variable | group | `[`…`]` | `{`…`}`  parseTerm
//	          | prefix term                                `!`, `\`, `-`, `+`, `~`, a sigil on a term (`@$r`)
//	          | `&` word | `*` word                         a call through `&`, a glob
//	          | (`my`|`our`|`state`|`local`) variable      a declaration
//	          | word-term
//	group    := `(` [expr] { `,` [expr] } [`)`]            parseParenList, finishList: one item is that item, its
//	                                                       span widened to the parens; none or several is a List; an
//	                                                       item followed by neither `,` nor `)` ends the group there,
//	                                                       unclosed
//	word-term:                                             parseWordTerm
//	           word `(` [expr] [`)`]                       any word: a call with its own parens (ArgParen)
//	           word                                        when what follows ends an argument list (endsArgumentList)
//	           word expr                                   a builtin by its shape (keywordShape), CORE.tpm's as
//	                                                       deriveShapes reads it: niladic takes nothing, unary one
//	                                                       operand, list the rest; before any sub of its name. Else
//	                                                       a sub this file declared by its prototype (ShapeOf,
//	                                                       namedUnaryCall, parseByShape): unary one operand, `()`
//	                                                       nothing, any other a list
//	           word                                        any other word, a bareword, which takes nothing; a `%`
//	                                                       hash, heredoc or readline after it is refused
//	                                                       (ambiguousSigil) and skipped (skipToStatementEnd)
//	postfix:                                               parseInfix's `(`, `[`, `{` and `->` cases
//	           `->[` expr `]` | `->{` expr `}` | `[` expr `]` | `{` expr `}`    parseSubscript, an Index
//	           `->(` group | `->` word [`(` expr `)`]      an arrow call, a method call
//	           `(` expr `)`                                only where callsHere: after a subscript or an arrow
//	                                                       call (subscripted), after `&word` (ampersandCallee),
//	                                                       or after a word that took neither parens nor arguments
//	infix:     perlop's binary operators above the comma, assignment included, and `?` expr `:` expr
//
// notScalarLvalue then refuses, in a `\$` slot: a literal; a whole array or hash; `@`, `%` or `!` applied to a term;
// `my @a` or `my %h`; a call to a sub this file declared before here without :lvalue (declaredNonLvalue), by its name
// or through `&`. Every other node, a group of several, an Index, an operator, is accepted, as RD's is.
//
// Two departures, both perigrin's rulings, "List: chart matches perl (Recommended)", 2026-12-08:
//   - declaredNonLvalue exempts no builtin's name, since this reader has no CORE.tpm, so after `sub abs;` a `\$`
//     default of `abs` is refused, as perl 5.42.0 does ("must be scalar (not abs)") and RD does not.
//   - An infix operator whose left operand is a bare call to such a sub, `g || 1`, is refused, as perl 5.42.0 does
//     ("must be scalar (not null operation)") and RD does not.
//
// shortcut: RD's indirect-object, filehandle-slot, block-argument and comparison-chain readings are not ported. No shipped file, corpus input or generated shape (TestTPMDefaultShapesAgainstReadDeclaration) reaches
// one; add the shape to the generator's alphabet and port the reading when a .tpm writes it.

// dkind is a default node's kind, RD's Node kinds that notScalarLvalue tells apart.
type dkind int

const (
	dTerm dkind = iota
	dCall
	dUnary
	dBinary
	dIndex
	dDecl
	dList
	dUnknown
)

// dnode is one node of a default: its kind, its text (the term, the word called, the operator), its tokens from to
// to, whether parens wrap it (Paren) or follow its word (ArgParen), and its children.
type dnode struct {
	kind             dkind
	text             string
	from, to         int
	paren, argParen  bool
	subscripted, amp bool
	kids             []*dnode
}

// Binding powers, perlop's order from the loosest; an infix operator binds while its power exceeds the caller's.
const (
	bpListOp = 3 // a list operator's arguments, below the comma, so they take it (parseExpr(bpListOp))
	bpComma  = 4
	// bpNamedUnary is a named unary's operand: arithmetic binds into it, a comparison does not.
	bpNamedUnary = 15
	bpUnary      = 20
	bpPostfix    = 23
)

// infixBP are the infix operators and their binding powers, perlop's levels; right are the right-associative ones,
// with every assignment (power 5).
var infixBP = map[string]int{
	"or": 1, "xor": 1, "and": 2, ",": bpComma, "=>": bpComma,
	"=": 5, "+=": 5, "-=": 5, "*=": 5, "/=": 5, ".=": 5, "%=": 5, "x=": 5, "**=": 5, "&=": 5, "|=": 5, "^=": 5,
	"<<=": 5, ">>=": 5, "&&=": 5, "||=": 5, "//=": 5, "&.=": 5, "|.=": 5, "^.=": 5,
	"?": 6, "..": 7, "...": 7, "||": 8, "//": 8, "&&": 9, "|": 10, "^": 10, "|.": 10, "^.": 10, "&": 11, "&.": 11,
	"==": 12, "!=": 12, "<=>": 12, "eq": 12, "ne": 12, "cmp": 12, "~~": 12,
	"<": 13, ">": 13, "<=": 13, ">=": 13, "lt": 13, "gt": 13, "le": 13, "ge": 13, "isa": 14,
	"<<": 16, ">>": 16, "+": 17, "-": 17, ".": 17, "*": 18, "/": 18, "%": 18, "x": 18, "=~": 19, "!~": 19,
	"**": 21, "++": 22, "--": 22,
}

var right = map[string]bool{"**": true, "?": true, "=": true}

// nonassoc are perlop's nonassociative infix operators, whose level another of its operators may not follow.
var nonassoc = map[string]bool{"..": true, "...": true, "<=>": true, "cmp": true, "~~": true, "isa": true}

// endsArgs are the tokens after a word that end its argument list before it takes one, RD's endsArgumentList.
var endsArgs = map[string]bool{
	",": true, "=>": true, "||": true, "&&": true, "//": true, "=": true, "?": true, ":": true,
	".": true, "==": true, "!=": true, "=~": true, "!~": true, "->": true, "..": true, "...": true,
	"|": true, "^": true, ">": true, ">=": true, ">>": true,
	"or": true, "and": true, "xor": true, "if": true, "unless": true, "while": true, "until": true,
	"for": true, "foreach": true, "eq": true, "ne": true, "cmp": true,
}

// prefixOps are the operators that begin a term, applied to the term after them.
var prefixOps = map[string]bool{"!": true, `\`: true, "-": true, "+": true, "~": true, "++": true, "--": true}

// dreader reads one default's tokens, pos to end.
type dreader struct {
	r        *reader
	pos, end int
}

func (d *dreader) tok(k int) lexer.Token { return d.r.f.stream.Raw[d.r.f.stream.Tokens[k].Index] }
func (d *dreader) txt(k int) string {
	t := d.tok(k)
	return string(d.r.src[t.Start:t.End])
}

// peek is the next token's text, "" at the end.
func (d *dreader) peek() string {
	if d.pos >= d.end {
		return ""
	}
	return d.txt(d.pos)
}

// close takes closer if it comes next.
func (d *dreader) close(closer string) {
	if d.peek() == closer {
		d.pos++
	}
}

// readDefault reads the default from token from, no further than to, the signature's end: its node, nil for none, and
// the token it stopped at, which RD then requires to be a `,` or `)` ending a parameter.
func (r *reader) readDefault(from, to int) (*dnode, int) {
	d := &dreader{r: r, pos: from, end: to}
	return d.expr(bpComma), d.pos
}

// expr is parseExpr: a term and the infix operators binding tighter than minBP.
func (d *dreader) expr(minBP int) *dnode {
	left := d.term()
	if left == nil {
		return nil
	}
	return d.infix(left, minBP)
}

func (d *dreader) infix(left *dnode, minBP int) *dnode {
	for d.pos < d.end {
		text := d.peek()
		switch {
		case text == "->" && bpPostfix > minBP:
			left = d.arrow(left)
			if left == nil {
				return nil
			}
			continue
		case (text == "[" || text == "{") && bpPostfix > minBP:
			// A number takes no subscript; RD refuses the rest from the number on.
			if left.kind == dTerm && len(left.kids) == 0 && left.text[0] >= '0' && left.text[0] <= '9' {
				return left
			}
			left = d.subscript(left, text, false)
			continue
		case text == "(" && bpPostfix > minBP:
			if !callsHere(left) {
				return left
			}
			left = d.subscript(left, "(", false)
			continue
		}
		bp, ok := infixBP[text]
		if !ok || bp <= minBP {
			return left
		}
		op := d.pos
		d.pos++
		switch text {
		case "++", "--":
			left = &dnode{kind: dUnary, text: text, from: left.from, to: d.pos, kids: []*dnode{left}}
			continue
		case "?":
			then := d.expr(0)
			if d.peek() == ":" {
				d.pos++
			}
			els := d.expr(bp - 1)
			left = &dnode{kind: dBinary, text: "?", from: left.from, to: d.pos, kids: []*dnode{left, then, els}}
			continue
		}
		rbp := bp
		if right[text] || bp == 5 {
			rbp = bp - 1
		}
		rhs := d.expr(rbp)
		if rhs == nil {
			left = &dnode{kind: dBinary, text: text, from: left.from, to: op + 1, kids: []*dnode{left}}
			continue
		}
		left = &dnode{kind: dBinary, text: text, from: left.from, to: rhs.to, kids: []*dnode{left, rhs}}
		// parseNonassoc: a second operator of a nonassoc level is refused, and RD recovers past it.
		if next, ok := infixBP[d.peek()]; nonassoc[text] && ok && next == bp {
			d.skipToStatementEnd()
			left = &dnode{kind: dUnknown, from: left.from, to: d.pos}
		}
	}
	return left
}

// arrow reads `->` and what it applies to: a subscript, an arrow call, or a method.
func (d *dreader) arrow(left *dnode) *dnode {
	d.pos++
	switch next := d.peek(); {
	case next == "[" || next == "{":
		return d.subscript(left, next, true)
	case next == "(":
		args := d.group()
		n := &dnode{kind: dBinary, text: "->", from: left.from, to: args.to, kids: []*dnode{left, args}, subscripted: true}
		return n
	case d.pos < d.end && d.tok(d.pos).Kind == lexer.Word:
		m := &dnode{kind: dTerm, text: next, from: d.pos, to: d.pos + 1}
		d.pos++
		if d.peek() == "(" {
			m = d.call(m)
		}
		return &dnode{kind: dBinary, text: "->", from: left.from, to: m.to, kids: []*dnode{left, m}}
	}
	rhs := d.expr(bpPostfix)
	if rhs == nil {
		return &dnode{kind: dBinary, text: "->", from: left.from, to: d.pos, kids: []*dnode{left}}
	}
	return &dnode{kind: dBinary, text: "->", from: left.from, to: rhs.to, kids: []*dnode{left, rhs}}
}

// subscript is parseSubscript: `[`, `{` or `(` after left, its expression, and its closer if one follows.
func (d *dreader) subscript(left *dnode, open string, arrow bool) *dnode {
	d.pos++
	n := &dnode{kind: dIndex, text: open, from: left.from, kids: []*dnode{left}}
	closer := map[string]string{"(": ")", "[": "]", "{": "}"}[open]
	if d.peek() != closer {
		if inner := d.expr(0); inner != nil {
			n.kids = append(n.kids, inner)
		}
	}
	d.close(closer)
	n.to = d.pos
	// perly.y's subscripted: an element, an arrow subscript, or a call after either, which a further `(` may call.
	switch {
	case open == "(":
		n.subscripted = left.subscripted
	case arrow:
		n.subscripted = true
	default:
		base := d.r.text0(left)
		n.subscripted = !(len(base) > 0 && (base[0] == '@' || base[0] == '%')) && !(left.kind == dTerm && len(left.text) == 1)
	}
	return n
}

// callsHere is RD's callsHere: whether a `(` after left is a call.
func callsHere(left *dnode) bool {
	switch {
	case left.subscripted, left.amp:
		return true
	case left.kind == dCall && len(left.kids) == 0 && !left.argParen && !left.paren:
		return true
	}
	return false
}

// group is parseParenList: `(` items `)`, the parens on the one item, or a List of none or several.
func (d *dreader) group() *dnode {
	open := d.pos
	d.pos++
	var items []*dnode
	for d.pos < d.end {
		text := d.peek()
		if text == ")" {
			d.pos++
			return finish(items, open, d.pos)
		}
		if (text == "," || text == "=>") && len(items) > 0 {
			d.pos++
			continue
		}
		if item := d.expr(bpComma); item != nil {
			items = append(items, item)
		}
		switch d.peek() {
		case ",", "=>":
			d.pos++
		case ")":
			d.pos++
			return finish(items, open, d.pos)
		default:
			return finish(items, open, d.pos)
		}
	}
	return finish(items, open, d.pos)
}

// finish is finishList: one item widened to the parens and marked, or a List.
func finish(items []*dnode, from, to int) *dnode {
	if len(items) == 1 {
		c := *items[0]
		c.from, c.to, c.paren = from, to, true
		return &c
	}
	return &dnode{kind: dList, text: "(", from: from, to: to, kids: items, paren: true}
}

// balanced reads a `[`…`]` or `{`…`}` constructor as one term, its insides as a list.
func (d *dreader) balanced(closer string) *dnode {
	from := d.pos
	d.pos++
	n := &dnode{kind: dList, text: d.txt(from), from: from}
	if d.peek() != closer {
		if inner := d.expr(0); inner != nil {
			n.kids = append(n.kids, inner)
		}
	}
	if d.peek() == closer {
		d.pos++
	}
	n.to = d.pos
	return n
}

// term is parseTerm over the forms a default takes; nil where no term begins.
func (d *dreader) term() *dnode {
	if d.pos >= d.end {
		return nil
	}
	k := d.pos
	t, text := d.tok(k), d.txt(k)
	leaf := func(kind dkind) *dnode {
		d.pos++
		return &dnode{kind: kind, text: text, from: k, to: k + 1}
	}
	switch t.Kind {
	case lexer.Number, lexer.Quote, lexer.Variable, lexer.Readline, lexer.Prototype:
		return leaf(dTerm)
	case lexer.FuncSigil:
		// `&g` is one term, the sub called through the ampersand; `&$code` applies it to a term.
		if k+1 < d.end && d.tok(k+1).Kind == lexer.Word && d.tok(k+1).Start == t.End {
			d.pos += 2
			return &dnode{kind: dTerm, text: "&" + d.txt(k+1), from: k, to: k + 2, amp: true}
		}
		return d.prefix(k, text)
	case lexer.DerefSigil:
		return d.prefix(k, text)
	case lexer.Word:
		return d.word()
	}
	switch text {
	case "(":
		return d.group()
	case "[":
		return d.balanced("]")
	case "{":
		return d.balanced("}")
	case "*":
		if k+1 < d.end && d.tok(k+1).Kind == lexer.Word && d.tok(k+1).Start == t.End {
			d.pos += 2
			return &dnode{kind: dTerm, text: "*" + d.txt(k+1), from: k, to: k + 2}
		}
	}
	if prefixOps[text] || text == "@" || text == "%" || text == "$" || text == "*" {
		return d.prefix(k, text)
	}
	return nil
}

// prefix applies the operator at k to the term after it.
func (d *dreader) prefix(k int, text string) *dnode {
	d.pos++
	operand := d.expr(bpUnary)
	if operand == nil {
		return &dnode{kind: dUnary, text: text, from: k, to: d.pos}
	}
	return &dnode{kind: dUnary, text: text, from: k, to: operand.to, kids: []*dnode{operand}}
}

// word is parseWordTerm.
func (d *dreader) word() *dnode {
	k := d.pos
	text := d.txt(k)
	d.pos++
	switch text {
	case "my", "our", "state", "local":
		if d.pos < d.end && d.tok(d.pos).Kind == lexer.Variable {
			v := &dnode{kind: dTerm, text: d.txt(d.pos), from: d.pos, to: d.pos + 1}
			d.pos++
			return &dnode{kind: dDecl, text: text, from: k, to: d.pos, kids: []*dnode{v}}
		}
	}
	n := &dnode{kind: dCall, text: text, from: k, to: d.pos}
	proto, declared := d.r.declaredProto(text)
	// A builtin's shape comes first, as RD's namedUnaryCall asks; failing one, a declared sub's prototype's.
	shape, builtin := d.r.keywordShape(text)
	if !builtin && declared && proto != "" {
		shape = parse.ShapeOf(proto)
	}
	if builtin && shape == parse.ShapeNiladic {
		return n
	}
	if d.peek() == "(" {
		return d.call(n)
	}
	if d.pos >= d.end || endsArgs[d.peek()] || d.tok(d.pos).Kind == lexer.CloseBracket {
		return n
	}
	minBP := bpListOp
	switch {
	case shape == parse.ShapeUnary && (builtin || declared):
		minBP = bpNamedUnary
	case builtin:
	case declared && shape == parse.ShapeNiladic:
		return n
	case !declared:
		// A bareword takes nothing. What the lexer read as a term after it, a `%` hash, a heredoc or a readline, is
		// an operator to perl, and RD refuses the reading (ambiguousSigil) and recovers to the statement's end.
		if t := d.tok(d.pos); t.Kind == lexer.HeredocOpen || t.Kind == lexer.Readline && d.peek() != "<=>" ||
			(t.Kind == lexer.Variable || t.Kind == lexer.Error) && d.r.src[t.Start] == '%' {
			d.skipToStatementEnd()
			return &dnode{kind: dUnknown, from: k, to: d.pos}
		}
		return n
	}
	if arg := d.expr(minBP); arg != nil {
		n.kids = append(n.kids, arg)
		n.to = arg.to
	}
	return n
}

// keywordShape is RD's keywordShape: the shape a word parses in as a builtin, and false when it is not one. A .tpm turns
// no feature on, so a word a feature gates is a builtin only spelled with `CORE::`; RD's ownParse words take none; and
// the read of CORE.tpm the shapes come from has none, as RD's coreShapes gives none while buildingCore.
func (r *reader) keywordShape(spelled string) (parse.Shape, bool) {
	name := strings.TrimPrefix(spelled, "CORE::")
	if r.building || ownParse[name] || gatedWords[name] && name == spelled {
		return 0, false
	}
	shape, ok := coreShapes()[name]
	return shape, ok
}

// gatedWords are the builtins a feature gates, and ownParse those whose CORE.tpm prototype does not say how they
// parse: RD's gatedWords and ownParse, by name.
var (
	gatedWords = map[string]bool{"fc": true, "evalbytes": true, "any": true, "all": true, "isa": true,
		"__CLASS__": true, "catch": true, "break": true, "__SUB__": true}
	ownParse = map[string]bool{"dump": true, "method": true}
)

// coreShapes is RD's deriveShapes over CORE.tpm read by this reader: a builtin with a prototype parses as a sub with
// it would (parse.ShapeOf), one with none as a named unary when `:unary` says so, and otherwise as a list operator.
func coreShapes() map[string]parse.Shape {
	coreOnce.Do(func() { coreShp = deriveCoreShapes() })
	return coreShp
}

var (
	coreOnce sync.Once
	coreShp  map[string]parse.Shape
)

func deriveCoreShapes() map[string]parse.Shape {
	src, ok := parse.DeclarationFile("CORE")
	if !ok {
		panic("tpm: CORE.tpm is not embedded")
	}
	f, err := readFactsAs(src, true)
	if err != nil {
		panic("tpm: CORE.tpm: " + err.Error())
	}
	core := f.Packages["CORE"]
	shapes := map[string]parse.Shape{}
	for name, sigs := range core.Signatures {
		shapes[name] = parse.ShapeList
		if sigs[0].Unary {
			shapes[name] = parse.ShapeUnary
		}
	}
	for name, proto := range core.Protos {
		if proto != "" {
			shapes[name] = parse.ShapeOf(proto)
		}
	}
	return shapes
}

// call reads a word's own parenthesised arguments.
func (d *dreader) call(n *dnode) *dnode {
	d.pos++
	if d.peek() != ")" {
		if arg := d.expr(0); arg != nil {
			n.kids = append(n.kids, arg)
		}
	}
	d.close(")")
	n.kind, n.argParen, n.to = dCall, true, d.pos
	return n
}

// text0 is a node's source.
func (r *reader) text0(n *dnode) string {
	if n.from == n.to {
		return ""
	}
	return string(r.src[r.tokStart(n.from):r.tokEnd(n.to-1)])
}

// notScalarLvalue is RD's: whether a `\$` slot refuses n. See the language above for the two ruled departures.
func (r *reader) notScalarLvalue(n *dnode) bool {
	switch n.kind {
	case dTerm:
		if len(n.kids) > 0 || n.text == "" {
			return false
		}
		t := n.text
		switch {
		case t[0] >= '0' && t[0] <= '9', t[0] == '.' && len(t) > 1 && t[1] >= '0' && t[1] <= '9',
			t[0] == '\'' || t[0] == '"', quoteOp(t, "q"), quoteOp(t, "qq"), quoteOp(t, "qw"):
			return true
		case t[0] == '&':
			return r.declaredNonLvalue(t[1:])
		case t[0] == '@' || t[0] == '%':
			return len(t) > 1
		}
	case dUnary:
		return n.text == "@" || n.text == "%" || n.text == "!"
	case dDecl:
		return len(n.kids) == 1 && n.kids[0].kind == dTerm && r.notScalarLvalue(n.kids[0])
	case dCall:
		return r.declaredNonLvalue(n.text)
	case dIndex:
		return n.text == "(" && n.kids[0].kind == dTerm && n.kids[0].amp && r.declaredNonLvalue(n.kids[0].text[1:])
	}
	return false
}

// operatorOnDeclaredCall reports whether n is an infix operator whose left operand is a bare call to a sub this file
// declared without :lvalue, `g || 1`: perl 5.42.0 refuses it in a `\$` slot ("must be scalar (not null operation)")
// and RD does not. The chart refuses it, a ruled departure, once the default has read to its end as RD's would.
func (r *reader) operatorOnDeclaredCall(n *dnode) bool {
	if n.kind != dBinary || n.text == "->" || n.text == "?" {
		return false
	}
	head := n.kids[0]
	for head.kind == dBinary && head.text != "->" && head.text != "?" && !head.paren {
		head = head.kids[0]
	}
	return head.kind == dCall && !head.paren && !head.argParen && len(head.kids) == 0 && r.declaredNonLvalue(head.text)
}

// skipToStatementEnd is RD's recovery after a refusal: past the first closer or `;` at its own depth, or the `}` that
// closes a bracket it opened. Taking the signature's `)` leaves the parameter followed by neither `,` nor `)`.
func (d *dreader) skipToStatementEnd() {
	depth, sawOpen := 0, false
	for ; d.pos < d.end; d.pos++ {
		t := d.tok(d.pos)
		switch c := d.r.src[t.Start]; t.Kind {
		case lexer.Operator:
			if t.End-t.Start == 1 && (c == '{' || c == '(' || c == '[') {
				depth++
				sawOpen = true
			}
		case lexer.CloseBracket:
			if depth == 0 {
				d.pos++
				return
			}
			depth--
			if depth == 0 && sawOpen && c == '}' {
				d.pos++
				return
			}
		case lexer.Semicolon:
			if depth == 0 {
				d.pos++
				return
			}
		}
	}
}
