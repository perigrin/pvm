# chain-review round 2: alignment (AL)

**Verdict: findings, none blocking.** Blocking held: 0. Promoted: none. New: none. AL2 to AL7 stand as residuals.

## AL1: released

What I checked:
- `git zhi issue show 01a2200c-112e --format json`:
  - `blocked_by` is `['01a243c1-8390-7f43-a4ba-7c261b1ff342']`, and its state is `pending`;
  - the body ends with the "**Sequenced after `chart-prune-at-recognition`**" paragraph, which comes after the original "Every forest-equality differential and `make test` pass" criterion;
  - the paragraph contains no checkbox, so it adds nothing to `git zhi verify` for that issue.
- `git zhi issue show 01a243c1-8390`: `blocks` is `['01a2200c-112e-…']`. Its sequencing step is now a pointer to the edge, and no criterion names `01a2200c-112e`.
- Milestone Records: the D5 and F2 rows name the edge and the note, and the "chain-review round 1 repair" bullet is present.

Why this answers AL1:
- The order "this milestone lands before `01a2200c-112e`" is now an edge in the chain, and it holds from refinement on.
- The note was written now, so it no longer depends on reaching the last issue.
- On an unmet exit, 8390 never starts, so `01a2200c-112e` stays blocked until perigrin decides. That is right, because the milestone has stopped.

**Released.**

## Reading the round-1 residuals: AL2 to AL7, PB2 to PB11

I promote none of them. My grounds for the ones closest to the line:

- **PB3** (the 7964 prune criteria are green today). This is not vacuous as specified.
  - 7964's step rewrites the perly half of `TestBuildReadsNoRefusedRule` to assert that node 6 holds no `UNIOPSUB term` item from node 0. Without the prune that assertion fails, so criterion #36 fails.
  - The one-commit criterion needs `set-digest.golden` to be in the prune commit.
  - 7c4a's `TestNoPruneKeepsDeadItem` pins the prune directly, one issue later.
  - The risk is a rewrite that skips the assertion. PB3's rename would make the gap visible. It is still residual.
- **PB10** (`pinnedToy` sits in `forest`). The step says to build the toy "the way" `pinnedToy` does, not to call it. It is executable as written. Residual.
- **AL3** (the rule-level record is written by `refuseRules`, not `refuseAll`). Decision §3.2's "and its record" is under-checked, but the 7964 step says "take the prototype's form", and the prototype deletes `refuseRules`. Residual, though it is the cheapest fix on the list: add `-e refuseRules` to 7964's first criterion.
- **AL4** (the milestone's differentials criterion runs part of the six). 7964's criterion covers all six. Residual.
- **PB7** (5da0, 7c4a and 7daa have no behaviour-change protocol). It is a conventions gap, not a delivery gap: each issue's red-first tests and `make test` close still catch an unexpected red. Residual.
- **AL2, AL5, AL6, AL7, PB2, PB4, PB5, PB6, PB8, PB9, PB11**: I agree with how each was classified.

## New

None.
- The repair touched only 8390's sequencing step, its criteria and its context, the `01a2200c-112e` body and edge, and the milestone Records.
- I checked each of those against the decision and the rulings, and none adds scope or drops a requirement.
- The coverage counts from round 1 still hold:
  - the decision: 16 of 18 covered, 2 partial (AL3, AL5);
  - the milestone criteria: 8 of 8 have a carrier;
  - the residual mapping: 40 of 40 have a row;
  - the three 2026-12-05 rulings: 3 of 3 are now carried.
