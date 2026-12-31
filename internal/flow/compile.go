// ABOUTME: The file as perl compiles it: a walk over the tree in the order of the text, apart from what may run.
// ABOUTME: It follows packages, scopes and declarations through each reading, and reports what perl then refuses.

package flow

import (
	"cmp"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/source"
)

// maxCombinations is how many combinations of readings a node is walked in at most, over the nodes of several readings
// around it and itself. perl's library has 8 at most.
const maxCombinations = 64

// compiler is one walk. Lowering drops what is never reached and goes over some nodes twice, and perl compiles every
// line once, so what perl says as it compiles is found here.
type compiler struct {
	src    []byte
	root   node
	loaded *load.Result
	facts  func(module string) *load.Facts
	core   *tpm.Package
	halt   *halt
	known  int // 1 + where firstUnknown is, once that was asked

	compiling
	// weighing is, innermost last, the readings that the walk is in, each of which holds what is reported in it.
	weighing []*frame
	// product is how many combinations of readings there are around the walk.
	product int
	said    map[source.Diagnostic]bool
	decls   map[string][]load.Decl // what the imports bring, by the full name, or "&" and the name where it is lexical
	defined map[string][]load.Decl // the subs that modules have, by the full name
	blocks  map[int]int            // where each block walked so far ends, by where it starts
	quiets  map[int]quiet          // what is quiet from a byte on, where it changes
	other   map[int]*load.Unread   // what may give the call at a byte another sub than the one it seems to call, as rests says it

	quoted   map[node]bool    // the words that perl takes for strings or names, and what `defined &f` asks of
	alone    map[node]bool    // the words that braces hold alone
	globs    map[node]bool    // the words that name a glob or a handle, which strict allows
	whole    map[node]string  // the sigil of what `$x[0]` and `@x{a}` are of, by the `$x`
	kept     map[node][]int   // the readings that are left, where there are several
	open     map[int]bool     // the bytes of the words that take what follows for arguments, if a module that was not read has a sub of the name
	class    map[int]bool     // the bytes of the words CORE that perl reads as a class
	packages map[string]bool  // those that the file declared so far
	brings   map[int][]string // what the import lists of the statement that ends at a byte name
	partly   map[int]bool     // whether more is in them, which is worked out as it runs
	passed   map[node]bool    // the nodes that are nested in too many readings
	forked   map[node]weighed // what the readings that are left of a node differ in
	xs       map[string]bool  // the packages that load C code

	named    map[node]naming // what each name means, and declares what a declaration declares
	declares map[node]Symbol
	brought  func(text string) ([]string, bool) // as globs.brings
	isModule func(name string) bool             // whether @INC has it
	never    map[node]bool                      // the calls that never come back

	diagnostics, strictly, names []source.Diagnostic
}

// compiling is what the text so far leaves in force. Its maps are replaced and never written in while a reading is
// walked, so that the next one starts from the same.
type compiling struct {
	pkg    string
	quiet  quiet
	strict strictness
	scope  *lexical
	// pending is what a statement declares: it is in scope from the next one on.
	pending *lexical
	subs    map[string][]declaration // the file's own, by the full name; a lexical one by where it is declared
}

// lexical is a name in scope, `$x` or `&f`. sub is what compiling.subs has the declarations of a sub by.
type lexical struct {
	name, sub string
	ours      bool
	at        cst.Span // where it is declared
	next      *lexical
}

// quiet is the warnings that a `no warnings` in force turned off, the reports are of no others, and whether `strict refs`
// is on, and named, as strictness has it.
type quiet struct{ uninitialized, numeric, misc, syntax, refs, refsNamed bool }

// setRefs turns `strict refs` on or off where the words name it, or nothing.
func (q *quiet) setRefs(on bool, words []string) {
	if len(words) == 0 || slices.Contains(words, "refs") {
		q.refs, q.refsNamed = on, true
	}
}

// set turns the categories words off or on. No word, or FATAL or NONFATAL alone, is all of them, and `use warnings
// "-numeric"` turns one off.
func (q *quiet) set(off bool, words []string) {
	if len(words) == 0 || len(words) == 1 && (words[0] == "FATAL" || words[0] == "NONFATAL") {
		words = []string{"all"}
	}
	for _, w := range words {
		w, other := strings.CutPrefix(w, "-")
		off := off || other
		q.uninitialized = off && (w == "all" || w == "uninitialized") || q.uninitialized && w != "all" && w != "uninitialized"
		q.numeric = off && (w == "all" || w == "numeric") || q.numeric && w != "all" && w != "numeric"
		q.misc = off && (w == "all" || w == "misc") || q.misc && w != "all" && w != "misc"
		q.syntax = off && (w == "all" || w == "syntax") || q.syntax && w != "all" && w != "syntax"
	}
}

// frame is one reading of a node while it is walked.
type frame struct {
	diags []source.Diagnostic
	seen  map[source.Diagnostic]bool
	// contradicts is whether a declaration rules the reading out.
	contradicts bool
	// undecided is whether something that was not read says which reading perl takes, so that no error rules this one out.
	undecided bool
	// object is the package and Foo where it has a call and perl may take `new Foo`. Then no word is certainly bare, and that
	// nothing declares Foo is said where it is not spelled as classes are.
	object string
	// either is whether nothing says which reading perl takes, and unlikely whether it is not this one if what was not read
	// brings no more than its lists name. alone is whether it is a call then for want of a package
	// alone, and bare whether nothing in the file brings a package.
	either, unlikely, alone, bare bool
	// unsure is the errors that only some readings of a node below have, of which perl may take another.
	unsure map[source.Diagnostic]bool
}

// compile walks root, the parse of src under loaded.
func compile(root node, src []byte, loaded *load.Result, facts func(module string) *load.Facts, h *halt) *compiler {
	c := &compiler{src: src, root: root, loaded: loaded, facts: facts, core: coreSubs(), halt: h, product: 1,
		compiling: compiling{pkg: "main", subs: map[string][]declaration{}}, said: map[source.Diagnostic]bool{},
		decls: map[string][]load.Decl{}, defined: map[string][]load.Decl{}, blocks: map[int]int{}, quiets: map[int]quiet{}, other: map[int]*load.Unread{},
		quoted: map[node]bool{}, alone: map[node]bool{}, globs: map[node]bool{}, whole: map[node]string{}, kept: map[node][]int{}, open: map[int]bool{}, class: map[int]bool{}, packages: map[string]bool{}, brings: map[int][]string{}, partly: map[int]bool{}, passed: map[node]bool{}, forked: map[node]weighed{},
		xs: map[string]bool{}, named: map[node]naming{}, declares: map[node]Symbol{}, never: map[node]bool{}}
	for _, d := range loaded.Decls {
		name := "&" + d.Name
		if !d.Lexical {
			name = qualify(colons(d.Name), d.Package)
		}
		c.decls[name] = append(c.decls[name], d)
	}
	for _, d := range loaded.Defined {
		c.defined[d.Name] = append(c.defined[d.Name], d)
	}
	c.walk(root)
	return c
}

// report holds d with the reading that the walk is in, or reports it, once. One that rests on what was not read is a
// note then: while readings are weighed it counts as what it is without that.
func (c *compiler) report(d source.Diagnostic) {
	if k := len(c.weighing); k > 0 {
		f := c.weighing[k-1]
		delete(f.unsure, d)
		if !f.seen[d] {
			f.seen[d] = true
			f.diags = append(f.diags, d)
		}
		return
	}
	if c.said[d] {
		return
	}
	c.said[d] = true
	switch d.Code {
	case codeUndeclared:
		c.names = append(c.names, d)
		return
	case source.CodeStrictSubs, source.CodeStrictVars:
		c.strictly = append(c.strictly, d)
		return
	}
	c.diagnostics = append(c.diagnostics, resting(d))
}

// resting is d, as a note where it rests on an import that was not read.
func resting(d source.Diagnostic) source.Diagnostic {
	if u := d.Unread; u.Module != "" {
		d.Severity = source.Info
		d.Kept = d.Message + ", unless " + load.WithoutLine(u.Cause()) + ", changes that"
		d.Message += ", unless " + u.Cause() + ", changes that"
	}
	return d
}

// refuse reports n as what perl refuses, and rules out the reading that has it, unless that rests on something that was
// not read: then it is a note about rests, or nothing where rests has no module to name. It is whether n is refused.
func (c *compiler) refuse(n node, code, msg string, rests *load.Unread) bool {
	d := source.Diagnostic{StartByte: uint32(n.Span().Start), EndByte: uint32(n.Span().End), Code: code, Message: msg}
	switch {
	case rests == nil:
		c.contradict()
	case rests.Module == "":
		return false
	default:
		d.Severity, d.Unread = source.Info, *rests
	}
	c.report(d)
	return rests == nil
}

func (c *compiler) contradict() {
	if k := len(c.weighing); k > 0 {
		c.weighing[k-1].contradicts = true
	}
}

// --- the walk ---

func (c *compiler) text(n node) string { return string(c.src[n.Span().Start:n.Span().End]) }

func (c *compiler) walk(n node) {
	k := n.Readings()
	if k == 0 {
		return
	}
	c.halt.step()
	switch n.Symbol() {
	case "sideff", "mexpr", "texpr", "fielddecl":
		around := c.pending
		c.pending = nil
		defer func() {
			for _, x := range since(c.pending, nil) {
				c.bring(*x)
			}
			c.pending = around
		}()
	}
	if k == 1 {
		// `f foo, 1` has a reading of `(f foo), 1`, whose call is no node of several
		if op, word, next, ok := c.slot(n, 0); ok && len(c.weighing) > 0 {
			f := c.weighing[len(c.weighing)-1]
			if takes, known := c.takesHandle(op, word, next); known {
				f.contradicts = f.contradicts || !takes || c.beyond(op, word)
			} else if call, sure := c.likely(op, word); call && sure {
				f.unlikely, f.alone, f.bare = true, true, c.bare(word)
			} else {
				f.contradicts = f.contradicts || c.beyond(op, word)
			}
		}
		if len(c.weighing) > 0 && rule(n, 0) == "term ::= NOAMP optlistexpr" && c.classIn(c.text(n.Child(0, 0)), n.Child(0, 1)) {
			c.contradict() // `my $r = f Foo, 1` in a list
		}
		c.visit(n, 0)
		return
	}
	c.readings(n, k)
}

func (c *compiler) children(n node, r int) {
	for i := range n.Children(r) {
		c.walk(n.Child(r, i))
	}
}

// within walks what is in force to the end of n alone.
func (c *compiler) within(n node, inside func()) {
	pkg, off, strict, scope := c.pkg, c.quiet, c.strict, c.scope
	inside()
	c.pkg, c.strict, c.scope = pkg, strict, scope
	c.blocks[n.Span().Start] = n.Span().End
	if c.quiet != off {
		c.quiet = off
		c.quiets[n.Span().End] = off
	}
}

// visit walks reading r of n.
func (c *compiler) visit(n node, r int) {
	text := rule(n, r)
	k := kindOf(text)
	c.marks(n, r, text, k)
	switch k {
	case aBlock, anAnonSub:
		c.within(n, func() { c.children(n, r) })
	case aScope:
		scope := c.scope
		c.children(n, r)
		c.scope = scope
	case aFor:
		scope := c.scope
		c.forLoop(n, r)
		c.scope = scope
	case aCatch, aSigVar:
		if k == aSigVar { // its default
			c.children(n, r)
		}
		for _, v := range leavesUnder(n) {
			if s := squeezed(c.text(v)); len(s) > 1 && strings.IndexByte("$@%", s[0]) >= 0 {
				c.bring(lexical{name: s, at: v.Span()})
				c.declaredAt(v, s, SymVariable)
				break // the rest of a parameter is its default
			}
		}
	case aMy:
		how := c.text(n.Child(r, 0))
		for i := 1; i < n.Children(r); i++ {
			if m := n.Child(r, i); m.Symbol() == "myterm" || m.Symbol() == "term" {
				c.my(m, how == "our")
				if name := c.variable(m); name != "" {
					c.named[n] = naming{name: name, declares: true} // on the word `my`
				}
			}
		}
	case aField:
		c.my(n.Child(r, 1), false)
		for _, k := range kids(n, r)[2:] {
			c.walk(k)
		}
	case aSub:
		c.sub(n, r)
	case aPackage:
		c.packageIn(n, r)
	case aUse:
		c.use(n, r)
	case aBuiltin:
		c.children(n, r)
		c.builtin(n, r)
		name := strings.TrimPrefix(c.text(n.Child(r, 0)), "CORE::")
		c.leaves(n, name, c.core.Signatures[name])
		for _, k := range kids(n, r) {
			if s := c.text(k); k.Symbol() == "indirob" && s != "" && wordStart(s[0]) && name == "sort" {
				c.nameSub(k, s)
			}
		}
	case aDo:
		c.children(n, r)
		if items, ok := parenthesized(n.Child(r, 1)); ok && len(items) > 0 {
			c.builtinArity("do", n, items) // a block is no argument, and `do()` is do of an empty list
		}
	case aCall:
		c.children(n, r)
		c.call(n, r, text)
	case aMethod:
		c.children(n, r)
		if strings.HasPrefix(text, "listop ::= METHCALL") && c.maybeSub(n.Child(r, 0), n.Child(r, 1)) {
			c.open[n.Span().Start] = true
		}
		if is(n.Child(r, 1), "indirob ::= block") {
			c.classOfBlock(n.Child(r, 0))
		}
		if slices.ContainsFunc(kids(n, r), func(m node) bool { return xsLoaders[c.text(m)] }) {
			c.xs[c.pkg] = true
		}
	case anIncDec:
		c.children(n, r)
		if op := n.Child(r, 0); op.Symbol() == "PREINC" || op.Symbol() == "PREDEC" {
			c.aliased(n, n.Child(r, 1), c.text(op), "prefix")
		} else {
			c.aliased(n, op, c.text(n.Child(r, 1)), "postfix")
		}
	case anAssign:
		c.children(n, r)
		c.aliased(n, n.Child(r, 0), c.text(n.Child(r, 1)), "infix")
	case aVariable:
		c.children(n, r)
		if v := c.variable(n); v != "" {
			v = cmp.Or(c.whole[n], v[:1]) + v[1:]
			c.global(n, v)
			c.nameVariable(n, v)
		}
	default:
		c.children(n, r)
		c.nameInToken(n)
		if text == "term ::= BAREWORD" {
			if s := c.text(n); startsArgument(c.src[n.Span().End:]) && !startsWith[s] && c.gap(s, -1, n.Span().Start) {
				c.open[n.Span().Start] = true
			}
			c.bareWord(n)
		}
	}
}

// my declares the variables of m, what follows a `my`, `our` or `state`.
func (c *compiler) my(m node, ours bool) {
	items, ok := parenthesized(m)
	if !ok {
		items = []node{m}
	}
	for _, v := range items {
		if name := c.variable(v); name != "" {
			c.pending = &lexical{name: name, ours: ours, at: v.Span(), next: c.pending}
			c.declaredAt(v, name, SymVariable)
		} else {
			c.walk(v)
		}
	}
}

// forLoop walks a loop, whose variables are in scope after its list.
func (c *compiler) forLoop(n node, r int) {
	var vars []node
	for _, k := range kids(n, r) {
		switch k.Symbol() {
		case "my_scalar", "my_var", "my_list_of_itervars":
			vars = append(vars, k)
			continue
		case "mblock":
			for _, v := range vars {
				for _, x := range leavesUnder(v) {
					if s := squeezed(c.text(x)); len(s) > 1 && strings.IndexByte("$@%", s[0]) >= 0 {
						c.bring(lexical{name: s, at: x.Span()})
						c.declaredAt(x, s, SymVariable)
					}
				}
			}
		}
		c.walk(k)
	}
}

// packageIn walks a package or a class: to the end of the block around it, or its own block.
func (c *compiler) packageIn(n node, r int) {
	name := c.text(n.Child(r, 1))
	c.declares[n] = symbol(name, SymPackage, n.Span())
	if slices.ContainsFunc(kids(n, r), func(k node) bool { return k.Symbol() == "stmtseq" }) {
		c.within(n, func() {
			c.pkg = name
			c.packages[name] = c.packages[name] || len(c.weighing) == 0
			c.children(n, r)
		})
		return
	}
	c.children(n, r)
	c.pkg = name
	c.packages[name] = c.packages[name] || len(c.weighing) == 0
}

// use does what a `use` or a `no` does to the file; what it imports is the loader's. perl runs it, so nothing is
// reported of its list.
func (c *compiler) use(n node, r int) {
	c.weighing = append(c.weighing, &frame{seen: map[source.Diagnostic]bool{}})
	scope, pending := c.scope, c.pending
	c.children(n, r)
	c.scope, c.pending = scope, pending
	c.weighing = c.weighing[:len(c.weighing)-1]
	was := c.quiet
	c.pragma(n, r)
	if c.quiet != was {
		c.quiets[n.Span().End] = c.quiet
	}
	if c.text(n.Child(r, 0)) == "use" {
		list := items(n.Child(r, n.Children(r)-2))
		if c.text(n.Child(r, 2)) == "if" { // its condition brings nothing
			list = list[min(1, len(list)):]
		}
		c.lists(n.Span().End, list)
	}
}

// pragma is what the `use` or `no` n sets for the rest of its block.
func (c *compiler) pragma(n node, r int) {
	module, use := "", c.text(n.Child(r, 0)) == "use"
	var list node
	for _, k := range kids(n, r) {
		switch {
		case k.Symbol() == "BAREWORD" && module == "":
			module = c.text(k)
		case k.Symbol() == "optlistexpr" && !empty(k):
			list = k
		}
	}
	listed, words, read := list != (node{}), []string(nil), true
	if listed {
		if words, read = c.words(list); len(words) == 1 && versionWord.MatchString(words[0]) {
			listed, words = false, nil // `no warnings 1.0`: what perl checks, which this reading has as a list
		}
		if listed && read && len(words) == 0 && (module == "warnings" || module == "strict") {
			return // `no warnings ()` calls no unimport
		}
	}
	switch {
	case module == "warnings" && (read || !use): // which ones a `no` names is not known: any of them
		c.quiet.set(!use, words)
	case module == "strict" && read:
		c.strict.set(use, words)
		c.quiet.setRefs(use, words)
	case module == "strict" && !use: // which ones is not known
		c.quiet.setRefs(false, nil)
	case use && versionAtLeast(module, 11):
		c.strict.subs = c.strict.subs || !c.strict.subsNamed
		c.strict.vars = c.strict.vars || !c.strict.varsNamed
		c.quiet.refs = c.quiet.refs || !c.quiet.refsNamed
		if versionAtLeast(module, 35) {
			c.quiet.set(false, nil)
		}
	case module == "vars" && use:
		for _, w := range words {
			if len(w) > 1 && strings.IndexByte("$@%&", w[0]) >= 0 {
				name := strings.TrimPrefix(w[:1], "&") + qualify(w[1:], c.pkg)
				c.declare(name, declaration{name: name, pos: n.Span().End})
			}
		}
	}
	if module == "strict" || module == "warnings" {
		return
	}
	c.hints(n)
}

// hints sets what the loader says that n, a `use`, a `no` or a BEGIN block, turns on or off.
func (c *compiler) hints(n node) {
	for _, h := range c.loaded.Hints {
		switch {
		case h.Pos != n.Span().End:
			continue
		case h.Pragma == "warnings":
			c.quiet.set(!h.On, h.Args)
		case h.Pragma == "strict":
			c.strict.set(h.On, h.Args)
			c.quiet.setRefs(h.On, h.Args)
		}
		c.quiets[h.Pos] = c.quiet
	}
}

// quietAt is what is turned off at byte at.
func (c *compiler) quietAt(at int) quiet {
	last, off := -1, quiet{}
	for from, q := range c.quiets {
		if from <= at && from > last {
			last, off = from, q
		}
	}
	return off
}

// --- scopes ---

func (c *compiler) bring(x lexical) {
	x.next = c.scope
	c.scope = &x
}

// find is the lexical name in scope.
func (c *compiler) find(name string) *lexical {
	for x := c.scope; x != nil; x = x.next {
		if x.name == name {
			return x
		}
	}
	return nil
}

// since is what x has that was brought after end, the oldest first.
func since(x, end *lexical) (out []*lexical) {
	for ; x != nil && x != end; x = x.next {
		out = append(out, x)
	}
	slices.Reverse(out)
	return out
}

// declare adds a declaration of the sub or the variable that c.subs has by name.
func (c *compiler) declare(name string, d declaration) {
	if len(c.weighing) > 0 {
		c.subs = maps.Clone(c.subs)
	}
	c.subs[name] = append(slices.Clip(c.subs[name]), d)
}

// --- readings ---

// readings walks the k readings of n, each from what is in force there, and goes on with what those leave that no
// declaration rules out, and that have no error that another has not. What they report is reported.
func (c *compiler) readings(n node, k int) {
	all, live := make([]*frame, k), []int(nil)
	for r := range k {
		all[r] = &frame{seen: map[source.Diagnostic]bool{}}
		c.weighing = append(c.weighing, all[r])
		c.weigh(n, r)
		c.weighing = c.weighing[:len(c.weighing)-1]
		if !all[r].contradicts {
			live = append(live, r)
		}
	}
	if len(live) == 0 {
		for r := range k {
			live = append(live, r)
		}
	}
	c.kept[n] = live
	if len(live) > 1 && c.product*len(live) > maxCombinations {
		c.cut(n)
		return
	}
	c.product *= len(live)
	frames, before, after := make([]*frame, len(live)), c.compiling, make([]compiling, len(live))
	for i, r := range live {
		frames[i] = all[r]
		c.weighing = append(c.weighing, all[r])
		c.compiling = before
		c.visit(n, r)
		after[i] = c.compiling
		c.weighing = c.weighing[:len(c.weighing)-1]
	}
	c.product /= len(live)
	kept := ruleOut(frames)
	c.kept[n] = nil
	for _, i := range kept {
		c.kept[n] = append(c.kept[n], live[i])
	}
	var left []compiling
	contradicted := true
	for _, r := range kept {
		f := frames[r]
		left = append(left, after[r])
		contradicted = contradicted && f.contradicts
		for _, d := range f.diags {
			lacks := slices.ContainsFunc(kept, func(s int) bool { return !frames[s].seen[d] })
			if lacks && (d.Unread.Module != "" || f.object != "" && (strictError(d) || d.Message == f.object && unicode.IsUpper(rune(bareName(strings.TrimRight(f.object, ":"))[0])))) {
				continue // perl may take the reading that has nothing to say
			}
			if rulesOut(d) && slices.ContainsFunc(kept, func(s int) bool { return !hasError(frames[s].diags) }) {
				continue // perl may take the one without an error
			}
			unsure := f.unsure[d] || lacks && slices.ContainsFunc(kept, func(s int) bool { return frames[s].undecided })
			c.report(d)
			if w := len(c.weighing); unsure && w > 0 {
				if c.weighing[w-1].unsure == nil {
					c.weighing[w-1].unsure = map[source.Diagnostic]bool{}
				}
				c.weighing[w-1].unsure[d] = true
			}
		}
	}
	if contradicted {
		c.contradict()
	}
	if len(kept) > 1 {
		c.forked[n] = weigh(n, live, kept, frames, left, before)
	}
	c.compiling = joined(left, before, n.Span().End)
}

// ruleOut is the readings that are left of frames: those that no declaration contradicts and, of these, those that
// have no error of their own, or all where there are none.
func ruleOut(frames []*frame) []int {
	var fit, clean, all []int
	for r, f := range frames {
		all = append(all, r)
		if !f.contradicts {
			fit = append(fit, r)
		}
	}
	if len(fit) == 0 {
		return all
	}
	for _, r := range fit {
		f := frames[r]
		if f.undecided || !slices.ContainsFunc(f.diags, func(d source.Diagnostic) bool {
			return rulesOut(d) && !f.unsure[d] && slices.ContainsFunc(fit, func(s int) bool { return !frames[s].seen[d] })
		}) {
			clean = append(clean, r)
		}
	}
	if len(clean) == 0 {
		return fit
	}
	return clean
}

// rulesOut is whether d may rule a reading out by itself. What contradicts a declaration does so before, and strict
// never does.
func rulesOut(d source.Diagnostic) bool {
	return d.Severity == source.Error && d.Code != source.CodeCallArity && !strictError(d)
}

func hasError(diags []source.Diagnostic) bool {
	return slices.ContainsFunc(diags, func(d source.Diagnostic) bool { return d.Severity == source.Error && !strictError(d) })
}

func strictError(d source.Diagnostic) bool {
	return d.Code == source.CodeStrictSubs || d.Code == source.CodeStrictVars
}

// joined is what is in force after a node that ends at byte end, whose readings leave left: that of the first, with
// what any other declares. A sub that two leave otherwise is one that perl may have or not.
func joined(left []compiling, before compiling, end int) compiling {
	out := left[0]
	for _, s := range left[1:] {
		out.scope = both(out.scope, s.scope, before.scope)
		out.pending = both(out.pending, s.pending, before.pending)
		if reflect.ValueOf(out.subs).Pointer() == reflect.ValueOf(s.subs).Pointer() {
			continue
		}
		subs := maps.Clone(out.subs)
		for name := range s.subs {
			if _, ok := subs[name]; !ok {
				subs[name] = nil
			}
		}
		for name, a := range subs {
			if b := s.subs[name]; !slices.EqualFunc(a, b, func(x, y declaration) bool { x.pos, y.pos = 0, 0; return x == y }) {
				subs[name] = append(slices.Clip(a), declaration{name: name, pos: end, body: true, maybe: true})
			}
		}
		out.subs = subs
	}
	return out
}

// both is a with the names that b has since before and a does not.
func both(a, b, before *lexical) *lexical {
	mine := since(a, before)
	for _, x := range since(b, before) {
		if !slices.ContainsFunc(mine, func(m *lexical) bool { return m.name == x.name }) {
			add := *x
			add.next = a
			a = &add
		}
	}
	return a
}

// cut passes over n, which is nested in too many readings. Each sub declared in it is declared, in any of the packages
// that it may be in.
func (c *compiler) cut(n node) {
	c.passed[n] = true
	pkgs := []string{c.pkg}
	var subs []declaration
	c.each(n, func(k node) {
		for r := range k.Readings() {
			switch kindOf(rule(k, r)) {
			case aPackage:
				pkgs = append(pkgs, c.text(k.Child(r, 1)))
			case aSub:
				if h := c.head(k, r); h.name != "" && !h.lexical && !h.method {
					subs = append(subs, declaration{proto: h.proto, name: h.name, pos: k.Span().End, body: h.hasBody, parens: h.parens})
				}
			}
		}
	})
	for _, d := range subs {
		names := map[string]bool{}
		for _, p := range pkgs {
			names[qualify(d.name, p)] = true
		}
		for name := range names {
			d.name, d.maybe = name, len(names) > 1
			c.declare(name, d)
		}
	}
}

// each calls f on n and every node below it, through every reading, each once.
func (c *compiler) each(n node, f func(node)) {
	seen := map[node]bool{}
	var visit func(n node, shared bool)
	visit = func(n node, shared bool) {
		if shared || empty(n) { // the children of one reading share no byte, so no other is met twice
			if seen[n] {
				return
			}
			seen[n] = true
		}
		f(n)
		for r := range n.Readings() {
			for _, k := range kids(n, r) {
				visit(k, shared || n.Readings() > 1)
			}
		}
	}
	visit(n, false)
}

func allReadings(n node) []int {
	out := make([]int, n.Readings())
	for r := range out {
		out[r] = r
	}
	return out
}
