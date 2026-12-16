// ABOUTME: TestLookaheadUnionAtForkSafe's claim over the census's own forks: every T1 file with a branch point, branched.
// ABOUTME: An external test package, since chart's BranchLattice builds the lattices and chart imports forest.

package forest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestLookaheadUnionAtCorpusForksSafe: at every fork BranchLattice builds over a T1 file with a branch point (the
// census's points/t1.txt, the lattices TestSet1626UnreachedOnBranchingLattices observes), no item completing there
// has a rule whose reduce verdict differs between two of the lookahead union's terminals (H4).
func TestLookaheadUnionAtCorpusForksSafe(t *testing.T) {
	tab, p := forest.FeasibilityTables(t)
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t1 = "../../../testdata/perlonjava/unit"
	}
	b, err := os.ReadFile("../testdata/branching/points/t1.txt")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if name, _, _ := strings.Cut(l, "\t"); !strings.HasPrefix(l, "#") && !slices.Contains(files, name) {
			files = append(files, name)
		}
	}
	r, total := recognize.New(tab, recognize.Options{}), 0
	for _, name := range files {
		src, err := os.ReadFile(filepath.Join(t1, name))
		if err != nil {
			t.Fatal(err)
		}
		f := chart.CensusFile(name, src)
		_, br := chart.BranchLattice(tab, lex.Linear, f.Source, f)
		c, err := recognize.Recognize(r, br)
		if err != nil {
			t.Fatalf("T1/%s: %v", name, err)
		}
		forks, _, differ := forest.ForkVerdicts(tab, p, br, c)
		total += forks
		for _, d := range differ {
			t.Errorf("T1/%s: at a fork, %s get different verdicts", name, d)
		}
	}
	t.Logf("T1 point files: %d forks: %d", len(files), total)
	if len(files) == 0 || total == 0 {
		t.Errorf("judged nothing: %d files, %d forks", len(files), total)
	}
}
