// ABOUTME: Tests the bootstrap: the committed derivation is at a fixed point over CORE.tpm, and an unsettled edit fails it.
// ABOUTME: CORE.tpm is read through tpm, which the loader's own tests in derivation_test.go do not need.

package grammar_test

import (
	"bytes"
	"strings"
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

// TestCommittedDerivationFixedPointRefusesUnsettledEdit (R4): no shipped CORE.tpm default depends on a derived level,
// so the check passes trivially on the shipped file. A copy whose sub g defaults a `\$` parameter to `!$a || $b`, which
// reads as `||` over `!$a` while `!` is tighter than `||`, and an edit moving `!` below `||`, reads cleanly with the
// derivation of the unedited copy; the derivation it yields groups the default as `!` over `$a || $b`, which the `\$`
// slot refuses, so the edit has not settled. The check refuses it, naming `!`.
func TestCommittedDerivationFixedPointRefusesUnsettledEdit(t *testing.T) {
	src := coreSource(t) + "\nsub defaulting (Scalar \\$x = !$a || $b) Any;\n"
	d0, err := tpm.FixedPoint([]byte(src), committed(t), tpm.COREGenerator)
	if err != nil {
		t.Fatalf("the unedited copy: %v", err)
	}
	edited := src
	for _, e := range [][2]string{
		{"sub ! :prefix :tighter(=~)", "sub ! :prefix :looser(||) :tighter(..)"},
		{":tighter(!)", ":tighter(=~)"},
	} {
		if !strings.Contains(edited, e[0]) {
			t.Fatalf("CORE.tpm holds no %q to edit", e[0])
		}
		edited = strings.Replace(edited, e[0], e[1], 1)
	}
	_, err = tpm.FixedPoint([]byte(edited), d0, tpm.COREGenerator)
	if err == nil || !strings.Contains(err.Error(), "has not settled") || !strings.Contains(err.Error(), "!") {
		t.Fatalf("moving ! below ||: error %v, want one saying CORE.tpm has not settled and naming !", err)
	}
	t.Log(err)
}

func committed(t *testing.T) *grammar.Derivation {
	t.Helper()
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	return d
}
