# chain-review round 2: fresh2 (FR), `chart-prune-at-recognition`

**Verdict: findings, all residual.** blocking held: 0 (I raised none in round 1); promoted: none; new: 5 residual (FR1 to FR5).

## What I ran

- Read the milestone and all nine issues through `git zhi milestone show` and `git zhi issue show … --format json`. Read `01a2200c-112e` too.
- `git fetch origin pu`. origin/pu is now `6ed072d4`. `git diff --stat 2992548e 6ed072d4 -- internal/ Makefile` is empty, so for code it is still `2992548e`.
- Worked read-only in a scratch worktree at `6ed072d4`, `prune-cr/wt-fresh2`. I have since removed it.
- `git zhi verify chart-prune-at-recognition --dry-run`: 102 commands. None of them contains `01a2200c` or `01a243c1`.
- Used `git grep` and `sed` over `internal/chart` for every helper, test, gate and golden the chain leans on. Details are under each finding.
- I did not run `make test`, the ratchet, or the prototype.

## Round-1 blocking findings: does the repair answer them?

Only AL and PB can release these. My view:

- **AL1: answered.**
  - `git zhi issue show 01a2200c-112e --format json | jq .blocked_by` gives `["01a243c1-8390-…"]`.
  - `112e`'s body now ends with the "Sequenced after `chart-prune-at-recognition`" paragraph, outside any `- [ ]` line, so verify extracts nothing from it.
  - The note is written now, so the stop path no longer loses it. On an unmet exit, 8390 never starts and `112e` stays blocked. That is the right state for "stop and report to perigrin" under "Prune first".
- **PB1: answered.**
  - The dry-run has no command keyed on an issue id.
  - 8390's body names `01a2200c-112e` only in prose, in the sequencing step, not in a criterion.

## Is the chain good enough to execute?

**Coverage.** I agree with AL's table. All 18 requirements of decision §3, §5 and §6 have a carrier. So do the 8 milestone criteria, the 40 residual identifiers and the three 2026-12-05 rulings. Those rulings are now on origin/pu: `rulings.md` lines 287–291 hold "Aggregate and forest stage", "Prune first" and "Add a reported key".

**Plan quality.** I looked for the four defects round 2 asked about and found none that blocks.

### Can every issue go green at its own commit?

- **README-first commits.** Each issue commits its README edit before its code. Only one test reads `internal/chart/README.md`: `TestPrecedenceShortcutStated` in `forest/precedence_statefree_test.go`. It reads only the shortcut sentence in the precedence section. A README row or a test name added ahead of its code therefore reddens nothing. That covers 5da0's `readings-total` row, 7964's rename and 7c4a's `NoPrune`.
  - 7964 edits the paragraph that holds the shortcut sentence, at README line 3152 (`TestBuildDropsAlternativeOfDeadContext`). The worker must keep "An alternative kept in one context is kept in all".
- **Symbols the prune deletes.** `git grep -nw RuleRefused LeoLinkContext Predicts byContext refuseRules` finds them only in:
  - `forest/forest.go` (320, 406, 462);
  - `forest/judged_test.go` (184, 186, 221);
  - `recognize/finished.go`;
  - `recognize/judge.go`;
  - `recognize/recognize.go:505`.

  All of these are in 7964's paths. No other test file breaks.
- **Make targets.** `make test` is `go test ./... && make chart-absence-reference`. It does not run `make chart-precedence-reference`, so the perl.git twins and `TestSet1626NeverReachedPerlGit` are seen only by 7788's own criterion, which runs again at milestone verify.
  - The set-1626 observer names its terminal set by its members (`newPairObserver`), not by a chart set id. Pruning cannot renumber what it observes.
- **Ratchet gates.** The keys the ratchet gates are `mayNotRise` and `mayNotFall` in `compare.go`. Neither holds `items-per-token`, `set-reuse` or `readings-total`. The prune's re-baseline therefore cannot make the ratchet exit non-zero. That matters for 7daa's "the ratchet exited 0" criterion and for 808c's "every run exited 0".

### Criteria green on pu that should be red

Beyond PB2, PB3 and PB4, one more: the milestone criterion "The rewritten differentials and toy tests pass" is green on pu. PB measured rc 0. That makes the Design Rationale's "the Acceptance Criteria below are the red-today gate" true of the set but not of each line. See FR3.

### Missing dependencies on shared files

| File | Issues that edit it | Order |
|---|---|---|
| `baseline.txt` | 5da0, 7964 | 5da0 → 7964 |
| `set-digest.golden` | 7964; 7c4a, optionally | 7964 → 7c4a |
| `recognize/recognize.go`, `recognize/judge_test.go` | 7964, 7c4a, 7daa | sequential |
| `forest/judged_test.go` | 5dbd, 7964, 7f04 | sequential |

The README is the only file that issues running in parallel both edit:
- 5da0 and 7788 both edit the output-contract section, at README lines about 556 to 614 and 516. These are about 40 lines apart, so the merge is textual, not semantic.
- 7daa and 7f04 may both touch the prune sentences, and 7f04's edit is optional.

No edge is missing.

### Test edits without their golden

There are two goldens, and each travels with its change:
- `set-digest.golden` is regenerated in 7964's prune commit, and the one-commit criterion holds it there.
- If 7c4a adds `NoPrune` to `digestOptions`, it adds the golden's lines in the same commit, as its own text says.

The ratchet has no output golden. `checkpoint3.txt` names `readings-collapsed`, but no test reads it.

## Residual rows from round 1

None is promoted. For each row: my position, and any evidence I add.

| Row | Position | Evidence or comment |
|---|---|---|
| AL2 | concur, residual | 7964 contradicts itself: Context 1 says "refused into every parent", but its own mutation step says "at least one LHS refused". Either reading yields a superset forest, so it is not a correctness break. |
| AL3 | concur, residual | Confirmed: `refuseRules` (`judge.go:267`, called at `recognize.go:505`) writes the rule-level record, not `refuseAll`. Partly mitigated: `refuseRules`'s doc comment (`judge.go:266`) names `Chart.RuleRefused`, so 7964's `git grep -nw RuleRefused` criterion forces the worker to touch that function. |
| AL4 | concur, residual | |
| AL5 | concur, residual | |
| AL6 | concur, residual | |
| AL7 | **moot now** | The 2026-12-05 entry is on origin/pu `6ed072d4`, at `rulings.md:287–291`. |
| PB2 | concur, residual | One addition: 7c4a's "The guard moves no existing line of `set-digest.golden` after the prune commit" diffs `$c..HEAD`, so it is a moving baseline, not one of the fixed-commit false positives. See FR4. |
| PB3 | concur, residual | Milestone verify does pin the prune directly, through 7c4a's `TestNoPruneKeepsDeadItem` and 7f04's `TestPruneHoldsExtrasDown`. Only 7964's own gate is weak. |
| PB4 | concur, residual | |
| PB5 | concur, residual | |
| PB6 | concur, residual | |
| PB7 | concur, residual, with evidence | A concrete red test 7c4a will move: `TestOracleCatchesSkewUnderOneOption` (`recognize/fuzz_test.go:559`) fails with "Options has %d switches and optionCombos covers 3" once `NoPrune` is added. `optionCombos` must go from `range 8` to `range 16`, and its `shortcut:` comment says so. The step "include it in the fuzz target's option combinations" covers the fix, so this is not blocking. See FR2. |
| PB8 | concur, residual | |
| PB9 | concur, residual | |
| PB10 | concur, residual, with remedy | `recognize/judge_test.go:31` already has `precToy(tb, levels, rulePrec, refused, statements...)`, the recognize-package counterpart of `pinnedToy`, along with `opToy`, `powToy` and `fixtureToy`. Name it in 7964's and 7c4a's steps. |
| PB11 | concur, residual | |

## New findings

### FR1. RESIDUAL. 8390: leftovers of the round-1 repair

**Evidence.** In `git zhi issue show 01a243c1-8390 --format json`:
- The title still reads "… and record sequencing".
- Under the sequencing checkbox, which says "This needs no step here", an orphan line remains: "4. Show it again, and confirm the original text is unchanged and the paragraph is at the end." It is item 4 of a procedure that was removed.

A worker may read it as an instruction to re-check `01a2200c-112e`'s body.

**Suggested action.**
- Retitle the issue: "Rewrite the chart README's prune, forest and ratchet sections".
- Delete the orphan line.
- Consider making the sequencing bullet prose rather than a `- [ ]` step, since there is nothing left to tick.

### FR2. RESIDUAL. 7c4a: adding `Options.NoPrune` turns an existing test red, and the issue does not say so

**Evidence.**
- `recognize/fuzz_test.go:559–561`: `TestOracleCatchesSkewUnderOneOption` fatals unless `reflect.TypeOf(Options{}).NumField() == 3`.
- `optionCombos` (`fuzz_test.go:392–400`) is hard-coded to 3 bits. Its `shortcut:` comment says "a new Options field needs a bit here, and the count raised to match". `slipper_test.go:55` iterates over it too.
- 7c4a has no "Tests this change moves" list (PB7), so this test does not appear in it.

**Suggested action.** In 7c4a, name `TestOracleCatchesSkewUnderOneOption` and `optionCombos` (16 combinations) as the expected red, fixed in the same commit. Optionally add a criterion that the oracle test passes.

### FR3. RESIDUAL. Milestone: "the Acceptance Criteria below are the red-today gate" is true of the set, not of each line

**Evidence.**
- PB ran the differentials criterion on pu: rc 0.
- "The committed baseline's 27 answer keys are unchanged" and `make test` are also green today, by design.
- The red-today lines are the exit, the walk, the readings key, `oracle-wrong` and the 27-key verdict check. The last three need the verdict files.

**Suggested action.** Reword the sentence to "these criteria, taken together, are red today; the differentials, baseline-key and `make test` lines are guards". Or prefix those three lines with `guard:`, to match PB2.

### FR4. RESIDUAL. 7c4a: the set-digest criterion reads a moving baseline

**Evidence.**
- The criterion is `git diff "$c" HEAD -- internal/chart/recognize/testdata/set-digest.golden | grep "^-[^-]"`, where `$c` is the commit that deleted `bycontext.go`.
- Any later, legitimate regeneration of the golden turns it red on a re-verify. `01a2200c-112e`, sequenced right after this milestone, plans to "regenerate the tables … with any digest goldens they move".

**Suggested action.** Bound the diff to 7c4a's own work. For example, let `g` be the commit that adds `func TestPruneNeverRemovesScannedSeed` (`git log --format=%H -S "func TestPruneNeverRemovesScannedSeed" | tail -1`) and diff `"$c" "$g"`.

### FR5. RESIDUAL. 5dbd: the "every other comparison stays strict" list leaves out some differentials and helper callers

**Evidence.** `git grep '^func TestForestEquality'` lists tests that 5dbd's strict list leaves out:
- `TestForestEqualityUnionShortcut`. It is strict, uses V1's recognizer, and the prune does not touch it.
- `TestForestEqualityHarnessesUseCandidate`. It calls `sentenceDiffs(tab, srcs)` directly (`forest/equality_test.go`). Once `sentenceDiffs` takes its mode from its caller, this call must choose one.

Neither would go red. The prototype's red list is nine, and neither is on it. The list is meant to be complete, though, and a worker changing `sentenceDiffs`'s signature meets a caller the issue does not name.

**Suggested action.**
- Add `TestForestEqualityUnionShortcut` to the strict list.
- Say that `TestForestEqualityHarnessesUseCandidate` calls `sentenceDiffs` in either mode, since a refusing candidate is a verdict difference in both.

## Not checked

- I did not apply the prototype or run any heavy criterion: `make test`, the ratchet, `-race`, or `make chart-precedence-reference`.
- I did not confirm that the prune keeps V1's alternatives in V1's relative order, which `ForestSuperset` requires. The decision's §4 states the extras as strict supersets, and 7964's behaviour-change protocol would report a red differential. But on F1's 591 NoPrune forests, which 7f04 requires to have no diff, nobody has measured it.
