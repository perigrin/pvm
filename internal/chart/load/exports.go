// ABOUTME: A module's facts, as RD's moduleFacts holds them, read from its .tpm or from its chart forest.
// ABOUTME: And one use applied to them: what it imports, and what it leaves unread, with RD's import rules.

package load

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// Facts are what one module says about itself, every field RD's moduleFacts holds: @EXPORT and @EXPORT_OK names
// (Exports), @EXPORT's alone (Defaults), each declared sub's prototype in parentheses ("" for none), %EXPORT_TAGS
// where literal; Opaque where an export list is computed, Dynamic where something may define subs unseen (its own
// import, a base other than Exporter, a glob assigned under a computed name), Builder for a Test::Builder::Module
// subclass, LoadsXS where it loads C; the packages its XS declares and the names literal glob assignments define. A
// `.tpm`'s facts are Declared and also carry its signatures, variables, syntax, operators, errors and warnings.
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
	Syntax               map[string]tpm.Syntax
	Operators, Relations []tpm.Operator
	Errors, Warnings     []string

	// uncertain is where a fact was read from a node not in every reading of the module's forest.
	uncertain string
	// tags are what its import does to the compiling scope; loadTags what its top level does to the scope that first
	// loads it, as perl 5.42.0 runs a module's top level with that scope compiling (`package Bt; require feature;
	// feature->import("say");` turns say on after `use Bt`).
	tags, loadTags tags
}

// declarationFacts are a `.tpm`'s facts, its packages' taken together as RD's readDeclaration keys nothing by
// package.
func declarationFacts(f *tpm.Facts) *Facts {
	out := &Facts{Protos: map[string]string{}, Declared: true}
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
		_, proto := p.Protos["import"]
		declaresImport = declaresImport || proto || len(p.Signatures["import"]) > 0
		out.Exports = append(out.Exports, p.Exports...)
		out.Defaults = append(out.Defaults, p.Defaults...)
		out.Operators = append(out.Operators, p.Operators...)
		out.Relations = append(out.Relations, p.Relations...)
	}
	out.tags = declaredTags(hints)
	if declaresImport && len(hints) == 0 {
		// perigrin's ruling "Hints a shipped .tpm cannot yet carry" (2026-12-14): "Gap until RD retires". A .tpm that
		// declares no import keeps Exporter's, which sets none.
		out.tags.gaps = []gap{{why: "its .tpm declares an import with no :hint, so what that import sets on the compiling scope is not read"}}
	}
	return out
}

// addXS adds the subs a module's XS source implements (parse.XSSubs): a sub it declares in Perl keeps that
// prototype, and a package its XS names beyond the module's own is one of its packages, as RD's resolver adds them.
func (f *Facts) addXS(module string, subs map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(subs)) {
		proto := subs[name]
		if i := strings.LastIndex(name, "::"); i > 0 && name[:i] != module && !slices.Contains(f.Packages, name[:i]) {
			f.Packages = append(f.Packages, name[:i])
		}
		name = strings.TrimPrefix(name, module+"::")
		if _, declared := f.Protos[name]; !declared {
			f.Protos[name] = proto
		}
	}
}

// readSource is a module's facts from its source: its forest built first, narrowed to an empty scope, its use
// statements and BEGIN blocks read from it and loaded, the forest resolved under them (forest.Resolve), RD's
// moduleFacts read from it, and what its own top-level requires and imports define added. A module the chart refuses
// is not read, and the reason says where and why.
func (s *session) readSource(module string, f *file) (*Facts, string) {
	tab, err := s.tables()
	if err != nil {
		return nil, err.Error()
	}
	b := build(tab, f.src, true)
	refused := func(ref forest.Refusal) (*Facts, string) {
		line := 1 + strings.Count(string(f.src[:min(ref.Byte, len(f.src))]), "\n")
		return nil, fmt.Sprintf("the chart refuses %s: %s at line %d (byte %d)", module, ref.Reason, line, ref.Byte)
	}
	if b.Forest == nil {
		return refused(b.Refusal)
	}
	st := b.statements(f, true)
	sc := s.imports(f, st, module)
	s.read[module].scope = sc
	if at := forest.Resolve(tab, b.Forest, b.Stream, f.src, sc.scope()); at >= 0 {
		return refused(forest.Refusal{Byte: at, Reason: "scope"})
	}
	facts := readForest(tab, b.Forest, b.Stream, f)
	if facts.uncertain != "" {
		facts.Opaque = true
	}
	tagImport(st, module, facts)
	tagTop(st, module, facts)
	s.topLevel(facts, st, s.read[module], module)
	return facts, ""
}

// xsLoaders are the words that load a module's C code, RD's.
var xsLoaders = map[string]bool{"XSLoader::load": true, "bootstrap": true, "DynaLoader::bootstrap": true, "bootstrap_inherit": true}

// noteBase is RD's: Exporter's import is the one the export lists describe, Test::Builder::Module's is modelled, and
// any other base's may define subs unseen.
func noteBase(name string, facts *Facts) {
	switch name {
	case "Exporter", "-norequire":
	case "Test::Builder::Module":
		facts.Builder = true
	default:
		facts.Dynamic = true
	}
}

// quietPragmas are RD's: the core pragmas whose import defines no sub in the caller.
var quietPragmas = map[string]bool{
	"strict": true, "warnings": true, "utf8": true, "open": true,
	"vars": true, "feature": true, "lib": true, "integer": true,
	"bytes": true, "less": true, "sort": true, "overload": true,
	"parent": true, "base": true, "mro": true, "locale": true,
}

// fileScope is what one file's `use` statements bring in, in order.
type fileScope struct {
	decls  []Decl
	unread []Unread
	ops    []Operator
	hints  []Hint
}

// scope is a parsed module's forest.Scope: its imports file-wide, at position 0 and keyed as RD keys them, the name in
// main and qualified in any other package (forest.Import's package ""). A later import of a name replaces an earlier,
// as RD's table does.
// shortcut: file-wide, as the ratchet's conversion of RD's scope is, and without the library operators, which no
// shipped .tpm declares; a module needing one is refused rather than read wrongly. Upgrade with the ratchet's scope
// swap, giving each declaration its Pos and Package.
func (sc *fileScope) scope() forest.Scope {
	index := map[string]int{}
	var imports []forest.Import
	for _, d := range sc.decls {
		key := d.Name
		if !d.Lexical && d.Package != "main" && !strings.Contains(d.Name, "::") {
			key = d.Package + "::" + d.Name
		}
		im := forest.Import{Name: key, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown}
		if i, ok := index[key]; ok {
			imports[i] = im
			continue
		}
		index[key] = len(imports)
		imports = append(imports, im)
	}
	return forest.Scope{Imports: imports}
}

// use applies one `use` statement.
func (s *session) use(sc *fileScope, u use) {
	at := func(name, proto string, known bool) Decl {
		return Decl{Name: name, Prototype: proto, PrototypeKnown: known, Module: u.module, Pos: u.end, Package: u.pkg}
	}
	unread := func(name, reason string) {
		sc.unread = append(sc.unread, Unread{Module: u.module, Name: name, Pos: u.end, Package: u.pkg, Reason: reason})
	}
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
		for _, name := range constantNames(u.list) {
			sc.decls = append(sc.decls, at(name, "()", true))
		}
		return
	case u.module == "if":
		s.useIf(sc, u)
		return
	}

	if u.module == "lib" {
		s.unshift(u.list, fmt.Sprintf("use lib ending at byte %d", u.end))
	}
	if tpm.Pragmas[u.module] && u.method != "" && !u.top {
		if h, why := pragmaHint(u); why != "" {
			unread("", why)
		} else {
			sc.hints = append(sc.hints, h)
		}
	}
	e := s.locate(u)
	if e == nil {
		return
	}
	quiet := quietPragmas[u.module]
	if e.compiling != nil {
		// A cycle: the module is still compiling, its run-time @EXPORT not yet assigned, so nothing is imported, as
		// perl 5.42.0's compile order answers it; its own import or a BEGIN block before this use may have run code.
		if why := e.compiling.ranBefore(e.at); why != "" && !quiet {
			unread("", fmt.Sprintf("%s is still compiling, and %s before the use that re-enters it", u.module, why))
		}
		return
	}
	if e.facts == nil {
		if !quiet && !(u.module == "Config" && !u.listGiven) {
			unread("", e.reason)
		}
		return
	}
	facts := e.facts
	if !tpm.Pragmas[u.module] && !u.top {
		s.loaded(sc, e, u)
		s.useHints(sc, u, facts)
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
		}
	}
	empty := isEmptyList(u.list, u.listGiven)

	// Its infix operators come into scope with any import, placed among CORE.tpm's and those already in scope.
	var ops []tpm.Operator
	for _, op := range facts.Operators {
		if op.Fixity == "infix" {
			ops = append(ops, op)
		}
	}
	if len(ops) > 0 && !empty {
		var inScope []tpm.Operator
		for _, op := range sc.ops {
			inScope = append(inScope, op.Operator)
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
		imps, refused := importsFrom(facts, names, given)
		for _, imp := range imps {
			d := at(imp.name, imp.proto, imp.known)
			d.Signatures = facts.Signatures[imp.name]
			sc.decls = append(sc.decls, d)
			if !imp.known {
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

// constantNames are the names a `use constant` list declares, RD's importConstants: its first element names one, or
// a `{...}` names one per key.
func constantNames(list []item) []string {
	its := flatten(list)
	if len(its) == 0 {
		return nil
	}
	var names []string
	if first := its[0]; first.kind == hash {
		for i, kv := range flatten(first.kids) {
			if got, ok := constantName(kv); ok && i%2 == 0 {
				names = append(names, got)
			}
		}
	} else if got, ok := constantName(first); ok {
		names = append(names, got)
	}
	return names
}

// imported is one name importsFrom gives: its prototype, and whether it is known.
type imported struct {
	name, proto string
	known       bool
}

// importsFrom is RD's: one use applied to a module's facts. A bare use imports @EXPORT; a list names :DEFAULT (that),
// a tag (its names), a name, or a negation or pattern (nothing). A name exported and never declared has no prototype
// where the module loads no C, and an unknown one where it does. A name the module does not export is not imported,
// as Exporter refuses it (measured on 5.42.0, `"h" is not exported by the M module`), and is returned in refused,
// never as a declaration; RD imports one from a source module with its sub's prototype or an unknown one.
func importsFrom(facts *Facts, list []string, listGiven bool) (out []imported, refused []string) {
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
		if !known && !facts.LoadsXS {
			proto, known = "", true
		}
		out = append(out, imported{name: name, proto: proto, known: known})
	}
	return out, refused
}

// builderImportList is RD's: a Test::Builder::Module subclass's list, whose `import => [...]` names are imported and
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

// alteringKey is RD's: the first optional scalar parameter of a declared import, the key whose presence changes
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

// ranBefore says what of a compiling file may have run code before its token k: its own `sub import`, or a BEGIN
// block. "" for neither.
func (f *file) ranBefore(k int) string {
	for j := 0; j < k && j+1 < len(f.toks); j++ {
		t := f.toks[j]
		switch {
		case t.kind == lexer.Word && t.text == "sub" && f.toks[j+1].text == "import":
			return "it declares its own import"
		case t.kind == lexer.Word && t.text == "BEGIN" && f.toks[j+1].text == "{":
			return "a BEGIN block ran"
		}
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
