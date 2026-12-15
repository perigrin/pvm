<!-- ABOUTME: Orientation for internal/chart/cst, the chart's consumer API: the Node interface and the SPPF view over a forest. -->
<!-- ABOUTME: Covers what a node gives, how readings and children are read, identity across an edit, marks, and what stays hidden. -->

# internal/chart/cst

The consumer API. A package outside `internal/chart` reads a parse only
through this package: it never imports `forest/`, `recognize/` or `lex/`
(`TestNoConsumerImportsChartInternals`).

## `Node`

`Node[N]` is the one interface every consumer reads. `N` is the implementing
type itself, so a consumer written generic over `N` (`func walk[N
cst.Node[N]](n N)`) reads a child as an `N` and never boxes it into an
interface value. Every node gives:

- `Symbol()`: its symbol, by its name in the committed grammar.
- `Span()`: its bytes in the source, `Start` its first and `End` the one past
  its last. Trivia before its first token and after its last lie outside it.
  An empty node, and the slipper's inserted `;`, span no bytes and stand at
  the start of the token after them, or at the end of the last token where
  none follows.
- `ID()`: its identity (below).
- `Marks()`: what the parse knows it does not know about the node.
- `Readings()`: how many readings it has. A terminal's leaf has none; every
  other node has one or more. Reading `r`, from 0, is `Rule(r)`, its rule as
  `LHS ::= RHS ...` in the committed grammar (a sequence rule `X ::= Y*` reads
  as its expansion, `X ::=` and `X ::= X Y`), and its children: `Children(r)`
  of them, one per symbol of the rule's right-hand side, `Child(r, i)` the
  i-th in source order. An empty rule's reading has no children. Children are
  reached by index only; there are no accessors named per rule.

No two readings of a node have the same rule over the same children.

## `SPPF`

`NewSPPF(tab, f)` is the view over `f`, a forest `forest.Parse` returned over
`tab`'s grammar; `Root()` is its root. An `SPPFNode` is the view and a forest
node's index, and every method reads the forest's arrays where they lie: no
node, reading or child list is allocated per read
(`TestSPPFNoAllocPerRead`), and the forest keeps its layout without pointers.

The forest stores a rule's symbols binarised: a node's alternative holds the
rule's last symbol and, before it, a rule-position node for the symbols up to
it, each with its own alternatives. The view flattens that chain into the
reading's children, so a reading is one way down the chain, and a
rule-position node is never a child, a node or a reading
(`TestSPPFNoRulePositionNodeVisible`).

shortcut: a node's span reads `Forest.Spans` by lattice node, which holds
only on the linear lattice `forest.Parse` builds; read the span from the
node's edges if `Parse` ever lexes a branching lattice.

## Identity

`ID` is a comparable value: a generation, the node's symbol and its byte
span in that generation's source. No two nodes of one view share one.

`NewSPPF` is generation 0, and each node's identity is its symbol and span.
`(*SPPF).Edited(f, e)` is the view over `f`, the forest of the source after
the edit `e` (the old bytes `Start` to `OldEnd` replaced by the new bytes
`Start` to `NewEnd`), one generation on. A node wholly before the edit, or
wholly after it, keeps the identity its bytes had before, even though a
node after it has shifted; a node the edit touches, a node that contains it
and an empty node at its boundary take a fresh identity in the new
generation. Identity follows the bytes and the symbol, not the reading: a
node outside the edit whose parse the edit changed keeps its identity.

## Marks

`Marks` is a set of flags. `Damaged` marks a node over a region the parse
could not read. A forest is built only for a file the chart accepts, so no
`SPPF` node carries a mark; error recovery is what sets `Damaged`.

## What stays hidden

No exported name of this package takes or gives a lattice node, an Earley
item, a forest `Alt`, a forest `Node` or a rule-position node
(`TestAPIExposesNoChartInternals`). `NewSPPF` takes the forest whole, and a
node is reached only from `Root()` and `Child`.
