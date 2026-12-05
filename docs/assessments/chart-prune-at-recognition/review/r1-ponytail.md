# crochet:review round 1: over-engineering lens (prefix P)

Participant: P. Lens: over-engineering. Method: `ponytail:ponytail-review`, loaded with the Skill tool and applied inline (no subagent).
Subject: `git diff 2992548e a5085fb0` only, read in `/home/user/pvm/.claude/worktrees/p-review`. I edited nothing and made no scratch worktree.
Load assumed: a developer tool and a test suite, with one process per run. The ratchet runs on a 4-CPU machine.

## What this change does

The judged recognizer now removes a "dead" completed item from its set when the set closes. A dead item is one that was refused into every parent, advanced none, and sits in a state with no transitions. This let the delivery delete Build's second pass (the walk by context) and the accessors only that pass used. The V1-equality differentials became superset checks (`forest.ForestSuperset`), and the ratchet gained a reported key, `readings-total`.

## Size of the delivery

`git diff --numstat 2992548e a5085fb0 -- internal/` shows:

- **Production Go:** about +105 / −214. The additions are `equality.go` +47, `recognize.go` +43, `verdicts.go` +11, `main.go` +3 and `expected.go` +1. The deletions include all of `bycontext.go` (−151), `finished.go` −11, `judge.go` −29 and `forest.go` −23.
- **Test Go:** about +1,250.
- **The README:** +265 / −57.

The production side shrank by roughly half of what it added. For a delivery that is mostly a deletion, that is the right shape.

## Did the dead code actually go?

Yes.

- **Every item §3.2 names is gone.** These are `bycontext.go`, `Chart.RuleRefused` and its record (`refusal.rule`, `refuseRules`), `Chart.Predicts` and `Chart.LeoLinkContext`. The fields only the walk used went with them: `builder.leoAt`/`walk`, `placed.ctx`, `link.ctx` and the `leoFact` type.
- **No stale names remain.** `grep -rn "RuleRefused|LeoLinkContext|\.Predicts(|byContext|bycontext|leoFact|refuseRules"` over `internal/` and the README finds no live reference. The only hits are comments in `judged_test.go` that say the walk is gone.
- **The code that remains is still used.**
  - `RefusedAt` is still read by production: `forest.go`'s `alt`, together with `Chart.Refused`, which §3.3 keeps.
  - `awaitingOne` is still used by `LeoLink`.
- **Nothing is left unused.** `staticcheck -checks U1000 ./internal/chart/forest/ ./internal/chart/recognize/ ./internal/chart/cmd/ratchet/` reports nothing.
- **The prototype's diagnostic counters (§6.4) are gone.** No counter, probe or panic was added to production code; I grepped the added non-test lines.

## Findings

**No blocking findings.** Each item below is lean residue. None makes a claim false or hides a defect.

### P1. RESIDUAL: `ForestSuperset` copies `ForestDiff`'s first 20 lines

- **Where:** `internal/chart/forest/equality.go`, `ForestSuperset` against `ForestDiff`.
- **Evidence:** I read both functions. Four blocks are the same in each, apart from the extra `0` return value:
  - the three-way verdict `switch`;
  - the two `reachableAlts` calls;
  - the two duplicate-key reports;
  - the "reachable in V1 only" loop.
- **Grounds:** The two must change together. If someone adds a new precondition, such as another kind of malformed forest, they have to add it twice.
  - The superset check is still logically correct. I traced the greedy subsequence match and the `extra` sum by hand on the duplicate, reorder and extra-node cases the tests use, and each gives the right answer.
  - Since equal counts plus the subsequence condition means equality, `ForestDiff(c,v) == ""` exactly when `ForestSuperset(c,v)` returns `("", 0)`.
- **Remedy:** Pick one of these:
  - Factor out the shared prologue, for example `pair(cand, v1) (c, v map…, diff string)`.
  - Let `ForestDiff` call `ForestSuperset` and run only its own "candidate only" and `slices.Equal` loops when `extra > 0`.

  Either saves about 15 lines. Check the message order that `TestForestEqualityDetectsPerturbation` asserts before changing anything.

### P2. RESIDUAL: `Options.NoPrune` is a public production switch that only tests set

- **Where:** `internal/chart/recognize/recognize.go` (`Options.NoPrune`, read in `complete`) and `fuzz_test.go` `optionCombos`.
- **Evidence:** `grep -rn NoPrune` finds 28 uses, all in `_test.go` files. No production caller and no ratchet flag sets it.
  - Adding the field forced `optionCombos` from 8 to 16 combinations, because `TestOracleCatchesSkewUnderOneOption` checks the field count with reflection. That doubles every oracle-fuzz pass.
  - `TestNoPruneKeepsAcceptance` already checks that acceptance is the same with and without the prune.
- **Grounds:** It is a test seam on a public options struct. It earns its place as the control for `TestPruneHoldsExtrasDown`, `TestPruneLeavesExpectedUnchanged`, `TestNoPruneKeepsDeadItem` and `TestExpectedStableAcrossCalls`, which follows the project's rule to pair each red check with a green one. Its cost is the doubled fuzz matrix.
- **Remedy:** Keep it. Optionally, leave `NoPrune` out of `optionCombos` and let the field-count check name it as deliberately excluded, which halves the fuzz cost. There are no lines to delete.

### P3. RESIDUAL: `TestReadingsTotalStable` tests that addition is commutative

- **Where:** `internal/chart/cmd/ratchet/keys_test.go`, `TestReadingsTotalStable`.
- **Evidence:** It runs `measureVerdicts` over the same files forwards and reversed, and compares `readings-total`.
  - The key is a saturating sum of non-negative `uint64`s. That sum gives the same result in any order.
  - `TestReadingsTotalKey` already pins the exact value, 4461.
- **Grounds:** The test cannot fail unless `+` stops being commutative. The saturation itself is justified, because a file's own `Readings.Total` can already be `MaxUint64`. `TestReadingsTotalSaturates` pins it and should stay.
- **Remedy:** Delete `TestReadingsTotalStable`, about 18 lines.

### P4. RESIDUAL: two corpus-level superset tests repeat `ForestSuperset`'s own unit tests

- **Where:** `internal/chart/cmd/ratchet/forest_equality_test.go`, `TestForestSupersetCorpusExtraDoesNotMaskMissing` and `TestForestSupersetCorpusReportsVerdictDifference`.
- **Evidence:** `compareForests` only passes `superset` through to `forestDiffer`. That function calls either `ForestSuperset` or `ForestDiff` and adds up `extra` per file. Two other tests already pin that pass-through both ways:
  - `TestForestSupersetCorpusReportsMissing` covers superset mode, strict mode, and both a missing and an extra alternative.
  - `TestForestEqualityCorpusReduceSideStaysStrict` covers strict mode.

  The two named tests restate `forest.TestForestSupersetExtraDoesNotMaskMissing` and `forest.TestForestSupersetVerdicts` through an extra layer.
- **Grounds:** They test the comparator twice. They cannot catch a fault in the pass-through that the first two would miss.
- **Remedy:** Delete both, about 25 lines. Keep `swapCandidate`, `withoutAlt`, `unconstrainedForest` and `supersetFixture`; other tests use them.

### P5. RESIDUAL: `TestPruneSameSetCase`'s loop over the sample files repeats other tests

- **Where:** `internal/chart/recognize/judge_test.go`, `TestPruneSameSetCase`, from the second half to the end of the function.
- **Evidence:** The loop runs `Recognize` over `samplePaths` and fails on any error. `TestNoPruneKeepsAcceptance` already does this through `mustRecognize` with default options, and `mustRecognize` fails on any error, including the same-set report from `prune`.
- **Grounds:** The loop adds about one sample-corpus pass of run time and no new coverage. The hand-built half of the test, `sameSetBuilder` with `prune()`, is the real pin and should stay.
- **Remedy:** Delete the loop, about 10 lines.

### P6. RESIDUAL: the same-set case is both deferred and asserted, where §6.3 asked for one or the other

- **Where:** `internal/chart/recognize/recognize.go`, `builder.prune`, and three tests: `TestPruneSameSetCase`, `TestPruneSameSetIgnoresPredicted` and `TestPruneSameSetSkipsSlipper`.
- **Evidence:** §6.3 of the decision reads "Either assert that it cannot occur, or defer its prune to set close." The delivery does both. `prune` runs at set close, and it also returns an error for a dead item from the node itself that was not predicted there.
  - `TestPruneSameSetIgnoresPredicted` pins that a dead predicted item from the node is pruned silently. But `complete` skips every `origin == pos && Predicted` item before judging it, so production can never mark one dead. Only a hand-built builder reaches that branch.
- **Grounds:** It costs about 5 lines of production code and about 60 lines of tests for a case the corpus never hits. It is also defensive, and the 808c gate accepted it.
- **Remedy:** None needed. I record it as a count only. If someone wants it smaller, the predicted sub-case of `TestPruneSameSetIgnoresPredicted` is the part with no production path behind it.

## Additions I checked and do not flag

- **`verdicts.go`'s saturating `bits.Add64`.** It matches `Readings.Total`'s own saturation, and a saturated file is possible.
- **`supersetMode`, `maxListedExtras` and `reportForests`'s extras listing.** They are small and each is used.
- **The `superset bool` parameter on `compareForests`, `toyDiffs`, `sentenceDiffs`, `productionAgainstReference`, `sentencesMatchReference` and `compareProduction`.** Every one is called with both `true` and `false`, because the reduce side stays strict.
- **The per-package `compareForests` helpers and the `extras` tallies.** They cannot be shared, because these are test files in different packages.
- **`TestPruneHoldsUnderEveryOption`.** It checks the forest under Leo and the other options, which no recognize-level test does, so it is not a duplicate.
- **`builder.dead` and its reset in `expected.go`'s `allowed`.** Both are needed: `allowed` reruns `complete` for each candidate, and nothing else would reset the list.
- **The set-digest golden regeneration.** It was ruled ("Regenerate, with reason").

## Verdict

**No blocking findings.** Six RESIDUAL findings. The delivery is lean where it matters: it deletes the whole walk and every accessor that only the walk used, and the production addition is small.

**Lean:** about 68 lines could be deleted (P1 ~15, P3 ~18, P4 ~25, P5 ~10), all in a comparator prologue or in tests. P2 and P6 give no deletion.

**Not checked:** I did not run the test suite or the ratchet. Every claim above comes from reading the diff, from grep, and from one `staticcheck` U1000 run. I did not review the docs and process artifacts (the assess and chain-review rounds, the verdict runs) for over-engineering; they are records, not code.
