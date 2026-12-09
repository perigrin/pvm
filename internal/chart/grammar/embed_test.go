// ABOUTME: Tests the embedded tables' drift check: what is embedded equals a fresh Generate, byte for byte, in make test.
// ABOUTME: And that the tables loaded from it are the fresh build's, every file and the token table's dictionaries.

package grammar

import (
	"bytes"
	"reflect"
	"slices"
	"testing"
)

// TestEmbeddedTablesMatchBuild: the embedded tables load as a fresh Generate of the committed grammar: written again
// they are the fresh build's bytes, and every table file, FIRST and FOLLOW, and the token table are the fresh
// build's. The bytes are compared as this process writes both, since gob numbers a type in the order a process first
// writes it. It is not skipped under -short, so make test holds the embedded tables to the build (M1a §4.3, A7).
func TestEmbeddedTablesMatchBuild(t *testing.T) {
	g, ref, err := Committed()
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := Generate(g, ref)
	if err != nil {
		t.Fatal(err)
	}
	want, err := EncodeTables(fresh)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Embedded(EmbeddedTablesFile)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := DecodeTables(EmbeddedTablesFile, data)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := EncodeTables(loaded); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the embedded %s differs from a fresh build's (%v): run make chart-tables and commit what it writes", EmbeddedTablesFile, err)
	}
	for i, f := range fresh.Files() {
		if l := loaded.Files()[i]; l.Name != f.Name || !bytes.Equal(l.Data, f.Data) {
			t.Errorf("%s: the loaded tables' differs from the fresh build's", f.Name)
		}
	}
	equal := func(a, b [][]int) bool { return slices.EqualFunc(a, b, slices.Equal) }
	if !equal(loaded.First, fresh.First) || !equal(loaded.Follow, fresh.Follow) || loaded.EOF != fresh.EOF || !equal(loaded.TerminalSets, fresh.TerminalSets) {
		t.Error("the loaded tables' FIRST, FOLLOW, end of input or terminal sets differ from the fresh build's")
	}
	// The token table, its sets compared above as the terminal sets they are.
	a, b := *loaded.Tokens, *fresh.Tokens
	a.Sets, b.Sets = nil, nil
	if !reflect.DeepEqual(a, b) {
		t.Error("the loaded token table's dictionaries or layout differ from the fresh build's")
	}
}
