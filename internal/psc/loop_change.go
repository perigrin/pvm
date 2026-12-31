// ABOUTME: A change of the array a foreach loop runs over, which perl's documentation warns against (perlsyn, "Foreach
// ABOUTME: Loops"): a pass over the parse tree of its own, apart from the types. Where it cannot be sure it says nothing.

package psc

import (
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/infer"
	reports "tamarou.com/pvm/internal/source"
)

// loopArray is one array as the file can be sure of it: the one declared at decl, or, with ref, the one the variable
// declared there refers to.
type loopArray struct {
	ref  bool
	name string
	decl cst.Span
}

// arrayChange is what a statement does to an array, as far as a loop over it can tell.
type arrayChange int

const (
	arrayMoves    arrayChange = iota // elements change place: shift, unshift, splice
	arrayShrinks                     // the end goes: pop, `$#a--`
	arrayAssigned                    // other contents: `@a = ...`
	arrayGrows                       // the end grows, of which no loop is told
	arraySwaps                       // what only a loop over copied pointers minds: splice of as many as it takes out
	arrayInserts                     // splice that takes nothing out, which only a loop over the array minds
)

// changeAt is one change of the body of a loop.
type changeAt struct {
	n     cst.SPPFNode
	array loopArray
	does  arrayChange
	moves int // +1 where it only adds elements, -1 where it only removes them, else 0
	stmt  int // where the statement it is in starts, -1 in a `continue` block
	// op is "shift" or "pop" where that is the change and nothing inside the body repeats it, else "".
	op      string
	shift   bool // a `shift`
	indexed bool // a `splice` at an offset that is not written out
}

type loopPass struct {
	src   []byte
	a     *analysis
	found map[cst.ID]reports.Diagnostic
	// labels is each label met, by where what it labels starts.
	labels map[int]string
}

// loopChanges is a diagnostic at each change of an array that a foreach loop running over it can see, in source order.
// a is the analysis of src.
func loopChanges(a *analysis, src []byte) []reports.Diagnostic {
	p := &loopPass{src: src, a: a, found: map[cst.ID]reports.Diagnostic{}, labels: map[int]string{}}
	p.find(a.SPPF.Root())
	var out []reports.Diagnostic
	for _, d := range p.found {
		out = append(out, d)
	}
	slices.SortFunc(out, func(x, y reports.Diagnostic) int { return int(x.StartByte) - int(y.StartByte) })
	return out
}

// kids are the children of n's reading, none where n is a token, damaged, or settled on no reading.
func (p *loopPass) kids(n cst.SPPFNode) []cst.SPPFNode {
	if n.Readings() == 0 || n.Marks()&cst.Damaged != 0 {
		return nil
	}
	r := 0
	if n.Readings() > 1 {
		var ok bool
		if r, ok = settled(p.a, n); !ok {
			return nil
		}
	}
	out := make([]cst.SPPFNode, n.Children(r))
	for i := range out {
		out[i] = n.Child(r, i)
	}
	return out
}

// find looks for loops in n.
func (p *loopPass) find(n cst.SPPFNode) {
	kids := p.kids(n)
	if n.Readings() == 1 {
		switch rule := infer.RuleText(n.Rule(0)); {
		case rule == "labfullstmt ::= LABEL PERLY_COLON barestmt":
			p.labels[kids[2].Span().Start] = p.text(kids[0])
		case rule == "sideff ::= expr KW_FOR condition":
			p.loop(n, kids[2], kids[:1], cst.SPPFNode{}, "")
		case strings.HasPrefix(rule, "bare_statement_for ::="):
			list, body, own := -1, []cst.SPPFNode{}, cst.SPPFNode{}
			for i, k := range kids {
				switch k.Symbol() {
				case "mexpr":
					list = i
				case "mblock", "cont":
					body = append(body, k)
				case "scalar":
					own = k
				}
			}
			if list >= 0 { // the C-style `for (;;)` has none
				p.loop(n, kids[list], body, own, p.labels[n.Span().Start])
			}
		}
	}
	for _, k := range kids {
		p.find(k)
	}
}

// loop reports the changes in body of an array that list, what the loop n runs over, holds. own is the loop's variable
// where the loop does not declare it, else no node, and label the loop's label.
func (p *loopPass) loop(n, list cst.SPPFNode, body []cst.SPPFNode, own cst.SPPFNode, label string) {
	over, copied := p.runsOver(list)
	if len(over) == 0 {
		return
	}
	s := &loopScan{kept: map[loopArray]bool{}, written: map[cst.Span]bool{}}
	if own != (cst.SPPFNode{}) {
		p.write(s, own)
	}
	leaves := -1 // where the last of what may leave the loop ends
	for i, b := range body {
		leaves = max(leaves, p.lastLeave(b, jumpFrom{label: label}))
		first := len(s.changes)
		p.scan(b, b.Span().Start, s)
		if i > 0 { // the `continue` block: what leaves the loop from the body passes it by
			for j := first; j < len(s.changes); j++ {
				s.changes[j].stmt = -1
			}
		}
	}
	added, removed := map[loopArray]bool{}, map[loopArray]bool{}
	for _, c := range s.changes {
		added[c.array] = added[c.array] || c.moves > 0
		removed[c.array] = removed[c.array] || c.moves < 0
	}
	changed := map[loopArray]map[cst.ID]bool{}
	indexed := false
	for _, c := range s.changes {
		if changed[c.array] == nil {
			changed[c.array] = map[cst.ID]bool{}
		}
		changed[c.array][c.n.ID()] = true
		indexed = indexed || c.indexed
	}
	// A copy does not mend an index, and loses what the body writes its variable.
	hint := ""
	if !indexed && !writesLoopVar(p.a, n) {
		hint = p.hint(n, list, copied)
	}
	exempt := p.visited(list, over, body, s, changed)
	for _, c := range s.changes {
		switch {
		case !slices.Contains(over, c.array), s.kept[c.array], c.array.ref && s.written[c.array.decl],
			added[c.array] && removed[c.array], // an element may only be moved
			c.stmt < leaves,
			c.does == arrayGrows,
			copied && c.does == arrayInserts,
			copied && c.array == exempt,
			copied && c.does == arrayMoves && c.moves > 0, // unshift frees nothing
			!copied && c.does == arraySwaps:
			continue
		}
		does := "perl then skips elements of the loop or gives one again"
		switch {
		case copied:
			does = `perl may then die with "Use of freed value in iteration", or give undef or another value`
		case c.does == arrayShrinks:
			does = "the loop then ends before the last elements"
		case c.does == arrayAssigned:
			does = "the loop then goes on at the same position in what the array then holds"
		}
		sp := c.n.Span()
		p.found[c.n.ID()] = reports.Diagnostic{StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: reports.Warning,
			Code: CodeLoopChangesArray, Message: "this changes `" + c.array.String() + "` while a loop runs over it: " + does,
			Suggestion: hint}
		if d := p.found[c.n.ID()]; hint != "" && !copied && c.shift && !s.jumps && len(changed[c.array]) == 1 &&
			p.alone(body, c.n, "shift "+c.array.String()) && !p.pairs(n) {
			name := c.array.String()
			d.Suggestion += ", or take the elements with `while (" + name + ") { my $x = shift " + name +
				"; ... }` in place of this `shift`"
			p.found[c.n.ID()] = d
		}
	}
}

// visited is the array of which a loop over list, a copied one, frees only elements it has been to, or none: where one
// pass takes one element at most, by `shift` from the array the list starts with, or by `pop` from the one array
// `reverse` alone lists, and the array stands once in the list.
func (p *loopPass) visited(list cst.SPPFNode, over []loopArray, body []cst.SPPFNode, s *loopScan,
	changed map[loopArray]map[cst.ID]bool) loopArray {
	items := slices.DeleteFunc(p.flat(list), func(i cst.SPPFNode) bool {
		in, ok := infer.Parenthesized(i)
		return ok && len(in) == 0
	})
	first, ok := p.array(items[0])
	want := "shift"
	if u, rule := infer.Unwrap(items[0]); len(items) == 1 && strings.HasPrefix(rule, "listop ::=") &&
		strings.TrimPrefix(p.firstWord(u), "CORE::") == "reverse" {
		if args := p.args(u); len(args) == 1 {
			first, ok = p.array(args[0])
			want = "pop"
		}
	}
	if !ok || s.redo || changed[first] == nil ||
		len(slices.DeleteFunc(slices.Clone(over), func(a loopArray) bool { return a != first })) != 1 ||
		slices.ContainsFunc(s.changes, func(c changeAt) bool { return c.array == first && c.op != want }) {
		return loopArray{}
	}
	most := 0
	for _, b := range body {
		most += p.most(b, changed[first])
	}
	if most > 1 {
		return loopArray{}
	}
	return first
}

// most is how many of the nodes of at one run of n may come to: of the branches of an `if`, only one runs.
func (p *loopPass) most(n cst.SPPFNode, at map[cst.ID]bool) int {
	sum, arm := 0, 0
	if at[n.ID()] {
		sum = 1
	}
	kids := p.kids(n)
	branches := slices.ContainsFunc(kids, func(k cst.SPPFNode) bool { return k.Symbol() == "else" })
	for _, k := range kids {
		if s := k.Symbol(); branches && (s == "mblock" || s == "else") {
			arm = max(arm, p.most(k, at))
		} else {
			sum += p.most(k, at)
		}
	}
	return sum + arm
}

// alone is whether the change n is a whole statement of the body itself, which reads as text.
func (p *loopPass) alone(body []cst.SPPFNode, n cst.SPPFNode, text string) bool {
	is := func(n cst.SPPFNode) bool {
		sp := n.Span()
		return strings.TrimSpace(strings.TrimSuffix(string(p.src[sp.Start:sp.End]), ";")) == text
	}
	var in func(b cst.SPPFNode) bool
	in = func(b cst.SPPFNode) bool {
		switch b.Symbol() {
		case "fullstmt":
			sp, at := b.Span(), n.Span()
			return is(b) && is(n) && sp.Start <= at.Start && at.End <= sp.End
		case "mblock", "block", "stmtseq":
			return slices.ContainsFunc(p.kids(b), in)
		}
		return false
	}
	return slices.ContainsFunc(body, in)
}

// pairs is whether the loop n takes its elements several at a time, `for my ($k, $v) (...)`.
func (p *loopPass) pairs(n cst.SPPFNode) bool {
	return slices.ContainsFunc(p.kids(n), func(k cst.SPPFNode) bool { return k.Symbol() == "my_list_of_itervars" })
}

// hint is the way out of the loop n over list, a loop over a copy.
func (p *loopPass) hint(n, list cst.SPPFNode, copied bool) string {
	vars := "$x"
	for _, k := range p.kids(n) {
		if k.Symbol() == "my_list_of_itervars" {
			sp := k.Span()
			vars = "(" + string(p.src[sp.Start:sp.End]) + ")"
		}
	}
	sp := list.Span()
	text := string(p.src[sp.Start:sp.End])
	if len(text) > 60 || strings.ContainsAny(text, "\n#") {
		text = "..." // the list as it is written
	}
	if copied {
		text = "(" + text + ")"
	}
	return "loop over a copy, `for my " + vars + " (my @copy = " + text + ")`"
}

func (a loopArray) String() string {
	if a.ref {
		return "@" + a.name
	}
	return a.name
}

// runsOver is the arrays whose elements a loop over list runs over. copied is that perl holds the elements themselves on
// its stack, not the array: so with more than the one array, and with reverse, sort and grep.
func (p *loopPass) runsOver(list cst.SPPFNode) (over []loopArray, copied bool) {
	if a, ok := p.array(p.peel(list)); ok {
		return []loopArray{a}, false
	}
	items := p.flat(list)
	for _, item := range items {
		if a, ok := p.array(item); ok {
			over = append(over, a)
			continue
		}
		u, rule := infer.Unwrap(item)
		if !strings.HasPrefix(rule, "listop ::=") {
			continue
		}
		args := p.args(u)
		switch strings.TrimPrefix(p.firstWord(u), "CORE::") {
		case "reverse", "sort":
		case "grep":
			if !slices.ContainsFunc(p.kids(u), func(k cst.SPPFNode) bool { return k.Symbol() == "block" || k.Symbol() == "indirob" }) && len(args) > 0 {
				args = args[1:] // the expression it tests
			}
		default:
			continue
		}
		for _, arg := range args {
			inner, _ := p.runsOver(arg)
			over = append(over, inner...)
		}
	}
	return over, true
}

// args are the arguments of the list operator u.
func (p *loopPass) args(u cst.SPPFNode) []cst.SPPFNode {
	var args []cst.SPPFNode
	for _, k := range p.kids(u) {
		if s := k.Symbol(); s == "listexpr" || s == "optlistexpr" || s == "optexpr" || s == "expr" || s == "term" || s == "ary" {
			args = append(args, p.flat(k)...)
		}
	}
	return args
}

// peel is n without the parentheses around it, `((@a,))` being `@a`; `((), @a)` is a list of more.
func (p *loopPass) peel(n cst.SPPFNode) cst.SPPFNode {
	for {
		items, ok := infer.Parenthesized(n)
		if !ok {
			items = infer.Items(n)
		}
		u, rule := infer.Unwrap(n)
		switch {
		case len(items) == 1 && items[0].ID() != n.ID():
			n = items[0]
		case rule == "mexpr ::= expr":
			n = u.Child(0, 0)
		default:
			return n
		}
	}
}

// flat is the items of the list n, parentheses taken off.
func (p *loopPass) flat(n cst.SPPFNode) []cst.SPPFNode {
	if in, ok := infer.Parenthesized(n); ok {
		var out []cst.SPPFNode
		for _, k := range in {
			out = append(out, p.flat(k)...)
		}
		return out
	}
	if items := infer.Items(n); len(items) != 1 {
		var out []cst.SPPFNode
		for _, k := range items {
			out = append(out, p.flat(k)...)
		}
		return out
	} else if u, rule := infer.Unwrap(items[0]); rule == "mexpr ::= expr" {
		return p.flat(u.Child(0, 0))
	} else {
		return items
	}
}

// array is the array n is: `@a`, `@$r`, `@{$r}` or `$r->@*` of a variable the file declares.
func (p *loopPass) array(n cst.SPPFNode) (loopArray, bool) {
	u, rule := infer.Unwrap(n)
	switch rule {
	case "ary ::= PERLY_SNAIL":
		name, decl := p.a.NameOf(u)
		return loopArray{name: name, decl: decl}, decl != cst.Span{} || name == "@_" // which no file declares
	case "ary ::= CAST_SNAIL indirob":
		return p.referred(u.Child(0, 1))
	case "term ::= term ARROW CAST_SNAIL":
		return p.referred(u.Child(0, 0))
	}
	return loopArray{}, false
}

// referred is the array that n, `$r` or `{$r}`, refers to.
func (p *loopPass) referred(n cst.SPPFNode) (loopArray, bool) {
	for {
		if name, decl, ok := p.scalar(n); ok {
			return loopArray{ref: true, name: name, decl: decl}, true
		}
		switch n.Symbol() {
		case "indirob", "block", "stmtseq", "fullstmt", "barestmt", "bare_statement_expression", "sideff", "expr":
		default:
			return loopArray{}, false
		}
		var only []cst.SPPFNode
		for _, k := range p.kids(n) {
			if sp := k.Span(); k.Readings() > 0 && sp.End > sp.Start {
				only = append(only, k)
			}
		}
		if len(only) != 1 {
			return loopArray{}, false
		}
		n = only[0]
	}
}

// scalar is the name and declaration of n where it is a scalar variable the file declares.
func (p *loopPass) scalar(n cst.SPPFNode) (string, cst.Span, bool) {
	u, rule := infer.Unwrap(n)
	if rule != "scalar ::= PERLY_DOLLAR" {
		return "", cst.Span{}, false
	}
	name, decl := p.a.NameOf(u)
	return name, decl, decl != cst.Span{} && strings.HasPrefix(name, "$")
}

// arylen is the array n, `$#a`, `$#$r` or `$#{$r}`, is the last index of.
func (p *loopPass) arylen(n cst.SPPFNode) (loopArray, bool) {
	u, rule := infer.Unwrap(n)
	switch rule {
	case "arylen ::= DOLSHARP":
		name, decl := p.a.NameOf(u)
		return loopArray{ref: strings.HasPrefix(name, "$"), name: name, decl: decl}, decl != cst.Span{}
	case "arylen ::= CAST_DOLSHARP indirob":
		return p.referred(u.Child(0, 1))
	}
	return loopArray{}, false
}

// text is n's text where it is one token, "" where it is wider.
func (p *loopPass) text(n cst.SPPFNode) string {
	for r := range n.Readings() {
		if n.Children(r) != 1 || n.Child(r, 0).Readings() != 0 {
			return ""
		}
	}
	sp := n.Span()
	return string(p.src[sp.Start:sp.End])
}

// firstWord is the first token of n.
func (p *loopPass) firstWord(n cst.SPPFNode) string {
	for n.Readings() > 0 {
		kids := p.kids(n)
		i := slices.IndexFunc(kids, func(k cst.SPPFNode) bool { return k.Span().End > k.Span().Start })
		if i < 0 {
			return ""
		}
		n = kids[i]
	}
	sp := n.Span()
	return string(p.src[sp.Start:sp.End])
}

// loopScan is what scan finds in the body of a loop: the changes, the arrays it localizes, so that the loop keeps the one
// it started with, and each scalar it writes, by where it is declared.
type loopScan struct {
	changes []changeAt
	kept    map[loopArray]bool
	written map[cst.Span]bool
	repeats int  // how many loops, maps, greps and sorts inside the body what is scanned stands in
	redo    bool // the body has a `redo`, which runs a pass again
	jumps   bool // the body has a `next`, `last` or `redo`
}

// declaresSub is whether n, with children kids, is a sub or a format declared there, whose code does not run there.
func declaresSub(kids []cst.SPPFNode) bool {
	return slices.ContainsFunc(kids, func(k cst.SPPFNode) bool {
		s := k.Symbol()
		return s == "startsub" || s == "startanonsub" || s == "startformsub"
	})
}

// write notes each scalar of the list t as written.
func (p *loopPass) write(s *loopScan, t cst.SPPFNode) {
	for _, item := range p.flat(t) {
		if _, decl, ok := p.scalar(item); ok {
			s.written[decl] = true
		}
	}
}

// scan notes what n, in the statement at stmt, changes, localizes and writes.
func (p *loopPass) scan(n cst.SPPFNode, stmt int, s *loopScan) {
	kids := p.kids(n)
	if declaresSub(kids) {
		return
	}
	add := func(a loopArray, does arrayChange, moves int) {
		c := changeAt{n: n, array: a, does: does, moves: moves, stmt: stmt}
		if kids[0].Readings() == 0 {
			switch word := strings.TrimPrefix(p.text(kids[0]), "CORE::"); word {
			case "shift", "pop":
				c.shift = word == "shift"
				if s.repeats == 0 {
					c.op = word
				}
			case "splice":
				var args []cst.SPPFNode
				for _, k := range kids[1:] {
					if k.Readings() > 0 {
						args = append(args, p.flat(k)...)
					}
				}
				c.indexed = len(args) > 1 && p.integer(args[1]) == ""
			}
		}
		s.changes = append(s.changes, c)
	}
	if n.Readings() > 0 && len(kids) > 0 {
		rule := infer.RuleText(n.Rule(0))
		if strings.HasPrefix(rule, "bare_statement_for ::=") || strings.HasPrefix(rule, "bare_statement_while") ||
			strings.HasPrefix(rule, "bare_statement_until") || strings.HasPrefix(rule, "sideff ::= expr KW_FOR") ||
			strings.HasPrefix(rule, "sideff ::= expr KW_WHILE") || strings.HasPrefix(rule, "sideff ::= expr KW_UNTIL") ||
			kids[0].Readings() == 0 && slices.Contains([]string{"map", "grep", "sort"}, p.text(kids[0])) {
			s.repeats++
			defer func() { s.repeats-- }()
		}
		if kids[0].Symbol() == "LOOPEX" {
			s.jumps = true
			s.redo = s.redo || strings.TrimPrefix(p.text(kids[0]), "CORE::") == "redo"
		}
		switch sym := n.Symbol(); {
		case sym == "listop" || sym == "term" && len(kids) > 1 && kids[0].Readings() == 0:
			p.scanCall(kids, add, s)
		case strings.HasPrefix(rule, "bare_statement_for ::="):
			for _, k := range kids {
				if k.Symbol() == "scalar" { // `for $r (...)` writes $r
					p.write(s, k)
				}
			}
		case rule == "termbinop ::= term ASSIGNOP term":
			p.scanAssign(kids, add, s)
		case rule == "termunop ::= term POSTDEC" || rule == "termunop ::= PREDEC term" ||
			rule == "termunop ::= term POSTINC" || rule == "termunop ::= PREINC term":
			t := kids[0]
			if strings.HasPrefix(rule, "termunop ::= PRE") {
				t = kids[1]
			}
			p.write(s, t)
			if a, ok := p.arylen(t); ok && strings.HasSuffix(rule, "DEC") || ok && strings.HasPrefix(rule, "termunop ::= PREDEC") {
				add(a, arrayShrinks, -1)
			}
		}
	}
	if n.Symbol() == "fullstmt" {
		stmt = n.Span().Start
	}
	for _, k := range kids {
		p.scan(k, stmt, s)
	}
}

// scanAssign is scan of an assignment, whose children are kids.
func (p *loopPass) scanAssign(kids []cst.SPPFNode, add func(loopArray, arrayChange, int), s *loopScan) {
	op, right := p.text(kids[1]), p.flat(kids[2])
	for _, left := range p.flat(kids[0]) {
		p.write(s, left)
		if a, ok := p.array(left); ok && op == "=" {
			at := slices.IndexFunc(right, func(n cst.SPPFNode) bool {
				b, ok := p.array(n)
				return ok && b == a
			})
			switch {
			case at == 0 && len(right) == 1: // `@a = @a` puts each element where it was
			case at == 0: // `@a = (@a, 1)` adds at the end, but frees what was there
				add(a, arraySwaps, 1)
			case at > 0: // `@a = (0, @a)` is an unshift that frees what was there
				add(a, arrayMoves, 0)
			case len(right) == 0:
				add(a, arrayAssigned, -1)
			default:
				add(a, arrayAssigned, 0)
			}
		}
		if a, ok := p.arylen(left); ok {
			if v := p.integer(kids[2]); op == "-=" || op == "=" && (v == "0" || v == "-1") {
				add(a, arrayShrinks, -1)
			}
		}
	}
}

// integer is n's text where it is an integer, with a minus or without.
func (p *loopPass) integer(n cst.SPPFNode) string {
	sp := n.Span()
	s := string(p.src[sp.Start:sp.End])
	if _, err := strconv.Atoi(s); err != nil {
		return ""
	}
	return s
}

// scanCall is scan of a builtin, `local` or a reference taken, whose children are kids, the first its word.
func (p *loopPass) scanCall(kids []cst.SPPFNode, add func(loopArray, arrayChange, int), s *loopScan) {
	if kids[0].Readings() != 0 {
		return
	}
	var args []cst.SPPFNode
	for _, k := range kids[1:] {
		if k.Readings() > 0 {
			args = append(args, p.flat(k)...)
		}
	}
	if len(args) == 0 {
		return
	}
	a, isArray := p.array(args[0])
	switch word := strings.TrimPrefix(p.text(kids[0]), "CORE::"); word {
	case "local":
		for _, t := range args {
			if a, ok := p.array(t); ok {
				s.kept[a] = true
			}
			p.write(s, t)
		}
	case `\`:
		for _, t := range args {
			p.write(s, t)
		}
	case "undef":
		p.write(s, args[0])
		if isArray {
			add(a, arrayShrinks, -1)
		}
	case "shift":
		if isArray {
			add(a, arrayMoves, -1)
		}
	case "pop":
		if isArray {
			add(a, arrayShrinks, -1)
		}
	case "push", "unshift":
		if isArray && len(args) > 1 {
			does := arrayGrows
			if word == "unshift" {
				does = arrayMoves
			}
			add(a, does, 1)
		}
	case "splice":
		if !isArray {
			return
		}
		if len(args) < 3 {
			add(a, arrayShrinks, -1)
			return
		}
		out, err := strconv.Atoi(p.integer(args[2]))
		known := err == nil && out >= 0
		in := args[3:]
		// a literal or a scalar is one element; anything else may be any number
		single := !slices.ContainsFunc(in, func(n cst.SPPFNode) bool {
			if _, _, ok := p.scalar(n); ok {
				return false
			}
			u, rule := infer.Unwrap(n)
			return rule != "term ::= THING" || p.text(u) == ""
		})
		switch {
		case known && out == 0 && len(in) == 0:
		case len(in) == 0:
			add(a, arrayMoves, -1)
		case known && out == 0 && single:
			add(a, arrayInserts, 1)
		case known && single && out == len(in):
			add(a, arraySwaps, 0)
		case known && single:
			add(a, arrayMoves, 0)
		case known && out > 0: // how many go in is not known, but what is taken out is freed
			add(a, arraySwaps, 0)
		}
	}
}

// jumpFrom is where a jump stands: how many loops and which labels are between it and the loop whose label is label.
type jumpFrom struct {
	label  string
	loops  int
	labels []string
}

// lastLeave is where the last of what may leave the loop ends in n, which stands at in, -1 for none: a call that never
// returns, exec, goto, a last of the loop, or a jump to a label outside it. What cannot be read may be any of these.
func (p *loopPass) lastLeave(n cst.SPPFNode, in jumpFrom) int {
	kids := p.kids(n)
	sp := n.Span()
	switch {
	case n.Readings() == 0:
		return -1
	case kids == nil: // damaged, or settled on no reading
		return sp.End
	case declaresSub(kids):
		return -1
	case neverReturns(p.a, n):
		return sp.End
	}
	switch s := n.Symbol(); {
	case s == "bare_statement_for" || s == "bare_statement_while" || s == "bare_statement_until" || s == "bare_statement_block":
		in.loops++
	case s == "labfullstmt":
		in.labels = append(slices.Clip(in.labels), p.text(kids[0]))
	case (s == "term" || s == "listop") && p.leaves(kids, in):
		return sp.End
	}
	at := -1
	for _, k := range kids {
		at = max(at, p.lastLeave(k, in))
	}
	return at
}

// leaves is whether the term whose children are kids is a jump that may leave the loop from in, or an exec.
func (p *loopPass) leaves(kids []cst.SPPFNode, in jumpFrom) bool {
	word := ""
	if kids[0].Readings() == 0 && (kids[0].Symbol() == "LOOPEX" || p.text(kids[0]) == "exec") {
		word = strings.TrimPrefix(p.text(kids[0]), "CORE::")
	}
	to := ""
	if len(kids) == 2 {
		to = p.firstWord(kids[1])
	}
	switch word {
	case "exec", "goto": // exec returns only where it fails, so no declaration says it never does
		return true
	case "last":
		return to == "" && in.loops == 0 || to != "" && !slices.Contains(in.labels, to)
	case "next", "redo":
		return to != "" && to != in.label && !slices.Contains(in.labels, to)
	}
	return false
}
