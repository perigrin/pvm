// ABOUTME: Checks M1a's opening records under testdata/m1a/ are complete: the RD-scope bar measured at the base
// ABOUTME: 100d59c8 (oracle-grade lines for chart and rd on all three corpora), the linear-stream floor and the G7 module record.

package chart

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestM1aRecords fails while either record is missing a line M1a's later issues read.
func TestM1aRecords(t *testing.T) {
	dir := filepath.Join("testdata", "m1a")

	bar, err := os.ReadFile(filepath.Join(dir, "bar-rdscope.txt"))
	if err != nil {
		t.Fatalf("bar record: %v", err)
	}
	header := false
	seen := map[string]bool{}
	for _, line := range strings.Split(string(bar), "\n") {
		if strings.HasPrefix(line, "#") && strings.Contains(line, "100d59c8") {
			header = true
		}
		f := strings.Fields(line)
		if len(f) == 11 && f[0] == "oracle-grade:" && f[3] == "exact" && f[5] == "wider" && f[7] == "wrong" && f[9] == "no-answer" {
			seen[f[1]+" "+f[2]] = true
		}
	}
	if !header {
		t.Errorf("bar-rdscope.txt: no # header naming the base 100d59c8")
	}
	for _, s := range []string{"chart", "rd"} {
		for _, c := range []string{"in-tree", "T1", "perl.git"} {
			if !seen[s+" "+c] {
				t.Errorf("bar-rdscope.txt: no oracle-grade line for %s %s", s, c)
			}
		}
	}

	// The floor chart-m1a-branching inherits: the linear-stream run with branching off, both scopes, the bar held.
	lin, err := os.ReadFile(filepath.Join(dir, "bar-linear.txt"))
	if err != nil {
		t.Fatalf("floor record: %v", err)
	}
	header, held := false, false
	seen = map[string]bool{}
	for _, line := range strings.Split(string(lin), "\n") {
		if strings.HasPrefix(line, "#") && strings.Contains(line, "linear stream") && strings.Contains(line, "branching off") &&
			regexp.MustCompile(`\b[0-9a-f]{8,40}\b`).MatchString(line) {
			header = true
		}
		if line == "oracle-grade: bar-lost 0" {
			held = true
		}
		f := strings.Fields(line)
		if len(f) == 11 && f[0] == "oracle-grade:" && f[3] == "exact" && f[5] == "wider" && f[7] == "wrong" && f[9] == "no-answer" {
			seen[f[1]+" "+f[2]] = true
		}
	}
	if !header {
		t.Errorf("bar-linear.txt: no # header naming a commit and saying linear stream, branching off")
	}
	if !held {
		t.Errorf("bar-linear.txt: no oracle-grade: bar-lost 0 line")
	}
	for _, s := range []string{"chart", "chart-rdscope"} {
		for _, c := range []string{"in-tree", "T1", "perl.git"} {
			if !seen[s+" "+c] {
				t.Errorf("bar-linear.txt: no oracle-grade line for %s %s", s, c)
			}
		}
	}

	g7, err := os.ReadFile(filepath.Join(dir, "g7-module.txt"))
	if err != nil {
		t.Fatalf("G7 record: %v", err)
	}
	got := map[string]string{}
	for _, line := range strings.Split(string(g7), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, "#") {
			got[k] = strings.TrimSpace(v)
		}
	}
	for _, k := range []string{"rule", "module", "chalk-commit", "perl-lib", "machine", "command"} {
		if got[k] == "" {
			t.Errorf("g7-module.txt: %s: missing or empty", k)
		}
	}
}
