// ABOUTME: Tests Parse with the branching option: a lattice lexed on demand, whose nodes each sit at their own byte.
// ABOUTME: Two readings whose statements end at different bytes end them on different forest nodes.

package forest

import (
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestBranchNodesOwnTheirEndByte: `$x = Foo::foo / 25 ; # /;` with the branching option on is read as a match, whose
// statement ends at its `;` at byte 25, and as a division, whose `;` ends at byte 20 before the comment. Each lattice
// node is the end of every token that enters it, so the two statements end on two forest nodes, at 20 and at 25, and
// the statement after them starts at each.
func TestBranchNodesOwnTheirEndByte(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = Foo::foo / 25 ; # /;\n1;\n"
	f, ref := ParseWithOptions(tab, recognize.New(tab, recognize.Options{}), []byte(src), Scope{}, Options{Branching: true})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	if f.Joins == nil {
		t.Fatalf("%q: the lattice did not branch", src)
	}
	at := map[int32]int32{0: 0} // each lattice node's byte, from the edges that enter it
	for k, j := range f.Joins {
		if b, ok := at[j[1]]; ok && b != f.Spans[k].End {
			t.Errorf("node %d is the end of tokens ending at %d and at %d", j[1], b, f.Spans[k].End)
		}
		at[j[1]] = f.Spans[k].End
	}
	stmt := int32(slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == "fullstmt" }))
	ends := map[int32]int32{} // a first statement's forest node, by the byte it ends at
	for n, nd := range f.Nodes {
		if nd.Sym == stmt && nd.From == 0 {
			if m, ok := ends[at[nd.To]]; ok {
				t.Errorf("statements ending at byte %d on nodes %d and %d", at[nd.To], m, n)
			}
			ends[at[nd.To]] = int32(n)
		}
	}
	if len(ends) != 2 || ends[20] == 0 || ends[25] == 0 {
		t.Errorf("the first statement's nodes end at %v, want one at byte 20 and one at 25", ends)
	}
}
