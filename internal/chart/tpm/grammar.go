// ABOUTME: The .tpm declarations grammar on the chart's engine: sub, multi sub, package and our, built with BuildTables, not Generate.
// ABOUTME: Read recognizes a whole file and builds its forest, or refuses it whole with the byte, line and token where it died.

// Package tpm reads .tpm declaration files on the chart's engine (M1a, decision §4.1 and §5.1): a grammar of its
// own, stated here as Go data, with its own token mapping (tokens.go). It needs no operator table, so it reads
// CORE.tpm before any table exists.
package tpm

import (
	"bytes"
	"fmt"
	"slices"
	"sync"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// rules is the grammar, its first rule's left-hand side the start symbol. Upper-case names are terminals (tokens.go).
var rules = []grammar.Rule{
	seq("file", "statement", grammar.Star),
	rule("statement", "package"),
	rule("statement", "sub"),
	rule("statement", "multi"),
	rule("statement", "our"),
	rule("package", "PACKAGE", "WORD", "SEMI"),
	rule("sub", "SUB", "WORD", "attrs", "typed", "SEMI"),
	rule("multi", "MULTI", "SUB", "WORD", "attrs", "typed", "SEMI"),
	rule("typed"), // `sub extends :export;`
	rule("typed", "signature", "type"),
	rule("our", "OUR", "type", "VAR", "attrs", "SEMI"),

	// Attributes: `:export`, `:prototype($;)`, `:infix(ADD)`. Arguments open with a ( touching the name (ATTRARGS).
	seq("attrs", "attr", grammar.Star),
	rule("attr", "COLON", "WORD"),
	rule("attr", "COLON", "WORD", "PROTO"),
	rule("attr", "COLON", "WORD", "ATTRARGS", "inner", "RPAREN"),

	// The signature: parameters, after an invocant where one is marked by its colon (`Str $class:`).
	rule("signature", "LPAREN", "params", "RPAREN"),
	rule("params"),
	rule("params", "paramlist"),
	rule("params", "param", "COLON"),
	rule("params", "param", "COLON", "paramlist"),
	rule("paramlist", "param"),
	rule("paramlist", "paramlist", "COMMA", "param"),
	rule("param", "ptype", "pvar", "attrs"), // List @lhs :bareword
	rule("param", "ptype", "pvar", "attrs", "ASSIGN", "default"),
	rule("ptype"), // multi sub select ($r, $w, $e, ...)
	rule("ptype", "type"),
	rule("pvar", "VAR"),                       // $x, @list, %h
	rule("pvar", "COLON", "VAR"),              // :$x, perl 5.44's named parameter
	rule("pvar", "AMP", "WORD"),               // Code &block
	rule("pvar", "STAR", "WORD"),              // Glob *fh
	rule("pvar", "BACKSLASH", "VAR"),          // Hash \%h
	rule("pvar", "BACKSLASH", "AMP", "WORD"),  // Code \&block
	rule("pvar", "BACKSLASH", "STAR", "WORD"), // Glob \*fh, which param refuses
	rule("pvar", "BACKSLASH", "LPAREN", "VAR", "RPAREN"),
	rule("pvar", "BACKSLASH", "LPAREN", "VAR", "ASSIGN", "default", "RPAREN"), // List[Str] \(@args = ($_))

	// A default is a balanced run of tokens, read no further than its one ?: (`exists($ENV{HOME}) ? ... : ...`);
	// defaults.go reads the run as the expression RD reads.
	rule("default", "items"),
	rule("default", "items", "QUESTION", "items", "COLON", "default"),
	seq("items", "item", grammar.Plus),
	rule("item", "atom"),
	rule("item", "group"),
	rule("atom", "WORD"),
	rule("atom", "VAR"),
	rule("atom", "OP"),
	rule("atom", "AMP"),
	rule("atom", "STAR"),
	rule("atom", "BACKSLASH"),
	rule("atom", "PIPE"),
	rule("atom", "ASSIGN"),
	rule("atom", "PROTO"),
	rule("group", "LPAREN", "inner", "RPAREN"),
	rule("group", "LBRACKET", "inner", "RBRACKET"),
	rule("group", "LBRACE", "inner", "RBRACE"),
	seq("inner", "piece", grammar.Star),
	rule("piece", "item"),
	rule("piece", "COMMA"),
	rule("piece", "COLON"),
	rule("piece", "QUESTION"),

	// Types: `Str|Undef`, `List[Str]`, `Hash[Str|CodeRef]`.
	rule("type", "typeatom"),
	rule("type", "type", "PIPE", "typeatom"),
	rule("typeatom", "WORD"),
	rule("typeatom", "WORD", "LBRACKET", "typelist", "RBRACKET"),
	rule("typelist", "type"),
	rule("typelist", "typelist", "COMMA", "type"),
}

func rule(lhs string, rhs ...string) grammar.Rule {
	r := grammar.Rule{LHS: lhs}
	for _, s := range rhs {
		r.RHS = append(r.RHS, grammar.Symbol{Kind: grammar.Name, Text: s})
	}
	return r
}

func seq(lhs, sym string, s grammar.Seq) grammar.Rule {
	r := rule(lhs, sym)
	r.Seq = s
	return r
}

// forms are the statement nonterminals, by the form each reads.
var forms = map[string]string{"package": "package", "sub": "sub", "multi": "multi sub", "our": "our"}

// tpmGrammar is the built grammar: its tables, terminal ids by name, and statement nonterminal ids by form.
type tpmGrammar struct {
	tab      *grammar.Tables
	terminal map[string]int
	form     map[int]string
}

var built = sync.OnceValues(build)

// build builds the tables with BuildTables and fills the terminal sets itself: Generate would refuse rules that
// cite no perly.y line (K9). The sets are one per terminal, a keyword with WORD, and an attached ( with ATTRARGS.
func build() (*tpmGrammar, error) {
	g := &grammar.Grammar{G1: rules}
	for _, t := range terminals {
		g.G0 = append(g.G0, grammar.Rule{LHS: t})
	}
	tab, err := grammar.BuildTables(g)
	if err != nil {
		return nil, err
	}
	tg := &tpmGrammar{tab: tab, terminal: map[string]int{}, form: map[int]string{}}
	for i, s := range tab.Symbols {
		if s.Terminal {
			tg.terminal[s.Name] = i
		} else if f, ok := forms[s.Name]; ok {
			tg.form[i] = f
		}
	}
	sets := [][]int{{}}
	for _, t := range terminals {
		id, ok := tg.terminal[t]
		if !ok {
			return nil, fmt.Errorf("tpm: terminal %s is in no rule", t)
		}
		sets = append(sets, []int{id})
	}
	for _, pair := range [][2]string{{"PACKAGE", "WORD"}, {"SUB", "WORD"}, {"MULTI", "WORD"}, {"OUR", "WORD"}, {"LPAREN", "ATTRARGS"}} {
		a, b := tg.terminal[pair[0]], tg.terminal[pair[1]]
		sets = append(sets, []int{min(a, b), max(a, b)})
	}
	return tg, tab.FillTerminalSets(sets)
}

// Statement is one statement of a file: its form (sub, multi sub, package or our), the name it declares, its
// bytes, and its node in the forest.
type Statement struct {
	Form, Name string
	Start, End int
	node       int32
}

// statement is the statement of form over tokens from to to of s. Its name is the word after its keywords, or an
// our's variable, the first variable after the keyword, since a type holds none.
func statement(src []byte, s *lex.Stream, form string, from, to int, node int32) Statement {
	tok := func(k int) lexer.Token { return s.Raw[s.Tokens[k].Index] }
	name := from + 1
	switch form {
	case "multi sub":
		name++
	case "our":
		for tok(name).Kind != lexer.Variable {
			name++
		}
	}
	n := tok(name)
	return Statement{Form: form, Name: string(src[n.Start:n.End]), Start: tok(from).Start, End: tok(to - 1).End, node: node}
}

// File is a recognized file: its statements in order, its forest, and the token stream the forest is over.
type File struct {
	Statements []Statement
	Forest     *forest.Forest
	stream     *lex.Stream
}

// Refusal is why a file is refused whole: the byte and line where recognition died, and why.
type Refusal struct {
	Byte, Line int
	Reason     string
}

func (r *Refusal) Error() string {
	return fmt.Sprintf("line %d (byte %d): %s", r.Line, r.Byte, r.Reason)
}

// Read recognizes src and builds its forest. A file outside the declarations subset, or cut off mid-statement, is
// refused whole with a *Refusal, and no statement of it is returned.
func Read(src []byte) (*File, error) {
	g, err := built()
	if err != nil {
		return nil, err
	}
	s, l := g.mapTokens(src)
	c, err := recognize.Recognize(recognize.New(g.tab, recognize.Options{}), l)
	if err != nil {
		return nil, err
	}
	if !c.Accepted() {
		// The last node with a set is where recognition died: the token leaving it is the one no rule admits there.
		at := 0
		for k, set := range c.Sets {
			if set != nil {
				at = k
			}
		}
		if at == len(s.Tokens) {
			return nil, refusal(src, len(src), "a statement is cut off at end of file")
		}
		t := s.Raw[s.Tokens[at].Index]
		return nil, refusal(src, t.Start, fmt.Sprintf("`%s` is outside the declarations subset", src[t.Start:t.End]))
	}
	f := forest.Build(g.tab, c, l)
	if f == nil {
		return nil, refusal(src, 0, "no forest was built")
	}
	file := &File{Forest: f, stream: s}
	// Each statement's node, once: its span is fixed by its keyword and its ;, so it has one node however its
	// insides divide.
	seen := map[int32]bool{}
	var walk func(n int32)
	walk = func(n int32) {
		if n == 0 || seen[n] {
			return
		}
		seen[n] = true
		nd := f.Nodes[n]
		if form, ok := g.form[int(nd.Sym)]; ok {
			file.Statements = append(file.Statements, statement(src, s, form, int(nd.From), int(nd.To), n))
			return
		}
		for a := nd.Alt; a != 0; a = f.Alts[a].Next {
			walk(f.Alts[a].Left)
			walk(f.Alts[a].Right)
		}
	}
	walk(f.Root)
	slices.SortFunc(file.Statements, func(a, b Statement) int { return a.Start - b.Start })
	return file, nil
}

func refusal(src []byte, at int, reason string) *Refusal {
	return &Refusal{Byte: at, Line: 1 + bytes.Count(src[:at], []byte("\n")), Reason: reason}
}
