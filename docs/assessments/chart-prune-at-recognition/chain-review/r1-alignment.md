# chain-review round 1: alignment (AL)

Subject: milestone `chart-prune-at-recognition`, 9 issues. Decision `docs/plans/2026-12-04-chart-prune-at-recognition.md` read at origin/pu (`36508f0f`). Rulings read from `origin/docs/chart-prune-chain-refined` (`2e101ef5`), where the 2026-12-05 "exit, sequencing and readings key" entry is. The 2026-12-05 entry is not on origin/pu yet.

**Verdict: findings.** blocking: 1; residual: 6.

## How I read it

- `git zhi milestone show chart-prune-at-recognition --format json`. I split the body and the nine issue bodies into `prune-cr/al/`.
- `git show origin/pu:docs/plans/...`, the minute (copied in the milestone body), and `rulings.md` at the refined branch.
- `zcat` of the prototype diff, for `refusedAny` and `refuseRules`.
- `git grep` at origin/pu for every test, helper and symbol the chain names. All 29 test functions it names exist, each in the file the chain gives, and so do the helpers (`ForestDiff`, `compareForests`, `forestDiffer`, `reportForests`, `compareProduction`, `sentenceDiffs`, `reportDiffs`, `sentencesMatchReference`, `productionAgainstReference`, `chainSentences`, `operatorSentences`, `samplePaths`, `collapseCorpus`, `measureVerdicts`, `chartResult`, `mayNotRise`, `judgement.completed`, `semiAt`, `allowed`, `buildAllocsPerTokenBound = 0.43`, `-recognize.update-set-digest`).
- `git zhi issue show 01a2200c-112e`: `pending`, no edges, alone in open milestone `chart-string-token-class`.
- `git zhi issue edit --help`: `--block`, `--after` and `--before` exist.

## Coverage: decision §3, §5 and §6

The decision has 18 requirements. 16 are fully covered and 2 are partly covered (§3.2's record, and §6.1).

| # | Requirement | Delivered by | Status |
|---|---|---|---|
| 3.1a | Dead = refused, advanced no parent, no transitions | 7964 Context 1, step "Behaviour-change protocol"; criteria `TestPruneKeepsItemWithTransition`, `TestPruneKeepsAcceptingItem` | covered (wording, AL2) |
| 3.1b | Removed before the set is interned or cached | 7964 ("once the set is closed, before it is made relative, interned or cached"); 7daa (set close); `TestPruneDoesNotLeakAcrossInputs` | covered |
| 3.1c | Kept in dedup / seen | 7964 ("stays marked seen"); 8390 G3 criterion | covered |
| 3.1d | Adds no item fact | 7964 ("take the prototype's dead/prune form") | covered, by design; no criterion |
| 3.2a | Delete `forest/bycontext.go` | 7964 criterion 1; milestone "walk is gone" | covered |
| 3.2b | Delete `Chart.RuleRefused` **and its record** | 7964 criterion 1 (`RuleRefused`) | **partial** (AL3) |
| 3.2c | Delete `Predicts` and `LeoLinkContext` | 7964 criterion 1 (`-w Predicts`, `LeoLinkContext`) | covered |
| 3.3 | Keep the per-parent records | 7964 Context 2 ("Keep `Chart.Refused` and `RefusedAt`"); `alt` reading them keeps the forest compiling | covered |
| 5a | The six differentials become superset + perl present | 5dbd (3), 7788 (3, plus perl.git twins), 7964 criterion "six … after the prune" | covered |
| 5b | `TestBuildDropsAlternativeOfDeadContext` rewritten: kept, perl's reading not removed | 7964 step, renamed `TestBuildKeepsAlternativeOfDeadContext`; criterion | covered |
| 5c | `TestBuildReadsNoRefusedRule` toy half becomes the superset check | 7964 step; criterion | covered |
| 5d | `set-digest.golden` regenerated in the prune's commit, with the reason; no-precedence golden unmoved | 7964 step and the one-commit criterion; `git diff --quiet 2992548e` on the no-precedence golden | covered |
| 6.1 | README first: the prune, why it is sound; walk and `RuleRefused` out of the forest section | the README-first step of every issue; 7964 (walk out); 8390 (soundness, rewritten whole) | **partial** (AL5) |
| 6.2 | Guard, pinned by a test | 7c4a `TestPruneNeverRemovesScannedSeed` plus a mutation proof | covered |
| 6.3 | Same-set case asserted or deferred | 7daa (both: asserted, and pruned at set close) | covered |
| 6.4 | Remove the diagnostic counters | 7964 criterion 2 (`prunedNullable`, `r\.pruned`; the prototype's fields are `b.r.pruned` and `b.r.prunedNullable`) | covered |
| 6.5 | Optionally tighten `buildAllocsPerTokenBound` | 7964 (five runs plus 5–10% headroom, `< 0.43` criterion) | covered (made mandatory, per D9) |
| 6.6 | Quiet interleaved B A B A B A reading | 808c | covered |

§7 (out of scope): nothing in the chain folds context pairing into Build, deforests, or touches token classes. The one write outside this milestone is 8390's appended paragraph on `01a2200c-112e`, which leaves its criteria alone. That matches the ruling "whose criteria are reworked afterwards".

## Coverage: milestone-level acceptance criteria (8)

| Criterion | Delivered by |
|---|---|
| Exit (after-median < before-minimum on both keys; three runs a side; before at `2992548e`) | 808c (same command, positive 1) |
| Verdict runs hold the same 27 answer keys | 808c (positive 2); 7964 re-baseline stop |
| Baseline's 27 answer keys unchanged from `2992548e` | 7964 (positive "27 answer keys"); 5da0 (one-line criterion) |
| `oracle-wrong` 0 in after runs and baseline | 808c (positive 3) |
| Rewritten differentials and toy tests pass | 5dbd, 7788, 7964. 7964 renames one test and edits this criterion. It runs only part of the six (AL4) |
| Walk is gone | 7964 (stricter: it also covers `LeoLinkContext` and `Predicts`) |
| `readings-total` printed and not gated | 5da0; 808c (positive 4) |
| `make test` | every issue's close step |

All 8 have a carrier.

## Coverage: the residual mapping (40 identifiers)

I checked the minute's list against the table: 6 settle + 11 wording + 7 evidence + 9 tests + 7 released = 40, one row each. 32 are carried and 8 need no carrier, as the table says. I then looked for each named carrier in the named issue:

- **Present as claimed (35 of 40):** D2, D3, A9, F3, F5/D10/H2, A11, G3, H1, K5, A3, A2/D7, K3/D6, A6, F4, F1, A10, K8, A4, A5, D4, K4, K6, A7/D8, D9, and the 7 released.
  - K8: `cst-check.md` is on origin/pu, so 8390's step applies.
- **Present but weak (5 of 40):**
  - G2: 7964's wording contradicts its own mapping row (AL2).
  - D5 and F2: carried only by a note written in the last issue (AL1).
  - A8: the test's retirement is a step with no criterion (AL6).
  - A9: its "answer key moving" stop is carried, but see AL3 for the record.

## Coverage: the three 2026-12-05 rulings

| Ruling | Delivered by | Status |
|---|---|---|
| Exit: "Aggregate and forest stage" | 808c; milestone exit criterion; the Design Rationale's "unmet: stop" | covered |
| Readings key: "Add a reported key" (sums readings per statement, reported, not gated) | 5da0 (`Readings.Total` sum, absent from `compare.go`, baseline line) | covered |
| Sequencing: "Prune first", this milestone lands before `01a2200c-112e` | 8390 step (body note, appended last) | **weak** (AL1) |

## Scope compliance

Every issue traces to §3, §5, §6, a ruling or a mapped residual. These are not in the decision's text, but each is traced in Records:

- `recognize.Options.NoPrune` is a production switch the decision never names. It is traced to K4 (`TestPruneLeavesExpectedUnchanged`) and F1 (`TestPruneHoldsExtrasDown`), and it follows the existing `NoCache`/`NoLookahead`/`NoLeo` pattern. I raise no finding.
- The perl.git twins `TestForestEqualityPerlGit` and `TestPrecedencePerlGitMatchesReference` are converted although the ruling names "the six". The A4 row records this as "the twins follow them". They are the same comparisons over another corpus, so I read it as inside the ruling. Note that it sits beside 5dbd's own rule that widening goes to perigrin.
- The 0.90 forest-stage cost criterion in 7964, and the hardening of 808c's driver (refusals, quiet deadline), are traced to D9 and §6.6.

Dependency direction:
- 5da0 → 7964 holds, because 7964's re-baseline moves `readings-total`.
- 5dbd → 7788 → 7964 holds: superset before prune, recorded as a departure.
- 7964 → 7c4a → {7daa, 7f04} holds: 7daa edits the same dead-item test, and 7f04 needs `NoPrune`.
- → 808c → 8390 holds.
- One edge is missing: AL1.

## Findings

### AL1. BLOCKING. Issue `01a243c1-8390` (and the chain as a whole): the sequencing ruling has no mechanical carrier until the last issue

- **Evidence:**
  - `git zhi issue show 01a2200c-112e --format json` shows it `pending`, with `blocks: None`, `blocked_by: None`, in open milestone `chart-string-token-class`. Nothing stops it being picked today.
  - The only carrier of "Prune first" is 8390's step, which appends a paragraph to that issue's body. 8390 is last in the chain and depends on 808c.
  - 8390 also says "If the exit was unmet, the milestone has stopped and this issue does not start". On an unmet exit, then, the sequencing note is never written at all.
  - `git zhi issue edit --help` shows `--block <ref>` and `--before <ref>`, so the CLI can express the order as an edge.
- **Why blocking:** the ruling "this milestone lands before `01a2200c-112e`" binds. As refined, the chain does not deliver that order. It only records it after the fact, and on the stop path it never records it.
- **Suggested action:** at refinement, not in 8390, make `01a2200c-112e` depend on this milestone's last code issue (for example `git zhi issue edit 01a243c1-808c --block 01a2200c-112e`, or `--block` from 8390), or append the sequencing paragraph now.
  - Keep 8390's step as the place that confirms the note, or drop it.
  - Update the D5/F2 rows of the mapping to name the edge.
  - If cross-milestone edges are unwanted here, the orchestrator should say so in Records and still append the note before execute starts.

### AL2. RESIDUAL. Issue `01a243c1-7964`: its dead-item condition contradicts the code it says to take, and the G2 row

- **Evidence:**
  - 7964's Context 1 says "some LHS of it was refused **into every parent** that predicted it". The G2 row says "the core issue keeps the prototype's `refusedAny` condition".
  - In the prototype (`zcat prototype.diff.gz`, `complete`), `refusedAny = true` is set on any single `b.refuse(...)` or `refuseAll`. That is "refused into at least one parent".
  - 8390's README wording is "refused into at least one parent … advanced none", and a negative criterion forbids "refused into every parent".
  - 7c4a's `TestPruneJudgesPerLHS` setup also says "one LHS is refused into every parent".
- **Suggested action:** reword 7964's Context 1 to the `refusedAny` form ("at least one LHS was refused into some parent that predicted it, and no LHS advanced one"), so that the implementing worker and the README say the same thing.

### AL3. RESIDUAL. Issue `01a243c1-7964` (and the milestone Context): the rule-level record is attributed to the wrong function, and its removal is not checked

- **Evidence:** at origin/pu, `recognize/judge.go`:
  - `refuseRules(state, lhs, origin)` writes the rule-level records (`refusal{…, parent -1, rule r}`);
  - `refuseAll` writes per-parent records only;
  - the prototype deletes `refuseRules` and its call at `recognize.go:505`.
- The chain says "`Chart.RuleRefused`, with the rule-level record that **`refuseAll`** writes". The milestone's File Structure says "`refuseAll` stops recording rule-level refusals".
- 7964's criterion and the milestone's criterion grep only `RuleRefused`, `byContext`, `LeoLinkContext` and `Predicts`. So `refuseRules`, and the `rule` field of `refusal`, could survive while every criterion passes. Decision §3.2 says "and its record".
- **Suggested action:**
  - name `refuseRules` and the `refusal.rule` field in 7964's Context 2;
  - add `-e refuseRules` to 7964's first positive criterion;
  - correct "refuseAll" in the milestone's File Structure.

### AL4. RESIDUAL. Milestone criterion "The rewritten differentials and toy tests pass" runs only part of the six

- **Evidence:** its `-run "ForestEquality|^TestBuildReadsNoRefusedRule$|^TestBuildDropsAlternativeOfDeadContext$"` does not match `TestPrecedenceCorpusMatchesReference` or `TestPrecedenceChainSentencesMatchReference`. Its PASS loop checks 3 of the six differentials, not `TestForestEqualityJudgedRecognizer`.
- 7964's criterion "The six differentials pass as superset checks after the prune" does cover all six. The gap is at the milestone boundary only.
- **Suggested action:** widen the regex to `ForestEquality|MatchesReference|…` and list all six in the PASS loop. 7964 already edits this criterion for the rename, so it can make this change in the same edit.

### AL5. RESIDUAL. §6.1 "README first … why it is sound" lands in the last issue

- **Evidence:** 7964's README-first step adds only "the judged recognizer prunes dead completions from a node's set". The soundness argument and the four conditions arrive in 8390, after 808c. So for five issues pu carries a prune whose README text says nothing on why it is sound.
- The milestone's convention ("minimal correction first, whole rewrite last") is a reasonable reading of "README first". It is weaker than §6.1 as written.
- **Suggested action:** extend 7964's README step by one sentence on soundness. The item is complete, it awaits nothing, and its origin set is closed, so no later step can advance it. It stays marked seen. The other conditions are then 7c4a's and 7daa's edits.

### AL6. RESIDUAL. Issue `01a243c1-7964`: the A8 retirement has no criterion

- **Evidence:** the step "Delete `TestBuildWalksNodeUnderSecondContext`" has no criterion. `git grep` shows the test in `forest/judged_test.go` at pu. If it no longer needs the deleted symbols, leaving it in place fails nothing. Only 8390's README grep mentions the name.
- **Suggested action:** add `sh -c '! git grep -n "func TestBuildWalksNodeUnderSecondContext(" -- internal/chart'` to 7964's criteria.

### AL7. RESIDUAL. The 2026-12-05 exit, sequencing and readings-key ruling entry is not on origin/pu

- **Evidence:** `git diff origin/pu origin/docs/chart-prune-chain-refined --stat` shows `rulings.md | 10 ++`. Issues 5da0, 808c and 8390, and the milestone, cite that entry as being in `rulings.md`.
- **Suggested action:** merge `docs/chart-prune-chain-refined`, or the rulings commit alone, to pu before execute starts. Otherwise the first issue's README cites a ruling that pu does not hold.
