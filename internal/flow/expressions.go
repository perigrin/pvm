// ABOUTME: Lowering of expressions: each gives the operand that its operator works on, a variable where it is one.
// ABOUTME: Tests, choices, assignments, calls and builtins, and which reading of a node counts.

package flow

import (
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

const compares = `(?:<=>|<=|>=|==|!=|<\b|>\b|<\s|>\s|\b(?:cmp|eq|ne|lt|gt|le|ge)\b)`

var (
	fatComma = regexp.MustCompile(`^(?:\s|#.*\n)*=>`)
	aWord    = regexp.MustCompile(`^[\w\p{L}\p{N}]+$`)
	// bare is what stands before `=>` as a string. A name with a package is one only where there is no such sub.
	bare      = regexp.MustCompile(`^[\p{L}_][\w\p{L}\p{N}]*$`)
	writesOne = regexp.MustCompile(`=|\bundef\b|\+\+|--`)
)

const everything = ^Members(0)

// maxArms is how many nodes with several readings may be inside each other; one deeper is not lowered.
const maxArms = 3

// expr lowers n for ctx. The operand has n's bytes, whatever it was made of.
func (l *lowerer) expr(n node, ctx Context) Operand {
	x := l.reading(n, ctx)
	x.start, x.end = l.at+n.Span().Start, l.at+n.Span().End
	if y, ok := l.written(n, x); ok {
		l.gave(n, y)
	} else {
		l.gave(n, x)
	}
	return x
}

// toName is an assignment to a scalar by its name, or to a handler.
var toName = regexp.MustCompile(`^(?:(?:my|our|local)\b\s*)?\$(?:SIG\s*\{|[\w:]+\s*[^\w\s:\[{(-])`)

// written is what n just wrote to x, for who asks what `our $x = 5` gives: what x has where other code may write to it is
// anything, but that code does not run between the two. Only a tie or a DESTROY may give another value.
func (l *lowerer) written(n node, x Operand) (Operand, bool) {
	if l.quiet || l.tying || l.between || len(l.ops) == 0 {
		return x, false
	}
	w := &l.ops[len(l.ops)-1]
	if w.Kind != opWrite || w.Args[0].kind != x.kind || w.Args[0].v != x.v || w.Args[0].op != x.op {
		return x, false
	}
	return w.Args[1], toName.MatchString(l.text(n))
}

// gave notes that x is what n gives, for who asks by position.
func (l *lowerer) gave(n node, x Operand) { l.note(n, valueAt{Operand: x, keep: everything}) }

func (l *lowerer) note(n node, x valueAt) {
	if !l.quiet || l.shows {
		x.start, x.end, x.block, x.at = l.at+n.Span().Start, l.at+n.Span().End, l.cur, OpID(len(l.ops))
		l.values = append(l.values, x)
	}
}

// gaveOneOf notes that n gives what a gave, if that is of keep, or else what b did. Both are noted past from.
func (l *lowerer) gaveOneOf(n node, from int, a, b node, keep Members) {
	for _, x := range l.values[from:] {
		switch (cst.Span{Start: x.start - l.at, End: x.end - l.at}) {
		case a.Span():
			x.keep &= keep
		case b.Span():
		default:
			continue
		}
		x.start, x.end = l.at+n.Span().Start, l.at+n.Span().End
		l.values = append(l.values, x)
	}
}

// reading is expr but for the bytes. Where n has several readings that nothing declared settles, they stand beside each other as
// the arms of a choice, and nobody knows which is taken.
func (l *lowerer) reading(n node, ctx Context) Operand {
	n = down(n, false)
	if s := l.text(n); bare.MatchString(s) && fatComma.Match(l.src[n.Span().End:]) {
		return Operand{kind: literal, fixed: text(s)}
	}
	rs := l.readings(n)
	switch {
	case l.reaching[n]:
		l.show(n)
		return l.notDoneNode(n, false, ctx)
	case n.Readings() == 0:
		return l.leaf(n, ctx)
	case len(rs) == 1:
		return l.read(n, rs[0], ctx)
	case l.arms >= maxArms, len(rs) > maxCombinations:
		return l.notDoneNode(n, false, ctx)
	}
	l.arms++
	defer func() { l.arms-- }()
	end := l.newBlock()
	var arms []Operand
	for i, r := range rs {
		this, rest := l.newBlock(), l.newBlock()
		if i < len(rs)-1 {
			l.either(this, rest)
		} else {
			l.jump(this)
		}
		l.start(this)
		arms = append(arms, l.arm(n, l.read(n, r, ctx), ctx, everything))
		l.jump(end)
		if i < len(rs)-1 {
			l.start(rest)
		}
	}
	l.start(end)
	if !l.quiet {
		l.forks[n] = arms
	}
	return l.choice(n, arms, ctx)
}

// variablesOf are those that x is made of.
func (l *lowerer) variablesOf(x Operand) (out []varID) {
	if x.kind == variable {
		return []varID{x.v}
	}
	if x.kind == resultOf {
		for _, a := range l.ops[x.op].Args {
			out = append(out, l.variablesOf(a)...)
		}
	}
	return out
}

// show notes what the parts of n have, a node that l.reaching has. Nothing that they write is written, and a variable that they
// write is left out, as what it has would be from before.
func (l *lowerer) show(n node) {
	if l.quiet {
		return
	}
	scope, from, shown := l.scope, len(l.ops), len(l.values)
	l.quiet, l.shows, l.rewritten = true, true, nil
	defer func() { l.scope, l.quiet, l.shows = scope, false, false }()
	var visit func(n node)
	visit = func(n node) {
		n = down(n, false)
		if n.Readings() == 0 {
			return
		}
		for i, k := range kids(n, l.left(n)[0]) {
			switch {
			case l.reaching[down(k, false)], strings.HasPrefix(k.Symbol(), "listexpr"), strings.HasPrefix(k.Symbol(), "optlistexpr"):
				visit(k)
			case strings.HasPrefix(k.Symbol(), "term"), is(k, "indirob ::= scalar"):
				x := l.expr(k, ListContext)
				if i == 0 && rule(n, l.left(n)[0]) == "termbinop ::= term ASSIGNOP term" { // `f $x = 1`, read as `f($x) = 1`
					l.rewritten = append(l.rewritten, l.variablesOf(x)...)
				}
			}
		}
	}
	visit(n)
	for i := from; i < len(l.ops); i++ {
		l.ops[i].looks = true
	}
	made := func(x Operand) bool {
		return slices.ContainsFunc(l.variablesOf(x), func(v varID) bool { return slices.Contains(l.rewritten, v) })
	}
	l.values = append(l.values[:shown], slices.DeleteFunc(l.values[shown:], func(x valueAt) bool { return made(x.Operand) })...)
}

// reach fills l.reaching below n, and is whether a word in open that no bracket and no `and` or `or` closes in is in n.
func (l *lowerer) reach(n node, open map[int]bool) bool {
	if in, ok := l.reached[n]; ok {
		return in
	}
	in := false
	defer func() { l.reached[n] = in }()
	for r := range n.Readings() {
		text, k := rule(n, r), kids(n, r)
		if strings.HasPrefix(text, "listop ::= METHCALL") && open[n.Span().Start] {
			in = true
		}
		if text == "term ::= BAREWORD" {
			in = open[n.Span().Start]
			return in
		}
		if kindOf(text) == aCall && open[n.Span().Start] {
			l.reaching[n], in = true, true
			return in
		}
		on := false
		for i, x := range k {
			if !l.reach(x, open) {
				continue
			}
			switch last := i == len(k)-1; {
			case text == aChoice && i == 2: // up to the colon
			case last:
				on = true
			case strings.HasPrefix(n.Symbol(), "term") || strings.HasSuffix(n.Symbol(), "opchain") || n.Symbol() == "listexpr":
				if last := k[len(k)-1].Symbol(); !closes(last) {
					l.reaching[n], on = true, true
				}
			}
		}
		in = in || on && text != "expr ::= expr ANDOP expr" && text != "expr ::= expr OROP expr"
	}
	return in
}

func closes(symbol string) bool {
	return strings.HasSuffix(symbol, "_CLOSE") || symbol == "PERLY_SEMICOLON"
}

// readings is the readings of n that count: those that no declaration rules out, one of those that say the same.
func (l *lowerer) readings(n node) []int {
	all := l.left(n)
	for _, r := range all {
		switch rule(n, r) {
		case "indirob ::= BAREWORD", // the same name as a PRIVATEREF
			"subname ::= BAREWORD",
			"term ::= THING",                // a version, which is a word too
			"term ::= term ARROW CAST_STAR": // `->$*` and `->**`, which read tells apart
			return []int{r}
		}
	}
	return all
}

// left is the readings of n that the names leave, or all of them in a piece of a string, which is parsed by itself.
func (l *lowerer) left(n node) []int {
	if n.Readings() > 1 && l.compiled != nil {
		if kept, ok := l.compiled[n]; ok {
			return kept
		}
	}
	return allReadings(n)
}

// --- names for places ---

func (l *lowerer) union(os []Operand) stands {
	var s stands
	for _, o := range os {
		x := l.operand(o)
		s.other, s.glob, s.part = s.other || x.other, s.glob || x.glob, s.part || x.part
		s.taken = append(slices.Clip(s.taken), x.taken...)
		for _, ref := range x.refs {
			if !slices.Contains(s.refs, ref) {
				s.refs = append(s.refs, ref)
			}
		}
		for _, v := range x.vars {
			if !slices.Contains(s.vars, v) {
				s.vars = append(s.vars, v)
			}
		}
	}
	return s
}

func (l *lowerer) arm(n node, x Operand, ctx Context, keep Members) Operand {
	return result(l.emit(n, Op{Kind: opArm, Context: ctx, Args: []Operand{x}, Keep: [2]Members{keep}, names: l.operand(x)}))
}

// after is what the test, which was made of x, leaves of it: keep, and what an overload that it ran has written there.
func (l *lowerer) after(n node, test OpID, x Operand, ctx Context, keep Members) Operand {
	x = l.arm(n, x, ctx, keep)
	l.ops[x.op].Index = int(test) + 1
	return x
}

// copy is what x is now, and no name for it.
func (l *lowerer) copy(n node, x Operand) Operand {
	return result(l.emit(n, Op{Kind: opArm, Context: ScalarContext, Args: []Operand{x}, Keep: [2]Members{everything}}))
}

func (l *lowerer) choice(n node, arms []Operand, ctx Context) Operand {
	return result(l.emit(n, Op{Kind: opChoice, Context: ctx, Args: arms, names: l.union(arms)}))
}

func (l *lowerer) operator(n node, name string, args ...Operand) Operand {
	integers := l.integers()
	if c := fold(name, args); c != nil && (!integers || name == "!" || name == "." || name == "eq" || name == "ne") {
		return Operand{kind: literal, fixed: c}
	}
	if integers {
		switch name {
		case "+", "-", "*", "/", "%", "neg", "<=>":
			name = "integer " + name
		}
	}
	op := Op{Kind: opOperator, Name: name, Args: args, runs: runsObject}
	number := func(a Operand) bool { return a.kind == literal && a.fixed.kind == aNumber }
	if !l.bitwise && name != "<<" && name != ">>" && !slices.ContainsFunc(args, number) {
		op.Index = 1
	}
	if name == "++" || name == "--" {
		op.site = l.copySite()
	}
	return result(l.emit(n, op))
}

func (l *lowerer) scalarNamed(n node, text string) Operand {
	text = plainName(text)
	if v, ok := l.find(text); ok {
		return Operand{kind: variable, v: v}
	}
	l.topics = l.topics || aTopic.MatchString(text)
	return l.unknownPlace(n, nil, ScalarContext)
}

// aTopic is `$_`, or the `$a` or `$b` of a sort, by any name.
var aTopic = regexp.MustCompile(`^\$(?:.*(?:::|'))?[_ab]$`)

// plainName is a variable's name as it is declared: `${ x }` is `$x`, and so is `$ x`.
func plainName(s string) string {
	name := strings.TrimLeft(s, "$@%&*#")
	sigil := s[:len(s)-len(name)]
	name = skipSpace(name)
	if in, ok := strings.CutPrefix(name, "{"); ok {
		if in, ok = strings.CutSuffix(in, "}"); ok {
			name = strings.TrimSpace(skipSpace(in))
		}
	}
	return sigil + oldColons.ReplaceAllString(name, "::$1")
}

// oldColons is perl's old separator in the name of a variable, and not the one of $'.
var oldColons = regexp.MustCompile(`'([\pL_])`)

// skipSpace is s without the blanks and comments it starts with.
func skipSpace(s string) string {
	for {
		s = strings.TrimLeft(s, " \t\r\n\f")
		if !strings.HasPrefix(s, "#") {
			return s
		}
		_, s, _ = strings.Cut(s, "\n")
	}
}

func (l *lowerer) topic(n node) Operand { return l.scalarNamed(n, "$_") }

// aggregate is an array or a hash as ctx reads it.
func (l *lowerer) aggregate(n node, text string, ctx Context) Operand {
	text = plainName(text)
	if ctx == ScalarContext {
		if text[0] == '%' && l.tying { // what its class says
			return l.unknown(n, ctx)
		}
		return result(l.emit(n, Op{Kind: opMade, Type: one(Int), in: l.holder(text)}))
	}
	return l.allOf(n, text, ListContext)
}

// opened is x, which is looked into as a container that a reference of kind leads to. perl makes one where x is undef:
// surely says that it does here; else it dies under strict, and may only make one without.
func (l *lowerer) opened(n node, x Operand, kind Members, surely bool) {
	s := l.operand(x)
	if len(s.vars) == 0 && len(s.refs) == 0 {
		return
	}
	sigil := byte('$')
	switch kind {
	case ArrayRef:
		sigil = '@'
	case HashRef:
		sigil = '%'
	}
	itself := x.kind == variable || l.ops[x.op].Kind == opPlace // and not one of several values, some of which have no name
	op := Op{Kind: opMakeContainer, Args: []Operand{x}, Type: one(kind), writes: s.vars, sure: itself && (surely || l.strict), site: l.site(sigil)}
	if surely {
		op.Step = 1
	}
	if l.overloads {
		op.runs = runsObject
	}
	l.emit(n, op)
}

// scalarMade notes that x, where it is `$$r`, has perl make the scalar where none is, as a write does and `defined`, and
// no read else.
func (l *lowerer) scalarMade(x Operand) {
	if x.kind != resultOf || l.ops[x.op].elem != '$' || x.op == 0 {
		return
	}
	if made := &l.ops[x.op-1]; made.Kind == opMakeContainer {
		made.sure, made.Step = true, 1
	}
}

// definedAsks notes that x is what `defined` asks about. That makes the scalar of `$$r`, but not the glob of `*{"name"}`.
func (l *lowerer) definedAsks(x Operand) {
	l.scalarMade(x)
	l.globAsked(x)
}

// globAsked notes that no glob is made for x, as any other read of one does: it is an undef where nothing has the name.
// Perl drops a test of a constant, as in `defined(1 ? *{"name"} : 1)`, so each arm of a choice counts.
func (l *lowerer) globAsked(x Operand) {
	if x.kind != resultOf {
		return
	}
	switch op := &l.ops[x.op]; {
	case op.Name == "*{}":
		op.Name = "defined *{}"
	case op.Kind == opChoice || op.Kind == opArm:
		for _, arm := range op.Args {
			l.globAsked(arm)
		}
	}
}

// spares notes that perl may write to each of xs: it makes the container where `@$r` leads to none, and does not die.
func (l *lowerer) spares(xs ...Operand) {
	for _, x := range xs {
		if x.kind != resultOf {
			continue
		}
		switch op := &l.ops[x.op]; op.Kind {
		case opList, opChoice, opArm:
			l.spares(op.Args...)
		case opPlace:
			if op.in == 0 && x.op > 0 && l.ops[x.op-1].Kind == opMakeContainer && l.ops[x.op-1].Step == 0 {
				l.ops[x.op-1].Step = 2
			}
		}
	}
}

// makes has the elements that x names there, as perl does for one that it may write to.
func (l *lowerer) makes(n node, x Operand) {
	l.spares(x)
	if l.elemental(x) {
		l.emit(n, Op{Kind: opMake, Args: []Operand{x}})
	}
}

// mayMake is makes where perl may leave them out.
func (l *lowerer) mayMake(n node, x Operand) {
	if l.elemental(x) {
		l.maybe(func() { l.makes(n, x) })
	}
}

// elemental is whether x names an element.
func (l *lowerer) elemental(x Operand) bool {
	return slices.ContainsFunc(l.operand(x).refs, func(ref OpID) bool { return l.ops[ref].elem == '[' || l.ops[ref].elem == '{' })
}

// write writes x to target.
func (l *lowerer) write(n node, target, x Operand) {
	if target.kind == literal {
		return
	}
	s := l.operand(target)
	if s.other || // it may be `$|`, of which perl takes a number
		slices.ContainsFunc(s.refs, func(ref OpID) bool { return l.Program.vars[l.ops[ref].in].name == "%ENV" }) {
		l.looks(n, "text", x)
	}
	op := Op{Kind: opWrite, Args: []Operand{target, x}, part: s.part, writes: s.vars}
	op.sure = target.kind == variable || len(s.vars) == 1 && len(s.refs) == 0 && !s.other
	if target.kind == resultOf {
		switch t := &l.ops[target.op]; {
		case t.Name == "$#": // of the array that it was given
			l.looks(n, "text", x)
			l.emit(n, Op{Kind: opMove, Name: "$#", Args: []Operand{t.Args[0], x}})
			return
		case t.Name == "substr" || t.Name == "vec": // a part of a string
			l.looks(n, "text", x)
			op.Args[1] = l.made(n, one(Str))
		case t.elem == '@' || t.elem == '%':
			if target.op == t.names.refs[0] {
				op.Kind = opFill
				l.newKeys([]Operand{x})
			}
		}
		l.scalarMade(target)
		l.spares(target)
	}
	l.globs = l.globs || s.glob && !l.quiet
	if s.other {
		op.runs = runsPlace
	}
	l.emit(n, op)
}

// --- leaves ---

func (l *lowerer) leaf(n node, ctx Context) Operand {
	s := l.text(n)
	switch n.Symbol() {
	case "PERLY_DOLLAR":
		return l.scalarNamed(n, s)
	case "PERLY_SNAIL", "PERLY_PERCENT_SIGN":
		return l.aggregate(n, s, ctx)
	case "THING":
		return l.thing(n, s, ctx)
	case "QWLIST":
		words := strings.Fields(quoted(s).body)
		args := make([]Operand, len(words))
		for i, w := range words {
			args[i] = Operand{kind: literal, fixed: text(w)}
		}
		return l.listOf(n, args, ctx)
	case "PMFUNC":
		return l.settled(n, l.match(n, s, l.topic(n), ctx))
	case "FUNC", "LSTOP", "UNIOP", "FUNC0", "FUNC0OP", "FUNC1":
		if n.Symbol() == "FUNC" && !wordly(s) {
			if x := l.str(n, s, ctx); !l.strings {
				return x
			}
			return l.unknown(n, ctx)
		}
		return l.function(n, s, nil, ctx)
	case "BAREWORD":
		if strings.HasSuffix(s, "::") {
			return Operand{kind: literal, fixed: text(strings.TrimSuffix(s, "::"))}
		}
		if end := l.named[l.codeNamed(s)]; end == 0 || end > l.at+n.Span().Start { // a text, or what a module brought
			return l.call(n, nil, ctx, "")
		}
		return l.call(n, nil, ctx, s)
	case "LOOPEX":
		l.jumpOut(n, s, "")
		return l.never(n)
	case "KW_REQUIRE":
		return l.call(n, nil, ctx, s)
	case "DOLSHARP": // $#a, or $#$r
		if inner := strings.TrimLeft(s[2:], "$"); len(inner) < len(s)-2 {
			x := l.scalarNamed(n, "$"+inner)
			if strings.HasPrefix(s, "$#$$") {
				x = l.pick(n, '$', 0, x, nil, ScalarContext)
			}
			return l.lastIndex(n, l.deref(n, '@', x, ListContext))
		}
		return l.lastIndex(n, l.allOf(n, plainName("@"+s[2:]), ListContext))
	case "FUNC0SUB", "UNIOPSUB", "LSTOPSUB", "NOAMP", "PRIVATEREF":
		if x, ok := l.constantSub(s); ok {
			return x
		}
		return l.callBy(n, s, nil, nil, ctx)
	}
	return l.notDoneNode(n, false, ctx)
}

func wordly(s string) bool {
	return s != "" && (s[0] == '_' || s[0]|0x20 >= 'a' && s[0]|0x20 <= 'z') && !quoteLike(s)
}

// lastIndex is `$#a` of the array that x picks.
func (l *lowerer) lastIndex(n node, x Operand) Operand {
	l.spares(x)
	return result(l.emit(n, Op{Kind: opMade, Name: "$#", Args: []Operand{x}, Type: one(Int), names: stands{other: true, part: true}}))
}

// --- expressions with parts ---

func (l *lowerer) read(n node, r int, ctx Context) Operand {
	k := kids(n, r)
	if len(k) == 1 && k[0].Readings() == 0 && n.Symbol() != "amper" {
		return l.leaf(k[0], ctx)
	}
	switch rl := rule(n, r); rl {
	case "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term":
		return l.logical(n, "&&", k[0], k[2], ctx)
	case "expr ::= expr OROP expr", "termbinop ::= term OROR term":
		switch op := l.text(k[1]); op {
		case "xor", "^^":
			return l.operator(n, "xor", l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext))
		}
		return l.logical(n, "||", k[0], k[2], ctx)
	case "termbinop ::= term DORDOR term":
		return l.logical(n, "//", k[0], k[2], ctx)
	case "listexpr ::= listexpr PERLY_COMMA term", "listexpr ::= listexpr PERLY_COMMA":
		if ctx == ListContext {
			return l.listOf(n, l.exprs(n), ctx)
		}
		if len(k) == 2 {
			return l.expr(k[0], ctx)
		}
		l.expr(k[0], VoidContext)
		return l.expr(k[2], ctx)
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
		return l.expr(k[1], ctx)
	case "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":
		return l.listOf(n, nil, ctx)
	case "termbinop ::= term ASSIGNOP term":
		return l.assign(n, k[0], l.text(k[1]), k[2], ctx)
	case "termbinop ::= term MATCHOP term":
		return l.settled(n, l.bind(n, k, ctx))
	case "termbinop ::= term DOTDOT term":
		op := Op{Kind: opBuiltin, Name: "..", Context: ctx, Args: []Operand{l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext)}}
		return result(l.emit(n, op))
	case "termbinop ::= term ADDOP term", "termbinop ::= term POWOP term", "termbinop ::= term SHIFTOP term",
		"termbinop ::= term BITANDOP term", "termbinop ::= term BITOROP term", "eqopchain ::= term CHEQOP term",
		"relopchain ::= term CHRELOP term",
		"termeqop ::= term NCEQOP term":
		name := l.text(k[1])
		if name == "~~" {
			return l.smartly(n, l.matchable(k[0]), k[2])
		}
		return l.operator(n, name, l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext))
	case "eqopchain ::= eqopchain CHEQOP term", "relopchain ::= relopchain CHRELOP term":
		x, _ := l.chain(n)
		return x
	case "termrelop ::= term NCRELOP term":
		x := l.expr(k[0], ScalarContext)
		of := l.invocant(k[2])
		return result(l.emit(n, Op{Kind: opCall, Name: "->isa", method: true, Args: []Operand{x, of}, runs: runsAny, Type: one(Boolean), lends: l.givenToIsa(x)}))
	case "termbinop ::= term MULOP term":
		if x := down(k[0], false); l.text(k[1]) == "x" && ctx == ListContext &&
			(x.Symbol() == "QWLIST" || is(x, "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE", "term ::= QWLIST")) {
			items := l.exprs(k[0])
			times := l.expr(k[2], ScalarContext)
			if times.kind == literal {
				if c, ok := times.fixed.numeric(); ok && c >= 0 && c <= maxPositions {
					return l.listOf(n, slices.Repeat(items, int(c)), ctx)
				}
			}
			l.looks(n, "text", times)
			x := l.listOf(n, items, ListContext)
			return result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Context: ctx, Args: []Operand{x}, names: l.operand(x)}))
		}
		return l.operator(n, l.text(k[1]), l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext))
	case "termunop ::= PERLY_PLUS term":
		return l.expr(k[1], ctx)
	case "termunop ::= PERLY_MINUS term":
		if w := down(k[1], false); w.Symbol() == "BAREWORD" || is(w, "term ::= BAREWORD") {
			return Operand{kind: literal, fixed: text("-" + l.text(w))}
		}
		return l.operator(n, "neg", l.expr(k[1], ScalarContext))
	case "termunop ::= PERLY_TILDE term":
		return l.operator(n, l.text(k[0]), l.expr(k[1], ScalarContext))
	case "termunop ::= PERLY_EXCLAMATION_MARK term":
		return l.operator(n, "!", l.expr(k[1], ScalarContext))
	case "term ::= NOTOP listexpr":
		if l.isSub("not") {
			return l.call(n, l.exprs(k[1]), ctx, "")
		}
		return l.operator(n, "!", l.expr(k[1], ScalarContext))
	case "termunop ::= PREINC term", "termunop ::= PREDEC term":
		x := l.expr(k[1], ScalarContext)
		l.write(n, x, l.operator(n, l.text(k[0]), x))
		return x
	case "termunop ::= term POSTINC", "termunop ::= term POSTDEC":
		x := l.expr(k[0], ScalarContext)
		old := l.operator(n, "old"+l.text(k[1]), x)
		l.write(n, x, l.operator(n, l.text(k[1]), x))
		return old
	case aChoice:
		yes, no, end := l.newBlock(), l.newBlock(), l.newBlock()
		l.cond(k[0], yes, no)
		l.start(yes)
		var a, b Operand
		l.mayRun(func() { a = l.arm(n, l.expr(k[2], ctx), ctx, everything) })
		l.jump(end)
		l.start(no)
		l.mayRun(func() { b = l.arm(n, l.expr(k[4], ctx), ctx, everything) })
		l.jump(end)
		l.start(end)
		return l.choice(n, []Operand{a, b}, ctx)
	case "termdo ::= KW_DO block":
		x := l.block(k[1], ctx, true)
		if s := l.operand(x); len(s.vars) > 0 || len(s.refs) > 0 { // perl copies it, but not always
			x = l.arm(n, x, ctx, everything)
		}
		return x
	case "termdo ::= KW_DO term":
		return l.call(n, []Operand{l.expr(k[1], ScalarContext)}, ctx, "do")
	case "myattrterm ::= KW_MY myterm", "myattrterm ::= KW_MY myterm attrlist":
		return l.my(n, l.text(k[0]), k[1], ctx)
	case "term ::= KW_LOCAL term":
		return l.local(n, k[1], ctx)
	case "term ::= REFGEN term":
		return l.reference(n, k[1], ctx)
	case "anonymous ::= PERLY_BRACKET_OPEN optexpr PERLY_BRACKET_CLOSE":
		return l.anew(n, "[", '@', ArrayRef, l.exprs(k[1]))
	case "anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE":
		return l.anew(n, "{", '%', HashRef, l.exprs(k[1]))
	case "term ::= LOOPEX term":
		label := l.text(k[1])
		if l.text(k[0]) == "goto" && !l.quiet {
			l.jumped[l.at+n.Span().Start] = aWord.MatchString(label) || strings.HasPrefix(label, "&")
		}
		if to := down(k[1], false); l.text(k[0]) == "goto" && strings.HasPrefix(label, "&") {
			l.globs = l.globs || !l.quiet && l.ret != nil // it leaves the eval as nothing else does
			l.leaves(n)
			l.leaps++ // what is deferred runs before the call
			l.sentBack(n, false, func(ctx Context) Operand {
				x := l.ampersand(n, to, l.passed(n), ctx)
				l.gave(k[1], x)
				return x
			})
			l.leave()
			return l.never(n)
		}
		if !aWord.MatchString(label) {
			x := l.expr(k[1], ScalarContext)
			if l.text(k[0]) != "goto" { // computed: any of them
				return l.notDoneNode(n, false, ctx)
			}
			l.globs = l.globs || !l.quiet && l.ret != nil                                               // as above
			l.sentBack(n, false, func(ctx Context) Operand { return l.run(n, 0, x, l.passed(n), ctx) }) // a sub, or a label
		}
		l.jumpOut(n, l.text(k[0]), label)
		return l.never(n)
	case "term ::= KW_REQUIRE term":
		if !l.word(k[1]) {
			l.looks(n, "text", l.expr(k[1], ScalarContext))
		}
		return l.call(n, nil, ctx, "require")
	case "scalar ::= CAST_DOLLAR indirob":
		return l.deref(n, '$', l.expr(k[1], ScalarContext), ScalarContext)
	case "ary ::= CAST_SNAIL indirob", "hsh ::= CAST_PERCENT_SIGN indirob", "term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN":
		x, sigil := k[0], k[len(k)-1]
		if len(k) == 2 {
			x, sigil = k[1], k[0]
		}
		y := l.expr(x, ScalarContext)
		if ctx == ScalarContext {
			l.deref(n, l.text(sigil)[0], y, ListContext)
			return result(l.emit(n, Op{Kind: opMade, Args: []Operand{y}, Type: one(Int)}))
		}
		return l.deref(n, l.text(sigil)[0], y, ListContext)
	case "term ::= term ARROW CAST_STAR": // `->**`, or `->$*`: the two rules have one text
		x := l.expr(k[0], ScalarContext)
		if strings.HasPrefix(l.text(k[2]), "$") {
			return l.deref(n, '$', x, ScalarContext)
		}
		l.looks(n, "*{}", x)
		return result(l.emit(n, Op{Kind: opMade, Name: "*{}", Args: []Operand{x}, Type: one(Glob)}))
	case "arylen ::= CAST_DOLSHARP indirob", "arylen ::= term ARROW DOLSHARP":
		x := k[0]
		if len(k) == 2 {
			x = k[1]
		}
		return l.lastIndex(n, l.deref(n, '@', l.expr(x, ScalarContext), ListContext))
	case "star ::= PERLY_STAR indirob", "gelem ::= star", "gelem ::= term ARROW PERLY_STAR":
		if b := down(k[len(k)-1], false); b.Symbol() != "BAREWORD" && !is(b, "indirob ::= BAREWORD") && b.Readings() == 1 {
			x := l.expr(b, ScalarContext)
			l.looks(n, "*{}", x)
			return result(l.emit(n, Op{Kind: opMade, Name: "*{}", Args: []Operand{x}, Type: one(Glob), names: stands{glob: true}, loses: !l.strict}))
		}
		name := strings.Trim(l.text(k[len(k)-1]), "*{} ")
		code := l.codeNamed(name) // what a call of the glob calls
		name = name[strings.LastIndex(name, ":")+1:]
		l.globbed[name] = true
		l.topics, l.globs = l.topics || name == "_", l.globs || name == "_"
		return result(l.emit(n, Op{Kind: opMade, Type: single(value{Members: Glob, to: placeOf(code)}), names: stands{glob: true}}))
	case "block ::= PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE": // @{...}
		return l.block(n, ctx, true)
	case "term ::= UNIOP term", "listop ::= LSTOP optlistexpr", "term ::= FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE",
		"listop ::= FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "term ::= FUNC1 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE",
		"term ::= FUNC0 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE", "term ::= FUNC0OP PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":
		switch len(k) {
		case 3: // FUNC()
			return l.function(n, l.text(k[0]), nil, ctx)
		case 4:
			return l.function(n, l.text(k[0]), l.split(k[2]), ctx)
		}
		return l.function(n, l.text(k[0]), l.split(k[1]), ctx)
	case "term ::= UNIOP block":
		if l.text(k[0]) == "eval" {
			return l.scoped(n, func() Operand { return l.eval(n, k[1], ctx) })
		}
		return l.notDoneNode(n, true, ctx)
	case "listop ::= LSTOP indirob listexpr", "listop ::= FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE":
		name, block, args := l.text(k[0]), k[len(k)/2], k[len(k)-1]
		if len(k) == 5 {
			args = k[3]
			if at := block.Span().End; name == "sort" && wordly(strings.TrimPrefix(l.text(block), "::")) && at < len(l.src) && l.src[at] == '(' {
				// sort(f(1), 2) sorts what f gives. The chart reads f as the comparison: this works round issue 30c2ba1c.
				all := l.split(down(args, false))
				x := l.call(n, l.exprs(all[0]), ListContext, l.text(block))
				return l.sorted(n, append([]Operand{x}, l.each2(all[1:])...), ctx)
			}
		}
		return l.withBlock(n, name, block, args, ctx)
	case "listop ::= BLKLSTOP block listexpr": // any and all
		l.each(n, "", l.exprs(k[2]), func() Operand { return l.block(k[1], ScalarContext, true) }, ctx)
		return l.made(n, one(Boolean))
	case "listop ::= LSTOPSUB startanonsub block optlistexpr":
		code := result(l.emit(n, Op{Kind: opNew, Name: "sub", Type: one(CodeRef), site: l.sub(k[2], false)}))
		return l.callBy(n, l.text(k[0]), []Operand{code}, l.split(k[3]), ctx)
	case "term ::= NOAMP optlistexpr", "term ::= UNIOPSUB term", "term ::= UNIOPSUB":
		var args []node
		if len(k) == 2 {
			args = l.split(down(k[1], true))
		}
		return l.callBy(n, l.text(k[0]), nil, args, ctx)
	case "term ::= amper", "amper ::= PERLY_AMPERSAND indirob", "amper ::= PRIVATEREF", "term ::= amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE",
		"term ::= amper PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= term ARROW PERLY_AMPERSAND":
		if rl == "term ::= amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE" {
			if x, ok := l.constantSub(l.text(k[0])); ok {
				return x
			}
		}
		if len(k) > 2 && !is(down(k[0], false), "amper ::= PERLY_AMPERSAND indirob") {
			var args []node
			if len(k) == 4 {
				args = l.split(down(k[2], true))
			}
			return l.callBy(n, l.text(k[0]), nil, args, ctx)
		}
		of, args := n, []Operand(nil)
		if strings.HasPrefix(rl, "term ::= amper PERLY") {
			if of = down(k[0], false); len(k) == 4 {
				args = l.exprs(k[2])
			}
		} else {
			args = l.passed(n)
		}
		return l.ampersand(n, of, args, ctx)
	case "listop ::= term ARROW methodname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= term ARROW methodname",
		"listop ::= term ARROW PERLY_AMPERSAND subname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= term ARROW PERLY_AMPERSAND subname":
		args := []Operand{l.invocant(k[0])}
		method := k[2]
		private := method.Symbol() == "PERLY_AMPERSAND"
		if private {
			method = k[3]
		}
		var code Operand
		if is(method, "methodname ::= scalar") {
			code = l.expr(method, ScalarContext)
		}
		if k[len(k)-1].Symbol() == "PERLY_PAREN_CLOSE" {
			args = append(args, l.exprs(k[len(k)-2])...)
		}
		switch {
		case private:
			x := l.call(n, args, ctx, l.text(method))
			l.ops[x.op].shaped = true
			return x
		case code != (Operand{}):
			x := l.run(n, 0, code, args, ctx)
			l.ops[x.op].method = true
			l.comesBack(x.op)
			if l.otherClass(args[0]) && !l.quiet { // whatever the name is, it may give subs as one that is written out may
				if ctx == VoidContext && l.subIn == "" {
					l.wideIn[l.pkg] = true
				}
				for _, a := range args[1:] {
					l.handsClass(a)
				}
			}
			return x
		}
		return l.call(n, args, ctx, "->"+l.text(method))
	case "listop ::= METHCALL indirob PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= METHCALL0 indirob optlistexpr":
		if b := down(k[1], false); b.Readings() == 1 && b.Symbol() == "block" {
			// shortcut: any code gets it, until it is told which of the two it is
			return l.call(n, append(l.given(n, b), l.exprs(k[len(k)-1-len(k)/5])...), ctx, "")
		}
		if len(k) == 3 && l.text(k[1])[0] == '$' && strings.HasPrefix(l.text(k[2]), "[") && slices.ContainsFunc(l.loaded.Unread, func(u load.Unread) bool { return !u.Hints && u.Pos <= l.at+k[0].Span().Start && u.In(l.pkg) }) {
			return l.notDoneNode(n, false, ctx) // `is $u[0]->m, 1` calls `is` with an element where an import that is not read brings it, and is `$u->is([0]->m, 1)` else
		}
		args := append([]Operand{l.invocant(k[1])}, l.exprs(k[len(k)-1-len(k)/5])...)
		if (ctx == VoidContext && l.subIn == "" || l.text(k[0]) == "import") && !l.quiet && (args[0].kind != literal || l.otherClass(args[0])) { // as `My::Module->import;` in lower
			l.wideIn[l.pkg] = true
		}
		if on := down(k[1], false); (l.strangers || l.globs) && (!l.word(on) || !l.packages[strings.TrimSuffix(l.text(on), "::")]) {
			return l.call(n, args, ctx, "") // it is a sub's where code that is not read has declared one
		}
		return l.call(n, args, ctx, "->"+l.text(k[0]))
	}
	switch n.Symbol() {
	case "subscripted":
		return l.subscript(n, k, ctx)
	case "anonymous":
		return result(l.emit(n, Op{Kind: opNew, Name: "sub", Type: one(CodeRef), site: l.sub(n, false)}))
	case "term":
		if len(k) == 4 && (k[0].Symbol() == "sliceme" || k[0].Symbol() == "kvslice") {
			return l.slice(n, k, ctx, false)
		}
	}
	return l.notDoneNode(n, false, ctx)
}

// invocant lowers what a method is called on: a bare word is a class.
func (l *lowerer) invocant(n node) Operand {
	if n = down(n, false); l.word(n) {
		name, isClass := strings.CutSuffix(l.text(n), "::")
		if x, ok := l.constantSub(name); ok && !isClass { // perl calls a sub that it has met
			return x
		} else if end := l.named[l.codeNamed(name)]; !isClass && end != 0 && end <= l.at+n.Span().Start {
			return l.call(n, nil, ScalarContext, name)
		}
		c := l.class(name)
		c.asked, l.unseen = true, l.unseen || !c.here && name[0] >= 'a' // perl has some of its own
		if !isClass && l.early.has(name) {                              // a BEGIN block may have put a sub there
			l.maybeSubs[l.codeNamed(name)] = true
			called, end := l.newBlock(), l.newBlock()
			l.either(called, end)
			l.start(called)
			x := l.arm(n, l.call(n, nil, ScalarContext, name), ScalarContext, everything)
			l.jump(end)
			l.start(end)
			return l.choice(n, []Operand{{kind: literal, fixed: text(name)}, x}, ScalarContext)
		}
		return Operand{kind: literal, fixed: text(name)}
	}
	return l.expr(n, ScalarContext)
}

// given lowers the block b of `name { ... } LIST`, where nothing declares name: the code that a sub of a module gets, or
// what works out the object of a method.
func (l *lowerer) given(n, b node) []Operand {
	inline, end := l.newBlock(), l.newBlock()
	code := result(l.emit(b, Op{Kind: opNew, Name: "sub", Type: one(CodeRef), site: l.sub(b, false)}))
	if len(l.unread) > 0 {
		return []Operand{code}
	}
	if l.arms >= maxArms {
		return []Operand{code, l.notDoneNode(b, true, ScalarContext)}
	}
	l.arms++
	defer func() { l.arms-- }()
	l.either(inline, end)
	l.start(inline)
	x := l.arm(b, l.block(b, ScalarContext, true), ScalarContext, everything)
	l.jump(end)
	l.start(end)
	return []Operand{code, l.arm(b, x, ScalarContext, everything)}
}

// subWord is what names a sub after an `&`, also in braces, where a name with `::` before it is an expression.
var subWord = regexp.MustCompile(`^(?:((?:::|')\w[\w:']*)|\{\s*([A-Za-z_][\w:']*)\s*\})$`)

// callee is the code that n, `&f` or `$f->&*`, names: a sub by its name, or else the value that leads to it.
func (l *lowerer) callee(n node) (code varID, x Operand) {
	n = down(n, false)
	if !is(n, "amper ::= PERLY_AMPERSAND indirob", "term ::= term ARROW PERLY_AMPERSAND") {
		return l.codeNamed(l.text(n)), Operand{}
	}
	i := 1
	if n.Children(0) == 3 {
		i = 0
	}
	at := down(n.Child(0, i), false)
	if m := subWord.FindStringSubmatch(l.text(at)); m != nil {
		return l.codeNamed(m[1] + m[2]), Operand{}
	}
	if at.Symbol() == "BAREWORD" || at.Symbol() == "indirob" && at.Readings() == 0 || at.Symbol() == "PRIVATEREF" || l.word(at) || is(at, "indirob ::= BAREWORD", "indirob ::= PRIVATEREF") {
		return l.codeNamed(l.text(at)), Operand{}
	}
	return 0, l.expr(at, ScalarContext)
}

var followedName = regexp.MustCompile(`^[\w:]+$`)

// ampersand lowers a call of what of, `&f`, names.
func (l *lowerer) ampersand(n, of node, args []Operand, ctx Context) Operand {
	jump := is(n, "term ::= LOOPEX term")
	code, x := l.callee(of)
	if code == 0 && x == (Operand{}) {
		return l.call(n, args, ctx, "")
	}
	if code == 0 {
		if jump { // `goto &$x` takes a name, under `strict refs` too
			l.goesOn(n, x, ^Undef, "")
		} else {
			l.goesOn(n, x, l.ofCode(), "&")
		}
	}
	y := l.run(n, code, x, args, ctx)
	op := &l.ops[y.op]
	op.shaped, op.asCode = true, !jump // it passes the prototype by
	if at := followedName.FindString(strings.TrimPrefix(l.text(of), "&")); code != 0 && at != "" && !jump && !l.quiet {
		op.Name, op.declares, op.mayExit, op.fills = at, l.declares(at, ctx), l.mayExit(at), l.fillsPackage(at)
	}
	return y
}

// looks notes that perl looks into each of x as the overload name does, or makes a text, a number or a truth of it where
// that is "text", and nothing else is known of what it finds.
func (l *lowerer) looks(n node, name string, x ...Operand) {
	if l.overloads && len(x) > 0 {
		l.emit(n, Op{Kind: opBuiltin, Name: name, Args: x, Type: one(Void), runs: runsObject})
	}
}

// passed is the arguments of the sub around it, as `&f;` hands them on.
func (l *lowerer) passed(n node) []Operand {
	x := l.allOf(n, "@_", ListContext)
	l.ops[x.op].Name = "&"
	return []Operand{x}
}

// anew is a reference to a new array or hash of items.
func (l *lowerer) anew(n node, name string, sigil byte, kind Members, items []Operand) Operand {
	l.newKeys(items)
	return result(l.emit(n, Op{Kind: opNew, Name: name, Args: []Operand{l.listOf(n, items, ListContext)}, Type: one(kind), site: l.site(sigil)}))
}

// deref picks what x leads to, as elem says.
func (l *lowerer) deref(n node, elem byte, x Operand, ctx Context) Operand {
	l.opened(n, x, map[byte]Members{'$': ScalarRef, '@': ArrayRef, '%': HashRef}[elem], false)
	return l.pick(n, elem, 0, x, nil, ctx)
}

// never is the operand of what does not come back.
func (l *lowerer) never(n node) Operand { return l.made(n, Type{}) }

func (l *lowerer) listOf(n node, args []Operand, ctx Context) Operand {
	if ctx != ListContext {
		if len(args) == 0 {
			return l.made(n, one(Undef))
		}
		return args[len(args)-1]
	}
	if len(args) == 1 && args[0].kind == resultOf && l.ops[args[0].op].Kind == opPlace && l.ops[args[0].op].Context == ListContext {
		return args[0] // `(@a)` is the array still
	}
	return result(l.emit(n, Op{Kind: opList, Context: ctx, Args: args, names: l.union(args)}))
}

// split is the parts of n between its commas.
func (l *lowerer) split(n node) []node {
	n = down(n, false)
	if l.reaching[n] {
		return []node{n}
	}
	if n.Readings() == 0 && n.Symbol() != "" && !empty(n) {
		return []node{n}
	}
	if empty(n) {
		return nil
	}
	if rs := l.left(n); len(rs) == 1 {
		switch rule(n, rs[0]) {
		case "listexpr ::= listexpr PERLY_COMMA term", "listexpr ::= listexpr PERLY_COMMA":
			out := l.split(n.Child(rs[0], 0))
			if n.Children(rs[0]) == 3 {
				out = append(out, n.Child(rs[0], 2))
			}
			return out
		case "listexpr ::= term":
			return l.split(n.Child(rs[0], 0))
		}
	}
	return []node{n}
}

// exprs lowers n, the parts of a list, each for as many values as it gives.
func (l *lowerer) exprs(n node) []Operand {
	var out []Operand
	for _, p := range l.split(down(n, true)) {
		out = append(out, l.expr(p, ListContext))
	}
	return out
}

// --- tests ---

// logical lowers `&&`, `||` and `//`, which give the left operand itself where they stop at it.
func (l *lowerer) logical(n node, name string, a, b node, ctx Context) Operand {
	if ctx == VoidContext && name != "//" {
		stop, on := l.newBlock(), l.newBlock()
		from, keep := len(l.values), truth[0]
		if name == "&&" {
			keep = truth[1]
			l.cond(a, on, stop)
		} else {
			l.cond(a, stop, on)
		}
		l.start(on)
		l.mayRun(func() { l.expr(b, ctx) })
		l.jump(stop)
		l.start(stop)
		l.gaveOneOf(n, from, a, b, keep)
		return l.nothing(n, ScalarContext)
	}
	end := l.newBlock()
	arms := l.stops(n, name, a, end)
	l.mayRun(func() { arms = append(arms, l.arm(n, l.expr(b, ctx), ctx, everything)) })
	l.jump(end)
	l.start(end)
	return l.choice(n, arms, ctx)
}

// stops lowers a, the left operand of n, which is a `name`, and goes on where that does not stop at it. It gives what n
// has on each way on which it does, all of which go to end.
func (l *lowerer) stops(n node, name string, a node, end blockID) []Operand {
	keep, stops := l.testOf(name)
	if left, right, ok := l.sameAgain(a, name); ok { // (a && b) && c is a && (b && c), and what a proves holds for c
		from := len(l.values)
		arms := l.stops(n, name, left, end)
		l.mayRun(func() { arms = append(arms, l.stops(n, name, right, end)...) })
		l.gaveOneOf(down(a, true), from, left, right, keep[stops])
		return arms
	}
	stop, on := l.newBlock(), l.newBlock()
	out := [2]blockID{on, on}
	out[stops] = stop
	var x, held Operand
	test := OpID(none)
	if is, ok := l.tells(a); ok && name != "//" {
		l.cond(a, out[0], out[1])
		l.start(stop)
		if name, _, _, _ := l.asks(down(a, true)); is == Str|False || name == "blessed" && stops == 0 {
			x = result(l.emit(a, Op{Kind: opBuiltin, Name: "ref", Context: ScalarContext, Args: []Operand{l.proven}})) // which class it names
		} else {
			x = result(l.emit(a, Op{Kind: opMade, Name: "text", Type: one(is)}))
		}
		held = x
	} else {
		var won func()
		var at int
		x, won, at = l.matchOr(a, name != "//")
		held = x
		if x.kind == literal { // as in cond
			l.made(a, one(Void))
		}
		switch {
		case x.kind != literal:
			held = l.held(a, x)
			test = l.emit(a, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject, lends: l.lendsOf(l.operand(held))})
			l.fork(test, out, at, won)
		case name == "//" || x.fixed.truth() == (stops == 0):
			l.jump(stop)
		default:
			l.jump(on)
		}
		l.start(stop)
	}
	arm := l.after(n, test, held, ScalarContext, keep[stops])
	l.ops[arm.op].names = l.operand(x)
	l.jump(end)
	l.start(on)
	return []Operand{arm}
}

// sameAgain is the operands of a where that is the operator name too.
func (l *lowerer) sameAgain(a node, name string) (left, right node, ok bool) {
	a = down(a, true)
	switch {
	case is(a, "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term"):
		ok = name == "&&"
	case is(a, "expr ::= expr OROP expr", "termbinop ::= term OROR term"):
		op := l.text(a.Child(0, 1))
		ok = name == "||" && op != "xor" && op != "^^"
	case is(a, "termbinop ::= term DORDOR term"):
		ok = name == "//"
	}
	if ok {
		left, right = a.Child(0, 0), a.Child(0, 2)
	}
	return left, right, ok
}

// tells is what n gives where it is a test that says something of its operand, which cond lets through on each way.
func (l *lowerer) tells(n node) (Members, bool) {
	n = down(n, true)
	switch {
	case is(n, "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr"):
		_, ok := l.tells(n.Child(0, 1))
		return Boolean, ok && !(l.text(n.Child(0, 0)) == "not" && l.isSub("not"))
	case is(n, "termrelop ::= term NCRELOP term"):
		return Boolean, !l.subs["isa"]
	case is(n, "eqopchain ::= term CHEQOP term"):
		how := l.text(n.Child(0, 1))
		a, _, _, one := l.asks(down(n.Child(0, 0), true))
		b, _, _, other := l.asks(down(n.Child(0, 2), true))
		return Boolean, (how == "eq" || how == "ne") && (one && a != "defined" || other && b != "defined")
	}
	name, keep, _, ok := l.asks(n)
	switch text := strings.TrimPrefix(l.text(n), "CORE::"); {
	case text == "defined": // of `$_`
		return Boolean, true
	case text == "ref":
		return Str | False, true
	case !ok:
		return 0, false
	case keep == isDefined || keep == isNumber || keep == isBoolean:
		return Boolean, true
	case name == "ref":
		return Str | False, true
	}
	return Undef | Str, true
}

// held is x, which a test is made of and which is used after it, in a place of its own: an overload that the test runs may
// write it there, whether it has a name or not.
func (l *lowerer) held(n node, x Operand) Operand {
	if !l.overloads || x.kind != resultOf {
		return x
	}
	to := Operand{kind: variable, v: l.newCell(cell{sigil: '$', body: l.body})}
	l.write(n, to, x)
	return to
}

// matchOr is n as one value. Where it is a match, and tested says that a test of its truth follows, won is what is still
// to be lowered on the way out, 0 or 1, that is for its success.
func (l *lowerer) matchOr(n node, tested bool) (x Operand, won func(), at int) {
	m, ok := matching{}, false
	if tested {
		m, ok = l.tries(down(n, true), ScalarContext)
	}
	if !ok {
		return l.expr(n, ScalarContext), nil, 0
	}
	if won = m.won; m.not {
		at = 1
	}
	m.won = nil
	x = l.settled(n, m)
	x.start, x.end = l.at+n.Span().Start, l.at+n.Span().End
	return x, won, at
}

// chain lowers `a < b < c`, which is `a < b && b < c` with b read once. last is what its last comparison had on the right.
func (l *lowerer) chain(n node) (x, last Operand) {
	k := kids(n, 0)
	if !is(n, "eqopchain ::= eqopchain CHEQOP term", "relopchain ::= relopchain CHRELOP term") {
		a, b := l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext)
		return l.operator(n, l.text(k[1]), a, b), b
	}
	x, middle := l.chain(down(k[0], false))
	on, stop, end := l.newBlock(), l.newBlock(), l.newBlock()
	held := l.held(n, x)
	test := l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: truth, runs: runsObject, lends: l.lendsOf(l.operand(held))})
	l.branch(test, on, stop)
	l.start(stop)
	left := l.after(n, test, held, ScalarContext, truth[1])
	l.jump(end)
	l.start(on)
	l.mayRun(func() { last = l.expr(k[2], ScalarContext) })
	right := l.arm(n, l.operator(n, l.text(k[1]), middle, last), ScalarContext, everything)
	l.jump(end)
	l.start(end)
	return l.choice(n, []Operand{left, right}, ScalarContext), last
}

// testOf is the test that operator name, or its form that assigns, makes of its left operand, and the way out at which
// it stops there.
func (l *lowerer) testOf(name string) (keep [2]Members, stops int) {
	switch name {
	case "&&":
		return truth, 1
	case "||":
		return truth, 0
	}
	return isDefined, 0
}

// matchable is n as `given` and `~~` take it: an array or a hash is given by reference, a slice as an array of its own.
func (l *lowerer) matchable(n node) Operand {
	x := down(n, true)
	what := x
	for is(what, "myattrterm ::= KW_MY myterm", "myattrterm ::= KW_MY myterm attrlist", "term ::= KW_LOCAL term") {
		what = down(what.Child(0, 1), false)
	}
	if l.plural(what) && !is(what, "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
		if what.Readings() == 1 && what.Children(0) == 4 {
			return l.anew(n, "[", '@', ArrayRef, l.exprs(x))
		}
		return l.reference(n, n, ScalarContext)
	}
	return l.expr(n, ScalarContext)
}

// smartly lowers `x ~~ right`.
func (l *lowerer) smartly(n node, x Operand, right node) Operand {
	p := down(right, true)
	if p.Symbol() == "term" && is(p, "term ::= PMFUNC") {
		p = p.Child(0, 0)
	}
	if p.Symbol() == "PMFUNC" && quoted(l.text(p)).how != "qr" { // of an array, it is any element that matches
		return l.settled(n, l.match(p, l.text(p), l.made(n, one(Str)), ScalarContext))
	}
	y := l.matchable(right)
	out := result(l.emit(n, Op{Kind: opOperator, Name: "~~", Args: []Operand{x, y}, runs: runsObject}))
	if y.kind == literal {
		return out
	}
	id := l.emit(n, Op{Kind: opCall, Name: "~~", Args: []Operand{y, x}, Index: 1, Context: ScalarContext, Type: one(Boolean), runs: runsAny,
		lends: l.lendsOf(l.operand(x)), names: stands{other: true}})
	l.anyJump(id)
	return l.settled(n, matching{Operand: l.choice(n, []Operand{out, result(id)}, ScalarContext), won: l.sets(n, unknownGroups)})
}

// isTest is whether a `when` takes n for a test of its own, where else it matches `$_` with what n gives.
func (l *lowerer) isTest(n node) bool {
	n = down(n, true)
	if n.Readings() != 1 {
		return false
	}
	k := kids(n, 0)
	switch rule(n, 0) {
	case "termunop ::= PERLY_EXCLAMATION_MARK term":
		return true
	case "term ::= NOTOP listexpr":
		return !l.isSub("not")
	case "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term":
		return l.isTest(k[0]) && l.isTest(k[2])
	case "expr ::= expr OROP expr", "termbinop ::= term OROR term", "termbinop ::= term DORDOR term":
		return l.text(k[1]) == "xor" || l.text(k[1]) == "^^" || l.isTest(k[0])
	case "eqopchain ::= term CHEQOP term", "relopchain ::= term CHRELOP term":
		return true
	case "termeqop ::= term NCEQOP term":
		return l.text(k[1]) == "~~"
	case "termbinop ::= term MATCHOP term":
		how := quoted(l.text(down(k[2], false))).how
		return l.text(k[1]) == "!~" || how != "s" && how != "tr" && how != "y"
	case "term ::= PMFUNC":
		how := quoted(l.text(n)).how
		return how == "m" || how == ""
	}
	if n.Symbol() != "term" {
		return false
	}
	switch name := strings.TrimPrefix(l.text(k[0]), "CORE::"); {
	case name == "defined", name == "exists", name == "eof":
		return true
	case len(name) == 2 && name[0] == '-': // the others give a number
		return strings.IndexByte("sMAC", name[1]) < 0
	}
	return false
}

// cond lowers n as a test and ends the block with it: it goes on in yes where n holds, and in no where it fails.
func (l *lowerer) cond(n node, yes, no blockID) {
	n = down(n, false)
	if is(n, inBrackets) { // which give what stands in them
		in, from := n.Child(0, 1), len(l.values)
		l.cond(in, yes, no)
		l.gaveOneOf(n, from, in, in, everything)
		return
	}
	if l.reaching[n] {
		l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{l.expr(n, ScalarContext)}, Keep: truth, runs: runsObject}), yes, no)
		return
	}
	from := len(l.values)
	if n.Readings() == 1 {
		k := kids(n, 0)
		switch rule(n, 0) {
		case "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr":
			if l.text(k[0]) == "not" && l.isSub("not") {
				break
			}
			l.note(n, valueAt{is: Boolean})
			l.cond(k[1], no, yes)
			return
		case "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term":
			on := l.newBlock()
			l.cond(k[0], on, no)
			l.start(on)
			l.mayRun(func() { l.cond(k[2], yes, no) })
			l.gaveOneOf(n, from, k[0], k[2], truth[1])
			return
		case "expr ::= expr OROP expr", "termbinop ::= term OROR term":
			if op := l.text(k[1]); op == "xor" || op == "^^" {
				break
			}
			on := l.newBlock()
			l.cond(k[0], yes, on)
			l.start(on)
			l.mayRun(func() { l.cond(k[2], yes, no) })
			l.gaveOneOf(n, from, k[0], k[2], truth[0])
			return
		case "termbinop ::= term ASSIGNOP term":
			if l.text(k[1]) == "=" && l.takesList(k[0]) { // how many values there were
				l.note(n, valueAt{is: Int})
				if plainTargets.MatchString(l.text(k[0])) && l.condMatched(n, k[0], k[2], yes, no) {
					return
				}
				list, _ := l.assignList(n, k[0], k[2])
				l.branch(l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: 1}), yes, no)
				return
			}
		}
		if x, keep, ok := l.proof(n); ok {
			if name, _, _, _ := l.asks(n); name == "ref" {
				l.note(n, valueAt{is: Str})
			} else if name == "" || name == "defined" {
				l.note(n, valueAt{is: Boolean})
			} else {
				var gives Members
				for _, sig := range l.declares(l.text(n.Child(0, 0)), ScalarContext) {
					gives |= members(sig.Returns)
				}
				l.note(n, valueAt{is: gives})
			}
			runs := runsObject
			if keep == isDefined { // asks no overload
				runs = runsNothing
			}
			l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runs}), yes, no)
			l.proven = x
			return
		}
		if x, keep, proves, not := l.classProof(n); proves.how != provesNothing {
			if not {
				yes, no = no, yes
			}
			l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, proves: proves, runs: runsObject}), yes, no)
			return
		}
	}
	x, won, at := l.matchOr(n, true)
	if x.kind == literal { // perl leaves the other way out of the program
		if !x.fixed.truth() {
			yes = no
		}
		l.test = l.made(n, one(Void)).op // a statement is known by its first operation, which has to be on the way that is taken
		l.jump(yes)
		return
	}
	l.holds(n, x, yes, no, at, won)
}

// holds ends the block with the test of whether x holds, as fork does. `$v ~~ 'a'` leads to yes only where $v is defined: an
// undef matches no string and no number.
func (l *lowerer) holds(n node, x Operand, yes, no blockID, at int, won func()) {
	test := l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: truth, runs: runsObject})
	if op := &l.ops[max(x.op, 0)]; x.kind != resultOf || op.Kind != opOperator || op.Name != "~~" || op.Args[1].kind != literal || op.Args[1].fixed.members()&Undef != 0 {
		l.fork(test, [2]blockID{yes, no}, at, won)
	} else {
		v, on := op.Args[0], l.newBlock()
		l.fork(test, [2]blockID{on, no}, at, won)
		l.start(on)
		l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{v}, Keep: isDefined, runs: runsNothing}), yes, no)
		l.test = test
	}
}

// plainTargets is a list of variables, which are picked with no code that a match would have to come before.
var plainTargets = regexp.MustCompile(`^\(?(?:\s*(?:my\b|undef\b|[$@%]\w+|[(),]))*\s*$`)

// condMatched lowers `to = from` as a test, if from is a match: the variables get all that its groups took, or nothing.
func (l *lowerer) condMatched(n, to, from node, yes, no blockID) bool {
	m, ok := l.tries(down(from, true), ListContext)
	if !ok {
		return false
	}
	if m.not || m.gives.none() {
		list, _ := l.assignItems(n, to, from, []Operand{l.settled(n, m)})
		l.branch(l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: 1}), yes, no)
		return true
	}
	some, nothing := l.newBlock(), l.newBlock()
	l.branch(l.emit(n, Op{Kind: opTurns, Args: []Operand{m.Operand}, Index: 1}), some, nothing)
	l.start(some)
	if m.won != nil {
		m.won()
	}
	l.assignItems(n, to, from, []Operand{result(l.emit(n, Op{Kind: opMade, Name: "groups", Type: m.gives}))})
	l.jump(yes)
	l.start(nothing)
	l.assignItems(n, to, from, []Operand{l.made(n, list{}.typ())})
	l.jump(no)
	return true
}

// proof is the operand that test n is about and what it proves of it, for `defined`, `ref` and the like. One in a
// sub that the test calls is not looked for.
func (l *lowerer) proof(n node) (Operand, [2]Members, bool) {
	switch strings.TrimPrefix(l.text(n), "CORE::") {
	case "defined":
		return l.topic(n), isDefined, true
	case "ref":
		return l.topic(n), isRef, true
	}
	if _, keep, arg, ok := l.asks(n); ok {
		if inner := down(arg, true); keep == isDefined {
			if _, k, of, ok := l.asks(inner); ok && k == isObject {
				return l.expr(of, ScalarContext), [2]Members{Blessed, ^Blessed}, true
			}
			if s := inner.Symbol(); s == "amper" || s == "ary" || s == "hsh" || is(inner, "term ::= term ARROW PERLY_AMPERSAND") {
				return Operand{}, keep, false
			}
		}
		x := l.expr(arg, ScalarContext)
		if keep == isDefined {
			l.definedAsks(x)
		}
		return x, keep, true
	}
	if !is(n, "eqopchain ::= term CHEQOP term") {
		return Operand{}, [2]Members{}, false
	}
	how := l.text(n.Child(0, 1))
	if how != "eq" && how != "ne" {
		return Operand{}, [2]Members{}, false
	}
	for i := 0; i < 3; i += 2 {
		name, _, arg, ok := l.asks(down(n.Child(0, i), true))
		other := down(n.Child(0, 2-i), true)
		kind, fixed := constantString(l.text(other))
		if !ok || name != "ref" && name != "reftype" || !fixed {
			continue
		}
		keep, ok := isKind(kind, name == "ref")
		if of := down(arg, true); name == "reftype" && kind == "GLOB" && is(of, "term ::= REFGEN term") && l.single(of.Child(0, 1)) {
			arg, keep, ok = of.Child(0, 1), [2]Members{Glob, ^Glob}, true
		}
		if ok {
			if how == "ne" {
				keep[0], keep[1] = keep[1], keep[0]
			}
			return l.expr(arg, ScalarContext), keep, true
		}
	}
	return Operand{}, [2]Members{}, false
}

// classProof is proof for a test of the class of an object or of its methods. not is whether it holds where n fails.
func (l *lowerer) classProof(n node) (x Operand, keep [2]Members, proves proof, not bool) {
	ofObject := [2]Members{Blessed, everything}
	k := kids(n, 0)
	switch rule(n, 0) {
	case "termrelop ::= term NCRELOP term": // `isa`
		if l.subs["isa"] {
			return x, keep, proves, false
		}
		x = l.expr(n, ScalarContext)
		of := l.ops[x.op].Args
		if of[1].kind == literal && !isPerlsKind(of[1].fixed.text) {
			return of[0], ofObject, proof{isOf, of[1].fixed.text}, false
		}
		return of[0], ofObject, proof{how: isObjectOf}, false
	case "listop ::= term ARROW methodname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE":
		name := l.text(k[2])
		how := map[string]provesClass{"isa": isOf, "can": hasMethod}[name]
		of, ok := constantString(l.text(down(k[4], true)))
		if how == provesNothing || !ok || l.subs[name] || how == hasMethod && strings.ContainsAny(of, ":'") {
			return x, keep, proves, false
		}
		on, asked := l.invocant(k[0]), l.expr(k[4], ScalarContext)
		l.gave(n, l.call(n, []Operand{on, asked}, ScalarContext, "->"+name))
		if how == isOf && isPerlsKind(of) {
			how = isObjectOf
		}
		return on, [2]Members{callable, callable}, proof{how, of}, false
	case "eqopchain ::= term CHEQOP term":
		how := l.text(k[1])
		if how != "eq" && how != "ne" {
			return x, keep, proves, false
		}
		for i := 0; i < 3; i += 2 {
			name, asks, arg, ok := l.asks(down(k[i], true))
			of, fixed := constantString(l.text(down(k[2-i], true)))
			if ok && fixed && of != "" && (name == "ref" && !isPerlsKind(of) || asks == isObject) {
				l.note(n, valueAt{is: Boolean})
				return l.expr(arg, ScalarContext), [2]Members{Blessed &^ Regex, everything}, proof{isExactly, of}, how == "ne" // a pattern is a Regexp
			}
		}
	}
	return x, keep, proves, false
}

// asks is the name and the argument of n where it calls `defined`, `ref` or a sub whose module declares what a true
// result proves of its argument, and what that lets through.
func (l *lowerer) asks(n node) (name string, keep [2]Members, arg node, ok bool) {
	if !is(n, "term ::= UNIOP term", "term ::= FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= UNIOPSUB term",
		"term ::= amper PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= NOAMP optlistexpr") {
		return "", keep, node{}, false
	}
	k := kids(n, 0)
	arg = k[1]
	if len(k) == 4 {
		arg = k[2]
	}
	if len(l.split(arg)) != 1 {
		return "", keep, node{}, false
	}
	name = strings.TrimPrefix(l.text(k[0]), "CORE::")
	switch name {
	case "defined":
		return name, isDefined, arg, true
	case "ref":
		return name, isRef, arg, !l.isSub(l.text(k[0]))
	}
	base := name[strings.LastIndex(name, ":")+1:]
	// shortcut: Scalar::Util's .tpm cannot say this, as internal/chart/tpm knows no `:guard(number)`; upgrade when it does.
	if from := l.from(name); base == "looks_like_number" && len(from) > 0 && !slices.ContainsFunc(from, func(f *load.Facts) bool { return !f.Declared || len(f.Signatures[base]) == 0 }) {
		return base, isNumber, arg, true
	}
	keep, ok = map[string][2]Members{"object": isObject, "ref": {Ref, everything}, "bool": isBoolean}[l.guard(name)]
	return base, keep, arg, ok
}

// guard is what the module that sub name comes from declares that a true result proves of its argument: "object", "ref"
// or "bool". It is "" where the name may be another sub's.
func (l *lowerer) guard(name string) string {
	kind := ""
	for i, f := range l.from(name) {
		k := f.Guards[name[strings.LastIndex(name, ":")+1:]]
		if k == "" || i > 0 && k != kind {
			return ""
		}
		kind = k
	}
	return kind
}

// mayExit is whether a module that sub name may come from says that a call of it may end the program.
func (l *lowerer) mayExit(name string) bool {
	return slices.ContainsFunc(l.from(name), func(f *load.Facts) bool { return f.MayExit[name[strings.LastIndex(name, ":")+1:]] })
}

// fillsPackage is whether a module that sub name may come from says that a call of it may give subs to a package.
func (l *lowerer) fillsPackage(name string) bool {
	return slices.ContainsFunc(l.from(name), func(f *load.Facts) bool { return f.Fills[bareName(name)] })
}

// leavesArgs is whether each module that sub name may come from says that it writes none of its arguments.
func (l *lowerer) leavesArgs(name string) bool {
	from := l.from(name)
	return len(from) > 0 && !slices.ContainsFunc(from, func(f *load.Facts) bool {
		slots, said := f.Writes[name[strings.LastIndex(name, ":")+1:]]
		return !said || len(slots) > 0
	})
}

// from is what is known of each module that sub name may come from, and nothing where it may be another sub.
func (l *lowerer) from(name string) []*load.Facts {
	if at := strings.LastIndex(name, "::"); at >= 0 {
		if l.subs[name] {
			return nil
		}
		return []*load.Facts{l.facts(name[:at])}
	}
	if l.subs[name] || l.wanted[name] || l.unnamed || l.reimports {
		return nil
	}
	var out []*load.Facts
	for _, d := range l.loaded.Decls {
		if d.Name == name {
			out = append(out, l.facts(d.Module))
		}
	}
	return out
}

// ofHandles is what the modules that perl has the methods of a handle in say of the one that is name.
func (l *lowerer) ofHandles(name string, ctx Context) (out []types.Signature) {
	at := types.ScalarCtx
	if ctx == ListContext {
		at = types.ListCtx
	}
	for _, module := range handles {
		sigs := l.facts(module).Signatures[name]
		for _, i := range types.Answering(sigs, at) {
			out = append(out, sigs[i])
		}
	}
	return out
}

// declares is what the `.tpm` of the module that sub name comes from says that a call in ctx gives, by its arguments:
// each candidate that may be meant. It is nil where that is not known.
func (l *lowerer) declares(name string, ctx Context) []types.Signature {
	at := types.ScalarCtx
	if ctx == ListContext {
		at = types.ListCtx
	}
	var out []types.Signature
	for _, f := range l.from(name) {
		sigs := f.Signatures[name[strings.LastIndex(name, ":")+1:]]
		if !f.Declared || len(sigs) == 0 {
			return nil
		}
		for _, i := range types.Answering(sigs, at) {
			out = append(out, sigs[i])
		}
	}
	if slices.ContainsFunc(out, ends) && (l.isSub("exit") || l.isSub("die")) {
		return nil // what the module ends by may be a sub that comes back
	}
	return out
}

// reads is whether n is a read and nothing else: what perl puts a `defined` around as the test of a `while`.
func (l *lowerer) reads(n node) bool {
	n = down(n, true)
	name := l.text(n)
	switch {
	case n.Readings() > 1:
		return false
	case n.Readings() == 1 && n.Children(0) > 1:
		if !is(n, "term ::= UNIOP term", "listop ::= LSTOP optlistexpr", "term ::= FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE",
			"listop ::= FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "term ::= FUNC1 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE") {
			return false
		}
		name = l.text(kids(n, 0)[0])
	case strings.HasPrefix(name, "<"):
		return !strings.HasPrefix(name, "<<") || name == "<<>>"
	}
	return slices.Contains([]string{"readline", "readdir", "glob", "each"}, strings.TrimPrefix(name, "CORE::"))
}

// whileCond is cond for the test of a `while`, to which perl adds a `defined` where it reads a handle.
func (l *lowerer) whileCond(all node, yes, no blockID) {
	n := down(all, true)
	read := n
	assigns := is(n, "termbinop ::= term ASSIGNOP term") && l.text(n.Child(0, 1)) == "=" && !l.takesList(n.Child(0, 0))
	if assigns {
		read = n.Child(0, 2)
	}
	if !l.reads(read) {
		l.cond(all, yes, no)
		return
	}
	x := l.expr(n, ScalarContext)
	if !assigns {
		t := l.topic(n)
		l.write(n, t, x)
		x = t
	}
	l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: isDefined, runs: runsObject}), yes, no)
}

// --- assignments ---

// plural is whether n on the left of `=` takes a list.
func (l *lowerer) plural(n node) bool {
	n = down(n, false)
	if n.Readings() != 1 {
		return n.Symbol() == "PERLY_SNAIL" || n.Symbol() == "PERLY_PERCENT_SIGN"
	}
	k := kids(n, 0)
	switch n.Symbol() {
	case "ary", "hsh", "kvslice", "sliceme":
		return true
	case "myattrterm":
		return l.plural(k[len(k)-1]) || len(k) == 3 && l.plural(k[1])
	case "myterm":
		return k[0].Symbol() == "PERLY_PAREN_OPEN"
	}
	switch rule(n, 0) {
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE",
		"term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN":
		return true
	case "term ::= KW_LOCAL term":
		return l.plural(k[1])
	}
	return len(k) == 4 && (k[0].Symbol() == "sliceme" || k[0].Symbol() == "kvslice")
}

const aChoice = "term ::= term PERLY_QUESTION_MARK term PERLY_COLON term"

// takesList is whether `to = ...` is a list assignment: of `( $c ? $x : $y )` and `( $x ||= $y )` it is not, for all
// their parentheses.
func (l *lowerer) takesList(to node) bool {
	x := down(to, true)
	if is(x, "termbinop ::= term ASSIGNOP term") && slices.Contains([]string{"||=", "&&=", "//="}, l.text(x.Child(0, 1))) {
		return false
	}
	return l.plural(to) && !is(x, aChoice)
}

// mayFold is what the text of a test has that perl may work out as it compiles, or that is no plain test of a variable.
var mayFold = regexp.MustCompile(`^[^$@%&]*$|['"?]|&&|\|\||//|\b(?:and|or|xor|q|qq|not)\b`)

// choosesList is whether n is a `?:` that may be an array or a hash, or that perl takes one arm of as it compiles.
func (l *lowerer) choosesList(n node) bool {
	n = down(n, true)
	if !is(n, aChoice) {
		return false
	}
	if x, y := n.Child(0, 2), n.Child(0, 4); l.plural(x) || l.plural(y) || l.choosesList(x) || l.choosesList(y) {
		return true
	}
	return mayFold.MatchString(l.text(n.Child(0, 0)))
}

// refDeclared is a declaration with a reference in it: `my \$x`, `my ($x, \@y)`, `local (\$x)`.
var refDeclared = regexp.MustCompile(`^(?:(?:my|our|state)\b[^\\]*|local\b[\s(]*)\\`)

// renames is whether something in to gets another name for what is there: `\my $x = \$y`.
func (l *lowerer) renames(to node) bool {
	parts := l.split(down(to, true))
	if len(parts) > 1 {
		return slices.ContainsFunc(parts, l.renames)
	}
	return is(down(to, true), "term ::= REFGEN term") || refDeclared.MatchString(l.text(down(to, true)))
}

func (l *lowerer) assign(n, to node, op string, from node, ctx Context) Operand {
	if l.renames(to) {
		if x, ok := l.refalias(n, to, from); ok && op == "=" {
			return x
		}
		x := l.notDoneNode(n, false, ctx)
		if !l.quiet { // two elements may be one place from now on
			l.loosened = true
			if strings.Contains(l.text(to), "&") { // and a sub another one
				l.globs = true
				for x := l.scope; x != nil; x = x.next {
					if x.v > 0 && x.text[0] == '&' {
						l.Program.vars[x.v].unknown = true
					}
				}
			}
			for id := len(l.ops) - 1; id >= 0; id-- {
				if o := &l.ops[id]; o.Kind == opNotDone {
					for _, v := range o.lends {
						l.Program.vars[v].any = true
					}
					break
				}
			}
		}
		return x
	}
	switch op {
	case "=":
		if slices.ContainsFunc(l.split(down(to, true)), l.choosesList) {
			return l.notDoneNode(n, false, ctx)
		}
		if l.takesList(to) {
			var targets []Operand
			if d := down(to, false); d.Readings() == 1 && d.Symbol() == "myattrterm" && l.text(d.Child(0, 0)) == "state" { // only once
				first, on := l.newBlock(), l.newBlock()
				l.either(first, on)
				l.start(first)
				_, targets = l.assignList(n, to, from)
				l.jump(on)
				l.start(on)
				var vars []varID
				for _, v := range l.lendsOf(l.union(targets)) {
					l.Program.vars[v].state = true
					vars = append(vars, v)
				}
				l.emit(n, Op{Kind: opDeclare, writes: vars})
				if ctx != ListContext {
					return l.made(n, one(Int))
				}
				return l.exprs(to)[0]
			}
			_, targets = l.assignList(n, to, from)
			if ctx == ListContext {
				for i, t := range targets {
					targets[i] = l.again(n, t)
				}
				return l.listOf(n, targets, ctx)
			}
			return l.made(n, one(Int))
		}
		return l.assignScalar(n, to, from)
	case "||=", "&&=", "//=":
		name := strings.TrimSuffix(op, "=")
		x := l.expr(to, ScalarContext)
		l.makes(n, x)
		stop, on := l.newBlock(), l.newBlock()
		keep, stops := l.testOf(name)
		test := l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject})
		l.edge(stop, test, uint8(stops))
		l.edge(on, test, uint8(1-stops))
		l.stop()
		l.start(on)
		l.write(n, x, l.expr(from, ScalarContext))
		l.jump(stop)
		l.start(stop)
		return x
	}
	if op == "x=" && l.plural(to) { // `(@a) x= 3`
		l.expr(from, ScalarContext)
		for _, x := range l.exprs(to) {
			if x.kind == resultOf && l.ops[x.op].elem == '@' {
				l.emit(n, Op{Kind: opMove, Name: op, Args: []Operand{x}})
				continue
			}
			l.write(n, x, l.unknown(n, ScalarContext))
		}
		return l.made(n, one(Scalar))
	}
	x := l.expr(to, ScalarContext)
	l.makes(n, x)
	y := l.expr(from, ScalarContext)
	z := l.operator(n, strings.TrimSuffix(op, "="), x, y)
	if z.kind == resultOf {
		l.ops[z.op].Step = 1 // an overload may be for this form alone
		l.ops[z.op].site = l.copySite()
	}
	l.write(n, x, z)
	return x
}

// copySite is a place for the copy that perl may make of an object before an operator writes to it.
func (l *lowerer) copySite() varID {
	if !l.overloads {
		return 0
	}
	return l.site('$')
}

// assignScalar lowers `to = from`: the value comes first and then the place.
func (l *lowerer) assignScalar(n, to, from node) Operand {
	if d := down(to, false); d.Readings() == 1 && d.Symbol() == "myattrterm" && l.text(d.Child(0, 0)) == "state" {
		return l.state(n, d, from)
	}
	x := l.expr(from, ScalarContext)
	if l.globAlias(n, to, x) {
		return x
	}
	if is(down(to, false), "term ::= KW_LOCAL term") { // which undefs it before the write
		x = l.copy(n, x)
	}
	l.assigned = true
	target := l.expr(to, ScalarContext)
	l.assigned = false
	at, takes := l.takes(l.text(to), l.text(from))
	if l.write(n, target, x); takes {
		l.gives(at, strings.ContainsAny(l.text(from), "/|"))
	}
	return target
}

// refalias lowers `\x = from`, by which one variable or element gets another name for what from leads to. ok is false, and
// nothing lowered, where to is anything else.
func (l *lowerer) refalias(n, to, from node) (x Operand, ok bool) {
	what := down(to, false)
	if !is(what, "term ::= REFGEN term") {
		return x, false
	}
	what = down(what.Child(0, 1), false)
	of := what
	if is(of, "myattrterm ::= KW_MY myterm") && l.text(of.Child(0, 0)) != "state" {
		of = down(of.Child(0, 1), false)
	}
	if is(of, "scalar ::= PERLY_DOLLAR", "ary ::= PERLY_SNAIL", "hsh ::= PERLY_PERCENT_SIGN") {
		of = of.Child(0, 0)
	}
	ctx, v := ScalarContext, varID(0)
	switch s := l.text(of); of.Symbol() {
	case "PERLY_DOLLAR", "PERLY_SNAIL", "PERLY_PERCENT_SIGN":
		if ctx = listIf(s[0] != '$'); s == "$_" || s == "@_" {
			return x, false
		}
	case "subscripted":
		if k := kids(of, 0); k[0].Symbol() == "scalar" && len(k) == 4 {
			sigil := map[string]string{"PERLY_BRACE_OPEN": "%", "PERLY_BRACKET_OPEN": "@"}[k[1].Symbol()]
			if base := down(k[0], false); sigil != "" && (base.Symbol() == "PERLY_DOLLAR" || is(base, "scalar ::= PERLY_DOLLAR")) {
				v = l.holder(sigil + plainName(l.text(base))[1:])
			}
		}
		if v == 0 || l.Program.vars[v].argsOf != none || l.Program.vars[v].input {
			return x, false
		}
	default:
		return x, false
	}
	x = l.expr(from, ScalarContext)
	l.assigned = true
	target := l.expr(what, ctx)
	l.assigned = false
	switch {
	case l.quiet:
	case v != 0:
		y := &l.Program.vars[v]
		y.renamed = append(y.renamed, l.pick(n, '$', 0, x, nil, ScalarContext).op)
		y.loosely, l.Program.renames = y.loosely || y.sigil == '@', true
		l.renamed(n)
	case target.kind == variable:
		l.standFor(n, target.v, x)
	default:
		if v = l.ops[target.op].in; v == 0 {
			return x, false
		}
		l.standFor(n, v, x)
	}
	return x, true
}

// globAlias lowers `*x = from` and `local *x = from` where x is a name that is followed and from a new reference, whose
// kind says what of the name gets another place, and `*{"x$y"} = from` for a sub. It is false, and nothing lowered, for any other.
func (l *lowerer) globAlias(n, to node, from Operand) bool {
	to = down(to, false)
	local := is(to, "term ::= KW_LOCAL term")
	if local {
		to = down(to.Child(0, 1), false)
	}
	name, ok := l.starName(to)
	if !ok && is(to, "star ::= PERLY_STAR indirob") && from.kind == resultOf && l.ops[from.op].Kind == opNew && l.ops[from.op].Name == "sub" &&
		!l.Program.vars[l.ops[from.op].site].proto { // a name that is worked out, which may be that of any
		l.expr(to.Child(0, 1), ScalarContext)
		if !l.quiet {
			l.anyName = l.anyName.and(placeOf(l.ops[from.op].site))
		}
		return true
	}
	if !ok || from.kind != resultOf || l.ops[from.op].Kind != opNew || !followed.MatchString(name) || special.MatchString(name) {
		return false
	}
	op := &l.ops[from.op]
	sigil := map[Members]byte{ScalarRef: '$', ArrayRef: '@', HashRef: '%', CodeRef: '&'}[op.Type.Members]
	if sigil == 0 || op.Type.list != nil {
		return false
	}
	if sigil == '&' {
		v := l.codeNamed(name)
		if v == 0 || op.Name != "sub" || l.Program.vars[op.site].proto {
			return false
		}
		if !l.quiet {
			l.nicknames[v] = append(l.nicknames[v], op.site)
		}
		return true
	}
	l.starred = l.starred || sigil == '$' && !l.quiet
	v := l.global(string(sigil)+name, true)
	if v == 0 {
		return false
	}
	if l.quiet {
		return true
	}
	if local { // and there is nothing else of the name until the scope ends
		l.loosened = true
		for _, s := range "$@%" {
			if v := l.global(string(s)+name, true); v != 0 {
				l.Program.vars[v].loosely = true
			}
		}
	}
	if l.exports { // the name may be read as one that a module put there
		l.emit(n, Op{Kind: opMade, Args: []Operand{from}, Type: one(Void), loses: true})
	}
	l.standFor(n, v, from)
	return true
}

// standFor makes v another name for what x leads to.
func (l *lowerer) standFor(n node, v varID, x Operand) {
	y := &l.Program.vars[v]
	if y.sigil == '$' {
		to := l.pick(n, '$', 0, x, nil, ScalarContext)
		y = &l.Program.vars[v]
		y.standsFor.refs = append(slices.Clip(y.standsFor.refs), to.op)
		l.emit(n, Op{Kind: opTurn, Args: []Operand{to}, Step: 1, writes: []varID{v}, lends: []varID{v}, sure: true})
		return
	}
	to := l.pick(n, y.sigil, 0, x, nil, ListContext)
	y = &l.Program.vars[v]
	y.standsFor.refs, y.loosely = append(slices.Clip(y.standsFor.refs), to.op), y.loosely || y.sigil == '@'
	l.renamed(n)
}

// renamed notes that what a path leads to may be another place from here on.
func (l *lowerer) renamed(n node) { l.emit(n, Op{Kind: opMade, Type: one(Void), runs: runsPlace}) }

// starName is the name of the glob n, where the source says it.
func (l *lowerer) starName(n node) (string, bool) {
	if !is(n, "star ::= PERLY_STAR indirob", "gelem ::= star") {
		return "", false
	}
	if b := down(n.Child(0, n.Children(0)-1), false); b.Symbol() != "BAREWORD" && !is(b, "indirob ::= BAREWORD") && b.Readings() == 1 {
		return "", false
	}
	return strings.Trim(l.text(n), "*{} "), true
}

// state lowers `state $x = from`, which runs once, whenever that was.
func (l *lowerer) state(n, to, from node) Operand {
	first, on := l.newBlock(), l.newBlock()
	l.either(first, on)
	l.start(first)
	x := l.expr(from, ScalarContext)
	l.assigned = true
	target := l.expr(to, ScalarContext)
	l.assigned = false
	l.write(n, target, x)
	l.jump(on)
	l.start(on)
	if target.kind == variable && !l.quiet {
		l.Program.vars[target.v].state = true
		l.emit(n, Op{Kind: opDeclare, writes: []varID{target.v}, sure: true})
	}
	return target
}

// assignList lowers `(...) = from`: every target is picked, then all of from is read, then they are written.
func (l *lowerer) assignList(n, to, from node) (Operand, []Operand) {
	return l.assignItems(n, to, from, l.exprs(from))
}

func (l *lowerer) assignItems(n, to, from node, items []Operand) (Operand, []Operand) {
	late := false // an item is a variable that was just written: perl may copy it once a target before it is written
	for i, p := range l.split(down(from, true)) {
		if i < len(items) && writesOne.MatchString(l.text(p)) {
			s := l.operand(items[i])
			late = late || len(s.vars)+len(s.refs) > 0
		}
	}
	l.assigned = true
	var targets []Operand
	var plural []bool // whether each takes more than one
	for _, p := range l.targets(to) {
		if u := down(p, false); l.text(u) == "undef" {
			targets, plural = append(targets, Operand{kind: literal, fixed: text("")}), append(plural, false)
			continue
		}
		t := l.expr(p, ListContext)
		if t.kind == resultOf && l.ops[t.op].Kind == opList && down(p, false).Symbol() == "term" && !slices.ContainsFunc(l.ops[t.op].Args, func(x Operand) bool {
			return x.kind != resultOf || l.ops[x.op].Kind != opPlace || l.ops[x.op].Context != ScalarContext
		}) { // a slice with keys that are known is each of its elements
			for _, x := range l.ops[t.op].Args {
				targets, plural = append(targets, x), append(plural, false)
			}
			continue
		}
		targets, plural = append(targets, t), append(plural, l.plural(p))
	}
	l.assigned = false
	all := result(l.emit(n, Op{Kind: opList, Context: ListContext, Args: items}))
	values := make([]Operand, 0, len(targets))
	single := len(targets)
	for i := range targets {
		if plural[i] && single == len(targets) {
			single = i
		}
		if i >= single {
			if i > 0 {
				values = append(values, result(l.emit(n, Op{Kind: opTake, Context: ListContext, Args: []Operand{all}, Index: i})))
				continue
			}
			values = append(values, all) // an array takes the rest
			continue
		}
		values = append(values, result(l.emit(n, Op{Kind: opTake, Args: []Operand{all}, Index: i})))
	}
	// With an array or a hash of the package among the targets perl reads each value as it is written, after those before.
	asWritten := slices.ContainsFunc(targets, func(t Operand) bool {
		p := &l.ops[max(0, t.op)]
		return t.kind == resultOf && p.Kind == opPlace && (p.elem == '@' || p.elem == '%') && (l.Program.vars[p.in].global || p.in == 0 && p.Args[0].kind == literal)
	}) && slices.ContainsFunc(items, func(o Operand) bool { return o.kind != literal })
	at, takes := l.takes(l.text(to), l.text(from))
	sliced := false // a slice took as many as it has keys, so what is left is not known
	for i, t := range targets {
		sliced = sliced || asWritten && i > 0
		slice := plural[i] && (t.kind != resultOf || l.ops[t.op].Kind != opPlace || l.ops[t.op].elem != '@' && l.ops[t.op].elem != '%')
		if sliced = sliced || slice; sliced {
			values[i] = result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Context: listIf(!slice && plural[i]), Args: []Operand{all}}))
		} else if i > single { // nothing is left for it
			if values[i] = l.made(n, one(Undef)); plural[i] {
				values[i] = l.made(n, list{}.typ())
			}
		}
		if late && i > 0 && i < single {
			values[i] = result(l.emit(n, Op{Kind: opChoice, Args: slices.Clone(values[:i+1])}))
		} else if late && i > 0 {
			values[i] = result(l.emit(n, Op{Kind: opBuiltin, Name: "()", Context: ListContext, Args: slices.Clone(values[:i+1])}))
		}
		if l.write(n, t, values[i]); takes && i < single {
			l.gives(at+i, false)
		}
		if last := &l.ops[len(l.ops)-1]; t.kind == variable && l.Program.vars[t.v].absent {
			last.sure = false
		}
	}
	for i, t := range targets { // the first of `my ($x, $x)` has no name
		if t.kind == variable && slices.ContainsFunc(targets[i+1:], func(o Operand) bool { return o.kind == variable && o.v == t.v }) {
			targets[i] = l.unknown(n, ScalarContext)
		}
	}
	return all, targets
}

// targets is what stands between the commas on the left of a list assignment. A `my` of several is one of them for each
// name.
func (l *lowerer) targets(n node) []node {
	n = down(n, true)
	if is(n, "term ::= PERLY_PAREN_OPEN PERLY_PAREN_CLOSE") {
		return nil
	}
	if n.Readings() == 1 && n.Symbol() == "myattrterm" {
		t := down(n.Child(0, 1), false)
		if t.Symbol() == "myterm" && t.Readings() == 1 {
			l.my(n, l.text(n.Child(0, 0)), n.Child(0, 1), ListContext)
			if t.Children(0) == 2 {
				return nil
			}
			return l.split(down(t.Child(0, 1), true))
		}
		return []node{n}
	}
	parts := l.split(n)
	if len(parts) == 1 && down(parts[0], true) == n {
		return parts
	}
	var out []node
	for _, p := range parts {
		out = append(out, l.targets(p)...)
	}
	return out
}

// my lowers a declaration. Where it is assigned to at once nothing is written here.
func (l *lowerer) my(n node, how string, what node, ctx Context) Operand {
	assigned := l.assigned
	l.assigned = false
	var out []Operand
	t := down(what, false)
	parts := []node{t}
	if t.Readings() == 1 && t.Symbol() == "myterm" {
		parts = nil
		if t.Children(0) == 3 {
			parts = l.split(down(t.Child(0, 1), true))
		}
	}
	for _, p := range parts {
		text, at := l.text(p), l.at+p.Span().Start
		if text == "undef" {
			continue
		}
		v := varID(none)
		if how == "our" {
			if l.bring(text, none); len(text) > 1 {
				if g := l.global(text, true); g != 0 {
					l.bring(text, g)
				}
			}
		} else {
			v = l.declare(text, at)
		}
		if v == none {
			out = append(out, l.expr(p, ctx))
			continue
		}
		if !assigned && (how == "state" || l.labeled) { // or a goto comes by once more, with what it has
			l.Program.vars[v].state = true
		}
		if !assigned && l.body != 0 {
			l.unset = append(l.unset, v)
		}
		if !assigned || l.perhaps { // code that runs later sees the undef too, where nothing was assigned
			made := l.ops[l.emit(p, Op{Kind: opDeclare, Type: one(Undef), writes: []varID{v}, sure: true})]
			if l.perhaps && l.leftOut(l.cur, map[blockID]bool{}) {
				made.sure = false
				l.skipped = append(l.skipped, made)
			}
		}
		if text[0] != '$' {
			out = append(out, l.expr(p, ctx))
			continue
		}
		out = append(out, Operand{kind: variable, v: v})
	}
	if is(n, "myattrterm ::= KW_MY myterm attrlist") { // a class gets a reference to each, and may tie it
		l.tied(out)
	}
	return l.listOf(n, out, ctx)
}

// putBack has the package variable v be what it is now where the scope is left, that is lowered now.
func (l *lowerer) putBack(n node, v varID) {
	was := l.copy(n, Operand{kind: variable, v: v})
	l.Program.vars[v].restored = true
	fails, leaps := l.caught(n, ""), l.leaps
	l.deferred = append(l.deferred, func() {
		back := func() {
			l.emit(n, Op{Kind: opWrite, Args: []Operand{{kind: variable, v: v}, was}, writes: []varID{v}, sure: true})
		}
		end := l.newBlock()
		back()
		l.jump(end)
		fails()
		back()
		l.dies(n) // on
		l.stop()
		l.start(end)
		l.Program.vars[v].loosely = l.Program.vars[v].loosely || l.leaps != leaps
	})
}

// local lowers `local x`: what a package variable or an element had is there again after the scope. shortcut: but for a
// scalar in a statement of its own, all of it may have any value it ever has from then on; have the other ways to write
// it end a scope too when a program needs it.
func (l *lowerer) local(n, what node, ctx Context) Operand {
	l.assigned = false
	own := l.own == n
	x := l.expr(what, ctx)
	l.spares(x)
	s := l.operand(x)
	l.input = l.input || !l.quiet && inputs.MatchString(l.text(what))
	if l.quiet {
		return x
	}
	if name, ok := l.starName(down(what, false)); ok { // it is empty for a while, and an assignment to it is lowered as one
		l.Program.vars[l.codeNamed(name)].unknown = true
	} else {
		l.globs = l.globs || s.glob
	}
	for _, ref := range s.refs {
		if in := l.ops[ref].in; in != 0 {
			l.Program.vars[in].loosely = true
		}
		l.loosened = true
	}
	for _, v := range s.vars {
		if y := &l.Program.vars[v]; y.global {
			if own && len(s.vars) == 1 && !y.input && !l.plural(what) {
				l.putBack(n, v)
				continue
			}
			y.loosely = true
			continue
		}
		l.emit(n, Op{Kind: opNotDone, Context: ctx, writes: []varID{v}, lends: []varID{v}, runs: runsAny}) // the variable of a loop
	}
	if s.other {
		l.topics = true
	}
	if len(s.refs) == 0 && len(s.vars) > 0 {
		l.emit(n, Op{Kind: opWrite, Args: []Operand{x, l.made(n, one(Undef))}, writes: s.vars, sure: own && len(s.vars) == 1})
	}
	return x
}

// reference lowers `\x`, which lends x to whoever gets the reference. Of what stands in parentheses it is one to each
// part, and of an array alone there one to each of its values.
func (l *lowerer) reference(n, what node, ctx Context) Operand {
	inner := down(what, false)
	if x := down(inner, true); inner != x && x.Symbol() == "myattrterm" && is(down(x.Child(0, 1), false), "myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
		inner = x // `\( my ( $x, @y ) )` is `\my ( $x, @y )`
	}
	parts, several := []node{inner}, false
	switch {
	case is(inner, "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE"):
		parts = l.split(down(inner, true))
		several = len(parts) != 1 || l.plural(parts[0])
	case inner.Readings() == 1 && inner.Symbol() == "myattrterm":
		if t := down(inner.Child(0, 1), false); is(t, "myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
			parts, several = l.split(down(t.Child(0, 1), true)), true
			l.expr(inner, ListContext)
		}
	}
	var out []Operand
	for _, p := range parts {
		var each Members
		inParens := p.Readings() == 1 && down(p, false) != down(p, true)
		if several && l.plural(p) && (len(parts) == 1 || inParens) {
			each = ScalarRef
			if inParens { // `\( ( @a ), $x )`: what is in them may be a list of anything
				each = anyRef
			}
		}
		out = append(out, l.referenceTo(n, p, each, ctx))
	}
	if ctx == ListContext || len(out) == 0 {
		return l.listOf(n, out, ctx)
	}
	return out[len(out)-1]
}

// anyRef is what `\x` gives where x is not known: a reference to whatever it is.
const anyRef = ScalarRef | ArrayRef | HashRef | CodeRef

// referenceTo lowers x, which `\x` lends, and gives the references: one where x is a place or a value, and else one to
// each thing in the list that x gives. each, where it is set, is what those to the elements of x are.
func (l *lowerer) referenceTo(n, x node, each Members, ctx Context) Operand {
	x = down(x, true)
	what := x
	for is(what, "myattrterm ::= KW_MY myterm", "myattrterm ::= KW_MY myterm attrlist", "term ::= KW_LOCAL term") {
		what = down(what.Child(0, 1), false)
	}
	kind, in, list := anyRef, ListContext, false
	switch symbol := what.Symbol(); {
	case symbol == "PERLY_SNAIL", symbol == "ary", is(what, "term ::= term ARROW CAST_SNAIL"):
		kind = ArrayRef
	case symbol == "PERLY_PERCENT_SIGN", symbol == "hsh", is(what, "term ::= term ARROW CAST_PERCENT_SIGN"):
		kind = HashRef
	case symbol == "amper", is(what, "term ::= term ARROW PERLY_AMPERSAND"):
		op := Op{Kind: opNew, Name: "sub", Type: one(CodeRef)}
		code, y := l.callee(what)
		if op.site = code; code == 0 {
			op.Name, op.Args = "\\&", []Operand{y}
			if y == (Operand{}) {
				return l.made(n, one(CodeRef))
			}
			l.looks(n, "&{}", y)
		}
		return result(l.emit(n, op))
	case symbol == "PERLY_STAR", symbol == "star", symbol == "gelem", strings.HasSuffix(l.text(what), "->**"):
		l.globs = l.globs || !l.quiet // it may be given to code that assigns to it
		l.expr(x, VoidContext)
		return l.made(n, one(GlobRef))
	case l.single(what):
		kind, in = ScalarRef, ScalarContext
	default:
		list = true
	}
	if each != 0 {
		kind, list = each, true
	}
	y := l.expr(x, in)
	l.makes(n, y)
	l.lendsEnd(n, []Operand{y})
	s := l.operand(y)
	op := Op{Kind: opNew, Name: "\\", Args: []Operand{y}, Type: one(kind), site: l.site('$'), lends: l.lendsOf(s)}
	l.Program.vars[op.site].part = s.part
	if list && ctx == ListContext {
		op.Type = anyOf(value{Members: kind})
	}
	return result(l.emit(n, op))
}

// lendsOf is the variables among s, and the arrays and hashes that the elements there are in.
func (l *lowerer) lendsOf(s stands) []varID {
	out := s.vars
	for _, ref := range s.refs {
		if in := l.ops[ref].in; in != 0 && !slices.Contains(out, in) {
			out = append(slices.Clip(out), in)
		}
	}
	return out
}

// single is whether n is known to give one scalar in a list too.
func (l *lowerer) single(n node) bool {
	n = down(n, false)
	if l.reaching[n] {
		return false
	}
	if n.Readings() == 1 && n.Children(0) == 1 {
		n = n.Child(0, 0)
	}
	switch n.Symbol() {
	case "subscripted": // but for a call, and a slice of a list, which may be empty
		k := kids(n, 0)
		return n.Readings() == 1 && k[len(k)-1].Symbol() != "PERLY_PAREN_CLOSE" && k[0].Symbol() != "PERLY_PAREN_OPEN" && k[0].Symbol() != "QWLIST"
	case "PERLY_DOLLAR", "scalar", "anonymous", "arylen", "DOLSHARP", "termunop", "eqopchain", "relopchain", "termrelop":
		return true
	case "THING", "FUNC":
		s := l.text(n)
		_, ok := constantString(s)
		return ok || strings.HasPrefix(s, "<<") && s != "<<>>" || s[0] == '"' || strings.HasPrefix(s, "qq") && quoteLike(s) ||
			strings.IndexByte("0123456789.", s[0]) >= 0
	case "term":
		return is(n, "term ::= term ARROW CAST_STAR") || n.Readings() > 1 && strings.HasSuffix(l.text(n), "->$*") ||
			is(n, "term ::= REFGEN term") && l.single(n.Child(0, 1))
	case "termbinop":
		if n.Readings() != 1 {
			return false
		}
		switch rule(n, 0) {
		case "termbinop ::= term ADDOP term", "termbinop ::= term POWOP term", "termbinop ::= term SHIFTOP term":
			return true
		case "termbinop ::= term ASSIGNOP term":
			return l.single(n.Child(0, 0))
		}
	}
	return false
}

// --- elements ---

// folds is whether perl may work x out as it compiles: it is written, or made of what is.
func (l *lowerer) folds(x Operand) bool {
	if x.kind != resultOf {
		return x.kind == literal
	}
	op := &l.ops[x.op]
	made := op.Kind == opMade || (op.Kind == opOperator || op.Kind == opBuiltin) && len(op.Args) > 0
	return made && !slices.ContainsFunc(op.Args, func(a Operand) bool { return !l.folds(a) })
}

func (l *lowerer) subscript(n node, k []node, ctx Context) Operand {
	open := k[len(k)-3]
	if open.Symbol() == "PERLY_PAREN_CLOSE" || k[len(k)-1].Symbol() == "PERLY_PAREN_CLOSE" { // CODE->(...)
		x := l.expr(k[0], ScalarContext)
		var args []Operand
		if p := k[len(k)-2]; p.Symbol() == "expr" {
			args = l.exprs(p)
		}
		l.goesOn(n, x, l.ofCode(), "&")
		y := l.run(n, 0, x, args, ctx)
		l.ops[y.op].asCode = !l.folds(x) // `"f"->()` is `f()`
		return y
	}
	key := k[len(k)-2]
	if k[0].Symbol() == "gelem" { // `*x{ARRAY}` leads to a package variable, whatever its name
		l.expr(k[0], ScalarContext)
		return result(l.emit(n, Op{Kind: opMade, Type: one(Scalar), loses: true}))
	}
	if s := k[0].Symbol(); s == "PERLY_PAREN_OPEN" || s == "QWLIST" { // a slice of a list
		var items []Operand
		if s == "QWLIST" {
			items = []Operand{l.leaf(k[0], ListContext)}
		} else if k[1].Symbol() == "expr" {
			items = l.exprs(k[1])
		}
		x := l.listOf(n, items, ListContext)
		at := l.exprs(key)
		i := l.literals(at)
		if len(i) == 1 && i[0].kind == literal {
			if at, ok := i[0].fixed.numeric(); ok && at >= 0 && at < 1<<20 && ctx != ListContext {
				return result(l.emit(n, Op{Kind: opTake, Args: []Operand{x}, Index: int(at), names: l.operand(x)}))
			}
		}
		if len(i) == 0 {
			l.looks(n, "text", at...)
		}
		return result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Context: ctx, Args: append([]Operand{x}, i...), names: l.operand(x)}))
	}
	kind, sigil, elem := ArrayRef, "@", byte('[')
	if open.Symbol() == "PERLY_BRACE_OPEN" {
		kind, sigil, elem = HashRef, "%", '{'
	}
	base := down(k[0], false)
	if k[0].Symbol() == "scalar" && len(k) == 4 && (base.Symbol() == "PERLY_DOLLAR" || is(base, "scalar ::= PERLY_DOLLAR")) {
		at := l.key(key, elem)
		if in := l.holder(sigil + plainName(l.text(base))[1:]); in != 0 {
			return l.pick(n, elem, in, Operand{}, &at, ScalarContext)
		}
		return l.unknownPlace(n, []Operand{at}, ScalarContext)
	}
	var x Operand
	switch {
	case k[0].Symbol() == "scalar" && len(k) == 4: // $$r[0] is $r->[0]
		x = l.expr(base.Child(0, 1), ScalarContext)
	default:
		x = l.expr(k[0], ScalarContext)
	}
	l.opened(n, x, kind, true)
	at := l.key(key, elem)
	return l.pick(n, elem, 0, x, &at, ScalarContext)
}

// key lowers what stands in the brackets of an element: a word is a string between those of a hash.
func (l *lowerer) key(n node, elem byte) Operand {
	n = down(n, false)
	if elem == '{' && aWord.MatchString(l.text(n)) && (n.Symbol() == "BAREWORD" || is(n, "term ::= BAREWORD") || n.Readings() > 1) {
		return Operand{kind: literal, fixed: text(l.text(n))}
	}
	if elem == '{' {
		if keys := l.split(down(n, true)); len(keys) > 1 { // which `$;` joins
			x := l.each2(keys)
			l.looks(n, "text", x...)
			return l.made(n, one(Str))
		}
	}
	return l.expr(n, ScalarContext)
}

// literals is the constants that args give, a `qw` among them taken apart, or none where one is something else.
func (l *lowerer) literals(args []Operand) (out []Operand) {
	for _, a := range args {
		more := []Operand{a}
		if a.kind == resultOf && l.ops[a.op].Kind == opList {
			more = l.literals(l.ops[a.op].Args)
		} else if a.kind != literal {
			return nil
		}
		if len(more) == 0 {
			return nil
		}
		out = append(out, more...)
	}
	return out
}

// slice lowers one of an array or a hash: as its elements, where the keys are known, unless whole says as one place.
func (l *lowerer) slice(n node, k []node, ctx Context, whole bool) Operand {
	kind, sigil, elem := ArrayRef, "@", byte('[')
	if k[1].Symbol() == "PERLY_BRACE_OPEN" {
		kind, sigil, elem = HashRef, "%", '{'
	}
	of := down(k[0], false)
	var x, picked Operand
	in := varID(0)
	known := true
	switch {
	case is(of, "sliceme ::= term ARROW PERLY_SNAIL", "kvslice ::= term ARROW PERLY_PERCENT_SIGN"):
		x = l.expr(of.Child(0, 0), ScalarContext)
		l.opened(n, x, kind, true)
	case of.Readings() == 1 && of.Children(0) == 2: // @$r{...}
		x = l.expr(of.Child(0, 1), ScalarContext)
		l.opened(n, x, kind, true)
	default:
		in = l.holder(sigil + plainName(l.text(of))[1:])
		known = in != 0
	}
	keys := l.exprs(k[2])
	fixed := l.literals(keys)
	if len(fixed) == 0 {
		l.looks(n, "text", keys...)
	}
	pairs := k[0].Symbol() == "kvslice" || strings.HasPrefix(l.text(of), "%") || strings.HasSuffix(l.text(of), "%")
	switch {
	case known && !pairs && !whole && len(fixed) > 0:
		each := make([]Operand, len(fixed))
		for i := range fixed {
			each[i] = l.pick(n, elem, in, x, &fixed[i], ScalarContext)
		}
		if ctx != ListContext {
			return each[len(each)-1]
		}
		return l.listOf(n, each, ctx)
	case known:
		picked = l.pick(n, elem, in, x, nil, ListContext)
		l.ops[picked.op].Args = append(l.ops[picked.op].Args, keys...)
	default:
		picked = l.unknownPlace(n, keys, ListContext)
	}
	if pairs {
		picked = l.listOf(n, append([]Operand{picked, l.made(n, one(Str))}, keys...), ListContext) // each key as it was given, or its text where that is a constant
	}
	if ctx == ListContext {
		return picked
	}
	return result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Args: []Operand{picked}, names: l.operand(picked)}))
}

// --- calls ---

// call lowers a call of the sub name, of a method where that starts with an arrow, or of code that is not known. That may
// keep each argument and write it, now or later.
func (l *lowerer) call(n node, args []Operand, ctx Context, name string) Operand {
	code := varID(0)
	l.strays = l.strays || name == "do" || name == "require"
	l.unseen = l.unseen || !l.quiet && (name == "do" || name == "require")
	method := strings.HasPrefix(name, "->")
	if method && !perlsOwn(name) {
		l.found(n, args[0], name[len("->"):])
	}
	if name != "" && !strings.HasPrefix(name, "->") && name != "do" && name != "require" && !strings.HasPrefix(name, "CORE::") {
		code = l.codeNamed(name)
	}
	x := l.run(n, code, Operand{}, args, ctx)
	if op := &l.ops[x.op]; method {
		pkg := l.newClass(l.pkg)
		op.Name, op.method, op.pkg, op.within, op.declares = name, true, pkg, l.subIn, l.ofHandles(name[len("->"):], ctx)
		l.comesBack(x.op)
	}
	if name == "->import" && !l.quiet && (args[0].kind != literal || l.otherClass(args[0])) { // it gives the package subs, also from a sub of it
		l.wideIn[l.pkg] = true
	} else if name == "->import" && !l.quiet {
		l.importsOf = append(l.importsOf, [2]string{l.pkg, args[0].fixed.text})
	}
	if (code != 0 || method && l.otherClass(args[0])) && !l.quiet {
		l.callsIn = append(l.callsIn, packageCall{x.op, l.pkg, l.subIn == ""})
	}
	return x
}

// perlsOwn is whether the method call name, with its arrow, needs no object that has it.
func perlsOwn(name string) bool {
	return strings.Contains(name, "::") || perlsMethods[name[len("->"):]] != 0
}

// found notes that perl dies here unless a method name, or an AUTOLOAD, is found for x.
func (l *lowerer) found(n node, x Operand, name string) {
	if l.quiet || l.cellOf(x) == 0 {
		return
	}
	on := l.newBlock()
	l.edge(on, l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: [2]Members{callable}, proves: proof{mayCall, name}}), 0)
	l.stop()
	l.start(on)
}

// callBy lowers a call of the sub name with a block, if there is one, and args, as the prototype of the sub has them.
func (l *lowerer) callBy(n node, name string, block []Operand, args []node, ctx Context) Operand {
	code := l.codeNamed(name)
	short := name[strings.LastIndex(name, ":")+1:]
	if p, ok := l.protos[code]; ok && p.end <= l.at+n.Span().Start && l.heads[short] == p.text {
		if given, ok := l.byPrototype(n, p.text, block, args); ok {
			x := l.call(n, given, ctx, name)
			l.ops[x.op].shaped = true
			return x
		}
	}
	given := append(slices.Clip(block), l.each2(args)...)
	var copies []Operand
	if !l.quiet && len(block) == 0 && l.leavesArgs(name) {
		for i, a := range args {
			copies = append(copies, given[i])
			if l.single(a) {
				copies[i] = l.copy(n, given[i])
			}
		}
	}
	x := l.call(n, given, ctx, name)
	if x.kind == resultOf && !l.quiet {
		op := &l.ops[x.op]
		op.copied = copies
		op.Name = name
		op.mayExit, op.fills = l.mayExit(name), l.fillsPackage(name)
		op.declares, op.plain = l.declares(name, ctx), len(args) == 1 && len(block) == 0 && l.single(args[0])
	}
	return x
}

// proto is the prototype that a sub has once the text at end is compiled.
type proto struct {
	text string
	end  int
}

var protoParts = regexp.MustCompile(`\\\[[$@%&]+\]|\\[$@%&]|[$@%&+_;]`)

// byPrototype lowers args as a sub with prototype text gets them. ok is false, and nothing lowered, where that is not known.
func (l *lowerer) byPrototype(n node, text string, block []Operand, args []node) (out []Operand, ok bool) {
	parts := slices.DeleteFunc(protoParts.FindAllString(text, -1), func(s string) bool { return s == ";" })
	if protoParts.ReplaceAllString(text, "") != "" || len(block) > 0 && (len(parts) == 0 || parts[0] != "&") {
		return nil, false
	}
	parts = parts[len(block):]
	whole := func(x node) bool { // an array or a hash itself
		x = down(x, true)
		return slices.Contains([]string{"PERLY_SNAIL", "PERLY_PERCENT_SIGN", "ary", "hsh"}, x.Symbol()) || is(x, "term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN")
	}
	for i, x := range args {
		if i >= len(parts) && (len(parts) == 0 || parts[len(parts)-1] != "@" && parts[len(parts)-1] != "%") || i < len(parts) && parts[i] == "+" && l.plural(x) && !whole(x) {
			return nil, false
		}
	}
	out = slices.Clip(block)
	for i, p := range parts {
		switch {
		case p == "@" || p == "%":
			return append(out, l.each2(args[min(i, len(args)):])...), true
		case i < len(args) && (p[0] == '\\' || p == "+" && whole(args[i])):
			out = append(out, l.referenceTo(n, args[i], 0, ScalarContext))
		case i < len(args):
			out = append(out, l.expr(args[i], ScalarContext))
		case p == "_" && i == len(args) && !strings.Contains(text, ";_"): // where all before it are given
			out = append(out, l.topic(n))
		}
	}
	return out, true
}

// run lowers a call of code or, where that is 0 and there is a callee, of what that leads to.
func (l *lowerer) run(n node, code varID, callee Operand, args []Operand, ctx Context) Operand {
	op := Op{Kind: opCall, code: code, Args: args, Context: ctx, runs: runsAny, lends: l.lendsOf(l.union(args)), names: stands{other: true}}
	if code == 0 && callee != (Operand{}) {
		op.Args, op.Index = append([]Operand{callee}, args...), 1
		if l.overloads { // the sub of its `&{}` is given it
			op.lends = l.lendsOf(l.union(op.Args))
		}
	}
	if len(args) == 1 && args[0].kind == resultOf && l.ops[args[0].op].Name == "&" {
		op.shares = l.args()
	}
	l.lendsEnd(n, args)
	l.spares(args...)
	if l.ofCaller(ctx) {
		op.Step = 1
	}
	id := l.emit(n, op)
	l.anyJump(id)
	if code != 0 {
		l.comesBack(id)
	}
	return result(id)
}

// comesBack has what follows the call id reached only where that gives something: it may never come back.
func (l *lowerer) comesBack(id OpID) {
	if l.quiet {
		return
	}
	on := l.newBlock()
	l.edge(on, id, 0)
	l.stop()
	l.start(on)
}

// ofCode is what can be called.
func (l *lowerer) ofCode() Members {
	if l.strict {
		return CodeRef | Glob | Blessed
	}
	return ^Undef
}

// goesOn notes that perl dies here unless x, a place, has one of keep.
func (l *lowerer) goesOn(n node, x Operand, keep Members, name string) {
	if l.quiet || l.cellOf(x) == 0 {
		return
	}
	on := l.newBlock()
	l.edge(on, l.emit(n, Op{Kind: opTest, Name: name, Args: []Operand{x}, Keep: [2]Members{keep}}), 0)
	l.stop()
	l.start(on)
}

// withBlock lowers a builtin with a block or a handle before its list.
func (l *lowerer) withBlock(n node, name string, block, args node, ctx Context) Operand {
	b := down(block, false)
	isBlock := b.Readings() == 1 && b.Symbol() == "block"
	var handle Operand
	switch {
	case isBlock && (name == "map" || name == "grep"):
		return l.each(n, name, l.exprs(args), func() Operand { return l.block(b, listIf(name == "map"), true) }, ctx)
	case name == "sort":
		x := l.exprs(args)
		over := l.union(x)
		op := Op{Kind: opBuiltin, Name: name, Context: ctx, Args: x, Type: builtinDeclared(name, ctx, types.List), names: over}
		_, a := l.seek("$a")
		_, b2 := l.seek("$b")
		if isBlock && (a || b2) {
			op.runs, op.lends, op.loses = runsAny, l.lendsOf(over), true // to code that has them as $a and $b
			l.notDoneNode(b, true, VoidContext)
			if l.copied(x) { // which it may have written
				op.Args, op.Index = append(slices.Clip(x), l.unknown(n, ScalarContext)), 1
			}
			id := l.emit(n, op)
			l.anyJump(none)
			return result(id)
		}
		at, around, ret := l.at+n.Span().Start, l.loop, l.ret
		copied := l.copied(x)
		l.foreach(n, "", []loopName{{text: "$a", at: -2*at - 2}, {text: "$b", at: -2*at - 3}}, x, func() {
			from := l.now()
			defer func() { l.putGroupsBack(n, from) }()
			switch {
			case isBlock:
				l.loop, l.ret = around, &back{ctx: ScalarContext, end: l.newBlock(), asks: Undef}
				x := l.block(b, ScalarContext, true)
				l.jump(l.ret.end)
				l.start(l.ret.end)
				l.looks(n, "text", append(l.ret.arms, x)...)
			case b.Symbol() == "BAREWORD" || is(b, "indirob ::= BAREWORD"):
				l.compare(l.call(n, l.scalars(n, "$a", "$b"), ScalarContext, l.text(b)), byArgs)
				l.compare(l.call(n, l.passed(n), ScalarContext, l.text(b)), byTopics)
			default:
				code := l.expr(b, ScalarContext)
				l.compare(l.run(n, 0, code, l.scalars(n, "$a", "$b"), ScalarContext), byArgs)
				l.compare(l.run(n, 0, code, l.passed(n), ScalarContext), byTopics)
			}
			if copied {
				for _, x := range l.scalars(n, "$a", "$b") {
					op.Args, op.Index = append(slices.Clip(op.Args), l.arm(n, x, ScalarContext, everything)), op.Index+1
				}
			}
		}, func() {})
		l.ret = ret
		return result(l.emit(n, op))
	case isBlock:
		handle = l.block(b, ScalarContext, true)
	case b.Symbol() != "BAREWORD" && !is(b, "indirob ::= BAREWORD"):
		handle = l.expr(b, ScalarContext)
	}
	x := l.function(n, name, l.split(down(args, true)), ctx)
	if handle != (Operand{}) {
		l.looks(n, "*{}", handle)
	}
	if h := l.text(b); h != "STDOUT" && h != "STDERR" || l.redirects {
		l.printed(n)
	}
	return x
}

// compare notes that a sort makes the call x, if the sub gets its values so.
func (l *lowerer) compare(x Operand, how comparing) {
	l.ops[x.op].shaped, l.ops[x.op].compares = true, how
}

func (l *lowerer) scalars(n node, names ...string) (out []Operand) {
	for _, name := range names {
		out = append(out, l.scalarNamed(n, name))
	}
	return out
}

// sorted is what `sort` without a comparison gives of x.
func (l *lowerer) sorted(n node, x []Operand, ctx Context) Operand {
	over := l.union(x)
	id := l.emit(n, Op{Kind: opBuiltin, Name: "sort", Context: ctx, Args: x, Type: builtinDeclared("sort", ctx, types.List), runs: runsAny, names: over, lends: l.lendsOf(over)})
	l.anyJump(none)
	return result(id)
}

// givenToIsa is what `x isa C` hands to an `isa` of the program, which may write it.
func (l *lowerer) givenToIsa(x Operand) []varID {
	if l.subs["isa"] {
		return l.lendsOf(l.operand(x))
	}
	return nil
}

// printed notes a write to a handle, which may be open on a variable that was lent.
func (l *lowerer) printed(n node) { l.emit(n, Op{Kind: opMade, Type: one(Void), runs: runsPlace}) }

func listIf(b bool) Context {
	if b {
		return ListContext
	}
	return ScalarContext
}

// each lowers map and grep: a loop over the list, whose turns give the result. It is none that a jump leaves. One without
// a name may end after any turn, and gives nothing here.
func (l *lowerer) each(n node, name string, items []Operand, turn func() Operand, ctx Context) Operand {
	var x, left Operand
	around := l.loop
	l.foreach(n, "", []loopName{{text: "$_", at: l.at + n.Span().Start}}, items, func() {
		stop := l.loop.last
		l.loop = around
		x = l.arm(n, l.scoped(n, turn), listIf(name == "map"), everything)
		if name != "map" {
			l.looks(n, "text", x)
		}
		if name == "grep" && l.copied(items) {
			left = l.arm(n, l.topic(n), ScalarContext, everything)
		}
		if name == "" {
			on := l.newBlock()
			l.either(on, stop)
			l.start(on)
		}
	}, func() {})
	if name == "" {
		return Operand{}
	}
	op := Op{Kind: opBuiltin, Name: name, Context: ctx, Args: []Operand{x}}
	if name == "grep" { // the values themselves
		if op.Args, op.names = items, l.union(items); left != (Operand{}) {
			op.Args, op.Index = append(slices.Clip(items), left), 1
		}
		if ofDefined.MatchString(l.text(n)) {
			op.Keep[0] = ^Undef
		}
	}
	return result(l.emit(n, op))
}

// ofDefined is a grep that leaves no undef.
var ofDefined = regexp.MustCompile(`^(?:CORE::)?grep\b\s*\(?\s*\{?\s*(?:(?:CORE::)?defined\b\s*(?:\(\s*(?:\$_\s*)?\)|\$_)?|\$_)\s*(?:;?\s*\}|,)`)

// copied is whether a value among items is no variable's: what is written to it in a turn is only seen in what the turns
// leave.
func (l *lowerer) copied(items []Operand) bool {
	return slices.ContainsFunc(items, func(o Operand) bool {
		if o.kind != resultOf {
			return false
		}
		switch op := &l.ops[o.op]; op.Kind {
		case opPlace:
			return false
		case opList, opArm, opChoice:
			return l.copied(op.Args)
		}
		return true
	})
}

// function lowers a call of builtin name.
func (l *lowerer) function(n node, name string, args []node, ctx Context) Operand {
	if code := l.bodies[l.body].code; strings.TrimPrefix(name, "CORE::") == "__SUB__" && code != 0 {
		x := result(l.emit(n, Op{Kind: opNew, Name: "sub", Type: one(CodeRef), site: code}))
		if name == "__SUB__" && l.isSub(name) { // or a sub of a module
			return l.choice(n, []Operand{x, l.call(n, nil, ScalarContext, "")}, ScalarContext)
		}
		return x
	}
	if name = strings.TrimPrefix(name, "CORE::GLOBAL::"); l.isSub(name) {
		x := l.each2(args)
		switch {
		case name == "tie":
			l.tied(x)
		case len(args) > 0:
		case name != "shift" && name != "pop":
			x = []Operand{l.topic(n)} // it may be the builtin all the same
		case l.body == 0:
			x = []Operand{l.allOf(n, "@ARGV", ListContext)}
		default:
			x = []Operand{l.allOf(n, "@_", ListContext)}
		}
		called := l.call(n, x, ctx, "")
		op := &l.ops[called.op]
		op.names.part = name == "substr" || name == "vec" || name == "pos"
		op.Name, op.wants = name, wantedOf(coreSubs().Signatures[name], len(x))
		if slices.ContainsFunc(coreSubs().Signatures[name], ends) {
			on := l.newBlock()
			l.edge(on, called.op, survives)
			l.stop()
			l.start(on)
		}
		return called
	}
	name = strings.TrimPrefix(name, "CORE::")
	if len(name) == 2 && name[0] == '-' { // a test of a file
		x := l.topicOr(n, args, 0)
		return result(l.emit(n, Op{Kind: opBuiltin, Name: name, Args: []Operand{x}, Type: one(Scalar &^ Ref), runs: runsObject}))
	}
	switch name {
	case "break", "continue":
		l.breakOut(n, name)
		return l.never(n)
	case "__PACKAGE__":
		return Operand{kind: literal, fixed: text(l.pkg)}
	case "__CLASS__":
		v, ok := l.seek("__CLASS__")
		if !ok {
			v, ok = l.seek("$self")
		}
		if ok && v > 0 {
			return result(l.emit(n, Op{Kind: opBuiltin, Name: "ref", Args: []Operand{{kind: variable, v: v}}, Type: one(Str)}))
		}
	case "wantarray":
		return l.wantarray(n)
	case "return":
		l.returns(n, args)
		return l.never(n)
	case "die", "exit":
		var all []Operand
		for _, a := range args {
			all = append(all, l.expr(a, ListContext))
		}
		if name == "die" {
			l.warned(n, all)
		}
		op := Op{Kind: opBuiltin, Name: name, Args: all, lends: l.lendsOf(l.union(all)), loses: true}
		if l.anytime || l.strangers { // a handler
			op.runs = runsAny
		}
		l.gave(n, result(l.emit(n, op)))
		l.leave()
		return l.never(n)
	case "scalar":
		if len(args) == 1 {
			return l.expr(args[0], ScalarContext)
		}
	case "undef":
		if len(args) == 1 {
			place := down(args[0], true)
			undefined := l.made(n, one(Undef))
			if strings.HasPrefix(l.text(place), "&") { // a call of it may run an AUTOLOAD then
				if code, _ := l.callee(place); code != 0 {
					l.Program.vars[code].unknown = true
				} else {
					l.globs = l.globs || !l.quiet
				}
			} else {
				var x Operand
				if x = undefined; l.plural(place) {
					x = l.made(n, list{}.typ())
				}
				target := l.expr(place, VoidContext)
				l.write(n, target, x)
				at := l.operand(target)
				if x == undefined && len(at.vars) == 1 && len(at.refs) == 0 && !l.Program.vars[at.vars[0]].global && l.text(place)[0] == '$' {
					undefined = target // it gives a lexical scalar back itself, and of any other place a value
				}
			}
			if l.anytime {
				l.emit(n, Op{Kind: opMade, Type: one(Void), runs: runsPlace}) // what it had may have been the last of an object
			}
			return undefined
		}
		return l.made(n, one(Undef))
	case "defined", "exists":
		if len(args) != 1 {
			break
		}
		if of := down(args[0], true); of.Symbol() == "amper" || is(of, "term ::= term ARROW PERLY_AMPERSAND") { // that calls nothing
			made := Op{Kind: opMade, Name: name, Type: one(Boolean)}
			if code, x := l.callee(of); x != (Operand{}) {
				l.looks(n, "&{}", x)
				l.dies(n) // of a reference to anything else
				if code == 0 {
					made.Args = []Operand{x}
				}
			}
			return result(l.emit(n, made))
		}
	case "map", "grep":
		if len(args) > 1 {
			return l.each(n, name, l.each2(args[1:]), func() Operand { return l.expr(args[0], listIf(name == "map")) }, ctx)
		}
	case "eval":
		x := l.topicOr(n, args, 0)
		if globs := l.globs; x.kind == literal && requiresOnly.MatchString(x.fixed.text) { // it does what that `require` does
			y := l.evalString(n, ctx, x)
			l.ops[y.op].writes, l.ops[y.op].lends = nil, nil
			l.globs, l.unseen = globs, l.unseen || !l.quiet
			return y
		}
		return l.evalString(n, ctx, x)
	case "tie", "untie", "dbmopen", "do", "require", "dump":
		if l.followsTies && !l.quiet && name == "tie" && len(args) > 1 {
			if v := l.expr(args[0], ScalarContext); v.kind == variable {
				return l.tie(n, v, l.each2(args[1:]))
			}
		}
		all := l.each2(args)
		if l.followsTies && name == "untie" { // whose calls `tie` has
			return l.made(n, one(Scalar))
		}
		l.tied(all)
		return l.call(n, all, ctx, "")
	case "shift", "pop", "push", "unshift", "splice", "delete":
		if x, ok := l.moved(n, name, args, ctx); ok {
			return x
		}
	case "chop", "chomp":
		var targets []Operand
		if len(args) == 0 {
			targets = []Operand{l.topic(n)}
		}
		targets = append(targets, l.each2(args)...)
		l.looks(n, "text", targets...)
		for _, t := range targets {
			l.writeText(n, t, false)
		}
		if name == "chop" { // of an empty list. shortcut: as with substr, in builtin
			if len(args) == 0 || slices.ContainsFunc(args, l.single) {
				return l.made(n, one(Str))
			}
			return result(l.emit(n, Op{Kind: opMade, Name: "some", Type: one(Str | Undef)}))
		}
		return l.made(n, builtinDeclared(name, ctx, types.List))
	}
	x := l.declaredBuiltin(n, name, args, ctx)
	if l.redirects && (name == "print" || name == "printf" || name == "say") {
		l.printed(n)
	}
	return x
}

// tied notes that a `tie` or the like of args may have code of a class stand for each of them.
func (l *lowerer) tied(args []Operand) {
	if l.quiet || len(args) == 0 {
		return
	}
	l.Program.tied = true
	tied := slices.Clone(l.lendsOf(l.union(args)))
	for i := 0; i < len(tied); i++ { // and what a loop variable stands for
		x := &l.Program.vars[tied[i]]
		x.any = true
		for _, v := range l.lendsOf(x.standsFor) {
			if !slices.Contains(tied, v) {
				tied = append(tied, v)
			}
		}
	}
	s := l.operand(args[0])
	by := s.other || slices.ContainsFunc(s.vars, func(v varID) bool { return l.Program.vars[v].standsFor.some() }) || // by another name than its own
		slices.ContainsFunc(s.refs, func(ref OpID) bool { in := l.ops[ref].in; return in == 0 || l.Program.vars[in].argsOf != none })
	l.ties, l.tiesOne = l.ties || by, l.tiesOne || by
}

// moved lowers a builtin that moves the elements of an array, or takes them away.
func (l *lowerer) moved(n node, name string, args []node, ctx Context) (Operand, bool) {
	op := Op{Kind: opMove, Name: name, Context: ctx, Type: Type{}}
	back := false // whether what it takes out is put back later
	switch {
	case len(args) == 0 && l.body == 0:
		op.Args = []Operand{l.allOf(n, "@ARGV", ListContext)}
	case len(args) == 0:
		op.Args = []Operand{l.allOf(n, "@_", ListContext)}
	case name == "delete":
		a := down(args[0], true)
		local := false
		if is(a, "term ::= KW_LOCAL term") {
			local, a = true, down(a.Child(0, 1), true)
		}
		if a.Symbol() == "" {
			return Operand{}, false
		}
		var x Operand
		if of := listIf(ctx == ListContext && l.plural(a)); a.Readings() == 1 && a.Children(0) == 4 && a.Child(0, 0).Symbol() == "sliceme" {
			x = l.slice(a, kids(a, 0), of, true)
		} else {
			x = l.expr(a, of)
		}
		if x.kind != resultOf {
			return Operand{}, false
		}
		l.loosened, back = l.loosened || local && !l.quiet, local
		if from := l.ops[x.op]; from.Kind == opBuiltin && from.Name == "[]" || from.Kind == opList { // a slice
			if x = from.Args[0]; x.kind != resultOf {
				return Operand{}, false
			}
		}
		if l.ops[x.op].Kind != opPlace {
			return Operand{}, false
		}
		if l.ops[x.op].Context == ListContext {
			op.Type = one(Str)
		}
		op.Args = []Operand{x}
	default:
		op.Args = []Operand{l.contained(args[0])}
		for i, a := range args[1:] {
			if name == "splice" && i < 2 {
				l.looks(n, "text", l.expr(a, ScalarContext))
				continue
			}
			op.Args = append(op.Args, l.expr(a, ListContext))
		}
		if x := op.Args[0]; x.kind != resultOf || l.ops[x.op].Kind != opPlace {
			return Operand{}, false
		}
	}
	from := l.operand(op.Args[0])
	if from.other {
		op.runs = runsPlace
	}
	if name != "push" && name != "unshift" {
		op.names, op.lends = stands{taken: from.refs, other: from.other || l.loosened}, l.lendsOf(from)
		if back {
			op.names.refs = from.refs
		}
	}
	return result(l.emit(n, op)), true
}

func (l *lowerer) each2(args []node) []Operand {
	var out []Operand
	for _, a := range args {
		out = append(out, l.expr(a, ListContext))
	}
	return out
}

// writeText writes a string to t, or to be sure only where surely says so.
func (l *lowerer) writeText(n node, t Operand, surely bool) {
	l.dies(n) // where it warns of an undef, and a warning is fatal
	l.makes(n, t)
	if t.kind == resultOf && (l.ops[t.op].elem == '@' || l.ops[t.op].elem == '%') { // each that it has, and no more
		t = result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Args: []Operand{t}, names: l.operand(t)}))
	}
	l.write(n, t, result(l.emit(n, Op{Kind: opMade, Name: "text", Type: one(Str)})))
	if last := &l.ops[len(l.ops)-1]; last.Kind == opWrite && !surely {
		last.sure, last.perhaps = false, true
	}
}

func (l *lowerer) topicOr(n node, args []node, i int) Operand {
	if i < len(args) {
		return l.expr(args[i], ScalarContext)
	}
	return l.topic(n)
}

// contained lowers n, an array or a hash that a builtin takes whole. One that a reference leads to is made where there
// is none.
func (l *lowerer) contained(n node) Operand {
	n = down(n, true)
	if is(n, "ary ::= CAST_SNAIL indirob", "hsh ::= CAST_PERCENT_SIGN indirob", "term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN") {
		k := kids(n, 0)
		x, sigil := k[0], k[len(k)-1]
		if len(k) == 2 {
			x, sigil = k[1], k[0]
		}
		elem, kind := l.text(sigil)[0], ArrayRef
		if elem == '%' {
			kind = HashRef
		}
		y := l.expr(x, ScalarContext)
		l.opened(n, y, kind, true)
		return l.pick(n, elem, 0, y, nil, ListContext)
	}
	return l.expr(n, ListContext)
}

// declaredBuiltin lowers a builtin by what CORE.tpm says of its slots: which take an array or a hash whole, which one
// value, which the rest of the list, and which it writes.
func (l *lowerer) declaredBuiltin(n node, name string, args []node, ctx Context) Operand {
	core := coreSubs()
	sigs := core.Signatures[name]
	var sig types.Signature
	for _, s := range sigs {
		if len(s.Params) > 0 && s.Params[0].Sigil == '&' { // with a block it is lowered by withBlock
			continue
		}
		if sig.Params == nil || len(s.Params) >= len(args) && len(sig.Params) < len(args) {
			sig = s
		}
	}
	param := func(i int) (types.Param, bool) {
		if i < len(sig.Params) {
			return sig.Params[i], true
		}
		if k := len(sig.Params); k > 0 && (sig.Params[k-1].Sigil == '@' || sig.Params[k-1].Sigil == '%') && !sig.Params[k-1].Alias {
			return sig.Params[k-1], true
		}
		return types.Param{}, false
	}
	op := Op{Kind: opBuiltin, Name: name, Context: ctx, Type: builtinDeclared(name, ctx, l.containers(args)...), runs: runsObject}
	var picked []Operand            // by argument, one for each
	if len(core.Writes[name]) > 0 { // `pipe(my ($r, $w))` has two
		var parts []node
		for _, a := range args {
			if d := down(a, false); is(d, "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") || d.Symbol() == "myattrterm" && l.plural(d) {
				parts = append(parts, l.targets(a)...)
			} else if is(d, "term ::= KW_LOCAL term") && l.plural(d) {
				l.expr(a, ListContext)
				parts = append(parts, l.targets(d.Child(0, 1))...)
			} else {
				parts = append(parts, a)
			}
		}
		args = parts
	}
	for i, a := range args {
		p, ok := param(i)
		var x Operand
		switch {
		case name == "split" && i == 0 && (down(a, true).Symbol() == "PMFUNC" || is(down(a, true), "term ::= PMFUNC")): // it sets no groups
			repeats := l.repeats
			m, _ := l.tries(down(a, true), ScalarContext)
			x, l.repeats = m.Operand, repeats
		case ok && p.Alias && (p.Sigil == '@' || p.Sigil == '%'):
			x = l.contained(a)
		case ok && p.Sigil == '*' && (l.word(a) || strings.HasPrefix(l.text(a), "*")):
			x = l.made(n, one(Glob))
		case ok && (p.Sigil == '@' || p.Sigil == '%') || !ok && len(sigs) == 0:
			x = l.expr(a, ListContext)
		default:
			x = l.expr(a, ScalarContext)
		}
		picked = append(picked, x)
	}
	op.Args, op.wants = picked, wantedOf(sigs, len(picked))
	if name == "defined" && len(picked) == 1 {
		l.definedAsks(picked[0])
	}
	if name == "tied" || name == "lock" || name == "pos" {
		for _, x := range picked {
			l.makes(n, x)
		}
	}
	if name == "open" || name == "warn" {
		op.loses, op.lends = true, l.lendsOf(l.union(picked))
	}
	if len(args) == 0 && len(sig.Params) > 0 && strings.Contains(sig.Params[0].Default, "$_") && (name != "reverse" || ctx != ListContext) {
		op.Args = []Operand{l.topic(n)}
	}
	onHandle := name == "print" || name == "printf" || name == "say" ||
		sig.Invocant != nil || slices.ContainsFunc(sig.Params, func(p types.Param) bool { return p.Sigil == '*' })
	if l.tying && onHandle { // code of a class
		return l.call(n, op.Args, ctx, "")
	}
	if len(sigs) == 0 && core.Protos[name] == "" { // no builtin that CORE.tpm has
		return l.call(n, op.Args, ctx, name)
	}
	switch name {
	case "substr", "vec":
		if len(op.Args) > 0 {
			op.names = l.operand(op.Args[0])
			op.names.part = true
		}
		if len(op.Args) == 4 {
			l.writeText(n, op.Args[0], true)
		}
	case "bless": // which gives back the variable itself
		if len(op.Args) == 0 { // which perl refuses
			return l.notDoneNode(n, false, ctx)
		}
		if op.names = l.operand(op.Args[0]); len(op.Args) == 1 {
			op.Args = append(op.Args, Operand{kind: literal, fixed: text(l.pkg)})
		}
		if c := op.Args[len(op.Args)-1]; c.kind == literal && c.fixed.kind == aString {
			l.class(c.fixed.text)
		}
		op.site = l.site('&')
	case "pos": // what is written to it becomes a number
		op.names.part = true
	case "reverse", "sort":
		op.names = l.union(op.Args)
	case "values", "each":
		if len(op.Args) > 0 {
			op.names = l.operand(op.Args[0])
		}
	case "write": // a format
		l.looks(n, "*{}", op.Args...)
		op.runs = runsAny
	case "warn":
		l.warned(n, op.Args)
	case "split":
		if ctx == ListContext && len(args) > 0 && groupless.MatchString(l.text(down(args[0], true))) {
			op.Type = anyOf(value{Members: Str})
		}
		if l.evalled {
			l.evalString(n, VoidContext)
		}
	}
	if name == "open" && len(picked) > 2 && (picked[1].kind != literal || !strings.HasPrefix(picked[1].fixed.text, "<")) {
		into, on := l.newBlock(), l.newBlock() // a variable, which an open for writing empties
		l.branch(l.emit(n, Op{Kind: opTest, Args: picked[2:3], Keep: isRef}), into, on)
		l.start(into)
		l.emit(n, Op{Kind: opMade, Type: one(Void), runs: runsPlace, lends: l.lendsOf(l.operand(picked[2]))})
		l.jump(on)
		l.start(on)
	}
	id := l.emit(n, op)
	if name == "warn" && l.redirects {
		l.printed(n)
	}
	for _, i := range core.Writes[name] {
		if i >= len(picked) || sig.Params[i].Sigil == '*' {
			if i < len(picked) { // a handle is made in an undef
				l.makes(n, picked[i])
				l.opened(n, picked[i], GlobRef, true)
			}
			continue
		}
		l.writeText(n, picked[i], false)
		if w := &l.ops[len(l.ops)-1]; w.Kind == opWrite && slices.Contains(core.Tainted[name], i) {
			l.ops[w.Args[1].op].Name = "outside"
		}
	}
	if name == "formline" { // a field with a `^` takes what it prints off its variable
		for _, x := range picked[min(1, len(picked)):] {
			l.writeText(n, x, false)
		}
	}
	if name == "bless" && len(op.Args) > 0 {
		if s := l.operand(op.Args[0]); len(s.vars) > 0 || len(s.refs) > 0 {
			l.write(n, op.Args[0], result(id))
		}
		l.destroyed(n, result(id))
	}
	return result(id)
}

// wantedOf is what any of sigs takes at each of the first n positions.
func wantedOf(sigs []types.Signature, n int) []types.Type {
	out := make([]types.Type, n)
	for i := range out {
		for _, s := range sigs {
			if len(s.Params) == 0 || i >= len(s.Params) && !s.Params[len(s.Params)-1].Slurpy() {
				continue
			}
			p := s.Params[min(i, len(s.Params)-1)]
			t := p.Type
			if p.Element != types.Unknown {
				t = p.Element
			}
			if t == types.Unknown || p.Alias {
				t = types.Any
			}
			out[i] |= t
		}
	}
	return out
}

// groupless is the patterns that surely have no group: a `split` by one gives no undef.
var groupless = regexp.MustCompile(`^(?:m\s*)?["'/][^"'/($@]*["'/]\w*$`)

// containers is, for each of args, whether it is an array or a hash, which decides between the candidates of a builtin.
func (l *lowerer) containers(args []node) []types.Type {
	out := make([]types.Type, len(args))
	for i, a := range args {
		a = down(a, false)
		switch {
		case a.Symbol() == "ary", is(a, "term ::= term ARROW CAST_SNAIL"):
			out[i] = types.Array
		case a.Symbol() == "hsh", is(a, "term ::= term ARROW CAST_PERCENT_SIGN"):
			out[i] = types.Hash
		}
	}
	return out
}

// word is whether n is a bare word.
func (l *lowerer) word(n node) bool {
	n = down(n, false)
	return n.Symbol() == "BAREWORD" || is(n, "term ::= BAREWORD", "term ::= FUNC0SUB") || n.Readings() > 1 && wordly(l.text(n))
}
