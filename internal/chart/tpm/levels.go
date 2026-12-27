// ABOUTME: The chart's precedence order from .tpm relations: :equiv joins levels, :tighter and :looser order them.
// ABOUTME: RD's precedenceOrder's equivalent (K7); refuses a cycle, an unordered pair and a relation naming no operator.

package tpm

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/types"
)

// classAnchors are the classes `:infix(CLASS)` may name, each to the operator whose level it stands for, so
// `:infix(MUL)` reads as `:equiv(*)`: XS::Parse::Infix's classification without its XPI_CLS_ prefix and _MISC suffix.
// LOW and HIGH are its plugin levels either side of the core operators, where perl has none, so they anchor nothing.
// BITAND, BITOR, SHIFT, RANGE and COMMA are CORE.tpm's names for the levels it classes no operator at (perigrin, "Add
// the facts to CORE.tpm (Recommended)"), and ARROW (RFC 0001, the 2026-12-11 amendment).
var classAnchors = map[string]string{
	"LOW":             "",
	"HIGH":            "",
	"LOGICAL_OR_LOW":  "or",
	"LOGICAL_AND_LOW": "and",
	"ASSIGN":          "=",
	"LOGICAL_OR":      "||",
	"LOGICAL_AND":     "&&",
	"EQUALITY":        "==",
	"ORDERING":        "<=>",
	"RELATION":        "<",
	"ISA":             "isa",
	"ADD":             "+",
	"MUL":             "*",
	"MATCHRE":         "=~",
	"POW":             "**",
	"BITAND":          "&",
	"BITOR":           "|",
	"SHIFT":           "<<",
	"RANGE":           "..",
	"COMMA":           ",",
	"ARROW":           "->",
}

// coreClasses are the classAnchors CORE.tpm coined for perly's classes, which only CORE.tpm names: a library names
// XS::Parse::Infix's (perigrin, "CORE.tpm only (Recommended)").
var coreClasses = map[string]bool{"BITAND": true, "BITOR": true, "SHIFT": true, "RANGE": true, "COMMA": true, "ARROW": true}

// ShapeLevels are perly.y's rows for the named operators, which CORE.tpm does not state: a named unary (UNIOP)
// between `<<` and the relational level, a list operator (LSTOP) below `,` and above `not`, and a term tighter than
// `->`. CORE.tpm's relations alone leave `,` and `not` unordered; these complete the order, as RD's shapeRelations do.
// The named-unary level's members are core's named unaries, each a sub it declares (GrammarBuiltins, typed or by
// prototype alone) that `:unary` states or its prototype makes a named unary (shapeOf, as RD's deriveShapes),
// less one stating a relation of its own (goto's `:equiv(=)`), so a relation may name any of them, `:equiv(ref)` as
// `:equiv(lock)`, as in RD.
func ShapeLevels(core *Package) []Operator {
	unary := Operator{Fixity: "unary", Tighter: []string{"<"}, Looser: []string{"<<"}, Assoc: "nonassoc"}
	ops := []Operator{unary}
	related := map[string]bool{}
	for _, r := range core.Relations {
		related[r.Name] = true
	}
	for _, b := range GrammarBuiltins(core) {
		name := b.Name
		if subShape(core, name) == "unary" && !related[name] {
			ops = append(ops, Operator{Name: name, Fixity: "unary", Equiv: []string{""}})
		}
	}
	return append(ops,
		Operator{Fixity: "listop", Tighter: []string{"not"}, Looser: []string{","}, Assoc: "nonassoc"},
		Operator{Fixity: "term", Tighter: []string{"->"}, Assoc: "left"})
}

// subShape is the shape of a call to the sub core declares as name, as RD's deriveShapes reads it: its prototype's
// (shapeOf), else unary where its first signature is `:unary`, else a list operator.
func subShape(core *Package, name string) string {
	if proto := core.Protos[name]; proto != "" {
		return shapeOf(proto)
	}
	if cands := core.Signatures[name]; len(cands) > 0 && cands[0].Unary {
		return "unary"
	}
	return "list"
}

// shapeOf derives the parse shape of a call from a prototype string, parens
// included, as grammar.COREBuiltin names it: list, unary (one term, and a
// following comma is the enclosing list's), niladic, or block (the
// `f { ... } LIST` form). An empty string is "no prototype", which is a list
// operator.
//
// Every rule here was measured against perl 5.42.0 rather than read from a
// manual; the cases are in shape_test.go.
func shapeOf(proto string) string {
	inner := proto
	if len(inner) >= 2 && inner[0] == '(' && inner[len(inner)-1] == ')' {
		inner = inner[1 : len(inner)-1]
	}

	// No prototype at all: a list operator, which is what makes
	// `subtest 'x' => sub {}` parse once the import is known.
	if proto == "" {
		return "list"
	}

	// A LEADING `&` licenses the block form, and the position is the whole
	// rule. Measured:
	//
	//	sub bf (&@) { }   bf { $_[0]*2 } (1,2,3)   ->  2,4,6
	//	sub ni ($&) { }   ni { 1 } (2)             ->  syntax error
	//	sub rf (\&) { }   rf { 1 }                 ->  Type of arg 1 ...
	//
	// A backslash makes it a reference slot rather than a block, so the `&`
	// must be the first character of the prototype body.
	if len(inner) > 0 && inner[0] == '&' {
		return "block"
	}

	// Count EVERY argument slot, mandatory and optional, and notice a slurpy
	// one. perl's line between a named unary and a list operator is the
	// total: measured on 5.42.0 with `perl -MO=Deparse,-p -e 'sub f (P) {}
	// my ($a,$b); f $a, $b;'`, `$`, `;$`, `_`, `*`, `\@` and `;\@` give
	// `(f($a), $b)` while `$;$`, `;$$` and `\@;$` give `f($a, $b)`. Counting
	// only the mandatory slots read `($;$)` as unary and dropped its second
	// argument.
	// A `\` escapes the slot that follows -- `\@` is ONE argument and takes a
	// single term, measured:
	//
	//	$ perl -MO=Deparse,-p -e 'sub rf (\&) { } rf \&foo, 2;'
	//	(&rf((\&foo)), 2);      <- the comma is the enclosing list's
	//
	// while a BARE `@` or `%` is slurpy and swallows everything:
	//
	//	$ perl -MO=Deparse,-p -e 'sub sl (@) { } sl 1, 2, 3;'
	//	sl(1, 2, 3);
	slots, slurpy := 0, false
	for i := 0; i < len(inner); i++ {
		switch c := inner[i]; c {
		case ';':
			// Opens the optional group. Its slots count toward the total
			// like any other, so the `;` itself decides nothing here.
		case '\\':
			// A reference slot: one argument whatever follows the backslash,
			// including a `[...]` group of alternatives.
			i++
			if i < len(inner) && inner[i] == '[' {
				for i < len(inner) && inner[i] != ']' {
					i++
				}
			}
			slots++
		case '@', '%':
			// Slurpy, and only when not escaped -- the `\` case above
			// consumed those already.
			slurpy = true
			slots++
		case '$', '&', '*', '+', '_':
			slots++
		}
	}

	switch {
	case slurpy:
		// Anything slurpy takes the whole list, whatever precedes it.
		return "list"
	case inner == "":
		// `()` -- takes nothing, so what follows is an operator. Only the
		// empty prototype: `(;)` has no slot either, but perl reads it as a
		// list operator (toke.c, FUNC0SUB only when protolen is 0).
		return "niladic"
	case slots == 1 && !strings.HasSuffix(inner, ";"):
		// Exactly one slot, mandatory or optional: unary at the call site.
		// It takes at most one term and never swallows a following comma.
		//
		// The slot must END the prototype: toke.c strips the leading `;`s
		// and asks for one slot then the end, so `($;)` and `(_;)` are list
		// operators. Measured on 5.42.0, `sub f ($;) {} f $a < 5` is
		// `f(($a < 5))` and `f $a, $b` is "Too many arguments for main::f";
		// perl's own `glob` (`_;`) and `getprotobynumber` (`$;`) parse the
		// same way.
		return "unary"
	}
	return "list"
}

// GrammarBuiltins is each sub core declares, typed or by prototype alone (`sub tie :prototype(...)`), as the chart
// grammar's generator takes it: its shape, and whether every signature of it takes the aliased block `Code \&block`
// first, and whether it is marked `:strong`.
func GrammarBuiltins(core *Package) []grammar.COREBuiltin {
	var out []grammar.COREBuiltin
	names := slices.Collect(maps.Keys(core.Signatures))
	for n := range core.Protos {
		if _, typed := core.Signatures[n]; !typed {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		cands := core.Signatures[name]
		block := len(cands) > 0 && !slices.ContainsFunc(cands, func(s types.Signature) bool {
			return len(s.Params) == 0 || s.Params[0].Sigil != '&' || !s.Params[0].Alias
		})
		out = append(out, grammar.COREBuiltin{Name: name, Shape: subShape(core, name), BlockFirst: block, Strong: core.Strong[name]})
	}
	return out
}

// GrammarLevels is CORE.tpm's precedence order, tightest first, as the chart grammar's generator takes it
// (grammar.DeriveCORE): each level's operators with the class and the associativity each states, not only its level's
// (R7), so an operator stating nonassoc in a level that chains is seen.
func GrammarLevels(core *Package) ([]grammar.CORELevel, error) {
	ops := slices.Concat(core.Operators, core.Relations, ShapeLevels(core))
	levels, err := Levels(ops)
	if err != nil {
		return nil, err
	}
	stated := map[string]grammar.COREOp{}
	for _, op := range ops {
		l := label(op.Name, op.Fixity)
		g := stated[l]
		g.Name, g.Fixity = op.Name, op.Fixity
		if op.Class != "" {
			g.Class = op.Class
		}
		if op.Assoc != "" {
			g.Assoc = op.Assoc
		}
		stated[l] = g
	}
	out := make([]grammar.CORELevel, len(levels))
	for i, l := range levels {
		out[i].Assoc = l.Assoc
		for _, name := range l.Ops {
			out[i].Ops = append(out[i].Ops, stated[name])
		}
	}
	return out, nil
}

// label is how a Level names an operator: an infix or named one by its spelling, a shape level by its fixity, and any
// other by its fixity and spelling.
func label(name, fixity string) string {
	switch {
	case name == "":
		return fixity
	case fixity == "infix" || fixity == "named":
		return name
	}
	return fixity + " " + name
}

// Level is one level of a precedence order: its operators, an infix or named one by its spelling and any other by
// its fixity and spelling (`prefix -`), a shape level by its fixity alone, and the associativity its operators state.
type Level struct {
	Ops   []string
	Assoc string
}

// Levels derives the total order of ops's levels, tightest first, from their relations (RFC 0001, "Precedence is a
// relation between operators"): :equiv, and a class's anchor, join two operators' levels, and :tighter and :looser
// order two levels, which are sorted topologically. A relation names the infix operator of its spelling where there is
// one, and otherwise the prefix, postfix, named or shape one. A relation naming no operator in ops, relations forming a
// cycle, a level related to nothing, two levels left unordered, and two associativities in one level, save nonassoc in
// a level that chains, declared before or after its stater (`isa` in `<`'s chained level, `<=>` in `==`'s chain_na),
// are errors naming the operators: no order is guessed.
func Levels(ops []Operator) ([]Level, error) {
	type key = [2]string
	var keys []key
	index := map[key]int{}
	for _, op := range ops {
		k := key{op.Name, op.Fixity}
		if _, seen := index[k]; !seen {
			index[k] = len(keys)
			keys = append(keys, k)
		}
	}
	label := func(i int) string { return label(keys[i][0], keys[i][1]) }
	target := func(op Operator, attr, name string) (int, error) {
		for _, fixity := range []string{"infix", "prefix", "postfix", "named", "unary", "listop", "term"} {
			if j, ok := index[key{name, fixity}]; ok {
				return j, nil
			}
		}
		return 0, fmt.Errorf("sub %s: :%s(%s) names no declared operator", op.Name, attr, name)
	}

	// Each operator's level is the root of its :equiv joins.
	parent := make([]int, len(keys))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	type edge struct{ tight, loose int }
	var edges []edge
	for _, op := range ops {
		i := index[key{op.Name, op.Fixity}]
		equivs := op.Equiv
		if anchor := classAnchors[op.Class]; anchor != "" {
			equivs = append(slices.Clone(equivs), anchor)
		}
		for _, name := range equivs {
			j, err := target(op, "equiv", name)
			if err != nil {
				return nil, err
			}
			parent[find(j)] = find(i)
		}
		for _, name := range op.Tighter {
			j, err := target(op, "tighter", name)
			if err != nil {
				return nil, err
			}
			edges = append(edges, edge{i, j})
		}
		for _, name := range op.Looser {
			j, err := target(op, "looser", name)
			if err != nil {
				return nil, err
			}
			edges = append(edges, edge{j, i})
		}
	}

	// The levels, in the order their first operator is declared, each with the associativity its operators state.
	var roots []int
	levels := map[int]*Level{}
	stated := map[int]string{}
	for i := range keys {
		r := find(i)
		if levels[r] == nil {
			levels[r] = &Level{}
			roots = append(roots, r)
		}
		levels[r].Ops = append(levels[r].Ops, label(i))
	}
	for _, op := range ops {
		if op.Assoc == "" {
			continue
		}
		i := index[key{op.Name, op.Fixity}]
		l := levels[find(i)]
		if chaining[l.Assoc] && op.Assoc == "nonassoc" || l.Assoc == "nonassoc" && chaining[op.Assoc] {
			if chaining[op.Assoc] {
				l.Assoc, stated[find(i)] = op.Assoc, label(i)
			}
			continue
		}
		if l.Assoc != "" && l.Assoc != op.Assoc {
			return nil, fmt.Errorf("%s states :assoc(%s) and %s :assoc(%s), in one level", stated[find(i)], l.Assoc, label(i), op.Assoc)
		}
		l.Assoc, stated[find(i)] = op.Assoc, label(i)
	}

	// Sort the levels: each step takes the one level no remaining level is tighter than.
	looser := map[int][]int{}
	tighterCount := map[int]int{}
	touched := map[int]bool{}
	for _, e := range edges {
		t, l := find(e.tight), find(e.loose)
		looser[t] = append(looser[t], l)
		tighterCount[l]++
		touched[t], touched[l] = true, true
	}
	if len(roots) > 1 {
		for _, r := range roots {
			if !touched[r] {
				return nil, fmt.Errorf("operator %s is related to no other operator", strings.Join(levels[r].Ops, ", "))
			}
		}
	}
	names := func(rs []int) string {
		var out []string
		for _, r := range rs {
			out = append(out, levels[r].Ops...)
		}
		return strings.Join(out, ", ")
	}
	var order []Level
	remaining := slices.Clone(roots)
	for len(remaining) > 0 {
		var ready []int
		for _, r := range remaining {
			if tighterCount[r] == 0 {
				ready = append(ready, r)
			}
		}
		switch {
		case len(ready) == 0:
			return nil, fmt.Errorf("precedence relations form a cycle among %s", names(inCycle(remaining, looser)))
		case len(ready) > 1:
			return nil, fmt.Errorf("precedence relations leave %s unordered", names(ready))
		}
		r := ready[0]
		order = append(order, *levels[r])
		remaining = slices.DeleteFunc(remaining, func(x int) bool { return x == r })
		for _, l := range looser[r] {
			tighterCount[l]--
		}
	}
	return order, nil
}

// inCycle is remaining less the levels looser than the cycle and on none: each step drops the levels no remaining
// level is looser than, so the error names the cycle's operators and not every level below it.
func inCycle(remaining []int, looser map[int][]int) []int {
	for {
		kept := slices.DeleteFunc(slices.Clone(remaining), func(r int) bool {
			return !slices.ContainsFunc(looser[r], func(l int) bool { return slices.Contains(remaining, l) })
		})
		if len(kept) == len(remaining) {
			return kept
		}
		remaining = kept
	}
}

// chaining are the associativities of a level that chains, which may hold operators stating nonassoc: perly.y's CHRELOP
// beside NCRELOP (`<` and `isa`) and CHEQOP beside NCEQOP (`==` and `<=>`) (M1a isa amendment §2.2).
var chaining = map[string]bool{"chained": true, "chain_na": true}

// LibraryLevels is Levels over CORE.tpm's operators, core, and a library's, library, refusing a library operator that
// names one of CORE.tpm's coreClasses or states nonassoc in a level that chains, with a reason naming it: both are
// CORE.tpm's (perigrin, "CORE.tpm only (Recommended)"), as in RD's library reader.
func LibraryLevels(core, library []Operator) ([]Level, error) {
	levels, err := Levels(slices.Concat(core, library))
	if err != nil {
		return nil, err
	}
	for _, op := range library {
		if coreClasses[op.Class] {
			return nil, fmt.Errorf("sub %s: :infix(%s) names CORE.tpm's class; a library names only XS::Parse::Infix's", op.Name, op.Class)
		}
		if op.Assoc != "nonassoc" {
			continue
		}
		label := op.Name
		if op.Fixity != "infix" && op.Fixity != "named" {
			label = op.Fixity + " " + op.Name
		}
		for _, l := range levels {
			if chaining[l.Assoc] && slices.Contains(l.Ops, label) {
				return nil, fmt.Errorf("sub %s: :assoc(nonassoc) in a %s level; only CORE.tpm states nonassoc in a level that chains", op.Name, l.Assoc)
			}
		}
	}
	return levels, nil
}
