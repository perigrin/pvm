// ABOUTME: Derives the operator classes and the precedence levels from CORE.tpm's operators (M1a §5.3), beside perly.go's.
// ABOUTME: A terminal comes from an operator's class, fixity, associativity and chaining, or a by-name binding in perly.go.

package grammar

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/lexer"
)

// COREOp is one operator CORE.tpm declares, as plain data: tpm reads CORE.tpm and imports this package, so the caller
// hands the operators over. Fixity is "infix", "prefix", "postfix", "named" (an operator whose only CORE.tpm fact is its
// relation, goto's `:equiv(=)`), or a shape level's "unary", "listop" or "term". Class and Assoc are what the operator
// states itself (R7), not its level's.
type COREOp struct {
	Name, Fixity, Class, Assoc string
}

// CORELevel is one level of CORE.tpm's precedence order, tightest first, as tpm.Levels derives it, with the
// associativity its operators state.
type CORELevel struct {
	Ops   []COREOp
	Assoc string
}

// COREBuiltin is one sub CORE.tpm declares, as plain data: its call's shape ("niladic", "unary", "list" or "block", as
// parse.Shape names it) and whether every signature of it takes the aliased block `Code \&block` first.
type COREBuiltin struct {
	Name, Shape string
	BlockFirst  bool
}

// Binding names the CORE.tpm operator a perly.y terminal stands for where that terminal differs from its level-mates
// only in the op perl builds, which no class, associativity or chaining tells apart.
type Binding struct {
	Terminal, Fixity, Name string
}

// Anchor places precedence tokens CORE.tpm does not declare by a CORE.tpm operator named by fixity and name: Side
// "with" adds Levels[0]'s tokens to the operator's level, "tighter" and "looser" put Levels, loosest first, between the
// operator's level and the next level on that side. A name "" names the shape level of that fixity.
type Anchor struct {
	Fixity, Name, Side string
	Levels             []Level
}

// classTerminals are the terminals of the RFC 0001 classes, each a level's: a chaining class's second is the terminal
// of an operator stating nonassoc on its level (M1a isa amendment §2.2). ORDERING and ISA name levels a chaining class
// already has, so they have no terminal of their own.
var classTerminals = map[string][2]string{
	"LOGICAL_OR_LOW": {"OROP"}, "LOGICAL_AND_LOW": {"ANDOP"}, "COMMA": {"PERLY_COMMA"}, "ASSIGN": {"ASSIGNOP"},
	"RANGE": {"DOTDOT"}, "LOGICAL_OR": {"OROR"}, "LOGICAL_AND": {"ANDAND"}, "BITOR": {"BITOROP"}, "BITAND": {"BITANDOP"},
	"EQUALITY": {"CHEQOP", "NCEQOP"}, "RELATION": {"CHRELOP", "NCRELOP"}, "SHIFT": {"SHIFTOP"}, "ADD": {"ADDOP"},
	"MUL": {"MULOP"}, "MATCHRE": {"MATCHOP"}, "POW": {"POWOP"},
}

// unclassedTerminals are the terminals of a prefix or postfix operator, which states no class, by its fixity and its
// level's associativity: perly.y's PREINC and POSTINC at the nonassoc level, and NOTOP at the right one. The other
// right level's prefix operators are each bound by name (boundTerminals). A prefix operator at the named-unary level
// is a named unary, UNIOP (toke.c's FTST, toke.c:261).
var unclassedTerminals = map[[2]string]string{
	{"prefix", "nonassoc"}: "PREINC", {"postfix", "nonassoc"}: "POSTINC", {"prefix", "right"}: "NOTOP",
}

// perlyAssoc is a CORE.tpm associativity as perly.y declares it: a chaining level is %left (perly.y:166-167).
func perlyAssoc(assoc string) string {
	switch assoc {
	case "chained", "chain_na", "":
		return "left"
	}
	return assoc
}

// DeriveCORE is the operator classes and the precedence levels, loosest first, that CORE.tpm's levels derive, with
// perly.go's bindings and anchors. It refuses an infix operator with no class, an operator whose class, fixity and
// associativity derive no terminal, a binding naming an operator CORE.tpm does not declare and an anchor naming one, by
// name: no terminal and no level is guessed.
func DeriveCORE(levels []CORELevel) ([]ClassDecl, []Level, error) {
	return deriveCORE(levels, boundTerminals, undeclaredPrecedence)
}

// DerivedOp is one CORE.tpm operator's derivation: its terminal, its token class, and the index of its level in
// CORE.tpm's order, tightest first.
type DerivedOp struct {
	Op       COREOp
	Terminal string
	Class    TokenClass
	Level    int
}

// DeriveOperators is each infix, prefix and postfix operator's derivation, in CORE.tpm's order, refusing as DeriveCORE.
// A named operator is the grammar's (goto, dump) and a shape level's member a builtin, so neither derives a class.
func DeriveOperators(levels []CORELevel) ([]DerivedOp, error) {
	return deriveOperators(levels, boundTerminals)
}

func deriveOperators(levels []CORELevel, bindings []Binding) ([]DerivedOp, error) {
	var errs []error
	for _, b := range bindings {
		if b.Fixity != "sub" && !declared(levels, b.Fixity, b.Name) { // a sub's binding is deriveBuiltins'
			errs = append(errs, fmt.Errorf("%s is bound to %s %s, which CORE.tpm does not declare", b.Terminal, b.Fixity, b.Name))
		}
	}
	var out []DerivedOp
	for i, l := range levels {
		family := "" // the class of the operator stating a chaining level's associativity
		for _, op := range l.Ops {
			if op.Assoc == l.Assoc && op.Class != "" {
				family = op.Class
			}
		}
		for _, op := range l.Ops {
			if op.Fixity != "infix" && op.Fixity != "prefix" && op.Fixity != "postfix" {
				continue
			}
			t, err := terminalOf(op, l, family, bindings)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			c, err := operatorClass(op)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			out = append(out, DerivedOp{op, t, c, i})
		}
	}
	return out, errors.Join(errs...)
}

// declared is whether levels hold an operator of fixity named name, any of that fixity for "".
func declared(levels []CORELevel, fixity, name string) bool {
	return slices.ContainsFunc(levels, func(l CORELevel) bool {
		return slices.ContainsFunc(l.Ops, func(op COREOp) bool { return op.Fixity == fixity && (name == "" || op.Name == name) })
	})
}

func deriveCORE(levels []CORELevel, bindings []Binding, anchors []Anchor) ([]ClassDecl, []Level, error) {
	ops, err := deriveOperators(levels, bindings)
	errs := []error{err}
	for _, a := range anchors {
		if !declared(levels, a.Fixity, a.Name) {
			errs = append(errs, fmt.Errorf("%s is anchored %s %s, which CORE.tpm does not declare", anchorTokens(a), a.Side, strings.TrimSpace(a.Fixity+" "+a.Name)))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, nil, err
	}
	var classes []ClassDecl
	terminals := make([][]string, len(levels)) // each level's terminals, tightest first
	for _, d := range ops {
		classes = append(classes, ClassDecl{d.Terminal, d.Class})
		if !slices.Contains(terminals[d.Level], d.Terminal) {
			terminals[d.Level] = append(terminals[d.Level], d.Terminal)
		}
	}
	for i, l := range levels {
		for _, op := range l.Ops {
			for _, p := range plugopLevels {
				if op.Class != "" && op.Class == p.class && !slices.Contains(terminals[i], p.terminal) {
					terminals[i] = append(terminals[i], p.terminal) // a library operator of the class reads at its level
				}
			}
		}
	}

	// at is whether a names an operator of l.
	at := func(a Anchor, l CORELevel) bool {
		return slices.ContainsFunc(l.Ops, func(op COREOp) bool { return op.Fixity == a.Fixity && (a.Name == "" || op.Name == a.Name) })
	}
	var out []Level
	for i := len(levels) - 1; i >= 0; i-- {
		l := levels[i]
		for _, a := range anchors {
			if a.Side == "looser" && at(a, l) {
				out = append(out, a.Levels...)
			}
		}
		tokens := slices.Clone(terminals[i])
		for _, a := range anchors {
			if a.Side == "with" && at(a, l) {
				for _, t := range a.Levels[0].Tokens {
					if !slices.Contains(tokens, t) {
						tokens = append(tokens, t)
					}
				}
			}
		}
		if len(tokens) > 0 { // a shape level no token stands for, the term level, orders the others and is no level of perly.y's
			out = append(out, Level{Assoc: perlyAssoc(l.Assoc), Tokens: tokens, Cite: "CORE.tpm"})
		}
		for _, a := range anchors {
			if a.Side == "tighter" && at(a, l) {
				out = append(out, a.Levels...)
			}
		}
	}
	for i := range out {
		out[i].N = i + 1
	}
	return classes, out, nil
}

// anchorTokens are an anchor's tokens, for an error.
func anchorTokens(a Anchor) string {
	var ts []string
	for _, l := range a.Levels {
		ts = append(ts, l.Tokens...)
	}
	return strings.Join(ts, " ")
}

// terminalOf is op's terminal at level l: a binding's, else its class's, the non-chaining one where op states nonassoc on
// a level that chains, else its fixity's at l.
func terminalOf(op COREOp, l CORELevel, family string, bindings []Binding) (string, error) {
	label := op.Name
	if op.Fixity != "infix" {
		label = op.Fixity + " " + op.Name
	}
	for _, b := range bindings {
		if b.Fixity == op.Fixity && b.Name == op.Name {
			return b.Terminal, nil
		}
	}
	if op.Fixity == "infix" {
		if op.Class == "" {
			return "", fmt.Errorf("%s states no class, from which its terminal derives", label)
		}
		if op.Assoc == "nonassoc" && (l.Assoc == "chained" || l.Assoc == "chain_na") {
			if t := classTerminals[family][1]; t != "" {
				return t, nil
			}
			return "", fmt.Errorf("%s states nonassoc on a %s level whose class %s has no non-chaining terminal", label, l.Assoc, family)
		}
		if t := classTerminals[op.Class][0]; t != "" {
			return t, nil
		}
		return "", fmt.Errorf("%s: class %s derives no terminal", label, op.Class)
	}
	if slices.ContainsFunc(l.Ops, func(o COREOp) bool { return o.Fixity == "unary" }) && op.Fixity == "prefix" {
		return "UNIOP", nil
	}
	if t := unclassedTerminals[[2]string{op.Fixity, l.Assoc}]; t != "" {
		return t, nil
	}
	return "", fmt.Errorf("%s states no class, and a %s operator at a %s level derives no terminal", label, op.Fixity, l.Assoc)
}

// operatorClass is the token class op's spelling is lexed to: the kind the lexer gives it where it stands, its text, and
// what its fixity says of its neighbours. A postfix operator completes a term; a prefix word before ( is a named
// operator's call (toke.c's FUN1), so its class leaves that out.
func operatorClass(op COREOp) (TokenClass, error) {
	var src string
	at := 0
	switch op.Fixity {
	case "infix":
		src, at = "$a "+op.Name+" $b", 1
	case "prefix":
		src = op.Name + " $b"
	case "postfix":
		src, at = "$a"+op.Name+";", 1
	}
	var sig []lexer.Token
	for _, t := range lexer.Tokenize([]byte(src)) {
		if t.Kind != lexer.Whitespace {
			sig = append(sig, t)
		}
	}
	if len(sig) <= at || src[sig[at].Start:sig[at].End] != op.Name {
		return TokenClass{}, fmt.Errorf("%s %s is not lexed to one token of its spelling", op.Fixity, op.Name)
	}
	kind, text := sig[at].Kind, op.Name
	c := TokenClass{Kind: &kind, Text: &text}
	switch {
	case op.Fixity == "postfix":
		c.Completes = true
	case op.Fixity == "prefix" && kind == lexer.Word:
		c.NotNext = nextNotParen
	}
	return c, nil
}

// builtinListed is whether d is one of perlyClasses' builtin lists, a builtin terminal's class for one word, which
// GenerateCORE derives in place of the list.
func builtinListed(d ClassDecl) bool {
	k := d.Key
	return k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && (d.Terminal == "FUNC" || slices.Contains(builtinTerminals, d.Terminal))
}

// deriveBuiltins is the builtin classes of CORE.tpm's subs. A sub's shape gives its terminal: FUNC0 for a niladic one,
// UNIOP for a unary one, LSTOP for a list one, or BLKLSTOP for one taking a block first (toke.c's BLKLOP), and FUNC1 or
// FUNC where the ( the token model gives after its name follows (sort's ( included). A sub bound by name takes its
// bound terminal alone. A word another class reads (a keyword, an operator) is no builtin, unless every such class is
// limited to a next token, which the builtin's classes then leave out (continue's {). A prefix word operator before (
// is a named operator's call, toke.c's FUN1 (not). A binding naming a sub CORE.tpm does not declare is refused.
func deriveBuiltins(builtins []COREBuiltin, ops []DerivedOp, others []ClassDecl, bindings []Binding) ([]ClassDecl, error) {
	var errs []error
	bound := map[string]string{}
	for _, b := range bindings {
		if b.Fixity != "sub" {
			continue
		}
		if !slices.ContainsFunc(builtins, func(s COREBuiltin) bool { return s.Name == b.Name }) {
			errs = append(errs, fmt.Errorf("%s is bound to sub %s, which CORE.tpm does not declare", b.Terminal, b.Name))
		}
		bound[b.Name] = b.Terminal
	}
	var out []ClassDecl
	word := func(terminal, name string, c TokenClass) {
		c.Kind, c.Text = ptr(lexer.Word), ptr(name)
		out = append(out, ClassDecl{terminal, c})
	}
	parenAfter := func(name string) Neighbour {
		return ClassOf(TokenView{Kind: lexer.Operator, Text: "("}, Neighbour{Kind: lexer.Word, Text: name})
	}
	for _, d := range ops {
		if d.Op.Fixity == "prefix" && *d.Class.Kind == lexer.Word {
			p := parenAfter(d.Op.Name)
			word("FUNC1", d.Op.Name, TokenClass{Next: &p})
		}
	}
	for _, b := range builtins {
		var notNext []Neighbour
		read := false
		for _, d := range others {
			if d.Key.Text == nil || *d.Key.Text != b.Name {
				continue
			}
			if d.Key.Next == nil {
				read = true
				break
			}
			notNext = append(notNext, *d.Key.Next)
		}
		if read {
			continue
		}
		niladic := b.Shape == "niladic"
		if t, ok := bound[b.Name]; ok {
			word(t, b.Name, TokenClass{NotNext: notNext, Completes: niladic})
			continue
		}
		p := parenAfter(b.Name)
		alone := slices.Concat([]Neighbour{p}, notNext)
		switch {
		case niladic:
			word("FUNC0", b.Name, TokenClass{NotNext: notNext, Completes: true})
		case b.Shape == "unary":
			word("UNIOP", b.Name, TokenClass{NotNext: alone})
			word("FUNC1", b.Name, TokenClass{Next: &p, NotNext: notNext})
		case b.Shape == "list" && b.BlockFirst:
			word("BLKLSTOP", b.Name, TokenClass{NotNext: alone})
			word("FUNC", b.Name, TokenClass{Next: &p, NotNext: notNext})
		case b.Shape == "list":
			word("LSTOP", b.Name, TokenClass{NotNext: alone})
			word("FUNC", b.Name, TokenClass{Next: &p, NotNext: notNext})
		default:
			errs = append(errs, fmt.Errorf("sub %s: a %s shape derives no builtin class", b.Name, b.Shape))
		}
	}
	return out, errors.Join(errs...)
}

// GenerateCORE is the grammar Committed returns with its operator classes, its builtin classes and its precedence
// derived from CORE.tpm's levels and subs (DeriveCORE, deriveBuiltins) in place of perlyOperatorClasses, perlyClasses'
// builtin lists and perlyPrecedence, and the same reference list.
func GenerateCORE(levels []CORELevel, builtins []COREBuiltin) (*Grammar, []Entry, error) {
	ops, prec, err := DeriveCORE(levels)
	if err != nil {
		return nil, nil, err
	}
	derived, err := DeriveOperators(levels)
	if err != nil {
		return nil, nil, err
	}
	others := slices.Concat(slices.DeleteFunc(slices.Clone(perlyBaseClasses), builtinListed), ops)
	classes, err := deriveBuiltins(builtins, derived, others, boundTerminals)
	if err != nil {
		return nil, nil, err
	}
	return grammarWith(finishClasses(slices.Concat(others, classes)), prec)
}

// BoundTerminals are perly.go's terminals bound by name to a CORE.tpm operator.
func BoundTerminals() []Binding { return slices.Clone(boundTerminals) }

// UndeclaredPrecedence are perly.go's precedence tokens CORE.tpm does not declare, each with its anchor.
func UndeclaredPrecedence() []Anchor { return slices.Clone(undeclaredPrecedence) }
