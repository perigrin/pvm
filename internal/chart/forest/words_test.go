// ABOUTME: Ordinary code on which a lattice holding every reading multiplies: what forest.Parse lexes of it does not.
// ABOUTME: Lattice nodes and the tokens lexed are counted for one walk through each source, and for the fix-up's own paths.

package forest

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// repeated is code said over and over: N is a name of its own at each repeat, and M the one before it. One walk
// through it meets at most nodes nodes and lexes at most toks tokens a repeat, and nodesSquare and toksSquare more for
// the square of the repeats.
type repeated struct {
	name, pre, unit, close, post string

	nodes, toks, nodesSquare, toksSquare int
}

func (s repeated) source(n int) []byte {
	var units, posts strings.Builder
	for i := range n {
		name := func(i int) string { return fmt.Sprintf("a%c%c", 'a'+i/26, 'a'+i%26) }
		names := strings.NewReplacer("N", name(i), "M", name(max(i-1, 0)))
		units.WriteString(names.Replace(s.unit))
		posts.WriteString(names.Replace(s.post))
	}
	return []byte(s.pre + units.String() + strings.Repeat(s.close, n) + posts.String())
}

// walks are how one walk picks a reading at each word: one kind wherever it lexes otherwise, or any at random.
var walks = map[string]func(*rand.Rand) lexer.Reading{
	"default":  func(*rand.Rand) lexer.Reading { return lexer.ReadDefault },
	"operator": func(*rand.Rand) lexer.Reading { return lexer.ReadOperator },
	"list":     func(*rand.Rand) lexer.Reading { return lexer.ReadList },
	"block":    func(*rand.Rand) lexer.Reading { return lexer.ReadBlock },
	"random":   func(r *rand.Rand) lexer.Reading { return lexer.Reading(r.IntN(4)) },
}

// oneWalk is the size of src's lattice after one walk to the end of input that asks, as lex.Choices.Path does, which
// readings of each word on it lex otherwise, and takes pick's where it does.
func oneWalk(src []byte, pick func(*rand.Rand) lexer.Reading) (nodes, toks int) {
	r := rand.New(rand.NewPCG(1, 0))
	w := lexer.NewCursor(src, lexer.StartState()).Words()
	for n, _ := w.Start(); n != lexer.End; {
		take, rd := lexer.ReadDefault, pick(r)
		for _, x := range []lexer.Reading{lexer.ReadOperator, lexer.ReadList, lexer.ReadBlock} {
			if w.Diverges(n, x) && x == rd {
				take = x
			}
		}
		n, _ = w.Edge(n, take)
	}
	return w.Size()
}

// lexesInProportion holds one walk through s, whatever it picks, to s's bounds, and the fix-up, which walks on to the
// end of input again after each decision that changes its path, to one walk for each path it parses.
func lexesInProportion(t *testing.T, s repeated) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	for _, n := range []int{1, 2, 3, 5, 8, 12, 20, 30, 40} {
		src := s.source(n)
		wantNodes, wantToks := s.nodes*n+s.nodesSquare*n*n, s.toks*n+s.toksSquare*n*n
		most, mostToks := 0, 0
		for how, pick := range walks {
			nodes, toks := oneWalk(src, pick)
			most, mostToks = max(most, nodes), max(mostToks, toks)
			if nodes > wantNodes || toks > wantToks {
				t.Errorf("%s: a walk of %s readings meets %d nodes and lexes %d tokens at %d repeats; want at most %d and %d",
					s.name, how, nodes, toks, n, wantNodes, wantToks)
				return
			}
		}
		c := lex.LexChoices(src, false, tab.Tokens)
		before := fixupParses.Load()
		fixup(tab, r, c, src, func(int, lex.Path, *Forest) Scope { return Scope{} })
		paths := int(fixupParses.Load() - before)
		if nodes, toks := c.Size(); nodes > most*paths || toks > mostToks*paths {
			t.Errorf("%s: the fix-up meets %d nodes and lexes %d tokens at %d repeats, on %d paths; want at most one walk's, %d and %d, a path",
				s.name, nodes, toks, n, paths, most, mostToks)
			return
		}
	}
}

// TestImportedConstantsStayLinear: a `/` after a constant the file does not declare may open a pattern, which runs on
// to the next one and takes what the file declares between them with it, so paths come to differ in the subs, constants
// and packages they have declared, and never meet again. One walk still lexes in proportion to the source.
func TestImportedConstantsStayLinear(t *testing.T) {
	for _, s := range []repeated{
		{name: "sub", pre: "use Math::Trig;\n", unit: "sub N { my ($r) = @_; return $r * pi / 180; }\n", nodes: 2, toks: 94},
		{name: "sub, called later", pre: "use Math::Trig;\n", unit: "sub N { my ($r) = @_; return $r * pi / 180; }\n", post: "N(1);\n", nodes: 2, toks: 112},
		{name: "sub, called by the next", pre: "use Math::Trig;\n", unit: "sub N { my ($r) = @_; return M($r) * pi / 180; }\n", nodes: 2, toks: 89},
		{name: "package", unit: "package P::N; sub m { PI / 2 }\n", nodes: 2, toks: 56},
		{name: "constant", unit: "use constant N => PI / 2;\n", nodes: 3, toks: 45},
		{name: "constant, used later", unit: "use constant N => PI / 2;\n", post: "print N / 2;\n", nodes: 3, toks: 89},
		{name: "my sub", unit: "my sub N { PI / 2 }\n", nodes: 2, toks: 47},
		{name: "nested sub", unit: "foo { sub N { PI / 2 } ", close: " };", nodes: 5, toks: 73},
		{name: "nested constant", unit: "foo { use constant N => PI / 2; ", close: " };", nodes: 6, toks: 74},
		{name: "nested package", unit: "foo { package P::N; bar / 2; ", close: " };", nodes: 5, toks: 66},
		{name: "nested /", unit: "foo / { ", nodes: 2, toks: 18},
		{name: "heredocs", unit: "foo <<A, ", post: "\nx\nA", nodes: 4, toks: 36},
	} {
		lexesInProportion(t, s)
	}
}

// TestNestedUndeclaredBlocksStayLinear: an undeclared word's readings open its `{` as three kinds of bracket, and paths
// that differ in a bracket open on them do not meet until it closes. One walk lexes in proportion to the source, but
// where the readings lex alike up to the `}`, telling that takes both to it, from every level: a square.
func TestNestedUndeclaredBlocksStayLinear(t *testing.T) {
	for _, s := range []repeated{
		{name: "closed", unit: "foo { 1; ", close: " };", nodes: 3, toks: 40},
		{name: "unclosed", unit: "foo { ", nodes: 3, toks: 16},
		{name: "async", unit: "async { ", close: "await go; };", nodes: 6, toks: 47},
		{name: "lives_ok", unit: "lives_ok { is $x, 1; ", close: "} 'fine';", nodes: 4, toks: 52},
		{name: "div", unit: "div { class is 'c'; ", close: "};", nodes: 3, toks: 52},
		{name: "hash config", unit: "node { name => 'n', child => ", close: "}", nodes: 4, toks: 59, nodesSquare: 3, toksSquare: 17},
		{name: "new Foo", unit: "new Foo { child => ", close: "}", nodes: 3, toks: 43, nodesSquare: 3, toksSquare: 12},
	} {
		lexesInProportion(t, s)
	}
}

// TestAbandonedPathsAreFreed: what the lattice holds after the fix-up is in proportion to the path it decided, not to
// the paths it took: no more than twice what one walk down that path holds.
func TestAbandonedPathsAreFreed(t *testing.T) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	live := func() int {
		runtime.GC()
		runtime.GC() // the second ends the first's sweep, and empties the pools
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int(m.HeapAlloc)
	}
	for _, s := range []repeated{
		{name: "sub", pre: "use Math::Trig;\n", unit: "sub N { my ($r) = @_; return $r * pi / 180; }\n"},
		{name: "hash config", unit: "node { name => 'n', child => ", close: "}"},
	} {
		src := s.source(40)
		fixup(tab, r, lex.LexChoices(src, false, tab.Tokens), src, func(int, lex.Path, *Forest) Scope { return Scope{} })
		before := live()
		c := lex.LexChoices(src, false, tab.Tokens)
		paths := fixupParses.Load()
		_, _, _, ds := fixup(tab, r, c, src, func(int, lex.Path, *Forest) Scope { return Scope{} })
		paths = fixupParses.Load() - paths
		held := live() - before
		dec := map[int]lexer.Reading{}
		for _, d := range ds {
			dec[d.Byte] = d.Reading
		}
		one := lex.LexChoices(src, false, tab.Tokens)
		before = live()
		one = lex.LexChoices(src, false, tab.Tokens)
		one.Path(dec)
		want := 2 * (live() - before)
		runtime.KeepAlive(c)
		runtime.KeepAlive(one)
		t.Logf("%s: %d bytes held after %d paths, one path's %d", s.name, held, paths, want/2)
		if paths < 40 || want < 10000 || held > want {
			t.Errorf("%s: the lattice holds %d bytes after %d paths, want at most %d after 40 or more", s.name, held, paths, want)
		}
	}
}
