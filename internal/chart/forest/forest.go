// ABOUTME: The shared packed forest, built after recognition from a chart's completed items, Leo memos and inserted ;s.
// ABOUTME: Nodes are (symbol or rule position, span); nothing is added to an Earley item, and the recognizer stays Boolean.

// Package forest builds the chart's forest after recognition (spec §9.4,
// §3 rule 12). The chart's items stay (state, distance): what a node derives
// is read from the completed items, the Leo memos' skipped completions and
// the items a slipper ; advanced, and the forest is built top-down from the
// root over those facts. Each fact is a derivation the chart already proved,
// so every node has one; every node on a derivation of the file is a fact
// the chart recorded, so none is missing.
package forest

import (
	"slices"
	"sync/atomic"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// Forest is a file's shared packed forest, built only for a file the chart
// accepts. Nodes and alternatives are int32 indexes into Nodes and Alts,
// which hold no pointers, so the collector traces nothing in them. Index 0
// is none in both: Nodes[0] and Alts[0] are placeholders. No node has an
// Alt whose child is the node itself.
// shortcut: an index wraps past 2^31-1 nodes or alternatives, which would
// take over 48 GiB of nodes alone, and a span past a 2 GiB source; widen
// them if a forest nears either.
type Forest struct {
	Root  int32
	Nodes []Node
	Alts  []Alt
	// Spans is each token's bytes in the source, by lattice edge: a one-token leaf, From k and To k+1, spans
	// Spans[k], edge k running from node k on the linear lattice Parse builds. A zero-width leaf (an inserted ;) or an empty node
	// has no entry: Spans[From] is the next token's, or past the end. Parse sets it; Build, which reads only the
	// lattice, leaves it nil.
	Spans []Span
	// Readings is the statements' readings count, which Parse sets after precedence and resolve (readings.go).
	Readings Readings
	// Gaps are the loader gaps resolve gives under the loader's scope, by byte and name.
	Gaps  []Gap
	steps int // facts recorded and splits tried, for the scaling test
}

// Node is a symbol over a span of lattice nodes, From to To, or a rule
// position there: the first Dot symbols of Rule, Sym -1. A terminal is a
// leaf, one token wide, or zero-width where it is a ; the slipper inserted.
// A nonterminal or a rule position has one Alt per way its span divides:
// Alt is the first, each Alt's Next the one after, 0 ending them.
type Node struct {
	Sym, Rule, Dot int32
	From, To       int32
	Alt            int32
}

// Alt is one packed derivation: Rule's symbols up to the node's last, as
// Left (0 where there are none; that symbol's node where there is one; a
// rule position where there are more), then the last symbol's node as Right
// (0 for an empty rule). Next is the node's next Alt, 0 for none.
type Alt struct {
	Rule, Left, Right, Next int32
}

// Span is a token's bytes in the source: Start its first, End the one past its last. Trivia and heredoc bodies lie
// outside every span.
type Span struct{ Start, End int32 }

// newNode appends n and is its index. Both slices double when full: append
// alone grows a large slice by about 1.25×, copying several times its final size.
func (f *Forest) newNode(n Node) int32 {
	if len(f.Nodes) == cap(f.Nodes) {
		f.Nodes = slices.Grow(f.Nodes, len(f.Nodes))
	}
	f.Nodes = append(f.Nodes, n)
	return int32(len(f.Nodes) - 1)
}

// add puts a first among n's Alts.
func (f *Forest) add(n int32, a Alt) {
	a.Next = f.Nodes[n].Alt
	if len(f.Alts) == cap(f.Alts) {
		f.Alts = slices.Grow(f.Alts, len(f.Alts))
	}
	f.Alts = append(f.Alts, a)
	f.Nodes[n].Alt = int32(len(f.Alts) - 1)
}

// Tree is one derivation of a symbol over From to To: the rule, and its
// children in order. A leaf is a terminal, Rule -1 and no children.
type Tree struct {
	Sym, Rule, From, To int
	Kids                []*Tree
}

// Refusal is why a file has no forest: the byte it is refused at, and what
// refused it. Its zero value is no refusal. Gaps are the loader gaps resolve gave before it refused the file, as a
// forest's Gaps are, so a refusal keeps them (perigrin: "Refusal.Gaps + loader channel (Recommended)").
type Refusal struct {
	Byte   int
	Reason string
	Gaps   []Gap
	// Wants are, where resolve refused the file, the words whose dropped readings leave a part of it no derivation.
	Wants []Want
}

// Want is a word that a declaration of it, or its feature, would let resolve keep: undeclared where it is read as a call,
// or a keyword whose feature is off. Package is the one in force at it.
type Want struct {
	Byte          int
	Name, Package string
}

// Mapped is r with its byte mapped through pos, lex.Decode's map of a decoded source's bytes to the file's, where r
// names a byte; a refusal with none (a recognizer that could not be built) reports byte 0, as it does undecoded.
func (r Refusal) Mapped(pos []int32) Refusal {
	if pos != nil && r.Gaps != nil {
		r.Gaps = slices.Clone(r.Gaps)
		for k := range r.Gaps {
			r.Gaps[k].Pos = int(pos[r.Gaps[k].Pos])
		}
	}
	if pos != nil && r.Wants != nil {
		r.Wants = slices.Clone(r.Wants)
		for k := range r.Wants {
			r.Wants[k].Byte = int(pos[r.Wants[k].Byte])
		}
	}
	switch r.Reason {
	case "lex-unmapped", "grammar", "scope", "precedence":
		if pos != nil {
			r.Byte = int(pos[min(r.Byte, len(pos)-1)])
		}
	}
	return r
}

// decodeInput is src as perl reads it (lex.Decode) and scope in the decoded text's offsets, which are the file's
// where src is no UTF-16 source, and pos, Decode's map back to the file's; ref is the refusal where perl refuses src.
func decodeInput(src []byte, scope Scope) (dec []byte, pos []int32, sc Scope, ref Refusal) {
	dec, pos, bad := lex.Decode(src)
	switch {
	case bad >= 0:
		return nil, nil, scope, Refusal{Byte: bad, Reason: "lex-unmapped"}
	case pos == nil:
		return src, nil, scope, Refusal{}
	}
	sc.Imports = slices.Clone(scope.Imports)
	for k := range sc.Imports {
		sc.Imports[k].Pos = lex.Forward(pos, sc.Imports[k].Pos)
	}
	sc.LibraryOperators = slices.Clone(scope.LibraryOperators)
	for k := range sc.LibraryOperators {
		sc.LibraryOperators[k].Pos = lex.Forward(pos, sc.LibraryOperators[k].Pos)
	}
	sc.Hints = slices.Clone(scope.Hints)
	for k := range sc.Hints {
		sc.Hints[k].Pos = lex.Forward(pos, sc.Hints[k].Pos)
	}
	if l := scope.Loaded; l != nil {
		sc.Loaded = &Loaded{}
		if l.Opened > 0 {
			sc.Loaded.Opened = lex.Forward(pos, l.Opened)
		}
	}
	return dec, pos, sc, Refusal{}
}

// Parse recognizes src over tab's grammar, the committed perly.y's, on its
// lattice narrowed to the library operators in scope (Narrow), and, where
// the chart accepts it, builds its forest, resolves it under scope (resolve.go)
// and counts its statements' readings (readings.go). The chart judges precedence (recognize.New), so no
// precedence constraint runs after it (precedence.go stays the tests' referee). A refused file has a refusal
// and no forest, classified by rerunning without precedence in V1's order (ChartRefusal): at the token whose set
// died, or the end of the file, lex-unmapped where that is the first token no terminal admits, else grammar
// (recognition's rule, testdata/port/refused-where.txt), read from the un-narrowed rerun; scope, at the narrowed
// rerun's byte, where only narrowing refused it, or where resolve leaves the forest no derivation; or precedence,
// at the byte where the judged chart died.
func Parse(tab *grammar.Tables, src []byte, scope Scope) (*Forest, Refusal) {
	return ParseWith(tab, recognize.New(tab, recognize.Options{}), src, scope)
}

// ParseWith is Parse recognizing with r, a recognizer over tab that the
// caller may keep across files, as the ratchet's long-lived speed side does.
// It panics unless r judges as recognize.New(tab) does, so no recognizer a
// caller passes turns precedence off or substitutes one for perly.y's (F3-7).
func ParseWith(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope) (*Forest, Refusal) {
	return ParseWithOptions(tab, r, src, scope, Options{})
}

// Options are a parse's switches. The zero value is Parse's: each branch point of the lattice lexed on demand decided
// under the scope given (fixup.go), and the one decided path parsed as a linear stream.
type Options struct {
	// Linear parses the plain lex (lex.Lex) as one linear stream, deciding no branch point.
	Linear bool
}

// ParseWithOptions is ParseWith under opt.
func ParseWithOptions(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope, opt Options) (*Forest, Refusal) {
	if !r.JudgesAsNew(tab) {
		panic("forest: ParseWith needs a recognizer that judges as recognize.New does, never recognize.NewNoPrecedence's or another precedence over perly.y's tables")
	}
	dec, pos, scope, ref := decodeInput(src, scope)
	if ref.Reason != "" {
		return nil, ref
	}
	var f *Forest
	if opt.Linear {
		f, _, ref = parseStreamAs(tab, r, dec, scope, pos != nil)
	} else {
		f, _, ref = parseDecided(tab, r, dec, scope, pos != nil)
	}
	if pos != nil { // a decoded UTF-16 source: every offset goes back to the file's bytes
		if f != nil {
			for k, sp := range f.Spans {
				f.Spans[k] = Span{pos[sp.Start], pos[sp.End]}
			}
			for k := range f.Gaps {
				f.Gaps[k].Pos = int(pos[f.Gaps[k].Pos])
			}
		}
		ref = ref.Mapped(pos)
	}
	return f, ref
}

// parseStream is ParseWith, with the token stream the forest is over.
func parseStream(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope) (*Forest, *lex.Stream, Refusal) {
	return parseStreamAs(tab, r, src, scope, false)
}

// parseStreamAs is parseStream where decoded is whether src is a UTF-16 source Decode has decoded, which lexes with
// use utf8 on from byte 0 as perl does.
func parseStreamAs(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope, decoded bool) (*Forest, *lex.Stream, Refusal) {
	f, s, ref := builtStreamAs(tab, r, src, scope, decoded)
	return resolved(tab, f, s, ref, src, scope, r.Stop())
}

// resolved is f, s's built forest or nil and its refusal ref, resolved under scope and its readings counted.
func resolved(tab *grammar.Tables, f *Forest, s *lex.Stream, ref Refusal, src []byte, scope Scope, stop *lex.Stop) (*Forest, *lex.Stream, Refusal) {
	if f == nil {
		return nil, s, ref
	}
	if at, wants := resolveWants(tab, f, s, src, scope, stop); at >= 0 {
		return nil, s, Refusal{Byte: at, Reason: "scope", Gaps: f.Gaps, Wants: wants}
	}
	f.Readings = f.countReadings(grammar.Derived(tab, buildFactsGrammar).fullstmt, stop)
	return f, s, Refusal{}
}

// Resolved is Parse's forest of src, no UTF-16 source, under scope, for a caller that has it built (Build) over s, the
// path Parse decides, un-narrowed; nil where scope refuses it, or f cannot say. It is f, which it writes. Its Nodes may
// hold more that the root does not reach than Parse's. It drops from f what Parse narrows the lattice by: `1 foo 2` has
// a forest until scope says no library operator is named foo. Where one is, f cannot say: its precedence was judged with
// the word at every level, and `$x = 1 foo 2` has two readings that Parse's has one of. Where stop ends it, f is left
// half resolved, and is to be dropped.
func Resolved(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope, stop *lex.Stop) *Forest {
	r, kept := deadPlugins(tab, s, src, scope)
	if kept || len(r.dead) > 0 && r.prune(f, stop) >= 0 {
		return nil
	}
	f.span(s)
	f, _, _ = resolved(tab, f, s, Refusal{}, src, scope, stop)
	return f
}

// builtStream is parseStream before resolve: Build's forest of r's chart, the forest-equality differential's
// candidate. The judged chart leaves it nothing Constrain would drop, so none runs. The lattice is narrowed before
// recognition (Narrow), so a library operator's dead reading never reaches the chart. A recognizer whose judged
// constructor failed refuses every file with that error, before lexing, so a toy's tables need no token table.
func builtStream(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope) (*Forest, *lex.Stream, Refusal) {
	return builtStreamAs(tab, r, src, scope, false)
}

// builtStreamAs is builtStream where decoded is whether src is a decoded UTF-16 source (parseStreamAs).
func builtStreamAs(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope, decoded bool) (*Forest, *lex.Stream, Refusal) {
	if err := r.Err(); err != nil {
		return nil, nil, Refusal{Reason: err.Error()}
	}
	lexFile := lex.Lex
	if decoded {
		lexFile = lex.LexDecoded
	}
	s, unmapped := lexFile(src, tab.Tokens, scope.Hints...)
	f, ref := builtFrom(tab, r, s, unmapped, src, scope)
	return f, s, ref
}

// builtFrom is builtStreamAs after lexing: s, src's stream, whose first unmapped token is at byte unmapped, narrowed,
// recognized and built.
func builtFrom(tab *grammar.Tables, r *recognize.Recognizer, s *lex.Stream, unmapped int, src []byte, scope Scope) (*Forest, Refusal) {
	l, narrowed := narrow(tab, s, src, scope)
	c, err := recognize.Recognize(r, l)
	if err != nil {
		return nil, Refusal{Reason: err.Error()}
	}
	if !c.Accepted() {
		return nil, ChartRefusal(tab, r, c, s, l, len(src), unmapped, narrowed)
	}
	f := Build(tab, c, l)
	f.span(s)
	return f, Refusal{}
}

// span sets f's Spans to the bytes of s's tokens.
func (f *Forest) span(s *lex.Stream) {
	f.Spans = make([]Span, len(s.Tokens))
	for k, t := range s.Tokens {
		f.Spans[k] = Span{int32(s.Raw[t.Index].Start), int32(s.Raw[t.Index].End)}
	}
}

// ChartRefusal is why c, r's refused chart of l, s's lattice (narrowed where narrowed), refuses a file of size bytes
// whose first unmapped token is at byte unmapped: V1's order, decided by rerunning without precedence, each rerun
// with a recognizer of its own so the caller's serves one mode only. Where the un-narrowed rerun dies, its byte and
// V1's rule decide the reason, lex-unmapped at the first unmapped token and grammar elsewhere; else, where l was
// narrowed and the narrowed rerun dies, scope at its byte; else precedence, at the byte where c died. A chart that
// judges nothing is its own no-precedence run, and an un-narrowed one its own un-narrowed run.
func ChartRefusal(tab *grammar.Tables, r *recognize.Recognizer, c *recognize.Chart, s *lex.Stream, l *lex.Lattice[lex.None], size, unmapped int, narrowed bool) Refusal {
	at := DiedAt(c, s, size)
	if at == unmapped { // every run dies at the first unmapped token, and none before c does
		return Refusal{Byte: at, Reason: "lex-unmapped"}
	}
	judged := r.Judges()
	if !narrowed && !judged {
		return Refusal{Byte: at, Reason: "grammar"}
	}
	rerun := func(l *lex.Lattice[lex.None]) (int, error) {
		reruns.Add(1)
		rc, err := recognize.Recognize(recognize.NewNoPrecedence(tab, recognize.Options{Stop: r.Stop()}), l)
		if err != nil || rc.Accepted() {
			return -1, err
		}
		return DiedAt(rc, s, size), nil
	}
	b, err := rerun(lex.Linear(s))
	if err != nil {
		return Refusal{Reason: err.Error()}
	}
	if b >= 0 {
		if b == unmapped {
			return Refusal{Byte: b, Reason: "lex-unmapped"}
		}
		return Refusal{Byte: b, Reason: "grammar"}
	}
	if narrowed {
		b = at // an unjudged c is the narrowed no-precedence run
		if judged {
			if b, err = rerun(l); err != nil {
				return Refusal{Reason: err.Error()}
			}
		}
		if b >= 0 {
			return Refusal{Byte: b, Reason: "scope"}
		}
	}
	return Refusal{Byte: at, Reason: "precedence"}
}

// reruns counts ChartRefusal's reruns, for the test that a lex-unmapped refusal makes none.
var reruns atomic.Int64

// DiedAt is the byte where c, a refused chart of s, died: the token whose set is empty, or size, the end of the file,
// where every set survived and the file ends too soon.
func DiedAt(c *recognize.Chart, s *lex.Stream, size int) int {
	if d := slices.Index(c.Sets, nil); d > 0 {
		return s.Raw[s.Tokens[d-1].Index].Start
	}
	return size
}

// builder holds what the chart proved, and the forest built from it.
type builder struct {
	Forest
	tab      *grammar.Tables
	g        *forestGrammar
	c        *recognize.Chart
	stop     *lex.Stop // c's
	l        *lex.Lattice[lex.None]
	inserted []bool
	// facts is each (symbol, origin, rule) the chart completed, those ending
	// at node j being facts[at[j]:at[j+1]], sorted; node is the node of a
	// (symbol, origin), on the first of its facts.
	facts []fact
	at    []int
	node  []int32
	// items is every item by origin, those from node i being
	// items[from[i]:from[i+1]], in node order: where a rule position from i
	// stands, which is how a split is checked against the chart.
	items []placed
	from  []int
	// leaf is each token's leaves, one per terminal of its set, edge k's from
	// leafAt[k]; semiLeaf is the zero-width ; at each inserted node.
	leaf     []int32
	leafAt   []int
	semiLeaf map[int]int32
	// out and in are the edges by node, those leaving node i out.edge[out.at[i]:out.at[i+1]] and those reaching it
	// in's: a branching lattice's edge k need not run from node k.
	out, in  byNode
	pre      []int32       // the prefix node kept beside each item
	prefixes map[int]int32 // the others
	// memo is the Leo memo at node at for the symbol numbered x (g.leo), at
	// memo[at*g.nleo+x-1]: 0 not yet looked up, -1 none, else 1 + its index in links.
	memo  []int32
	links []link
	work  []int // facts whose node waits for its Alts
}

// byNode is a lattice's edges grouped by a node of each, edge[at[i]:at[i+1]] those at node i, in lattice order.
type byNode struct{ at, edge []int32 }

// index groups edges, over n nodes, by node(e), in buf, which holds n+2+len(edges) and is the index's own.
func index(n int, edges []lex.Edge, node func(lex.Edge) int, buf []int32) byNode {
	g := byNode{at: buf[:n+2], edge: buf[n+2:]}
	for _, e := range edges {
		g.at[node(e)+2]++
	}
	for i := 2; i < len(g.at); i++ {
		g.at[i] += g.at[i-1]
	}
	for k, e := range edges { // at[i+1] is where node i's next edge goes, ending as node i+1's start
		g.edge[g.at[node(e)+1]] = int32(k)
		g.at[node(e)+1]++
	}
	g.at = g.at[:n+1]
	return g
}

// of is the edges at node i.
func (g byNode) of(i int) []int32 { return g.edge[g.at[i]:g.at[i+1]] }

// fact is a rule the chart completed for sym from from, small to keep the
// table compact.
type fact struct{ sym, from, rule int32 }

// mk is the fact of rule completing sym from from.
func mk(sym, from, rule int) fact { return fact{int32(sym), int32(from), int32(rule)} }

// placed is an item at node at, by its state.
type placed struct{ at, state int32 }

// link is a Leo memo's first link (recognize.Chart.LeoLink), the next
// link's and the chain's last's (the top's) indexes in links, next -1 where
// there is none, and the last node whose facts walked it.
type link struct {
	rule, origin int
	next, top    int
	walked       int
}

// cmpFact orders facts by symbol, origin and rule.
func cmpFact(x, y fact) int {
	if x.sym != y.sym {
		return int(x.sym - y.sym)
	}
	if x.from != y.from {
		return int(x.from - y.from)
	}
	return int(x.rule - y.rule)
}

// forestGrammar is what Build derives from the tables alone, built once per
// tables value (grammar.Derived) and only read after.
type forestGrammar struct {
	semi int // PERLY_SEMICOLON's symbol id, -1 where the grammar lacks it
	// core is each rule's first core item id: rule r with its dot at m is
	// core item core[r]+m.
	core []int
	// leo is each symbol some Leo item awaits, numbered from 1, and nleo how many.
	leo  []int
	nleo int
}

// forestGrammarBuilds counts buildForestGrammar's calls, for the test that it runs once per tables value.
var forestGrammarBuilds atomic.Int64

// buildForestGrammar derives tab's grammar-only forest data.
func buildForestGrammar(tab *grammar.Tables) *forestGrammar {
	forestGrammarBuilds.Add(1)
	g := &forestGrammar{leo: make([]int, len(tab.Symbols)), core: make([]int, len(tab.Rules))}
	g.semi = slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Terminal && s.Name == "PERLY_SEMICOLON" })
	for r, rule := range tab.Rules {
		if r+1 < len(tab.Rules) {
			g.core[r+1] = g.core[r] + len(rule.RHS) + 1
		}
	}
	for _, st := range tab.States {
		for _, i := range st.Leo {
			it := tab.Items[i]
			if sym := tab.Rules[it.Rule].RHS[it.Dot]; g.leo[sym] == 0 {
				g.nleo++
				g.leo[sym] = g.nleo
			}
		}
	}
	return g
}

// nodesPerToken and altsPerToken size a forest's first blocks from its
// file's token count: about the 90th percentile over the ratchet's aggregate
// (medians 5.0 and 3.9), so most builds never grow either slice.
const nodesPerToken, altsPerToken = 6, 5

// Build is the forest of c, a chart of l; nil where c does not accept. l may branch: its edges are read by node, so
// each branch's derivations hang from the nodes the branches share.
// A completion the judged recognizer refused and that advanced no parent is
// pruned from the chart's sets where its state awaits nothing (recognize's
// prune), so Build never reads it; one whose state still shifts stands, and
// Build keeps its alternative beside V1's as an extra.
// It only reads c, so builds of one recognizer's charts may run at once, from
// any goroutines, while that recognizer is not recognizing (recognize.Chart).
// shortcut: an inserted ; is followed only by its }, so Build is nil where a ; is inserted at a node more than one
// edge leaves (TestForestRefusesSemicolonAtFork); keep the ;'s facts apart if the lexer ever forks there.
func Build(tab *grammar.Tables, c *recognize.Chart, l *lex.Lattice[lex.None]) *Forest {
	return build(tab, c, l, len(l.Edges))
}

// build is Build with its first blocks sized for tokens tokens.
func build(tab *grammar.Tables, c *recognize.Chart, l *lex.Lattice[lex.None], tokens int) *Forest {
	if !c.Accepted() {
		return nil
	}
	return buildAt(tab, c, l, tokens, false)
}

// buildAt is build's forest over c, or, where open is set, the forest of all that stands at c's last set (Prefix).
func buildAt(tab *grammar.Tables, c *recognize.Chart, l *lex.Lattice[lex.None], tokens int, open bool) *Forest {
	n := len(c.Sets)
	// The placeholders at 0, with room for the file's nodes and alternatives before either slice grows.
	b := &builder{Forest: Forest{Nodes: make([]Node, 1, 1+nodesPerToken*tokens), Alts: make([]Alt, 1, 1+altsPerToken*tokens)},
		tab: tab, g: grammar.Derived(tab, buildForestGrammar), c: c, stop: c.Stop(), l: l, inserted: make([]bool, n), at: make([]int, n+1), from: make([]int, n+1),
		leafAt: make([]int, len(l.Edges)+1), semiLeaf: map[int]int32{}, prefixes: map[int]int32{},
	}
	idx := make([]int32, 2*(n+2+len(l.Edges))) // one block for both, so a build allocates once for them
	b.out = index(n, l.Edges, func(e lex.Edge) int { return e.From }, idx[:len(idx)/2])
	b.in = index(n, l.Edges, func(e lex.Edge) int { return e.To }, idx[len(idx)/2:])
	b.memo = make([]int32, n*b.g.nleo)
	for _, p := range c.Inserted() {
		b.inserted[p] = true
	}
	slipped := make([][]recognize.Item, n)
	for _, p := range c.Inserted() {
		next := -1
		if p < n-1 {
			out := b.out.of(p)
			if len(out) > 1 {
				return nil
			}
			next = l.Edges[out[0]].Token.TerminalSet
		}
		slipped[p] = c.Slipped(p, next)
	}
	for j, s := range c.Sets { // count each origin's items, then sum the counts into run starts
		for _, items := range [2][]recognize.Item{s.Items(), slipped[j]} {
			b.stop.Step(len(items))
			for _, it := range items {
				b.from[j-it.Dist+1]++
			}
		}
	}
	for i := range n {
		b.from[i+1] += b.from[i]
	}
	size := b.from[n]
	b.items, b.pre = make([]placed, size), make([]int32, size)
	fill := slices.Clone(b.from)
	b.facts = make([]fact, 0, size)
	for j, s := range c.Sets {
		b.stop.Step(1)
		b.at[j] = len(b.facts)
		for _, items := range [2][]recognize.Item{s.Items(), slipped[j]} {
			b.stop.Step(len(items))
			for _, it := range items {
				o := j - it.Dist
				b.items[fill[o]] = placed{int32(j), int32(it.State)}
				fill[o]++
				for _, r := range tab.States[it.State].Reduces {
					b.facts = append(b.facts, mk(tab.Rules[r].LHS, o, r))
				}
			}
		}
		b.leoFacts(j)
	}
	b.at[n] = len(b.facts)
	b.stop.Ask()
	b.steps += len(b.facts)
	b.node = make([]int32, len(b.facts))
	for k, e := range l.Edges {
		b.leafAt[k+1] = b.leafAt[k] + len(c.Terminals(e.Token.TerminalSet))
	}
	b.leaf = make([]int32, b.leafAt[len(l.Edges)])
	if open {
		b.Root = b.open(n-1, -1, map[[2]int]int32{})
	} else {
		b.Root = b.child(tab.Start, 0, n-1)
	}
	for len(b.work) > 0 {
		i := b.work[len(b.work)-1]
		b.work = b.work[:len(b.work)-1]
		nd, f := b.node[i], b.facts[i]
		for to := b.Nodes[nd].To; i < b.at[to+1] && b.facts[i].sym == f.sym && b.facts[i].from == f.from; i++ {
			r := int(b.facts[i].rule)
			b.split(nd, r, len(tab.Rules[r].RHS))
		}
	}
	f := b.Forest // a copy, so the forest keeps none of the builder's tables alive
	return &f
}

// leoFacts sorts node j's facts and adds the completions a Leo memo skipped
// there: the links of each chain whose top is among j's facts, which is
// where recognition took the chain. A chain whose top is absent was not
// taken at j, and its links, where they hold, are items of their own.
func (b *builder) leoFacts(j int) {
	seg := b.facts[b.at[j]:]
	slices.SortFunc(seg, cmpFact)
	seg = slices.Compact(seg)
	b.facts = b.facts[:b.at[j]+len(seg)]
	for _, f := range seg {
		if b.g.leo[f.sym] == 0 {
			continue
		}
		l := b.link(int(f.from), int(f.sym))
		if l < 0 {
			continue
		}
		top := b.links[b.links[l].top]
		if _, ok := slices.BinarySearchFunc(seg, mk(b.tab.Rules[top.rule].LHS, top.origin, top.rule), cmpFact); !ok {
			continue
		}
		for ; l >= 0 && b.links[l].walked != j; l = b.links[l].next {
			b.links[l].walked = j
			b.facts = append(b.facts, mk(b.tab.Rules[b.links[l].rule].LHS, b.links[l].origin, b.links[l].rule))
		}
	}
	if len(b.facts) > b.at[j]+len(seg) {
		seg = b.facts[b.at[j]:]
		slices.SortFunc(seg, cmpFact)
		b.facts = b.facts[:b.at[j]+len(slices.Compact(seg))]
	}
}

// link is the index in links of the Leo memo at node at for sym, made
// once; -1 where none applies.
func (b *builder) link(at, sym int) int {
	if b.g.leo[sym] == 0 {
		return -1 // no Leo item awaits sym, so no memo is made for it
	}
	b.stop.Step(1)
	k := at*b.g.nleo + b.g.leo[sym] - 1
	if b.memo[k] != 0 {
		return int(b.memo[k]) - 1
	}
	b.memo[k] = -1 // none, unless LeoLink finds one
	rule, origin, more, ok := b.c.LeoLink(at, sym)
	if !ok {
		return -1
	}
	l := len(b.links)
	b.links = append(b.links, link{rule: rule, origin: origin, next: -1, top: l, walked: -1})
	b.memo[k] = int32(l + 1)
	if more {
		if next := b.link(origin, b.tab.Rules[rule].LHS); next >= 0 {
			b.links[l].next, b.links[l].top = next, b.links[next].top
		}
	}
	return l
}

// find is the index of the first fact of sym from from to to, and whether there is one.
func (b *builder) find(sym, from, to int) (int, bool) {
	seg := b.facts[b.at[to]:b.at[to+1]]
	i, _ := slices.BinarySearchFunc(seg, mk(sym, from, -1), cmpFact) // no rule is -1: i is where its facts begin
	i += b.at[to]
	return i, i < b.at[to+1] && int(b.facts[i].sym) == sym && int(b.facts[i].from) == from
}

// item is the index in items of an item at node k from node i whose state
// holds rule r with its dot at m, or -1 where the chart has none.
func (b *builder) item(r, m, i, k int) int {
	run := b.items[b.from[i]:b.from[i+1]]
	core := b.g.core[r] + m
	for x, _ := slices.BinarySearchFunc(run, k, func(p placed, k int) int { return int(p.at) - k }); x < len(run) && int(run[x].at) == k; x++ {
		if _, ok := slices.BinarySearch(b.tab.States[int(run[x].state)].Items, core); ok {
			return b.from[i] + x
		}
	}
	return -1
}

// leafNode is a fresh leaf of terminal sym over from to to.
func (b *builder) leafNode(sym, from, to int) int32 {
	return b.newNode(Node{Sym: int32(sym), Rule: -1, From: int32(from), To: int32(to)})
}

// child is sym's node over from to to, made once, or 0 where the chart
// does not prove sym derives there: a completed fact, a token, or a ;
// inserted at the node. A token's leaf is the first edge's from from to to
// whose set admits sym, so parallel edges share one leaf.
func (b *builder) child(sym, from, to int) int32 {
	if !b.tab.Symbols[sym].Terminal {
		if i, ok := b.find(sym, from, to); ok {
			return b.factNode(i, to)
		}
		return 0
	}
	if from == to {
		if sym != b.g.semi || !b.inserted[to] {
			return 0
		}
		if b.semiLeaf[to] == 0 {
			b.semiLeaf[to] = b.leafNode(sym, from, to)
		}
		return b.semiLeaf[to]
	}
	for _, k := range b.out.of(from) {
		if b.l.Edges[k].To != to {
			continue
		}
		if i, ok := slices.BinarySearch(b.c.Terminals(b.l.Edges[k].Token.TerminalSet), sym); ok {
			slot := &b.leaf[b.leafAt[k]+i]
			if *slot == 0 {
				*slot = b.leafNode(sym, from, to)
			}
			return *slot
		}
	}
	return 0
}

// factNode is the node of fact i, which ends at node to, made once; it waits for its Alts.
func (b *builder) factNode(i, to int) int32 {
	if b.node[i] == 0 {
		f := b.facts[i]
		b.node[i] = b.newNode(Node{Sym: f.sym, Rule: -1, From: f.from, To: int32(to)})
		b.work = append(b.work, i)
	}
	return b.node[i]
}

// prefix is the node of rule r's first m symbols, m at least 2, over from
// to to, made once, or 0 where the chart holds no item for them there. It
// is kept beside that item, in a map where the item already keeps another.
func (b *builder) prefix(r, m, from, to int) int32 {
	x := b.item(r, m, from, to)
	if x < 0 {
		return 0
	}
	if n := b.pre[x]; n != 0 && b.Nodes[n].Rule == int32(r) && b.Nodes[n].Dot == int32(m) {
		return n
	}
	k := x*len(b.tab.Items) + b.g.core[r] + m
	if n := b.prefixes[k]; n != 0 {
		return n
	}
	n := b.newNode(Node{Sym: -1, Rule: int32(r), Dot: int32(m), From: int32(from), To: int32(to)})
	if b.pre[x] == 0 {
		b.pre[x] = n
	} else {
		b.prefixes[k] = n
	}
	b.split(n, r, m)
	return n
}

// split adds to n an Alt for each way rule r's first m symbols cover its
// span, by where the m-th begins: the start of a token reaching n's end, once per node, the node itself for a ;
// inserted there, or an origin the chart completed it from. The starts are
// read from whichever is shorter, the m-th symbol's completions at n's end or
// the nodes where an item from n's start stands; alt checks the first m-1.
func (b *builder) split(n int32, r, m int) {
	from, to := int(b.Nodes[n].From), int(b.Nodes[n].To)
	if m == 0 {
		if from == to {
			b.add(n, Alt{Rule: int32(r)})
		}
		return
	}
	x := b.tab.Rules[r].RHS[m-1]
	switch {
	case b.tab.Symbols[x].Terminal:
		in := b.in.of(to)
		for i, e := range in {
			k := b.l.Edges[e].From
			if k >= from && !slices.ContainsFunc(in[:i], func(d int32) bool { return b.l.Edges[d].From == k }) {
				b.alt(n, r, m, k, b.child(x, k, to))
			}
		}
		b.alt(n, r, m, to, b.child(x, to, to))
		return
	case m == 1:
		b.alt(n, r, m, from, b.child(x, from, to))
		return
	}
	lo, _ := b.find(x, from, to)
	hi, _ := b.find(x+1, -1, to)
	run := b.items[b.from[from]:b.from[from+1]]
	end, _ := slices.BinarySearchFunc(run, to+1, func(p placed, k int) int { return int(p.at) - k })
	if hi-lo <= end {
		for i := lo; i < hi; i++ {
			if i == lo || b.facts[i-1].from != b.facts[i].from {
				b.alt(n, r, m, int(b.facts[i].from), b.factNode(i, to))
			}
		}
		return
	}
	for i, p := range run[:end] {
		if i == 0 || run[i-1].at != p.at {
			b.alt(n, r, m, int(p.at), b.child(x, int(p.at), to))
		}
	}
}

// alt adds to n the Alt of rule r whose m-th symbol is right, from k, where
// the chart proves right (non-zero) and the first m-1 symbols from n's start to
// k, as a symbol it completed or as an item standing at k. An Alt whose
// child is n itself is dropped: no derivation can use it, and so is one
// pairing right with a parent the recognizer refused it for (its refusal
// records, recognize.Chart.Refused).
func (b *builder) alt(n int32, r, m, k int, right int32) {
	b.steps++
	// shortcut: a growth of Alts asks nothing, up to 0.5 s where there are 5 million; make them in blocks if that is felt.
	b.stop.Step(1)
	if right == 0 || right == n {
		return
	}
	from := int(b.Nodes[n].From)
	if to := int(b.Nodes[n].To); b.c.RefusedAt(to) {
		if x := b.item(r, m-1, from, k); x >= 0 && b.c.Refused(to, int(b.Nodes[right].Sym), k, int(b.items[x].state)) {
			return
		}
	}
	var left int32
	switch {
	case m == 1:
		if k != from {
			return
		}
	case m == 2:
		left = b.child(b.tab.Rules[r].RHS[0], from, k)
	default:
		left = b.prefix(r, m-1, from, k)
	}
	if m > 1 && left == 0 || left == n {
		return
	}
	b.add(n, Alt{Rule: int32(r), Left: left, Right: right})
}

// Derivations is at most limit of n's derivations, and cut, true when a
// bound stopped the enumeration: the limit, reached even where exactly limit
// derivations exist, or a budget of steps proportional to limit and the
// forest's size, so a forest whose cycles hide exponentially many dead ends
// still returns. A derivation never holds a node inside itself, so a cycle
// adds none, and a slipper ; appears only where a derivation needs it, never
// as an extra null statement beside one that does not.
func (f *Forest) Derivations(n int32, limit int) (trees []*Tree, cut bool) {
	e := &enum{f: f, path: map[int32]bool{}, budget: 64 * max(limit, 1) * len(f.Nodes)}
	trees = e.trees(n, limit)
	return trees, e.budget < 0 || len(trees) >= limit
}

// enum is one enumeration of f: the symbol nodes on the current path, and the steps left.
type enum struct {
	f      *Forest
	path   map[int32]bool
	budget int
}

// trees is at most limit derivations of symbol node n that avoid every node on the path.
func (e *enum) trees(n int32, limit int) []*Tree {
	if e.budget--; limit <= 0 || e.budget < 0 {
		return nil
	}
	nd := e.f.Nodes[n]
	if nd.Alt == 0 {
		return []*Tree{{Sym: int(nd.Sym), Rule: -1, From: int(nd.From), To: int(nd.To)}}
	}
	if e.path[n] {
		return nil
	}
	e.path[n] = true
	defer delete(e.path, n)
	var out []*Tree
	for x := nd.Alt; x != 0; x = e.f.Alts[x].Next {
		a := e.f.Alts[x]
		for _, kids := range e.seqs(a, limit-len(out)) {
			out = append(out, &Tree{Sym: int(nd.Sym), Rule: int(a.Rule), From: int(nd.From), To: int(nd.To), Kids: kids})
		}
		if len(out) >= limit {
			break
		}
	}
	return out
}

// seqs is at most limit of the children sequences a derives.
func (e *enum) seqs(a Alt, limit int) [][]*Tree {
	if e.budget--; limit <= 0 || e.budget < 0 {
		return nil
	}
	var lefts [][]*Tree
	switch {
	case a.Left == 0:
		lefts = [][]*Tree{nil}
	case e.f.Nodes[a.Left].Sym >= 0:
		for _, t := range e.trees(a.Left, limit) {
			lefts = append(lefts, []*Tree{t})
		}
	default:
		for x := e.f.Nodes[a.Left].Alt; x != 0; x = e.f.Alts[x].Next {
			lefts = append(lefts, e.seqs(e.f.Alts[x], limit-len(lefts))...)
			if len(lefts) >= limit {
				break
			}
		}
	}
	if a.Right == 0 {
		return lefts
	}
	var out [][]*Tree
	for _, l := range lefts {
		for _, r := range e.trees(a.Right, limit-len(out)) {
			out = append(out, append(slices.Clip(l), r))
		}
		if len(out) >= limit {
			break
		}
	}
	return out
}

// Copy is a copy of f that shares nothing a stage after the forest changes: its nodes and alternatives are its own, so
// LibraryOperators, Constrain and Resolve on it leave f as it was. The ratchet's stage keys time each pass on a copy.
func (f *Forest) Copy() *Forest {
	c := *f
	c.Nodes, c.Alts = slices.Clone(f.Nodes), slices.Clone(f.Alts)
	return &c
}
