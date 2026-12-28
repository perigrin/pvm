// ABOUTME: AnalyzeNode: type inference over the chart's consumer API, cst.Node, typing every reading of every node.
// ABOUTME: The walk, its frames for readings and branches, and the per-reading record; nodeRules says what each rule does.

package infer

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// NodeAnalysis is what AnalyzeNode finds over one parse, keyed by each node's identity.
type NodeAnalysis struct {
	// Types is each node's type: at a node with several readings, the join of what each reading gives, or none where
	// they give different types and it is settled on no reading, or only as if nothing unread brings the package it turns
	// on. A node with no type has no entry.
	Types map[cst.ID]types.Type
	// Readings is, at a node with several readings, each reading's type, by reading.
	Readings map[cst.ID][]types.Type
	// Kept is, at every node with several readings, the readings left once those a declared fact or a type error
	// rules out are gone, by index in order: one where that settles the node, more where they tie. It is every reading
	// of a node the walk weighs none of: a name it only reads, as `my sub f`'s, or one only a ruled-out reading holds.
	// Where two readings kept around a node leave it differently, it is what either keeps.
	Kept map[cst.ID][]int
	// Settled is the reading, by index, each node with several readings is settled on: the one left, or one of those left
	// where they agree. A node with no entry is unsettled: they disagree, or nothing known tells whether they do. It is
	// the first of a node the walk weighs none of.
	Settled map[cst.ID]int
	// Strict is the errors perl's strict pragma makes, in order: a bare word, an undeclared variable. They are not in
	// Diagnostics: an export the loader misses makes a false one, so they are held until the core modules have .tpm
	// libraries (issue 01a29c69-c17a).
	Strict []Diagnostic
	// Undeclared is each name the file uses that nothing read declares, in order: a sub it calls and never declares, or
	// whose prototype was not read, a bare word, and a variable strict vars refuses. What an import not read brings
	// matters to the file only where it is one of these.
	Undeclared []Undeclared
	// Parens marks a term written in parentheses, `(EXPR)` or `()`: perl reads an assignment to one as a list
	// assignment, and an operand in one as a list.
	Parens map[cst.ID]bool
	// Diagnostics is what the walk reports, each once however many readings reach the node it is about.
	Diagnostics []Diagnostic
	// NoReturn marks each call of a builtin or a sub that is declared to return nothing, as die, exit and croak are.
	NoReturn map[cst.ID]bool
	// LoopVarWritten marks each foreach loop, by its node, whose body may write its variable.
	LoopVarWritten map[cst.ID]bool
	// Symbols is the symbol table the walk filled.
	Symbols *SymbolTable
	// names is what TypeAt and DefinitionAt know a node by.
	names map[cst.ID]nodeName
}

// AnalyzeNode types the parse whose root is root, over src, the source it spans. It reads the parse only through
// cst.Node, so it types an SPPF and a CST alike. At a node with several readings it types each one and rules out,
// first, those a declared fact in force at the node contradicts, then those with a type error another reading lacks;
// the node's type is the join of the readings left, and what they leave a variable is joined the same way, since
// exactly one of them is perl's. A damaged node is opaque: it is typed Any and nothing inside it is read, so nothing
// inside it is reported.
// opts is as Analyze takes it. The error is CORE.tpm's, read once per process, when it cannot be read.
func AnalyzeNode[N cst.Node[N]](root N, src []byte, opts Options) (*NodeAnalysis, error) {
	core, err := coreTables()
	if err != nil {
		return nil, err
	}
	w := &nodeWalk[N]{
		src:       src,
		root:      root,
		opts:      opts,
		core:      core,
		st:        NewSymbolTable(),
		nodeFacts: newNodeFacts(),
		walkState: walkState{pkg: "main", subs: map[string][]declared{}, useVars: map[string]bool{}},
		blocks:    map[int]int{},
		said:      map[Diagnostic]bool{},
		product:   1,
		res: &NodeAnalysis{
			Diagnostics:    []Diagnostic{},
			NoReturn:       map[cst.ID]bool{},
			LoopVarWritten: map[cst.ID]bool{},
		},
	}
	w.st.untrusted = opts.Untrusted
	w.assigned = w.assignedNames(root)
	w.several = map[cst.ID]int{}
	w.ours, w.xs = map[string][]int{}, map[string]bool{}
	w.named = map[cst.ID]bool{}
	w.never, w.pending = map[cst.ID]bool{}, map[int]bool{}
	w.ranThrough = map[cst.ID]*guardResult{}
	w.evals = map[cst.ID]types.Type{}
	w.brings, w.packages, w.partly = map[int][]string{}, map[string]int{}, map[int]bool{}
	w.firstLoad, w.tail = math.MaxInt, math.MaxInt
	w.quoted, w.aggregate = w.wordPlaces(root)
	w.findOutOfSight()
	w.walk(root)
	w.res.Types, w.res.Readings, w.res.Kept, w.res.Parens, w.res.names = w.types, w.readingTypes, w.kept, w.parens, w.names
	for id, k := range w.several {
		if _, ok := w.kept[id]; !ok {
			w.kept[id], w.settled[id] = allReadings(k), 0
		}
	}
	maps.DeleteFunc(w.settled, func(_ cst.ID, r int) bool { return r == unsettled })
	w.res.Settled = w.settled
	w.res.Undeclared = slices.DeleteFunc(w.res.Undeclared, func(u Undeclared) bool {
		// declared after the call, or for all the file shows by its own C code
		return len(w.subs[qualify(colons(u.Name), u.Package)]) > 0 || w.xs[u.Package] && !strings.ContainsAny(u.Name, "$@%:")
	})
	for i := range w.res.Undeclared {
		w.res.Undeclared[i].From = w.mayBring(w.res.Undeclared[i])
	}
	w.st.root.settleOpened()
	w.res.Symbols = w.st
	return w.res, nil
}

// Undeclared is a use, at byte Byte, of a name nothing read declares: Name as the file writes it, with a variable's
// sigil, and Package, the package it is in. From is what the loader could not read before it that may bring it: those
// whose import list names it, or, where none does, each.
type Undeclared struct {
	Name, Package string
	Byte          int
	From          []load.Unread
}

// undeclaredCode marks what report puts in Undeclared, whose Message is the package and the name.
const undeclaredCode = "undeclared"

// undeclared notes that n uses name, which nothing read declares. It goes through report, so that a reading ruled out
// notes nothing.
func (w *nodeWalk[N]) undeclared(n N, name string) {
	sp := n.Span()
	w.report(Diagnostic{StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Info, Code: undeclaredCode,
		Message: w.pkg + " " + name})
}

// mayBring is u's From: an import brings names into the package it is in, and its module's own subs are there too. What
// may define subs in any package counts for a sub's name alone, not for one that spells its package, since most modules
// have nothing to do with that one.
func (w *nodeWalk[N]) mayBring(u Undeclared) []load.Unread {
	if w.opts.Loaded == nil {
		return nil
	}
	sigil := u.Name[:len(u.Name)-len(strings.TrimLeft(u.Name, "$@%"))]
	q := qualify(colons(u.Name[len(sigil):]), u.Package)
	pkg, name := q[:strings.LastIndex(q, "::")], bareName(q)
	alone := sigil == "" && !strings.Contains(colons(u.Name), "::")
	var all, named []load.Unread
	for _, g := range w.opts.Loaded.Unread {
		if g.Pos > u.Byte || g.Hints || g.Supplied || g.Packages || g.Package != pkg && g.Module != pkg && !(alone && g.In(pkg)) || g.Name != "" && bareName(g.Name) != name {
			continue
		}
		all = append(all, g)
		if g.Name != "" || slices.Contains(w.brings[g.Pos], sigil+name) {
			named = append(named, g)
		}
	}
	if len(named) > 0 {
		return named
	}
	return all
}

// nodeWalk is one walk's state.
type nodeWalk[N cst.Node[N]] struct {
	src  []byte
	root N
	opts Options
	core *coreTypes
	st   *SymbolTable
	res  *NodeAnalysis
	// nodeFacts is what the walk has found of each node.
	nodeFacts
	walkState
	// said is every diagnostic reported, so one a second reading reaches again is not reported twice.
	said map[Diagnostic]bool
	// weighing is, innermost last, the readings being walked at the nodes of several readings around the walk, each
	// holding what its reading reports until the readings are weighed.
	weighing []*readingFrame
	// product is how many combinations of readings the nodes of several around the walk have, maxCombinations at most.
	product int
	// quoted marks a bare word in a place perl reads one without strict subs objecting, as wordPlaces finds them.
	quoted map[cst.ID]bool
	// ours is where each `our` declares a name, by it, and simple the span of each simple statement, as wordPlaces
	// finds them: perl knows the name in the rest of its own statement already.
	ours   map[string][]int
	simple []cst.Span
	// late is, for each statement or condition that uses a name it declares, the declarations of such names, by the
	// node; pending marks each, by where its name starts, while the node is being walked. perl has the name in force
	// only after it: 5.42.0 blesses the first $x of `my $x = {}; my @y = (my $x = undef, bless $x, 'F')`.
	late    map[cst.ID][]lateName
	pending map[int]bool
	// xs is the packages the file loads C code for, whose subs no source shows.
	xs map[string]bool
	// named marks the word alone in the braces of `*{X}` or `&{X}`: a name there, though a sub X is declared.
	named map[cst.ID]bool
	// brings is the words the literal lists of a `use`, or of the imports in a BEGIN block, name, by where it ends.
	brings map[int][]string
	// packages is where the file first names each package, by which perl has it, in the few forms known to: a variable, a
	// call with parentheses, a handle opened. doubts is the other text that may name one, tail the byte all text from which
	// may, and doubted where the first that may name each package starts, made when first asked for.
	packages map[string]int
	doubts   []doubt
	tail     int
	doubted  map[string]int
	// partly is where each `use` or BEGIN block ends that imports by a list not all literal words.
	partly map[int]bool
	// firstLoad is where the first statement that may load a module as perl compiles ends, one of a pragma aside.
	firstLoad int
	// several is every node with several readings, and how many it has.
	several map[cst.ID]int
	// aggregate is the sigil of the aggregate a variable node names where an element or slice is taken of it: the
	// `$a` of `$a[0]` names @a.
	aggregate map[cst.ID]string
	// blocks is where each block walked so far ends, by where it starts.
	blocks map[int]int
	// left is, innermost last, what was noted of the statements that leave each loop, eval and try being walked.
	left []departures
	// bodyEnd notes, for the loop whose body is being walked, what the body has replaced where it is taken to end; nil in
	// an arm of the body, whose end is not the body's.
	bodyEnd func()
	// depth is how many alternatives the walk is in, and jumps the label, or "", of each next, last or redo before it in
	// the loops around it, which may skip it. label is that of the statement being walked.
	depth int
	jumps []string
	label string
	// dead is whether the walk is past a loop that never ends, in the block around it: what is there never runs.
	dead bool
	// defined is the calls a condition proves defined where the walk is, as written, as definedCalls says.
	defined []string
	// never is each `&&` or `and` walked whose left cannot hold, `defined $x && ...` of an undef $x.
	never map[cst.ID]bool
	// ranThrough is, for each eval of a block and each list assignment, what is known where it is true, as evalBlock and
	// assignItems say.
	ranThrough map[cst.ID]*guardResult
	// evals is, for each eval of a block that no return leaves, the type of the block's last value.
	evals map[cst.ID]types.Type
	// returns is what the returns of the sub being walked give; nil outside a sub.
	returns *subReturns
	// assigned is every variable an assignment anywhere in the file writes, by name, as assignedNames says.
	assigned map[string]bool
	// hidden is what findOutOfSight finds, and deferred each `defer` of the block being walked so far.
	hidden   outOfSight
	turn     *turn // while opensIn asks
	deferred []N
	// topSubs is what fileSubs found, nil until it is asked.
	topSubs map[string]N
	// onlyRead is what bodyReads found of each sub, by its qualified name and the package of the call.
	onlyRead map[[2]string]bool
}

// walk types n and records its type under its identity.
func (w *nodeWalk[N]) walk(n N) types.Type {
	id := n.ID()
	if n.Marks()&cst.Damaged != 0 {
		w.types[id] = types.Any
		return types.Any
	}
	if late := w.late[id]; late != nil {
		defer w.declareLate(late)()
	}
	var t types.Type
	switch k := n.Readings(); k {
	case 0:
		return types.Unknown
	case 1:
		w.checkSlot(n, 0)
		t = w.reading(n, 0)
	default:
		t = w.readings(n, k)
	}
	if t != types.Unknown {
		w.types[id] = t
	}
	return t
}

// alternatives runs arm(0) to arm(k-1), each from the symbol table as it is now, and leaves each variable an arm
// touched at the join of what the arms that reach their end left it. Unless exhaustive says one arm always runs, what
// the variable held before is joined in too. arm reports whether it always exits, as a branch ending in `return` does;
// an arm that exits joins nothing.
func (w *nodeWalk[N]) alternatives(k int, exhaustive bool, arm func(int) bool) {
	w.depth++
	defer func() { w.depth-- }()
	w.arms(k, exhaustive, arm, nil)
}

// armEnds is what each arm left each name an arm wrote, by arm; nil for one that exits.
type armEnds []map[scopedName]entry

// arms is alternatives, joining only the arms keep names once every arm has run, given what each left; a nil keep
// keeps them all. With a keep the arms are readings, of which perl has one: what one declares is put back before the
// next too, and is there after them only where a kept one leaves it.
func (w *nodeWalk[N]) arms(k int, exhaustive bool, arm func(int) bool, keep func(armEnds) []int) {
	defer func(end func()) { w.bodyEnd = end }(w.bodyEnd)
	elems := w.elems
	left := elems // the element facts every arm leaves
	before := map[scopedName]entry{}
	updated := map[scopedName]Symbol{} // what the span around the arms is told of: each name an arm updates, before it does
	all := make(armEnds, k)
	for i := range k {
		w.st.PushFrame()
		if keep != nil {
			w.st.StartLog()
		}
		w.elems, w.bodyEnd = elems, nil
		exits := arm(i)
		if !exits {
			left = factsInBoth(left, w.elems)
		}
		wrote := map[scopedName]entry{}
		inner := map[scopedName]entry{} // what the arm left the variables of a block in it, which nothing after it reads
		for v, was := range w.st.Touched() {
			if !v.scope.open {
				inner[v] = w.st.entry(v)
				continue
			}
			wrote[v], updated[v] = entry{was, true}, was
		}
		if keep != nil {
			log := w.st.EndLog()
			maps.Copy(wrote, log)
			all[i] = w.leaves(before, wrote)
			w.undoArm(inner)
			w.st.PutBack(log)
			continue
		}
		end := w.leaves(before, wrote)
		w.undoArm(inner)
		if !exits {
			all[i] = end
		}
	}
	for v, was := range before {
		for _, end := range all {
			if _, wrote := end[v]; end != nil && !wrote {
				end[v] = was
			}
		}
	}
	w.elems = left
	var kept []int
	if keep == nil {
		kept = allReadings(k)
	} else {
		kept = keep(all)
	}
	for v, was := range before {
		var vals []Symbol
		reached, missing := false, false
		for _, i := range kept {
			if all[i] == nil {
				continue
			}
			reached = true
			if end := all[i][v]; end.held {
				vals = append(vals, end.Symbol)
			} else {
				missing = true
			}
		}
		if was.held && (!exhaustive || !reached) {
			vals = append(vals, was.Symbol)
		}
		if len(vals) == 0 {
			continue // no kept reading declares it
		}
		sym := vals[0]
		for _, s := range vals[1:] {
			if keep != nil {
				sym = joinRest(sym, s)
			}
			sym = joinSymbol(sym, s)
		}
		if was.ElemType != types.Unknown && slices.ContainsFunc(vals, func(s Symbol) bool { return s.ElemType == types.Unknown }) {
			sym.ElemType = types.Unknown // an arm that lost what the elements were may have written any
		}
		if missing { // perl may not have it, or has another of its name
			sym = joinRest(sym, Symbol{})
			if t, ok := sigilTypes[v.name[:1]]; ok {
				sym.Type, sym.ElemType = t, types.Unknown
			}
		}
		if first, ok := updated[v]; ok {
			w.st.put(v, first)
			w.st.set(v, sym)
		} else {
			w.st.put(v, sym)
		}
	}
}

// undoArm undoes what an arm did but to the variables of the blocks in it, inner: they keep the types it gave them.
func (w *nodeWalk[N]) undoArm(inner map[scopedName]entry) {
	w.st.UndoFrame()
	for v, end := range inner {
		if end.held {
			w.st.put(v, end.Symbol)
		}
	}
}

// leaves is what each name of wrote in a scope still open holds now, whose value before the arm it adds to before.
func (w *nodeWalk[N]) leaves(before, wrote map[scopedName]entry) map[scopedName]entry {
	end := map[scopedName]entry{}
	for v, was := range wrote {
		if !v.scope.open {
			continue
		}
		if _, seen := before[v]; !seen {
			before[v] = was
		}
		end[v] = w.st.entry(v)
	}
	return end
}

// reading types reading r of n by its rule's kind.
func (w *nodeWalk[N]) reading(n N, r int) types.Type {
	kind, ok := nodeRules[ruleText(n.Rule(r))]
	if !ok {
		// TestNodeInferCoversEveryGrammarRule holds every rule of the committed grammar to nodeRules or
		// nodeUnported; a rule in neither is walked as an unported one is.
		kind = rUnported
	}
	return w.rule(kind, n, r)
}

// ruleText is a rule's name less its citation: `term ::= term ARROW CAST_STAR` whichever perly.y line it cites.
func ruleText(name string) string {
	text, _, _ := strings.Cut(name, " #")
	return strings.TrimSpace(text)
}

// text is n's bytes in the source where n is one token: a terminal, or a node whose every reading is one
// terminal. Anything wider is "", so the walk learns structure from the parse and never from the source.
func (w *nodeWalk[N]) text(n N) string {
	for r := range n.Readings() {
		if n.Children(r) != 1 || n.Child(r, 0).Readings() != 0 {
			return ""
		}
	}
	sp := n.Span()
	return string(w.src[sp.Start:sp.End])
}

// children walks each child of reading r of n, in source order.
func (w *nodeWalk[N]) children(n N, r int) {
	for i := range n.Children(r) {
		w.walk(n.Child(r, i))
	}
}

// typeOf is the type the walk recorded for n.
func (w *nodeWalk[N]) typeOf(n N) types.Type {
	return w.types[n.ID()]
}

// valueOf is n's type as the context around it reads it: an aggregate in scalar context is its count.
func (w *nodeWalk[N]) valueOf(n N) types.Type {
	t := w.typeOf(n)
	if w.ctx[n.ID()] != types.ScalarCtx {
		return t
	}
	if t == types.Array || t == types.Hash || t == types.List {
		if narrowed, ok := types.NarrowByContext(t, types.ScalarCtx); ok {
			return narrowed
		}
	}
	return t
}

// report records d once. Inside a reading being weighed it is held with that reading, and reported only if the
// reading is kept. Only then does one that rests on an import the loader did not read become a note: while readings are
// weighed it counts as what it is without that import.
func (w *nodeWalk[N]) report(d Diagnostic) {
	if k := len(w.weighing); k > 0 {
		w.weighing[k-1].hold(d)
		return
	}
	if u := d.Unread; u.Module != "" { // perigrin, 2026-12-24: "accepted with a note unless we know exactly why perl would reject something"
		d.Severity = Info
		d.Kept = d.Message + ", unless " + load.WithoutLine(u.Cause()) + ", changes that"
		d.Message += ", unless " + u.Cause() + ", changes that"
	}
	if d.UndefAt > 0 { // perigrin, 2026-12-26, of an undef that only one path leaves: "Give a note"
		d.Severity = Info
		d.Kept = cmp.Or(d.Kept, d.Message)
		d.Message += fmt.Sprintf("; line %d gives the undef, on one path of several", 1+bytes.Count(w.src[:d.UndefAt-1], []byte("\n")))
		d.Suggestion = "test the value with `defined`, or give it a default with `//`"
	}
	if d.Code == CodeAmbiguous && w.ambiguousAt(d) {
		return
	}
	if w.said[d] {
		return
	}
	w.said[d] = true
	if d.Code == undeclaredCode {
		pkg, name, _ := strings.Cut(d.Message, " ")
		w.res.Undeclared = append(w.res.Undeclared, Undeclared{Name: name, Package: pkg, Byte: int(d.StartByte)})
		return
	}
	if strictError(d) {
		w.res.Strict = append(w.res.Strict, d)
		return
	}
	if w.dead && (d.Code == CodeTypeMismatch || d.Code == CodeCoercionMismatch || d.Code == CodeLossyCoercion) {
		return // what only running it shows
	}
	w.res.Diagnostics = append(w.res.Diagnostics, d)
}

// unwrap follows n down the rules that only pass their one child's value on (expr ::= listexpr, term ::= scalar, ...)
// to the node that gives it, and returns that node and the rule it is read by, "" for a leaf. It stops at a node of
// several readings, whose rule is no one rule.
func (w *nodeWalk[N]) unwrap(n N) (N, string) {
	for n.Readings() == 1 {
		rule := ruleText(n.Rule(0))
		if nodeRules[rule] != rPass {
			return n, rule
		}
		c, ok := w.only(n, 0)
		if !ok {
			return n, rule
		}
		n = c
	}
	return n, ""
}

// only is reading r of n's one child that has readings of its own, a nonterminal, where it has exactly one.
func (w *nodeWalk[N]) only(n N, r int) (N, bool) {
	var found N
	k := 0
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Readings() > 0 {
			found, k = c, k+1
		}
	}
	return found, k == 1
}

// items is the terms of a comma list n, in order: `1, @a, 2` is three; anything else is itself.
func (w *nodeWalk[N]) items(n N) []N {
	u, rule := w.unwrap(n)
	switch rule {
	case "listexpr ::= listexpr PERLY_COMMA term":
		return append(w.items(u.Child(0, 0)), u.Child(0, 2))
	case "listexpr ::= listexpr PERLY_COMMA":
		return w.items(u.Child(0, 0))
	case "optexpr ::= empty", "optlistexpr ::= empty", "empty ::=":
		return nil
	}
	return []N{n}
}

// lastItem is the last of n's items, without a visit to those before it; it has none where n is empty.
func (w *nodeWalk[N]) lastItem(n N) (N, bool) {
	for {
		u, rule := w.unwrap(n)
		switch rule {
		case "listexpr ::= listexpr PERLY_COMMA term":
			return u.Child(0, 2), true
		case "listexpr ::= listexpr PERLY_COMMA":
			n = u.Child(0, 0)
		case "optexpr ::= empty", "optlistexpr ::= empty", "empty ::=":
			return n, false
		default:
			return n, true
		}
	}
}

// isList is whether n is a list with a comma of its own, read one way.
func (w *nodeWalk[N]) isList(n N) bool {
	_, rule := w.unwrap(n)
	return nodeRules[rule] == rList
}

// parenthesized is the list inside n where n is a term written in parentheses, `(EXPR)` or `()`.
func (w *nodeWalk[N]) parenthesized(n N) ([]N, bool) {
	u, rule := w.unwrap(n)
	switch rule {
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
		return w.items(u.Child(0, 1)), true
	case "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE", "myterm ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":
		return nil, true
	}
	return nil, false
}

// shape is n's shape as CORE.tpm's candidates take an operand: "@" for a parenthesized list of other than one item,
// "$" for anything else.
func (w *nodeWalk[N]) shape(n N) string {
	if items, ok := w.parenthesized(n); ok && len(items) != 1 {
		return "@"
	}
	return "$"
}

// variable is the sigil and name of n where n is a variable, `$x`, `@a` or `%h`, as perl names it: `${x}` is `$x`.
func (w *nodeWalk[N]) variable(n N) (sigil, name string, ok bool) {
	u, rule := w.unwrap(n)
	var leaf string
	switch rule {
	case "scalar ::= PERLY_DOLLAR", "ary ::= PERLY_SNAIL", "hsh ::= PERLY_PERCENT_SIGN":
		leaf = w.text(u)
	case "myterm ::= scalar", "myterm ::= ary", "myterm ::= hsh", "my_var ::= scalar", "my_var ::= ary",
		"my_var ::= hsh", "my_scalar ::= scalar", "fieldvar ::= scalar", "fieldvar ::= ary", "fieldvar ::= hsh":
		return w.variable(u.Child(0, 0))
	default:
		return "", "", false
	}
	leaf = strings.Join(strings.Fields(leaf), "")
	if len(leaf) < 2 {
		return "", "", false
	}
	sigil, name = leaf[:1], leaf[1:]
	if strings.HasPrefix(name, "{") && strings.HasSuffix(name, "}") {
		name = name[1 : len(name)-1]
	}
	if w.pending[u.Span().Start] {
		name += pendingMark
	}
	return sigil, name, true
}

// lookupVar is the type of the variable sigil+name where the walk is: its symbol's, or its sigil's.
func (w *nodeWalk[N]) lookupVar(sigil, name string) types.Type {
	fallback, ok := sigilTypes[sigil]
	if !ok {
		return types.Unknown
	}
	if sym, ok := w.st.Lookup(sigil + name); ok && sym.Type != types.Unknown {
		return sym.Type
	}
	return fallback
}

// declare defines each variable `my`, `our` or `state` declares in t, its myterm, at its sigil's type.
func (w *nodeWalk[N]) declare(t N) {
	vars := []N{t}
	if items, ok := w.parenthesized(t); ok {
		vars = items
	}
	for _, v := range vars {
		sigil, name, ok := w.variable(v)
		if !ok {
			continue
		}
		sp := v.Span()
		w.st.Define(Symbol{
			Name: sigil + name, Type: sigilTypes[sigil], Kind: SymVariable,
			StartByte: uint32(sp.Start), EndByte: uint32(sp.End), decl: v.ID(),
		})
	}
}

// checkOperand reports n, an operand of op on side, where its type does not satisfy expected, as a coercion
// mismatch. It is judged as finite and numified say, and a builtin's result also as succeeded says. forcedUndef
// overrides operandMismatch's reading of the whole type where that would excuse it: that escape must not stand in for
// the ordinary report once excusesMismatch has refused to forgive the Undef of a call markedPossibleUndef names.
func (w *nodeWalk[N]) checkOperand(n N, expected types.Type, op, side string) {
	actual := w.typeOf(n)
	if w.opts.satisfies(numified(finite(actual), expected), expected) {
		return
	}
	forced := w.forcedUndef(n, actual, expected)
	if !forced &&
		(w.opts.satisfies(numified(finite(w.succeeded(n, actual)), expected), expected) || w.excusesMismatch(n, actual, expected)) {
		return
	}
	severity, message, ok := operandMismatch(w.opts, actual, expected, op, side)
	if !ok && forced {
		severity, message, ok = Error, fmt.Sprintf("%s operand of %q: expected %s, got %s", side, op, expected, actual), true
	}
	if !ok || w.opts.silenced(w.warningsOff, actual, expected) {
		return
	}
	at := w.undefFrom(n, actual)
	if rest := actual &^ types.Undef; at > 0 && !w.excusesMismatch(n, rest, expected) {
		at = 0 // what is wrong is not the undef
		if s, _, ok := operandMismatch(w.opts, rest, expected, op, side); ok {
			severity = s
		}
	}
	sp := n.Span()
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End),
		Severity: severity, Code: CodeCoercionMismatch, Message: message, UndefAt: at,
	})
}

// lossyCoercion reports whether n, typed actual, is a coercion perl makes
// silently but that loses its value, and so takes no ordinary mismatch: a
// reference or an object where a Str or a number is expected, and a Str
// of unknown content where a number is. perl 5.42 -w is silent on `print
// $hashref`, which prints HASH(0x...), on `$h + 1`, which adds the
// address, on `version->new("1.2") <= version->new("1.3")`, which
// overloading compares, and on `"$]" < 5.016`. PSC cannot see most
// overloads -- version's come from XS -- so an object is judged as any
// reference is. Under WarnLossyCoercion it reports one as a
// lossy-coercion warning.
//
// A DualVar where a string or a number is expected is one too: the slot
// reads one of its values, as readLeg says, and drops the other. perl
// 5.42 -w is silent on `dualvar(5, "x") + 1`, which is 6, and on `lc
// dualvar(5, "x")`, which is "x", but `0 + "$d"` is 0, not 5 (the
// paper's Example 4, and its [Coerce-DualVar]).
//
// A string literal's content is known: one that looks like a number is
// no coercion at all, as perl 5.42 -w is silent on `"3" + 1`, and one that
// does not is reported as it is, as perl warns `Argument "abc" isn't
// numeric` on `"abc" + 1`.
//
// A slot typed X|Undef coerces a defined value to X, as X itself does:
// perl 5.42 -w is silent on Socket's `sockaddr_in("80", $addr)`, whose
// port is `Int|Undef`. So the Undef is set aside before judging. What is
// left must still be one target: Str|FileHandle stays a union no
// reference is coerced to.
func (w *nodeWalk[N]) lossyCoercion(n N, actual, expected types.Type) bool {
	if defined := expected &^ types.Undef; defined != types.Unknown {
		expected = defined
	}
	written := actual
	actual = numified(finite(actual), expected)
	if actual == types.Unknown || expected == types.Unknown {
		return false
	}
	from := actual
	actual = numified(readLeg(actual, expected, types.DualVar, types.Num), expected)
	dualToValue := from&types.DualVar != 0 && types.TypeSatisfies(actual, expected)
	refToValue := actual&lostRef(expected) != 0 && types.IsSubtype(actual, types.Str|types.Ref)
	strToNum := types.IsSubtype(expected, types.Num) && types.IsSubtype(actual, types.Str) &&
		actual&^(types.Num|types.NaN|types.Inf) != 0
	if !dualToValue && !refToValue && !strToNum {
		return false
	}
	if content, known := w.literalContent(n); known && strToNum && !dualToValue {
		return numericString.MatchString(content)
	}
	if w.opts.WarnLossyCoercion {
		sp := n.Span()
		w.report(Diagnostic{
			StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Warning,
			Code: CodeLossyCoercion, Message: "lossy coercion of " + written.String() + " to " + expected.String(),
		})
	}
	return true
}

// literalContent is the content of n where n is a string literal that interpolates nothing, `'abc'` or `"abc"`.
func (w *nodeWalk[N]) literalContent(n N) (string, bool) {
	u, rule := w.unwrap(n)
	if rule != "term ::= THING" {
		return "", false
	}
	t := w.text(u)
	if len(t) < 2 || (t[0] != '\'' && t[0] != '"') || t[len(t)-1] != t[0] {
		return "", false
	}
	body := t[1 : len(t)-1]
	if t[0] == '\'' {
		body = strings.NewReplacer(`\\`, `\`, `\'`, `'`).Replace(body)
	}
	return body, true
}
