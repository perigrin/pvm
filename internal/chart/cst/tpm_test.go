// ABOUTME: Tests the SPPF view over a .tpm file's forest, on the .tpm grammar's tables: perly's rules keep their
// ABOUTME: perly.y lines, so its two rules of one text read apart, and the rules .tpm adds are named by their text.

package cst

import (
	"slices"
	"strconv"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
)

// TestSPPFTPMReadingsNoDuplicates: over a .tpm forest whose term reads both of perly's term ::= term ARROW CAST_STAR
// rules over the same children, no node repeats a rule over the same children, and no two of the .tpm tables' rules
// share a name.
func TestSPPFTPMReadingsNoDuplicates(t *testing.T) {
	g, tab, err := tpm.Grammar()
	if err != nil {
		t.Fatal(err)
	}
	f, err := tpm.Read([]byte("sub f (Num $x = $y->$*) Num;\n"))
	if err != nil {
		t.Fatal(err)
	}
	s := NewSPPF(g, tab, f.Forest)
	names := map[string]bool{}
	for _, name := range s.rules {
		if names[name] {
			t.Errorf("two of the .tpm tables' rules are named %q", name)
		}
		names[name] = true
	}
	casts := 0
	for _, n := range nodes(s) {
		seen := map[string]bool{}
		for r := range n.Readings() {
			if x, _ := n.reading(r); slices.Index(s.tab.Rules[s.f.Alts[x].Rule].RHS, symbolID(s, "CAST_STAR")) >= 0 {
				casts++
			}
			key := n.Rule(r)
			for i := range n.Children(r) {
				key += "\x00" + strconv.Itoa(int(n.Child(r, i).n))
			}
			if seen[key] {
				t.Errorf("%s has reading %q twice over the same children", n.Symbol(), n.Rule(r))
			}
			seen[key] = true
		}
	}
	if casts < 2 {
		t.Fatalf("%d readings end in CAST_STAR, want both of perly's rules", casts)
	}
}

// symbolID is the id of s's symbol named name, -1 for none.
func symbolID(s *SPPF, name string) int {
	for id, sym := range s.tab.Symbols {
		if sym.Name == name {
			return id
		}
	}
	return -1
}

// TestNewSPPFRefusesForeignTables: a view whose tables are not its grammar's, rule for rule, panics rather than name
// rules by a guess: perly's grammar over the .tpm tables, which have more rules, and the .tpm grammar over perly's.
func TestNewSPPFRefusesForeignTables(t *testing.T) {
	g, tab, err := tpm.Grammar()
	if err != nil {
		t.Fatal(err)
	}
	f, err := tpm.Read([]byte("sub f () Num;\n"))
	if err != nil {
		t.Fatal(err)
	}
	other := view(t, "1;")
	for name, build := range map[string]func(){
		"perly's grammar over the .tpm tables": func() { namesOf(perly(t), tab) },
		"the .tpm grammar over perly's tables": func() { namesOf(g, other.tab) },
		"perly's grammar, misaligned, over its tables": func() {
			p := *perly(t)
			p.G1 = slices.Clone(p.G1)
			p.G1[1], p.G1[2] = p.G1[2], p.G1[1]
			namesOf(&p, other.tab)
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s names its rules without a panic", name)
				}
			}()
			build()
		}()
	}
	_ = NewSPPF(g, tab, f.Forest) // the .tpm grammar over its own tables names them
}
