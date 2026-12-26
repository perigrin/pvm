// ABOUTME: analyzeEdit re-lowers and re-analyzes only the top-level subs an edit damages, keeping the rest (§6.10.5 item 4).
// ABOUTME: Damage is read off Repair's re-parsed region, or a tree diff after a full parse; Class B, top-level and error edits go full.

package psc

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lower"
	"tamarou.com/pvm/internal/parse"
)

// analyze lowers and type-checks root, and reports its syntax errors beside
// what inference reports, in source order, under §6.8.4 (diagfilter.go):
// the syntax errors through diagFilter, and no type diagnostic from where
// one stands. The LSP analyses through it; psc check, analyze and parse
// read the chart (chartChecker). It polls ctx between lowering and analysis, and returns ctx's
// error if it was cancelled.
func analyze(ctx context.Context, root *parse.Node, opts infer.Options) (*infer.FileAnalysis, error) {
	f := lower.Lower(root)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return gate(infer.AnalyzeLowered(f, lower.NewPositions(root, f), nil, opts), root), nil
}

// gate puts root's syntax errors among fa's diagnostics and drops the type
// diagnostics they gate, under §6.8.4 (diagfilter.go), and returns fa.
func gate(fa *infer.FileAnalysis, root *parse.Node) *infer.FileAnalysis {
	errs, gates := parseErrors(root)
	fa.Diagnostics = append(filterParse(errs), gateTypes(fa.Diagnostics, gates)...)
	slices.SortStableFunc(fa.Diagnostics, func(a, b infer.Diagnostic) int {
		return int(a.StartByte) - int(b.StartByte)
	})
	return fa
}

// analyzeEdit is analyze(ctx, root, opts) for root, the parse of an edited
// buffer, given prev, the analysis analyze or analyzeEdit made of prevRoot,
// the parse before the edit. It re-lowers and re-analyzes only the subs the
// edit damaged and keeps the lowering and analysis of the rest; an edit that
// damaged none walks no sub. A Full damage, or a prev that cannot be reused,
// takes analyze's path. It returns the damage it acted on.
//
// r is the region parse.Repair re-parsed to build root from prevRoot, and
// the damage is read off it (damageFromRepair); nil, for a root parsed
// whole, reads it off the two trees (damageFromTreeDiff).
//
// prev is not changed, and like analyze it polls ctx between lowering
// and analysis.
func analyzeEdit(ctx context.Context, prevRoot *parse.Node, prev *infer.FileAnalysis, root *parse.Node, r *parse.Damage, opts infer.Options) (*infer.FileAnalysis, editDamage, error) {
	var d editDamage
	if r != nil {
		d = damageFromRepair(prevRoot, root, *r)
	} else {
		d = damageFromTreeDiff(prevRoot, root)
	}
	if prev == nil || d.Full {
		fa, err := analyze(ctx, root, opts)
		return fa, d, err
	}
	f, ok := lower.Relower(prev.File, root, d.Subs)
	if !ok {
		fa, err := analyze(ctx, root, opts)
		return fa, editDamage{Full: true, Reason: "a damaged sub is not in the lowered tree"}, err
	}
	pos := lower.NewPositions(root, f)
	if err := ctx.Err(); err != nil {
		return nil, d, err
	}
	fa, ok := infer.Reanalyze(prev, f, pos, d.Subs, nil, opts)
	if !ok {
		fa, err := analyze(ctx, root, opts)
		return fa, editDamage{Full: true, Reason: "the analysis before the edit does not replay"}, err
	}
	return gate(fa, root), d, nil
}

// editDamage is what an edit invalidates of a file's lowering and analysis.
//
// Full means re-lower and re-analyze everything; Subs is then nil. Otherwise
// Subs is the anchors, as lower.ID.Anchor spells them in the new tree, of
// the top-level subs to re-lower and re-analyze, in source order, and
// everything else -- the other subs and all code outside any sub -- keeps
// its lowering and analysis, shifted. No Subs and not Full is an edit that
// changed nothing the analysis reads, such as one inside top-level trivia.
type editDamage struct {
	Full bool
	// ClassB is set with Full when a declaration changed (§6.1.2 Class B).
	ClassB bool
	// Reason says why Full, for a test or a log to read.
	Reason string
	Subs   []string
}

// damageFromTreeDiff is the damage an edit did, read off the full parses of
// the buffer before it (oldRoot) and after it (newRoot); nil is an empty file.
//
// A top-level sub is one named sub not inside another, which is what opens
// an anchor at the top of lower.AssignIDs. It is damaged when anything its
// lowering or analysis reads changed:
//
//   - its own subtree, every field of every node compared, with its offsets
//     moved by however far the edit shifted it (parse.TreeDiffShifted);
//   - a sub it calls, by name, transitively: a caller's analysis reads its
//     callee's return and parameter types and, for a guard, its body.
//
// The edit goes full instead when what it changed reaches beyond the subs:
//
//   - a declaration (Class B): a `sub` or `method`'s name, prototype,
//     attributes or signature, a `package` or `class`, a `field`, an `our`,
//     a `use` or `no`, or a BEGIN block, added, removed or edited, anywhere;
//   - whether the file has a parse error, which gates what is published and
//     is how a missing `}` that re-nests later subs shows;
//   - the set of top-level subs, or any non-trivia node outside them;
//   - which variables a damaged sub assigns (infer.AssignedNames), which
//     widens their type for every other sub that reads them;
//   - a damaged sub assigning a variable declared at file scope: what it
//     assigns an aggregate is the element type every later reader sees,
//     and a scalar keeps its class and possible-undef mark the same way;
//   - top-level code calling a damaged sub.
//
// An edit inside top-level trivia, whitespace or a comment between two subs,
// leaves every sub a shifted copy and every node outside them equal, so it
// damages nothing.
//
// shortcut: a method call is not a dependency, because infer types one only
// through the project index, which psc does not pass; when infer resolves a
// method to a sub of the file, add `->name` to callees.
func damageFromTreeDiff(oldRoot, newRoot *parse.Node) editDamage {
	oldRoot, newRoot = orEmpty(oldRoot), orEmpty(newRoot)
	if oldRoot.HasError != newRoot.HasError {
		return full(false, "parse error status changed")
	}
	if d := declarationDiff(oldRoot, newRoot); d != "" {
		return full(true, "a declaration changed: %s", d)
	}
	oldSubs, newSubs := outerSubs(oldRoot), outerSubs(newRoot)
	if len(oldSubs) != len(newSubs) {
		return full(false, "%d top-level subs became %d", len(oldSubs), len(newSubs))
	}
	oldSet, newSet := map[*parse.Node]bool{}, map[*parse.Node]bool{}
	for i := range oldSubs {
		if oldSubs[i].anchor != newSubs[i].anchor {
			return full(false, "top-level sub %s became %s", oldSubs[i].anchor, newSubs[i].anchor)
		}
		oldSet[oldSubs[i].node], newSet[newSubs[i].node] = true, true
	}
	if d := skeletonDiff(oldRoot, newRoot, newRoot.End-oldRoot.End, oldSet, newSet); d != "" {
		return full(false, "top-level edit: %s", d)
	}

	damaged := make([]bool, len(newSubs))
	for i := range newSubs {
		changed, why := subChanged(oldSubs[i], newSubs[i])
		if why != "" {
			return full(false, "%s", why)
		}
		damaged[i] = changed
	}
	return spread(newRoot, newSubs, newSet, damaged)
}

// damageFromRepair is damageFromTreeDiff(oldRoot, newRoot) for newRoot,
// the tree parse.Repair built from oldRoot, re-parsing only r: outside r
// every top-level statement is a shifted copy of oldRoot's, so only the
// statements inside it are compared, and the rules that read the whole file
// -- callers, top-level calls, file-scoped variables -- run over newRoot.
func damageFromRepair(oldRoot, newRoot *parse.Node, r parse.Damage) editDamage {
	if oldRoot.HasError != newRoot.HasError {
		return full(false, "parse error status changed")
	}
	delta := newRoot.End - oldRoot.End
	// The region's statements, as a file of their own on each side.
	region := func(root *parse.Node, end int) *parse.Node {
		f := &parse.Node{Kind: parse.SourceFile, Start: r.Start, End: end}
		for _, c := range root.Children {
			if r.Start <= c.Start && c.End <= end {
				f.Children = append(f.Children, c)
			}
		}
		return f
	}
	oldReg, newReg := region(oldRoot, r.End-delta), region(newRoot, r.End)
	if d := declarationDiff(oldReg, newReg); d != "" {
		return full(true, "a declaration changed: %s", d)
	}
	oldIn, newIn := outerSubs(oldReg), outerSubs(newReg)
	if len(oldIn) != len(newIn) {
		return full(false, "%d subs in the re-parsed region became %d", len(oldIn), len(newIn))
	}
	oldSet, inSet := map[*parse.Node]bool{}, map[*parse.Node]bool{}
	for i := range oldIn {
		if oldIn[i].anchor != newIn[i].anchor {
			return full(false, "top-level sub %s became %s", oldIn[i].anchor, newIn[i].anchor)
		}
		oldSet[oldIn[i].node], inSet[newIn[i].node] = true, true
	}
	if d := skeletonDiff(oldReg, newReg, delta, oldSet, inSet); d != "" {
		return full(false, "top-level edit: %s", d)
	}
	newSubs := outerSubs(newRoot)
	newSet := map[*parse.Node]bool{}
	damaged := make([]bool, len(newSubs))
	j := 0
	for i, s := range newSubs {
		newSet[s.node] = true
		if !inSet[s.node] {
			continue
		}
		changed, why := subChanged(oldIn[j], newIn[j])
		if why != "" {
			return full(false, "%s", why)
		}
		damaged[i] = changed
		j++
	}
	return spread(newRoot, newSubs, newSet, damaged)
}

// subChanged reports that the top-level sub n differs from o, its old
// self, and why the edit goes full when n assigns other variables than o.
func subChanged(o, n outerSub) (changed bool, full string) {
	if parse.TreeDiffShifted(o.node, n.node, n.node.Start-o.node.Start) == "" {
		return false, ""
	}
	if !maps.Equal(writes(o.node), writes(n.node)) {
		return true, n.anchor + " changes which variables it assigns"
	}
	return true, ""
}

// full is the Full damage of an edit, ClassB when a declaration changed.
func full(classB bool, format string, args ...any) editDamage {
	return editDamage{Full: true, ClassB: classB, Reason: fmt.Sprintf(format, args...)}
}

// spread is the damage of the subs of newRoot marked in damaged, newRoot's
// top-level subs in order, newSet their nodes: the subs calling them,
// transitively, are damaged too, and top-level code calling one, or one
// assigning a file-scoped variable, makes the edit full.
func spread(newRoot *parse.Node, newSubs []outerSub, newSet map[*parse.Node]bool, damaged []bool) editDamage {
	names := map[string]bool{}
	for i, s := range newSubs {
		if damaged[i] {
			names[s.name] = true
		}
	}
	if len(names) == 0 {
		return editDamage{}
	}
	calls := make([]map[string]bool, len(newSubs))
	for i, s := range newSubs {
		calls[i] = callees(s.node, nil)
	}
	for grew := true; grew; {
		grew = false
		for i, s := range newSubs {
			if !damaged[i] && intersects(calls[i], names) {
				damaged[i], names[s.name], grew = true, true, true
			}
		}
	}
	if intersects(callees(newRoot, newSet), names) {
		return full(false, "top-level code calls a damaged sub")
	}
	file := fileVars(newRoot, newSet)
	for i, s := range newSubs {
		if damaged[i] && intersects(writes(s.node), file) {
			return full(false, "%s assigns a file-scoped variable", s.anchor)
		}
	}
	var out editDamage
	for i, s := range newSubs {
		if damaged[i] {
			out.Subs = append(out.Subs, s.anchor)
		}
	}
	return out
}

func orEmpty(root *parse.Node) *parse.Node {
	if root == nil {
		return &parse.Node{Kind: parse.SourceFile}
	}
	return root
}

// outerSub is a top-level sub: its declaration node, its name as a call
// names it (unqualified), and its anchor in lower.AssignIDs' spelling.
type outerSub struct {
	node   *parse.Node
	name   string
	anchor string
}

// outerSubs is root's top-level subs in source order, numbered as
// lower.AssignIDs numbers same-named anchors.
func outerSubs(root *parse.Node) []outerSub {
	var out []outerSub
	seen := map[string]int{}
	var walk func(n *parse.Node)
	walk = func(n *parse.Node) {
		if key, ok := lower.AnchorKey(n); ok {
			out = append(out, outerSub{node: n, name: baseName(n.Children[0].Text), anchor: fmt.Sprintf("%s#%d", key, seen[key])})
			seen[key]++
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}

// declarationDiff is the first Class B declaration that differs between
// the two trees, or "".
func declarationDiff(oldRoot, newRoot *parse.Node) string {
	a, b := declarations(oldRoot), declarations(newRoot)
	if len(a) != len(b) {
		return fmt.Sprintf("%d declarations became %d", len(a), len(b))
	}
	for i := range a {
		if d := parse.TreeDiffShifted(a[i], b[i], b[i].Start-a[i].Start); d != "" {
			return fmt.Sprintf("%v %q: %s", a[i].Kind, a[i].Text, d)
		}
	}
	return ""
}

// declarations is every Class B declaration under root in preorder: a
// `use` or `no` and a BEGIN block whole, the others without their body.
func declarations(root *parse.Node) []*parse.Node {
	var out []*parse.Node
	var walk func(n *parse.Node)
	walk = func(n *parse.Node) {
		switch {
		case n.Kind == parse.Use && n.Text != "require", n.Kind == parse.Phaser && n.Text == "BEGIN":
			out = append(out, n)
		case n.Kind == parse.Declaration:
			switch n.Text {
			case "sub", "method", "package", "class", "field", "our":
				out = append(out, head(n))
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}

// head is a copy of a declaration without its trailing block, ending
// where the block starts: `sub f($) :lvalue` of `sub f($) :lvalue {...}`.
func head(n *parse.Node) *parse.Node {
	h := *n
	if k := len(n.Children) - 1; k >= 0 && n.Children[k].Kind == parse.Block {
		h.Children, h.End, h.HasError = n.Children[:k], n.Children[k].Start, false
	}
	return &h
}

// skeletonDiff compares the two trees outside their top-level subs (the
// nodes in oldSubs and newSubs), every field of every node, where an
// offset is equal either as it was or moved by delta, the edit's length
// change: a node before the edit keeps its offsets, one after it moves by
// delta, and one around it, the file or a package block, keeps its start.
func skeletonDiff(o, n *parse.Node, delta int, oldSubs, newSubs map[*parse.Node]bool) string {
	if oldSubs[o] || newSubs[n] {
		if oldSubs[o] && newSubs[n] {
			return ""
		}
		return fmt.Sprintf("a sub and a %v at %d", n.Kind, n.Start)
	}
	oc, nc := *o, *n
	oc.Children, nc.Children = nil, nil
	for _, f := range []struct {
		old int
		new *int
	}{{o.Start, &nc.Start}, {o.End, &nc.End}, {o.InnerStart, &nc.InnerStart}, {o.InnerEnd, &nc.InnerEnd}} {
		if *f.new == f.old+delta {
			*f.new = f.old
		}
	}
	if d := parse.TreeDiff(&oc, &nc); d != "" {
		return fmt.Sprintf("%v at %d: %s", n.Kind, n.Start, d)
	}
	if len(o.Children) != len(n.Children) {
		return fmt.Sprintf("%v at %d: %d children became %d", n.Kind, n.Start, len(o.Children), len(n.Children))
	}
	for i := range o.Children {
		if d := skeletonDiff(o.Children[i], n.Children[i], delta, oldSubs, newSubs); d != "" {
			return d
		}
	}
	return ""
}

// writes is the name of every variable an assignment under the sub n
// writes, as infer.AssignedNames reads it off n lowered on its own.
func writes(n *parse.Node) map[string]bool {
	return infer.AssignedNames(lower.Lower(&parse.Node{Kind: parse.SourceFile, Start: n.Start, End: n.End, Children: []*parse.Node{n}}))
}

// fileVars is the name of every variable named outside the nodes in subs,
// which includes every variable declared at file scope.
func fileVars(n *parse.Node, subs map[*parse.Node]bool) map[string]bool {
	out := map[string]bool{}
	var walk func(n *parse.Node)
	walk = func(n *parse.Node) {
		if subs[n] {
			return
		}
		if n.Kind == parse.Term && n.Text != "" && strings.ContainsRune("$@%", rune(n.Text[0])) {
			out[n.Text] = true
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// callees is the unqualified name of every sub called under n, outside
// the nodes in skip: a call, an `&name`, and a sort comparator; not a
// method call (see damageFromTreeDiff's shortcut).
func callees(n *parse.Node, skip map[*parse.Node]bool) map[string]bool {
	out := map[string]bool{}
	var walk func(n *parse.Node, method bool)
	walk = func(n *parse.Node, method bool) {
		if skip[n] {
			return
		}
		switch {
		case n.Kind == parse.Call && !method:
			out[baseName(n.Text)] = true
		case n.Kind == parse.Term && (strings.HasPrefix(n.Text, "&") || n.Comparator):
			out[baseName(n.Text)] = true
		}
		for i, c := range n.Children {
			// `$obj->name(...)` is a Call right of `->`: a method call.
			walk(c, n.Kind == parse.Binary && n.Text == "->" && i == 1)
		}
	}
	walk(n, false)
	return out
}

// baseName is a sub's name without its `&` or package: f of `&Foo::f`.
func baseName(name string) string {
	name = strings.TrimPrefix(name, "&")
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	return name
}

func intersects(a, b map[string]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}
