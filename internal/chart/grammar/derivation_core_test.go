// ABOUTME: Tests the bootstrap: the committed derivation is at a fixed point over CORE.tpm, and an unsettled edit fails it.
// ABOUTME: CORE.tpm is read through tpm, which the loader's own tests in derivation_test.go do not need.

package grammar_test

import (
	"bytes"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/tpm"
)

// TestCommittedDerivationFixedPoint: reading CORE.tpm with the committed derivation and deriving as make chart-tables
// does yields the committed derivation, so reading CORE.tpm with what was just written yields the same facts (R17).
// It runs under -short too: make test cannot pass without it.
func TestCommittedDerivationFixedPoint(t *testing.T) {
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpm.FixedPoint([]byte(coreSource(t)), d, tpm.TablesGenerator)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Text(), d.Text()) {
		t.Error("CORE.tpm derives another derivation than the committed one: run make chart-tables and commit what it writes")
	}
}

func committed(t *testing.T) *grammar.Derivation {
	t.Helper()
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	return d
}
