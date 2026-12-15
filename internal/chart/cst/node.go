// ABOUTME: The consumer API's Node interface and the values it gives: a byte span, an identity, marks and an edit.
// ABOUTME: A consumer outside internal/chart reads a parse only through Node; README.md is the orientation.

// Package cst is the chart's consumer API: Node, the interface a consumer
// reads a parse through; SPPF, a view over a forest that implements it; and
// CST, the reading kept at each node, which implements it too and outlives
// its forest.
// No exported name takes or gives a lattice node, an Earley item, a forest
// Alt or a rule-position node.
package cst

// Node is a node of a parse. N is the implementing type itself, so a consumer
// generic over N reads a child as an N and never boxes it.
type Node[N any] interface {
	// Symbol is the node's symbol, by its name in the committed grammar.
	Symbol() string
	// Span is the node's bytes in the source.
	Span() Span
	// ID is the node's identity, kept across an edit that leaves its bytes alone.
	ID() ID
	// Marks is what the parse knows it does not know about the node.
	Marks() Marks
	// Readings is how many readings the node has: none for a terminal's leaf or an unsettled CST node, which
	// Marks tells apart by Unsettled; one or more otherwise.
	Readings() int
	// Rule is reading r's rule, "LHS ::= RHS ...", by its symbols' names in the committed grammar.
	Rule(r int) string
	// Children is how many children reading r has, one per symbol of its rule's right-hand side.
	Children(r int) int
	// Child is reading r's i-th child, in source order.
	Child(r, i int) N
}

// Span is a node's bytes in the source: Start its first, End the one past its last. An empty node's is empty.
type Span struct{ Start, End int }

// ID is a node's identity: the generation it was last given one in, its symbol, and its bytes in that
// generation's source. It is comparable, so a consumer keys a map by it.
type ID struct{ Gen, Sym, Start, End int32 }

// Marks is a set of flags on a node.
type Marks uint8

const (
	// Damaged marks a node over a region the parse could not read.
	Damaged Marks = 1 << iota
	// Unsettled marks a CST node where the analysis kept no reading: it has none, and so no children.
	Unsettled
)

// Edit is one change to a source: the bytes Start to OldEnd replaced by the bytes Start to NewEnd.
type Edit struct{ Start, OldEnd, NewEnd int }
