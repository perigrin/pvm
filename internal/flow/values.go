// ABOUTME: The types of the flow analysis: sets of members, and lists with a type to each position, with their joins.
// ABOUTME: They are not types.Type: True and False are members of their own here, and True is an Int.

package flow

import (
	"encoding/binary"
	"slices"
	"sort"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// Members is a set of the members a type may have. A member that is under another holds a part of its bits, so that a
// union drops what another member covers: Int|Str is Str. An object is a member beside the plain reference of its kind,
// since a test tells them apart.
type Members uint32

const (
	Undef Members = 1 << iota
	False
	True
	intLeaf
	numLeaf
	Inf
	NaN
	strLeaf // a string that perl warns of where it converts it to a number, and no empty one
	DualVar
	Glob
	scalarRefLeaf
	GlobRef
	ArrayRef
	HashRef
	CodeRef
	refLeaf // a reference of a kind that is not known
	Regex
	BlessedScalar
	BlessedArray
	BlessedHash
	BlessedCode
	BlessedGlob
	Object      // of a `class`
	blessedLeaf // an object made of what is not known
	// Void is what a call in void context gives: it comes back, with nothing. No scalar has it.
	Void
	// numericLeaf is the mark of a string whose coercion to Num gives no warning, but none that perl itself prints for a
	// number, and emptyLeaf is "". Neither is a type, and none is written with them: they are there for the reports.
	numericLeaf
	emptyLeaf

	Int       = intLeaf | True
	Num       = numLeaf | Int
	numeric   = numericLeaf | Num | Inf | NaN
	dirty     = strLeaf | emptyLeaf
	Str       = dirty | numeric
	Boolean   = True | False
	ScalarRef = scalarRefLeaf | GlobRef
	Blessed   = blessedLeaf | BlessedScalar | BlessedArray | BlessedHash | BlessedCode | BlessedGlob | Object | Regex
	Ref       = refLeaf | ScalarRef | ArrayRef | HashRef | CodeRef | Blessed
	// Scalar is every value one scalar may hold: the widest type of one value.
	Scalar = Undef | Boolean | Str | DualVar | Glob | Ref
)

// whole gives a member that lost a part of its bits all of them back: a test tells the members apart, and not the values
// of one, so an Int that is not True is still an Int. The strings are apart: what is no "" is none after a test either.
func whole(m Members) Members {
	for _, f := range [...]struct{ leaf, family Members }{
		{refLeaf, Ref}, {blessedLeaf, Blessed}, {scalarRefLeaf, ScalarRef}, {numLeaf, Num}, {intLeaf, Int},
	} {
		if m&f.leaf != 0 {
			m |= f.family
		}
	}
	return m
}

// names is each member by the name a type is written with, a wider one before those under it.
var names = []struct {
	m    Members
	name string
}{
	{Undef, "Undef"}, {Str, "Str"}, {Num, "Num"}, {Int, "Int"}, {True, "True"}, {False, "False"}, {Inf, "Inf"}, {NaN, "NaN"},
	{DualVar, "DualVar"}, {Glob, "Glob"}, {Ref, "Ref"}, {Blessed, "Blessed[Ref]"}, {ScalarRef, "ScalarRef"}, {GlobRef, "GlobRef"},
	{ArrayRef, "ArrayRef"}, {HashRef, "HashRef"}, {CodeRef, "CodeRef"}, {Regex, "Regex"}, {BlessedScalar, "Blessed[Ref[Scalar]]"},
	{BlessedArray, "Blessed[Ref[Array]]"}, {BlessedHash, "Blessed[Ref[Hash]]"}, {BlessedCode, "Blessed[Ref[Code]]"},
	{BlessedGlob, "Blessed[Ref[Glob]]"}, {Object, "Object"}, {Void, "Void"},
}

func (m Members) String() string {
	if m == 0 {
		return "None"
	}
	if m&Scalar == Scalar {
		return "Scalar"
	}
	if m&(dirty|numericLeaf) != 0 {
		m |= Str
	}
	var out []string
	for _, n := range names {
		if m&n.m == n.m {
			out = append(out, n.name)
			m &^= n.m
		}
	}
	return strings.Join(out, " | ")
}

// value is what is known of one scalar, and goes with it wherever it is copied: its members, and the places that its
// references lead to. Place 0 among them is any that outside code can reach. A reference with no place said leads
// there too, so a rule that says nothing of it is only wide.
type value struct {
	Members
	to places
	// is has the classes of the objects among them and those that the strings name, as the places of cell.class. A value that
	// has some of asNames and says no class may be of any, or name any.
	is places
}

// asNames is the members that have a class or may name one.
const asNames = Blessed | strLeaf | numericLeaf | DualVar

// Beside the classes of a value: noClass where nothing has said one yet, and numbers for a number, which a class may have
// for a name.
const (
	noClass varID = 1
	numbers varID = 2
)

// leading is the members that lead to a place. A pattern leads to nothing that a program can reach, and a glob to the sub
// that has its name.
const leading = Ref&^Regex | Glob

var nowhere = placeOf(0)

// manyPlaces stands beside place 0 for the places that a value led to when they were too many to say. It is no other.
const manyPlaces varID = 1

// anywhere is whether v may lead to a place that is not known.
func (v value) anywhere() bool {
	return v.Members&leading != 0 && (v.to == "" || v.to.at(0) == 0)
}

// or is what is known of a scalar that is a or b.
func (v value) or(w value) value {
	out := value{Members: v.Members | w.Members, is: v.names(w)}
	if v.to == w.to && (v.to != "" || out.Members&leading == 0) {
		out.to = v.to
		return out
	}
	if out.to = v.to.and(w.to); out.to == "" {
		return out
	}
	if v.anywhere() || w.anywhere() {
		out.to = out.to.and(nowhere)
	}
	if out.to == nowhere { // said in one way only
		out.to = ""
	}
	return out
}

// names is the classes that v or w says.
func (v value) names(w value) places {
	a, b := v.is, w.is
	if a == "" && b == "" {
		return ""
	}
	if a == "" {
		if v.Members&asNames != 0 {
			return ""
		} else if v.Members&asNumbers != 0 {
			a = placeOf(numbers)
		}
	}
	if b == "" {
		if w.Members&asNames != 0 {
			return ""
		} else if w.Members&asNumbers != 0 {
			b = placeOf(numbers)
		}
	}
	return allClasses(a, b)
}

// allClasses is both of a and b, sets of classes that say some, or none at all where those are too many.
func allClasses(a, b places) places {
	switch out := a.and(b); {
	case out.len() > maxPlaces:
		return ""
	case out.len() > 1 && out.has(noClass):
		return out.without(noClass)
	default:
		return out
	}
}

// with is v, which may also be one of m.
func (v value) with(m Members) value { return v.or(value{Members: m}) }

// of is a value of the members m that leads where v does, as a copy or the object that bless makes of it.
func (v value) of(m Members) value {
	out := value{Members: m}
	if m&leading != 0 {
		out.to = v.to
	}
	switch says := asNames | asNumbers; {
	case m&says == asNumbers&m && m&says != 0 && v.Members&asNames != 0: // what named a class is ruled out
		out.is = placeOf(numbers)
	case m&says != 0 && v.Members&says != 0: // of a number too, or a join would say that it may name any
		out.is = v.is
	}
	return out
}

// keep is what is left of v after a test that lets only by through.
func (v value) keep(by Members) value { return v.of(whole(v.Members & by)) }

// places is a set of places, by their varID: 4 bytes each, in order. It is a string so that values can be compared.
type places string

func placeOf(vs ...varID) places {
	slices.Sort(vs)
	vs = slices.Compact(vs)
	b := make([]byte, 0, 4*len(vs))
	for _, v := range vs {
		b = binary.BigEndian.AppendUint32(b, uint32(v))
	}
	return places(b)
}

func (p places) len() int { return len(p) / 4 }

func (p places) at(i int) varID {
	return varID(uint32(p[4*i])<<24 | uint32(p[4*i+1])<<16 | uint32(p[4*i+2])<<8 | uint32(p[4*i+3]))
}

func (p places) all() []varID {
	out := make([]varID, p.len())
	for i := range out {
		out[i] = p.at(i)
	}
	return out
}

func (p places) has(v varID) bool {
	i := sort.Search(p.len(), func(i int) bool { return p.at(i) >= v })
	return i < p.len() && p.at(i) == v
}

// and is the places of both.
func (p places) and(q places) places {
	switch {
	case p == q || q == "":
		return p
	case p == "":
		return q
	}
	if len(q) > len(p) {
		p, q = q, p
	}
	i, j := 0, 0
	for i < len(p) && j < len(q) { // mostly nothing is new
		switch a, c := p[i:i+4], q[j:j+4]; {
		case a == c:
			i, j = i+4, j+4
		case a < c:
			i += 4
		default:
			return p.merged(q)
		}
	}
	if j == len(q) {
		return p
	}
	return p.merged(q)
}

func (p places) merged(q places) places {
	b := make([]byte, 0, len(p)+len(q))
	i, j := 0, 0
	for i < len(p) && j < len(q) {
		switch a, c := p[i:i+4], q[j:j+4]; {
		case a == c:
			b = append(b, a...)
			i, j = i+4, j+4
		case a < c:
			b = append(b, a...)
			i += 4
		default:
			b = append(b, c...)
			j += 4
		}
	}
	return places(append(append(b, p[i:]...), q[j:]...))
}

func (v value) none() bool { return v.Members == 0 }

// Type is the type of one value, or of a list of values where list is not nil; the value is none then. The zero Type is
// None: no value ever arrives.
type Type struct {
	value
	list *list
}

// maxPositions is how many positions a list keeps; what is past them is joined into its rest. It is a part of the rules:
// another number gives other types.
const maxPositions = 8

// list is the type of a list: its first sure positions are always there, the others in at may be absent, and any number
// of rest may follow; rest is empty where none do. It is not changed once made.
type list struct {
	at   []value
	sure int
	rest value
	// loose is, for what an array has, whether something may have moved its elements: it says
	// nothing else then, until the array is assigned to.
	loose bool
}

func one(m Members) Type { return single(value{Members: m}) }

func single(v value) Type { return Type{value: v} }

// anyOf is a list of any number of values that are each v.
func anyOf(v value) Type { return Type{list: &list{rest: v}} }

// anyList is the widest type of a list: any number of values.
var anyList = anyOf(value{Members: Scalar})

func (t Type) none() bool { return t.list == nil && t.value.none() }

// values is t as a list: one value where it is none, and nothing for Void.
func (t Type) values() list {
	switch {
	case t.list != nil:
		return *t.list
	case t.Members == Void:
		return list{}
	}
	return list{at: []value{t.of(t.Members &^ Void)}, sure: 1}
}

func (t Type) String() string {
	if t.list == nil {
		return t.Members.String()
	}
	l := *t.list
	for l.sure < len(l.at) && l.at[len(l.at)-1].Members == l.rest.Members { // both ways hold the same lists
		l.at = l.at[:len(l.at)-1]
	}
	var out []string
	for i, v := range l.at {
		s := v.String()
		if i >= l.sure {
			s += "?"
		}
		out = append(out, s)
	}
	if !l.rest.none() {
		out = append(out, l.rest.String()+"...")
	}
	return "List[" + strings.Join(out, ", ") + "]"
}

func same(a, b Type) bool {
	if a.list == b.list {
		return a.value == b.value
	}
	return a.list != nil && b.list != nil && a.list.sure == b.list.sure && a.list.loose == b.list.loose && a.list.rest == b.list.rest && slices.Equal(a.list.at, b.list.at)
}

// join is the type of what is an a or a b.
func join(a, b Type) Type {
	switch {
	case a.none() || same(a, b):
		return b
	case b.none():
		return a
	case a.list == nil && b.list == nil && (a.Members == Void) == (b.Members == Void):
		return single(a.or(b.value))
	}
	return joinLists(a.values(), b.values()).typ()
}

// joinLists joins two lists, each position of one with that of the other. A position that only one of the lists surely has may be absent.
func joinLists(a, b list) list {
	if a.loose || b.loose {
		return list{loose: true}
	}
	n := max(len(a.at), len(b.at))
	out := list{at: make([]value, n), sure: min(a.sure, b.sure), rest: a.rest.or(b.rest)}
	for i := range n {
		out.at[i] = a.position(i).or(b.position(i))
	}
	return out.plain()
}

// plain is l without the positions that rest says as well, so that a list is written in one way only.
func (l list) plain() list {
	for n := len(l.at); n > l.sure && l.at[n-1] == l.rest; n-- {
		l.at = l.at[: n-1 : n-1]
	}
	return l
}

// position is what l has at position i where it is that long, none where it never is.
func (l list) position(i int) value {
	if i < len(l.at) {
		return l.at[i]
	}
	return l.rest
}

// take is what position i of l gives: Undef too where that may be absent.
func (l list) take(i int) value {
	if i < l.sure {
		return l.at[i]
	}
	return l.position(i).with(Undef)
}

// all is what any value of l is.
func (l list) all() value {
	v := l.rest
	for _, p := range l.at {
		v = v.or(p)
	}
	return v
}

// last is what l is as one scalar.
func (l list) last() value {
	if n := len(l.at); l.rest.none() && l.sure == n && n > 0 {
		return l.at[n-1]
	}
	return l.all().with(Undef)
}

func (l list) typ() Type {
	if len(l.at) > maxPositions {
		for _, v := range l.at[maxPositions:] {
			l.rest = l.rest.or(v)
		}
		l.at = l.at[:maxPositions:maxPositions]
		l.sure = min(l.sure, maxPositions)
	}
	l = l.plain()
	return Type{list: &l}
}

// inARow is the list that gives each of parts, one after another. Where one may end early, what follows it is put after
// each length it may have, and the lists are joined.
func inARow(parts ...Type) Type {
	var all list
	for _, p := range parts {
		if p.none() {
			return Type{}
		}
		if p.list == nil && p.Members != Void && !all.loose && all.rest.none() && all.sure == len(all.at) && all.sure < maxPositions {
			if all.at == nil {
				all.at = make([]value, 0, min(len(parts), maxPositions))
			}
			all.at, all.sure = append(all.at, p.of(p.Members&^Void)), all.sure+1 // nothing else has this list yet
			continue
		}
		next := p.values()
		if !all.rest.none() {
			more := next.all()
			all.rest = all.rest.or(more)
			at := slices.Clone(all.at)
			for i := all.sure; i < len(at); i++ { // it may have ended before
				at[i] = at[i].or(more)
			}
			all.at = at
			continue
		}
		var longer *list
		for n := all.sure; n <= len(all.at); n++ {
			l := list{at: slices.Concat(all.at[:n], next.at), sure: n + next.sure, rest: next.rest}
			if longer != nil {
				l = joinLists(*longer, l)
			}
			longer = &l
		}
		all = *longer.typ().list
	}
	return all.typ()
}

// declared is t, a type a declaration states for a value given in ctx, as this package has it. A list is any number of
// element, or of scalars where the declaration does not say.
func declared(t, element types.Type, ctx Context) Type {
	has := func(t types.Type) Members {
		m := members(t)
		if m&numLeaf != 0 { // CORE.tpm says Num where perl computes, and what it computes may leave Num
			m |= Inf | NaN
		}
		return m
	}
	if t == types.Unknown || t&(types.Array|types.Hash) != 0 {
		m := has(element)
		switch {
		case ctx != ListContext:
			return one(Scalar)
		case m == 0:
			return anyList
		}
		return anyOf(value{Members: m})
	}
	if t == types.Void {
		if ctx == ListContext {
			return list{}.typ()
		}
		return one(Undef)
	}
	m := has(t)
	if m == 0 {
		m = Scalar
	}
	return one(m)
}

// members is each member of t that a scalar may hold.
func members(t types.Type) Members {
	if t&types.Scalar == types.Scalar { // a glob is a scalar too, which types.Scalar leaves out
		return Scalar
	}
	var m Members
	for _, d := range declaredMembers {
		if t&d.of == d.of {
			m |= d.is
		}
	}
	return m
}

// declaredMembers is each member of types.Type and what it is here. A declaration's ArrayRef may be an object.
var declaredMembers = []struct {
	of types.Type
	is Members
}{
	{types.Undef, Undef}, {types.Boolean, Boolean}, {types.Int, Int}, {types.Num, Num}, {types.Str, Str}, {types.NaN, NaN},
	{types.Inf, Inf}, {types.DualVar, DualVar}, {types.Regex, Regex}, {types.ScalarRef, ScalarRef | BlessedScalar},
	{types.ArrayRef, ArrayRef | BlessedArray}, {types.HashRef, HashRef | BlessedHash}, {types.CodeRef, CodeRef | BlessedCode},
	{types.GlobRef, GlobRef | BlessedGlob}, {types.BlessedRef, Blessed}, {types.Object, Object}, {types.Ref, Ref},
	{types.Glob, Glob},
}

// withAll is t, each value of which may also be v.
func (t Type) withAll(v value) Type {
	if t.list == nil {
		return single(t.or(v))
	}
	if t.list.loose {
		return t
	}
	l := list{sure: t.list.sure, rest: t.list.rest}
	for _, x := range t.list.at {
		l.at = append(l.at, x.or(v))
	}
	if !l.rest.none() {
		l.rest = l.rest.or(v)
	}
	return l.typ()
}

// index is what element i of an array that has the list l is; a negative one counts from the end.
func (l list) index(i int) value {
	if i >= 0 {
		return l.take(i)
	}
	if l.rest.none() && l.sure == len(l.at) {
		if i += len(l.at); i < 0 {
			return value{Members: Undef}
		}
		return l.at[i]
	}
	return l.all().with(Undef)
}

// put is l once v is written at position i: what may not have been there before it is undef.
func (l list) put(i int, v value) Type {
	out := list{sure: max(l.sure, i+1), rest: l.rest}
	for j := range max(len(l.at), i+1) {
		p := l.position(j)
		switch {
		case j == i:
			p = v
		case j < i && j >= l.sure:
			p = p.with(Undef)
		}
		out.at = append(out.at, p)
	}
	return out.typ()
}

// keepAt is l after a test of the element at i of which left is what is left of a value, and by the members that it lets
// through.
func (l list) keepAt(i int, by Members, left func(value) value) Type {
	if l.loose || i < 0 || i >= maxPositions {
		return Type{list: &l}
	}
	if by&Undef == 0 { // it is there
		v := left(l.position(i))
		if v.none() {
			return Type{}
		}
		return l.put(i, v)
	}
	out := list{at: slices.Clone(l.at), sure: l.sure, rest: l.rest}
	v := left(l.position(i))
	switch {
	case v.none() && i < l.sure:
		return Type{}
	case v.none(): // it ends before
		out.at, out.rest = out.at[:min(i, len(out.at))], value{}
	case i < len(out.at):
		out.at[i] = v
	}
	return out.typ()
}

// meets is whether the two have a place in common.
func meets(p, q places) bool {
	for i, j := 0, 0; i < p.len() && j < q.len(); {
		switch a, b := p.at(i), q.at(j); {
		case a == b:
			return true
		case a < b:
			i++
		default:
			j++
		}
	}
	return false
}
