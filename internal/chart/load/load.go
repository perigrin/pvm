// ABOUTME: The chart's loader: a file's use statements resolved to the declarations they import, each at its position.
// ABOUTME: Modules come from an embedded .tpm or their source parsed by the chart; what is not read is unread, never guessed.

// Package load resolves a file's `use` statements to what they import (M1a §5.4): from a module's embedded `.tpm`
// where one exists, otherwise from its source parsed by the chart. The forest never
// loads a module (§5.5); its caller puts the result in scope. A module is read at most once per Load, and nothing
// outlives the call but what a ModuleCache holds.
package load

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// Decl is one name a `use` declares in its caller: its prototype in parentheses ("" for none) where PrototypeKnown,
// the typed signatures a `.tpm` gives it, the byte where the statement bringing it in ends and the package in force
// there. Lexical marks a `use builtin` import, in scope whatever package follows. MaybeSignature is whether the
// prototype may be a signature instead, as MayBeSignature says: the parse reads it as a prototype all the same.
type Decl struct {
	Name           string
	Prototype      string
	PrototypeKnown bool
	MaybeSignature bool
	Signatures     []types.Signature
	Lexical        bool
	Module         string
	Pos            int
	Package        string
	// Replaces is whether it takes the place of a builtin of its name, as one perl marks imported does (GvIMPORTED_CV),
	// or of a sub the file declares.
	Replaces bool
	// weak is whether it takes a builtin's place only where CORE::GLOBAL has no sub for it: a lock perl does not mark
	// imported (toke.c, "any sub overrides weak keyword").
	weak bool

	// after is, of one a loaded module defines, how many declarations its scope held before it (fileScope.defines)
	after int
}

// Overrides is whether d, a sub a builtin's name names in d's package, is what the name calls there: perl marks it
// imported, or it may, its prototype not being read, or it is lexical. Any other leaves the name to the sub in
// CORE::GLOBAL, else to the builtin, or for lock to d.
func (d Decl) Overrides() bool { return d.Replaces && !d.weak || !d.PrototypeKnown || d.Lexical }

// Unread is an import whose exports or hints were not read, so a word after Pos cannot be known: the module, the name
// where one name's prototype alone is unknown ("" for the whole import, or a hint call it may make), the position and
// package, and why. Hints is whether only hints are unread, the names being all known: the module's `.tpm` declares
// them, it is feature or experimental, which bring none, or what is not read is an assignment to $^H, `use integer`. Any
// other hint gap in a module read from its source is not one, since what is not read there may bring a name too, as an
// unread export_lexically does. Conditional is whether perl may not run the import at all, a `use if` whose condition is
// not known true. What is unread is taken as absent. Anywhere is whether code itself is unread, which may define subs in
// any package, and Around the package around the BEGIN block it stands in, which it counts for too (In), "" for a choice
// between subs, whose package is known.
type Unread struct {
	Module, Name string
	Pos          int
	Package      string
	Reason       string
	Hints        bool
	Conditional  bool
	Anywhere     bool
	Around       string
	// Supplied is whether the file is read only as if the import brought this: the word or the feature at Pos.
	Supplied bool
	// Packages is whether every sub the import brings is known, and only what packages there are after it is not.
	Packages bool
}

// In is whether what is unread may bring a sub into package pkg.
func (u Unread) In(pkg string) bool { return u.Anywhere || u.Package == pkg || u.Around == pkg }

// Operator is an infix operator a `.tpm` brings into scope at Pos, with its level in the chart's order, placed among
// CORE.tpm's and those already in scope by tpm.LibraryLevels; or, where Off, one a `no` naming its module switches off
// from Pos, with no level (perigrin, K12: "`no` is a positional off").
type Operator struct {
	tpm.Operator
	Module  string
	Pos     int
	Package string
	Level   grammar.LibraryLevel
	Off     bool
}

// Refusal is a module the loader refused while loading, and why (M1a §3).
type Refusal struct{ Module, Reason string }

// Result is what one Load found: the file's declarations, hints, operators and unread imports in statement order, every
// module read (in the order first read), every module refused and every BEGIN block of the file skipped. Defined are
// the subs each module defines, in any package, by qualified name, from the use that first loads it (§5.2a). Errors are
// the compile errors its statements give, in file order, and Error the first, the one perl stops at, nil for none. The
// rest of the file is read past each, as past any import that is not followed.
type Result struct {
	Decls     []Decl
	Defined   []Decl
	Hints     []Hint
	Operators []Operator
	Unread    []Unread
	Loaded    []string
	// Globs are those that the source of a module in Loaded assigns to by name, in a sub of it too, whether it runs or not.
	// One by a name that is worked out makes the module's facts Dynamic instead.
	Globs   []string
	Refused []Refusal
	Skipped []Skipped
	Error   *CompileError
	Errors  []*CompileError
	// Withheld are the modules and files not found at the file's statements that are no error since perl may find them,
	// with why, in file order.
	Withheld []Unread
	// Opened is the end of the file's statement that led to the first load of a module from its .tpm, directly or
	// through other modules, from which every package is open; 0 for none.
	Opened int
	// File is the file as the loader read it: the build of its decided path, every branch point decided in compile
	// order. Its forest is not resolved, so it holds readings Scope rules out, and stands for some files perl refuses:
	// a reader of the program calls Parse, or Resolved. The loader's own reading of the statements in it is safe, since
	// resolve only drops readings: a statement not in every reading is a gap, and a module's facts are read once it is
	// resolved.
	File *File
	// decisions are the fix-up's at the file's branch points, in byte order.
	decisions []forest.Decision
	// words are the subs a second attempt took an import not read to have declared (supply), which no reader of Decls sees
	words []forest.Import
	// filters are the ends of the file's statements that run a string or a call the loader does not follow and name a
	// module that is a source filter or compute one's name (namesFilter).
	filters []int
	// inc is @INC as the file leaves it, as far as it is known.
	inc INC
}

// MayFilter is whether u may install a source filter, for a reason there is to name: it does, its module is not found
// or computed, it runs code that names or computes a filter, or a module that is loaded brings what installs one.
func (r *Result) MayFilter(u Unread) bool {
	return u.Filter() || u.Missing() != "" || u.Module == "if" || slices.Contains(r.filters, u.Pos) || slices.Contains(r.Loaded, "Filter::Util::Call")
}

// CompileError is perl's compile error at a `use` whose module it cannot locate, or whose version a pragma's $VERSION
// falls short of: the module, the line and byte the statement ends at, and perl 5.42.0's message before its " at FILE
// line N." (and the "BEGIN failed" line after it).
type CompileError struct {
	Module    string
	Line, Pos int
	Message   string
}

// INC is the @INC an invocation gives perl before the file adds to it: -I as passed (Include), PERL5LIB's entries and
// the resolved perl's default, in that order. Known is whether a perl was resolved, so that these are the whole of it,
// and Version is that perl's `$]` ("5.042000"), "" where none is. A relative entry resolves against Cwd, the
// invocation's working directory ("" where it is not known: this process's then stands for it, and a `./` or `../` file
// not found from there is no error).
type INC struct {
	Include, PERL5LIB, Default []string
	Known                      bool
	Version                    string
	Cwd                        string
}

// FeatureGated is whether word is a keyword only where a feature is on, so that unread hints may make it a sub's name.
func FeatureGated(word string) bool { return forest.FeatureGated(word) }

// FeatureOf is the feature a word needs, "" for one that needs none.
func FeatureOf(word string) string { return gatedBy[word] }

// Load builds src's forest and resolves its `use` statements and BEGIN blocks, read from it, with dirs as -I and no
// perl resolved: Build(src).Load(dirs...).
func Load(src []byte, dirs ...string) *Result {
	return Build(src).Load(dirs...)
}

// LoadINC is Load on the invocation's @INC: Build(src).LoadINC(inc).
func LoadINC(src []byte, inc INC) *Result {
	return Build(src).LoadINC(inc)
}

// ModuleFacts are what the loader reads of one module, by name, on the invocation's @INC and working directory (inc):
// from its `.tpm` or its source. ok is false when the module was not read, and reason says why. A `.pl` name is a file
// found as a `require` finds it.
func ModuleFacts(module string, inc INC) (f *Facts, reason string, ok bool) {
	return (*ModuleCache)(nil).ModuleFacts(module, inc)
}

// HasModule is whether @INC, as the file leaves it, has the module that name says. Where not all of @INC is known, one
// that is declared counts too.
// shortcut: a folder that is worked out, or that the file adds as it runs, is not looked in; follow it when a program needs it.
func (r *Result) HasModule(name string) bool {
	_, declared := declarations.DeclarationFile(name)
	_, reason := newSession(r.inc, nil).find(name)
	return reason != notFound || declared && !r.inc.Known
}

// session is one Load: the modules read so far and those still being read.
type session struct {
	inc INC
	// front and back are @INC as the files compiled so far have left it, in perl's order: front from its first entry,
	// back the entries pushed after the resolved perl's default, which lies between them unread where no perl is
	// resolved. whole is whether nothing of @INC lies between them unread.
	front, back []string
	whole       bool
	// partial is the last thing that may have changed @INC, "" where the whole of it is known.
	partial string
	// ownEdit is whether partial is an @INC edit of the top-level file, which stands over what a module may have done:
	// it is what a reader of the file can settle.
	ownEdit bool
	// cwd is the working directory as compile-time chdirs have left it ("" for this process's), and cwdUnknown why a
	// chdir the loader cannot compute has left it unknown, "" where none has.
	cwd, cwdUnknown string
	// written are the modules a BEGIN block put in %INC, by name, with the statements of the file that did.
	written map[string]*statements
	// nested counts the modules now compiling, so that a use is the top-level file's where it is 0.
	nested int
	// top is the end of the top-level file's statement now being resolved, which a module it leads to loads under
	top int
	// pragmas are the quiet pragmas loaded so far, whose subs (pragmaSubs) perl defines once, at the first load
	pragmas map[string]bool
	// asked is what the files now being read have asked, in order
	asked []ask
	// afresh is whether each module that has not run is read again at every load, for the test of ask's rule
	afresh bool
	// again counts the readings again of this load, up to maxAgain
	again int
	// open are the scopes of the files compiled or run so far
	open []*fileScope
	// deaths counts what may have made perl die loading a file
	deaths int
	decl   func(module string) ([]byte, bool)
	tab    *grammar.Tables
	tabErr error
	core   []tpm.Operator
	coreOK bool
	read   map[string]*entry
	res    *Result
	// cache is what the modules' readings are taken from and kept in, nil for none
	cache *ModuleCache
	// stop is asked as the load goes on, nil for one that nothing stops
	stop *lex.Stop
	// behind is the session that reads the sources behind .tpm files with no :hint, nil until one is asked for, and
	// sourced what it has read of them, by module.
	behind  *session
	sourced map[string]sourceHints
	// hintsKey is what it has been asked of them, unread reads each whose answer the cache held, and looks is what it
	// found at each path it looked at, the sum of a source or why it read none, nil where that is not noted
	hintsKey string
	unread   []heldSource
	looks    map[string]string
	// shown is whether a source it was asked of shows a hint
	shown bool
}

// entry is one module: its facts once read (nil if not), why not, and, while it compiles, the file and the first
// token of the `use` statement or BEGIN block in it now being resolved.
type entry struct {
	facts     *Facts
	reason    string
	compiling *running
	at        int
	// scope is what the module's own use statements and BEGIN blocks brought in, under which the chart parsed it.
	scope *fileScope
	// defined is what the files its BEGIN blocks require defined, which are the module's own.
	defined []Decl
	// beginUnread is whether one of its BEGIN blocks was skipped or left what it required unread.
	beginUnread bool
	// loaded is whether a use has located it, so that its top level's hint calls have reached a scope.
	loaded bool
	// ran is whether its body has run, so that what it defines has reached a scope (Facts.Subs).
	ran bool
	// version is the literal $VERSION its source assigns, "" for none read.
	version string
	// mayDie is whether loading it may die, by code of its own or of a module it loads
	mayDie bool
	// asked is what reading it asked of other modules.
	asked []ask
}

// ask is what a file being read asked of a module it names, and the answer. The rule for what one read leaves for a later
// load: reading a module runs nothing, so every mark it made is taken back when it ends, and made again only where the
// module itself runs (ranToo); and what was read is used again only while everything asked for it has the answer it had,
// and is otherwise read again (stale). So a module read inside an eval that may die, inside a circle or by an autouse that
// only wants a prototype is later as if it had not been read.
// shortcut: @INC, the working directory and %INC as a dropped read left them are not taken back; upgrade if a corpus
// file edits one in a module whose load may fail.
type ask struct {
	what   question
	module string
	was    runState
	// loads is whether the module is loaded, and tags whether its top level's hint calls had then reached a scope
	loads, tags bool
}

// question is what an ask asks about.
type question int

const (
	aModule question = iota // whether the module has run
	aPragma                 // whether the pragma has
	aHold                   // whether something unread may have loaded the module
)

// runState is what perl has done with a module: nothing yet, begun to compile it, begun and run code of it on the way
// (ranBefore), which leaves a use that re-enters it unread, or run it.
type runState int

const (
	notRun runState = iota
	compiling
	compilingRan
	hasRun
)

// answer is what q asks, now.
func (s *session) answer(q ask) runState {
	e := s.read[q.module]
	switch {
	case q.what == aPragma && s.pragmas[q.module], q.what == aHold && s.mayHold(q.module):
		return hasRun
	case q.what != aModule:
	case s.written[q.module] != nil || e != nil && e.ran:
		return hasRun
	case e != nil && e.compiling != nil && e.compiling.ranBefore(e.at) != "":
		return compilingRan
	case e != nil && e.compiling != nil:
		return compiling
	}
	return notRun
}

// ask answers what a file being read asks, and records it.
func (s *session) ask(q ask) runState {
	q.was = s.answer(q)
	s.asked = append(s.asked, q)
	return q.was
}

// stale is whether something asked while e was read has another answer now.
func (s *session) stale(e *entry) bool {
	return slices.ContainsFunc(e.asked, func(q ask) bool { return s.answer(q) != q.was })
}

// askedBy is asked less what module name asks of itself, once for each question: its first answer, as the later ones
// follow from what name itself loads, and whether name loads it.
func askedBy(name string, asked []ask) (out []ask) {
	at := map[ask]int{}
	for _, q := range asked {
		key := ask{what: q.what, module: q.module}
		if i, ok := at[key]; ok {
			out[i].loads = out[i].loads || q.loads
		} else if q.module != name {
			at[key] = len(out)
			out = append(out, q)
		}
	}
	return out
}

// consult adds what was asked while e was read to what the file being read asked, whether or not e is then loaded.
func (s *session) consult(e *entry) {
	for _, q := range e.asked {
		q.loads = false
		s.asked = append(s.asked, q)
	}
}

// ranToo marks what e loads as loaded, now that e has run.
func (s *session) ranToo(e *entry) {
	s.asked = append(s.asked, e.asked...)
	s.mark(e.asked, true)
}

// mark makes, or takes back, the marks of the first loads among asked.
func (s *session) mark(asked []ask, ran bool) {
	for i, q := range asked {
		if !q.loads || q.was != notRun {
			continue
		}
		e := s.read[q.module]
		switch {
		case q.what == aPragma:
			s.pragmas[q.module] = ran
		case e == nil:
		case ran:
			e.ran, e.loaded = true, e.loaded || q.tags
		default:
			asked[i].tags = e.loaded
			e.ran, e.loaded = false, false
		}
	}
}

func newSession(inc INC, decl func(string) ([]byte, bool)) *session {
	s := &session{inc: inc, decl: decl, read: map[string]*entry{}, written: map[string]*statements{}, res: &Result{}, pragmas: map[string]bool{},
		front: slices.Concat(inc.Include, inc.PERL5LIB, inc.Default), whole: inc.Known, cwd: inc.Cwd}
	return s
}

// path is @INC as perl searches it now, its entries the loader knows in perl's order: what the files put at the front,
// then -I, PERL5LIB and the default, then what they pushed.
func (s *session) path() []string {
	return slices.Concat(s.front, s.back)
}

// load is Load's work in this session: src built and loaded as the top-level file.
func (s *session) load(src []byte) *Result {
	tab, err := s.tables()
	if err != nil {
		return s.res
	}
	return s.loadFile(buildFile(tab, src, s.stop))
}

// tables are perly's tables as embedded at build, loaded once per process by recognize.Embedded.
func (s *session) tables() (*grammar.Tables, error) {
	if s.tab == nil && s.tabErr == nil {
		s.tab, s.tabErr = recognize.Embedded()
	}
	return s.tab, s.tabErr
}

// coreOperators are CORE.tpm's operators, relations and shape levels, as tpm.LibraryLevels places a library's among.
func (s *session) coreOperators() ([]tpm.Operator, error) {
	if !s.coreOK {
		src, ok := s.decl("CORE")
		if !ok {
			return nil, fmt.Errorf("CORE.tpm is not embedded")
		}
		f, err := tpm.DeclaredFacts(src)
		if err != nil {
			return nil, err
		}
		c := f.Packages["CORE"]
		if c == nil {
			return nil, fmt.Errorf("CORE.tpm declares no package CORE")
		}
		s.core, s.coreOK = slices.Concat(c.Operators, c.Relations, tpm.ShapeLevels(c)), true
	}
	return s.core, nil
}

// maxAgain is how many readings again one load makes: without a limit, n modules that each load all the others in evals
// that may die are read some n! times. It is counted over all modules, as their counts multiply. No load of
// perl 5.42.0's 764 library files makes any, and none of 2,972 corpus files (perl.git's t/ among them) more than 2, so 200
// is 100 times the most seen.
const maxAgain = 200

// cut makes e, stale and read no more, stand for a module not fully read: it defines what its last reading does and what
// each module it loads for certain does, those that were being compiled then too, prototype unknown where two of them
// differ, so that no error rests on a sub its last reading lacks or has otherwise. What only a module loaded in an eval
// that may die defines is left out, as below the limit: where perl dropped it, `h $z 1, 2` is a method call. A prototype
// they agree on stays known, the one thing an error may still rest on: all of them have run where this one has, and an
// unknown one refuses programs perl accepts (`f { 2; 3 }` where f is `(&)`). It may die, as one that was being compiled
// at its last reading may have.
// shortcut: that is said of e alone, where a module its last reading had from one it loads may have died too; upgrade if
// a corpus file reaches maxAgain.
func (s *session) cut(name string, e *entry) {
	facts := &Facts{}
	if e.facts != nil {
		*facts = *e.facts
	}
	facts.Subs = map[string]subDef{}
	reached := []*entry{e}
	for i := 0; i < len(reached); i++ {
		if m := reached[i]; m.facts != nil {
			for sub, d := range m.facts.Subs {
				if other, ok := facts.Subs[sub]; ok {
					d = other.and(d)
				}
				facts.Subs[sub] = d
			}
		}
		for _, q := range reached[i].asked {
			if m := s.read[q.module]; q.loads && m != nil && !slices.Contains(reached, m) {
				reached = append(reached, m)
			}
		}
	}
	facts.subGaps = []string{fmt.Sprintf("%s is not fully read: it and the modules it loads load each other in too many ways", name)}
	e.facts, e.mayDie = facts, true
}

// module is the module's entry, read on first ask, and again where it has not run and is stale: its `.tpm` first, then its
// source in each directory in order.
func (s *session) module(name string) *entry {
	s.stop.Ask()
	s.ask(ask{module: name})
	e, ok := s.read[name]
	switch {
	case !ok:
		e = &entry{}
		s.read[name] = e
	case e.ran || e.compiling != nil || !s.afresh && (s.again == maxAgain || !s.stale(e)):
		if !e.ran && e.compiling == nil && s.stale(e) {
			s.cut(name, e)
		}
		if !e.ran {
			s.consult(e)
			if e.mayDie {
				s.deaths++
			}
		}
		return e
	default:
		s.again++
		*e = entry{}
	}
	refused := func(reason string) *entry {
		e.reason = reason
		if r := (Refusal{name, reason}); !slices.Contains(s.res.Refused, r) {
			s.res.Refused = append(s.res.Refused, r)
		}
		s.unknown(name + " is not read: " + reason) // perl runs it all the same
		return e
	}
	found := func() {
		if !slices.Contains(s.res.Loaded, name) {
			s.res.Loaded = append(s.res.Loaded, name)
		}
	}
	if src, ok := s.decl(name); ok && !isRequiredPath(name) {
		found()
		if s.res.Opened == 0 {
			s.res.Opened = s.top
		}
		f, err := s.declared(src)
		if err != nil {
			return refused("what psc knows of " + name + " cannot be read")
		}
		e.facts = f
		e.facts.stashes = []string{lex.AnyStash} // it does not say which packages loading the module makes
	} else {
		src, reason := s.find(name)
		if src == nil {
			if reason != notFound {
				return refused(reason)
			}
			// perl records no failed require in %INC, so a later @INC is searched afresh
			delete(s.read, name)
			s.deaths++
			e.reason = reason
			return e
		}
		found()
		src, pos, bad := lex.Decode(src) // perl decodes a UTF-16 module as it does the file
		if bad >= 0 {
			return refused(fmt.Sprintf("the chart refuses %s: lex-unmapped at byte %d", name, bad))
		}
		s.nested++
		deaths, asked := s.deaths, len(s.asked)
		facts, reason := s.readSource(name, src, pos)
		e.asked = askedBy(name, s.asked[asked:])
		s.asked = s.asked[:asked]
		s.mark(e.asked, false)
		s.consult(e)
		// a BEGIN block not read may die before the subs after it compile
		e.mayDie = s.deaths > deaths || e.beginUnread
		s.nested--
		e.compiling = nil
		if facts == nil {
			return refused(reason)
		}
		e.facts = facts
	}
	if !isRequiredPath(name) {
		if xs, _ := s.find(name + ".xs"); xs != nil {
			e.facts.addXS(name, xsSubs(xs))
		}
	}
	return e
}

// notFound is the reason a module none of the directories holds is not read.
const notFound = "not found"

// missing is how a reason ends that rests on a module not found, which need not be the one the file names.
var missing = regexp.MustCompile(`([\w:./-]+?)(?:'s|'s import sets)?,? (?:which )?is not read: ` + notFound + `$`)

// Missing is the module or file no directory holds for which u is unread: its own, one that loads, or the source its
// .tpm leaves something to. "" is for none.
func (u Unread) Missing() string {
	if m := missing.FindStringSubmatch(u.Reason); m != nil {
		return m[1]
	}
	if strings.HasPrefix(u.Reason, notFound) || strings.HasSuffix(u.Reason, notFound) {
		return u.Module
	}
	return ""
}

// blockAt is how a reason starts that names a block of the file itself.
var blockAt = regexp.MustCompile(`^the (?:BEGIN block|class|attribute) at line \d+`)

// Cause names what was not read, and in a clause why, for a sentence to a user; Reason is the whole of it.
func (u Unread) Cause() string {
	block := blockAt.FindString(u.Reason)
	switch {
	case block != "" && slices.Contains([]string{"BEGIN", "class", "attribute"}, u.Module):
		return block + ", which psc cannot follow"
	case u.Missing() == u.Module:
		return u.Module + ", which is not found"
	case u.Missing() != "":
		return u.Module + ", which needs the missing " + u.Missing()
	case u.Module == "if":
		return "a `use if` that computes its module"
	case u.Conditional:
		return u.Module + ", which is loaded only on a condition psc cannot work out"
	}
	return u.Module + ", which psc cannot read in full"
}

// Filter is whether u installs a source filter, which rewrites the text after it.
func (u Unread) Filter() bool { return strings.Contains(u.Reason, filters) }

var atLine = regexp.MustCompile(` (?:at|that ends on) line \d+`)

// WithoutLine is a Cause or Causes without the line it names, which moves with the text.
func WithoutLine(cause string) string { return atLine.ReplaceAllString(cause, "") }

// Causes is the Cause of us, unread parts of one statement of src: both modules of a BEGIN block that loads two, and
// the block where there are more.
func Causes(us []Unread, src []byte) string {
	var causes []string
	for _, u := range us {
		if u.Module == "BEGIN" {
			return u.Cause()
		}
		if !slices.Contains(causes, u.Cause()) {
			causes = append(causes, u.Cause())
		}
	}
	switch len(causes) {
	case 1:
		return causes[0]
	case 2:
		a, whyA, _ := strings.Cut(causes[0], ", ")
		if b, whyB, _ := strings.Cut(causes[1], ", "); whyA == whyB {
			return a + " or " + b + ", " + whyB
		}
		return causes[0] + ", or " + causes[1]
	}
	return fmt.Sprintf("the BEGIN block that ends on line %d, which psc cannot follow", 1+strings.Count(string(src[:us[0].Pos]), "\n"))
}

// find is name's source, each @INC entry in order (a relative one against the
// invocation's working directory): a module `My::Mod` as `My/Mod.pm` and
// then `My-Mod/Mod.pm` (`My::Mod.xs` as `.xs`), a required `.pl` file joined as written, and one named by a path of its
// own (ownPath) where that says. A candidate ReadSource refuses, over its 16 MB cap or not a regular file, is passed
// over, and its error is the reason when no later candidate is found.
func (s *session) find(name string) ([]byte, string) {
	rels := []string{name}
	if !isRequiredPath(name) {
		ext := ".pm"
		if module, ok := strings.CutSuffix(name, ".xs"); ok {
			name, ext = module, ".xs"
		}
		parts := strings.Split(name, "::")
		rels = []string{filepath.Join(parts...) + ext, filepath.Join(strings.Join(parts, "-"), parts[len(parts)-1]+ext)}
	}
	reason := notFound
	if ownPath(name) {
		// perl reads it against its working directory, never through @INC
		if src, _, err := s.look(under(s.cwd, name)); err == nil {
			return src, ""
		}
		return nil, notFound
	}
	for _, dir := range s.path() {
		if s.cwd != "" && !filepath.IsAbs(dir) {
			dir = filepath.Join(s.cwd, dir)
		}
		for _, rel := range rels {
			src, there, err := s.look(under(dir, rel))
			if err != nil {
				if there && reason == notFound {
					reason = err.Error()
				}
				continue
			}
			return src, ""
		}
	}
	return nil, reason
}

// look is the source of the file at path, or the error of reading it; there is false where there is none.
func (s *session) look(path string) (src []byte, there bool, err error) {
	if _, err = os.Stat(path); err == nil {
		there = true
		src, err = ReadSource(path)
	}
	if s.looks != nil {
		if err != nil {
			s.looks[path] = err.Error()
		} else {
			sum := sha256.Sum256(src)
			s.looks[path] = string(sum[:])
		}
	}
	return src, there, err
}

// unchanged is whether each path looked at has what it had.
func unchanged(looks map[string]string) bool {
	now := &session{looks: map[string]string{}}
	for path, found := range looks {
		if now.look(path); now.looks[path] != found {
			return false
		}
	}
	return true
}

// tests notes that a read rests on a test of a file that no look tells the answer of, so that its answer is not held.
func (s *session) tests() {
	if s.looks != nil {
		s.looks[""] = "a file test" // where unchanged finds no file
	}
}

// under is path name from dir as perl joins them, not cleaned: the system finds a/../b.pl only where a is there.
func under(dir, name string) string {
	if dir == "" || filepath.IsAbs(name) {
		return name
	}
	return dir + "/" + name
}

// ownPath is whether perl reads a file name as it stands, and not through @INC: ./, ../ and absolute ones.
func ownPath(name string) bool { return dotPath(name) || filepath.IsAbs(name) }

// dotPath is whether a file name begins ./ or ../, which perl resolves against its working directory alone.
func dotPath(name string) bool {
	return strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../")
}

// isRequiredPath is whether a name is a required `.pl` file rather than a module, parse's rule.
func isRequiredPath(name string) bool { return strings.HasSuffix(name, ".pl") }

// natives are the pragmas the loader reads itself, located with no .pm found while the whole @INC is not known:
// strict, warnings and feature, which it detects natively (I-R11), lib, whose effect on @INC it reads, subs and autouse.
var natives = map[string]bool{"strict": true, "warnings": true, "feature": true, "lib": true, "subs": true, "autouse": true}

// locate is the entry a use finds for its module as perl 5.42.0 locates it: one a BEGIN block put in %INC, from the
// same file's package of that name, since perl then requires nothing; otherwise one read from its `.tpm` or found on
// @INC. A BEGIN block's `CLASS->import` requires nothing either, so a class not found is the package of that name in
// the file that imports it, where it has one. A native pragma is located while the whole @INC is not known. A module
// not located is a loader gap, and at the top-level file's use, with the whole @INC known, perl's Can't locate too (a
// native pragma's as well, as on 5.42.0 `BEGIN { @INC = () } use strict;`).
func (s *session) locate(u use) *entry {
	if st, ok := s.written[u.module]; ok {
		return &entry{facts: st.importFacts(u.module, u.end)}
	}
	e := s.module(u.module)
	switch {
	case e.facts != nil || e.compiling != nil || e.reason != notFound || natives[u.module] && (s.partial != "" || !s.whole):
		return e
	case u.importer != nil:
		if u.importer.hasPackage(u.module, u.end) {
			return &entry{facts: u.importer.importFacts(u.module, u.end)}
		}
	case s.nested == 0 && s.partial == "" && s.whole:
		// the whole of @INC is known: a resolved perl's, or one a list assigned to it has replaced
		path := strings.ReplaceAll(u.module, "::", "/")
		hint := ""
		if len(path) > 1 {
			// perl 5.42.0 gives no hint for a one-character name: `use Q;` against `use Ab;` and `use A::Q;`
			hint = " (you may need to install the " + u.module + " module)"
		}
		s.fail(u.module, u.end, fmt.Sprintf("Can't locate %s.pm in @INC%s %s", path, hint, s.checked()))
	}
	if s.nested == 0 && s.whole && s.partial != "" && !u.tried {
		s.withhold(u.module, u.end, notFound+", but perl may look elsewhere: "+s.partial)
	}
	if s.inc.Known && s.partial != "" {
		return &entry{reason: notFound + "; @INC is not known in full: " + s.partial}
	}
	return e
}

// fail records a compile error of the top-level file at a statement ending at pos.
func (s *session) fail(module string, pos int, message string) {
	s.res.Errors = append(s.res.Errors, &CompileError{Module: module, Pos: pos, Message: message})
	s.res.Error = s.res.Errors[0]
}

// withhold records a module or file not found at a statement of the top-level file ending at pos where perl may find it,
// and why.
func (s *session) withhold(module string, pos int, why string) {
	s.res.Withheld = append(s.res.Withheld, Unread{Module: module, Pos: pos, Reason: why})
}

// checked is perl 5.42.0's list of the @INC entries a Can't locate searched: `(@INC entries checked: /a /b)`, and
// `(@INC entries checked:)` for none.
func (s *session) checked() string {
	var b strings.Builder
	b.WriteString("(@INC entries checked:")
	for _, d := range s.path() {
		b.WriteString(" " + d)
	}
	return b.String() + ")"
}

// importFacts are packageFacts with the hint calls of the package's import, where it is declared before pos: perl
// 5.42.0 calls the import compiled by then.
func (st *statements) importFacts(pkg string, pos int) *Facts {
	if st.ended {
		pos = math.MaxInt
	}
	facts := st.packageFacts(pkg, pos)
	if slices.ContainsFunc(st.subs, func(sub fileSub) bool { return sub.name == pkg+"::import" && sub.at < pos }) {
		tagImport(st, pkg, st.sure(), facts)
	}
	if st.analysed {
		// the analysed file's forest is not narrowed as a module's is, so a hint call only some readings make is a
		// gap at the use, not a hint holding both readings
		for sub, t := range map[string]*tags{"import": &facts.tags, "unimport": &facts.untags} {
			for _, c := range t.calls {
				if c.maybe {
					t.gaps = append(t.gaps, gap{why: pkg + "'s " + sub + " calls " + c.class + "->" + c.method + " at a statement that reads more than one way", when: c.when})
				}
			}
			t.calls = slices.DeleteFunc(t.calls, func(c call) bool { return c.maybe })
		}
	}
	tagReach(st, pkg, facts)
	return facts
}

// unknown records why the whole @INC is no longer known: the last reason, or the last of the top-level file's own edits.
func (s *session) unknown(why string) {
	if !s.ownEdit {
		s.partial = why
	}
}

// edited is unknown for an @INC edit.
func (s *session) edited(why string) {
	if s.nested == 0 {
		s.partial, s.ownEdit = why, true
	}
	s.unknown(why)
}

// dirs are the entries of a `use lib` or an @INC edit's list, in the list's order. An entry not computed, or a code
// reference (an @INC hook, whose answer the loader does not read), leaves the whole @INC unknown.
func (s *session) dirs(list []item, where string) []string {
	var dirs []string
	for _, it := range flatten(list) {
		switch {
		case it.kind == qw:
			dirs = append(dirs, it.names...)
		case it.kind == str && !(it.toks[0].text[0] == '"' && strings.ContainsAny(it.str, "$@")):
			dirs = append(dirs, it.str)
		case len(it.toks) > 0 && (it.toks[0].text == "sub" || it.toks[0].text == `\` && len(it.toks) > 1 && strings.HasPrefix(it.toks[1].text, "&")):
			s.edited(where + ": a code reference, an @INC hook")
		default:
			s.edited(where + ": an entry is computed")
		}
	}
	return dirs
}

// unshift puts a `use lib` or `unshift @INC` list's entries at the front of @INC, in the list's order.
// shortcut: lib.pm's arch and version subdirectories and its removal of duplicates are not added; upgrade once a
// corpus file's module is found only through one.
func (s *session) unshift(list []item, where string) {
	s.front = append(s.dirs(list, where), s.front...)
}

// edit applies one compile-time @INC edit as perl applies it (effect kinds pushEffect, shiftEffect, popEffect,
// setIncEffect, noLibEffect): push at the end, shift and pop removing the first or last entry, a list assigned
// replacing it whole, `no lib` removing every entry equal to one listed. With no perl resolved, the default's entries
// lie unknown between front and back: an edit acts on them as perl's would, removing one it reaches, and a list
// assigned leaves none.
func (s *session) edit(kind effectKind, list []item, where string) {
	switch kind {
	case pushEffect:
		s.back = append(s.back, s.dirs(list, where)...)
	case setIncEffect:
		s.front, s.back, s.whole = s.dirs(list, where), nil, true
	case noLibEffect:
		gone := s.dirs(list, where)
		keep := func(d string) bool { return slices.Contains(gone, d) }
		s.front, s.back = slices.DeleteFunc(s.front, keep), slices.DeleteFunc(s.back, keep)
	case shiftEffect:
		switch {
		case len(s.front) > 0:
			s.front = s.front[1:]
		case s.whole && len(s.back) > 0:
			s.back = s.back[1:]
		}
	case popEffect:
		switch {
		case len(s.back) > 0:
			s.back = s.back[:len(s.back)-1]
		case s.whole && len(s.front) > 0:
			s.front = s.front[:len(s.front)-1]
		}
	}
}

// hasPackage is whether the file puts anything in package pkg before byte pos: a token in force there or a sub named
// in it.
func (st *statements) hasPackage(pkg string, pos int) bool {
	if st.f == nil {
		return false // a cached module's statement run again, which readsPath found names no package of its file
	}
	for k, p := range st.f.packages() {
		if p == pkg && st.f.toks[k].start < pos {
			return true
		}
	}
	return slices.ContainsFunc(st.subs, func(sub fileSub) bool { return sub.at < pos && strings.HasPrefix(sub.name, pkg+"::") })
}

// packageFacts are package pkg's facts in this file as perl 5.42.0 has compiled it by byte pos: the subs it declares
// before pos, its own import making it dynamic, and what its use statements before pos give it. Package pkg's export
// lists or @ISA mentioned in a BEGIN block before pos, by any means (`push @EXPORT` in pkg, `@pkg::EXPORT` from any
// package), a glob assigned there in pkg, or any glob named `*pkg::...` there (`*M::EXPORT`, `*M::import`), have run and are not read, so they leave the facts dynamic; one outside a
// BEGIN block has not run (on 5.42.0, `package M; use Exporter "import"; our @EXPORT = ("f"); sub f($)
// {1} package main; BEGIN{$INC{"M.pm"}=1} use M;` leaves main::f undefined), unless the file, a module, has ended.
// shortcut: an assignment in a sub's body inside a BEGIN block is taken as run, which makes a gap and never a wrong
// fact; upgrade if such a gap costs an oracle site.
func (st *statements) packageFacts(pkg string, pos int) *Facts {
	facts := &Facts{Protos: map[string]string{}}
	for _, sub := range st.subs {
		if name, ok := strings.CutPrefix(sub.name, pkg+"::"); ok && sub.at < pos && !strings.Contains(name, "::") {
			facts.Protos[name] = sub.proto
		}
	}
	for _, u := range st.f.uses {
		if u.pkg == pkg && u.end <= pos {
			useFacts(facts, u)
		}
	}
	toks := st.f.toks
	for k, p := range st.f.packages() {
		t := toks[k]
		if t.start >= pos || k+1 >= len(toks) || !st.ended && !st.inBegin(t.start) {
			continue
		}
		if t.kind == lexer.Variable && exportVar(t.text, p) == pkg ||
			t.text == "*" && (p == pkg && (toks[k+1].text == "{" || k+2 < len(toks) && toks[k+2].text == "=") ||
				toks[k+1].kind == lexer.Word && strings.HasPrefix(strings.ReplaceAll(toks[k+1].text, "'", "::"), pkg+"::")) {
			facts.Dynamic = true
		}
	}
	if _, ok := facts.Protos["import"]; ok {
		facts.Dynamic = true
	}
	return facts
}

// exportVar is the package whose export list or @ISA a variable token names, in any sigil (`@EXPORT`, `$EXPORT_TAGS`,
// `@M::ISA`), unqualified in the package in force (pkg); "" for any other variable.
func exportVar(text, pkg string) string {
	// perl 5.42.0's default apostrophe_as_package_separator reads `M'EXPORT` as M::EXPORT
	name := strings.ReplaceAll(strings.TrimLeft(text, "$@%"), "'", "::")
	if i := strings.LastIndex(name, "::"); i >= 0 {
		pkg, name = name[:i], name[i+2:]
		if pkg == "" {
			pkg = "main"
		}
	}
	switch name {
	case "EXPORT", "EXPORT_OK", "EXPORT_TAGS", "ISA":
		return pkg
	}
	return ""
}

// inBegin is whether byte b is inside one of the file's BEGIN blocks.
func (st *statements) inBegin(b int) bool {
	return slices.ContainsFunc(st.begins, func(blk beginBlock) bool { return st.f.toks[blk.at].start <= b && b < blk.end })
}

// startup are the subs perl 5.42.0 defines before a file's first statement outside builtin:: (which builtins
// holds), by qualified name, with their prototypes, "" for none (perigrin: "Keep the table (Recommended)"): every sub
// defined under `perl walk.pl`, walk.pl walking the stashes from main:: with prototype() and loading no module itself
// (pragmaSubs says how), less version's overload entries.
var startup = map[string]string{
	"DynaLoader::boot_DynaLoader":       ``,
	"Internals::SvREADONLY":             `(\[$%@];$)`,
	"Internals::SvREFCNT":               `(\[$%@];$)`,
	"Internals::V":                      ``,
	"Internals::hv_clear_placeholders":  `(\%)`,
	"Internals::stack_refcounted":       ``,
	"PerlIO::Layer::NoWarnings":         ``,
	"PerlIO::Layer::find":               ``,
	"PerlIO::get_layers":                `(*;@)`,
	"Regexp::DESTROY":                   `()`,
	"Tie::Hash::NamedCapture::CLEAR":    ``,
	"Tie::Hash::NamedCapture::DELETE":   ``,
	"Tie::Hash::NamedCapture::EXISTS":   ``,
	"Tie::Hash::NamedCapture::FETCH":    ``,
	"Tie::Hash::NamedCapture::FIRSTKEY": ``,
	"Tie::Hash::NamedCapture::NEXTKEY":  ``,
	"Tie::Hash::NamedCapture::SCALAR":   ``,
	"Tie::Hash::NamedCapture::STORE":    ``,
	"Tie::Hash::NamedCapture::TIEHASH":  ``,
	"Tie::Hash::NamedCapture::_tie_it":  ``,
	"Tie::Hash::NamedCapture::flags":    ``,
	"UNIVERSAL::DOES":                   ``,
	"UNIVERSAL::VERSION":                ``,
	"UNIVERSAL::can":                    ``,
	"UNIVERSAL::import":                 ``,
	"UNIVERSAL::isa":                    ``,
	"UNIVERSAL::unimport":               ``,
	"constant::_make_const":             `(\[$@])`,
	"mro::method_changed_in":            `($)`,
	"re::is_regexp":                     `($)`,
	"re::regexp_pattern":                `($)`,
	"re::regname":                       `(;$$)`,
	"re::regnames":                      `(;$)`,
	"re::regnames_count":                `()`,
	"utf8::decode":                      ``,
	"utf8::downgrade":                   ``,
	"utf8::encode":                      ``,
	"utf8::is_utf8":                     ``,
	"utf8::native_to_unicode":           ``,
	"utf8::unicode_to_native":           ``,
	"utf8::upgrade":                     ``,
	"utf8::valid":                       ``,
	"version::_VERSION":                 ``,
	"version::boolean":                  ``,
	"version::declare":                  ``,
	"version::from_tuple":               ``,
	"version::is_alpha":                 ``,
	"version::is_qv":                    ``,
	"version::new":                      ``,
	"version::noop":                     ``,
	"version::normal":                   ``,
	"version::numify":                   ``,
	"version::parse":                    ``,
	"version::qv":                       ``,
	"version::stringify":                ``,
	"version::to_decimal":               ``,
	"version::to_dotted_decimal":        ``,
	"version::tuple":                    ``,
	"version::vcmp":                     ``,
}

// Parse is forest.Parse of src, the file r loaded, under r's scope, with each loader gap resolve gives added to
// r.Unread at its statement's end, whether the chart accepts src or refuses it, so a consumer reads every loader gap
// from Unread (perigrin: "Refusal.Gaps + loader channel (Recommended)").
func (r *Result) Parse(tab *grammar.Tables, src []byte) (*forest.Forest, forest.Refusal) {
	f, ref := forest.Parse(tab, src, r.Scope())
	if f == nil {
		return r.retry(tab, src, ref, nil)
	}
	r.noteGaps(f.Gaps)
	return f, ref
}

// Retry is Parse of src, the file r loaded, with the embedded tables, for a caller that has had it refused at ref under
// r's scope, by forest.Parse: the forest with what an import not read may have brought, or nil where ref stands. An error
// stop gives, unless it is nil, ends it with that error, and r is then of no more use.
func (r *Result) Retry(src []byte, ref forest.Refusal, stop func() error) (f *forest.Forest, err error) {
	tab, err := recognize.Embedded()
	if err != nil {
		return nil, err
	}
	st := lex.NewStop(stop)
	defer st.Caught(&err)
	f, _ = r.retry(tab, src, ref, st)
	return f, nil
}

// retry is Parse from where forest.Parse has refused src at ref.
func (r *Result) retry(tab *grammar.Tables, src []byte, ref forest.Refusal, stop *lex.Stop) (*forest.Forest, forest.Refusal) {
	f, ref := r.supply(tab, src, ref, stop)
	if f != nil {
		r.noteGaps(f.Gaps)
	} else {
		r.noteGaps(ref.Gaps)
	}
	return f, ref
}

// noteGaps adds resolve's loader gaps to r.Unread.
func (r *Result) noteGaps(gaps []forest.Gap) {
	for _, g := range gaps {
		u := Unread{Name: g.Name, Pos: g.Pos, Reason: g.Name + " is used after a module that may define subs in any package, and nothing the loader reads defines it"}
		if !slices.Contains(r.Unread, u) {
			r.Unread = append(r.Unread, u)
		}
	}
}

// Resolved is forest.Parse of src, the file r loaded, under r's scope, made of the forest the load built, which it writes:
// File's is no longer as built. It is nil where the caller parses src: the chart or the scope refuses it, src is a UTF-16
// source or uses a library operator, or it was asked before. An error stop gives, unless it is nil, ends it with that error.
func (r *Result) Resolved(src []byte, stop func() error) (f *forest.Forest, err error) {
	b := r.File
	if b == nil || b.resolved || b.Forest == nil || b.Pos != nil {
		return nil, nil
	}
	b.resolved = true
	st := lex.NewStop(stop)
	defer st.Caught(&err)
	return forest.Resolved(b.tab, b.Forest, b.Stream, src, r.Scope(), st), nil
}

// TermKeyword is whether the word at byte at is a term keyword a module's declaration adds, and Prefixed whether a prefix
// keyword one adds stands before the word sub there. Both are false of a nil r.
func (r *Result) TermKeyword(at int) bool { return r.declared(at) == lex.TermKeyword }
func (r *Result) Prefixed(at int) bool    { return r.declared(at) == lex.PrefixKeyword }

func (r *Result) declared(at int) lex.Keyword {
	if r == nil || r.File == nil || r.File.Stream == nil {
		return lex.NoKeyword
	}
	return r.File.Stream.Declared[at]
}

// Scope is r as resolve reads it (forest.Loaded): each declaration from its position, in its package, as load gives
// it; every sub a loaded module defines, in its own package from the end of the use that first loads it; each
// builtin:: function from the file's first byte; the library operators; the feature hint calls; and the open packages.
func (r *Result) Scope() forest.Scope {
	sc := forest.Scope{Loaded: &forest.Loaded{Opened: r.Opened}}
	for _, name := range slices.Sorted(maps.Keys(builtins)) {
		sc.Imports = append(sc.Imports, forest.Import{Name: name, Prototype: builtins[name], PrototypeKnown: true, Package: "builtin"})
	}
	for _, name := range slices.Sorted(maps.Keys(startup)) {
		i := strings.LastIndex(name, "::")
		sc.Imports = append(sc.Imports, forest.Import{Name: name[i+2:], Prototype: startup[name], PrototypeKnown: true, Package: name[:i]})
	}
	for _, d := range r.Defined {
		if i := strings.LastIndex(d.Name, "::"); i > 0 {
			sc.Imports = append(sc.Imports, forest.Import{Name: d.Name[i+2:], Prototype: d.Prototype,
				PrototypeKnown: d.PrototypeKnown, Pos: d.Pos, Package: d.Name[:i]})
		}
	}
	for _, d := range r.Decls {
		sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
			Lexical: d.Lexical, Overrides: d.Overrides(), Pos: d.Pos, Package: d.Package})
	}
	sc.Imports = append(sc.Imports, r.words...)
	for _, op := range r.Operators {
		sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos, Off: op.Off})
	}
	sc.Hints = featureHints(r.Hints, r.Decls, func(d Decl) bool { return d.Replaces })
	return sc
}
