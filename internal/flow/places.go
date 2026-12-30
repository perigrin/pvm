// ABOUTME: What the places of a program hold, whoever writes them: the values put there, who can reach them, and what a
// ABOUTME: reference leads to. None of it depends on where in the program one is; loop.go has what does.

package flow

// give joins t to what the fact about q has. Others put it there, so it is there whether anybody asks or not.
func (r *run) give(q question, t Type) {
	if r.asking && (q.about == outFact || q.about == openFact) {
		return
	}
	f := r.about(q)
	if b := r.back; b != nil {
		if b.tells != nil {
			b.tells(f)
		}
		if f == b.to {
			b.given = join(b.given, t)
		}
		return
	}
	if r.grow(f, t) && q.about == outFact {
		r.push(f) // what it holds is out now
	}
}

// put writes x under key in place p, and leaves what is there.
func (r *run) put(p varID, key keyID, x value) {
	if x.none() {
		return
	}
	x = r.settled(x)
	if p == 0 || r.vars[p].any { // or a STORE gets it
		r.leak(x)
	}
	if p == 0 {
		return
	}
	switch r.vars[p].sigil {
	case '$':
		key = anyKey
	case '%':
		r.give(question{heldFact, int32(max(key, anyKey)), p}, single(x)) // written through any of its elements, it may be each
		fallthrough
	default:
		key = allKeys
	}
	r.give(question{heldFact, int32(key), p}, single(x))
}

// putAll writes x to each of the places to.
func (r *run) putAll(to places, key keyID, x value) {
	for i := range to.len() {
		r.put(to.at(i), key, x)
	}
}

// leak says that outside code has x, and all that it leads to.
func (r *run) leak(x value) {
	for i := range x.to.len() {
		if p := x.to.at(i); p != 0 && !r.leaked[p] {
			r.leaked[p] = true
			r.give(question{outFact, 0, p}, one(Void))
		}
	}
}

func (r *run) leakAll(t Type) {
	if t.list == nil {
		r.leak(t.value)
		return
	}
	r.leak(t.list.all())
}

// out is whether outside code can reach p.
func (r *run) out(p varID) bool { return p == 0 || !r.ask(question{outFact, 0, p}).none() }

// opened is whether outside code runs: it may call the subs of the program and write its package variables.
func (r *run) opened() bool { return !r.ask(question{openFact, 0, 0}).none() }

func (r *run) openUp() { r.give(question{openFact, 0, 0}, one(Void)) }

// named is whether outside code finds x by its name.
func (x *cell) named() bool {
	return x.global && !x.input && !x.above || x.topic || x.sigil == '&' && x.name != ""
}

// spill answers outFact, and has out all that such a place holds.
func (r *run) spill(p varID) Type {
	x := &r.vars[p]
	if r.facts[r.now].typ.none() && !(x.topic && r.topics) && !(x.named() && r.opened()) && !x.given {
		return Type{}
	}
	switch x.sigil {
	case '$':
		r.leak(r.ask(question{wholeFact, 0, p}).value)
		if to := r.standing(p); to != x.self {
			r.leak(value{to: to})
		}
	case '&':
		for _, b := range x.codes {
			r.leak(value{to: r.vars[r.bodies[b].code].self}) // which a glob gave this name
			r.leakAll(r.ask(question{returnFact, int32(b), varID(ListContext)}))
			r.leakAll(r.ask(question{returnFact, int32(b), varID(ScalarContext)}))
		}
	default:
		r.leak(r.ask(question{heldFact, int32(allKeys), p}).value)
		r.leak(value{to: r.passed(r.standing(p))})
	}
	return one(Void)
}

// held is what a place holds without anybody of the program putting it there.
func (r *run) held(key keyID, p varID) value {
	x := &r.vars[p]
	var all value
	switch {
	case x.any || x.input && r.input || r.out(p):
		all.Members = Scalar
	case x.input:
		all.Members = Str
	}
	if x.argsOf != none { // what the caller gave may lead to places that are not out yet
		if to := r.given(x.argsOf); to != "" {
			all = all.or(r.elements(to, '$', 0))
		}
		if given := r.ask(question{argsFact, int32(x.argsOf), 0}); !given.none() {
			all = all.or(given.values().all())
		}
	}
	for _, ref := range x.renamed {
		all = all.or(r.elements(r.targets(&r.ops[ref], ref), '$', 0))
	}
	return all
}

// given is the places that stand among the arguments of sub b.
func (r *run) given(b bodyID) places {
	v := r.ask(question{givenFact, int32(b), 0}).value
	if v.anywhere() {
		return v.to.and(nowhere)
	}
	return v.to
}

// passed is to with what else the elements of those places are names for: of an @_ what the caller gave.
func (r *run) passed(to places) places {
	out := to
	for i := range to.len() {
		x := &r.vars[to.at(i)]
		if x.argsOf != none {
			out = out.and(r.given(x.argsOf))
		}
		for _, ref := range x.renamed {
			out = out.and(r.targets(&r.ops[ref], ref))
		}
	}
	if out != to && r.renames { // which may be in another such place
		return r.passed(out)
	}
	return out
}

// called is whether every call of sub b is one that the program shows.
func (r *run) called(b bodyID) bool {
	c := r.bodies[b].code
	return c != 0 && !r.vars[c].unknown && !r.out(c)
}

// holds is what place p has under key, of all that is ever put there.
func (r *run) holds(p varID, key keyID) value {
	x := &r.vars[p]
	switch {
	case x.sigil == '$':
		return r.ask(question{wholeFact, 0, p}).value
	case x.sigil == '%' && key > 0:
		return r.ask(question{heldFact, int32(key), p}).or(r.ask(question{heldFact, int32(anyKey), p}).value)
	}
	return r.ask(question{heldFact, int32(allKeys), p}).value
}

// whole is what the scalar v ever has, as a reference to it finds it.
func (r *run) whole(v varID) value {
	x := &r.vars[v]
	if x.group > 0 {
		return value{Members: maybeText}
	}
	out := r.ask(question{heldFact, int32(anyKey), v}).value
	for _, d := range x.defs {
		if r.ops[d].Kind != opFailed {
			out = out.or(r.written(d))
		}
	}
	if x.early && !x.field || x.unset {
		out = out.with(Undef)
	}
	if to := r.standing(v); to != x.self {
		out = out.or(r.elements(to.without(v), '$', 0))
	}
	return r.settled(out)
}

// standing is the places that v is a name for: itself, and what a loop, a glob or a refalias has it stand for.
func (r *run) standing(v varID) places {
	x := &r.vars[v]
	out := x.self
	if !x.standsFor.some() {
		return out
	}
	if x.standsFor.other {
		out = out.and(nowhere)
	}
	for _, w := range x.standsFor.vars {
		out = out.and(r.standing(w))
	}
	for _, ref := range x.standsFor.refs {
		out = out.and(r.targets(&r.ops[ref], ref))
	}
	for _, ref := range x.standsFor.taken {
		out = out.and(r.takenFrom(ref))
	}
	return out
}

// placesOf is the places that s names.
func (r *run) placesOf(s stands) places {
	var out places
	if s.other || s.glob {
		out = nowhere
	}
	for _, v := range s.vars {
		out = out.and(r.standing(v))
	}
	for _, ref := range s.refs {
		out = out.and(r.targets(&r.ops[ref], ref))
	}
	for _, ref := range s.taken {
		out = out.and(r.takenFrom(ref))
	}
	return out
}

// operated is what operator says, with where that leads: the old value of `$x++` is a copy.
func operated(r *run, id OpID, op *Op) Type {
	t := operator(r, id, op)
	if t.Members&leading == 0 || op.Name != "old++" && op.Name != "old--" {
		return t
	}
	v := r.arg(op, id, 0)
	if v.Members&Blessed != 0 { // or what its class gives
		return t
	}
	return single(v.of(t.Members))
}

// takenFrom is the places that what was taken out of the array ref may still be: what the caller gave.
func (r *run) takenFrom(ref OpID) places {
	to := r.targets(&r.ops[ref], ref)
	return r.passed(to).minus(to)
}

// leadsTo is the places that v leads to where it is looked into for elem. A pattern has a scalar, its text.
func (r *run) leadsTo(v value, elem byte) places {
	to := r.through(v, opened(elem))
	if elem == '$' && v.Members&Regex != 0 {
		to = to.and(nowhere)
	}
	if v.Members&^Ref != 0 && (!r.strict || v.Members&Glob != 0) {
		to = to.and(nowhere)
		if v.Members&(Str|Boolean|DualVar) != 0 && !r.strict { // the name of any package variable
			r.openUp()
			if elem == '@' || elem == '[' { // an @ISA too
				r.give(question{openFact, 1, 0}, one(Void))
			}
		}
	}
	return to
}

// leads is the places that the path v starts from: its array or hash, or what leads there, as block b has it where the
// next operation is at.
func (r *run) leads(v varID, b blockID, at OpID) places {
	if r.back != nil {
		defer r.back.whole()()
	}
	x := &r.vars[v]
	if r.vars[x.base].sigil != '$' {
		return r.standing(x.base)
	}
	from := r.before(b, at, x.base).value
	if x.kind == '[' || x.kind == '{' {
		from.Members &^= Undef // which gets a new array or hash before an element is looked for, and names no package variable
	}
	return r.leadsTo(from, x.kind)
}

// targets is the arrays and hashes, or for `$$x` the places, that p, the operation id, picks from.
func (r *run) targets(p *Op, id OpID) places {
	if r.back != nil {
		defer r.back.whole()()
	}
	switch {
	case p.in != 0:
		return r.standing(p.in)
	case p.elem == 0:
		return nowhere
	}
	from := func(o Operand) *Op {
		if o.kind == resultOf {
			return &r.ops[o.op]
		}
		return &Op{}
	}
	if up := from(p.Args[0]); up.elem == 0 || from(up.Args[0]).elem == 0 {
		return r.leadsTo(r.arg(p, id, 0), p.elem)
	}
	v := r.ask(question{targetsFact, int32(id), 0}).value // each of a longer path asks the one below, more than once
	if v.anywhere() {
		return v.to.and(nowhere)
	}
	return v.to
}

// elements is what the places to have under key, looked into as kind says.
func (r *run) elements(to places, kind byte, key keyID) value {
	var out value
	bare := r.back != nil && r.back.bare
	if (kind == '[' || kind == '{') && !bare {
		out.Members = Undef
	}
	for i := range to.len() {
		p := to.at(i)
		x := &r.vars[p]
		if (p == 0 || r.ties && x.sigil != '$') && !bare { // and what the others have, which may lead to places that are not out
			out = out.with(Scalar)
		}
		if p == 0 {
			continue
		}
		array := kind == '[' || kind == '@'
		switch {
		case x.sigil == '&' || kind != '$' && (x.sigil == '$' || array != (x.sigil == '@')):
			continue // it dies
		case x.sigil == '$' && x.global && !bare:
			out = out.with(Undef)
		}
		out = out.or(r.holds(p, key))
	}
	return out
}

// picked is what the place that p, the operation id, picked has when operation at runs.
func (r *run) picked(p *Op, id, at OpID) Type {
	b := r.ops[at].block
	switch p.elem {
	case '@':
		if p.cell != 0 {
			if t := r.before(b, at, p.cell); t.none() || !t.list.loose {
				return t
			}
		}
		if t := r.elements(r.targets(p, id), '@', p.key); !t.none() {
			return anyOf(t)
		}
		return list{}.typ()
	case '%':
		return anyOf(r.elements(r.targets(p, id), '%', p.key).with(Str))
	}
	if p.list != 0 && p.index != noIndex {
		if t := r.before(b, at, p.list); t.none() || !t.list.loose {
			if t.none() {
				return t
			}
			return single(r.pick(*t.list, p.index, t.list.index(p.index)))
		}
	}
	if p.cell != 0 {
		return r.before(b, at, p.cell)
	}
	return single(r.elements(r.targets(p, id), p.elem, p.key))
}

// listOf is operand o as a list when operation at runs.
func (r *run) listOf(o Operand, at OpID) Type {
	t := r.typeOf(o, at)
	if t.none() {
		return t
	}
	return t.values().typ()
}

// moves is what op, the builtin that moves elements, gives, and what the array has after it that had was.
func (r *run) moves(id OpID, op *Op, was Type) (gives, after Type) {
	all := func() value {
		var v value
		for _, ref := range op.onto.refs {
			v = v.or(r.elements(r.targets(&r.ops[ref], ref), r.ops[ref].elem, r.ops[ref].key))
		}
		return v
	}
	more := make([]Type, len(op.Args))
	for i, a := range op.Args[1:] {
		more[i] = r.listOf(a, id)
		if more[i].none() {
			return Type{}, Type{}
		}
	}
	known := !was.none() && !was.list.loose
	switch op.Name {
	case "push", "unshift":
		if !known {
			return one(Int), loose
		}
		if more[len(more)-1] = was; op.Name == "push" {
			return one(Int), inARow(append([]Type{was}, more[:len(more)-1]...)...)
		}
		return one(Int), inARow(more...)
	case "shift":
		if !known {
			break
		}
		l := *was.list
		if len(l.at) > 0 {
			l.at, l.sure = l.at[1:], max(0, l.sure-1)
		}
		return single(was.list.take(0)), l.typ()
	case "pop":
		if !known {
			break
		}
		l := *was.list
		if l.rest.none() && l.sure == len(l.at) {
			if l.sure == 0 {
				return one(Undef), was
			}
			n := l.sure - 1
			return single(l.at[n]), list{at: l.at[:n:n], sure: n}.typ()
		}
		last := l.rest
		for _, v := range l.at[max(0, l.sure-1):] {
			last = last.or(v)
		}
		if l.sure == 0 {
			last = last.with(Undef)
		}
		if l.rest.none() {
			l.at = l.at[: len(l.at)-1 : len(l.at)-1]
		}
		l.sure = max(0, l.sure-1)
		return single(last), l.typ()
	case "$#", "x=":
		return one(Void), loose
	}
	if op.Context == ListContext && op.Name != "shift" && op.Name != "pop" {
		return anyOf(all().with(op.Type.Members)), loose
	}
	return single(all().with(Undef)), loose
}

// stirs says of each array that op writes, other than by its name and in the sub that made it, that calls may change it.
func (r *run) stirs(op *Op) {
	if !op.writesTo() {
		return
	}
	stir := func(to places, own varID) {
		for i := range to.len() {
			if p := to.at(i); p != own && r.vars[p].sigil == '@' {
				r.give(question{stirredFact, 0, p}, one(Void))
			}
		}
	}
	for _, ref := range op.onto.refs {
		p := &r.ops[ref]
		own := p.in
		if own != 0 && r.blocks[op.block].body != r.vars[own].body {
			own = 0
		}
		stir(r.passed(r.targets(p, ref)), own)
	}
	for _, ref := range op.onto.taken {
		stir(r.takenFrom(ref), 0)
	}
}

// hides has out what an operation was given and does not say where it goes, or gave to code that is not followed.
func (r *run) hides(id OpID, op *Op, t Type) {
	lost := op.loses
	switch op.Kind {
	case opNotDone, opMade:
		return
	case opBuiltin, opOperator:
		lost = lost || t.list == nil && t.anywhere() || t.list != nil && t.list.all().anywhere()
	}
	runs := false
	if r.overloads && (op.runs == runsObject || op.Kind == opCall) {
		if op.Kind != opOperator && op.Kind != opBuiltin { // whose rules do that
			r.overload(id, op)
		}
		subs := r.ask(question{loadFact, int32(id), 0}).value
		_, runs = r.bodiesOf(subs)
		runs = runs && !subs.none()
	}
	if runs {
		r.openUp()
	}
	if !lost && !runs {
		return
	}
	if op.loses || runs {
		for _, v := range op.lends {
			r.leak(value{to: r.standing(v)})
		}
	}
	for _, a := range op.Args {
		r.leakAll(r.typeOf(a, id))
		if runs {
			r.leak(value{to: r.placesOf(r.operand(a))})
		}
	}
}

// lose has out all that op lends and is given: outside code gets it.
func (r *run) lose(id OpID, op *Op) {
	r.openUp()
	r.blessed(1, 0, value{})
	for _, a := range op.Args {
		r.leakAll(r.typeOf(a, id))
		r.leak(value{to: r.placesOf(r.operand(a))})
	}
	for _, v := range op.lends {
		r.leak(value{to: r.standing(v)})
	}
}

// makes has the elements among s there, with an undef where nothing was.
func (r *run) makes(s stands) {
	for _, ref := range s.refs {
		if p := &r.ops[ref]; p.elem == '[' || p.elem == '{' {
			if t := r.result(ref); t.list == nil && t.Members&Undef == 0 { // it is there
				continue
			}
			r.putAll(r.targets(p, ref), p.key, value{Members: Undef})
		}
	}
}

// fill writes the list that args give to the places to, as the keys and values of each that is a hash. The first skip of
// them are not written there. named is the keys that are surely among them, and ok whether there is such a list.
func (r *run) fill(to places, id OpID, skip int, args ...Operand) (named []keyID, ok bool) {
	parts := make([]Type, len(args))
	for i, o := range args {
		if parts[i] = r.listOf(o, id); parts[i].none() {
			return nil, false
		}
	}
	t := inARow(parts...)
	var hashes, others places
	for i := range to.len() {
		if p := to.at(i); r.vars[p].sigil == '%' {
			hashes = hashes.and(r.vars[p].self)
		} else {
			others = others.and(placeOf(p))
		}
	}
	r.putAll(others, allKeys, t.list.all())
	if hashes == "" {
		return nil, true
	}
	last := map[keyID]value{} // of each in named: another value for a key takes the place of the one before
	even, sure := true, true  // whether an even number of values stands before, and whether that is known
	key := anyKey
	each := func(o Operand, t Type) {
		if skip > 0 && t.list == nil {
			skip--
			return
		} else if skip > 0 { // what is left of it may begin with a value
			skip, sure = 0, false
			r.putAll(hashes, anyKey, t.list.all())
		}
		switch p := &r.ops[max(0, o.op)]; {
		case even && sure && o.kind == resultOf && p.Kind == opPlace && p.elem == '%': // it has as many keys as values
			r.putAll(hashes, anyKey, r.valuesIn(o))
			return
		case t.list != nil:
			r.putAll(hashes, anyKey, t.list.all())
			if n := len(t.list.at); t.list.rest.none() && n == t.list.sure {
				even = even == (n%2 == 0)
			} else {
				sure = false
			}
			key = anyKey
			return
		case !sure:
			r.putAll(hashes, anyKey, r.scalar(t))
		case even:
			key = anyKey
			if o.kind == literal && o.fixed.prints() {
				key = r.keys[o.fixed.text]
			}
		case key == anyKey:
			r.putAll(hashes, key, r.scalar(t))
		default:
			if _, twice := last[key]; !twice {
				named = append(named, key)
			}
			last[key] = r.scalar(t)
		}
		even = !even
	}
	for _, o := range args {
		r.items(o, id, each)
	}
	if !even && sure && key != anyKey { // which has no value, as below
		named = append(named, key)
	}
	for _, key := range named {
		r.putAll(hashes, key, last[key])
	}
	if !even || !sure { // the last key may have no value
		r.putAll(hashes, key, value{Members: Undef})
		r.putAll(hashes, anyKey, value{Members: Undef})
	}
	return named, true
}

// items calls each with the operands that make the list o, and what they have.
func (r *run) items(o Operand, id OpID, each func(Operand, Type)) {
	if o.kind == resultOf {
		if op := &r.ops[o.op]; op.Kind == opList {
			for _, a := range op.Args {
				r.items(a, id, each)
			}
			return
		}
	}
	each(o, r.typeOf(o, id))
}

func (p places) without(v varID) places { return p.minus(placeOf(v)) }

func (p places) minus(q places) places {
	var out []varID
	for i := range p.len() {
		if w := p.at(i); !q.has(w) {
			out = append(out, w)
		}
	}
	return placeOf(out...)
}

// bodiesOf is the subs that code v may be, and whether it may be another too.
func (r *run) bodiesOf(v value) (out []bodyID, other bool) {
	to := r.through(v, "&{}")
	at, ok := r.codes[to]
	if !ok {
		seen := map[bodyID]bool{}
		for i := range to.len() {
			p := to.at(i)
			if x := &r.vars[p]; p != 0 && x.sigil == '&' {
				at.unknown = at.unknown || x.unknown
				for _, b := range x.codes {
					if !seen[b] {
						seen[b] = true
						at.bodies = append(at.bodies, b)
					}
				}
			}
		}
		r.codes[to] = at
	}
	return at.bodies, at.unknown || to.has(0) || v.anywhere() || v.Members&(Str|DualVar|Boolean|Num) != 0 // or the name of one
}

// subsAt is the subs at some places, and whether there may be others.
type subsAt struct {
	bodies  []bodyID
	unknown bool
}
