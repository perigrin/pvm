package lexer

import (
	"fmt"
	"testing"
)

// TestSpikeSpanExample: be81's example, on-demand. Each node carries its
// own byte; the readings' statement ends are distinct nodes.
func TestSpikeSpanExample(t *testing.T) {
	src := []byte("$x = Foo::foo / 25 ; # /;\n1;\n")
	g := onDemand(src, true)
	for i, n := range g.Nodes {
		s := fmt.Sprintf("node %d byte %d plain %v rep %d", i, n.Pos, n.Plain, g.Rep(i))
		if n.Next >= 0 {
			s += " next:"
			for _, x := range n.NextToks {
				s += fmt.Sprintf(" %s%q", x.Kind, src[x.Start:x.End])
			}
			s += fmt.Sprintf(" ->%d", g.Rep(n.Next))
		}
		for r, id := range n.ByReading {
			if id >= 0 {
				s += fmt.Sprintf(" | reading %d:", r)
				for _, x := range n.ReadToks[r] {
					s += fmt.Sprintf(" %s%q", x.Kind, src[x.Start:x.End])
				}
				s += fmt.Sprintf(" ->%d", g.Rep(id))
			}
		}
		t.Log(s)
	}
}
