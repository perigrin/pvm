// ABOUTME: Classes and methods: which classes a value may be of, what subs a method call finds in them and in what stands
// ABOUTME: over them, and what a test of a class or of a method leaves of a value.

package flow

import (
	"slices"
	"strings"
)

// class is a package as what an object may be of.
type class struct {
	name string
	subs map[string]varID // the subs in it that the file names, by their names there
	isa  varID            // its @ISA, or 0 where the file names none
	c3   bool             // whether methods are looked for in the order of C3
	wide bool             // whether code that is not read may put subs in it, or classes over it
	here bool             // whether the file has code in it
	// asked is whether a method is called on it by its name.
	asked bool
	// above is the classes over it in order, where told says that the file writes them once, as constants. early is whether
	// that is done before anything looks for a method.
	above       []varID
	told, early bool
}

// proof is what a test proves of the class of an object, or of the class that a string names, besides Op.Keep.
type proof struct {
	how  provesClass
	name string // of the class or the method
}

type provesClass uint8

const (
	provesNothing provesClass = iota
	isOf                      // that it is of the class, or of one under it
	isExactly                 // that it is of that class
	isObjectOf                // that it is of a class that is not known, or made of what the name says: `$x isa HASH`
	hasMethod                 // that a method is found
	mayCall                   // that a call of the method finds one, or an AUTOLOAD
)

// callee is code that a call may run, and what its first argument is then.
type callee struct {
	code, on value
}

// callable is what a method can be called on, and handles the classes that a handle is of.
var (
	callable = ^(Undef | False | scalarRefLeaf | ArrayRef | HashRef | CodeRef | refLeaf)
	handles  = []string{"IO::File", "IO::Handle", "IO::Seekable"}
)

// perlsMethods are those that each class has from perl itself, and what they give.
var perlsMethods = map[string]Members{"can": CodeRef | Undef, "isa": Boolean, "DOES": Boolean, "VERSION": Scalar, "import": Undef, "unimport": Undef}

// classNamed is the class that name names, or 0 where the file does not have it.
func (p *Program) classNamed(name string) varID { return p.classes[className(name)] }

// className is name as each of the names of one package is written here.
func className(name string) string {
	name = strings.ReplaceAll(strings.TrimSuffix(name, "::"), "'", "::")
	for {
		short := strings.TrimPrefix(strings.TrimPrefix(name, "::"), "main::")
		if short == name {
			break
		}
		name = short
	}
	if name == "" {
		return "main"
	}
	return name
}

// settled is v with the classes that its classes stand for, where one is that of whatever a sub was called on. That holds
// while one call of the sub runs, and v may outlive it.
func (r *run) settled(v value) value {
	if v.Members&asNames == 0 { // a number needs nothing said
		v.is = ""
		return v
	}
	out, some := v.is, false
	for i := range v.is.len() {
		c := &r.vars[v.is.at(i)]
		if c.sigil != ':' || c.class != nil || c.body <= 0 {
			continue
		}
		if !some {
			out, some = v.is.withoutAny(r.Program), true
		}
		first := r.ask(question{argsFact, int32(c.body), 0}).values().position(0)
		if out = classesWith(out, first); out == "" {
			break
		}
	}
	v.is = out
	return v
}

// withoutAny is the classes of p that are known by their names, or noClass.
func (p places) withoutAny(of *Program) places {
	var out []varID
	for i := range p.len() {
		if c := &of.vars[p.at(i)]; c.class != nil || p.at(i) <= numbers {
			out = append(out, p.at(i))
		}
	}
	if len(out) == 0 {
		return placeOf(noClass)
	}
	return placeOf(out...)
}

// classesWith is the classes to with those of v, which stands for one of them.
func classesWith(to places, v value) places {
	switch {
	case v.Members&asNames == 0 && v.Members&asNumbers != 0 && v.is == "":
		return allClasses(to, placeOf(numbers))
	case v.Members&(asNames|asNumbers) == 0:
		return to
	case v.is == "":
		return ""
	}
	return allClasses(to, v.is)
}

// ofCall is t, which body b gives, as the call of it has it that was made on the value on.
func (r *run) ofCall(t Type, b bodyID, on value) Type {
	mine := r.bodies[b].mine
	turn := func(v value) value {
		if v.is.has(mine) {
			if v.is = v.is.without(mine); v.is == "" {
				v.is = placeOf(noClass)
			}
			v.is = classesWith(v.is, on)
		}
		return v
	}
	if mine == 0 {
		return t
	}
	if t.list == nil {
		t.value = turn(t.value)
		return t
	}
	l := *t.list
	l.at, l.rest = slices.Clone(l.at), turn(l.rest)
	for i := range l.at {
		l.at[i] = turn(l.at[i])
	}
	return l.typ()
}

// calledOn is t, the arguments of body b, with the class of the first said as that of whatever the sub was called on: what
// the sub gives of it is then of the class that each call has there.
func (r *run) calledOn(b bodyID, t Type) Type {
	mine := r.bodies[b].mine
	if mine == 0 || t.list == nil || t.list.position(0).none() {
		return t
	}
	l := *t.list
	if l.at = slices.Clone(l.at); len(l.at) == 0 {
		l.at = []value{l.rest}
	}
	l.at[0].is = placeOf(mine)
	return l.typ()
}

// settledList is t with each value of it settled.
func (r *run) settledList(t Type) Type {
	l := t.values()
	l.at, l.rest = slices.Clone(l.at), r.settled(l.rest)
	for i := range l.at {
		l.at[i] = r.settled(l.at[i])
	}
	return l.typ()
}

// classOf is the classes that a bless into v gives.
func (r *run) classOf(v value) places {
	if v.is.has(numbers) || v.Members&asNames == 0 && v.Members&asNumbers != 0 || v.Members&Glob != 0 || v.Members&Blessed != 0 && r.overloads {
		return ""
	}
	to := placeOf(noClass)
	if v.Members&(Undef|False) != 0 {
		to = placeOf(r.classNamed("main"))
	}
	return classesWith(to, v)
}

// refs is the classes that a string names which `ref` gives of v. The name of a kind of plain reference is no class.
func (r *run) refs(v value) places {
	to := placeOf(noClass)
	if v.Members&Blessed == 0 {
		return to
	}
	if v = v.keep(Blessed); v.anywhere() || slices.ContainsFunc(v.to.all(), func(p varID) bool { return !alone(r.blesser(p)) }) {
		of, any := r.classesOf(v)
		if any {
			return ""
		}
		to = of
	}
	return classesWith(to, v)
}

// fresh is whether the bless op is given what the same call of the same sub has just made: no two runs of it have one
// object.
func (r *run) fresh(id OpID, op *Op) bool {
	a := op.Args[0]
	if a.kind == variable {
		q, ok := r.origin(a.v, op.block, id)
		if !ok || q.about != afterFact {
			return false
		}
		w := &r.ops[q.a]
		if w.Kind != opWrite || !w.sure || w.writes[0] != a.v && len(w.writes) > 1 || w.part {
			return false
		}
		a = w.Args[1]
	}
	if a.kind != resultOf {
		return false
	}
	made := &r.ops[a.op]
	return made.Kind == opNew && (made.Name == "[" || made.Name == "{")
}

// blesser is what is known of who blesses the place p: the bless that does it alone, or 0, and the classes that it may have.
func (r *run) blesser(p varID) value {
	v := r.ask(question{blessedFact, 0, p}).value
	if p == 0 && r.strangers {
		return v.with(Blessed)
	}
	if p != 0 && r.out(p) {
		if r.strangers {
			return v.with(Blessed)
		}
		v = v.or(r.ask(question{blessedFact, 0, 0}).value)
	}
	return v
}

// alone is whether v, what blesser says, has one bless, which is given a new reference each time: a value that it gave is of
// the class that it says.
func alone(v value) bool { return v.to.len() == 1 && v.to.at(0) != 0 }

// classesOf is the classes that the objects of v may have and its strings name, and whether that may be any.
func (r *run) classesOf(v value) (of places, any bool) {
	if v.Members&asNames == 0 {
		return "", false
	}
	if of = r.settled(v).is; of == "" {
		return "", true
	}
	if v.Members&Blessed&^Object == 0 { // no bless is of an Object
		return of, false
	}
	at := v.to
	if v.Members&leading&Blessed != 0 && v.anywhere() {
		at = at.and(nowhere)
	}
	for i := range at.len() {
		if m := r.blesser(at.at(i)); m.none() || alone(m) {
			continue
		} else if of = classesWith(of, m); of == "" {
			return "", true
		}
	}
	return of, false
}

// ofPlace is the classes, among of, that an object at p has, which a value of the classes of leads to.
func (r *run) ofPlace(p varID, of places) places {
	m := r.blesser(p)
	switch {
	case m.none(): // nothing has blessed it yet
		return ""
	case m.is == "":
		return of
	case !alone(m):
		return m.is
	}
	var out []varID
	for i := range of.len() {
		if m.is.has(of.at(i)) {
			out = append(out, of.at(i))
		}
	}
	return placeOf(out...)
}

// among is what is left of v where only the classes stay that keep says.
func (r *run) among(v value, keep func(varID) bool) value {
	if r.back != nil {
		defer r.back.whole()()
	}
	of, any := r.classesOf(v)
	if any || v.Members&asNames == 0 {
		return v
	}
	stays := func(of places) bool {
		for i := range of.len() {
			if c := of.at(i); c > numbers && keep(c) {
				return true
			}
		}
		return false
	}
	if !stays(of) {
		return v.of(whole(v.Members &^ asNames))
	}
	var is []varID // as v says them, that of what the sub is called on too
	for i := range v.is.len() {
		if c := v.is.at(i); c <= numbers || stays(r.settled(value{Members: Blessed, is: placeOf(c)}).is) {
			is = append(is, c)
		}
	}
	if v.is = placeOf(is...); len(is) == 0 {
		v.is = placeOf(noClass)
	}
	if v.Members&leading&^Blessed != 0 || v.anywhere() || v.Members&Blessed == 0 || v.Members&Object != 0 { // as above
		return v
	}
	var to []varID
	left := v.Members &^ (BlessedArray | BlessedHash | BlessedCode | BlessedScalar)
	for i := range v.to.len() {
		p := v.to.at(i)
		if !stays(r.ofPlace(p, of)) {
			continue
		}
		to = append(to, p)
		left |= v.Members & map[byte]Members{'@': BlessedArray, '%': BlessedHash, '&': BlessedCode, '$': BlessedScalar}[r.vars[p].sigil]
	}
	if len(to) == 0 {
		return v.of(whole(v.Members &^ Blessed))
	}
	v.to, v.Members = placeOf(to...), left
	return v
}

// left is what arm of the test op lets through of v.
func (r *run) left(op *Op, arm uint8, v value) value {
	v = v.keep(op.Keep[arm])
	if op.proves.how == provesNothing || v.none() {
		return v
	}
	if arm == 1 && (op.proves.how == mayCall || v.Members&(strLeaf|numericLeaf) != 0) {
		return v
	}
	return r.among(v, func(c varID) bool {
		some, surely := r.proven(c, op.proves)
		return arm == 0 && some || arm == 1 && !surely
	})
}

// proven is whether p may hold of an object of class c, and whether it surely does.
func (r *run) proven(c varID, p proof) (some, surely bool) {
	switch p.how {
	case isExactly:
		some = r.vars[c].class.name == className(p.name)
		return some, some
	case isOf:
		return r.isa(c, className(p.name), nil)
	case hasMethod, mayCall:
		f := r.method(c, p.name, p.how == mayCall)
		some = f.subs != "" || f.other || f.gives != 0 || f.empty
		return some, f.sure
	}
	return true, false
}

// isa is whether class c is the class name or under it: whether it may be, and whether it surely is.
func (r *run) isa(c varID, name string, under []varID) (some, surely bool) {
	x := r.vars[c].class
	if x.name == name || name == "UNIVERSAL" {
		return true, true
	}
	if slices.Contains(under, c) {
		return false, false
	}
	above, sure, any := r.parents(c)
	some = any
	for _, p := range above {
		maybe, is := r.isa(p, name, append(slices.Clip(under), c))
		some, surely = some || maybe, surely || is && sure
	}
	return some, surely
}

// parents is the classes right over c. sure is whether they are that, in this order, whenever a method is looked for, and
// any whether there may be others.
func (r *run) parents(c varID) (above []varID, sure, any bool) {
	x := r.vars[c].class
	any = x.wide || !r.reads(x) || !r.ask(question{openFact, 1, 0}).none()
	if x.told {
		return x.above, x.early && !any, any
	}
	if x.isa == 0 {
		return nil, true, any
	}
	held := r.elements(r.standing(x.isa), '@', anyKey)
	of, all := r.classesOf(held)
	for i := range of.len() {
		if p := of.at(i); p > numbers {
			above = append(above, p)
		}
	}
	return above, false, all || any
}

// reads is whether all code of class x is in the file. One that a method is called on and that is not there is not known.
func (r *run) reads(x *class) bool {
	return !r.anyClass && (x.here || !r.unseen && (!x.asked || x.isa != 0))
}

// moreCode is whether some class may have code that is not known.
func (r *run) moreCode() bool {
	return r.unseen || r.wide || !r.ask(question{openFact, 1, 0}).none()
}

// found is what a search for a method finds: subs, code that is not read, and what perl's own method gives.
type found struct {
	subs        places
	other, sure bool
	gives       Members
	empty       bool  // whether it may be a sub without a body
	from        varID // the class of that
}

func (f found) and(g found) found {
	f.subs, f.other, f.gives, f.empty = f.subs.and(g.subs), f.other || g.other, f.gives|g.gives, f.empty || g.empty
	if f.from == 0 {
		f.from = g.from
	}
	f.sure = g.sure
	return f
}

// inAny is what a class that is not known has under name. Where the file has no sub of that name, that is code that is
// not known: the file calls it, so it is somewhere.
func (r *run) inAny(name string) found {
	subs := r.subsNamed(name)
	none := subs == "" && r.methods["AUTOLOAD"] == "" && perlsMethods[name] == 0 && name != "AUTOLOAD" && name[0] != '('
	return found{subs: subs, other: none || r.moreCode()}
}

// own is what class c itself has under name.
func (r *run) own(c varID, name string) found {
	x := r.vars[c].class
	f := found{subs: r.anyName, other: !r.reads(x)}
	v := x.subs[name]
	if v == 0 {
		return f
	}
	switch y := &r.vars[v]; {
	case y.written:
		return found{subs: placeOf(v).and(r.anyName), sure: true}
	case y.empty: // unless a glob gives it one
		f = found{subs: r.anyName, empty: true, from: c, sure: true}
		if len(y.codes) > 0 {
			f.subs = f.subs.and(placeOf(v))
		}
		return f
	case len(y.codes) > 0 || y.imports: // which a glob gives it as the program runs
		f.subs = f.subs.and(placeOf(v))
	}
	return f
}

// find is what class c, or one over it, has under name; over leaves out c itself. Where the order is to be that of C3 and
// is not known, that is what any of them has.
func (r *run) find(c varID, name string, over, c3 bool, under []varID) found {
	var f found
	if !over {
		if f = r.own(c, name); f.sure {
			return f
		}
	}
	order, ok := r.linear(c, nil)
	if c3 && ok {
		for _, p := range order[1:] {
			if f = f.and(r.own(p, name)); f.sure {
				break
			}
		}
		return f
	}
	if slices.Contains(under, c) {
		return f
	}
	above, sure, any := r.parents(c)
	if any { // the class over it may be each
		f = f.and(r.inAny(name))
	}
	for _, p := range above {
		if f = f.and(r.find(p, name, false, c3, append(slices.Clip(under), c))); f.sure && sure && !c3 {
			return f
		}
		if x := r.vars[c].class; f.sure && x.told && !c3 { // those after it are there only where it is too
			break
		}
	}
	f.sure = false
	return f
}

// linear is the classes that methods are looked for in, in the order of C3, where the file says that.
func (r *run) linear(c varID, under []varID) (order []varID, ok bool) {
	above, sure, any := r.parents(c)
	if !sure || any || slices.Contains(under, c) {
		return nil, false
	}
	var lists [][]varID
	for _, p := range above {
		l, ok := r.linear(p, append(slices.Clip(under), c))
		if !ok {
			return nil, false
		}
		lists = append(lists, l)
	}
	lists = append(lists, slices.Clone(above))
	order = []varID{c}
	for {
		lists = slices.DeleteFunc(lists, func(l []varID) bool { return len(l) == 0 })
		if len(lists) == 0 {
			return order, true
		}
		at := slices.IndexFunc(lists, func(l []varID) bool { // the first that stands behind no other
			return !slices.ContainsFunc(lists, func(m []varID) bool { return slices.Contains(m[1:], l[0]) })
		})
		if at < 0 {
			return nil, false
		}
		next := lists[at][0]
		order = append(order, next)
		for i, l := range lists {
			if l[0] == next {
				lists[i] = l[1:]
			}
		}
	}
}

// method is what a call of name on class c finds; calls is whether an AUTOLOAD stands in where nothing is found.
func (r *run) method(c varID, name string, calls bool) found {
	return r.orElse(c, name, calls, false, r.find(c, name, false, r.vars[c].class.c3, nil))
}

// orElse is f, what was found for name in the classes of c, with what there is where that is nothing: a sub of UNIVERSAL,
// perl's own method, or an AUTOLOAD.
func (r *run) orElse(c varID, name string, calls, over bool, f found) found {
	universal := r.classNamed("UNIVERSAL")
	if !f.sure && universal != 0 {
		f = f.and(r.own(universal, name))
	}
	if m, ok := perlsMethods[name]; ok && !f.sure {
		f.gives |= m
		f.sure = true
	}
	if !calls || f.sure && !f.empty {
		return f
	}
	from := c
	if f.empty {
		from, over = f.from, false
	}
	auto := r.find(from, "AUTOLOAD", over, r.vars[from].class.c3, nil)
	if !auto.sure && universal != 0 {
		auto = auto.and(r.own(universal, "AUTOLOAD"))
	}
	f = f.and(auto)
	f.empty = false
	return f
}

// matchedBy is the code that `x ~~ y` calls: y, where that is a sub, or what may be a sub in it.
func (r *run) matchedBy(op *Op, id OpID) (all []callee, gives Type, handle bool) {
	y, x := r.arg(op, id, 0), r.arg(op, id, 1)
	if y.none() || x.none() {
		return nil, gives, false
	}
	const holds = ArrayRef | HashRef
	inside := y.Members&ArrayRef != 0 && r.elements(y.to, '@', anyKey).Members&(holds|CodeRef) != 0
	code := y.keep(CodeRef)
	if inside || !code.none() && x.Members&holds != 0 { // it is given the elements of x
		all = append(all, callee{code: value{Members: CodeRef}})
	}
	if !code.none() && x.Members&^holds != 0 {
		all = append(all, callee{code: code})
	}
	return all, op.Type, false
}

// isOwn is whether op, the opCall id, may call a sub of the file.
func (r *run) isOwn(id OpID, op *Op) bool {
	all, _, _ := r.callees(id, op)
	return slices.ContainsFunc(all, func(c callee) bool { bodies, _ := r.bodiesOf(c.code); return len(bodies) > 0 })
}

// callees is the code that op, the opCall id, may call, and what perl gives itself where that is a method of its own.
// handle is whether it may be one of a handle.
func (r *run) callees(id OpID, op *Op) (all []callee, gives Type, handle bool) {
	if r.back != nil {
		defer r.back.whole()()
	}
	unknown := value{Members: CodeRef}
	switch {
	case op.code != 0:
		return []callee{{code: value{Members: CodeRef, to: r.vars[op.code].self}}}, gives, false
	case op.Name == "~~":
		return r.matchedBy(op, id)
	case !op.method && op.Index == 1:
		if code := r.arg(op, id, 0); !code.none() {
			all = []callee{{code: code}}
		}
		return all, gives, false
	case !op.method:
		return []callee{{code: unknown}}, gives, false
	}
	if op.Index == 1 { // ->$name: a sub, or the name of any
		code, on := r.arg(op, id, 0), r.arg(op, id, 1)
		if code.none() || on.none() {
			return nil, gives, false
		}
		if auto := r.methods["AUTOLOAD"]; code.Members&Undef != 0 && auto != "" { // the name is empty
			all = append(all, callee{value{Members: CodeRef, to: auto}, on})
		}
		if named := code.Members & (Str | DualVar | Boolean | Num | Glob); named != 0 || r.overloads && code.Members&Blessed != 0 {
			all = append(all, callee{value{Members: CodeRef, to: r.allSubs}, on})
			if gives = notKnown(r, id, op); r.moreCode() {
				all = append(all, callee{unknown, on})
			}
		}
		if code = code.keep(CodeRef | Glob | Blessed); !code.none() {
			all = append(all, callee{code, on})
		}
		return all, gives, false
	}
	on := r.arg(op, id, 0)
	if on.none() {
		return nil, gives, false
	}
	gives = op.Type // of the operator `isa`
	name := strings.TrimPrefix(op.Name, "->")
	last := name[strings.LastIndex(name, ":")+1:]
	add := func(f found, on value) {
		if on.none() {
			return
		}
		if f.subs != "" {
			all = append(all, callee{value{Members: CodeRef, to: f.subs}, on})
		}
		if f.other {
			all = append(all, callee{unknown, on})
		}
		if f.gives != 0 {
			gives = join(gives, r.perls(id, op, last, on))
		}
	}
	if i := strings.LastIndex(name, "::"); i >= 0 {
		if on = on.keep(callable); !on.none() {
			gives = join(gives, r.qualified(op, name[:i], name[i+2:], on, add))
		}
		return all, gives, false
	}
	if _, ok := perlsMethods[name]; ok && on.Members&(asNumbers|Glob|GlobRef) != 0 {
		gives = join(gives, r.perls(id, op, name, on))
	}
	if on.Members&(Glob|GlobRef) != 0 {
		handle = true
		for _, in := range handles { // which the file may give more
			if c := r.classNamed(in); c != 0 {
				add(found{subs: r.own(c, name).subs}, on.keep(Glob|GlobRef))
			}
		}
	}
	if universal := r.classNamed("UNIVERSAL"); universal != 0 { // for a number too
		add(r.own(universal, name).and(r.own(universal, "AUTOLOAD")), on.keep(asNumbers|Glob|GlobRef))
	}
	of, any := r.classesOf(on)
	if any {
		f := r.inAny(name)
		f.subs, f.gives, f.other = f.subs.and(r.methods["AUTOLOAD"]), perlsMethods[name], f.other && op.declares == nil || r.moreCode() // or it is a handle
		add(f, on.keep(asNames))
		return all, gives, true
	}
	type group struct {
		found
		of []varID
	}
	var groups []group // the classes for which the same is found
	for i := range of.len() {
		c := of.at(i)
		if c <= numbers {
			continue
		}
		f := r.method(c, name, true)
		handle = handle || !r.vars[c].class.here
		at := slices.IndexFunc(groups, func(g group) bool { return g.subs == f.subs && g.other == f.other && g.gives == f.gives })
		if at < 0 {
			at = len(groups)
			groups = append(groups, group{found: f})
		}
		groups[at].of = append(groups[at].of, c)
	}
	for _, g := range groups {
		add(g.found, r.among(on, func(c varID) bool { return slices.Contains(g.of, c) }).keep(asNames))
	}
	return all, gives, handle
}

// ofHandle is what the method of a handle that op names gives for args, which are given, and what that writes: what the
// builtin of the name does.
func (r *run) ofHandle(op *Op, args []Operand, given []Type) Type {
	if op.declares == nil {
		return Type{}
	}
	name := op.Name[len("->"):]
	for _, i := range coreSubs().Writes[name] {
		if i > 0 && i < len(args) {
			r.putAll(r.placesOf(r.operand(args[i])), anyKey, value{Members: Str})
		}
	}
	return r.declared(op, given)
}

// qualified has add note what `->SUPER::name`, `->next::method` or `->Class::name` calls on the value on, and gives what
// comes of it without a call.
func (r *run) qualified(op *Op, in, name string, on value, add func(found, value)) (gives Type) {
	c, over := op.pkg, false
	switch up, isSuper := strings.CutSuffix(in, "SUPER"); {
	case in == "next" || in == "maybe::next":
		f := r.nextOf(op, on)
		if name == "can" {
			out := value{Members: Undef}
			if f.subs != "" {
				out = out.or(value{Members: CodeRef, to: f.subs})
			}
			if f.other {
				out = out.with(CodeRef)
			}
			return single(out)
		}
		add(f, on)
		if in == "next" {
			return Type{}
		} else if op.Context == ListContext {
			return list{}.typ()
		}
		return one(Undef)
	case isSuper && (up == "" || strings.HasSuffix(up, "::")):
		if over = true; up != "" {
			c = r.classNamed(up)
		}
		if x := r.vars[c].class; r.strangers && c != 0 && x.isa == 0 && !x.told { // else the call would always die: another file gives the class its parent
			add(found{other: true}, on)
		}
	default:
		c = r.classNamed(in)
	}
	if c == 0 {
		add(found{other: in != "UNIVERSAL" || r.unseen, gives: perlsMethods[name]}, on)
		return Type{}
	}
	add(r.orElse(c, name, true, over, r.find(c, name, over, r.vars[c].class.c3, nil)), on)
	return Type{}
}

// nextOf is what comes after the sub around op in the order of C3, for the classes of on.
func (r *run) nextOf(op *Op, on value) (f found) {
	i := strings.LastIndex(op.within, "::")
	if i < 0 {
		return found{other: true}
	}
	in, name := r.classNamed(op.within[:i]), op.within[i+2:]
	of, any := r.classesOf(on)
	if any {
		return r.inAny(name)
	}
	for j := range of.len() {
		if of.at(j) <= numbers {
			continue
		}
		order, ok := r.linear(of.at(j), nil)
		if !ok {
			return r.inAny(name)
		}
		for _, c := range order[slices.Index(order, in)+1:] {
			own := r.own(c, name)
			f.subs, f.other = f.subs.and(own.subs), f.other || own.other
			if own.sure && slices.Contains(order, in) {
				break
			}
		}
	}
	return f
}

// perls is what perl's own method name gives for the call op on the value on.
func (r *run) perls(id OpID, op *Op, name string, on value) Type {
	switch name {
	case "import", "unimport", "VERSION":
		if op.Context == ListContext && name != "VERSION" {
			return list{}.typ()
		}
		return one(perlsMethods[name])
	case "isa":
		if on.Members&asNumbers != 0 && (on.Members&asNames == 0 || on.is == "" || on.is.has(numbers)) {
			return one(Boolean | Undef) // perl does not look a number up
		}
		return one(Boolean)
	case "can":
		if len(op.Args) != 2 || op.Args[1].kind != literal || strings.ContainsAny(op.Args[1].fixed.text, ":'") { // or it is of another class
			return one(perlsMethods[name])
		}
	default:
		if m, ok := perlsMethods[name]; ok {
			return one(m)
		}
		return notKnown(r, id, op)
	}
	of, any := r.classesOf(on)
	name = op.Args[1].fixed.text
	out := value{Members: Undef}
	if any {
		if out.to = r.subsNamed(name); out.to != "" {
			out.Members |= CodeRef
		}
		if r.inAny(name).other || perlsMethods[name] != 0 || r.stubs[name] {
			out = out.with(CodeRef)
		}
	}
	if on.Members&asNumbers != 0 && perlsMethods[name] != 0 {
		out = out.with(CodeRef)
	}
	if universal := r.classNamed("UNIVERSAL"); universal != 0 && on.Members&asNumbers != 0 {
		if subs := r.own(universal, name).subs; subs != "" {
			out = out.or(value{Members: CodeRef, to: subs})
		}
	}
	sure := !any && on.Members&asNames != 0 && on.Members&^(asNames|Str) == 0
	for i := range of.len() {
		if of.at(i) <= numbers {
			sure = false
			continue
		}
		f := r.method(of.at(i), name, false)
		if sure = sure && f.sure; f.subs != "" {
			out = out.or(value{Members: CodeRef, to: f.subs})
		}
		if f.other || f.gives != 0 || f.empty {
			out = out.with(CodeRef)
		}
	}
	if sure {
		out = out.keep(CodeRef)
	}
	return single(out)
}

// classify works out what the source alone says of the classes, once all of it is lowered.
func (p *Program) classify() {
	p.methods, p.stubs = map[string]places{}, map[string]bool{}
	for v := range p.vars {
		x := &p.vars[v]
		if x.sigil != '&' || x.name == "" || len(x.codes) == 0 && !x.empty && !x.imports && len(x.calls) == 0 {
			continue
		}
		i := strings.LastIndex(x.name, "::")
		if i < 0 {
			continue
		}
		c := p.vars[p.newClass(x.name[:i])].class
		c.subs[x.name[i+2:]] = varID(v)
		if p.stubs[x.name[i+2:]] = p.stubs[x.name[i+2:]] || x.empty; len(x.codes)+len(x.calls) > 0 {
			p.methods[x.name[i+2:]] = p.methods[x.name[i+2:]].and(placeOf(varID(v)))
			p.allSubs = p.allSubs.and(placeOf(varID(v)))
		}
	}
	steps := map[varID][]OpID{} // that write each @ISA
	for i := range p.ops {
		op := &p.ops[i]
		for _, a := range op.Args {
			if a.kind == literal && a.fixed.kind == aString && a.fixed.class == "" {
				if c := p.classNamed(a.fixed.text); c != 0 && a.fixed.text != "" {
					a.fixed.class = placeOf(c)
				}
			}
		}
		if op.writesTo() {
			for _, ref := range p.operand(op.Args[0]).refs {
				if in := p.ops[ref].in; p.vars[in].above {
					steps[in] = append(steps[in], OpID(i))
				}
			}
		}
	}
	lent := map[varID]bool{}
	for i := range p.ops {
		op := &p.ops[i]
		for _, v := range op.lends {
			lent[v] = true
		}
		if op.Kind == opTurn || op.Kind == opCall || op.Kind == opNotDone || op.Name == "\\" { // each element has another name then
			for _, a := range op.Args {
				for _, ref := range p.operand(a).refs {
					lent[p.ops[ref].in] = true
				}
			}
		}
	}
	for _, v := range p.classes {
		c := p.vars[v].class
		if x := &p.vars[c.isa]; c.isa == 0 || x.any || x.loosely || lent[c.isa] || x.standsFor.some() {
			continue
		}
		c.told, c.early = p.told(c, steps[c.isa])
	}
}

// told fills c.above from steps, the operations that write its @ISA, if they say it once and as constants, and says
// whether that is so and whether they run before anything else does.
func (p *Program) told(c *class, steps []OpID) (once, early bool) {
	late := 0
	early = true
	for _, id := range steps {
		op := &p.ops[id]
		b := &p.blocks[op.block]
		if !p.bodies[b.body].early || !b.entry || late > 0 { // what a `use` does comes first, and in order
			if late++; late > 1 {
				return false, false
			}
			early = false
		}
		if op.Kind != opFill && (op.Kind != opMove || op.Name != "push") {
			return false, false
		}
		if op.Kind == opFill && len(c.above) > 0 {
			return false, false
		}
		for _, a := range p.flat(op.Args[1:]) {
			if a.kind != literal || a.fixed.class == "" {
				return false, false
			}
			c.above = append(c.above, a.fixed.class.at(0))
		}
	}
	return true, early
}

// flat is the operands that make the list args.
func (p *Program) flat(args []Operand) (out []Operand) {
	for _, a := range args {
		if a.kind == resultOf && p.ops[a.op].Kind == opList {
			out = append(out, p.flat(p.ops[a.op].Args)...)
		} else {
			out = append(out, a)
		}
	}
	return out
}

// newClass is the class that name names.
func (p *Program) newClass(name string) varID {
	name = className(name)
	v, ok := p.classes[name]
	if !ok {
		p.vars = append(p.vars, cell{name: name, sigil: ':', body: none, argsOf: none, class: &class{name: name, subs: map[string]varID{}, here: name == "UNIVERSAL"}})
		v = varID(len(p.vars) - 1)
		p.classes[name] = v
	}
	return v
}

// subsNamed is each sub that some class may have by name.
func (p *Program) subsNamed(name string) places { return p.methods[name].and(p.anyName) }
