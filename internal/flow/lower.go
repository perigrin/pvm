// ABOUTME: Lowering: one walk down the tree that writes the program as operations in blocks. This file has the
// ABOUTME: statements, the loops and jumps, the names in scope, and what stands in for a piece that is not lowered yet.

package flow

import (
	"bytes"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

type node = cst.SPPFNode

// name is a variable in scope, with the ones seen before it. A package variable hides a `my` of its name with none.
type name struct {
	text  string
	v     varID
	next  *name
	depth int   // how many come after it
	hides *name // the one of the same text
}

// jumps is where the jumps out of the turn of a loop go, innermost first.
type jumps struct {
	label              string
	next, last, redone blockID
	from               moment // when it was entered: what the groups had then they have where a jump leads
	outer              *jumps

	kind jumpFrame
	body node // of a loop
	// ctx and value are what a given is asked for, and arms what its ways out give. All others that leave it do so by next.
	ctx   Context
	value bool
	arms  []Operand
}

// jumpFrame is what jumps are out of.
type jumpFrame uint8

const (
	aLoop      jumpFrame = iota
	aTopicLoop           // a foreach over `$_`, of which a `when` goes to the next turn
	aGiven
	aWhen // or a default, of which a `continue` goes to next
)

type lowerer struct {
	*Program
	// src is the text that is read, and at where it stands in the file: a piece of a string is parsed by itself.
	src []byte
	at  int
	// file is the whole source, for the here-documents.
	file  []byte
	index *words

	// compiled is the readings that are left of each node that has several, by what the names in it mean.
	compiled map[node][]int
	// reaching is each expression of which a word on its left takes the rest for its arguments, if it is a sub: see compiler.open.
	reaching map[node]bool
	reached  map[node]bool // what reach said of each node
	// looked is what is in each node with several readings, by whether it is under a `my`.
	looked map[struct {
		node
		declares bool
	}]*mentions

	scope *name
	// names is the nearest of each name in scope indexed, which seek moves to where it is asked.
	names   map[string]*name
	indexed *name
	loop    *jumps
	// within is the node whose statements are lowered.
	within node
	ret    *back // where a return in an eval goes; none where it leaves the sub
	lost   bool  // whether what the sub is asked for is dropped, as the value of a `when` in a loop is
	cur    blockID
	body   bodyID
	fixed  map[string]*constant // the subs that only give a constant, by full name; nil where that is not sure
	bodied map[string]int       // how many bodies the file gives a sub, by its name; nil until it is asked
	// perhaps is whether what is lowered may not run, though the variables that it declares stay in scope; skipped are
	// those of it that stand where a constant says that it does not.
	perhaps bool
	skipped []Op
	// later are the bodies of the subs met so far, lowered once the code around them is, so that the operations of a
	// block follow each other.
	later []func()
	vars  map[int]varID // by the byte they are declared at, as one declaration may be lowered in several readings
	anons map[int]varID // the subs without a name, likewise

	pkg         string
	packages    map[string]bool // those of the file
	keywords    map[string]*keyword
	handlers    varID            // %SIG, where the file names it
	between     bool             // a FETCH or a DESTROY may run right after a write
	followsTies bool             // each `tie` in the file is of a scalar by its name
	destroys    bool             // whether the file may have a sub that perl calls as an object goes
	entered     map[string]bool  // of these, those whose code is met, and not only their names in a string
	wideIn      map[string]bool  // and those that code which is not read may put subs in
	importsOf   [][2]string      // each package that imports from another of the file, with that
	subIn       string           // the full name of the sub around, or ""
	unset       []varID          // what a `my` in a sub declares and gives nothing
	callsIn     []packageCall    // of functions by their names
	globals     map[string]varID // the package variables and the subs, by sigil and full name
	exports     bool             // a module may have put variables here
	brings      bool             // or subs, which one whose name says it is a pragma may do too
	globbed     map[string]bool  // the names of the globs that are used as values
	globs       bool             // something is assigned to a glob, so a name may be another's
	starred     bool             // `*x = \$y` makes x a glob that $y has, if it has one
	met         []string         // the names of the subs that were lowered, and how often the text has each
	said        map[string]int
	// nicknames is, for a sub by its name, the others that a glob gives it.
	nicknames map[varID][]varID
	loading   []overloaded
	protos    map[varID]proto   // the prototypes of the subs that were lowered
	named     map[varID]int     // and where the first text of each sub ends: only a word after it calls it
	heads     map[string]string // and what the text says by each name after `sub`, or "?" where that is not one thing
	twofold   int               // how many statements that are lowered for each context are open

	questions []Question
	asked     [][]OpID // the opAsk of each question; none where the code around it is not lowered
	quiet     bool     // an expression is lowered to look at, and changes nothing
	shows     bool     // but what it has is noted
	rewritten []varID  // the variables that show has seen written, which nothing writes

	loaded    *load.Result
	facts     func(module string) *load.Facts
	subs      map[string]bool  // the names of the file's subs and of those its imports that were read put in a builtin's place
	unread    map[string]bool  // the modules whose exports are not known
	wanted    map[string]bool  // the names they are asked for
	unnamed   bool             // one was asked for more than its `use` names
	bitwise   bool             // `|` and its like work on numbers only
	hinted    bool             // a module may turn signatures on
	patterns  bool             // a pattern may hold code
	evalled   bool             // so may one that is made at run time
	numbers   bool             // a number as it is written may be an object, as under `use bigint`
	strings   bool             // so may a string
	utf8      bool             // names may have letters beyond ASCII
	tying     bool             // a hash or a handle may be tied, and what is done to it is a call
	early     globs            // the globs that code may write which runs as the file is compiled
	redirects bool             // what is printed without naming a handle, or to STDOUT, may go anywhere
	arms      int              // how many nodes with several readings are open
	assigned  bool             // the `my` that is lowered now is assigned to at once
	maybeSubs map[varID]bool   // the names of classes that are called where a glob gives them a sub
	depth     int              // of strings in code in strings
	leaps     int              // how many jumps were lowered
	labeled   bool             // a label was, that a goto may go back to
	deferred  []func()         // what runs where the block that is lowered now is left
	test      OpID             // the last that was lowered
	groups    map[string]varID // the places of $1, $2 and so on, where the file names them
	matches   int              // how many operations were lowered that set them
	flagged   bool             // a pattern may have flags that a `use re` gives it
	reimports bool             // the file calls an import, which may give a name another sub
	own       node             // a `local` that is a statement of its own
	callLeaps int              // and how many calls that may be one
	labels    []target         // each label
	proven    Operand          // what the last test that proves something of an operand was about
	gone      []target         // and each goto that names one
	jumped    map[int]bool     // where a goto stands, and whether it says where it goes
}

// lower writes down the program of root, the parse of src under loaded. facts is what is known of a module. h may stop it,
// and what is done with the program.
func lower(file string, root node, src []byte, questions []Question, loaded *load.Result, facts func(module string) *load.Facts, untrusted map[string]bool, names *compiler, h *halt) (*Program, [][]OpID) {
	subs, unread := map[string]bool{}, map[string]bool{}
	for _, d := range loaded.Decls {
		if d.Overrides() {
			subs["CORE::GLOBAL::"+d.Name] = true
		}
	}
	for _, glob := range loaded.Globs { // every builtin's sub for all packages, of whichever file
		if strings.HasPrefix(glob, "CORE::GLOBAL::") {
			subs[glob] = true
		}
	}
	unnamed, index := false, wordsOf(src)
	if index.has("GLOBAL") {
		for _, m := range global.FindAllSubmatch(src, -1) {
			subs["CORE::GLOBAL::"+string(m[1])] = true
			unnamed = unnamed || len(m[1]) == 0
		}
	}
	for _, u := range loaded.Unread {
		unread[u.Module] = unread[u.Module] || !u.Hints // else its names are known
		unnamed = unnamed || strings.HasSuffix(u.Reason, "export list is computed")
	}
	l := &lowerer{Program: &Program{halt: h, most: maxPlaces, forks: map[node][]Operand{}, twice: map[varID][]span{}, paths: map[path]varID{}, keys: map[string]keyID{}, classes: map[string]varID{}, fallback: map[string]fallback{}},
		src: src, file: src, index: index, vars: map[int]varID{}, anons: map[int]varID{}, questions: questions,
		pkg: "main", packages: map[string]bool{"main": true}, entered: map[string]bool{}, wideIn: map[string]bool{}, keywords: map[string]*keyword{}, globals: map[string]varID{}, said: map[string]int{}, protos: map[varID]proto{}, named: map[varID]int{}, nicknames: map[varID][]varID{}, maybeSubs: map[varID]bool{}, heads: map[string]string{}, fixed: map[string]*constant{}, loaded: loaded, facts: facts, unnamed: unnamed,
		asked: make([][]OpID, len(questions)), names: map[string]*name{}, jumped: map[int]bool{}, globbed: map[string]bool{}, subs: subs, unread: unread, wanted: map[string]bool{}}
	if loaded.File != nil && loaded.File.Stream != nil { // most files come to two operations for three tokens
		l.ops = make([]Op, 0, 64+len(loaded.File.Stream.Tokens)*2/3)
	}
	l.hinted = slices.ContainsFunc(loaded.Hints, func(h load.Hint) bool {
		return h.Pragma == "feature" && slices.ContainsFunc(h.Args, func(a string) bool { return a == "signatures" || strings.HasPrefix(a, ":") })
	})
	has := index.has
	l.overloads = has("overload")
	l.destroys = has("DESTROY") || has("AUTOLOAD")
	other := has("PROPAGATE") || has("sigtrap")
	l.between = l.destroys || has("tie")
	l.anytime = other || l.destroys || has("SIG") || has("tie")
	ties := l.index.after("tie")
	l.followsTies = !has("tied") && !has("TIEHANDLE") && !slices.ContainsFunc(ties, func(at int) bool { return !tiesScalar.Match(src[at:]) })
	l.tying = !l.followsTies || has("dbmopen")
	l.keyed = l.tying
	l.ties = slices.ContainsFunc(ties, func(at int) bool { return tiesOld.Match(src[at:]) })
	l.reblesses = has("bless")
	l.weakens = has("weaken")
	uses := l.index.after("use")
	follows := func(ids []int, what *regexp.Regexp) bool {
		return slices.ContainsFunc(ids, func(at int) bool {
			if next := bytes.TrimLeft(src[at:min(len(src), at+1000)], " \t\r\n\f"); bytes.HasPrefix(next, []byte("#")) {
				return what.MatchString(" " + skipSpace(string(next)))
			}
			return what.Match(src[at:])
		})
	}
	named := func(word string) bool { // whether it is there as the name of a sub, in any other way than a method
		quote := func(at int) bool { return at >= 0 && at < len(src) && (src[at] == '\'' || src[at] == '"') }
		return slices.ContainsFunc(index.after(word), func(at int) bool {
			start := at - len(word)
			return bytes.HasSuffix(src[:start], []byte("::")) || quote(start-1) && quote(at)
		})
	}
	method := func(word string, from int) bool { // whether it is called as one
		return slices.ContainsFunc(l.index.after(word), func(at int) bool {
			return at > from && arrowBefore.Match(src[max(0, at-len(word)-1000):at-len(word)])
		})
	}
	l.reimports = method("import", 0) || method("export_to_level", 0) || method("export", 0) || follows(l.index.after("import"), aClass)
	l.unnamed = l.unnamed || follows(uses, usesIf)
	nos := l.index.after("no")
	l.exports = follows(uses, aModule)
	l.brings = l.exports || slices.ContainsFunc(loaded.Unread, bringsSubs)
	l.open = !strings.HasSuffix(file, ".pl") && !strings.HasSuffix(file, ".t") || len(unread) > 0 || other
	l.required = !strings.HasSuffix(file, ".pl") && !strings.HasSuffix(file, ".t")
	l.strangers = l.required || len(unread) > 0 || l.brings
	l.followsTies = l.followsTies && !l.strangers
	l.gotos = has("goto")
	l.evalled = follows(uses, evalsPatterns)
	l.patterns = l.evalled || (bytes.Contains(src, []byte("(?")) || bytes.Contains(src, []byte("(*"))) && codeInPattern.Match(src)
	l.strings = has("constant") && bytes.Contains(src, []byte("overload::constant"))
	l.numbers = l.strings || follows(uses, bigNumbers) || has("constant") && constants.Match(src)
	if l.numbers { // they are imported with it
		l.wanted["hex"], l.wanted["oct"] = true, true
	}
	l.utf8 = has("utf8")
	l.redirects = has("select") || follows(l.index.after("open"), opensOut) || givesOut.Match(src)
	l.bitwise = holdsForAll(src, uses, bitwise) && !follows(nos, noFeature) &&
		!slices.ContainsFunc(uses, func(at int) bool { return perlVersion.Match(src[at:]) && !bitwise.Match(src[at:]) })
	exports := has("import") || has("Exporter") || has("subs")
	for _, at := range l.index.after("sub") {
		if m := subName.FindSubmatch(src[at:]); m != nil {
			name := colons(string(m[1]))
			short := name[strings.LastIndex(name, ":")+1:]
			subs[name], subs[short] = true, true
			head := ""
			if h := subHead.FindSubmatch(src[at:]); h != nil {
				head = blank.ReplaceAllString(string(h[1]), "")
			}
			if was, ok := l.heads[short]; ok && was != head {
				head = "?"
			}
			l.heads[short] = head
			l.said[short]++
			l.wanted[short] = l.wanted[short] || exports // another package of the file may import it
		}
	}
	if has("BEGIN") { // it may call any sub there is, and what that writes may stand in the place of what comes later
		at := globsIn(src)
		for _, word := range []string{"eval", "evalbytes"} {
			for _, end := range index.after(word) {
				at = append(at, end-len(word))
			}
		}
		slices.Sort(at)
		l.early.brings = names.brought
		l.early.see(root, src, at, false, false)
		l.unnamed = l.unnamed || l.early.anyone || l.reimports || has("use_ok") || callsAny.Match(src) || named("import") || named("export") || named("export_to_level") || codeNamed.Match(src) ||
			slices.ContainsFunc(l.index.after("can"), func(at int) bool {
				return arrowBefore.Match(src[max(0, at-1000):at-len("can")]) && !aConstant.Match(src[at:])
			})
		for _, name := range l.early.named {
			l.wanted[name] = true
		}
	}
	for _, at := range l.index.after("package") {
		if m := subName.FindSubmatch(src[at:]); m != nil {
			l.packages[colons(string(m[1]))] = true
		}
	}
	if slices.ContainsFunc(uses, func(at int) bool { return useClass.Match(src[at:]) }) {
		for _, at := range l.index.after("class") {
			if m := subName.FindSubmatch(src[at:]); m != nil {
				l.packages[colons(string(m[1]))] = true
			}
		}
	}
	l.strict = holdsForAll(src, uses, asksStrict) && !follows(nos, noStrict)
	l.newCell(cell{body: none, any: true})
	l.newCell(cell{body: none, any: true}) // manyPlaces, and noClass
	l.newCell(cell{body: none, any: true}) // numbers
	brought := map[string]bool{}           // the packages that a module brings, to which those inside them may belong
	for _, at := range append(uses, l.index.after("require")...) {
		if m := subName.FindSubmatch(src[at:]); m != nil {
			brought[colons(string(m[1]))] = true
		}
	}
	path := file
	if whole, err := filepath.Abs(file); err == nil {
		path = filepath.ToSlash(whole)
	}
	for _, name := range slices.Sorted(maps.Keys(l.packages)) {
		here := !inside(name, brought) && (name == "main" || name[0] < 'a') // perl has some of its own
		if here && name != "main" && !strings.HasSuffix(path, "/"+strings.ReplaceAll(name, "::", "/")+".pm") {
			// shortcut: code that is not followed may load it and so fill the file's package. Whether the file has such code is
			// not asked, until that costs more than the few true errors it does.
			here = !loaded.HasModule(name)
		}
		l.class(name).here = here
	}
	l.groupNames(src, questions)
	l.flagged = follows(uses, flagsAsUsed)
	l.bodies = append(l.bodies, body{parent: none})
	l.start(l.entry(0))
	if names != nil {
		if l.compiled = names.kept; len(names.open) > 0 {
			l.reaching, l.reached = map[node]bool{}, map[node]bool{}
			l.reach(root, names.open)
		}
	}
	if has("SIG") {
		l.handlers = l.newCell(cell{name: "%SIG", sigil: '%', body: none, global: true})
		l.signals(root)
	}
	if l.destroys {
		l.inBody(true, true, func() { // perl has blessed each qr// itself
			class := Operand{kind: literal, fixed: text("Regexp")}
			l.class("Regexp")
			l.destroyed(root, result(l.emit(root, Op{Kind: opBuiltin, Name: "bless", Context: ScalarContext, Args: []Operand{l.made(root, one(Regex)), class}, site: l.site('&')})))
		})
	}
	l.statements(root, 0, len(src), VoidContext, false)
	l.stop()
	for len(l.later) > 0 {
		f := l.later[0]
		l.later = l.later[1:]
		f()
	}
	l.globs = l.globs || l.starred && (len(l.globbed) > 0 || derefs.Match(src))
	l.anyClass = l.anyClass || l.globs || l.overloads && (overloadsLater.Match(src) || follows(nos, noOverload))
	l.distrust(untrusted)
	for _, d := range l.loaded.Decls {
		if d.Package != "" {
			l.Program.vars[l.codeIn(colons(d.Package)+"::"+d.Name)].imports = true
		}
	}
	given := slices.Clone(loaded.Globs) // what a module gives a package of the file, or each
	for _, d := range loaded.Defined {
		name := d.Name
		if short := bareName(name); strings.Contains(short, "'") { // the loader takes that for a sub of the module
			name = short
		}
		given = append(given, name)
	}
	for _, name := range given {
		name = colons(name)
		if in := name[:max(0, strings.LastIndex(name, "::"))]; in == "UNIVERSAL" || l.packages[in] {
			l.class(in)
			l.Program.vars[l.codeIn(name)].imports = true
		}
	}
	l.settleSubs()
	l.settleOverloads()
	for i := range l.ops {
		if op := &l.ops[i]; op.fills && l.foreign(op) && len(op.Args) > 0 && !l.fillsClass(op.Args[0]) {
			l.anyClass = true
		}
	}
	l.overlooks = l.overlooks || l.anyClass && l.overloads
	l.unseen = l.unseen || l.strangers || l.globs || len(untrusted) > 0 // that text may have classes
	for _, c := range l.callsIn {                                       // a module's function that is called for nothing but what it does, by the package itself, may give it subs
		if op := &l.ops[c.op]; l.foreign(op) && (op.declares == nil && !op.method || op.fills || op.Context == VoidContext && c.itself) {
			l.wideIn[c.pkg] = true
		}
	}
	l.keepsRounds()
	for i := range l.ops { // what is called with the name of a class may give it subs, as a mock does
		if op := &l.ops[i]; op.Kind == opCall && l.foreign(op) && (op.declares == nil || op.method && l.otherClass(op.Args[0])) { // `new` of a file handle says nothing of `Mock->new`
			for _, a := range op.Args[btoi(op.method):] {
				l.handsClass(a)
			}
		}
	}
	for _, u := range loaded.Unread { // a package of the file that is not found as a module has its import here
		if bringsSubs(u) && (!l.packages[u.Module] || slices.Contains(loaded.Loaded, u.Module)) {
			for _, name := range []string{colons(u.Package), colons(u.Around)} {
				if l.packages[name] {
					l.wideIn[name] = true
				}
			}
		}
	}
	for more := true; more; { // the import of one of these may be from outside, as Moose::Exporter makes it
		more = false
		for _, x := range l.importsOf {
			if l.wideIn[x[1]] && !l.wideIn[x[0]] && len(l.Program.vars[l.codeIn(x[1]+"::import")].codes) == 0 {
				l.wideIn[x[0]], more = true, true
			}
		}
	}
	for name := range l.wideIn {
		l.class(name).wide, l.wide = true, true
	}
	l.wide = l.wide || l.anyClass
	written := map[varID]bool{} // each @ISA that the file writes
	for i := range l.ops {
		if op := &l.ops[i]; op.writesTo() {
			for _, ref := range l.operand(op.Args[0]).refs {
				written[l.ops[ref].in] = true
			}
		}
	}
	for _, v := range l.classes {
		c := l.Program.vars[v].class
		if c.isa != 0 {
			// a module gives its own what it likes, and one that is loaded may be the file's package too
			ours := l.packages[c.name] || !inside(c.name, brought) && (written[c.isa] || !l.unseen) && !loaded.HasModule(c.name)
			l.Program.vars[c.isa].any = l.Program.vars[c.isa].any || !ours || slices.Contains(l.loaded.Loaded, c.name)
		}
		c.here = c.here && (l.entered[c.name] || c.name == "main" || c.name == "UNIVERSAL" && c.isa == 0) // perl has these without a word
		l.wide = l.wide || c.asked && !c.here && c.isa == 0
	}
	for _, k := range l.keywords {
		for _, f := range k.fields { // a `new` that dies may leave a DESTROY what is not set yet
			l.Program.vars[f.v].unset = has("DESTROY") || has("AUTOLOAD") || l.strangers || l.unseen
		}
	}
	l.othersObjects()
	l.joinLabels(len(l.index.after("goto")))
	l.tiedElsewhere()
	l.open = l.open || l.globs || has("tie") && !l.followsTies || l.Program.tied
	l.finish()
	return l.Program, l.asked
}

// keepsRounds has a variable that a `my` gives nothing keep what it had, in a sub that is made where a function of a module
// gets it, or what may be one. One in C, such as `first`, may run it again and again without leaving it, so perl does not empty
// the variable.
// shortcut: one that comes there by a variable or its name is not seen; follow the operand's subs when a program needs it.
func (l *lowerer) keepsRounds() {
	given := map[varID]bool{}
	var gives func(of []Operand)
	gives = func(of []Operand) {
		for _, a := range of {
			if a.kind != resultOf {
				continue
			}
			switch op := &l.ops[a.op]; op.Kind {
			case opNew:
				given[op.site] = given[op.site] || op.Name == "sub"
			case opChoice, opArm:
				gives(op.Args)
			}
		}
	}
	for i := range l.ops {
		if op := &l.ops[i]; op.Kind == opCall && !op.method && len(l.Program.vars[op.code].codes) == 0 {
			gives(op.Args[op.Index:])
		}
	}
	for _, v := range l.unset {
		if x := &l.Program.vars[v]; x.body != none && given[l.bodies[x.body].code] {
			x.state, x.rounds = true, true
		}
	}
}

// inside is whether package name is one of brought, or inside one.
func inside(name string, brought map[string]bool) bool {
	for i := range len(name) {
		if name[i] == ':' && brought[name[:i]] {
			return true
		}
	}
	return brought[name]
}

// bringsSubs is whether u is a module that may bring subs which the loader cannot name, whatever kind of module it is. A BEGIN
// block of the file that the loader does not follow is not one: it is lowered here.
func bringsSubs(u load.Unread) bool { return !u.Hints && u.Module != "BEGIN" }

// holdsForAll is whether a `use` that asks matches holds for all of src: it comes before any block and anything that looks into
// a reference.
func holdsForAll(src []byte, uses []int, asks *regexp.Regexp) bool {
	for _, at := range uses {
		if !asks.Match(src[at:]) {
			continue
		}
		before := src[:at-len("use")]
		line := before[bytes.LastIndexByte(before, '\n')+1:]
		if !beforeStrict.Match(line) {
			continue // in a text or behind a test
		}
		var pods [][]byte
		if bytes.HasPrefix(before, []byte("=")) || bytes.Contains(before, []byte("\n=")) {
			pods = aPod.FindAll(before, -1)
		}
		return !(bytes.ContainsAny(before, "{$<>") && looksInto.Match(before)) && (len(pods) == 0 || string(pods[len(pods)-1]) == "=cut")
	}
	return false
}

var (
	aModule       = regexp.MustCompile(`^\s+[A-Z]`)
	returnsFirst  = regexp.MustCompile(`^return\b\s*(?:[^=\s]|=[^>]|$)`)
	prototype     = regexp.MustCompile(`\(\s*(?:[^\s\w);@%][^\w)]*_?|_)[\s;]*\)`)
	asksStrict    = regexp.MustCompile(`^\s+(?:strict\s*;|v5\.(?:1[2-9]|[2-9]\d)|5\.0(?:1[2-9]|[2-9]\d))`)
	beforeStrict  = regexp.MustCompile(`^(?:package [\w:]+;)?[ \t]*$`)
	looksInto     = regexp.MustCompile(`[{]|->|<<|[$@%&*]\$`)
	aPod          = regexp.MustCompile(`(?m)^=[a-z]+`)
	noStrict      = regexp.MustCompile(`^\s+strict\b`)
	opensOut      = regexp.MustCompile(`^(?:[\s(*\\]|#.*\n)*STD(?:OUT|ERR)\b`)
	givesOut      = regexp.MustCompile(`\*\s*(?:main)?(?:::)?STD(?:OUT|ERR)\s*=[^=~]`)
	evalsPatterns = regexp.MustCompile(`^\s+re\b[^;]*\beval\b`)
	bigNumbers    = regexp.MustCompile(`^\s+big(?:int|num|rat|float)\b`)
	constants     = regexp.MustCompile(`:constant\b`)
	usesIf        = regexp.MustCompile(`^\s+if\b`)
	perlVersion   = regexp.MustCompile(`^\s+v?5\.(\d+)`)
	bitwise       = regexp.MustCompile(`^\s+(?:v5\.|5\.0)(?:2[89]|[3-9]\d)`)
	noFeature     = regexp.MustCompile(`^\s+feature\b`)
	// global is a sub for every package, by its name or none where that is worked out.
	global = regexp.MustCompile(`CORE::GLOBAL(?:::)?(\w*)`)
	// globStart is a glob, or a multiplication, globNamed one with its last name, and globAssigned one that a text assigns to.
	globStart = regexp.MustCompile(`^\*(?:\s|#.*\n)*[\w${:'^]`)
	globNamed = regexp.MustCompile(`^\*(?:\s|#.*\n)*(?:(?:[\w:']*[:'])?(\w+)|\{\s*(?:'(?:\w*::)*(\w+)'|"(?:\w*::)*(\w+)")\s*\})`)
	// maybeEarly is a part of a file that may run before all of it is compiled. An anonymous sub is one, as perl gives it to
	// MODIFY_CODE_ATTRIBUTES while it compiles.
	maybeEarly = regexp.MustCompile(`^(?:bare_statement_(?:utilize|field_declaration|format)|(?:sig)?subbody)$`)
	// codeNamed is a reference to a sub by a name that may be worked out, and runsText what runs a text.
	codeNamed = regexp.MustCompile(`\\\s*&\s*[{$]`)
	runsText  = map[string]bool{"eval": true, "evalbytes": true, "CORE::eval": true, "CORE::evalbytes": true}
	// anEval is an eval of a block, imports what a text has that brings a sub or loads a file, which `require 5.006` does not, and
	// pragmas what may, as the loader says.
	anEval       = regexp.MustCompile(`^eval(?:\s|#.*\n)*\{`)
	pragmas      = regexp.MustCompile(`\b(?:use|no)\b`)
	imports      = regexp.MustCompile(`\b(?:require\b\s*(?:$|[^\s\dv]|v(?:\D|$)|v?[\d._]+(?:\s+[^\s;}]|[^\s;}\d._]))|do\b\s*[^\s{]|import|export|eval)`)
	globAssigned = regexp.MustCompile(`^\*\s*(?:\{[^}]|[\w:$]+[\s)]*=[^=~])`)
	// derefs is a scalar by a reference, which may be a handle's and so give a glob.
	derefs = regexp.MustCompile(`\$\s*\$\w|\$\s*\{|->\$\*`)
	// aClass, after `import`, is what `import My::Module "floor"` imports from as the program runs.
	aClass = regexp.MustCompile(`^\s+[\w:]*[A-Z]`)
	// subHead has what may be the prototype of a sub. A comment in it makes it another.
	subHead = regexp.MustCompile(`^\s+[\w:\p{L}\p{N}]+\s*(?::\s*prototype\s*)?\(([^()]*)\)`)
	blank   = regexp.MustCompile(`\s+`)
	subName = regexp.MustCompile(`^\s+([\w:'\p{L}\p{N}]+)`)
	// callsAny is the call of a method whose name is worked out, and may be that of an import.
	callsAny = regexp.MustCompile(`->(?:\s|#.*\n)*\$[\w{$]`)
	// aConstant is what `can` has where it cannot give an import.
	aConstant = regexp.MustCompile(`^\s*\(?\s*(?:'\w+'|"\w+")\s*[^.\sx]`)
	// arrowBefore is the arrow of a method call, with what may stand before the name.
	arrowBefore = regexp.MustCompile(`->(?:\s|#.*\n)*$`)
	tiesOld     = regexp.MustCompile(`^\s*\(?\s*(?:[@%]\s*[${]|[^,;]*->)`)
)

// words finds the words of a text, each a run of ASCII letters, digits and `_`, by a hash of them. One pass over the text
// makes it, where a search for each word that is asked for took longer than to lower the text.
type words struct {
	src   []byte
	first [256]int32 // for each hash the number of the first word that has it, from 1 on, in all
	all   []aWordAt
}

type aWordAt struct{ end, next int32 }

var inWord = func() (is [256]bool) {
	for _, c := range []byte("_0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		is[c] = true
	}
	return is
}()

func wordsOf(src []byte) *words {
	w := &words{src: src, all: make([]aWordAt, 0, len(src)/6+1)}
	for end := len(src); end > 0; end-- { // from the last on, so that each points to the one after it
		if !inWord[src[end-1]] {
			continue
		}
		start := end - 1
		for start > 0 && inWord[src[start-1]] {
			start--
		}
		h := hashOf(src[start:end])
		w.all = append(w.all, aWordAt{int32(end), w.first[h]})
		w.first[h] = int32(len(w.all))
		end = start + 1
	}
	return w
}

func hashOf[T string | []byte](word T) byte {
	return byte(len(word))*31 + word[0]*7 + word[len(word)-1]
}

// after is where word ends, each time that it is there.
func (w *words) after(word string) (out []int) {
	for i := w.find(word, w.first[hashOf(word)]); i != 0; i = w.find(word, w.all[i-1].next) {
		out = append(out, int(w.all[i-1].end))
	}
	return out
}

func (w *words) has(word string) bool { return w.find(word, w.first[hashOf(word)]) != 0 }

// find is the first that is word of number i and those after it with its hash, or 0.
func (w *words) find(word string, i int32) int32 {
	for ; i != 0; i = w.all[i-1].next {
		end := int(w.all[i-1].end)
		if start := end - len(word); start >= 0 && string(w.src[start:end]) == word && (start == 0 || !inWord[w.src[start-1]]) {
			break
		}
	}
	return i
}

// globsIn is where a glob may start in src.
func globsIn(src []byte) (out []int) {
	for at := 0; ; {
		star := bytes.IndexByte(src[at:], '*')
		if star < 0 {
			return out
		}
		star += at
		at = star + 1
		if m := globStart.FindIndex(src[star:]); m != nil {
			out, at = append(out, star), star+m[1]
		} else if at < len(src) && src[at] == '*' && arrowBefore.Match(src[max(0, star-1000):star]) { // `$x->**`
			out, at = append(out, star), star+2
		}
	}
}

// globs is what a file writes as a glob, but to read a slot of it: the names in named, and whether one is worked out.
type globs struct {
	named  []string
	anyone bool
	// brings is the subs that the modules which a text loads bring or write into globs, and whether they may bring others.
	brings func(text string) ([]string, bool)
}

// see adds the globs of src that start at the places at, each a `*` or an `eval`, which are in n. early is whether n
// may run while perl compiles the file: the main part runs after that, when perl has chosen every builtin. read is whether only a slot is read of what n gives.
func (g *globs) see(n node, src []byte, at []int, early, read bool) {
	if len(at) == 0 {
		return
	}
	early = early || maybeEarly.MatchString(n.Symbol())
	switch r := n.Readings(); {
	case r > 1: // as `$x->**` always has
		for _, i := range at {
			if !anEval.Match(src[i:]) {
				g.add(src[i:]) // any, for an eval of a text
			}
		}
		return
	case r == 0 && early:
		for _, i := range at { // a leaf: in a text, which may have code in it, or else a multiplication
			if s := n.Symbol(); s != "PERLY_STAR" && s != "MULOP" && s != "POWOP" && globAssigned.Match(src[i:]) {
				g.add(src[i:])
			}
		}
		return
	case r == 0:
		return
	}
	how, _, _ := strings.Cut(rule(n, 0), " ::=")
	of := how == "subscripted" || how == "gelem" // what stands first in it is only read
	switch {
	case how == "star":
		if early && !read {
			g.add(src[n.Span().Start:n.Span().End])
		}
	case n.Children(0) == 1, how == "block", how == "stmtseq", how == "bare_statement_expression":
	default:
		read = how == "scalar" || how == "ary" || how == "hsh" || of
		if early && how == "subscripted" && n.Child(0, 0).Symbol() == "gelem" && bytes.Contains(src[n.Child(0, 0).Span().End:n.Span().End], []byte("GLOB")) {
			g.anyone = true // `*$x{GLOB}` is a reference to it
		}
	}
	for i := range n.Children(0) {
		c := n.Child(0, i)
		if early && c.Readings() == 0 && len(at) > 0 && at[0] < c.Span().End && c.Symbol() != "BAREWORD" && c.Symbol() != "METHCALL0" && runsText[string(src[c.Span().Start:c.Span().End])] && !anEval.Match(src[at[0]:]) {
			g.text(string(src[c.Span().End:n.Span().End]))
		}
		end := 0
		for end < len(at) && at[end] < c.Span().End {
			end++
		}
		from := 0
		for from < end && at[from] < c.Span().Start {
			from++
		}
		g.see(c, src, at[from:end], early, read && (i == 0 || !of))
		at = at[end:]
	}
}

// has is whether the sub name may be given another body by one of them.
func (g *globs) has(name string) bool {
	return g.anyone || slices.Contains(g.named, name[strings.LastIndex(name, ":")+1:])
}

// text adds the globs of a text that an eval runs, of which s is the operand. One that is not known, or that loads
// something, may write any.
func (g *globs) text(s string) {
	code, ok := constantString(strings.TrimSuffix(strings.TrimPrefix(skipSpace(strings.TrimSpace(s)), "("), ")"))
	g.anyone = g.anyone || !ok || imports.MatchString(code)
	if !g.anyone && pragmas.MatchString(code) {
		names, anyone := g.brings(code)
		g.named, g.anyone = append(g.named, names...), anyone
	}
	for _, i := range globsIn([]byte(code)) {
		g.add([]byte(code[i:]))
	}
}

// add adds the glob that s starts with.
func (g *globs) add(s []byte) {
	if m := globNamed.FindSubmatch(s); m != nil {
		g.named = append(g.named, string(m[1])+string(m[2])+string(m[3]))
	} else {
		g.anyone = true
	}
}

// --- blocks ---

func (l *lowerer) newBlock() blockID {
	l.blocks = append(l.blocks, block{body: l.body})
	return blockID(len(l.blocks) - 1)
}

// entry is a new block that is entered from outside.
func (l *lowerer) entry(b bodyID) blockID {
	l.body = b
	id := l.newBlock()
	l.blocks[id].entry = true
	return id
}

func (l *lowerer) start(b blockID) {
	l.cur = b
	l.blocks[b].start = OpID(len(l.ops))
	l.blocks[b].end = l.blocks[b].start
	if len(l.skipped) > 0 && !l.quiet && !l.leftOut(b, map[blockID]bool{}) {
		for _, op := range l.skipped {
			l.add(op)
		}
		l.skipped = nil
	}
}

// leftOut is whether no way that is lowered so far leads to b.
func (l *lowerer) leftOut(b blockID, seen map[blockID]bool) bool {
	if l.blocks[b].entry {
		return false
	}
	seen[b] = true
	for _, e := range l.blocks[b].preds {
		if !seen[e.from] && !l.leftOut(e.from, seen) {
			return false
		}
	}
	return true
}

// mayRun has inside lower what is only run after a test that is in the same scope.
func (l *lowerer) mayRun(inside func()) {
	was := l.perhaps
	l.perhaps = true
	inside()
	l.perhaps = was
}

func (l *lowerer) stop() { l.blocks[l.cur].end = OpID(len(l.ops)) }

func (l *lowerer) edge(to blockID, test OpID, arm uint8) {
	l.blocks[to].preds = append(l.blocks[to].preds, edge{l.cur, test, arm})
}

// jump ends the block and goes on in to, which is not started.
func (l *lowerer) jump(to blockID) {
	l.edge(to, none, 0)
	l.stop()
}

// leave ends the block with nothing after it: what is lowered next is not reached.
func (l *lowerer) leave() {
	l.stop()
	l.start(l.newBlock())
}

// branch ends the block with test, which goes to yes or to no.
func (l *lowerer) branch(test OpID, yes, no blockID) {
	l.test = test
	l.edge(yes, test, 0)
	l.edge(no, test, 1)
	l.stop()
}

// either ends the block and goes to one or the other, nobody knows which.
func (l *lowerer) either(a, b blockID) {
	l.edge(a, none, 0)
	l.jump(b)
}

// emit adds op, which stands at n.
func (l *lowerer) emit(n node, op Op) OpID {
	op.Start, op.End = l.at+n.Span().Start, l.at+n.Span().End
	return l.add(op)
}

func (l *lowerer) add(op Op) OpID {
	op.block = l.cur
	if l.overloads {
		if op.runs == runsNothing && (op.Kind == opFill || op.Kind == opNew && op.Name == "{" || op.Kind == opBuiltin && op.Name == "..") {
			op.runs = runsObject // it makes strings of the keys, or numbers
		}
		if op.runs == runsObject { // whose sub is given the operands themselves
			op.lends = append(slices.Clip(op.lends), l.lendsOf(l.union(l.behind(op.Args)))...)
		}
	}
	if l.quiet {
		if l.shows {
			l.rewritten = append(l.rewritten, op.writes...)
		}
		op.writes, op.lends, op.runs, op.loses = nil, nil, runsNothing, false
	}
	for i := range op.Args {
		if a := &op.Args[i]; a.end == 0 {
			a.start, a.end = op.Start, op.End
		}
	}
	l.halt.step()
	if len(l.ops) == cap(l.ops) { // append adds a quarter each time, and an operation is large
		l.ops = slices.Grow(l.ops, len(l.ops)+64)
	}
	l.ops = append(l.ops, op)
	return OpID(len(l.ops) - 1)
}

// --- nodes ---

func (l *lowerer) text(n node) string { return string(l.src[n.Span().Start:n.Span().End]) }

// kids is the children of reading r of n.
func kids(n node, r int) []node {
	out := make([]node, n.Children(r))
	for i := range out {
		out[i] = n.Child(r, i)
	}
	return out
}

func rule(n node, r int) string {
	text, _, _ := strings.Cut(n.Rule(r), " #")
	return text
}

func empty(n node) bool { return n.Span().Start == n.Span().End }

const inBrackets = "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE"

// down is n, or what stands alone in it: the node below it that has a rule of more than one symbol, a leaf in it, or
// several readings. Parentheses are gone through where parens says so.
func down(n node, parens bool) node {
	for n.Readings() == 1 {
		switch {
		case n.Children(0) == 1 && n.Child(0, 0).Readings() > 0:
			n = n.Child(0, 0)
		case parens && rule(n, 0) == inBrackets:
			n = n.Child(0, 1)
		default:
			return n
		}
	}
	return n
}

// is is whether n, gone down to, has the one rule given.
func is(n node, rules ...string) bool {
	return n.Readings() == 1 && slices.Contains(rules, rule(n, 0))
}

// --- names ---

// seek is the variable that text names in scope, or none where it is hidden, and whether anything there has the name.
func (l *lowerer) seek(text string) (varID, bool) {
	var on []*name
	for a, b := l.indexed, l.scope; a != b; { // to where they meet, which is mostly near
		if b == nil || a != nil && a.depth >= b.depth {
			l.names[a.text] = a.hides
			a = a.next
		} else {
			on = append(on, b)
			b = b.next
		}
	}
	for _, x := range slices.Backward(on) {
		x.hides = l.names[x.text]
		l.names[x.text] = x
	}
	l.indexed = l.scope
	if x := l.names[text]; x != nil {
		return x.v, true
	}
	return none, false
}

// find is the variable that text names, a package variable too where it is followed.
func (l *lowerer) find(text string) (varID, bool) {
	if text == "$" || text == "" {
		return none, false
	}
	if v, ok := l.groups[text]; ok {
		return v, true
	}
	v, ok := l.seek(text)
	if !ok {
		v = l.global(text, false)
	}
	return v, v > 0
}

func (l *lowerer) bring(text string, v varID) {
	x := &name{text: text, v: v, next: l.scope}
	if l.scope != nil {
		x.depth = l.scope.depth + 1
	}
	l.scope = x
}

// declare brings the `my` variable text, declared at byte at, into scope.
func (l *lowerer) declare(text string, at int) varID {
	if len(text) < 2 || l.quiet {
		l.bring(text, none)
		return none
	}
	v, ok := l.vars[at]
	if !ok {
		v = l.newCell(cell{name: text, sigil: text[0], body: l.body})
		l.vars[at] = v
	}
	l.bring(text, v)
	return v
}

// --- what is not done yet ---

var (
	mentioned = regexp.MustCompile(`[$@%&][#\s$]*\{?\s*([\w\p{L}\p{N}]+)`)
	codeIn    = regexp.MustCompile(`[@$]\{|\((?:\?\??|\*)\{`)
	// requiresOnly is a text that loads one module. With a variable in it, it may have any code.
	requiresOnly = regexp.MustCompile(`^\s*require\s+[\w:]+\s*(?:;\s*(?:1\s*;?\s*)?)?$`)
	putsSubs     = regexp.MustCompile(`\*|ee|ISA\b|\b(?:sub|use|no|require|do|eval|package|import|BEGIN|method|class|field)\b`)
	evals        = regexp.MustCompile(`\beval\b\s*[^\s{]|/\w*ee`)
	globWrite    = regexp.MustCompile(`\*\s*[\w:]+\s*=[^=]`)
	aName        = regexp.MustCompile(`^[&*$@%]?\w+(?:::\w+)*$`)
	inputs       = regexp.MustCompile(`\b(?:ARGV|ENV)\b`)
)

// mention is what a piece of code that is not lowered names.
type mention struct {
	vars     []varID
	declared []node // the variables it declares
	text     string // its own, and that of the here-documents it opens
}

// mentions finds in the tree what n names. A string with code in it is searched as text; where that may be more than
// the search finds, it names all in sight.
func (l *lowerer) mentions(n node) mention {
	f := l.look(n, false)
	for _, u := range f.uses {
		l.imports(u)
	}
	m := mention{text: l.text(n) + f.text, declared: f.declared}
	if f.whole {
		m.text = string(l.file)
	}
	if f.all {
		m.vars = l.inSight()
		return m
	}
	for name := range f.named {
		for _, sigil := range "$@%" {
			if v, ok := l.seek(string(sigil) + name); ok && v > 0 {
				m.vars = append(m.vars, v)
			}
		}
	}
	slices.Sort(m.vars)
	return m
}

// mentions is what is written in a piece of code: the names without the sigil, which is another for an element, the variables
// that it declares, its `use` statements and the text of the here-documents that it opens. all is whether it may name any
// variable, and whole whether a here-document may be anywhere in the file.
type mentions struct {
	named          map[string]bool
	declared, uses []node
	text           string
	all, whole     bool
}

func (f *mentions) add(g *mentions) {
	for name := range g.named {
		f.named[name] = true
	}
	for _, n := range g.declared {
		if !slices.Contains(f.declared, n) {
			f.declared = append(f.declared, n)
		}
	}
	for _, n := range g.uses {
		if !slices.Contains(f.uses, n) {
			f.uses = append(f.uses, n)
		}
	}
	if !strings.Contains(f.text, g.text) {
		f.text += g.text
	}
	f.all, f.whole = f.all || g.all, f.whole || g.whole
}

// look finds what is in n, once for a node with several readings, which many others share.
func (l *lowerer) look(n node, declares bool) *mentions {
	type key = struct {
		node
		declares bool
	}
	if f := l.looked[key{n, declares}]; f != nil {
		return f
	}
	f := &mentions{named: map[string]bool{"_": true}}
	if n.Readings() > 1 {
		if l.looked == nil {
			l.looked = map[key]*mentions{}
		}
		l.looked[key{n, declares}] = f
	}
	l.walked(n, declares, f)
	return f
}

// walked adds what is in n to f.
func (l *lowerer) walked(n node, declares bool, f *mentions) {
	l.halt.step()
	if n.Symbol() == "bare_statement_utilize" && !slices.Contains(f.uses, n) {
		f.uses = append(f.uses, n)
	}
	declares = declares || n.Symbol() == "myattrterm" || n.Symbol() == "bare_statement_field_declaration"
	for r := range n.Readings() {
		block := rule(n, r) == "term ::= UNIOP block"
		for i, c := range kids(n, r) {
			if declares && c.Symbol() == "ASSIGNOP" {
				declares = false
			}
			switch {
			case block && i == 0:
			case c.Readings() > 1:
				f.add(l.look(c, declares))
			default:
				l.walked(c, declares, f)
			}
		}
	}
	if n.Readings() > 0 || empty(n) {
		return
	}
	s := l.text(n)
	switch {
	case strings.IndexByte("$@%&*", s[0]) >= 0 && n.Symbol() != "FORMRBRACK":
		f.named[strings.TrimLeft(plainName(s), "$@%&*#")] = true
		if declares && !slices.Contains(f.declared, n) {
			f.declared = append(f.declared, n)
		}
	case s == "eval" || s == "evalbytes" || s == "CORE::eval" || s == "CORE::evalbytes":
		f.all = true
	case n.Symbol() == "THING" || n.Symbol() == "PMFUNC" || n.Symbol() == "FUNC" && !wordly(s) || n.Symbol() == "FORMRBRACK":
		if strings.HasPrefix(s, "<<") {
			from, to, ok := l.hereBody(l.at+n.Span().Start, s)
			f.all = f.all || !ok
			s = string(l.file[from:to])
			f.text += s
		} else if n.Symbol() == "PMFUNC" && strings.Contains(quoted(s).flags, "e") {
			f.all = f.all || strings.Count(quoted(s).flags, "e") > 1 || strings.Contains(s, "#")
		}
		if _, ok := constantString(s); strings.Contains(s, "<<") && !ok { // code in it may open a here-document, whose body is elsewhere
			f.all, f.whole = true, true
		}
		f.all = f.all || (codeIn.MatchString(s) || n.Symbol() == "FORMRBRACK") && (strings.Contains(s, "#") || evals.MatchString(s))
		for _, x := range mentioned.FindAllStringSubmatch(s, -1) {
			f.named[x[1]] = true
		}
	}
}

// notDone stands in for the code from byte start to end of the text that is read, which is not lowered yet and may do
// anything with what m has. It may give anything, keep a name for each variable, run any code and leave the loops
// around it.
func (l *lowerer) notDone(start, end int, m mention, ctx Context) Operand {
	if strings.Contains(m.text, "sub") { // a sub in it may be called before it
		for _, v := range m.vars {
			l.Program.vars[v].early = l.Program.vars[v].early || !l.quiet
		}
	}
	l.input = l.input || inputs.MatchString(m.text) && !l.quiet
	if v := l.args(); v != 0 {
		m.vars = append(slices.Clip(m.vars), v)
	}
	writes := m.vars
	if len(l.groups) > 0 && !l.quiet {
		writes = append(slices.Clip(writes), l.groupPlaces()...)
		l.matches++
	}
	l.topics = true
	l.globs = l.globs || !l.quiet && (strings.Contains(m.text, "*{") || strings.Contains(m.text, "ISA") || globWrite.MatchString(m.text))
	id := l.add(Op{Kind: opNotDone, Context: ctx, Start: l.at + start, End: l.at + end, writes: writes, lends: m.vars, runs: runsAny,
		names: stands{other: true}})
	for q := range l.questions {
		if at := l.questions[q].Byte; l.at+start <= at && at < l.at+end {
			l.asked[q] = append(l.asked[q], id)
		}
	}
	l.anyJump(none)
	return result(id)
}

// notDoneNode is notDone for n. scoped is whether what n declares ends with it.
func (l *lowerer) notDoneNode(n node, scoped bool, ctx Context) Operand {
	if ctx == tailContext {
		x := l.notDoneNode(n, scoped, ListContext)
		l.giveBack(n, true, func(Context) Operand { return x })
		return Operand{}
	}
	m := l.mentions(n)
	x := l.notDone(n.Span().Start, n.Span().End, m, ctx)
	if !scoped {
		for _, d := range m.declared {
			if v := l.declare(l.text(d), l.at+d.Span().Start); v != none {
				l.Program.vars[v].any = true
			}
		}
	}
	return x
}

// evalString stands in for code that is made at run time, and has x, if anything, for its text.
func (l *lowerer) evalString(n node, ctx Context, x ...Operand) Operand {
	vs := l.inSight()
	l.input = l.input || !l.quiet
	// a text that is known and has none of these words puts no sub anywhere
	l.globs = l.globs || !l.quiet && (len(x) != 1 || x[0].kind != literal || putsSubs.MatchString(x[0].fixed.text))
	l.topics = true
	id := l.emit(n, Op{Kind: opNotDone, Name: "eval", Args: x, Context: ctx, writes: vs, lends: vs, runs: runsAny, wants: wantedOf(coreSubs().Signatures["eval"], len(x))})
	l.anyJump(none)
	return result(id)
}

// anyJump notes that what was just done, by code that is not followed or by the call that it is given, may leave each loop
// around it, or go on.
func (l *lowerer) anyJump(call OpID) {
	loops := l.loop
	for loops != nil && loops.kind >= aGiven {
		loops = loops.outer
	}
	if loops == nil {
		l.strays = l.strays || !l.quiet && call == none
	}
	if l.quiet || l.loop == nil {
		return
	}
	if call == none {
		l.leaps++
	} else {
		l.callLeaps++
	}
	on := l.newBlock()
	out := func(j *jumps, call OpID, holds uint8) {
		to := []blockID{j.next, j.last, j.redone}
		if j.kind >= aGiven {
			to = to[:1]
		}
		for _, b := range to {
			l.edge(b, call, holds)
		}
	}
	back := map[*jumps]blockID{} // on the way to a loop that has the groups put back
	for j := l.loop; j != nil; j = j.outer {
		if len(l.groups) > 0 && l.matches > j.from.matches {
			back[j] = l.newBlock()
			l.edge(back[j], call, strays)
			continue
		}
		out(j, call, strays)
	}
	l.jump(on)
	for j := l.loop; j != nil && len(back) > 0; j = j.outer {
		if b, ok := back[j]; ok {
			l.start(b)
			l.add(l.putsBack(j.from))
			out(j, none, 0)
			l.stop()
		}
	}
	l.start(on)
}

// inSight is every variable that code run here by an eval of a string may name.
func (l *lowerer) inSight() []varID {
	var vs []varID
	seen := map[string]bool{}
	for x := l.scope; x != nil && l.work <= maxSteps; x = x.next { // past that nobody reads the types
		l.work++
		l.halt.step()
		if !seen[x.text] && x.v > 0 && l.Program.vars[x.v].sigil != '&' {
			vs = append(vs, x.v)
		}
		seen[x.text] = true
	}
	if v := l.args(); v != 0 {
		vs = append(vs, v)
	}
	return vs
}

// --- statements ---

// statements lowers the statements below n, which are those from byte from to byte to of the text. The value of the last
// is what it gives, where value asks for it.
func (l *lowerer) statements(n node, from, to int, ctx Context, value bool) Operand {
	within := l.within
	l.within = n
	defer func() { l.within = within }()
	var all []node
	for n = seq(n); n.Readings() == 1 && rule(n, 0) == "stmtseq ::= stmtseq fullstmt"; n = n.Child(0, 0) {
		all = append(all, n.Child(0, 1))
	}
	if n.Readings() > 1 {
		all = append(all, n)
	}
	slices.Reverse(all)
	end := len(all) - 1
	for value && end >= 0 && declaresOnly(all[end], ctx) {
		end--
	}
	var out Operand
	if value && end < 0 {
		out = l.nothing(n, ctx)
	}
	around := l.deferred
	l.deferred = nil
	defer func() { l.deferred = around }()
	for i, s := range all {
		l.answer(from, s.Span().Start)
		if last := value && i == end; last {
			out = l.statement(s, "", ctx, true)
		} else {
			l.statement(s, "", VoidContext, false)
		}
		from = s.Span().End
	}
	l.answer(from, to)
	if len(l.deferred) > 0 && value && ctx != tailContext {
		out = l.arm(n, out, ctx, everything) // it is there before them
	}
	for _, run := range slices.Backward(l.deferred) {
		run()
	}
	return out
}

// leaving starts code that runs what lowers where it is left, however that is. What it gives ends the code and lowers
// that.
func (l *lowerer) leaving(n node, what func()) func() {
	fails, leaps := l.caught(n, "leaving"), l.leaps+l.callLeaps
	return func() {
		end := l.newBlock()
		l.jump(end)
		fails()
		l.jump(end)
		l.start(end)
		from := len(l.ops)
		leaps = l.leaps + l.callLeaps - leaps
		what()
		l.dies(n) // goes on, where it was left so
		if leaps == 0 || l.quiet {
			return
		}
		l.Program.anytime = true // shortcut: where a jump leads does not say that this ran; follow the jumps when a program needs it
		for _, op := range l.ops[from:] {
			for _, v := range op.writes {
				l.Program.vars[v].any = true
			}
			if op.writesTo() {
				for _, ref := range l.operand(op.Args[0]).refs {
					if v := l.ops[ref].in; v != 0 {
						l.Program.vars[v].any = true
					}
				}
			}
		}
	}
}

// declaresOnly is whether n does nothing as it is passed, so that the value in ctx is that of the statement before it.
func declaresOnly(n node, ctx Context) bool {
	n = down(n, false)
	if n.Readings() != 1 {
		return false
	}
	switch name, _, _ := strings.Cut(rule(n, 0), " ::="); name {
	case "bare_statement_sub_signature", "bare_statement_sub_traditional", "bare_statement_utilize", "bare_statement_phaser", "bare_statement_format":
		return ctx != ListContext // perl gives nothing then, and calls what stands before in no context
	case "bare_statement_null", "bare_statement_package_declaration":
		return true
	}
	return false
}

// seq is the stmtseq in n, a block or a body.
func seq(n node) node {
	for n.Readings() == 1 && n.Symbol() != "stmtseq" {
		next := n
		for i := range n.Children(0) {
			if c := n.Child(0, i); c.Readings() > 0 && !empty(c) || c.Symbol() == "stmtseq" {
				next = c
			}
		}
		if next == n {
			break
		}
		n = next
	}
	return n
}

// answer puts in an opAsk for each question from byte from of the text to byte to, where the next statement starts.
func (l *lowerer) answer(from, to int) {
	for q := range l.questions {
		if at := l.questions[q].Byte - l.at; from <= at && at <= to && !l.quiet {
			l.asked[q] = append(l.asked[q], l.askAt(l.questions[q]))
		}
	}
}

// askAt is the operation that says what q's expression is here. The expression is parsed by itself and lowered with
// nothing that it writes.
func (l *lowerer) askAt(q Question) OpID {
	scope, quiet := l.scope, l.quiet
	l.quiet = true
	defer func() { l.scope, l.quiet = scope, quiet }()
	ctx := ScalarContext
	if q.List {
		ctx = ListContext
	}
	from := len(l.ops)
	x := l.piece(q.Expr, q.Byte, false, func(n node) Operand { return l.statements(n, 0, 0, ctx, true) })
	id := l.add(Op{Kind: opAsk, Context: ctx, Args: []Operand{x}, Start: q.Byte, End: q.Byte})
	for i := from; i < len(l.ops); i++ {
		l.ops[i].looks = true
	}
	return id
}

func (l *lowerer) nothing(n node, ctx Context) Operand {
	if ctx == tailContext {
		x := l.nothing(n, ListContext)
		l.giveBack(n, true, func(Context) Operand { return x })
		return x
	}
	t := one(Undef)
	if ctx == ListContext {
		t = list{}.typ()
	}
	return result(l.emit(n, Op{Kind: opMade, Type: t}))
}

// unknown is a value of which nothing is known.
func (l *lowerer) unknown(n node, ctx Context) Operand {
	if ctx == tailContext {
		x := l.made(n, anyList)
		l.giveBack(n, true, func(Context) Operand { return x })
		return x
	}
	return l.made(n, notKnown(nil, 0, &Op{Context: ctx}))
}

func (l *lowerer) made(n node, t Type) Operand {
	return result(l.emit(n, Op{Kind: opMade, Type: t}))
}

// block lowers a block with a scope of its own.
func (l *lowerer) block(n node, ctx Context, value bool) Operand {
	return l.scoped(n, func() Operand { return l.inside(n, ctx, value) })
}

// inside is block without what a match in it set being put back.
func (l *lowerer) inside(n node, ctx Context, value bool) Operand {
	scope, pkg, perhaps := l.scope, l.pkg, l.perhaps
	l.perhaps = false
	defer func() { l.scope, l.pkg, l.perhaps = scope, pkg, perhaps }()
	return l.statements(n, n.Span().Start, n.Span().End, ctx, value)
}

// turn lowers the block of a loop. The next turn finds what this one matched, but where then, a `continue` or a step,
// comes in between.
func (l *lowerer) turn(n, then node) {
	l.loop.body = n
	if empty(then) {
		l.inside(n, VoidContext, false)
		return
	}
	l.block(n, VoidContext, false)
}

func (l *lowerer) statement(n node, label string, ctx Context, value bool) Operand {
	n = down(n, false)
	if n.Readings() != 1 {
		return l.notDoneNode(n, false, ctx)
	}
	k := kids(n, 0)
	name, _, _ := strings.Cut(rule(n, 0), " ::=")
	switch name {
	case "labfullstmt":
		if l.gotos {
			l.labeled = true
			b := l.newBlock()
			l.blocks[b].entry = true
			l.labels = append(l.labels, target{l.text(k[0]), b})
			l.jump(b)
			l.start(b)
		}
		l.answer(k[0].Span().End, k[2].Span().Start)
		return l.statement(k[2], l.text(k[0]), ctx, value)
	case "bare_statement_expression":
		return l.expressionStatement(k[0], label, ctx, value)
	case "bare_statement_if", "bare_statement_unless":
		scope := l.scope
		defer func() { l.scope = scope }()
		return l.ifElse(n, k[3], k[5], k[6], name == "bare_statement_unless", ctx, value)
	case "bare_statement_while", "bare_statement_until":
		scope := l.scope
		l.scoped(n, func() Operand {
			l.while(n, label, k[3], name == "bare_statement_until", func() { l.turn(k[6], k[7]) }, func() { l.block(k[7], VoidContext, false) })
			return Operand{}
		})
		l.scope = scope
	case "bare_statement_for":
		scope := l.scope
		l.forLoop(n, k, label)
		l.scope = scope
	case "bare_statement_block":
		x := l.bareBlock(n, k[0], k[1], label, ctx, value)
		if value {
			return x
		}
	case "bare_statement_null":
	case "bare_statement_package_declaration", "bare_statement_class_declaration":
		l.enter(l.text(k[1]))
		l.byKeyword(n)
	case "bare_statement_package_definition", "bare_statement_class_definition":
		scope, pkg := l.scope, l.pkg
		l.enter(l.text(k[1]))
		l.byKeyword(n)
		in := k[len(k)-2]
		l.scoped(n, func() Operand { return l.statements(in, k[len(k)-4].Span().End, k[len(k)-1].Span().Start, ctx, value) })
		l.scope, l.pkg = scope, pkg
		if ctx == tailContext {
			return Operand{}
		}
	case "bare_statement_try_catch":
		from := l.now()
		ends := func() {}
		if !empty(k[6]) {
			ends = l.leaving(n, func() { l.block(kids(down(k[6], false), 0)[1], VoidContext, false) })
		}
		l.try(n, k, ctx, value)
		ends()
		l.putGroupsBack(n, from)
		if ctx == tailContext {
			return Operand{}
		}
		return l.made(n, anyList)
	case "bare_statement_field_declaration":
		l.field(k[0])
	case "bare_statement_sub_signature", "bare_statement_sub_traditional", "bare_statement_phaser":
		l.sub(n, true)
		l.fixedSub(n)
	case "bare_statement_utilize":
		l.pragma(l.text(k[0]), l.text(k[2]), k[len(k)-2])
		module := l.text(k[2])
		if aModule.MatchString(" "+module) && !l.packages[module] && (!l.facts(module).Declared || len(l.facts(module).Signatures["import"]) > 0) {
			l.wideIn[l.pkg] = true
		} else if l.packages[module] {
			l.importsOf = append(l.importsOf, [2]string{l.pkg, module})
		}
		if len(l.facts(module).Fills) > 0 { // and its import may do the same, as in `use Class::Struct Foo => [...]`
			if list := k[len(k)-2]; !empty(list) {
				words, ok := l.words(list)
				for _, t := range leaves(list) {
					if name := l.text(t); name != "(" {
						if l.packages[name] || bare.MatchString(name) && fatComma.Match(l.src[t.Span().End:]) {
							words = []string{name}
						}
						break
					}
				}
				if len(words) > 0 {
					l.fillsClass(Operand{kind: literal, fixed: text(words[0])})
				} else if !ok {
					l.anyClass = true
				}
			}
		}
		if !empty(k[len(k)-2]) {
			l.handsPackages(n, module)
			l.sub(n, true)
			l.imports(n)
		}
	case "bare_statement_yadayada":
		l.dies(n)
		l.leave()
	case "bare_statement_format": // a sub that a `write` calls
		l.inBody(true, false, func() { l.notDoneNode(n, true, VoidContext) })
	case "bare_statement_defer":
		scope, pkg := l.scope, l.pkg
		l.deferred = append(l.deferred, l.leaving(n, func() {
			after, now := l.scope, l.pkg
			l.scope, l.pkg = scope, pkg
			l.block(k[1], VoidContext, false)
			l.scope, l.pkg = after, now
		}))
	case "bare_statement_given":
		scope := l.scope
		defer func() { l.scope = scope }()
		return l.giving(n, k[3], k[5], ctx, value)
	case "bare_statement_when":
		scope := l.scope
		defer func() { l.scope = scope }()
		return l.when(n, k[3], k[5], ctx, value)
	case "bare_statement_default":
		return l.when(n, node{}, k[1], ctx, value)
	default: // what a plugin adds
		return l.notDoneNode(n, true, ctx)
	}
	if value { // that of a statement before it, or whatever it left behind
		return l.unknown(n, ctx)
	}
	return Operand{}
}

// expressionStatement lowers n, a sideff that has label.
func (l *lowerer) expressionStatement(n node, label string, ctx Context, value bool) Operand {
	for n.Readings() == 1 && n.Symbol() != "sideff" && n.Children(0) == 1 {
		n = n.Child(0, 0)
	}
	if n.Readings() != 1 {
		return l.notDoneNode(n, false, ctx)
	}
	start := OpID(len(l.ops))
	defer func() { l.changedTwice(start) }()
	if n.Symbol() != "sideff" || n.Children(0) == 1 {
		if x := down(n, false); l.arms == 0 && !l.perhaps && ctx != tailContext { // nothing around it says whether it runs
			if is(x, "termbinop ::= term ASSIGNOP term") && l.text(x.Child(0, 1)) == "=" {
				x = down(x.Child(0, 0), false)
			}
			if is(x, "term ::= KW_LOCAL term") {
				l.own = x
			}
		}
		return l.last(n, ctx)
	}
	x, how, c := n.Child(0, 0), n.Child(0, 1).Symbol(), n.Child(0, 2)
	outer := l.scope
	switch how {
	case "KW_IF", "KW_UNLESS":
		return l.ifElse(n, c, x, node{}, how == "KW_UNLESS", ctx, value)
	case "KW_WHILE", "KW_UNTIL":
		if is(down(x, false), "termdo ::= KW_DO block") {
			l.doWhile(n, x, c, how == "KW_UNTIL")
			start = OpID(len(l.ops)) // it is as many statements as it has
		} else {
			l.while(n, label, c, how == "KW_UNTIL", func() { l.mayRun(func() { l.expr(x, VoidContext) }) }, func() {})
		}
	case "KW_FOR":
		var stay []*name // only `$_` ends with the loop
		list := l.exprs(c)
		outer = l.scope // no turn clears what the list declares
		l.foreach(n, label, []loopName{{text: "$_", at: l.at + n.Span().Start}}, list, func() {
			in := l.scope
			l.mayRun(func() { l.expr(x, VoidContext) })
			for y := l.scope; y != in; y = y.next {
				stay = append(stay, y)
			}
		}, func() {})
		for _, y := range slices.Backward(stay) {
			l.bring(y.text, y.v)
		}
	case "KW_WHEN":
		return l.when(n, c, x, ctx, value)
	default:
		return l.notDoneNode(n, false, ctx)
	}
	l.cleared(n, outer)
	if value { // that of a statement before it, or whatever it left behind
		return l.unknown(n, ctx)
	}
	return Operand{}
}

// cleared notes that each `my` since outer, in a loop that has no block, is as new: a turn ends with it, as with a block's.
func (l *lowerer) cleared(n node, outer *name) {
	for y := l.scope; y != outer; y = y.next {
		if y.v != none && !l.Program.vars[y.v].global && !l.quiet {
			l.emit(n, Op{Kind: opDeclare, Type: one(Undef), writes: []varID{y.v}, sure: true})
		}
	}
}

// last lowers n, whose value is that of the sub where it is the last statement of one.
func (l *lowerer) last(n node, ctx Context) Operand {
	if ctx != tailContext {
		return l.expr(n, ctx)
	}
	l.giveBack(n, l.single(n) || returnsFirst.MatchString(l.text(n)), func(ctx Context) Operand { return l.expr(n, ctx) })
	return Operand{}
}

// changedTwice notes each variable that the operations from start on, one statement, change more than once with a `++` or `--`
// among them: perl says nothing of the order. Those on two sides of a test are in different blocks, and in order.
func (l *lowerer) changedTwice(start OpID) {
	s := span{start, OpID(len(l.ops))}
	steps := func(op *Op) bool {
		return op.Kind == opOperator && (op.Name == "++" || op.Name == "--") && op.Args[0].kind == variable
	}
	if !slices.ContainsFunc(l.ops[s.start:s.end], func(op Op) bool { return steps(&op) }) {
		return
	}
	type key struct {
		v varID
		b blockID
	}
	writes, stepped := map[key]int{}, map[key]bool{}
	for id := s.start; id < s.end; id++ {
		op := &l.ops[id]
		if steps(op) {
			stepped[key{op.Args[0].v, op.block}] = true
		}
		for _, v := range op.writes {
			writes[key{v, op.block}]++
		}
	}
	for k := range stepped {
		if writes[k] > 1 {
			l.twice[k.v] = append(l.twice[k.v], s)
		}
	}
}

// ifElse lowers `if`, an `elsif` or `else` in rest, and the statement with a modifier. Where it is the last of a block
// whose value is asked for, its value is that of the arm that runs, or of the test.
func (l *lowerer) ifElse(n, cond, body, rest node, not bool, ctx Context, value bool) Operand {
	yes, no, end := l.newBlock(), l.newBlock(), l.newBlock()
	if not {
		l.cond(cond, no, yes)
	} else {
		l.cond(cond, yes, no)
	}
	test := l.test
	var arms []Operand
	// The arm's own edge into end is from the block that its value is in.
	finish := func(x Operand) {
		if value && ctx != tailContext {
			arms = append(arms, l.arm(n, x, ctx, everything))
		}
		l.jump(end)
	}
	l.start(yes)
	if body.Symbol() == "mblock" {
		finish(l.block(body, ctx, value))
	} else {
		l.mayRun(func() { finish(l.last(body, ctx)) })
	}
	l.start(no)
	switch {
	case rest == node{} || empty(rest):
		if !value {
			finish(Operand{})
			break
		}
		if ctx != tailContext {
			finish(l.tested(n, cond, test, not, ctx))
			break
		}
		x := l.tested(n, cond, test, not, ScalarContext)
		l.giveBack(n, true, func(Context) Operand { return x })
		l.jump(end)
	case rest.Children(0) == 2: // else BLOCK
		finish(l.block(rest.Child(0, 1), ctx, value))
	default: // elsif
		k := kids(rest, 0)
		finish(l.ifElse(rest, k[2], k[4], k[5], false, ctx, value))
	}
	l.start(end)
	if !value || ctx == tailContext {
		return Operand{}
	}
	return l.choice(n, arms, ctx)
}

// tested is the value of the test cond, whose last operation is test, where it holds or where it fails. shortcut: that of
// `&&` and `||`, and of what a module's sub or `ref` said, may be anything; upgrade when a program needs it.
func (l *lowerer) tested(n, cond node, test OpID, holds bool, ctx Context) Operand {
	left, truly := 1, False
	if holds {
		left, truly = 0, True
	}
	if c := l.lookAt(cond); c != nil {
		return Operand{kind: literal, fixed: c}
	}
	switch c := down(cond, true); {
	case is(c, "termunop ::= PERLY_EXCLAMATION_MARK term") || is(c, "term ::= NOTOP listexpr") && !l.isSub("not"):
		return l.made(n, one(truly))
	case is(c, "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term", "expr ::= expr OROP expr", "termbinop ::= term OROR term"):
		return l.made(n, one(Scalar))
	}
	switch op := l.ops[test]; {
	case l.overloads && op.Kind == opTest && op.Args[0].kind == resultOf: // as in held
		return l.made(n, one(Scalar))
	case op.Kind == opTurns:
		return l.made(n, one(Int))
	case op.Keep == truth:
		return l.after(n, test, op.Args[0], ctx, truth[left])
	case op.Keep == isDefined:
		return l.made(n, one(truly))
	}
	return l.made(n, one(Scalar))
}

// looping lowers what is inside a loop, whose jumps go where j says, and notes its operations as run many times.
func (l *lowerer) looping(j jumps, inside func()) {
	start := OpID(len(l.ops))
	j.outer = l.loop
	l.loop = &j
	inside()
	l.loop = j.outer
	l.repeated(start)
}

// repeated notes the operations from start on as a loop, in place of the loops inside it.
func (l *lowerer) repeated(start OpID) {
	for len(l.loops) > 0 && l.loops[len(l.loops)-1].start >= start {
		l.loops = l.loops[:len(l.loops)-1]
	}
	l.loops = append(l.loops, span{start, OpID(len(l.ops))})
}

// while lowers a loop with a test before each turn.
func (l *lowerer) while(n node, label string, cond node, not bool, body, step func()) {
	head, turn, next, end := l.newBlock(), l.newBlock(), l.newBlock(), l.newBlock()
	from := l.now()
	l.jump(head)
	l.looping(jumps{label: label, next: next, last: end, redone: turn, from: from}, func() {
		l.start(head)
		switch {
		case empty(cond):
			l.jump(turn)
		case not:
			l.cond(cond, end, turn)
		default:
			l.whileCond(cond, turn, end)
		}
		l.start(turn)
		body()
		l.jump(next)
		l.start(next)
		step()
		l.jump(head)
	})
	l.start(end)
}

func (l *lowerer) doWhile(n, body, cond node, not bool) {
	turn, end := l.newBlock(), l.newBlock()
	l.jump(turn)
	start := OpID(len(l.ops))
	l.start(turn)
	l.expr(body, VoidContext)
	test := OpID(len(l.ops))
	defer func() { l.changedTwice(test) }()
	if not {
		l.cond(cond, end, turn)
	} else {
		l.cond(cond, turn, end)
	}
	l.repeated(start)
	l.start(end)
}

// bareBlock lowers a block that stands as a statement: a loop of one turn, but for a redo. Its value is what its last
// statement gives, and not known where a `last` leaves it.
func (l *lowerer) bareBlock(n, body, cont node, label string, ctx Context, value bool) Operand {
	turn, next, end := l.newBlock(), l.newBlock(), l.newBlock()
	from := l.now()
	l.jump(turn)
	start := OpID(len(l.ops))
	l.loop = &jumps{label: label, next: next, last: end, redone: turn, from: from, outer: l.loop}
	l.start(turn)
	x := l.block(body, ctx, value)
	if value && ctx != tailContext {
		x = l.arm(n, x, ctx, everything)
	}
	l.loop = l.loop.outer
	l.jump(next)
	l.start(next)
	l.block(cont, VoidContext, false)
	l.jump(end)
	if len(l.blocks[turn].preds) > 1 {
		l.repeated(start)
	}
	l.start(end)
	if value && len(l.blocks[end].preds)+len(l.blocks[next].preds) > 2 {
		if ctx == tailContext {
			return l.unknown(n, ctx)
		}
		if ctx == ListContext {
			return l.made(n, anyList)
		}
		return l.made(n, one(Scalar))
	}
	return x
}

// loopName is a variable of a foreach: its name and the byte that tells it from others of the name.
type loopName struct {
	text string
	at   int
	my   bool
}

func (l *lowerer) forLoop(n node, k []node, label string) {
	var names []loopName
	var list, block, cont node
	switch rule(n, 0) {
	case "bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mnexpr PERLY_SEMICOLON texpr PERLY_SEMICOLON mintro mnexpr PERLY_PAREN_CLOSE mblock":
		if !empty(k[3]) {
			l.expressionStatement(k[3], "", VoidContext, false)
		}
		l.scoped(n, func() Operand {
			l.while(n, label, k[5], false, func() { l.turn(k[10], k[8]) }, func() {
				if !empty(k[8]) {
					l.expressionStatement(k[8], "", VoidContext, false)
				}
			})
			return Operand{}
		})
		return
	case "bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":
		names = []loopName{{text: "$_", at: l.at + n.Span().Start}}
		list, block, cont = k[3], k[5], k[6]
	case "bare_statement_for ::= KW_FOR scalar PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":
		names = l.loopNames(k[1])
		if len(names) == 1 {
			v, ok := l.find(names[0].text)
			names[0].my = ok && !l.Program.vars[v].global && !l.Program.vars[v].topic
		}
		list, block, cont = k[4], k[6], k[7]
	case "bare_statement_for ::= KW_FOR KW_MY remember my_scalar PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont":
		names = l.loopNames(k[3])
		if len(names) == 1 {
			names[0].my = l.text(k[1]) != "our"
		}
		list, block, cont = k[5], k[7], k[8]
	case "bare_statement_for ::= KW_FOR KW_MY remember PERLY_PAREN_OPEN my_list_of_itervars PERLY_PAREN_CLOSE PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock cont":
		names = l.loopNames(k[4])
		for i := range names {
			names[i].my = true
		}
		list, block, cont = k[7], k[9], k[10]
	}
	if len(names) == 0 { // over references, `foreach \my $x`
		l.notDoneNode(n, true, VoidContext)
		return
	}
	l.foreach(n, label, names, l.exprs(list), func() { l.turn(block, cont) }, func() { l.block(cont, VoidContext, false) })
}

// loopNames is the scalars named in n, or none where there is anything else.
func (l *lowerer) loopNames(n node) []loopName {
	if n.Readings() == 0 {
		if n.Symbol() != "PERLY_DOLLAR" {
			return nil
		}
		return []loopName{{text: l.text(n), at: l.at + n.Span().Start}}
	}
	if n.Readings() > 1 || strings.Contains(rule(n, 0), "REFGEN") {
		return nil
	}
	var out []loopName
	for _, c := range kids(n, 0) {
		if c.Symbol() == "PERLY_COMMA" {
			continue
		}
		more := l.loopNames(c)
		if more == nil {
			return nil
		}
		out = append(out, more...)
	}
	return out
}

// foreach lowers a loop over items. Its variables are other names for what stands there, and each turn starts with what
// that has then.
func (l *lowerer) foreach(n node, label string, names []loopName, items []Operand, body, cont func()) {
	from := l.now()
	defer func() { l.putGroupsBack(n, from) }()
	list := result(l.emit(n, Op{Kind: opList, Context: ListContext, Args: items}))
	least := 1
	for _, x := range items {
		if names[0].at < 0 { // the comparison of a sort: `{ $a cmp $b }` makes nothing
			l.mayMake(n, x)
		} else {
			l.makes(n, x)
		}
	}
	if names[0].at < 0 { // one value is compared to nothing
		least = 2
	}
	l.lendsEnd(n, items)
	head, turn, next, end := l.newBlock(), l.newBlock(), l.newBlock(), l.newBlock()
	some := l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: least})
	l.branch(some, head, end)
	scope := l.scope
	kind := aLoop
	if names[0].text == "$_" && !names[0].my {
		kind = aTopicLoop
	}
	l.looping(jumps{label: label, next: next, last: end, redone: turn, from: from, kind: kind}, func() {
		l.start(head)
		l.standIn(n, names, items)
		l.jump(turn)
		l.start(turn)
		body()
		l.jump(next)
		l.start(next)
		cont()
		more := l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: len(names) + 1})
		l.edge(head, more, 0)
		if len(items) == 1 { // perl looks at an array that stands alone before each turn, and else at what the list was
			l.edge(head, l.emit(n, Op{Kind: opTurns, Name: "grown", Args: items}), 0)
		}
		l.jump(end)
	})
	l.scope = scope
	for id := l.blocks[head].start; !l.quiet && id < l.blocks[head].end; id++ {
		l.ops[id].until = OpID(len(l.ops))
	}
	l.start(end)
}

// standIn makes names other names for what a turn of n has of items.
func (l *lowerer) standIn(n node, names []loopName, items []Operand) {
	over := l.union(items)
	overInput := l.overInput(items)
	for i, x := range names {
		if !x.my {
			if v := l.global(plainName(x.text), false); v != 0 { // other code finds the values by its name
				l.Program.vars[v].any, l.Program.vars[v].aliased, l.topics = true, true, true
			} else {
				l.topics = l.topics || !aTopic.MatchString(plainName(x.text))
			}
		}
		v := l.declare(x.text, x.at)
		if v == none {
			continue
		}
		it := &l.Program.vars[v]
		it.absent = i > 0 || slices.ContainsFunc(over.vars, func(v varID) bool { return l.Program.vars[v].absent })
		it.standsFor, it.topic, it.overInput = over, !x.my, overInput
		op := Op{Kind: opTurn, Args: items, Index: i, Step: len(names), writes: []varID{v}, sure: true}
		if over.other || len(over.refs) > 0 || !x.my { // other code reaches it, or what it stands for, by a name
			op.lends = []varID{v}
		}
		l.emit(n, op)
		if at, end := x.at-l.at, x.at-l.at+len(x.text); at >= 0 && end <= len(l.src) && string(l.src[at:end]) == x.text && !l.quiet { // as written
			l.values = append(l.values, valueAt{Operand: Operand{kind: variable, v: v, start: x.at, end: x.at + len(x.text)}, block: l.cur, at: OpID(len(l.ops)), keep: everything})
		}
	}
}

// giving lowers `given`: `$_` is another name for what it is given, and an array or a hash is given by reference.
func (l *lowerer) giving(n, of, body node, ctx Context, value bool) Operand {
	from := l.now()
	item := l.matchable(of)
	l.standIn(n, []loopName{{text: "$_", at: l.at + n.Span().Start}}, []Operand{item})
	other, end := l.newBlock(), l.newBlock()
	j := &jumps{next: other, last: end, from: from, outer: l.loop, kind: aGiven, ctx: ctx, value: value}
	l.loop = j
	l.out(n, j, l.block(body, ctx, value))
	l.loop = j.outer
	if len(l.blocks[other].preds) > 0 {
		l.start(other)
		var x Operand
		if value {
			x = l.unknown(n, ctx)
		}
		l.out(n, j, x)
	}
	l.start(end)
	l.putGroupsBack(n, from)
	if !value || ctx == tailContext {
		return Operand{}
	}
	return l.choice(n, j.arms, ctx)
}

// out ends the given that j is with x.
func (l *lowerer) out(n node, j *jumps, x Operand) {
	if j.value && j.ctx != tailContext {
		j.arms = append(j.arms, l.arm(n, x, j.ctx, everything))
	}
	l.jump(j.last)
}

// when lowers `when` and, where cond is none, `default`. After its body it leaves the given around it, or goes to the next
// turn of a loop over `$_`; with neither here, it is that of a caller.
func (l *lowerer) when(n, cond, body node, ctx Context, value bool) Operand {
	yes, no := l.newBlock(), l.newBlock()
	switch {
	case cond == node{}:
		l.jump(yes)
	case l.isTest(cond):
		l.cond(cond, yes, no)
	default:
		x := l.smartly(n, l.topic(n), cond)
		l.holds(n, x, yes, no, 0, nil)
	}
	l.start(yes)
	to, loop := l.topicalizer()
	in, lost := VoidContext, l.lost // where nothing around it says what is asked for, it is the same as of the sub
	switch {
	case l.ret != nil:
		in = l.ret.ctx
	case l.bodies[l.body].code != 0:
		in = tailContext
	}
	switch {
	case to == nil:
		l.dies(n)
	case value && ctx != VoidContext:
		in = ctx
	case loop != nil && loop.body == l.within: // perl has nothing that says what is asked for
		in = ScalarContext
	case loop == nil && to.value && to.ctx != VoidContext:
		in = to.ctx
	default:
		l.lost = true
	}
	l.loop = &jumps{next: no, from: l.now(), outer: l.loop, kind: aWhen}
	var x Operand
	if body.Symbol() == "mblock" || body.Symbol() == "block" {
		x = l.block(body, in, in != VoidContext)
	} else {
		l.mayRun(func() { x = l.last(body, in) })
	}
	l.lost = lost
	l.loop = l.loop.outer
	switch {
	case to == nil:
		l.dies(n) // only now, but the body may be left before its end
		l.leaps++
		l.strays = l.strays || !l.quiet
		l.stop()
	case to.kind == aGiven && loop == nil:
		if to.value && to.ctx == tailContext && in != tailContext { // in a `do`
			l.giveBack(n, true, func(Context) Operand { return x })
		} else if to.value && to.ctx == VoidContext && in == tailContext {
			x = l.nothing(n, VoidContext)
		}
		l.out(n, to, x)
	default:
		l.putGroupsBack(n, to.from)
		l.jump(to.next)
	}
	l.start(no)
	if value {
		return l.nothing(n, ctx)
	}
	return Operand{}
}

// topicalizer is the given or the loop over `$_` that a `when` here leaves, and the innermost loop that it leaves with it.
func (l *lowerer) topicalizer() (to, loop *jumps) {
	for to = l.loop; to != nil; to = to.outer {
		if to.kind <= aTopicLoop && loop == nil {
			loop = to
		}
		if to.kind == aTopicLoop || to.kind == aGiven {
			break
		}
	}
	return to, loop
}

// breakOut lowers `break`, and `continue` without a block.
func (l *lowerer) breakOut(n node, how string) {
	l.leaps++
	l.dies(n) // where there is nothing to leave
	to, loop := l.topicalizer()
	if how == "continue" {
		for to = l.loop; to != nil && to.kind != aWhen; to = to.outer {
		}
	}
	switch {
	case to == nil:
		l.strays = l.strays || !l.quiet
		l.leave()
		return
	case to.kind == aTopicLoop: // perl breaks out of none
		l.leave()
		return
	case to.kind == aGiven && loop == nil:
		var x Operand
		if to.value {
			x = l.nothing(n, to.ctx)
		}
		l.out(n, to, x)
	default:
		l.putGroupsBack(n, to.from)
		l.jump(to.next)
	}
	l.start(l.newBlock())
}

// lendsEnd has out the array of each `$#a` among items, which are lent: a write to that by another name is not followed.
func (l *lowerer) lendsEnd(n node, items []Operand) {
	for _, x := range items {
		if x.kind != resultOf {
			continue
		}
		switch op := l.ops[x.op]; {
		case op.Kind == opMade && op.Name == "$#":
			l.emit(n, Op{Kind: opMade, Args: op.Args, Type: one(Void), lends: l.lendsOf(l.operand(op.Args[0])), loses: true})
		case op.Kind == opList || op.Kind == opArm || op.Kind == opChoice:
			l.lendsEnd(n, op.Args)
		}
	}
}

func (l *lowerer) overInput(items []Operand) bool {
	return slices.ContainsFunc(items, func(o Operand) bool {
		if o.kind == variable {
			return l.Program.vars[o.v].overInput
		}
		return o.kind == resultOf && l.ops[o.op].in != 0 && l.Program.vars[l.ops[o.op].in].input
	})
}

// jumpOut lowers last, next, redo and goto.
func (l *lowerer) jumpOut(n node, how, label string) {
	l.leaps++
	l.dies(n) // where there is no such label or loop
	if how == "goto" || how == "dump" {
		l.gone = append(l.gone, target{label, l.cur})
		l.leave() // a label it may reach is entered from outside, or joinLabels says from where
		return
	}
	for j := l.loop; j != nil; j = j.outer {
		if j.kind >= aGiven || label != "" && j.label != label {
			continue
		}
		l.putGroupsBack(n, j.from)
		l.jump(map[string]blockID{"next": j.next, "last": j.last, "redo": j.redone}[how])
		l.start(l.newBlock())
		return
	}
	l.strays = true // it leaves the sub for a loop of a caller, which perl warns of
	l.leave()
}

// target is a label and the block that starts at it, or that goes to it.
type target struct {
	label string
	block blockID
}

// joinLabels has a label entered from the gotos that name it, where each goto of the program is known and those are in the
// sub of the label. all is how many gotos the source has.
func (l *lowerer) joinLabels(all int) {
	for _, plain := range l.jumped {
		if !plain {
			return
		}
	}
	if len(l.jumped) != all {
		return
	}
	for _, to := range l.labels {
		b := &l.blocks[to.block]
		if slices.ContainsFunc(l.gone, func(from target) bool { return from.label == to.label && l.blocks[from.block].body != b.body }) {
			continue
		}
		b.entry = false
		for _, from := range l.gone {
			if from.label == to.label {
				b.preds = append(b.preds, edge{from: from.block, test: none})
			}
		}
	}
}

// --- subs ---

// sub lowers the body of n, a sub or a phaser. named is whether it can be called before the code above it has run. It is
// the place of a sub that has no name, or 0.
func (l *lowerer) sub(n node, named bool) varID {
	if len(l.unread) > 0 && strings.Contains(l.text(n), "use") { // one in it goes for the code after it, which is lowered first
		l.mentions(n)
	}
	if l.quiet {
		if named {
			return 0
		}
		v := l.site('&')
		l.Program.vars[v].unknown = true
		return v
	}
	at := l.at + n.Span().Start
	if v, ok := l.anons[at]; ok && !named {
		return v
	}
	code := varID(0)
	b := bodyOf(n)
	lexical := lexicalSub.MatchString(l.text(n))
	if !named {
		code = l.site('&')
		l.anons[at] = code
	} else if strings.HasPrefix(rule(n, 0), "bare_statement_sub") {
		for _, c := range kids(n, 0) {
			if c.Symbol() != "subname" {
				continue
			}
			name := l.text(c)
			if lexical {
				if v, ok := l.seek("&" + name); ok && b != (node{}) && v > 0 && len(l.Program.vars[v].codes) == 0 {
					code = v // declared before
				} else {
					code = l.site('&')
					l.bring("&"+name, code)
				}
			} else {
				code = l.codeNamed(name)
			}
			if code == 0 { // the name is not followed, and the class has it
				full := qualify(colons(name), l.pkg)
				l.wideIn[full[:strings.LastIndex(full, "::")]] = true
			}
			l.met = append(l.met, name[strings.LastIndex(name, ":")+1:])
			break
		}
		if head, _, _ := strings.Cut(l.text(n), "{"); code != 0 && prototype.MatchString(head) {
			l.Program.vars[code].proto = true
		}
	}
	if k := l.keywords[l.pkg]; k != nil && code == 0 && l.isMethod(n) { // an ADJUST block
		code = l.site('&')
		k.adjusts = append(k.adjusts, code)
	}
	text, some := l.protoOf(n)
	if some && code != 0 {
		l.Program.vars[code].proto = true
	}
	if named && code != 0 && l.named[code] == 0 {
		l.named[code] = l.at + n.Span().End
	}
	if named && some && code != 0 {
		l.protos[code] = proto{text: text, end: l.at + n.Span().End}
	}
	if x := &l.Program.vars[code]; named && code != 0 && strings.HasPrefix(n.Symbol(), "bare_statement_sub") {
		x.written, x.empty = x.written || b != (node{}), x.empty || b == (node{})
	}
	if b == (node{}) && n.Symbol() != "bare_statement_utilize" {
		return code
	}
	in := l.subIn
	if named {
		in = l.Program.vars[code].name
	}
	id := l.inBody(named && !lexical, named && runsEarly.MatchString(l.text(n)), func() {
		l.subIn = in
		l.bring("$_", none)
		if head, _, _ := strings.Cut(l.text(n), "{"); strings.Contains(head, "lvalue") { // what it gives may be written
			l.emit(n, Op{Kind: opMade, lends: l.inSight(), Type: one(Void), loses: true})
		}
		l.signature(n)
		switch {
		case n.Symbol() == "bare_statement_utilize":
			module := l.text(n.Child(0, 2))
			if module == "constant" && l.constants(n) {
				return
			}
			args := l.exprs(n.Child(0, n.Children(0)-2))
			switch {
			case module == "parent" || module == "base":
				l.inherits(n, args)
			case module == "overload" && strings.HasPrefix(l.text(n), "use") && l.overloading(args):
				if l.strangers || asksOverloads.Match(l.file) {
					l.emit(n, Op{Kind: opBuiltin, Name: "use", Args: args, loses: true})
				}
			case l.packages[module]: // one of the file's own has its import here
				how := map[bool]string{true: "::unimport", false: "::import"}[strings.HasPrefix(l.text(n), "no")]
				l.call(n, append([]Operand{l.made(n, one(Str))}, args...), VoidContext, module+how)
			default: // which keeps it and may call it, as overload does
				l.globs = l.globs || module == "overload" && !l.quiet // any of its subs may be one
				if module == "constant" {
					l.wideIn[l.pkg] = true
				}
				l.emit(n, Op{Kind: opBuiltin, Name: "use", Args: args, lends: l.lendsOf(l.union(args)), loses: true})
			}
		case l.bodies[l.body].code != 0:
			l.statements(b, b.Span().Start, b.Span().End, tailContext, true)
		default:
			l.statements(b, b.Span().Start, b.Span().End, VoidContext, false)
		}
	})
	if l.bodies[id].code = code; code != 0 {
		l.bodies[id].mine = l.newCell(cell{sigil: ':', body: id})
	}
	name := l.Program.vars[code].name
	name = name[strings.LastIndex(name, ":")+1:]
	switch {
	case n.Readings() > 1:
	case some && text == "$$":
		l.bodies[id].compares = byArgs
	case some || !named || l.heads[name] == "" && l.said[name] == 1:
		l.bodies[id].compares = byTopics
	}
	if code != 0 {
		l.Program.vars[code].codes = append(l.Program.vars[code].codes, id)
	}
	return code
}

// nameOfSub is what perl calls the sub n where it complains of a call.
func (l *lowerer) nameOfSub(n node) string {
	name := ""
	if strings.HasPrefix(rule(n, 0), "bare_statement_sub") {
		for _, c := range kids(n, 0) {
			if c.Symbol() == "subname" {
				name = colons(l.text(c))
			}
		}
	}
	switch {
	case name == "":
		return l.pkg + "::__ANON__"
	case strings.HasPrefix(name, "::"):
		return "main" + name
	case strings.Contains(name, "::"):
		return name
	}
	return l.pkg + "::" + name
}

var lexicalSub = regexp.MustCompile(`^(?:my|state)\b`)

// protoOf is the prototype of the sub n, if it has one.
func (l *lowerer) protoOf(n node) (text string, some bool) {
	b := bodyOf(n)
	for _, k := range kids(n, 0) {
		if b != (node{}) && k.Span().Start >= b.Span().Start { // which may be long
			break
		}
		for _, c := range leaves(k) {
			if c.Symbol() == "PROTOTYPE" {
				return blank.ReplaceAllString(strings.Trim(l.text(c), "()"), ""), true
			}
		}
	}
	return "", false
}

// inBody has inside lower code that others run, as a body of its own, once the code around it is lowered.
func (l *lowerer) inBody(named, early bool, inside func()) bodyID {
	if l.quiet {
		return 0
	}
	src, at, scope, depth, pkg := l.src, l.at, l.scope, l.depth, l.pkg
	l.bodies = append(l.bodies, body{parent: l.body, named: named, early: early})
	id := bodyID(len(l.bodies) - 1)
	l.later = append(l.later, func() {
		l.src, l.at, l.scope, l.depth, l.pkg = src, at, scope, depth, pkg
		l.loop, l.assigned, l.ret, l.lost, l.twofold, l.perhaps = nil, false, nil, false, 0, false
		l.start(l.entry(id))
		inside()
		l.stop()
	})
	return id
}

// runsEarly is a phaser, a `use`, or a sub that a `use` calls.
var runsEarly = regexp.MustCompile(`^(?:sub\s+)?(?:BEGIN|UNITCHECK|CHECK|INIT|END|use|no|import|unimport|VERSION)\b`)

// bodyOf is the subbody or sigsubbody below n, or none for a sub that is only named.
func bodyOf(n node) node {
	if n.Symbol() == "block" { // it is given to a sub, as one
		return n
	}
	for i := range n.Children(0) {
		c := n.Child(0, i)
		switch c.Symbol() {
		case "subbody", "sigsubbody":
			return c
		case "optsubbody", "optsigsubbody":
			if c.Readings() == 1 && c.Child(0, 0).Readings() == 1 {
				return c.Child(0, 0)
			}
		}
	}
	return node{}
}

// signature declares the parameters of n's sub, and a method's $self, and writes the arguments to them.
func (l *lowerer) signature(n node) {
	i, some := 0, 0 // how many arguments stand before the next one, and 2 where it is some of what follows them, by name
	before := 0     // the object, in what a call gives
	b := bodyOf(n)
	if l.isMethod(n) {
		l.bodies[l.body].ofClass = true
		self := l.self(n)
		if b != (node{}) && b.Symbol() == "sigsubbody" && !empty(b.Child(0, 1)) { // perl 5.44 leaves the object in @_ there, and 5.42 does not
			before = 1
			l.bodies[l.body].takes += 2 // the two readings of @_ here
			defer l.maybe(func() {
				l.emit(n, Op{Kind: opMove, Name: "unshift", Args: []Operand{l.allOf(n, "@_", ListContext), self}})
			})
		}
	}
	if b == (node{}) || b.Symbol() != "sigsubbody" {
		return
	}
	defer func() {
		if b := &l.bodies[l.body]; b.takes > 0 {
			b.signed, b.taken = true, noPosition
		}
	}()
	given := func(p node) Operand {
		l.bodies[l.body].takes++
		if v := l.args(); v != 0 {
			return l.pick(p, '@', v, Operand{}, nil, ListContext)
		}
		return l.made(p, anyList)
	}
	names := func(p node) Operand {
		if v := l.declare(l.text(p), l.at+p.Span().Start); v != none && p.Symbol() == "PERLY_DOLLAR" {
			return Operand{kind: variable, v: v}
		}
		return l.aggregate(p, l.text(p), ListContext)
	}
	asks := &signature{sub: l.nameOfSub(n)}
	if i == 0 && strings.HasPrefix(l.text(b), "(") { // else it has no signature, and takes what it is given
		l.bodies[l.body].asks = asks
	}
	var walk func(node)
	walk = func(p node) {
		if p.Readings() != 1 {
			if p.Readings() > 1 {
				l.bodies[l.body].asks = nil
			}
			return
		}
		k := kids(p, 0)
		switch p.Symbol() {
		case "sigslurpelem":
			asks.rest = l.text(p)[0]
			for _, c := range leaves(p) {
				if len(l.text(c)) > 1 {
					l.write(c, names(c), result(l.emit(c, Op{Kind: opTake, Context: ListContext, Args: []Operand{given(c)}, Index: i, Step: some})))
				}
			}
			return
		case "sigscalarelem":
			var name, value node
			how := ""
			for _, c := range k {
				switch {
				case c.Symbol() == "ASSIGNOP":
					how = l.text(c)
				case c.Symbol() == "optsigscalardefault":
					value = c
				case strings.HasPrefix(l.text(c), "$") && len(l.text(c)) > 1:
					name = leaves(c)[0]
				}
			}
			at, byName := i, strings.HasPrefix(l.text(p), ":")
			switch {
			case byName:
				asks.named = append(asks.named, named{strings.TrimLeft(l.text(name), ":$"), how == "", ""})
			case how == "":
				asks.least++
			}
			if byName {
				some = 2
			} else {
				i++
				asks.most++
			}
			if name == (node{}) {
				if value != (node{}) && !empty(value) {
					l.maybe(func() { l.expr(value, ScalarContext) })
				}
				return
			}
			target := names(name)
			list := given(name)
			take := Op{Kind: opTake, Args: []Operand{list}, Index: at, Step: some}
			if b := &l.bodies[l.body]; byName && b.args != 0 {
				if b.byName == 0 {
					b.byName, b.before = l.site('%'), i
				}
				take.in, take.key = b.byName, l.keyOf(l.text(name)[1:])
			}
			gives := func(x Operand) {
				if l.write(name, target, x); byName {
					l.gives(noPosition, false)
				} else {
					l.gives(at+before, len(how) > 1)
				}
			}
			take.Index = at
			l.byDefault(name, take, how, value, gives)
			return
		}
		for _, c := range k {
			walk(c)
		}
	}
	walk(b.Child(0, 1))
}

// byDefault lowers how a parameter or a field gets what take gives, or the default value that how, an assignment, stands
// before.
func (l *lowerer) byDefault(name node, take Op, how string, value node, gives func(Operand)) {
	if how == "" {
		gives(result(l.emit(name, take)))
		return
	}
	there, not, end := l.newBlock(), l.newBlock(), l.newBlock()
	switch {
	case take.in != 0:
		b := &l.bodies[l.body]
		b.names = append(b.names, take.key)
		l.branch(l.emit(name, Op{Kind: opTurns, Args: take.Args, in: take.in, key: take.key}), there, not)
	case take.Step == 2:
		l.either(there, not)
	default:
		l.branch(l.emit(name, Op{Kind: opTurns, Args: take.Args, Index: take.Index + 1}), there, not)
	}
	take.Step = max(1, take.Step)
	l.start(there)
	x := result(l.emit(name, take))
	if how != "=" { // `//=` and `||=` look at what is there
		keep, stops := l.testOf(strings.TrimSuffix(how, "="))
		good := l.newBlock()
		held := l.held(name, x)
		test := l.emit(name, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject, lends: l.lendsOf(l.operand(held))})
		l.edge(good, test, uint8(stops))
		l.edge(not, test, uint8(1-stops))
		l.stop()
		l.start(good)
		x = l.after(name, test, held, ScalarContext, keep[stops])
	}
	gives(x)
	l.jump(end)
	l.start(not)
	if value == (node{}) || empty(value) {
		gives(l.made(name, one(Undef)))
	} else {
		gives(l.expr(value, ScalarContext))
	}
	l.jump(end)
	l.start(end)
}

// leaves is the tokens below n.
func leaves(n node) []node {
	if n.Readings() == 0 {
		return []node{n}
	}
	var out []node
	for _, c := range kids(n, 0) {
		out = append(out, leaves(c)...)
	}
	return out
}

// enter is that the text goes on in package pkg.
func (l *lowerer) enter(pkg string) {
	l.pkg = colons(pkg)
	l.entered[l.pkg] = true
}

// foreign is whether op calls code that is not in the file, or may.
func (l *lowerer) foreign(op *Op) bool {
	if name := bareName(strings.TrimPrefix(op.Name, "->")); op.method {
		return op.Index == 0 && !l.subs[name] && (perlsMethods[name] == 0 || name == "import" && l.otherClass(op.Args[0]))
	}
	return op.Index == 0 && len(l.Program.vars[op.code].codes) == 0
}

// otherClass is whether o is the name of a class that is not in the file.
func (l *lowerer) otherClass(o Operand) bool { return o.kind == literal && !l.packages[o.fixed.text] }

// handsClass notes that o, which code that is not in the file is given, may be the name of a class of the file, or lead to it.
func (l *lowerer) handsClass(o Operand) {
	if o.kind == literal && l.packages[o.fixed.text] {
		l.wideIn[o.fixed.text] = true
	} else if o.kind == resultOf && slices.Contains([]Kind{opList, opNew, opFill}, l.ops[o.op].Kind) {
		for _, a := range l.ops[o.op].Args {
			l.handsClass(a)
		}
	}
}

// handsPackages notes that the import of module, which the `use` n runs, may give subs to each package of the file that a
// string of its list names, where the loader does not know all that it does.
func (l *lowerer) handsPackages(n node, module string) {
	for _, u := range l.loaded.Unread {
		if f := l.facts(u.Module); u.Pos != l.at+n.Span().End || u.Name != "" || u.Hints || f.Declared && len(f.Signatures["import"]) == 0 ||
			u.Module != module && module != "if" { // which hands its list on, where `use base` only loads what it names
			continue
		}
		for _, t := range leaves(n.Child(0, n.Children(0)-2)) {
			names := []string{l.text(t)}
			if fixed, ok := constantString(names[0]); ok {
				names[0] = fixed
			} else if q := quoted(names[0]); q.how == "qw" {
				names = strings.Fields(q.body)
			} else if !fatComma.Match(l.src[t.Span().End:]) {
				continue
			}
			for _, name := range names {
				if name = plainPackage(name); l.packages[name] && name != u.Module {
					l.wideIn[name] = true
				}
			}
		}
	}
}

// fillsClass notes that a module gives subs to the class that o names. It is false where that is not known.
func (l *lowerer) fillsClass(o Operand) bool {
	if o.kind == literal {
		if name := plainPackage(o.fixed.text); l.packages[name] {
			l.wideIn[name] = true
		}
		return true
	}
	if o.kind == resultOf && l.ops[o.op].Kind == opList && len(l.ops[o.op].Args) > 0 { // `qw(Foo)`
		return l.fillsClass(l.ops[o.op].Args[0])
	}
	return o.kind == resultOf && (l.ops[o.op].Kind == opChoice || l.ops[o.op].Kind == opArm) && !slices.ContainsFunc(l.ops[o.op].Args, func(a Operand) bool { return !l.fillsClass(a) })
}

// packageCall is a call op of a function in pkg; itself is whether that is outside of any sub.
type packageCall struct {
	op     OpID
	pkg    string
	itself bool
}

// inherits has the classes args over that of n, as `use parent` and `use base` say.
func (l *lowerer) inherits(n node, args []Operand) {
	if strings.HasPrefix(l.text(n), "no") {
		return
	}
	args = slices.DeleteFunc(l.flat(args), func(a Operand) bool { return a.kind == literal && a.fixed.text == "-norequire" })
	for _, a := range args {
		if a.kind != literal {
			l.unseen = true
		} else if l.class(a.fixed.text); !l.packages[a.fixed.text] {
			l.unseen = true
		}
	}
	l.over(n, args)
}

// over puts args in the @ISA of the package.
func (l *lowerer) over(n node, args []Operand) {
	v := l.global("@"+l.pkg+"::ISA", true)
	if v == 0 {
		l.unseen = true
		return
	}
	isa := l.pick(n, '@', v, Operand{}, nil, ListContext)
	l.emit(n, Op{Kind: opMove, Name: "push", Args: append([]Operand{isa}, args...)})
}

// class is the class that name names, which the file has from now on.
func (l *lowerer) class(name string) *class { return l.Program.vars[l.newClass(name)].class }

// imports notes what the `use` n asks a module for that could not be read: it may take the place of a builtin.
func (l *lowerer) imports(n node) {
	list := n.Child(0, n.Children(0)-2)
	if module := l.text(n.Child(0, 2)); empty(list) || !l.unread[module] {
		return
	}
	names, ok := l.words(list)
	l.unnamed = l.unnamed || !ok
	for _, w := range names {
		l.wanted[strings.TrimLeft(w, "&*")] = true
	}
}

// words is the strings of the list n, and whether each of them is there to read, and is a name: no tag and no option.
func (l *lowerer) words(n node) (words []string, ok bool) {
	for _, p := range l.split(down(n, true)) {
		p = down(p, true)
		s := l.text(p)
		fixed, ok := constantString(s)
		switch {
		case is(p, "listexpr ::= listexpr PERLY_COMMA term", "listexpr ::= listexpr PERLY_COMMA"):
			more, ok := l.words(p)
			if words = append(words, more...); !ok {
				return words, false
			}
			continue
		case is(p, "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE"):
			continue
		case is(p, "term ::= QWLIST"):
			words = append(words, strings.Fields(quoted(s).body)...)
		case ok:
			words = append(words, fixed)
		default:
			return words, false
		}
	}
	return words, !slices.ContainsFunc(words, func(w string) bool { return !aName.MatchString(w) })
}

// isSub is whether a sub may stand in the place of builtin name.
func (l *lowerer) isSub(name string) bool {
	return l.subs["CORE::GLOBAL::"+name] || (l.wanted[name] || l.unnamed && aWord.MatchString(name)) && (name == "glob" || !coreSubs().Strong[name])
}
