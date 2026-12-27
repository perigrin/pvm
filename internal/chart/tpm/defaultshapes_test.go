// ABOUTME: Holds the reading of a signature's default to perl 5.42.0 over shapes generated from a small alphabet.
// ABOUTME: testdata/default-shapes.txt records perl's answer for each, and where the chart's differs.

package tpm

import (
	"os"
	"strings"
	"testing"
)

// shapePrelude declares the subs the atoms call: g in main and in Foo, and two subs named as builtins, any and abs.
const shapePrelude = "sub g; sub any; sub abs; package Foo; sub g; package main; "

// shapeAtoms are the default's terms: literals, a group, variables, declared and undeclared words.
var shapeAtoms = []string{"1", `"a"`, "(1)", "(1,)", "()", "$v", "@v", "%v", "g", "Foo::g", "any", "abs", "h"}

// shapeWraps are the constructors of one operand: a call, the three arrow postfixes, a group and a trailing comma.
var shapeWraps = []string{"#(1)", "#->[0]", "#->{a}", "#->()", "(#)", "(#,)"}

// shapeJoins are the constructors of two operands: three binary operators and juxtaposition.
var shapeJoins = []string{" || ", " . ", " + ", " "}

// shapePositions are the parameters a default is read for: plain, aliased and named, and plain with a parameter
// after it, which a list operator's arguments may take (`$x = g 1, @z`).
var shapePositions = []string{"$x = #", `Scalar \$x = #`, ":$x = #", "$x = #, @z"}

// defaultShapes are the default expressions of depth two or less over the alphabet, each a template with # for an
// atom: the atom, a wrap of it, a wrap of that, a join of two atoms, a join of a wrapped atom and an atom either way
// round, and a group of a join of two atoms. A postfix after a join is its second atom's.
func defaultShapes() []string {
	out := append([]string{"#"}, shapeWraps...)
	for _, w := range shapeWraps {
		for _, v := range shapeWraps {
			out = append(out, fill(w, v))
		}
	}
	for _, j := range shapeJoins {
		for _, a := range shapeAtoms {
			out = append(out, a+j+"#")
			for _, w := range shapeWraps {
				out = append(out, a+j+w, w+j+a)
			}
			out = append(out, "("+a+j+"#)", "("+a+j+"#,)")
		}
	}
	return out
}

// fill is template with arg in place of its #.
func fill(template, arg string) string { return strings.Replace(template, "#", arg, 1) }

// TestDefaultShapes: the chart reads each generated default cleanly where perl 5.42.0 compiles it, and with an error
// where perl refuses it, but for the disagreements the table marks. A shape that starts to agree fails until its mark
// is perl's.
func TestDefaultShapes(t *testing.T) {
	text, err := os.ReadFile("testdata/default-shapes.txt")
	if err != nil {
		t.Fatal(err)
	}
	perl := map[string]string{}
	for line := range strings.Lines(string(text)) {
		if key, marks, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t"); ok && !strings.HasPrefix(line, "#") {
			perl[key] = marks
		}
	}
	keys := 0
	for _, pos := range shapePositions {
		for _, shape := range defaultShapes() {
			key := fill(pos, shape)
			keys++
			marks := perl[key]
			if len(marks) != len(shapeAtoms) {
				t.Fatalf("%s: %q marks, want one for each of %d atoms", key, marks, len(shapeAtoms))
			}
			for i, atom := range shapeAtoms {
				param := fill(key, atom)
				facts, err := ReadFacts([]byte(shapePrelude + "sub f (" + param + ") Int;"))
				refused := err != nil || len(facts.Errors) > 0
				if want := marks[i] == 'x' || marks[i] == 'R'; refused != want {
					t.Errorf("sub f (%s): chart refuses it: %v; the table has it as %c", param, refused, marks[i])
				}
			}
		}
	}
	if len(perl) != keys {
		t.Errorf("the table has %d lines, want %d", len(perl), keys)
	}
}
