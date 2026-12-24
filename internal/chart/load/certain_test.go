// ABOUTME: certain against a small reference: the nodes every reading of a forest holds, by the definition written out.
// ABOUTME: Over hand-written sources of several readings and every file of the oracle corpora this machine has.

package load

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
)

// certainReference is certain by its definition alone: every node's set made, in a map by node.
func certainReference(fo *forest.Forest, root int32, keep func(int32) bool) map[int64]bool {
	memo := map[int32][]int64{}
	done := map[int32]bool{}
	var sets func(n int32) []int64
	sets = func(n int32) []int64 {
		if done[n] {
			return memo[n]
		}
		done[n] = true
		var out []int64
		first := true
		for x := fo.Nodes[n].Alt; x != 0; x = fo.Alts[x].Next {
			var u []int64
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 {
					u = append(u, sets(k)...)
				}
			}
			slices.Sort(u)
			u = slices.Compact(u)
			if first {
				out, first = u, false
				continue
			}
			out = slices.DeleteFunc(out, func(v int64) bool { _, ok := slices.BinarySearch(u, v); return !ok })
		}
		if keep(n) {
			if i, ok := slices.BinarySearch(out, span(fo, n)); !ok {
				out = slices.Insert(slices.Clone(out), i, span(fo, n))
			}
		}
		memo[n] = out
		return out
	}
	got := map[int64]bool{}
	for _, v := range sets(root) {
		got[v] = true
	}
	return got
}

// TestCertainMatchesReference: certain gives the reference's statements from the root and from each sub statement, whose
// block a BEGIN block is read by.
func TestCertainMatchesReference(t *testing.T) {
	type source struct{ key, src string }
	sources := []source{
		{"plain", "use strict; my $x = 1; sub f { $x; $x + 1 } BEGIN { require M; M->import } f();"},
		{"several readings", "BEGIN { foo $x; bar { $x } 1; require M } { foo bar; baz() } foo { a => 1 }; print FOO $x;"},
		{"readings that divide statements", "foo {} 1; bar(); if (1) {} { foo {} baz(); } BEGIN { foo {} baz(); require M }"},
	}
	if perl5 := cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5"); !testing.Short() {
		if _, err := os.Stat(filepath.Join(perl5, "t", "test.pl")); err != nil {
			perl5 = ""
		}
		for _, f := range oracleFiles(t, os.Getenv("T1_CORPUS"), perl5) {
			src, err := os.ReadFile(f.path)
			if err != nil {
				t.Fatal(err)
			}
			sources = append(sources, source{f.key, string(src)})
		}
	}
	var forests, several, asked, held atomic.Int64
	var wg sync.WaitGroup
	next := make(chan source)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for s := range next {
				b := Build([]byte(s.src))
				if b.Forest == nil {
					continue
				}
				fo := b.Forest
				forests.Add(1)
				if slices.ContainsFunc(fo.Nodes, func(n forest.Node) bool { return n.Alt != 0 && fo.Alts[n.Alt].Next != 0 }) {
					several.Add(1)
				}
				is := func(name string) func(int32) bool {
					id := int32(sym(b.tab, name))
					return func(n int32) bool { return fo.Nodes[n].Sym == id }
				}
				statement, traditional, signature := is("barestmt"), is("bare_statement_sub_traditional"), is("bare_statement_sub_signature")
				subStatement := func(n int32) bool { return traditional(n) || signature(n) }
				check := func(root int32, keep func(int32) bool, what string) {
					got, want := certain(fo, root, keep), certainReference(fo, root, keep)
					asked.Add(1)
					held.Add(int64(len(want)))
					if !maps.Equal(got, want) {
						t.Errorf("%s: node %d, %s: certain holds %d spans, the reference %d", s.key, root, what, len(got), len(want))
					}
				}
				check(fo.Root, statement, "statements")
				check(fo.Root, subStatement, "sub statements")
				for n := range fo.Nodes {
					if n != 0 && subStatement(int32(n)) {
						check(int32(n), statement, "statements")
					}
				}
			}
		}()
	}
	for _, s := range sources {
		next <- s
	}
	close(next)
	wg.Wait()
	if several.Load() == 0 || held.Load() == 0 {
		t.Fatalf("%d forests with several readings, %d spans held: the check compared nothing", several.Load(), held.Load())
	}
	t.Logf("%d sources, %d forests, %d with several readings, %d questions, %d spans", len(sources), forests.Load(), several.Load(), asked.Load(), held.Load())
}

// selfDeriving are the symbols of tab that derive themselves alone, by rules whose other symbols can all be empty. A
// forest under such a symbol may hold a node inside itself, which certain does not read.
func selfDeriving(tab *grammar.Tables) []string {
	empty := map[int]bool{}
	allEmpty := func(rhs []int) bool { return !slices.ContainsFunc(rhs, func(s int) bool { return !empty[s] }) }
	for n := -1; n != len(empty); {
		n = len(empty)
		for _, r := range tab.Rules {
			if allEmpty(r.RHS) {
				empty[r.LHS] = true
			}
		}
	}
	alone := map[int][]int{}
	for _, r := range tab.Rules {
		for i, s := range r.RHS {
			if allEmpty(r.RHS[:i]) && allEmpty(r.RHS[i+1:]) {
				alone[r.LHS] = append(alone[r.LHS], s)
			}
		}
	}
	var out []string
	for sym := range tab.Symbols {
		seen := map[int]bool{}
		for work := slices.Clone(alone[sym]); len(work) > 0; {
			s := work[len(work)-1]
			work = work[:len(work)-1]
			if !seen[s] {
				seen[s] = true
				work = append(work, alone[s]...)
			}
		}
		if seen[sym] {
			out = append(out, tab.Symbols[sym].Name)
		}
	}
	return out
}

// TestCertainGrammarHasNoCycle: no symbol of the grammar derives itself, so no forest holds a node inside itself, as
// certain relies on. A grammar where two do, through a symbol that can be empty, is caught.
func TestCertainGrammarHasNoCycle(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if got := selfDeriving(tab); len(got) > 0 {
		t.Errorf("%v derive themselves: certain may answer wrongly on a forest with a cycle", got)
	}
	// a ::= b none | 'x'; b ::= a; none ::=
	cyclic := &grammar.Tables{
		Symbols: []grammar.TableSymbol{{Name: "a"}, {Name: "b"}, {Name: "none"}, {Name: "x"}},
		Rules:   []grammar.BNFRule{{LHS: 0, RHS: []int{1, 2}}, {LHS: 0, RHS: []int{3}}, {LHS: 1, RHS: []int{0}}, {LHS: 2}},
	}
	if got := selfDeriving(cyclic); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("a cyclic grammar: %v derive themselves, want a and b", got)
	}
}
