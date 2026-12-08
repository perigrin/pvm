// ABOUTME: The .tpm token mapping: each typed-lexer token to the set of the tpm grammar's terminals that admit it.
// ABOUTME: Its own, not lex.Map's: it keeps every word, so `our IO::Handle $x` after `package IO::Handle` keeps its type.

package tpm

import (
	"slices"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// The grammar's terminals. SEMI is not named PERLY_SEMICOLON, so the recognizer's zero-width ; stays off.
var terminals = []string{
	"PACKAGE", "SUB", "MULTI", "OUR", // keywords, which also admit WORD
	"WORD", "VAR", "PROTO", "AMP", "OP",
	"SEMI", "COLON", "COMMA", "PIPE", "ASSIGN", "STAR", "BACKSLASH", "QUESTION",
	"LPAREN", "ATTRARGS", "RPAREN", "LBRACKET", "RBRACKET", "LBRACE", "RBRACE",
}

var keywords = map[string]string{"package": "PACKAGE", "sub": "SUB", "multi": "MULTI", "our": "OUR"}

var operators = map[string]string{
	":": "COLON", ",": "COMMA", "|": "PIPE", "=": "ASSIGN", "*": "STAR", `\`: "BACKSLASH", "?": "QUESTION",
	"(": "LPAREN", "[": "LBRACKET", "{": "LBRACE",
}

var closers = map[string]string{")": "RPAREN", "]": "RBRACKET", "}": "RBRACE"}

// classes names the terminals that admit raw[i], a significant token of src; none for a token outside the subset.
// A ( touching the word before it opens an attribute's arguments, as toke.c reads them (`:infix(ADD)`), and is
// also an ordinary (, as in a default's `select()`.
func classes(src []byte, raw []lexer.Token, i, prev int) []string {
	t := raw[i]
	text := string(src[t.Start:t.End])
	switch t.Kind {
	case lexer.Word:
		if k, ok := keywords[text]; ok {
			return []string{k, "WORD"}
		}
		return []string{"WORD"}
	case lexer.Variable:
		return []string{"VAR"}
	case lexer.Prototype:
		return []string{"PROTO"}
	case lexer.FuncSigil:
		return []string{"AMP"}
	case lexer.Semicolon:
		return []string{"SEMI"}
	case lexer.CloseBracket:
		return []string{closers[text]}
	case lexer.Quote, lexer.Number, lexer.DerefSigil:
		return []string{"OP"}
	case lexer.Operator:
		if text == "(" && prev >= 0 && raw[prev].Kind == lexer.Word && raw[prev].End == t.Start {
			return []string{"LPAREN", "ATTRARGS"}
		}
		if n, ok := operators[text]; ok {
			return []string{n}
		}
		return []string{"OP"}
	}
	return nil // an error, an unterminated construct, a heredoc, a readline or a format; a data section is trivia, skipped as perl skips it
}

// mapTokens is src's significant tokens as a lattice over g's terminal sets, and the stream it was built from.
func (g *tpmGrammar) mapTokens(src []byte) (*lex.Stream, *lex.Lattice[lex.None]) {
	raw := lexer.TokenizeTyped(src)
	s := &lex.Stream{Raw: raw}
	prev := -1
	for i, t := range raw {
		if lexer.IsTrivia(t.Kind) {
			continue
		}
		s.Tokens = append(s.Tokens, lex.Token{Index: i, TerminalSet: g.set(classes(src, raw, i, prev))})
		prev = i
	}
	return s, lex.Linear(s)
}

// set is the id of the terminal set of names, among those build made; 0 for none.
func (g *tpmGrammar) set(names []string) int {
	if len(names) == 0 {
		return 0
	}
	ids := make([]int, len(names))
	for i, n := range names {
		ids[i] = g.terminal[n]
	}
	slices.Sort(ids)
	for k, s := range g.tab.TerminalSets {
		if slices.Equal(s, ids) {
			return k
		}
	}
	panic("tpm: no terminal set for " + names[0]) // every set classes returns is made in build
}
