// ABOUTME: The chart's .tpm fact reader: each statement's one reading in the tpm forest, read into a package's facts.
// ABOUTME: Signatures, prototypes, syntax, variables, exports and operators.

package tpm

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// Operator is one operator a .tpm declares, `sub + :infix(ADD) (Num $x, Num $y) Num;`: its spelling, fixity
// ("infix", "prefix" or "postfix"), class and signature, multi for a `multi sub` candidate, and the operators its
// :tighter, :looser and :equiv name with its :assoc (RFC 0001, "Precedence is a relation between operators"). A named
// operator's stated relations, goto's `:equiv(=)`, are an Operator of fixity "named".
type Operator struct {
	Name, Fixity, Class    string
	Sig                    types.Signature
	Multi                  bool
	Tighter, Looser, Equiv []string
	Assoc                  string
}

// Syntax is a keyword or sub prefix a .tpm declares: `:sublike(PREFIX)`, `:keyword(PIECES)`, `:statement(PIECES)`.
type Syntax struct {
	Prefix, Statement bool
	Pieces            []string
}

// Package is what a .tpm declares in one package. Signatures are by sub name, one per candidate in the order declared;
// Protos are every sub's prototype in parentheses, "" for none; Variables are the typed `our`s by name with sigil.
type Package struct {
	Signatures           map[string][]types.Signature
	Protos               map[string]string
	Variables            map[string]types.Param
	Exports, Defaults    []string
	Tags                 map[string][]string
	Syntax               map[string]Syntax
	Operators, Relations []Operator
	// Hints are the hint calls the package's import makes on its caller's compiling scope, from `:hint(...)`.
	Hints []Hint
	// SetsNoHint is whether its import is marked `:hint(none)`: loading it, its import and its unimport set no hint.
	SetsNoHint bool
	// FailureUndef are the subs a candidate of which returns `Maybe[T]`: T, or an Undef the sub gives only when it
	// fails. Its Signatures carry T|Undef; this is what tells that Undef from normal use's.
	FailureUndef map[string]bool
	// Uncounted are the subs a parameter of which is written `Maybe[T]`: an array or a hash there is refused rather
	// than taken as its count, as perl refuses `defined(@a)`. Its type is Undef|T.
	Uncounted map[string]bool
	// ExtraArgs are the subs marked `:extra_args`: perl compiles a call of one with more arguments than it takes.
	ExtraArgs map[string]bool
	// Elements is what the elements of the list a sub gives are, from `:elements(...)`, one of elementKinds.
	Elements map[string]string
	// Guards is what a true return of a sub proves of its argument, from `:guard(...)`, one of guardKinds.
	Guards map[string]string
	// Writes is the slots a sub writes, from the parameters `:writes(...)` names: empty for `:writes(none)`, and no entry
	// where the file does not say.
	Writes map[string][]int
	// Tainted is where a sub gives what comes from outside the program, from `:tainted(...)`: the slots of the parameters
	// that hold it afterwards, TaintedResult or TaintedList.
	Tainted map[string][]int
	// MayExit are the subs marked `:may_exit`: a call of one may end the program, or leave the caller's code for good, as
	// its arguments say. It is no type, and what follows the call is reached.
	MayExit map[string]bool
	// Fills are the subs marked `:fills_package`: a call of one may give subs to the package that an argument names, or to
	// the caller's.
	Fills map[string]bool
	// Strong are the subs marked `:strong`: each parses as itself whatever sub of its name there is.
	Strong map[string]bool
}

// What a sub gives back that comes from outside, in Package.Tainted: its result, or its result in list context alone.
const (
	TaintedResult = -1
	TaintedList   = -2
)

// Hint is one hint call an import makes on its caller's compiling scope (design §5.2a): Pragma (feature, strict or
// warnings) imported (On) or unimported with Args as the call names them (nil for none), selected by the use list's
// Flag ("" for any use that calls import). `:hint(feature signatures)`, `:hint(no strict refs)`, `:hint(-async =>
// feature try)`.
type Hint struct {
	Flag, Pragma string
	On           bool
	Args         []string
}

// Pragmas are the modules whose import sets hints the loader tags: perl 5.42.0 keeps feature's and strict's in $^H
// and %^H, and warnings' in ${^WARNING_BITS}.
var Pragmas = map[string]bool{"feature": true, "strict": true, "warnings": true}

// UntaggedPragmas are perl 5.42.0's other core pragmas whose import sets hints ($^H or %^H): a :hint may name one, and
// the loader makes it a gap, since it tags none of their hints.
var UntaggedPragmas = map[string]bool{"utf8": true, "integer": true, "bytes": true, "locale": true, "re": true,
	"overloading": true, "open": true, "sort": true, "less": true, "filetest": true, "vmsish": true}

// readHint reads one `:hint(...)` attribute's arguments: a quoted string written as a use line's module and list,
// `'no strict refs'`, `'-async => feature try'`, or words separated by commas, `feature, say`.
func readHint(args string) (Hint, error) {
	var h Hint
	if n := len(args); n >= 2 && (args[0] == '\'' || args[0] == '"') && args[n-1] == args[0] {
		args = args[1 : n-1]
	}
	args = strings.ReplaceAll(args, ",", " ")
	if flag, rest, ok := strings.Cut(args, "=>"); ok {
		h.Flag, args = strings.TrimSpace(flag), rest
		if n := len(h.Flag); n >= 2 && (h.Flag[0] == '\'' || h.Flag[0] == '"') && h.Flag[n-1] == h.Flag[0] {
			h.Flag = h.Flag[1 : n-1]
		}
		if h.Flag == "" {
			return h, errors.New(":hint's => follows no flag")
		}
	}
	words := strings.Fields(args)
	h.On = true
	if len(words) > 0 && words[0] == "no" {
		h.On, words = false, words[1:]
	}
	if len(words) == 0 {
		return h, errors.New(":hint names no pragma")
	}
	if !Pragmas[words[0]] && !UntaggedPragmas[words[0]] {
		return h, fmt.Errorf(":hint names %s, which is no hint pragma", words[0])
	}
	h.Pragma = words[0]
	for _, w := range words[1:] {
		if n := len(w); n >= 2 && (w[0] == '\'' || w[0] == '"') && w[n-1] == w[0] {
			w = w[1 : n-1]
		}
		if strings.ContainsAny(w, "'\"()[]{}") {
			return h, fmt.Errorf(":hint's %s is no word; write the list's words bare", w)
		}
		h.Args = append(h.Args, w)
	}
	return h, nil
}

// Facts are a .tpm's facts by package, "main" holding what precedes any `package`, with the file's errors and
// warnings. An error drops the fact it is about; a warning drops nothing.
type Facts struct {
	Packages         map[string]*Package
	Errors, Warnings []error
}

// ReadFacts reads src's facts from its forest. A file Read refuses yields that refusal and no facts, and so does a
// file holding a statement that is no declaration: a .tpm holds sub, multi sub, package and our (M1a amendment §2.1),
// and the grammar, perly's extended, recognizes any statement.
func ReadFacts(src []byte) (*Facts, error) {
	g, err := built()
	if err != nil {
		return nil, err
	}
	return g.readFacts(src)
}

// readFacts is ReadFacts over g.
func (g *tpmGrammar) readFacts(src []byte) (*Facts, error) {
	f, err := g.read(src)
	if err != nil {
		return nil, err
	}
	for _, st := range f.Statements {
		if st.Form == "other" {
			text, _, _ := strings.Cut(string(src[st.Start:st.End]), "\n")
			return nil, refusal(src, st.Start, fmt.Sprintf("`%s` is no declaration; a .tpm holds sub, multi sub, package and our", text))
		}
	}
	r := &reader{src: src, f: f, g: g, facts: &Facts{Packages: map[string]*Package{}}, pkg: "main"}
	for _, st := range f.Statements {
		if st.Readings != 1 {
			r.errorf("line %d: %s %s: the statement reads %d ways; a .tpm statement reads one", r.line(st.Start), st.Form, st.Name, st.Readings)
			continue
		}
		r.statement(st, st.tree.Kids[0].Kids[0])
	}
	for _, name := range slices.Sorted(maps.Keys(r.facts.Packages)) {
		r.finish(r.facts.Packages[name], r.state[name])
	}
	return r.facts, nil
}

// reader reads one file's statements, in order, into facts.
type reader struct {
	src   []byte
	f     *File
	g     *tpmGrammar
	facts *Facts
	pkg   string
	state map[string]*pkgState
}

// pkgState is what readDeclaration keeps while reading, per package: which names are plain subs and which multis,
// which are in error, and each exported name's first mark.
type pkgState struct {
	plain, multi, inError map[string]bool
	firstMark             map[string]*mark
	// lvalue is every sub declared so far, to whether it is :lvalue.
	lvalue map[string]bool
}

type mark struct {
	ok, bare, differs bool
	tags              []string
	typeText          string
}

func (r *reader) errorf(format string, a ...any) {
	r.facts.Errors = append(r.facts.Errors, fmt.Errorf(format, a...))
}

// touchesWord reports whether a word begins right where token k ends, with no space between.
func (r *reader) touchesWord(k int) bool {
	if k+1 >= len(r.f.stream.Tokens) {
		return false
	}
	next := r.f.stream.Raw[r.f.stream.Tokens[k+1].Index]
	return next.Kind == lexer.Word && next.Start == r.tokEnd(k)
}

func (r *reader) line(at int) int { return 1 + bytes.Count(r.src[:at], []byte("\n")) }

// current is the package statements now declare into, made on first use.
func (r *reader) current() (*Package, *pkgState) {
	p := r.facts.Packages[r.pkg]
	if p == nil {
		p = &Package{Protos: map[string]string{}}
		r.facts.Packages[r.pkg] = p
		if r.state == nil {
			r.state = map[string]*pkgState{}
		}
		r.state[r.pkg] = &pkgState{plain: map[string]bool{}, multi: map[string]bool{}, inError: map[string]bool{}, firstMark: map[string]*mark{}, lvalue: map[string]bool{}}
	}
	return p, r.state[r.pkg]
}

// sym is t's symbol's name.
func (r *reader) sym(t *forest.Tree) string { return r.g.sym(t.Sym) }

// tokStart and tokEnd are the bytes token k of the stream starts and ends at.
func (r *reader) tokStart(k int) int { return r.f.stream.Raw[r.f.stream.Tokens[k].Index].Start }
func (r *reader) tokEnd(k int) int   { return r.f.stream.Raw[r.f.stream.Tokens[k].Index].End }

// text is t's source, from its first token to its last; "" for an empty one.
func (r *reader) text(t *forest.Tree) string {
	if t.From == t.To {
		return ""
	}
	return string(r.src[r.tokStart(t.From):r.tokEnd(t.To-1)])
}

// kid is t's last child of symbol name, nil for none.
func (r *reader) kid(t *forest.Tree, name string) *forest.Tree {
	for _, k := range slices.Backward(t.Kids) {
		if r.sym(k) == name {
			return k
		}
	}
	return nil
}

// list flattens a left-recursive list, `attrs ::= attrs attr`, into its items of symbol item.
func (r *reader) list(t *forest.Tree, item string) []*forest.Tree {
	var out []*forest.Tree
	if t == nil {
		return nil
	}
	for _, k := range t.Kids {
		switch r.sym(k) {
		case r.sym(t):
			out = append(out, r.list(k, item)...)
		case item:
			out = append(out, k)
		}
	}
	return out
}

// attr is one attribute as written: its name and its arguments, the raw text to the closing paren, as perl takes it.
type attr struct {
	name, args string
	hasArgs    bool
}

func (a attr) String() string {
	if a.hasArgs {
		return ":" + a.name + "(" + a.args + ")"
	}
	return ":" + a.name
}

// all is every node of symbol name in t, outermost first and in order, none inside another.
func (r *reader) all(t *forest.Tree, name string) []*forest.Tree {
	if t == nil {
		return nil
	}
	if r.sym(t) == name {
		return []*forest.Tree{t}
	}
	var out []*forest.Tree
	for _, k := range t.Kids {
		out = append(out, r.all(k, name)...)
	}
	return out
}

// attrs are the attributes in t, a sub's subattrlist or a parameter's or our's pattrs: perly's attr, a name with no
// argument, a :prototype's or a :context's one Prototype token, or arguments in parentheses, taken as written.
func (r *reader) attrs(t *forest.Tree) []attr {
	var out []attr
	for _, a := range r.all(t, "attr") {
		at := attr{name: r.text(a.Kids[0])}
		switch n := len(a.Kids); {
		case n == 2: // :prototype($;)
			at.args, at.hasArgs = strings.TrimSuffix(strings.TrimPrefix(r.text(a.Kids[1]), "("), ")"), true
		case n >= 3: // :infix(ADD), :export_ok(all, default), :lvalue()
			at.args, at.hasArgs = string(r.src[r.tokEnd(a.Kids[1].From):r.tokStart(a.Kids[n-1].From)]), true
		}
		out = append(out, at)
	}
	return out
}

func attrNamed(attrs []attr, name string) (attr, bool) {
	i := slices.IndexFunc(attrs, func(a attr) bool { return a.name == name })
	if i < 0 {
		return attr{}, false
	}
	return attrs[i], true
}

// subAttrs are the attributes a .tpm's sub may carry: perl's own (measured on 5.42.0, the CODE attributes a named sub
// takes) and the declaration language's.
var subAttrs = map[string]bool{
	"lvalue": true, "method": true, "prototype": true,
	"export": true, "export_ok": true, "unary": true, "listop": true, "context": true,
	"infix": true, "prefix": true, "postfix": true,
	"tighter": true, "looser": true, "equiv": true, "assoc": true,
	"keyword": true, "statement": true, "sublike": true, "hint": true, "extra_args": true, "strong": true,
	"elements": true, "guard": true, "writes": true, "tainted": true, "may_exit": true, "fills_package": true,
}

// guardKinds are what `:guard(...)` may say a true return proves of the sub's one argument: that it is a blessed
// reference, a reference, or a Boolean.
var guardKinds = map[string]bool{"object": true, "ref": true, "bool": true}

// elementKinds are what `:elements(...)` may say: the elements of the first argument, those of the list, what the block
// gives for each, or keys.
var elementKinds = map[string]bool{"container": true, "list": true, "result": true, "keys": true}

// arity is how many operands each fixity takes.
var arity = map[string]int{"infix": 2, "prefix": 1, "postfix": 1}

// assocs are the associativities `:assoc(...)` may state, perlop's.
var assocs = map[string]bool{"left": true, "right": true, "nonassoc": true, "chained": true, "chain_na": true}

// syntaxPieces are the XS::Parse::Keyword pieces a declared keyword may take.
var syntaxPieces = map[string]bool{"TERMEXPR": true, "BLOCK": true, "ANONSUB": true}

func (r *reader) statement(st Statement, t *forest.Tree) {
	switch st.Form {
	case "package":
		r.pkg = st.Name
		r.current()
	case "sub", "multi sub":
		r.sub(st, t)
	case "our":
		r.our(st, t)
	}
}

func (r *reader) sub(st Statement, t *forest.Tree) {
	p, ps := r.current()
	name, multi := st.Name, st.Form == "multi sub"
	attrs := r.attrs(r.kid(t, "subattrlist"))
	for _, a := range attrs {
		if !subAttrs[a.name] {
			r.errorf("sub %s: unknown attribute %s", name, a)
		}
	}
	// Declared from here on, as perl enters a sub into scope after its head: a default below may call it.
	defer func() { _, ps.lvalue[name] = attrNamed(attrs, "lvalue") }()
	var fixities []attr
	for _, a := range attrs {
		if _, ok := arity[a.name]; ok {
			fixities = append(fixities, a)
		}
	}
	var sig *types.Signature
	failureUndef, uncounted := false, false
	// typed is the declaration's body, `signature type ;`, where it has a signature.
	typed := r.kid(t, "optsigsubbody")
	hasSig := r.kid(typed, "signature") != nil
	if as := r.all(r.kid(t, "subattrlist"), "attr"); hasSig && len(as) > 0 {
		// A ( touching an attribute's name is that attribute's arguments to perl (toke.c reads `:x(...)` so), never a
		// signature: reading it as one would state types perl never sees (`sub f :x(Int $y) Int;`).
		if last := as[len(as)-1]; len(last.Kids) == 1 && r.tokEnd(last.To-1) == r.tokStart(typed.From) {
			r.errorf("sub %s: the signature's ( touches :%s, so perl reads it as that attribute's arguments", name, r.text(last.Kids[0]))
			return
		}
	}
	if hasSig {
		s, err := r.signature(name, attrs, len(fixities) > 0, typed)
		if err != nil {
			// A statement whose signature is in error states nothing.
			r.errorf("sub %s: %w", name, err)
			return
		}
		sig = &s
		failureUndef = r.failureOnly(r.kid(typed, "type"))
		uncounted = r.maybeParam(typed)
	}
	r.exportMark(p, ps, "sub", name, attrs, "", multi)
	for _, a := range attrs {
		if a.name != "hint" {
			continue
		}
		none := strings.Trim(strings.TrimSpace(a.args), `'"`) == "none"
		var h Hint
		var err error
		if !none {
			h, err = readHint(a.args)
		}
		if err == nil && name != "import" {
			err = errors.New(":hint marks only import")
		}
		if err != nil {
			r.errorf("sub %s: %w", name, err)
			continue
		}
		if none {
			p.SetsNoHint = true
		} else {
			p.Hints = append(p.Hints, h)
		}
	}
	if p.SetsNoHint && len(p.Hints) > 0 {
		r.errorf("sub %s: :hint(none) stands beside another :hint", name)
		p.SetsNoHint = false
	}
	syntax, isSyntax := Syntax{}, false
	for _, a := range attrs {
		if s, ok := readSyntax(a); ok {
			syntax, isSyntax = s, true
		}
	}
	if len(fixities) > 0 {
		var s types.Signature
		if sig != nil {
			s = *sig
		}
		op, err := operatorOf(name, fixities, s)
		if err == nil {
			op.Multi = multi
			err = relations(attrs, &op)
		}
		if err != nil {
			r.errorf("sub %s: %w", name, err)
			return
		}
		p.Operators = append(p.Operators, op)
		return
	}
	rel := Operator{Name: name, Fixity: "named"}
	err := relations(attrs, &rel)
	if err == nil && (rel.Tighter != nil || rel.Looser != nil || rel.Equiv != nil || rel.Assoc != "") {
		p.Relations = append(p.Relations, rel)
	}
	// :unary and :listop state how a no-prototype builtin's operands parse and :context is no attribute, so with no
	// signature after them they say nothing; the first error in a statement is its only.
	if err == nil && !hasSig {
		if _, ok := attrNamed(attrs, "unary"); ok {
			err = errors.New(":unary needs a typed signature stating its operand")
		} else if _, ok := attrNamed(attrs, "listop"); ok {
			err = errors.New(":listop needs a typed signature stating its parameters")
		} else if _, ok := attrNamed(attrs, "context"); ok {
			err = errors.New(":context is no attribute; a candidate's return type says which context selects it")
		}
	}
	if err != nil {
		// An error drops the signature the statement would derive; its prototype and export mark stand.
		r.errorf("sub %s: %w", name, err)
		ps.inError[name] = true
	}
	if isSyntax {
		if p.Syntax == nil {
			p.Syntax = map[string]Syntax{}
		}
		p.Syntax[name] = syntax
	} else {
		proto := ""
		if a, ok := attrNamed(attrs, "prototype"); ok {
			proto = "(" + a.args + ")"
		}
		p.Protos[name] = proto
	}
	if _, ok := attrNamed(attrs, "extra_args"); ok {
		if p.ExtraArgs == nil {
			p.ExtraArgs = map[string]bool{}
		}
		p.ExtraArgs[name] = true
	}
	if a, ok := attrNamed(attrs, "elements"); ok {
		if !elementKinds[a.args] {
			r.errorf("sub %s: :elements(%s) is none of container, list, result and keys", name, a.args)
			return
		}
		if p.Elements == nil {
			p.Elements = map[string]string{}
		}
		p.Elements[name] = a.args
	}
	if a, ok := attrNamed(attrs, "guard"); ok {
		if !guardKinds[a.args] {
			r.errorf("sub %s: :guard(%s) is none of object, ref and bool", name, a.args)
			return
		}
		if p.Guards == nil {
			p.Guards = map[string]string{}
		}
		p.Guards[name] = a.args
	}
	for _, mark := range []struct {
		name string
		in   *map[string][]int
	}{{"writes", &p.Writes}, {"tainted", &p.Tainted}} {
		a, ok := attrNamed(attrs, mark.name)
		if !ok {
			continue
		}
		slots := []int{}
		for _, param := range strings.Split(a.args, ",") {
			if param = strings.TrimSpace(param); mark.name == "writes" && a.args == "none" {
				break
			}
			i := -1
			if sig != nil {
				i = slices.IndexFunc(sig.Params, func(q types.Param) bool { return q.Name == param })
			}
			switch {
			case i >= 0:
			case mark.name == "tainted" && param == "result":
				i = TaintedResult
			case mark.name == "tainted" && param == "list":
				i = TaintedList
			default:
				r.errorf("sub %s: :%s(%s) names no parameter %q", name, mark.name, a.args, param)
				return
			}
			slots = append(slots, i)
		}
		if *mark.in == nil {
			*mark.in = map[string][]int{}
		}
		(*mark.in)[name] = slots
	}
	if _, ok := attrNamed(attrs, "may_exit"); ok {
		if sig != nil && sig.Returns == types.None {
			r.errorf("sub %s: :may_exit on a sub that gives None, which never comes back", name)
			return
		}
		if p.MayExit == nil {
			p.MayExit = map[string]bool{}
		}
		p.MayExit[name] = true
	}
	if _, ok := attrNamed(attrs, "fills_package"); ok {
		if p.Fills == nil {
			p.Fills = map[string]bool{}
		}
		p.Fills[name] = true
	}
	if _, ok := attrNamed(attrs, "strong"); ok {
		if p.Strong == nil {
			p.Strong = map[string]bool{}
		}
		p.Strong[name] = true
	}
	if sig == nil {
		return
	}
	if multi {
		ps.multi[name] = true
	} else {
		ps.plain[name] = true
	}
	if p.Signatures == nil {
		p.Signatures = map[string][]types.Signature{}
	}
	p.Signatures[name] = append(p.Signatures[name], *sig)
	if failureUndef {
		if p.FailureUndef == nil {
			p.FailureUndef = map[string]bool{}
		}
		p.FailureUndef[name] = true
	}
	if uncounted {
		if p.Uncounted == nil {
			p.Uncounted = map[string]bool{}
		}
		p.Uncounted[name] = true
	}
}

// maybeParam reports whether a parameter of typed's signature has its type written `Maybe[T]`.
func (r *reader) maybeParam(typed *forest.Tree) bool {
	params := r.kid(r.kid(typed, "signature"), "params")
	if params == nil {
		return false
	}
	var list []*forest.Tree
	for _, k := range params.Kids {
		switch r.sym(k) {
		case "param":
			list = append(list, k)
		case "paramlist":
			list = append(list, r.list(k, "param")...)
		}
	}
	for _, pt := range list {
		if t := r.kid(pt, "ptype"); t != nil && len(t.Kids) > 0 && r.failureOnly(t.Kids[0]) {
			return true
		}
	}
	return false
}

// failureOnly reports whether t, a type, is written `Maybe[T]`: one type atom, Maybe.
func (r *reader) failureOnly(t *forest.Tree) bool {
	atoms := r.list(t, "typeatom")
	return len(atoms) == 1 && r.text(atoms[0].Kids[0]) == "Maybe"
}

// readSyntax reads `:sublike(PREFIX)`, `:keyword(PIECES)` or `:statement(PIECES)`; ok is false for any other
// attribute, or a prefix or piece no reader takes, which leaves the word a word rather than guess its grammar.
func readSyntax(a attr) (Syntax, bool) {
	if !a.hasArgs {
		return Syntax{}, false
	}
	words := strings.Fields(a.args)
	switch a.name {
	case "sublike":
		return Syntax{Prefix: true}, len(words) == 1 && words[0] == "PREFIX"
	case "keyword", "statement":
		for _, w := range words {
			if !syntaxPieces[w] {
				return Syntax{}, false
			}
		}
		return Syntax{Statement: a.name == "statement", Pieces: words}, len(words) > 0
	}
	return Syntax{}, false
}

// operatorOf reads one fixity attribute and holds the signature to its arity.
func operatorOf(name string, fixities []attr, sig types.Signature) (Operator, error) {
	if len(fixities) > 1 {
		return Operator{}, fmt.Errorf("two fixities, %s and %s", fixities[0], fixities[1])
	}
	f := fixities[0]
	if f.name != "infix" && f.hasArgs {
		return Operator{}, fmt.Errorf(":%s takes no class", f.name)
	}
	if _, ok := classAnchors[f.args]; f.hasArgs && !ok {
		return Operator{}, fmt.Errorf("unknown operator class %q", f.args)
	}
	if want := arity[f.name]; len(sig.Params) != want {
		return Operator{}, fmt.Errorf(":%s takes %s, the signature has %d", f.name, []string{"", "one operand", "two operands"}[want], len(sig.Params))
	}
	return Operator{Name: name, Fixity: f.name, Class: f.args, Sig: sig}, nil
}

// relations reads :tighter, :looser, :equiv and :assoc into op.
func relations(attrs []attr, op *Operator) error {
	for _, a := range attrs {
		var into *[]string
		switch a.name {
		case "tighter":
			into = &op.Tighter
		case "looser":
			into = &op.Looser
		case "equiv":
			into = &op.Equiv
		case "assoc":
			if !assocs[a.args] {
				return fmt.Errorf("unknown associativity %q", a.args)
			}
			op.Assoc = a.args
			continue
		default:
			continue
		}
		if a.args == "" {
			return fmt.Errorf(":%s names no operator", a.name)
		}
		*into = append(*into, a.args)
	}
	return nil
}

// flattening are the operators whose comma flattens, so a List parameter need not be last in them.
var flattening = map[string]bool{",": true, "=>": true, "x": true}

// signature reads typed, `signature type`, into a typed signature.
func (r *reader) signature(name string, attrs []attr, operator bool, typed *forest.Tree) (types.Signature, error) {
	var s types.Signature
	if _, ok := attrNamed(attrs, "context"); ok {
		return s, errors.New(":context is no attribute; a candidate's return type says which context selects it")
	}
	_, s.Unary = attrNamed(attrs, "unary")
	_, s.ListOp = attrNamed(attrs, "listop")
	if s.Unary && s.ListOp {
		return s, errors.New(":unary and :listop are two parses; a builtin parses as one")
	}
	sig := r.kid(typed, "signature")
	params := r.kid(sig, "params")
	var list []*forest.Tree
	invocant, touching := false, false
	if params != nil {
		for _, k := range params.Kids {
			switch r.sym(k) {
			case "param":
				list = append(list, k)
			case "PERLY_COLON":
				invocant = true
				// A colon touching a word is a parameter attribute (`$x:Int`), which perl refuses, not the invocant
				// colon (`$by: List @list`).
				touching = r.touchesWord(k.From)
			case "paramlist":
				list = append(list, r.list(k, "param")...)
			}
		}
	}
	for i, pt := range list {
		param, err := r.param(pt, i == 0)
		if err != nil {
			return s, err
		}
		if i == 0 && touching {
			return s, fmt.Errorf("parameter %s is not followed by `,` or `)`", param.Variable())
		}
		if i == 0 && invocant {
			if param.Sigil == '@' || param.Sigil == '%' || param.Type|types.Void == types.List {
				return s, fmt.Errorf("invocant %s is a List; an invocant slot holds one item", param.Variable())
			}
			s.Invocant = &param
			continue
		}
		if n := len(s.Params); n > 0 && s.Params[n-1].Slurpy() && !(operator && flattening[name]) {
			last := s.Params[n-1]
			container := "Array"
			if last.Sigil == '%' {
				container = "Hash"
			}
			return s, fmt.Errorf(`List parameter %s is not last; a single array followed by more parameters is %s \%c%s`, last.Variable(), container, last.Sigil, last.Name)
		}
		// Named parameters come after every positional one and before a slurpy (perlsub "named parameters").
		if n := len(s.Params); n > 0 && s.Params[n-1].Named && !param.Named && !param.Slurpy() {
			return s, fmt.Errorf("positional parameter %s follows named parameter %s", param.Variable(), s.Params[n-1].Variable())
		}
		if param.Required && !operator {
			for _, before := range s.Params {
				if !before.Required {
					return s, fmt.Errorf("mandatory parameter %s follows optional parameter %s", param.Variable(), before.Variable())
				}
			}
		}
		s.Params = append(s.Params, param)
	}
	operands := len(s.Params)
	if s.Invocant != nil {
		operands++
	}
	if s.Unary && operands > 1 {
		return s, fmt.Errorf(":unary takes at most one operand, the signature has %d", operands)
	}
	var err error
	s.Returns, s.ReturnElement, _, err = r.typeOf(r.kid(typed, "type"))
	return s, err
}

// param reads one parameter, `Str $class = __PACKAGE__`; first for the signature's first.
func (r *reader) param(t *forest.Tree, first bool) (types.Param, error) {
	typ, elem, text := types.Unknown, types.Unknown, ""
	if pt := r.kid(t, "ptype"); pt != nil && len(pt.Kids) > 0 {
		var err error
		if typ, elem, text, err = r.typeOf(pt.Kids[0]); err != nil {
			return types.Param{}, err
		}
	}
	pv := r.kid(t, "pvar")
	var v string
	p := types.Param{Type: typ, Element: elem}
	def := r.kid(t, "term")
	for i, k := range pv.Kids {
		switch r.sym(k) {
		case "var", "PERLY_DOLLAR": // PERLY_DOLLAR is a named parameter's, `:$x`
			v = r.text(k)
		case "PERLY_COLON":
			// Perl 5.44's named parameter, `:$x`: a colon touching the sigil. One that does not touch is no parameter.
			if r.tokEnd(k.From) != r.tokStart(pv.Kids[i+1].From) {
				switch {
				case text != "":
					return types.Param{}, fmt.Errorf("type %s names no variable", text)
				case first:
					return types.Param{}, errors.New("invocant colon with no parameter before it")
				}
				return types.Param{}, errors.New(`want a type name, got ":"`)
			}
			p.Named = true
		case "PERLY_AMPERSAND", "PERLY_STAR":
			// A code or glob slot lexes as its sigil and a word; they are one variable only where they touch.
			if r.tokEnd(k.From) != r.tokStart(pv.Kids[i+1].From) {
				return types.Param{}, fmt.Errorf("type %s names no variable", text)
			}
			v = r.text(k) + r.text(pv.Kids[i+1])
		case "REFGEN":
			p.Alias = true
		case "PERLY_PAREN_OPEN":
			p.Alias, p.AliasEach = false, true
		case "term":
			def = k
		}
	}
	p.Sigil, p.Name = v[0], v[1:]
	if p.AliasEach && p.Sigil != '@' {
		return types.Param{}, fmt.Errorf(`list form \( holds %q; it holds an array, as in \(@args)`, v)
	}
	slurpy := p.Slurpy()
	// A type including Void may be absent with no default; Any is the permissive top, so it is required.
	absent := typ&types.Void != 0 && typ != types.Any
	p.Required = !slurpy && !absent
	switch {
	case p.Alias && p.Sigil == '*':
		return types.Param{}, fmt.Errorf(`aliased glob \%s has no spelling (RFC 0001, open question 11)`, v)
	case p.Alias && p.Sigil == '@' && typ != types.Array:
		return types.Param{}, fmt.Errorf(`aliased \%s has type %s; the caller's array is Array \%s`, v, text, v)
	case p.Alias && p.Sigil == '%' && typ != types.Hash:
		return types.Param{}, fmt.Errorf(`aliased \%s has type %s; the caller's hash is Hash \%s`, v, text, v)
	}
	slot := string(p.Sigil)
	if p.Alias {
		slot = `\` + slot
	}
	if holds := slotHolds(p.Sigil, p.Alias, typ); holds != "" {
		return types.Param{}, fmt.Errorf("%s has type %s; a %s slot holds %s", p.Variable(), text, slot, holds)
	}
	list := typ|types.Void == types.List || typ == types.Void
	if slurpy && typ != types.Unknown && !list && typ&^(types.Array|types.Hash) == 0 {
		return types.Param{}, fmt.Errorf(`container type %s with flattening sigil %s; a parameter that takes the caller's container is %s \%s`, text, p.Variable(), text, v)
	}
	if slurpy && typ != types.Unknown && !list {
		return types.Param{}, fmt.Errorf("slurpy %s has a bare element type %s; write a container type, List[%s] %s", p.Variable(), text, text, p.Variable())
	}
	if def != nil {
		// The grammar has read the default as one term: a `die` call makes the parameter
		// required, since it runs only when the argument is omitted, and a `\$` slot holds the default to what perl
		// accepts there, as an argument (scalar.go).
		node := r.dnode(def)
		p.Required = node.kind == dCall && strings.TrimPrefix(node.text, "CORE::") == "die"
		if p.Required && absent && !slurpy {
			return types.Param{}, fmt.Errorf("%s has type %s, which may be absent, and defaults to die, which requires it", p.Variable(), text)
		}
		if p.Alias && p.Sigil == '$' && (r.notScalarLvalue(node) || r.operatorOnDeclaredCall(node)) {
			return types.Param{}, fmt.Errorf(`aliased \%s defaults to %s, which a \$ slot refuses; it takes a scalar lvalue`, v, r.text(def))
		}
		if !p.Required {
			p.Default = r.text(def)
		}
	}
	for _, a := range r.attrs(r.kid(t, "pattrs")) {
		if a.name != "bareword" || a.hasArgs {
			return types.Param{}, fmt.Errorf("parameter %s is not followed by `,` or `)`", p.Variable())
		}
		p.Bareword = true
	}
	return p, nil
}

// slotHolds says what a slot holds when typ does not fit it, and "" when it does or the parameter is untyped.
func slotHolds(sigil byte, alias bool, typ types.Type) string {
	switch {
	case typ == types.Unknown:
	case sigil == '&' && typ != types.Code:
		return "Code"
	case sigil == '*' && types.IsSubtype(typ, types.Array|types.Hash|types.Code):
		return "a glob or a scalar"
	case sigil == '$' && alias && !types.IsSubtype(typ, types.Scalar):
		return "a Scalar type"
	case sigil == '$' && !alias && types.IsSubtype(typ, types.Array|types.Hash|types.Code):
		return "a scalar"
	}
	return ""
}

// typeOf reads a type, `Str|Undef`, `List[Str]`, `Maybe[Int]`, into its lattice type, its element type, and its text:
// a union joins its members, a container's element is its one type, and a wrapper is the union
// it names.
func (r *reader) typeOf(t *forest.Tree) (typ, elem types.Type, text string, err error) {
	typ, text = types.None, r.text(t)
	for _, atom := range r.list(t, "typeatom") {
		name := r.text(atom.Kids[0])
		var inner []*forest.Tree
		if len(atom.Kids) > 1 {
			inner = r.list(atom.Kids[2], "type")
		}
		if wrapped, ok := types.Wrapper(name); ok {
			if len(inner) != 1 {
				return types.Unknown, types.Unknown, text, fmt.Errorf("%s takes one type, as in %s[Int]", name, name)
			}
			in, inElem, _, err := r.typeOf(inner[0])
			if err != nil {
				return types.Unknown, types.Unknown, text, err
			}
			typ, elem = types.Join(typ, types.Join(wrapped, in)), types.Join(elem, inElem)
			continue
		}
		member, err := types.FromName(name)
		if err != nil {
			return types.Unknown, types.Unknown, text, fmt.Errorf("unknown type name %q", name)
		}
		typ = types.Join(typ, member)
		if inner == nil {
			continue
		}
		if len(inner) != 1 {
			return types.Unknown, types.Unknown, text, fmt.Errorf("container type %s is not closed by `]`", r.text(atom))
		}
		in, _, _, err := r.typeOf(inner[0])
		if err != nil {
			return types.Unknown, types.Unknown, text, err
		}
		elem = types.Join(elem, in)
	}
	return typ, elem, text, nil
}

// our reads a typed `our`, `our Hash[Str|Undef] %Config :export;`, into the package's variables:
// a hash or array is typed by its container, a scalar by what one holds, and its attributes are
// its export marks.
func (r *reader) our(st Statement, t *forest.Tree) {
	p, ps := r.current()
	name := st.Name
	typ, elem, text, err := r.typeOf(r.kid(t, "type"))
	attrs := r.attrs(r.kid(t, "pattrs"))
	if exportListVar(name) {
		r.errorf("line %d: our %s: a .tpm marks each export :export or :export_ok, not in a list", r.line(r.tokStart(r.kid(t, "var").From)), name)
	}
	if err != nil {
		r.errorf("our: %w", err)
	} else {
		err = func() error {
			holds := slotHolds('$', false, typ)
			switch {
			case name[0] == '%' && typ != types.Hash:
				return fmt.Errorf("%s has type %s; a hash is typed by its container, Hash[%s] %s", name, text, text, name)
			case name[0] == '@' && typ != types.Array:
				return fmt.Errorf("%s has type %s; an array is typed by its container, Array[%s] %s", name, text, text, name)
			case name[0] == '$' && holds != "":
				return fmt.Errorf("%s has type %s; a scalar holds %s", name, text, holds)
			}
			for _, a := range attrs {
				if a.name != "export" && a.name != "export_ok" {
					return fmt.Errorf("%s: unknown attribute %s; a typed our takes :export or :export_ok", name, a)
				}
			}
			return nil
		}()
		if err != nil {
			r.errorf("our %w", err)
		}
	}
	if err == nil {
		if p.Variables == nil {
			p.Variables = map[string]types.Param{}
		}
		p.Variables[name] = types.Param{Name: name[1:], Sigil: name[0], Type: typ, Element: elem}
	}
	if _, recorded := p.Variables[name]; recorded {
		r.exportMark(p, ps, "our", name, attrs, text, false)
	}
}

// exportMark records an `:export` or `:export_ok` on the sub or our name: `:export` is
// what a bare `use` imports, either's argument the tags that hold the name, and a redeclaration repeats the first
// mark, and an our its first type, or is in error.
func (r *reader) exportMark(p *Package, ps *pkgState, kind, name string, attrs []attr, typeText string, multi bool) {
	m := &mark{typeText: typeText}
	for _, a := range attrs {
		if a.name != "export" && a.name != "export_ok" {
			continue
		}
		m.ok, m.bare = true, a.name == "export"
		for _, tag := range strings.Split(a.args, ",") {
			if tag = strings.TrimSpace(tag); tag != "" {
				m.tags = append(m.tags, tag)
			}
		}
		break
	}
	tags := m.tags
	m.tags = slices.Sorted(slices.Values(m.tags))
	key := kind + " " + name
	if first := ps.firstMark[key]; first == nil {
		ps.firstMark[key] = m
	} else if !first.differs && (first.ok != m.ok || first.bare != m.bare || !slices.Equal(first.tags, m.tags) || first.typeText != m.typeText) {
		first.differs = true
		switch {
		case kind == "our":
			r.errorf("our %s: redeclared with a different type or export mark", name)
		case multi:
			r.errorf("multi sub %s: candidates mark %s differently", name, name)
		default:
			r.errorf("sub %s: candidates mark %s differently", name, name)
		}
	}
	if !m.ok || slices.Contains(p.Exports, name) {
		return
	}
	p.Exports = append(p.Exports, name)
	if m.bare {
		p.Defaults = append(p.Defaults, name)
	}
	for _, tag := range tags {
		if p.Tags == nil {
			p.Tags = map[string][]string{}
		}
		p.Tags[tag] = append(p.Tags[tag], name)
	}
}

// finish settles a package's signatures and prototypes once every statement is read:
// a plain sub replaces the one before it unless the name is also a multi; ambiguous candidates record none; a
// prototype alone derives a typed signature; and types derive the prototype, which a stated one must agree with.
func (r *reader) finish(p *Package, ps *pkgState) {
	for _, name := range slices.Sorted(maps.Keys(ps.plain)) {
		if ps.multi[name] {
			r.facts.Warnings = append(r.facts.Warnings, fmt.Errorf("sub %s: declared both as sub and as multi sub; read as a multi", name))
		} else if sigs := p.Signatures[name]; len(sigs) > 1 {
			p.Signatures[name] = sigs[len(sigs)-1:]
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.Signatures)) {
		if err := types.Ambiguity(p.Signatures[name]); err != nil {
			r.errorf("sub %s: %w", name, err)
			delete(p.Signatures, name)
			ps.inError[name] = true
		}
	}
	// An operator's multi candidates are held to the same rule; a prefix and an infix of one symbol are two operators.
	cands := map[[2]string][]types.Signature{}
	for _, op := range p.Operators {
		if op.Multi {
			key := [2]string{op.Name, op.Fixity}
			cands[key] = append(cands[key], op.Sig)
		}
	}
	ambiguous := map[[2]string]bool{}
	for _, op := range p.Operators {
		key := [2]string{op.Name, op.Fixity}
		sigs, unchecked := cands[key]
		if !unchecked {
			continue
		}
		delete(cands, key)
		if err := types.Ambiguity(sigs); err != nil {
			r.errorf("sub %s: %w", op.Name, err)
			ambiguous[key] = true
		}
	}
	p.Operators = slices.DeleteFunc(p.Operators, func(op Operator) bool { return op.Multi && ambiguous[[2]string{op.Name, op.Fixity}] })
	// A prototype alone gives the typed signature its characters do; none takes the rest of the call, `()` nothing.
	for _, name := range slices.Sorted(maps.Keys(p.Protos)) {
		proto := p.Protos[name]
		if _, typed := p.Signatures[name]; typed || ps.inError[name] {
			continue
		}
		sig, derived := types.Signature{Params: []types.Param{{Sigil: '@', Type: types.List}}}, true
		if proto != "" {
			var err error
			if sig, derived, err = typesFromPrototype(trimParens(proto)); err != nil {
				r.errorf("sub %s: %w", name, err)
				continue
			}
		}
		if derived {
			if p.Signatures == nil {
				p.Signatures = map[string][]types.Signature{}
			}
			p.Signatures[name] = []types.Signature{sig}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.Signatures)) {
		if err := r.prototype(p, name); err != nil {
			r.errorf("sub %s: %w", name, err)
			delete(p.Signatures, name)
		}
	}
}

// prototype gives name the prototype its types derive, or holds a stated one to them.
func (r *reader) prototype(p *Package, name string) error {
	sigs, declared := p.Signatures[name], p.Protos[name]
	has := func(f func(types.Signature) bool) bool { return slices.ContainsFunc(sigs, f) }
	unary := has(func(s types.Signature) bool { return s.Unary })
	listop := has(func(s types.Signature) bool { return s.ListOp })
	switch {
	case unary && listop:
		return errors.New(":unary and :listop are two parses; a builtin parses as one")
	// :listop and :unary state a builtin perl gives no prototype, so their types derive none.
	case listop && declared != "":
		return fmt.Errorf(":prototype%s disagrees with :listop, which derives no prototype", declared)
	case listop:
		return nil
	case len(sigs) > 1:
		proto, err := prototypeFromCandidates(sigs)
		switch {
		case declared != "" && err != nil && candidatesDifferInArity(sigs) && prototypeAdmitsArity(declared, sigs):
			return nil
		case declared != "" && err != nil:
			return fmt.Errorf(":prototype%s disagrees with its types: %w", declared, err)
		case declared != "":
			return agreement(declared, proto)
		case err == nil && proto != "@":
			p.Protos[name] = "(" + proto + ")"
		}
		return nil
	case sigs[0].Invocant != nil && declared != "":
		return fmt.Errorf(":prototype%s disagrees with its types: an invocant colon derives no prototype", declared)
	case sigs[0].Invocant != nil:
		return nil
	case sigs[0].Unary && declared != "":
		return fmt.Errorf(":prototype%s disagrees with :unary, which derives no prototype", declared)
	case sigs[0].Unary:
		return nil
	}
	proto := prototypeFromTypes(sigs[0])
	if declared != "" {
		return agreement(declared, proto)
	}
	// A derived `@` is no prototype: perl reports none for a sub without one, and the two parse alike.
	if proto != "@" {
		p.Protos[name] = "(" + proto + ")"
	}
	return nil
}

func trimParens(proto string) string { return strings.TrimSuffix(strings.TrimPrefix(proto, "("), ")") }

// declaredNonLvalue reports whether word names a sub this file declared before here without :lvalue: in the current
// package, or in the one its qualified name names.
//
// No builtin's name is exempt, so after `sub abs;` a `\$` default of `abs` is refused, as perl 5.42.0 does ("must be
// scalar (not abs)"): perigrin's "List: chart matches perl (Recommended)" (2026-12-08).
func (r *reader) declaredNonLvalue(word string) bool {
	_, ps := r.current()
	if i := strings.LastIndex(word, "::"); i >= 0 {
		pkg := word[:i]
		if pkg == "" {
			pkg = "main"
		}
		if ps = r.state[pkg]; ps == nil {
			return false
		}
		word = word[i+2:]
	}
	lvalue, declared := ps.lvalue[word]
	return declared && !lvalue
}

// quoteOp reports whether t is the quote operator op with its delimiter, `q(a)` for q.
func quoteOp(t, op string) bool {
	if !strings.HasPrefix(t, op) || len(t) <= len(op) {
		return false
	}
	c := t[len(op)]
	return !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9')
}

// exportListVar reports whether v names an export list, @EXPORT, @EXPORT_OK or %EXPORT_TAGS, in any package, or by
// glob any of the three.
func exportListVar(v string) bool {
	base := v[1:]
	if i := strings.LastIndex(base, "::"); i >= 0 {
		base = base[i+2:]
	}
	switch v[0] {
	case '@':
		return base == "EXPORT" || base == "EXPORT_OK"
	case '%':
		return base == "EXPORT_TAGS"
	case '*':
		return base == "EXPORT" || base == "EXPORT_OK" || base == "EXPORT_TAGS"
	}
	return false
}
