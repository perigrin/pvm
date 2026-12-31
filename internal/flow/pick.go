// ABOUTME: Lowering of places: which variable a name is, which array or hash an element is in, and the path that names
// ABOUTME: it, so that the loop can say what it has there and not only what it ever has.

package flow

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func (l *lowerer) newCell(c cell) varID {
	c.argsOf = none
	l.Program.vars = append(l.Program.vars, c)
	return varID(len(l.Program.vars) - 1)
}

// site is a place that an operation makes.
func (l *lowerer) site(sigil byte) varID { return l.newCell(cell{sigil: sigil, body: none}) }

// keyOf is the key that text is, the same for each time it is written.
func (l *lowerer) keyOf(text string) keyID {
	k, ok := l.keys[text]
	if !ok {
		k = keyID(len(l.keys) + 1)
		l.keys[text] = k
	}
	return k
}

func (l *lowerer) pathOf(p path) varID {
	v, ok := l.paths[p]
	if !ok {
		sigil := byte('$')
		if p.kind == '@' {
			sigil = '@'
		}
		v = l.newCell(cell{name: l.Program.vars[p.base].name + string(p.kind), sigil: sigil, body: l.Program.vars[p.base].body, path: p})
		l.paths[p] = v
	}
	return v
}

// pick emits the pick of a place as Op.elem says: in the array or hash in, or where in is 0 in what base leads to, under
// key, if there is one.
func (l *lowerer) pick(n node, elem byte, in varID, base Operand, key *Operand, ctx Context) Operand {
	op := Op{Kind: opPlace, Name: string(elem), Context: ctx, elem: elem, in: in, key: allKeys, index: noIndex}
	if l.overloads || len(l.unread) > 0 {
		op.runs = runsObject
	}
	from := in
	if in == 0 {
		op.Args = []Operand{base}
		from = l.cellOf(base)
	}
	where := path{base: from, key: allKeys, kind: elem}
	named := true
	if elem == '[' || elem == '{' {
		op.key, where.key, named = anyKey, anyKey, false
		if key != nil {
			op.Args = append(op.Args, *key)
			switch {
			case key.kind == variable:
				where.by, named = key.v, true
			case key.kind == literal && elem == '{' && !key.fixed.prints():
			case key.kind == literal && elem == '{':
				op.key, named = l.keyOf(key.fixed.text), true
			case key.kind == literal:
				if i, ok := key.fixed.numeric(); ok && i > -1<<20 && i < 1<<20 {
					if op.index = int(i); op.index >= 0 {
						op.key, named = l.keyOf("#"+strconv.Itoa(op.index)), true
					}
				}
			}
			where.key = op.key
		}
	}
	if from != 0 {
		if elem == '[' {
			if op.list = in; in == 0 {
				op.list = l.pathOf(path{base: from, key: allKeys, kind: '@'})
			}
		}
		switch {
		case elem == '%' || !named:
		case l.Program.vars[from].name == "%ENV": // it makes a string of what is written there
		case elem == '@' && in != 0:
			op.cell = in
		default:
			op.cell = l.pathOf(where)
		}
	}
	op.names = stands{refs: []OpID{OpID(len(l.ops))}}
	return result(l.emit(n, op))
}

// again picks the array or hash x once more: the values of one that was written are those it has from then on.
func (l *lowerer) again(n node, x Operand) Operand {
	if x.kind != resultOf || l.ops[x.op].Kind != opPlace || l.ops[x.op].elem != '@' && l.ops[x.op].elem != '%' {
		return x
	}
	p := l.ops[x.op]
	return result(l.emit(n, Op{Kind: opPlace, Name: p.Name, Args: p.Args, Context: p.Context, elem: p.elem, in: p.in, key: p.key, index: p.index, runs: p.runs, cell: p.cell, list: p.list, names: stands{refs: []OpID{OpID(len(l.ops))}}}))
}

// unknownPlace is a place that is not followed: any that outside code can reach.
func (l *lowerer) unknownPlace(n node, args []Operand, ctx Context) Operand {
	return result(l.emit(n, Op{Kind: opPlace, Args: args, Context: ctx, runs: runsObject, names: stands{other: true}}))
}

var (
	followed = regexp.MustCompile(`^[\pL_][\pL\pM\pN_]*(?:::[\pL\pM\pN_]+)*$`)
	sortName = regexp.MustCompile(`(?:^|::)[ab]$`)
	special  = regexp.MustCompile(`(?:^|::)(?:_|ENV|ARGV|ARGVOUT|INC|STDIN|STDOUT|STDERR|EXPORT\w*|VERSION|AUTOLOAD|SIG|DATA)$`)
)

// global is the package variable that text, with its sigil, names here, or 0 where it is one that is not followed. ours
// is whether an `our` declares it.
func (l *lowerer) global(text string, ours bool) varID {
	sigil, name := text[0], strings.TrimPrefix(text[1:], "main::")
	name = strings.TrimPrefix(name, "::")
	name = strings.TrimPrefix(name, "main::")
	if short := name; (sigil == '@' || sigil == '%') && (short == "ARGV" || short == "ENV") {
		v, ok := l.globals[text[:1]+short]
		if !ok {
			v = l.newCell(cell{name: text[:1] + short, sigil: sigil, body: none, global: true, input: true})
			l.globals[text[:1]+short] = v
		}
		return v
	}
	if sigil == '%' && name == "SIG" {
		return l.handlers
	}
	l.globs = l.globs || strings.HasSuffix(text, "::") && !l.quiet // the names of a package, each with its glob
	if !followed.MatchString(name) || special.MatchString(name) || sigil == '$' && sortName.MatchString(name) {
		return 0
	}
	above := sigil == '@' && (name == "ISA" || strings.HasSuffix(name, "::ISA"))
	if i := strings.LastIndex(name, "::"); i >= 0 {
		if !l.packages[name[:i]] && !above { // of a module, which writes it as it likes
			return 0
		}
	} else if text[1:] == name {
		if !ours && l.exports && !above { // a module may have put it here
			return 0
		}
		if l.pkg != "main" {
			name = l.pkg + "::" + name
		}
	}
	name = text[:1] + name
	v, ok := l.globals[name]
	if !ok {
		v = l.newCell(cell{name: name, sigil: sigil, body: none, global: true, above: above})
		l.globals[name] = v
		if above {
			in, _ := strings.CutSuffix(strings.TrimSuffix(name[1:], "ISA"), "::")
			l.class(in).isa = v
			// a module gives its own what it likes, and one that is loaded may be the file's package too
			l.Program.vars[v].any = in != "" && !l.packages[in] || slices.Contains(l.loaded.Loaded, in)
		}
	}
	return v
}

// holder is the array or hash that text, with its sigil, names here, or 0 where it is not followed.
func (l *lowerer) holder(text string) varID {
	if text == "@_" {
		return l.args()
	}
	if v, ok := l.seek(text); ok {
		return max(v, 0)
	}
	return l.global(text, false)
}

// args is the @_ of the sub that is lowered, or 0 where nothing is known of it.
func (l *lowerer) args() varID {
	b := &l.bodies[l.body]
	if b.code != 0 && b.args == 0 {
		b.args = l.newCell(cell{name: "@_", sigil: '@', body: l.body})
		l.Program.vars[b.args].argsOf = l.body
	}
	return b.args
}

// codeNamed is the sub that name calls here.
func (l *lowerer) codeNamed(name string) varID {
	name = strings.TrimPrefix(plainName("&"+strings.TrimPrefix(name, "&")), "&")
	if v, ok := l.seek("&" + name); ok {
		return max(v, 0)
	}
	name = strings.ReplaceAll(name, "'", "::")
	if strings.HasPrefix(name, "::") {
		name = "main" + name
	}
	if !followed.MatchString(name) {
		return 0
	}
	if !strings.Contains(name, "::") {
		name = l.pkg + "::" + name
	}
	if in, ok := strings.CutPrefix(name, "main::"); ok && strings.Contains(in, "::") {
		name = in
	}
	return l.codeIn(name)
}

// codeIn is the sub whose full name that is.
func (l *lowerer) codeIn(full string) varID {
	v, ok := l.globals["&"+full]
	if !ok {
		v = l.newCell(cell{name: full, sigil: '&', body: none})
		l.globals["&"+full] = v
	}
	return v
}

// newKeys notes the constants among items, which may be keys.
func (l *lowerer) newKeys(items []Operand) {
	for _, o := range items {
		if o.kind == literal {
			l.keyOf(o.fixed.text)
		} else if o.kind == resultOf && l.ops[o.op].Kind == opList {
			l.newKeys(l.ops[o.op].Args)
		}
	}
}

// allOf is every value of an array or a hash that text names, as a place.
func (l *lowerer) allOf(n node, text string, ctx Context) Operand {
	if v := l.holder(text); v != 0 {
		return l.pick(n, text[0], v, Operand{}, nil, ctx)
	}
	return l.unknownPlace(n, nil, ctx)
}

// distrust lets the variables and the subs that names has, without sigil or package, be anything.
func (l *lowerer) distrust(names map[string]bool) {
	for v := range l.Program.vars {
		if x := &l.Program.vars[v]; x.name != "" && names[bareName(strings.TrimLeft(x.name, "$@%&"))] {
			x.any, x.unknown = x.any || x.sigil != '&', x.unknown || x.sigil == '&'
		}
	}
}

// lowered notes that a sub of that name has been lowered. One that is not lowered, as in a string or a gap, makes
// nobody sure of what the name calls.
func (l *lowerer) settleSubs() {
	count := map[string]int{}
	for _, name := range l.met {
		count[name]++
	}
	for name, v := range l.globals {
		x := &l.Program.vars[v]
		given := len(l.nicknames[v]) > 0 || l.maybeSubs[v] || x.empty && l.anyName != "" // under that name, and not only under one that is worked out
		if name[0] == '&' {
			for _, w := range l.anyName.all() {
				if w != v {
					l.nicknames[v] = append(l.nicknames[v], w)
				}
			}
		}
		if name[0] != '&' {
			many := l.globs || l.globbed[strings.TrimLeft(name[strings.LastIndex(name, ":")+1:], "$@%")]
			x.any, x.aliased = x.any || many, x.aliased || many // two names may be one variable
			continue
		}
		short := name[strings.LastIndex(name, ":")+1:]
		x.unknown = x.unknown || l.globs || len(x.codes) == 0 && (l.brings || !given) || l.said[short] > count[short]
		if a, ok := l.globals[name[:len(name)-len(short)]+"AUTOLOAD"]; ok && len(x.codes) == 0 && !x.imports && !l.brings && !l.globs && l.said[short] == 0 && v != a {
			l.nicknames[v] = append(l.nicknames[v], a) // that is called until a glob gives it one
			x.unknown = false
		}
	}
	for i := range l.ops {
		if op := &l.ops[i]; op.declares != nil && (l.globs || op.code != 0 && (len(l.Program.vars[op.code].codes) > 0 || len(l.nicknames[op.code]) > 0)) {
			op.declares, op.copied = nil, nil // it may be another sub's name by then
		}
		if op := &l.ops[i]; op.copied != nil {
			op.Args, op.lends = op.copied, l.lendsOf(l.union(op.copied))
		}
	}
	for more := true; more; {
		more = false
		for v, others := range l.nicknames {
			x := &l.Program.vars[v]
			for _, w := range others {
				y := &l.Program.vars[w]
				if !x.unknown && (y.unknown || y.proto) {
					x.unknown, more = true, true
				}
				for _, b := range y.codes {
					if !slices.Contains(x.codes, b) {
						x.codes, more = append(slices.Clip(x.codes), b), true
					}
				}
			}
		}
	}
}

// --- what a sub or an eval gives back ---

// tailContext is that of the last statement of a sub: its value is given back, in the context of the call.
const tailContext Context = 9

// back is where a return in an eval goes, with the value it gives there.
type back struct {
	ctx  Context
	asks Members // what `wantarray` says in it, with what it says of the sub where ctx is also that of the sub
	end  blockID
	arms []Operand
}

// giveBack has the sub around it give what lower says for each context that a call may have. once is whether that is the
// same for all.
func (l *lowerer) giveBack(n node, once bool, lower func(Context) Operand) {
	code := l.bodies[l.body].code
	emit := func(x Operand, ctx Context) {
		if l.lost {
			return
		}
		if code == 0 {
			l.emit(n, Op{Kind: opBuiltin, Name: "return", Args: []Operand{x}, loses: true})
			return
		}
		op := Op{Kind: opReturn, Args: []Operand{x}, Context: ctx, Index: int(l.body)}
		if l.overloads && x.kind == variable && !l.bodies[l.body].named { // the C code of a module that calls it, as that of List::Util, may make a truth of the variable itself
			op.lends, op.loses = []varID{x.v}, true
		}
		l.emit(n, op)
	}
	if once || l.quiet || l.twofold >= maxArms {
		x := lower(ListContext)
		if !once && !l.quiet { // a scalar may be wanted
			x = l.made(n, anyList)
		}
		emit(x, VoidContext)
		return
	}
	l.twofold++
	defer func() { l.twofold-- }()
	list, scalar, end := l.newBlock(), l.newBlock(), l.newBlock()
	if code == 0 {
		l.either(list, scalar)
	} else {
		l.branch(l.emit(n, Op{Kind: opTest, Args: []Operand{l.wantarray(n)}, Keep: [2]Members{True, False | Undef}}), list, scalar)
	}
	var arms [2]copied
	for i, ctx := range [2]Context{ListContext, ScalarContext} {
		b := [2]blockID{list, scalar}[i]
		l.start(b)
		arms[i] = copied{b, OpID(len(l.ops)), 0}
		emit(lower(ctx), ctx)
		arms[i].to = OpID(len(l.ops))
		l.jump(end)
	}
	l.copies = append(l.copies, arms)
	l.start(end)
}

// copied is the operations in and after block, up to the operation to.
type copied struct {
	block    blockID
	from, to OpID
}

// inOneContext is whether all are said of what a call does that wants a list, or of one that wants a value, where the
// caller of the sub is not known: `(undef) x 3` reads the undef only for one value.
func (r *run) inOneContext(all []finding) bool {
	return slices.ContainsFunc(r.copies, func(arms [2]copied) bool {
		var in [2]bool
		for i, a := range arms {
			if !r.reached(a.block) {
				return false
			}
			in[i] = slices.ContainsFunc(all, func(f finding) bool { return a.from <= f.at && f.at < a.to })
		}
		return in[0] != in[1] && !slices.ContainsFunc(all, func(f finding) bool { return f.at < arms[0].from || f.at >= arms[1].to })
	})
}

// wantarray is what `wantarray` says here.
func (l *lowerer) wantarray(n node) Operand {
	op := Op{Kind: opBuiltin, Name: "wantarray", Step: 1}
	if l.ret != nil {
		op.Type, op.Step = one(l.ret.asks), 0
		if l.ofCaller(l.ret.ctx) {
			op.Step = 1
		}
	}
	return result(l.emit(n, op))
}

// ofCaller is whether what is lowered in ctx may be in that of the call of the sub instead.
func (l *lowerer) ofCaller(ctx Context) bool {
	return l.twofold > 0 && (ctx != ListContext || l.twofold >= maxArms)
}

// wanted is what `wantarray` says in ctx.
func wanted(ctx Context) Members {
	switch ctx {
	case ListContext:
		return True
	case VoidContext:
		return Undef
	}
	return False
}

// inContext lowers args, what stands between the commas, as a list or as the last of them.
func (l *lowerer) inContext(n node, args []node, ctx Context) Operand {
	if ctx == ListContext {
		return l.listOf(n, l.each2(args), ctx)
	}
	if len(args) == 0 {
		return l.nothing(n, ctx)
	}
	for _, a := range args[:len(args)-1] {
		l.expr(a, VoidContext)
	}
	return l.expr(args[len(args)-1], ctx)
}

// sentBack is giveBack for code that leaves the sub, which gives its value wherever it stands.
func (l *lowerer) sentBack(n node, once bool, lower func(Context) Operand) {
	lost := l.lost
	l.lost = false
	l.giveBack(n, once, lower)
	l.lost = lost
}

// returns lowers `return args`.
func (l *lowerer) returns(n node, args []node) {
	given := func(ctx Context) Operand {
		x := l.inContext(n, args, ctx)
		l.gave(n, x)
		return x
	}
	if r := l.ret; r != nil {
		x := l.arm(n, given(r.ctx), r.ctx, everything)
		r.arms = append(r.arms, x)
		l.leaps++
		l.leaves(n)
		l.jump(r.end)
		l.start(l.newBlock())
		return
	}
	l.sentBack(n, len(args) == 0 || len(args) == 1 && l.single(args[0]), given)
	l.leaves(n)
	l.leave()
}

// caught starts code that something catches where it dies. What it gives starts what runs then, once that code has gone
// on elsewhere. how is "leaving" where that runs too as the code is left by a jump or a return.
func (l *lowerer) caught(n node, how string) func() {
	from, in, failed := l.cur, l.newBlock(), l.newBlock()
	l.jump(in)
	l.start(in)
	first := len(l.ops)
	return func() {
		l.blocks[failed].preds = []edge{{from: from, test: none}}
		l.start(failed)
		id := l.emit(n, Op{Kind: opFailed, Name: how, Index: first, Step: len(l.ops)})
		l.blocks[failed].preds[0].test = id // it is only there if something may die
	}
}

// dies notes a point where code is left that something may catch.
func (l *lowerer) dies(n node) { l.emit(n, Op{Kind: opBuiltin, Name: "die", Type: one(Void)}) }

// leaves notes a point where code is left by a return.
func (l *lowerer) leaves(n node) { l.emit(n, Op{Kind: opBuiltin, Name: "leave", Type: one(Void)}) }

// eval lowers a block that catches a die: then it gives nothing.
func (l *lowerer) eval(n, block node, ctx Context) Operand {
	end := l.newBlock()
	fails := l.caught(n, "")
	around := l.ret
	r := &back{ctx: ctx, end: end, asks: wanted(ctx)}
	l.ret = r
	x := l.arm(n, l.block(block, ctx, true), ctx, everything)
	l.jump(end)
	l.ret = around
	fails()
	y := l.arm(n, l.nothing(n, ctx), ctx, everything)
	l.jump(end)
	l.start(end)
	return l.choice(n, append(r.arms, x, y), ctx)
}

// try lowers `try`, `catch` and `finally`. A return in it leaves the sub.
func (l *lowerer) try(n node, k []node, ctx Context, value bool) {
	from := l.now()
	end := l.newBlock()
	fails := l.caught(n, "")
	l.block(k[1], ctx, value)
	l.jump(end)
	fails()
	l.putGroupsBack(n, from)
	scope := l.scope
	for _, c := range leaves(k[4]) {
		if c.Symbol() != "PERLY_DOLLAR" {
			continue
		}
		if v := l.declare(l.text(c), l.at+c.Span().Start); v != none {
			l.write(n, Operand{kind: variable, v: v}, l.made(n, one(Scalar)))
		}
	}
	l.block(k[5], ctx, value)
	l.scope = scope
	l.jump(end)
	l.start(end)
}
