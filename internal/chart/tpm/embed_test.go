// ABOUTME: Tests the .tpm grammar embedded at build (M1a amendment §2.3): it equals a fresh build, checked in make test.
// ABOUTME: Start-up loads it and builds nothing from either grammar; a truncated or corrupt file fails loudly.

package tpm

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
)

// embeddedTPM is the two embedded .tpm files, tables and judged, or the test fails.
func embeddedTPM(t *testing.T) (tables, judged []byte) {
	t.Helper()
	tables, err := grammar.Embedded(grammar.EmbeddedTPMTablesFile)
	if err != nil {
		t.Fatal(err)
	}
	judged, err = grammar.Embedded(grammar.EmbeddedTPMJudgedFile)
	if err != nil {
		t.Fatal(err)
	}
	return tables, judged
}

// TestEmbeddedTPMGrammarMatchBuild: the embedded .tpm grammar loads as a fresh build with the committed derivation:
// its tables and its judged recognizer's derivation, the judgement and precedence among it, written again by this
// process, are the fresh build's bytes (gob numbers a type in the order a process first writes it); its grammar is
// the fresh build's, classes keyed by name (R16); and it reads a .tpm file's facts as the fresh build does. It is not
// skipped under -short, so make test holds it to the build (amendment §2.3).
func TestEmbeddedTPMGrammarMatchBuild(t *testing.T) {
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := buildWith(d)
	if err != nil {
		t.Fatal(err)
	}
	tables, judged := embeddedTPM(t)
	loaded, err := load(tables, judged)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		name   string
		encode func(*tpmGrammar) ([]byte, error)
	}{
		{grammar.EmbeddedTPMTablesFile, func(g *tpmGrammar) ([]byte, error) { return grammar.EncodeTables(g.tab) }},
		{grammar.EmbeddedTPMJudgedFile, func(g *tpmGrammar) ([]byte, error) { return recognize.EncodeJudged(g.rec) }},
	} {
		want, err := f.encode(fresh)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := f.encode(loaded); err != nil || !bytes.Equal(got, want) {
			t.Errorf("the embedded %s differs from a fresh build's (%v): run make chart-tables and commit what it writes", f.name, err)
		}
	}
	if !reflect.DeepEqual(loaded.g, fresh.g) || loaded.perly != fresh.perly {
		t.Error("the loaded .tpm grammar's rules, classes or levels differ from the fresh build's")
	}
	src, err := os.ReadFile("../../parse/declarations/Carp.tpm")
	if err != nil {
		t.Fatal(err)
	}
	a, errA := fresh.readFacts(src)
	b, errB := loaded.readFacts(src)
	if errA != nil || errB != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("Carp.tpm reads otherwise with the loaded grammar (%v) than with the fresh build (%v)", errB, errA)
	}
}

// counts is the build hooks' counts: BuildTables, NewPrecedence, the generator deriving from CORE.tpm, and Generate.
func counts() [4]int64 {
	return [4]int64{grammar.BuildTablesCalls(), prectab.NewPrecedenceCalls(), grammar.GeneratorCalls(), grammar.GenerateCalls()}
}

// TestTPMStartupComputesNothingFromGrammar: the .tpm reader's start-up, what built runs once per process, loads the
// embedded tables and derivation and the committed derivation, and reads a file, with no call to BuildTables,
// prectab.NewPrecedence, the generator deriving from CORE.tpm or Generate, counted through their test hooks (§2.2
// row 3; amendment §2.3).
func TestTPMStartupComputesNothingFromGrammar(t *testing.T) {
	before := counts()
	g, err := startup()
	if err != nil {
		t.Fatal(err)
	}
	f, err := g.readFacts([]byte("package Foo;\nsub bar :export_ok () Str;\n"))
	if err != nil || len(f.Errors) > 0 || f.Packages["Foo"] == nil {
		t.Fatalf("the loaded grammar does not read a declaration: %v %v", err, f)
	}
	if after := counts(); after != before {
		t.Errorf("start-up built from a grammar: BuildTables, NewPrecedence, the generator and Generate called %v times", [4]int64{after[0] - before[0], after[1] - before[1], after[2] - before[2], after[3] - before[3]})
	}
}

// TestEmbeddedTPMLoadRejectsCorruptData: an embedded .tpm file that is empty, truncated or has one byte changed fails
// its load with an error naming it, and nothing is built in its place: no BuildTables, NewPrecedence, generator or
// Generate call (§2.2, "Recovery").
func TestEmbeddedTPMLoadRejectsCorruptData(t *testing.T) {
	tables, judged := embeddedTPM(t)
	flip := func(b []byte) []byte { c := bytes.Clone(b); c[len(c)/2] ^= 1; return c }
	before := counts()
	for _, c := range []struct {
		name           string
		tables, judged []byte
	}{
		{grammar.EmbeddedTPMTablesFile, nil, judged},
		{grammar.EmbeddedTPMTablesFile, tables[:len(tables)/2], judged},
		{grammar.EmbeddedTPMTablesFile, flip(tables), judged},
		{grammar.EmbeddedTPMJudgedFile, tables, nil},
		{grammar.EmbeddedTPMJudgedFile, tables, judged[:len(judged)-1]},
		{grammar.EmbeddedTPMJudgedFile, tables, flip(judged)},
	} {
		g, err := load(c.tables, c.judged)
		if err == nil || g != nil {
			t.Errorf("a bad %s loaded", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.name) || !strings.Contains(err.Error(), "truncated or corrupt") {
			t.Errorf("a bad %s fails without naming it as truncated or corrupt: %v", c.name, err)
		}
	}
	if after := counts(); after != before {
		t.Errorf("a failed load built from a grammar: %v calls before, %v after", before, after)
	}
	if g, err := load(tables, judged); err != nil || g == nil {
		t.Errorf("the embedded files themselves do not load: %v", err)
	}
}
