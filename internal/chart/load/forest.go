// ABOUTME: RD's moduleFacts read from a module's chart forest: named subs' prototypes, export, @ISA and glob assignments.
// ABOUTME: A fact read from a node outside some reading of the forest marks the module uncertain rather than trusted.

package load

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// forestReader reads one module's forest.
type forestReader struct {
	tab   *grammar.Tables
	f     *forest.Forest
	s     *lex.Stream
	src   []byte
	file  *file
	facts *Facts
	must  []bool // the nodes in every reading
	// globs are the globs a statements reader has found, `*NAME`, `*{...}` and `*$name`, by the token their * is,
	// to the token after them
	globs  map[int]int
	depth  []int // brace depth before each token of s
	starts []bool
}

// classOn is whether the class feature is in force at token k, as the scanner finds it.
func (r *forestReader) classOn(k int) bool {
	start := r.tok(k).Start
	i, ok := slices.BinarySearchFunc(r.file.toks, start, func(t tok, s int) int { return t.start - s })
	return ok && r.file.class[i]
}

// sym is the id of tab's symbol name, -1 for none.
func sym(tab *grammar.Tables, name string) int {
	return slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == name })
}

// readForest reads RD's moduleFacts from fo, a module's forest over s: as RD's readModule, the top-level statements'
// export assignments, every named sub not lexical, `use base` and `use parent`, @ISA and glob assignments at any depth,
// and the words that load C.
func readForest(tab *grammar.Tables, fo *forest.Forest, s *lex.Stream, f *file) *Facts {
	r := &forestReader{tab: tab, f: fo, s: s, src: f.src, file: f, facts: &Facts{Protos: map[string]string{}}}
	subStmt, sigStmt, assign := sym(tab, "bare_statement_sub_traditional"), sym(tab, "bare_statement_sub_signature"), sym(tab, "termbinop")
	r.must = mandatory(fo, func(sym int32) bool { return int(sym) == subStmt || int(sym) == sigStmt })
	r.layout()
	type found struct {
		n    int32
		kind int
	}
	var nodes []found
	seen := make([]bool, len(fo.Nodes))
	seen[fo.Root] = true
	for work := []int32{fo.Root}; len(work) > 0; {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		switch nd := fo.Nodes[n]; int(nd.Sym) {
		case subStmt, sigStmt:
			nodes = append(nodes, found{n, 0})
		case assign:
			nodes = append(nodes, found{n, 1})
		}
		for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 && !seen[k] {
					seen[k] = true
					work = append(work, k)
				}
			}
		}
	}
	// In source order, as RD reads statements: a tag must be read before an export list built from it.
	slices.SortFunc(nodes, func(a, b found) int { return int(fo.Nodes[a.n].From - fo.Nodes[b.n].From) })

	var lexical [][2]int32 // the spans of my and state subs, whose named subs RD does not read
	for _, nd := range nodes {
		node := fo.Nodes[nd.n]
		inLexical := slices.ContainsFunc(lexical, func(sp [2]int32) bool { return sp[0] < node.From && node.To <= sp[1] })
		switch nd.kind {
		case 0:
			if inLexical {
				continue
			}
			if t := r.text(int(node.From)); t == "my" || t == "state" {
				lexical = append(lexical, [2]int32{node.From, node.To})
				continue
			}
			r.sub(nd.n)
		case 1:
			r.assignment(nd.n)
		}
	}
	for _, u := range f.uses {
		useFacts(r.facts, u)
	}
	for _, t := range f.toks {
		if t.kind == lexer.Word && xsLoaders[t.text] {
			r.facts.LoadsXS = true
		}
	}
	if _, ok := r.facts.Protos["import"]; ok {
		r.facts.Dynamic = true
	}
	return r.facts
}

// useFacts adds to a module's facts what one of its own use statements gives it: `use constant`'s names and `use
// parent` and `use base`'s bases.
func useFacts(facts *Facts, u use) {
	if u.no {
		return
	}
	if u.module == "constant" {
		// constant.pm defines each name with the empty prototype: measured on 5.42.0, `prototype "main::X"` is ""
		// for `use constant X => 2`. RD's readModule does not read a module's own; no module the oracle corpora
		// load declares one, so the differential (rd-differences.txt) holds no such line.
		names, _ := constantNames(u.list)
		for _, name := range names {
			facts.Protos[name] = "()"
		}
	}
	if u.module == "parent" || u.module == "base" {
		if u.version != "" {
			facts.Dynamic = true
		}
		if !u.listGiven {
			return
		}
		names, ok := literalNames(u.list)
		if !ok {
			facts.Dynamic = true
		}
		for _, name := range names {
			noteBase(name, facts)
		}
	}
}

// layout is the brace depth before each token and whether each begins a statement.
func (r *forestReader) layout() {
	n := len(r.s.Tokens)
	r.depth, r.starts = make([]int, n+1), make([]bool, n+1)
	d := 0
	for k := 0; k < n; k++ {
		r.depth[k] = d
		t := r.tok(k)
		r.starts[k] = k == 0
		if k > 0 {
			p := r.tok(k - 1)
			r.starts[k] = p.Kind == lexer.Semicolon || r.raw(p) == "}" || r.raw(p) == "{"
		}
		switch {
		case t.Kind == lexer.Operator && r.raw(t) == "{":
			d++
		case t.Kind == lexer.CloseBracket && r.raw(t) == "}":
			d--
		}
	}
	r.depth[n] = d
}

func (r *forestReader) tok(k int) lexer.Token    { return r.s.Raw[r.s.Tokens[k].Index] }
func (r *forestReader) raw(t lexer.Token) string { return string(r.src[t.Start:t.End]) }

// text is token k's text, "" past the end.
func (r *forestReader) text(k int) string {
	if k < 0 || k >= len(r.s.Tokens) {
		return ""
	}
	return r.raw(r.tok(k))
}

// line is the line token k is on.
func (r *forestReader) line(k int) int {
	return 1 + bytes.Count(r.src[:r.tok(k).Start], []byte("\n"))
}

// uncertain records a fact read from node n, which some reading of the forest does not hold.
func (r *forestReader) check(n int32, what string) {
	if !r.must[n] && r.facts.uncertain == "" {
		r.facts.uncertain = fmt.Sprintf("reads %s at line %d more than one way", what, r.line(int(r.f.Nodes[n].From)))
	}
}

// sub records a named sub's prototype: the last PROTOTYPE token before its body, a `:prototype`'s included, as
// resolve reads a declared sub's; "" for none. A sub with no name (`BEGIN`) is none.
func (r *forestReader) sub(n int32) {
	node := r.f.Nodes[n]
	k := int(node.From)
	if t := r.text(k); t == "our" {
		k++
	}
	if r.text(k) != "sub" || k+1 >= int(node.To) {
		return
	}
	name := r.text(k + 1)
	if r.tok(k+1).Kind != lexer.Word {
		return
	}
	r.check(n, "sub "+name)
	proto := ""
	protoSym := sym(r.tab, "PROTOTYPE")
	body := map[int]bool{sym(r.tab, "subbody"): true, sym(r.tab, "sigsubbody"): true}
	last := -1
	var walk func(m int32)
	visited := map[int32]bool{}
	walk = func(m int32) {
		if m == 0 || visited[m] {
			return
		}
		visited[m] = true
		nd := r.f.Nodes[m]
		if body[int(nd.Sym)] {
			return
		}
		if j := int(nd.From); int(nd.Sym) == protoSym && j > last &&
			(!r.tok(j-1).AttrName || r.text(j-1) == "prototype") { // no other attribute's argument
			last = int(nd.From)
		}
		for x := nd.Alt; x != 0; x = r.f.Alts[x].Next {
			walk(r.f.Alts[x].Left)
			walk(r.f.Alts[x].Right)
		}
	}
	walk(n)
	if last >= 0 {
		proto = r.text(last)
		if !strings.HasPrefix(proto, "(") {
			proto = "(" + proto + ")"
		}
	}
	// shortcut: the later reading of a sub statement overwrites the earlier one's prototype unchecked; check agreement
	// once some Perl that perl accepts gives two readings different prototypes.
	r.facts.Protos[name] = proto
}

// assignment reads `LHS = RHS` at node n where LHS is an export list, @ISA or a glob.
func (r *forestReader) assignment(n int32) {
	node := r.f.Nodes[n]
	from, to := int(node.From), int(node.To)
	k := from
	declared := false
	if t := r.text(k); t == "our" || t == "my" || t == "local" {
		k++
		declared = true
	}
	var lhs string
	switch t := r.text(k); {
	case t == "*" && k+1 < to && r.tok(k+1).Kind == lexer.Word && r.text(k+2) == "=" && !declared:
		lhs = "*" + r.text(k+1)
		k += 2
	case t == "*" && r.text(k+1) == "{" && !declared:
		// `*{...} = ...`: the glob's name is computed; its = is after the matching }.
		depth := 0
		j := k + 1
		for ; j < to; j++ {
			if r.text(j) == "{" {
				depth++
			} else if r.tok(j).Kind == lexer.CloseBracket && r.text(j) == "}" {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if r.text(j+1) != "=" {
			return
		}
		lhs, k = "*", j+1
	case t == "@EXPORT" || t == "@EXPORT_OK" || t == "%EXPORT_TAGS" || t == "@ISA":
		if r.text(k+1) != "=" {
			return
		}
		lhs = t
		k++
	default:
		return
	}
	rhs := r.toks(k+1, to)
	switch {
	case lhs == "@ISA":
		r.check(n, "@ISA")
		names, ok := literalNames(items(rhs))
		if !ok {
			r.facts.Dynamic = true
		}
		for _, name := range names {
			noteBase(name, r.facts)
		}
	case lhs == "*":
		r.check(n, "a glob assignment")
		if !isVariableRef(rhs) {
			r.facts.Dynamic = true
		}
	case strings.HasPrefix(lhs, "*"):
		r.check(n, "a glob assignment")
		r.facts.Globs = append(r.facts.Globs, lhs[1:])
	default:
		// The export lists, read from the file's top-level statements only, as RD's readModule reads them.
		if r.depth[from] != 0 || !r.starts[from] {
			return
		}
		r.check(n, lhs)
		r.exportAssignment(lhs, items(rhs))
	}
}

// toks are tokens from to to of the stream as the scanner's toks.
func (r *forestReader) toks(from, to int) []tok {
	var out []tok
	for k := from; k < to; k++ {
		t := r.tok(k)
		out = append(out, tok{t.Kind, r.raw(t), t.Start, t.End})
	}
	return out
}

// isVariableRef is RD's: `\$x`, `\@x`, `\%x` or `\our $x`, a variable's reference, which a glob assignment makes a
// variable and not a sub.
func isVariableRef(ts []tok) bool {
	if len(ts) < 2 || ts[0].text != "\\" {
		return false
	}
	ts = ts[1:]
	if ts[0].text == "our" || ts[0].text == "my" || ts[0].text == "local" || ts[0].text == "state" {
		ts = ts[1:]
	}
	return len(ts) == 1 && ts[0].kind == lexer.Variable && strings.ContainsRune("$@%", rune(ts[0].text[0]))
}

// exportAssignment is RD's readExportAssignment: @EXPORT and @EXPORT_OK literal, or built from tags already read;
// %EXPORT_TAGS keeping each tag whose list is literal; anything else makes the module opaque.
func (r *forestReader) exportAssignment(lhs string, rhs []item) {
	f := r.facts
	if lhs == "%EXPORT_TAGS" {
		its := flatten(rhs)
		for i := 0; i+1 < len(its); i += 2 {
			key, ok := constantName(its[i])
			if !ok || its[i+1].kind != array {
				continue
			}
			var names []string
			literal := true
			for _, c := range its[i+1].kids {
				got, ok := literalItem(c)
				if !ok {
					literal = false
					break
				}
				names = append(names, got...)
			}
			if literal {
				if f.Tags == nil {
					f.Tags = map[string][]string{}
				}
				f.Tags[key] = subNames(names)
			}
		}
		return
	}
	names, ok := literalNames(rhs)
	if !ok {
		names, ok = tagBuilt(flatten(rhs), f.Tags)
	}
	if !ok {
		f.Opaque = true
		return
	}
	names = subNames(names)
	f.Exports = append(f.Exports, names...)
	if lhs == "@EXPORT" {
		f.Defaults = append(f.Defaults, names...)
	}
}

// tagBuilt is RD's tagBuiltList: literal names, or `@{ $EXPORT_TAGS{tag} }` of a tag already read.
func tagBuilt(its []item, tags map[string][]string) ([]string, bool) {
	var out []string
	for _, it := range its {
		if got, ok := literalItem(it); ok {
			out = append(out, got...)
			continue
		}
		names, known := tags[it.str]
		if it.kind != tagRef || !known {
			return nil, false
		}
		out = append(out, names...)
	}
	return out, true
}

// subNames drops a sub's leading `&`: measured on 5.42.0, Exporter imports `f` for an @EXPORT of `&f`.
func subNames(names []string) []string {
	for i, name := range names {
		names[i] = strings.TrimPrefix(name, "&")
	}
	return names
}

// mandatory is which of fo's nodes are in every reading: the root, and a node every alternative of a node in every
// reading holds. Nodes whose symbol is same are one over a span, so the two readings of one sub statement count as
// one. A forest is acyclic, so a node's parents are all met before it in a topological order.
func mandatory(fo *forest.Forest, same func(sym int32) bool) []bool {
	n := len(fo.Nodes)
	order := make([]int32, 0, n)
	state := make([]uint8, n)
	type frame struct {
		n   int32
		alt int32
		k   int
	}
	stack := []frame{{fo.Root, fo.Nodes[fo.Root].Alt, 0}}
	state[fo.Root] = 1
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.alt == 0 {
			state[top.n] = 2
			order = append(order, top.n)
			stack = stack[:len(stack)-1]
			continue
		}
		a := fo.Alts[top.alt]
		kid := [2]int32{a.Left, a.Right}[top.k]
		if top.k++; top.k == 2 {
			top.alt, top.k = a.Next, 0
		}
		if kid != 0 && state[kid] == 0 {
			state[kid] = 1
			stack = append(stack, frame{kid, fo.Nodes[kid].Alt, 0})
		}
	}
	type key struct{ node, from, to int32 }
	keyOf := func(k int32) key {
		if nd := fo.Nodes[k]; same(nd.Sym) {
			return key{-1, nd.From, nd.To}
		}
		return key{k, 0, 0}
	}
	must := make([]bool, n)
	must[fo.Root] = true
	count := map[key]int{}
	held := map[key][]int32{}
	for i := len(order) - 1; i >= 0; i-- {
		p := order[i]
		if !must[p] {
			continue
		}
		if x := fo.Nodes[p].Alt; x != 0 && fo.Alts[x].Next == 0 { // its one alternative's are, with nothing to count
			for _, kid := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if kid != 0 {
					must[kid] = true
				}
			}
			continue
		}
		alts := 0
		clear(count)
		clear(held)
		for x := fo.Nodes[p].Alt; x != 0; x = fo.Alts[x].Next {
			alts++
			a := fo.Alts[x]
			var left key
			for j, kid := range [2]int32{a.Left, a.Right} {
				if kid == 0 {
					continue
				}
				k := keyOf(kid)
				held[k] = append(held[k], kid)
				if j == 1 && a.Left != 0 && k == left {
					continue // one alternative holding it twice holds it once
				}
				left = k
				count[k]++
			}
		}
		for k, c := range count {
			if c == alts {
				for _, kid := range held[k] {
					must[kid] = true
				}
			}
		}
	}
	return must
}
