// ABOUTME: Holds the chart column of internal/conformance/testdata/refusal-probe.txt to what forest.Parse does.
// ABOUTME: The probe's other columns, and that its codes are RD's, are internal/conformance's TestRefusalProbe*.

package chart

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestRefusalProbeChartVerdicts: each probe input gets the chart verdict the probe records, forest.Parse under an
// empty scope (no probe input has a use statement): "accepts", or "refuses <reason> at byte <n>".
func TestRefusalProbeChartVerdicts(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "conformance", "testdata", "refusal-probe.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(text), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			t.Fatalf("refusal-probe.txt: %d tab-separated fields, want 6: %q", len(f), line)
		}
		if f[1] == "-" {
			continue
		}
		src, err := strconv.Unquote(f[1])
		if err != nil {
			t.Fatalf("%s: input %s: %v", f[0], f[1], err)
		}
		n++
		got := "accepts"
		if _, ref := forest.Parse(tab, []byte(src), forest.Scope{}); ref.Reason != "" {
			got = fmt.Sprintf("refuses %s at byte %d", ref.Reason, ref.Byte)
		}
		if got != f[3] {
			t.Errorf("%s %q: the chart %s, the probe records %q", f[0], src, got, f[3])
		}
	}
	if n == 0 {
		t.Error("the probe has no input to run")
	}
}

// TestChartAcceptsStarAfterBarewordAsPerl: forest.Parse gives a * after a bareword, before a string or a variable, the
// verdict perl 5.42.0's -c gives (issue 01a27f4d-6c8f). With A undeclared -MO=Deparse reads each as a product; after
// `sub A {}` A takes a term, so `*"` and `*'` are globs and the quote after x is left open.
func TestChartAcceptsStarAfterBarewordAsPerl(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		src     string
		accepts bool
	}{
		{`A*"x";`, true},            // 'A' * 'x';
		{`A*'x';`, true},            // 'A' * 'x';
		{`A* "x";`, true},           // 'A' * 'x';
		{`A*$x;`, true},             // 'A' * $x;
		{`A*@x;`, true},             // 'A' * @x;
		{`sub A {} A*"x";`, false},  // Can't find string terminator '"' anywhere before EOF
		{`sub A {} A*'x';`, false},  // Can't find string terminator "'" anywhere before EOF
		{`sub A {} A* "x";`, false}, // Can't find string terminator '"' anywhere before EOF
		{`sub A {} A*$x;`, true},    // A *$x;
		{`sub A {} A*@x;`, false},   // syntax error, near "x;"
	} {
		_, ref := forest.Parse(tab, []byte(c.src+"\n"), forest.Scope{})
		if got := ref.Reason == ""; got != c.accepts {
			t.Errorf("%q: accepts %v (refusal %q at byte %d); perl accepts %v", c.src, got, ref.Reason, ref.Byte, c.accepts)
		}
	}
}
