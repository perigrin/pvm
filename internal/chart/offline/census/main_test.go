// ABOUTME: Tests for the branch-point census tool: where perl 5.42.0 is asked
// ABOUTME: the declaration in force at a point.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
)

// TestProbeAfterPackageBlockAsksMain pins the probe for a point after
// `package X { }` at the start of the point's own statement, in main: probed
// inside the block, perl would look up X::foo and report foo undeclared.
func TestProbeAfterPackageBlockAsksMain(t *testing.T) {
	perl := "/opt/perl-5.42.0/bin/perl"
	if _, err := os.Stat(perl); err != nil {
		t.Skipf("perl 5.42.0 is not at %s", perl)
	}
	src := "BEGIN { *foo = sub {} }\npackage X { 1 }\nfoo <<'end', 1;\nx\nend\n"
	f := chart.CensusFile("t.pl", []byte(src))
	at := strings.Index(src, "foo <<")
	var points []chart.BranchPoint
	for _, p := range f.Points {
		if p.Byte == at {
			points = append(points, p)
		}
	}
	if len(points) != 1 {
		t.Fatalf("%d points at byte %d, want one whose statement starts there", len(points), at)
	}
	if points[0].Stmt != at {
		t.Fatalf("the point at byte %d has its statement at %d, want %d", at, points[0].Stmt, at)
	}
	dir := t.TempDir()
	file, log := filepath.Join(dir, "t.pl"), filepath.Join(dir, "probe")
	if err := os.WriteFile(file, probed([]byte(src), points), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(perl, "-c", file)
	cmd.Env = []string{"PVM_CENSUS_PROBE=" + log}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("perl -c: %v\n%s", err, out)
	}
	got, _ := os.ReadFile(log)
	if want := strconv.Itoa(at) + " 1 - 1\n"; string(got) != want {
		t.Errorf("probe reported %q, want %q", got, want)
	}
}
