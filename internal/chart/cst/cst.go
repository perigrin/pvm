// ABOUTME: CST, the Node tree (a DAG at shared empty nodes) with at most one reading per node, built from the readings an analysis kept over an SPPF.
// ABOUTME: It copies what it gives out of the view, so it outlives the forest and shares no memory with its arrays.

package cst

import "fmt"

// CST is a tree of nodes with at most one reading each, an empty node two parents hold being one node. It holds no reference to the SPPF or forest it was built from.
type CST struct {
	nodes []cstNode // root first
	kids  []int32   // each node's children, by index into nodes, one run per node
}

// cstNode is what a CST node gives, copied out of its SPPF node.
type cstNode struct {
	sym, rule  string // rule is "" where the node has no reading: a leaf, or unsettled
	span       Span
	id         ID
	marks      Marks
	kids, nkid int32 // its children are kids[kids : kids+nkid]
}

// NewCST is the CST of s down the readings kept: kept[n] is the readings, by index, kept at SPPF node n. One is n's
// reading; none makes n unsettled, with no reading; two or more is an error. A node kept does not name has its one
// reading, and it is an error where it has two or more. A reading n does not have, and any entry for a leaf, is an
// error, and so are kept readings that cycle back to a node being built. A forest without token spans is refused,
// since a CST node keeps its span.
func NewCST(s *SPPF, kept map[SPPFNode][]int) (*CST, error) {
	if int(s.f.Nodes[s.f.Root].To) > len(s.f.Spans) {
		return nil, fmt.Errorf("cst: the forest carries no token spans")
	}
	c := &CST{}
	at := make([]int32, len(s.f.Nodes)) // a forest node's CST index plus one once built, -1 while it is built
	var build func(n SPPFNode) (int32, error)
	build = func(n SPPFNode) (int32, error) {
		switch x := at[n.n]; {
		case x > 0:
			return x - 1, nil
		case x < 0:
			return 0, fmt.Errorf("cst: the kept readings cycle through %s at %v", n.Symbol(), n.Span())
		}
		at[n.n] = -1
		k, named := kept[n]
		r, marks := -1, n.Marks()
		switch {
		case !named && n.Readings() > 1:
			return 0, fmt.Errorf("cst: %s at %v has %d readings and none was kept", n.Symbol(), n.Span(), n.Readings())
		case !named:
			r = n.Readings() - 1 // its one reading, or none for a leaf
		case n.Readings() == 0:
			return 0, fmt.Errorf("cst: %s at %v is a leaf, with no reading to keep", n.Symbol(), n.Span())
		case len(k) > 1:
			return 0, fmt.Errorf("cst: %s at %v keeps %d readings, and a CST node has at most one", n.Symbol(), n.Span(), len(k))
		case len(k) == 1 && (k[0] < 0 || k[0] >= n.Readings()):
			return 0, fmt.Errorf("cst: %s at %v keeps reading %d of %d", n.Symbol(), n.Span(), k[0], n.Readings())
		case len(k) == 1:
			r = k[0]
		default:
			marks |= Unsettled
		}
		i := int32(len(c.nodes))
		c.nodes = append(c.nodes, cstNode{sym: n.Symbol(), span: n.Span(), id: n.ID(), marks: marks})
		if r >= 0 {
			w, k0 := n.Children(r), len(c.kids)
			c.nodes[i].rule, c.nodes[i].kids, c.nodes[i].nkid = n.Rule(r), int32(k0), int32(w)
			c.kids = append(c.kids, make([]int32, w)...)
			for j := range w {
				x, err := build(n.Child(r, j))
				if err != nil {
					return 0, err
				}
				c.kids[k0+j] = x
			}
		}
		at[n.n] = i + 1
		return i, nil
	}
	if _, err := build(s.Root()); err != nil {
		return nil, err
	}
	return c, nil
}

// Root is the node of the whole file.
func (c *CST) Root() CSTNode { return CSTNode{c, 0} }

// CSTNode is a node of a CST: the tree, and the node's index in it.
type CSTNode struct {
	c *CST
	n int32
}

var _ Node[CSTNode] = CSTNode{}

// Symbol is the node's symbol's name.
func (n CSTNode) Symbol() string { return n.c.nodes[n.n].sym }

// Span is the node's bytes, as its SPPF node's were.
func (n CSTNode) Span() Span { return n.c.nodes[n.n].span }

// ID is the node's identity, as its SPPF node's was.
func (n CSTNode) ID() ID { return n.c.nodes[n.n].id }

// Marks is its SPPF node's marks, and Unsettled where it was kept with no reading.
func (n CSTNode) Marks() Marks { return n.c.nodes[n.n].marks }

// Readings is one, or none for a leaf or an unsettled node.
func (n CSTNode) Readings() int {
	if n.c.nodes[n.n].rule == "" {
		return 0
	}
	return 1
}

// Rule is reading r's rule's name; r is 0.
func (n CSTNode) Rule(r int) string { return n.reading(r).rule }

// Children is the number of reading r's children; r is 0.
func (n CSTNode) Children(r int) int { return int(n.reading(r).nkid) }

// Child is reading r's i-th child; r is 0.
func (n CSTNode) Child(r, i int) CSTNode {
	nd := n.reading(r)
	if i < 0 || i >= int(nd.nkid) {
		panic(fmt.Sprintf("cst: child %d of a reading with %d children", i, nd.nkid))
	}
	return CSTNode{n.c, n.c.kids[int(nd.kids)+i]}
}

// reading is the node, whose reading r is; it panics unless r is 0 and the node has a reading.
func (n CSTNode) reading(r int) *cstNode {
	nd := &n.c.nodes[n.n]
	if r != 0 || nd.rule == "" {
		panic(fmt.Sprintf("cst: reading %d of a node with %d", r, n.Readings()))
	}
	return nd
}
