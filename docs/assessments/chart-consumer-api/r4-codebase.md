# Round 4, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `42329567`, through `git show 42329567:…`. The change since `43449354` is `git diff 43449354 42329567 -- docs/plans/`. I read the ledger's Round 3 section after the diff.

**Recommendation: accept.** I release both blocking findings I held, N4 and N5. Neither edit broke anything I can find, I raise no new blocking finding and I promote no ledger residual.

**Bias declared.** I set the bars for N4 and N5, so I lean toward finding them met.

## Findings I held

### N4 (§5.2a: the builtin bundle's version): released
- **What the fix had to change.** The version in §5.2a, a version marker as §7 requires, and any other place that dates the bundle. A grep for `v5.3` and `v5.39` finds only line 136, so there is no other place.
- **What landed.** "the builtin bundle `use v5.39` and later import (observed on 5.42.0)".
- **Checked against the code and perl.** It matches `internal/chart/load/builtins.go:39-41` and `isBuiltinBundle`, which requires N ≥ 39 (line 62). It also matches what I saw on 5.42.0 in round 3: `use v5.38; true` is a bareword, and `use v5.39; true` prints `T`.

### N5 (§9 against §5.2a): released
- **What the fix had to change.** The §9 bullet, and any other place that still has the lexer take tags from the loader. Row A says "settling hints in `resolve`", and §5.2a says "nothing is injected into the lexer mid-lex".
- **What landed.** §9 now reads "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)". No passage left has the lexer consult the loader.

## What the other edits had to change, and whether anything broke

### §5.1: rule and children moved onto a reading (F5); a CST node holds at most one reading (G1)
These edits had to reach five places. Each one checks out:
1. **§5.2's "Rules match on the grammar's symbols and rules".** It still reads correctly, since symbols sit on nodes and rules on readings.
2. **§5.1's closing sentence and §9's line on accessors "named per rule".** Children are now reached through a reading, and both lines still make sense against that.
3. **§8's "Where a CST comes from".** "Each node with the one reading `infer` kept" agrees with "at most one". So does "at a G8 node … holds no chosen reading".
4. **The forest's shape.** The forest bears the new shape out: a symbol node's rule lives on each `Alt` (`internal/chart/forest/forest.go:43-57`), so per-reading rule and children is what the code can give.
5. **Nothing else calls a node's rule singular.** A grep of the subject for "its rule", "rule and" and "exactly one" finds nothing left.

One consequence follows, and it is not a defect. A G8 CST node has no reading, so it has no children in the CST. A cursor inside it therefore maps to the node's joined type and to nothing finer. That is how a `Hole` behaves today, and §8 already says such a node is "opaque to later passes, as a `Hole` is today".

## Ledger residuals: none promoted

- **R6 / F8 / N6 / G4 / P18 ("maybe" covers only may-be-on).** This is the one I'd most readily see promoted. §5.2a says the lexer marks "maybe" "as `featuresAfter` does today". Today that is one-sided: `mayBeOn` (`lex.go:451-454`), with `isa` and `class` decided in the lexer from `On` alone (`lex.go:195`, `lex.go:329`). As a result, the `->unimport` tag that §5.2a lists has nothing to settle, and neither does an import that turns on `isa` or `class`.
  - **Why I keep it residual.**
    - It is today's behaviour, not a regression.
    - G1's `oracle-wrong` gate would catch a lost reading wherever the corpora show one.
    - A builder who follows the text builds the hint-tag mechanism correctly for the common case; this is a case it doesn't cover.
  - **The fix is one clause:** "maybe" in both directions, for every hint the tags record. A's refinement should carry it.
- **N2 / R1 (caching clause in the header).** Still present at line 8, and §5.2a still describes no cache. It's harmless but now in its third round. Refinement should drop it.
- **R4 / R7.** §5.1 still says "incremental reparse (if built) reuses one [a CST]", and §8 gives no reason for having two types. Both are stale wording, now covered by perigrin's ruling "Yes, it's our best reading". Residual.
- **N7, N8, N9, R2, R5, F10/P17, F11/G6, F12, G5.** Correctly routed to refinement or to A's refinement.

## What I did not re-examine

- Chalk `script/` (still unmeasured).
- The 613 `true`/`false`-style sites.
- The rulings text on perigrin/pvm#773.
- G3/G7 timings.
- The open chain.
- Paragraphs outside §5.1, §5.2a and §9 beyond grep checks. None of them changed this round.
