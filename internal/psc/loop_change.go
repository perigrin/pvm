// ABOUTME: A change of the array a foreach loop runs over, which perl's documentation warns against (perlsyn, "Foreach
// ABOUTME: Loops"): a pass over the parse tree of its own, apart from the types. Where it cannot be sure it says nothing.

package psc

import (
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/infer"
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
	arrayMoves   arrayChange = iota // elements change place: shift, unshift, splice, assignment
	arrayShrinks                    // the end goes: pop, `@a = ()`
	arrayGrows                      // push
	arraySwaps                      // splice of as many as it takes out, which only a loop over copied pointers minds
	arrayInserts                    // splice that takes nothing out, which only a loop over the array minds
)

// changeAt is one change of the body of a loop: the node, what it does, and the nodes from the body down to it.
type changeAt struct {
	n     cst.SPPFNode
	op    string // "push", "pop", "shift", "unshift", "" for another
	array loopArray
	does  arrayChange
	path  []pathStep
}

// pathStep is a node on the way down and which child the way takes.
type pathStep struct {
	n cst.SPPFNode
	i int
}

type loopPass struct {
	src   []byte
	a     *infer.NodeFileAnalysis
	found map[cst.ID]infer.Diagnostic
}

// loopChanges is a diagnostic at each change of an array that a foreach loop running over it can see, in source order.
// a is the analysis of src.
func loopChanges(a *infer.NodeFileAnalysis, src []byte) []infer.Diagnostic {
	p := &loopPass{src: src, a: a, found: map[cst.ID]infer.Diagnostic{}}
	p.find(a.SPPF.Root(), "")
	var out []infer.Diagnostic
	for _, d := range p.found {
		out = append(out, d)
	}
	slices.SortFunc(out, func(x, y infer.Diagnostic) int { return int(x.StartByte) - int(y.StartByte) })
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
		if r, ok = p.a.Settled[n.ID()]; !ok {
			return nil
		}
	}
	out := make([]cst.SPPFNode, n.Children(r))
	for i := range out {
		out[i] = n.Child(r, i)
	}
	return out
}

// find looks for loops in n, whose label is label.
func (p *loopPass) find(n cst.SPPFNode, label string) {
	kids := p.kids(n)
	if n.Readings() == 1 {
		switch rule := infer.RuleText(n.Rule(0)); {
		case rule == "labfullstmt ::= LABEL PERLY_COLON barestmt":
			label = p.text(kids[0])
		case rule == "sideff ::= expr KW_FOR condition":
			p.loop(kids[2], kids[:1], "")
		case strings.HasPrefix(rule, "bare_statement_for ::="):
			list, body := -1, []cst.SPPFNode{}
			for i, k := range kids {
				switch k.Symbol() {
				case "mexpr":
					list = i
				case "mblock", "cont":
					body = append(body, k)
				}
			}
			if list >= 0 { // the C-style `for (;;)` has none
				p.loop(kids[list], body, label)
			}
		}
	}
	if s := n.Symbol(); s != "labfullstmt" && s != "barestmt" && s != "fullstmt" {
		label = ""
	}
	for _, k := range kids {
		p.find(k, label)
	}
}

// loop reports the changes in body of an array that list, what the loop runs over, holds.
func (p *loopPass) loop(list cst.SPPFNode, body []cst.SPPFNode, label string) {
	over, copied := p.runsOver(list)
	if len(over) == 0 {
		return
	}
	var changes []changeAt
	kept := map[loopArray]bool{}   // localized: the loop keeps the array it started with
	written := map[cst.Span]bool{} // each scalar the body writes, by where it is declared
	for _, b := range body {
		p.scan(b, nil, &changes, kept, written)
	}
	done := map[loopArray]map[string]bool{}
	for _, c := range changes {
		if done[c.array] == nil {
			done[c.array] = map[string]bool{}
		}
		done[c.array][c.op] = true
	}
	for _, c := range changes {
		ops := done[c.array]
		switch {
		case !slices.Contains(over, c.array), kept[c.array], c.array.ref && written[c.array.decl],
			// what one puts on an end and the other takes off may leave the array as it was
			(c.op == "push" || c.op == "pop") && ops["push"] && ops["pop"],
			(c.op == "shift" || c.op == "unshift") && ops["shift"] && ops["unshift"],
			copied && (c.does == arrayGrows || c.does == arrayInserts || c.op == "unshift"),
			!copied && c.does == arraySwaps,
			p.leavesAfter(c, label):
			continue
		}
		severity, does := infer.Warning, "perl then skips elements of the loop or gives one again"
		switch {
		case copied:
			does = `perl may then die with "Use of freed value in iteration", or give undef or another value`
		case c.does == arrayShrinks:
			does = "the loop then ends before the last elements"
		case c.does == arrayGrows:
			severity, does = infer.Info, "the loop also runs over the elements added"
		}
		sp := c.n.Span()
		name := c.array.String()
		hint := "loop over a copy, `for my $x (my @copy = " + name + ")`"
		if !copied && len(over) == 1 {
			hint += ", or take the elements with `while (" + name + ") { my $x = shift " + name + "; ... }`"
		}
		p.found[c.n.ID()] = infer.Diagnostic{StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: severity,
			Code: CodeLoopChangesArray, Message: "this changes `" + c.array.String() + "` while a loop runs over it: " + does,
			Suggestion: hint}
	}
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
	items := p.flat(list)
	if len(items) == 1 && !p.holdsEmpty(list) {
		if a, ok := p.array(items[0]); ok {
			return []loopArray{a}, false
		}
	}
	for _, item := range items {
		if a, ok := p.array(item); ok {
			over = append(over, a)
			continue
		}
		u, rule := infer.Unwrap(item)
		if !strings.HasPrefix(rule, "listop ::=") {
			continue
		}
		var args []cst.SPPFNode
		for _, k := range p.kids(u) {
			if s := k.Symbol(); s == "listexpr" || s == "optlistexpr" || s == "optexpr" || s == "expr" || s == "term" || s == "ary" {
				args = append(args, p.flat(k)...)
			}
		}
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

// holdsEmpty is whether a `()` stands in the list n: perl then copies the pointers of the array beside it too.
func (p *loopPass) holdsEmpty(n cst.SPPFNode) bool {
	items, ok := infer.Parenthesized(n)
	if ok && len(items) == 0 {
		return true
	}
	if !ok {
		if items = infer.Items(n); len(items) == 1 {
			u, rule := infer.Unwrap(items[0])
			return rule == "mexpr ::= expr" && p.holdsEmpty(u.Child(0, 0))
		}
	}
	return slices.ContainsFunc(items, p.holdsEmpty)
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
		return loopArray{name: name, decl: decl}, decl != cst.Span{}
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

// scan notes what n, reached by path, changes, localizes and writes. A sub only declared there runs no code of it.
func (p *loopPass) scan(n cst.SPPFNode, path []pathStep, changes *[]changeAt, kept map[loopArray]bool, written map[cst.Span]bool) {
	kids := p.kids(n)
	if slices.ContainsFunc(kids, func(k cst.SPPFNode) bool {
		s := k.Symbol()
		return s == "startsub" || s == "startanonsub" || s == "startformsub"
	}) {
		return
	}
	add := func(op string, a loopArray, does arrayChange) {
		*changes = append(*changes, changeAt{n: n, op: op, array: a, does: does, path: slices.Clone(path)})
	}
	write := func(t cst.SPPFNode) {
		for _, item := range p.flat(t) {
			if _, decl, ok := p.scalar(item); ok {
				written[decl] = true
			}
		}
	}
	if n.Readings() > 0 && len(kids) > 0 {
		rule := infer.RuleText(n.Rule(0))
		switch s := n.Symbol(); {
		case s == "listop" || s == "term" && len(kids) > 1 && kids[0].Readings() == 0:
			p.scanCall(kids, add, write, kept)
		case rule == "termbinop ::= term ASSIGNOP term":
			op, right := p.text(kids[1]), p.flat(kids[2])
			for _, left := range p.flat(kids[0]) {
				if _, decl, ok := p.scalar(left); ok {
					written[decl] = true
				}
				if a, ok := p.array(left); ok && op == "=" {
					same, ok := a, false
					if len(right) == 1 {
						same, ok = p.array(right[0])
					}
					switch {
					case len(right) == 0:
						add("", a, arrayShrinks)
					case !ok || same != a: // `@a = @a` puts each element where it was
						add("", a, arrayMoves)
					}
				}
				if a, ok := p.arylen(left); ok {
					if v := p.integer(kids[2]); op == "-=" || op == "=" && (v == "0" || v == "-1") {
						add("", a, arrayShrinks)
					}
				}
			}
		case rule == "termunop ::= term POSTDEC" || rule == "termunop ::= PREDEC term":
			t := kids[0]
			if rule == "termunop ::= PREDEC term" {
				t = kids[1]
			}
			write(t)
			if a, ok := p.arylen(t); ok {
				add("", a, arrayShrinks)
			}
		}
	}
	for i, k := range kids {
		p.scan(k, append(path, pathStep{n, i}), changes, kept, written)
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
func (p *loopPass) scanCall(kids []cst.SPPFNode, add func(string, loopArray, arrayChange), write func(cst.SPPFNode), kept map[loopArray]bool) {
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
				kept[a] = true
			}
			write(t)
		}
	case `\`:
		for _, t := range args {
			write(t)
		}
	case "undef":
		write(args[0])
		if isArray {
			add("", a, arrayShrinks)
		}
	case "shift":
		if isArray {
			add(word, a, arrayMoves)
		}
	case "pop":
		if isArray {
			add(word, a, arrayShrinks)
		}
	case "push", "unshift":
		if isArray && len(args) > 1 {
			does := arrayGrows
			if word == "unshift" {
				does = arrayMoves
			}
			add(word, a, does)
		}
	case "splice":
		if !isArray {
			return
		}
		if len(args) < 3 {
			add("", a, arrayShrinks)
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
			add("", a, arrayMoves)
		case known && out == 0 && single:
			add("", a, arrayInserts)
		case known && single && out == len(in):
			add("", a, arraySwaps)
		case known && single:
			add("", a, arrayMoves)
		case known && out > 0: // how many go in is not known, but what is taken out is freed
			add("", a, arraySwaps)
		}
	}
}

// leavesAfter is whether the loop labelled label is always left once c is made: what holds c leaves it, or a statement
// after it in a block around it does before any `next` can skip that.
func (p *loopPass) leavesAfter(c changeAt, label string) bool {
	in := jumpFrom{label: label}
	// at[k] is what stands between the loop and the node path[k]
	at := make([]jumpFrom, len(c.path))
	for k, step := range c.path {
		at[k] = in
		switch s := step.n.Symbol(); {
		case s == "bare_statement_for" || s == "bare_statement_while" || s == "bare_statement_until" || s == "bare_statement_block":
			in.loops++
		case s == "labfullstmt":
			in.labels = append(slices.Clip(in.labels), p.firstWord(step.n))
		case s == "bare_statement_try_catch":
			in.eval = true
		case s == "term" && p.firstWord(step.n) == "eval":
			in.eval = true
		}
	}
	for k := len(c.path) - 1; k >= 0; k-- {
		step := c.path[k]
		if s := step.n.Symbol(); (s == "listop" || s == "term") && p.leaver(step.n, at[k]) {
			return true
		}
		if step.i == 0 && step.n.Readings() == 1 && infer.RuleText(step.n.Rule(0)) == "stmtseq ::= stmtseq fullstmt" {
			next := p.kids(step.n)[1]
			if p.leaves(next, at[k]) {
				return true
			}
			if p.skips(next, at[k]) {
				return false
			}
		}
	}
	return false
}

// jumpFrom is where a jump stands: how many loops and which labels are between it and the loop, whose label is label,
// and whether an eval is.
type jumpFrom struct {
	label  string
	loops  int
	labels []string
	eval   bool
}

// leaver is whether n, a jump or a call, always leaves the loop from in, its arguments run.
func (p *loopPass) leaver(n cst.SPPFNode, in jumpFrom) bool {
	switch word := strings.TrimPrefix(p.firstWord(n), "CORE::"); word {
	case "return", "die", "exit", "croak", "confess":
		return !in.eval
	case "goto":
		return true
	case "last", "next":
		kids := p.kids(n)
		if len(kids) == 1 {
			return word == "last" && in.loops == 0
		}
		if len(kids) == 2 {
			to := p.firstWord(kids[1])
			return !slices.Contains(in.labels, to) && (word == "last" || to != in.label)
		}
	}
	return false
}

// leaves is whether the statement or term n always leaves the loop.
func (p *loopPass) leaves(n cst.SPPFNode, in jumpFrom) bool {
	n, _ = infer.Unwrap(n)
	kids := p.kids(n)
	if len(kids) == 0 {
		return false
	}
	if (n.Symbol() == "term" || n.Symbol() == "listop") && p.leaver(n, in) {
		return true
	}
	rule := infer.RuleText(n.Rule(0))
	switch s := n.Symbol(); {
	case strings.HasPrefix(rule, "sideff ::= expr KW_"):
		return p.leaves(kids[2], in) // what runs always is the condition
	case s == "bare_statement_if" || s == "bare_statement_unless" || s == "else":
		var arms []cst.SPPFNode
		other := false
		for _, k := range kids {
			switch k.Symbol() {
			case "mblock":
				arms = append(arms, k)
			case "else":
				if sp := k.Span(); sp.End > sp.Start {
					arms, other = append(arms, k), true
				}
			case "KW_ELSE":
				other = true
			}
		}
		return other && !slices.ContainsFunc(arms, func(k cst.SPPFNode) bool { return !p.leaves(k, in) })
	case s == "mblock" || s == "stmtseq" || s == "listexpr":
		return slices.ContainsFunc(kids, func(k cst.SPPFNode) bool { return k.Readings() > 0 && p.leaves(k, in) })
	case s == "fullstmt" || s == "barestmt" || s == "bare_statement_expression" || s == "sideff" || s == "expr":
		return p.leaves(kids[0], in)
	}
	return false
}

// skips is whether n holds a `next` or `redo` that may skip what follows it in the loop's turn.
func (p *loopPass) skips(n cst.SPPFNode, in jumpFrom) bool {
	switch n.Symbol() {
	case "bare_statement_for", "bare_statement_while", "bare_statement_until", "bare_statement_block":
		in.loops++
	case "labfullstmt":
		in.labels = append(slices.Clip(in.labels), p.firstWord(n))
	}
	kids := p.kids(n)
	if len(kids) == 0 {
		sp := n.Span()
		word := string(p.src[sp.Start:sp.End])
		return (word == "next" || word == "redo") && in.loops == 0
	}
	if kids[0].Readings() == 0 && len(kids) == 2 {
		if word := p.text(kids[0]); (word == "next" || word == "redo") && p.firstWord(kids[1]) == in.label {
			return true
		}
	}
	return slices.ContainsFunc(kids, func(k cst.SPPFNode) bool { return p.skips(k, in) })
}
