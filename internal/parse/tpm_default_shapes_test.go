// ABOUTME: The generated differential over signature defaults: shapes built from a small alphabet, read by both readers.
// ABOUTME: Each shape's facts and errors from the chart's .tpm reader must equal readDeclaration's, or be listed and ruled.

package parse_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/parse"
)

// shapePrelude declares the subs the atoms call: g in main and in Foo, and two subs named as builtins, any and abs.
const shapePrelude = "sub g; sub any; sub abs; package Foo; sub g; package main; "

// shapeAtoms are the default's terms: literals, a group, variables, declared and undeclared words.
var shapeAtoms = []string{"1", `"a"`, "(1)", "(1,)", "()", "$v", "@v", "%v", "g", "Foo::g", "any", "abs", "h"}

// shapeWraps are the constructors of one operand: a call, the three arrow postfixes, a group and a trailing comma.
var shapeWraps = []func(string) string{
	func(a string) string { return a + "(1)" },
	func(a string) string { return a + "->[0]" },
	func(a string) string { return a + "->{a}" },
	func(a string) string { return a + "->()" },
	func(a string) string { return "(" + a + ")" },
	func(a string) string { return "(" + a + ",)" },
}

// shapeJoins are the constructors of two operands: three binary operators and juxtaposition.
var shapeJoins = []string{" || ", " . ", " + ", " "}

// shapePositions are the parameters a default is read for: plain, aliased and named, and plain with a parameter
// after it, which a list operator's arguments may take as RD reads them (`$x = g 1, @z`).
var shapePositions = []string{"$x = %s", `Scalar \$x = %s`, ":$x = %s", "$x = %s, @z"}

// defaultShapes is every default expression of depth two or less over the alphabet, in a fixed order: an atom, a
// wrap of an atom, a wrap of that, a join of two atoms, a join of a wrapped atom and an atom either way round, and a
// wrap of a join of two atoms.
func defaultShapes() []string {
	var one, out []string
	out = append(out, shapeAtoms...)
	for _, w := range shapeWraps {
		for _, a := range shapeAtoms {
			one = append(one, w(a))
		}
	}
	out = append(out, one...)
	for _, w := range shapeWraps {
		for _, a := range one {
			out = append(out, w(a))
		}
	}
	for _, j := range shapeJoins {
		for _, a := range shapeAtoms {
			for _, b := range shapeAtoms {
				out = append(out, a+j+b)
			}
			for _, b := range one {
				out = append(out, a+j+b, b+j+a)
			}
		}
	}
	for _, w := range shapeWraps {
		for _, j := range shapeJoins {
			for _, a := range shapeAtoms {
				for _, b := range shapeAtoms {
					out = append(out, w(a+j+b))
				}
			}
		}
	}
	seen := map[string]bool{}
	return slices.DeleteFunc(out, func(s string) bool {
		dup := seen[s]
		seen[s] = true
		return dup
	})
}

// shapeRun is the generated differential's run, once per test binary: one file per shape and position, each read by
// both readers. A file the two read differently is one line, its parameter and each side's verdict (its errors, or
// "clean"); if the verdicts agree and some fact still differs, each differing fact is a line of its own, as the
// corpus's are.
var shapeRun = sync.OnceValues(func() ([]string, int) {
	var differences []string
	files := 0
	for _, pos := range shapePositions {
		for _, d := range defaultShapes() {
			param := fmt.Sprintf(pos, d)
			src := []byte(shapePrelude + "sub f (" + param + ") Int;")
			files++
			run := differentialRun{rd: map[string]int{}, chart: map[string]int{}, corpusRD: map[string]int{}, corpusChart: map[string]int{}}
			compare(&run, "shape: "+param, src, true)
			if len(run.differences) == 0 {
				continue
			}
			rd, chart := shapeVerdicts(src)
			if rd != chart {
				differences = append(differences, fmt.Sprintf("shape: %s\trd: %s\tchart: %s", param, rd, chart))
				continue
			}
			differences = append(differences, run.differences...)
		}
	}
	return differences, files
})

// shapeVerdicts is each reader's verdict on a generated file: its errors, without the `sub f: ` they all begin with,
// or "clean".
func shapeVerdicts(src []byte) (rd, chart string) {
	verdict := func(errs []string) string {
		if len(errs) == 0 {
			return "clean"
		}
		for i, e := range errs {
			errs[i] = strings.TrimPrefix(e, "sub f: ")
		}
		return strings.Join(errs, "; ")
	}
	c, err := tpm.ReadFacts(src)
	if err != nil {
		return verdict(parse.ReadDeclarationFacts(src).Errors), "refused whole: " + err.Error()
	}
	var errs []string
	for _, e := range c.Errors {
		errs = append(errs, e.Error())
	}
	return verdict(parse.ReadDeclarationFacts(src).Errors), verdict(errs)
}

// TestTPMDefaultShapesAgainstReadDeclaration: the chart's reading of a signature default, held to readDeclaration's
// over every generated shape (decision M1a §5.2, perigrin's "Keep porting checks", 2026-12-08). A shape the two read
// differently fails unless its line is listed in testdata/tpm-differences.txt with perigrin's ruling.
func TestTPMDefaultShapesAgainstReadDeclaration(t *testing.T) {
	differences, files := shapeRun()
	list := listed(t)
	differing, unlisted := map[string]bool{}, map[string]bool{}
	for _, d := range differences {
		shape, _, _ := strings.Cut(d, "\t")
		differing[shape] = true
		switch disposition, ok := list[d]; {
		case !ok:
			unlisted[shape] = true
			t.Errorf("unlisted difference: %s", d)
		case !strings.HasPrefix(disposition, `ruled: "`):
			t.Errorf("difference %s is %q; a listed difference is ruled, quoting perigrin", d, disposition)
		}
	}
	t.Logf("%d generated files (%d shapes in %d positions); %d differ, %d of them unlisted", files, len(defaultShapes()), len(shapePositions), len(differing), len(unlisted))
}
