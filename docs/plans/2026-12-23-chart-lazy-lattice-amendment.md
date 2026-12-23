# M1a amendment: a segmentation is lexed when it is asked for

**Status:** accepted, 2026-12-23, by perigrin directly ("Lazy, drop #857 (Recommended)"), with the replacement sentence in §2. The matching changes in §2 to row C and to §1 item 3 of M1a are the orchestrator's extensions of that sentence.

**Amends:** `2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, accepted at `847c843b`: the first sentence of §2, and in §5 the first sentence of row C's cell as it now reads in `2026-12-06-chart-m1a-declarations-design.md` §4.2. It also changes that design's §1 item 3, in what it says the lexer emits. §2 below gives each replaced text and its replacement. Nothing else in either document changes: when a point is decided, by what, and that one branch is kept are as they were.

**Rulings.** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` (chart-consumer-api-a, issues 01a2a11f-7aa1 and 01a2a322, 2026-12-23): "Lazy, drop #857 (Recommended)", which replaces "Shared brackets (Recommended)" of the same day.

Everything below that is not quoted from perigrin is the orchestrator's proposal.

## 1. Why

The lattice held every reading of every word, lexed before the fix-up asked for any. Two paths became one only where they met in the same lexer state, and on ordinary code some never do. After `use Math::Trig;`, each `sub circ { my ($r) = @_; return $r * pi / 180; }` has a reading of `/` as a pattern that runs to the next sub's `/` and takes a `sub` with it, so paths differ in the subs they have declared: 4, 8 and 12 such subs gave 273, 2,233 and more than 15,000 nodes. Each nested `foo { `, `foo` undeclared, multiplied the nodes by about three, as a word's readings open its `{` as three kinds of bracket.

The fix-up walks one path at a time and changes it only where a decision does, so it never asks for most of those readings. One walk through those subs meets at most two nodes a sub.

## 2. Replacement text

- **`2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §2, first sentence.** Was: "The lexer still emits every segmentation." Now, in the words perigrin approved: "The lexer can give every segmentation, and lexes each one when it is first asked for."
- **Row C's cell, first sentence** (that amendment's §5). Was: "At each point where toke.c's choice depends on what a name is, the chart's lexer emits every segmentation." Now, the orchestrator's: "At each point where toke.c's choice depends on what a name is, the chart's lexer can give every segmentation, and lexes each one when it is first asked for."
- **`2026-12-06-chart-m1a-declarations-design.md` §1 item 3.** Was: "…and the chart's lexer emits every segmentation a name's declaration could decide, …" Now, the orchestrator's extension of the approved sentence: "…and the chart's lexer can give every segmentation a name's declaration could decide, and lexes each one when it is first asked for, …" The rest of the item stands as the 2026-12-21 amendment left it.

## 3. What it costs

"When it is first asked for" is per word, lexer state and reading, not per byte: text reached again in another state is lexed again. The fix-up walks on to the end of the file after each decision that changes its path, so all it lexes grows with the number of those decisions times the size of the source, as the re-parse already does. Nested blocks whose readings lex alike up to their `}` cost more: `node { name => 'n', child => ` nested grows with the cube of its depth, 6 ms at 10 levels, and 1.6 s and 1.2 GB at 80.

`internal/lexer` gains one file, `words.go`. `ondemand.go`'s whole lattice stays for the census and the tests, so two lattices have to agree; a test holds the new one to a lexer forked at each decided word, and to the old one.
