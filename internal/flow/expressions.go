// ABOUTME: Lowering of expressions: each gives the operand that its operator works on, a variable where it is one.
// ABOUTME: Tests, choices, assignments, calls and builtins, and which reading of a node counts.

package flow

import (
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

const compares = `(?:<=>|<=|>=|==|!=|<\b|>\b|<\s|>\s|\b(?:cmp|eq|ne|lt|gt|le|ge)\b)`

var (
	// sortsWrite is a write to `$a` or `$b`, sortsUse any use of one, and sortsRead one that only reads it, as what stands
	// next to it says. shortcut: this is text; it goes when the block of a sort is lowered, as the other half of stage 2 does.
	sortsRead = regexp.MustCompile(`\$[ab]\s*` + compares + `\s*\$[ab]\b|\$[ab]\s*(?:` + compares + `|->\s*[[{]|=~\s*(?:/|m\b))|` +
		compares + `\s*\$[ab]\b|\b(?:lc|uc|fc|length|abs|int|ord|defined|ref)\b\s*\(?\s*\$[ab]\b|-[a-zA-Z]\s+\$[ab]\b|` +
		`(?:\$\w+|->\s*|[\]}])\{\s*\$[ab]\s*\}|[@%$]\$[ab]\b|\$[ab][[{]`)
	sortsWrite = regexp.MustCompile(`(?:\+\+|--|\bchop|\bchomp)\s*\(?\s*\$(?:\w*::)?[ab]\b|\$(?:\w*::)?[ab]\b\s*(?:\+\+|--|(?:[-.+*/%&|^]{0,2}|x|<<|>>)=[^=~>]|=~\s*(?:s|tr|y)\b)`)
	sortsUse   = regexp.MustCompile(`\$(?:\w*::)*[ab]\b|\$\{\s*[ab]\s*\}`)
	aWord      = regexp.MustCompile(`^[\w\p{L}\p{N}]+$`)
)

const everything = ^Members(0)

// maxArms is how many nodes with several readings may be inside each other; one deeper is not lowered.
const maxArms = 3

// expr lowers n for ctx. The operand has n's bytes, whatever it was made of.
func (l *lowerer) expr(n node, ctx Context) Operand {
	x := l.reading(n, ctx)
	x.start, x.end = l.at+n.Span().Start, l.at+n.Span().End
	return x
}

// reading is expr but for the bytes. Where n has several readings that nothing declared settles, they stand beside each other as
// the arms of a choice, and nobody knows which is taken.
func (l *lowerer) reading(n node, ctx Context) Operand {
	n = down(n, false)
	rs := l.readings(n)
	switch {
	case n.Readings() == 0:
		return l.leaf(n, ctx)
	case len(rs) == 1:
		return l.read(n, rs[0], ctx)
	case l.arms >= maxArms:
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
	return l.choice(n, arms, ctx)
}

// readings is the readings of n that count: those that no declaration rules out, one of those that say the same.
func (l *lowerer) readings(n node) []int {
	all := make([]int, n.Readings())
	named := map[string]int{}
	for r := range all {
		all[r] = r
		named[rule(n, r)] = r
	}
	if len(all) < 2 {
		return all
	}
	one := func(name string) ([]int, bool) { r, ok := named[name]; return []int{r}, ok }
	if r, ok := one("indirob ::= BAREWORD"); ok { // the same name as a PRIVATEREF
		return r
	}
	if r, ok := one("subname ::= BAREWORD"); ok {
		return r
	}
	if r, ok := one("term ::= THING"); ok { // a version, which is a word too
		return r
	}
	if r, ok := one("term ::= term ARROW CAST_STAR"); ok { // `->$*` and `->**`, which read tells apart
		return r
	}
	if r, ok := one("term ::= FUNC0SUB"); ok { // a sub that was declared before
		return r
	}
	for handle, call := range map[string]string{
		"listop ::= LSTOP indirob listexpr":                               "listop ::= LSTOP optlistexpr",
		"listop ::= FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE": "listop ::= FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE",
	} {
		h, ok := named[handle]
		c, ok2 := named[call]
		if !ok || !ok2 || len(all) != 2 {
			continue
		}
		k := kids(n, h)
		word := k[len(k)/2]
		if strings.TrimPrefix(l.text(k[0]), "CORE::") == "sort" { // a name after it is always the comparison
			return []int{h}
		}
		takesHandle := slices.ContainsFunc(coreSubs().Signatures[l.text(k[0])], func(s types.Signature) bool { return s.Invocant != nil })
		if !takesHandle || l.subs[l.text(word)] {
			return []int{c}
		}
		return []int{h}
	}
	return all
}

// --- names for places ---

func (l *lowerer) union(os []Operand) stands {
	var s stands
	for _, o := range os {
		x := l.operand(o)
		s.other, s.glob, s.part, s.place = s.other || x.other, s.glob || x.glob, s.part || x.part, s.place || x.place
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
	if !l.bitwise {
		op.Index = 1
	}
	return result(l.emit(n, op))
}

// place is an element or a variable that has no versions of its own yet. alias is whether it may be another name for a
// variable that was lent.
func (l *lowerer) place(n node, name string, args []Operand, ctx Context, alias bool) Operand {
	op := Op{Kind: opPlace, Name: name, Args: args, Context: ctx, runs: runsObject, names: stands{other: alias, place: true}}
	if name == input {
		op.Type = one(Str | Undef)
		if ctx == ListContext {
			op.Type = anyOf(value{Str})
		}
	}
	return result(l.emit(n, op))
}

func (l *lowerer) scalarNamed(n node, text string) Operand {
	text = plainName(text)
	if v, ok := l.find(text); ok {
		return Operand{kind: variable, v: v}
	}
	return l.place(n, text, nil, ScalarContext, true)
}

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
	return sigil + name
}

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
		return l.made(n, one(Int))
	}
	return l.place(n, l.container(text), nil, ListContext, strings.HasSuffix(text, "_"))
}

// container is the name an opPlace has for what is in the array or hash text.
func (l *lowerer) container(text string) string {
	switch strings.TrimPrefix(text[1:], "main::") {
	case "ARGV", "ENV":
		return input
	}
	return text
}

// written is the variables that a write to s may write: those of the loops around it too, where they may be the same place.
func (l *lowerer) written(s stands) []varID {
	out := s.vars
	if s.other || s.place || slices.ContainsFunc(s.vars, func(v varID) bool { return slices.Contains(l.placed, v) }) {
		for _, v := range l.placed {
			if !slices.Contains(out, v) {
				out = append(slices.Clip(out), v)
			}
		}
	}
	return out
}

// opened is x, which is looked into as a container that a reference of kind leads to. perl makes one where x is undef:
// surely says that it does here, and else only that it may.
func (l *lowerer) opened(n node, x Operand, kind Members, surely bool) {
	if x.kind == variable {
		l.emit(n, Op{Kind: opMakeContainer, Args: []Operand{x}, Type: one(kind), writes: []varID{x.v}, sure: surely, runs: runsObject})
	} else if vars := l.written(l.operand(x)); len(vars) > 0 {
		l.emit(n, Op{Kind: opMakeContainer, Args: []Operand{x}, Type: one(kind), writes: vars})
	}
}

// write writes x to target.
func (l *lowerer) write(n node, target, x Operand) {
	op := Op{Kind: opWrite, Args: []Operand{target, x}, part: l.operand(target).part}
	if target.kind == literal {
		return
	}
	s := l.operand(target)
	if target.kind == resultOf && l.ops[target.op].Name == "$$" { // only a write is sure to make a scalar where none is
		if made := &l.ops[target.op-1]; made.Kind == opMakeContainer {
			made.sure = made.Args[0].kind == variable
		}
	}
	op.writes = l.written(s)
	op.sure = target.kind == variable || len(s.vars) == 1 && !s.other && !s.place
	if target.kind == resultOf {
		if t := l.ops[target.op]; t.Name == "substr" || t.Name == "vec" { // a part of a string
			op.Args[1] = l.made(n, one(Str))
		} else if t.Name == input && !l.quiet {
			l.input = true
		}
	}
	for _, v := range s.vars {
		s.other = s.other || l.Program.vars[v].elsewhere
		l.input = l.input || l.Program.vars[v].overInput && !l.quiet
	}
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
		return l.match(n, s, l.topic(n), ctx)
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
		return l.call(n, nil, ctx, s) // or a class, or a sub that is declared later
	case "LOOPEX":
		l.jumpOut(n, s, "")
		return l.never(n)
	case "KW_REQUIRE":
		return l.call(n, nil, ctx, s)
	case "DOLSHARP": // $#a, or $#$r
		if inner := strings.TrimLeft(s[2:], "$"); len(inner) < len(s)-2 {
			x := l.scalarNamed(n, "$"+inner)
			if strings.HasPrefix(s, "$#$$") {
				x = l.place(n, "$$", nil, ScalarContext, true)
			}
			l.opened(n, x, ArrayRef, false)
		}
		return l.made(n, one(Int))
	case "FUNC0SUB", "UNIOPSUB", "LSTOPSUB", "NOAMP", "PRIVATEREF":
		if x, ok := l.constantSub(s); ok {
			return x
		}
		return l.call(n, nil, ctx, s)
	}
	return l.notDoneNode(n, false, ctx)
}

func wordly(s string) bool {
	return s != "" && (s[0] == '_' || s[0]|0x20 >= 'a' && s[0]|0x20 <= 'z') && !quoteLike(s)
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
		return l.bind(n, k, ctx)
	case "termbinop ::= term DOTDOT term":
		op := Op{Kind: opBuiltin, Name: "..", Context: ctx, Args: []Operand{l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext)}}
		return result(l.emit(n, op))
	case "termbinop ::= term ADDOP term", "termbinop ::= term POWOP term", "termbinop ::= term SHIFTOP term",
		"termbinop ::= term BITANDOP term", "termbinop ::= term BITOROP term", "eqopchain ::= term CHEQOP term",
		"relopchain ::= term CHRELOP term",
		"termeqop ::= term NCEQOP term":
		name := l.text(k[1])
		if name == "~~" {
			return l.notDoneNode(n, false, ctx)
		}
		return l.operator(n, name, l.expr(k[0], ScalarContext), l.expr(k[2], ScalarContext))
	case "eqopchain ::= eqopchain CHEQOP term", "relopchain ::= relopchain CHRELOP term":
		x, _ := l.chain(n)
		return x
	case "termrelop ::= term NCRELOP term":
		x := l.expr(k[0], ScalarContext)
		if c := down(k[2], false); !is(c, "term ::= BAREWORD") && c.Symbol() != "BAREWORD" {
			l.expr(c, ScalarContext)
		}
		return result(l.emit(n, Op{Kind: opCall, Name: "isa", Args: []Operand{x}, runs: runsAny, Type: one(Boolean), lends: l.givenToIsa(x)}))
	case "termbinop ::= term MULOP term":
		if l.text(k[1]) == "x" && ctx == ListContext && is(down(k[0], false), "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
			items := l.exprs(k[0])
			if times := l.expr(k[2], ScalarContext); times.kind == literal {
				if c, ok := times.fixed.numeric(); ok && c >= 0 && c <= maxPositions {
					return l.listOf(n, slices.Repeat(items, int(c)), ctx)
				}
			}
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
	case "term ::= term PERLY_QUESTION_MARK term PERLY_COLON term":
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
		if x.kind == variable { // perl copies it, but not always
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
		l.listOf(n, l.exprs(k[1]), ListContext)
		return l.made(n, one(ArrayRef))
	case "anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE":
		l.listOf(n, l.exprs(k[1]), ListContext)
		return l.made(n, one(HashRef))
	case "term ::= LOOPEX term":
		label := l.text(k[1])
		if !aWord.MatchString(label) {
			l.expr(k[1], ScalarContext)
			if l.text(k[0]) != "goto" { // computed: any of them
				return l.notDoneNode(n, false, ctx)
			}
		}
		l.jumpOut(n, l.text(k[0]), label)
		return l.never(n)
	case "term ::= KW_REQUIRE term":
		return l.call(n, nil, ctx, "require")
	case "scalar ::= CAST_DOLLAR indirob":
		l.opened(n, l.expr(k[1], ScalarContext), ScalarRef, false)
		return l.place(n, "$$", nil, ScalarContext, true)
	case "ary ::= CAST_SNAIL indirob", "hsh ::= CAST_PERCENT_SIGN indirob", "term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN":
		x, sigil := k[0], k[len(k)-1]
		if len(k) == 2 {
			x, sigil = k[1], k[0]
		}
		kind := ArrayRef
		if strings.HasPrefix(l.text(sigil), "%") {
			kind = HashRef
		}
		l.opened(n, l.expr(x, ScalarContext), kind, false)
		return l.aggregate(n, l.text(sigil)[:1]+"_", ctx) // an array that may be anybody's @_
	case "term ::= term ARROW CAST_STAR": // `->**`, or `->$*`: the two rules have one text
		x := l.expr(k[0], ScalarContext)
		if strings.HasPrefix(l.text(k[2]), "$") {
			l.opened(n, x, ScalarRef, false)
			return l.place(n, "$$", nil, ScalarContext, true)
		}
		return l.made(n, one(Glob))
	case "arylen ::= CAST_DOLSHARP indirob", "arylen ::= term ARROW DOLSHARP":
		x := k[0]
		if len(k) == 2 {
			x = k[1]
		}
		l.opened(n, l.expr(x, ScalarContext), ArrayRef, false)
		return l.made(n, one(Int))
	case "star ::= PERLY_STAR indirob", "gelem ::= star", "gelem ::= term ARROW PERLY_STAR":
		if b := down(k[len(k)-1], false); b.Symbol() != "BAREWORD" && !is(b, "indirob ::= BAREWORD") && b.Readings() == 1 {
			l.expr(b, ScalarContext)
		}
		return result(l.emit(n, Op{Kind: opMade, Type: one(Glob), names: stands{glob: true}}))
	case "block ::= PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE": // @{...}
		return l.block(n, ctx, true)
	case "term ::= UNIOP term", "listop ::= LSTOP optlistexpr", "term ::= FUNC1 PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE",
		"listop ::= FUNC PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "term ::= FUNC1 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE",
		"term ::= FUNC0 PERLY_PAREN_OPEN PERLY_PAREN_CLOSE", "term ::= FUNC0OP PERLY_PAREN_OPEN PERLY_PAREN_CLOSE":
		switch len(k) {
		case 3: // FUNC()
			return l.function(n, l.text(k[0]), nil, ctx)
		case 4:
			return l.function(n, l.text(k[0]), split(k[2]), ctx)
		}
		return l.function(n, l.text(k[0]), split(k[1]), ctx)
	case "term ::= UNIOP block":
		return l.notDoneNode(n, true, ctx) // shortcut: eval BLOCK, whose failure stage 2 follows
	case "listop ::= LSTOP indirob listexpr", "listop ::= FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE":
		name, block, args := l.text(k[0]), k[len(k)/2], k[len(k)-1]
		if len(k) == 5 {
			args = k[3]
			if at := block.Span().End; name == "sort" && wordly(l.text(block)) && at < len(l.src) && l.src[at] == '(' {
				// sort(f(1), 2) sorts what f gives. The chart reads f as the comparison: this works round issue 30c2ba1c.
				all := split(down(args, false))
				x := l.call(n, l.exprs(all[0]), ListContext, l.text(block))
				return l.sorted(n, append([]Operand{x}, l.each2(all[1:])...), ctx)
			}
		}
		return l.withBlock(n, name, block, args, ctx)
	case "listop ::= LSTOPSUB startanonsub block optlistexpr", "listop ::= BLKLSTOP block listexpr":
		// shortcut: the block is a sub that the call may run; stage 2 follows it
		x := l.exprs(k[len(k)-1])
		l.notDoneNode(k[len(k)-2], true, VoidContext)
		return l.call(n, x, ctx, l.text(k[0]))
	case "term ::= NOAMP optlistexpr", "term ::= UNIOPSUB term", "term ::= UNIOPSUB":
		var args []Operand
		if len(k) == 2 {
			args = l.exprs(k[1])
		}
		return l.call(n, args, ctx, l.text(k[0]))
	case "term ::= amper", "amper ::= PERLY_AMPERSAND indirob", "amper ::= PRIVATEREF", "term ::= amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE",
		"term ::= amper PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", "term ::= term ARROW PERLY_AMPERSAND":
		if rl == "term ::= amper PERLY_PAREN_OPEN PERLY_PAREN_CLOSE" {
			if x, ok := l.constantSub(l.text(k[0])); ok {
				return x
			}
		}
		var args []Operand
		if strings.HasPrefix(rl, "term ::= amper PERLY") {
			l.callee(k[0])
			if len(k) == 4 {
				args = l.exprs(k[2])
			}
		} else {
			l.callee(n)
		}
		return l.call(n, args, ctx, strings.TrimPrefix(l.text(k[0]), "&"))
	case "listop ::= term ARROW methodname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= term ARROW methodname",
		"listop ::= term ARROW PERLY_AMPERSAND subname PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= term ARROW PERLY_AMPERSAND subname":
		args := []Operand{l.invocant(k[0])}
		method := k[2]
		if is(method, "methodname ::= scalar") {
			l.expr(method, ScalarContext)
		}
		if k[len(k)-1].Symbol() == "PERLY_PAREN_CLOSE" {
			args = append(args, l.exprs(k[len(k)-2])...)
		}
		return l.call(n, args, ctx, l.text(method))
	case "listop ::= METHCALL indirob PERLY_PAREN_OPEN optexpr PERLY_PAREN_CLOSE", "listop ::= METHCALL0 indirob optlistexpr":
		args := []Operand{l.invocant(k[1])}
		args = append(args, l.exprs(k[len(k)-1-len(k)/5])...)
		return l.call(n, args, ctx, l.text(k[0]))
	}
	switch n.Symbol() {
	case "subscripted":
		return l.subscript(n, k, ctx)
	case "anonymous":
		l.sub(n, false)
		return l.made(n, one(CodeRef))
	case "term":
		if len(k) == 4 && (k[0].Symbol() == "sliceme" || k[0].Symbol() == "kvslice") {
			return l.slice(n, k, ctx)
		}
	}
	return l.notDoneNode(n, false, ctx)
}

// invocant lowers what a method is called on: a bare word is a class.
func (l *lowerer) invocant(n node) Operand {
	if n = down(n, false); l.word(n) {
		return Operand{kind: literal, fixed: text(strings.TrimSuffix(l.text(n), "::"))}
	}
	return l.expr(n, ScalarContext)
}

// callee lowers the code that a call names in n, where it is not only a name.
func (l *lowerer) callee(n node) {
	n = down(n, false)
	if !is(n, "amper ::= PERLY_AMPERSAND indirob", "term ::= term ARROW PERLY_AMPERSAND") {
		return
	}
	i := 1
	if n.Children(0) == 3 {
		i = 0
	}
	if x := down(n.Child(0, i), false); x.Symbol() != "BAREWORD" && x.Symbol() != "indirob" && x.Symbol() != "PRIVATEREF" {
		l.expr(x, ScalarContext)
	}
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
	return result(l.emit(n, Op{Kind: opList, Context: ctx, Args: args, names: l.union(args)}))
}

// split is the parts of n between its commas.
func split(n node) []node {
	n = down(n, false)
	if n.Readings() == 0 && n.Symbol() != "" && !empty(n) {
		return []node{n}
	}
	if empty(n) {
		return nil
	}
	if is(n, "listexpr ::= listexpr PERLY_COMMA term", "listexpr ::= listexpr PERLY_COMMA") {
		out := split(n.Child(0, 0))
		if n.Children(0) == 3 {
			out = append(out, n.Child(0, 2))
		}
		return out
	}
	return []node{n}
}

// exprs lowers n, the parts of a list, each for as many values as it gives.
func (l *lowerer) exprs(n node) []Operand {
	var out []Operand
	for _, p := range split(down(n, true)) {
		out = append(out, l.expr(p, ListContext))
	}
	return out
}

// --- tests ---

// logical lowers `&&`, `||` and `//`, which give the left operand itself where they stop at it.
func (l *lowerer) logical(n node, name string, a, b node, ctx Context) Operand {
	stop, on, end := l.newBlock(), l.newBlock(), l.newBlock()
	if ctx == VoidContext && name != "//" {
		if name == "&&" {
			l.cond(a, on, stop)
		} else {
			l.cond(a, stop, on)
		}
		l.start(on)
		l.mayRun(func() { l.expr(b, ctx) })
		l.jump(stop)
		l.start(stop)
		return l.nothing(n, ScalarContext)
	}
	x := l.expr(a, ScalarContext)
	keep, stops := l.testOf(name)
	if x.kind == literal { // as in cond
		l.made(a, one(Void))
	}
	switch {
	case x.kind != literal:
		test := l.emit(a, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject})
		l.edge(stop, test, uint8(stops))
		l.edge(on, test, uint8(1-stops))
		l.stop()
	case name == "//" || x.fixed.truth() == (stops == 0):
		l.jump(stop)
	default:
		l.jump(on)
	}
	l.start(stop)
	left := l.arm(n, x, ScalarContext, keep[stops])
	l.jump(end)
	l.start(on)
	var right Operand
	l.mayRun(func() { right = l.arm(n, l.expr(b, ctx), ctx, everything) })
	l.jump(end)
	l.start(end)
	return l.choice(n, []Operand{left, right}, ctx)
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
	l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: truth, runs: runsObject}), on, stop)
	l.start(stop)
	left := l.arm(n, x, ScalarContext, truth[1])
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

// cond lowers n as a test and ends the block with it: it goes on in yes where n holds, and in no where it fails.
func (l *lowerer) cond(n node, yes, no blockID) {
	n = down(n, true)
	if n.Readings() == 1 {
		k := kids(n, 0)
		switch rule(n, 0) {
		case "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr":
			if l.text(k[0]) == "not" && l.isSub("not") {
				break
			}
			l.cond(k[1], no, yes)
			return
		case "expr ::= expr ANDOP expr", "termbinop ::= term ANDAND term":
			on := l.newBlock()
			l.cond(k[0], on, no)
			l.start(on)
			l.mayRun(func() { l.cond(k[2], yes, no) })
			return
		case "expr ::= expr OROP expr", "termbinop ::= term OROR term":
			if op := l.text(k[1]); op == "xor" || op == "^^" {
				break
			}
			on := l.newBlock()
			l.cond(k[0], yes, on)
			l.start(on)
			l.mayRun(func() { l.cond(k[2], yes, no) })
			return
		case "termbinop ::= term ASSIGNOP term":
			if l.text(k[1]) == "=" && l.plural(k[0]) { // how many values there were
				list, _ := l.assignList(n, k[0], k[2])
				l.branch(l.emit(n, Op{Kind: opTurns, Args: []Operand{list}, Index: 1}), yes, no)
				return
			}
		}
		if x, keep, ok := l.proof(n); ok {
			l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: keep, runs: runsObject}), yes, no)
			return
		}
	}
	x := l.expr(n, ScalarContext)
	if x.kind == literal { // perl leaves the other way out of the program
		if !x.fixed.truth() {
			yes = no
		}
		l.made(n, one(Void)) // a statement is known by its first operation, which has to be on the way that is taken
		l.jump(yes)
		return
	}
	l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: truth, runs: runsObject}), yes, no)
}

// proof is the operand that test n is about and what it proves of it, for `defined`, `ref` and the like. A sub of the
// program that only wraps one proves nothing.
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
			if s := inner.Symbol(); s == "amper" || s == "ary" || s == "hsh" {
				return Operand{}, keep, false
			}
		}
		return l.expr(arg, ScalarContext), keep, true
	}
	if is(n, "termrelop ::= term NCRELOP term") && !l.subs["isa"] { // `isa`
		x := l.expr(n, ScalarContext)
		return l.ops[x.op].Args[0], [2]Members{Blessed, everything}, true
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
		if !ok || name != "ref" && name != "reftype" || !constantString(l.text(other)) {
			continue
		}
		kind := quoted(l.text(other)).body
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
	if len(split(arg)) != 1 {
		return "", keep, node{}, false
	}
	name = strings.TrimPrefix(l.text(k[0]), "CORE::")
	switch name {
	case "defined":
		return name, isDefined, arg, true
	case "ref":
		return name, isRef, arg, !l.isSub(l.text(k[0]))
	}
	keep, ok = map[string][2]Members{"object": isObject, "ref": {Ref, everything}, "bool": isBoolean}[l.guard(name)]
	return name[strings.LastIndex(name, ":")+1:], keep, arg, ok
}

// guard is what the module that sub name comes from declares that a true result proves of its argument: "object", "ref"
// or "bool". It is "" where the name may be another sub's.
func (l *lowerer) guard(name string) string {
	if at := strings.LastIndex(name, "::"); at >= 0 {
		if l.subs[name] {
			return ""
		}
		return l.guards(name[:at])[name[at+2:]]
	}
	if l.subs[name] || l.wanted[name] || l.unnamed {
		return ""
	}
	kind := ""
	for _, d := range l.loaded.Decls {
		if d.Name != name {
			continue
		}
		if k := l.guards(d.Module)[name]; k == "" || kind != "" && k != kind {
			return ""
		} else {
			kind = k
		}
	}
	return kind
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
func (l *lowerer) whileCond(n node, yes, no blockID) {
	n = down(n, true)
	read := n
	assigns := is(n, "termbinop ::= term ASSIGNOP term") && l.text(n.Child(0, 1)) == "=" && !l.plural(n.Child(0, 0))
	if assigns {
		read = n.Child(0, 2)
	}
	if !l.reads(read) {
		l.cond(n, yes, no)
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

func (l *lowerer) assign(n, to node, op string, from node, ctx Context) Operand {
	if is(down(to, false), "term ::= REFGEN term") || strings.HasPrefix(l.text(to), "my \\") { // another name for what is there
		return l.notDoneNode(n, false, ctx)
	}
	switch op {
	case "=":
		if l.plural(to) {
			_, targets := l.assignList(n, to, from)
			if ctx == ListContext {
				return l.listOf(n, targets, ctx)
			}
			return l.made(n, one(Int))
		}
		return l.assignScalar(n, to, from)
	case "||=", "&&=", "//=":
		name := strings.TrimSuffix(op, "=")
		x := l.expr(to, ScalarContext)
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
			l.write(n, x, l.unknown(n, ScalarContext))
		}
		return l.made(n, one(Scalar))
	}
	x := l.expr(to, ScalarContext)
	y := l.expr(from, ScalarContext)
	l.write(n, x, l.operator(n, strings.TrimSuffix(op, "="), x, y))
	return x
}

// assignScalar lowers `to = from`: the value comes first and then the place.
func (l *lowerer) assignScalar(n, to, from node) Operand {
	if d := down(to, false); d.Readings() == 1 && d.Symbol() == "myattrterm" && l.text(d.Child(0, 0)) == "state" {
		return l.state(n, d, from)
	}
	x := l.expr(from, ScalarContext)
	l.assigned = true
	target := l.expr(to, ScalarContext)
	l.assigned = false
	l.write(n, target, x)
	return target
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
	start := len(l.ops)
	items := l.exprs(from)
	l.assigned = true
	parts, targets := l.targets(to), []Operand{}
	for _, p := range parts {
		if u := down(p, false); l.text(u) == "undef" {
			targets = append(targets, Operand{kind: literal, fixed: text("")})
			continue
		}
		targets = append(targets, l.expr(p, ListContext))
	}
	l.assigned = false
	all := result(l.emit(n, Op{Kind: opList, Context: ListContext, Args: items}))
	named := l.union(slices.DeleteFunc(slices.Clone(items), func(o Operand) bool { // perl copies `$x`, and not what `$x = 1` hands on
		return o.kind == variable && !slices.ContainsFunc(l.ops[start:], func(op Op) bool { return slices.Contains(op.writes, o.v) })
	}))
	values := make([]Operand, 0, len(targets))
	single := len(targets)
	for i, p := range parts {
		if l.plural(p) && single == len(targets) {
			single = i
		}
		if i >= single {
			values = append(values, all) // an array takes the rest
			continue
		}
		values = append(values, result(l.emit(n, Op{Kind: opTake, Args: []Operand{all}, Index: i, names: named})))
	}
	for i, t := range targets {
		if i > single && t.kind == variable { // nothing is left for it
			values[i] = l.made(n, one(Undef))
		}
		l.write(n, t, values[i])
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
			return split(down(t.Child(0, 1), true))
		}
	}
	return split(n)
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
			parts = split(down(t.Child(0, 1), true))
		}
	}
	for _, p := range parts {
		text, at := l.text(p), l.at+p.Span().Start
		if text == "undef" {
			continue
		}
		v := varID(none)
		if how == "our" {
			l.bring(text, none)
		} else {
			v = l.declare(text, at)
		}
		if v == none {
			out = append(out, l.expr(p, ctx))
			continue
		}
		if !assigned && how == "state" {
			l.Program.vars[v].state = true
		}
		if !assigned || l.perhaps { // code that runs later sees the undef too, where nothing was assigned
			made := l.ops[l.emit(p, Op{Kind: opDeclare, Type: one(Undef), writes: []varID{v}, sure: true})]
			if l.perhaps && l.leftOut(l.cur, map[blockID]bool{}) {
				made.sure = false
				l.skipped = append(l.skipped, made)
			}
		}
		out = append(out, Operand{kind: variable, v: v})
	}
	return l.listOf(n, out, ctx)
}

// local lowers `local x`: what a package variable or an element had is there again after the scope. shortcut: as a place
// has no versions yet, all of it may have any value; stage 2 follows the ways out.
func (l *lowerer) local(n, what node, ctx Context) Operand {
	l.assigned = false
	x := l.expr(what, ctx)
	s := l.operand(x)
	l.input = l.input || !l.quiet && inputs.MatchString(l.text(what))
	l.emit(n, Op{Kind: opNotDone, Context: ctx, writes: s.vars, lends: s.vars, runs: runsAny})
	return x
}

// reference lowers `\x`, which lends x to whoever gets the reference. Of what stands in parentheses it is one to each
// part, and of an array alone there one to each of its values.
func (l *lowerer) reference(n, what node, ctx Context) Operand {
	inner := down(what, false)
	parts, several := []node{inner}, false
	switch {
	case is(inner, "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE"):
		parts = split(down(inner, true))
		several = len(parts) != 1 || l.plural(parts[0])
	case inner.Readings() == 1 && inner.Symbol() == "myattrterm":
		if t := down(inner.Child(0, 1), false); is(t, "myterm ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
			parts, several = split(down(t.Child(0, 1), true)), true
			l.expr(inner, ListContext)
		}
	}
	var each []Type
	some := several
	for _, p := range parts {
		x := l.referenceTo(n, p)
		inParens := p.Readings() == 1 && down(p, false) != down(p, true)
		if several && l.plural(p) && x.list == nil && (len(parts) == 1 || inParens) {
			x = anyOf(value{ScalarRef})
			if inParens { // `\( ( @a ), $x )`: what is in them may be a list of anything
				x = anyOf(value{anyRef})
			}
		}
		some = some || x.list != nil
		each = append(each, x)
	}
	if some && ctx == ListContext {
		return l.made(n, inARow(each...))
	}
	last := inARow(each...).values().last()
	return l.made(n, one(last.Members&^Undef)) // of nothing it is one to an undef
}

// anyRef is what `\x` gives where x is not known: a reference to whatever it is.
const anyRef = ScalarRef | ArrayRef | HashRef | CodeRef

// referenceTo lowers x, which `\x` lends, and gives the references: one where x is a place or a value, and else one to each
// thing in the list that x gives.
func (l *lowerer) referenceTo(n, x node) Type {
	x = down(x, true)
	what := x
	for is(what, "myattrterm ::= KW_MY myterm", "myattrterm ::= KW_MY myterm attrlist", "term ::= KW_LOCAL term") {
		what = down(what.Child(0, 1), false)
	}
	kind, ctx := anyRef, ListContext
	switch symbol := what.Symbol(); {
	case symbol == "PERLY_SNAIL", symbol == "ary", is(what, "term ::= term ARROW CAST_SNAIL"):
		kind, ctx = ArrayRef, VoidContext
	case symbol == "PERLY_PERCENT_SIGN", symbol == "hsh", is(what, "term ::= term ARROW CAST_PERCENT_SIGN"):
		kind, ctx = HashRef, VoidContext
	case symbol == "amper", is(what, "term ::= term ARROW PERLY_AMPERSAND"):
		l.callee(x)
		return one(CodeRef)
	case symbol == "PERLY_STAR", symbol == "star", symbol == "gelem", strings.HasSuffix(l.text(what), "->**"):
		kind, ctx = GlobRef, VoidContext
	case l.single(what):
		kind, ctx = ScalarRef, ScalarContext
	}
	l.lend(n, l.expr(x, ctx))
	if ctx == ListContext {
		return anyOf(value{kind})
	}
	return one(kind)
}

// single is whether n is known to give one scalar in a list too.
func (l *lowerer) single(n node) bool {
	n = down(n, false)
	if n.Readings() == 1 && n.Children(0) == 1 {
		n = n.Child(0, 0)
	}
	switch n.Symbol() {
	case "PERLY_DOLLAR", "scalar", "subscripted", "anonymous", "arylen", "DOLSHARP", "termunop", "eqopchain", "relopchain", "termrelop":
		return true
	case "THING", "FUNC":
		s := l.text(n)
		return constantString(s) || strings.HasPrefix(s, "<<") && s != "<<>>" || s[0] == '"' || strings.HasPrefix(s, "qq") && quoteLike(s) ||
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

// lend notes that other code may have a name for what xs stand for.
func (l *lowerer) lend(n node, xs ...Operand) {
	if s := l.union(xs); len(s.vars) > 0 {
		l.emit(n, Op{Kind: opMade, lends: s.vars, Type: one(Void)})
	}
	l.lendInput(xs)
}

func (l *lowerer) lendInput(xs []Operand) { l.input = l.input || !l.quiet && l.overInput(xs) }

// --- elements ---

func (l *lowerer) subscript(n node, k []node, ctx Context) Operand {
	open := k[len(k)-3]
	if open.Symbol() == "PERLY_PAREN_CLOSE" || k[len(k)-1].Symbol() == "PERLY_PAREN_CLOSE" { // CODE->(...)
		x := l.expr(k[0], ScalarContext)
		var args []Operand
		if p := k[len(k)-2]; p.Symbol() == "expr" {
			args = l.exprs(p)
		}
		return l.call(n, append([]Operand{x}, args...)[1:], ctx, "")
	}
	key := k[len(k)-2]
	if s := k[0].Symbol(); s == "PERLY_PAREN_OPEN" || s == "QWLIST" { // a slice of a list
		var items []Operand
		if s == "QWLIST" {
			items = []Operand{l.leaf(k[0], ListContext)}
		} else if k[1].Symbol() == "expr" {
			items = l.exprs(k[1])
		}
		x := l.listOf(n, items, ListContext)
		i := l.exprs(key)
		if len(i) == 1 && i[0].kind == literal {
			if at, ok := i[0].fixed.numeric(); ok && at >= 0 && at < 1<<20 && ctx != ListContext {
				return result(l.emit(n, Op{Kind: opTake, Args: []Operand{x}, Index: int(at), names: l.operand(x)}))
			}
		}
		return result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Context: ctx, Args: []Operand{x}, names: l.operand(x)}))
	}
	kind, sigil := ArrayRef, "@"
	if open.Symbol() == "PERLY_BRACE_OPEN" {
		kind, sigil = HashRef, "%"
	}
	base := down(k[0], false)
	if k[0].Symbol() == "scalar" && len(k) == 4 && (base.Symbol() == "PERLY_DOLLAR" || is(base, "scalar ::= PERLY_DOLLAR")) {
		container := sigil + plainName(l.text(base))[1:]
		return l.place(n, l.container(container), []Operand{l.key(key)}, ScalarContext, container == "@_")
	}
	var x Operand
	switch {
	case k[0].Symbol() == "scalar" && len(k) == 4: // $$r[0] is $r->[0]
		x = l.expr(base.Child(0, 1), ScalarContext)
	default:
		x = l.expr(k[0], ScalarContext)
	}
	l.opened(n, x, kind, true)
	return l.place(n, "->", []Operand{x, l.key(key)}, ScalarContext, true)
}

// key lowers what stands in the brackets of an element.
func (l *lowerer) key(n node) Operand {
	n = down(n, false)
	if n.Symbol() == "BAREWORD" || is(n, "term ::= BAREWORD") || n.Readings() > 1 && aWord.MatchString(l.text(n)) {
		return Operand{kind: literal, fixed: text(l.text(n))}
	}
	return l.expr(n, ScalarContext)
}

func (l *lowerer) slice(n node, k []node, ctx Context) Operand {
	name, alias := "->", true
	if of := down(k[0], false); is(of, "sliceme ::= term ARROW PERLY_SNAIL", "kvslice ::= term ARROW PERLY_PERCENT_SIGN") {
		x := l.expr(of.Child(0, 0), ScalarContext)
		kind := ArrayRef
		if k[1].Symbol() == "PERLY_BRACE_OPEN" {
			kind = HashRef
		}
		l.opened(n, x, kind, false)
	} else if of.Readings() == 1 && of.Children(0) == 2 { // @$r{...}
		l.opened(n, l.expr(of.Child(0, 1), ScalarContext), ArrayRef|HashRef, false)
	} else {
		name = l.container(l.text(of))
		alias = l.text(of) == "@_"
	}
	l.exprs(k[2])
	x := l.place(n, name, nil, ListContext, alias)
	if ctx == ListContext {
		return x
	}
	return result(l.emit(n, Op{Kind: opBuiltin, Name: "[]", Args: []Operand{x}, names: l.operand(x)}))
}

// --- calls ---

// call lowers a call of a sub that is not followed yet: it may keep each argument and write it, now or later.
func (l *lowerer) call(n node, args []Operand, ctx Context, name string) Operand {
	op := Op{Kind: opCall, Name: name, Args: args, Context: ctx, runs: runsAny, lends: l.union(args).vars, names: stands{other: true}}
	l.lendInput(args)
	if !l.quiet && len(args) > 0 && !l.subs[name] { // it may bless what it is given
		l.reblesses = l.reblesses || slices.ContainsFunc(args, func(o Operand) bool { return o.kind != literal })
	}
	id := l.emit(n, op)
	l.anyJump()
	return result(id)
}

// withBlock lowers a builtin with a block or a handle before its list.
func (l *lowerer) withBlock(n node, name string, block, args node, ctx Context) Operand {
	b := down(block, false)
	isBlock := b.Readings() == 1 && b.Symbol() == "block"
	switch {
	case isBlock && (name == "map" || name == "grep"):
		return l.each(n, name, l.exprs(args), func() Operand { return l.block(b, listIf(name == "map"), true) }, ctx)
	case name == "sort":
		x := l.exprs(args)
		// shortcut: $a and $b stand for the values in it, so they may all be written; stage 2 follows it
		if isBlock {
			l.notDoneNode(b, true, VoidContext)
		}
		return l.sorted(n, x, ctx)
	case isBlock:
		l.block(b, ScalarContext, true)
	case b.Symbol() != "BAREWORD" && !is(b, "indirob ::= BAREWORD"):
		l.expr(b, ScalarContext)
	}
	x := l.function(n, name, split(down(args, true)), ctx)
	if h := l.text(b); h != "STDOUT" && h != "STDERR" || l.redirects {
		l.printed(n)
	}
	return x
}

// sorted is what `sort` gives of x, where it may run code of the program.
func (l *lowerer) sorted(n node, x []Operand, ctx Context) Operand {
	over := l.union(x)
	if l.sorts { // a comparison may write the values themselves
		x = append(slices.Clip(x), l.unknown(n, ListContext))
	}
	id := l.emit(n, Op{Kind: opBuiltin, Name: "sort", Context: ctx, Args: x, Type: builtinDeclared("sort", ctx, types.List), runs: runsAny, names: over, lends: over.vars})
	l.anyJump()
	return result(id)
}

// givenToIsa is what `x isa C` hands to an `isa` of the program, which may write it.
func (l *lowerer) givenToIsa(x Operand) []varID {
	if l.subs["isa"] {
		return l.operand(x).vars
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

// each lowers map and grep: a loop over the list, whose turns give the result. It is none that a jump leaves.
func (l *lowerer) each(n node, name string, items []Operand, turn func() Operand, ctx Context) Operand {
	var x Operand
	around := l.loop
	l.foreach(n, "", []loopName{{text: "$_", at: l.at + n.Span().Start}}, items, func() {
		l.loop = around
		x = l.arm(n, turn(), listIf(name == "map"), everything)
	}, func() {})
	op := Op{Kind: opBuiltin, Name: name, Context: ctx, Args: []Operand{x}}
	if name == "grep" { // the values themselves
		op.Args, op.names = items, l.union(items)
	}
	return result(l.emit(n, op))
}

// function lowers a call of builtin name.
func (l *lowerer) function(n node, name string, args []node, ctx Context) Operand {
	if name = strings.TrimPrefix(name, "CORE::GLOBAL::"); l.isSub(name) {
		return l.call(n, l.each2(args), ctx, "")
	}
	name = strings.TrimPrefix(name, "CORE::")
	if len(name) == 2 && name[0] == '-' { // a test of a file
		x := l.topicOr(n, args, 0)
		return result(l.emit(n, Op{Kind: opBuiltin, Name: name, Args: []Operand{x}, Type: one(Scalar &^ Ref), runs: runsObject}))
	}
	switch name {
	case "return", "die", "exit":
		var all []Operand
		for _, a := range args {
			all = append(all, l.expr(a, ListContext))
		}
		l.lendInput(all)
		l.emit(n, Op{Kind: opBuiltin, Name: name, Args: all, runs: runsAny, lends: l.lentBy(name, all)})
		l.leave()
		return l.never(n)
	case "scalar":
		if len(args) == 1 {
			return l.expr(args[0], ScalarContext)
		}
	case "undef":
		if len(args) == 1 {
			undefined := l.made(n, one(Undef))
			if !strings.HasPrefix(l.text(args[0]), "&") {
				x := l.expr(args[0], VoidContext)
				l.write(n, x, undefined)
				undefined = result(l.emit(n, Op{Kind: opMade, Type: one(Undef), names: l.operand(x)}))
			}
			l.emit(n, Op{Kind: opNotDone, runs: runsPlace}) // what it had may have been the last of an object
			return undefined
		}
		return l.made(n, one(Undef))
	case "defined":
		if len(args) == 1 && strings.HasPrefix(l.text(args[0]), "&") {
			l.callee(args[0])
			return l.made(n, one(Boolean))
		}
	case "map", "grep":
		if len(args) > 1 {
			return l.each(n, name, l.each2(args[1:]), func() Operand { return l.expr(args[0], listIf(name == "map")) }, ctx)
		}
	case "eval":
		return l.evalString(n, ctx, l.topicOr(n, args, 0))
	case "tie", "untie", "do", "require", "dump":
		all := l.each2(args)
		for _, v := range l.union(all).vars {
			l.Program.vars[v].any = l.Program.vars[v].any || !l.quiet
		}
		return l.call(n, all, ctx, name)
	case "shift", "pop":
		if len(args) == 0 && l.body == 0 { // of @ARGV
			return l.place(n, input, nil, ScalarContext, false)
		}
		if len(args) == 1 {
			l.contained(args[0])
		}
		return l.place(n, "@_", nil, ScalarContext, true)
	case "chop", "chomp":
		var targets []Operand
		if len(args) == 0 {
			targets = []Operand{l.topic(n)}
		}
		for _, a := range args {
			targets = append(targets, l.targetsOf(a)...)
		}
		for _, t := range targets {
			l.writeText(n, t, false)
		}
		if name == "chop" { // of an empty list. shortcut: as with substr, in builtin
			return l.made(n, one(Str|Undef))
		}
		return l.made(n, builtinDeclared(name, ctx, types.List))
	}
	x := l.declaredBuiltin(n, name, args, ctx)
	if l.redirects && (name == "print" || name == "printf" || name == "say") {
		l.printed(n)
	}
	return x
}

// lentBy is the variables that `name` hands on by reference: die gives its handler what it is given.
func (l *lowerer) lentBy(name string, args []Operand) []varID {
	if name == "die" {
		return l.union(args).vars
	}
	return nil
}

func (l *lowerer) each2(args []node) []Operand {
	var out []Operand
	for _, a := range args {
		out = append(out, l.expr(a, ListContext))
	}
	return out
}

func (l *lowerer) targetsOf(n node) []Operand {
	n = down(n, false)
	if l.plural(n) && is(down(n, false), "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE") {
		return l.exprs(n)
	}
	return []Operand{l.expr(n, listIf(l.plural(n)))}
}

// writeText writes a string to t, or to be sure only where surely says so.
func (l *lowerer) writeText(n node, t Operand, surely bool) {
	l.write(n, t, l.made(n, one(Str)))
	if last := &l.ops[len(l.ops)-1]; last.Kind == opWrite && !surely {
		last.sure = false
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
func (l *lowerer) contained(n node) {
	n = down(n, true)
	if is(n, "ary ::= CAST_SNAIL indirob", "hsh ::= CAST_PERCENT_SIGN indirob", "term ::= term ARROW CAST_SNAIL", "term ::= term ARROW CAST_PERCENT_SIGN") {
		k := kids(n, 0)
		x, sigil := k[0], k[len(k)-1]
		if len(k) == 2 {
			x, sigil = k[1], k[0]
		}
		kind := ArrayRef
		if strings.HasPrefix(l.text(sigil), "%") {
			kind = HashRef
		}
		l.opened(n, l.expr(x, ScalarContext), kind, true)
		return
	}
	x := l.expr(n, ListContext)
	l.lendInput([]Operand{x})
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
	var picked []Operand // by argument, one for each
	for i, a := range args {
		p, ok := param(i)
		var x Operand
		switch {
		case ok && p.Alias && (p.Sigil == '@' || p.Sigil == '%'):
			l.contained(a)
			x = l.made(n, one(Int))
		case ok && p.Sigil == '*' && (l.word(a) || strings.HasPrefix(l.text(a), "*")):
			x = l.made(n, one(Glob))
		case ok && (p.Sigil == '@' || p.Sigil == '%') || !ok && len(sigs) == 0:
			x = l.expr(a, ListContext)
		default:
			x = l.expr(a, ScalarContext)
		}
		picked = append(picked, x)
	}
	op.Args = picked
	if l.tying && (sig.Invocant != nil || slices.ContainsFunc(sig.Params, func(p types.Param) bool { return p.Sigil == '*' })) {
		op.Type = notKnown(nil, 0, &op) // the handle may be tied, and this a call of its class
	}
	if len(args) == 0 && len(sig.Params) > 0 && strings.Contains(sig.Params[0].Default, "$_") {
		op.Args = []Operand{l.topic(n)}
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
	case "reverse", "sort":
		op.names = l.union(op.Args)
	case "splice", "values", "each", "delete": // what an array holds may be another name, as in @_
		op.names = stands{other: true}
	case "write": // a format
		op.runs = runsAny
	case "split":
		if l.evalled {
			l.evalString(n, VoidContext)
		}
	}
	id := l.emit(n, op)
	for _, i := range core.Writes[name] {
		if i >= len(picked) || sig.Params[i].Sigil == '*' {
			if i < len(picked) { // a handle is made in an undef
				l.opened(n, picked[i], GlobRef, true)
			}
			continue
		}
		if l.tying { // a tied handle's class writes it
			l.write(n, picked[i], l.unknown(n, ScalarContext))
			continue
		}
		l.writeText(n, picked[i], false)
	}
	if name == "formline" { // a field with a `^` takes what it prints off its variable
		for _, x := range picked[min(1, len(picked)):] {
			l.writeText(n, x, false)
		}
	}
	if name == "bless" && len(op.Args) > 0 {
		if s := l.operand(op.Args[0]); len(s.vars) > 0 {
			l.write(n, op.Args[0], result(id))
		}
	}
	return result(id)
}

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
