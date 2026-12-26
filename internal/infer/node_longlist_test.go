// ABOUTME: Tests that AnalyzeNode's work on a list grows as the list does, counted in the steps it takes to a child.
// ABOUTME: Steps and not seconds, so the machine's load changes nothing.

package infer_test

import (
	"fmt"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/infer"
)

// countedNode is an SPPF's node that counts the steps to a child.
type countedNode struct {
	cst.SPPFNode
	steps *int
}

func (n countedNode) Child(r, i int) countedNode {
	*n.steps++
	return countedNode{n.SPPFNode.Child(r, i), n.steps}
}

// TestNodeLongListLinear: a list four times as long takes about four times the steps, wherever it stands.
func TestNodeLongListLinear(t *testing.T) {
	for _, c := range []struct{ name, before, item, after string }{
		{"array", "my @a = (", "%d, ", ");\n"},
		{"scalar", "my $x = (", "%d, ", "1);\n"},
		{"hash", "my %h = (", "k%d => 1, ", ");\n"},
		{"hash of strings", "my %h = (", "'k%d', 1, ", ");\n"},
		{"anonymous array", "my $x = [", "%d, ", "];\n"},
		{"anonymous hash", "my $x = {", "k%d => 1, ", "};\n"},
		{"builtin", "my @a; push @a, ", "%d, ", "1;\n"},
		{"call", "sub f { 1 } f(", "%d, ", ");\n"},
		{"method", "Foo->bar(", "k%d => 1, ", ");\n"},
		{"foreach", "for my $x (", "%d, ", ") { 1 }\n"},
		{"return", "sub f { return (", "k%d => 1, ", ") }\n"},
		{"use", "use Foo ", "k%d => 1, ", "1;\n"},
	} {
		steps := func(items int) int {
			var b strings.Builder
			b.WriteString(c.before)
			for i := range items {
				fmt.Fprintf(&b, c.item, i)
			}
			b.WriteString(c.after)
			n := 0
			nodeInfer(t, countedNode{nodeSPPF(t, b.String()).Root(), &n}, b.String(), infer.Options{})
			return n
		}
		if short, long := steps(100), steps(400); long > 5*short {
			t.Errorf("%s: 100 items take %d steps and 400 take %d, want about four times as many", c.name, short, long)
		} else {
			t.Logf("%s: %d and %d steps", c.name, short, long)
		}
	}
}
