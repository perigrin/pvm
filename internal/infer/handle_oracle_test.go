// ABOUTME: Holds AnalyzeNode to perl's reading of a word after each builtin, a sub's call or a filehandle, as
// ABOUTME: testdata/handle_oracle.pl recorded it on perl 5.42.0, over how the word is declared and how it is written.

package infer_test

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// handleDecls and handleForms are handle_oracle.pl's @decls and @forms. arityDecl is the one whose bar takes two
// arguments, so that perl refuses each form's call of one.
var (
	handleDecls = []string{
		"%s",
		"sub bar { return undef } %s",
		arityDecl,
		"sub bar :prototype($) { return undef } %s",
		"use Exports; %s",
		"package P; sub bar { return undef } package main; %s",
		"%s sub bar { return undef }",
	}
	handleForms = []string{"%s bar 1;", "%s bar -1;", "%s bar(1);", "%s bar (1);", "%s(bar 1);", "%s(bar(1));",
		"%s bar(1), 2;", "%s(bar(1), 2);",
		"%s bar (undef);", "%s(bar (undef));", "%s bar(undef);"}
)

const arityDecl = "sub bar($$) { return undef } %s"

// gridFloors is the least number of cells the grid compares of each reading perl takes, so that one the chart stops
// building two readings for, or a table that loses a kind, is noticed: c a call, h a handle, x refused.
var gridFloors = map[byte]int{'c': 1600, 'h': 50, 'x': 3000}

// TestHandleGridKeepsPerlsReading: after every builtin of CORE.tpm, where a node has a reading that takes bar for a
// handle and one that does not, the one perl 5.42.0 takes is kept alone, whichever of the two has a type error, as an
// undef printed. Where perl refuses the call by bar's prototype, that is reported.
func TestHandleGridKeepsPerlsReading(t *testing.T) {
	table, err := os.ReadFile("testdata/handle_oracle.txt")
	if err != nil {
		t.Fatal(err)
	}
	inc := load.INC{Default: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Exports.pm": exportsPM, "feature.pm": "package feature; 1;\n",
	})}, Known: true}
	seen := map[string]bool{}
	settled := map[byte]int{}
	cells, refused, one := 0, 0, 0
	for line := range strings.Lines(string(table)) {
		row, names, ok := strings.Cut(strings.TrimSpace(line), " | ")
		groups := strings.Fields(row)
		if !ok || len(groups) != len(handleDecls) {
			t.Fatalf("handle_oracle.txt: %q", line)
		}
		for _, name := range strings.Fields(names) {
			seen[name] = true
			for d, decl := range handleDecls {
				for f, form := range handleForms {
					cells++
					src := "use feature qw(say state fc evalbytes); " + fmt.Sprintf(decl, fmt.Sprintf(form, name))
					res := load.LoadINC([]byte(src), inc)
					s, _, err := cst.Parse([]byte(src), res.Scope())
					if err != nil || s == nil {
						refused++
						continue
					}
					a := nodeInfer(t, s.Root(), src, infer.Options{Loaded: res})
					handle, other := keptHandle(a, s.Root(), src, "bar")
					if !handle && !other {
						one++
						continue
					}
					perl := groups[d][f]
					settled[perl]++
					switch {
					case decl == arityDecl && perl == 'x':
						if !other || !slices.Contains(codes(a.Diagnostics), infer.CodeCallArity) {
							t.Errorf("%q: the call is kept: %v, with %v; want it, and its arity error", src, other, a.Diagnostics)
						}
					case perl == 'c' && (handle || !other), perl == 'h' && (!handle || other), perl == '-' && !other:
						t.Errorf("%q: perl reads %c; the handle is kept: %v, the other: %v", src, perl, handle, other)
					}
				}
			}
		}
	}
	for perl, floor := range gridFloors {
		if settled[perl] < floor {
			t.Errorf("%d cells perl reads as %c are compared, want at least %d", settled[perl], perl, floor)
		}
	}
	t.Logf("%d cells: the chart refuses %d, %d hold no node of both readings, and by perl's reading %d are compared of c, %d of h, %d of x, %d of -",
		cells, refused, one, settled['c'], settled['h'], settled['x'], settled['-'])
	core, err := os.ReadFile("../parse/declarations/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?m)^(?:multi )?sub ([a-z]\w*)\b`).FindAllStringSubmatch(string(core), -1) {
		if !seen[m[1]] {
			t.Errorf("handle_oracle.txt has no row for CORE.tpm's %s: run testdata/handle_oracle.pl", m[1])
		}
	}
}
