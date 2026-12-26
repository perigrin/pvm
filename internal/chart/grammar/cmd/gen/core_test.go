// ABOUTME: Tests that make chart-tables writes nothing and exits non-zero on a CORE.tpm the committed derivation cannot read.
// ABOUTME: And, its pair, that the shipped CORE.tpm writes the committed derivation and tables and exits 0 (R23).

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
)

const corePath = "../../../../parse/declarations/CORE.tpm"

// TestChartTablesRefusesUnreadableCORE: a CORE.tpm holding a statement the .tpm grammar reads no declaration in, so
// the committed derivation cannot read it, makes generate exit non-zero, say so, and leave the directory as it was;
// the shipped CORE.tpm writes the committed derivation and the committed tables and exits 0.
func TestChartTablesRefusesUnreadableCORE(t *testing.T) {
	core, err := os.ReadFile(corePath)
	if err != nil {
		t.Fatal(err)
	}
	declarations := os.DirFS(filepath.Dir(corePath))
	dir, stderr := t.TempDir(), &bytes.Buffer{}
	if code := generate(core, declarations, dir, stderr); code != 0 {
		t.Fatalf("the shipped CORE.tpm exits %d: %s", code, stderr)
	}
	for _, name := range []string{grammar.DerivationFile, "tokens.txt", "rules.txt", grammar.EmbeddedTPMFactsFile} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tables", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s from the shipped CORE.tpm differs from the committed one", name)
		}
	}

	before := snapshot(t, dir)
	stderr.Reset()
	unreadable := append(append([]byte{}, core...), "\nuse strict;\n"...)
	if code := generate(unreadable, declarations, dir, stderr); code == 0 {
		t.Error("a CORE.tpm the committed derivation cannot read exits 0")
	}
	if !strings.Contains(stderr.String(), "CORE.tpm cannot be read") {
		t.Errorf("stderr does not say CORE.tpm cannot be read: %q", stderr)
	}
	if after := snapshot(t, dir); after != before {
		t.Error("an unreadable CORE.tpm changed the directory")
	}
}

// snapshot is every file in dir, by name and content.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(e.Name() + "\n" + string(data) + "\n")
	}
	return b.String()
}
