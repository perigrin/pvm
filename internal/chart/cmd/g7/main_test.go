// ABOUTME: Tests cmd/g7: the branching= line it prints is read from the forest.Options it parses the module under.
// ABOUTME: Runs g7's body on a small module in a scratch directory, once with the decision on and once with it off.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
)

// TestG7ReportsBranchingOption: g7 prints branching=on where the options it parses under decide branch points, the
// default, and branching=off where they parse the plain lex linearly, so the G7 record reads the option, never a
// typed value.
func TestG7ReportsBranchingOption(t *testing.T) {
	dir := t.TempDir()
	module := filepath.Join(dir, "M.pm")
	if err := os.WriteFile(module, []byte("package M;\nsub f { 1 }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		opt  forest.Options
		want string
	}{
		{forest.Options{}, "branching=on"},
		{forest.Options{Linear: true}, "branching=off"},
	} {
		var out bytes.Buffer
		if err := run(&out, c.opt, []string{dir}, module); err != nil {
			t.Fatalf("%+v: %v", c.opt, err)
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if last := lines[len(lines)-1]; last != c.want {
			t.Errorf("%+v: last line %q, want %q", c.opt, last, c.want)
		}
	}
}
