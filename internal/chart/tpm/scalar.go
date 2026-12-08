// ABOUTME: The fact reader's check-time refusal of a `\$` parameter's default, read over the default's perly term.
// ABOUTME: RD's notScalarLvalue over the forest node the grammar read, with perigrin's two ruled departures.

package tpm

import (
	"tamarou.com/pvm/internal/chart/forest"
)

// The grammar reads a default as perly's `term`, judged with perly's precedence, so where a default ends and how it
// groups are recognition's. What is left is perl's check-time refusal (amendment R25): perl holds an argument in a
// `\$` prototype slot to a scalar lvalue when it compiles the call, after parsing. The fact reader holds a `\$`
// parameter's default to RD's notScalarLvalue, which refuses: a literal, parenthesised or not; a whole array or
// hash; `@`, `%` or `!` applied to a term; `my @a` or `my %h`; a call to a sub this file declared before here without
// :lvalue (declaredNonLvalue), by its name or through `&`. Every other node, a group of several, an index, an
// operator, is accepted, as RD's is.
//
// Two departures, both perigrin's rulings, "List: chart matches perl (Recommended)", 2026-12-08:
//   - declaredNonLvalue exempts no builtin's name, so after `sub abs;` a `\$` default of `abs` is refused, as perl
//     5.42.0 does ("must be scalar (not abs)") and RD does not.
//   - An infix operator whose left operand is a bare call to such a sub, `g || 1`, is refused, as perl 5.42.0 does
//     ("must be scalar (not null operation)") and RD does not (operatorOnDeclaredCall).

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

// dnode is one node of a default as RD's Node: its kind, its text (the term, the word called, the operator), whether
// parens wrap it (paren) or follow its word (argParen), whether it is a call through `&` (amp), and its children.
type dnode struct {
	kind            dkind
	text            string
	paren, argParen bool
	amp             bool
	kids            []*dnode
}

// calls are the terminals that name a call to their word: a builtin's or a sub's.
var calls = map[string]bool{"FUNC0SUB": true, "UNIOPSUB": true, "LSTOPSUB": true, "FUNC0": true, "FUNC0OP": true,
	"FUNC1": true, "FUNC": true, "UNIOP": true, "LSTOP": true, "BLKLSTOP": true, "LOOPEX": true, "KW_REQUIRE": true,
	"NOAMP": true, "METHCALL0": true, "METHCALL": true, "BAREWORD": true, "PRIVATEREF": true, "NOTOP": true}

// casts are the cast terminals, a sigil applied to a term (`@$r`, `%{...}`), by the sigil.
var casts = map[string]string{"CAST_SNAIL": "@", "CAST_PERCENT_SIGN": "%", "CAST_DOLLAR": "$", "CAST_DOLSHARP": "$#"}

// dnode reads t, a default's term, as RD's Node for the same expression.
func (r *reader) dnode(t *forest.Tree) *dnode {
	sym := r.sym(t)
	if len(t.Kids) == 0 {
		text := r.text(t)
		switch {
		case text != "" && (text[0] == '"' || text[0] == '\'' || quoteOp(text, "q") || quoteOp(text, "qq") || quoteOp(text, "qw")):
			// A string, though an interpolating one maps to FUNC: RD's Node is the literal term.
			return &dnode{kind: dTerm, text: text}
		case calls[sym]:
			return &dnode{kind: dCall, text: r.text(t)}
		case sym == "PERLY_AMPERSAND":
			return &dnode{kind: dUnknown}
		}
		return &dnode{kind: dTerm, text: r.text(t)}
	}
	kids := t.Kids
	first, last := r.sym(kids[0]), r.sym(kids[len(kids)-1])
	switch {
	case len(kids) == 1 && sym == "amper" && first == "PRIVATEREF":
		return &dnode{kind: dCall, text: r.text(kids[0])}
	case len(kids) == 1:
		return r.dnode(kids[0])
	case sym == "myattrterm" || first == "KW_LOCAL":
		return &dnode{kind: dDecl, text: r.text(kids[0]), kids: []*dnode{r.dnode(kids[len(kids)-1])}}
	case sym == "amper": // & and the name, `&g`
		return &dnode{kind: dTerm, text: r.text(t), amp: true}
	case casts[first] != "":
		return &dnode{kind: dUnary, text: casts[first], kids: []*dnode{r.dnode(kids[1])}}
	case sym == "term" && first == "PERLY_PAREN_OPEN" && len(kids) == 2:
		return &dnode{kind: dList, paren: true}
	case sym == "term" && first == "PERLY_PAREN_OPEN" && last == "PERLY_PAREN_CLOSE" && len(kids) == 3:
		// One item, with or without a trailing comma, is that item in parens; none or several is a List.
		items := r.all(kids[1], "term")
		if len(items) != 1 {
			return &dnode{kind: dList, paren: true}
		}
		n := r.dnode(items[0])
		n.paren = true
		return n
	case first == "amper": // a call through & or by name, with its parens
		n := r.dnode(kids[0])
		if n.kind == dCall {
			n.argParen = true
			if len(kids) == 4 {
				n.kids = append(n.kids, r.dnode(kids[2]))
			}
			return n
		}
		return &dnode{kind: dIndex, text: "(", kids: []*dnode{n}}
	case calls[first]: // a word and its operands or parens
		n := &dnode{kind: dCall, text: r.text(kids[0])}
		for _, k := range kids[1:] {
			switch r.sym(k) {
			case "PERLY_PAREN_OPEN":
				n.argParen = true
			case "PERLY_PAREN_CLOSE", "startanonsub":
			default:
				if k.From < k.To {
					n.kids = append(n.kids, r.dnode(k))
				}
			}
		}
		return n
	case sym == "termunop" || sym == "term" && first == "REFGEN":
		op, operand := kids[0], kids[1]
		if r.sym(op) == "term" {
			op, operand = kids[1], kids[0]
		}
		return &dnode{kind: dUnary, text: r.text(op), kids: []*dnode{r.dnode(operand)}}
	case sym == "subscripted" || sym == "sliceme" || sym == "kvslice" || sym == "gelem":
		for _, k := range kids {
			if s := r.sym(k); s == "PERLY_BRACKET_OPEN" || s == "PERLY_BRACE_OPEN" || s == "PERLY_PAREN_OPEN" {
				return &dnode{kind: dIndex, text: r.text(k), kids: []*dnode{r.dnode(kids[0])}}
			}
		}
	case len(kids) >= 3 && (first == "term" || first == "expr" || first == "relopchain" || first == "eqopchain"):
		// An infix operator, `?:` and `->` among them: the operator is the token after the left operand.
		return &dnode{kind: dBinary, text: r.text(kids[1]), kids: []*dnode{r.dnode(kids[0]), r.dnode(kids[len(kids)-1])}}
	}
	return &dnode{kind: dUnknown, text: r.text(t)}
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
// and RD does not. The chart refuses it, a ruled departure.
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
