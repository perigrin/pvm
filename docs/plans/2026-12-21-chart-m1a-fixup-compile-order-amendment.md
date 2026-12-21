# M1a amendment: branch points decided as the loader compiles, one branch kept

**Status:** proposed, 2026-12-21.

**Amends:** `2026-12-06-chart-m1a-declarations-design.md`, accepted at revision 4, commit `64420d21`. Only §4.2 changes: the mechanism of its row C, "Branch, then decide", and the two bullets under "What follows" that describe it. The choice of C over A and B, the branching lexer, and what the spike measured are unchanged. So are the other sections and the amendments already made by `2026-12-08-chart-m1a-tpm-grammar-amendment.md` and `2026-12-08-chart-m1a-isa-nonchaining-amendment.md`.

**Rulings.** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` (chart-consumer-api-a, issue 01a24d84-bed5, 2026-12-21):
- "The loader loop after the re-loading spike": perigrin, "Incremental loader".
- "What \"Incremental loader\" allows": perigrin, "Re-parse is fine (Recommended)".
- "Splitting bed5": perigrin, "Split into (a)–(d) (Recommended)".
- "The all-branches parse and M1a §4.2 row C": perigrin, "Retire it, amend §4.2 (Recommended)". The option as offered: the uncalled all-branches code is deleted, and a short amendment to row C lands as a docs PR before the loader issue.
- Earlier, still in force: "Adopt branching + fix-up (Recommended)" (2026-12-06), which chose row C, and the consumer-API decision's "Build it as if Unread brings nothing", which already superseded row C's keep-both-and-mark for a declaration that cannot be known.

Everything below that is not quoted from perigrin is the orchestrator's proposal.

## 1. What row C says

"At each point where toke.c's choice depends on what a name is, the chart's lexer emits both segmentations and the token stream branches until they rejoin. The chart parses every branch. After every module is loaded, a fix-up pass applies each declaration from its position (§5.5) and keeps the branch perl's compile order gives"

## 2. What the mechanism now is

- **The lexer still emits every segmentation.** The chart's lattice, lexed once on demand, holds each reading a declaration could give a word, including a point inside another reading. Nothing is injected into the lexer and nothing is re-lexed.
- **Points are decided during loading, in compile order.** The loader already resolves `use` and `BEGIN` in compile order. Before it handles a statement that ends past a branch point, it asks the fix-up to decide that point. The fix-up applies resolve's lookup and the features in force, under the declarations the loader has brought in up to that byte.
- **The decided path is re-parsed.** When a decision changes the token stream, the loader re-parses the file's decided path and reads its later statements from it. Nothing is reloaded, and statements already processed are kept. A `use` on a discarded branch is never compiled, and a module named only there is never loaded.
- **One branch is kept per point.** `forest.Parse` decides each point by the same fix-up, under the positional scope the loader gives, and parses the one decided path. The parse of every branch, bebf's all-branches parse, is retired.

## 3. Why the outcome is unchanged

Row C keeps "the branch perl's compile order gives". A point's decision depends only on declarations and features in force at its byte, and every one of those comes from a statement compiled before it. So deciding each point as compilation reaches it gives the same branch as deciding all of them after every module is loaded.

The one difference is a module named only on a discarded branch. Row C, which loaded every module first, would load it; perl does not, and neither does this mechanism.

Parsing every branch bought nothing a kept branch needs. Once each point keeps one branch, no consumer reads the others, and the consumer API never exposed them: not `Forest.Root`, `SPPF.Root()` or `Node[N]`.

bed5's spike checked the decision at every census point: under today's loader it matched perl 5.42.0 at all 264 points perl reaches.

## 4. What does not change

- Rows A and B, and the reasons C was chosen over them.
- The branching lexer: the opt-in mode that RD never enables, with RD's tokens unchanged.
- "With no declaration in force, the fix-up keeps the reading perl gives an undeclared word."
- §5.5's positional imports.
- RD.
