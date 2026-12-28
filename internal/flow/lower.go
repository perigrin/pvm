// ABOUTME: Lowering: one walk down the tree that writes the program as operations in blocks. This file has the
// ABOUTME: statements, the loops and jumps, the names in scope, and what stands in for a piece that is not lowered yet.

package flow

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

type node = cst.SPPFNode

// name is a variable in scope, with the ones seen before it. A package variable hides a `my` of its name with none.
type name struct {
	text string
	v    varID
	next *name
}

// jumps is where the jumps out of the turn of a loop go, innermost first.
type jumps struct {
	label              string
	next, last, redone blockID
	outer              *jumps
}

type lowerer struct {
	*Program
	// src is the text that is read, and at where it stands in the file: a piece of a string is parsed by itself.
	src []byte
	at  int
	// file is the whole source, for the here-documents.
	file []byte

	scope  *name
	pkg    string
	fixed  map[string]*constant // the subs that only give a constant, by full name; nil where that is not sure
	bodied map[string]int       // how many bodies the file gives a sub, by its name; nil until it is asked
	loop   *jumps
	// placed are the variables of the loops around it that may be another name for a place that has no versions.
	placed []varID
	cur    blockID
	body   bodyID
	// perhaps is whether what is lowered may not run, though the variables that it declares stay in scope; skipped are
	// those of it that stand where a constant says that it does not.
	perhaps bool
	skipped []Op
	// later are the bodies of the subs met so far, lowered once the code around them is, so that the operations of a
	// block follow each other.
	later []func()
	vars  map[int]varID // by the byte they are declared at, as one declaration may be lowered in several readings

	questions []Question
	asked     [][]OpID // the opAsk of each question; none where the code around it is not lowered
	quiet     bool     // an expression is lowered to look at, and changes nothing

	loaded    *load.Result
	guards    func(module string) map[string]string
	subs      map[string]bool // the names of the file's subs and of those its imports that were read put in a builtin's place
	unread    map[string]bool // the modules whose exports are not known
	wanted    map[string]bool // the names they are asked for
	unnamed   bool            // one was asked for more than its `use` names
	bitwise   bool            // `|` and its like work on numbers only
	patterns  bool            // a pattern may hold code
	evalled   bool            // so may one that is made at run time
	numbers   bool            // a number as it is written may be an object, as under `use bigint`
	strings   bool            // so may a string
	utf8      bool            // names may have letters beyond ASCII
	tying     bool            // an array, a hash or a handle may be tied, and what is done to it is a call
	sorts     bool            // the comparison of a sort may write what it compares
	computed  bool            // code that runs as the file is compiled may name a sub in a way that is worked out
	redirects bool            // what is printed without naming a handle, or to STDOUT, may go anywhere
	arms      int             // how many nodes with several readings are open
	assigned  bool            // the `my` that is lowered now is assigned to at once
	depth     int             // of strings in code in strings
}

// lower writes down the program of root, the parse of src under loaded. guards is what the subs of a module prove, as
// load.Facts has it.
func lower(root node, src []byte, questions []Question, loaded *load.Result, guards func(module string) map[string]string) (*Program, [][]OpID) {
	subs, unread := map[string]bool{}, map[string]bool{}
	for _, d := range loaded.Decls {
		if d.Overrides() {
			subs["CORE::GLOBAL::"+d.Name] = true
		}
	}
	unnamed := false
	if bytes.Contains(src, []byte("CORE::GLOBAL")) {
		for _, m := range global.FindAllSubmatch(src, -1) {
			subs["CORE::GLOBAL::"+string(m[1])] = true
			unnamed = unnamed || len(m[1]) == 0
		}
	}
	for _, u := range loaded.Unread {
		unread[u.Module] = true
		unnamed = unnamed || strings.HasSuffix(u.Reason, "export list is computed")
	}
	l := &lowerer{Program: &Program{twice: map[varID][]span{}}, src: src, file: src, vars: map[int]varID{}, questions: questions,
		pkg: "main", fixed: map[string]*constant{}, asked: make([][]OpID, len(questions)), loaded: loaded, guards: guards, subs: subs, unread: unread, wanted: map[string]bool{}, unnamed: unnamed}
	has := func(word string) bool { return len(after(src, word, 1)) > 0 }
	l.overloads = has("overload")
	l.anytime = l.overloads || has("tie") || has("SIG") || has("DESTROY") || has("AUTOLOAD")
	l.tying = has("tie") || has("dbmopen")
	l.ties = l.tying && tiesOld.Match(src)
	l.sorts = has("sort") && (sortsWrite.Match(src) || sortsUse.Match(sortsRead.ReplaceAllLiteral(src, []byte(" "))))
	l.computed = has("BEGIN") && globComputed.Match(src)
	l.unnamed = l.unnamed || importCalled.Match(src)
	l.reblesses = has("bless") && blessesOld.Match(src)
	l.gotos = has("goto")
	l.evalled = has("re") && evalsPatterns.Match(src)
	l.patterns = l.evalled || codeInPattern.Match(src)
	l.strings = has("constant") && bytes.Contains(src, []byte("overload::constant"))
	l.numbers = l.strings || has("use") && bigNumbers.Match(src)
	if l.numbers { // they are imported with it
		l.wanted["hex"], l.wanted["oct"] = true, true
	}
	l.utf8 = has("utf8")
	l.redirects = has("select") || has("open") && opensOut.Match(src)
	for _, at := range after(src, "use", -1) {
		if m := perlVersion.FindSubmatch(src[at:]); m != nil {
			l.bitwise = len(m[1]) >= 2 && string(m[1]) >= "28" && !noFeature.Match(src)
			break
		}
	}
	exports := has("import") || has("Exporter") || has("subs")
	for _, at := range after(src, "sub", -1) {
		if m := subName.FindSubmatch(src[at:]); m != nil {
			name := string(m[1])
			short := name[strings.LastIndex(name, ":")+1:]
			subs[name], subs[short] = true, true
			l.wanted[short] = l.wanted[short] || exports // another package of the file may import it
		}
	}
	l.bodies = append(l.bodies, body{parent: none})
	l.start(l.entry(0))
	l.statements(root, 0, len(src), VoidContext, false)
	l.stop()
	for len(l.later) > 0 {
		f := l.later[0]
		l.later = l.later[1:]
		f()
	}
	l.finish()
	return l.Program, l.asked
}

var (
	opensOut      = regexp.MustCompile(`\bopen\b[\s(*\\]*STD(?:OUT|ERR)\b`)
	evalsPatterns = regexp.MustCompile(`\buse\s+re\b[^;]*\beval\b`)
	bigNumbers    = regexp.MustCompile(`\buse\s+big(?:int|num|rat|float)\b|:constant\b`)
	perlVersion   = regexp.MustCompile(`^\s+v?5\.(\d+)`)
	noFeature     = regexp.MustCompile(`\bno\s+feature\b`)
	// global is a sub for every package, by its name or none where that is worked out. globComputed is a glob whose name is.
	global       = regexp.MustCompile(`CORE::GLOBAL(?:::)?(\w*)`)
	globComputed = regexp.MustCompile(`\*\s*\{|\*\$\w+\s*=[^=~]`)
	importCalled = regexp.MustCompile(`(?s)\buse\s+if\b|\bBEGIN\b.*(?:->\s*import|\buse_ok)\b`)
	subName      = regexp.MustCompile(`^\s+([\w:]+)`)
	tiesOld      = regexp.MustCompile(`\btie\b\s*\(?\s*(?:[@%]\s*[${]|[^,;]*->)`)
)

// after is where the first n places end at which src has word as a word of its own, or all of them where n is -1. A
// search with a pattern over each file took longer than all the rest.
func after(src []byte, word string, n int) (out []int) {
	letter := func(i int) bool {
		return i >= 0 && i < len(src) && (src[i] == '_' || src[i]|0x20 >= 'a' && src[i]|0x20 <= 'z' || src[i] >= '0' && src[i] <= '9')
	}
	for at := 0; len(out) != n; {
		i := bytes.Index(src[at:], []byte(word))
		if i < 0 {
			break
		}
		i += at
		at = i + len(word)
		if !letter(i-1) && !letter(at) {
			out = append(out, at)
		}
	}
	return out
}

// blessesOld is a `bless` of what is not made for it.
var blessesOld = regexp.MustCompile(`\bbless\b(?:\s*\(\s*|\s+)(?:[^\s{\[\\+s]|\\\s*(?:[^m\s]|m[^y])|s[^u])|\\&(?:CORE::)?bless\b`)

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
	if op.Kind != opChoice && op.Kind != opArm && op.Kind != opNow {
		op.Args = l.late(op)
	}
	op.block = l.cur
	if l.overloads && op.runs == runsObject && op.writes == nil {
		op.hands = true
		op.writes = l.union(op.Args).vars
	}
	if l.quiet {
		op.writes, op.lends, op.runs = nil, nil, runsNothing
	}
	for i := range op.Args {
		if a := &op.Args[i]; a.end == 0 {
			a.start, a.end = op.Start, op.End
		}
	}
	l.ops = append(l.ops, op)
	return OpID(len(l.ops) - 1)
}

// late is op's operands as op finds them: one that is another name for a variable that was written since has what that
// has now. shortcut: only what an operation names in writes counts, and not what code that is run writes; stage 2, with a
// version for each name, drops this.
func (l *lowerer) late(op Op) []Operand {
	args := op.Args
	for i, a := range args {
		if a.kind != resultOf || op.Kind == opWrite && i == 0 {
			continue
		}
		var written []varID
		for _, v := range l.ops[a.op].names.vars {
			if slices.ContainsFunc(l.ops[a.op+1:], func(o Op) bool { return o.Kind != opTurn && slices.Contains(o.writes, v) }) {
				written = append(written, v)
			}
		}
		if len(written) > 0 {
			args = slices.Clone(args)
			args[i] = l.orNow(a, written, op)
		}
	}
	return args
}

// orNow is a or what one of vars has now, for op.
func (l *lowerer) orNow(a Operand, vars []varID, op Op) Operand {
	if len(vars) == 0 {
		return a
	}
	both := []Operand{a}
	for _, v := range vars {
		both = append(both, Operand{kind: variable, v: v})
	}
	return result(l.add(Op{Kind: opNow, Args: both, Start: op.Start, End: op.End, names: l.operand(a)}))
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

// down is n, or what stands alone in it: the node below it that has a rule of more than one symbol, a leaf in it, or
// several readings. Parentheses are gone through where parens says so.
func down(n node, parens bool) node {
	for n.Readings() == 1 {
		switch {
		case n.Children(0) == 1 && n.Child(0, 0).Readings() > 0:
			n = n.Child(0, 0)
		case parens && rule(n, 0) == "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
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

func (l *lowerer) find(text string) (varID, bool) {
	for x := l.scope; x != nil; x = x.next {
		if x.text == text {
			return x.v, x.v != none
		}
	}
	return none, false
}

func (l *lowerer) bring(text string, v varID) { l.scope = &name{text, v, l.scope} }

// declare brings the `my` variable text, declared at byte at, into scope. Only one of a single value has its own varID:
// shortcut: an array or a hash is only a name, its values are not followed until stage 2.
func (l *lowerer) declare(text string, at int) varID {
	if text == "" || text[0] != '$' || l.quiet {
		l.bring(text, none)
		return none
	}
	v, ok := l.vars[at]
	if !ok {
		v = varID(len(l.Program.vars))
		l.Program.vars = append(l.Program.vars, scalar{name: text, body: l.body})
		l.vars[at] = v
	}
	l.bring(text, v)
	return v
}

// --- what is not done yet ---

var (
	mentioned = regexp.MustCompile(`\$[#\s]*\{?\s*([\w\p{L}\p{N}]+)`)
	codeIn    = regexp.MustCompile(`[@$]\{|\((?:\?\??|\*)\{`)
	evals     = regexp.MustCompile(`\beval\b\s*[^\s{]|/\w*ee`)
	aName     = regexp.MustCompile(`^[&*$@%]?\w`)
	inputs    = regexp.MustCompile(`\b(?:ARGV|ENV)\b`)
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
	m := mention{text: l.text(n)}
	seen := map[node]bool{}
	named := map[string]bool{"$_": true}
	all := false
	var walk func(n node, declares bool)
	walk = func(n node, declares bool) {
		if seen[n] {
			return
		}
		seen[n] = true
		if n.Symbol() == "bare_statement_utilize" {
			l.imports(n)
		}
		declares = declares || n.Symbol() == "myattrterm" || n.Symbol() == "bare_statement_field_declaration"
		for r := range n.Readings() {
			block := rule(n, r) == "term ::= UNIOP block"
			for i, c := range kids(n, r) {
				if declares && c.Symbol() == "ASSIGNOP" {
					declares = false
				}
				if !block || i > 0 {
					walk(c, declares)
				}
			}
		}
		if n.Readings() > 0 || empty(n) {
			return
		}
		s := l.text(n)
		switch {
		case strings.IndexByte("$@%&*", s[0]) >= 0 && n.Symbol() != "FORMRBRACK":
			if i := strings.LastIndexByte(s, '$'); i >= 0 {
				named[plainName(s[i:])] = true
			}
			if declares {
				m.declared = append(m.declared, n)
			}
		case s == "eval" || s == "evalbytes" || s == "CORE::eval" || s == "CORE::evalbytes":
			all = true
		case n.Symbol() == "THING" || n.Symbol() == "PMFUNC" || n.Symbol() == "FUNC" && !wordly(s) || n.Symbol() == "FORMRBRACK":
			if strings.HasPrefix(s, "<<") {
				from, to, ok := l.hereBody(l.at+n.Span().Start, s)
				all = all || !ok
				s = string(l.file[from:to])
				m.text += s
			} else if n.Symbol() == "PMFUNC" && strings.Contains(quoted(s).flags, "e") {
				all = all || strings.Count(quoted(s).flags, "e") > 1 || strings.Contains(s, "#")
			}
			if strings.Contains(s, "<<") && !constantString(s) { // code in it may open a here-document, whose body is elsewhere
				all = true
				m.text = string(l.file)
			}
			all = all || (codeIn.MatchString(s) || n.Symbol() == "FORMRBRACK") && (strings.Contains(s, "#") || evals.MatchString(s))
			for _, x := range mentioned.FindAllStringSubmatch(s, -1) {
				named["$"+x[1]] = true
			}
		}
	}
	walk(n, false)
	if all {
		m.vars = l.inSight()
		return m
	}
	for x := l.scope; x != nil; x = x.next {
		if named[x.text] {
			named[x.text] = false // one that is hidden is not named
			if x.v != none {
				m.vars = append(m.vars, x.v)
			}
		}
	}
	return m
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
	id := l.add(Op{Kind: opNotDone, Context: ctx, Start: l.at + start, End: l.at + end, writes: m.vars, lends: m.vars, runs: runsAny,
		names: stands{other: true}})
	for q := range l.questions {
		if at := l.questions[q].Byte; l.at+start <= at && at < l.at+end {
			l.asked[q] = append(l.asked[q], id)
		}
	}
	l.anyJump()
	return result(id)
}

// notDoneNode is notDone for n. scoped is whether what n declares ends with it.
func (l *lowerer) notDoneNode(n node, scoped bool, ctx Context) Operand {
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
	id := l.emit(n, Op{Kind: opNotDone, Name: "eval", Args: x, Context: ctx, writes: vs, lends: vs, runs: runsAny})
	l.anyJump()
	return result(id)
}

// anyJump notes that what was just done, by code that is not followed, may leave each loop around it, or go on.
func (l *lowerer) anyJump() {
	if l.quiet || l.loop == nil {
		return
	}
	on := l.newBlock()
	for j := l.loop; j != nil; j = j.outer {
		for _, b := range []blockID{j.next, j.last, j.redone} {
			l.edge(b, none, 0)
		}
	}
	l.jump(on)
	l.start(on)
}

// inSight is every variable that code run here by an eval of a string may name.
func (l *lowerer) inSight() []varID {
	var vs []varID
	seen := map[string]bool{}
	for x := l.scope; x != nil; x = x.next {
		if !seen[x.text] && x.v != none {
			vs = append(vs, x.v)
		}
		seen[x.text] = true
	}
	return vs
}

// --- statements ---

// statements lowers the statements below n, which are those from byte from to byte to of the text. The value of the last
// is what it gives, where value asks for it.
func (l *lowerer) statements(n node, from, to int, ctx Context, value bool) Operand {
	var all []node
	for n = seq(n); n.Readings() == 1 && rule(n, 0) == "stmtseq ::= stmtseq fullstmt"; n = n.Child(0, 0) {
		all = append(all, n.Child(0, 1))
	}
	if n.Readings() > 1 {
		all = append(all, n)
	}
	slices.Reverse(all)
	var out Operand
	if value && len(all) == 0 {
		out = l.nothing(n, ctx)
	}
	for i, s := range all {
		l.answer(from, s.Span().Start)
		if last := value && i == len(all)-1; last {
			out = l.statement(s, "", ctx, true)
		} else {
			l.statement(s, "", VoidContext, false)
		}
		from = s.Span().End
	}
	l.answer(from, to)
	return out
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
	x := l.piece(q.Expr, q.Byte, false, func(n node) Operand { return l.statements(n, 0, 0, ctx, true) })
	return l.add(Op{Kind: opAsk, Context: ctx, Args: []Operand{x}, Start: q.Byte, End: q.Byte})
}

func (l *lowerer) nothing(n node, ctx Context) Operand {
	t := one(Undef)
	if ctx == ListContext {
		t = list{}.typ()
	}
	return result(l.emit(n, Op{Kind: opMade, Type: t}))
}

// unknown is a value of which nothing is known.
func (l *lowerer) unknown(n node, ctx Context) Operand {
	return l.made(n, notKnown(nil, 0, &Op{Context: ctx}))
}

func (l *lowerer) made(n node, t Type) Operand {
	return result(l.emit(n, Op{Kind: opMade, Type: t}))
}

// block lowers a block with a scope of its own.
func (l *lowerer) block(n node, ctx Context, value bool) Operand {
	scope, pkg, perhaps := l.scope, l.pkg, l.perhaps
	l.perhaps = false
	defer func() { l.scope, l.pkg, l.perhaps = scope, pkg, perhaps }()
	return l.statements(n, n.Span().Start, n.Span().End, ctx, value)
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
			b := l.newBlock()
			l.blocks[b].entry = true
			l.jump(b)
			l.start(b)
		}
		return l.statement(k[2], l.text(k[0]), ctx, value)
	case "bare_statement_expression":
		return l.expressionStatement(k[0], label, ctx, value)
	case "bare_statement_if", "bare_statement_unless":
		scope := l.scope
		defer func() { l.scope = scope }()
		return l.ifElse(n, k[3], k[5], k[6], name == "bare_statement_unless", ctx, value)
	case "bare_statement_while", "bare_statement_until":
		scope := l.scope
		l.while(n, label, k[3], name == "bare_statement_until", func() { l.block(k[6], VoidContext, false) }, func() { l.block(k[7], VoidContext, false) })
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
		l.pkg = l.text(k[1])
	case "bare_statement_package_definition", "bare_statement_class_definition":
		scope, pkg := l.scope, l.pkg
		l.pkg = l.text(k[1])
		l.block(k[len(k)-2], VoidContext, false)
		l.scope, l.pkg = scope, pkg
	case "bare_statement_field_declaration":
		l.notDoneNode(n, false, VoidContext)
	case "bare_statement_sub_signature", "bare_statement_sub_traditional", "bare_statement_phaser":
		l.sub(n, true)
		l.fixedSub(n)
	case "bare_statement_utilize":
		l.pragma(l.text(k[0]), l.text(k[2]), k[len(k)-2])
		if !empty(k[len(k)-2]) {
			l.sub(n, true)
			l.imports(n)
		}
	case "bare_statement_yadayada":
		l.leave()
	case "bare_statement_format": // a sub that a `write` calls
		l.inBody(true, false, func() { l.notDoneNode(n, true, VoidContext) })
	default: // try, defer, given, when, and what a plugin adds
		x := l.notDoneNode(n, true, ctx)
		if strings.HasPrefix(l.text(n), "defer") && !l.quiet { // it runs where the block around it is left
			for _, v := range l.ops[x.op].writes {
				l.Program.vars[v].any = true
			}
		}
		return x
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
		return l.expr(n, ctx)
	}
	x, how, c := n.Child(0, 0), n.Child(0, 1).Symbol(), n.Child(0, 2)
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
		l.foreach(n, label, []loopName{{text: "$_", at: l.at + n.Span().Start}}, l.exprs(c), func() {
			outer := l.scope
			l.mayRun(func() { l.expr(x, VoidContext) })
			for y := l.scope; y != outer; y = y.next {
				stay = append(stay, y)
			}
		}, func() {})
		for _, y := range slices.Backward(stay) {
			l.bring(y.text, y.v)
		}
	default:
		return l.notDoneNode(n, false, ctx)
	}
	if value { // that of a statement before it, or whatever it left behind
		return l.unknown(n, ctx)
	}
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
	test := OpID(len(l.ops) - 1)
	var arms []Operand
	// The arm's own edge into end is from the block that its value is in.
	finish := func(x Operand) {
		if value {
			arms = append(arms, l.arm(n, x, ctx, everything))
		}
		l.jump(end)
	}
	l.start(yes)
	if body.Symbol() == "mblock" {
		finish(l.block(body, ctx, value))
	} else {
		l.mayRun(func() { finish(l.expr(body, ctx)) })
	}
	l.start(no)
	switch {
	case rest == node{} || empty(rest):
		var x Operand
		if value {
			x = l.tested(n, cond, test, not, ctx)
		}
		finish(x)
	case rest.Children(0) == 2: // else BLOCK
		finish(l.block(rest.Child(0, 1), ctx, value))
	default: // elsif
		k := kids(rest, 0)
		finish(l.ifElse(rest, k[2], k[4], k[5], false, ctx, value))
	}
	l.start(end)
	if !value {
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
	case op.Kind == opTurns:
		return l.made(n, one(Int))
	case op.Keep == truth:
		return l.arm(n, op.Args[0], ctx, truth[left])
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
	l.jump(head)
	l.looping(jumps{label: label, next: next, last: end, redone: turn}, func() {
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
	l.jump(turn)
	start := OpID(len(l.ops))
	l.loop = &jumps{label: label, next: next, last: end, redone: turn, outer: l.loop}
	l.start(turn)
	x := l.block(body, ctx, value)
	if value {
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
	body := func(b node) func() { return func() { l.block(b, VoidContext, false) } }
	var names []loopName
	var list, block, cont node
	switch rule(n, 0) {
	case "bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mnexpr PERLY_SEMICOLON texpr PERLY_SEMICOLON mintro mnexpr PERLY_PAREN_CLOSE mblock":
		if !empty(k[3]) {
			l.expressionStatement(k[3], "", VoidContext, false)
		}
		l.while(n, label, k[5], false, body(k[10]), func() {
			if !empty(k[8]) {
				l.expressionStatement(k[8], "", VoidContext, false)
			}
		})
		return
	case "bare_statement_for ::= KW_FOR PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":
		names = []loopName{{text: "$_", at: l.at + n.Span().Start}}
		list, block, cont = k[3], k[5], k[6]
	case "bare_statement_for ::= KW_FOR scalar PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock cont":
		names = l.loopNames(k[1])
		if len(names) == 1 {
			v, ok := l.find(names[0].text)
			names[0].my = ok && l.Program.vars[v].name != "$_"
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
	l.foreach(n, label, names, l.exprs(list), body(block), body(cont))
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
	list := result(l.emit(n, Op{Kind: opList, Context: ListContext, Args: items}))
	over := l.union(items)
	overInput := l.overInput(items)
	head, turn, next, end := l.newBlock(), l.newBlock(), l.newBlock(), l.newBlock()
	some := l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: 1})
	l.branch(some, head, end)
	scope, placed := l.scope, l.placed
	l.looping(jumps{label: label, next: next, last: end, redone: turn}, func() {
		l.start(head)
		items = slices.Clone(items)
		for i, it := range items { // a turn before may have written what it is another name for
			if it.kind == resultOf {
				items[i] = l.orNow(it, l.operand(it).vars, Op{Start: l.at + n.Span().Start, End: l.at + n.Span().End})
			}
		}
		for i, x := range names {
			v := l.declare(x.text, x.at)
			if v == none {
				continue
			}
			it := &l.Program.vars[v]
			it.absent = i > 0 || slices.ContainsFunc(over.vars, func(v varID) bool { return l.Program.vars[v].absent })
			it.any = it.any || over.glob || slices.ContainsFunc(over.vars, func(v varID) bool { return l.Program.vars[v].any }) // what is written to a glob is another thing the glob has
			it.standsFor, it.elsewhere, it.overInput, it.part = over.vars, over.other, overInput, over.part
			op := Op{Kind: opTurn, Args: items, Index: i, Step: len(names), writes: []varID{v}, sure: true}
			if over.other || over.place {
				l.placed = append(slices.Clip(l.placed), v)
			}
			if over.other || over.place || !x.my { // other code reaches it, or what it stands for, by a name
				op.lends = []varID{v}
			}
			l.emit(n, op)
		}
		l.jump(turn)
		l.start(turn)
		body()
		l.jump(next)
		l.start(next)
		cont()
		more := l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: len(names) + 1})
		l.edge(head, more, 0)
		l.jump(end)
	})
	l.scope, l.placed = scope, placed
	l.start(end)
}

func (l *lowerer) overInput(items []Operand) bool {
	return slices.ContainsFunc(items, func(o Operand) bool {
		return o.kind == resultOf && l.ops[o.op].Name == input || o.kind == variable && l.Program.vars[o.v].overInput
	})
}

// jumpOut lowers last, next, redo and goto.
func (l *lowerer) jumpOut(n node, how, label string) {
	if how == "goto" || how == "dump" {
		l.leave() // a label it may reach is entered from outside
		return
	}
	for j := l.loop; j != nil; j = j.outer {
		if label != "" && j.label != label {
			continue
		}
		l.jump(map[string]blockID{"next": j.next, "last": j.last, "redo": j.redone}[how])
		l.start(l.newBlock())
		return
	}
	// shortcut: it leaves the sub for a loop of a caller, which perl warns of; that loop's end does not hear of it
	l.leave()
}

// --- subs ---

// sub lowers the body of n, a sub or a phaser. named is whether it can be called before the code above it has run.
func (l *lowerer) sub(n node, named bool) {
	if len(l.unread) > 0 && strings.Contains(l.text(n), "use") { // one in it goes for the code after it, which is lowered first
		l.mentions(n)
	}
	l.inBody(named, named && runsEarly.MatchString(l.text(n)), func() {
		l.bring("$_", none)
		if head, _, _ := strings.Cut(l.text(n), "{"); strings.Contains(head, "lvalue") { // what it gives may be written
			l.emit(n, Op{Kind: opMade, lends: l.inSight(), Type: one(Void)})
		}
		l.signature(n)
		if n.Symbol() == "bare_statement_utilize" {
			l.exprs(n.Child(0, n.Children(0)-2))
		} else if b := bodyOf(n); b != (node{}) {
			l.statements(b, b.Span().Start, b.Span().End, VoidContext, false)
		}
	})
}

// inBody has inside lower code that others run, as a body of its own, once the code around it is lowered.
func (l *lowerer) inBody(named, early bool, inside func()) {
	if l.quiet {
		return
	}
	src, at, scope, depth, placed, pkg := l.src, l.at, l.scope, l.depth, l.placed, l.pkg
	l.bodies = append(l.bodies, body{parent: l.body, named: named, early: early})
	id := bodyID(len(l.bodies) - 1)
	l.later = append(l.later, func() {
		l.src, l.at, l.scope, l.depth, l.placed, l.pkg = src, at, scope, depth, placed, pkg
		l.loop, l.assigned, l.perhaps = nil, false, false
		l.start(l.entry(id))
		inside()
		l.stop()
	})
}

// runsEarly is a phaser, a `use`, or a sub that a `use` calls.
var runsEarly = regexp.MustCompile(`^(?:sub\s+)?(?:BEGIN|UNITCHECK|CHECK|INIT|END|use|no|import|unimport|VERSION)\b`)

// bodyOf is the subbody or sigsubbody below n, or none for a sub that is only named.
func bodyOf(n node) node {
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

// signature declares the parameters of n's sub, and a method's $self. shortcut: each has any value until stage 2 brings
// the arguments of the calls.
func (l *lowerer) signature(n node) {
	if first := n.Child(0, 0); strings.Contains(first.Symbol()+rule(n, 0), "METHOD") || first.Readings() == 1 && strings.Contains(rule(first, 0), "METHOD") {
		l.Program.vars[l.declare("$self", -1-l.at-n.Span().Start)].any = true
	}
	b := bodyOf(n)
	if b == (node{}) || b.Symbol() != "sigsubbody" {
		return
	}
	var walk func(node)
	walk = func(p node) {
		switch {
		case p.Symbol() == "PERLY_DOLLAR" || p.Symbol() == "PERLY_SNAIL" || p.Symbol() == "PERLY_PERCENT_SIGN":
			if len(l.text(p)) > 1 {
				if v := l.declare(l.text(p), l.at+p.Span().Start); v != none {
					l.emit(p, Op{Kind: opWrite, Args: []Operand{{kind: variable, v: v}, l.made(p, one(Scalar))}, writes: []varID{v}, sure: true})
				}
			}
		case p.Symbol() == "optsigscalardefault":
			if !empty(p) {
				given, not := l.newBlock(), l.newBlock()
				l.either(given, not)
				l.start(not)
				l.expr(p, ScalarContext)
				l.jump(given)
				l.start(given)
			}
		case p.Readings() == 1:
			for _, c := range kids(p, 0) {
				walk(c)
			}
		}
	}
	walk(b.Child(0, 1))
}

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
	for _, p := range split(down(n, true)) {
		p = down(p, true)
		s := l.text(p)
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
		case constantString(s):
			words = append(words, quoted(s).body)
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
