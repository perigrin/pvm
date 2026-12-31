// ABOUTME: Build, then load: a file's forest built before scope, its use statements and BEGIN blocks read from it.
// ABOUTME: A BEGIN block's requires, imports and glob aliases apply at its end; a loaded file's own top-level ones apply to it.

package load

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/lexer"
)

// File is a file's forest built before any scope (M1a residual A4): lexed, recognized un-narrowed, since no library
// operator is in scope until its use statements load, and built. Forest is nil where the chart refuses the file, and
// Refusal says where and why. Parsing the file under the scope Load gives, narrowed to its library operators, is the
// caller's (forest.Parse).
type File struct {
	Forest  *forest.Forest
	Stream  *lex.Stream
	Refusal forest.Refusal
	// Pos is lex.Decode's map from the bytes of the decoded text to the file's, nil where the file is no UTF-16 source.
	// Stream and Forest, and the Refusal's byte before it is mapped, are over the decoded text, whose bytes these are.
	Pos []int32
	// prefix is what stands before the token the chart refuses the file at (forest.Prefix), nil where Forest is not
	prefix *forest.Forest
	died   int // the byte of the decoded text that token starts at
	src    []byte
	tab    *grammar.Tables
	// resolved is whether Result.Resolved has written Forest
	resolved bool
}

// Build builds src's forest with perly's embedded tables, before loading anything. A source perl reads as UTF-16 is
// decoded first (lex.Decode); the file's Refusal and every position Load reports are still the bytes of src.
func Build(src []byte) *File {
	tab, err := recognize.Embedded()
	if err != nil {
		return &File{src: src, Refusal: forest.Refusal{Reason: err.Error()}}
	}
	return buildFile(tab, src, nil)
}

// buildFile is buildAs over the plain lex of src decoded as perl reads it, un-narrowed, with Pos set where it was UTF-16
// and a refusal's byte the file's.
func buildFile(tab *grammar.Tables, src []byte, stop *lex.Stop) *File {
	dec, pos, bad := lex.Decode(src)
	if bad >= 0 {
		return &File{src: src, tab: tab, Refusal: forest.Refusal{Byte: bad, Reason: "lex-unmapped"}}
	}
	lexFile := lex.Lex
	if pos != nil {
		lexFile = lex.LexDecoded
	}
	s, unmapped := lexFile(dec, tab.Tokens)
	stop.Ask()
	out := buildAs(tab, dec, lex.Path{Stream: s, Unmapped: unmapped}, false, stop)
	out.Pos, out.Refusal = pos, out.Refusal.Mapped(pos)
	return out
}

// buildAs is the forest of p, a path of src's lattice (the plain lex's, or the one the loader decided), over tab:
// un-narrowed, or, where narrowed, narrowed to an empty scope, which is all the scope of a module the loader parses
// holds.
func buildAs(tab *grammar.Tables, src []byte, p lex.Path, narrowed bool, stop *lex.Stop) *File {
	out := &File{src: src, tab: tab}
	r := recognize.New(tab, recognize.Options{Stop: stop})
	if err := r.Err(); err != nil {
		out.Refusal = forest.Refusal{Reason: err.Error()}
		return out
	}
	s, unmapped := p.Stream, p.Unmapped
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
		out.prefix, out.died = forest.Prefix(tab, r, c, l), forest.DiedAt(c, s, len(src))
	default:
		out.Forest = forest.Build(tab, c, l)
	}
	return out
}

// Uses are the modules the file's use and no statements before byte pos name, in order, which a file the chart refuses
// has too.
func (f *File) Uses(pos int) []string {
	if f == nil || f.Stream == nil {
		return nil
	}
	s := scanAs(f.src, f.Stream, f.Pos != nil)
	var out []string
	for _, u := range s.uses {
		at := s.toks[u.at].start
		if f.Pos != nil {
			at = int(f.Pos[at])
		}
		if at < pos && u.module != "" {
			out = append(out, u.module)
		}
	}
	return out
}

// Load resolves the file's use statements and BEGIN blocks, read from its forest, with dirs as -I and no perl
// resolved: LoadINC(INC{Include: dirs}).
func (f *File) Load(dirs ...string) *Result {
	return f.LoadINC(INC{Include: dirs})
}

// LoadINC resolves the file's use statements and BEGIN blocks, read from its forest, locating each module as perl
// does on the invocation's @INC (inc) after the embedded `.tpm` files. Of a file the chart refuses, the
// use statements and BEGIN blocks before the refused byte are resolved, and each later one is a gap.
func (f *File) LoadINC(inc INC) *Result {
	return newSession(inc, declarations.DeclarationFile).loadFile(f)
}

// loadFile is Load's work: the file's statements, as the top-level file's. What a module defines in the package in
// force at the use that loads it is a declaration there, from the end of the use, as perl reads a word as a call to
// any sub its package holds.
// shortcut: a sub defined in any other package stays in Defined alone, so an unqualified word reading it there is not
// declared; issue 01a27252-eb70-7b61-9d55-e220b1453152 has resolve settle it from Defined.
func (s *session) loadFile(b *File) *Result {
	if b.Stream == nil {
		// not decoded, or no tables: there is no path to decide
		s.refused(b)
		s.res.File = b
		b.fileOffsets(s.res)
		return s.res
	}
	c := s.compile(b.tab, b.src, b.Pos, false, "", b)
	for _, err := range s.res.Errors {
		err.Line = 1 + strings.Count(string(b.src[:min(err.Pos, len(b.src))]), "\n")
	}
	c.sc.into(s.res)
	s.res.inc = INC{Include: s.path(), Known: s.whole, Version: s.inc.Version, Cwd: s.cwd}
	for _, h := range c.sc.hints {
		// a typed my after it may name any package, so one that perl refuses is accepted
		if h.Pragma == stashPragma && slices.Contains(h.Args, lex.AnyStash) &&
			!slices.ContainsFunc(s.res.Unread, func(u Unread) bool { return u.Name == "" && u.Pos == h.Pos }) {
			s.res.Unread = append(s.res.Unread, Unread{Module: h.Module, Pos: h.Pos, Package: h.Package, Packages: true,
				Reason: "not read in full, so a typed my after it may name any package"})
		}
	}
	slices.SortStableFunc(c.skipped, func(a, c skippedAt) int { return a.start - c.start })
	for _, sk := range c.skipped {
		s.res.Skipped = append(s.res.Skipped, sk.Skipped)
	}
	for _, name := range s.res.Loaded {
		if e := s.read[name]; e != nil && e.facts != nil {
			s.res.Globs = append(s.res.Globs, e.facts.Globs...)
		}
	}
	s.res.File, s.res.decisions = c.b, c.decisions
	b.fileOffsets(s.res)
	return s.res
}

// into sets r's declarations, definitions, hints, operators and unread imports to sc's, as Load gives them: what a
// module defines in the package in force at the use that loads it is also a declaration there.
func (sc *fileScope) into(r *Result) {
	var decls []Decl
	for _, d := range sc.inOrder() {
		if d.after >= 0 {
			name, ok := strings.CutPrefix(d.Name, d.Package+"::")
			if !ok || strings.Contains(name, "::") {
				continue
			}
			d.Name = name
		}
		marked := d.Replaces
		d.after, d.Replaces = 0, sc.replaces(d)
		d.weak = d.Replaces && !marked
		decls = append(decls, d)
	}
	slices.SortStableFunc(decls, func(a, c Decl) int { return a.Pos - c.Pos })
	r.Decls, r.Defined, r.Hints, r.Operators, r.Unread = decls, sc.defined, sc.hints, sc.ops, sc.unread
}

// defines records a sub a module the scope loads defines.
func (sc *fileScope) defines(d Decl) {
	d.after = len(sc.decls)
	sc.defined = append(sc.defined, d)
}

// inOrder are the scope's declarations, after -1, and what the modules it loads define, as they came: a module's
// import runs after its body, and puts its subs over those the body defined in the same package.
func (sc *fileScope) inOrder() []Decl {
	var out []Decl
	k := 0
	for i := 0; i <= len(sc.decls); i++ {
		for ; k < len(sc.defined) && sc.defined[k].after <= i; k++ {
			out = append(out, sc.defined[k])
		}
		if i < len(sc.decls) {
			d := sc.decls[i]
			d.after = -1
			out = append(out, d)
		}
	}
	return out
}

// fileOffsets maps every position of res, found in the decoded text, back to the file's bytes: a no-op where the
// file is no UTF-16 source.
func (b *File) fileOffsets(res *Result) {
	if b.Pos == nil {
		return
	}
	at := func(p *int) { *p = int(b.Pos[min(*p, len(b.Pos)-1)]) }
	for _, ds := range [][]Decl{res.Decls, res.Defined} {
		for k := range ds {
			at(&ds[k].Pos)
		}
	}
	for k := range res.Hints {
		at(&res.Hints[k].Pos)
	}
	for k := range res.Operators {
		at(&res.Operators[k].Pos)
	}
	for k := range res.Unread {
		at(&res.Unread[k].Pos)
	}
	for k := range res.Skipped {
		at(&res.Skipped[k].Pos)
	}
	for _, err := range res.Errors {
		at(&err.Pos)
	}
	if res.Opened > 0 {
		at(&res.Opened)
	}
}

// refused records what a file the chart cannot read, malformed UTF-16, would bring, read from its tokens alone: each use
// or no statement is a gap at its end and each BEGIN block a skipped block.
func (s *session) refused(b *File) {
	f := scan(b.src)
	why := refusedWhy(b.Refusal)
	for _, u := range f.uses {
		s.res.Unread = append(s.res.Unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why})
	}
	for _, blk := range f.rawBegins() {
		s.res.Skipped = append(s.res.Skipped, Skipped{Line: blk.line, Pos: blk.end, Package: blk.pkg, Reason: why})
	}
}

// refusedWhy is why a file the chart refuses with ref has its statements unread.
func refusedWhy(ref forest.Refusal) string {
	return fmt.Sprintf("the chart refuses the file (%s at byte %d), so its statements are not read", ref.Reason, ref.Byte)
}

// unheldWhy is why the forest of a file the chart refuses holds no statement where the tokens show one ending at end. It
// names the byte the chart dies at only where that is before end, since the text after end does not decide it.
func (b *File) unheldWhy(end int) string {
	if end <= b.died {
		return "the chart reads no such statement there"
	}
	return refusedWhy(b.Refusal)
}

// rawBegins are f's BEGIN blocks as its tokens alone show them, for a file the chart refuses: each `BEGIN {` to the
// bracket closing it (the end of the file where none does), with its line and the package in force, in token order.
func (f *file) rawBegins() []beginBlock {
	pkgs := f.packages()
	var out []beginBlock
	for k := 0; k+1 < len(f.toks); k++ {
		if f.toks[k].text != "BEGIN" || f.toks[k].kind != lexer.Word || f.toks[k+1].text != "{" {
			continue
		}
		end := len(f.src)
		for j, depth := k+1, 0; j < len(f.toks); j++ {
			switch t := f.toks[j]; {
			case t.kind == lexer.Operator && (t.text == "(" || t.text == "[" || t.text == "{"):
				depth++
			case t.kind == lexer.CloseBracket:
				depth--
			}
			if depth == 0 {
				end = f.toks[j].end
				break
			}
		}
		line := 1 + strings.Count(string(f.src[:f.toks[k].start]), "\n")
		out = append(out, beginBlock{at: k, start: f.toks[k].start, end: end, line: line, pkg: pkgs[k]})
	}
	return out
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
	pushEffect                          // push @INC, LIST
	shiftEffect                         // shift @INC
	popEffect                           // pop @INC
	setIncEffect                        // @INC = LIST
	noLibEffect                         // no lib LIST
	chdirEffect                         // chdir 'DIR' [if -d 'PATH'], or one not computed (why)
	guardEffect                         // if (-d 'PATH') { ... }: inner, where the file test holds; with no test, inner
	choiceEffect                        // if (...) { *name = A } else { *name = B }: inner, name's assignment on each path
	triedEffect                         // if (eval { require MODULE }) { ... }: nothing where MODULE is not found, and why where it may be
	unreadEffect                        // eval { require MODULE } of one not found: nothing but what a typed my may name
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
	proto        string // an anonSub target's prototype, "" for none
	whole        bool   // a glob assignment's target is a glob, `*name = *target`
	pkg          string // the package in force at its statement, "" for the block's
	end          int    // the byte its statement ends at, for a loaded file's top level
	version      string // a load's version, which perl checks by calling the class's VERSION
	// a chdir's guard: a file test ("-d", "-e" or "-f") on testPath, unless negating it; "" for none
	test, testPath string
	unless         bool
	inner          []effect // a guard's block's effects, or a choice's assignments
	held           bool     // a choice's path that assigns nothing, its condition saying target is a sub already
	eval           bool     // a require in an eval block, whose failure is not the file's
}

// anonSub is a glob assignment's target where it is `sub {...}`, a sub with no prototype.
const anonSub = "{}"

// beginBlock is one BEGIN block: its first token's index among the scanner's tokens, its first byte, the byte after
// its }, its line,
// the package in force, the effects read in order and why any were not. what is the compile-time code it stands for
// where it is not a BEGIN block ("" for one): "class" for a class declaration's :isa, "attribute" for a declaration
// whose attribute's handler perl calls at compile time.
type beginBlock struct {
	at, start, end, line int
	pkg                  string
	effects              []effect
	skip                 []string
	what                 string
	refused              string // why the chart refuses the file before the block ends, "" where it holds it
}

// name is how a gap names the block: "BEGIN", "class" or "attribute".
func (blk beginBlock) name() string {
	if blk.what == "" {
		return "BEGIN"
	}
	return blk.what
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
	// analysed is whether f is the file Load reads, whose forest is not narrowed
	analysed bool
	// ended is whether f is a module compiled to its end, all of which a package it put in %INC has
	ended bool
	// sc is what the file's use statements and BEGIN blocks bring in, and version the resolved perl's `$]`, "" for none
	sc      *fileScope
	version string
	// hinting and globs are what hintSubs gives
	hinting map[string]bool
	globs   map[string][]glob
	names   map[string]bool // what declares looks in, nil until asked
}

// fileSub is a named sub the file declares: its qualified name, prototype, the byte its statement starts at and its
// statement's node in the forest.
type fileSub struct {
	name, proto string
	at          int
	node        int32
	// deflt is a sub under no package statement, which perl defines in the package that loads the file
	deflt bool
	// parens is whether the prototype stands in parentheses after the name, not in a `:prototype`
	parens bool
}

// withBody is sub's node where its statement ends in its block, and 0 where in the `;` of a forward declaration.
func (st *statements) withBody(sub fileSub) int32 {
	if sub.node != 0 && st.sr.r.text(int(st.b.Forest.Nodes[sub.node].To)-1) != "}" {
		return 0
	}
	return sub.node
}

// body is the tokens of the block of the sub statement at node n, from its { on.
func (st *statements) body(n int32) (from, to int) {
	nd := st.b.Forest.Nodes[n]
	from, to = int(nd.From), int(nd.To)
	for from < to && st.sr.r.text(from) != "{" {
		from++
	}
	return from, to
}

// quietBody is whether the block of the sub statement at node n is quiet.
func (st *statements) quietBody(n int32) bool {
	return st.sr.r.quiet(st.body(n)) == ""
}

// onlyHints is whether the block of the sub statement at node n is quiet but for what sets hints and brings no name: a
// write to a hint variable, or an import or unimport of one of pragmas.
func (st *statements) onlyHints(n int32) bool {
	r := st.sr.r
	from, to := st.body(n)
	for k := from; k < to; k++ {
		switch {
		case r.tokIs(k, lexer.Word) && pragmas[r.text(k)] && r.text(k+1) == "->" && (r.text(k+2) == "import" || r.text(k+2) == "unimport"):
			if r.quiet(from, k) != "" {
				return false
			}
			k += 2
			from = k + 1
		case r.tokIs(k, lexer.Variable) && holdsHints(r.text(k)):
			if r.quiet(from, k) != "" {
				return false
			}
			from = k + 1
		}
	}
	return r.quiet(from, to) == ""
}

// statements reads f's use statements and BEGIN blocks from the forest: it keeps the scanner's uses that the forest
// holds as use statements, and reads each BEGIN block's statements as statements. Of a file the chart refuses it reads
// those that end before the byte it dies at, inside a block or sub still open there too, and marks the rest refused.
func (b *File) statements(f *file, loaded bool, stop *lex.Stop) *statements {
	tab, fo := b.tab, b.Forest
	if fo == nil {
		if fo = b.prefix; fo == nil { // the recognizer failed: no statement is held
			fo = &forest.Forest{Nodes: make([]forest.Node, 1), Alts: make([]forest.Alt, 1)}
		}
	}
	id := func(name string) int32 { return int32(sym(tab, name)) }
	barestmt, utilize, subStmt, sigStmt := id("barestmt"), id("bare_statement_utilize"), id("bare_statement_sub_traditional"), id("bare_statement_sub_signature")
	star := id("star")
	r := &forestReader{tab: tab, f: fo, s: b.Stream, src: b.src, file: f, facts: &Facts{Protos: map[string]string{}}, globs: map[int]int{}}
	r.must = mandatory(fo, func(sym int32) bool { return sym == subStmt || sym == sigStmt }, stop)
	r.layout()

	// scan's token index by byte, and the package in force at each.
	index := map[int]int{}
	for k, t := range f.toks {
		index[t.start] = k
	}
	pkgs, own := f.packages(), f.packagesFrom("")
	deflt := func(k int) bool {
		j, ok := index[r.tok(k).Start]
		return ok && own[j] == ""
	}
	pkgAt := func(k int) string {
		if j, ok := index[r.tok(k).Start]; ok {
			return pkgs[j]
		}
		return "main"
	}

	st := &statements{f: f, b: b, analysed: !loaded}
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
			if r.text(int(nd.From)) == "method" && r.classOn(int(nd.From)) && r.tok(int(nd.From)+1).Kind == lexer.Word {
				// a named method is its class's sub from where it compiles: on 5.42.0, `defined &C::m` after `use C`
				st.subs = append(st.subs, fileSub{pkgAt(int(nd.From)) + "::" + r.text(int(nd.From)+1), "", r.tok(int(nd.From)).Start, n, false, false})
			} else if r.isPhaser(int(nd.From), "BEGIN") {
				begins = append(begins, n)
			} else if slices.ContainsFunc(laterPhasers, func(w string) bool { return r.isPhaser(int(nd.From), w) }) {
				// a phaser's block is no sub of its name: on 5.42.0, `sub END {}` leaves `'M::END'->new` a class
			} else if name, proto, ok := r.namedSub(n); ok {
				d := !strings.Contains(name, "::") && deflt(int(nd.From))
				if !strings.Contains(name, "::") {
					name = pkgAt(int(nd.From)) + "::" + name
				}
				k := int(nd.From) + 2
				parens := r.text(k) == proto || r.text(k-2) == "our" && r.text(k+1) == proto
				st.subs = append(st.subs, fileSub{name, proto, r.tok(int(nd.From)).Start, n, d, parens})
			}
		}
		for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
			stop.Step(1)
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 && !seen[k] {
					seen[k] = true
					work = append(work, k)
				}
			}
		}
	}
	if b.Forest != nil {
		f.uses = slices.DeleteFunc(f.uses, func(u use) bool { return !uses[f.toks[u.at].start] })
	}
	for k, u := range f.uses {
		if !uses[f.toks[u.at].start] {
			f.uses[k].refused = b.unheldWhy(u.end)
		}
	}
	st.subs = append(st.subs, f.accessors(pkgs)...)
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
		stop.Step(1)
		return (fo.Nodes[n].Sym == subStmt || fo.Nodes[n].Sym == sigStmt) && spans[span(fo, n)]
	})
	for _, n := range begins {
		nd := fo.Nodes[n]
		blk := beginBlock{start: r.tok(int(nd.From)).Start, end: r.tok(int(nd.To) - 1).End, line: r.line(int(nd.From)), pkg: pkgAt(int(nd.From))}
		if j, ok := index[r.tok(int(nd.From)).Start]; ok {
			blk.at = j
		}
		if !sure[span(fo, n)] {
			blk.skip = []string{"the block reads more than one way"}
		} else {
			blk.effects, blk.skip = sr.readAll(n, true)
		}
		st.begins = append(st.begins, blk)
	}
	if b.Forest == nil {
		for _, blk := range f.rawBegins() {
			if !slices.ContainsFunc(st.begins, func(held beginBlock) bool { return held.end == blk.end }) { // `sub BEGIN {` starts at its sub
				blk.refused = b.unheldWhy(blk.end)
				st.begins = append(st.begins, blk)
			}
		}
	} else if loaded { // no module the chart refuses is read, so its top level is not
		st.top, st.topSkip = sr.readAll(fo.Root, false)
	}
	for _, blk := range f.declarations(pkgs) {
		if b.Forest == nil && !f.follows(blk.end, b.died) {
			blk.effects, blk.skip = nil, []string{refusedWhy(b.Refusal)}
		}
		st.begins = append(st.begins, blk)
	}
	return st
}

// follows is whether a token, or the end of the file, stands between end and the byte the chart dies at. perl acts on a
// declaration's attributes only once it has read what follows them: on 5.42.0, `class Foo :isa(M) +;` is a syntax error
// before M is looked for.
func (f *file) follows(end, died int) bool {
	i := slices.IndexFunc(f.toks, func(t tok) bool { return t.start >= end })
	return i < 0 && end <= died || i >= 0 && f.toks[i].start < died
}

// versionGap says why a load with a version is a gap: perl checks the version by calling the class's VERSION, which a
// module defining its own may use to write anything (amendment §3.2). "" where there is no version or no VERSION of
// its own.
func versionGap(class, version string, facts *Facts) string {
	if _, ok := facts.Protos["VERSION"]; version == "" || !ok {
		return ""
	}
	return class + " defines VERSION, which perl calls to check the version " + version + ", and what it does is not read"
}

// accessors are the subs a field's :reader and :writer define in its class as it compiles: `field $x :reader` defines
// x, `:writer` set_x, and `:reader(NAME)` or `:writer(NAME)` NAME. On 5.42.0, after `class C { field $x :reader; field
// $y :writer; field $z :reader(get_z) }`, C::x, C::set_y and C::get_z are defined.
func (f *file) accessors(pkgs []string) []fileSub {
	var out []fileSub
	toks := f.toks
	for k := 0; k+1 < len(toks); k++ {
		if toks[k].text != "field" || toks[k].kind != lexer.Word || toks[k+1].kind != lexer.Variable || !f.class[k] {
			continue
		}
		base := strings.TrimLeft(toks[k+1].text, "$@%")
		for j := k + 2; j+1 < len(toks) && toks[j].text == ":" && toks[j+1].kind == lexer.Word; j += 2 {
			attr, name := toks[j+1].text, ""
			switch attr {
			case "reader":
				name = base
			case "writer":
				name = "set_" + base
			}
			if j+4 < len(toks) && toks[j+2].text == "(" && toks[j+3].kind == lexer.Word && toks[j+4].text == ")" {
				if name != "" {
					name = toks[j+3].text
				}
				j += 3
			} else if j+2 < len(toks) && toks[j+2].kind == lexer.Prototype {
				if name != "" {
					name = strings.TrimSpace(strings.Trim(toks[j+2].text, "()"))
				}
				j++
			}
			if name != "" {
				out = append(out, fileSub{pkgs[k] + "::" + name, "", toks[k].start, 0, false, false})
			}
		}
	}
	return out
}

// perlAttributes are the attributes perl 5.42.0 handles itself, calling no MODIFY_*_ATTRIBUTES.
var perlAttributes = map[string]bool{"lvalue": true, "method": true, "const": true, "prototype": true, "shared": true}

// declarations are the file's compile-time code outside BEGIN blocks that the scanner finds, as blocks: a class
// declaration's `:isa(BASE)`, which loads BASE as `require` does where the file has not declared the class before it,
// and a sub (named or anonymous), method or `our` declaration with an attribute perl does not handle itself, whose
// MODIFY_*_ATTRIBUTES perl calls as the declaration compiles: an unknown write (amendment §3.1). `my` and `state`
// declarations call theirs at run time.
func (f *file) declarations(pkgs []string) []beginBlock {
	var out []beginBlock
	toks := f.toks
	text := func(k int) string {
		if k < len(toks) {
			return toks[k].text
		}
		return ""
	}
	line := func(k int) int { return 1 + strings.Count(string(f.src[:toks[k].start]), "\n") }
	for k, t := range toks {
		if t.kind != lexer.Word || k > 0 && (text(k-1) == "->" || text(k-1) == "sub") || text(k+1) == "=>" {
			continue
		}
		switch t.text {
		case "class":
			isa := k + 2
			if isa < len(toks) && (toks[isa].kind == lexer.Number || toks[isa].kind == lexer.Quote && isVString(text(isa))) {
				isa++ // the class's own version
			}
			if isa >= len(toks) || toks[k+1].kind != lexer.Word || text(isa) != ":" || text(isa+1) != "isa" || text(isa+2) != "(" {
				continue
			}
			name := isa + 3
			j := name
			for j < len(toks) && text(j) != ")" {
				j++
			}
			if j >= len(toks) || j == name || toks[name].kind != lexer.Word {
				continue
			}
			base := toks[name].text
			blk := beginBlock{at: k, end: toks[j].end, line: line(k), pkg: pkgs[k], what: "class"}
			declared := false
			for i := 0; i+1 < k; i++ {
				declared = declared || toks[i].text == "class" && toks[i+1].text == base
			}
			if declared {
				continue
			}
			e := effect{kind: loadEffect, class: base, end: blk.end}
			if j > name+1 {
				e.version = toks[name+1].text
			}
			blk.effects = []effect{e}
			out = append(out, blk)
		case "sub", "method", "our":
			if t.text == "method" && !f.class[k] {
				continue
			}
			j := k + 1
			switch {
			case t.text == "our" && text(j) == "(":
				for j < len(toks) && text(j) != ")" {
					j++
				}
				j++
			case t.text == "our" && toks[min(j, len(toks)-1)].kind == lexer.Variable:
				j++
			case t.text == "our":
				continue
			default:
				if j < len(toks) && toks[j].kind == lexer.Word && text(j) != ":" {
					j++
				}
				if j < len(toks) && toks[j].kind == lexer.Prototype {
					j++
				}
			}
			var attrs []string
			for j+1 < len(toks) && text(j) == ":" && toks[j+1].kind == lexer.Word {
				if !perlAttributes[text(j+1)] {
					attrs = append(attrs, text(j+1))
				}
				j += 2
				if j < len(toks) && toks[j].kind == lexer.Prototype {
					j++
				} else if text(j) == "(" {
					for j < len(toks) && text(j) != ")" {
						j++
					}
					j++
				}
			}
			if len(attrs) == 0 {
				continue
			}
			end := toks[min(j, len(toks))-1].end // an argument the file ends inside has no )
			if t.text != "our" && text(j) == "{" {
				// a sub's handler runs when its body has compiled
				depth := 0
				for ; j < len(toks); j++ {
					if text(j) == "{" && toks[j].kind == lexer.Operator {
						depth++
					} else if toks[j].kind == lexer.CloseBracket && text(j) == "}" {
						if depth--; depth == 0 {
							break
						}
					}
				}
				if j < len(toks) {
					end = toks[j].end
				}
			}
			out = append(out, beginBlock{at: k, end: end, line: line(k), pkg: pkgs[k], what: "attribute",
				skip: []string{fmt.Sprintf("line %d: a %s declaration with the attribute %s, whose handler perl calls as it compiles", line(k), t.text, strings.Join(attrs, ", "))}})
		}
	}
	return out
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
	// left is whether a statement read may have left the code for good (return, goto), and cut whether one may have left
	// the block being read or made a glob in it local: a choice or an eval after either is not read
	left, cut bool
	unread    [][2]int // the statements not read, by the tokens each stands on
}

// readAll is read of a BEGIN block's node or a loaded file's root. A name an if assigns and a statement not read after
// it writes (`undef *f`, `delete $main::{f}`) may be gone, so it is not declared.
func (sr *stmtReader) readAll(n int32, begin bool) (effects []effect, skip []string) {
	sr.left, sr.cut, sr.unread = false, false, nil
	effects, skip = sr.read(n, begin)
	return slices.DeleteFunc(effects, func(e effect) bool {
		last := e.name[strings.LastIndex(e.name, ":")+1:]
		if e.kind != choiceEffect || !slices.ContainsFunc(sr.unread, func(at [2]int) bool {
			from := sr.r.tok(at[0]).Start
			return from >= e.end && strings.Contains(string(sr.r.src[from:sr.r.tok(at[1]-1).End]), last)
		}) {
			return false
		}
		skip = append(skip, e.name+" is assigned by path, and a statement not read after it may undo that")
		return true
	}), skip
}

// at records pkg, the package in force at e's statement, in e and what it holds, where it is not recorded yet.
func (e *effect) at(pkg string) {
	e.pkg = cmp.Or(e.pkg, pkg)
	for i := range e.inner {
		e.inner[i].at(pkg)
	}
}

// read is the effects of the statements under node n, in source order, and why any were not read: in a BEGIN block
// (begin) or at a loaded file's top level, each statement that is neither evaluated nor known to leave the state
// unchanged is an unknown write, and its reason is one.
func (sr *stmtReader) read(n int32, begin bool) (effects []effect, skip []string) {
	fo := sr.r.f
	sure := certain(fo, n, func(m int32) bool { return fo.Nodes[m].Sym == sr.barestmt && sr.r.hasEffectHead(int(fo.Nodes[m].From)) })
	for _, m := range sr.stmts(n) {
		e, why, inner := sr.statement(m, begin)
		if inner >= 0 {
			// shortcut: a bare block's statements are judged certain within the block, not within the whole; upgrade
			// if a bare block in a BEGIN block is found read two ways.
			cut := sr.cut
			es, ws := sr.read(inner, begin)
			sr.cut = cut
			effects, skip = append(effects, es...), append(skip, ws...)
			continue
		}
		sr.leaves(m)
		if (why == "" || e != nil && e.kind == globEffect) && e != nil && !sure[span(fo, m)] {
			why = "line " + strconv.Itoa(sr.r.line(int(fo.Nodes[m].From))) + " reads more than one way"
			e = nil
		}
		if why != "" {
			skip = append(skip, why)
			sr.unread = append(sr.unread, [2]int{int(fo.Nodes[m].From), int(fo.Nodes[m].To)})
			if sr.r.callsChdir(int(fo.Nodes[m].From), int(fo.Nodes[m].To)) {
				// a chdir not computed leaves the working directory unknown
				effects = append(effects, effect{kind: chdirEffect, why: why})
			}
		}
		if e != nil {
			e.at(sr.pkgAt(int(fo.Nodes[m].From)))
		}
		switch {
		case e == nil:
		case e.kind == guardEffect && e.test == "":
			effects = append(effects, e.inner...)
		default:
			effects = append(effects, *e)
		}
	}
	return effects, skip
}

// leaves marks what statement m, read, does to those after it (left, cut). A last, next or redo in a loop, and
// a return in an eval statement's block, leaves that alone.
func (sr *stmtReader) leaves(m int32) {
	r, fo := sr.r, sr.r.f
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	kind, _ := sr.kind(m)
	loop := kind == "bare_statement_for" || kind == "bare_statement_while" || kind == "bare_statement_until"
	for k := from; k < to; k++ {
		k = r.skipSub(k, to)
		if r.tok(k).Kind != lexer.Word || r.text(k-1) == "->" || r.text(k+1) == "=>" {
			continue
		}
		switch strings.TrimPrefix(r.text(k), "CORE::") {
		case "return":
			sr.left = sr.left || r.text(from) != "eval"
		case "goto":
			sr.left = true
		case "last", "next", "redo":
			sr.cut = sr.cut || !loop
		case "local":
			sr.cut = sr.cut || r.text(k+1) == "*" || r.text(k+1) == "("
		}
	}
}

// choices reads the if or unless statement m, each of its paths assigning the same names' globs a sub, as a
// choiceEffect for each name, those a guardEffect's inner, and why its conditions leave more unread; nil for any other.
// A path is an arm, or the one no arm takes. An arm holds plain assignments, each `sub {...}` or `\&other`, a use or no,
// and a my that calls nothing. A path that does not assign a name is read only where a condition it finds true says a
// sub of that name is there (held).
func (sr *stmtReader) choices(m int32, begin bool) (e *effect, why string) {
	r, fo := sr.r, sr.r.f
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	if sr.left || sr.cut {
		return nil, ""
	}
	type path struct {
		open, shut int // its block's braces, 0 for the path no arm takes
		holds      []string
		assigned   map[string]effect
	}
	var paths []path
	var passed []string // what the conditions an arm further on finds true say is there
	rest := true        // whether a path takes no arm
	for k := from; k < to; {
		word, p := r.text(k), path{assigned: map[string]effect{}, holds: slices.Clone(passed)}
		if word == "else" {
			p.open, rest = k+1, false
		} else {
			shut := closer(r, k+1)
			if r.text(k+1) != "(" {
				return nil, ""
			}
			switch name := r.held(k+2, shut, sr.pkgAt(k)); {
			case name != "" && word == "unless":
				passed = append(passed, name)
			case name != "":
				p.holds = append(p.holds, name)
			case why == "":
				if why = r.unreadDefinition(k+2, shut, begin); why == "" {
					why = r.quiet(k+2, shut)
				}
			}
			p.open = shut + 1
		}
		if r.text(p.open) != "{" {
			return nil, ""
		}
		p.shut = closer(r, p.open)
		paths, k = append(paths, p), p.shut+1
	}
	if rest {
		paths = append(paths, path{assigned: map[string]effect{}, holds: passed})
	}
	sure := certain(fo, m, func(n int32) bool { return fo.Nodes[n].Sym == sr.barestmt })
	var order []effect
	names, targets := map[string]bool{}, map[string]bool{}
	i, at := 0, paths[0].open+1
	for _, n := range sr.stmts(m) {
		a, b := int(fo.Nodes[n].From), int(fo.Nodes[n].To)
		for paths[i].open != 0 && a > paths[i].shut && at == paths[i].shut {
			i, at = i+1, paths[i+1].open+1
		}
		if a <= paths[i].open {
			continue // the block of a dereference in the arm's condition, `*{$Foo::{t}}{CODE}`
		}
		if a != at || !sure[span(fo, n)] {
			return nil, ""
		}
		at = b
		switch kind, _ := sr.kind(n); kind {
		case "bare_statement_utilize", "bare_statement_null":
			continue
		case "bare_statement_expression":
		default:
			return nil, ""
		}
		if r.text(a) == "my" && len(r.assignedGlobs(a, b)) == 0 && r.unreadDefinition(a, b, begin) == "" && r.quiet(a, b) == "" {
			continue
		}
		g, no, _ := sr.expression(a, b, begin, "")
		if g == nil || no != "" || g.kind != globEffect || g.whole {
			return nil, ""
		}
		name := qualified(g.pkg, g.name)
		paths[i].assigned[name] = *g
		if g.target != anonSub {
			targets[qualified(g.pkg, g.target)] = true
		}
		if !names[name] {
			names[name] = true
			order = append(order, effect{kind: choiceEffect, name: g.name, pkg: g.pkg, end: r.tok(to - 1).End})
		}
	}
	for j, c := range order {
		name := qualified(c.pkg, c.name)
		if targets[name] {
			return nil, "" // which sub the alias finds depends on the path
		}
		for _, p := range paths {
			g, ok := p.assigned[name]
			switch {
			case ok:
			case slices.Contains(p.holds, name):
				g = effect{kind: globEffect, target: name, pkg: c.pkg, held: true}
			default:
				return nil, ""
			}
			order[j].inner = append(order[j].inner, g)
		}
	}
	if len(order) == 0 {
		return nil, ""
	}
	if why != "" {
		why = "line " + strconv.Itoa(r.line(from)) + ": " + why + " under " + r.text(from)
	}
	return &effect{kind: guardEffect, inner: order}, why
}

// evaluated reads the statement `eval {...};` at m up to its first require: the subs it assigns globs before that, which
// cannot fail, and the require, as a guardEffect's inner. What follows may not run, so why says what in it may define
// anything. nil for any other statement.
func (sr *stmtReader) evaluated(m int32, begin bool) (e *effect, why string) {
	r, fo := sr.r, sr.r.f
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	if r.text(to-1) == ";" {
		to--
	}
	if r.text(from) != "eval" || r.text(from+1) != "{" || closer(r, from+1) != to-1 || sr.left || sr.cut {
		return nil, ""
	}
	sure := certain(fo, m, func(n int32) bool { return fo.Nodes[n].Sym == sr.barestmt })
	e = &effect{kind: guardEffect}
	rest := from + 2
	for _, n := range sr.stmts(m) {
		a, b := int(fo.Nodes[n].From), int(fo.Nodes[n].To)
		if kind, _ := sr.kind(n); a != rest || !sure[span(fo, n)] || kind != "bare_statement_expression" {
			break
		}
		g, no, _ := sr.expression(a, b, begin, "")
		if g == nil || no != "" {
			break
		}
		if g.kind == globEffect && g.target != "" && g.target != "-" && !g.whole {
			e.inner, rest = append(e.inner, *g), b
			continue
		}
		if g.kind == loadEffect || g.method == "require" {
			g.eval = true
			e.inner, rest = append(e.inner, *g), b
		}
		break
	}
	if why = r.unreadDefinition(rest, to-1, begin); why == "" {
		why = r.quiet(rest, to-1)
	}
	if why != "" {
		why = "line " + strconv.Itoa(r.line(from)) + ": " + why + " in an eval"
	}
	return e, why
}

// held is the name a condition over tokens from to to says a sub of is there where it holds: one side of its &&s or ands
// tests it (heldTest) and the others call nothing. "" for any other.
func (r *forestReader) held(from, to int, pkg string) (name string) {
	for r.text(from) == "(" && closer(r, from) == to-1 {
		from, to = from+1, to-1
	}
	for k, start, depth := from, from, 0; k <= to; k++ {
		switch t := r.text(k); {
		case k == to || depth == 0 && (t == "&&" || t == "and"):
			if n := r.heldTest(start, k, pkg); n != "" {
				name = n
			} else if r.quiet(start, k) != "" {
				return ""
			}
			start = k + 1
		case depth == 0 && slices.Contains([]string{"||", "//", "or", "xor", "?", "!", "not", ",", "="}, t):
			return ""
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			depth--
		}
	}
	return name
}

// heldTest is the qualified name tokens from to to test for a sub of: `defined &NAME`, `defined(&NAME)` or
// `*{$PKG::{NAME}}{CODE}`; "" for any other.
func (r *forestReader) heldTest(from, to int, pkg string) string {
	var ts []string
	for _, t := range r.toks(from, to) {
		ts = append(ts, t.text)
	}
	if len(ts) == 5 && ts[0] == "defined" && ts[1] == "(" {
		ts = []string{ts[0], ts[2], ts[3]}
	}
	switch {
	case len(ts) == 3 && ts[0] == "defined" && ts[1] == "&" && r.tok(from+1).Kind != lexer.Variable:
		return qualified(pkg, strings.ReplaceAll(ts[2], "'", "::"))
	case len(ts) == 10 && ts[0]+ts[1] == "*{" && ts[3] == "{" && strings.Join(ts[5:], "") == "}}{CODE}":
		if stash, ok := strings.CutPrefix(ts[2], "$"); ok && strings.HasSuffix(stash, "::") {
			return qualified("main", stash+ts[4])
		}
	}
	return ""
}

// tried is the module whose require decides the statement at tokens from to to, `if (eval { ...; require M; ... })
// {...}` with no else: where M is not found, the eval has localized and taken entries off @INC at most, and the block does
// not run. "" for any other statement.
func (r *forestReader) tried(from, to int) string {
	shut := closer(r, from+1)
	if r.text(from) != "if" || r.text(from+1) != "(" || r.text(from+2) != "eval" || r.text(from+3) != "{" || closer(r, from+3) != shut-1 ||
		r.text(shut+1) != "{" || closer(r, shut+1) != to-1 {
		return ""
	}
	localized := false
	for k := from + 4; k < shut-1; k++ {
		start, text := k, ""
		for ; k < shut-1 && r.text(k) != ";"; k++ {
			text += r.text(k)
		}
		switch {
		case r.text(start) == "require" && k == start+2 && r.tok(start+1).Kind == lexer.Word:
			return r.text(start + 1)
		case text == "local@INC=@INC":
			localized = true
		case text == "local$@" || text == "local$SIG{__DIE__}":
		case localized && (text == "pop@INC" || strings.HasPrefix(text, "pop@INCif")) && r.quiet(start+2, k) == "":
		default:
			return ""
		}
	}
	return ""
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
// its place (a bare block, a package block, a class block or a module's UNITCHECK block; -1 for none).
func (sr *stmtReader) statement(m int32, begin bool) (e *effect, why string, inner int32) {
	r, fo := sr.r, sr.r.f
	kind, child := sr.kind(m)
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	line := strconv.Itoa(r.line(from))
	switch kind {
	case "bare_statement_block", "bare_statement_package_definition":
		return nil, "", child
	case "bare_statement_class_definition", "bare_statement_class_declaration", "bare_statement_field_declaration":
		if !r.classOn(from) {
			// without the class feature, perl reads a call to a sub of that name
			return sr.expression(from, to, begin, line)
		}
		if kind == "bare_statement_class_definition" {
			// a class block's statements are its package's, run as the file's are; its :isa is read as a load
			return nil, "", child
		}
		return nil, "", -1
	case "bare_statement_expression":
		if e, why := sr.evaluated(m, begin); e != nil {
			return e, why, -1
		}
		return sr.expression(from, to, begin, line)
	case "bare_statement_sub_traditional", "bare_statement_sub_signature":
		if !begin && r.isPhaser(from, "UNITCHECK") {
			// a module's UNITCHECK block runs when its compilation ends, before the use loading it returns
			return nil, "", m
		}
		return nil, "", -1
	case "bare_statement_utilize", "bare_statement_null", "bare_statement_package_declaration", "bare_statement_phaser",
		"bare_statement_format", "bare_statement_yadayada":
		// a sub's body does not run, a BEGIN block is read as its own, a use is the scanner's, a class's :isa a load
		return nil, "", -1
	}
	if kind == "bare_statement_if" || kind == "bare_statement_unless" {
		if e, why, ok := sr.guarded(from, to, child, begin); ok {
			return e, why, -1
		}
		if e, why := sr.choices(m, begin); e != nil {
			return e, why, -1
		}
		if class := r.tried(from, to); class != "" {
			why := "a require of " + class + " in a condition, whose block is not read"
			return &effect{kind: triedEffect, class: class, end: r.tok(to - 1).End, why: "line " + line + ": " + why}, "", -1
		}
	}
	if why := r.unreadDefinition(from, to, begin); why != "" {
		return nil, "line " + line + ": " + why + " under " + r.text(from), -1
	}
	if why := r.quiet(from, to); why != "" {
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
// `*$x = ...`, or one of a list assigned, `(*x, *y) = ...`. A glob made local is restored, and one in a sub's body is
// not assigned where it is written, so neither is one.
func (r *forestReader) assignedGlobs(from, to int) []int {
	var out []int
	for k := from; k < to; k++ {
		k = r.skipSub(k, to)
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
	guarded, guard := "", to
	for k, depth := from, 0; k < to; k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			depth--
		case depth == 0 && k > from && r.tok(k).Kind == lexer.Word && statementModifiers[t]:
			guarded, guard = t, k
		}
	}
	at := func(why string) string { return "line " + line + ": " + why }
	head := r.text(from)
	switch {
	case (head == "require" || head == "do" && r.text(from+1) != "{") && from+1 < to:
		if guarded != "" {
			return nil, at("a " + head + " guarded by " + guarded), -1
		}
		arg := r.tok(from + 1)
		if from+2 < to && r.text(from+2) != "or" && r.text(from+2) != "||" {
			return nil, at("a " + head + " of a computed name"), -1
		}
		switch {
		case head == "require" && (arg.Kind == lexer.Number || arg.Kind == lexer.Quote && isVString(r.text(from+1)) || arg.Kind == lexer.Word && isVWord(r.text(from+1))):
			// require VERSION is a version check, which writes nothing
			return nil, "", -1
		case head == "require" && arg.Kind == lexer.Word:
			if name := r.text(from + 1); lexer.IsKeyword(name) {
				return nil, at("a require of " + name + ", which perl reads as its builtin"), -1
			}
			// require MODULE imports nothing, but loading it runs its top level, its hint calls and definitions
			return &effect{kind: loadEffect, class: r.text(from + 1), end: end}, "", -1
		case arg.Kind == lexer.Quote:
			it := quoteItem(r.text(from + 1))
			if it.kind != str || r.text(from + 1)[0] == '"' && strings.ContainsAny(it.str, "$@") {
				return nil, at("a " + head + " of a computed name"), -1
			}
			switch {
			case isRequiredPath(it.str):
				return &effect{kind: requireEffect, path: it.str, method: head, end: end}, "", -1
			case head == "require" && strings.HasSuffix(it.str, ".pm") && !strings.HasPrefix(it.str, "/") && !strings.HasPrefix(it.str, "."):
				// require "Foo/Bar.pm" loads the Foo::Bar module, as require Foo::Bar does; a do FILE of one runs it
				// anew and returns undef where it finds none, so it is not read
				return &effect{kind: loadEffect, class: strings.ReplaceAll(strings.TrimSuffix(it.str, ".pm"), "/", "::"), end: end}, "", -1
			}
			return nil, at("a " + head + " of " + it.str + ", a file the loader does not read"), -1
		}
		return nil, at("a " + head + " of a computed name"), -1
	case from+2 < to && r.tok(from).Kind == lexer.Word && r.text(from+1) == "->" && importMethods[r.text(from+2)] != "":
		class := strings.TrimSuffix(head, "::")
		method, into := importMethods[r.text(from+2)], strings.Contains(r.text(from+2), "::")
		switch {
		case guarded != "":
			return nil, at("an import guarded by " + guarded), -1
		case method == "unimport" && !pragmas[class]:
			return nil, at("an unimport"), -1
		case into && !pragmas[class]:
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
		name := strings.ReplaceAll(r.text(from+1), "'", "::")
		if strings.HasPrefix(name, "::") {
			name = "main" + name
		}
		if guarded != "" && (guarded != "unless" || sr.left || sr.cut || r.held(guard+1, to, sr.pkgAt(from)) != qualified(sr.pkgAt(from), name)) {
			return nil, at(globAssignment + " guarded by " + guarded), -1
		}
		later := callsLater(qualified(sr.pkgAt(from), name))
		if later != "" {
			later = at(globAssignment + " to " + later)
			if !strings.HasPrefix(name, "CORE::GLOBAL::") {
				return nil, later, -1
			}
		}
		e := &effect{kind: globEffect, name: name, pkg: sr.pkgAt(from), end: end}
		rhs := r.toks(from+3, guard)
		switch {
		case isVariableRef(rhs):
			e.target = "-"
		case len(rhs) > 2 && rhs[0].text == "sub":
			if proto, ok := anonProto(rhs); ok {
				e.target, e.proto = anonSub, proto
			}
		case len(rhs) == 3 && rhs[0].text == "\\" && rhs[1].text == "&" && rhs[2].kind == lexer.Word:
			e.target = rhs[2].text
		case len(rhs) == 2 && rhs[0].text == "*" && rhs[1].kind == lexer.Word:
			e.target, e.whole = rhs[1].text, true
		}
		if guarded != "" {
			if e.target == "" || e.target == "-" || e.whole {
				return nil, at(globAssignment + " guarded by " + guarded), -1
			}
			held := effect{kind: globEffect, target: e.name, pkg: e.pkg, held: true}
			e = &effect{kind: choiceEffect, name: e.name, pkg: e.pkg, end: end, inner: []effect{*e, held}}
		}
		return e, later, -1 // an override is declared, and what it does when called is not read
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
	case incEdits[head] != 0 || head == "@INC" && r.text(from+1) == "=":
		// unshift, push, shift or pop @INC, or @INC = LIST
		kind, rest := incEdits[head], r.toks(from+1, to)
		if head == "@INC" {
			kind, rest = setIncEffect, r.toks(from+2, to)
		} else {
			if len(rest) > 0 && rest[0].text == "(" && matched(rest) && rest[len(rest)-1].text == ")" {
				rest = rest[1 : len(rest)-1]
			}
			if len(rest) == 0 || rest[0].text != "@INC" || (kind == shiftEffect || kind == popEffect) && len(rest) != 1 {
				break
			}
			rest = rest[1:]
		}
		e := &effect{kind: kind, list: items(rest), end: end}
		if guarded != "" {
			e.why = "an @INC edit guarded by " + guarded
		}
		return e, "", -1
	case (head == "class" || head == "field" || head == "method") && r.classOn(from) &&
		(r.tok(from+1).Kind == lexer.Word || r.tok(from+1).Kind == lexer.Variable):
		// with the class feature in force, a declaration: a forest not narrowed to it also reads a call to a sub of
		// that name, which perl does not
		return nil, "", -1
	case head == "chdir":
		if e := sr.chdir(from, to, end); e != nil {
			return e, "", -1
		}
		return nil, at("a chdir the loader does not compute"), -1
	case !begin && sr.exportList(from, to):
		// a module's export lists and @ISA at its top level, which readForest reads
		return nil, "", -1
	case xsLoaders[head]:
		// loading a module's C defines the subs its .xs implements, which the loader reads from the .xs where found
		if why := r.quiet(from+1, to); why == "" {
			return nil, "", -1
		}
	}
	if why := r.unreadDefinition(from, to, begin); why != "" {
		return nil, at(why), -1
	}
	if why := r.quiet(from, to); why != "" {
		return nil, at(why), -1
	}
	return nil, "", -1
}

// chdir reads `chdir DIR`, `chdir(DIR)` or `chdir DIR or die ...` over tokens from to to, DIR a literal string, under
// no modifier or `if` or `unless` a file test on a literal: perl 5.42.0's t/ preamble, `chdir 't' if -d 't'`. nil for
// any other.
func (sr *stmtReader) chdir(from, to, end int) *effect {
	r := sr.r
	literal := func(ts []tok) (string, bool) {
		if len(ts) == 3 && ts[0].text == "(" && ts[2].text == ")" {
			ts = ts[1:2]
		}
		if len(ts) != 1 || ts[0].kind != lexer.Quote {
			return "", false
		}
		it := quoteItem(ts[0].text)
		return it.str, it.kind == str && !(ts[0].text[0] == '"' && strings.ContainsAny(it.str, "$@"))
	}
	rest := r.toks(from+1, to)
	e := &effect{kind: chdirEffect, end: end}
	if i := slices.IndexFunc(rest, func(t tok) bool { return t.text == "if" || t.text == "unless" }); i >= 0 {
		guard := rest[i+1:]
		if len(guard) < 2 || guard[0].text != "-d" && guard[0].text != "-e" && guard[0].text != "-f" {
			return nil
		}
		p, ok := literal(guard[1:])
		if !ok {
			return nil
		}
		e.test, e.testPath, e.unless, rest = guard[0].text, p, rest[i].text == "unless", rest[:i]
	} else if i := slices.IndexFunc(rest, func(t tok) bool { return t.text == "or" || t.text == "||" }); i >= 0 {
		// `or die ...` runs only where the chdir fails
		if r.quiet(from+2+i, to) != "" {
			return nil
		}
		rest = rest[:i]
	}
	p, ok := literal(rest)
	if !ok {
		return nil
	}
	e.path = p
	return e
}

// guarded reads `if (-X 'PATH') { ... }` or `unless`, with no elsif or else, over tokens from to to, X d, e or f:
// its block's effects, applied where the file test holds as perl evaluates it then, and why any were not read. ok is
// false for any other if or unless. perl 5.42.0's t/mro preamble is `unless (-d 'blib') { chdir 't' if -d 't'; }`.
func (sr *stmtReader) guarded(from, to int, n int32, begin bool) (e *effect, why string, ok bool) {
	r := sr.r
	if r.text(from+1) != "(" || r.text(from+2) != "-d" && r.text(from+2) != "-e" && r.text(from+2) != "-f" {
		return nil, "", false
	}
	shut := closer(r, from+1)
	if shut != from+4 || r.tok(from+3).Kind != lexer.Quote || r.text(shut+1) != "{" || closer(r, shut+1) != to-1 {
		return nil, "", false
	}
	it := quoteItem(r.text(from + 3))
	if it.kind != str || r.text(from + 3)[0] == '"' && strings.ContainsAny(it.str, "$@") {
		return nil, "", false
	}
	effects, skip := sr.read(n, begin)
	return &effect{kind: guardEffect, test: r.text(from + 2), testPath: it.str, unless: r.text(from) == "unless", inner: effects}, strings.Join(skip, "; "), true
}

// callsChdir is whether tokens from to to call chdir.
func (r *forestReader) callsChdir(from, to int) bool {
	for k := from; k < to; k++ {
		if r.text(k) == "chdir" && r.tok(k).Kind == lexer.Word && r.text(k-1) != "->" && r.text(k+1) != "=>" {
			return true
		}
	}
	return false
}

// chdir applies a compile-time chdir as perl's does: where its guard holds, the working directory moves to the
// directory named, relative to it, if that is a directory; one not computed leaves it unknown.
func (s *session) chdir(e effect) {
	switch {
	case e.why != "":
		if s.cwdUnknown == "" {
			s.cwdUnknown = e.why
		}
		return
	case s.cwdUnknown != "" || !s.holds(e):
		return
	}
	s.tests()
	if fi, err := os.Stat(s.at(e.path)); err == nil && fi.IsDir() {
		s.cwd = s.at(e.path)
	}
}

// at is path against the working directory.
func (s *session) at(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.cwd, path)
}

// holds is whether an effect's guard holds, its file test answered against the filesystem as perl answers it from the
// working directory now; true for no guard, false where that directory is not known.
func (s *session) holds(e effect) bool {
	if e.test == "" {
		return true
	}
	if s.cwdUnknown != "" {
		return false
	}
	s.tests()
	fi, err := os.Stat(s.at(e.testPath))
	holds := err == nil && (e.test == "-e" || e.test == "-d" && fi.IsDir() || e.test == "-f" && fi.Mode().IsRegular())
	return holds != e.unless
}

// next takes the first of work, a guard's block's effects put in its place where it holds, answered once the effects
// before it have applied; ok is false once none is left. A require in an eval that fails does nothing, and one whose
// file may die is given why.
func (s *session) next(work *[]effect) (e effect, ok bool) {
	for len(*work) > 0 {
		e, *work = (*work)[0], (*work)[1:]
		switch {
		case e.kind == guardEffect:
			if s.holds(e) {
				*work = append(slices.Clone(e.inner), *work...)
			}
		case e.eval && s.fails(e):
			return effect{kind: unreadEffect, class: cmp.Or(e.class, e.path), pkg: e.pkg, end: e.end}, true
		default:
			if name := cmp.Or(e.class, e.path); e.eval && s.written[name] == nil {
				d := s.deaths
				if m := s.module(name); m.mayDie && !m.ran {
					e.why = "a require in an eval of " + name + ", which may die"
				}
				s.deaths = d // the eval's, not the file's
			}
			return e, true
		}
	}
	return effect{}, false
}

// misses is whether perl misses the file path, an ownPath, where the loader does: it looks from the same directory.
func (s *session) misses(path string) bool {
	return filepath.IsAbs(path) || s.inc.Cwd != "" && s.cwdUnknown == ""
}

// fails is whether perl dies at e, a require of a file it does not find: the whole of @INC known, or a path from a
// working directory that is.
func (s *session) fails(e effect) bool {
	whole := s.whole && s.partial == ""
	switch {
	case e.kind == loadEffect && s.written[e.class] == nil:
	case e.kind == requireEffect && e.method == "require":
		if e.class = e.path; ownPath(e.path) {
			whole = s.misses(e.path)
		}
	default:
		return false
	}
	if !whole {
		return false
	}
	m := s.module(e.class)
	return m.facts == nil && m.compiling == nil && m.reason == notFound
}

// incEdits are the words that edit @INC as a statement's head, by the effect each is.
var incEdits = map[string]effectKind{"unshift": libEffect, "push": pushEffect, "shift": shiftEffect, "pop": popEffect}

// exportList is whether tokens from to to are a statement readForest reads as a module's export list or @ISA: `[our]
// @EXPORT = LIST` (or @EXPORT_OK, %EXPORT_TAGS, @ISA) at the file's top level, its list quiet.
func (sr *stmtReader) exportList(from, to int) bool {
	r := sr.r
	k := from
	if r.text(k) == "our" {
		k++
	}
	switch r.text(k) {
	case "@EXPORT", "@EXPORT_OK", "%EXPORT_TAGS", "@ISA":
	default:
		return false
	}
	return r.text(k+1) == "=" && r.depth[from] == 0 && r.starts[from] && r.quiet(k+2, to) == ""
}

// anonProto is the prototype of an anonymous sub, `sub {...}` or `sub (PROTO) {...}`, "" for none; ok is false where
// anything else stands between sub and its body (an attribute, a signature the loader does not read as one).
func anonProto(ts []tok) (proto string, ok bool) {
	i := slices.IndexFunc(ts, func(t tok) bool { return t.text == "{" })
	if i < 1 || !matched(ts[i:]) {
		return "", false
	}
	head := ts[1:i]
	switch {
	case len(head) == 0:
		return "", true
	case len(head) == 1 && strings.HasPrefix(head[0].text, "(") && strings.HasSuffix(head[0].text, ")"):
		return head[0].text, true
	case len(head) >= 2 && head[0].text == "(" && head[len(head)-1].text == ")":
		var b strings.Builder
		for _, t := range head {
			b.WriteString(t.text)
		}
		if p := b.String(); !strings.ContainsAny(p[1:len(p)-1], "()") && !strings.ContainsFunc(p, func(c rune) bool {
			return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		}) {
			return p, true
		}
	}
	return "", false
}

// callsLater says which name perl calls later in the compile a qualified glob name is (amendment §3.2), "" for none:
// CORE::GLOBAL::*, an import, unimport or VERSION (UNIVERSAL's included), DESTROY, AUTOLOAD, a MODIFY_*_ATTRIBUTES.
// A sub written there, read or not, is an unbounded unknown write at the write.
func callsLater(name string) string {
	_, last, _ := strings.Cut(name[max(strings.LastIndex(name, "::"), 0):], "::")
	if !strings.Contains(name, "::") {
		last = name
	}
	switch {
	case strings.HasPrefix(name, "CORE::GLOBAL::"):
		return name + ", an override perl calls in place of the builtin"
	case last == "import" || last == "unimport" || last == "VERSION":
		return name + ", which perl calls at a use or no"
	case last == "DESTROY" || last == "AUTOLOAD":
		return name + ", which perl calls when an object is freed"
	case strings.HasPrefix(last, "MODIFY_") && strings.HasSuffix(last, "_ATTRIBUTES"):
		return name + ", which perl calls for an attribute"
	}
	return ""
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
		k = r.skipSub(k, to)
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
		k = r.skipSub(k, to)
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

// quiet says why tokens from to to may change the compile-time state a parse reads, "" where they are known to leave
// it unchanged (amendment §3.1's allow-list): they call no sub and write no such state. A call is a word other than
// quietWords' (a method call, `&name`, a call through a variable, a string eval, a do FILE, bless and tie among them),
// or code a quote runs. The state is a glob assigned, a stash, @ISA and the export lists, %INC and @INC, %SIG and the
// hint variables, and an attribute, whose handler perl calls. Reading a variable is not a call: a value is tied or
// overloaded only by code the loader did not evaluate, which has already written unknown (residual I-R6).
func (r *forestReader) quiet(from, to int) string {
	if len(r.assignedGlobs(from, to)) > 0 {
		return globAssignment + " not read"
	}
	for k := from; k < to; k++ {
		t, prev, next := r.text(k), r.text(k-1), r.text(k+1)
		switch kind := r.tok(k).Kind; {
		case kind == lexer.Word:
			switch {
			case next == "=>" || prev == "{" && next == "}" || next == "->" || next == "::":
				// a string, a hash key, or a class whose method call is judged at its ->
			case prev == "&" && r.text(k-2) == `\`, prev == "package", prev == "sub", prev == "method" && r.classOn(k-1):
			case t == "sub" || t == "method" && r.classOn(k) || t == "BEGIN" || t == "format":
				k = r.skipSub(k, to)
			case t == "use" || t == "no":
				// read as its own statement by the scanner
				for k < to && r.tok(k).Kind != lexer.Semicolon {
					k++
				}
			case (t == "do" || t == "eval") && next == "{":
			case t == "eval":
				return "a string eval"
			case t == "do":
				return "a do FILE"
			case !quietWords[t]:
				return "a call to " + t
			}
		case kind == lexer.Variable:
			if stateVar(t) && r.written(k) {
				return "a write to " + t
			}
		case kind == lexer.DerefSigil:
			// `${"main::"}{f}`, `@{$n}`, `$$n{f}`: what is dereferenced may be a name, symbolic, of any of that state
			if r.written(k) || r.tok(k+1).Kind == lexer.Variable && r.written(k+1) {
				return "a write through a dereference, whose name may be symbolic"
			}
		case kind == lexer.HeredocOpen:
			if b := r.s.Body(k); len(b) > 0 && !strings.HasPrefix(strings.TrimLeft(t, "<~"), "'") &&
				!strings.HasPrefix(strings.TrimLeft(t, "<~"), `\`) && interpolationRuns(string(r.src[b[0].Start:b[0].End])) {
				return "code a heredoc runs"
			}
		case kind == lexer.Quote || kind == lexer.HeredocBody:
			if quoteRuns(t) {
				return "code a quote runs"
			}
		case t == "->":
			if next != "[" && next != "{" && next != "@*" && next != "$*" && next != "%*" && next != "$#*" {
				if r.tok(k+1).Kind == lexer.Word || r.tok(k+1).Kind == lexer.Variable {
					return "a method call"
				}
				return "a call through a variable"
			}
		case t == "&" && prev != `\` && (r.tok(k+1).Kind == lexer.Word || r.tok(k+1).Kind == lexer.Variable || next == "{" || next == "$"):
			return "a call through &"
		case t == ":" && r.tok(k+1).Kind == lexer.Word && !quietWords[next]:
			return "an attribute or a label, " + next
		}
	}
	return ""
}

// skipSub is the token ending the sub, method, BEGIN or format at token k, whose body does not run where it is written
// (a BEGIN block is read as its own), or k where none starts there.
func (r *forestReader) skipSub(k, to int) int {
	switch r.text(k) {
	case "sub", "method", "BEGIN", "format":
	default:
		return k
	}
	if r.tok(k).Kind != lexer.Word || r.text(k-1) == "->" || r.text(k+1) == "=>" || r.text(k) == "method" && !r.classOn(k) {
		return k
	}
	j := k + 1
	for j < to && r.text(j) != "{" && r.text(j) != ";" {
		j++
	}
	if r.text(j) == "{" {
		j = closer(r, j)
	}
	return j
}

// quietWords are the words quiet admits: perl's declarations and control words, its builtins that call no code of the
// file's and write none of the state a parse reads (given operands that write none either), and the standard
// filehandles.
var quietWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`my our local state if elsif else unless while until for foreach last next redo
		return and or not xor x lt gt le ge eq ne cmp isa qw q qq __PACKAGE__ __FILE__ __LINE__ __SUB__ __DATA__ __END__
		undef defined ref scalar exists delete keys values each wantarray caller join split sprintf lc uc lcfirst ucfirst
		length substr index rindex reverse sort map grep push pop shift unshift splice abs int hex oct ord chr sqrt
		quotemeta pack unpack chomp chop die warn print printf say time localtime gmtime open close binmode eof readline
		fileno exists lock sprintf wantarray STDIN STDOUT STDERR ARGV`) {
		quietWords[w] = true
	}
}

// stateVar is whether a variable token names compile-time state a parse reads: a stash (`%M::`, `$M::{x}`), @ISA, an
// export list, %INC or @INC, %SIG, or a hint variable ($^H, %^H, ${^WARNING_BITS}), in any package and sigil.
func stateVar(text string) bool {
	if strings.Contains(text, "^H") || strings.Contains(text, "^WARNING_BITS") {
		return true
	}
	name := strings.ReplaceAll(strings.TrimLeft(text, "$@%&*#{"), "'", "::")
	if name == "" || strings.HasSuffix(name, "::") {
		return name != ""
	}
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	switch name {
	case "INC", "ISA", "EXPORT", "EXPORT_OK", "EXPORT_TAGS", "EXPORT_FAIL", "SIG":
		return true
	}
	return false
}

// written is whether the variable at token k is written: assigned, its element assigned (`$X{k} = ...`), in a list
// assigned, or the operand of a word that changes it. A read is not a write (residual I-R6).
func (r *forestReader) written(k int) bool {
	switch r.text(k - 1) {
	case "push", "unshift", "pop", "shift", "splice", "delete", "undef", "\\":
		return true
	case "(":
		if w := r.text(k - 2); w == "push" || w == "unshift" || w == "pop" || w == "shift" || w == "splice" || w == "delete" || w == "undef" {
			return true
		}
	}
	j := k + 1
	for r.text(j) == "{" || r.text(j) == "[" {
		j = closer(r, j) + 1
	}
	if t := r.text(j); t == "=" || strings.HasSuffix(t, "=") && len(t) > 1 && t != "==" && t != "!=" && t != "<=" && t != ">=" {
		return true
	}
	return r.listAssigned(k)
}

// quoteRuns is whether a quote-like token runs code: a `(?{ })` or `(??{ })`, a substitution with the e flag, or, in
// an interpolating quote, an expression interpolation runs (interpolationRuns).
func quoteRuns(text string) bool {
	if text == "" {
		return false
	}
	if strings.Contains(text, "(?{") || strings.Contains(text, "(??{") {
		return true
	}
	if len(text) > 1 && text[0] == 's' && !isWordByte(text[1]) {
		flags := text[strings.LastIndexFunc(text, func(c rune) bool { return !(c >= 'a' && c <= 'z') })+1:]
		if strings.Contains(flags, "e") {
			return true
		}
	}
	if text[0] == '\'' || len(text) > 1 && (text[0] == 'q' && !isWordByte(text[1]) || strings.HasPrefix(text, "qw") || text[0] == 'y' && !isWordByte(text[1])) ||
		strings.HasPrefix(text, "tr") && len(text) > 2 && !isWordByte(text[2]) {
		return false
	}
	return interpolationRuns(text)
}

// interpolationRuns is whether interpolating text holds an interpolation that may run code: `${ EXPR }` or `@{ EXPR }`
// whose EXPR is not a name or a plain variable, or a subscript, `$x[...]`, `$x{...}` or after `->`, that is not a
// number, a word, a plain quoted string or a plain variable. Anything else is what the loader cannot see into.
func interpolationRuns(text string) bool {
	match := func(i int) int {
		open, depth := text[i], 0
		shut := map[byte]byte{'{': '}', '[': ']'}[open]
		for j := i; j < len(text); j++ {
			switch {
			case text[j] == '\\':
				j++
			case text[j] == open:
				depth++
			case text[j] == shut:
				if depth--; depth == 0 {
					return j
				}
			}
		}
		return -1
	}
	plain := func(s string) bool {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "$")
		if len(s) > 1 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
			s = s[1 : len(s)-1]
		}
		return !strings.ContainsFunc(s, func(c rune) bool { return c > 127 || !isWordByte(byte(c)) && c != ':' && c != '^' })
	}
	for i := 0; i+1 < len(text); i++ {
		switch {
		case text[i] == '\\':
			i++
			continue
		case text[i] != '$' && text[i] != '@':
			continue
		}
		j := i + 1
		for j < len(text) && text[j] == '$' {
			j++
		}
		switch {
		case j < len(text) && text[j] == '{':
			end := match(j)
			if end < 0 || !plain(text[j+1:end]) {
				return true
			}
			j = end + 1
		case j < len(text) && (isWordByte(text[j]) || text[j] == ':'):
			for j < len(text) && (isWordByte(text[j]) || text[j] == ':' && j+1 < len(text) && text[j+1] == ':') {
				if text[j] == ':' {
					j++
				}
				j++
			}
		default:
			continue
		}
		for {
			if strings.HasPrefix(text[j:], "->") && j+2 < len(text) && (text[j+2] == '[' || text[j+2] == '{') {
				j += 2
			}
			if j >= len(text) || text[j] != '[' && text[j] != '{' {
				break
			}
			end := match(j)
			if end < 0 || !plain(text[j+1:end]) {
				return true
			}
			j = end + 1
		}
		i = j - 1
	}
	return false
}

// compiler compiles one file in perl's compile order (perigrin: "Incremental loader", then "Re-parse is fine
// (Recommended)"): its use statements and BEGIN blocks, read from the path decided so far, each resolved as it ends, a
// use inside a BEGIN block before the block, as an inner block runs before its outer; and each branch point decided
// (forest.Decide) under the scope the statements resolved so far hold at its byte, before any statement ending past
// it is resolved. Where a decision changes the path, the decided path is re-parsed and the statements ending after
// the point are read from it; nothing is re-lexed or reloaded, and what is resolved is kept. Where the chart refuses a
// path, the statements it holds before the byte it dies at are resolved all the same, as perl compiles each before it
// reads on, and where one turns a feature on or off the path is mapped and read again. Each reading comes after at
// least one more statement is resolved, so the readings end.
//
// shortcut: each reading is of the whole file, so its cost is the square of the statements that turn a feature on or off
// where a later word reads otherwise; upgrade when the recognizer can resume at the first token a hint changes.
type compiler struct {
	s        *session
	module   string // "" for the file Load reads
	tab      *grammar.Tables
	src      []byte
	pos      []int32 // lex.Decode's map, nil where src is no UTF-16 source
	narrowed bool
	sc       *fileScope
	// b, f and st are the path read: its build, its scan, and its statements
	b  *File
	f  *file
	st *statements
	// done is the byte every statement resolved ends at or before; todo is those still to resolve, in the order they end
	done    int
	todo    []pending
	skipped []skippedAt
	// decisions are the fix-up's, in byte order
	decisions []forest.Decision
	// replay is the module's reading from the session's cache and for it, nil where there is none
	replay *replay
}

// pending is a use statement or a BEGIN block still to resolve: the byte it ends at, and what resolves it.
type pending struct {
	end     int
	resolve func()
}

// skippedAt is a skipped BEGIN block of the file Load reads, with the byte it starts at, by which Skipped is ordered.
type skippedAt struct {
	start int
	Skipped
}

// compile compiles src, module's source ("" for the file Load reads, whose plain build is plain): the path decided,
// its statements resolved, narrowed as a module's is where narrowed.
func (s *session) compile(tab *grammar.Tables, src []byte, pos []int32, narrowed bool, module string, plain *File) *compiler {
	c := &compiler{s: s, module: module, tab: tab, src: src, pos: pos, narrowed: narrowed, sc: &fileScope{}}
	s.open = append(s.open, c.sc)
	if plain != nil {
		c.take(plain) // the plain lex's path, which every decision starts from
	}
	c.replay = s.replaying(c)
	c.decisions = c.decide()
	c.replay.decided(c)
	return c
}

// at is the fix-up's question at a point at byte at of path p: every statement ending at or before it resolved, from
// p's parse, and the scope they hold; at the end of the file, whose points are decided, their hints alone. Where a
// statement's hint has the file lexed again it stops there, and the statements after it are resolved from the path it is
// asked with next.
func (c *compiler) at(at int, p lex.Path, _ func() *forest.Forest) forest.Scope {
	c.read(p)
	c.replay.asking(at)
	c.resolve(at)
	return c.answer(at)
}

// answer is the answer to a question at byte at, every statement for it resolved.
func (c *compiler) answer(at int) forest.Scope {
	scope := c.scopeAt(at)
	c.replay.answered(c, scope)
	return scope
}

// scopeAt is the scope the statements resolved so far hold for a question at byte at.
func (c *compiler) scopeAt(at int) forest.Scope {
	if at == math.MaxInt {
		return forest.Scope{Hints: c.sc.lexHints()}
	}
	if c.module != "" {
		return c.sc.scope()
	}
	r := Result{Opened: c.s.res.Opened}
	c.sc.into(&r)
	return r.Scope()
}

// read reads p, parsed as the file's is, where it is not the path read already.
func (c *compiler) read(p lex.Path) {
	if c.b != nil && (c.b.Stream == p.Stream || slices.Equal(c.b.Stream.Raw, p.Stream.Raw) && slices.Equal(c.b.Stream.Tokens, p.Stream.Tokens)) {
		b := *c.b // the same tokens, under other features at most: the forest stands
		b.Stream = p.Stream
		if !slices.Equal(c.b.Stream.Features, p.Stream.Features) && c.f.reclassed(p.Stream) {
			// a class is a package only with its feature on
			// shortcut: re-reads every statement, narrow it if files switch the class feature many times
			c.take(&b)
		} else {
			c.b = &b
		}
		return
	}
	if last, ok := c.replay.find(p.Stream); ok {
		c.took(last)
		return
	}
	b := buildAs(c.tab, c.src, p, c.narrowed, c.s.stop)
	c.replay.parsed()
	if c.module == "" {
		b.Pos, b.Refusal = c.pos, b.Refusal.Mapped(c.pos) // the file Load reads reports the file's bytes, as Build's does
	}
	c.take(b)
}

// build is a path read: its build, its scan, and its statements as they were read, before a load resolves any.
type build struct {
	b  *File
	f  *file
	st *statements
}

// take reads b, a path's build: its scan and statements.
func (c *compiler) take(b *File) {
	f := scanAs(c.src, b.Stream, c.pos != nil)
	f.pos = c.pos
	c.s.stop.Ask()
	c.took(build{b, f, b.statements(f, c.module != "", c.s.stop)})
}

// took makes p the path read, with the statements in it still to resolve, those ending after done. What the cache may
// hold of p is shared, and the load's own part of its statements is a copy.
func (c *compiler) took(p build) {
	c.replay.keep(p)
	st := *p.st
	c.b, c.f, c.st = p.b, p.f, &st
	if c.module != "" {
		e := c.s.read[c.module]
		e.compiling, e.version = c.f.running(), c.f.version(c.module)
	}
	c.sc.st, c.sc.typed, c.st.sc, c.st.version = c.st, c.f.typedMy(), c.sc, c.s.inc.Version
	// perl runs each as it reaches its end, so one in another's arguments or block before it: one order for them all
	c.todo = nil
	for _, blk := range c.st.begins {
		c.todo = append(c.todo, pending{blk.end, func() { c.replay.resolving(c, nil, &blk); c.begin(blk) }})
	}
	for _, u := range c.f.uses {
		c.todo = append(c.todo, pending{u.end, func() { c.replay.resolving(c, &u, nil); c.use(u) }})
	}
	c.later()
	slices.SortStableFunc(c.todo, func(a, b pending) int { return a.end - b.end })
}

// later leaves in todo only the statements ending after done.
func (c *compiler) later() {
	c.todo = slices.DeleteFunc(c.todo, func(p pending) bool { return p.end <= c.done })
}

// resolve resolves every statement still to resolve that ends at or before limit, in the order they end, and stops
// after one whose hint has the file lexed again. No statement is resolved twice (done), so a file is lexed again at most
// once a statement.
func (c *compiler) resolve(limit int) {
	for {
		if len(c.todo) == 0 || c.todo[0].end > limit {
			c.done = max(c.done, limit)
			return
		}
		x, n := c.todo[0], len(c.sc.lexHints())
		c.todo = c.todo[1:]
		c.run(x)
		hs := c.sc.lexHints()
		c.replay.added(hs[n:])
		if c.remap(hs, n) {
			return
		}
	}
}

// run resolves x.
func (c *compiler) run(x pending) {
	c.s.stop.Ask()
	g, m := len(c.sc.unread), c.sc.mayMake()
	c.done = x.end
	x.resolve()
	if c.sc.mayMake() > m {
		u := Unread{Pos: x.end}
		if i := slices.IndexFunc(c.sc.unread[g:], func(u Unread) bool { return u.Name == "" }); i >= 0 {
			u = c.sc.unread[g+i]
		}
		c.sc.notRead(u.Module, u.Pos, u.Package) // what is not read may make any package
	}
}

// remap maps the path again where hs, the hints so far, are more than the n before a statement was resolved, and
// re-reads it where a token's terminals change: only isa and say are classed by a feature, so most hints re-read
// nothing. Where one turns signatures or class on or off the tokens themselves change: it reports true, and the fix-up
// lexes the file again.
func (c *compiler) remap(hs []forest.Hint, n int) bool {
	if len(hs) == n {
		return false
	}
	if c.b.Stream.Retold(c.src, c.tab.Tokens, hs[n:]) >= 0 {
		return true
	}
	s, unmapped := lex.Map(c.src, c.b.Stream.Raw, c.tab.Tokens, hs...)
	c.read(lex.Path{Stream: s, Unmapped: unmapped})
	return false
}

// use resolves one use statement; one the chart refuses the path before the end of is unread at its end.
func (c *compiler) use(u use) {
	if c.module != "" {
		c.s.read[c.module].at = u.at
	} else {
		c.s.top = u.end
	}
	if u.refused == "" {
		c.s.use(c.sc, u)
		return
	}
	c.sc.unread = append(c.sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: u.refused, Anywhere: true})
	if c.module != "" {
		c.sc.defGaps = append(c.sc.defGaps, u.module+" is not read: "+u.refused)
	}
}

// begin resolves one BEGIN block; one the chart refuses the path before the end of is skipped.
func (c *compiler) begin(blk beginBlock) {
	if c.module != "" {
		c.s.read[c.module].at = blk.at
	} else {
		c.s.top = blk.end
	}
	skip := func(why string) {
		c.skipped = append(c.skipped, skippedAt{blk.start, Skipped{Line: blk.line, Pos: blk.end, Package: blk.pkg, Reason: why}})
	}
	switch {
	case blk.refused == "":
		c.s.begin(c.sc, c.st, &blk, c.module)
		if c.module == "" && len(blk.skip) > 0 && blk.what == "" {
			skip(strings.Join(blk.skip, "; "))
		}
	case c.module != "":
		c.s.read[c.module].beginUnread = true
		c.sc.defGaps = append(c.sc.defGaps, fmt.Sprintf("the BEGIN block at line %d is not read: %s", blk.line, blk.refused))
	default:
		skip(blk.refused)
	}
}

// begin applies one BEGIN block's effects at its end, each in the package in force at its statement; a block not read in
// full is unread from its end, what applying them finds unread added to blk.skip.
func (s *session) begin(sc *fileScope, st *statements, blk *beginBlock, module string) {
	skip := func(why string) { blk.skip = append(slices.Clip(blk.skip), why) }
	paths, before := map[int]string{}, len(sc.unread) // of blk.skip, those only a choice between subs, by the sub's package
	of := ""                                          // the module's name, for why @INC is not known after a block that is not the file's own
	if module != "" {
		of = " of " + module
	}
	work := blk.effects
	for e, ok := s.next(&work); ok; e, ok = s.next(&work) {
		if e.eval && e.why != "" {
			skip(e.why)
			continue
		}
		at := *blk
		at.pkg = cmp.Or(e.pkg, blk.pkg) // on 5.42.0, `BEGIN { package P; *f = sub {} }` sets P::f
		switch e.kind {
		case unreadEffect:
			sc.notRead(e.class, blk.end, at.pkg)
		case requireEffect:
			n, u := len(sc.decls), len(sc.unread)
			s.require(sc, e.path, e.method, e.eval, blk.end, at.pkg)
			if module != "" {
				// what a required file defines is the module's own, and what it leaves unread leaves the module dynamic
				e := s.read[module]
				e.defined = append(e.defined, sc.decls[n:]...)
				e.beginUnread = e.beginUnread || len(sc.unread) > u
			}
		case importEffect:
			s.use(sc, use{module: e.class, list: e.list, listGiven: e.listGiven, method: e.method, end: blk.end, pkg: at.pkg, at: blk.at, importer: st})
		case loadEffect:
			if s.pragma(sc, e.class, blk.end, at.pkg) && s.module(e.class).facts == nil && !(s.whole && s.partial == "") {
				continue // perl has it, though the loader does not find it
			}
			// located as a use locates it: perl's Can't locate at the block, or the class declaration, where the
			// whole of @INC is known
			m := s.locate(use{module: e.class, end: blk.end, pkg: at.pkg, tried: e.eval})
			if !e.eval && m.compiling != nil {
				s.ask(ask{module: e.class, loads: true})
			}
			switch {
			case m.compiling != nil || m.facts != nil && pragmas[e.class]: // a pragma's subs are recorded
			case m.facts == nil:
				// what it defines is not read: a gap in what a module requiring it defines, as a use's is, and in the
				// file Load reads one from the block's end, where its definitions would begin
				sc.defGaps = append(sc.defGaps, e.class+" is not read: "+m.reason)
				if module == "" {
					sc.unread = append(sc.unread, Unread{Module: e.class, Pos: blk.end, Package: at.pkg, Reason: m.reason, Anywhere: true})
				}
			default:
				s.loaded(sc, m, use{module: e.class, end: blk.end, pkg: at.pkg})
				s.define(sc, m, use{module: e.class, end: blk.end, pkg: at.pkg}, false)
				if why := versionGap(e.class, e.version, m.facts); why != "" {
					sc.unread = append(sc.unread, Unread{Module: e.class, Pos: blk.end, Package: at.pkg, Reason: why})
				}
			}
		case incEffect:
			switch {
			case e.why != "":
				s.unknown(fmt.Sprintf("line %d%s: %s", blk.line, of, e.why))
			case strings.HasSuffix(e.path, ".pm"):
				s.written[strings.ReplaceAll(strings.TrimSuffix(e.path, ".pm"), "/", "::")] = st
			}
		case libEffect, pushEffect, shiftEffect, popEffect, setIncEffect:
			where := fmt.Sprintf("line %d%s: an @INC edit", blk.line, of)
			switch {
			case e.why != "":
				// a guarded edit may not run, so @INC is not known
				s.edited(fmt.Sprintf("line %d%s: %s", blk.line, of, e.why))
			case e.kind == libEffect:
				s.unshift(e.list, where)
			default:
				s.edit(e.kind, e.list, where)
			}
		case globEffect:
			s.glob(sc, st, e, at)
		case choiceEffect:
			if why := s.choice(sc, st, e, at); why != "" {
				// shortcut: the gap serves any name in the sub's package, not the sub's alone; upgrade if a wrong word there is missed
				q := qualified(at.pkg, e.name)
				paths[len(blk.skip)] = q[:strings.LastIndex(q, "::")]
				skip(why)
				sc.closedGaps++
			}
		case triedEffect:
			if !s.fails(effect{kind: loadEffect, class: e.class}) {
				skip(e.why)
			}
			sc.notRead(e.class, blk.end, at.pkg)
		case chdirEffect:
			s.chdir(e)
		}
	}
	for i := range sc.unread[before:] {
		sc.unread[before+i].Around = blk.pkg
	}
	if len(blk.skip) > 0 {
		if len(paths) == len(blk.skip) {
			sc.closedGaps++ // its one line in defGaps
		}
		// each unknown write is a gap at the block's end, where its effect would begin, and it may have reached @INC
		// and %INC, so a module not located after it is a gap (amendment §3.3)
		what := fmt.Sprintf("the %s at line %d", blk.name(), blk.line)
		if blk.what == "" {
			what = fmt.Sprintf("the BEGIN block at line %d", blk.line)
		}
		s.unknown(what + of + " writes what the loader does not read: " + blk.skip[0])
		if module != "" {
			s.read[module].beginUnread = true
		} else {
			s.namesFilter(string(st.sr.r.src[blk.start:blk.end]))
		}
		sc.defGaps = append(sc.defGaps, fmt.Sprintf("%s is not read: %s", what, strings.Join(blk.skip, "; ")))
		for i, why := range blk.skip {
			in, choice := paths[i]
			sc.unread = append(sc.unread, Unread{Module: blk.name(), Pos: blk.end, Package: cmp.Or(in, blk.pkg),
				Reason: fmt.Sprintf("%s is not read: %s", what, why), Anywhere: !choice})
		}
	}
}

// require declares what a required `.pl` file defines, into the package in force at pos: each sub with its prototype
// and each glob it assigns, prototype unknown. A file not read is unread with the reason; one still compiling, as
// perl's %INC answers it, gives nothing.
func (s *session) require(sc *fileScope, path, method string, tried bool, pos int, pkg string) {
	unread := func(name, reason string) {
		sc.unread = append(sc.unread, Unread{Module: path, Name: name, Pos: pos, Package: pkg, Reason: reason, Anywhere: name == ""})
	}
	if dotPath(path) && s.cwdUnknown != "" {
		why := "the working directory is not known: " + s.cwdUnknown
		unread("", why)
		s.unknown(path + " is not read: " + why)
		return
	}
	e := s.module(path)
	switch {
	case e.compiling != nil:
		return
	case e.facts == nil && e.reason == notFound && ownPath(path) && !s.misses(path):
		why := notFound + " from " + s.at(".") + ", which may not be perl's working directory"
		unread("", why)
		s.unknown(path + " is not read: " + why)
		if method == "require" && !tried && s.nested == 0 {
			s.withhold(path, pos, why)
		}
		return
	case e.facts == nil && e.reason == notFound && ownPath(path) && method == "require" && s.nested == 0:
		// perl searches no @INC for it, so a file not found is its compile error, as a module not located is
		s.fail(path, pos, "Can't locate "+path)
		unread("", e.reason)
		return
	case e.facts == nil && e.reason == notFound && method == "require" && s.nested == 0 && s.partial == "" && s.whole:
		s.fail(path, pos, fmt.Sprintf("Can't locate %s in @INC %s", path, s.checked()))
		unread("", e.reason)
		return
	case e.facts == nil:
		unread("", e.reason)
		if e.reason == notFound && method == "require" && !tried && s.nested == 0 && s.whole {
			s.withhold(path, pos, notFound+", but perl may look elsewhere: "+s.partial)
		}
		return
	case e.facts.Opaque:
		unread("", path+" "+e.facts.uncertain)
		return
	}
	sc.makes(e.facts.stashes, path, pos, pkg)
	s.ranToo(e)
	if e.facts.Subs != nil {
		// a required file compiles in the requiring package (on 5.42.0, `package Foo; BEGIN { require "./h.pl" }`
		// defines Foo::helper), and a sub under its own package statement is that package's, main's included (with
		// m.pl `package main; sub mhelper {}`, `package Foo; BEGIN { require "./m.pl" } main::mhelper 1, 2;` compiles)
		for _, name := range slices.Sorted(maps.Keys(e.facts.Subs)) {
			d := e.facts.Subs[name]
			if !d.known {
				unread(name, fmt.Sprintf("%s defines %s, whose prototype is not read", path, name))
			}
			if own, ok := strings.CutPrefix(name, requirer+"::"); ok {
				sc.decls = append(sc.decls, Decl{Name: own, Module: path, Pos: pos, Package: pkg}.with(d))
			} else {
				sc.defines(Decl{Name: name, Module: path, Pos: pos, Package: pkg}.with(d))
			}
		}
	} else {
		for _, name := range slices.Sorted(maps.Keys(e.facts.Protos)) {
			sc.decls = append(sc.decls, Decl{Name: name, Prototype: e.facts.Protos[name], PrototypeKnown: true, Module: path, Pos: pos, Package: pkg})
		}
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
	d := Decl{Name: e.name, Module: "BEGIN", Pos: blk.end, Package: blk.pkg, Replaces: marksImported(e)}
	if e.target == anonSub {
		d = d.with(anonDef(e.proto, sc.unread, blk.end))
	} else if e.target != "" {
		target, _ := s.subOf(sc, st, e.target, blk)
		d = d.with(target)
	}
	sc.decls = append(sc.decls, d)
	if !d.PrototypeKnown {
		sc.unread = append(sc.unread, Unread{Module: "BEGIN", Name: e.name, Pos: blk.end, Package: blk.pkg,
			Reason: fmt.Sprintf("the BEGIN block at line %d assigns %s a sub whose prototype is not read", blk.line, e.name)})
	}
}

// choice declares the name e's paths all assign where they share one prototype the loader read, and otherwise is why it
// does not: a sub declared with none would refuse what a path's own prototype lets perl read (`A / 2`, A's ()).
func (s *session) choice(sc *fileScope, st *statements, e effect, blk beginBlock) string {
	d := e.decide(func(a effect) (subDef, bool) {
		if a.target == anonSub {
			return anonDef(a.proto, sc.unread, blk.end), true
		}
		return s.subOf(sc, st, a.target, blk)
	}, sc.mayDefine() || len(blk.skip) > 0)
	if !d.known {
		return fmt.Sprintf("line %d: %s is assigned a sub whose prototype differs by path, or is not read", blk.line, e.name)
	}
	sc.decls = append(sc.decls, Decl{Name: e.name, Module: "BEGIN", Pos: blk.end, Package: blk.pkg, Replaces: marksImported(e)}.with(d))
	return ""
}

// marksImported is whether perl marks the sub a glob assignment gives a name as imported (glob_assign_ref): where the
// name is another package's than the one the assignment is compiled in.
func marksImported(e effect) bool {
	name := qualified(e.pkg, e.name)
	return name[:strings.LastIndex(name, "::")] != e.pkg
}

// decide is the sub a choice's paths all define, its prototype known where they share one; of finds one assignment's,
// false where there is no such sub. A held path whose sub is not there is not taken, or is there unknown where unread,
// something that may define it.
func (e effect) decide(of func(a effect) (subDef, bool), unread bool) subDef {
	var all []subDef
	for _, a := range e.inner {
		p, there := of(a)
		if a.held && !there && !unread {
			continue
		}
		all = append(all, p)
		if all[0] = all[0].and(p); !all[0].known {
			return subDef{}
		}
	}
	return all[0]
}

// subOf is a glob alias target's sub: CORE's, an import in scope at the block, a sub the
// file declares before it or one a loaded module defines; ok is false where there is none.
func (s *session) subOf(sc *fileScope, st *statements, target string, blk beginBlock) (d subDef, ok bool) {
	if name, ok := strings.CutPrefix(target, "CORE::"); ok {
		proto, known := s.coreProtos()[name]
		return subDef{proto: proto, known: known}, true
	}
	name := qualified(blk.pkg, target)
	for i := len(sc.decls) - 1; i >= 0; i-- {
		if d := sc.decls[i]; d.Lexical && d.Name == target || qualified(d.Package, d.Name) == name {
			return d.def(), true
		}
	}
	for i := len(st.subs) - 1; i >= 0; i-- {
		if sub := st.subs[i]; sub.at < blk.end && qualified("main", sub.name) == name {
			return st.def(sub), true
		}
	}
	for i := len(sc.defined) - 1; i >= 0; i-- {
		if d := sc.defined[i]; d.Name == name {
			return d.def(), true
		}
	}
	return subDef{}, false
}

// coreProtos are CORE.tpm's prototypes, nil where it is not read.
func (s *session) coreProtos() map[string]string {
	src, ok := s.decl("CORE")
	if !ok {
		return nil
	}
	f, err := tpm.DeclaredFacts(src)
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
	cond := truth(its[0])
	if cond == "" {
		cond = versionTruth(its[0], s.inc.Version)
	}
	target, ok := constantName(its[1])
	if !ok {
		sc.unread = append(sc.unread, Unread{Module: "if", Pos: u.end, Package: u.pkg, Reason: "use if's module is computed",
			Conditional: cond != "true", Anywhere: true})
		return
	}
	switch cond {
	case "false":
		return
	case "true":
		// if.pm calls MODULE->import with the rest: a literally empty rest, `()` or `qw()` included, is the bare use
		rest := its[2:]
		if isEmptyList(rest, true) {
			rest = nil
		}
		// a hint pragma's import or unimport, which the lexer cannot read behind if, is the loader's hint
		method := ""
		if pragmas[target] {
			method = map[bool]string{false: "import", true: "unimport"}[u.no]
		}
		s.use(sc, use{module: target, list: rest, listGiven: len(rest) > 0, method: method, end: u.end, pkg: u.pkg, at: u.at, no: u.no})
	default:
		sc.unread = append(sc.unread, Unread{Module: target, Pos: u.end, Package: u.pkg, Reason: "use if's condition is not known statically",
			Conditional: true, Anywhere: true})
		s.namesFilter("'" + target + "'")
		// one not there perl misses itself, or does not import
		if _, declared := s.decl(target); !declared && !leavesINC(target) {
			if _, why := s.find(target); why != notFound {
				s.unknown(target + " may be imported, by a use if whose condition is not known statically")
			}
		}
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

// versionTruth is the truth of a use if condition `$] OP NUMBER` against perl's `$]`, a numeric comparison: "" where
// the condition has another shape or no perl is resolved.
func versionTruth(it item, version string) string {
	if len(it.toks) != 3 || it.toks[0].text != "$]" || it.toks[2].kind != lexer.Number || version == "" {
		return ""
	}
	if n := it.toks[2].text; len(n) > 1 && n[0] == '0' && n[1] != '.' {
		return "" // octal, hexadecimal or binary: 05.010 is 5 . 8
	}
	v, err1 := strconv.ParseFloat(version, 64)
	n, err2 := strconv.ParseFloat(strings.ReplaceAll(it.toks[2].text, "_", ""), 64)
	if err1 != nil || err2 != nil {
		return ""
	}
	var r bool
	switch it.toks[1].text {
	case "<":
		r = v < n
	case "<=":
		r = v <= n
	case ">":
		r = v > n
	case ">=":
		r = v >= n
	case "==":
		r = v == n
	case "!=":
		r = v != n
	default:
		return ""
	}
	if r {
		return "true"
	}
	return "false"
}

// topLevel adds to a loaded file's facts what its BEGIN blocks' requires and its own top-level requires and imports
// define (residual A12 = D19): they have run by the end of the statement that loads it. A sub the file declares after
// a BEGIN block keeps its own prototype over one the block's require gave, as perl 5.42.0's later definition wins.
// What any of them leaves unread, and a BEGIN block skipped, makes it dynamic. A module its top level requires is loaded,
// and what it defines is the scope's this returns.
func (s *session) topLevel(facts *Facts, st *statements, e *entry, module string) *fileScope {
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
	s.open = append(s.open, sc)
	unread := func(why string) {
		s.unknown(module + "'s top level: " + why)
		sc.defGaps = append(sc.defGaps, why)
		facts.Dynamic = true
	}
	work := st.top
	for eff, ok := s.next(&work); ok; eff, ok = s.next(&work) {
		if eff.eval && eff.why != "" {
			unread(eff.why)
			continue
		}
		at := cmp.Or(eff.pkg, "main") // the package in force there, which the module's name need not be
		switch eff.kind {
		case unreadEffect:
			sc.notRead(eff.class, eff.end, at)
		case triedEffect:
			if !s.fails(effect{kind: loadEffect, class: eff.class}) {
				unread(eff.why)
			}
			sc.notRead(eff.class, eff.end, at)
		case requireEffect:
			s.require(sc, eff.path, eff.method, eff.eval, eff.end, at)
		case importEffect:
			s.use(sc, use{module: eff.class, list: eff.list, listGiven: eff.listGiven, method: eff.method, end: eff.end, pkg: at, top: true})
		case loadEffect:
			known := s.pragma(sc, eff.class, eff.end, at)
			m := s.module(eff.class)
			if !eff.eval && m.compiling != nil {
				s.ask(ask{module: eff.class, loads: true})
			}
			switch {
			case m.compiling != nil || m.facts != nil && pragmas[eff.class]:
			case m.facts == nil && known: // perl has it, though the loader does not find it
			case m.facts == nil:
				sc.defGaps = append(sc.defGaps, eff.class+" is not read: "+m.reason)
			default:
				// its definitions' gaps are the module's, not unread imports making it dynamic
				ds := &fileScope{}
				s.define(ds, m, use{module: eff.class, end: eff.end, pkg: at}, false)
				for _, d := range ds.defined {
					sc.defines(d)
				}
				sc.defGaps, sc.stashes = append(sc.defGaps, ds.defGaps...), append(sc.stashes, ds.stashes...)
			}
		case chdirEffect:
			s.chdir(eff)
		case libEffect, pushEffect, shiftEffect, popEffect, setIncEffect:
			where := module + "'s top level: an @INC edit"
			switch {
			case eff.why != "":
				s.unknown(module + "'s top level: " + eff.why)
			case eff.kind == libEffect:
				s.unshift(eff.list, where)
			default:
				s.edit(eff.kind, eff.list, where)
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

// hasEffectHead is whether the statement at token k begins as one with an effect does: `require`, `do`, `chdir`,
// `CLASS->import`, `*name =`, `$INC{...}`, an @INC edit, an `eval` block, or an `if` or `unless`.
func (r *forestReader) hasEffectHead(k int) bool {
	return r.text(k) == "require" || r.text(k) == "do" || r.text(k) == "chdir" || r.text(k) == "*" ||
		r.text(k) == "eval" && r.text(k+1) == "{" ||
		(r.text(k) == "if" || r.text(k) == "unless") && r.text(k+1) == "(" || incEdits[r.text(k)] != 0 || r.text(k) == "@INC" ||
		r.text(k) == "$INC" && r.text(k+1) == "{" ||
		r.tok(k).Kind == lexer.Word && r.text(k+1) == "->" && importMethods[r.text(k+2)] != ""
}

// span is a node's span as one key, so the two readings of `sub BEGIN {...}`, a traditional and a signature sub
// statement, are one.
func span(fo *forest.Forest, n int32) int64 {
	return int64(fo.Nodes[n].From)<<32 | int64(fo.Nodes[n].To)
}

// certain is the spans of the nodes keep marks that are in every reading of the forest under root: a node's set is
// its own span where kept, with the intersection over its alternatives of the union of its children's sets. Unlike
// mandatory, it holds a statement every reading has though readings divide the statements before it differently. Down
// from the root through nodes of one alternative every reading holds each node, so sets are made only under a node of
// several. It relies on the forest having no cycles, which holds because no symbol in the grammar derives itself.
func certain(fo *forest.Forest, root int32, keep func(int32) bool) map[int64]bool {
	h := heldPool.Get().(*held)
	defer h.free()
	if n := len(fo.Nodes); len(h.sets) < n {
		h.sets, h.seen = make([][]int64, n), make([]uint8, n)
	}
	got := map[int64]bool{}
	for work := []int32{root}; len(work) > 0; {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		if n == 0 || !h.first(n, heldWalked) {
			continue
		}
		x := fo.Nodes[n].Alt
		if x != 0 && fo.Alts[x].Next != 0 {
			for _, v := range h.under(fo, n, keep) {
				got[v] = true
			}
			continue
		}
		if keep(n) {
			got[span(fo, n)] = true
		}
		if x != 0 {
			work = append(work, fo.Alts[x].Left, fo.Alts[x].Right)
		}
	}
	return got
}

// held is certain's working state by node, kept from call to call so that asking about one BEGIN block of a file does
// not cost the file's size: the sets made, what has been seen of each node, and the nodes to clear.
type held struct {
	sets    [][]int64
	seen    []uint8
	touched []int32
}

var heldPool = sync.Pool{New: func() any { return new(held) }}

const (
	heldWalked = 1 << iota // certain has walked it
	heldSet                // its set is made
)

// first is whether node n is not yet seen as mark, and marks it.
func (h *held) first(n int32, mark uint8) bool {
	if h.seen[n]&mark != 0 {
		return false
	}
	if h.seen[n] == 0 {
		h.touched = append(h.touched, n)
	}
	h.seen[n] |= mark
	return true
}

// free clears h and gives it back to the pool.
func (h *held) free() {
	for _, n := range h.touched {
		h.sets[n], h.seen[n] = nil, 0
	}
	h.touched = h.touched[:0]
	heldPool.Put(h)
}

// under is node n's set, as certain defines it, sorted. Nodes share a set, so none is written once made.
func (h *held) under(fo *forest.Forest, n int32, keep func(int32) bool) []int64 {
	if n == 0 || !h.first(n, heldSet) {
		return h.sets[n]
	}
	var out []int64
	for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
		u, r := h.under(fo, fo.Alts[x].Left, keep), h.under(fo, fo.Alts[x].Right, keep)
		switch {
		case len(u) == 0:
			u = r
		case len(r) > 0:
			u = slices.Concat(u, r)
			slices.Sort(u)
			u = slices.Compact(u)
		}
		if x == fo.Nodes[n].Alt {
			out = u
			continue
		}
		out = slices.DeleteFunc(slices.Clone(out), func(v int64) bool { _, ok := slices.BinarySearch(u, v); return !ok })
	}
	if keep(n) {
		if i, ok := slices.BinarySearch(out, span(fo, n)); !ok {
			out = slices.Insert(slices.Clone(out), i, span(fo, n))
		}
	}
	h.sets[n] = out
	return out
}
