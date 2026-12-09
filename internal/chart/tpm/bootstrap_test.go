// ABOUTME: Tests that the .tpm reader takes perly's classes and precedence from the committed derivation (M1a amendment §2.2).
// ABOUTME: And that reading a .tpm file, CORE.tpm included, never calls the generator that derives them from CORE.tpm.

package tpm

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
)

// TestTPMReadsCommittedDerivation: the .tpm grammar's perly classes, levels, rule precedences and refused rules are the
// committed derivation's, and a derivation that differs in its levels reads a default otherwise.
func TestTPMReadsCommittedDerivation(t *testing.T) {
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	g, err := built()
	if err != nil {
		t.Fatal(err)
	}
	want, _, err := d.Grammar()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.g.Levels, want.Levels) {
		t.Error("the .tpm grammar's levels are not the committed derivation's")
	}
	if !reflect.DeepEqual(g.g.Refused, want.Refused) {
		t.Error("the .tpm grammar's refused rules are not the committed derivation's")
	}
	if !reflect.DeepEqual(g.g.Classes[:len(want.Classes)], want.Classes) {
		t.Error("the .tpm grammar's perly classes are not the committed derivation's")
	}
	for r := range g.perly {
		if g.g.G1[r].Prec != want.G1[r].Prec {
			t.Errorf("rule %d carries %%prec %q, the derivation %q", r, g.g.G1[r].Prec, want.G1[r].Prec)
		}
	}
	// The derivation is what the reader reads: one with ! and || swapped groups `!$a || $b` under !, which a \$ slot
	// refuses, where the committed one groups it under || and reads.
	src := []byte("sub f (Scalar \\$x = !$a || $b) Any;\n")
	if f, err := ReadFacts(src); err != nil || len(f.Errors) > 0 {
		t.Fatalf("with the committed derivation: %v %v", err, f.Errors)
	}
	swapped := *d
	swapped.Levels = slices.Clone(d.Levels)
	var bang, oror int
	for i, l := range swapped.Levels {
		if slices.Contains(l.Tokens, "PERLY_EXCLAMATION_MARK") {
			bang = i
		}
		if slices.Contains(l.Tokens, "OROR") {
			oror = i
		}
	}
	swapped.Levels[bang], swapped.Levels[oror] = swapped.Levels[oror], swapped.Levels[bang]
	f, err := ReadFactsWith(src, &swapped)
	if err == nil && len(f.Errors) == 0 {
		t.Error("a derivation placing ! below || read `!$a || $b` as the committed one does: the reader did not take it")
	}
}

// TestTPMReadNeverCallsCOREGenerator: building the .tpm grammar and reading CORE.tpm with it calls the generator that
// derives perly's classes and precedence from CORE.tpm no times (§2.2; anti-goal 2), counted through its test hook,
// which counts a call made on purpose.
func TestTPMReadNeverCallsCOREGenerator(t *testing.T) {
	core, err := os.ReadFile("../../parse/declarations/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	d, err := grammar.CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	before := grammar.GeneratorCalls()
	if _, err := ReadFacts(core); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFactsWith(core, d)
	if err != nil {
		t.Fatal(err)
	}
	if n := grammar.GeneratorCalls() - before; n != 0 {
		t.Errorf("reading CORE.tpm called the generator %d times", n)
	}
	if _, err := COREGenerator(f.Packages["CORE"]); err != nil {
		t.Fatal(err)
	}
	if grammar.GeneratorCalls() == before {
		t.Error("calling the generator was not counted: the hook counts nothing")
	}
}
