// ABOUTME: Build, then load: a file's forest built before scope, its use statements and BEGIN blocks read from it.
// ABOUTME: A BEGIN block's requires, imports and glob aliases apply at its end; a loaded file's own top-level ones apply to it.

package load

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/parse"
)

// File is a file's forest built before any scope (M1a residual A4): lexed, recognized un-narrowed, since no library
// operator is in scope until its use statements load, and built. Forest is nil where the chart refuses the file, and
// Refusal says where and why. Parsing the file under the scope Load gives, narrowed to its library operators, is the
// caller's (forest.Parse).
type File struct {
	Forest  *forest.Forest
	Stream  *lex.Stream
	Refusal forest.Refusal
	src     []byte
	tab     *grammar.Tables
}

// Build builds src's forest with perly's embedded tables, before loading anything.
func Build(src []byte) *File {
	tab, err := recognize.Embedded()
	if err != nil {
		return &File{src: src, Refusal: forest.Refusal{Reason: err.Error()}}
	}
	return build(tab, src, false)
}

// build is src's forest over tab: un-narrowed, or, where narrowed, narrowed to an empty scope, which is all the scope
// of a module the loader parses holds.
func build(tab *grammar.Tables, src []byte, narrowed bool) *File {
	out := &File{src: src, tab: tab}
	r := recognize.New(tab, recognize.Options{})
	if err := r.Err(); err != nil {
		out.Refusal = forest.Refusal{Reason: err.Error()}
		return out
	}
	s, unmapped := lex.Lex(src, tab.Tokens)
	out.Stream = s
	l := lex.Linear(s)
	if narrowed {
		l = forest.Narrow(tab, s, src, forest.Scope{})
		narrowed = slices.ContainsFunc(l.Edges, func(e lex.Edge) bool {
			return e.Token.TerminalSet != s.Tokens[e.From].TerminalSet
		})
	}
	c, err := recognize.Recognize(r, l)
	switch {
	case err != nil:
		out.Refusal = forest.Refusal{Reason: err.Error()}
	case !c.Accepted():
		out.Refusal = forest.ChartRefusal(tab, r, c, s, l, len(src), unmapped, narrowed)
	default:
		out.Forest = forest.Build(tab, c, l)
	}
	return out
}

// Load resolves the file's use statements and BEGIN blocks, read from its forest, with dirs as -I and no perl
// resolved: LoadINC(INC{Include: dirs}).
func (f *File) Load(dirs ...string) *Result {
	return f.LoadINC(INC{Include: dirs})
}

// LoadINC resolves the file's use statements and BEGIN blocks, read from its forest, locating each module as perl
// does on the invocation's @INC (inc) after the embedded `.tpm` files. A file the chart refuses loads nothing.
func (f *File) LoadINC(inc INC) *Result {
	return newSession(inc, parse.DeclarationFile).loadFile(f)
}

// loadFile is Load's work: the file's statements, as the top-level file's.
func (s *session) loadFile(b *File) *Result {
	if b.Forest == nil {
		return s.res
	}
	f := scan(b.src)
	st := b.statements(f, false)
	sc := s.imports(f, st, "")
	if err := s.res.Error; err != nil {
		err.Line = 1 + strings.Count(string(b.src[:min(err.Pos, len(b.src))]), "\n")
		s.res = &Result{Loaded: s.res.Loaded, Error: err}
		return s.res
	}
	s.res.Decls, s.res.Defined, s.res.Hints, s.res.Operators, s.res.Unread = sc.decls, sc.defined, sc.hints, sc.ops, sc.unread
	for _, blk := range st.begins {
		if len(blk.skip) > 0 {
			s.res.Skipped = append(s.res.Skipped, Skipped{Line: blk.line, Pos: blk.end, Package: blk.pkg, Reason: strings.Join(blk.skip, "; ")})
		}
	}
	return s.res
}

// Skipped is a BEGIN block whose effects were not read (residual F7): its line, the byte it ends at, the package in
// force there, and why.
type Skipped struct {
	Line    int
	Pos     int
	Package string
	Reason  string
}

// effectKind is what one statement of a BEGIN block, or of a loaded file's top level, does.
type effectKind int

const (
	requireEffect effectKind = iota + 1 // require 'FILE.pl'
	importEffect                        // CLASS->import(LIST), CLASS->unimport(LIST) of a pragma
	globEffect                          // *name = TARGET
	incEffect                           // $INC{'M.pm'} = ...
	libEffect                           // unshift @INC, LIST
	loadEffect                          // require MODULE, in a BEGIN block
)

// effect is one statement's effect: the file a require reads or a %INC write names, the class and list an import gives
// or the list an unshift puts on @INC, or the name a glob assignment declares, in package pkg, and the sub it aliases
// ("" for none read), "-" for a variable's reference, anonSub for `sub {...}`. why is what makes a %INC write or an
// unshift not computed.
type effect struct {
	why          string
	kind         effectKind
	path         string
	class        string
	list         []item
	listGiven    bool
	method       string // an import's: "import" or "unimport"
	name, target string
	whole        bool // a glob assignment's target is a glob, `*name = *target`
	pkg          string
	end          int // the byte its statement ends at, for a loaded file's top level
}

// anonSub is a glob assignment's target where it is `sub {...}`, a sub with no prototype.
const anonSub = "{}"

// beginBlock is one BEGIN block: its first token's index among the scanner's tokens, the byte after its }, its line,
// the package in force, the effects read in order and why any were not.
type beginBlock struct {
	at, end, line int
	pkg           string
	effects       []effect
	skip          []string
}

// statements are a file's use statements (the scanner's, as the forest holds them), its BEGIN blocks, its named subs
// with their positions, for a glob alias's target, and its top-level effects, with why a glob assignment among them
// was not read (topSkip).
type statements struct {
	f       *file
	b       *File
	sr      *stmtReader
	begins  []beginBlock
	subs    []fileSub
	top     []effect
	topSkip []string
}

// fileSub is a named sub the file declares: its qualified name, prototype, the byte its statement starts at and its
// statement's node in the forest.
type fileSub struct {
	name, proto string
	at          int
	node        int32
}

// statements reads f's use statements and BEGIN blocks from the forest: it keeps the scanner's uses that the forest
// holds as use statements, and reads each BEGIN block's statements as statements.
func (b *File) statements(f *file, loaded bool) *statements {
	tab, fo := b.tab, b.Forest
	id := func(name string) int32 { return int32(sym(tab, name)) }
	barestmt, utilize, subStmt, sigStmt := id("barestmt"), id("bare_statement_utilize"), id("bare_statement_sub_traditional"), id("bare_statement_sub_signature")
	star := id("star")
	r := &forestReader{tab: tab, f: fo, s: b.Stream, src: b.src, file: f, facts: &Facts{Protos: map[string]string{}}, globs: map[int]int{}}
	r.must = mandatory(fo, func(sym int32) bool { return sym == subStmt || sym == sigStmt })
	r.layout()

	// scan's token index by byte, and the package in force at each.
	index := map[int]int{}
	for k, t := range f.toks {
		index[t.start] = k
	}
	pkgs := f.packages()
	pkgAt := func(k int) string {
		if j, ok := index[r.tok(k).Start]; ok {
			return pkgs[j]
		}
		return "main"
	}

	st := &statements{f: f, b: b}
	uses := map[int]bool{}
	var begins []int32
	seen := make([]bool, len(fo.Nodes))
	seen[fo.Root] = true
	for work := []int32{fo.Root}; len(work) > 0; {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		switch nd := fo.Nodes[n]; nd.Sym {
		case utilize:
			uses[r.tok(int(nd.From)).Start] = true
		case star:
			r.globs[int(nd.From)] = int(nd.To)
		case subStmt, sigStmt:
			if r.isPhaser(int(nd.From), "BEGIN") {
				begins = append(begins, n)
			} else if slices.ContainsFunc(laterPhasers, func(w string) bool { return r.isPhaser(int(nd.From), w) }) {
				// a phaser's block is no sub of its name: on 5.42.0, `sub END {}` leaves `'M::END'->new` a class
			} else if name, proto, ok := r.namedSub(n); ok {
				if !strings.Contains(name, "::") {
					name = pkgAt(int(nd.From)) + "::" + name
				}
				st.subs = append(st.subs, fileSub{name, proto, r.tok(int(nd.From)).Start, n})
			}
		}
		for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 && !seen[k] {
					seen[k] = true
					work = append(work, k)
				}
			}
		}
	}
	f.uses = slices.DeleteFunc(f.uses, func(u use) bool { return !uses[f.toks[u.at].start] })
	slices.SortFunc(begins, func(a, c int32) int { return int(fo.Nodes[a].From - fo.Nodes[c].From) })
	// `sub BEGIN {...}` is a traditional and a signature sub statement over one span: one block
	begins = slices.CompactFunc(begins, func(a, c int32) bool {
		return fo.Nodes[a].From == fo.Nodes[c].From && fo.Nodes[a].To == fo.Nodes[c].To
	})
	slices.SortFunc(st.subs, func(a, c fileSub) int { return a.at - c.at })

	sr := &stmtReader{r: r, barestmt: barestmt, kinds: map[int32]string{}, pkgAt: pkgAt}
	st.sr = sr
	for _, name := range []string{"bare_statement_block", "bare_statement_expression", "bare_statement_package_definition",
		"bare_statement_sub_traditional", "bare_statement_sub_signature", "bare_statement_utilize", "bare_statement_null",
		"bare_statement_package_declaration", "bare_statement_phaser", "bare_statement_format", "bare_statement_class_declaration",
		"bare_statement_class_definition", "bare_statement_field_declaration", "bare_statement_yadayada",
		"bare_statement_if", "bare_statement_unless", "bare_statement_for", "bare_statement_while", "bare_statement_until"} {
		sr.kinds[id(name)] = name
	}
	spans := map[int64]bool{}
	for _, n := range begins {
		spans[span(fo, n)] = true
	}
	sure := certain(fo, fo.Root, func(n int32) bool {
		return (fo.Nodes[n].Sym == subStmt || fo.Nodes[n].Sym == sigStmt) && spans[span(fo, n)]
	})
	for _, n := range begins {
		nd := fo.Nodes[n]
		blk := beginBlock{end: r.tok(int(nd.To) - 1).End, line: r.line(int(nd.From)), pkg: pkgAt(int(nd.From))}
		if j, ok := index[r.tok(int(nd.From)).Start]; ok {
			blk.at = j
		}
		if !sure[span(fo, n)] {
			blk.skip = []string{"the block reads more than one way"}
		} else {
			blk.effects, blk.skip = sr.read(n, true)
		}
		st.begins = append(st.begins, blk)
	}
	if loaded {
		st.top, st.topSkip = sr.read(fo.Root, false)
	}
	return st
}

// laterPhasers are the phaser words other than BEGIN, whose blocks define no sub.
var laterPhasers = []string{"END", "INIT", "CHECK", "UNITCHECK", "ADJUST"}

// isPhaser is whether a sub statement starting at token k is the phaser word's block, `word {` or `sub word {`.
func (r *forestReader) isPhaser(k int, word string) bool {
	if r.text(k) == "sub" {
		k++
	}
	return r.text(k) == word && r.text(k+1) == "{"
}

// namedSub is a sub statement's name and prototype, as readForest reads one; ok is false for a lexical sub or none.
func (r *forestReader) namedSub(n int32) (name, proto string, ok bool) {
	if t := r.text(int(r.f.Nodes[n].From)); t == "my" || t == "state" {
		return "", "", false
	}
	r.facts = &Facts{Protos: map[string]string{}, uncertain: "-"}
	r.sub(n)
	for name, proto := range r.facts.Protos {
		return name, proto, true
	}
	return "", "", false
}

// stmtReader reads the statements of a BEGIN block, or of a file's top level, as statements.
type stmtReader struct {
	r        *forestReader
	barestmt int32
	kinds    map[int32]string
	pkgAt    func(k int) string
}

// read is the effects of the statements under node n, in source order, and why any were not read. In a BEGIN block
// (begin) a statement that may define names unread is a reason; at a loaded file's top level only a glob assignment
// not read is, and the rest are passed over.
func (sr *stmtReader) read(n int32, begin bool) (effects []effect, skip []string) {
	fo := sr.r.f
	sure := certain(fo, n, func(m int32) bool { return fo.Nodes[m].Sym == sr.barestmt && sr.r.hasEffectHead(int(fo.Nodes[m].From)) })
	for _, m := range sr.stmts(n) {
		e, why, inner := sr.statement(m, begin)
		if inner >= 0 {
			// shortcut: a bare block's statements are judged certain within the block, not within the whole; upgrade
			// if a bare block in a BEGIN block is found read two ways.
			es, ws := sr.read(inner, begin)
			effects, skip = append(effects, es...), append(skip, ws...)
			continue
		}
		glob := e != nil && e.kind == globEffect || strings.Contains(why, globAssignment)
		if why == "" && e != nil && !sure[span(fo, m)] {
			why = "line " + strconv.Itoa(sr.r.line(int(fo.Nodes[m].From))) + " reads more than one way"
			e = nil
		}
		if why != "" && (begin || glob) {
			skip = append(skip, why)
		}
		if e != nil {
			effects = append(effects, *e)
		}
	}
	return effects, skip
}

// stmts are the statement nodes under node n, not inside another, in source order; n itself is not one.
func (sr *stmtReader) stmts(n int32) []int32 {
	fo := sr.r.f
	var stmts []int32
	seen := map[int32]bool{n: true}
	for work := []int32{n}; len(work) > 0; {
		m := work[len(work)-1]
		work = work[:len(work)-1]
		if m != n && fo.Nodes[m].Sym == sr.barestmt {
			stmts = append(stmts, m)
			continue
		}
		for x := fo.Nodes[m].Alt; x != 0; x = fo.Alts[x].Next {
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 && !seen[k] {
					seen[k] = true
					work = append(work, k)
				}
			}
		}
	}
	slices.SortFunc(stmts, func(a, b int32) int { return int(fo.Nodes[a].From - fo.Nodes[b].From) })
	return stmts
}

// kind is a statement node's kind, one of kinds' names ("" for another), and the node holding it.
func (sr *stmtReader) kind(m int32) (kind string, child int32) {
	fo := sr.r.f
	for x := fo.Nodes[m].Alt; x != 0; x = fo.Alts[x].Next {
		if k := fo.Alts[x].Right; k != 0 {
			if name, ok := sr.kinds[fo.Nodes[k].Sym]; ok || kind == "" {
				kind, child = name, k
			}
		}
	}
	return kind, child
}

// statement reads one statement node: its effect, why it was not read, or the node whose statements are opened in
// its place (a bare block, or at the top level a package block; -1 for none).
func (sr *stmtReader) statement(m int32, begin bool) (e *effect, why string, inner int32) {
	r, fo := sr.r, sr.r.f
	kind, child := sr.kind(m)
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	line := strconv.Itoa(r.line(from))
	switch kind {
	case "bare_statement_block":
		return nil, "", child
	case "bare_statement_package_definition":
		if !begin {
			return nil, "", child
		}
	case "bare_statement_expression":
		return sr.expression(from, to, begin, line)
	case "bare_statement_sub_traditional", "bare_statement_sub_signature", "bare_statement_utilize", "bare_statement_null",
		"bare_statement_package_declaration", "bare_statement_phaser", "bare_statement_format", "bare_statement_yadayada",
		"bare_statement_class_declaration", "bare_statement_field_declaration":
		// a sub's body does not run, a BEGIN block is read as its own, a use is the scanner's
		return nil, "", -1
	}
	if why := r.unreadDefinition(from, to, begin); why != "" {
		return nil, "line " + line + ": " + why + " under " + r.text(from), -1
	}
	return nil, "", -1
}

// unreadDefinition says what among tokens from to to may define names the loader does not read (mayDefine), or a glob
// assigned there not read as a statement's own; at a loaded file's top level, where only the latter is a reason, it is
// said first. "" for neither.
func (r *forestReader) unreadDefinition(from, to int, begin bool) string {
	what := r.mayDefine(from, to)
	if len(r.assignedGlobs(from, to)) > 0 && (!begin || what == "") {
		what = globAssignment + " not read"
	}
	return what
}

// globAssignment names a literal glob assignment in a reason a statement was not read.
const globAssignment = "a glob assignment"

// assignedGlobs are the globs among tokens from to to that are assigned, by their * token: `*x = ...`, `*{...} = ...`,
// `*$x = ...`, or one of a list assigned, `(*x, *y) = ...`. A glob made local is restored, so it is none.
func (r *forestReader) assignedGlobs(from, to int) []int {
	var out []int
	for k := from; k < to; k++ {
		end, ok := r.globs[k]
		if !ok || r.text(k-1) == "local" {
			continue
		}
		if t := r.text(end); t == "=" || (t == "," || t == ")") && r.listAssigned(k) {
			out = append(out, k)
		}
	}
	return out
}

// listAssigned is whether token k is in a parenthesized list that is assigned, `(... k ...) = ...`.
func (r *forestReader) listAssigned(k int) bool {
	open := -1
	for j, depth := k-1, 0; j >= 0; j-- {
		switch t := r.text(j); {
		case r.tok(j).Kind == lexer.CloseBracket:
			depth++
		case t == "(" || t == "[" || t == "{":
			if depth == 0 {
				open = j
			}
			depth--
		}
		if open >= 0 {
			break
		}
	}
	if open < 0 || r.text(open) != "(" {
		return false
	}
	for j, depth := open, 0; j < len(r.s.Tokens); j++ {
		switch t := r.text(j); {
		case r.tok(j).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(j).Kind == lexer.CloseBracket:
			if depth--; depth == 0 {
				return r.text(j+1) == "="
			}
		}
	}
	return false
}

// expression reads an expression statement over tokens from to to.
func (sr *stmtReader) expression(from, to int, begin bool, line string) (*effect, string, int32) {
	r := sr.r
	end := r.tok(to - 1).End
	if r.text(to-1) == ";" {
		to--
	}
	guarded := ""
	for k, depth := from, 0; k < to; k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			depth--
		case depth == 0 && k > from && r.tok(k).Kind == lexer.Word && statementModifiers[t]:
			guarded = t
		}
	}
	at := func(why string) string { return "line " + line + ": " + why }
	head := r.text(from)
	switch {
	case head == "require" && from+1 < to:
		if guarded != "" {
			return nil, at("a require guarded by " + guarded), -1
		}
		arg := r.tok(from + 1)
		if from+2 < to && r.text(from+2) != "or" && r.text(from+2) != "||" {
			return nil, at("a require of a computed name"), -1
		}
		switch arg.Kind {
		case lexer.Word:
			if !tpm.Pragmas[r.text(from+1)] {
				// require MODULE imports nothing, but loading it runs its top level, its hint calls and definitions
				return &effect{kind: loadEffect, class: r.text(from + 1), end: end}, "", -1
			}
			return nil, "", -1
		case lexer.Quote:
			it := quoteItem(r.text(from + 1))
			if it.kind != str || r.text(from + 1)[0] == '"' && strings.ContainsAny(it.str, "$@") {
				return nil, at("a require of a computed name"), -1
			}
			if !isRequiredPath(it.str) {
				return nil, "", -1
			}
			return &effect{kind: requireEffect, path: it.str, end: end}, "", -1
		}
		return nil, at("a require of a computed name"), -1
	case from+2 < to && r.tok(from).Kind == lexer.Word && r.text(from+1) == "->" && importMethods[r.text(from+2)] != "":
		class := strings.TrimSuffix(head, "::")
		method, into := importMethods[r.text(from+2)], strings.Contains(r.text(from+2), "::")
		switch {
		case guarded != "":
			return nil, at("an import guarded by " + guarded), -1
		case method == "unimport" && !tpm.Pragmas[class]:
			return nil, at("an unimport"), -1
		case into && !tpm.Pragmas[class]:
			// shortcut: Import::Into's target package is not read, so another module's import into it is not; upgrade
			// once a corpus file's import::into of a module costs an oracle site.
			return nil, at("an " + r.text(from+2) + " of a module"), -1
		case strings.HasPrefix(head, "__"):
			return nil, at("an import on a computed class"), -1
		}
		e := &effect{kind: importEffect, class: class, method: method, end: end}
		switch rest := r.toks(from+3, to); {
		case len(rest) == 0:
		case rest[0].text == "(" && matched(rest) && rest[len(rest)-1].text == ")":
			e.listGiven = true
			if e.list = items(rest[1 : len(rest)-1]); len(e.list) == 0 {
				e.list = []item{{kind: paren}}
			}
		default:
			return nil, at("an import with a computed list"), -1
		}
		if into {
			// Import::Into's first argument is the target, a level or a package: a pragma's hints go to the scope
			// compiling either way
			if len(e.list) > 0 && e.list[0].kind != paren {
				e.list = e.list[1:]
			}
			e.listGiven = len(e.list) > 0
		}
		return e, "", -1
	case head == "*" && from+2 < to && r.tok(from+1).Kind == lexer.Word && r.text(from+2) == "=" && len(r.assignedGlobs(from, to)) == 1:
		if guarded != "" {
			return nil, at(globAssignment + " guarded by " + guarded), -1
		}
		e := &effect{kind: globEffect, name: r.text(from + 1), pkg: sr.pkgAt(from), end: end}
		rhs := r.toks(from+3, to)
		switch {
		case isVariableRef(rhs):
			e.target = "-"
		case len(rhs) > 2 && rhs[0].text == "sub" && rhs[1].text == "{" && matched(rhs[1:]):
			e.target = anonSub
		case len(rhs) == 3 && rhs[0].text == "\\" && rhs[1].text == "&" && rhs[2].kind == lexer.Word:
			e.target = rhs[2].text
		case len(rhs) == 2 && rhs[0].text == "*" && rhs[1].kind == lexer.Word:
			e.target, e.whole = rhs[1].text, true
		}
		return e, "", -1
	case head == "$INC" && r.text(from+1) == "{":
		// $INC{KEY} = ...: the key a literal word or string, its closing brace followed by the assignment
		e := &effect{kind: incEffect, end: end}
		key := r.toks(from+2, from+3)
		switch it := oneItem(key); {
		case guarded != "":
			e.why = "a %INC write guarded by " + guarded
		case r.text(from+3) != "}":
			e.why = "a %INC write whose key is computed"
		case r.text(from+4) != "=":
			e.why = "a %INC write not a plain assignment"
		case it.kind == word || it.kind == str && !(key[0].text[0] == '"' && strings.ContainsAny(it.str, "$@")):
			e.path = it.str
		default:
			e.why = "a %INC write whose key is computed"
		}
		return e, "", -1
	case head == "unshift":
		rest := r.toks(from+1, to)
		if len(rest) > 0 && rest[0].text == "(" && matched(rest) && rest[len(rest)-1].text == ")" {
			rest = rest[1 : len(rest)-1]
		}
		if len(rest) == 0 || rest[0].text != "@INC" {
			break
		}
		e := &effect{kind: libEffect, list: items(rest[1:]), end: end}
		if guarded != "" {
			e.why = "an unshift onto @INC guarded by " + guarded
		}
		return e, "", -1
	case head == "local":
		// perl restores a local glob when the BEGIN block ends (RD's noteBeginEffects)
		return nil, "", -1
	}
	if why := r.unreadDefinition(from, to, begin); why != "" {
		return nil, at(why), -1
	}
	return nil, "", -1
}

// importMethods are the methods that import into the compiling scope, by the name a call spells, to "import" or
// "unimport": Import::Into's import::into and unimport::out_of call those with the target's scope compiling.
var importMethods = map[string]string{"import": "import", "unimport": "unimport", "import::into": "import", "unimport::out_of": "unimport"}

// statementModifiers are the words that guard an expression statement's run.
var statementModifiers = map[string]bool{"if": true, "unless": true, "while": true, "until": true, "for": true, "foreach": true, "when": true}

// mayDefine says what among tokens from to to may define names the loader does not read: a require or an import not
// its statement's own (guarded by a logical operator, a block or an eval), a string eval, a do FILE or a computed
// glob. "" for none.
func (r *forestReader) mayDefine(from, to int) string {
	for k := from; k < to; k++ {
		t, next := r.text(k), r.text(k+1)
		word := r.tok(k).Kind == lexer.Word && r.text(k-1) != "->" && next != "=>"
		switch {
		case word && t == "eval" && next != "{":
			return "a string eval"
		case word && t == "do" && next != "{":
			return "a do FILE"
		case t == "*" && next == "{":
			return "a computed glob"
		}
	}
	for k := from; k < to; k++ {
		t := r.text(k)
		switch {
		case r.tok(k).Kind == lexer.Word && t == "require" && r.text(k-1) != "->" && r.text(k+1) != "=>":
			return "a require not its statement's own"
		case t == "->" && importMethods[r.text(k+1)] != "":
			return "an " + r.text(k+1) + " not its statement's own"
		}
	}
	return ""
}

// imports resolves f's use statements and BEGIN blocks in compile order, each as it ends, f being module's source (""
// for the file Load reads): a use inside a BEGIN block compiles before the block runs, as an inner block runs before
// its outer.
func (s *session) imports(f *file, st *statements, module string) *fileScope {
	sc := &fileScope{}
	begins := slices.SortedStableFunc(slices.Values(st.begins), func(a, c beginBlock) int { return a.end - c.end })
	u, b := 0, 0
	for u < len(f.uses) || b < len(begins) {
		if s.res.Error != nil {
			break
		}
		if b >= len(begins) || u < len(f.uses) && f.uses[u].end < begins[b].end {
			if module != "" {
				s.read[module].at = f.uses[u].at
			}
			s.use(sc, f.uses[u])
			u++
			continue
		}
		if module != "" {
			s.read[module].at = begins[b].at
		}
		s.begin(sc, st, begins[b], module)
		b++
	}
	return sc
}

// begin applies one BEGIN block's effects at its end, in the package in force there; a block not read in full is
// unread from its end.
func (s *session) begin(sc *fileScope, st *statements, blk beginBlock, module string) {
	for _, e := range blk.effects {
		switch e.kind {
		case requireEffect:
			n, u := len(sc.decls), len(sc.unread)
			s.require(sc, e.path, blk.end, blk.pkg)
			if module != "" {
				// what a required file defines is the module's own, and what it leaves unread leaves the module dynamic
				e := s.read[module]
				e.defined = append(e.defined, sc.decls[n:]...)
				e.beginUnread = e.beginUnread || len(sc.unread) > u
			}
		case importEffect:
			s.use(sc, use{module: e.class, list: e.list, listGiven: e.listGiven, method: e.method, end: blk.end, pkg: blk.pkg, at: blk.at, importer: st})
		case loadEffect:
			switch m := s.module(e.class); {
			case m.compiling != nil:
			case m.facts == nil:
				// what it defines is not read: a gap in what a module requiring it defines, as a use's is, and in the
				// file Load reads one from the block's end, where its definitions would begin
				sc.defGaps = append(sc.defGaps, e.class+" is not read: "+m.reason)
				if module == "" {
					sc.unread = append(sc.unread, Unread{Module: e.class, Pos: blk.end, Package: blk.pkg, Reason: m.reason})
				}
			default:
				s.loaded(sc, m, use{module: e.class, end: blk.end, pkg: blk.pkg})
				s.define(sc, m, use{module: e.class, end: blk.end, pkg: blk.pkg}, false)
			}
		case incEffect:
			switch {
			case e.why != "":
				s.unknown(fmt.Sprintf("line %d: %s", blk.line, e.why))
			case strings.HasSuffix(e.path, ".pm"):
				s.written[strings.ReplaceAll(strings.TrimSuffix(e.path, ".pm"), "/", "::")] = st
			}
		case libEffect:
			if e.why != "" {
				// a guarded unshift may not run, so its entries are not searched
				s.unknown(fmt.Sprintf("line %d: %s", blk.line, e.why))
				continue
			}
			s.unshift(e.list, fmt.Sprintf("line %d: unshift @INC", blk.line))
		case globEffect:
			s.glob(sc, st, e, blk)
		}
	}
	if len(blk.skip) > 0 {
		if module != "" {
			s.read[module].beginUnread = true
		}
		sc.defGaps = append(sc.defGaps, fmt.Sprintf("the BEGIN block at line %d is not read: %s", blk.line, strings.Join(blk.skip, "; ")))
		sc.unread = append(sc.unread, Unread{Module: "BEGIN", Pos: blk.end, Package: blk.pkg,
			Reason: fmt.Sprintf("the BEGIN block at line %d is not read: %s", blk.line, strings.Join(blk.skip, "; "))})
	}
}

// require declares what a required `.pl` file defines, into the package in force at pos: each sub with its prototype
// and each glob it assigns, prototype unknown. A file not read is unread with the reason; one still compiling, as
// perl's %INC answers it, gives nothing.
func (s *session) require(sc *fileScope, path string, pos int, pkg string) {
	unread := func(name, reason string) {
		sc.unread = append(sc.unread, Unread{Module: path, Name: name, Pos: pos, Package: pkg, Reason: reason})
	}
	e := s.module(path)
	switch {
	case e.compiling != nil:
		return
	case e.facts == nil:
		unread("", e.reason)
		return
	case e.facts.Opaque:
		unread("", path+" "+e.facts.uncertain)
		return
	}
	for _, name := range slices.Sorted(maps.Keys(e.facts.Protos)) {
		sc.decls = append(sc.decls, Decl{Name: name, Prototype: e.facts.Protos[name], PrototypeKnown: true, Module: path, Pos: pos, Package: pkg})
	}
	for _, name := range e.facts.Globs {
		if _, ok := e.facts.Protos[name]; !ok {
			sc.decls = append(sc.decls, Decl{Name: name, Module: path, Pos: pos, Package: pkg})
			unread(name, path+" assigns "+name+" as a glob, whose prototype is not read")
		}
	}
	if e.facts.Dynamic {
		unread("", path+" may define subs that no list shows (its own import, a base's, or a computed glob)")
	}
}

// glob declares a BEGIN block's `*name = \&target` with the target's prototype where it is CORE's, an import in
// scope or a sub the file declares before the block, and unknown otherwise; `*name = \$var` declares nothing.
func (s *session) glob(sc *fileScope, st *statements, e effect, blk beginBlock) {
	if e.target == "-" {
		return
	}
	d := Decl{Name: e.name, Module: "BEGIN", Pos: blk.end, Package: blk.pkg}
	if e.target == anonSub {
		d.PrototypeKnown = true
	} else if e.target != "" {
		d.Prototype, d.PrototypeKnown = s.prototypeOf(sc, st, e.target, blk)
	}
	sc.decls = append(sc.decls, d)
	if !d.PrototypeKnown {
		sc.unread = append(sc.unread, Unread{Module: "BEGIN", Name: e.name, Pos: blk.end, Package: blk.pkg,
			Reason: fmt.Sprintf("the BEGIN block at line %d assigns %s a sub whose prototype is not read", blk.line, e.name)})
	}
}

// prototypeOf is a glob alias target's prototype, as RD's aliasTarget finds it: CORE's, an import in scope at the
// block, or a sub the file declares before it.
func (s *session) prototypeOf(sc *fileScope, st *statements, target string, blk beginBlock) (string, bool) {
	if name, ok := strings.CutPrefix(target, "CORE::"); ok {
		if core := s.coreProtos(); core != nil {
			proto, known := core[name]
			return proto, known
		}
		return "", false
	}
	qualified := target
	if !strings.Contains(target, "::") {
		qualified = blk.pkg + "::" + target
	}
	for i := len(sc.decls) - 1; i >= 0; i-- {
		d := sc.decls[i]
		key := d.Name
		if !strings.Contains(key, "::") {
			key = d.Package + "::" + key
		}
		if d.Lexical && d.Name == target || key == qualified {
			return d.Prototype, d.PrototypeKnown
		}
	}
	for i := len(st.subs) - 1; i >= 0; i-- {
		if sub := st.subs[i]; sub.at < blk.end && sub.name == qualified {
			return sub.proto, true
		}
	}
	return "", false
}

// coreProtos are CORE.tpm's prototypes, nil where it is not read.
func (s *session) coreProtos() map[string]string {
	src, ok := s.decl("CORE")
	if !ok {
		return nil
	}
	f, err := tpm.ReadFacts(src)
	if err != nil || f.Packages["CORE"] == nil {
		return nil
	}
	return f.Packages["CORE"].Protos
}

// useIf applies `use if COND, MODULE => LIST`: `use MODULE LIST` where COND is a literal perl holds true, nothing
// where it holds one false, and unread where COND is not known statically.
func (s *session) useIf(sc *fileScope, u use) {
	its := u.list
	if len(its) < 2 {
		return
	}
	target, ok := constantName(its[1])
	if !ok {
		sc.unread = append(sc.unread, Unread{Module: "if", Pos: u.end, Package: u.pkg, Reason: "use if's module is computed"})
		return
	}
	switch truth(its[0]) {
	case "false":
		return
	case "true":
		// if.pm calls MODULE->import with the rest: a literally empty rest, `()` or `qw()` included, is the bare use
		rest := its[2:]
		if isEmptyList(rest, true) {
			rest = nil
		}
		s.use(sc, use{module: target, list: rest, listGiven: len(rest) > 0, end: u.end, pkg: u.pkg, at: u.at})
	default:
		sc.unread = append(sc.unread, Unread{Module: target, Pos: u.end, Package: u.pkg, Reason: "use if's condition is not known statically"})
	}
}

// truth is a use if condition's truth where it is a literal number or a quoted string with nothing to interpolate:
// "true", "false", or "" where it is not known statically. perl holds 0, "" and "0" false, and "0.0" true.
func truth(it item) string {
	if len(it.toks) != 1 {
		return ""
	}
	t := it.toks[0]
	switch t.kind {
	case lexer.Number:
		v, err := strconv.ParseFloat(strings.ReplaceAll(t.text, "_", ""), 64)
		if err != nil {
			if n, err := strconv.ParseInt(strings.ReplaceAll(t.text, "_", ""), 0, 64); err == nil {
				v = float64(n)
			} else {
				return ""
			}
		}
		if v == 0 {
			return "false"
		}
		return "true"
	case lexer.Quote:
		q := quoteItem(t.text)
		if q.kind != str || t.text[0] == '"' && strings.ContainsAny(q.str, "$@\\") {
			return ""
		}
		if q.str == "" || q.str == "0" {
			return "false"
		}
		return "true"
	}
	return ""
}

// topLevel adds to a loaded file's facts what its BEGIN blocks' requires and its own top-level requires and imports
// define (residual A12 = D19): they have run by the end of the statement that loads it. A sub the file declares after
// a BEGIN block keeps its own prototype over one the block's require gave, as perl 5.42.0's later definition wins.
// What any of them leaves unread, and a BEGIN block skipped, makes it dynamic. A module its top level requires is loaded,
// and what it defines is the scope's this returns.
func (s *session) topLevel(facts *Facts, st *statements, e *entry, pkg string) *fileScope {
	set := func(decls []Decl, begin bool) {
		for _, d := range decls {
			switch {
			case !d.PrototypeKnown:
				facts.Dynamic = true
			case begin && st.declaredAfter(d):
			default:
				facts.Protos[d.Name] = d.Prototype
			}
		}
	}
	set(e.defined, true)
	if e.beginUnread {
		facts.Dynamic = true
	}
	sc := &fileScope{}
	for _, eff := range st.top {
		switch eff.kind {
		case requireEffect:
			s.require(sc, eff.path, eff.end, pkg)
		case importEffect:
			s.use(sc, use{module: eff.class, list: eff.list, listGiven: eff.listGiven, method: eff.method, end: eff.end, pkg: pkg, top: true})
		case loadEffect:
			switch m := s.module(eff.class); {
			case m.compiling != nil:
			case m.facts == nil:
				sc.defGaps = append(sc.defGaps, eff.class+" is not read: "+m.reason)
			default:
				// its definitions' gaps are the module's, not unread imports making it dynamic
				ds := &fileScope{}
				s.define(ds, m, use{module: eff.class, end: eff.end, pkg: pkg}, false)
				sc.defined, sc.defGaps = append(sc.defined, ds.defined...), append(sc.defGaps, ds.defGaps...)
			}
		}
	}
	set(sc.decls, false)
	if len(sc.unread) > 0 {
		facts.Dynamic = true
	}
	return sc
}

// declaredAfter is whether the file declares a sub of d's name, in d's package, after d's position.
func (st *statements) declaredAfter(d Decl) bool {
	name := d.Name
	if !strings.Contains(name, "::") {
		name = d.Package + "::" + name
	}
	return slices.ContainsFunc(st.subs, func(sub fileSub) bool { return sub.name == name && sub.at > d.Pos })
}

// hasEffectHead is whether the statement at token k begins as one with an effect does: `require`, `CLASS->import`,
// `*name =`, `$INC{...}` or `unshift`.
func (r *forestReader) hasEffectHead(k int) bool {
	return r.text(k) == "require" || r.text(k) == "*" || r.text(k) == "unshift" || r.text(k) == "$INC" && r.text(k+1) == "{" ||
		r.tok(k).Kind == lexer.Word && r.text(k+1) == "->" && importMethods[r.text(k+2)] != ""
}

// span is a node's span as one key, so the two readings of `sub BEGIN {...}`, a traditional and a signature sub
// statement, are one.
func span(fo *forest.Forest, n int32) int64 {
	return int64(fo.Nodes[n].From)<<32 | int64(fo.Nodes[n].To)
}

// certain is the spans of the nodes keep marks that are in every reading of the forest under root: a node's set is
// its own span where kept, with the intersection over its alternatives of the union of its children's sets. Unlike
// mandatory, it holds a statement every reading has though readings divide the statements before it differently.
func certain(fo *forest.Forest, root int32, keep func(int32) bool) map[int64]bool {
	memo := map[int32][]int64{}
	done := map[int32]bool{}
	var sets func(n int32) []int64
	sets = func(n int32) []int64 {
		if done[n] {
			return memo[n]
		}
		done[n] = true
		var out []int64
		first := true
		for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
			var u []int64
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 {
					u = append(u, sets(k)...)
				}
			}
			slices.Sort(u)
			u = slices.Compact(u)
			if first {
				out, first = u, false
				continue
			}
			out = slices.DeleteFunc(out, func(v int64) bool { _, ok := slices.BinarySearch(u, v); return !ok })
		}
		if keep(n) {
			if i, ok := slices.BinarySearch(out, span(fo, n)); !ok {
				out = slices.Insert(slices.Clone(out), i, span(fo, n))
			}
		}
		memo[n] = out
		return out
	}
	got := map[int64]bool{}
	for _, v := range sets(root) {
		got[v] = true
	}
	return got
}
