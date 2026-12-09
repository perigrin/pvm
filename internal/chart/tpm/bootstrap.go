// ABOUTME: The bootstrap of perly's classes and precedence (M1a amendment §2.2): CORE.tpm read with the committed derivation.
// ABOUTME: FixedPoint requires reading CORE.tpm with what it derives to yield the same facts, and names what has not settled.

package tpm

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
)

// Generator derives perly's classes and precedence from CORE.tpm's package as make chart-tables writes them.
type Generator func(core *Package) (*grammar.Derivation, error)

// COREGenerator is the generator that derives the classes and levels from CORE.tpm's operators and subs
// (grammar.DeriveFromCORE over GrammarLevels and GrammarBuiltins). Reading a .tpm file never calls it.
func COREGenerator(core *Package) (*grammar.Derivation, error) {
	levels, err := GrammarLevels(core)
	if err != nil {
		return nil, err
	}
	return grammar.DeriveFromCORE(levels, GrammarBuiltins(core))
}

// TablesGenerator is the generator make chart-tables derives with: perly.go's hand-kept lists, the source of the
// committed tables until they are generated from CORE.tpm (M1a amendment §2.2, row 1), which it reads nothing of.
func TablesGenerator(*Package) (*grammar.Derivation, error) { return grammar.HandKeptDerivation() }

// ReadFactsWith is ReadFacts over the .tpm grammar built with the derivation d in place of the committed one.
func ReadFactsWith(src []byte, d *grammar.Derivation) (*Facts, error) {
	g, err := buildWith(d)
	if err != nil {
		return nil, err
	}
	return g.readFacts(src)
}

// readCORE is CORE.tpm's facts read with d, refusing a file d's grammar cannot read cleanly: such an edit is staged in
// two commits, its new facts written first in terms the committed derivation reads (README, "The generated tables").
func readCORE(core []byte, d *grammar.Derivation, which string) (*Facts, error) {
	f, err := ReadFactsWith(core, d)
	if err == nil && len(f.Errors) > 0 {
		err = errors.Join(f.Errors...)
	}
	if err != nil {
		return nil, fmt.Errorf("CORE.tpm cannot be read with %s, so nothing is derived from it: %w", which, err)
	}
	if f.Packages["CORE"] == nil {
		return nil, fmt.Errorf("CORE.tpm read with %s declares no package CORE", which)
	}
	return f, nil
}

// FixedPoint reads core, CORE.tpm's text, with the committed derivation d, derives with gen, and returns what gen
// derived once reading core with that yields the same facts, and so the same derivation. A core the derivation
// cannot read, and an edit whose effect on its own reading has not settled, are errors: the second names the
// operators whose levels moved and what their move changes. No level is guessed.
func FixedPoint(core []byte, d *grammar.Derivation, gen Generator) (*grammar.Derivation, error) {
	f0, err := readCORE(core, d, "the committed derivation")
	if err != nil {
		return nil, err
	}
	d1, err := gen(f0.Packages["CORE"])
	if err != nil {
		return nil, err
	}
	if bytes.Equal(d1.Text(), d.Text()) {
		return d1, nil // read with what it derives, CORE.tpm is read with d again
	}
	f1, err := readCORE(core, d1, "the derivation it yields")
	if err == nil && !reflect.DeepEqual(f0, f1) {
		err = fmt.Errorf("its facts differ: %s", factsDiff(f0, f1))
	}
	if err == nil {
		var d2 *grammar.Derivation
		if d2, err = gen(f1.Packages["CORE"]); err == nil && !bytes.Equal(d2.Text(), d1.Text()) {
			err = errors.New("it derives another derivation again")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("CORE.tpm has not settled: the derivation moved %s, and reading CORE.tpm with it: %w", moved(d, d1), err)
	}
	return d1, nil
}

// moved names the levels of d1 whose place in the order differs from d's, by their tokens and the operators each
// stands for: the levels outside the longest run d and d1 keep in order.
func moved(d, d1 *grammar.Derivation) string {
	line := func(l grammar.Level) string { return l.Assoc + " " + strings.Join(l.Tokens, " ") }
	a, b := make([]string, len(d.Levels)), make([]string, len(d1.Levels))
	for i, l := range d.Levels {
		a[i] = line(l)
	}
	for i, l := range d1.Levels {
		b[i] = line(l)
	}
	// lcs[i][j] is the longest common subsequence of a[i:] and b[j:].
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	kept := map[int]bool{}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			kept[j] = true
			i, j = i+1, j+1
		case lcs[i+1][j] >= lcs[i][j+1]:
			i++
		default:
			j++
		}
	}
	spelled := map[string][]string{} // a terminal to the operators d1 classes as it
	for _, c := range d1.Classes {
		if k := c.Key; k.Text != nil && k.Prev1 == nil && k.Prev2 == nil && !slices.Contains(spelled[c.Terminal], *k.Text) {
			spelled[c.Terminal] = append(spelled[c.Terminal], *k.Text)
		}
	}
	var out []string
	for j, l := range d1.Levels {
		if kept[j] {
			continue
		}
		for _, t := range l.Tokens {
			if s := spelled[t]; len(s) > 0 && len(s) <= 8 {
				t += " (" + strings.Join(s, " ") + ")"
			}
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return "no level"
	}
	return strings.Join(out, ", ")
}

// factsDiff names what differs between two readings of CORE.tpm: its errors, and each sub whose signatures,
// prototype or operator facts differ.
func factsDiff(f0, f1 *Facts) string {
	var out []string
	for _, e := range f1.Errors {
		out = append(out, "error: "+e.Error())
	}
	p0, p1 := f0.Packages["CORE"], f1.Packages["CORE"]
	names := map[string]bool{}
	for n := range p0.Signatures {
		names[n] = true
	}
	for n := range p1.Signatures {
		names[n] = true
	}
	for _, n := range slices.Sorted(maps.Keys(names)) {
		if !reflect.DeepEqual(p0.Signatures[n], p1.Signatures[n]) || p0.Protos[n] != p1.Protos[n] {
			out = append(out, "sub "+n)
		}
	}
	if !reflect.DeepEqual(p0.Operators, p1.Operators) || !reflect.DeepEqual(p0.Relations, p1.Relations) {
		out = append(out, "the operators")
	}
	if len(out) == 0 {
		out = append(out, "another package")
	}
	return strings.Join(out, "; ")
}
