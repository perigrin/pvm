// ABOUTME: The fix-up: each branch point of the lattice lexed on demand decided in byte order, one branch kept per point.
// ABOUTME: A point is decided by resolve's lookup and the features in force at its word, on the path decided so far.

package forest

import (
	"bytes"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// Decision is the fix-up's decision at a branch point: the word's byte and the reading kept.
type Decision struct {
	Byte    int
	Reading lexer.Reading
}

// ScopeAt is the scope in force at byte at (math.MaxInt for the end of the file, where only its hints are read), given
// the path decided so far, p, and what gives its forest, nil where the path has no derivation.
type ScopeAt func(at int, p lex.Path, f func() *Forest) Scope

// fixup decides each branch point of c, src's lattice, in byte order: it starts from the plain path and takes each point
// on the current path in turn. At each it asks at for the scope in force at the word's byte, builds a resolver over the
// current path as newResolver does, and keeps the reading its rule gives (resolver.decide). Where that reading takes
// another edge than the path took, the path is taken again from the lattice and re-parsed, and its points are taken on
// from there. A word not decided yet starts with the reading its like was last decided to have (guessed), and is decided
// in its turn as any other: what is decided at a byte goes by the text before it alone, so what is guessed changes how
// many paths are taken and not the one decided (TestGuessChangesNothing). Each
// path's forest is built where it is first asked for, unresolved as resolve reads it, under the scope at gave before the
// path was taken (at byte 0 before the first point), and mapped under the hints so far: first hints, then those of the
// scope at gives, which mostly only adds to them.
// shortcut: a path that hides a sub an import replaced takes that hint away, and as many hints added after it are not seen
// to be new; compare the hints, not their number, if a file is found that does it. The number must not go down, since a
// hint that comes and goes would have the file lexed again without end.
// Where one of those turns signatures or class on or off, the file is lexed again under them: the decisions before its
// byte are kept, by the word's byte, since nothing before it lexes otherwise, those after it are dropped, and at is
// asked again. Once the points are decided at is asked at math.MaxInt, for the hints of the statements after them. Each
// time the file is lexed again at has given more hints, so an at that gives a bounded number ends it.
// Where the path has no derivation, as before a later statement turns a feature off, the packages and subs
// are read from what it holds before the token it dies at (Prefix). It returns the decided path, one linear path, its
// built forest or refusal under that scope (none where the path has no point, and nothing was built), and the decisions
// in byte order.
func fixup(tab *grammar.Tables, r *recognize.Recognizer, c *lex.Choices, src []byte, at ScopeAt, hints ...Hint) (lex.Path, *Forest, Refusal, []Decision) {
	p, built, ds := fixupPath(tab, r, c, src, at, hints...)
	f, ref := built()
	return p, f, ref, ds
}

// fixupPath is fixup with what gives the decided path's forest, for a caller that may not read it.
func fixupPath(tab *grammar.Tables, r *recognize.Recognizer, c *lex.Choices, src []byte, at ScopeAt, hints ...Hint) (lex.Path, func() (*Forest, Refusal), []Decision) {
	dec := map[int]lexer.Reading{}
	guess := map[string]guessed{}
	start := func(at int) lexer.Reading {
		if g := guess[useAt(src, at)]; g.lost < 2 && !unguessed {
			return g.rd
		}
		return lexer.ReadDefault
	}
	c.Guess, c.Stop = start, r.Stop()
	path, points := c.Path(dec, hints...)
	n := len(hints)
	var scope Scope
	var part *Forest // the refused path's, made where a point is decided on one
	built := func() (*Forest, Refusal) { return nil, Refusal{} }
	// build makes built give the path's forest, built once and only if asked for: a file lexed again under a scope's hints
	// leaves its path before anything reads that
	build := func() {
		part = nil
		if len(points) > 0 {
			path, scope := path, scope
			built = sync.OnceValues(func() (*Forest, Refusal) {
				fixupParses.Add(1)
				return builtFrom(tab, r, path.Stream, path.Unmapped, src, scope)
			})
		} else {
			built = func() (*Forest, Refusal) { return nil, Refusal{} }
		}
	}
	forest := func() *Forest {
		f, _ := built()
		return f
	}
	if len(points) > 0 {
		scope = at(0, path, func() *Forest { return nil })
		build()
	}
	var out []Decision
	for i := 0; ; i++ {
		r.Stop().Ask()
		last := i >= len(points)
		where := math.MaxInt
		if !last {
			where = points[i].Byte
			if _, done := dec[where]; done {
				continue
			}
		}
		scope = at(where, path, forest)
		if m := len(scope.Hints); m > n {
			from := path.Stream.Retold(src, tab.Tokens, scope.Hints[n:])
			n = m
			if from >= 0 {
				c = c.Under(scope.Hints...)
				c.Guess, c.Stop = start, r.Stop()
				maps.DeleteFunc(dec, func(b int, _ lexer.Reading) bool { return b >= from })
				out = slices.DeleteFunc(out, func(d Decision) bool { return d.Byte >= from })
				path, points = c.Path(dec, scope.Hints...)
				build()
				i = -1
				continue
			}
			if !last {
				old := path.Stream
				// a word from where on may start otherwise than on the old path, its like decided since, so the points
				// are taken with the path; those before where are decided, so this one is still the i-th, unless a
				// hint has made a word before it a point (Point.Prefix), which is taken first, or this one none
				path, points = c.Path(dec, scope.Hints...)
				if !slices.Equal(path.Stream.Tokens, old.Tokens) || !slices.Equal(path.Stream.Raw, old.Raw) {
					build()
				}
				if i >= len(points) || points[i].Byte != where {
					i--
					continue
				}
			}
		}
		if last {
			return path, built, out
		}
		k, found := wordToken(path.Stream, where)
		if !found && points[i].Prefix { // k is its sub's token
			held := forest()
			if held == nil {
				held = partFrom(tab, r, path.Stream, src, scope)
			}
			dec[where] = lexer.ReadDefault
			if fixupResolver(tab, held, path.Stream, src, scope, r.Stop()).keywordClass(k) {
				dec[where] = lexer.ReadList
				path, points = c.Path(dec, scope.Hints...)
				build()
				i = -1
			}
			continue
		}
		if !found {
			// a word the token map drops: a typed my's class name, before a variable (`my Foo %s`), or a declared prefix
			// keyword, before a sub
			dec[where] = lexer.ReadList
			if c.Changes(points[i].Node, lexer.ReadList) {
				path, points = c.Path(dec, scope.Hints...)
				build()
				i = -1
			}
			continue
		}
		held := forest()
		if held == nil {
			if part == nil {
				part = partFrom(tab, r, path.Stream, src, scope)
			}
			held = part
		}
		rd := fixupResolver(tab, held, path.Stream, src, scope, r.Stop()).decide(k)
		dec[where] = rd
		out = append(out, Decision{Byte: where, Reading: rd})
		take, taken := lexer.ReadDefault, points[i].Taken
		if c.Changes(points[i].Node, rd) {
			take = rd
		}
		u := useAt(src, where)
		g := guess[u]
		if g.rd = rd; taken != lexer.ReadDefault {
			switch take {
			case taken:
				g.lost--
			case lexer.ReadDefault:
				g.lost++
			}
		}
		guess[u] = g
		if take != taken {
			path, points = c.Path(dec, scope.Hints...)
			build()
			i = -1 // every point before this one is decided, and keeps its byte
		}
	}
}

// guessed is the reading a use (useAt) was last decided to have, and how many parses starting with it has lost: one
// where the word's own step was right, less one where the guess was, which saved one. At two the use starts with its own
// step from there on, so a file pays at most two parses more for each use than if none were guessed.
type guessed struct {
	rd   lexer.Reading
	lost int
}

// unguessed has every word start with its own step, for the tests that hold the fix-up to give what it gives so.
var unguessed bool

// useAt is what the decision of the word at byte at mostly goes by that needs no parse: the word, and the byte that
// follows it past any blanks, which rule asks for. The package it stands in is left out: a sub imported into two mostly
// reads alike in both, and a use that does not is decided so all the same.
func useAt(src []byte, at int) string {
	w := wordAt(src, at)
	rest := bytes.TrimLeft(src[at+len(w):], " \t\r\n")
	return w + " " + string(rest[:min(1, len(rest))])
}

// partFrom is what s, src's stream the chart refuses, holds before the token it dies at (Prefix).
func partFrom(tab *grammar.Tables, r *recognize.Recognizer, s *lex.Stream, src []byte, scope Scope) *Forest {
	l, _ := narrow(tab, s, src, scope)
	c, err := recognize.Recognize(r, l)
	if err != nil {
		return nil
	}
	return Prefix(tab, r, c, l)
}

// fixupParses counts the paths fixup builds, for the test of what a dense file costs.
var fixupParses atomic.Int64

// fixupResolver is the resolver the fix-up reads a point by: newResolver's over f, s's forest or what Prefix gives of
// it, or over no statement where f is nil. A scope no loader gave is read as a loader's that brought nothing: what it
// cannot know is taken as absent, so a qualified name nothing declares is no sub, and an import whose prototype is not
// known has none.
func fixupResolver(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope, stop *lex.Stop) *resolver {
	if f == nil {
		f = &Forest{Nodes: make([]Node, 1), Alts: make([]Alt, 1)}
	}
	if scope.Loaded == nil {
		scope.Loaded = &Loaded{}
	}
	return newResolver(tab, f, s, src, scope, stop)
}

// wordToken is the index of s's token starting at byte at, or of the one after it and false where the token map gives it
// none.
func wordToken(s *lex.Stream, at int) (int, bool) {
	return slices.BinarySearchFunc(s.Tokens, at, func(t lex.Token, at int) int { return s.Raw[t.Index].Start - at })
}

// keywordClass is whether a keyword a declaration adds is the class of an indirect object where token k is: k is such a
// class's slot (classSlot), and the word before it no handle, sort's sub or use's module.
func (r *resolver) keywordClass(k int) bool {
	return r.classSlot(k) && !r.handleSlot(k-1) && !r.is(k-2, "use") && !r.is(k-2, "no")
}

// decide is the reading toke.c gives the branch point's word at token k, by what resolve's lookup finds it names
// there and the features in force (rule), or, a word a declaration makes a keyword, what its terminal takes after it:
// a statement keyword a block, but a term keyword, or either as an indirect object's class, a term, whose scalar fills no
// slot as a sub's first argument may (ReadList), so that `await $x /2` divides: that is the word's own step, but before
// a {.
func (r *resolver) decide(k int) lexer.Reading {
	p := k - 1
	if r.is(p, "sort") {
		return lexer.ReadList // its sub's name, whatever the prototype
	}
	if r.is(k, "x") && p >= 0 {
		run := p
		for run > 0 && r.is(run, "x") {
			run--
		}
		// shortcut: which x of a run after a block's } is the word turns on whether the } ended a statement, so each is
		// taken as the operator; upgrade when the lexer marks what a } closes.
		// Any other x is the operator (repeats) unless the word before it, a plain word there and no feature keyword in
		// force, wants a term itself.
		before := r.tab.TerminalSets[r.s.Tokens[p].TerminalSet]
		if r.s.Raw[r.s.Tokens[run].Index].OpensBlock && r.is(run, "}") || r.repeats(k, r.tab.TerminalSets[r.s.Tokens[k].TerminalSet]) &&
			(!slices.Contains(before, r.g.bareword) || r.feature(p, before) || r.decide(p) == lexer.ReadOperator) {
			return lexer.ReadList
		}
	}
	switch set := r.tab.TerminalSets[r.s.Tokens[k].TerminalSet]; {
	case slices.Contains(set, r.g.plugStmt) && !r.keywordClass(k):
		return lexer.ReadBlock
	case (slices.Contains(set, r.g.plugStmt) || slices.Contains(set, r.g.plugExpr)) && !r.is(k+1, "{"):
		return lexer.ReadDefault
	case slices.Contains(set, r.g.plugStmt), slices.Contains(set, r.g.plugExpr), slices.Contains(set, r.g.func1):
		return lexer.ReadList
	}
	d, st := r.lookup(r.text(k), k)
	return r.rule(k, st == declared, d.proto)
}

// rule is the reading of the word at token k, declared or not, with prototype proto ("" for none), as
// testdata/branching/constructs.txt holds against perl 5.42.0 and chart.PerlReading reads perl's report: a declared
// word by its prototype, the empty one an operator after it, one opening with & a block before {, any other a term;
// an undeclared word in a handle slot, before ( or in an indirect object's class slot (classSlot) a term, before { under the
// indirect feature a block, before a scalar or a word no keyword names under the indirect feature a term
// (intuit_method's indirect object), and otherwise an operator after it.
func (r *resolver) rule(k int, declared bool, proto string) lexer.Reading {
	brace := r.is(k+1, "{")
	if declared {
		p := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(proto, "("), ")"), " ", "")
		switch {
		case proto != "" && p == "":
			return lexer.ReadOperator
		case strings.HasPrefix(strings.TrimLeft(p, ";"), "&") && brace:
			return lexer.ReadBlock
		}
		return lexer.ReadList
	}
	indirect := r.features(k).On&lex.FeatureIndirect != 0
	switch {
	case r.handleSlot(k), r.is(k+1, "("), indirect && r.classSlot(k):
		return lexer.ReadList
	case brace && indirect:
		return lexer.ReadBlock
	case indirect && k+1 < r.n && strings.HasPrefix(r.text(k+1), "$"):
		return lexer.ReadList
	case indirect && k+1 < r.n:
		if w := wordAt(r.src, r.byte(k+1)); w != "" && !lexer.IsKeyword(w) {
			return lexer.ReadList
		}
	}
	return lexer.ReadOperator
}

// handleSlot is whether token k is where a list operator reads a filehandle (fileSlot) or sort its sub's name, either
// of which toke.c reads an undeclared word in as a bareword before a term.
func (r *resolver) handleSlot(k int) bool {
	p := k - 1
	if r.is(p, "(") {
		p--
	}
	return r.fileSlot(k) || r.is(p, "sort")
}

// classSlot is whether token k is the class of an indirect object: the word before it is one no keyword names, that is
// not a filehandle (stdHandles) and that is not itself an indirect object's class, read as a method by intuit_method
// because nothing declares it, so toke.c takes the word at k as its class and reads what follows as a term (perl
// 5.42.0: `new Foo { a => 1 };` is `'Foo'->new({'a', 1})`). intuit_method consumes the class word, so the word after a
// class is no class: `foo bar baz / 2` is `'bar'->foo('baz' / 2)`, and in a longer chain the slots alternate. The
// caller checks the indirect feature, without which intuit_method reads no method. An x is no class: a keyword names it.
// Nor is a word after a term keyword a declaration adds.
func (r *resolver) classSlot(k int) bool {
	p := k - 1
	if r.is(k, "x") || !r.isWord(p) || lexer.IsKeyword(r.text(p)) || r.is(p-1, "->") || r.features(p).On&lex.FeatureIndirect == 0 {
		return false
	}
	if stdHandles[qualify(r.pkg[p], r.text(p))] ||
		slices.Contains(r.tab.TerminalSets[r.s.Tokens[p].TerminalSet], r.g.plugExpr) {
		return false
	}
	if _, st := r.lookup(r.text(p), p); st == declared {
		return false
	}
	return !r.classSlot(p)
}

// wordAt is the word starting at byte at of src, its package separators included, as the census reads the word after
// a point's: "" where none starts there.
func wordAt(src []byte, at int) string {
	ident := func(b byte) bool { return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }
	e := at
	for e < len(src) && (ident(src[e]) || e > at && (src[e] == ':' || src[e] >= '0' && src[e] <= '9')) {
		e++
	}
	return string(src[at:e])
}

// parseDecided is ParseWithOptions with Decide on: src's lattice lexed once on demand (lex.LexChoices), its points
// decided under scope (fixup), and the one decided path parsed as a linear stream: the forest fixup built of it,
// resolved.
func parseDecided(tab *grammar.Tables, r *recognize.Recognizer, src []byte, scope Scope, decoded bool) (*Forest, *lex.Stream, Refusal) {
	if err := r.Err(); err != nil {
		return nil, nil, Refusal{Reason: err.Error()}
	}
	c := lex.LexChoices(src, decoded, tab.Tokens, scope.Hints...)
	p, f, ref, ds := fixup(tab, r, c, src, func(int, lex.Path, func() *Forest) Scope { return scope }, scope.Hints...)
	if ds == nil {
		f, ref = builtFrom(tab, r, p.Stream, p.Unmapped, src, scope)
	}
	return resolved(tab, f, p.Stream, ref, src, scope, r.Stop())
}

// Decide is the fix-up of src, lexed on demand (lex.LexChoices; decoded as Chart's), for a caller that gives the
// scope point by point and parses the decided path itself: the loader, which answers at in compile order, having
// resolved every statement that ends at or before the point's byte, up to the first whose hint has the file lexed again
// (lex.Stream.Retold). It returns the decided path, the plain lex's where src has no point, and the decisions in byte
// order.
func Decide(tab *grammar.Tables, src []byte, decoded bool, at ScopeAt, stop *lex.Stop) (lex.Path, []Decision) {
	c := lex.LexChoices(src, decoded, tab.Tokens)
	r := recognize.New(tab, recognize.Options{Stop: stop})
	if r.Err() != nil {
		p, _ := c.Path(nil)
		return p, nil
	}
	p, _, ds := fixupPath(tab, r, c, src, at)
	return p, ds
}
