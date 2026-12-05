# crochet:review round 2: over-engineering lens (prefix P)

**Subject:** `git diff 2992548e a5085fb0`, unchanged since round 1. I confirmed that `/home/user/pvm/.claude/worktrees/p-review` is at a5085fb0, and re-read the lines each row cites there. I ran no heavy command and edited nothing.

**Method:** `ponytail:ponytail-review`, applied inline.

**Bias:** I hold a lean lens, and in round 1 I classified everything RESIDUAL. Where I keep my own round-1 view below, I say so.

## Rows

| Row | Position | Grounds (re-derived at a5085fb0) |
|---|---|---|
| C1 | stays RESIDUAL | `readings-total` sums `Readings.Total`, and `countReadings` sets a collapsed statement's count to 1. That counting predates this delivery: `readings.go` is not in the diff, and the delivery only sums the value. The ruling's words, "sums the readings per statement", are met loosely, and the README states the rule exactly ("a collapsed one counted once"). No stop is hit, and today's +2 is not mis-stated. The blind spot above 2^10 should be recorded at the postmortem. |
| C2 | stays RESIDUAL | This is a process gap, not a code defect. C's own run of `make chart-precedence-reference` at a5085fb0 gave rc 0, 620/620 files, 0 extras. |
| C3 | stays RESIDUAL; merge with P2 | See "Overlapping pairs" below. |
| Q1 | stays RESIDUAL | Re-read `complete`: the Leo branch's `advanced = true` is correct as written. Q's mutation shows only that no test below the corpus level pins it. A missing test on correct code is not grounds to hold the delivery. Q's proposed two-LHS toy is the right follow-up, because losing that line would be a STOP class. I will not promote it; my lens is not the one that weighs test adequacy, and I note that bias. |
| Q2 | stays RESIDUAL (confirmed) | `accepting(c)` (judge_test.go, about l. 589) restates the loop in `Chart.Accepted()`, and `check` returns early on `!c.Accepted()`. So the error branch cannot be reached unless that restated loop and `Accepted()` disagree. `TestNoPruneKeepsAcceptance` guards the property this test names. This adds to my deletion count: see "Overlapping pairs". |
| Q3 | stays RESIDUAL | It follows the existing pattern for lattice errors, and the ratchet would see a verdict change, which is a STOP and so detectable. It is the production face of my P6. |
| Q4 | stays RESIDUAL (confirmed) | `waypoint2Keys` holds 11 entries. The line-20 comment ("ten keys, with readings-total") can be read as ten plus one. The line-51 comment, "the ten keys close the fixed order", is false. |
| P1 | stays RESIDUAL (my row; my bias applies) | `ForestSuperset` and `ForestDiff` still share their whole prologue: the verdict switch, `reachableAlts` with the duplicate checks, and the V1-only loop. Both behave correctly today. The cost is that the two must change together. Saving: about 15 lines. |
| P2 | stays RESIDUAL; merge with C3 (my row) | See "Overlapping pairs" below. |
| P3 | stays RESIDUAL (my row) | `TestReadingsTotalStable` can fail only if a saturating sum of non-negative values depends on order, and it cannot. Q's round-1 report lists "file order" as coverage held. I disagree: the test holds nothing that `TestReadingsTotalKey` does not. Saving: about 18 lines. |
| P4 | stays RESIDUAL (my row) | `TestForestSupersetCorpusExtraDoesNotMaskMissing` and `…CorpusReportsVerdictDifference` restate the comparator's own unit tests, one layer up. Two other tests already pin how `compareForests` forwards the superset flag: `…CorpusReportsMissing` and `…ReduceSideStaysStrict`. Saving: about 25 lines. |
| P5 | stays RESIDUAL (my row) | `TestPruneSameSetCase`'s loop over the sample files repeats the `samplePaths` pass that `TestNoPruneKeepsAcceptance` already makes through `mustRecognize`, which fails on any `Recognize` error. Saving: about 10 lines. |
| P6 | stays RESIDUAL (my row) | §6.3 asked for an assertion or a deferral, and the delivery did both. The predicted sub-case of `TestPruneSameSetIgnoresPredicted` has no production path behind it. Q3 shows how the assertion reaches users. No deletion is proposed. |

## Overlapping pairs

### C3 and P2: `Options.NoPrune`

They are one finding seen from two sides:

- C3 is about authority: refinement widened the public API beyond what the decision named.
- P2 is about cost: `optionCombos` went from 8 to 16 combinations, doubling the fuzz work, for a switch only tests set.

Neither is BLOCKING:

- The switch is the control for four paired tests (`TestPruneHoldsExtrasDown`, `TestPruneLeavesExpectedUnchanged`, `TestNoPruneKeepsDeadItem`, `TestExpectedStableAcrossCalls`). Deleting it would delete those checks.
- It turns off no precedence, so the 2026-11-25 ruling is not engaged.

**Position:** keep one RESIDUAL row for the postmortem, with this joint remedy:

- Record that refinement widened the production API.
- In a follow-up, either move the seam behind a test-only hook, or keep it and exclude it from `optionCombos` by name.

I keep my round-1 view that it earns its place, and I note that bias.

### Q2 and my deletion count: `TestPruneKeepsAcceptingItem`

I accept Q2. In round 1 I passed over this test; I should have counted it. Deleting `TestPruneKeepsAcceptingItem` together with its only helper, `accepting`, removes about 55 lines and loses no coverage, because `TestNoPruneKeepsAcceptance` holds the property.

My lean count rises from about 68 lines to about 123:

| Source | Lines |
|---|---|
| P1 | ~15 |
| P3 | ~18 |
| P4 | ~25 |
| P5 | ~10 |
| Q2 | ~55 |

## New findings

None. I re-checked the following and found nothing new:

- the deleted-symbol greps (still clean);
- `builder.dead`'s reset in `allowed` (still needed);
- the saturation in `verdicts.go` (still justified, because a file's own total can already be at the maximum).

## Counts

- **Round-2 positions:** 0 PROMOTED, 0 demoted, 13 RESIDUAL. Merging C3 and P2 leaves 12 distinct residuals.
- **New findings:** 0.
- **Not checked:** I ran no mutation or test this round. Q2 and Q4 were confirmed by reading the code.
