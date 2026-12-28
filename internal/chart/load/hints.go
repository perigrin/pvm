// ABOUTME: The hint calls a module's import makes on its caller's compiling scope, tagged from its .tpm or its forest.
// ABOUTME: Applied at each use that calls import: feature, strict, warnings and utf8, flags, transitive imports, gotos.

package load

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
)

// pragmas are the modules whose import sets hints the loader tags: those a .tpm may name, and utf8, whose hint a .tpm
// may not and the lexer is not told of.
var pragmas = map[string]bool{"feature": true, "strict": true, "warnings": true, "utf8": true}

// Hint is one hint call in force from Pos, the end of the use or BEGIN block that makes it, in Package: Pragma
// imported (On) or unimported with Args as the call names them, Module the module whose import makes it (the pragma's
// own for a direct call). Flag is the use list's flag that selected it.
type Hint struct {
	tpm.Hint
	Module  string
	Pos     int
	Package string
	export  *Decl // for a lexical export, what it declares, and no hint
	syntax  map[string]tpm.Syntax
}

// bar is an exit the import takes where over holds flag: why is what a hint call after it is then.
type bar struct {
	flag string
	over *argv
	why  string
}

// when is which use lists reach a point of the import: those with at least need elements, holding flag ("" for any)
// before over's first false element, and the flag of none of bars. A nil over is a .tpm's flag, anywhere in the list.
type when struct {
	flag string
	over *argv
	need int
	bars []bar
}

// flags are the words that select w's flag in a use of module with names: over's elements up to the first perl holds
// false, where `while (my $flag = shift @args)` stops, or all of them for a `for`.
func (w when) flags(module string, names []string) []string {
	if w.over == nil {
		return names
	}
	all := w.over.all(module, names)
	if w.over.each {
		return all
	}
	if i := slices.IndexFunc(all, func(f string) bool { return f == "" || f == "0" }); i >= 0 {
		all = all[:i]
	}
	return all
}

// argv is what an array of the import's arguments holds: the words unshift put in front, then the class and the use
// list less the first skip of them, which shift took. each is whether the loop over it takes every element, as a `for`
// does.
type argv struct {
	front []string
	skip  int
	each  bool
}

// shifted is a less its first element.
func (a argv) shifted() argv {
	if len(a.front) > 0 {
		return argv{front: a.front[1:], skip: a.skip}
	}
	return argv{skip: a.skip + 1}
}

// least is how many elements a use list needs for a to hold any.
func (a argv) least() int {
	if len(a.front) > 0 {
		return 0
	}
	return a.skip
}

// all are a's elements in a use of module with names.
func (a argv) all(module string, names []string) []string {
	rest := append([]string{module}, names...)
	return slices.Concat(a.front, rest[min(a.skip, len(rest)):])
}

// list is what an import given a as its @_ takes for its use list: all but the first element, its class.
func (a argv) list(module string, names []string) []string {
	all := a.all(module, names)
	return all[min(1, len(all)):]
}

// stashPragma is the Pragma of a Hint whose Args are packages perl has from its byte on (lex.Hint's Stashes).
const stashPragma = "stash"

// syntaxPragma is the Pragma of a Hint whose syntax are the words its module's declaration makes keywords, on or off
// from its byte (lex.Hint's Keywords).
const syntaxPragma = "syntax"

// call is one import call a module's import makes on the compiling scope: class's import or unimport with list (args
// where the list is the caller's own or otherwise computed), when a use list reaches it, maybe where only some readings
// of the module's forest make it or its statement reads more than one way. passes is the @_ a goto hands over, where
// the loader can tell it; loop is the loop over the import's arguments that makes it, under flag, 0 for none. export is
// what a builtin::export_lexically declares, for a call that is one.
type call struct {
	class, method   string
	list            []item
	listGiven, args bool
	passes          *argv
	export          *Decl
	when
	maybe bool
	loop  int
}

// gap is a hint call the loader cannot tag, why, when a use list reaches it. Where module is set, it is one only if a
// call of module's sub, or its load for "", may make a hint call.
type gap struct {
	why, module, sub string
	when
	// alone is whether what is not read sets hints and can bring no name (onlySetsHints).
	alone bool
}

// unreadHint is why a hint call is not read, and whether hints alone are what is not (gap.alone).
type unreadHint struct {
	why   string
	alone bool
}

// tags are what a module's import does to the compiling scope, as hintsOf applies them.
type tags struct {
	calls []call
	gaps  []gap
}

// declaredTags are a `.tpm`'s :hint attributes as calls.
func declaredTags(hs []tpm.Hint) tags {
	var t tags
	for _, h := range hs {
		w := when{flag: h.Flag}
		if tpm.UntaggedPragmas[h.Pragma] {
			t.gaps = append(t.gaps, gap{why: "its import sets " + h.Pragma + "'s hints, which the loader does not tag", when: w})
			continue
		}
		c := call{class: h.Pragma, method: "import", when: w}
		if !h.On {
			c.method = "unimport"
		}
		if len(h.Args) > 0 {
			c.list, c.listGiven = []item{{kind: qw, names: h.Args}}, true
		}
		t.calls = append(t.calls, c)
	}
	return t
}

// useHints applies the hint calls of the import of the module u locates to the scope at u, those of each import it
// calls in turn included; what is not tagged is unread. A use with an empty list calls no import (on 5.42.0, `use A ()`
// leaves A's `feature->import("say")` off), and a hint pragma's own use is the lexer's.
func (s *session) useHints(sc *fileScope, u use, facts *Facts) {
	if isEmptyList(u.list, u.listGiven) {
		return
	}
	names, literal := flagNames(u.list, u.listGiven)
	hs, gaps := s.importHints(u.module, facts, names, literal, nil)
	s.apply(sc, u, hs, gaps, facts.Declared)
}

// sourceHints are the tags a module's source shows, read for a .tpm that states no :hint; why is why its import's are
// not among them, "" where they are.
type sourceHints struct {
	tags, untags, loadTags tags
	why                    string
}

// heldSource is a source whose answer the cache held, and what reads it.
type heldSource struct {
	module string
	read   func()
}

// importHints are the hint calls module's import makes given names (literal), and its gaps: from its own source where
// its .tpm says nothing of them.
func (s *session) importHints(module string, facts *Facts, names []string, literal bool, seen []string) ([]Hint, []unreadHint) {
	if !facts.hintless {
		return s.hintsOf(module, facts.tags, names, literal, seen)
	}
	src, got := s.source(module)
	if got.why != "" {
		return nil, []unreadHint{{why: "what " + module + "'s import sets is not read: " + got.why}}
	}
	return src.hintsOf(module, got.tags, names, literal, seen)
}

// source is what the source of module, behind a .tpm that states no :hint, shows of hints, and the session it is read
// in: one apart from s, so that nothing else the source shows is recorded. It is read once, on @INC as it stands then.
//
// A .tpm's `:hint(none)` answers where it is certain perl loads its own module: its source is not read.
//
// That a source shows no hint is held in the cache, under all the session it was read in had asked for: the modules, the
// perl, and @INC and the working directory at each. It is taken from there while each file it rests on is as it was.
// Such an answer needs nothing of the session, so the source is read after all only where another is, whose modules find
// loaded what this one's had loaded.
func (s *session) source(module string) (src *session, got sourceHints) {
	src = s.behind
	if src == nil {
		src = newSession(INC{Version: s.inc.Version, Default: s.inc.Default}, s.decl)
		src.cache, src.stop = s.cache, s.stop
		src.behind, src.sourced, src.written = src, map[string]sourceHints{}, s.written
		if s.cache != nil {
			src.looks = map[string]string{}
		}
		s.behind = src
	}
	defer func() { src.shown = src.shown || s != src && !got.none() }()
	if got, ok := src.sourced[module]; ok {
		return src, got
	}
	if e := s.read[module]; e != nil && e.facts != nil && e.facts.setsNoHint && s.whole && s.partial == "" && len(s.inc.Default) > 0 && s.perls(module) {
		// its .tpm says so of perl's own module, and not of a project's of that name, which a directory not known may hold
		src.sourced[module] = got
		src.hintsKey += fmt.Sprintf("%q sets none\n", module) // a source read after it finds this
		return src, got
	}
	front, back, whole, partial, cwd, cwdUnknown := s.front, s.back, s.whole, s.partial, s.cwd, s.cwdUnknown
	read := func() {
		if _, ok := src.sourced[module]; ok {
			return // a source read since asked for it
		}
		src.front, src.back, src.whole, src.partial, src.cwd, src.cwdUnknown = front, back, whole, partial, cwd, cwdUnknown
		src.sourced[module] = sourceHints{why: module + "'s import calls it back"}
		src.sourced[module] = src.sourceHints(module)
	}
	// Not held is an answer that may rest on a module a BEGIN block has put in %INC, which is the file's own, or on a
	// source that shows a hint: the names the file gives its import decide what it reads.
	hold := s.cache != nil && s != src && len(s.written) == 0 && !src.shown
	if hold {
		src.hintsKey += fmt.Sprintf("%q %q %q %q %q %t %q %q %q\n", module, s.inc.Version, s.inc.Default, front, back, whole, partial, cwd, cwdUnknown)
		if e := s.cache.get(readingKey{src: src.hintsKey, hints: true}); e != nil && unchanged(e.looks) {
			src.sourced[module], src.unread = e.hints, append(src.unread, heldSource{module, read})
			return src, e.hints
		}
	}
	if unread := src.unread; len(unread) > 0 {
		src.unread, src.written = nil, map[string]*statements{} // no BEGIN block had put one in %INC for those held
		for _, held := range unread {
			delete(src.sourced, held.module)
		}
		for _, held := range unread {
			held.read()
		}
		src.written = s.written
	}
	read()
	got = src.sourced[module]
	if hold && len(s.written) == 0 && src.looks[""] == "" && got.none() {
		s.cache.put(readingKey{src: src.hintsKey, hints: true}, &cached{hints: got, looks: maps.Clone(src.looks)})
	}
	return src, got
}

// none is whether h has no call and no gap for a scope.
func (h sourceHints) none() bool {
	return !slices.ContainsFunc([]tags{h.tags, h.untags, h.loadTags}, func(t tags) bool { return len(t.calls)+len(t.gaps) > 0 })
}

// sourceHints reads module's source for its tags, whatever .tpm it has. perl's own Exporter makes no hint call: on
// 5.42.0 neither Exporter.pm nor Exporter/Heavy.pm touches $^H or %^H.
func (s *session) sourceHints(module string) sourceHints {
	s.cache.asksSource()
	if module == "Exporter" && s.perls(module) {
		return sourceHints{}
	}
	src, reason := s.find(module)
	if src == nil {
		return sourceHints{why: reason}
	}
	src, pos, bad := lex.Decode(src)
	if bad >= 0 {
		return sourceHints{why: fmt.Sprintf("the chart refuses %s: lex-unmapped at byte %d", module, bad)}
	}
	// its .tpm's entry, if any, is what another module's use of it finds
	was, had := s.read[module]
	s.read[module] = &entry{}
	s.nested++
	facts, reason := s.readSource(module, src, pos)
	s.nested--
	if delete(s.read, module); had {
		s.read[module] = was
	}
	if facts == nil {
		return sourceHints{why: reason}
	}
	got := sourceHints{tags: facts.tags, untags: facts.untags, loadTags: facts.loadTags}
	if !facts.declaresImport {
		got.why = module + " declares no sub import of its own"
	}
	return got
}

// perls is whether module is perl's own: no directory perl searches before its default ones holds a file of that name.
func (s *session) perls(module string) bool {
	dirs := s.path()
	if i := slices.IndexFunc(dirs, func(dir string) bool { return slices.Contains(s.inc.Default, dir) }); i >= 0 {
		dirs = dirs[:i]
	}
	_, reason := (&session{front: dirs, cwd: s.cwd, looks: s.looks}).find(module)
	return reason == notFound
}

// loaded applies the load tags of the module e holds at u, the first time it is loaded: perl 5.42.0 runs a module's
// top level once, with the scope that first requires it compiling.
func (s *session) loaded(sc *fileScope, e *entry, u use) {
	if e.loaded {
		return
	}
	e.loaded = true
	if e.facts.hintless {
		src, got := s.source(u.module)
		src.applyTags(sc, u, got.loadTags, nil, true, false)
		return
	}
	s.applyTags(sc, u, e.facts.loadTags, nil, true, false)
}

// applyTags applies t to the scope at u, as hintsOf resolves them against the use list's names;
// declared is whether a `.tpm` declares the names of the module's import, so that a gap is one of hints alone.
func (s *session) applyTags(sc *fileScope, u use, t tags, names []string, literal, declared bool) {
	hs, gaps := s.hintsOf(u.module, t, names, literal, nil)
	s.apply(sc, u, hs, gaps, declared)
}

// apply puts hs in force at u, and gaps among what is unread there, declared as applyTags says.
func (s *session) apply(sc *fileScope, u use, hs []Hint, gaps []unreadHint, declared bool) {
	for _, h := range hs {
		h.Module, h.Pos, h.Package = u.module, u.end, u.pkg
		if h.export == nil {
			sc.hints = append(sc.hints, h)
			continue
		}
		d := *h.export
		d.Module, d.Pos, d.Package = h.Module, h.Pos, h.Package
		if sc.decls = append(sc.decls, d); !d.PrototypeKnown {
			sc.unread = append(sc.unread, Unread{Module: u.module, Name: d.Name, Pos: u.end, Package: u.pkg,
				Reason: fmt.Sprintf("%s's import exports %s lexically, and its prototype is not read", u.module, d.Name)})
		}
	}
	for _, g := range gaps {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: g.why, Hints: declared || g.alone})
	}
}

// pragmaHint is a direct call of a hint pragma's import or unimport, a BEGIN block's or a module top level's, as a
// hint; ok is false, and why says why, where its list is computed.
func pragmaHint(u use) (h Hint, why string) {
	h = Hint{Hint: tpm.Hint{Pragma: u.module, On: u.method == "import"}, Module: u.module, Pos: u.end, Package: u.pkg}
	if u.listGiven && !isEmptyList(u.list, true) {
		names, ok := flagNames(u.list, true)
		if !ok {
			return h, fmt.Sprintf("%s->%s's list is computed", u.module, u.method)
		}
		h.Args = names
	}
	return h, ""
}

// hintsOf resolves a module's tags against a use list: names where literal. seen are the modules whose import is
// already being resolved, so an import that calls back into one of them is perl's endless recursion and a gap. A hint
// call that may not be made is a gap too, its hints absent.
func (s *session) hintsOf(module string, t tags, names []string, literal bool, seen []string) (hs []Hint, gaps []unreadHint) {
	reached := func(w when, what string) bool {
		if !literal {
			tests := w.flag
			switch {
			case w.flag != "":
			case len(w.bars) > 0:
				tests = w.bars[0].flag
			case w.need > 0:
				tests = "any element"
			default:
				return true
			}
			gaps = append(gaps, unreadHint{why: fmt.Sprintf("%s's import tests its list for %s, and the use list is computed, so %s is not read", module, tests, what)})
			return false
		}
		if len(names) < w.need || w.flag != "" && !slices.Contains(w.flags(module, names), w.flag) {
			return false
		}
		for _, b := range w.bars {
			if slices.Contains(when{over: b.over}.flags(module, names), b.flag) {
				gaps = append(gaps, unreadHint{why: module + ": " + b.why})
				return false
			}
		}
		return true
	}
	unsure := func(c call) string {
		return fmt.Sprintf("%s's import calls %s->%s at a statement that reads more than one way", module, c.class, c.method)
	}
	for _, g := range t.gaps {
		if (g.module == "" || s.mayHint(g.module, g.sub)) && reached(g.when, "a hint call") {
			gaps = append(gaps, unreadHint{g.why, g.alone})
		}
	}
	for _, c := range inOrder(t.calls, module, names, literal) {
		if !reached(c.when, c.class+"->"+c.method) {
			continue
		}
		if c.export != nil {
			hs = append(hs, Hint{export: c.export})
			continue
		}
		if pragmas[c.class] {
			h, why := pragmaHint(use{module: c.class, method: c.method, list: c.list, listGiven: c.listGiven})
			switch {
			case c.maybe:
				gaps = append(gaps, unreadHint{why: unsure(c)})
			case c.args:
				gaps = append(gaps, unreadHint{why: fmt.Sprintf("%s's import passes a computed list to %s->%s", module, c.class, c.method)})
			case why != "":
				gaps = append(gaps, unreadHint{why: why})
			default:
				h.Flag = c.flag
				hs = append(hs, h)
			}
			continue
		}
		if c.class == "experimental" && s.inc.Version == "5.042000" && !c.maybe {
			sub, ok := flagNames(c.list, c.listGiven)
			h, g := experimentalHints(sub, ok && !c.args, c.method == "unimport")
			for i := range h {
				h[i].Flag = c.flag
			}
			hs, gaps = append(hs, h...), append(gaps, g...)
			continue
		}
		switch e := s.module(c.class); {
		case c.method != "import":
			gaps = append(gaps, unreadHint{why: fmt.Sprintf("%s's import calls %s->%s, which is not read", module, c.class, c.method)})
		case slices.Contains(seen, c.class) || c.class == module:
			gaps = append(gaps, unreadHint{why: fmt.Sprintf("%s's import calls %s's, which calls it back: perl 5.42.0 does not return", module, c.class)})
		case e.facts == nil:
			gaps = append(gaps, unreadHint{why: fmt.Sprintf("%s's import calls %s's, which is not read: %s", module, c.class, e.reason)})
		default:
			var sub []string
			lit := !c.args
			if c.passes != nil && literal {
				sub, lit = c.passes.list(module, names), true
			} else if c.listGiven {
				sub, lit = flagNames(c.list, true)
				lit = lit && !c.args
			}
			h, g := s.importHints(c.class, e.facts, sub, lit, append(seen, module))
			if c.maybe && len(h) > 0 {
				h, gaps = nil, append(gaps, unreadHint{why: unsure(c)})
			}
			hs, gaps = append(hs, h...), append(gaps, g...)
		}
	}
	return hs, gaps
}

// hintWords are what a file that makes a hint call holds one of, whatever the chart reads of it. An `eval {` runs no
// string.
var hintWords = regexp.MustCompile(`import|export_lexically|\^H|WARNING_BITS|goto|eval\s*[^\s{]`)

// mayHint is whether a call of module's sub, or its load for "", may make a hint call: one it makes itself or through a
// sub of its own file, or one of a module not found, or refused with one of hintWords in it. A .tpm says it of an import alone.
func (s *session) mayHint(module, sub string) bool {
	e := s.module(module)
	switch {
	case e.facts == nil:
		src, _ := s.find(module)
		src, _, bad := lex.Decode(src)
		return src == nil || bad >= 0 || hintWords.Match(src)
	case sub != "":
		return e.facts.hintSubs[sub]
	}
	top := e.facts.loadTags
	if e.facts.hintless {
		_, got := s.source(module)
		top = got.loadTags
	}
	return !e.loaded && len(top.calls)+len(top.gaps) > 0
}

// inOrder are calls as a use of module with names makes them: those of a loop over the arguments once for each element
// that selects them, in the elements' order.
func inOrder(calls []call, module string, names []string, literal bool) []call {
	if !literal {
		return calls
	}
	var out []call
	for i := 0; i < len(calls); {
		if calls[i].loop == 0 {
			out = append(out, calls[i])
			i++
			continue
		}
		end := i + 1
		for end < len(calls) && calls[end].loop == calls[i].loop {
			end++
		}
		for _, f := range calls[i].flags(module, names) {
			for _, c := range calls[i:end] {
				if c.flag == f {
					out = append(out, c)
				}
			}
		}
		i = end
	}
	return out
}

// flagNames are a use list's words as an import reads them: literal names and `-word` flags; literal is false where
// an item is computed, as a bare word is that no => follows: it is a sub's call, or perl refuses it under strict. No
// list is no names.
func flagNames(list []item, given bool) (names []string, literal bool) {
	if !given {
		return nil, true
	}
	for _, it := range flatten(list) {
		switch got, ok := literalItem(it); {
		case ok && (it.kind != str || plain(it)):
			names = append(names, got...)
		case it.kind == word && it.named:
			names = append(names, it.str)
		case len(it.toks) == 2 && it.toks[0].text == "-" && it.toks[1].kind == lexer.Word:
			names = append(names, "-"+it.toks[1].text)
		default:
			return nil, false
		}
	}
	return names, true
}

// plain is whether the string it is the text between its quotes: it holds no backslash, and a string that interpolates
// no variable.
func plain(it item) bool {
	interpolates := len(it.toks) > 0 && (it.toks[0].text[0] == '"' || strings.HasPrefix(it.toks[0].text, "qq"))
	return !strings.Contains(it.str, `\`) && !(interpolates && strings.ContainsAny(it.str, "$@"))
}

// tagger reads one module's import from its forest. It follows only the shapes named at statement, expression,
// arguments, loop and cond; whatever else may bear on a hint call makes it a gap.
type tagger struct {
	st     *statements
	module string
	sure   map[int64]bool
	t      tags
	// top is whether it reads the module's top level, which has no arguments.
	top bool
	// exited and dies are why a hint call after an exit not every use takes is a gap ("" for none), dies where perl
	// refuses the file at the exit, which leaves the hint calls an earlier pass of a loop made; left is whether any
	// was more than a return. bars are the exits under a flag. stopped is an exit every use takes, after which nothing
	// runs, and returned a return every run of the helper being read takes.
	// hop is exited for a next or last that leaves a pass of the loop being read, looping, and nothing outside it.
	// passed are the flags whose elements an earlier next has taken out of the pass, and bare counts the bare blocks
	// open, which a next leaves instead.
	exited, dies, hop string
	looping           bool
	passed            []string
	bare              int
	left              bool
	bars              []bar
	stopped, returned bool
	// taken are the arrays that hold the import's arguments, and what each holds where the loader can tell; class is
	// the variable holding the import's class. need is how many elements the use list has where the import goes on.
	taken map[string]argv
	class string
	need  int
	// argVar is the variable of the loop over the arguments being read, "" for none; loops counts the loops read.
	argVar string
	loops  int
	// reads counts the helpers read, and calling are those being read.
	reads   int
	calling []string
}

// context is what encloses a statement of the import: the flag of over a test selects it by, the loop over the
// arguments, 0 for none, or why it may not run.
type context struct {
	flag, why string
	over      *argv
	loop      int
}

// sure are the spans of the file's statements in every reading of its forest as it stands, for newTagger.
func (st *statements) sure() map[int64]bool {
	fo := st.sr.r.f
	return certain(fo, fo.Root, func(n int32) bool { return fo.Nodes[n].Sym == st.sr.barestmt })
}

// newTagger is a tagger for module's forest, whose statements every reading holds are sure.
func newTagger(st *statements, module string, sure map[int64]bool) *tagger {
	return &tagger{st: st, module: module, sure: sure, taken: map[string]argv{}}
}

// filters is what an Unread's reason says of an import that installs a source filter.
const filters = "installs a source filter"

// callsFilterAdd is whether toks call filter_add, a word not a sub's name.
func callsFilterAdd(toks []tok) bool {
	for k, t := range toks {
		if t.kind == lexer.Word && (t.text == "filter_add" || strings.HasSuffix(t.text, "::filter_add")) && (k == 0 || toks[k-1].text != "sub") {
			return true
		}
	}
	return false
}

// tagImport reads module's `sub import` and `sub unimport` from its forest into facts' tags: each hint call it makes,
// directly or through a sub of the module it calls, and when a use list reaches it. Nothing is run.
func tagImport(st *statements, module string, sure map[int64]bool, facts *Facts) {
	defer func() {
		// a source filter rewrites the source after the use, which the loader does not read: Filter::Simple's
		// generated import installs one, and filter_add does
		if slices.ContainsFunc(st.f.uses, func(u use) bool { return u.module == "Filter::Simple" && !u.no }) ||
			callsFilterAdd(st.f.toks) {
			facts.tags.gaps = append(facts.tags.gaps, gap{why: module + "'s import " + filters + ", which rewrites the source after the use"})
		}
	}()
	for _, m := range [2]struct {
		name string
		t    *tags
	}{{"import", &facts.tags}, {"unimport", &facts.untags}} {
		name := module + "::" + m.name
		own := st.lastSub(name) >= 0
		facts.declaresImport = facts.declaresImport || own && m.name == "import"
		_, globs := st.hintSubs()
		switch assigned := globs[name]; {
		case own && len(assigned) > 0 || slices.ContainsFunc(assigned, func(g glob) bool { return g.hints }):
			m.t.gaps = []gap{{why: module + " assigns *" + m.name + ", and the hints of what it assigns are not read"}}
		case own:
			tg := newTagger(st, module, sure)
			tg.taken["@_"] = argv{}
			tg.block(st.sr.stmts(st.subs[st.lastSub(name)].node), context{})
			*m.t = tg.t
		default:
			for _, d := range slices.Concat(st.sc.decls, st.sc.defined) {
				if (d.Name == m.name || d.Name == name) && d.Module != "Exporter" {
					m.t.gaps = append(m.t.gaps, gap{why: module + "'s " + m.name + " is one " + d.Module + " gives it, which may make a hint call", module: d.Module, sub: m.name})
				}
			}
		}
	}
}

// tagTop reads module's top level into facts' load tags, as tagImport reads its import: what it does to the scope
// that first loads it. A sub's body, a use and a BEGIN block are not its run.
func tagTop(st *statements, module string, sure map[int64]bool, facts *Facts) {
	tg := newTagger(st, module, sure)
	tg.top = true
	tg.block(st.sr.stmts(st.sr.r.f.Root), context{})
	facts.loadTags = tg.t
}

// lastSub is the index in st.subs of the sub of qualified name, the last of the name with a body as perl keeps it, or
// its last forward declaration where none has one; -1 for none.
func (st *statements) lastSub(name string) int {
	declared := -1
	for i := len(st.subs) - 1; i >= 0; i-- {
		if st.subs[i].name != name {
			continue
		}
		if subBody(st.sr.r, int(st.sr.r.f.Nodes[st.subs[i].node].From)+2) > 0 {
			return i
		}
		declared = max(declared, i)
	}
	return declared
}

// dynamic stands, among the names hintSubs gives, for a call whose sub no name gives.
const dynamic = "\x00"

// glob is a literal glob assignment, `*name = ...`: the tokens of what is assigned, and whether it may make a hint call.
type glob struct {
	from, to int
	hints    bool
}

// hintSubs are the unqualified names of the file's subs that may make a hint call, themselves or through another, and
// its literal glob assignments by the qualified name each defines.
func (st *statements) hintSubs() (subs map[string]bool, globs map[string][]glob) {
	if st.hinting != nil {
		return st.hinting, st.globs
	}
	type body struct {
		name     string // unqualified, for a sub
		glob     string // qualified, for a glob
		from, to int
	}
	r := st.sr.r
	st.hinting, st.globs = map[string]bool{}, map[string][]glob{}
	var bodies []body
	for k := range r.s.Tokens {
		switch {
		case r.text(k) == "&" && r.text(k-1) == `\` && strings.HasSuffix(r.text(k+1), "::import") && r.text(k+1) != "Exporter::import":
			st.hinting[dynamic] = true // a reference to an import, which any call of a reference may be of
		case r.tokIs(k, lexer.Quote) && strings.Contains(r.text(k), "::import") && (r.text(k-2) != "*" || r.text(k+2) != "="):
			st.hinting[dynamic] = true // an import's name, which may be called by it; not `*{"M::import"} = ...`
		case r.tok(k).Kind == lexer.Word && r.text(k) == "sub" && r.text(k-1) != "->" && r.tokIs(k+1, lexer.Word) && r.text(k+1) != "=>":
			if open := subBody(r, k+2); open > 0 {
				bodies = append(bodies, body{name: base(r.text(k + 1)), from: open, to: closer(r, open)})
			}
		case r.text(k) == "*" && r.tokIs(k+1, lexer.Word) && r.text(k+2) == "=":
			name, start, end := strings.ReplaceAll(r.text(k+1), "'", "::"), k+3, k+3
			for ; end < len(r.s.Tokens) && r.text(end) != ";"; end++ {
				if t := r.text(end); r.tok(end).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{") {
					end = closer(r, end)
				}
			}
			bodies = append(bodies, body{name: base(name), glob: qualified(st.sr.pkgAt(k), name), from: start, to: end})
		}
	}
	reaches := func(b body) bool {
		for k := b.from; k < b.to; k++ {
			if hintAt(r, k) || called(r, k, st.hinting) != "" {
				return true
			}
		}
		return false
	}
	for more := true; more; {
		more = false
		for _, b := range bodies {
			if !st.hinting[b.name] && reaches(b) {
				st.hinting[b.name], more = true, true
				if b.name != "import" && b.name != "unimport" {
					st.hinting[dynamic] = true
				}
			}
		}
	}
	for _, b := range bodies {
		if b.glob != "" {
			st.globs[b.glob] = append(st.globs[b.glob], glob{b.from, b.to, reaches(b)})
		}
	}
	return st.hinting, st.globs
}

// tokIs is whether there is a token k, of kind.
func (r *forestReader) tokIs(k int, kind lexer.Kind) bool {
	return k >= 0 && k < len(r.s.Tokens) && r.tok(k).Kind == kind
}

// base is a sub's name less its package.
func base(name string) string { return name[strings.LastIndex(name, ":")+1:] }

// subBody is the token opening the body of the sub whose prototype, signature or attributes start at token k, 0 for a
// declaration alone.
func subBody(r *forestReader, k int) int {
	for ; k < len(r.s.Tokens); k++ {
		switch r.text(k) {
		case "{":
			return k
		case ";", "}":
			return 0
		case "(":
			k = closer(r, k)
		}
	}
	return 0
}

// called is the sub among hinting that token k may call: named as a word, in a string that is run or by can, or, where
// a sub other than import is among them, one that only running the code names; "" for none. `\&$name` calls nothing.
func called(r *forestReader, k int, hinting map[string]bool) string {
	if k >= len(r.s.Tokens) || len(hinting) == 0 {
		return ""
	}
	switch r.tok(k).Kind {
	case lexer.Word, lexer.Quote, lexer.Operator, lexer.FuncSigil:
	default:
		return ""
	}
	t := r.text(k)
	if r.tok(k).Kind == lexer.Operator && t != "->" {
		return ""
	}
	before, next := r.text(k-1), r.text(k+1)
	switch {
	case r.tokIs(k, lexer.Word):
		if name := base(t); hinting[name] && name != "import" && name != "unimport" && next != "=>" && before != "sub" && before != "*" {
			return name // an import's call is hintAt's
		}
	case r.tokIs(k, lexer.Quote):
		if name := byCan(r, k); hinting[name] {
			return name
		}
		if before == "eval" || r.text(k-2) == "eval" || runsCode(t) {
			for name := range hinting {
				if name != dynamic && strings.Contains(t, name) {
					return name
				}
			}
		}
	case hinting[dynamic] && (t == "->" && (next == "(" || strings.HasPrefix(next, "$")) || t == "&" && before != `\` && r.tok(k).Kind == lexer.FuncSigil && !r.tokIs(k+1, lexer.Word)):
		return "a sub no name gives"
	}
	return ""
}

// byCan is the method a `can('NAME')` asks for, whose string is token k; "" for any other token.
func byCan(r *forestReader, k int) string {
	if r.text(k-1) != "(" || r.text(k-2) != "can" {
		return ""
	}
	if it := quoteItem(r.text(k)); it.kind == str {
		return it.str
	}
	return ""
}

// scoped runs f, which reads what may not run: an array of the arguments it changes is unknown after it, and an exit
// it always takes is not one the import always takes.
func (tg *tagger) scoped(f func()) {
	taken, stopped, returned := maps.Clone(tg.taken), tg.stopped, tg.returned
	f()
	for a, v := range taken {
		if now, ok := tg.taken[a]; !ok || now.skip != v.skip || !slices.Equal(now.front, v.front) {
			delete(taken, a)
		}
	}
	tg.taken, tg.stopped, tg.returned = taken, stopped, returned
}

// leave records an exit, by word, that not every use takes: under a flag, for the use lists that hold it, and for any
// use elsewhere. labelled is whether it may leave more than the loop around it.
func (tg *tagger) leave(ctx context, line, word string, labelled bool) {
	why := "a hint call after line " + line + ", whose " + word + " not every use takes"
	switch {
	case ctx.flag != "" && ctx.why == "":
		tg.bars = append(tg.bars, bar{ctx.flag, ctx.over, why})
	case loopExits[word] && tg.looping && !labelled:
		tg.hop, tg.argVar = why, ""
		return
	case deadly[word]:
		tg.dies = why
	default:
		tg.exited, tg.argVar = why, "" // a next or last leaves an element of the arguments untested
	}
	tg.left = tg.left || word != "return"
}

// maxHelpers is how many calls of the module's own subs are read for one import.
const maxHelpers = 1000

// sub reads a call of the module's own sub of qualified name: its @_ is not the import's, and a return in it ends it
// alone.
func (tg *tagger) sub(name string, ctx context, line string) {
	_, globs := tg.st.hintSubs()
	switch tg.reads++; {
	case len(globs[name]) > 0:
		tg.gap(ctx, "line "+line+" calls "+name+", which a glob assignment may replace")
		return
	case slices.Contains(tg.calling, name) || tg.reads > maxHelpers:
		tg.gap(ctx, "line "+line+" calls "+name+", whose calls the loader does not follow to an end")
		return
	}
	taken, class, argVar, exited, dies, looping := tg.taken, tg.class, tg.argVar, tg.exited, tg.dies, tg.looping
	tg.taken, tg.class, tg.argVar, tg.looping = map[string]argv{}, "", "", false
	tg.calling = append(tg.calling, name)
	tg.block(tg.st.sr.stmts(tg.st.subs[tg.st.lastSub(name)].node), ctx)
	tg.calling = tg.calling[:len(tg.calling)-1]
	if !tg.left {
		tg.exited, tg.dies = exited, dies
	}
	tg.taken, tg.class, tg.argVar, tg.looping, tg.returned = taken, class, argVar, looping, false
}

// block reads statements in order.
func (tg *tagger) block(stmts []int32, ctx context) {
	for _, m := range stmts {
		if tg.stopped || tg.returned {
			return
		}
		tg.statement(m, ctx)
	}
}

// changes is whether tokens from to to may change variable v: any use of it but a comparison, a match, a method call
// on it or a copy.
func changes(r *forestReader, v string, from, to int) bool {
	for k := from; k < to; k++ {
		t, next := r.text(k), r.text(k+1)
		switch {
		case t == v && !(reads[next] || next == "=~" && !substitutes(r.text(k+2)) || r.text(k-1) == "=" || r.text(k-1) == "!"),
			r.tokIs(k, lexer.Quote) && strings.Contains(t, v) && (runsCode(t) || r.text(k-1) == "eval" || r.text(k-2) == "eval"):
			return true
		}
	}
	return false
}

// spoil forgets the variable of the loop over the arguments where tokens from to to may change it.
func (tg *tagger) spoil(from, to int) {
	if tg.argVar != "" && changes(tg.st.sr.r, tg.argVar, from, to) {
		tg.argVar = ""
	}
}

// reads are the operators that read the variable before them and leave it as it is.
var reads = map[string]bool{"eq": true, "ne": true, "==": true, "!=": true, "!~": true, "->": true, "?": true, "&&": true, "and": true, "or": true}

// substitutes is whether a quote's text is a substitution or transliteration.
func substitutes(t string) bool {
	head := t[:min(len(t), len(t)-len(strings.TrimLeft(t, "strqy")))]
	return head == "s" || head == "tr" || head == "y"
}

// gap records why a hint call at a point ctx encloses is not read.
func (tg *tagger) gap(ctx context, why string) {
	tg.t.gaps = append(tg.t.gaps, gap{why: tg.module + ": " + why, when: tg.when(ctx)})
}

// may is why a hint call in ctx is not tagged, "" where it is.
func (tg *tagger) may(ctx context, line string) string {
	switch {
	case ctx.why != "":
		return ctx.why
	case tg.dies != "":
		return tg.dies
	case tg.exited != "" || tg.hop != "":
		return cmp.Or(tg.exited, tg.hop)
	case ctx.flag != "" && slices.Contains(tg.passed, ctx.flag):
		return "a hint call at line " + line + " for " + ctx.flag + ", after a next for it"
	case ctx.loop != 0 && ctx.flag == "":
		return "a hint call at line " + line + " runs once per pass of a loop"
	}
	return ""
}

// statement reads one statement of the import: a bare block's statements in order, a loop, an if or unless, or an
// expression.
func (tg *tagger) statement(m int32, ctx context) {
	sr := tg.st.sr
	fo := sr.r.f
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	line := strconv.Itoa(sr.r.line(from))
	switch kind, child := sr.kind(m); kind {
	case "bare_statement_block", "bare_statement_package_definition":
		tg.inner(func() { tg.block(sr.stmts(child), ctx) })
	case "bare_statement_for", "bare_statement_while", "bare_statement_until":
		tg.loop(sr.stmts(child), from, to, ctx, line)
	case "bare_statement_if", "bare_statement_unless":
		tg.cond(sr.stmts(child), from, ctx, line)
	case "bare_statement_expression":
		// `&name` and `&name(...)` are one call of name, however their tokens group
		end := to
		if sr.r.text(to-1) == ";" {
			end--
		}
		name, _ := tg.helper(from, end)
		alone := name != "" && sr.r.text(from) == "&"
		tg.expression(from, to, !tg.sure[span(fo, m)] || !alone && ambiguous(fo, m, tg.settled(from, to)), ctx, line)
	case "bare_statement_sub_traditional", "bare_statement_sub_signature", "bare_statement_utilize", "bare_statement_null",
		"bare_statement_package_declaration", "bare_statement_phaser", "bare_statement_format", "bare_statement_yadayada",
		"bare_statement_class_declaration", "bare_statement_field_declaration":
		// a sub's body does not run, and a use or BEGIN block compiles with the module, not its caller
	default:
		tg.spoil(from, to)
		tg.scan(from, to, ctx, line)
	}
}

// inner runs f, which reads a block that always runs: an array it declares may have the name of one outside it, so
// only what it leaves of @_ is known after it.
func (tg *tagger) inner(f func()) {
	before := maps.Clone(tg.taken)
	tg.bare++
	f()
	tg.bare--
	for a, v := range tg.taken {
		if was, ok := before[a]; a != "@_" && (!ok || was.skip != v.skip || !slices.Equal(was.front, v.front)) {
			delete(tg.taken, a)
		}
	}
}

// expression reads an expression statement over tokens from to to: an exit, a hint call, a call of the module's own
// sub that may make one or a statement that takes from the arguments, each under no modifier, or an `if` or `unless`
// the resolved perl's version decides, or an import under a `for` over literal words. maybe is whether it reads more
// than one way.
func (tg *tagger) expression(from, to int, maybe bool, ctx context, line string) {
	r := tg.st.sr.r
	if r.text(to-1) == ";" {
		to--
	}
	if tg.argVar != "" && changes(r, tg.argVar, from, to) {
		defer func() { tg.argVar = "" }()
	}
	body, guarded := to, "" // the token of a modifier, and its word
	for k, depth := from, 0; k < to; k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			depth--
		case depth == 0 && k > from && r.tok(k).Kind == lexer.Word && statementModifiers[t] && r.text(k-1) != "->" && r.text(k+1) != "=>":
			body, guarded = k, t
		}
	}
	if guarded == "if" || guarded == "unless" {
		switch tg.version(body+1, to) {
		case map[string]string{"if": "false", "unless": "true"}[guarded]:
			return
		case map[string]string{"if": "true", "unless": "false"}[guarded]:
			to, guarded = body, ""
		}
	}
	head := r.text(from)
	name, args := tg.helper(from, body)
	switch {
	case (exits[head] || loopExits[head]) && r.text(from+1) != "=>":
		tg.exit(from, body, to, guarded, ctx, line)
	case r.text(from+1) == "->" && importMethods[r.text(from+2)] != "" && r.tokIs(from, lexer.Word):
		topics := []string{""}
		if guarded == "for" || guarded == "foreach" {
			if topics = tg.words(body+1, to); topics != nil {
				to = body
			} else {
				topics = []string{""}
			}
		}
		e, why, _ := tg.st.sr.expression(from, to, true, line)
		if tg.isSub(head, from) {
			tg.gap(ctx, "line "+line+" calls the import of whatever the sub "+head+" returns")
			topics = nil
		}
		for _, topic := range topics {
			tg.call(ctx, line, maybe, e, why, topic)
		}
		// a sub named for a hint pragma would be seen at every use of it, so those are left alone
		if before := tg.unreadBefore(from); before != "" && !pragmas[head] && !strings.HasSuffix(head, "::") && tg.settled(from, to) > from {
			tg.gap(ctx, "line "+line+" reads "+head+" as the class, and what is not read before it may declare a sub of that name: "+before)
		}
		tg.scan(from+3, to, ctx, line)
	case head == "$_" && r.text(from+1) == "->" && importMethods[r.text(from+2)] != "" && body == from+3 && (guarded == "for" || guarded == "foreach") && tg.words(body+1, to) != nil:
		for _, class := range tg.words(body+1, to) {
			tg.call(ctx, line, maybe, &effect{class: class, method: importMethods[r.text(from+2)]}, "", "")
		}
	case name == "" && guarded == "" && (head == "builtin::export_lexically" || slices.ContainsFunc(tg.st.sc.decls, func(d Decl) bool {
		return d.Module == "builtin" && d.Name == head && head == "export_lexically"
	})) && tg.exports(from+1, to, ctx, line):
	case name != "" && tg.hinting()[base(name)]:
		in := ctx
		if guarded != "" {
			in.why = "line " + line + " calls a sub guarded by " + guarded
		}
		if tg.scan(args, to, ctx, line); maybe {
			in.why = "line " + line + " calls a sub in a statement that reads more than one way"
		}
		tg.sub(name, in, line)
		tg.forget(from, body, "")
	case guarded == "" && tg.arguments(from, to, ctx, line):
	default:
		tg.scan(from, to, ctx, line)
	}
}

// exits are the words that leave the import, deadly those of them at which perl refuses the file, and loopExits those
// that leave a pass of a loop.
var (
	exits     = map[string]bool{"return": true, "die": true, "croak": true, "confess": true, "Carp::croak": true, "Carp::confess": true, "exit": true, "goto": true}
	deadly    = map[string]bool{"die": true, "croak": true, "confess": true, "Carp::croak": true, "Carp::confess": true}
	loopExits = map[string]bool{"last": true, "next": true, "redo": true}
	// embedded are the exits marked within an expression, `X or return`. One of deadly there is not: where it is
	// reached perl refuses the file, so it changes no hint of a file perl compiles.
	embedded = map[string]bool{"return": true, "exit": true, "goto": true, "last": true, "next": true, "redo": true}
)

// exit reads an exit statement over tokens from to body, under the modifier guarded ("" for none) whose operand is
// tokens body+1 to to. `return unless @args` leaves the uses whose list is long enough, `goto &X::import` calls X's
// import with the @_ it has, and any other exit that not every use takes makes the hint calls after it gaps.
func (tg *tagger) exit(from, body, to int, guarded string, ctx context, line string) {
	r := tg.st.sr.r
	head := r.text(from)
	always := guarded == "" && ctx == context{}
	if head == "next" && guarded == "" && body == from+1 && ctx.flag != "" && ctx.why == "" && tg.bare == 0 && len(tg.calling) == 0 {
		tg.passed, tg.stopped = append(tg.passed, ctx.flag), true // the pass of an element that is the flag ends here
		return
	}
	class, imports := strings.CutSuffix(r.text(from+2), "::import")
	switch {
	case head == "goto" && r.text(from+1) == "&" && imports && body == from+3:
		if class == "Exporter" {
			break // it makes none
		}
		if guarded != "" {
			tg.gap(ctx, "line "+line+": a goto guarded by "+guarded)
			break
		}
		c := call{class: class, method: "import", args: true}
		if a, ok := tg.taken["@_"]; ok {
			c.passes = &a
		}
		tg.record(ctx, line, false, c)
	case head == "goto" && r.text(from+1) == "&" && tg.hinting()[base(r.text(from+2))] && !imports, head == "goto" && hintAt(r, from):
		tg.gap(ctx, unreadCall(line))
	default:
		tg.scan(from+1, body, ctx, line)
	}
	if guarded != "" {
		if head == "return" && guarded == "unless" && ctx == (context{}) {
			if need, ok := tg.wants(body+1, to); ok {
				tg.need = max(tg.need, need)
				return
			}
		}
		tg.scan(body+1, to, ctx, line)
	}
	switch {
	case !always || loopExits[head]:
		tg.leave(ctx, line, head, body != from+1)
	case head == "return" && len(tg.calling) > 0:
		tg.returned = true
	default:
		tg.stopped = true
	}
}

func (tg *tagger) hinting() map[string]bool {
	subs, _ := tg.st.hintSubs()
	return subs
}

func unreadCall(line string) string {
	return "line " + line + " makes a hint call the loader does not read (a call through a variable, within an expression or by import_into, an export_lexically, or a write to $^H, %^H or ${^WARNING_BITS})"
}

// scan reads tokens from to to as no shape of the loader's: a hint call they may make is a gap, an exit they may take
// makes one of the hint calls after it, and an array of the import's arguments they name is unknown from there on.
func (tg *tagger) scan(from, to int, ctx context, line string) {
	r, hinting := tg.st.sr.r, tg.hinting()
	hint, sub := false, 0 // sub is the end of the anonymous sub being passed, whose @_ and exits are its own
	for k := from; k < to; k++ {
		t, next := r.text(k), r.text(k+1)
		name := ""
		if !tg.top || k >= sub && (r.text(k-2) != `\` || r.text(k-1) != "&") {
			name = called(r, k, hinting)
		}
		switch {
		case hint:
		case hintAt(r, k):
			hint = true
			tg.gap(ctx, unreadCall(line))
			tg.t.gaps[len(tg.t.gaps)-1].alone = k == from && onlySetsHints(r, from, to)
		case name != "":
			hint = true
			tg.gap(ctx, "line "+line+" names or calls "+name+", which may make a hint call, where the loader does not follow it")
		}
		if !r.tokIs(k, lexer.Word) || next == "=>" || r.text(k-1) == "->" || k < sub {
			continue
		}
		if !hint && !tg.top {
			tg.elsewhere(ctx, line, k, map[int]bool{})
		}
		if t == "sub" {
			if open := subBody(r, k+1); open > 0 {
				sub = closer(r, open)
			}
		} else if embedded[t] {
			tg.leave(ctx, line, t, next != ";" && next != "}" && next != ")")
		}
	}
	tg.forget(from, to, "")
}

// elsewhere records what the word at token k runs of another file by a name the code gives, itself or through subs of
// this file and what its globs are assigned, less those whose first token is in seen: `M::f(...)`, `M->f`, an imported
// sub, or `require M`.
//
// shortcut: a require of a computed name and a method of an object are not seen; Mojo::Base's import has the one and
// most have the other, so a gap at each would say nothing.
func (tg *tagger) elsewhere(ctx context, line string, k int, seen map[int]bool) {
	r := tg.st.sr.r
	t, next := r.text(k), r.text(k+1)
	i, own := strings.LastIndex(t, "::"), tg.st.lastSub(qualified(tg.module, t))
	_, globs := tg.st.hintSubs()
	bodies := globs[qualified(tg.module, t)]
	assigned := len(bodies) > 0
	if own >= 0 {
		nd := r.f.Nodes[tg.st.subs[own].node]
		bodies = append(slices.Clip(bodies), glob{from: int(nd.From), to: int(nd.To)})
	}
	for _, b := range bodies {
		if seen[b.from] {
			continue
		}
		seen[b.from] = true
		for j := b.from; j < b.to; j++ {
			if r.tokIs(j, lexer.Word) && r.text(j+1) != "=>" {
				tg.elsewhere(ctx, line, j, seen)
			}
		}
	}
	module, sub := "", ""
	switch {
	case t == "require" || t == "CORE::require":
		if r.tokIs(k+1, lexer.Word) && r.text(k+2) != "(" {
			module = next
			break
		}
		literal := !r.tokIs(k+1, lexer.Number) // a version; else a file, by a name no variable is part of
		for j, depth := k+1, 0; literal && depth >= 0 && r.text(j) != ";" && r.text(j) != "" && !statementModifiers[r.text(j)]; j++ {
			switch r.text(j) {
			case "(":
				depth++
			case ")", "}":
				depth--
			}
			literal = !strings.ContainsAny(r.text(j), "$@")
		}
		if literal {
			tg.gap(ctx, "line "+line+" requires a file, whose top level may make a hint call")
		}
	case own >= 0:
	case t == "shift" || t == "pop" || strings.HasPrefix(t, "__") || strings.HasPrefix(t, "CORE::") || r.text(k-1) == "->":
	case next == "->" && r.tokIs(k+2, lexer.Word) && tg.st.lastSub(t+"::"+r.text(k+2)) < 0:
		module, sub = t, r.text(k+2)
	case i > 0 && (next == "(" || r.text(k-1) == "&"):
		module, sub = t[:i], t[i+2:]
	default:
		if d := slices.IndexFunc(tg.st.sc.decls, func(d Decl) bool { return d.Name == t && !d.Lexical && (d.Module != "BEGIN" || !assigned) }); d >= 0 {
			module, sub = tg.st.sc.decls[d].Module, t
		}
	}
	if module != "" && !pragmas[module] {
		what := "requires " + module
		if sub != "" {
			what = "names or calls " + module + "'s " + sub
		}
		tg.gap(ctx, "line "+line+" "+what+", which may make a hint call")
		g := &tg.t.gaps[len(tg.t.gaps)-1]
		g.module, g.sub = module, sub
	}
}

// forget leaves unknown what tokens from to to may change of the arrays of the import's arguments and the class's
// variable: every array they name, less a `push ARRAY, $class`, which adds a word that is no flag.
func (tg *tagger) forget(from, to int, array string) {
	r := tg.st.sr.r
	if len(tg.taken) == 0 {
		return
	}
	inner := 0                      // the end of the anonymous sub being passed, whose @_ is its own
	pushed, classes := false, false // classes is whether a string is the class pushed, as a test of it may be
	for k := from; k < to; k++ {
		t, next, before := r.text(k), r.text(k+1), r.text(k-1)
		if array != "" && t == "push" && next == array && r.text(k+2) == "," && r.text(k+3) == tg.class && (r.text(k+4) == ";" || r.text(k+4) == "}") {
			pushed = true
			k += 3
			continue
		}
		own := false // whether it works on the @_ in force unnamed
		switch {
		case r.tokIs(k, lexer.Word):
			own = slices.Contains([]string{"shift", "pop", "CORE::shift", "CORE::pop", "main::_", "::_"}, t) || t == "_" && r.text(k-1) == "*"
			if t == "sub" {
				if open := subBody(r, k+1); open > 0 {
					inner = max(inner, closer(r, open))
				}
			}
		case r.tokIs(k, lexer.FuncSigil):
			own = r.text(k+2) != "(" && r.text(k-1) != `\`
		}
		quote := r.tokIs(k, lexer.Quote)
		classes = classes || quote && quoteItem(t).str == tg.module
		// @main::_ and @::_, *_, and any of them named by a string
		own = own || r.tokIs(k, lexer.Variable) && (strings.HasSuffix(t, "::_") || t == "*_") ||
			quote && before == "{" && strings.Trim(base(quoteItem(t).str), "$@*") == "_"
		code := computedEval(r, k) || quote && (runsCode(t) || r.text(k-1) == "eval" || r.text(k-2) == "eval") && (strings.Contains(t, "shift") || strings.Contains(t, "pop"))
		for a := range tg.taken {
			name := a[1:]
			named := t == a || t == "$#"+name || t == "$#{"+name+"}" || (t == "$"+name || t == "%"+name) && next == "[" ||
				quote && (strings.Contains(t, a) || strings.Contains(t, "$"+name+"[") || strings.Contains(t, "$#"+name))
			if a == "@_" {
				named = (named || own || code) && k >= inner
			}
			if named || computedEval(r, k) {
				delete(tg.taken, a)
			}
		}
		if t == tg.class && (assigns(next) || next == ")" && r.text(k+2) == "=" || r.text(k-1) == `\` || r.text(k-1) == "my") {
			tg.class = ""
		}
	}
	if pushed && (tg.class == "" || classes) {
		delete(tg.taken, array)
	}
}

// runsCode is whether a quote's text may hold code: s///e, `@{[...]}`, `${\...}` or a pattern's (?{...}).
func runsCode(t string) bool {
	if strings.Contains(t, "@{") || strings.Contains(t, "${\\") || strings.Contains(t, "?{") {
		return true
	}
	flags := t[len(strings.TrimRight(t, "abcdefghijklmnopqrstuvwxyz")):]
	return substitutes(t) && strings.Contains(flags, "e")
}

// computedEval is whether token k is an eval of a string that is not one literal: its code may do anything.
func computedEval(r *forestReader, k int) bool {
	if r.text(k) != "eval" || !r.tokIs(k, lexer.Word) || r.text(k-1) == "->" || r.text(k+1) == "=>" || r.text(k+1) == "{" {
		return false
	}
	if r.text(k+1) == "(" {
		k++
	}
	if !r.tokIs(k+1, lexer.Quote) {
		return true
	}
	switch r.text(k + 2) {
	case "", ";", ")", "}", "or", "and", "||", "&&", "//", ",", "?":
		return false
	}
	return true
}

// arguments reads a statement over tokens from to to, which runs whenever the import reaches it, where it is one of
// the shapes that take from the arrays of the import's arguments and leave the loader knowing what they hold: `my ... =
// shift ...;`, each element of a list a shift or free of them, `my (...) = ARRAY`, `my @a = ARRAY`, a `shift` alone and
// `unshift ARRAY, WORDS`. false leaves the statement to scan.
func (tg *tagger) arguments(from, to int, ctx context, line string) bool {
	r := tg.st.sr.r
	switch r.text(from) {
	case "shift":
		a, end := shiftOperand(r, from, to)
		v, ok := tg.taken[a]
		if ok && end == to {
			tg.taken[a] = v.shifted()
		}
		return ok && end == to
	case "my":
		eq := from + 2
		if r.text(from+1) == "(" {
			eq = closer(r, from+1) + 1
		}
		if eq >= to || r.text(eq) != "=" {
			return false
		}
		var vars []string
		for k := from + 1; k < eq; k++ {
			if r.tokIs(k, lexer.Variable) || r.text(k) == "undef" {
				vars = append(vars, r.text(k))
			}
		}
		if v, ok := tg.taken[r.text(eq+1)]; ok && eq+2 == to && len(vars) > 0 && (r.text(from+1) == "(" || strings.HasPrefix(vars[0], "@")) {
			tg.forget(from, eq, "")
			if ctx == (context{}) && v.skip == 0 && len(v.front) == 0 && strings.HasPrefix(vars[0], "$") {
				tg.class = vars[0]
			}
			for _, name := range vars {
				if strings.HasPrefix(name, "@") {
					tg.taken[name] = v
				}
				if !strings.HasPrefix(name, "$") && name != "undef" {
					break // an array or a hash takes the rest
				}
				v = v.shifted()
			}
			return true
		}
		// the operands of the list assigned, by their first token, and its end
		starts, end := []int{eq + 1}, to
		if r.text(eq+1) == "(" && closer(r, eq+1) == to-1 {
			starts, end = []int{eq + 2}, to-1
			for k, depth := eq+2, 0; k < end; k++ {
				switch t := r.text(k); {
				case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
					depth++
				case r.tok(k).Kind == lexer.CloseBracket:
					depth--
				case t == "," && depth == 0:
					starts = append(starts, k+1)
				}
			}
		}
		array := func(k int) (string, int) {
			a, next := shiftOperand(r, k, end)
			if _, ok := tg.taken[a]; !ok {
				return "", k
			}
			return a, next
		}
		if !slices.ContainsFunc(starts, func(k int) bool { a, _ := array(k); return a != "" }) {
			return false
		}
		tg.forget(from, eq, "")
		class := ""
		for i, k := range starts {
			stop := end
			if i+1 < len(starts) {
				stop = starts[i+1] - 1
			}
			a, next := array(k)
			if a != "" {
				v := tg.taken[a]
				if v.skip == 0 && len(v.front) == 0 && next == stop && i < len(vars) && strings.HasPrefix(vars[i], "$") {
					class = vars[i]
				}
				tg.taken[a] = v.shifted()
			}
			tg.scan(next, stop, ctx, line)
		}
		if ctx == (context{}) && class != "" {
			tg.class = class
		}
		return true
	case "unshift":
		array := r.text(from + 1)
		v, ok := tg.taken[array]
		words := tg.words(from+3, to)
		if !ok || r.text(from+2) != "," || words == nil {
			return false
		}
		tg.taken[array] = argv{front: slices.Concat(words, v.front), skip: v.skip}
		return true
	}
	return false
}

// shiftOperand is the array a `shift` at token k takes from, `shift`, `shift()`, `shift @a` or `shift(@a)`, and the
// token after it, no further than to; "" for any other token.
func shiftOperand(r *forestReader, k, to int) (string, int) {
	if k >= to || r.text(k) != "shift" || !r.tokIs(k, lexer.Word) || r.text(k+1) == "=>" {
		return "", k
	}
	open := r.text(k+1) == "("
	if k++; open {
		k++
	}
	array := "@_"
	if k < to && r.tokIs(k, lexer.Variable) && strings.HasPrefix(r.text(k), "@") {
		array, k = r.text(k), k+1
	}
	if open {
		if r.text(k) != ")" {
			return "", k
		}
		k++
	}
	return array, min(k, to)
}

// loop reads a loop over tokens from to to with the statements stmts: `while (my $flag = shift [@args])` and `for my
// $flag (@args)` range over the import's arguments, where nothing in it changes the array but the while's `push @args,
// $class`, and a hint call under a test of $flag is made for each element that is the flag. Any other loop's body may run
// any number of times.
func (tg *tagger) loop(stmts []int32, from, to int, ctx context, line string) {
	r := tg.st.sr.r
	open := closer(r, from+1)
	array, v, pushed, each := "", r.text(from+3), "", false
	if r.text(from) == "while" && r.text(from+1) == "(" && r.text(from+2) == "my" && r.text(from+4) == "=" {
		if a, end := shiftOperand(r, from+5, open); end == open {
			array, pushed = a, a
		}
	}
	if (r.text(from) == "for" || r.text(from) == "foreach") && r.text(from+1) == "my" && r.text(from+3) == "(" && open == from+5 {
		array, v, each = r.text(from+4), r.text(from+2), true
	}
	over, known := tg.taken[array]
	over.each = each
	tg.forget(open+1, to, pushed)
	_, kept := tg.taken[array]
	tg.spoil(from, to)
	in, argVar, exited, calls, bars, hop, looping := ctx, tg.argVar, tg.exited, len(tg.t.calls), len(tg.bars), tg.hop, tg.looping
	if known && kept && ctx == (context{}) && r.text(closer(r, open+1)+1) != "continue" {
		tg.loops++
		in.loop, in.over, tg.argVar, tg.passed = tg.loops, &over, v, nil
	} else {
		in.why, tg.argVar = "a hint call in the loop at line "+line+", which may run any number of times", ""
		tg.scan(from+1, open+1, ctx, line)
	}
	bare := tg.bare
	tg.looping, tg.bare = true, 0
	tg.scoped(func() { tg.block(stmts, in) })
	if !each || tg.argVar != v { // a while empties it, and the variable of a for is the element itself
		delete(tg.taken, array)
	}
	tg.argVar, tg.looping, tg.bare = argVar, looping, bare
	// an exit in one pass is before the hint calls of the next
	for i := range tg.t.calls[calls:] {
		c := &tg.t.calls[calls+i]
		c.bars = slices.Concat(c.bars, tg.bars[bars:])
	}
	if why := cmp.Or(tg.exited, tg.hop); exited == "" && hop == "" && why != "" {
		for _, c := range tg.t.calls[calls:] {
			tg.t.gaps = append(tg.t.gaps, gap{why: tg.module + ": " + why, when: c.when})
		}
		tg.t.calls = tg.t.calls[:calls]
	}
	tg.hop = hop
}

// exports reads the list of a builtin::export_lexically, tokens from to to, NAME => \&sub pairs: each literal name of a
// sub is declared with the prototype the file gives that sub, unknown where the value is anything else, and a variable
// is nothing the parse reads. false is a list that is computed. The statement may read more than one way within `\&sub`,
// which changes none of this.
func (tg *tagger) exports(from, to int, ctx context, line string) bool {
	its := items(trimmed(tg.st.sr.r.toks(from, to)))
	var decls []*Decl
	for i := 0; i+1 < len(its); i += 2 {
		name, ok := constantName(its[i])
		if !ok || name == "" || its[i].kind == word && !its[i].named {
			return false
		}
		if strings.ContainsAny(name[:1], "$@%") {
			continue
		}
		d := Decl{Name: strings.TrimPrefix(name, "&"), Lexical: true}
		if ts := its[i+1].toks; len(ts) == 3 && ts[0].text == `\` && ts[1].text == "&" && ts[2].kind == lexer.Word {
			sub := qualified(tg.module, ts[2].text)
			if k := tg.st.lastSub(sub); k >= 0 {
				d = d.with(tg.st.def(tg.st.subs[k]))
			}
		}
		decls = append(decls, &d)
	}
	if len(its)%2 != 0 {
		return false
	}
	for _, d := range decls {
		tg.record(ctx, line, false, call{class: "builtin", method: "export_lexically", export: d})
	}
	return true
}

// hintAt is whether token k is where a hint call is made that no shape of the loader's reads: an import or unimport
// (a base's through SUPER:: included), one called as a sub, as an indirect object's method or by can, an import_into,
// a write to $^H, %^H or ${^WARNING_BITS}, export_lexically, a goto to a sub no name gives, or code in a string that may hold
// any of them: on 5.42.0, `eval "feature->import('say')"` in an import turns say on in its caller, and `eval "use
// feature 'say'"` does not.
func hintAt(r *forestReader, k int) bool {
	t := r.text(k)
	switch r.tok(k).Kind {
	case lexer.Word, lexer.Variable:
	case lexer.Quote:
		if !strings.Contains(t, "import") && !holdsHints(t) {
			return false
		}
	default:
		if t != "->" {
			return false
		}
	}
	before, next := r.text(k-1), r.text(k+1)
	imports := func(name string) bool {
		return name != "Exporter::import" && (strings.HasSuffix(name, "::import") || strings.HasSuffix(name, "::unimport"))
	}
	switch {
	case t == "->":
		return importMethods[next] != "" || next == "import_into" || imports(next) || pragmas[before] && strings.HasPrefix(next, "$")
	case r.tokIs(k, lexer.Variable):
		return holdsHints(t) && !readsHints(r, k)
	case r.tokIs(k, lexer.Quote):
		return importMethods[byCan(r, k)] != "" && r.text(k-4) != "Exporter" ||
			before == "eval" || r.text(k-2) == "eval" || runsCode(t)
	case !r.tokIs(k, lexer.Word) || before == "->" || next == "=>":
		return false
	case t == "import" || t == "unimport":
		return before != "sub" && before != "*" && !(before == "{" && next == "}") && !(before == "&" && r.text(k-2) == `\`)
	case imports(t):
		return next == "(" || before == "&" && r.text(k-2) != `\`
	case t == "goto":
		return r.tokIs(k+1, lexer.Variable) || next == "&" && !r.tokIs(k+2, lexer.Word) || r.text(k+2) == "->"
	}
	return strings.HasSuffix(t, "export_lexically") || computedEval(r, k)
}

// holdsHints is whether text t names $^H, %^H or ${^WARNING_BITS}.
func holdsHints(t string) bool {
	return strings.Contains(t, "^H") || strings.Contains(t, "^WARNING_BITS")
}

// onlySetsHints is whether tokens from to to are an assignment to $^H, %^H or ${^WARNING_BITS}, or to an element of
// it, of variables, numbers and `~`, `|`, `^` and `+`: `$^H |= $integer::hint_bits`, `$^H{sort} //= 0`. It calls
// nothing, runs no string and assigns nothing else, so it brings no name.
func onlySetsHints(r *forestReader, from, to int) bool {
	if !r.tokIs(from, lexer.Variable) || !holdsHints(r.text(from)) {
		return false
	}
	at := from + 1
	if r.text(at) == "{" {
		if at = closer(r, at) + 1; at != from+4 || !r.tokIs(from+2, lexer.Word) {
			return false
		}
	}
	if !strings.HasSuffix(r.text(at), "=") {
		return false
	}
	for k := at + 1; k < to; k++ {
		if !r.tokIs(k, lexer.Variable) && !r.tokIs(k, lexer.Number) && !slices.Contains([]string{"~", "|", "^", "+", ";"}, r.text(k)) {
			return false
		}
	}
	return true
}

// readsHints is whether the hint variable at token k, or the one element of it named there, is only read: `$^H & BITS`,
// `= $^H;` or `if ($^H{KEY})`. Any other use may write it: a sub changes what it is given through @_.
func readsHints(r *forestReader, k int) bool {
	before, end := r.text(k-1), k+1
	if r.text(end) == "{" {
		end = closer(r, end) + 1
	}
	switch r.text(end) {
	case "&":
		return slices.Contains([]string{"(", "=", "{", "return", "if", "unless"}, before)
	case ";", "}":
		return before == "="
	case ")":
		return before == "(" && slices.Contains([]string{"if", "unless", "elsif"}, r.text(k-2))
	}
	return false
}

// version is the truth of tokens from to to where they are a test `$] OP NUMBER`, in parentheses or not, on the
// resolved perl: "true", "false", or "" for any other condition and where no perl is resolved.
func (tg *tagger) version(from, to int) string {
	return versionTruth(item{toks: trimmed(tg.st.sr.r.toks(from, to))}, tg.st.version)
}

// chosen is list with each `$] OP NUMBER ? A : B` in it replaced by the operand the resolved perl's `$]` chooses.
func (tg *tagger) chosen(list []item) []item {
	var out []item
	for _, it := range list {
		ask, colon := -1, -1
		for k, depth := 0, 0; k < len(it.toks); k++ {
			switch t := it.toks[k]; {
			case t.kind == lexer.Operator && (t.text == "(" || t.text == "[" || t.text == "{"):
				depth++
			case t.kind == lexer.CloseBracket:
				depth--
			case depth == 0 && t.text == "?" && ask < 0:
				ask = k
			case depth == 0 && t.text == ":" && colon < 0:
				colon = k
			}
		}
		truth := ""
		if ask > 0 && colon > ask {
			truth = versionTruth(item{toks: trimmed(it.toks[:ask])}, tg.st.version)
		}
		switch truth {
		case "true":
			out = append(out, items(it.toks[ask+1:colon])...)
		case "false":
			out = append(out, items(it.toks[colon+1:])...)
		default:
			out = append(out, it)
		}
	}
	return out
}

// call tags the import call e, or a gap for why it is not read, in ctx: topic is the word `$_` stands for in its list,
// "" for none.
func (tg *tagger) call(ctx context, line string, maybe bool, e *effect, why, topic string) {
	if why != "" {
		tg.gap(ctx, why)
		return
	}
	c := call{class: strings.TrimPrefix(e.class, "::"), method: e.method, list: tg.chosen(e.list), listGiven: e.listGiven}
	for i, it := range c.list {
		if topic != "" && len(it.toks) == 1 && it.toks[0].text == "$_" {
			c.list[i] = item{kind: str, str: topic}
		}
	}
	if len(c.list) == 0 && len(e.list) > 0 {
		c.list = []item{{kind: paren}}
	}
	_, literal := flagNames(c.list, true)
	c.args = !literal
	tg.record(ctx, line, maybe, c)
}

// words are the literal words of the list over tokens from to to, in parentheses or not, nil where one is computed or
// there is none.
func (tg *tagger) words(from, to int) []string {
	names, ok := flagNames(items(tg.st.sr.r.toks(from, to)), true)
	if !ok || len(names) == 0 {
		return nil
	}
	return names
}

// trimmed is ts less the parentheses around the whole of it.
func trimmed(ts []tok) []tok {
	for len(ts) > 2 && ts[0].text == "(" && ts[len(ts)-1].text == ")" && matched(ts) {
		ts = ts[1 : len(ts)-1]
	}
	return ts
}

// wants reads the condition of a `return unless` over tokens from to to, `@args` or `my @args = @_`, on an array of the
// import's arguments: how many elements a use list needs to go on. ok is false for any other.
func (tg *tagger) wants(from, to int) (int, bool) {
	r := tg.st.sr.r
	v, ok := tg.taken[r.text(to-1)]
	switch {
	case ok && to-from == 1:
		return v.least(), true
	case ok && to-from == 4 && r.text(from) == "my" && strings.HasPrefix(r.text(from+1), "@") && r.text(from+2) == "=":
		tg.taken[r.text(from+1)] = v
		return v.least(), true
	}
	return 0, false
}

// assigns is whether op is an assignment operator, or a ++ or --.
func assigns(op string) bool {
	switch op {
	case "==", "<=", ">=", "!=", "=>":
		return false
	}
	return op == "++" || op == "--" || strings.HasSuffix(op, "=")
}

// settled is the token after a statement's `CLASS` in `CLASS->method`, where the name is the class's: `CLASS::`, or one
// the file loads by a use and that no sub before it is known to have. On 5.42.0 `Foo::Bar->import` calls a sub Foo::Bar
// declared before it, and is Foo::Bar's import where the sub comes after. It is from for any other statement.
func (tg *tagger) settled(from, to int) int {
	r := tg.st.sr.r
	class := r.text(from)
	if from+2 < to && r.tokIs(from, lexer.Word) && r.text(from+1) == "->" && (strings.HasSuffix(class, "::") ||
		!tg.isSub(class, from) && slices.ContainsFunc(tg.st.f.uses, func(u use) bool { return u.module == class })) {
		return from + 1
	}
	return from
}

// isSub is whether a sub of name is declared before token k, by the file or what it loads, or a glob assignment in the
// file may define it: `name->method` then calls it.
func (tg *tagger) isSub(name string, k int) bool {
	at := tg.st.sr.r.tok(k).Start
	if _, globs := tg.st.hintSubs(); len(globs[qualified(tg.module, name)]) > 0 {
		return true
	}
	name = qualified(tg.module, name)
	named := func(d Decl) bool { return d.Pos <= at && qualified(d.Package, d.Name) == name }
	return slices.ContainsFunc(tg.st.subs, func(s fileSub) bool { return s.at < at && s.name == name }) ||
		slices.ContainsFunc(tg.st.sc.defined, named) || slices.ContainsFunc(tg.st.sc.decls, named)
}

// unreadBefore is why what the file loads or runs before token k may declare names the loader has not read, "" where it
// is read whole. Hints alone unread declare none.
func (tg *tagger) unreadBefore(k int) string {
	at := tg.st.sr.r.tok(k).Start
	for _, u := range tg.st.sc.unread {
		if u.Pos <= at && u.Name == "" && !u.Hints {
			return u.Module + ": " + u.Reason
		}
	}
	return ""
}

// ambiguous is whether the subtree under node n reads more than one way, from token from on.
func ambiguous(fo *forest.Forest, n int32, from int) bool {
	seen := map[int32]bool{}
	work := []int32{n}
	for len(work) > 0 {
		m := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[m] || int(fo.Nodes[m].To) <= from {
			continue
		}
		seen[m] = true
		if x := fo.Nodes[m].Alt; x != 0 && fo.Alts[x].Next != 0 {
			return true
		}
		for x := fo.Nodes[m].Alt; x != 0; x = fo.Alts[x].Next {
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 {
					work = append(work, k)
				}
			}
		}
	}
	return false
}

// when is which use lists reach a point ctx encloses.
func (tg *tagger) when(ctx context) when {
	return when{flag: ctx.flag, over: ctx.over, need: tg.need, bars: slices.Clip(tg.bars)}
}

// record tags one import call in ctx, or a gap where ctx does not decide it.
func (tg *tagger) record(ctx context, line string, maybe bool, c call) {
	if why := tg.may(ctx, line); why != "" {
		tg.gap(ctx, why)
		return
	}
	c.when, c.maybe, c.loop = tg.when(ctx), maybe, ctx.loop
	tg.t.calls = append(tg.t.calls, c)
}

// cond reads an if or unless statement starting at token from: in a chain of tests `if ($flag eq 'FLAG')`, $flag the
// variable of a loop over the arguments, each branch runs for the elements that are its FLAG. The branch of any other
// test, and those after it, are not decided.
func (tg *tagger) cond(stmts []int32, from int, ctx context, line string) {
	r := tg.st.sr.r
	flags := map[string]bool{} // those the chain has tested, nil once a test is not of a flag
	for k := from; ; {
		word, open := r.text(k), k+1
		if k > from && word != "elsif" && word != "else" {
			return
		}
		v, flag := "", ""
		if word != "else" {
			shut := closer(r, k+1)
			if v, flag = flagTest(r, k+2); flag == "" || word == "unless" || shut != k+5 {
				if v, flag = "", ""; shut != k+3 {
					tg.spoil(k+2, shut)
				}
				tg.scan(k+2, shut, ctx, line)
			}
			open = shut + 1
		}
		in := ctx
		switch {
		case flag != "" && v == tg.argVar && ctx.flag == "" && ctx.why == "" && flags != nil && !flags[flag]:
			in.flag = flag
			flags[flag] = true
		case flag != "" && v != tg.argVar:
			in.why = "a hint call under the test at line " + line + ", not over the import's arguments"
			flags = nil
		default:
			in.why = "a hint call under the condition at line " + line + ", which the loader does not decide"
			flags = nil
		}
		shut := closer(r, open)
		var inside []int32
		for _, m := range stmts {
			if at := int(r.f.Nodes[m].From); open < at && at < shut {
				inside = append(inside, m)
			}
		}
		tg.scoped(func() { tg.block(inside, in) })
		k = shut + 1
	}
}

// closer is the token closing the bracket token open opens, the stream's end where none does.
func closer(r *forestReader, open int) int {
	depth := 0
	for k := open; k < len(r.s.Tokens); k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(r.s.Tokens)
}

// flagTest is the variable and string of a condition `$var eq 'FLAG'` or `'FLAG' eq $var` at tokens k to k+2, "" for
// any other.
func flagTest(r *forestReader, k int) (v, flag string) {
	at := k + 2
	if r.tokIs(k, lexer.Quote) {
		k, at = at, k
	}
	if r.text(min(k, at)+1) != "eq" || !r.tokIs(k, lexer.Variable) || !r.tokIs(at, lexer.Quote) {
		return "", ""
	}
	if it := items(r.toks(at, at+1))[0]; it.kind == str && plain(it) {
		return r.text(k), it.str
	}
	return "", ""
}

// helper is the qualified name of the module's own sub a statement over tokens from to to calls, `name(...)`,
// `&name(...)` or `__PACKAGE__->name(...)`, and the token its arguments start at; "" for none.
func (tg *tagger) helper(from, to int) (name string, args int) {
	r := tg.st.sr.r
	switch {
	case r.text(from) == "&" && r.tokIs(from+1, lexer.Word):
		name, args = r.text(from+1), from+2
	case (r.text(from) == "__PACKAGE__" || r.text(from) == tg.module) && r.text(from+1) == "->" && r.tokIs(from+2, lexer.Word):
		name, args = r.text(from+2), from+3
	case r.tokIs(from, lexer.Word) && (r.text(from+1) == "(" || from+1 >= to):
		name, args = r.text(from), from+1
	default:
		return "", 0
	}
	if args < to && (r.text(args) != "(" || closer(r, args) != to-1) {
		return "", 0
	}
	if name = qualified(tg.module, name); tg.st.lastSub(name) < 0 {
		return "", 0
	}
	return name, args
}

// experimental542 is what experimental.pm 0.035's import reads of perl 5.42.0: the experimental:: warning categories
// in %warnings::Offsets (warnings) and %warnings::NoOp (noop), the features in %feature::feature, the names it knows
// (%min_version), those removed by 5.42.0 (%removed_in_version) and %additional's pairs.
var experimental542 = struct {
	warnings, noop, features, known, removed map[string]bool
	additional                               map[string][]string
}{
	warnings: wordSet(`args_array_with_signatures builtin class declared_refs defer extra_paired_delimiters keyword_all
		keyword_any private_use re_strict refaliasing regex_sets try uniprop_wildcards vlb`),
	noop: wordSet(`alpha_assertions bitwise const_attr for_list isa lexical_subs postderef script_run signatures smartmatch`),
	features: wordSet(`apostrophe_as_package_separator bareword_filehandles bitwise class current_sub declared_refs defer
		evalbytes extra_paired_delimiters fc indirect isa keyword_all keyword_any module_true multidimensional postderef_qq
		refaliasing say signatures smartmatch state switch try unicode_eval unicode_strings`),
	known: wordSet(`args_array_with_signatures array_base autoderef bitwise builtin const_attr current_sub declared_refs
		defer evalbytes extra_paired_delimiters fc for_list isa lexical_topic lexical_subs postderef postderef_qq refaliasing
		regex_sets say smartmatch signatures state switch try unicode_eval unicode_strings win32_perlio`),
	removed:    wordSet(`array_base autoderef lexical_topic win32_perlio`),
	additional: map[string][]string{"postderef": {"postderef_qq"}, "switch": {"smartmatch"}, "declared_refs": {"refaliasing"}},
}

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// experimental applies `use experimental LIST` or `no experimental LIST` on perl 5.42.0 to the scope at u.
func (s *session) experimental(sc *fileScope, u use) {
	if len(u.list) == 0 || isEmptyList(u.list, u.listGiven) {
		return
	}
	names, literal := literalNames(u.list)
	hs, gaps := experimentalHints(names, literal, u.no)
	s.apply(sc, u, hs, gaps, true) // it declares no name
}

// experimentalHints are the hints experimental.pm 0.035's import, or its unimport (no), sets on perl 5.42.0 given
// names, as its _enable and _disable do: a name it croaks on is a gap, and the hints before it stand.
func experimentalHints(names []string, literal, no bool) (hs []Hint, gaps []unreadHint) {
	if !literal {
		return nil, []unreadHint{{why: "experimental's list is computed"}}
	}
	x := experimental542
	hint := func(pragma string, on bool, arg string) {
		hs = append(hs, Hint{Hint: tpm.Hint{Pragma: pragma, On: on, Args: []string{arg}}})
	}
	var apply func(name string) bool
	apply = func(name string) bool {
		switch {
		case x.warnings[name]:
			hint("warnings", no, "experimental::"+name)
			if x.features[name] {
				hint("feature", !no, name)
			}
		case x.features[name]:
			hint("feature", !no, name)
		case x.noop[name] && !no:
		case no:
			// _disable carps at a name it does not know and goes on
			return true
		case !x.known[name]:
			gaps = append(gaps, unreadHint{why: "experimental croaks: Can't enable unknown feature " + name})
			return false
		case x.removed[name]:
			gaps = append(gaps, unreadHint{why: "experimental croaks: experimental feature " + name + " has been removed from perl"})
			return false
		default:
			return true
		}
		for _, more := range x.additional[name] {
			if !apply(more) {
				return false
			}
		}
		return true
	}
	for _, name := range names {
		if !apply(name) {
			break
		}
	}
	return hs, gaps
}
