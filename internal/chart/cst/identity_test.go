// ABOUTME: Tests SPPF identity: unique in a forest, kept by a node an edit leaves alone even where its bytes shift,
// ABOUTME: and fresh for a node the edit touches.

package cst

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
)

const three = "my $a = 1;\nmy $b = 2;\nmy $c = 3;\n"

// edited is s, a view of src, edited by replacing the first old in src with repl: the new source and its view.
func edited(t *testing.T, s *SPPF, src, old, repl string) (string, *SPPF) {
	t.Helper()
	at := strings.Index(src, old)
	out := src[:at] + repl + src[at+len(old):]
	f, ref := forest.Parse(s.tab, []byte(out), forest.Scope{})
	if f == nil {
		t.Fatalf("%q refused: %+v", out, ref)
	}
	return out, s.Edited(f, Edit{Start: at, OldEnd: at + len(old), NewEnd: at + len(repl)})
}

// byID is each of s's nodes by its identity, and the source text it spans.
func byID(s *SPPF, src string) map[ID]string {
	out := map[ID]string{}
	for _, n := range nodes(s) {
		sp := n.Span()
		out[n.ID()] = n.Symbol() + " " + src[sp.Start:sp.End]
	}
	return out
}

// kept checks that every node of old wholly outside bytes lo to hi has a node of the edited view with its identity,
// symbol and text, and is how many there were.
func kept(t *testing.T, old *SPPF, src string, now *SPPF, out string, lo, hi int) int {
	t.Helper()
	after, c := byID(now, out), 0
	for _, n := range nodes(old) {
		sp := n.Span()
		if sp.End >= lo && sp.Start <= hi {
			continue
		}
		c++
		want := n.Symbol() + " " + src[sp.Start:sp.End]
		if got, ok := after[n.ID()]; !ok || got != want {
			t.Errorf("%s at %d..%d (%v) is %q after the edit, want %q", n.Symbol(), sp.Start, sp.End, n.ID(), got, want)
		}
	}
	return c
}

// TestNodeIdentitySurvivesEdit: an edit of the same length leaves every node outside it with its identity.
func TestNodeIdentitySurvivesEdit(t *testing.T) {
	s := view(t, three)
	out, now := edited(t, s, three, "2", "5")
	at := strings.Index(three, "2")
	if c := kept(t, s, three, now, out, at, at+1); c < 10 {
		t.Errorf("%d nodes lie outside the edit, want both other statements'", c)
	}
}

// TestNodeIdentitySurvivesShift: an edit that lengthens the source leaves a node after it with its identity, though
// its span has shifted.
func TestNodeIdentitySurvivesShift(t *testing.T) {
	s := view(t, three)
	out, now := edited(t, s, three, "2", "2000")
	at := strings.Index(three, "2")
	kept(t, s, three, now, out, at, at+1)
	for _, n := range nodes(now) {
		if sp := n.Span(); out[sp.Start:sp.End] == "$c" {
			if id := n.ID(); id.Gen != 0 || int(id.Start) != strings.Index(three, "$c") || sp.Start != strings.Index(out, "$c") {
				t.Errorf("$c spans %d..%d with identity %+v, want its old bytes %d in generation 0", sp.Start, sp.End, id, strings.Index(three, "$c"))
			}
			return
		}
	}
	t.Fatal("no node spans $c after the edit")
}

// TestNodeIdentityChangedNodeIsNew: a node the edit touches, the token it changed and every node holding it, takes an
// identity no node had before the edit, and the old token's is no node's after. The ; after the edit is untouched.
func TestNodeIdentityChangedNodeIsNew(t *testing.T) {
	s := view(t, three)
	before := byID(s, three)
	out, now := edited(t, s, three, "2", "25")
	after := byID(now, out)
	lo, hi := strings.Index(out, "25"), strings.Index(out, "25")+2
	touched := 0
	for _, n := range nodes(now) {
		if sp := n.Span(); sp.End > lo && sp.Start < hi {
			touched++
			if got, ok := before[n.ID()]; ok {
				t.Errorf("%s at %d..%d keeps %v, the identity of %q before the edit", n.Symbol(), sp.Start, sp.End, n.ID(), got)
			}
			if n.ID().Gen != 1 {
				t.Errorf("%s at %d..%d has identity %v, want generation 1", n.Symbol(), sp.Start, sp.End, n.ID())
			}
		}
	}
	if touched < 3 {
		t.Errorf("%d nodes touch the edit, want the token, its statement and the file", touched)
	}
	for id, text := range before {
		if strings.HasSuffix(text, " 2") {
			if _, ok := after[id]; ok {
				t.Errorf("the old token %q's identity %v survives its change", text, id)
			}
		}
	}
}

// TestNodeIdentityUniqueInForest: no two nodes of one view share an identity, in generation 0 and after edits that
// insert, delete and replace, and in every T1_CORPUS file the chart accepts.
func TestNodeIdentityUniqueInForest(t *testing.T) {
	check := func(s *SPPF, src string) {
		t.Helper()
		seen := map[ID]SPPFNode{}
		for _, n := range nodes(s) {
			if m, ok := seen[n.ID()]; ok {
				t.Errorf("%q: %s (node %d) and %s (node %d) share %v", src, n.Symbol(), n.n, m.Symbol(), m.n, n.ID())
			}
			seen[n.ID()] = n
		}
	}
	for _, src := range sources {
		check(view(t, src), src)
	}
	s, src := view(t, three), three
	for _, e := range [][2]string{{"2", "2000"}, {";\nmy $c", "; my $d = {};\nmy $c"}, {"my $a = 1;\n", ""}, {"{}", "{ 1 }"}} {
		src, s = edited(t, s, src, e[0], e[1])
		check(s, src)
	}
	if len(s.edits) != 4 {
		t.Fatalf("the view is %d edits on, want 4", len(s.edits))
	}
	eachCorpusView(t, check)
}

// eachCorpusView calls read with the SPPF of every T1_CORPUS file the chart accepts, and its path; it fails the test
// where the chart accepts none, and logs that nothing is read where T1_CORPUS is unset.
func eachCorpusView(t *testing.T, read func(s *SPPF, path string)) {
	t.Helper()
	corpus := os.Getenv("T1_CORPUS")
	if corpus == "" {
		t.Log("T1_CORPUS is unset, so no corpus file is checked")
		return
	}
	files, err := filepath.Glob(filepath.Join(corpus, "*.t"))
	if err != nil || len(files) == 0 {
		t.Fatalf("T1_CORPUS %s holds no .t file: %v", corpus, err)
	}
	tab := view(t, "").tab
	parsed := 0
	for _, p := range files {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if f, _ := forest.Parse(tab, src, forest.Scope{}); f != nil {
			parsed++
			read(NewSPPF(perly(t), tab, f), p)
		}
	}
	if parsed == 0 {
		t.Fatal("the chart accepts no corpus file")
	}
}
