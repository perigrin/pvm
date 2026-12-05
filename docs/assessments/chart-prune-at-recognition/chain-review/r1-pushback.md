# chain-review r1: pushback (plan quality), `chart-prune-at-recognition`

**Verdict: findings.** blocking: 1; residual: 10.

## What I ran

- Read the milestone and all nine issues through `git zhi milestone show … --format json` and `git zhi issue list --all --format json`.
- Ran everything in a scratch worktree at origin/pu `36508f0f`. `git diff 2992548e 36508f0f -- internal/ Makefile` is empty, so for code this tree is the same as `2992548e`. The worktree has since been removed.
- Ran the repo's own `internal/chart/offline/criteria-lint.sh`, the tool the `chart-perly-w4` chain-review used. I used it in two parts:
  - its jq pass, which produced the defect list and the "pins" lines;
  - its 96 `check` commands, run one by one under a 900 s timeout.
- I did not run the heavy checks: the 10 that call `make test`, a full ratchet run, `-race` or `make chart-precedence-reference`. I reasoned about those instead.
- Ran one full `go run ./internal/chart/cmd/ratchet` on pu: rc 0, 11m29s wall time. It printed `speed-stage-forest-aggregate-longlived 1.0902`, `speed-ratio-aggregate-longlived 3.2364`, `oracle-wrong 0` and `readings-collapsed 835`.
- Ran the milestone's differentials criterion body on pu: rc 0, and no `--- SKIP`.
- Ran the README test-name check on pu: 320 names, none missing.
- Counted the answer keys in the `2992548e` baseline with the criterion's filter: 27.

## Checks that pass

- **Dependencies.** The graph is a DAG:
  - 5da0 → 7964;
  - 5dbd → 7788 → 7964 → 7c4a → {7daa, 7f04} → 808c → 8390.

  No issue blocks more than two others. Every issue can go green at its own commit:
  - The superset conversions land before the prune, so the six differentials stay green across it.
  - The only test files that reference `RuleRefused`, `Predicts`, `LeoLinkContext` or `byContext` are the `TestBuildReadsNoRefusedRule` lines at `forest/judged_test.go:184,186,221`, and 7964 rewrites that test.
  - 7c4a supplies `NoPrune` before 7f04 uses it.
  - No test reads the README's key table or its test names, so the README-first commits keep `make test` green. The one test that reads the README is `TestPrecedenceShortcutStated`, which reads the precedence section's shortcut sentence. No issue removes that sentence.
- **Verdict exit and driver.** The exit criterion matches perigrin's 2026-12-05 ruling, which I read on `origin/docs/chart-prune-chain-refined`:
  - three runs a side, B A B A B A;
  - before is the full sha of `2992548e`;
  - on `speed-ratio-aggregate-longlived` and `speed-stage-forest-aggregate-longlived`, the after-median must be below the before-minimum.

  808c's first criterion is word for word the milestone's exit criterion. The `commit:` and `exit:` lines the criteria read are the ones the early-reading `.meta` files use. The pu ratchet exits 0, so "every run exited 0" can pass on the before side.
- **Model labels.** Every issue has one. Sonnet is on the contained issues (5da0, 7788, 7f04, 808c) and opus on the judgement-heavy ones.
- **Red today where it matters.** These criteria are red on pu:
  - the exit;
  - the walk's removal;
  - `readings-total`;
  - the forest stage at most 0.90 (1.09 on pu);
  - the tightened allocation bound;
  - every criterion that names a new test.

## Findings

### PB1: BLOCKING, 8390: two criteria are keyed on an issue id

**Evidence.**
- `git zhi issue show 01a2200c-112e --format json | grep -q "Sequenced after .chart-prune-at-recognition"`.
- The python check that the "Sequenced after" paragraph appears once, last, after "Every forest-equality differential".

The milestone's own "Criteria form" says criteria are keyed "never on issue ids", and the brief lists an id-keyed criterion as blocking.

These two also read state that is outside the repository and can change. `01a2200c-112e`'s criteria are to be reworked once this milestone closes. After that rework, "appears once and last" can go red when the verify gate is run again.

I checked that the target text is there today: the body holds the "Every forest-equality differential … pass" line, and "Sequenced after" appears 0 times.

**Suggested action.** Key both checks on the milestone name instead, for example `git zhi issue list --milestone chart-string-token-class --format json | grep -q "Sequenced after"`. Or drop them, and keep the step's `cmp` proof as pull-request evidence. The ruling itself is already recorded in `rulings.md`.

### PB2: RESIDUAL, chain-wide: `criteria-lint.sh` is not clean

The lint flags two kinds of defect:

- **About 20 non-guard criteria pass on the current tree.** None of them carries the `guard:` prefix. Most are real regression guards, which is correct, but they are unlabelled. The `chart-perly-w4` review treated the same thing as residual (PB16 there). The green ones:
  - 5da0 #2, #4;
  - 5dbd "mode never a package variable";
  - 7788 #25, #32, #33, and #26 if it is run;
  - 7964 #35, #36, #38, #39, #42, #47, #49;
  - the cost criteria of 7c4a and 7daa;
  - 7daa "assertion never fires" (the pu ratchet exits 0);
  - 8390 #88, #92, #93, #96.
- **Four "pins".** 5da0 "changes no other baseline line" pins `baseline.txt`, which 7964 edits. 7964 "one commit" pins `recognize.go` and `judged_test.go`, which 7c4a, 7daa and 7f04 edit. All four read a fixed commit (`$c^..$c`), not HEAD, so they are not moving baselines. They are false positives of the lint's shortcut.

**Suggested action.**
- Prefix the true guards with `guard:`.
- Note the four pin reports as reviewed, so the lint's output can be read as clean.

### PB3: RESIDUAL, 7964: the criteria named for the prune are green today

Two criteria describe the prune itself, and both pass on pu now:
- #36, "The refused perly item is pruned …", checks only that `TestBuildReadsNoRefusedRule` passes. That test keeps its name and passes on pu.
- #38, "set digest matches its regenerated golden", passes on pu with the old golden.

The four SQE tests (`TestPruneKeepsItemWithTransition`, `…AcceptingItem`, `…DoesNotLeak…` and `…HoldsUnderEveryOption`) would also pass with no prune at all.

Only one 7964 criterion fails if the prune is missing, and it fails only indirectly. That is #48, the "one commit" check: it requires `set-digest.golden` to be in the prune commit's diff, which an honest change can satisfy only if the sets change. 7c4a's `TestNoPruneKeepsDeadItem` is the first direct check of the prune.

**Suggested action.** Give the perly half its own new name, for example `TestPruneRemovesDeadPerlyItem` (node 6 holds no `UNIOPSUB term` item from node 0), and key a criterion on it. That makes it red today.

### PB4: RESIDUAL, 5da0: one criterion cannot fail

#2 runs `TestWaypoint2KeysCompareRules`, which passes on pu today. `Compare` gates only the keys listed in `mayNotRise` and `mayNotFall`, so the two new `readings-total` rows pass with no implementation at all.

**Suggested action.** Label it `guard:`, together with #4.

### PB5: RESIDUAL, 8390: K8's carrier has no positive criterion

The `cst-check.md` criterion exits 0 when the file is absent. When the file is present (it is on pu), it passes whenever nothing has been changed. So it is green whether or not the note is written.

**Suggested action.** Add a positive check, for example a grep for the dated note's heading in the first lines of `docs/assessments/chart-prune-at-recognition/cst-check.md`.

### PB6: RESIDUAL, 7788: two cheap paths to green

- **The in-tree conversion is not pinned.** No red-today criterion shows that `TestForestEqualityCorpus`, `…CorpusJudgedRecognizer` and `TestPrecedenceCorpusMatchesReference` were converted. #25 and #33 are green on pu. A missed conversion would surface only at 7964, through its behaviour-change protocol.
- **The perl.git-twin check is a grep.** "Each names superset mode in its body" is satisfied by a comment containing the word "superset". The run of `make chart-precedence-reference` at milestone verify does back it up.

**Suggested action.** Accept as is, or add a white-box check that the three tests pass the superset mode.

### PB7: RESIDUAL, 5da0, 7c4a, 7daa: no behaviour-change protocol

Each of these changes behaviour:
- 7c4a's guard changes behaviour on toy grammars, and it adds `NoPrune`;
- 7daa adds an assertion that can panic or return an error;
- 5da0 changes the ratchet's output and key set.

None of them has the four-step protocol or a "Tests this change moves" list. The milestone's conventions say behaviour-change issues start with those four steps.

**Suggested action.** Add the protocol to each, with an explicit list:
- 7c4a and 7daa: "none";
- 5da0: `TestCommittedBaselineMatchesKeys` and the key-list test in `main_test.go`.

### PB8: RESIDUAL, the critical chain is 7 issues long

The chain is 5dbd → 7788 → 7964 → 7c4a → 7daa → 808c → 8390. That is above the lens's warning level of 6. The edges are justified: 7788 needs `ForestSuperset`, and 7daa edits the same dead-item test as 7c4a.

The parallel paths are 5da0 alongside 5dbd and 7788, and 7f04 alongside 7daa.

**Suggested action.** None needed. Note it.

### PB9: RESIDUAL, chain-wide: slow verification

At milestone verify, these criteria run:
- five full ratchet runs (5da0 #8 twice, 7964 #41 and #51, 7daa #68), at about 11.5 minutes each on this machine;
- `make test` three times;
- three `-race` runs;
- `make chart-precedence-reference`;
- several loops over `GOMAXPROCS` and `GOGC` settings.

That is well over an hour.

The forest-stage criteria (#41 and #51) are single runs, but the bound has wide headroom: the prototype read 0.63 and the bound is 0.90. The pu value, 1.09, was read while my other checks ran in parallel, so it is noisy, but it is red as it should be.

**Suggested action.** Accept, or merge 5da0 #8's second ratchet run into the verdict criterion that already compares `readings-total` across three after runs.

### PB10: RESIDUAL, 7964, 7c4a: a toy helper sits in the wrong package

These recognize-package tests are told to use `TestBuildReadsNoRefusedRule`'s toy "the way … `pinnedToy`" builds it:
- `TestPruneKeepsItemWithTransition`, in `recognize/judge_test.go`;
- `TestPruneNeverRemovesScannedSeed`, in `recognize/judge_test.go`.

`pinnedToy` is in `forest/precedence_pinned_test.go`, a test file of the `forest` package. A `recognize` test cannot call it.

**Suggested action.** Say that the toy is rebuilt in `recognize`, or that a shared helper is added.

### PB11: RESIDUAL, 7964, 5dbd: two issues are large

- **7964** carries the prune, the walk's deletion, four test rewrites, the golden, a re-baseline, two cost steps, four SQE tests and seven mutation proofs.
- **5dbd** carries the harness, three conversions, six SQE tests and six mutation proofs.

The one-commit rule ("Test + golden together") justifies 7964's shape. 5dbd could be split into the harness and the conversion.

**Suggested action.** Optionally split 5dbd. Leave 7964 whole.

## Not checked

- I did not run the heavy criteria: `make test`, `-race`, `make chart-precedence-reference`, and the ratchet-based criteria. I ran one ratchet on its own.
- I did not apply the prototype to test the post-prune claims, such as the six staying green or the 27 answer keys holding.
