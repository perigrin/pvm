// ABOUTME: AnalyzeNode at a node with several readings: each reading is typed, and readings are ruled out by a
// ABOUTME: declared fact in force at the node, then by a type error another lacks; and the strict pragma's errors.

package infer

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// The codes of the errors this file finds. A strict error is perl's own compile error, listed in NodeAnalysis.Strict
// and never used to rule a reading out; call_arity is the refusal code of a call its declared prototype does not take.
const (
	CodeStrictSubs = "strict-subs"
	CodeStrictVars = "strict-vars"
	CodeCallArity  = "call_arity"
	// CodeRefScalarSlot is the refusal code of an operand that is no scalar lvalue where perl takes a reference to one.
	CodeRefScalarSlot = "ref_scalar_slot"
)

// readingFrame is one reading of a node with several readings while it is walked: what it reports, each once, in
// order, and whether a declared fact in force at the node contradicts it.
type readingFrame struct {
	diags       []Diagnostic
	seen        map[Diagnostic]bool
	contradicts bool
	// undecided is whether perl takes this reading or another by a declaration the loader could not see, so that no
	// type error rules it out.
	undecided bool
	// unread is whether this reading is perl's only where an unread import declares the word it turns on.
	unread bool
	// under is whether a node of one reading under this one is so: `ok f(1)` as `f->ok(1)` in `ok f(1) == 3`.
	under bool
	// unlessPackage is whether the word is a call, but where something unread brings a package of its name.
	unlessPackage bool
	// either is whether the word this turns on is not known even as if no unread import brings it, so that no reading is
	// settled on.
	either bool
	// unsure is the errors of seen that only some readings of an undecided node under this one have. perl may take
	// one of the others, so they rule out nothing here either.
	unsure map[Diagnostic]bool
}

// hold keeps d with the reading, once.
func (f *readingFrame) hold(d Diagnostic) {
	delete(f.unsure, d)
	if f.seen[d] {
		return
	}
	f.seen[d] = true
	f.diags = append(f.diags, d)
}

// readings types n's k readings, each from the symbol table as it stands at n, and keeps those ruleOut leaves. One that
// takes a word otherwise than perl does is not walked, unless every one does. What a kept reading reports is reported,
// and what a ruled-out one reports is not; what the kept readings leave a variable, what they find of the nodes under
// them, and what they give the returns of the sub around them, is joined, and so is their type, which is n's. Where
// every kept reading contradicts a declared fact, the reading around n does too. Kept readings that agree settle n.
func (w *nodeWalk[N]) readings(n N, k int) types.Type {
	id := n.ID()
	all := make([]*readingFrame, k)
	var live []int
	for r := range k {
		all[r] = &readingFrame{seen: map[Diagnostic]bool{}}
		w.weighing = append(w.weighing, all[r])
		w.checkSlot(n, r)
		w.checkWord(n, r)
		w.weighing = w.weighing[:len(w.weighing)-1]
		if !all[r].contradicts {
			live = append(live, r)
		}
	}
	if len(live) == 0 {
		live = allReadings(k)
	}
	if len(live) > 1 && w.product*len(live) > maxCombinations {
		return w.cut(n, k)
	}
	w.product *= len(live)
	before := w.walkState
	walked := make([]walkedReading, len(live))
	frames := make([]*readingFrame, len(live))
	var start subReturns
	if w.returns != nil {
		start = *w.returns
	}
	around := w.nodeFacts
	var kept []int
	var agreed agreement
	w.arms(len(live), true, func(i int) bool {
		frames[i] = all[live[i]]
		w.weighing = append(w.weighing, frames[i])
		w.nodeFacts, w.walkState = newNodeFacts(), before
		w.ctx[id] = around.ctx[id]
		t := w.reading(n, live[i])
		walked[i] = walkedReading{t: t, frame: frames[i], facts: w.nodeFacts, state: w.walkState}
		w.nodeFacts, w.walkState = around, before
		w.weighing = w.weighing[:len(w.weighing)-1]
		if w.returns != nil {
			walked[i].returns = *w.returns
			*w.returns = start
		}
		return false
	}, func(ends armEnds) []int {
		kept = ruleOut(frames)
		agreed = agree(kept, walked, ends)
		return kept
	})
	w.product /= len(live)
	if len(kept) > 1 && walked[kept[0]].t == types.Unknown && slices.ContainsFunc(kept, func(r int) bool {
		return nodeRules[ruleText(n.Rule(live[r]))] != rWord
	}) {
		agreed.full = false // they agree only in having no type; a name has none to know
	}
	if slices.ContainsFunc(kept, func(r int) bool { return frames[r].either }) {
		agreed.full = false
	}
	// Of readings that agree, the one that needs nothing from an unread import, or else the first.
	pick := max(0, slices.IndexFunc(kept, func(r int) bool { return !frames[r].unread }))
	guessed := slices.ContainsFunc(kept, func(r int) bool { return w.handleGuessed(n, live[r]) })
	if needNone := slices.DeleteFunc(slices.Clone(kept), func(r int) bool { return frames[r].unread || frames[r].under }); len(needNone) == 1 &&
		frames[needNone[0]].unlessPackage && len(agreed.differ) > 0 {
		// Settled though they differ: only a package nothing read shows would make it another.
		agreed.full, pick = true, slices.Index(kept, needNone[0])
	}
	var kts []types.Type
	var keptFacts []nodeFacts
	var states []walkState
	contradicted := true
	for i, r := range kept {
		at := walked[r]
		kts = append(kts, at.t)
		contradicted = contradicted && at.frame.contradicts
		keptFacts, states = append(keptFacts, at.facts), append(states, at.state)
		for _, d := range at.frame.diags {
			if d.Code == CodeAmbiguous && agreed.full && i != pick {
				continue // n is settled on another, which does not have it
			}
			if d.Severity == Info && d.Unread.Module != "" && slices.ContainsFunc(kept, func(s int) bool { return !frames[s].seen[d] }) {
				continue // what is unread may give perl the reading that has nothing to note
			}
			if typeError(d) && slices.ContainsFunc(kept, func(s int) bool {
				return !hasError(frames[s].diags) || guessed && !frames[s].seen[d]
			}) {
				continue // perl may take the reading that has no error, or, where an import not read decides, not this one
			}
			unsure := at.frame.unsure[d]
			for _, s := range kept {
				unsure = unsure || at.frame.undecided && !frames[s].seen[d]
			}
			w.reportUnder(d, unsure)
		}
		if w.returns != nil {
			if i == 0 {
				*w.returns = at.returns
			} else {
				*w.returns = w.returns.join(at.returns)
			}
		}
	}
	if contradicted {
		w.contradict()
	}
	w.walkState = joinStates(states, n.Span().End)
	if agreed.full { // the settled reading's choices under it go with it
		keptFacts[0], keptFacts[pick] = keptFacts[pick], keptFacts[0]
	}
	w.nodeFacts.take(keptFacts)
	ts := make([]types.Type, k)
	for i, r := range live {
		ts[r] = walked[i].t
	}
	for i := range kept {
		kept[i] = live[kept[i]]
	}
	w.readingTypes[id], w.kept[id], w.settled[id] = ts, kept, unsettled
	switch {
	case agreed.full:
		w.settled[id] = kept[pick]
	case len(agreed.differ) > 0:
		w.ambiguous(n, "this has "+strconv.Itoa(len(kept))+" readings left, and they differ in "+strings.Join(agreed.differ, " and in "))
	}
	if w.settled[id] == unsettled && slices.ContainsFunc(kts, func(t types.Type) bool { return t != kts[0] }) {
		return types.Unknown // perl has one of them, and which is not known, so no error may rest on it
	}
	if agreed.full && slices.Contains(agreed.differ, "type") {
		return types.Unknown // settled as if nothing brings the package, but no error rests on that
	}
	return types.JoinAll(kts...)
}

// nodeFacts is what the walk finds of each node, by the node's identity. Each reading of a node with several is walked
// with facts of its own, so what a reading finds of a subtree another reading shares is seen only if it is kept.
type nodeFacts struct {
	types        map[cst.ID]types.Type
	readingTypes map[cst.ID][]types.Type
	kept         map[cst.ID][]int
	// settled is NodeAnalysis.Settled, and unsettled where that has no entry.
	settled map[cst.ID]int
	parens  map[cst.ID]bool
	// ctx is the context the expression around a node evaluates it in, set before the node is walked. An absent node's
	// is UnknownCtx.
	ctx map[cst.ID]types.Context
	// class is the class a constructor call makes an object of, by the call's node: `Foo->new` is a Foo.
	class map[cst.ID]string
	// possibleUndef marks a declared call whose Undef is possible rather than certain, as declaredCall says.
	possibleUndef map[cst.ID]bool
	// undefAt is the undefAt of the sub a call calls, or of the variable a node reads, by the node.
	undefAt map[cst.ID]int
	// lists is what a call of a sub the walk read, or a list assignment, gives in list context, by its node.
	lists map[cst.ID]listReturn
	// names is what each node that names a variable or a sub names where the walk read it, for the lookups by position.
	names map[cst.ID]nodeName
	// numbers marks a bit operator that surely takes its operands as numbers, as bitForm says.
	numbers map[cst.ID]bool
}

func newNodeFacts() nodeFacts {
	return nodeFacts{
		types: map[cst.ID]types.Type{}, readingTypes: map[cst.ID][]types.Type{}, kept: map[cst.ID][]int{},
		settled: map[cst.ID]int{},
		parens:  map[cst.ID]bool{}, ctx: map[cst.ID]types.Context{}, class: map[cst.ID]string{},
		possibleUndef: map[cst.ID]bool{}, undefAt: map[cst.ID]int{}, lists: map[cst.ID]listReturn{}, names: map[cst.ID]nodeName{},
		numbers: map[cst.ID]bool{},
	}
}

// take puts in f what the readings kept, whose facts are from, find of the nodes under them. Where two differ on a
// node, its types are joined and what either keeps is kept; whichever comes first, the result is the same, but for
// the reading a node is settled on, which is the first's.
func (f *nodeFacts) take(from []nodeFacts) {
	takeMap(&f.types, from, func(g nodeFacts) map[cst.ID]types.Type { return g.types }, types.Join)
	takeMap(&f.readingTypes, from, func(g nodeFacts) map[cst.ID][]types.Type { return g.readingTypes },
		func(a, b []types.Type) []types.Type {
			out := make([]types.Type, len(a))
			for i := range a {
				out[i] = types.Join(a[i], b[i])
			}
			return out
		})
	takeMap(&f.kept, from, func(g nodeFacts) map[cst.ID][]int { return g.kept }, func(a, b []int) []int {
		out := append(slices.Clone(a), b...)
		slices.Sort(out)
		return slices.Compact(out)
	})
	takeMap(&f.settled, from, func(g nodeFacts) map[cst.ID]int { return g.settled },
		func(a, _ int) int { return a })
	either := func(a, b bool) bool { return a || b }
	takeMap(&f.parens, from, func(g nodeFacts) map[cst.ID]bool { return g.parens }, either)
	takeMap(&f.possibleUndef, from, func(g nodeFacts) map[cst.ID]bool { return g.possibleUndef }, either)
	takeMap(&f.numbers, from, func(g nodeFacts) map[cst.ID]bool { return g.numbers }, func(a, b bool) bool { return a && b })
	takeMap(&f.undefAt, from, func(g nodeFacts) map[cst.ID]int { return g.undefAt }, func(a, _ int) int { return a })
	takeMap(&f.lists, from, func(g nodeFacts) map[cst.ID]listReturn { return g.lists }, func(a, b listReturn) listReturn { return a.join(b, 0, 0) })
	takeMap(&f.names, from, func(g nodeFacts) map[cst.ID]nodeName { return g.names }, func(a, _ nodeName) nodeName { return a })
	takeMap(&f.ctx, from, func(g nodeFacts) map[cst.ID]types.Context { return g.ctx },
		func(a, b types.Context) types.Context { return min(a, b) })
	takeMap(&f.class, from, func(g nodeFacts) map[cst.ID]string { return g.class }, func(a, b string) string {
		if a != b {
			return ""
		}
		return a
	})
}

// takeMap sets in *to, for each node one of from's maps holds, what they hold for it, merged where several do. It uses
// up from's maps: the larger of them and *to takes in the smaller, so a node nested in many readings is not copied at each.
func takeMap[V any](to *map[cst.ID]V, from []nodeFacts, of func(nodeFacts) map[cst.ID]V, merge func(a, b V) V) {
	found := of(from[0])
	for _, f := range from[1:] {
		for id, v := range of(f) {
			if was, ok := found[id]; ok {
				v = merge(was, v)
			}
			found[id] = v
		}
	}
	if len(*to) > len(found) {
		maps.Copy(*to, found)
		return
	}
	for id, v := range *to {
		if _, ok := found[id]; !ok {
			found[id] = v
		}
	}
	*to = found
}

// allReadings is the indices of k readings.
func allReadings(k int) []int {
	out := make([]int, k)
	for r := range out {
		out[r] = r
	}
	return out
}

// reportUnder reports d, found by a reading kept at a node under the walk, to the reading around that node, if any.
func (w *nodeWalk[N]) reportUnder(d Diagnostic, unsure bool) {
	k := len(w.weighing)
	if k == 0 || !unsure || w.weighing[k-1].seen[d] {
		w.report(d)
		return
	}
	w.report(d)
	f := w.weighing[k-1]
	if f.unsure == nil {
		f.unsure = map[Diagnostic]bool{}
	}
	f.unsure[d] = true
}

// ruleOut is the readings, by index, left at a node whose readings walked as frames says: those no declared fact
// contradicts and, of those, the undecided ones and the ones with no type error that another of them lacks, or all of
// them where that leaves none. Where every reading is contradicted, all are left, so that the error of the contradiction is
// reported whichever holds it. The readings left tie.
func ruleOut(frames []*readingFrame) []int {
	var consistent []int
	for r, f := range frames {
		if !f.contradicts {
			consistent = append(consistent, r)
		}
	}
	if len(consistent) == 0 {
		return allReadings(len(frames))
	}
	var clean []int
	for _, r := range consistent {
		own := false
		for _, d := range frames[r].diags {
			for _, s := range consistent {
				own = own || typeError(d) && !frames[r].unsure[d] && !frames[s].seen[d]
			}
		}
		if !own || frames[r].undecided {
			clean = append(clean, r)
		}
	}
	if len(clean) == 0 {
		return consistent
	}
	return clean
}

// hasError is whether diags holds an error of perl's, a strict one aside: those are held apart, in Strict.
func hasError(diags []Diagnostic) bool {
	return slices.ContainsFunc(diags, func(d Diagnostic) bool { return d.Severity == Error && !strictError(d) })
}

// typeError is whether d may rule a reading out: an Error, and neither a strict error, which never does, nor a declared
// fact's contradiction, which rules out before any type error is weighed.
// A Warning an option turns on rules nothing out, so no option changes which readings are kept.
func typeError(d Diagnostic) bool {
	return d.Severity == Error && d.Code != CodeCallArity && !strictError(d)
}

// strictError is whether d is an error of the strict pragma.
func strictError(d Diagnostic) bool {
	return d.Code == CodeStrictSubs || d.Code == CodeStrictVars
}

// contradict marks the reading being weighed as contradicting a declared fact in force where the walk is.
func (w *nodeWalk[N]) contradict() {
	if k := len(w.weighing); k > 0 {
		w.weighing[k-1].contradicts = true
	}
}

// declared is a declaration of a sub: its prototype, parens included, "" where it has none or it is not known, its
// name as perl's errors give it, the byte it is in force from, whether it gives the sub a body, as a definition and an
// import do, whether it is lexical, whether its prototype is written in parentheses after its name, which the signatures
// feature makes a signature, and whether this file declares it without `:lvalue`, so that its call is no lvalue. maybe is
// where perl may not have it: only some of the readings left at a node declare it so, or it is not known in which package
// a cut node does.
type declared struct {
	proto, name                          string
	pos                                  int
	body, lexical, parens, rvalue, maybe bool
	// signature is whether the loader marks the prototype as one that may be a signature.
	signature bool
}

// ownImports are the modules whose subs are made in the package that uses them; another module exports its own. A
// BEGIN block is the loader's name for one too.
var ownImports = map[string]bool{"constant": true, "subs": true, "BEGIN": true}

// declaredSub is the declaration in force at byte pos of the sub name, as perl has it there: a lexical sub in scope,
// else one in CORE::GLOBAL that takes a builtin's place, where no import of the package's does or may, else the latest of an
// import the loader declares in the package in force, a sub this file declares in it, a sub a loaded module defines by
// that qualified name, and a function of perl's own builtin::. One without a body, `sub f($$);`, changes nothing where
// the sub has a body: perl 5.42.0 only warns "Prototype mismatch". A sub is declared from the end of its body, so its
// own prototype does not hold inside it: perl 5.42.0 compiles `sub f($$) { f(1) }` unless a `sub f($$);` comes before it.
func (w *nodeWalk[N]) declaredSub(name string, pos int) (d declared, ok bool) {
	if name == "" {
		return d, false
	}
	name = colons(name)
	q := qualify(name, w.pkg)
	var all []declared
	if sym, found := w.lexicalSub(name, pos); found {
		if sym.our == "" {
			return declared{proto: sym.proto, name: name, pos: int(sym.EndByte), lexical: true, parens: sym.parens}, true
		}
		name, q = sym.our, sym.our
	}
	i, found := w.imported(name, pos)
	if g, global := w.override(name, pos); global && !(found && i.Overrides()) {
		return declared{proto: g.Prototype, name: "CORE::GLOBAL::" + name, pos: g.Pos, body: true, signature: g.MaybeSignature}, true
	}
	if found {
		full := q
		// A file, `require './lib.pl'`, is no package: its subs are made in the one that requires it.
		if !ownImports[i.Module] && !strings.HasSuffix(i.Module, ".pl") {
			full = qualify(bareName(q), i.Module)
		}
		all = append(all, declared{proto: i.Prototype, name: full, pos: i.Pos, body: i.Module != "subs", signature: i.MaybeSignature})
	}
	all = append(all, w.subs[q]...)
	if strings.HasPrefix(q, "builtin::") {
		if proto, found := load.Builtins()[q]; found {
			all = append(all, declared{proto: proto, name: q, body: true})
		}
	}
	if w.opts.Loaded != nil {
		for _, s := range w.opts.Loaded.Defined {
			if s.Name == q {
				all = append(all, declared{proto: s.Prototype, name: q, pos: s.Pos, body: true, signature: s.MaybeSignature})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b declared) int { return a.pos - b.pos })
	for _, c := range all {
		if c.pos <= pos && (c.body || !d.body) {
			d, ok = c, true
		}
	}
	return d, ok
}

// overriding is the sub that perl may call for the builtin name at byte pos: an import of the package's that takes a
// builtin's place, else the one in CORE::GLOBAL.
func (w *nodeWalk[N]) overriding(name string, pos int) (load.Decl, bool) {
	if d, ok := w.imported(name, pos); ok && d.Overrides() {
		return d, true
	}
	return w.override(name, pos)
}

// override is the latest sub declared in CORE::GLOBAL before byte pos that perl calls for the builtin name in every package.
func (w *nodeWalk[N]) override(name string, pos int) (found load.Decl, ok bool) {
	if w.opts.Loaded == nil {
		return found, false
	}
	for _, d := range w.opts.Loaded.Decls {
		if d.Replaces && d.Pos <= pos && qualify(colons(d.Name), d.Package) == "CORE::GLOBAL::"+name {
			found, ok = d, true
		}
	}
	return found, ok
}

// colons is name with perl's old package separator, `main'f`, written `main::f`.
func colons(name string) string { return strings.ReplaceAll(name, "'", "::") }

// gap is whether something the loader could not read, after byte from and no later than pos, may have declared the sub
// name or changed it: an import, a BEGIN block, a use perl refuses; or, for a sub of another package, a loaded module,
// since the loader lists no gap in what one defines. An import whose hints alone are unread, `use Test::More`, is none.
func (w *nodeWalk[N]) gap(name string, from, pos int) bool {
	if d, _ := w.declaredSub(name, pos); d.maybe {
		return true
	}
	l := w.opts.Loaded
	if l == nil {
		return from < 0
	}
	if from < 0 && strings.Contains(strings.TrimSuffix(name, "::"), "::") && len(l.Loaded) > 0 {
		return true
	}
	if slices.ContainsFunc(l.Errors, func(e *load.CompileError) bool { return from < e.Pos && e.Pos <= pos }) {
		return true
	}
	return len(w.unread(name, from, pos)) > 0
}

// unread is what the loader could not read, after byte from and no later than pos, that may declare the sub name. One whose
// hints alone are unread declares none.
func (w *nodeWalk[N]) unread(name string, from, pos int) []load.Unread {
	var out []load.Unread
	for _, u := range w.opts.Loaded.Unread {
		if !u.Hints && from < u.Pos && u.Pos <= pos && (u.Name == "" || bareName(u.Name) == bareName(name)) {
			out = append(out, u)
		}
	}
	return out
}

// slotAnswer is what perl reads a word in a handle slot as.
type slotAnswer int

const (
	// slotUnknown: it turns on a declaration the loader could not see.
	slotUnknown slotAnswer = iota
	// slotCall: a sub's call, or another word that is no handle.
	slotCall
	// slotHandle: the filehandle, `sort`'s comparing sub, or the object of `new Foo`.
	slotHandle
)

// slot is the word reading r of n takes for a handle, `STDERR` in `print STDERR 1`, with the operator before it and
// what follows it. The slot is the grammar's: an indirob that is a child of a listop; every other rule's indirob
// follows a sigil, `$` or `&` (TestHandleSlotIsEveryRulesIndirob). `new Foo (1)` meets its call reading one node up, so
// a reading that is a listop alone is that listop's, where each of its readings takes the word so.
func (w *nodeWalk[N]) slot(n N, r int) (op, word, next N, ok bool) {
	if n.Symbol() != "listop" {
		if n.Readings() < 2 || n.Children(r) != 1 || n.Child(r, 0).Symbol() != "listop" {
			return op, word, next, false
		}
		l := n.Child(r, 0)
		for s := range l.Readings() {
			if op, word, next, ok = w.slot(l, s); !ok {
				break
			}
		}
		return op, word, next, ok
	}
	for i := 1; i+1 < n.Children(r); i++ {
		if word = n.Child(r, i); word.Symbol() == "indirob" {
			t := w.text(word)
			return n.Child(r, 0), word, n.Child(r, i+1), t != "" && (t[0] == ':' || wordStart(t[0]))
		}
	}
	return op, word, next, false
}

// handleGuessed is whether reading r of n takes a word for a handle that an import not read may declare: `use Dyn; print
// bar $u` is print(bar($u)) to perl where Dyn exports bar, so no error may rest on what the slots are.
func (w *nodeWalk[N]) handleGuessed(n N, r int) bool {
	_, word, _, ok := w.slot(n, r)
	return ok && !startPackages[w.text(word)] && w.gap(w.text(word), -1, word.Span().Start)
}

// wordStart is whether c begins a perl identifier.
func wordStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// slotReads is what perl reads word as, after op and before next, as 5.42.0's toke.c decides it
// (TestHandleGridKeepsPerlsReading):
//   - a call after a builtin CORE.tpm gives no such slot (types.Signature.Invocant), `die bar (1)`;
//   - a call where a sub of its name is declared before it, `sub bar {1} print bar 1`;
//   - a call where a `(` follows it with no space, `print STDERR("x")`;
//   - else the handle, `print STDERR ($x)`, unless the word after it may be a class, `print bar Foo 1`, or a gap in what
//     the loader read may have declared it.
//
// `sort` names the sub that compares in its slot, declared or not, so only `sort(bar(1))` is a call. The object of
// `new Foo (1)` is a call where Foo is a sub, and an object where it is a package. Where it is neither, perl 5.42.0
// calls `new` if that is a sub, and has the object if not.
//
// With settle set, it is as if each unread import brings the subs its list names and nothing else, which rules no
// reading out; it is slotUnknown where perl may not run that import.
func (w *nodeWalk[N]) slotReads(op, word, next N, settle bool) slotAnswer {
	sp, text := word.Span(), w.text(word)
	d, isSub := w.declaredSub(text, sp.Start)
	isSub = isSub && !d.maybe
	brought := slotHandle
	if settle {
		brought = w.brought(text, sp.Start)
	}
	if strings.HasPrefix(op.Symbol(), "METHCALL") {
		_, isNew := w.declaredSub(w.text(op), sp.Start)
		loaded := w.loads(text, sp.Start)
		switch {
		case isSub:
			return slotCall
		case loaded && (w.defines(text, sp.Start) || !isNew && !w.gap(w.text(op), -1, sp.Start)):
			return slotHandle
		case brought != slotHandle:
			return brought
		case !settle && w.gap(text, -1, sp.Start):
			return slotUnknown
		case w.namesPackage(text, sp.Start):
			return slotHandle
		case loaded, !settle && w.mayBePackage(text, sp.Start), isNew && w.mayBeNamed(text, sp.Start):
			return slotUnknown // a file need not have the package it is named for, nor text that looks to name one
		case isNew:
			return slotCall
		}
		return slotHandle
	}
	name := strings.TrimPrefix(w.text(op), "CORE::")
	sigs := w.core.builtin(name)
	opens := w.src[sp.End] == '('
	at := next.Span().Start
	switch {
	case len(sigs) > 0 && !slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Invocant != nil }):
		return slotCall
	case name == "sort" && !(opens && op.Symbol() == "FUNC"):
		return slotHandle
	case isSub || opens:
		return slotCall
	case at < len(w.src) && wordStart(w.src[at]), !settle && w.gap(text, -1, sp.Start):
		return slotUnknown
	}
	return brought
}

// brought is what the lists of the imports the loader could not read, before byte pos, make of the word name:
// slotCall where one names it, and slotHandle where none does. It is slotUnknown where the file may declare the word,
// where only an import perl may not run names it, by a condition or in a BEGIN block the loader could not read, and where
// a list is not all literal words, unless perl starts with a handle of the name. A list that names the module itself, as
// `use parent 'Foo'`, names no sub. A `use` perl dies at is an import too, of the package in force.
func (w *nodeWalk[N]) brought(name string, pos int) slotAnswer {
	if d, _ := w.declaredSub(name, pos); d.maybe {
		return slotUnknown
	}
	l := w.opts.Loaded
	if l == nil {
		return slotHandle
	}
	unread := w.unread(name, -1, pos)
	if e := l.Error; e != nil && e.Pos <= pos {
		unread = append(unread, load.Unread{Module: e.Module, Pos: e.Pos, Package: w.pkg})
	}
	unsure := map[int]bool{} // by where the statement ends
	for _, u := range unread {
		unsure[u.Pos] = unsure[u.Pos] || u.Module == "BEGIN" || u.Conditional
	}
	q := qualify(colons(name), w.pkg)
	answer := slotHandle
	for _, u := range unread {
		if !slices.ContainsFunc(w.brings[u.Pos], func(s string) bool { return s != u.Module && qualify(s, u.Package) == q }) {
			if w.partly[u.Pos] && !startPackages[name] {
				answer = slotUnknown
			}
			continue
		}
		if !unsure[u.Pos] {
			return slotCall
		}
		answer = slotUnknown
	}
	return answer
}

// startPackages are the packages and handles perl 5.42.0 has before it reads a file, each one in its symbol table.
var startPackages = map[string]bool{
	"CORE": true, "CORE::GLOBAL": true, "DB": true, "DynaLoader": true, "Exporter": true, "IO": true,
	"IO::File": true, "IO::Handle": true, "IO::Seekable": true, "Internals": true, "PerlIO": true,
	"PerlIO::Layer": true, "Regexp": true, "Tie": true, "Tie::Hash": true, "Tie::Hash::NamedCapture": true,
	"UNIVERSAL": true, "builtin": true, "constant": true, "main": true, "mro": true, "re": true, "utf8": true,
	"version": true,
	"ARGV":    true, "STDERR": true, "STDIN": true, "STDOUT": true,
}

// mainHandles are the handles perl 5.42.0 has at the start in main alone; it keeps STDERR's kind there from any package.
var mainHandles = map[string]bool{"stderr": true, "stdin": true, "stdout": true}

// pragmas are the modules that, on perl 5.42.0, bring no package but one of pragmas or pragmaPackages.
var pragmas = map[string]bool{
	"bytes": true, "constant": true, "feature": true, "integer": true, "lib": true, "strict": true, "subs": true,
	"utf8": true, "vars": true, "warnings": true, "warnings::register": true,
}

// pragmaPackages are the packages a pragma's own code names.
var pragmaPackages = map[string]bool{"Carp": true, "Config": true}

// mayBePackage is whether a module loaded before byte pos may have the package name, though nothing read shows that it
// does: the loader lists the subs a module defines, not each package it names. After a pragma alone the packages are
// known.
func (w *nodeWalk[N]) mayBePackage(name string, pos int) bool {
	l := w.opts.Loaded
	if l == nil {
		return true
	}
	loaded := slices.Clone(l.Loaded)
	for _, d := range l.Defined {
		if k := strings.LastIndex(d.Name, "::"); k >= 0 {
			loaded = append(loaded, d.Name[:k])
		}
	}
	name = strings.TrimSuffix(fromMain(name), "::")
	return len(loaded) > 0 && (pragmas[name] || pragmaPackages[name] ||
		w.firstLoad <= pos && slices.ContainsFunc(loaded, func(m string) bool { return !pragmas[m] }))
}

// loads is whether the file may load the module name before byte pos: the loader lists it, but not from what byte, or a
// condition that is not known decides it.
func (w *nodeWalk[N]) loads(name string, pos int) bool {
	name = strings.TrimSuffix(fromMain(name), "::")
	l := w.opts.Loaded
	return l != nil && (slices.Contains(l.Loaded, name) && w.firstLoad <= pos || slices.ContainsFunc(l.Unread, func(u load.Unread) bool {
		return u.Pos <= pos && u.Module == name && u.Conditional
	}))
}

// defines is whether a module loaded before byte pos defines a sub in the package name.
func (w *nodeWalk[N]) defines(name string, pos int) bool {
	name = strings.TrimSuffix(fromMain(name), "::")
	return slices.ContainsFunc(w.opts.Loaded.Defined, func(d load.Decl) bool { return d.Pos <= pos && strings.HasPrefix(d.Name, name+"::") })
}

// namesPackage is whether perl has a package or a handle name at byte pos: it starts with it, the file names it before
// pos, a module loaded before it defines a sub in it, or it is a module, not read, that a use before it loads. Of one
// that was read what it defines tells.
func (w *nodeWalk[N]) namesPackage(name string, pos int) bool {
	name = strings.TrimSuffix(fromMain(name), "::")
	under := func(s string) bool { return s == name || strings.HasPrefix(s, name+"::") }
	if at, ok := w.packages[name]; ok && at < pos || startPackages[name] || w.pkg == "main" && mainHandles[name] {
		return true
	}
	for v := range w.useVars {
		if strings.HasPrefix(v[1:], name+"::") {
			return true
		}
	}
	l := w.opts.Loaded
	return l != nil && (w.defines(name, pos) || slices.ContainsFunc(l.Unread, func(u load.Unread) bool {
		return u.Pos <= pos && under(u.Module) && !u.Conditional && !slices.Contains(l.Loaded, u.Module)
	}))
}

// fromMain is a qualified name without the main:: it may start with: `main::Foo::x` and `::Foo::x` are Foo::x.
func fromMain(name string) string {
	return strings.TrimPrefix(strings.TrimPrefix(colons(name), "main::"), "::")
}

// notePackage notes in w.packages each package that name, at byte pos, is in, and with whole the one it is.
func (w *nodeWalk[N]) notePackage(name string, pos int, whole bool) {
	name = fromMain(name)
	if whole && name != "" {
		name += "::"
	}
	for i := 0; ; i += 2 {
		k := strings.Index(name[i:], "::")
		if k < 0 {
			return
		}
		i += k
		if at, ok := w.packages[name[:i]]; !ok || pos < at {
			w.packages[name[:i]] = pos
		}
	}
}

// interpolated is an escape, or a variable in a package, in a string that interpolates.
var interpolated = regexp.MustCompile(`\\(?s:.)|[$@]#?\{?((?:\w*::)+\w*)`)

// useVersion is the version of `use v5.42` or `use 5.042`, which loads pragmas alone.
var useVersion = regexp.MustCompile(`^v?[0-9]`)

// readsHandle is a readline of a handle by name, `<FH>`.
var readsHandle = regexp.MustCompile(`^<([\w:]+)>$`)

// symbolic is what stands before a string that names what it dereferences, `*{"Foo::x"} = sub {}`.
var symbolic = regexp.MustCompile(`[*$@%&]\s*\{\s*$`)

// doubt is text of the file, from byte at on, that may name a package in a way not read for certain. One with code in
// it, `"@{[close(Foo)]}"`, may do so by the name of a handle alone.
type doubt struct {
	at   int
	text string
	code bool
}

// mayBeNamed is whether text of the file that starts before byte pos may name the package name.
func (w *nodeWalk[N]) mayBeNamed(name string, pos int) bool {
	if w.doubted == nil {
		w.doubted = map[string]int{}
		for _, d := range w.doubts {
			w.noteDoubted(d, d.text)
			if strings.Contains(d.text, "'") { // a quote too, `s'a'Foo::x()'e`, so the text is read both ways
				w.noteDoubted(d, oldSeparator.ReplaceAllString(d.text, "$1::"))
			}
		}
	}
	at, ok := w.doubted[strings.TrimSuffix(fromMain(name), "::")]
	return ok && at < pos
}

// noteDoubted notes in w.doubted each package text, that of d, may name: what is before a `::`, and in code a name alone.
func (w *nodeWalk[N]) noteDoubted(d doubt, text string) {
	for _, m := range qualified.FindAllString(text, -1) {
		m = fromMain(strings.TrimPrefix(m, "::"))
		for i := 0; i <= len(m); i++ {
			if strings.HasPrefix(m[i:], "::") || i == len(m) && d.code {
				if at, ok := w.doubted[m[:i]]; !ok || d.at < at {
					w.doubted[m[:i]] = d.at
				}
			}
		}
	}
}

// qualified is a name, with its packages.
var qualified = regexp.MustCompile(`(?:::)?[\w\x{80}-\x{10FFFF}]+(?:::[\w\x{80}-\x{10FFFF}]+)*(?:::)?`)

// oldSeparator is a name's part before perl's old package separator, `Foo'x`.
var oldSeparator = regexp.MustCompile(`(\w)'\b`)

// literalOp is a quote-like literal's operator and delimiter, a letter only after a space, `s a...a...a`. quoteCode is
// what runs as code in one that interpolates or matches: a block, `@{[f()]}` or `(?{f()})`, or a subscript,
// `$x[tell(Foo)]`, but for a simpleSubscript, a name, a number or a variable, which runs nothing.
var (
	literalOp       = regexp.MustCompile(`^(?:(qq|qx|qr|qw|q|m|s|tr|y)(?:\s*([^\w\s])|\s+(\w))|([/?"'` + "`" + `<]))`)
	quoteCode       = regexp.MustCompile(`[$@][$#]*\s*(?:\^?[\w:']+|[^\w\s\[{(])?(?:->)*[@%$#]*[\[{]|\(\?\??\{`)
	simpleSubscript = regexp.MustCompile(`\{\s*-?[\w:^]+\s*\}|\[\s*-?\w+\s*\]|[\[{]\s*\$\w+\s*[\]}]`)
	// escape is a backslash and what it escapes, but for the variable `$\` before its subscript, `$\[f()]`
	escape = regexp.MustCompile(`(\$)\\([\[{])|\\(?s:.)`)
)

// noteQuoted notes what text, a quote-like literal at byte pos, names a package by. One that interpolates names each
// variable in it for certain only where all of it is plain: no code, no pattern's comment, no quote inside `s`.
func (w *nodeWalk[N]) noteQuoted(text string, pos int) {
	m := literalOp.FindStringSubmatch(text)
	if m == nil {
		return
	}
	op, open := m[1], m[2]+m[3]+m[4]
	flags := text[strings.LastIndexFunc(text, func(c rune) bool { return c < 'a' || c > 'z' })+1:]
	runs := op == "s" && strings.Contains(flags, "e")
	heredoc := op == "" && strings.HasPrefix(text, "<<")
	switch {
	case op == "q", op == "qw", op == "tr", op == "y", op == "" && open == "'":
		return
	case heredoc && (strings.ContainsAny(text, `'\`) || text == "<<>>"):
		return
	case heredoc:
		text, runs = w.heredocBody(text, pos), true // its own code is not told apart
	}
	plain := escape.ReplaceAllString(text, "$1$2")
	code := runs || quoteCode.MatchString(simpleSubscript.ReplaceAllString(plain, ""))
	if code && !heredoc && strings.Contains(text, "<<") { // a here-document in a block, whose body is after this
		w.tail = min(w.tail, pos)
		return
	}
	if !code && (open == "'" && op != "qq" || !strings.ContainsAny(plain, "$@")) {
		return
	}
	if !code && (op == "" || op == "qq" || op == "qx" || !strings.ContainsAny(plain, "#'")) && open != "<" {
		for _, m := range interpolated.FindAllStringSubmatch(text, -1) {
			w.notePackage(m[1], pos, false)
		}
	}
	w.doubts = append(w.doubts, doubt{pos, text, code})
}

// heredocBody is the body of the here-document opener, `<<"E"` or `<<~E`, at byte pos: the lines after its own up to its
// tag, with those of another opened before it on that line, or up to the file's end where no line is its tag.
func (w *nodeWalk[N]) heredocBody(opener string, pos int) string {
	tag := strings.TrimLeft(opener, "<~ \t")
	if strings.HasPrefix(tag, `"`) || strings.HasPrefix(tag, "`") { // `<<"E "`: the spaces are the tag's
		tag, _, _ = strings.Cut(tag[1:], tag[:1])
	}
	_, rest, _ := bytes.Cut(w.src[pos:], []byte("\n"))
	at := 0
	for line := range bytes.Lines(rest) {
		if l := string(bytes.TrimRight(line, "\r\n")); l == tag || strings.HasPrefix(opener, "<<~") && strings.TrimLeft(l, " \t") == tag {
			break
		}
		at += len(line)
	}
	return string(rest[:at])
}

// noteNamed notes in w.packages what leaf n names a package by: a variable, a sub, or a variable in a string.
func (w *nodeWalk[N]) noteNamed(n N) {
	text, pos := w.text(n), n.Span().Start
	switch n.Symbol() {
	case "PERLY_DOLLAR", "PERLY_SNAIL", "PERLY_PERCENT_SIGN", "DOLSHARP":
		w.notePackage(strings.Trim(text, "$@%#{} \t\n"), pos, false)
	case "PRIVATEREF", "BAREWORD":
		w.notePackage(text, pos, false)
	case "THING":
		if m := readsHandle.FindStringSubmatch(text); m != nil {
			w.notePackage(m[1], pos, true)
		}
		if symbolic.Match(w.src[max(0, pos-20):pos]) {
			w.doubts = append(w.doubts, doubt{pos, text, true})
		}
		w.noteQuoted(text, pos)
	case "FORMRBRACK": // a format's lines, which have expressions
		w.doubts = append(w.doubts, doubt{pos, text, true})
	default:
		w.noteQuoted(text, pos)
	}
}

// checkSlot weighs reading r of n where a reading of n takes a word for a handle: it contradicts r where perl reads the
// word otherwise, whichever of the two r is, and leaves r undecided where that is not known.
func (w *nodeWalk[N]) checkSlot(n N, r int) {
	_, _, _, handle := w.slot(n, r)
	for s := range n.Readings() {
		op, word, next, ok := w.slot(n, s)
		if !ok {
			continue
		}
		switch reads := w.slotReads(op, word, next, false); {
		case reads == slotUnknown:
			if len(w.weighing) == 0 {
				return
			}
			f, alone := w.weighing[len(w.weighing)-1], w.slotReads(op, word, next, true)
			unread := alone != slotUnknown && (alone == slotHandle) != handle
			if n.Readings() == 1 {
				f.under = f.under || unread
				return
			}
			f.undecided, f.unread, f.either = true, unread, alone == slotUnknown
			_, isSub := w.declaredSub(w.text(op), word.Span().Start)
			f.unlessPackage = isSub && alone == slotCall && strings.HasPrefix(op.Symbol(), "METHCALL")
		case (reads == slotHandle) != handle:
			w.contradict()
		}
		return
	}
}

// checkPrototype is whether the call n, written without `&`, of name with args fits the prototype declared for name
// before it. One that does not contradicts the reading, and is perl 5.42.0's compile error, "Too many arguments for
// main::f" or "Not enough arguments for main::f", reported with its refusal code. An argument in a `\$` slot that certainly is no
// scalar lvalue is another, "Type of arg 1 to main::f must be scalar (not constant item)".
func (w *nodeWalk[N]) checkPrototype(name string, n N, args []N) bool {
	d, _ := w.declaredSub(name, n.Span().Start)
	if d.proto == "" {
		return true
	}
	// A BEGIN block the loader could not read may have undefined it, `BEGIN { undef *f }`.
	var rests *load.Unread
	if !d.lexical {
		rests = w.rests(name, d.pos, n.Span().Start)
	}
	if rests == nil {
		rests = w.maybeSignature(d)
	}
	least, most := protoArity(d.proto)
	lo, hi := 0, 0
	for _, a := range args {
		l, h := w.argCount(a)
		lo, hi = lo+l, hi+h
	}
	msg := ""
	switch {
	case hi < least:
		msg = "Not enough arguments for "
	case most >= 0 && lo > most:
		msg = "Too many arguments for "
	case lo == len(args) && hi == lo:
		for i, slot := range protoSlots(d.proto) {
			if slot != `\$` || i >= len(args) {
				continue
			}
			if what, unread := w.notScalarLvalue(args[i]); what != "" &&
				w.refuse(n, CodeRefScalarSlot, fmt.Sprintf("Type of arg %d to %s must be scalar (not %s)", i+1, d.name, what), cmp.Or(rests, unread)) {
				return false
			}
		}
	}
	return msg == "" || !w.refuse(n, CodeCallArity, msg+d.name, rests)
}

// argCount is the least and most arguments the item arg of a call's list is: one, unless it is a comma list of several
// readings, `new Foo (1), 2`, which one reading splits and another gives whole to `new`.
func (w *nodeWalk[N]) argCount(arg N) (least, most int) {
	kept := w.kept[arg.ID()]
	if len(kept) == 0 {
		kept = allReadings(arg.Readings())
	}
	least = -1
	for _, r := range kept {
		lo, hi := 1, 1
		switch rule := ruleText(arg.Rule(r)); rule {
		case "listexpr ::= listexpr PERLY_COMMA term":
			lo, hi = w.argCount(arg.Child(r, 0))
			lo, hi = lo+1, hi+1
		case "listexpr ::= listexpr PERLY_COMMA":
			lo, hi = w.argCount(arg.Child(r, 0))
		default:
			if c, ok := w.only(arg, r); ok && nodeRules[rule] == rPass && (c.Symbol() == "listexpr" || c.Symbol() == "expr") {
				lo, hi = w.argCount(c)
			}
		}
		if least < 0 || lo < least {
			least = lo
		}
		most = max(most, hi)
	}
	return least, most
}

// maybeSignature is what the loader did not read, as refuse takes it, that may make what d writes in parentheses after
// its name a signature, not a prototype: it is no prototype for certain unless everything before it that could have
// turned the signatures feature on was read.
func (w *nodeWalk[N]) maybeSignature(d declared) *load.Unread {
	l := w.opts.Loaded
	switch {
	case d.signature || d.parens && l == nil:
		return &load.Unread{}
	case d.parens:
		return firstUnread(l.Unread, func(u load.Unread) bool { return load.MayBeSignature([]load.Unread{u}, d.pos) })
	}
	return nil
}

// refuse reports n as what perl refuses at compile time, by its refusal code, and the reading that has it as
// contradicting a declared fact: perl compiles no such reading. A finding that rests on something unread is not
// certain: no reading is contradicted, and it is reported as a note where rests is the import, and not at all where rests
// is the zero Unread, for want of one to name. It is whether n is refused.
func (w *nodeWalk[N]) refuse(n N, code, msg string, rests *load.Unread) bool {
	if rests != nil && rests.Module == "" {
		return false
	}
	if rests == nil {
		w.contradict()
	}
	sp := n.Span()
	d := Diagnostic{StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Error, Code: code, Message: msg}
	if rests != nil {
		d.Severity, d.Unread = Info, *rests // it rules no reading out
	}
	w.report(d)
	return rests == nil
}

// rests is what gap says of name, as refuse takes it.
func (w *nodeWalk[N]) rests(name string, from, pos int) *load.Unread {
	if !w.gap(name, from, pos) {
		return nil
	}
	if d, _ := w.declaredSub(name, pos); !d.maybe && w.opts.Loaded != nil {
		q := qualify(colons(name), w.pkg)
		pkg := q[:strings.LastIndex(q, "::")]
		if u := firstUnread(w.unread(name, from, pos), func(u load.Unread) bool { return u.In(pkg) }); u != nil {
			return u
		}
	}
	return &load.Unread{}
}

// checkAliased is whether operand may be the left operand of n's operator op of the given fixity, `++`, `+=`, where
// CORE.tpm declares that an aliased scalar: perl 5.42.0 refuses there what a `\$` slot refuses, "Can't modify constant
// item in preincrement (++)".
func (w *nodeWalk[N]) checkAliased(n, operand N, op, fixity string) bool {
	if !slices.ContainsFunc(w.core.operator(op, fixity), func(s types.Signature) bool {
		return len(s.Params) > 0 && s.Params[0].Alias && s.Params[0].Sigil == '$'
	}) {
		return true
	}
	what, unread := w.notScalarLvalue(operand)
	return what == "" || !w.refuse(n, CodeRefScalarSlot, "Can't modify "+what+" in "+op, unread)
}

// notScalarLvalue is what arg is where it certainly is no scalar lvalue, as perl's errors name it, and else "": a
// literal, a whole array or hash, a `!`, or a call of a sub this file declares before it without `:lvalue`. unread is
// what the loader did not read that this rests on, as refuse takes it. perl 5.42.0 does not refuse the call of a lexical
// sub, or of one it has not seen yet, `sref(g()); sub g {}`; one of an imported sub is not judged, since the loader does not say
// whether it is `:lvalue`.
func (w *nodeWalk[N]) notScalarLvalue(arg N) (what string, unread *load.Unread) {
	u, rule := w.unwrap(arg)
	switch nodeRules[rule] {
	case rThing:
		if text := w.text(u); text != "" && text[0] != '<' || strings.HasPrefix(text, "<<") && w.thing(text) != types.Unknown {
			return "constant item", nil
		}
	case rBuiltin:
		if u.Children(0) == 1 && u.Child(0, 0).Symbol() == "FUNC" && w.typeOf(u) == types.Str {
			return "string", nil
		}
	case rWord:
		if rule == "term ::= QWLIST" {
			return "constant item", nil
		}
	case rVariable, rCast:
		switch {
		case strings.HasPrefix(rule, "ary ::="), rule == "term ::= term ARROW CAST_SNAIL":
			return "array", nil
		case strings.HasPrefix(rule, "hsh ::="), rule == "term ::= term ARROW CAST_PERCENT_SIGN":
			return "hash", nil
		}
	case rMy:
		if u.Children(0) == 2 {
			return w.notScalarLvalue(u.Child(0, 1))
		}
	case rPrefix:
		if w.text(u.Child(0, 0)) == "!" {
			return "not", nil
		}
	case rCall:
		name := ""
		if strings.HasPrefix(rule, "term ::= amper") {
			name = w.amperName(u.Child(0, 0))
		} else if !strings.HasPrefix(rule, "subscripted ::=") {
			name = w.text(u.Child(0, 0))
		}
		if d, _ := w.declaredSub(name, u.Span().Start); d.rvalue {
			return "subroutine entry", w.rests(name, d.pos, u.Span().Start)
		}
	}
	return "", nil
}

// protoArity is the least and most arguments the prototype proto, parens included, takes; most is -1 where a `@` or
// `%` takes the rest. A slot is `$`, `_`, `*`, `+`, `&` or a `\` reference, and those after `;` are optional; on
// 5.42.0 `_` may be left out, as `sub f(_) {} f()` compiles.
func protoArity(proto string) (least, most int) {
	p := strings.Trim(strings.Join(strings.Fields(proto), ""), "()")
	optional := false
	for i := 0; i < len(p); i++ {
		switch c := p[i]; c {
		case ';':
			optional = true
		case '@', '%':
			return least, -1
		case '\\':
			if i+1 < len(p) && p[i+1] == '[' {
				if j := strings.IndexByte(p[i:], ']'); j > 0 {
					i += j
				}
			} else {
				i++
			}
			fallthrough
		default:
			most++
			if !optional && c != '_' {
				least++
			}
			if c == '_' {
				optional = true
			}
		}
	}
	return least, most
}

// strictness is the strict pragma in force: for subs, vars and refs, whether each is on and whether a `use strict`
// or `no strict` named it, which a `use VERSION` then leaves alone.
type strictness struct {
	on, explicit [3]bool
}

// The strict categories, as strictness indexes them.
const (
	strictSubs = iota
	strictVars
	strictRefs
)

// strictCategory is the index of a strict category by name.
var strictCategory = map[string]int{"subs": strictSubs, "vars": strictVars, "refs": strictRefs}

// set turns the categories cats names on or off, every one where cats is empty, as `use strict LIST` and `no strict
// LIST` do.
func (s *strictness) set(on bool, cats []string) {
	if len(cats) == 0 {
		cats = []string{"subs", "vars", "refs"}
	}
	for _, c := range cats {
		if i, ok := strictCategory[c]; ok {
			s.on[i], s.explicit[i] = on, true
		}
	}
}

// useStrict applies what the use or no statement n, reading r, does to the strict pragma: `use strict LIST`, `no
// strict LIST`, a `use VERSION` of 5.11 or later, which on 5.42.0 turns on every category no `use strict` or `no
// strict` named, and the strict hints the loader read in the module a use imports; and what `use warnings`, `no
// warnings`, a `use VERSION` of 5.35 or later and the warnings hints of such a module do to warningsOff. A strict list
// it cannot read as words changes nothing, a `no warnings` with one turns both categories off, since which it names is
// not known, and an import the loader could not read makes no hint.
func (w *nodeWalk[N]) useStrict(n N, r int) {
	var module string
	var list N
	hasList := false
	for i := range n.Children(r) {
		c := n.Child(r, i)
		switch c.Symbol() {
		case "BAREWORD":
			if module == "" {
				module = w.text(c)
			}
		case "optlistexpr":
			list, hasList = c, c.Readings() != 1 || ruleText(c.Rule(0)) != "optlistexpr ::= empty"
		}
	}
	use := w.text(n.Child(r, 0)) == "use"
	var words []string
	read := true
	if u, rule := w.unwrap(list); hasList && (nodeRules[rule] == rThing || rule == "term ::= BAREWORD") && versionWord.MatchString(w.text(u)) {
		hasList = false // `no warnings 1.0`: the version perl checks, which this reading has as a list
	}
	if hasList {
		if words, read = w.words(list); read && len(words) == 0 && (module == "strict" || module == "warnings" || module == "feature") {
			return // `no warnings ()` calls no unimport
		}
	}
	if use && perlVersionAtLeast(module, 0) {
		w.bitwise = featureOff // a use VERSION replaces the features with its version's
		if perlVersionAtLeast(module, bitwiseSince) {
			w.bitwise = featureOn
		}
	}
	switch {
	case module == "strict":
		if read {
			w.strict.set(use, words)
		}
	case module == "warnings":
		if read || !use {
			w.warningsOff.set(!use, words)
		}
	case module == "feature" || module == "experimental":
		if read && (hasList || module == "feature") {
			w.setBitwise(use, words)
		}
	case use && perlVersionAtLeast(module, 11):
		for i := range w.strict.on {
			if !w.strict.explicit[i] {
				w.strict.on[i] = true
			}
		}
		if perlVersionAtLeast(module, 35) {
			w.warningsOff.set(false, nil)
		}
	case module == "vars" && use:
		for _, v := range words {
			if len(v) > 1 && strings.ContainsRune("$@%", rune(v[0])) {
				w.declareVar(v[:1] + qualify(v[1:], w.pkg))
			}
			if len(v) > 1 && v[0] == '&' {
				q := qualify(v[1:], w.pkg)
				w.declareSub(declared{name: q, pos: n.Span().End})
			}
		}
	}
	if w.opts.Loaded == nil || module == "strict" || module == "warnings" {
		return
	}
	end := n.Span().End
	if module != "experimental" || !read { // its import is feature's, which the loader does not follow
		w.importBitwise(end)
	}
	for _, h := range w.opts.Loaded.Hints {
		switch {
		case h.Pos != end:
		case h.Pragma == "strict":
			w.strict.set(h.On, h.Args)
		case h.Pragma == "warnings":
			w.warningsOff.set(!h.On, h.Args)
		}
	}
}

// featureState is what is known of a feature where the walk is.
type featureState int

const (
	featureOff featureState = iota
	featureOn
	// featureUnknown: an import the loader could not read may have set it.
	featureUnknown
)

// bitwiseSince is the minor version of the first bundle with the bitwise feature: feature.pm has one bundle for 5.27 and
// 5.28, and on perl 5.42.0 `"12" | "3"` is 15 after `use v5.27` and 32 after `use v5.26`.
const bitwiseSince = 27

// setBitwise applies feature->import(names) (on) or feature->unimport(names) to the bitwise feature: a name turns it on
// or off where it is `bitwise` or a bundle that has it, `:5.28` or `:all`. An unimport of no name turns it off, as the
// default bundle does not have it.
func (w *nodeWalk[N]) setBitwise(on bool, names []string) {
	named := slices.ContainsFunc(names, func(n string) bool {
		bundle, ok := strings.CutPrefix(n, ":")
		return n == "bitwise" || n == ":all" || ok && perlVersionAtLeast("v"+bundle, bitwiseSince)
	})
	switch {
	case on && named:
		w.bitwise = featureOn
	case !on && (named || len(names) == 0):
		w.bitwise = featureOff
	}
}

// importBitwise applies to the bitwise feature what the loader read of the imports ending at byte end, a use's or a BEGIN
// block's. After one it could not read in full the feature is not known.
func (w *nodeWalk[N]) importBitwise(end int) {
	if w.opts.Loaded == nil {
		return
	}
	for _, h := range w.opts.Loaded.Hints {
		if h.Pos == end && h.Pragma == "feature" {
			w.setBitwise(h.On, h.Args)
		}
	}
	if slices.ContainsFunc(w.opts.Loaded.Unread, func(u load.Unread) bool { return u.Pos == end && u.Name == "" && !u.Packages }) {
		w.bitwise = featureUnknown
	}
}

// versionWord is a version as `use Module VERSION` has one: `1.0`, `v5.36`.
var versionWord = regexp.MustCompile(`^v?[0-9][0-9._]*$`)

// words is the words of a use list: `qw(...)` lists, string literals that interpolate nothing and bare words, `FATAL
// => 'all'`, joined by commas, in parentheses or not.
func (w *nodeWalk[N]) words(list N) ([]string, bool) {
	var out []string
	for _, it := range w.items(list) {
		if items, ok := w.parenthesized(it); ok {
			for _, inner := range items {
				words, ok := w.words(inner)
				if !ok {
					return nil, false
				}
				out = append(out, words...)
			}
			continue
		}
		u, rule := w.unwrap(it)
		switch {
		case rule == "term ::= QWLIST":
			t := strings.TrimSpace(strings.TrimPrefix(w.text(u), "qw"))
			if len(t) < 2 {
				return nil, false
			}
			out = append(out, strings.Fields(t[1:len(t)-1])...)
		case rule == "termunop ::= PERLY_MINUS term": // `-uninitialized`
			s, ok := w.constKey(u.Child(0, 1))
			if !ok {
				return nil, false
			}
			out = append(out, "-"+s)
		default:
			s, ok := w.constKey(it)
			if t := w.text(u); rule == "term ::= THING" {
				if m := quotedWord.FindStringSubmatch(t); m != nil {
					s, ok = m[1], true
				}
				ok = ok && !strings.Contains(t, `\`)
			}
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
	}
	return out, true
}

// quotedWord is a string written `q(bar)` or `qq(bar)`; one that interpolates is no THING.
var quotedWord = regexp.MustCompile(`(?s)^qq?\s*[^\w\s](.*).$`)

// perlVersionAtLeast is whether v, the word after `use`, is a perl version of 5.minor or later: `v5.36`, `5.012`,
// `5.12.0`.
func perlVersionAtLeast(v string, minor int) bool {
	if v == "" || !(v[0] == 'v' || v[0] >= '0' && v[0] <= '9') {
		return false
	}
	dotted := v[0] == 'v' || strings.Count(v, ".") > 1
	parts := strings.Split(strings.TrimPrefix(strings.ReplaceAll(v, "_", ""), "v"), ".")
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	have := 0
	if len(parts) > 1 {
		frac := parts[1]
		if !dotted {
			frac = (frac + "000")[:3]
		}
		if have, err = strconv.Atoi(frac); err != nil {
			return false
		}
	}
	return major > 5 || major == 5 && have >= minor
}

// checkBareword finds the bare word n, a `term ::= BAREWORD`, where strict subs is in force, as perl 5.42.0 does:
// `Bareword "foo" not allowed while "strict subs" in use`. A word in a place perl quotes it (wordPlaces), a
// package name ending in `::`, and a word naming a sub declared before it (a constant's value among them) are not
// bare.
func (w *nodeWalk[N]) checkBareword(n N) {
	if w.quoted[n.ID()] {
		return
	}
	word := w.text(n)
	if word == "" || strings.HasSuffix(word, "::") || !(word[0] == '_' || word[0] >= 'a' && word[0] <= 'z' || word[0] >= 'A' && word[0] <= 'Z') {
		return
	}
	sp := n.Span()
	if _, ok := w.declaredSub(word, sp.Start); ok {
		return
	}
	w.undeclared(n, word)
	if !w.strict.on[strictSubs] {
		return
	}
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Error, Code: CodeStrictSubs,
		Message: "Bareword \"" + word + "\" not allowed while \"strict subs\" in use",
	})
}

// forcedMain are the names perl 5.42.0 keeps in main:: and strict vars lets through unqualified.
var forcedMain = map[string]bool{"ENV": true, "INC": true, "ARGV": true, "ARGVOUT": true, "SIG": true,
	"STDIN": true, "STDOUT": true, "STDERR": true, "_": true}

// ourBefore is whether the statement around byte pos declares v with `our` before it: perl 5.42.0 compiles `our $x = 1
// unless defined $x`, and refuses `our $x = sub { $x }`, whose second $x is in a statement of its own.
func (w *nodeWalk[N]) ourBefore(v string, pos int) bool {
	inner := func(at int) (sp cst.Span) {
		for _, s := range w.simple {
			if s.Start <= at && at < s.End && (sp.End == 0 || s.End-s.Start < sp.End-sp.Start) {
				sp = s
			}
		}
		return sp
	}
	return slices.ContainsFunc(w.ours[v], func(at int) bool { return at < pos && inner(at) == inner(pos) })
}

// checkGlobal finds the variable n, sigil and name, where strict vars is in force and nothing declares it, as perl
// 5.42.0 does: `Global symbol "$y" requires explicit package name (did you forget to declare "my $y"?)`. A qualified
// name, a punctuation, digit or caret name, one perl keeps in main::, and `$a` and `$b` need no declaration.
func (w *nodeWalk[N]) checkGlobal(n N, sigil, name string) {
	if !w.strict.on[strictVars] || name == "" || strings.Contains(name, "::") || strings.Contains(name, "'") {
		return
	}
	if c := name[0]; !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') || forcedMain[name] {
		return
	}
	if sigil == "$" && (name == "a" || name == "b") {
		return
	}
	if _, ok := w.st.Lookup(sigil + name); ok || w.useVars[sigil+qualify(name, w.pkg)] {
		return
	}
	sp := n.Span()
	v := sigil + name
	if _, ok := w.imported(v, sp.Start); ok || w.ourBefore(v, sp.Start) {
		return
	}
	w.undeclared(n, v)
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Error, Code: CodeStrictVars,
		Message: "Global symbol \"" + v + "\" requires explicit package name (did you forget to declare \"my " + v + "\"?)",
	})
}

// checkWord weighs reading r of n where the parse has n both a bare word and a call: perl 5.42.0 calls a sub declared
// before the word, and reads a name in `*{X}` and `&{X}` whatever is declared. What the loader could not read since may
// declare the sub again, which is still a call; that it removes the sub, `BEGIN { undef *X }`, is not looked for.
func (w *nodeWalk[N]) checkWord(n N, r int) {
	named := w.named[n.ID()]
	switch ruleText(n.Rule(r)) {
	case "term ::= BAREWORD":
		if d, sub := w.declaredSub(w.text(n), n.Span().Start); sub && !d.maybe && !named {
			w.contradict()
		}
	case "term ::= FUNC0SUB":
		if named {
			w.contradict()
		}
	}
}

// nameAlone marks in w.named the word that is all the braces of indirob n hold; a comment may stand beside it.
func (w *nodeWalk[N]) nameAlone(n N) {
	var word N
	found := false
	tokens := map[cst.Span]bool{}
	w.each(n, func(c N) {
		if c.Readings() == 0 && c.Span().End > c.Span().Start {
			tokens[c.Span()] = true
		}
		if c.Readings() > 1 && c.Symbol() == "term" {
			word, found = c, true
		}
	})
	if found && len(tokens) == 3 {
		w.named[word.ID()] = true
	}
}

// wordPlaces finds, under root through every reading, the bare words perl reads as strings without strict subs
// objecting, and the variables that name an aggregate an element or slice is taken of. A word is quoted as a
// method's invocant, as the one word of a hash subscript or slice, left of `=>`, after a unary minus, as a loop
// label or a required module, as the class right of `isa`, as a file test's operand, as the name of a glob after a
// named unary operator, and in a slot CORE.tpm gives a builtin's filehandle. In the same pass it fills w.several
// w.named, w.uses, w.ours, w.simple, w.brings and w.packages.
func (w *nodeWalk[N]) wordPlaces(root N) (quoted map[cst.ID]bool, aggregate map[cst.ID]string) {
	quoted, aggregate = map[cst.ID]bool{}, map[cst.ID]string{}
	quote := func(n N) {
		if u, rule := w.unwrap(n); rule == "term ::= BAREWORD" {
			quoted[u.ID()] = true
		}
	}
	strs := map[cst.Span]bool{}  // the words that are strings, which name no package
	terms := map[cst.Span]bool{} // the words that are whole terms, or the sub of a `sort`
	str := func(n N) {
		quote(n)
		strs[n.Span()] = true
	}
	handle := func(n N) { // a word that is a package's or a handle's name
		quote(n)
		if u, rule := w.unwrap(n); rule == "term ::= BAREWORD" {
			w.notePackage(w.text(u), u.Span().Start, true)
		}
	}
	var words []N
	var decls lateDecls
	names := func(n N, sigil string) {
		u, _ := w.unwrap(n)
		if u.Readings() == 1 && u.Children(0) == 1 && (u.Symbol() == "sliceme" || u.Symbol() == "kvslice") {
			u, _ = w.unwrap(u.Child(0, 0))
		}
		aggregate[u.ID()] = sigil
	}
	w.each(root, func(n N) {
		if n.Symbol() == "BAREWORD" {
			words = append(words, n)
		} else if n.Readings() == 0 {
			w.noteNamed(n)
		}
		if k := n.Readings(); k > 1 {
			w.several[n.ID()] = k
		}
		if n.Symbol() == "sideff" {
			w.simple = append(w.simple, n.Span())
		}
		if sym := n.Symbol(); sym == "sideff" || sym == "mexpr" || sym == "texpr" || sym == "fielddecl" {
			decls.around = append(decls.around, spanned{n.ID(), n.Span()})
		} else if sym == "scalar" || sym == "ary" || sym == "hsh" {
			if sigil, name, ok := w.variable(n); ok {
				decls.vars = append(decls.vars, usedVar{spanned{n.ID(), n.Span()}, sigil, name})
			}
		}
		for r := range n.Readings() {
			rule := ruleText(n.Rule(r))
			kind := nodeRules[rule]
			switch {
			case rule == "term ::= BAREWORD":
				terms[n.Span()] = true
			case n.Symbol() == "listop" && w.text(n.Child(r, 0)) == "sort" && n.Children(r) > 1:
				terms[n.Child(r, 1).Span()] = true
			case kind == rUse:
				w.noteUse(n, r)
				list := n.Child(r, n.Children(r)-2).Span() // `use subs qw(Foo::x)`
				w.doubts = append(w.doubts, doubt{at: list.Start, text: string(w.src[list.Start:list.End])})
				if m := w.text(n.Child(r, 2)); !pragmas[m] && !useVersion.MatchString(m) {
					w.firstLoad = min(w.firstLoad, n.Span().End)
				}
			case kind == rPackage:
				w.notePackage(w.text(n.Child(r, 1)), n.Child(r, 1).Span().Start, true)
			case kind == rSub && w.text(n.Child(r, 0)) == "BEGIN":
				w.noteBegin(n)
				w.firstLoad = min(w.firstLoad, n.Span().End)
			case kind == rMethod && n.Children(r) > 0 && n.Child(r, 0).Symbol() == "term":
				quote(n.Child(r, 0))
			case kind == rSubscript || kind == rSlice:
				brace := strings.Contains(rule, "PERLY_BRACE_OPEN expr")
				for i := range n.Children(r) {
					if c := n.Child(r, i); c.Symbol() == "expr" && brace {
						// `{+foo}` is no string: perl 5.42.0 calls foo, or refuses the bareword.
						if items := w.items(c); len(items) == 1 {
							if u, _ := w.unwrap(items[0]); u.Span() == items[0].Span() {
								str(items[0])
							}
						}
					}
				}
				if base := n.Child(r, 0); base.Symbol() == "scalar" || base.Symbol() == "sliceme" || base.Symbol() == "kvslice" {
					sigil := "@"
					if brace {
						sigil = "%"
					}
					names(base, sigil)
				}
			case strings.HasPrefix(rule, "listexpr ::= listexpr PERLY_COMMA") && w.text(n.Child(r, 1)) == "=>":
				if key, ok := w.lastItem(n.Child(r, 0)); ok {
					str(key)
				}
			case rule == "termunop ::= PERLY_MINUS term", rule == "term ::= LOOPEX term":
				str(n.Child(r, 1))
			case rule == "term ::= KW_REQUIRE term":
				handle(n.Child(r, 1))
			case rule == "termrelop ::= term NCRELOP term" && w.text(n.Child(r, 1)) == "isa":
				quote(n.Child(r, 2))
			case rule == "termbinop ::= term MULOP term" && w.text(n.Child(r, 1)) == "*" && w.bareUnary(n.Child(r, 0)):
				quote(n.Child(r, 2))
			case rule == "term ::= UNIOP term" && fileTest(w.text(n.Child(r, 0))):
				handle(n.Child(r, 1))
			case rule == "star ::= PERLY_STAR indirob", rule == "amper ::= PERLY_AMPERSAND indirob":
				w.nameAlone(n.Child(r, 1))
			case kind == rMy || kind == rField:
				our := w.text(n.Child(r, 0)) == "our"
				w.each(n.Child(r, 1), func(c N) {
					if sigil, name, ok := w.variable(c); ok {
						decls.names = append(decls.names, lateName{c.Span().Start, sigil + name, our})
						if our {
							w.ours[sigil+name] = append(w.ours[sigil+name], c.Span().Start)
						}
					}
				})
			case kind == rBuiltin:
				w.quoteHandles(n, r, func(a N, alone bool) {
					if alone {
						handle(a)
						return
					}
					quote(a)
					w.doubts = append(w.doubts, doubt{a.Span().Start, string(w.src[a.Span().Start:a.Span().End]), true})
				})
				if op := w.text(n.Child(r, 0)); op == "defined" || op == "exists" || op == "undef" { // `defined &f` asks for f, and calls none
					for _, a := range w.builtinArgs(n, r) {
						if u, rule := w.unwrap(a); rule == "term ::= amper" {
							quoted[u.ID()] = true
						}
					}
				}
			}
		}
	})
	for _, n := range words {
		switch sp := n.Span(); {
		case strs[sp]:
		case terms[sp]: // a string, a class or a call: perl 5.42.0 names no package by the first two
			w.doubts = append(w.doubts, doubt{at: sp.Start, text: w.text(n)})
		default:
			w.noteNamed(n)
		}
	}
	w.late = decls.late(aggregate)
	if w.tail < len(w.src) {
		w.doubts = append(w.doubts, doubt{w.tail, string(w.src[w.tail:]), true})
	}
	return quoted, aggregate
}

// bareUnary is whether n is a named unary operator or sub written with no argument. perl 5.42.0 reads a `*` after one
// as a glob's, `untie *STDIN` as `untie(*STDIN)`, though the parse also holds the product.
func (w *nodeWalk[N]) bareUnary(n N) bool {
	if n.Readings() != 1 {
		return false
	}
	rule := ruleText(n.Rule(0))
	return rule == "term ::= UNIOP" || rule == "term ::= UNIOPSUB"
}

// fileTest is whether op is a file test, `-e` or `-t`, which takes a filehandle: `-t STDIN`, `-l _`.
func fileTest(op string) bool {
	return len(op) == 2 && op[0] == '-' && strings.IndexByte("rwxoRWXOezsfdlpSbcugktTBAMC", op[1]) >= 0
}

// dupMode is an open mode that takes a handle to duplicate: perl 5.42.0 reads the word after it as one, `open(my $f,
// ">&", STDOUT)`.
var dupMode = regexp.MustCompile(`^\s*(\+?[<>]|>>)&=?`)

// builtinArgs are the arguments of the builtin call n, reading r.
func (w *nodeWalk[N]) builtinArgs(n N, r int) (args []N) {
	for i := 1; i < n.Children(r); i++ {
		switch c := n.Child(r, i); c.Symbol() {
		case "expr", "optexpr", "listexpr", "optlistexpr", "term":
			args = append(args, w.items(c)...)
		}
	}
	return args
}

// quoteHandles quotes each argument of the builtin call n, reading r, that CORE.tpm gives a filehandle slot, `Glob
// *fh` or one whose type takes a FileHandle: `open(FH, ...)`, `binmode STDOUT`, `select(STDERR)`, `chdir DH`. In a
// slot of a handle alone the word is one's name. perl 5.42.0 takes others as a name or as a string by the builtin,
// `stat FH` and `chdir DH`, and readline's as a string.
func (w *nodeWalk[N]) quoteHandles(n N, r int, quote func(a N, alone bool)) {
	if n.Children(r) == 0 {
		return
	}
	sigs := w.core.builtin(w.text(n.Child(r, 0)))
	if len(sigs) == 0 {
		return
	}
	args := w.builtinArgs(n, r)
	if len(args) == 3 && w.text(n.Child(r, 0)) == "open" {
		if mode, ok := w.literalContent(args[1]); ok && dupMode.MatchString(mode) {
			quote(args[2], false)
		}
	}
	for i, a := range args {
		for _, s := range sigs {
			if i >= len(s.Params) || s.Params[i].Sigil != '*' && s.Params[i].Type&types.FileHandle != types.FileHandle {
				continue
			}
			fits := len(args) <= len(s.Params) || s.Params[len(s.Params)-1].Type == types.List
			quote(a, fits && s.Params[i].Type&types.Str != types.Str && w.text(n.Child(r, 0)) != "readline")
		}
	}
}
