// ABOUTME: Holds the chart and infer to an error on every recorded input that recursive descent and perl both refuse.
// ABOUTME: The inputs are read from recorded files, so the test does not need recursive descent.
package conformance

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// TestPerlRefusedInputsStillDiagnosed: every recorded input that recursive descent (internal/parse) and perl 5.42.0
// both refuse gets an error from the chart or from infer.
//
// Recursive descent is to be deleted, so where the inputs come from is written here. Both lists were made while it
// parsed, and neither is made again from it:
//   - testdata/refusal-probe.txt has an input for each code recursive descent refuses with (parse.RefusalSites) that
//     some source reaches, with perl's verdict beside it. TestRefusalProbeCoversEveryCode ran each input through
//     recursive descent for as long as there was one.
//   - internal/infer/testdata/refusal_codes.txt has every source its tests of the call_arity and ref_scalar_slot
//     refusals gave it (refscalar_test.go, arityrefusal_test.go), with perl's verdict, which refusal_codes.pl records.
//     perl refuses 85 of them and recursive descent 84: it accepts `f((1, 2))` under `($$)`, and perl does not. That
//     one is held here too.
//
// What recursive descent refuses in no recorded input is not covered.
func TestPerlRefusedInputsStillDiagnosed(t *testing.T) {
	probed := recordedInputs(t, filepath.Join("testdata", "refusal-probe.txt"), func(f []string) (string, bool) {
		return f[1], strings.HasPrefix(f[2], "refuses: ")
	})
	coded := recordedInputs(t, filepath.Join("..", "infer", "testdata", "refusal_codes.txt"), func(f []string) (string, bool) {
		return f[1], f[0] != "-"
	})
	if len(probed) == 0 || len(coded) != 85 {
		t.Fatalf("%d refused inputs in the probe and %d in refusal_codes.txt, want some and 85", len(probed), len(coded))
	}
	for _, src := range append(probed, coded...) {
		if !diagnosed(t, src) {
			t.Errorf("%q: neither the chart nor infer has an error; perl 5.42.0 refuses it", src)
		}
	}
	for _, src := range []string{"my @a; push @a, 1;\n", "sub f ($$); f(1, 2);\n", "my $x = 1; ++$x;\n"} {
		if diagnosed(t, src) {
			t.Errorf("%q: an error; perl 5.42.0 compiles it", src)
		}
	}
}

// recordedInputs is the sources in file that perl refuses: refused gives a line's quoted source and whether perl does.
func recordedInputs(t *testing.T, file string, refused func(fields []string) (string, bool)) []string {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(string(text), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		quoted, bad := refused(strings.Split(line, "\t"))
		if !bad {
			continue
		}
		src, err := strconv.Unquote(quoted)
		if err != nil {
			t.Fatalf("%s: %s: %v", file, quoted, err)
		}
		out = append(out, src)
	}
	return out
}

// diagnosed is whether the chart refuses src or infer reports an error in it.
func diagnosed(t *testing.T, src string) bool {
	t.Helper()
	loaded := load.Load([]byte(src))
	s, _, err := cst.Parse([]byte(src), loaded.Scope())
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		return true
	}
	res, err := infer.AnalyzeNode(s.Root(), []byte(src), infer.Options{Loaded: loaded})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range res.Diagnostics {
		if d.Severity == infer.Error {
			return true
		}
	}
	return false
}
