// ABOUTME: A module's facts, read from its .tpm or from its chart forest.
// ABOUTME: And one use applied to them: what it imports, and what it leaves unread.

package load

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// Facts are what one module says about itself: @EXPORT and @EXPORT_OK names
// (Exports), @EXPORT's alone (Defaults), each declared sub's prototype in parentheses ("" for none), %EXPORT_TAGS
// where literal; Opaque where an export list is computed, Dynamic where something may define subs unseen (its own
// import, a base other than Exporter, a glob assigned under a computed name), Builder for a Test::Builder::Module
// subclass, LoadsXS where it loads C; the packages its XS declares and the names literal glob assignments define; and
// Subs, every sub the module defines when it loads, in any package, by qualified name (§5.2a). A `.tpm`'s facts are
// Declared and also carry its signatures, variables, syntax, operators, errors and warnings.
type Facts struct {
	Exports, Defaults    []string
	Protos               map[string]string
	Tags                 map[string][]string
	Opaque, Dynamic      bool
	Builder, LoadsXS     bool
	Declared             bool
	Packages, Globs      []string
	Signatures           map[string][]types.Signature
	Variables            map[string]types.Param
	Guards               map[string]string // what a true return of a sub proves of its argument, its .tpm's `:guard(...)`
	Writes               map[string][]int  // the arguments that a sub writes, its .tpm's `:writes(...)`
	MayExit              map[string]bool   // the subs a call of which may end the program, its .tpm's `:may_exit`
	Fills                map[string]bool   // the subs a call of which may give subs to a package that is named, its .tpm's `:fills_package`
	Syntax               map[string]tpm.Syntax
	Operators, Relations []tpm.Operator
	Errors, Warnings     []string
	Subs                 map[string]subDef
	// ownImport is whether the import perl finds in it, once it is loaded, is a sub its own source writes out
	ownImport bool
	// quietImport is whether that import's body calls nothing and writes no state a parse reads (forestReader.quiet)
	quietImport bool
	// unimports is whether its own unimport may bring its caller a sub, which no list shows (statements.onlyHints)
	unimports bool

	// bases are the classes it inherits from, its import too, and reach what its subs may do to @INC, by qualified name,
	// for those that may do anything (tagReach)
	bases []string
	reach map[string]reach

	// subGaps are why the module may define a sub the loader does not read, each a loader gap at the use loading it.
	subGaps []string
	// uncertain is where a fact was read from a node not in every reading of the module's forest.
	uncertain string
	// tags are what its import does to the compiling scope; loadTags what its top level does to the scope that first
	// loads it, as perl 5.42.0 runs a module's top level with that scope compiling (`package Bt; require feature;
	// feature->import("say");` turns say on after `use Bt`).
	tags, loadTags tags
	// untags are what its unimport does to the compiling scope, at a `no`
	untags tags
	// stashes are the packages perl has once it is loaded: those its own code makes, and those the modules it loads do
	stashes []string
	// hintSubs are the unqualified names of its subs that may make a hint call; a .tpm's import alone is one
	hintSubs map[string]bool
	// declaresImport is whether its source declares its import, and hintless whether its .tpm declares one with no :hint,
	// so that its hints are read from its source; setsNoHint is whether that .tpm says it sets none (`:hint(none)`).
	declaresImport, hintless, setsNoHint bool
}

// requirer is the package Facts.Subs files a sub under no package statement in, standing for the package that loads
// the file, where perl defines it: on 5.42.0, `package Foo; use NoPkg;` with NoPkg.pm holding `sub nopkgx {}` defines
// Foo::nopkgx. No package can be named so.
const requirer = "\x00"

// subDef is a sub a module defines: its prototype in parentheses ("" for none), where known, and Decl's MaybeSignature.
type subDef struct {
	proto          string
	known          bool
	maybeSignature bool
}

// def is d's prototype as subDef has it.
func (d Decl) def() subDef { return subDef{d.Prototype, d.PrototypeKnown, d.MaybeSignature} }

// and is the sub d and e both are, with the prototype they share, unknown where it differs: the mark is no difference, and
// one that either has.
func (d subDef) and(e subDef) subDef {
	if d.proto != e.proto || d.known != e.known {
		return subDef{}
	}
	d.maybeSignature = d.maybeSignature || e.maybeSignature
	return d
}

// with is d with the prototype of def.
func (d Decl) with(def subDef) Decl {
	d.Prototype, d.PrototypeKnown, d.MaybeSignature = def.proto, def.known, def.maybeSignature
	return d
}

// qualified is name in package pkg as perl's gv_fetchpvn reads a sub's name: as written where qualified, `::x` and
// `main::x` being main's x.
func qualified(pkg, name string) string {
	switch {
	case strings.HasPrefix(name, "::"):
		name = "main" + name
	case !strings.Contains(name, "::"):
		name = pkg + "::" + name
	}
	for strings.HasPrefix(name, "main::") && strings.Count(name, "::") > 1 {
		name = name[len("main::"):]
	}
	return name
}

// declarationFacts are a `.tpm`'s facts, its packages' taken together, keyed by no
// package.
func declarationFacts(f *tpm.Facts) *Facts {
	out := &Facts{Protos: map[string]string{}, Declared: true, Subs: map[string]subDef{}}
	var hints []tpm.Hint
	declaresImport := false
	for _, err := range f.Errors {
		out.Errors = append(out.Errors, err.Error())
	}
	for _, w := range f.Warnings {
		out.Warnings = append(out.Warnings, w.Error())
	}
	for _, name := range slices.Sorted(maps.Keys(f.Packages)) {
		p := f.Packages[name]
		maps.Copy(out.Protos, p.Protos)
		// a .tpm declares the subs its packages define: a sub with signatures and no prototype has none, as an export does
		for sub := range p.Signatures {
			out.Subs[qualified(name, sub)] = subDef{known: true}
		}
		for sub, proto := range p.Protos {
			out.Subs[qualified(name, sub)] = subDef{proto: proto, known: true}
		}
		if len(p.Signatures) > 0 {
			if out.Signatures == nil {
				out.Signatures = map[string][]types.Signature{}
			}
			maps.Copy(out.Signatures, p.Signatures)
		}
		if len(p.Variables) > 0 {
			if out.Variables == nil {
				out.Variables = map[string]types.Param{}
			}
			maps.Copy(out.Variables, p.Variables)
		}
		if len(p.Guards) > 0 {
			if out.Guards == nil {
				out.Guards = map[string]string{}
			}
			maps.Copy(out.Guards, p.Guards)
		}
		if len(p.Writes) > 0 {
			if out.Writes == nil {
				out.Writes = map[string][]int{}
			}
			maps.Copy(out.Writes, p.Writes)
		}
		if len(p.MayExit) > 0 {
			if out.MayExit == nil {
				out.MayExit = map[string]bool{}
			}
			maps.Copy(out.MayExit, p.MayExit)
		}
		if len(p.Fills) > 0 {
			if out.Fills == nil {
				out.Fills = map[string]bool{}
			}
			maps.Copy(out.Fills, p.Fills)
		}
		if len(p.Tags) > 0 {
			if out.Tags == nil {
				out.Tags = map[string][]string{}
			}
			maps.Copy(out.Tags, p.Tags)
		}
		if len(p.Syntax) > 0 {
			if out.Syntax == nil {
				out.Syntax = map[string]tpm.Syntax{}
			}
			maps.Copy(out.Syntax, p.Syntax)
		}
		hints = append(hints, p.Hints...)
		out.setsNoHint = out.setsNoHint || p.SetsNoHint
		_, proto := p.Protos["import"]
		declaresImport = declaresImport || proto || len(p.Signatures["import"]) > 0
		out.Exports = append(out.Exports, p.Exports...)
		out.Defaults = append(out.Defaults, p.Defaults...)
		out.Operators = append(out.Operators, p.Operators...)
		out.Relations = append(out.Relations, p.Relations...)
	}
	out.tags = declaredTags(hints)
	if declaresImport && len(hints) == 0 {
		// its hints are read from its source (perigrin, 2026-12-23: "Read the source (Recommended)"). A .tpm that
		// declares no import keeps Exporter's, which sets none.
		out.hintless = true
	}
	out.hintSubs = map[string]bool{"import": declaresImport}
	return out
}

// addXS adds the subs a module's XS source implements (xsSubs): a sub it declares in Perl keeps that
// prototype, and a package its XS names beyond the module's own is one of its packages.
func (f *Facts) addXS(module string, subs map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(subs)) {
		proto := subs[name]
		if i := strings.LastIndex(name, "::"); i > 0 && name[:i] != module && !slices.Contains(f.Packages, name[:i]) {
			f.Packages = append(f.Packages, name[:i])
		}
		if _, defined := f.Subs[name]; !defined {
			if f.Subs == nil {
				f.Subs = map[string]subDef{}
			}
			f.Subs[name] = subDef{proto: proto, known: true}
		}
		name = strings.TrimPrefix(name, module+"::")
		if _, declared := f.Protos[name]; !declared {
			f.Protos[name] = proto
		}
	}
}

// readSource is a module's facts from its source: its forest built first, narrowed to an empty scope, its use
// statements and BEGIN blocks read from it and loaded, the forest resolved under them (forest.Resolve), its
// facts read from it, and what its own top-level requires and imports define added. A module the chart refuses
// is not read, and the reason says where and why.
func (s *session) readSource(module string, src []byte, pos []int32) (*Facts, string) {
	tab, err := s.tables()
	if err != nil {
		return nil, err.Error()
	}
	c := s.compile(tab, src, pos, true, module, nil)
	b, f, st, sc := c.b, c.f, c.st, c.sc
	if f.mayDie() {
		s.deaths++
	}
	refused := func(ref forest.Refusal) (*Facts, string) {
		line := 1 + strings.Count(string(f.src[:min(ref.Byte, len(f.src))]), "\n")
		ref = ref.Mapped(f.pos) // the byte is the file's, as the line is
		c.replay.store(c)
		return nil, fmt.Sprintf("the chart refuses %s: %s at line %d (byte %d)", module, ref.Reason, line, ref.Byte)
	}
	if b.Forest == nil {
		return refused(b.Refusal)
	}
	s.read[module].scope = sc
	facts, at := c.settle()
	if at >= 0 {
		return refused(forest.Refusal{Byte: at, Reason: "scope"})
	}
	if len(st.topSkip) > 0 {
		// an unknown write in its own top level may reach its own packages, and may reach @INC and %INC
		facts.Dynamic = true
		if pragmaSubs[module] == nil {
			// loading any of those pragmas leaves @INC as it was, measured on perl 5.42.0
			s.unknown(module + "'s top level writes what the loader does not read: " + st.topSkip[0])
		}
	}
	st.ended = true
	s.putInINC(st, module)
	top := s.topLevel(facts, st, s.read[module], module)
	facts.stashes = slices.Concat(slices.Collect(maps.Keys(b.Stream.Stashes)), sc.stashes, top.stashes)
	if len(st.topSkip) > 0 || facts.LoadsXS || sc.mayDefine() || top.mayDefine() {
		// its C, or what is not read, may make any
		facts.stashes = append(facts.stashes, lex.AnyStash)
	}
	slices.Sort(facts.stashes)
	facts.stashes = slices.Compact(facts.stashes)
	if facts.uncertain == "" {
		s.definitions(facts, module, st, sc, top)
	}
	c.replay.store(c) // not deferred: a load that is stopped stores nothing
	return facts, ""
}

// MayBeSignature is whether what a sub at byte at writes in parentheses after its name may be a signature, though it was
// read as a prototype: something before it that was not read, unread, may have turned the signatures feature on. A gap in
// one name's prototype turns nothing on.
func MayBeSignature(unread []Unread, at int) bool {
	return slices.ContainsFunc(unread, func(u Unread) bool { return u.Name == "" && u.Pos <= at })
}

// def is what the file's sub is to a file that loads it.
func (st *statements) def(sub fileSub) subDef {
	return subDef{sub.proto, true, sub.proto != "" && sub.parens && MayBeSignature(st.sc.unread, sub.at)}
}

// anonDef is `sub PROTO {...}` in a statement ending at byte at, after unread.
func anonDef(proto string, unread []Unread, at int) subDef {
	return subDef{proto, true, proto != "" && MayBeSignature(unread, at)}
}

// definitions sets what a module defines when it loads (§5.2a, R-P24), by qualified name, a later definition replacing
// an earlier as perl's does: at compile time its named subs, forward declarations included, and what its use
// statements and BEGIN blocks import or define (sc); then, as its top level runs, what its requires import or define
// (top) and its literal glob assignments of a sub. A glob assigned under a computed name, under a condition or read
// more than one way is a gap.
func (s *session) definitions(facts *Facts, module string, st *statements, sc, top *fileScope) {
	subs := map[string]subDef{}
	// into is the qualified name of a sub that a statement brought in: one under no package statement is the package's
	// that loads the file, as a sub written there is. On 5.42.0, `package R; BEGIN { require "./n.pl" }` defines R::f
	// where n.pl is `use Ex; 1;` and Ex exports f.
	var own []string
	into := func(d Decl) string {
		if d.Package == "main" && !strings.Contains(d.Name, "::") {
			if own == nil {
				own = st.f.packagesFrom("")
			}
			if k, _ := slices.BinarySearchFunc(st.f.toks, d.Pos, func(t tok, pos int) int { return cmp.Compare(t.start, pos) }); k > 0 && own[k-1] == "" {
				return requirer + "::" + d.Name
			}
		}
		return qualified(d.Package, d.Name)
	}
	type def struct {
		at   int
		name string
		d    subDef
		own  int32 // the node of a sub statement with a body
	}
	var compiled []def
	imp, body := qualified(module, "import"), int32(0)
	unimp, unbody := qualified(module, "unimport"), int32(0)
	for _, sub := range st.subs {
		name := qualified("main", sub.name)
		if sub.deflt {
			name = requirer + "::" + name[strings.LastIndex(name, "::")+2:]
		}
		compiled = append(compiled, def{sub.at, name, st.def(sub), st.withBody(sub)})
	}
	for _, d := range sc.inOrder() {
		if !d.Lexical {
			compiled = append(compiled, def{d.Pos, into(d), d.def(), 0})
		}
	}
	slices.SortStableFunc(compiled, func(a, b def) int { return a.at - b.at })
	for _, d := range compiled {
		subs[d.name] = d.d
		if d.name == imp {
			facts.ownImport, body = d.own != 0, d.own
		}
		if d.name == unimp {
			unbody = d.own
		}
	}
	for _, d := range top.inOrder() {
		if !d.Lexical {
			name := into(d)
			subs[name] = d.def()
			facts.ownImport = facts.ownImport && name != imp
			if name == unimp {
				unbody = 0
			}
		}
	}
	target := func(e effect) (subDef, bool) {
		if e.target == anonSub {
			return anonDef(e.proto, sc.unread, e.end), true
		}
		if name, core := strings.CutPrefix(e.target, "CORE::"); core {
			proto, ok := s.coreProtos()[name]
			return subDef{proto: proto, known: ok}, true
		}
		d, ok := subs[qualified(e.pkg, e.target)]
		return d, ok
	}
	facts.subGaps = slices.Clone(st.topSkip)
	unread := len(st.topSkip) > 0 || sc.mayDefine() || top.mayDefine()
	for _, e := range st.top {
		if (e.kind == choiceEffect || e.kind == globEffect) && qualified(e.pkg, e.name) == imp {
			facts.ownImport = false
		}
		if (e.kind == choiceEffect || e.kind == globEffect) && qualified(e.pkg, e.name) == unimp {
			unbody = 0
		}
		if e.kind == choiceEffect {
			d := e.decide(target, unread)
			if !d.known {
				facts.Dynamic = true
				facts.subGaps = append(facts.subGaps, e.name+" is assigned a sub whose prototype differs by path, or is not read")
				continue
			}
			subs[qualified(e.pkg, e.name)] = d
		}
		if e.kind != globEffect || e.target == "-" {
			continue
		}
		d, ok := target(e)
		if !ok && e.whole {
			// a glob holding no sub the loader read aliases none: on 5.42.0, `*a1 = *nosuch` leaves `'M::a1'->new`
			continue
		}
		subs[qualified(e.pkg, e.name)] = d
	}
	facts.Subs = subs
	_, unimports := subs[unimp]
	facts.unimports = unimports && (unbody == 0 || !st.onlyHints(unbody))
	facts.subGaps = append(facts.subGaps, slices.Concat(sc.defGaps, top.defGaps)...)
	// what is not read may have put Exporter's in its place
	facts.ownImport = facts.ownImport && len(facts.subGaps) == 0
	facts.quietImport = facts.ownImport && st.quietBody(body)
}

// define gives the scope at u what a module defines and the gaps in it, once: perl runs a module's body on its first
// load only, and under `use M ()` as well (P5). A definition whose prototype is not read is unread. used is whether a
// use statement loads it, which reports a module read more than one way itself.
func (s *session) define(sc *fileScope, e *entry, u use, used bool) {
	if e.facts != nil && pragmaSubs[u.module] == nil {
		sc.makes(e.facts.stashes, u.module, u.end, u.pkg)
	}
	if e.facts == nil {
		return
	}
	s.ask(ask{module: u.module, loads: true})
	if e.ran {
		return
	}
	e.ran = true
	if e.facts.uncertain != "" {
		// a module read more than one way defines nothing the loader trusts; a use of it says so, and one on the way
		// to it carries the gap
		why := u.module + " " + e.facts.uncertain
		sc.defGaps = append(sc.defGaps, why)
		if !used {
			sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why, Anywhere: true})
		}
		return
	}
	s.ranToo(e)
	for _, key := range slices.Sorted(maps.Keys(e.facts.Subs)) {
		d, name := e.facts.Subs[key], key
		if own, ok := strings.CutPrefix(key, requirer+"::"); ok {
			name = qualified(u.pkg, own)
		}
		sc.defines(Decl{Name: name, Module: u.module, Pos: u.end, Package: u.pkg}.with(d))
		if !d.known {
			sc.unread = append(sc.unread, Unread{Module: u.module, Name: name, Pos: u.end, Package: u.pkg,
				Reason: fmt.Sprintf("%s defines %s, whose prototype is not read", u.module, name)})
		}
	}
	if len(e.facts.subGaps) > 0 {
		// one gap for the module, joining each unknown write in its compile-time code and each gap in what the
		// modules it loads define (amendment §3.3)
		why := fmt.Sprintf("%s may define a sub that is not read: %s", u.module, strings.Join(e.facts.subGaps, "; "))
		sc.defGaps = append(sc.defGaps, why)
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why, Anywhere: true})
	}
}

// xsLoaders are the words that load a module's C code.
var xsLoaders = map[string]bool{"XSLoader::load": true, "bootstrap": true, "DynaLoader::bootstrap": true, "bootstrap_inherit": true}

// noteBase notes a base class: Exporter's import is the one the export lists describe, Test::Builder::Module's is modelled, and
// any other base's may define subs unseen.
func noteBase(name string, facts *Facts) {
	if name != "-norequire" {
		facts.bases = append(facts.bases, name)
	}
	switch name {
	case "Exporter", "-norequire":
	case "Test::Builder::Module":
		facts.Builder = true
	default:
		facts.Dynamic = true
	}
}

// quietPragmas are the core pragmas whose import defines no sub in the caller.
var quietPragmas = map[string]bool{
	"strict": true, "warnings": true, "utf8": true, "open": true,
	"vars": true, "feature": true, "lib": true, "integer": true,
	"bytes": true, "less": true, "sort": true, "overload": true,
	"parent": true, "base": true, "mro": true, "locale": true,
}

// fileScope is what one file's `use` statements bring in, in order: declarations, and what the modules they first
// load define (defined) with the gaps in that (defGaps).
type fileScope struct {
	decls   []Decl
	defined []Decl
	defGaps []string
	unread  []Unread
	// closedGaps is how many of defGaps and unread leave no package open: they say that a sub's prototype differs by
	// path, or that a module has an import of its own, whose body runs nothing that could load a module.
	// shortcut: a choice of this file's own blocks alone, so a use of a module holding such a choice still lets a typed my name any
	// package; upgrade once a module's facts say which of its gaps are of this kind
	closedGaps int
	ops        []Operator
	hints      []Hint
	// st is the file's statements, whose own sub statements a use subs reads a prototype from; nil where none are
	st *statements
	// stashes are the packages the modules it loads make, and typed whether it writes a typed my, which reads them
	stashes []string
	typed   bool
	lexed   lexed
}

// lexed are the hints lexHints gave last, of a scope of so many hints and declarations and a file that declares subs.
type lexed struct {
	hints, decls int
	subs         []fileSub
	hs           []forest.Hint
}

// mayDefine is whether something the file loaded or ran is unread, so that a sub the loader does not hold may be there.
// A gap in one name's prototype leaves no other sub in doubt.
// shortcut: this file's gaps alone, where a file on the way to it may have loaded an unread module that defines a sub in
// this one's package; upgrade if such a module turns up.
func (sc *fileScope) mayDefine() bool {
	return len(sc.defGaps) > 0 || slices.ContainsFunc(sc.unread, func(u Unread) bool { return u.Name == "" })
}

// mayMake is how many of the scope's gaps leave open which packages there are: those of mayDefine but for closedGaps.
func (sc *fileScope) mayMake() int {
	n := len(sc.defGaps) - sc.closedGaps
	for _, u := range sc.unread {
		if u.Name == "" {
			n++
		}
	}
	return n
}

// makes adds the packages loading module makes, stashes, from pos on, a hint where the file writes a typed my.
func (sc *fileScope) makes(stashes []string, module string, pos int, pkg string) {
	if len(stashes) == 0 {
		return
	}
	sc.stashes = append(sc.stashes, stashes...)
	if sc.typed {
		sc.hints = append(sc.hints, Hint{Hint: tpm.Hint{Pragma: stashPragma, On: true, Args: stashes}, Module: module, Pos: pos, Package: pkg})
	}
}

// keywords turns the words of syntax on or off as keywords from the end of u, for the rest of the scope it is in.
// shortcut: all of them whatever the list, where a module may take one to name them; upgrade when a .tpm tags what a
// flag of the list turns on.
func (sc *fileScope) keywords(syntax map[string]tpm.Syntax, on bool, u use) {
	if len(syntax) > 0 {
		sc.hints = append(sc.hints, Hint{Hint: tpm.Hint{Pragma: syntaxPragma, On: on}, Module: u.module, Pos: u.end, Package: u.pkg, syntax: syntax})
	}
}

// keywordKind is the keyword the chart reads a word of sx as, off for a kind it has no grammar for: such a word stays
// a word.
func keywordKind(sx tpm.Syntax) lex.Keyword {
	switch {
	case sx.Prefix:
		return lex.PrefixKeyword
	case !sx.Statement && slices.Equal(sx.Pieces, []string{"TERMEXPR"}):
		return lex.TermKeyword
	case sx.Statement && slices.Equal(sx.Pieces, []string{"ANONSUB"}):
		return lex.StatementKeyword
	}
	return lex.NoKeyword
}

// notRead is makes for what is not found or not read: a typed my from pos on may name any package, in this file and in
// one that loads it.
func (sc *fileScope) notRead(module string, pos int, pkg string) {
	sc.makes([]string{lex.AnyStash}, module, pos, pkg)
}

// scope is a parsed module's forest.Scope: its imports file-wide, at position 0 and keyed by the name in
// main and qualified in any other package (forest.Import's package ""). A later import of a name replaces an earlier.
// shortcut: file-wide, and without the library operators, which no
// shipped .tpm declares; a module needing one is refused rather than read wrongly. Upgrade by
// giving each declaration its Pos and Package.
func (sc *fileScope) scope() forest.Scope {
	index := map[string]int{}
	var imports []forest.Import
	for _, d := range sc.decls {
		key := d.Name
		if !d.Lexical && d.Package != "main" && !strings.Contains(d.Name, "::") {
			key = d.Package + "::" + d.Name
		}
		im := forest.Import{Name: key, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown, Overrides: d.Overrides()}
		if i, ok := index[key]; ok {
			imports[i] = im
			continue
		}
		index[key] = len(imports)
		imports = append(imports, im)
	}
	return forest.Scope{Imports: imports, Hints: sc.lexHints()}
}

// use applies one `use` statement.
func (s *session) use(sc *fileScope, u use) {
	at := func(name, proto string, known bool) Decl {
		return Decl{Name: name, Prototype: proto, PrototypeKnown: known, Module: u.module, Pos: u.end, Package: u.pkg, Replaces: true}
	}
	unread := func(name, reason string) {
		sc.unread = append(sc.unread, Unread{Module: u.module, Name: name, Pos: u.end, Package: u.pkg, Reason: reason})
	}
	unloaded := func(reason string) {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: reason, Anywhere: true})
	}
	if natives[u.module] && u.importer == nil && !u.top {
		// perl requires a native pragma as any module, and checks its version, before its import runs
		e := s.locate(u)
		if e.facts == nil && e.reason == notFound && s.whole && s.partial == "" {
			// perl dies loading the module that uses it, as for any module a loaded module cannot locate: on 5.42.0,
			// `BEGIN { @INC = ("nd") } use M;` with nd/M.pm using strict is "Can't locate strict.pm ... Compilation
			// failed in require"
			unloaded(e.reason)
			sc.defGaps = append(sc.defGaps, u.module+" is not read: "+e.reason)
			return
		}
		if why := s.pragmaVersion(u, e); why != "" {
			unread("", why)
			// in a loaded module, a gap in what it defines, which reaches the use that loads it
			sc.defGaps = append(sc.defGaps, why)
			return
		}
	}
	s.pragma(sc, u.module, u.end, u.pkg)
	switch {
	case u.module == "":
		// use VERSION: from 5.39 it imports the builtin bundle.
		if major, minor, ok := perlVersion(u.version); ok && (major > 5 || major == 5 && minor >= 39) {
			s.builtinBundle(sc, u)
		}
		return
	case u.module == "builtin":
		names, ok := literalNames(u.list)
		if !u.listGiven || !ok {
			return
		}
		for _, name := range names {
			if isBuiltinBundle(name) {
				s.builtinBundle(sc, u)
				continue
			}
			s.builtin(sc, u, name)
		}
		return
	case u.module == "constant":
		if u.no {
			return // constant.pm has no unimport
		}
		names, ok := constantNames(u.list)
		for _, name := range names {
			if name = strings.ReplaceAll(name, "'", "::"); strings.Contains(name, "::") {
				// constant.pm defines a qualified name, by :: or ', in its own package
				sc.defines(at(qualified(u.pkg, name), "()", true))
				continue
			}
			d := at(name, "()", true)
			// constant.pm assigns to a glob, which perl marks, only for a constant of no value or a name that has one
			// shortcut: a sub's alone is seen, not a variable's of the name; upgrade if a file has one
			d.Replaces = len(spread(u.list)) == 1 && u.list[0].kind != hash || sc.has(qualified(u.pkg, name), u.end)
			sc.decls = append(sc.decls, d)
		}
		if !ok {
			const why = "use constant computes a name, so a sub it declares is not read"
			unread("", why)
			// in a loaded module, a gap in what it defines, which reaches the use that loads it
			sc.defGaps = append(sc.defGaps, why)
		}
		return
	case u.module == "if":
		s.useIf(sc, u)
		return
	case u.module == "autouse" && !u.no && u.importer == nil && !u.top:
		s.autouse(sc, u)
		return
	case u.module == "subs" && u.importer == nil && !u.top:
		useSubs(sc, u)
		return
	case u.module == "experimental" && s.inc.Version == "5.042000":
		s.experimental(sc, u)
		return
	}

	if (u.module == "parent" || u.module == "base") && !u.no && u.listGiven {
		s.bases(sc, u)
	}
	whose := "a module's"
	if s.nested == 0 {
		whose = "the file's"
	}
	switch {
	case u.module == "lib" && u.no:
		s.edit(noLibEffect, u.list, whose+" no lib")
	case u.module == "lib":
		s.unshift(u.list, whose+" use lib")
	}
	if pragmas[u.module] && u.method != "" && !u.top {
		if h, why := pragmaHint(u); why != "" {
			unread("", why)
		} else {
			sc.hints = append(sc.hints, h)
		}
	}
	if u.module == "feature" && u.method == "" && !isEmptyList(u.list, u.listGiven) {
		// Map reads the quoted names itself (lex's featuresAfter)
		if _, ok := literalNames(u.list); !ok && u.listGiven {
			sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: "feature's list is computed", Hints: true})
		}
	}
	e := s.locate(u)
	quiet := quietPragmas[u.module]
	if e.compiling != nil {
		// A cycle: the module is still compiling, its run-time @EXPORT not yet assigned, so nothing is imported, as
		// perl 5.42.0's compile order answers it; its own import or a BEGIN block before this use may have run code.
		if !u.top && u.importer == nil { // CLASS->import loads nothing
			s.ask(ask{module: u.module, loads: true})
		}
		if why := e.compiling.ranBefore(e.at); why != "" && !quiet {
			unloaded(fmt.Sprintf("%s is still compiling, and %s before the use that re-enters it", u.module, why))
			s.unknown(u.module + "'s import runs while it compiles")
		}
		return
	}
	if e.facts == nil {
		if !quiet && !(u.module == "Config" && !u.listGiven) {
			unloaded(e.reason)
			// what it would define is not read either, a gap in what the file loading it defines
			sc.defGaps = append(sc.defGaps, u.module+" is not read: "+e.reason)
		}
		return
	}
	facts := e.facts
	defer s.imported(u, facts) // its import runs last
	if u.importer == nil && pragmaSubs[u.module] == nil {
		sc.makes(facts.stashes, u.module, u.end, u.pkg)
	}
	if why := versionGap(u.module, u.version, facts); why != "" && u.module != "" {
		unread("", why)
	}
	if u.no {
		// `no M LIST` is `BEGIN { require M; M->unimport(LIST) }`: it loads M and imports nothing
		if pragmas[u.module] {
			return
		}
		s.loaded(sc, e, u)
		s.define(sc, e, u, true)
		// a .tpm declares what an import does to the scope, never what an unimport does, which may take names away
		_, declared := facts.Protos["unimport"]
		// its own is M::unimport: Protos holds a same-file base's unimport under the bare name too
		_, own := facts.Subs[u.module+"::unimport"]
		switch {
		case declared && facts.Declared && !facts.hintless && !quiet:
			unread("", "what "+u.module+"'s unimport turns off is not known")
			return
		case !own && facts.Dynamic && !facts.Declared && !quiet:
			// perl calls an unimport reached through @ISA, or one a computed glob defines (amendment §3.2)
			unread("", u.module+" may inherit an unimport through @ISA or define one by a computed glob, whose hints the loader does not read")
			return
		}
		if isEmptyList(u.list, u.listGiven) {
			return // `no M ()` calls no unimport
		}
		if facts.unimports && !quiet {
			unread("", u.module+" may define subs in its caller that no list shows (its own unimport)")
		}
		// its unimport switches its infix operators off from here, to the end of the scope enclosing the no
		// shortcut: every one of M's infix operators is switched off whatever the list, where perl passes the list to
		// M's unimport (on 5.42.0, `no NM qw(mul);` calls `NM->unimport("mul")`), which may switch off only those it
		// names; upgrade when a .tpm tags what an unimport does per name.
		for _, op := range facts.Operators {
			if op.Fixity == "infix" {
				sc.ops = append(sc.ops, Operator{Operator: op, Module: u.module, Pos: u.end, Package: u.pkg, Off: true})
			}
		}
		sc.keywords(facts.Syntax, false, u)
		names, literal := flagNames(u.list, u.listGiven)
		if facts.hintless {
			src, got := s.source(u.module)
			if got.why != "" {
				unread("", "what "+u.module+"'s unimport sets is not read: "+got.why)
				return
			}
			src.applyTags(sc, u, got.untags, names, literal, false)
			return
		}
		s.applyTags(sc, u, facts.untags, names, literal, false)
		return
	}
	if !pragmas[u.module] && !u.top {
		s.loaded(sc, e, u)
		if u.importer == nil {
			// a BEGIN block's CLASS->import requires nothing
			s.define(sc, e, u, true)
		}
		s.useHints(sc, u, facts) // its import runs once it has, with what it loads loaded
	}
	if !quiet && !(u.module == "Config" && !u.listGiven) {
		switch {
		case u.module == "Config":
			unread("", "Config exports functions only by name, and its list is not read")
		case facts.Opaque:
			reason := u.module + "'s export list is computed"
			if facts.uncertain != "" {
				reason = u.module + " " + facts.uncertain
			}
			unread("", reason)
		case facts.Dynamic:
			unread("", u.module+" may define subs in its caller that no list shows (its own import, a base's, or a computed glob)")
			if facts.quietImport && !u.no {
				sc.closedGaps++
			}
		}
	}
	empty := isEmptyList(u.list, u.listGiven)
	if !empty {
		sc.keywords(facts.Syntax, true, u)
	}

	// Its infix operators come into scope with any import, placed among CORE.tpm's and those already in scope.
	var ops []tpm.Operator
	for _, op := range facts.Operators {
		if op.Fixity == "infix" {
			ops = append(ops, op)
		}
	}
	if len(ops) > 0 && !empty {
		var inScope []tpm.Operator
		// One that has gone out of scope or a no switched off is still counted, so it still feeds LibraryLevels' order
		// checks: two operators placed between the same two of perl's levels can refuse a later use (`{ use AA; } use
		// BB;` leaves them unordered). That arises only between perl's buckets, the parity limit, where perl gives no
		// verdict: its bucket for a plugin operator is the operator's own fixed precedence (5.42.0's perl.h: struct
		// Perl_custom_infix's prec, an INFIX_PREC_* value), never relative to what else is in scope.
		for _, op := range sc.ops {
			if !op.Off {
				inScope = append(inScope, op.Operator)
			}
		}
		core, err := s.coreOperators()
		var levels []tpm.Level
		if err == nil {
			levels, err = tpm.LibraryLevels(core, append(inScope, ops...))
		}
		if err != nil {
			s.res.Refused = append(s.res.Refused, Refusal{u.module, fmt.Sprintf("%s's operators: %v", u.module, err)})
		} else {
			for _, op := range ops {
				level, err := libraryLevel(levels, op)
				if err != nil {
					s.res.Refused = append(s.res.Refused, Refusal{u.module, fmt.Sprintf("%s's operators: %v", u.module, err)})
					break
				}
				sc.ops = append(sc.ops, Operator{Operator: op, Module: u.module, Pos: u.end, Package: u.pkg, Level: level})
			}
		}
	}

	add := func(names []string, given bool) {
		imps, refused := importsFrom(facts, u.module, names, given)
		for _, imp := range imps {
			d := at(imp.name, "", false).with(imp.subDef)
			d.Signatures = facts.Signatures[imp.name]
			sc.decls = append(sc.decls, d)
			switch _, defined := facts.Subs[qualified(u.module, imp.name)]; {
			case imp.known:
			case defined:
				unread(imp.name, fmt.Sprintf("%s defines %s, whose prototype is not read", u.module, imp.name))
			case !facts.LoadsXS:
				unread(imp.name, fmt.Sprintf("%s exports %s, which nothing read of it defines", u.module, imp.name))
			default:
				unread(imp.name, fmt.Sprintf("%s loads C and declares no prototype for %s", u.module, imp.name))
			}
		}
		if !quiet && !facts.Dynamic {
			for _, name := range refused {
				unread(name, fmt.Sprintf("%s does not export %s, so it is not imported", u.module, name))
			}
		}
	}

	if facts.Builder {
		names, given, ok := builderImportList(u.list, u.listGiven)
		if !ok {
			unread("", u.module+"'s import => list is not literal")
			return
		}
		add(names, given)
		return
	}

	// A .tpm declaring an unmarked import states that a use list is import's arguments (perigrin, 2026-10-20: "the
	// parameters are the signature to import()").
	if sigs := facts.Signatures["import"]; len(sigs) > 0 && !slices.Contains(facts.Exports, "import") {
		if empty {
			return
		}
		if names, ok := literalNames(u.list); u.listGiven && ok && len(names) == 0 {
			return
		}
		if key, ok := alteringKey(sigs[0]); ok && listNamesKey(u.list, key) {
			unread("", fmt.Sprintf("%s's import installs what its %s key names, which is not read", u.module, key))
			return
		}
		add(nil, false)
		if names, ok := literalNames(u.list); u.listGiven && ok {
			add(names, true)
		}
		return
	}

	var names []string
	if u.listGiven {
		if got, ok := literalNames(u.list); ok {
			names = got
		} else if !empty {
			if !quiet {
				unread("", "the import list is computed")
			}
			return
		}
	}
	if u.listGiven && !quiet {
		for _, name := range names {
			if tag, ok := strings.CutPrefix(name, ":"); ok && tag != "DEFAULT" {
				if _, known := facts.Tags[tag]; !known {
					unread("", fmt.Sprintf("%s's tag :%s is not read", u.module, tag))
				}
			}
		}
	}
	add(names, u.listGiven)
}

// pragma records the subs pragma module defines, from pos in package pkg, on its first load, and is whether module is
// one the loader models. perl finds it in its own @INC, which the loader may not read: on 5.42.0, `use overload; BEGIN {
// overload::constant qr => sub {} }`, `use constant X => 1; warnings::warnif "a", "b";` and `BEGIN { require warnings }
// warnings::warnif "a", "b";` compile.
func (s *session) pragma(sc *fileScope, module string, pos int, pkg string) bool {
	subs := pragmaSubs[module]
	if subs != nil {
		s.ask(ask{what: aPragma, module: module, loads: true})
	}
	if subs != nil && !s.pragmas[module] {
		s.pragmas[module] = true
		for _, name := range slices.Sorted(maps.Keys(subs)) {
			sc.defines(Decl{Name: name, Prototype: subs[name], PrototypeKnown: true, Module: module,
				Pos: pos, Package: pkg})
		}
	}
	sc.makes(pragmaStashes(module), module, pos, pkg)
	return subs != nil
}

// autouse is `use autouse MODULE => LIST` as perl 5.42.0's autouse.pm 1.11 runs it, natively: MODULE's own import of the
// names where MODULE is loaded, and otherwise each name a sub with the prototype its item writes in parentheses, MODULE
// neither loaded nor looked for.
func (s *session) autouse(sc *fileScope, u use) {
	gap := func(why string) {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why})
	}
	croak := func(why string) {
		gap(why)
		sc.defGaps = append(sc.defGaps, why)
		if s.nested == 0 { // else perl dies loading the module that uses it
			s.fail(u.module, u.end, why)
		}
	}
	if isEmptyList(u.list, u.listGiven) {
		return // no import is called
	}
	var names []string
	for _, it := range flatten(u.list) {
		got, ok := literalItem(it)
		if it.kind == word {
			got, ok = []string{it.str}, true
		}
		if last := it.toks[len(it.toks)-1].text; !ok || last[0] == '"' && strings.ContainsAny(last, "$@") {
			gap("use autouse's list is computed, so the subs it declares are not read")
			return
		}
		names = append(names, got...)
	}
	if len(names) == 0 {
		croak("usage: use autouse MODULE [,SUBS...]")
		return
	}
	module, names := names[0], names[1:]
	e := s.read[module]
	loaded := s.answer(ask{module: module}) != notRun
	if !loaded && s.ask(ask{what: aHold, module: module}) != notRun {
		why := "whether " + module + " is loaded already is not known, so what autouse declares is not read"
		if len(names) == 0 {
			gap(why)
		}
		facts := s.module(module).facts
		for _, name := range names {
			// a sub on both ways, declared where the item's prototype and the module's are one
			name, proto := cutProto(name)
			d := Decl{Name: name, Prototype: proto, PrototypeKnown: true, Module: u.module, Pos: u.end, Package: u.pkg, Replaces: true}
			if facts != nil {
				if have := facts.Subs[module+"::"+name]; have.known && have.proto == proto {
					sc.decls = append(sc.decls, d)
					continue
				}
			}
			sc.unread = append(sc.unread, Unread{Module: u.module, Name: name, Pos: u.end, Package: u.pkg, Reason: why})
		}
		return
	}
	if loaded {
		if e != nil && e.facts != nil && e.facts.ownImport {
			croak("autoused module " + module + " has unique import() method")
			return
		}
		list := item{kind: qw}
		for _, name := range names {
			name, _ = cutProto(name)
			list.names = append(list.names, name)
		}
		s.use(sc, use{module: module, list: []item{list}, listGiven: len(names) > 0, end: u.end, pkg: u.pkg, at: u.at})
		return
	}
	for _, name := range names {
		name, proto := cutProto(name)
		switch {
		case name == "":
			croak("Modification of a read-only value attempted")
			return
		case proto != "" && !oneGroup(proto): // autouse.pm compiles `sub (PROTO) {...}`
			croak(fmt.Sprintf("syntax error in autouse's prototype %s", proto))
			return
		}
		if i := strings.LastIndex(name, "::"); i >= 0 && name[:i] != module {
			croak("autouse into different package attempted")
			return
		} else if i < 0 && strings.Contains(name, "'") { // the package in force stands before it: `Foo'f` is Foo::f in main
			name = qualified("main", u.pkg+"::"+strings.ReplaceAll(name, "'", "::"))
		}
		sc.decls = append(sc.decls, Decl{Name: name, Prototype: proto, PrototypeKnown: true, Module: u.module, Pos: u.end, Package: u.pkg, Replaces: true})
	}
}

// mayHold is whether perl may have module loaded where the loader has not: something unread in a file being compiled or
// run may have loaded it, one known by its .tpm alone, which does not say what it loads, may have, or it was read and
// refused, or failed.
func (s *session) mayHold(module string) bool {
	for _, e := range s.read {
		if e.facts != nil && e.facts.Declared {
			return true
		}
	}
	return s.read[module] != nil || slices.ContainsFunc(s.open, (*fileScope).mayDefine)
}

// oneGroup is whether proto is one parenthesized group, as `sub (PROTO) {...}` takes.
func oneGroup(proto string) bool {
	depth := 0
	for i := range len(proto) {
		switch proto[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return i == len(proto)-1
		}
	}
	return false
}

// cutProto is an autouse item's sub name and the prototype in parentheses it ends in, "" for none.
func cutProto(item string) (name, proto string) {
	if i := strings.Index(item, "("); i >= 0 && strings.HasSuffix(item, ")") {
		return item[:i], item[i:]
	}
	return item, ""
}

// useSubs is `use subs LIST` as perl 5.42.0's subs.pm 1.04 runs it, natively: each name is assigned
// `*{"${callpack}::$sym"} = \&{"${callpack}::$sym"}`, an imported sub in the package in force from the end of the use,
// a qualified name (by :: or ') prefixed all the same, with the prototype a sub of that name already has, or none. subs.pm has no
// unimport, so `no subs` declares nothing; a list the loader cannot compute is a gap at the use.
func useSubs(sc *fileScope, u use) {
	if u.no || !u.listGiven || isEmptyList(u.list, true) {
		return
	}
	names, ok := literalNames(u.list)
	if !ok {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: "use subs's list is computed, so the subs it declares are not read"})
		return
	}
	for _, sym := range names {
		// ' separates packages in the symbolic reference, in subs.pm's own scope whatever feature the caller has off
		sym = strings.ReplaceAll(sym, "'", "::")
		name := sym
		if strings.Contains(sym, "::") {
			name = u.pkg + "::" + sym
		}
		sc.decls = append(sc.decls, Decl{Name: name, Module: u.module, Pos: u.end, Package: u.pkg, Replaces: true}.with(sc.predeclared(qualified(u.pkg, name), u.end)))
	}
}

// has is whether a sub q is there before byte at: one brought in, or the file's own.
func (sc *fileScope) has(q string, at int) bool {
	return slices.ContainsFunc(sc.inOrder(), func(d Decl) bool { return !d.Lexical && qualified(d.Package, d.Name) == q }) ||
		sc.st != nil && slices.ContainsFunc(sc.st.subs, func(f fileSub) bool { return f.at < at && qualified("main", f.name) == q })
}

// predeclared is the prototype the sub q already has before byte at, as `\&{"q"}` finds it: the latest of those the
// file's use statements brought in or the modules they loaded defined, and its own sub statements; none where no sub of
// that name is declared.
func (sc *fileScope) predeclared(q string, at int) subDef {
	pos, def := -1, subDef{known: true}
	for _, d := range sc.inOrder() {
		if !d.Lexical && d.Pos >= pos && qualified(d.Package, d.Name) == q {
			pos, def = d.Pos, d.def()
		}
	}
	if sc.st != nil {
		for _, f := range sc.st.subs {
			if f.at < at && f.at > pos && qualified("main", f.name) == q {
				pos, def = f.at, sc.st.def(f)
			}
		}
	}
	return def
}

// pragmaVersion checks a native pragma's version as perl 5.42.0's UNIVERSAL::VERSION does, against the literal
// $VERSION its located .pm assigns: "" where none is given or it holds. One it falls short of is perl's compile error at
// the top-level file's use (`use strict 99;` is "strict version 99 required--this is only version 1.14"); in a module
// the file loads, where perl dies with "Compilation failed in require", it is the reason returned, which the caller
// makes a gap at the use that loads the module. One the loader cannot compare is a gap the same way.
// shortcut: a decimal alone is compared, a v-string or dotted version is a gap; upgrade if such a gap costs a site.
func (s *session) pragmaVersion(u use, e *entry) string {
	if u.version == "" {
		return ""
	}
	want, ok := decimalVersion(u.version)
	have, haveOK := decimalVersion(e.version)
	switch {
	case !ok || !haveOK:
		return fmt.Sprintf("%s's $VERSION is not read or %s is not a decimal, so the version perl checks is not compared", u.module, u.version)
	case want <= have:
		return ""
	case s.nested > 0:
		return fmt.Sprintf("%s version %s is required where %s's $VERSION is %s", u.module, u.version, u.module, e.version)
	}
	s.fail(u.module, u.end, fmt.Sprintf("%s version %s required--this is only version %s",
		u.module, strconv.FormatFloat(want, 'f', -1, 64), e.version))
	return ""
}

// decimalVersion is a decimal version's value, underscores dropped as perl drops them (`1.14_01` is 1.1401).
func decimalVersion(v string) (float64, bool) {
	v = strings.ReplaceAll(v, "_", "")
	if v == "" || strings.Trim(v, "0123456789.") != "" || strings.Count(v, ".") > 1 {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	return f, err == nil
}

// bases loads each literal base of `use parent LIST` or `use base LIST` as `require` does, importing nothing, as
// parent.pm 0.244 and base.pm 2.27 on perl 5.42.0 do; `-norequire` loads none. base.pm swallows a base it cannot
// locate where the package already holds something, so for base one not found is a gap rather than Can't locate.
func (s *session) bases(sc *fileScope, u use) {
	names, ok := literalNames(u.list)
	if !ok || slices.Contains(names, "-norequire") {
		return
	}
	for _, name := range names {
		if u.module == "base" && s.module(name).reason == notFound {
			if _, written := s.written[name]; !written {
				sc.unread = append(sc.unread, Unread{Module: name, Pos: u.end, Package: u.pkg, Reason: "use base's " + name + " is not found, which base.pm accepts where the package already holds something", Anywhere: true})
				continue
			}
		}
		s.use(sc, use{module: name, list: []item{{kind: paren}}, listGiven: true, end: u.end, pkg: u.pkg, at: u.at})
	}
}

// constantNames are the names a `use constant` list declares: its first element names one, or a `{...}` names one per
// key. ok is false where one is computed and so not among them.
func constantNames(list []item) (names []string, ok bool) {
	its := spread(list)
	if len(its) == 0 {
		return nil, true
	}
	if its[0].kind != hash {
		if name, ok := constantKey(its[0]); ok {
			return []string{name}, true
		}
		return nil, false
	}
	ok = true
	for kvs := spread(its[0].kids); len(kvs) > 0; {
		if name, read := constantKey(kvs[0]); read {
			names = append(names, name)
		} else {
			ok = false
			switch t := kvs[0].toks; {
			case kvs[0].kind == word:
				return names, false // it may be a call, as below
			case kvs[0].kind != other || oneScalar(t):
				// one value, the key, its own value after it
			case len(t) == 1 && t[0].kind == lexer.Variable && t[0].text[0] == '%',
				len(t) == 2 && t[0].text == "%" && t[1].kind == lexer.Variable && t[1].text[0] == '$':
				kvs = kvs[1:] // a hash is whole pairs, so a key follows it
				continue
			default:
				return names, false // a call, an array or a conditional gives any number of values, so which that follow are keys is not known
			}
		}
		kvs = kvs[min(2, len(kvs)):]
	}
	return names, ok
}

// oneScalar is whether tokens ts are a plain scalar or an element of one, `$n`, `$a[0]` or `$h->{q}[1]`: one value.
func oneScalar(ts []tok) bool {
	if ts[0].kind != lexer.Variable || ts[0].text[0] != '$' {
		return false
	}
	for depth, k := 0, 1; k < len(ts); k++ {
		switch t := ts[k].text; {
		case t == "[" || t == "{":
			depth++
		case t == "]" || t == "}":
			depth--
		case depth == 0 && (t != "->" || k+1 == len(ts) || ts[k+1].text != "[" && ts[k+1].text != "{"):
			return false
		}
	}
	return true
}

// constantKey is constantName, but for a string that interpolates or holds an escape, which quoteItem reads as written
// (constant.pm takes no name holding a `$`, an `@` or a `\`), and a word no => follows, which a sub of its name makes a
// call.
func constantKey(it item) (string, bool) {
	name, ok := constantName(it)
	return name, ok && !strings.ContainsAny(name, `$@\`) && (it.kind != word || it.named)
}

// spread is flatten with each qw's words as items of their own.
func spread(list []item) (out []item) {
	for _, it := range flatten(list) {
		if it.kind != qw {
			out = append(out, it)
			continue
		}
		for _, w := range it.names {
			out = append(out, item{kind: str, str: w})
		}
	}
	return out
}

// imported is one name importsFrom gives: its prototype, and whether it is known.
type imported struct {
	name string
	subDef
}

// importsFrom is one use applied to a module's facts. A bare use imports @EXPORT; a list names :DEFAULT (that),
// a tag (its names), a name, or a negation or pattern (nothing). A name exported is the sub of that name in module's
// package, with the prototype the module gives it (Facts.Subs, a glob assignment's or an import's included); one
// never declared has an unknown prototype where the module loads C or anything it defines is a gap, and none otherwise.
// A name the module does not export is not imported,
// as Exporter refuses it (measured on 5.42.0, `"h" is not exported by the M module`), and is returned in refused,
// never as a declaration.
func importsFrom(facts *Facts, module string, list []string, listGiven bool) (out []imported, refused []string) {
	if facts.Opaque {
		return nil, nil
	}
	wanted := facts.Defaults
	if listGiven {
		wanted = nil
		for _, name := range list {
			switch {
			case name == ":DEFAULT":
				wanted = append(wanted, facts.Defaults...)
			case strings.HasPrefix(name, ":"):
				wanted = append(wanted, facts.Tags[strings.TrimPrefix(name, ":")]...)
			case strings.HasPrefix(name, "!") || strings.HasPrefix(name, "/"):
			default:
				wanted = append(wanted, strings.TrimPrefix(name, "&"))
			}
		}
	}
	for _, name := range wanted {
		if !slices.Contains(facts.Exports, name) {
			refused = append(refused, name)
			continue
		}
		proto, known := facts.Protos[name]
		d, ok := facts.Subs[qualified(module, name)]
		// Protos holds the subs of every package of its file. One of another package is not what is imported:
		// on 5.42.0, M exporting f and defining ::f alone gives its caller \&M::f, a stub with no prototype.
		if facts.Subs == nil {
			d = subDef{proto: proto, known: known}
		}
		if !ok && !d.known && !facts.LoadsXS && len(facts.subGaps) == 0 {
			d = subDef{known: true}
		}
		out = append(out, imported{name, d})
	}
	return out, refused
}

// builderImportList reads a Test::Builder::Module subclass's list, whose `import => [...]` names are imported and
// everything else is plan()'s. given is false with no import pair, ok false where a pair's names are not literal.
func builderImportList(list []item, listGiven bool) (names []string, given, ok bool) {
	if !listGiven {
		return nil, false, true
	}
	its := flatten(list)
	for i := 0; i < len(its); i++ {
		if key, ok := constantName(its[i]); !ok || key != "import" {
			continue
		}
		if i+1 >= len(its) || its[i+1].kind != array {
			return nil, false, false
		}
		for _, c := range its[i+1].kids {
			got, lit := literalItem(c)
			if !lit {
				return nil, false, false
			}
			names = append(names, got...)
		}
		given = true
		i++
	}
	return names, given, true
}

// alteringKey is the first optional scalar parameter of a declared import, the key whose presence changes
// what it installs (perigrin, 2026-10-20: "the signature names the keys").
func alteringKey(sig types.Signature) (string, bool) {
	for _, p := range sig.Params {
		if p.Sigil == '$' && !p.Required {
			return p.Name, true
		}
	}
	return "", false
}

// listNamesKey is whether a use list carries key as one of its literal words, wherever it falls.
func listNamesKey(list []item, key string) bool {
	for _, it := range flatten(list) {
		if got, ok := constantName(it); ok && got == key {
			return true
		}
	}
	return false
}

// running is what of a compiling file may first have run code: its own `sub import`, or a BEGIN block, at token at.
type running struct {
	at  int
	why string
}

func (f *file) running() *running {
	for j := 0; j+1 < len(f.toks); j++ {
		t := f.toks[j]
		switch {
		case t.kind == lexer.Word && t.text == "sub" && f.toks[j+1].text == "import":
			return &running{j, "it declares its own import"}
		case t.kind == lexer.Word && t.text == "BEGIN" && f.toks[j+1].text == "{":
			return &running{j, "a BEGIN block ran"}
		}
	}
	return &running{at: len(f.toks)}
}

// ranBefore says what of the file may have run code before its token k, "" for nothing.
func (r *running) ranBefore(k int) string {
	if r.at < k {
		return r.why
	}
	return ""
}

// libraryLevel is op's level in levels, tpm.LibraryLevels's order (tightest first), as grammar.LibraryTerminal reads
// it: its own level and each anchor's, numbered so that a tighter level is greater. A label levels does not place
// has no level, so it is refused.
func libraryLevel(levels []tpm.Level, op tpm.Operator) (grammar.LibraryLevel, error) {
	at := func(label string) (int, error) {
		i := slices.IndexFunc(levels, func(l tpm.Level) bool { return slices.Contains(l.Ops, label) })
		if i < 0 {
			return 0, fmt.Errorf("%s has no level in the order", label)
		}
		return len(levels) - i, nil
	}
	n, err := at(op.Name)
	if err != nil {
		return grammar.LibraryLevel{}, err
	}
	l := grammar.LibraryLevel{Class: op.Class, Level: n, Anchors: map[string]int{}}
	for _, a := range grammar.PlugopAnchors() {
		if l.Anchors[a], err = at(a); err != nil {
			return grammar.LibraryLevel{}, err
		}
	}
	return l, nil
}

// lexHints are the hints the file is lexed under: the scope's feature calls and stashes, and what replaces.
func (sc *fileScope) lexHints() []forest.Hint {
	var subs []fileSub
	if sc.st != nil {
		subs = sc.st.subs
	}
	if l := sc.lexed; l.hints != len(sc.hints) || l.decls != len(sc.decls) || !oneList(l.subs, subs) {
		sc.lexed = lexed{len(sc.hints), len(sc.decls), subs, featureHints(sc.hints, sc.decls, sc.replaces)}
	}
	return sc.lexed.hs
}

// oneList is whether a and b are one list, not two of the same subs.
func oneList(a, b []fileSub) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// replaces is whether d, which the scope brings in, is what a word means where the file's own words say otherwise: a
// builtin, for a sub perl marks imported and any lock, or a sub the file declares. One whose prototype is not read
// leaves the word its own reading, since a sub in another's place is mostly called the same way.
// shortcut: a lexical import of a builtin's name takes its place too, to the end of its scope, and is left out; upgrade
// if a module exports one.
func (sc *fileScope) replaces(d Decl) bool {
	name := d.Name[strings.LastIndex(d.Name, ":")+1:]
	switch {
	case d.Lexical, !d.PrototypeKnown:
		return false
	case lexer.IsKeyword(name):
		return d.Replaces || name == "lock"
	}
	return sc.st != nil && sc.st.declares(name) && slices.ContainsFunc(sc.st.subs, func(f fileSub) bool {
		return qualified("main", f.name) == qualified(d.Package, d.Name)
	})
}

// declares is whether the file declares a sub of name, without its package, anywhere.
func (st *statements) declares(name string) bool {
	if st.names == nil {
		st.names = map[string]bool{}
		for _, f := range st.subs {
			st.names[f.name[strings.LastIndex(f.name, ":")+1:]] = true
		}
	}
	return st.names[name]
}

// featureHints are the feature calls among hints and those of decls that replaces, in the order they were made, which is their
// Pos order.
func featureHints(hints []Hint, decls []Decl, replaces func(Decl) bool) (hs []forest.Hint) {
	for _, h := range hints {
		switch h.Pragma {
		case "feature":
			hs = append(hs, forest.Hint{On: h.On, Features: h.Args, Pos: h.Pos})
		case stashPragma:
			hs = append(hs, forest.Hint{On: true, Stashes: h.Args, Pos: h.Pos})
		case syntaxPragma:
			words := map[string]lex.Keyword{}
			for w, sx := range h.syntax {
				if words[w] = lex.NoKeyword; h.On {
					words[w] = keywordKind(sx)
				}
			}
			hs = append(hs, forest.Hint{On: true, Keywords: words, Pos: h.Pos})
		}
	}
	n := len(hs)
	for _, d := range decls {
		if replaces(d) {
			hs = append(hs, forest.Hint{On: d.Overrides(), Replaced: []string{qualified(d.Package, d.Name)}, Pos: d.Pos})
		}
	}
	if len(hs) > n {
		slices.SortStableFunc(hs, func(a, b forest.Hint) int { return a.Pos - b.Pos })
	}
	return hs
}
