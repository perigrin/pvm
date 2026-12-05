# crochet:review: chart-prune-at-recognition

**Outcome: passed at a fixed point in round 2. No blocking finding is held.** Twelve distinct residuals go to the postmortem; C3 and P2 are one finding.

- **Subject:** `git diff 2992548e a5085fb0`. That is 81 files, +5150/−465, PRs #699–#713. 2992548e is pu at refinement; a5085fb0 is pu with the milestone complete.
- **Decision:** `docs/plans/2026-12-04-chart-prune-at-recognition.md`, accepted 2026-12-05 at assess round 4.
- **Gate run:** 2026-12-05, by the orchestrator of the execute run (`7a51`). Not backfilled: execute ran in place and this gate ran after it.

## Participants

Each lens was dispatched to a fresh participant on opus. Each round-1 participant was resumed for round 2. All three reported in both rounds.

| Lens | Prefix | Method | Round 1 | Round 2 |
|---|---|---|---|---|
| Coverage: decision clauses, residuals, rulings, live documents | C | dispatched | 0 blocking, 3 residual | read all 13 rows; 0 promoted |
| Quality: paad:agentic-review's taxonomy | Q | dispatched; the lenses were applied inline by the participant, because agentic-review gathers a branch diff and this delivery is already on pu | 0 blocking, 4 residual | read all 13 rows; 0 promoted |
| Over-engineering: ponytail:ponytail-review | P | dispatched; method applied inline by the participant | 0 blocking, 6 residual | read all 13 rows; 0 promoted |

The round-1 brief is `brief-r1.md`. The round-2 instruction was the same for all three participants: read every residual row, promote with grounds, re-derive at a5085fb0, and judge Q1 as residual or bar.

## Milestone acceptance criteria

`git zhi verify chart-prune-at-recognition --dry-run` lists 8 criteria in the milestone body. I extracted those 8 and ran each one at a5085fb0, one after another. All 8 exited 0:
- the exit computation;
- 27 answer keys unmoved across the runs;
- the baseline's answer keys equal to 2992548e's;
- oracle-wrong 0;
- the forest differentials, with no SKIP;
- the walk gone;
- readings-total reported and not gated;
- `make test` (54 packages ok, 0 FAIL).

## Live documents

The live documents are `CLAUDE.md` and `internal/chart/README.md`. The coverage lens found that neither is falsified by the diff (`r1-coverage.md`, "Live documents").

## Residuals carried

| Id | Residual | Disposition |
|---|---|---|
| Q1 | The `advanced = true` statements on the Leo and branch-set paths in `builder.complete` are pinned by no test. Deleting either keeps every suite green, the corpus differentials included. A panic probe at both points never fired on any input the project has. | Follow-up issue `01a2481e`, filed in chart-string-token-class ahead of `01a2200c-112e`. |
| C1 | `readings-total` counts each of the 835 collapsed statements as one reading, so it cannot see extras inside them. | postmortem |
| C2 | Until this review, no recorded step had run the perl.git twins (`make chart-precedence-reference`) after the prune. At a5085fb0 they compare 620 of 620 files with 0 extras. | postmortem |
| C3 / P2 | `Options.NoPrune` is production surface that refinement added and the decision does not name. It doubled `optionCombos` from 8 to 16. | postmortem |
| Q2 | `TestPruneKeepsAcceptingItem` cannot fail on what it names. `TestNoPruneKeepsAcceptance` covers the property. | postmortem |
| Q3 | The same-set invariant error surfaces to the user as a parse refusal. | postmortem |
| Q4 | `keys_test.go` still says "ten keys" (already in Records from the 5da0 gate). | postmortem |
| P1 | `ForestSuperset` copies `ForestDiff`'s first 20 lines. | postmortem |
| P3 | `TestReadingsTotalStable` tests that addition commutes. | postmortem |
| P4 | Two corpus-level superset tests repeat `ForestSuperset`'s unit tests. | postmortem |
| P5 | `TestPruneSameSetCase`'s loop over the sample files repeats other tests. | postmortem |
| P6 | The same-set case is both deferred and asserted. §6.3 allows either, so this is not a departure. | recorded only |

The over-engineering lens counts about 123 deletable lines, Q2's test included.
