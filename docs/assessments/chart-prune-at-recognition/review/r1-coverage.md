# crochet:review r1, chart-prune-at-recognition: coverage (prefix C)

Subject: `git diff 2992548e a5085fb0`, read in `/home/user/pvm/.claude/worktrees/p-review`. Code was run in a scratch worktree at a5085fb0, which has since been removed.

**No blocking findings.** Three residuals: C1, C2 and C3. No milestone stop is hit.

## Coverage table

| Decision clause / residual | Where satisfied | Verdict |
|---|---|---|
| §3.1 dead = refused into every predicting parent, advanced none, no transitions | `recognize/recognize.go` `(*builder).complete`: `refusedAny && !advanced && j.completed[state] && len(Transitions)==0`. Within the LHSs the lookahead can follow, every predicting parent is either advanced or refused, so "≥1 refused, none advanced" is the same condition (G2) | met |
| §3.1 remove before intern/cache; keep in dedup | `(*builder).prune`, called in `Recognize` after `settled`, before `relative`/`intern`/`slot`. `seen` is not touched, and nothing is added after the prune | met |
| §3.1 adds no item fact | `prune` only compacts `b.items` | met |
| §3.1 final at completion for `Chart.Sets`; same-set | `prune` returns an error for a dead `origin==pos` non-predicted item (`TestPruneSameSetCase`, `…IgnoresPredicted`, `…SkipsSlipper`) | met |
| §3.2 delete walk, `RuleRefused`+record, `Predicts`, `LeoLinkContext` | `forest/bycontext.go` deleted; `refuseRules`, `refusal.rule` and `RuleRefused` gone from `judge.go`; both accessors gone from `finished.go`; `link.ctx`, `leoAt` and `walk` gone from `forest.go`. Milestone criterion 6 passes | met |
| §3.3 keep per-parent records | `Chart.Refused`, `refuse`, `settled`, `keepRefused` kept; `forest.go` still reads `RefusedAt`/`Refused` | met |
| §5 the six differentials → superset + perl present + extras counted | `forest.ForestSuperset` (`forest/equality.go`). Each of the six calls it and logs its extras (run below): `TestForestEqualityCorpus` and `…CorpusJudgedRecognizer` 3 files/4 extras; `TestPrecedenceCorpusMatchesReference` T1 3/4; `TestForestEqualityGeneratedSentences` and `TestForestEqualityJudgedRecognizer` seed-44 3/3; `TestPrecedenceChainSentencesMatchReference` 3/3. "Perl present" works by inference, as A5 recorded: V1 ⊆ candidate, plus the oracle answer keys (README "Perl's reading survives") | met |
| §5 `TestBuildDropsAlternativeOfDeadContext` → kept + perl's reading kept | `forest/judged_test.go` `TestBuildKeepsAlternativeOfDeadContext`: V1 keeps the live rule alone, Build keeps both, superset holds, and the extras are pinned at 2 and 1 | met |
| §5 `TestBuildReadsNoRefusedRule` toy half "Same as the six" | `judged_test.go:200`: `ForestSuperset` logs "the toy's extras: alternatives=2". The perly half stays strict on `ForestDiff` and asserts the item is pruned | met |
| §5 `set-digest.golden` regenerate with reason, same commit; no-precedence golden fixed | Regenerated in `b426b3f8`, together with the prune and its tests. The commit message and a `TestSetDigestGolden` comment cite "Regenerate, with reason". `set-digest-noprecedence.golden`, `forest-digest.golden` and `resolved-forest-digest.golden` did not change (`git diff --stat` shows only `set-digest.golden`) | met |
| §6.1 README first; walk/`RuleRefused` out of forest section | Each code issue's README commit came first (`5255d284` before `b426b3f8`, and so on). The README has no `byContext`, `RuleRefused`, `LeoLinkContext` or `Predicts`. The prune and its soundness are in README ll. 2040–2118 | met |
| §6.2 guard + test | The `j.completed[state]` conjunct; `TestPruneNeverRemovesScannedSeed` (`recognize/judge_test.go`) | met |
| §6.3 same-set | Asserted impossible and pruned at set close, so both arms were done (A7/D8) | met |
| §6.4 remove counters | The prototype's `pruned`/`prunedNullable` are not in production (grep) | met |
| §6.5 optional bound | `buildAllocsPerTokenBound` 0.43 → 0.37 (0.3451 + 7.2%) | met |
| §6.6 quiet B A B A B A reading | `verdict/`: six runs, alternating, load1 0.81–0.98, before at 2992548e, after at f8c5c431 | met |
| §7 out of scope | Nothing from top-down context folding, deforestation or string-token classes is in the diff. `01a2200c-112e` is still pending and blocked by `01a243c1-8390` | met |
| D2, A9 exit | Verdict README `exit: met`, recomputed below | met |
| D3 readings key | `readings-total` in `main.go` `keys` and `verdicts.go`, not in `compare.go`'s gates; baseline 633019 | met (see C1) |
| D5, F2 sequencing | Chain edge 8390 → `01a2200c-112e` (`git zhi issue show`) | met |
| F3 no stop on extras | None in the criteria; `TestPruneHoldsExtrasDown` sets no bound | met |
| F5/D10/H2, G2, G3, H1, K5, A3, A2/D7 | README ll. 31–42 (V2 goal and anti-goal retired), 2040–2118 ("may", 19,245/3 files, "at least one parent", "stays marked seen", fourth condition, per (item, LHS), "What it replaces") | met; the 19,245 provenance gap is known |
| K3, D6, F4 | `verdict/` raw runs and meta; F4 keys table | met |
| A6 | Digest goldens unchanged; README states that "perl's parse among readings" means no pre-prune reading is lost | met |
| F1, A10 | `TestPruneHoldsExtrasDown` (pruned 3 vs NoPrune 591); README "What it replaces" | met |
| K8 | `cst-check.md` 2026-12-05 note | met |
| A4 | Six named in README "The six superset differentials"; the perl.git twins converted | met |
| A5 | README "Perl's reading survives"; oracle-wrong 0 | met |
| D4 | `ForestSuperset` tests (`TestForestSupersetReportsMissingAlternative`, `…CountsExtraAlternative`, `…CorpusReportsMissing` and others; all exist) | met |
| A8 | `TestBuildWalksNodeUnderSecondContext` retired (no Go reference; stated in the `b426b3f8` message) | met |
| K4 | `TestPruneLeavesExpectedUnchanged` (the 5-node sample is already known) | met |
| K6 | `b.dead` reset in `allowed` and in `prune`; counters gone | met |
| D9 | Allocation bound from five runs plus headroom; forest stage 0.6847 ≤ 0.90 | met |
| A11; D1, A1, K1, K2, K7, G1, K9 | Closed or released in assessment | n/a |

**Built but not authorised by the decision.**
- `Options.NoPrune` (C3).
- `set-reuse` re-baselined 0.704 → 0.694 (issue `01a2455a`, filed from a gate; this corrects pre-existing drift and is not an answer key).
- The `reportDiffs` routing (`01a24618`, test only).
- Exported `ForestSuperset`. This is §5's mechanism, beside the already-exported `ForestDiff`.

None of these is a stop.

## Milestone acceptance criteria (`git zhi verify … --dry-run`, 8 on the milestone body)

| # | Criterion | Result at a5085fb0 |
|---|---|---|
| 1 | exit recomputed from runs | ran: exit 0 |
| 2 | 27 answer keys identical across runs | ran: exit 0 |
| 3 | baseline answer keys unchanged from 2992548e | ran: exit 0 |
| 4 | oracle-wrong 0 after and baseline | ran: exit 0 |
| 5 | rewritten differentials and toy tests pass | ran in the scratch worktree: exit 0, 79 s. Its `-run` misses `TestPrecedenceCorpusMatchesReference` and `TestPrecedenceChainSentencesMatchReference` (already known as chain-review AL4). I ran both separately and both PASS |
| 6 | walk gone, chart builds | ran: exit 0 |
| 7 | readings-total printed, not gated | ran: exit 0 |
| 8 | `make test` | not re-run. a5085fb0's tree is identical to `3f83f77d`'s (`git diff --stat` is empty), where the 8390 runner recorded rc 0. f8c5c431 and 21a94810 are also recorded green |

All eight hold.

## Live documents

- **`/home/user/pvm/CLAUDE.md`.** The diff does not touch it. Nothing in the diff falsifies a claim it makes or completes work it describes as pending. Its build/test lists name `internal/parse`, `lower`, `psc` and `e2e`, and the diff changes none of them. Its "Markdown anywhere else is test data" covers `internal/chart/README.md` as before. No finding.
- **`internal/chart/README.md`** (rewritten in the delivery):
  - Every one of the 344 `Test…` names it cites exists as a `func` at a5085fb0.
  - It does not mention `byContext`, `RuleRefused`, `LeoLinkContext` or `Predicts`.
  - It cites none of the stale figures (4.862, 0.704, 0.43).
  - "Under every `Options` combination" still holds with `optionCombos` at 16.
  - The six/strict lists match the code: the strict tests still call `ForestDiff`, and the six call `ForestSuperset`.
  - The digest-golden, readings-total and verdict figures match `verdict/`.
  - No claim falsified and no pending work completed beyond what the gates already list (the 19,245 provenance and the "Status: waypoint 2" bullet are known). No finding.

## Verdict reading and rulings

**Exit computation.** I recomputed it from `run*-{before,after}.stdout`:

| Key | Before-minimum | After-median | After < before |
|---|---|---|---|
| `speed-ratio-aggregate-longlived` | 3.2069 (runs 3.2657, 3.2069, 3.2934) | 2.7416 (2.7416, 2.8043, 2.7258) | yes |
| `speed-stage-forest-aggregate-longlived` | 1.1088 (1.1576, 1.1591, 1.1088) | 0.6847 (0.6847, 0.6872, 0.6621) | yes |

- Each run's meta has exit 0.
- Before is at 2992548e; after is at f8c5c431.
- `git diff --name-only f8c5c431 a5085fb0` outside `docs/` is only `internal/chart/README.md`, so f8c5c431 is "pu with the milestone's code".
- The runs alternate in run number and start time, from 14:02Z to 15:02Z.
- The README's `exit: met` is correct.

**2026-11-28 rulings.**

| Ruling | How it was honoured | Status |
|---|---|---|
| "Perl's parse present, no bound" | No bound or stop on extras anywhere | honoured |
| "Test + golden together" | `b426b3f8` | honoured |
| "Superset + perl present" | The six, as above | honoured |
| "Accept, rewrite test" | `TestBuildKeepsAlternativeOfDeadContext` | honoured |
| "Drop the trailer" | 0 `Co-Authored-By` in the range | honoured |

**2026-12-05 rulings.**

| Ruling | How it was honoured | Status |
|---|---|---|
| "Same as the six" | Toy half on `ForestSuperset` | honoured |
| "Regenerate, with reason" | As above | honoured |
| "Aggregate and forest stage" | Both keys, before = 2992548e | honoured |
| "Prune first" | Chain edge; `01a2200c-112e` still pending | honoured |
| "Add a reported key" | Not gated; but see C1 on "sums the readings per statement" | honoured, with C1 |
| "Anchor the pattern" | All 9 count criteria use `^--- PASS: Test`; the one single-name count was left, as recorded | honoured |

No milestone stop is hit:
- answer keys unmoved;
- oracle-wrong 0;
- no verdict change;
- `Expected` per the 7964 gate;
- every differential and strict comparison green;
- cost bounds green under `make test`.

## Findings

### C1: RESIDUAL. `readings-total` counts a collapsed statement as one reading

- **Where:** `internal/chart/forest/readings.go` `countReadings` (`if c > CollapseAbove { r.Collapsed++; c = 1 }`), summed by `cmd/ratchet/verdicts.go` `measureVerdicts`.
- **Evidence:**
  - Reading the code: the real count `c` is computed and then replaced by 1 before `addSat`.
  - The baseline has `readings-collapsed 835`, so 835 statements each contribute 1 to the 633,019.
  - README l. 649 and the 5da0 issue Context both say "a collapsed one counted once". Refinement chose this deliberately; no review report in `chain-review/` or `assess/` mentions it (grep "counted once": no hits).
- **Grounds:**
  - The ruling says the key "sums the readings per statement". It is the only watch on the cost this decision accepts (D3).
  - Extra readings the prune leaves inside any of the 835 largest statements, where extras multiply most, are invisible to it.
  - This delivery's +2 comes from two inputs with small statements, so nothing is mis-stated today. The blind spot is for later readings.
- **Remedy:** either sum the real saturating count (the value is already computed), or say in the output contract and the verdict README that the key is blind above 2^10. Postmortem or follow-up.

### C2: RESIDUAL. The perl.git twins were not run after the prune by any recorded step

- **Where:** `cmd/ratchet/precedence_perlgit_test.go` (`TestForestEqualityPerlGit`, `TestPrecedencePerlGitMatchesReference`); `Makefile` `chart-precedence-reference`.
- **Evidence:**
  - `make test` does not include that target (chain-review r2-fresh2 noted this).
  - Its only criterion is on `01a243c1-7788`, which closed before `01a243c1-7964`.
  - The 7964, 7c4a and 7daa gate Records do not mention it.
  - I ran `T1_CORPUS=… make chart-precedence-reference` at a5085fb0: rc 0, "compared 620 of 620 files", "0 files carry extra alternatives, 0 extras in all", `extra-files=0 extras=0`. So the twins hold today.
- **Grounds:**
  - A4 says the twins "follow" the six.
  - The decision's same-set soundness argument cites perl.git.
  - The check that the forests changed over perl.git rested on a pre-prune run until this review.
- **Remedy:** for the postmortem, a forest-moving issue carries `make chart-precedence-reference` in its own criteria, or the milestone carries it.

### C3: RESIDUAL. `Options.NoPrune` is production surface the decision did not authorise

- **Where:** `recognize/recognize.go` `Options.NoPrune`. It is read only in `complete`; every other use is in tests (`fuzz_test.go`, `judge_test.go`, `forest/judged_test.go`).
- **Evidence:**
  - The decision §3 and §6 name no switch.
  - It entered at refinement as F1's carrier, and chain-review added the tests it moves (FR2).
  - `optionCombos` went from 8 to 16, so every "under every `Options` combination" reference test now runs twice as many combinations.
  - The README says it "does not restore the forest from before the prune".
- **Grounds:** this is authorised by the chain, not by the decision. It is an exported switch whose only purpose is a test's paired count, and under it `Build` reads a chart no production path makes. It is not a precedence off-switch, so the 2026-11-25 ruling is not engaged.
- **Remedy:** record in the postmortem that refinement widened the production API beyond the decision. Optionally move the seam behind a test-only hook in a follow-up.

**Counts: 0 BLOCKING, 3 RESIDUAL.**
