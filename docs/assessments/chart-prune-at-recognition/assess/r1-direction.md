# r1 — participant direction (prefix D)

**Recommendation: modify.** Revision assessed: `2992548e` (scratch worktree; the main checkout sits at an older `c383f861` and does not hold the subject).

The direction is right and I would not want it rejected or re-sequenced. One finding is blocking by the letter of the test (D1, a claim about the rulings that the rulings file does not support); it is a one-sentence repair. Everything else is residual, but D2–D4 are the residuals I would not let refinement start without.

`paad:pushback` (v2.1.0) loaded but is interactive — one issue at a time awaiting a decision, and it writes under `paad/` — which the brief's read-only, non-interactive terms rule out. Its lenses are applied inline below (reality check, scope shape, contradictions, feasibility, scope imbalance, omissions, ambiguity, security). No `paad/config/` exists.

## Axis 1 — codebase (light; not my weight)

- The prototype still applies at the assessed revision: `zcat docs/assessments/chart-prune-at-recognition/prototype.diff.gz | git apply --check` is silent at `2992548e`. `git log 3671ebda..2992548e -- internal/chart` shows only two README commits, so §4's "pu 3671ebda" baseline is the chart code under assessment.
- The things §3.2 deletes exist: `internal/chart/forest/bycontext.go`, `RuleRefused` (`recognize/judge.go`, `recognize/finished.go`, `forest/forest.go`), and the three tests §5 names (`forest/judged_test.go`: `TestBuildDropsAlternativeOfDeadContext`, `TestBuildWalksNodeUnderSecondContext`, `TestBuildReadsNoRefusedRule`).
- Diff shape: 62 insertions, 222 deletions over six files. The production change is small and net-negative.
- Not run by me: the prototype's tests, the ratchet, or any timing. I rely on `cst-check.md` and leave reproduction to the codebase participant.

## Axis 2 — architecture (light)

- The ruling the plan leans on is real and says what §2 says: `rulings.md`, "2026-11-28, after close: what a difference from RD or V1 means", and `internal/chart/README.md` "What a difference means" (line 3058). "A decision that makes forest equality its stop … still binds within its milestone" supports §2's last paragraph; chart-perly-w4 is closed.
- The plan retires V2's fourth goal and third anti-goal (forest equals V1's) for future work, but says only "Follows". See D7.

## Axis 3 — direction

**Is it the right problem?** Yes. The postmortem's first "What Didn't Work" is that 3282 doubled the forest stage and nothing saw it; its first puzzle is that a stage can worsen indefinitely while the aggregate exit holds. This plan is the direct repair. A detail the plan does not use and should: `internal/chart/testdata/ratchet/baseline.txt` still reads `speed-stage-forest-aggregate-longlived 0.6496` and `alloc-per-token-forest 0.063`, and the prototype reads 0.6297 and 0.062. The prototype returns the forest stage to its pre-V2 level, not merely "faster than pu".

**Is it the right move?** Yes. "The recognizer knows at completion what the walk rediscovers" is the same argument V2 itself made against Constrain (V2 §1: "the judgement still runs as a separate pass over a fully built forest"). Deleting the second pass finishes V2's own intent rather than starting a new one. Nothing outside `internal/chart` consumes the forest (cst-check, "What 'the CST' is here"), so the blast radius is the spike.

**Against the string-token class fix (`01a2200c-112e`, pending, milestone `chart-string-token-class`).** I read the issue through `git zhi issue show`. It removes 32,127 of 57,455 ambiguous nodes (56% of ambiguity) and about 97% of `readings-collapsed`. It does not make this plan redundant: the walk's cost is per reachable node (98% of nodes, 99% of alternatives), not per ambiguous node, so cutting ambiguity leaves the walk nearly whole. Neither blocks the other. But they are not parallel-safe: both regenerate digest goldens, both move `alloc-per-token-forest` and Build's allocation bound, the issue re-baselines the ratchet, and §6.6's B A B A B A reading needs a base that holds still. My order: **prune first**, because its evidence is a diff against today's chart code and decays with every chart commit, while the issue is self-contained and re-measures by its own steps. Either order works; what must not happen is both in flight, or the second landing on the first's stale numbers (D5).

**Against deforestation (§7).** Prune-at-recognition is a precondition, not a competitor: a CST built directly over deterministic spans has no forest for a post-pass to walk, so the recognizer must be the only judge. Nothing should be sequenced ahead of this plan on that account. One cost to name now rather than later: §3.2 deletes the rule-level refusal record, and a direct builder is the consumer most likely to want "this rule was refused in a state that stayed live" (the rule-168 case). That is an argument for the deforestation decision to make when it comes, not for keeping the record now.

**Agent autonomy.** This is where the plan is thinnest. V2 had "Exit and Stops" (§7), ruled by perigrin ("Relative only"); this plan has neither. See D2.

**Is the speed claim adequately hedged?** Mostly. §4 says the timings are single-session rough figures, and §6.6 puts a quiet interleaved reading before the claim is recorded. Three gaps: the claim itself is never stated (D2), the raw runs are not in the evidence directory (D6), and §1's "56% of Build's CPU" sits beside §4's measured −42.8% of Build with no account of the gap (D6). The margin (−16% aggregate, −44.7% forest stage) is far outside the between-session spread visible in the record (before-minimums of 3.2143 and 3.3255 on the same V1 commit), so I do not think the conclusion is at risk — only its statement.

## Findings

### D1 — BLOCKING (narrow) — §5 claims a ruling the record does not hold
- **Where:** §5, lead sentence "perigrin ruled on these on 2026-11-28", over four bullets.
- **Evidence:** `rulings.md`, "2026-11-28, after close: the prune-at-recognition prototype's tests", has exactly two bullets: the six differentials and `TestBuildDropsAlternativeOfDeadContext`. `grep -n TestBuildReadsNoRefusedRule docs/assessments/chart-precedence-v2/rulings.md` returns nothing. The golden bullet rests on a real but general ruling ("Test + golden together").
- **Grounds:** the brief: only perigrin's words are rulings; a false claim about the rulings is blocking. `TestBuildReadsNoRefusedRule`'s toy-half rewrite is the author's extension by analogy, presented as ruled.
- **Remedy:** say so — "ruled" for bullets 1–2, "follows the same ruling by analogy; not separately ruled" for bullet 3 — or get the ruling. If the other participants read the lead sentence as loose rather than false, I would not hold the round on it.

### D2 — RESIDUAL (must precede refinement) — no exit and no stops
- **Where:** whole document; §6.6 "before the speed claim is recorded as met".
- **Evidence:** no section states which key, which comparison or which threshold is "met". V2 §7 stated all three and listed six stops.
- **Grounds (Y because Z):** whoever runs the reading decides what passing means, and every surprise during execution is either escalated to perigrin or silently absorbed, because nothing says which. The postmortem's "Where A Human Had To Act" list is made of exactly such undefined cases.
- **Remedy:** reuse the ruled form: after-median below before-minimum on `speed-ratio-aggregate-longlived`, **and** on `speed-stage-forest-aggregate-longlived` (the postmortem's puzzle is that the aggregate alone lets a stage rot). Stops: a V1 alternative missing anywhere; an answer key or a verdict moving; `Expected` output changing; the count of inputs with post-resolve extra readings exceeding the two known; the exit unmet. Each stop is a line an agent can act on without asking.

### D3 — RESIDUAL (must precede refinement) — the cost this plan accepts is tracked by no key
- **Where:** §2 "tracked by keys such as `readings-collapsed`"; §3 "§4 measures it".
- **Evidence:** cst-check §2: "No key sees the two extra-reading inputs … the reading **total** is not a key." `baseline.txt` has `readings-collapsed` and no reading or alternative total. §4's 633,017 → 633,019 came from a scratch test "never committed, removed with the worktrees".
- **Grounds:** once the six differentials stop failing on extras, a later change that adds thousands of spurious alternatives passes every gate until some statement crosses 2^10. That is the postmortem's "cost was out of sight until late" rebuilt on purpose. §2's sentence is the ruling's wording and true in general; it is not true of this change's cost.
- **Remedy:** the decision commits to a reported ratchet key for it (reading total over the corpus, or extra-alternatives-over-V1), recorded at 633,019 or 2 inputs. Reported, not bounded, keeps faith with "Perl's parse present, no bound".

### D4 — RESIDUAL — §5 is the large work and is specified least
- **Where:** §5 first bullet.
- **Evidence:** "the six" are named by five nouns in both the plan and the ruling; the tree has some thirty `TestForestEquality*` functions across `internal/chart/forest_equality_test.go`, `forest/judged_test.go`, `forest/reduceside_test.go`, `forest/equality_test.go`, `cmd/ratchet/…`. Only two fail on the prototype (cst-check §4). `ForestDiff` (`forest/equality.go`) compares "each reachable node's kept alternatives in order"; a superset mode is new harness code, and the harness's own can-it-fail tests (`TestForestEqualityDetectsPerturbation`, `…CorpusReportsDifference`, `…RefereeReportsADifferingCandidate`) need superset counterparts.
- **Grounds:** (a) scope imbalance — the test and harness rewrite is plausibly larger than the 62-line production change, and §6 does not list it. (b) "perl's reading survives" has no stated operational form: perl's reading is known only at oracle sites, and seed-44 sentences have none, so an implementer either writes a check that cannot fail (six of seventeen reopens last milestone) or builds a perl harness nobody scoped. If it means "implied by the V1 superset plus `oracle-wrong` 0", say that.
- **Remedy:** name the six by function; state check 2's form; add the README's "forest-equality differential" section to §6.1's doc-first list, since the plan changes what that section says.

### D5 — RESIDUAL — sequencing against `01a2200c-112e` is unstated
- **Where:** §7, third bullet.
- **Grounds:** see Axis 3. Run in parallel, the two collide on goldens, bounds and the timing base; run blind in series, the second inherits stale figures.
- **Remedy:** one sentence: serial, prune first (or the reverse, chosen), and the second re-measures §4 or its re-baseline against the first.

### D6 — RESIDUAL — timing evidence is not in the repository and two figures do not reconcile
- **Where:** header "the second prototype run"; §1 table; §4 table.
- **Evidence:** the evidence directory holds `prototype.diff.gz` and `cst-check.md` only. No raw runs, unlike `docs/assessments/chart-perly-w4/early-reading/`. "Second prototype run" has no first on record, and nothing says whether the committed diff is the one cst-check checked, the one timed, or both. §1 gives the walk 56% of Build and "463 ms → 1030 ms"; §4 gives Build 750.8 → 429.8 ms, a 42.8% cut. If the 56% predates issue `4792`, say so.
- **Grounds:** a reader cannot tell which code each number describes. Low stakes because §6.6 re-measures; not zero, because §4's correctness lines ("did not change") share the ambiguity.
- **Remedy:** name the commit and diff for each table; mark §1's profile with its revision; commit the formal reading's raw runs when taken.

### D7 — RESIDUAL — say what of V2 this retires
- **Where:** header "Follows"; §2 last paragraph.
- **Grounds:** V2's goal "the built forest equals the forest V1 produces" and anti-goal "a differential finds a forest that differs from V1's" stop holding for the chart once this lands. The ruling permits it; the plan should state it as its own act so a later reader of V2 is not told the forest is V1-equal.
- **Remedy:** one line in §2 or §3 naming the V2 goal and anti-goal that no longer describe the chart.

### D8 — RESIDUAL — §3.1 and §6.3 disagree on when the prune is final
- **Where:** §3.1 "Pruning is final at completion"; §6.3 "either assert that it cannot occur, or defer its prune to set close".
- **Evidence:** the prototype already defers: `prune()` runs "once the set is closed, before it is made relative, interned or cached" and keeps a `prunedNullable` counter for `origin == b.pos`.
- **Grounds:** this is implementation detail inside the decision, stated two ways. Per the brief, the finding is that it should not be there.
- **Remedy:** §3 keeps the property (a pruned item is never needed later); the when goes to the implementing issue.

### D9 — RESIDUAL — postmortem changes 1 and 2 are optional here
- **Where:** §6.5 "Optionally tighten `buildAllocsPerTokenBound` from 0.43".
- **Evidence:** postmortem "What Will We Change" 1 (a cost criterion on every recognizer or forest issue) and 2 (bounds with stated headroom, never one run rounded up). The bound is 0.43 against a measured 0.3449 after the change — 25% slack, which hides a regression as large as the one this plan removes.
- **Remedy:** drop "optionally"; set it from five runs plus a stated margin.

## Pushback lenses, summary

- **Reality check:** no conflict with recent commits; the prototype applies clean.
- **Cohesion and size:** one feature, small diff; no split. The prune and the walk's deletion must land together (the walk reads `RuleRefused`).
- **Contradictions:** D8; D6's 56% against 42.8%.
- **Feasibility:** shown by the prototype.
- **Scope imbalance / unstated large work:** D4.
- **Omissions / failure modes:** D2, D3. Checked and found covered: over-collapse from extra readings (`readings-collapsed` 835 and `collapse-over-limit` 0 are answer keys); `Expected` (§6.2); long-lived cache (cst-check: `ParseWith` matched `Parse` everywhere).
- **Ambiguity:** D1, D4, D6.
- **Security:** clean; no trust boundary is touched.
- **Dropped candidates (4):** an "approaches considered" section (§7's first bullet already names the alternative); the ruling entry dated 11-28 citing a file dated 12-04 (bookkeeping); postmortem Q3, refusal records keyed by parent state not context (real, but the architecture participant's to weigh, and I could name no input); the two competing causal accounts of the surviving extras, §3's state granularity against cst-check's untested "refused into one parent, allowed into another" (I could not settle which is right without running the prototype, so it is a question for the codebase participant, not a finding of mine).

## Not done

No test, ratchet or timing was run by me; every number above is the subject's or cst-check's. Worktree `wt-direction` removed at the end.
