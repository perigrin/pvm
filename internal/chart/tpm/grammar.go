// ABOUTME: The .tpm grammar: perly's committed rules, classes and precedence, plus the rules a declaration adds.
// ABOUTME: Read lexes typed Perl with lex.MapTyped, recognizes judged, builds and resolves the forest, and finds the statements.

// Package tpm reads .tpm declaration files on the chart's engine with perly's grammar extended with the declaration
// forms (M1a amendment, docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md, §2.1): every rule of
// grammar.Committed() and the rules and alternatives below, none of perly's edited. Perly's classes, levels, rule
// precedences and refused rules are the committed derivation's, through its loader (§2.2, row 2); the reader never
// calls the generator that derives them from CORE.tpm. Precedence is given explicitly, perly's, so a signature default groups as the
// same expression does in code, and the token mapping is lex.MapTyped's. The extended grammar's tables and judged
// recognizer are built by make chart-tables (EmbeddedFiles) and loaded at start-up (§2.3).
package tpm

import (
	"bytes"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// declarationRules are what a declaration adds to perly's grammar, `lhs: rhs` per line: alternatives of perly's
// nonterminals (optsigsubbody, bare_statement_sub_signature, barestmt, attr) and nonterminals of their own. Upper-case
// names are terminals, perly's but for KW_MULTI and WORD (declarationClasses).
const declarationRules = `
# A sub's declaration: its signature and return type where perly's sub has a body, and a multi sub's candidates.
optsigsubbody: signature type PERLY_SEMICOLON
bare_statement_sub_signature: KW_MULTI sigsub_or_method_named subname startsub subattrlist optsigsubbody

# A typed our, ` + "`our Hash[Str|Undef] %Config :export;`" + `.
barestmt: our_declaration
our_declaration: KW_MY type var pattrs PERLY_SEMICOLON

# An attribute's arguments naming an operator, ` + "`:tighter(<<)`" + `, or listing words and operators, ` + "`:export_ok(all, default)`" + `;
# a lone word is perly's ATTRLIST.
attr: ATTRLIST PERLY_PAREN_OPEN attrargs PERLY_PAREN_CLOSE
attrargs: opname
attrargs: attrarg PERLY_COMMA attrarglist
attrarglist: attrarg
attrarglist: attrarglist PERLY_COMMA attrarg
attrarg: WORD
attrarg: opname

# The signature: parameters, after an invocant where one is marked by its colon (` + "`Str $class:`" + `).
signature: PERLY_PAREN_OPEN params PERLY_PAREN_CLOSE
params:
params: paramlist
params: param PERLY_COLON
params: param PERLY_COLON paramlist
paramlist: param
paramlist: paramlist PERLY_COMMA param
param: ptype pvar pattrs
param: ptype pvar pattrs ASSIGNOP term
ptype:
ptype: type
var: PERLY_DOLLAR
var: PERLY_SNAIL
var: PERLY_PERCENT_SIGN
pvar: var
pvar: PERLY_COLON PERLY_DOLLAR
pvar: PERLY_AMPERSAND WORD
pvar: PERLY_STAR WORD
pvar: REFGEN var
pvar: REFGEN PERLY_AMPERSAND WORD
pvar: REFGEN PERLY_STAR WORD
pvar: REFGEN PERLY_PAREN_OPEN var PERLY_PAREN_CLOSE
pvar: REFGEN PERLY_PAREN_OPEN var ASSIGNOP term PERLY_PAREN_CLOSE
pattrs:
pattrs: pattrs COLONATTR attr

# Types: ` + "`Str|Undef`, `List[Str]`, `Hash[Str|CodeRef]`" + `.
type: typeatom
type: type BITOROP typeatom
typeatom: WORD
typeatom: WORD PERLY_BRACKET_OPEN typelist PERLY_BRACKET_CLOSE
typelist: type
typelist: typelist PERLY_COMMA type
`

// operatorTerminals are the terminals an operator spelled in an attribute's arguments reads as, `:equiv(==)`.
var operatorTerminals = []string{
	"ASSIGNOP", "PERLY_COMMA", "PERLY_EXCLAMATION_MARK", "PREINC", "POSTINC", "PREDEC", "POSTDEC", "CHEQOP", "NCEQOP",
	"CHRELOP", "NCRELOP", "SHIFTOP", "DOTDOT", "PERLY_AMPERSAND", "BITANDOP", "BITOROP", "OROR", "ANDAND", "DORDOR",
	"MATCHOP", "POWOP", "MULOP", "ADDOP", "PERLY_PLUS", "PERLY_MINUS", "PERLY_STAR", "PERLY_TILDE", "OROP", "ANDOP",
	"NOTOP", "REFGEN", "ARROW",
}

func ptr[T any](v T) *T { return &v }

// declarationClasses are the classes of the terminals the declarations add: KW_MULTI, multi before sub, and WORD,
// every word, which the added rules take for a type, a glob's or code parameter's name and an attribute's argument.
// A .tpm's attribute arguments are tokens, not text, so a quote may be one, `:hint('feature say')`.
var declarationClasses = []grammar.ClassDecl{
	{Terminal: "KW_MULTI", Key: grammar.TokenClass{Kind: ptr(lexer.Word), Text: ptr("multi"), Next: &grammar.Neighbour{Kind: lexer.Word, Text: "sub"}}},
	{Terminal: "WORD", Key: grammar.TokenClass{Kind: ptr(lexer.Word)}},
	{Terminal: "ATTRLIST", Key: grammar.TokenClass{Kind: ptr(lexer.Quote), Prev1: &grammar.Neighbour{Kind: lexer.Operator, Text: "("}}},
}

// addedRules parses declarationRules, and opname's one rule per operator terminal.
func addedRules() []grammar.Rule {
	var rs []grammar.Rule
	lines := strings.Split(declarationRules, "\n")
	for _, t := range operatorTerminals {
		lines = append(lines, "opname: "+t)
	}
	for _, l := range lines {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		lhs, rhs, _ := strings.Cut(l, ":")
		r := grammar.Rule{LHS: strings.TrimSpace(lhs)}
		for _, s := range strings.Fields(rhs) {
			r.RHS = append(r.RHS, grammar.Symbol{Kind: grammar.Name, Text: s})
		}
		rs = append(rs, r)
	}
	return rs
}

// tpmGrammar is the built grammar: the extended grammar, its tables, its precedence, and the judged recognizer, which
// mu guards, since a recognizer is not safe for concurrent use.
type tpmGrammar struct {
	g    *grammar.Grammar
	tab  *grammar.Tables
	prec *prectab.Precedence
	rec  *recognize.Recognizer
	mu   sync.Mutex
	// perly is how many of g's rules are perly's, its first ones.
	perly int
}

// built is the extended grammar at start-up (startup), once per process.
var built = sync.OnceValues(startup)

// startup is the extended grammar loaded from what make chart-tables embedded (amendment §2.3), over perly's rules
// with the embedded copy of the committed derivation (§2.2, row 3): it builds nothing from either grammar.
func startup() (*tpmGrammar, error) {
	tables, err := grammar.Embedded(grammar.EmbeddedTPMTablesFile)
	if err != nil {
		return nil, err
	}
	judged, err := grammar.Embedded(grammar.EmbeddedTPMJudgedFile)
	if err != nil {
		return nil, err
	}
	return load(tables, judged)
}

// load is the extended grammar over perly's rules with the committed derivation, its tables and its judged
// recognizer's derivation loaded from tables and judged, the embedded files' data: nothing is built from either
// grammar. A truncated or corrupt file is an error, and the grammar is never built in its place (§2.2, "Recovery").
func load(tables, judged []byte) (*tpmGrammar, error) {
	d, err := grammar.CommittedDerivation()
	if err != nil {
		return nil, err
	}
	perly, _, err := d.Grammar()
	if err != nil {
		return nil, err
	}
	tab, err := grammar.DecodeTables(grammar.EmbeddedTPMTablesFile, tables)
	if err != nil {
		return nil, err
	}
	p, err := recognize.DecodeJudged(tab, grammar.EmbeddedTPMJudgedFile, judged)
	if err != nil {
		return nil, err
	}
	rec, err := recognize.NewJudged(tab, p, recognize.Options{})
	if err != nil {
		return nil, err
	}
	return &tpmGrammar{g: extend(perly), tab: tab, prec: p, rec: rec, perly: len(perly.G1)}, nil
}

// EmbeddedFiles is the extended grammar built with the derivation d as start-up loads it (amendment §2.3): its tables
// and its judged recognizer's derivation, which make chart-tables writes beside perly's, and the facts it reads from the
// .tpm files in declarations.
func EmbeddedFiles(d *grammar.Derivation, declarations fs.FS) ([]grammar.TableFile, error) {
	g, err := buildWith(d)
	if err != nil {
		return nil, err
	}
	tables, err := grammar.EncodeTables(g.tab)
	if err != nil {
		return nil, err
	}
	judged, err := recognize.EncodeJudged(g.rec)
	if err != nil {
		return nil, err
	}
	facts, err := shippedFile(g, declarations)
	if err != nil {
		return nil, err
	}
	return []grammar.TableFile{{Name: grammar.EmbeddedTPMTablesFile, Data: tables}, {Name: grammar.EmbeddedTPMJudgedFile, Data: judged}, facts}, nil
}

// extend is perly's grammar with the declarations' rules, terminals and classes added.
func extend(perly *grammar.Grammar) *grammar.Grammar {
	g := *perly
	g.G1 = append(slices.Clone(perly.G1), addedRules()...)
	g.G0 = append(slices.Clone(perly.G0), grammar.Rule{LHS: "KW_MULTI"}, grammar.Rule{LHS: "WORD"})
	g.Classes = append(slices.Clone(perly.Classes), declarationClasses...)
	return &g
}

// buildWith builds the extended grammar over perly's rules with the derivation d's classes, levels, rule
// precedences and refused rules, in place of the committed ones.
func buildWith(d *grammar.Derivation) (*tpmGrammar, error) {
	perly, _, err := d.Grammar()
	if err != nil {
		return nil, err
	}
	return build(perly)
}

// build builds the extended grammar over perly beneath Generate, which refuses rules citing no perly.y line:
// BuildTables, the refusals but that one, the classes, the token table and the terminal sets, then perly's
// precedence over the extended tables, given explicitly with each perly rule's %prec (an added rule has none and
// takes its last terminal's level, bison's default), and a judged recognizer, which refuses a grammar
// prectab.Feasible refuses.
func build(perly *grammar.Grammar) (*tpmGrammar, error) {
	g := extend(perly)
	tab, err := grammar.BuildTables(g)
	if err != nil {
		return nil, err
	}
	if err := grammar.RefuseUncited(g, tab); err != nil {
		return nil, err
	}
	classes, err := g.ResolveClasses(tab)
	if err != nil {
		return nil, err
	}
	if tab.Tokens, err = grammar.CompileTokens(classes); err != nil {
		return nil, err
	}
	if err := tab.FillTerminalSets(tab.Tokens.Sets); err != nil {
		return nil, err
	}
	rulePrec := make([]string, len(g.G1))
	for r, rule := range g.G1 {
		rulePrec[r] = rule.Prec
	}
	p, err := prectab.NewPrecedence(tab, g.Levels, rulePrec, g.Refused)
	if err != nil {
		return nil, err
	}
	rec, err := recognize.NewJudged(tab, p, recognize.Options{})
	if err != nil {
		return nil, err
	}
	return &tpmGrammar{g: g, tab: tab, prec: p, rec: rec, perly: len(perly.G1)}, nil
}

// Grammar is the extended grammar Read parses with and its tables, the grammar's rules in the tables' rule order.
func Grammar() (*grammar.Grammar, *grammar.Tables, error) {
	g, err := built()
	if err != nil {
		return nil, nil, err
	}
	return g.g, g.tab, nil
}

// sym is the name of tab's symbol id.
func (g *tpmGrammar) sym(id int) string { return g.tab.Symbols[id].Name }

// Statement is one top-level statement of a file: its form (sub, multi sub, package, our, or other for any other
// statement, which the fact reader refuses), the name it declares, its bytes, and its derivation. Readings is how many
// readings it has that differ in more than the terminals its sub's name and its attributes read as (key); the fact
// reader reads one with exactly one.
type Statement struct {
	Form, Name string
	Start, End int
	Readings   int
	tree       *forest.Tree
}

// File is a recognized file: its statements in order, its forest, and the token stream the forest is over.
type File struct {
	Statements []Statement
	Forest     *forest.Forest
	stream     *lex.Stream
}

// Refusal is why a file is refused whole: the byte and line where it was refused, and why.
type Refusal struct {
	Byte, Line int
	Reason     string
}

func (r *Refusal) Error() string {
	return fmt.Sprintf("line %d (byte %d): %s", r.Line, r.Byte, r.Reason)
}

// Read recognizes src and builds its forest, as forest.ParseWith reads a .pl file: lexer.TokenizeTyped, lex.MapTyped,
// forest.Narrow, the judged recognizer, forest.Build and forest.Resolve, with no imports in scope. A file the extended
// grammar does not derive, or cut off mid-statement, is refused whole with a *Refusal, and no statement of it is
// returned. Read refuses no statement for its form: that is the fact reader's (ReadFacts).
func Read(src []byte) (*File, error) {
	g, err := built()
	if err != nil {
		return nil, err
	}
	return g.read(src)
}

// read is Read over g.
func (g *tpmGrammar) read(src []byte) (*File, error) {
	s, _ := lex.MapTyped(src, lexer.TokenizeTyped(src), g.tab.Tokens)
	l := forest.Narrow(g.tab, s, src, forest.Scope{})
	g.mu.Lock()
	c, err := recognize.Recognize(g.rec, l)
	g.mu.Unlock()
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
		if at >= len(s.Tokens) {
			return nil, refusal(src, len(src), "a statement is cut off at end of file")
		}
		t := s.Raw[s.Tokens[at].Index]
		return nil, refusal(src, t.Start, fmt.Sprintf("no rule of the .tpm grammar takes `%s` here", src[t.Start:t.End]))
	}
	f := forest.Build(g.tab, c, l)
	if f == nil {
		return nil, refusal(src, 0, "no forest was built")
	}
	if at := forest.Resolve(g.tab, f, s, src, forest.Scope{}, nil); at >= 0 {
		return nil, refusal(src, at, "no reading is left once scope decides its words")
	}
	file := &File{Forest: f, stream: s}
	// key reads an attribute only as its span, so its arguments' readings are one: the statements are enumerated on a
	// copy where they are a leaf, or the terminals an operator argument reads as multiply past readingsLimit.
	p := f.Copy()
	for i, nd := range p.Nodes {
		if nd.Sym >= 0 && g.sym(int(nd.Sym)) == "attrargs" {
			p.Nodes[i].Alt = 0
		}
	}
	for _, n := range g.statements(p) {
		file.Statements = append(file.Statements, g.statement(src, s, p, n))
	}
	slices.SortFunc(file.Statements, func(a, b Statement) int { return a.Start - b.Start })
	return file, nil
}

// statements are f's top-level fullstmt nodes, each once: a statement nested in a default's block is not one.
func (g *tpmGrammar) statements(f *forest.Forest) []int32 {
	var out []int32
	seen := map[int32]bool{}
	var walk func(n int32)
	walk = func(n int32) {
		if n == 0 || seen[n] {
			return
		}
		seen[n] = true
		nd := f.Nodes[n]
		if nd.Sym >= 0 && g.sym(int(nd.Sym)) == "fullstmt" {
			out = append(out, n)
			return
		}
		for a := nd.Alt; a != 0; a = f.Alts[a].Next {
			walk(f.Alts[a].Left)
			walk(f.Alts[a].Right)
		}
	}
	walk(f.Root)
	return out
}

// readingsLimit bounds the readings counted of one statement: more than one is an error however many there are.
const readingsLimit = 8

// statement is the statement at fullstmt node n: its derivations, counted up to readingsLimit as those that differ in
// more than the sub's name's terminal, and its form and name read from the first.
func (g *tpmGrammar) statement(src []byte, s *lex.Stream, f *forest.Forest, n int32) Statement {
	nd := f.Nodes[n]
	tok := func(k int) lexer.Token { return s.Raw[s.Tokens[k].Index] }
	trees, cut := f.Derivations(n, readingsLimit)
	// toke.c reads a ( as an attribute's arguments only where it touches the attribute's word (`:export(…)`); the
	// token mapping keeps no spacing, so a reading taking a spaced ( for arguments is not perl's.
	touching := slices.DeleteFunc(slices.Clone(trees), func(t *forest.Tree) bool { return !g.argsTouch(t, tok) })
	if len(touching) > 0 {
		trees = touching
	}
	st := Statement{Form: "other", Start: tok(int(nd.From)).Start, End: tok(int(nd.To) - 1).End, tree: trees[0]}
	var keys []string
	for _, t := range trees {
		if k := g.key(t); !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	st.Readings = len(keys)
	if cut {
		st.Readings = readingsLimit
	}
	text := func(k int) string { t := tok(k); return string(src[t.Start:t.End]) }
	// fullstmt: barestmt, barestmt: one statement nonterminal.
	t := st.tree.Kids[0]
	if g.sym(t.Sym) != "barestmt" {
		return st // a labelled statement
	}
	t = t.Kids[0]
	switch g.sym(t.Sym) {
	case "bare_statement_package_declaration":
		st.Form, st.Name = "package", text(t.From+1)
	case "our_declaration":
		if text(t.From) == "our" {
			st.Form, st.Name = "our", text(t.Kids[2].From)
		}
	case "bare_statement_sub_signature":
		k := t.From
		if text(k) == "multi" {
			k++
		}
		if text(k) == "sub" && g.sym(t.Kids[len(t.Kids)-1].Kids[0].Sym) != "sigsubbody" {
			st.Form, st.Name = "sub", text(k+1)
			if k > t.From {
				st.Form = "multi sub"
			}
		}
	}
	return st
}

// argsTouch reports whether every attribute of t that takes arguments in parentheses has its ( touching its word.
func (g *tpmGrammar) argsTouch(t *forest.Tree, tok func(int) lexer.Token) bool {
	if g.sym(t.Sym) == "attr" && len(t.Kids) > 1 && g.sym(t.Kids[1].Sym) == "PERLY_PAREN_OPEN" && tok(t.From).End != tok(t.From+1).Start {
		return false
	}
	for _, k := range t.Kids {
		if !g.argsTouch(k, tok) {
			return false
		}
	}
	return true
}

// key is t's derivation as text, every symbol and span, but a sub's name, declared or after `&`, and an attribute only
// as their spans: perly reads a sub's name BAREWORD or PRIVATEREF, which code leaves to scope too, and an attribute's
// argument by the terminals its spelling may read as (`*` PERLY_STAR or MULOP, `or` ATTRLIST or OROP); the fact reader
// reads each by its text, which is the same either way.
func (g *tpmGrammar) key(t *forest.Tree) string {
	var b strings.Builder
	var write func(t *forest.Tree)
	write = func(t *forest.Tree) {
		name := g.sym(t.Sym)
		fmt.Fprintf(&b, "%s[%d,%d", name, t.From, t.To)
		if name != "subname" && name != "attr" && !(name == "indirob" && len(t.Kids) == 1 && slices.Contains([]string{"BAREWORD", "PRIVATEREF"}, g.sym(t.Kids[0].Sym))) {
			for _, k := range t.Kids {
				b.WriteByte(' ')
				write(k)
			}
		}
		b.WriteByte(']')
	}
	write(t)
	return b.String()
}

func refusal(src []byte, at int, reason string) *Refusal {
	return &Refusal{Byte: at, Line: 1 + bytes.Count(src[:at], []byte("\n")), Reason: reason}
}
