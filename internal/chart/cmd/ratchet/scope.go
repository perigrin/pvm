// ABOUTME: The ratchet's one scope builder: the chart's own scope from its loader, for the verdicts and the oracle alike.
// ABOUTME: RD's scope, converted into the chart's types, stays here only to feed the bar's RD-scope figure.

package main

import (
	"maps"
	"os"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parse"
)

// chartScope is the chart's own scope for src (M1a §5.5, K10): load.Load over it, searching dirs in order, each
// declaration and library operator from its position, in its package, as load gives them, and each module the load
// refused as "module\treason". chartInputs and the oracle's chart subject both read it; a var so a test can see that.
var chartScope = func(src []byte, dirs []string) (forest.Scope, []string) {
	if extra := os.Getenv("CHART_EXTRA_INC"); extra != "" { // SCRATCH PROTOTYPE: perl's default @INC after the corpus's
		dirs = append(slices.Clip(dirs), strings.Split(extra, ":")...)
	}
	res := load.Load(src, dirs...)
	var sc forest.Scope
	if lex.ProtoMode == "tags" {
		sc.Hints = load.HintTags(src, dirs)
	}
	for _, u := range res.Unread {
		sc.Untaggable = append(sc.Untaggable, forest.Import{Name: u.Name, Pos: u.Pos, Package: u.Package})
	}
	for _, d := range res.Decls {
		sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
			Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
	}
	for _, op := range res.Operators {
		sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos})
	}
	var refused []string
	for _, r := range res.Refused {
		refused = append(refused, r.Module+"\t"+r.Reason)
	}
	return sc, refused
}

// rdScope is recursive descent's scope facts over root, src's tree, in forest.Scope's types, as RD's scope is: its
// imports file-wide (rdImports) and its library operators from the end of the statement bringing each in
// (rdOperators). It feeds only the oracle's chart-rdscope subject, the bar's comparison.
func rdScope(tab *grammar.Tables, src []byte, root *parse.Node) forest.Scope {
	return forest.Scope{Imports: rdImports(parse.Imports(root)), LibraryOperators: rdOperators(tab, src, root)}
}

// rdImports are parse.Imports' entries in forest.Import, file-wide: each at position 0, keyed by name as RD keys it
// (package ""), in name order.
func rdImports(imports map[string]parse.Import) []forest.Import {
	var out []forest.Import
	for _, name := range slices.Sorted(maps.Keys(imports)) {
		im := imports[name]
		out = append(out, forest.Import{Name: name, Prototype: im.Prototype, PrototypeKnown: im.PrototypeKnown, Local: im.Local})
	}
	return out
}

// rdOperators are parse.LibraryOperators' entries in forest.LibraryOperator: each from the end of the statement that
// starts at its From (forest.StatementEnd: BEGIN imports it at the use's ;, or a BEGIN block's }), placed by RD's
// binding powers against those of grammar.PlugopAnchors. RD's tree is not read for the end: where RD recovers from an
// error its statement node ends early (`use My::Ops (1 plus 2);`).
func rdOperators(tab *grammar.Tables, src []byte, root *parse.Node) []forest.LibraryOperator {
	ops := parse.LibraryOperators(root)
	if len(ops) == 0 {
		return nil
	}
	anchors := map[string]int{}
	for _, a := range grammar.PlugopAnchors() {
		if info, ok := parse.InfixInfo(a); ok {
			anchors[a] = info.BP
		}
	}
	var out []forest.LibraryOperator
	for _, op := range ops {
		out = append(out, forest.LibraryOperator{Name: op.Name, Pos: forest.StatementEnd(tab, src, op.From),
			Level: grammar.LibraryLevel{Class: op.Class, Level: op.Info.BP, Anchors: anchors}})
	}
	return out
}
