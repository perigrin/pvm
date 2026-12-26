// ABOUTME: Resolve, after the forest: a scope-decided word keeps only the readings toke.c gives it under the subs and features in scope at its byte.
// ABOUTME: Declared subs, packages, classes and features come from the file itself; imported subs from the caller's Scope, each from its position.

package forest

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// Scope is what resolve reads from outside the file: the subs its use statements import and the infix operators
// they bring in, each from its position (M1a §5.5). The caller decides how they were obtained; the forest never loads
// a module. An empty Scope imports nothing.
type Scope struct {
	Imports []Import
	// LibraryOperators are the infix operators the file's use statements bring into scope, and the no statements
	// switching them off, each from its Pos to the end of the scope enclosing it (scopeEnds), as perl's %^H is (K12).
	LibraryOperators []LibraryOperator
	// Loaded is what the loader read beyond the imports, by which resolve settles what the file's tokens leave open;
	// nil where no loader gave the scope (RD's, or none), and there every qualified name nothing imports and every sub's
	// name keep all their readings.
	Loaded *Loaded
	// Hints are the feature calls the loader read behind the file's use statements and BEGIN blocks, in Pos order, which
	// lex.Map applies as it classes the tokens: a stream resolved under a scope is mapped with its hints.
	Hints []Hint
}

// Loaded is a loader's scope's own facts. Imports then holds every sub the loader records, each in its package from
// its Pos: the exports, and every sub a loaded module defines in any package (load.Result.Defined).
type Loaded struct {
	// Opened is the byte from which every package is open, the end of the file's statement that led to the first load
	// of a module from its .tpm, a qualified name read after it that nothing records a gap there; 0 for none.
	Opened int
}

// Hint is a feature call in force from a byte.
type Hint = lex.Hint

// Gap is a loader gap resolve gives: a qualified Name read from an open package that nothing records, at byte Pos.
type Gap struct {
	Pos  int
	Name string
}

// Import is one sub a use brings in: its name, its prototype in parentheses ("" for none) where PrototypeKnown, the
// byte Pos from which it applies (the end of the statement or BEGIN block bringing it in, load.Decl's) and the
// Package it is imported into. Lexical marks a lexical export (use builtin, a builtin bundle, export_lexically), in
// scope whatever package follows and to the end of the scope enclosing Pos (scopeEnds); any other is a glob, which no
// block ends.
// shortcut: Package "" is RD's file-wide scope as the ratchet converts RD's imports for its RD-scope figure
// (chart-rdscope), at Pos 0 and keyed by Name as RD keys it (the name in main, qualified in any other package), and
// Local is RD's mark on a sub the file or a file it requires declares (the file's own are read from the forest, where
// they are declared); upgrade, removing both, when the ratchet retires that figure.
type Import struct {
	Name, Prototype                string
	PrototypeKnown, Lexical, Local bool
	Pos                            int
	Package                        string
}

// key is the name SubjectFacts reports im's prototype under, as RD keys it: the name in main, qualified elsewhere.
func (im Import) key() string {
	if im.Package == "" || im.Lexical || im.Package == "main" || strings.Contains(im.Name, "::") {
		return im.Name
	}
	return im.Package + "::" + im.Name
}

// LibraryOperator is an infix operator a use brings into scope from byte Pos, with its level as
// grammar.LibraryTerminal reads it, or, where Off, a no naming its module, which switches it off from Pos. Either
// lasts to the end of the scope enclosing Pos (scopeEnds). Its package is not read: perl's %^H, where an infix
// plugin's operators live, is lexical and not a package's.
type LibraryOperator struct {
	Name  string
	Level grammar.LibraryLevel
	Pos   int
	Off   bool
}

// scopeEnds is, for each byte in pos, where a lexical fact made there stops applying (a hint, a lexical export, a
// library operator): the } closing the innermost block open at it among raw's tokens (a bare block, a sub body, a
// package NAME { } block or a control block's), else the end of src. A package NAME; statement ends no scope.
// It reads raw tokens in one pass rather than the resolver's braces, which index a Stream's tokens after the forest is
// built, since Narrow needs the ends before recognition from raw tokens alone.
func scopeEnds(raw []lexer.Token, src []byte, pos []int) []int {
	ends, order := make([]int, len(pos)), make([]int, len(pos))
	for i := range pos {
		ends[i], order[i] = len(src), i
	}
	slices.SortStableFunc(order, func(a, b int) int { return pos[a] - pos[b] })
	frames, next := [][]int{nil}, 0 // the facts made in each block open, the file's first
	for _, t := range raw {
		open := t.End-t.Start == 1 && t.Kind == lexer.Operator && src[t.Start] == '{'
		shut := t.End-t.Start == 1 && t.Kind == lexer.CloseBracket && src[t.Start] == '}'
		if !open && !shut {
			continue
		}
		for ; next < len(order) && pos[order[next]] <= t.Start; next++ {
			frames[len(frames)-1] = append(frames[len(frames)-1], order[next])
		}
		top := len(frames) - 1
		switch {
		case open:
			frames = append(frames, nil)
		default: // a } ends the facts of the block it closes, or a stray one those made before it
			for _, i := range frames[top] {
				ends[i] = t.Start
			}
			frames[top] = nil
			if top > 0 {
				frames = frames[:top]
			}
		}
	}
	return ends
}

// ScopeEnds is, for each byte of src in pos, the byte of src where a hint set there stops applying (scopeEnds).
func ScopeEnds(src []byte, pos []int) []int {
	dec, back, bad := lex.Decode(src)
	if back == nil || bad >= 0 {
		return scopeEnds(lex.Tokenize(src), src, pos)
	}
	in := make([]int, len(pos))
	for i, p := range pos {
		in[i] = lex.Forward(back, p)
	}
	ends := scopeEnds(lex.Tokenize(dec), dec, in)
	for i, e := range ends {
		ends[i] = int(back[e])
	}
	return ends
}

// operatorEnds are scopeEnds of ops' Pos.
func operatorEnds(raw []lexer.Token, src []byte, ops []LibraryOperator) []int {
	pos := make([]int, len(ops))
	for i, op := range ops {
		pos[i] = op.Pos
	}
	return scopeEnds(raw, src, pos)
}

// scopeGrammar is the perly.y symbols resolve reads, by id, built once per
// tables value; ok is false for a grammar without them, which resolve leaves alone.
type scopeGrammar struct {
	ok bool
	// the readings scope decides
	noamp, func0sub, uniopsub, lstopsub, methcall0, methcall, bareword int
	lstop, fn, prototype, privateref, attrlist, my                     int
	subStmt, sigStmt, pkgStmt, pkgBlock, classStmt, classBlock         int
	comma, uniop, loopex, require, mulop, func0, func0op, use          int
	// decided is the readings above, term the terminals that begin a term, keyword the readings a feature keyword's
	// own classes give it (grammar.FeatureReading), and sig and plainSub a sub's with signatures on and off, by symbol id
	decided, term, keyword, sig, plainSub []bool
	// infix is the terminals that stand between two terms and begin none, by symbol id
	infix []bool
	// versioned is the rules of a use statement with a version after its module, by rule
	versioned []bool
}

func buildScopeGrammar(tab *grammar.Tables) *scopeGrammar {
	id := func(name string) int {
		return slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == name })
	}
	g := &scopeGrammar{noamp: id("NOAMP"), func0sub: id("FUNC0SUB"), uniopsub: id("UNIOPSUB"), lstopsub: id("LSTOPSUB"),
		methcall0: id("METHCALL0"), methcall: id("METHCALL"), bareword: id("BAREWORD"), lstop: id("LSTOP"), fn: id("FUNC"),
		prototype: id("PROTOTYPE"), privateref: id("PRIVATEREF"), attrlist: id("ATTRLIST"), my: id("KW_MY"), subStmt: id("bare_statement_sub_traditional"),
		sigStmt: id("bare_statement_sub_signature"), pkgStmt: id("bare_statement_package_declaration"),
		pkgBlock: id("bare_statement_package_definition"), classStmt: id("bare_statement_class_declaration"),
		classBlock: id("bare_statement_class_definition"),
		comma:      id("PERLY_COMMA"), uniop: id("UNIOP"), loopex: id("LOOPEX"), require: id("KW_REQUIRE"), mulop: id("MULOP"),
		func0: id("FUNC0"), func0op: id("FUNC0OP"), use: id("bare_statement_utilize")}
	t, subs := id("term"), []int{id("KW_SUB_named"), id("KW_SUB_anon"), id("KW_SUB_named_sig"), id("KW_SUB_anon_sig")}
	g.ok = !slices.Contains(append([]int{g.noamp, g.func0sub, g.uniopsub, g.lstopsub, g.methcall0, g.methcall, g.bareword,
		g.lstop, g.fn, g.prototype, g.privateref, g.attrlist, g.my, g.subStmt, g.sigStmt, g.pkgStmt, g.pkgBlock, g.classStmt, g.classBlock,
		g.comma, g.uniop, g.loopex, g.require, g.mulop, g.func0, g.func0op, g.use, t}, subs...), -1)
	if g.ok {
		n := len(tab.Symbols)
		g.decided, g.term, g.keyword, g.sig, g.plainSub = make([]bool, n), make([]bool, n), make([]bool, n), make([]bool, n), make([]bool, n)
		for _, x := range []int{g.noamp, g.func0sub, g.uniopsub, g.lstopsub, g.methcall0, g.methcall, g.bareword} {
			g.decided[x] = true
		}
		for _, x := range tab.First[t] {
			g.term[x] = true
		}
		g.infix = make([]bool, n)
		g.versioned = make([]bool, len(tab.Rules))
		for i, rule := range tab.Rules {
			g.versioned[i] = int(rule.LHS) == g.use && len(rule.RHS) > 3 && int(rule.RHS[3]) == g.bareword
			if len(rule.RHS) > 2 && rule.RHS[0] == t && !g.term[rule.RHS[1]] {
				g.infix[rule.RHS[1]] = true
			}
		}
		for x, sym := range tab.Symbols {
			g.keyword[x] = grammar.FeatureReading(sym.Name)
		}
		g.plainSub[subs[0]], g.plainSub[subs[1]], g.sig[subs[2]], g.sig[subs[3]] = true, true, true, true
	}
	return g
}

// fileOps are the list operators after which toke.c reads an undeclared
// bareword as a filehandle and leaves PL_expect at XTERM (yyl_just_a_word,
// toke.c:8122-8167): those it lexes with XREF, and those whose first
// operand is a filehandle (OA_FILEREF in regen/opcodes) that it lexes with LOP.
var fileOps = map[string]bool{"print": true, "printf": true, "say": true, "exec": true, "system": true,
	"open": true, "pipe": true, "binmode": true, "select": true, "read": true, "sysopen": true, "sysseek": true,
	"sysread": true, "syswrite": true, "seek": true, "fcntl": true, "ioctl": true, "flock": true, "send": true,
	"recv": true, "socket": true, "socketpair": true, "bind": true, "connect": true, "listen": true, "accept": true,
	"shutdown": true, "getsockopt": true, "setsockopt": true, "opendir": true}

// featureOf is the feature keywords.c reads each feature-gated keyword under (FEATURE_*_IS_ENABLED).
var featureOf = map[string]lex.Feature{"try": lex.FeatureTry, "catch": lex.FeatureTry, "finally": lex.FeatureTry,
	"defer": lex.FeatureDefer, "given": lex.FeatureSwitch, "when": lex.FeatureSwitch, "default": lex.FeatureSwitch,
	"break": lex.FeatureSwitch, "state": lex.FeatureState, "__SUB__": lex.FeatureCurrentSub, "field": lex.FeatureClass,
	"method": lex.FeatureClass, "class": lex.FeatureClass, "ADJUST": lex.FeatureClass, "__CLASS__": lex.FeatureClass,
	"any": lex.FeatureKeywordAny, "all": lex.FeatureKeywordAll, "fc": lex.FeatureFc, "evalbytes": lex.FeatureEvalbytes}

// FeatureGated is whether word is a keyword only where a feature is on.
func FeatureGated(word string) bool {
	_, ok := featureOf[word]
	return ok
}

// shortcut: the indirect feature is not read, so a word before a variable stays a method where a bundle turns it off
// (`use v5.36; no feature "state"; state $x = 1;`, refused by perl); upgrade when lex.Features carries indirect.

// classOnly are the keywords toke.c refuses outside a class (croak_kw_unless_class).
// shortcut: __CLASS__ outside a method or a field's initializer, which perl also refuses, is accepted; upgrade when
// resolve reads the method and field scopes.
var classOnly = map[string]bool{"field": true, "method": true, "ADJUST": true}

// sub is a sub the file declares: in scope over tokens from to to, with its
// prototype as written, parens included, or "" for none.
type sub struct {
	from, to int
	proto    string
	our      bool // an our sub's alias, which is no lexical sub to perl's pad lookup
}

// What a name is at a token: no sub, a sub whose prototype is known, or
// something resolve cannot see (an XS sub's shape, a qualified name the
// file does not declare), whose readings all stand.
const (
	undeclared = iota
	declared
	unknown
)

// resolver is one file's tokens and what it declares.
type resolver struct {
	tab   *grammar.Tables
	g     *scopeGrammar
	s     *lex.Stream
	src   []byte
	scope Scope
	n     int
	// importEnd is the byte each of scope.Imports stops applying at: its scope's end for a lexical export
	importEnd []int
	// match is the token closing each { (-1 for any other token), encl the
	// innermost { open at each token (-1 for none).
	match, encl []int
	pkg         []string         // the package at each token
	subs        map[string][]sub // package subs, by qualified name
	lexical     map[string][]sub // my and state subs, by name
	own         map[string]bool  // every sub name the file declares, as written
	packages    map[string]int   // the packages the file declares, by the token their first declaration starts at
	classes     map[string]int   // the packages of those that a class statement declares, by the token it starts at
	dead        map[[2]int]bool  // (token, terminal) readings resolve drops
	// named is the tokens toke.c forces to a name, a method's class or a glob's, which are no scope-decided words
	named []bool
	// lists is the tokens where the import list of a use or no starts
	lists map[int]bool
	// afterX is the token after the last x that stays both a word and the operator (repeats)
	afterX int
	// gaps are the loader gaps lookup gives, each once
	gaps map[Gap]bool
	// global is what globals gives, nil until it is asked
	global map[string]int
	// absent is the words that word finds undeclared, and wants the refusal's Wants, which prune gives
	absent map[int]bool
	wants  []Want
}

// resolve drops from f each reading toke.c would not give a scope-decided
// word (one whose token admits NOAMP) under what is declared or imported at
// its byte, and from the token after such a word the readings toke.c's
// PL_expect rules out there, then every alternative left without a
// derivation. It returns the byte of the first dropped reading on the way to
// the root where f has no derivation left, else -1.
func resolve(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
	at, _ := resolveWants(tab, f, s, src, scope)
	return at
}

// resolveWants is resolve, with the refusal's Wants.
func resolveWants(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) (int, []Want) {
	r := newResolver(tab, f, s, src, scope)
	if r == nil {
		return -1, nil
	}
	for k, t := range s.Tokens {
		set := tab.TerminalSets[t.TerminalSet]
		r.attrArg(k, set)
		r.typedMy(k, set)
		r.subName(k, set)
		if !r.named[k] && !r.s.Raw[t.Index].AttrName && !r.feature(k, set) && !r.repeats(k, set) && slices.Contains(set, r.g.noamp) {
			r.word(k)
		}
		r.termAfter(k, set)
	}
	for gap := range r.gaps {
		f.Gaps = append(f.Gaps, gap)
	}
	slices.SortFunc(f.Gaps, func(a, b Gap) int { return cmp.Or(a.Pos-b.Pos, strings.Compare(a.Name, b.Name)) })
	at, wants := -1, []Want(nil)
	if len(r.dead) > 0 {
		at, wants = r.prune(f), r.wants
	}
	if at < 0 {
		r.useVersions(f)
	}
	return at, wants
}

// forcedVersion is what toke.c's S_force_version takes for a version: digits, _ and . after a digit or a v and a digit,
// up to an isSPACE_A byte, ;, {, } or the end of the source. The lexer can have `v1` for a word.
var forcedVersion = regexp.MustCompile(`^v?[0-9][0-9_.]*(?:[ \t-\r;{}]|\z)`)

// useVersions settles, in each use or no statement read both ways, whether what stands after the module is its version
// or opens its import list. The version is the BAREWORD a term can be too, so dead, which knows a token by its
// terminal, cannot tell the two readings apart.
func (r *resolver) useVersions(f *Forest) {
	for i, nd := range f.Nodes {
		if int(nd.Sym) != r.g.use || int(nd.From)+2 >= r.n {
			continue
		}
		version := forcedVersion.Match(r.src[r.s.Raw[r.s.Tokens[nd.From+2].Index].Start:])
		var kept []int32
		for x := nd.Alt; x != 0; x = f.Alts[x].Next {
			if r.g.versioned[f.Alts[x].Rule] == version {
				kept = append(kept, x)
			}
		}
		if len(kept) == 0 {
			continue // read one way
		}
		f.Nodes[i].Alt = kept[0]
		for j, x := range kept {
			f.Alts[x].Next = 0
			if j+1 < len(kept) {
				f.Alts[x].Next = kept[j+1]
			}
		}
	}
}

// newResolver is f's resolver, its braces matched and its declarations read; nil for a grammar resolve leaves alone.
func newResolver(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) *resolver {
	g := grammar.Derived(tab, buildScopeGrammar)
	if !g.ok {
		return nil
	}
	r := &resolver{tab: tab, g: g, s: s, src: src, scope: scope, n: len(s.Tokens), subs: map[string][]sub{},
		lexical: map[string][]sub{}, own: map[string]bool{}, packages: map[string]int{}, classes: map[string]int{},
		dead: map[[2]int]bool{}, named: make([]bool, len(s.Tokens)+1), lists: map[int]bool{}, gaps: map[Gap]bool{}, absent: map[int]bool{}}
	pos := make([]int, len(scope.Imports))
	for i, im := range scope.Imports {
		pos[i] = im.Pos
	}
	r.importEnd = scopeEnds(s.Raw, src, pos)
	for i, im := range scope.Imports {
		if !im.Lexical || im.Package == "" {
			r.importEnd[i] = len(src) // a glob, or RD's file-wide entry
		}
	}
	r.braces()
	r.declarations(f)
	return r
}

// features is the features in force at token k, under the hints the stream was mapped with.
func (r *resolver) features(k int) lex.Features {
	return r.s.FeaturesAt(k)
}

// braces matches the file's braces.
func (r *resolver) braces() {
	r.match, r.encl = make([]int, r.n), make([]int, r.n)
	var open []int
	for k := range r.n {
		r.match[k], r.encl[k] = -1, -1
		if len(open) > 0 {
			r.encl[k] = open[len(open)-1]
		}
		switch t := r.s.Raw[r.s.Tokens[k].Index]; {
		case t.Kind == lexer.Operator && r.is(k, "{"):
			open = append(open, k)
		case t.Kind == lexer.CloseBracket && r.is(k, "}") && len(open) > 0:
			r.match[open[len(open)-1]] = k
			open = open[:len(open)-1]
		}
	}
}

// blockEnd is the token closing the innermost block open at k, or n.
func (r *resolver) blockEnd(k int) int {
	if o := r.encl[k]; o >= 0 && r.match[o] >= 0 {
		return r.match[o]
	}
	return r.n
}

// declarations reads the packages and subs the file declares from its
// forest's statements: a package from its statement's end to its block's, or
// over its own block; a sub from where its declaration completes, to the
// file's end, or its block's for a my or state sub and an our sub's alias.
func (r *resolver) declarations(f *Forest) {
	type region struct {
		from, to int
		name     string
		at       int // the token its statement starts at
	}
	var pkgs []region
	for _, nd := range f.Nodes[1:] {
		from, to, s := int(nd.From), int(nd.To), int(nd.Sym)
		if s < 0 && nd.Rule >= 0 { // a rule's first symbols: Prefix's of a block still open, which runs to its brace
			lhs := r.tab.Rules[nd.Rule].LHS
			if lhs == r.g.use {
				list := from + 2 // after the use and its module
				if list < r.n && forcedVersion.Match(r.src[r.byte(list):]) {
					list++
				}
				r.lists[list] = true
			}
			if lhs == r.g.pkgBlock || lhs == r.g.classBlock {
				brace := from
				for brace < to && !r.is(brace, "{") {
					brace++
				}
				if brace == to {
					continue
				}
				s, to = lhs, r.n
				if m := r.match[brace]; m >= 0 {
					to = m + 1
				}
			}
		}
		class := false
		if s == r.g.classStmt || s == r.g.classBlock {
			fs := r.features(from)
			class = fs.On&lex.FeatureClass != 0
		}
		if !class && s != r.g.pkgStmt && s != r.g.pkgBlock {
			continue
		}
		name := r.text(from + 1)
		if at, ok := r.packages[name]; !ok || from < at {
			r.packages[name] = from
		}
		if at, ok := r.classes[name]; class && (!ok || from < at) {
			r.classes[name] = from
		}
		if s == r.g.pkgStmt || s == r.g.classStmt {
			pkgs = append(pkgs, region{to, r.blockEnd(from), name, from})
		} else {
			pkgs = append(pkgs, region{from, to, name, from})
		}
	}
	// by statement, not region: `package P; package D {` starts both regions at D's statement
	slices.SortStableFunc(pkgs, func(x, y region) int { return x.at - y.at })
	r.pkg = make([]string, r.n)
	for k := range r.pkg {
		r.pkg[k] = "main"
	}
	for _, p := range pkgs { // a later statement is the inner or the later package
		for k := p.from; k < p.to; k++ {
			r.pkg[k] = p.name
		}
	}
	for _, nd := range f.Nodes[1:] {
		if s := int(nd.Sym); (s == r.g.subStmt || s == r.g.sigStmt) && nd.Alt != 0 {
			r.declare(f, nd)
		}
	}
}

// declare records the sub a declaration statement names, if it names one:
// BEGIN and its kin, and a method, do not. Its prototype is the last
// PROTOTYPE token before its body, as written or as a :prototype attribute's.
func (r *resolver) declare(f *Forest, nd Node) {
	k := int(nd.From)
	lexical, our := r.is(k, "my") || r.is(k, "state"), r.is(k, "our")
	if lexical || our {
		k++
	}
	if !r.is(k, "sub") || !r.isWord(k+1) {
		return
	}
	name, body := r.text(k+1), int(f.Nodes[f.Alts[nd.Alt].Right].From)
	d := sub{from: int(nd.To), to: r.n}
	r.own[name] = true
	for j := k + 2; j < body; j++ {
		if slices.Contains(r.tab.TerminalSets[r.s.Tokens[j].TerminalSet], r.g.prototype) &&
			(!r.s.Raw[r.s.Tokens[j-1].Index].AttrName || r.text(j-1) == "prototype") {
			d.proto = r.text(j)
		}
	}
	if lexical || our {
		l := d
		l.to, l.our = r.blockEnd(int(nd.From)), our
		r.lexical[name] = append(r.lexical[name], l)
	}
	if lexical {
		return
	}
	q := qualify(r.pkg[nd.From], name)
	if our { // perl's our sub is its package's, an always-main name included (&Foo::ENV)
		q = r.pkg[nd.From] + "::" + name
	}
	r.subs[q] = append(r.subs[q], d)
}

// qualify is word's sub name in package pkg, as gv_fetchpvn reads it: a bare name inMain holds is main's.
func qualify(pkg, word string) string {
	switch {
	case strings.HasPrefix(word, "::"):
		word = "main" + word
	case !strings.Contains(word, "::") && inMain(word):
		word = "main::" + word
	case !strings.Contains(word, "::"):
		word = pkg + "::" + word
	}
	for strings.HasPrefix(word, "main::") && strings.Count(word, "::") > 1 {
		word = word[len("main::"):]
	}
	return word
}

// inMain is gv.c's S_gv_is_in_main: the names that are main's in every
// package, and every name that does not open as an identifier.
func inMain(name string) bool {
	switch name {
	case "_", "INC", "ENV", "SIG", "ARGV", "STDIN", "STDOUT", "STDERR", "ARGVOUT":
		return true
	}
	return name == "" || name[0] < utf8.RuneSelf && !isAsciiLetter(name[0]) && name[0] != '_'
}

// stdHandles are the globs perl.c gives an IO slot before it compiles a file, as qualify names them: intuit_method
// refuses a word naming one as a method before anything else (GvIO), so perl 5.42.0 reads `print STDERR foo { a => 1 };`
// as `print STDERR (foo {'a', 1})`.
// shortcut: a handle the file opens (`open FH, ...; print FH foo {...}`, a block in perl) is taken for a method, since
// resolve tracks no open; upgrade when it does.
var stdHandles = map[string]bool{
	"main::STDIN": true, "main::STDOUT": true, "main::STDERR": true, "main::ARGV": true,
	"main::stdin": true, "main::stdout": true, "main::stderr": true,
}

// isAsciiLetter is internal/lexer's, which inMain reads.
func isAsciiLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// lookup is what word names at token k, and its sub where it is declared.
func (r *resolver) lookup(word string, k int) (sub, int) {
	if d, ok := latest(r.lexical[word], k); ok && !strings.Contains(word, "::") {
		return d, declared
	}
	im, ok := r.imported(word, k)
	// A sub the file declares and an import of its name: whichever came last, as perl takes it.
	if d, own := latest(r.subs[qualify(r.pkg[k], word)], k); own && (!ok || r.byte(d.from) >= im.Pos) {
		return d, declared
	}
	switch {
	case ok && im.Local && r.own[word]: // RD's: the file's own sub, read above where it is declared
	case ok && !im.PrototypeKnown && r.scope.Loaded != nil:
		return sub{}, declared // a prototype the loader could not read is taken as absent, the default; its gap is at the use
	case ok && !im.PrototypeKnown:
		return sub{}, unknown
	case ok:
		return sub{proto: im.Prototype}, declared
	case strings.Contains(word, "::") && r.scope.Loaded != nil:
		r.gap(word, k) // no sub the loader records: none, as perl reads it
	case strings.Contains(word, "::"):
		// shortcut: a module's subs are seen only through the names it imports, so a qualified name neither the file
		// nor its imports declare keeps every reading; upgrade when parse exports the subs each loaded package defines.
		return sub{}, unknown
	}
	return sub{}, undeclared
}

// gap records a loader gap for word, a qualified name nothing records, read at token k once every package is open:
// at the statement that opened them. A name ending in :: is a package's, no sub's.
func (r *resolver) gap(word string, k int) {
	q := qualify(r.pkg[k], word)
	if i := strings.LastIndex(q, "::"); i <= 0 || i+2 == len(q) {
		return
	}
	if at := r.scope.Loaded.Opened; at > 0 && at <= r.byte(k) {
		r.gaps[Gap{Pos: at, Name: q}] = true
	}
}

// imported is the import of word in force at token k: the last to apply at or before k's byte, into the package in
// force there (a bare word) or the one its qualified name names, or lexical and its scope not ended. RD's file-wide entries (Package "") match
// by RD's key, the bare word before its qualified name, as RD's table is read.
func (r *resolver) imported(word string, k int) (Import, bool) {
	at, q := r.byte(k), qualify(r.pkg[k], word)
	var best Import
	rank := 0
	last := word[strings.LastIndex(word, ":")+1:]
	for i, im := range r.scope.Imports {
		if !strings.HasSuffix(im.Name, last) {
			continue // no match below, and qualify allocates: a file may have hundreds of imports, read for each word
		}
		m := 0
		switch {
		case im.Pos > at, at >= r.importEnd[i]:
		case im.Package == "" && im.Name == word, im.Package != "" && im.Lexical && im.Name == word,
			im.Package != "" && !im.Lexical && qualify(im.Package, im.Name) == q:
			m = 2
		case im.Package == "" && im.Name == q:
			m = 1
		}
		if m > rank || m > 0 && m == rank && im.Pos >= best.Pos {
			best, rank = im, m
		}
	}
	return best, rank > 0
}

// byte is where token k starts, or the file's end past its last token.
func (r *resolver) byte(k int) int {
	if k >= r.n {
		return len(r.src)
	}
	return r.s.Raw[r.s.Tokens[k].Index].Start
}

// latest is the last-declared of ds in scope at token k.
func latest(ds []sub, k int) (sub, bool) {
	var best sub
	found := false
	for _, d := range ds {
		if d.from <= k && k < d.to && (!found || d.from >= best.from) {
			best, found = d, true
		}
	}
	return best, found
}

// feature drops the readings the features in force at token k, whose readings are set, rule out, and reports
// whether it is a feature-gated keyword with its feature on: a keyword then, which no scope decides. Such a keyword
// keeps its own readings only with its feature on and a plain word's only with it off (keywords.c, yyl_just_a_word);
// field, method and ADJUST with it on keep none outside a class (croak_kw_unless_class); and sub keeps its signature
// readings only with the signatures feature on, its prototype's only with it off (yyl_sub's is_sigsub).
func (r *resolver) feature(k int, set []int) bool {
	g := r.g
	has := func(of []bool) bool { return slices.ContainsFunc(set, func(x int) bool { return of[x] }) }
	sig := has(g.sig) && has(g.plainSub)
	if !sig && !has(g.keyword) {
		return false // most tokens, before their text is read
	}
	var drop func(x int) bool
	keyword, w := false, r.text(k)
	fs := r.features(k)
	switch f, ok := featureOf[w]; {
	case sig:
		on := fs.On&lex.FeatureSignatures != 0
		drop = func(x int) bool { return on && g.plainSub[x] || !on && g.sig[x] }
	case !ok:
		return false
	case fs.On&f == 0:
		drop = func(x int) bool { return g.keyword[x] }
	case !slices.Contains(set, g.noamp) && (!slices.Contains(set, g.privateref) || slices.Contains(set, g.bareword)):
		// a name toke.c forces (after ->, sub, & or *, where a BAREWORD or a lone METHCALL0 reads it), which it never
		// looks up; where it does, the word admits NOAMP, or before ( a call's PRIVATEREF alone
		return false
	case classOnly[w] && !r.inClass(k):
		drop, keyword = func(int) bool { return true }, true
	default:
		drop, keyword = func(x int) bool { return g.decided[x] || x == g.privateref }, true
	}
	for _, x := range set {
		if drop(x) {
			r.dead[[2]int{k, x}] = true
		}
	}
	return keyword
}

// subName keeps one of BAREWORD and PRIVATEREF for a sub's name at token k, as perl reads it: toke.c gives PRIVATEREF
// only after my sub or state sub, or where a my or state sub of that name, or a lexical export, is in scope (perl
// 5.45.0's -Dp shifts PRIVATEREF for both names of `my sub foo; sub foo {1}`, and BAREWORD for `our sub foo; sub foo
// {1}`; only the pinned debugging perl has -Dp, and 5.42.0 compiles each alike). Only under the loader's scope, which
// knows every lexical export.
func (r *resolver) subName(k int, set []int) {
	if r.scope.Loaded == nil || !r.is(k-1, "sub") || !slices.Contains(set, r.g.privateref) || !slices.Contains(set, r.g.bareword) {
		return
	}
	name := r.text(k)
	if r.is(k-2, "my") || r.is(k-2, "state") && r.features(k-2).On&lex.FeatureState != 0 {
		return
	}
	drop := r.g.privateref
	for _, d := range r.lexical[name] {
		if !d.our && d.from <= k && k < d.to {
			drop = r.g.bareword
		}
	}
	at := r.byte(k)
	for i, im := range r.scope.Imports {
		if im.Lexical && im.Name == name && im.Pos <= at && at < r.importEnd[i] {
			drop = r.g.bareword
		}
	}
	r.dead[[2]int{k, drop}] = true
}

// typedMy drops token k's reading as a my, our or state whose class name the token map has dropped (lex.Map) where a
// dereference follows it, alone or in its list: perl 5.42.0 refuses `my N::Sig %$s` ("Can't declare hash dereference").
// shortcut: with no class, `my %$s`, which perl refuses the same way, is accepted; drop the class test to refuse it too.
func (r *resolver) typedMy(k int, set []int) {
	raw := r.s.Raw
	if !slices.Contains(set, r.g.my) || k+1 >= r.n ||
		!slices.ContainsFunc(raw[r.s.Tokens[k].Index+1:r.s.Tokens[k+1].Index], func(t lexer.Token) bool { return t.Kind == lexer.Word }) {
		return
	}
	for j := k + 1; j < r.n && !r.is(j, ")"); j++ {
		if raw[r.s.Tokens[j].Index].Kind == lexer.DerefSigil && (j == k+1 || r.is(j-1, "(") || r.is(j-1, ",")) {
			r.dead[[2]int{k, r.g.my}] = true
		}
		if j == k+1 && !r.is(j, "(") {
			return
		}
	}
}

// attrArg drops token k's reading as an attribute's argument where a gap parts it from the attribute's name: toke.c
// reads an argument only where ( follows the name directly (yyl_colon's scan_str), so `sub f :lvalue ($x)` and
// `sub f :prototype ($)` have none, which the token table, reading no gaps, cannot tell. The argument is the ATTRLIST
// after a (, or a Prototype token the lexer scans whole.
//
// It also drops a word's reading as an attribute's name where the word touches the argument before it: toke.c wants
// space or a : there ("Invalid separator character"), as in `sub f :Foo(1)x {}`.
func (r *resolver) attrArg(k int, set []int) {
	if k > 0 && r.s.Raw[r.s.Tokens[k].Index].AttrName {
		if prev := r.s.Raw[r.s.Tokens[k-1].Index]; prev.Kind == lexer.Prototype && prev.End == r.s.Raw[r.s.Tokens[k].Index].Start {
			r.dead[[2]int{k, r.g.attrlist}] = true
		}
	}
	arg, name, x := k-1, k-2, r.g.attrlist
	if r.s.Raw[r.s.Tokens[k].Index].Kind == lexer.Prototype {
		arg, name, x = k, k-1, r.g.prototype
		if name >= 0 && !r.s.Raw[r.s.Tokens[name].Index].AttrName {
			return // a sub's own, `$x ? sub () {1} : sub () {0}`, though its : could begin an attribute
		}
	} else if !r.is(k-1, "(") {
		return
	}
	if name < 0 || !slices.Contains(set, x) || !slices.Contains(r.tab.TerminalSets[r.s.Tokens[name].TerminalSet], r.g.attrlist) {
		return
	}
	if r.s.Raw[r.s.Tokens[arg].Index].Start > r.s.Raw[r.s.Tokens[name].Index].End {
		r.dead[[2]int{k, x}] = true
	}
}

// inClass is whether token k is in a package a class statement declared before it, as HvSTASH_IS_CLASS reads PL_curstash.
func (r *resolver) inClass(k int) bool {
	at, ok := r.classes[r.pkg[k]]
	return ok && at < k
}

// What the word after a scope-decided one is to intuit_method: not a word;
// a word it takes for no class (a keyword, a declared sub, a word before =>,
// any word after a sub whose prototype opens with *, or any word after a
// filehandle, stdHandles); one it would take
// for the class; or one resolve cannot tell.
const (
	notWord = iota
	noClass
	isClass
	maybeClass
)

// word decides the scope-decided word at token k as yyl_just_a_word and the
// intuit_method it calls do: it drops the readings toke.c would not give it,
// and marks the token toke.c then lexes with PL_expect at XTERM.
func (r *resolver) word(k int) {
	g := r.g
	d, st := r.lookup(r.text(k), k)
	r.absent[k] = st == undeclared
	if st == unknown {
		if r.fileSlot(k) && !r.isWord(k+1) {
			// toke.c reads a filehandle slot's word before a non-word as a bareword or, were it a sub, a call: never a method
			r.dead[[2]int{k, g.methcall0}], r.dead[[2]int{k, g.methcall}] = true, true
		}
		return
	}
	cls := notWord
	if r.isWord(k + 1) {
		next := r.text(k + 1)
		_, nst := r.lookup(next, k+1)
		switch {
		case lexer.IsKeyword(next) || nst == declared || r.is(k+2, "=>") || strings.HasPrefix(strings.TrimLeft(d.proto, "( ;"), "*"),
			stdHandles[qualify(r.pkg[k], r.text(k))]:
			cls = noClass
		case nst == unknown:
			cls = maybeClass
		default:
			cls = isClass
		}
	}
	var keep []int
	switch {
	case st == declared && cls != notWord && cls != noClass && r.declaredPackage(r.text(k+1), k):
		fallthrough // intuit_method takes a declared sub for a method where the word after it names a package
	case st == undeclared && cls == isClass:
		keep = []int{g.methcall0, g.methcall} // a method: its class is forced, and the token after that is a term's
		r.named[k+1] = true
		r.drop(k+1, []int{g.bareword})
		r.xterm(k + 2)
	case st == declared:
		keep = r.called(k, d.proto)
		if cls == isClass || cls == maybeClass {
			// shortcut: a package or filehandle created outside the file (by a module it loads, or by naming
			// Foo::bar) also makes intuit_method take a declared sub before that word for a method, which resolve
			// cannot see, so both readings stand there; upgrade when parse exports the packages a file's uses create.
			keep = append(keep, g.methcall0, g.methcall)
		}
	case r.is(k+1, "{") && !r.fileSlot(k):
		keep = []int{g.methcall0} // a method whose indirect object is the block, after which a term is expected
		r.xterm(r.match[k+1] + 1)
	default:
		keep = []int{g.bareword}
		fh := r.fileSlot(k)
		if fh {
			r.xterm(k + 1) // a filehandle
		}
		if cls == maybeClass || cls == notWord && !fh {
			keep = append(keep, g.methcall0, g.methcall) // a word resolve cannot tell, or a method before a variable
		}
	}
	r.drop(k, keep)
}

// drop drops token k's scope-decided readings other than keep.
func (r *resolver) drop(k int, keep []int) {
	for _, x := range r.tab.TerminalSets[r.s.Tokens[k].TerminalSet] {
		if r.g.decided[x] && !slices.Contains(keep, x) {
			r.dead[[2]int{k, x}] = true
		}
	}
}

// declaredPackage is whether the file declares package name before token k, as gv_stashpvn would find it there.
func (r *resolver) declaredPackage(name string, k int) bool {
	at, ok := r.packages[name]
	return ok && at < k
}

// called is the reading a declared sub's name at token k takes by its
// prototype, as yyl_constant_op and yyl_subproto give it, marking the token
// after it when that reading leaves PL_expect at XTERM.
//
// shortcut: wherever a branch below leaves a term expected (no prototype, or $, ;$, _, +, *, @, %, $$ and the like),
// toke.c's XTERM reads a { after the call as an anonymous hash, which internal/lexer opens as a block unless its first
// item is followed by , or => (01a1e9a2), so the forest has no reading of sub foo; foo {1}; and it is refused; upgrade
// when the lexer reads that { as perl does (TestResolveKnownLimits).
func (r *resolver) called(k int, proto string) []int {
	g := r.g
	if proto == "" {
		r.xterm(k + 1)
		return []int{g.noamp}
	}
	p := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(proto, "("), ")"), " ", "")
	if p == "" {
		return []int{g.bareword, g.func0sub} // a constant, or a sub of no arguments: either completes a term
	}
	p = strings.TrimLeft(p, ";")
	switch {
	case len(p) == 1 && strings.ContainsAny(p, "$_*+"), len(p) == 2 && p[0] == '\\',
		strings.HasPrefix(p, `\[`) && strings.IndexByte(p, ']') == len(p)-1:
		r.xterm(k + 1)
		return []int{g.uniopsub}
	case strings.HasPrefix(p, "&") && r.is(k+1, "{"):
		r.xterm(r.match[k+1] + 1)
		return []int{g.lstopsub}
	}
	r.xterm(k + 1)
	return []int{g.noamp}
}

// fileSlot is whether token k is where a list operator taking a filehandle
// reads one: right after it, or after its (.
func (r *resolver) fileSlot(k int) bool {
	p := k - 1
	if r.is(p, "(") {
		p--
	}
	if p < 0 || !fileOps[strings.TrimPrefix(r.text(p), "CORE::")] {
		return false
	}
	set := r.tab.TerminalSets[r.s.Tokens[p].TerminalSet]
	return slices.Contains(set, r.g.lstop) || slices.Contains(set, r.g.fn)
}

// termAfter reads the token after token k by the PL_expect k leaves, where the token table, which reads no operator's
// arguments, gives it an infix reading beside a term's. After a named operator (toke.c's UNI, UNIDOR, LOP, OLDLOP and
// LOOPX, and require) it is XTERM or a kin of it, so `ref - 1` and `return *x` read a term. After a comma it is XTERM
// too: `push @a, -1`. There an operator that begins no term stands, since a list may end in a comma: perl 5.42.0
// compiles `substr $x, 0, 1, = 1` as an assignment to the substr.
// An attribute's name is read as the named operator it spells: perl 5.42.0 refuses `my $x : shift - 1` either way.
func (r *resolver) termAfter(k int, set []int) {
	g := r.g
	if slices.Contains(set, g.comma) {
		r.expect(k+1, func(x int) bool { return !g.infix[x] })
		return
	}
	named := false
	for _, x := range set {
		switch {
		case x == g.attrlist, r.dead[[2]int{k, x}]:
		case x == g.uniop, x == g.lstop, x == g.loopex, x == g.require:
			named = true
		default:
			return
		}
	}
	if !named {
		return
	}
	switch niladic, sure := r.override(k); {
	case !niladic:
		r.xterm(k + 1)
	case sure:
		r.expect(k+1, func(x int) bool { return g.infix[x] })
	}
}

// override is whether a sub that takes the place of the named operator at token k has an empty prototype, so that an
// operator follows it, and whether resolve is sure of that sub: perl takes one imported into the package, or one in
// CORE::GLOBAL, and for lock any sub of the name, and none for a word that parses as itself (TokenTable.Strong).
// shortcut: an import of prototype () is not sure, since the Scope does not say whether perl marks it imported
// (GvIMPORTED_CV), nor is a CORE::GLOBAL sub, so both readings stand after either; upgrade when the loader records it.
func (r *resolver) override(k int) (niladic, sure bool) {
	w := r.text(k)
	if r.tab.Tokens.Strong(w) {
		return false, false
	}
	im, imported := r.imported(w, k)
	if d, own := latest(r.subs[qualify(r.pkg[k], w)], k); own && (w == "lock" || imported) && (!imported || r.byte(d.from) >= im.Pos) {
		return emptyProto(d.proto), true
	}
	if imported {
		return emptyProto(im.Prototype), w == "lock"
	}
	at, ok := r.globals()[w]
	return ok && at < k, false
}

// emptyProto is whether proto, as written, is an empty prototype: perl drops the white space inside one.
func emptyProto(proto string) bool { return strings.Join(strings.Fields(proto), "") == "()" }

// globals are the named operators the file gives a CORE::GLOBAL sub of prototype (), written `*CORE::GLOBAL::hex = sub ()`,
// each by the first token it is given one at.
// shortcut: no other way of writing it is seen, and a term is read after the operator; upgrade when the loader records
// what CORE::GLOBAL holds.
func (r *resolver) globals() map[string]int {
	if r.global == nil {
		r.global = map[string]int{}
		for k := range r.n {
			if w, ok := strings.CutPrefix(r.text(k), "CORE::GLOBAL::"); ok && r.is(k-1, "*") && r.is(k+1, "=") && k+3 < r.n && emptyProto(r.text(k+3)) {
				if _, seen := r.global[w]; !seen {
					r.global[w] = k
				}
			}
		}
	}
	return r.global
}

// xterm marks token p as lexed with PL_expect at XTERM: where it can begin a
// term, toke.c reads it as one, so its other readings are dropped.
func (r *resolver) xterm(p int) {
	r.expect(p, func(x int) bool { return r.g.term[x] })
}

// repeats is whether token k is an x that may be the repetition operator: toke.c looks x up only where no operator is
// expected (KEY_x), so scope decides nothing of it here, and an x after the operator is a word. A block's } may start a
// statement, so x after one is decided as a word is, and keeps MULOP; so is an x after such an x (`do {1} x x`).
func (r *resolver) repeats(k int, set []int) bool {
	if !r.is(k, "x") || !slices.Contains(set, r.g.mulop) || r.dead[[2]int{k, r.g.mulop}] {
		return false
	}
	if r.lists[k] {
		r.dead[[2]int{k, r.g.mulop}] = true
		return false
	}
	before := r.tab.TerminalSets[r.s.Tokens[k-1].TerminalSet]
	if !slices.Contains(before, r.g.func0) && !slices.Contains(before, r.g.func0op) && (r.feature(k-1, before) ||
		strings.HasPrefix(r.text(k-1), "CORE::") && !slices.ContainsFunc(before, func(x int) bool { return !r.g.keyword[x] })) {
		r.dead[[2]int{k, r.g.mulop}] = true // after a keyword that is no term, its feature on or CORE:: before it, x is a name or starts a term: `method x {1}`
		return false
	}
	if r.s.Raw[r.s.Tokens[k-1].Index].OpensBlock || r.afterX == k {
		r.afterX = k + 1
		return false
	}
	if _, st := r.lookup(r.text(k-1), k-1); st != unknown {
		r.drop(k, nil) // else the word before may be a call, whose argument x is
		if r.is(k+1, "x") {
			r.xterm(k + 1)
		}
	}
	return true
}

// expect drops token p's readings but those keep holds, where p can begin a term and keep holds one of them.
// A feature keyword's own readings stand, for feature decides them: toke.c reads `when` as the statement modifier after
// `next` as after any term.
func (r *resolver) expect(p int, keep func(x int) bool) {
	if p <= 0 || p >= r.n {
		return
	}
	set := r.tab.TerminalSets[r.s.Tokens[p].TerminalSet]
	if !slices.ContainsFunc(set, func(x int) bool { return r.g.term[x] }) || !slices.ContainsFunc(set, keep) { // a term-only token stays: internal/lexer reads `hex & 3` as a call whatever hex is
		return
	}
	for _, x := range set {
		if !keep(x) && !r.g.keyword[x] {
			r.dead[[2]int{p, x}] = true
		}
	}
	r.named[p+1] = r.is(p, "*") // yyl_star's glob sigil: scan_ident takes the word after it as the glob's name
}

// pluginGrammar is the PLUGIN_* terminals by symbol id and by name, and by terminal set id whether a set holds one.
type pluginGrammar struct {
	is, sets []bool
	id       map[string]int
}

func buildPluginGrammar(tab *grammar.Tables) *pluginGrammar {
	g := &pluginGrammar{is: make([]bool, len(tab.Symbols)), sets: make([]bool, len(tab.TerminalSets)), id: map[string]int{}}
	for x, sym := range tab.Symbols {
		if sym.Terminal && strings.HasPrefix(sym.Name, "PLUGIN_") {
			g.is[x], g.id[sym.Name] = true, x
		}
	}
	for i, set := range tab.TerminalSets {
		g.sets[i] = slices.ContainsFunc(set, func(x int) bool { return g.is[x] })
	}
	return g
}

// libraryOperators drops from f each PLUGIN_* reading but the one toke.c's tokentype_for_plugop gives the library
// operator of the token's spelling whose use ends before it (the last such), then every alternative left without a
// derivation. It returns what prune does. A parse narrows the lattice instead (narrow); this is for a forest built before
// its scope was known (Resolved), and V1's pass.
func libraryOperators(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
	r, _ := deadPlugins(tab, s, src, scope)
	if len(r.dead) == 0 {
		return -1
	}
	return r.prune(f)
}

// deadPlugins is a resolver of s whose dead are libraryOperators' (token, terminal) pairs, read from the token stream
// and the scope alone; kept is whether a token keeps such a reading.
func deadPlugins(tab *grammar.Tables, s *lex.Stream, src []byte, scope Scope) (r *resolver, kept bool) {
	g := grammar.Derived(tab, buildPluginGrammar)
	r = &resolver{tab: tab, s: s, src: src, n: len(s.Tokens), dead: map[[2]int]bool{}}
	dead := g.dead(s.Raw, src, scope)
	for k, t := range s.Tokens {
		if !g.sets[t.TerminalSet] {
			continue
		}
		gone := dead(t)
		for _, x := range tab.TerminalSets[t.TerminalSet] {
			if gone(x) {
				r.dead[[2]int{k, x}] = true
			} else if g.is[x] {
				kept = true
			}
		}
	}
	return r, kept
}

// dead is, for a token of raw, whether scope drops its reading as terminal x: a PLUGIN_* one that is not kept. The
// lattice a parse recognizes and a forest built un-narrowed both lose what it says, and nothing else.
func (g *pluginGrammar) dead(raw []lexer.Token, src []byte, scope Scope) func(lex.Token) func(x int) bool {
	ends := operatorEnds(raw, src, scope.LibraryOperators)
	return func(t lex.Token) func(int) bool {
		keep := g.kept(raw[t.Index], src, scope.LibraryOperators, ends)
		return func(x int) bool { return g.is[x] && x != keep }
	}
}

// kept is the PLUGIN_* terminal kept for the word t, the level of the latest of ops of its name in scope at its byte,
// each from its Pos to its end in ends, or -1 for none or where that latest is a no's.
func (g *pluginGrammar) kept(t lexer.Token, src []byte, ops []LibraryOperator, ends []int) int {
	keep, at := -1, -1
	for i, op := range ops {
		if op.Pos <= t.Start && t.Start < ends[i] && op.Pos >= at && op.Name == string(src[t.Start:t.End]) {
			keep, at = g.id[grammar.LibraryTerminal(op.Level)], op.Pos
			if op.Off {
				keep = -1
			}
		}
	}
	return keep
}

// narrow is s's lattice with libraryOperators' dead readings left out of each token's set, before recognition, and
// whether any was: a narrowed set the tables lack takes recognize.SetID's id, and the stream keeps its own sets.
func narrow(tab *grammar.Tables, s *lex.Stream, src []byte, scope Scope) (*lex.Lattice[lex.None], bool) {
	return narrowLattice(tab, lex.Linear(s), s.Raw, src, scope)
}

// narrowLattice is narrow over l, a lattice whose tokens index raw: each edge is narrowed by its own token, read
// from raw and its own set, never by its index, so two edges from one byte narrow apart. It writes l's edges.
func narrowLattice(tab *grammar.Tables, l *lex.Lattice[lex.None], raw []lexer.Token, src []byte, scope Scope) (*lex.Lattice[lex.None], bool) {
	g := grammar.Derived(tab, buildPluginGrammar)
	dead := g.dead(raw, src, scope)
	narrowed := slices.ContainsFunc(l.Edges, func(e lex.Edge) bool {
		return g.sets[e.Token.TerminalSet] && slices.ContainsFunc(tab.TerminalSets[e.Token.TerminalSet], dead(e.Token))
	})
	if !narrowed {
		return l, false
	}
	for k, e := range l.Edges {
		if g.sets[e.Token.TerminalSet] {
			l.Edges[k].Token.TerminalSet = recognize.SetID(tab, slices.DeleteFunc(slices.Clone(tab.TerminalSets[e.Token.TerminalSet]), dead(e.Token)))
		}
	}
	return l, true
}

// Narrow is s's lattice narrowed to the library operators scope brings in, as Parse recognizes it (narrow), for the
// ratchet's direct recognize.Recognize callers.
func Narrow(tab *grammar.Tables, s *lex.Stream, src []byte, scope Scope) *lex.Lattice[lex.None] {
	l, _ := narrow(tab, s, src, scope)
	return l
}

// statementEnd is the byte after the statement starting at byte at: its ; outside brackets, the } closing a BEGIN
// block, or the } closing the block around it.
func (r *resolver) statementEnd(at int) int {
	k, _ := slices.BinarySearchFunc(r.s.Tokens, at, func(t lex.Token, at int) int { return r.s.Raw[t.Index].Start - at })
	begin, depth := r.is(k, "BEGIN"), 0
	for ; k < r.n; k++ {
		switch t := r.s.Raw[r.s.Tokens[k].Index]; {
		case t.Kind == lexer.Semicolon && depth == 0:
			return t.End
		case t.Kind == lexer.CloseBracket:
			if depth--; depth < 0 || depth == 0 && begin {
				return t.End
			}
		case r.is(k, "(") || r.is(k, "[") || r.is(k, "{"):
			depth++
		}
	}
	return len(r.src)
}

// StatementEnd is the byte after the statement of src starting at byte at, as statementEnd reads it from the chart's
// tokens: for a caller converting a fact that gives where its statement starts (RD's library operator's From) into one
// that applies from where it ends.
func StatementEnd(tab *grammar.Tables, src []byte, at int) int {
	s, _ := lex.Lex(src, tab.Tokens)
	r := &resolver{tab: tab, s: s, src: src, n: len(s.Tokens)}
	return r.statementEnd(at)
}

// prune unlinks every alternative a dropped reading leaves without a
// derivation. It returns -1 where the root keeps one, else the byte of the dropped reading that stops the alternatives
// that get furthest, as perl's own error stands where its one parse stops: the `block` of `sub f { block 'a' => 1 }`,
// though `sub` has a dropped reading too. It sets r.wants from the dropped readings reached from the root through nodes
// left without a derivation.
func (r *resolver) prune(f *Forest) int {
	const (
		onPath = 1 + iota
		live
		gone
	)
	state := make([]uint8, len(f.Nodes))
	var keep func(n int32) bool
	keep = func(n int32) bool {
		switch state[n] {
		case live:
			return true
		case gone, onPath: // a node met again on its own path has no derivation there
			return false
		}
		nd := f.Nodes[n]
		if nd.Alt == 0 {
			if r.dead[[2]int{int(nd.From), int(nd.Sym)}] && nd.To == nd.From+1 {
				state[n] = gone
				return false
			}
			state[n] = live
			return true
		}
		state[n] = onPath
		var first, last int32
		for x := nd.Alt; x != 0; {
			a, next := f.Alts[x], f.Alts[x].Next
			if (a.Left == 0 || keep(a.Left)) && (a.Right == 0 || keep(a.Right)) {
				if first == 0 {
					first = x
				} else {
					f.Alts[last].Next = x
				}
				last = x
			}
			x = next
		}
		if first == 0 {
			state[n] = gone
			return false
		}
		f.Alts[last].Next = 0
		f.Nodes[n].Alt, state[n] = first, live
		return true
	}
	if keep(f.Root) {
		return -1
	}
	const none = -1 // where only a node on its own path stops an alternative
	stops := map[int32]int{}
	// walk is the token the furthest of n's alternatives stop at, each at the first of its parts that does, and r.n where
	// n keeps a derivation.
	var walk func(n int32) int
	walk = func(n int32) int {
		if n == 0 || keep(n) {
			return r.n
		}
		if at, ok := stops[n]; ok {
			return at
		}
		stops[n] = none
		if nd := f.Nodes[n]; nd.Alt == 0 {
			k, x := int(nd.From), int(nd.Sym)
			if r.g != nil { // libraryOperators' prune reads no words
				if r.g.keyword[x] || x == r.g.noamp && r.absent[k] {
					r.wants = append(r.wants, Want{r.byte(k), r.text(k), r.pkg[k]})
				}
			}
			stops[n] = k
			return k
		}
		at := none
		for x := f.Nodes[n].Alt; x != 0; x = f.Alts[x].Next {
			at = max(at, min(walk(f.Alts[x].Left), walk(f.Alts[x].Right)))
		}
		stops[n] = at
		return at
	}
	at := walk(f.Root)
	slices.SortFunc(r.wants, func(a, b Want) int { return a.Byte - b.Byte })
	return r.s.Raw[r.s.Tokens[max(at, 0)].Index].Start
}

// text is token k's text.
func (r *resolver) text(k int) string {
	t := r.s.Raw[r.s.Tokens[k].Index]
	return string(r.src[t.Start:t.End])
}

// is is whether token k exists and is s.
func (r *resolver) is(k int, s string) bool {
	if k < 0 || k >= r.n {
		return false
	}
	t := r.s.Raw[r.s.Tokens[k].Index]
	return string(r.src[t.Start:t.End]) == s
}

// isWord is whether token k exists and is a word.
func (r *resolver) isWord(k int) bool {
	return k >= 0 && k < r.n && r.s.Raw[r.s.Tokens[k].Index].Kind == lexer.Word
}

// LibraryOperators is ParseWith's library-operator stage (libraryOperators), exported for the ratchet's stage keys.
func LibraryOperators(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
	return libraryOperators(tab, f, s, src, scope)
}

// Resolve is ParseWith's resolve stage (resolve), exported for the ratchet's stage keys.
func Resolve(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
	return resolve(tab, f, s, src, scope)
}
