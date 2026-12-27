// ABOUTME: Checks the G7 module record under testdata/m1a/ is complete, which offline/g7.sh and offline/census read.
// ABOUTME: Each field the readers take is present and not empty.

package chart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestM1aRecords fails while the record is missing a line its readers take.
func TestM1aRecords(t *testing.T) {
	g7, err := os.ReadFile(filepath.Join("testdata", "m1a", "g7-module.txt"))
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
