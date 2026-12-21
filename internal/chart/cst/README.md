<!-- ABOUTME: Orientation for internal/chart/cst, the chart's consumer API: -->
<!-- ABOUTME: the Node interface, the SPPF view over a forest, and the CST. -->
<!-- ABOUTME: Covers what a node gives, how readings and children are read, -->
<!-- ABOUTME: identity across an edit, marks, and what stays hidden. -->

# internal/chart/cst

The consumer API. A package outside `internal/chart` never imports
`forest/`, `recognize/` or `lex/` (`TestNoConsumerImportsChartInternals`).
That guard checks import paths only: a type another chart package
re-exports, such as the root package's `BranchLattice`, is not caught by it.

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
  none follows. A node is shared by every reading that holds it, so it has
  one position whatever it is read through: a zero-width child at the end
  of a reading stands past the trivia after its parent, outside the parent's
  span. Non-empty children always lie within their parent's span.
- `ID()`: its identity (below).
- `Marks()`: what the parse knows it does not know about the node.
- `Readings()`: how many readings it has. A terminal's leaf has none, and so
  has an unsettled CST node; every other node has one or more. Reading `r`, from 0, is `Rule(r)`, its rule's
  name, and its children: `Children(r)`
  of them, one per symbol of the rule's right-hand side, `Child(r, i)` the
  i-th in source order. An empty rule's reading has no children. Children are
  reached by index only; there are no accessors named per rule.

A rule's name is `grammar.RuleKeys`'s over the grammar the tables were built
from: its text and, where it cites one, its `perly.y` line,
`LHS ::= RHS ... # perly.y:N`. So two rules of one text (perly.y has
`term ::= term ARROW CAST_STAR` at two lines) have two names, in perly's
grammar and in the `.tpm` grammar, which carries perly's rules with their
citations. A rule citing no `perly.y` line, as each rule the `.tpm` grammar
adds, is named by its text alone, which no other rule of that grammar has. A
sequence rule `X ::= Y*` reads as its expansions, `X ::=` and `X ::= X Y`.

No two readings of a node have the same rule over the same children.

## `Parse`

`Parse(src, scope)` is how a consumer gets a parse: it parses `src` with
the committed grammar's embedded tables (`recognize.Embedded()`) under
`scope`, and gives the `SPPF` over the forest, or a nil `SPPF` and the
chart's refusal. An error is the embedded grammar or tables failing to
load, never `src`. The caller passes the scope, typically
`load.Load(src).Scope()`. `Parse` never loads a module: what the loader
could not read is in its result's `Unread`, and resolve's loader gaps are
given, only where the caller went through the loader. A zero `forest.Scope`
parses `src` as if nothing were imported (`TestParseIsTheConsumerEntry`).

## `SPPF`

`NewSPPF(g, tab, f)` is the view over `f`, a forest built over `tab`, the
tables of the grammar `g`: `grammar.Committed()`'s for `forest.Parse`,
`tpm.Grammar()`'s for `tpm.Read`. `Root()` is its root. `NewSPPF` panics
where `tab` is not `g`'s tables, rule for rule, or where two of `g`'s rules
would share a name: no rule is ever named by a guess. A test's toy grammar is
no exception; it passes its own grammar beside its tables. `tpm.Read`'s
forest carries no token spans, so only its readings are read, never a
node's `Span` or `ID`.

An `SPPFNode` is the view and a forest node's index, and every method reads
the forest's arrays where they lie: no node, reading or child list is
allocated per read (`TestSPPFNoAllocPerRead`), and the forest keeps its
layout without pointers.

The forest stores a rule's symbols binarised: a node's alternative holds the
rule's last symbol and, before it, a rule-position node for the symbols up to
it, each with its own alternatives. The view flattens that chain into the
reading's children, so a reading is one way down the chain, and a
rule-position node is never a child, a node or a reading
(`TestSPPFNoRulePositionNodeVisible`).

A node's span is its bytes. On the linear lattice `forest.Parse` builds,
edge k runs from node k, so the span reads `Forest.Spans` by the node's
lattice nodes; over a branching lattice's forest, which carries
`Forest.Joins`, it reads the edges its first and last tokens are, along its
first derivation (`TestSPPFViewOnBranchingLattice`).

shortcut: two edges joining the same two nodes are taken to span the same
bytes, as two readings of one token do; read the leaf's terminal against the
edges' sets if a lexer ever forks into two tokens over one pair of nodes.

## `CST`

A `CST` is a tree in which every node has at most one reading, except that
an empty node two parents hold is one node, so at empty nodes it is a DAG.
It is the
record of what the analysis chose over an SPPF, and it outlives the forest
it came from: it copies each node's symbol, span, identity, marks, rule and
children out of the view, so it keeps no reference to the view or the
forest and shares no memory with the forest's arrays
(`TestCSTOutlivesForest`, `TestCSTDoesNotAliasForest`). It implements `Node`
as the SPPF does, so a walk written against `Node` reads either
(`TestCSTSatisfiesNode`), and reading it allocates nothing
(`TestCSTNoAllocPerRead`).

`NewCST(s, kept)` builds one from `s`'s root, down each node's kept reading.
`kept` maps an SPPF node to the readings, by index, the analysis kept there:

- one reading: the CST node has that reading;
- none: the CST node is unsettled. It carries the `Unsettled` mark, keeps
  its symbol, span and identity, and has no reading and so no children: a
  walk does not see past it;
- two or more: refused with an error, never a pick
  (`TestCSTRejectsTwoReadings`).

A node `kept` does not name is read as it is when it has one reading; a node
with two or more readings that `kept` does not name is an error, never a
silent pick of its first. A reading index the node does not have is an
error, and so is any entry for a terminal's leaf, which has no reading to
keep. An entry for a node the kept readings never reach is ignored. An SPPF
node reached twice, as an empty node can be, is one CST node, so no two CST
nodes share an identity (`TestCSTSharedNodeIsOneNode`). Kept readings that
lead back to a node still being built are an error, not an endless descent
(`TestCSTKeptCycleErrors`); perly's forests have no cycle, but a toy
grammar's can. `NewCST`
refuses a forest that carries no token spans, as `tpm.Read`'s does, since a
CST node keeps its span.

## Identity

`ID` is a comparable value: a generation, the node's symbol and its byte
span in that generation's source. No two nodes of one view share one.

`NewSPPF` is generation 0, and each node's identity is its symbol and span.
`(*SPPF).Edited(f, e)` is the view over `f`, the forest of the source after
the edit `e` (the old bytes `Start` to `OldEnd` replaced by the new bytes
`Start` to `NewEnd`), one generation on. A node wholly before the edit, or
wholly after it, has the identity of its bytes in the generation before,
even though a node after it has shifted; no node of that generation need
have had that identity, as when a deleted statement leaves a new root over
the rest; a node the edit touches, a node that contains it
and an empty node at its boundary take a fresh identity in the new
generation. Identity follows the bytes and the symbol, not the reading: a
node outside the edit whose parse the edit changed keeps its identity.

## Marks

`Marks` is a set of flags. `Damaged` marks a node over a region the parse
could not read. A forest is built only for a file the chart accepts, so no
`SPPF` node carries a mark; error recovery is what sets `Damaged`.
`Unsettled` marks a CST node where the analysis kept no reading; only a CST
node carries it.

## What stays hidden

No exported name of this package takes or gives a lattice node, an Earley
item, a forest `Alt`, a forest `Node` or a rule-position node
(`TestAPIExposesNoChartInternals`). `NewSPPF` takes the forest whole, and a
node is reached only from `Root()` and `Child`.
