// ABOUTME: Plain mode with the branching option on: a file with no candidate word is lexed by the plain lexer alone.
// ABOUTME: It counts Chart's on-demand lexes, so a Chart that skips the pre-check and lexes every file on demand fails.

package lex

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/lexer"
)

// TestChartPlainModeNeverLexesOnDemand: with the option on, a file with no word a declaration could read otherwise,
// G7's module among them, gets Lex's linear lattice and is never lexed on demand; one with such a word is.
func TestChartPlainModeNeverLexesOnDemand(t *testing.T) {
	tt, _ := committed(t)
	chalk := os.Getenv("CHALK_DIR")
	if chalk == "" {
		chalk = "/home/user/perigrin/chalk"
	}
	g7, err := os.ReadFile(filepath.Join(chalk, "lib/Chalk/IR/Node/Negate.pm")) // testdata/m1a/g7-module.txt
	switch {
	case err != nil && os.Getenv("T1_CORPUS") != "":
		t.Fatal(err) // with the corpora configured, chalk is expected too
	case err != nil:
		t.Logf("G7's module is not checked: %v", err) // CI has no chalk checkout; the literals still run
	}
	runs := 0
	defer func(f func(*lexer.Cursor) *lexer.Lattice) { onDemand = f }(onDemand)
	onDemand = func(c *lexer.Cursor) *lexer.Lattice { runs++; return c.OnDemand() }
	type plainCase struct {
		name  string
		src   []byte
		lexed bool
	}
	cases := []plainCase{
		{"plain", []byte("my $x = 1;\nprint $x + 2;\n"), false},
		{"a candidate", []byte("foo /1/;\n1;\n"), true},
	}
	if g7 != nil {
		cases = append(cases, plainCase{"G7's module", g7, false})
	}
	for _, c := range cases {
		runs = 0
		l, raw, paths := Chart(c.src, false, tt, Options{Branching: true})
		if got := runs > 0; got != c.lexed {
			t.Errorf("%s: lexed on demand %v, want %v", c.name, got, c.lexed)
		}
		if c.lexed {
			continue
		}
		s, _ := Lex(c.src, tt)
		if len(paths) != 1 || !slices.Equal(raw, s.Raw) || !slices.Equal(l.Edges, Linear(s).Edges) {
			t.Errorf("%s: %d paths; its lattice is not Lex's linear one", c.name, len(paths))
		}
	}
}
