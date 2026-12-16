package lexer

import (
	"bytes"
	"reflect"
	"testing"
)

// TestSpikeQuick: small inputs, including bea2's false-rejoin fixture, where
// the on-demand key must carry the `x` run.
func TestSpikeQuick(t *testing.T) {
	for _, s := range []string{
		"foo /1/; $x = 1;\nbar;\n",
		string(bytes.Repeat([]byte("foo /1/; $x = 1;\n"), 20)),
		"print foo $x, 1;\nmy @a = (bar { 1 } 2);\n",
		"foo <<EOT;\nbody\nEOT\n$y = 2;\n",
		"foo /1/ x x x x x*%y;\n" + branchFiller,
		"foo " + longHeredoc,
	} {
		src := []byte(s)
		m, fx, od, odn := merged(src), fixed(src), odPoints(onDemand(src, false)), odPoints(onDemand(src, true))
		if !reflect.DeepEqual(m, fx) {
			t.Errorf("%q: fixed differs: %s", s[:min(30, len(s))], pointsDiff(src, m, fx))
		}
		if d := pointsDiff(src, m, od); d != "" {
			t.Errorf("%q: od differs: %s", s[:min(30, len(s))], d)
		}
		if d := pointsDiff(src, m, odn); d != "" {
			t.Errorf("%q: odn differs: %s", s[:min(30, len(s))], d)
		}
		t.Logf("%q: %d points", s[:min(30, len(s))], len(m))
	}
}
