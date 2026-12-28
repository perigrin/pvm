// ABOUTME: The types of the flow analysis: sets of members, and lists with a type to each position, with their joins.
// ABOUTME: They are not types.Type: True and False are members of their own here, and True is an Int.

package flow

import (
	"slices"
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
	strLeaf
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
	// Void is what a call made for its effect gives: it comes back, with nothing. No scalar has it.
	Void

	Int       = intLeaf | True
	Num       = numLeaf | Int
	Str       = strLeaf | Num | Inf | NaN
	Boolean   = True | False
	ScalarRef = scalarRefLeaf | GlobRef
	Blessed   = blessedLeaf | BlessedScalar | BlessedArray | BlessedHash | BlessedCode | BlessedGlob | Object | Regex
	Ref       = refLeaf | ScalarRef | ArrayRef | HashRef | CodeRef | Blessed
	// Scalar is every value one scalar may hold: the widest type of one value.
	Scalar = Undef | Boolean | Str | DualVar | Glob | Ref
)

// whole gives a member that lost a part of its bits all of them back: a test tells the members apart, and not the values
// of one, so an Int that is not True is still an Int.
func whole(m Members) Members {
	for _, f := range [...]struct{ leaf, family Members }{
		{refLeaf, Ref}, {blessedLeaf, Blessed}, {scalarRefLeaf, ScalarRef}, {strLeaf, Str}, {numLeaf, Num}, {intLeaf, Int},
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
	var out []string
	for _, n := range names {
		if m&n.m == n.m {
			out = append(out, n.name)
			m &^= n.m
		}
	}
	return strings.Join(out, " | ")
}

// value is what is known of one scalar, and goes with it wherever it is copied: its members, and nothing else yet.
type value struct{ Members }

// or is what is known of a scalar that is a or b.
func (v value) or(w value) value { return value{v.Members | w.Members} }

func (v value) with(m Members) value { return value{v.Members | m} }

// keep is what is left of v after a test that lets only by through.
func (v value) keep(by Members) value { return value{whole(v.Members & by)} }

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
}

func one(m Members) Type { return single(value{m}) }

func single(v value) Type { return Type{value: v} }

// anyOf is a list of any number of values that are each v.
func anyOf(v value) Type { return Type{list: &list{rest: v}} }

// anyList is the widest type of a list: any number of values.
var anyList = anyOf(value{Scalar})

func (t Type) none() bool { return t.list == nil && t.value.none() }

// values is t as a list: one value where it is none, and nothing for Void.
func (t Type) values() list {
	switch {
	case t.list != nil:
		return *t.list
	case t.Members == Void:
		return list{}
	}
	return list{at: []value{{t.Members &^ Void}}, sure: 1}
}

func (t Type) String() string {
	if t.list == nil {
		return t.Members.String()
	}
	l := *t.list
	for l.sure < len(l.at) && l.at[len(l.at)-1] == l.rest { // both ways hold the same lists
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
	return a.list != nil && b.list != nil && a.list.sure == b.list.sure && a.list.rest == b.list.rest && slices.Equal(a.list.at, b.list.at)
}

// orEach is t where each of its values may be a v instead.
func (t Type) orEach(v value) Type {
	if t.list == nil {
		return join(t, single(v))
	}
	l := *t.list
	l.at = slices.Clone(l.at)
	for i := range l.at {
		l.at[i] = l.at[i].or(v)
	}
	if !l.rest.none() {
		l.rest = l.rest.or(v)
	}
	return l.typ()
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

// joinLists joins position by position. A position that only one of the lists surely has may be absent.
func joinLists(a, b list) list {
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

// take is what position i of l gives: Undef too where the list may end before it.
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
		next := p.values()
		if !all.rest.none() {
			all.rest = all.rest.or(next.all())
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
	if t == types.Unknown || t&(types.Array|types.Hash) != 0 {
		m := members(element)
		switch {
		case ctx != ListContext:
			return one(Scalar)
		case m == 0:
			return anyList
		}
		return anyOf(value{m})
	}
	m := members(t)
	if m&numLeaf != 0 { // CORE.tpm says Num where perl computes, and what it computes may leave Num
		m |= Inf | NaN
	}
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
