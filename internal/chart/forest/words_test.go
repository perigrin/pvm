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
		fixup(tab, r, c, src, func(int, lex.Path, func() *Forest) Scope { return Scope{} })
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
		{name: "heredocs", unit: "foo <<A, ", post: "\nx\nA", nodes: 7, toks: 42},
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
		{name: "sub", pre: "use Math::Trig;\n", unit: "sub N { my ($r) = @_; return $r * cN / 180; }\n"},
		{name: "hash config", unit: "cN { name => 'n', child => ", close: "}"},
	} { // a word of its own at each repeat, so none starts as another was decided
		src := s.source(40)
		fixup(tab, r, lex.LexChoices(src, false, tab.Tokens), src, func(int, lex.Path, func() *Forest) Scope { return Scope{} })
		before := live()
		c := lex.LexChoices(src, false, tab.Tokens)
		paths := fixupParses.Load()
		_, _, _, ds := fixup(tab, r, c, src, func(int, lex.Path, func() *Forest) Scope { return Scope{} })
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

// repeatedPaths is how many paths the fix-up of src under scope takes, how many decisions it makes, and how the decided
// path reads each foo with a / or a { after it: o an operator there, l a term, b a block.
func repeatedPaths(t *testing.T, src string, scope Scope) (paths, decisions int, foos string) {
	tab := committedTables(t)
	before := fixupParses.Load()
	p, _, _, ds := fixup(tab, recognize.New(tab, recognize.Options{}), lex.LexChoices([]byte(src), false, tab.Tokens), []byte(src), func(int, lex.Path, func() *Forest) Scope { return scope })
	for k, x := range p.Stream.Tokens[:max(len(p.Stream.Tokens)-1, 0)] {
		w, next := p.Stream.Raw[x.Index], p.Stream.Raw[p.Stream.Tokens[k+1].Index]
		switch {
		case src[w.Start:w.End] != "foo":
		case next.OpensBlock:
			foos += "b"
		case src[next.Start:next.End] == "/", src[next.Start:next.End] == "{":
			foos += "o"
		case src[next.Start] == '/':
			foos += "l"
		}
	}
	return int(fixupParses.Load() - before), len(ds), foos
}

// TestRepeatedWordTakesOnePath: a word used over and over costs the fix-up a path for its first use and none for the
// others, however many there are, and one whose reading changes half-way no more than one again.
func TestRepeatedWordTakesOnePath(t *testing.T) {
	const n = 40
	half := strings.Repeat("foo / 2; #/;\n", n)
	main := func(name, proto string, pos int) Import {
		return Import{Name: name, Prototype: proto, PrototypeKnown: true, Pos: pos, Package: "main"}
	}
	is := Scope{Imports: []Import{main("is", "", 0), main("WIDTH", "()", 0)}}
	for _, c := range []struct {
		src   string
		scope Scope
		want  int
	}{
		{strings.Repeat("sub { my ($r) = @_; return $r * pi / 180; };\n", n), Scope{}, 2},
		{strings.Repeat("is($x * WIDTH / 2, 10, 'half the width');\n", n), is, 2},
		{strings.Repeat("$y = WIDTH & $x;\n", n), is, 2},
		{strings.Repeat("$y = WIDTH / 2;\n$z = pi / 3;\n", n), is, 3},
		{strings.Repeat("node { name => 'n', child => ", n) + "1" + strings.Repeat("}", n), Scope{}, 2},
		// a use read otherwise costs its own path, and one more as the last use starts as it was read, and no later ones
		{"print foo / 2; #/;\n$x = foo / 2; #/;\nprint foo / 2; #/;\n" + half, Scope{}, 4},
		{"print foo / 2; #/;\n" + strings.Repeat(half+"print foo / 2; #/;\n", 3), Scope{}, 1 + 3*2},
		{half + "use M;\n" + half, Scope{Imports: []Import{main("foo", "", len(half)+6)}}, 3},
	} {
		if got, ds, _ := repeatedPaths(t, c.src, c.scope); got != c.want || ds < n {
			t.Errorf("%.50q...: %d paths for %d decisions, want %d for %d or more", c.src, got, ds, c.want, n)
		}
	}
}

// TestRepeatedWordStillChecked: a word that starts with the reading it had before is decided by what is in force where
// it stands, as perl 5.42.0 deparses each row (M's import written as `sub foo;` or `sub foo();`), but the uses under
// `no feature "indirect"`, which it calls a syntax error (TestFixupIndirectFeature). A use that keeps changing costs at
// most two paths more than if none were guessed.
func TestRepeatedWordStillChecked(t *testing.T) {
	const use = "foo / 2; #/;\n"
	in := func(pkg, proto string, pos int) Import {
		return Import{Name: "foo", Prototype: proto, PrototypeKnown: true, Pos: pos, Package: pkg}
	}
	for _, c := range []struct {
		name, src string
		imports   []Import
		want      string
		paths     int // at most
	}{
		{"imported after two uses", use + use + "use M;\n" + use + use, []Import{in("main", "", 2*len(use)+6)}, "ooll", 3},
		{"a constant", "use M;\n" + use + use, []Import{in("main", "()", 6)}, "oo", 2},
		{"declared after two uses", use + use + "sub foo;\n" + use + use, nil, "ooll", 3},
		{"redeclared by a second import", "use M;\n" + use + use + "use M;\n" + use + use, []Import{in("main", "()", 6), in("main", "($)", 6+2*len(use)+7)}, "ooll", 3},
		{"another package", "use M;\n" + use + "package P;\n" + use + use + "package main;\n" + use, []Import{in("main", "", 6)}, "lool", 3},
		{"shadowed by a lexical sub", use + "{ my sub foo;\n" + use + "}\n" + use, nil, "olo", 3},
		{"a handle and a hash key", use + "print " + use + use + "$h{foo} / 5; #/;\n%h = (foo => 1); " + use, nil, "oloo", 5},
		{"a feature off and on", "foo { 1 };\nno feature 'indirect'; foo { 1 };\nuse feature 'indirect'; foo { 1 };\n", nil, "bob", 5},
		{"changing each time", strings.Repeat("package P; "+use+"package main; "+use, 20), []Import{in("P", "", 0)}, strings.Repeat("lo", 20), 1 + 20 + 2},
	} {
		got, _, foos := repeatedPaths(t, c.src, Scope{Imports: c.imports})
		if foos != c.want {
			t.Errorf("%s: read as %q, want %q", c.name, foos, c.want)
		}
		if got > c.paths {
			t.Errorf("%s: %d paths, want at most %d", c.name, got, c.paths)
		}
	}
}
