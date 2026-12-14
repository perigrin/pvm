# chart-precedence-v2: rulings

These are perigrin's rulings on the V2 design, recorded on the day each was made. Only perigrin's words are rulings. Each entry gives:

- the question as it was put to perigrin;
- perigrin's answer, verbatim;
- what follows from the answer.

## 2026-11-25, while the design was being written

- **Direction.**
  - Asked how V1 lines up and what V2 is for, perigrin said: "so lets make v2 happen".
  - perigrin then chose approach 1 of three: "1".
  - Approach 1 is full reduce-side and shift-side judgement in the recognizer. The production precedence pass is retired. V1's `Constrain` and `ConstrainReference` are kept as test referees.
- **The §6 correctness fixes are out of V2.** The orchestrator proposed this as a working assumption, and perigrin did not object. It is recorded as an assumption, not a ruling.
- **Library-operator narrowing:** "Narrow before recognition (Recommended)".
  - `libraryOperators`' dead (token, terminal) pairs are applied to the lattice before recognition.
  - A scope refusal keeps its reason `scope`, but its byte may move.
  - Per-file verdicts must not change.
- **Precedence refusals:** "Keep 'precedence' (Recommended)". The recognizer records when a set died only because of a precedence refusal. It reports reason `precedence` at the byte where the set died, not at V1's byte 0.
- **Rule 12:** "Lift rule 12 for refusals". Recognition records, beside the sets, which parent each completion was allowed for, and Build reads that record. The rule is lifted for these refusal records only.
- **Guards:** "Regenerate everything".
  - There is no precedence off-switch.
  - Every guard runs with precedence on: the reference recognizer, the fuzzer, the set and forest digest goldens, and the brute-force outside reference. Each is updated to match.
  - `items-per-token` and `set-reuse` move by design.

## 2026-11-25, after assess round 1

The questions came from round-1 findings A1, A3, A9, A10, C1, P1, C9 and P6 (see the minute).

- **Superseding the governing design:** "Supersede, bounded (Recommended)".
  - V2 explicitly supersedes these parts of `docs/plans/2026-10-30-chart-parser-v2-design.md`, for precedence:
    - §8, "precedence leaves recognition (perigrin, 2026-10-30)";
    - rule 6's "after the chart";
    - rule 12's "items stay (state, distance)".
  - Items may carry the canonical spine top and nothing else.
  - Adding any other fact to an item is a stop. It replaces the §10 kill criterion "Facts in items".
- **What "a file's verdict" means:** "Accept/refuse only (Recommended)".
  - The verdict is accepted or refused.
  - A refused file's reason and byte may differ from V1's: they become positional.
  - `refused-where.txt` is regenerated.
  - This narrows the earlier "Precedence refusals" ruling: what must match V1 is accept or refuse, not the reason.
- **The exit:** "Relative only (Recommended)".
  - V2 must beat V1 past noise.
  - A correct V2 that is no faster is reported to perigrin as a stop.
- **Guards and keys:** "Hold golden, retire key (Recommended)".
  - `resolved-forest-digest.golden` stays byte-identical, as a V2 guard. This narrows "Regenerate everything".
  - `speed-stage-precedence-aggregate-longlived` is retired.

## 2026-11-25, after assess round 2

The question came from round-2 findings A20, C16 and P14 (see the minute).

- **The refusal reason:** "Diagnose by rerun (Recommended)".
  - When a file is refused, and only then, recognition is rerun without precedence, then rerun with narrowing. This reproduces V1's order exactly: grammar, then scope, then precedence.
  - `lex-unmapped` and resolve's `scope` are unchanged.
  - Reasons match V1's. Only a `precedence` refusal's byte moves, to where the chart died.
  - The cost falls on refused files only.
  - Production keeps a no-precedence mode, used only to classify refusals. This narrows "Regenerate everything"'s "no precedence off-switch". The mode classifies refusals and is not a way to parse.

## 2026-11-25, during assess round 3

- **Process:** "The goal is alignment and consensus". perigrin said this while round 3's reports were arriving, after the orchestrator suggested that a contradiction three participants had raised (C18, P17 and A27) might need perigrin's call.
  - A finding the subject can answer goes back to its raisers to settle.
  - Only views that do not reconcile go to perigrin.

**Note on the round-2 entry.** Two clauses in the round-2 entry quote the option perigrin chose; perigrin did not say them. Round 3 measured both:

- **"Only a `precedence` refusal's byte moves."** Finding A26 shows this is false for a `scope` refusal from narrowing. Measured: `foo plus 2 plus 3;` V1 byte 4, rerun byte 11. The earlier ruling "Narrow before recognition" already says that byte may move, and the subject follows that ruling.
- **"Used only to classify refusals."** The referees also use the mode, in tests. The subject now says so, and the raisers judge whether that fits.

## 2026-11-25, during assess round 6

- **Acceptance:** "I think if 7 of 8 participants agree and there are no blockers we could move forward yeah".
  - perigrin said this while round 6's last report, from the new fresh reader assess-fresh6, was still out.
  - At that point:
    - seven participants recommended accept: assess-codebase, assess-architecture, assess-pushback, assess-fresh2, assess-fresh3, assess-fresh4 and assess-fresh5;
    - no blocking finding was held.
  - Revision 7 is accepted.
  - assess-fresh6's report is recorded in the minute when it arrives. If it raises a blocking finding, the finding goes to perigrin and is not answered silently.

## 2026-11-25, after assess round 6

- **The late findings:** "Revise to rev 8, run round 7 (Recommended)". assess-fresh6's report arrived after the acceptance ruling. It recommended modify and raised three blocking findings: F6-C1, F6-C2 and F6-C3. F6-C3 is a defect for perly.y itself.
  - Revision 8 answers all three.
  - Round 7 runs within the bound of eight, to confirm consensus.
  - The acceptance of revision 7 is held until round 7 is done.

## 2026-11-25, close of assessment

There was no new ruling. The hold set by "Revise to rev 8, run round 7" ends because the assessment reached a fixed point at round 8, on revision 9:

- all ten participants recommended accept;
- no blocking finding was held or raised.

## 2026-11-26, chain-review bound for chart-perly-w4

- **Closing chain-review:** "Apply fixes, accept (Recommended)".
  - Chain-review on milestone `chart-perly-w4` reached its bound of eight rounds without a fixed point. Five of nine participants recommended accept.
  - Three blocking items remained, each with a one-line fix its raisers had proposed:
    - r7-fresh7 FR7-1: item 8 of the docs issue would have written a false README sentence.
    - FR6-6: d166's cache test fixture could not fail.
    - r6-fresh6 FR6-3: the corpus differentials in d218 and 3282 ran on un-narrowed input.
  - The three fixes were applied exactly as proposed. Chain-review passed by this ruling.
  - The reports are in `docs/assessments/chart-perly-w4/chain-review/`.

## 2026-11-26, execute on chart-perly-w4

- **The git-zhi version:** "Upgrade to v0.7.2 (Recommended)". The container had git-zhi 0.5.2, below crochet's minimum of 0.7.2. 0.5.2 ignores `ZHI_ACTOR` on writes, so every execute worker failed the ownership check. v0.7.2 was installed with git-zhi's own `install.sh` into `~/.local/bin`, ahead of 0.5.2 on PATH.

## 2026-11-26, execute: follow-up issue `01a215b8-9e3a`

- **The follow-up issue's two defects:** "Fix name, drop EOF (Recommended)". The orchestrator wrote two defects into this issue, and the worker stopped on both:
  - Criterion 3 named a test that does not exist, `TestFeasibilityNullableRulesAllow`. The real test is `TestFeasibilityAllNullableRulesAllow`.
  - A step asked for a toy whose non-allow verdict is decided only at EOF. No such toy can exist: EOF is a pseudo-terminal that no rule names, so the generator always writes verdict 0 there. The worker measured this over perly.y and every toy.

  The ruling:
  - criterion 3's test name is corrected;
  - the EOF step is removed from the issue.

## 2026-11-26, execute: issue `01a21447-d10d`

- **d10d's invalid criterion:** "Drop 2nd alternative (Recommended)". The orchestrator wrote this defect into the issue at refinement, and chain-review did not catch it.
  - The negative criterion's pattern was `compared ([1-9][0-9]*) of \1( |$)|compared ([1-9][0-9]*) of \1 files`.
  - In the second alternative, `\1` refers to a group in the first. GNU grep 3.11 rejects the whole pattern with "Invalid back reference", so the criterion can never exit 0.
  - The worker stopped, without editing the criterion. The test logs `compared 1881 of 1881 files`.
  - The other 25 `grep -E` patterns in the chain were validated mechanically, and all are valid.

  The ruling: drop the second alternative and keep `compared ([1-9][0-9]*) of \1( |$)`. That still matches the logged line, and still fails when fewer files are compared than loaded.

## 2026-11-26, execute: the repository's git hooks

The d166 gate found an intermediate commit that was not gofmt-clean. Its cause: none of the repository's pre-commit hooks were installed in this container, because `pre-commit` was not on PATH and `.git/hooks/pre-commit` was absent.

- **Install the hooks:** "Yes". The orchestrator installed:
  - `pre-commit`;
  - the hook tools, at the last releases that build on Go 1.24: goimports, gocritic, staticcheck and govulncheck.

  It then installed the pre-commit stage. With the stage installed, `pre-commit run --all-files` on pu fails only on a pre-existing trailing-whitespace line in a testdata file, which a normal commit does not touch.
- **The commit-msg stage:** "Add chart, then install (Recommended)". `commitlint.config.js`'s type list had no `chart`, although 20 of pu's last 40 commits used it. `chart` is added by a `ci:` PR, and the commit-msg hook is installed after that PR merges.
- **The pre-push stage:** "Leave pre-push off (Recommended)". With `vuln.go.dev` allowed, govulncheck reports 42 reachable vulnerabilities on pu, in the Go 1.24.4 standard library and golang.org/x/net v0.33.0. Those predate this milestone. A toolchain and dependency upgrade is separate work, outside V2.
- **Persistence:** "Add to setup script (Recommended)". The install commands go into the environment's setup script.

## 2026-11-26, execute: the d199 gate's out-of-scope findings

The gate on `01a21447-d199`, the reduce side, reopened it for two test gaps. It also raised three findings that change issues not yet started.

- **O1, d218's count of feasible toys:** "Amend d218 now (Recommended)". On pu, `prectab.Feasible` refuses 5 of the 13 toys: `empty`, `emptyred`, `ladder`, `nonassoc` and `prefix`. d218 said 11 were feasible, and its `TestInfeasibleToysJudgedByConstrain` criterion did not name `ladder`, `nonassoc` or `prefix`. d218 was pending. Its count is corrected to 8, and the three toys are added as named subtests.
- **O2, the slipper's zero-width `;`:** "New issue blocking d218 (Recommended)". Nothing judges the slipper's closure, and no open issue carried it. Issue `01a21945-d1e6` adds counters showing that no reduce before, and no shift of, the inserted `;` is forbidden on perly.y. A non-zero count is a stop. The issue blocks d218.
- **O4, Leo's judged walk:** "Measure before switch (Recommended)". The judged recognizer's Leo step walks the whole memo chain, and both cost bounds measure only the default recognizer. Issue `01a21945-d35d` runs both bounds, at unchanged constants, on the judged recognizer, and checks that Leo's walk is linear. A red bound is a stop. The issue blocks 3262.

## 2026-11-26, execute: the judged Leo walk (issue `01a21945-d35d`)

The gate on `01a21945-d35d` raised a design §7 STOP. Its linearity test could not fail on what it claims, because its toys take Leo only once per input.

On the shape the issue exists for, the unchanged judged code walks n(n−1)/2 memo links. That shape is a right-recursive nonterminal whose FOLLOW holds the token that continues it: `S ::= L T ; L ::= a L | a ; T ::= a T | b`, on aⁿ b. The walk is 4851, 19701 and 79401 links at n = 100, 200 and 400, which is quadratic where the default recognizer is linear. A search of the corpus sample and 26 synthetic Perl families found no perly.y input with this shape.

- **The walk:** "Fix it in d35d (Recommended)". The started issue's scope widens from tests only to a production fix that makes `leoCrosses` linear. The linearity test moves onto the quadratic toy, and it must be red before the fix and green after.
- **A bound on the walk:** "Add it with the fix (Recommended)". Neither existing cost bound can see the walk. d35d adds `TestLeoLinksPerTokenBoundedJudged`, a corpus bound on Leo links per token with a new constant set from the measured value after the fix.

## 2026-11-27, execute: the d1c2 gate's findings (issue `01a21447-d1c2`)

The gate on the item-context issue passed. It raised two findings for perigrin.

- **F1, §4.3 at predictor granularity:** "Delete it, keep as oracle (Recommended)".
  - `PredictionContexts` gives each predictor one context. At that granularity §4.3's collapse is identical to §4.2's for every grammar, because a canonical top forbids shifts only in its own predictor's region.
  - So the `forbidsAt` clause in production is dead code.
  - A finer per-state collapse is not built. The worker and the gate judged it unsound under 3282's pairing, or else needing a §7 item fact.
  - Issue `01a21a56-1251` removes the clause, keeps `forbidsAt` as the test's oracle, and has the README state the granularity.
- **F2, the context through the slipper and `Expected`:** "Add to 3282 (Recommended)".
  - The context flows through both, but no test observes it there.
  - 3282 had not started. It was amended to add `TestShiftRefusalThroughSlipper`, on a toy, since perly.y forbids no shift of the slipper's `;`, and `TestShiftRefusalThroughExpected`.
  - The two stale comments the gate found (F3) were also folded into 3282.

## 2026-11-27, execute: the switch-over's Step 1 probe (issue `01a21463-3262`)

The 3262 worker applied the switch-over alone, with no test edits: `recognize.New` judges. It then ran `make test`. Two red tests were not covered by the issue's "Tests this change moves" list, so the worker stopped before editing anything. No forest or acceptance test went red other than those the list names, and every cost bound held.

- **`TestRecognizersShareGrammarTables` times out:** "Share one copy (Recommended)".
  - The test's "alone" baseline builds a fresh tables copy for each of its 794 sample files.
  - Once `New` judges, each copy derives perly.y's precedence again. That runs past the 10-minute test timeout. Production derives once per tables value.
  - The per-file baseline recognizers now share one `ownTables` copy, so the test still checks sharing against a separate tables value.
  - 3262 is amended to list the test as rewritten.
- **`TestReadingsCollapse` goes red:** "Pin it, amend 3262 (Recommended)".
  - `builtReadings` builds the forest before precedence with `recognize.New`. That forest is V1's built forest.
  - It is pinned to `NewNoPrecedence`, following the list's "reproduce V1" rule.
  - 3262 is amended to list the test as pinned.

## 2026-11-27, execute: the speed exit at risk (issues `01a21447-d218` and `01a21463-3262`)

The d218 gate took rough timings, neither interleaved nor on a quiet machine. With Constrain gone from production, `speed-ratio-aggregate-longlived` gave after-medians of 3.35–3.46, against V1 before-minimums of 2.84–3.02.

The cost is `forest.Build` of the judged chart, not Constrain. `speed-stage-forest` went from about 0.65 to about 1.45 at the switch-over (3262).

The exit in design §7 needs the after-median below the before-minimum, so it looks likely to be unmet. The remaining issues are d247, d278, d2a2 and bb9b.

- **Order of the verdict reading:** "Take a quiet reading now (Recommended)". Once d218 and d1eb merge, the formal interleaved B A B A B A reading runs before the remaining issues. If the exit is unmet, execution stops and the `forest.Build` cost is reported, without spending effort on d247, d278 or d2a2 first.

## 2026-11-27, execute: the early reading misses the speed exit

The early reading followed the ruling "Take a quiet reading now". It is kept in `docs/assessments/chart-perly-w4/early-reading/`.

| | |
|---|---|
| before-minimum of `speed-ratio-aggregate-longlived` | 3.2143 |
| after-median | 3.3991 |

All 27 answer keys held, and every differential is green.

The cost is `forest.Build` of the judged chart:
- the forest stage went from 0.66 to 1.47;
- forest allocations per token went from 0.063 to 0.113.

The likeliest cause is 3282's walk by context and its `RuleRefused` filtering. That is inferred from the timings, not profiled. This is design §7's stop, "the checks pass but the exit is unmet".

- **How to proceed:** "Profile, then new issue (Recommended)".
  - Profile `forest.Build` on the judged chart, and report the cause before changing anything.
  - A fix becomes a new issue blocking d2d1, and it must hold every forest byte-identical.
  - The remaining chain stays paused until perigrin rules on the fix.
- **The raw runs:** "Commit as a docs PR (Recommended)". They are kept beside a short README holding the medians, the minimum and the exit line.

## 2026-11-27, execute: the profile of `forest.Build`

The profile found the cause of the missed speed exit.

**The walk.** 3282 added the walk by context, `(*builder).byContext`. On judged charts it runs in almost every file: 1597 of 2211 files, holding 99.4% of the tokens. It doubles `forest.Build`, from 463 to 1030 ms per aggregate pass, and its `seen` hash map alone is 27% of Build.

**Direction A.** The walk without the hash map was prototyped. Its forests are byte-identical over all 2211 files, and it uses only the context and the refusal records already kept. It cuts Build to about 800 ms. On a rough, unmeasured estimate, that puts the headline ratio near 3.03 against the before-minimum of 3.21.

- **The fix's scope:** "A, then re-read (Recommended)". A single issue, `01a21db4-4792`, labelled `model:sonnet` and blocking d2d1, carries direction A:
  - the walk without a per-node hash map;
  - the `keep` closure created once per walk;
  - a pre-sized `leoAt`.

  Forests must stay byte-identical. A quiet, interleaved reading follows. If the exit is still unmet, it is reported before direction B is taken up.

## 2026-11-28, after close: the four open questions

These are perigrin's answers to the four questions left open during chart-perly-w4.

- **O1, the judged Leo walk under union lookaheads:** "File a follow-up (Recommended)". The crossing-verdict cache is keyed per lookahead, so a never-repeating run of unions keeps the walk quadratic. The corpus has none.
  - Filed as `01a21f98-a8bf`, in `chart-perly-w4-followups`: fold each link's refusing terminals into the memo when it is built.
- **The `internal/cli/docs` live-GitHub tests:** "File an issue to stub (Recommended)". They timed out in CI on #667 and #673.
  - Filed as `01a21f99-e2ce`, in its own milestone `cli-docs-offline-tests`: serve the calls from a local test server, and keep one opt-in live test.
- **The `Co-Authored-By` trailer against "no model identifiers in commits or PRs":** "Drop the trailer".
  - From now on, commits carry no `Co-Authored-By` line; the `Claude-Session` trailer alone attributes the work.
  - Commits already merged are not rewritten.
- **Golden-alone commits against CLAUDE.md's "`make test` passes before every commit":** "Test + golden together (Recommended)".
  - A test change and the golden it regenerates are committed together, and the commit message names the golden.
  - Refinement no longer writes golden-alone criteria.
  - d278's two red commits stay in history.

## 2026-11-28, after close: what a difference from RD or V1 means

These rulings came from discussing the prune-at-recognition prototype, whose pre-resolve forest differs from V1's on six inputs. perigrin's words:

- "The forest differing isn't a problem if the CST is the same"
- "Even the CST differing isn't bad as long as our CST is more accurate to the actual source"

This is recorded in `internal/chart/README.md`'s precedence section, under "What a difference means":
- The arbiter is perl's own parse.
- Differences from RD or V1 are investigated, and accepted when they agree with perl at least as well, where the oracle compares.
- A claim of greater accuracy where the oracle does not compare adds an oracle case.
- A reading perl would not make is not a defect. perigrin: "Perl makes an unambiguous parse, no SPPF so making parses Perl wouldn't is allowed as long as it's fewer than the alternative parsers". Asked what the comparison is, perigrin chose "Perl's parse present, no bound": the rule is that perl's own parse is among the chart's readings, and the number of readings is a cost tracked by keys such as `readings-collapsed`, not a correctness rule.
- A decision that makes forest equality its stop, as V2's §7 does, still binds within its milestone.

On the string-token classes, perigrin ruled: "Honestly we should do B because it's more accurate regardless of the RD CST". This is filed as `01a2200c-112e` in `chart-string-token-class`.

## 2026-11-28, after close: the prune-at-recognition prototype's tests

These are perigrin's answers about the tests that the prune-at-recognition prototype changes. The proposal is `docs/plans/2026-12-04-chart-prune-at-recognition.md`.

- **The six V1-equality differentials** (corpus, judged recognizer, generated sentences, chain sentences, precedence reference): "Superset + perl present (Recommended)". They check that every V1 alternative is present and that perl's reading survives. Extra alternatives are counted and reported, not failed on.
- **Dead-context dropping, lost with the walk** (`TestBuildDropsAlternativeOfDeadContext`): "Accept, rewrite test (Recommended)". The rewritten test shows that the alternative is now kept, and that it never removes the reading perl makes.

## 2026-12-05: the prune proposal's remaining test changes

These rulings were asked during crochet:assess round 1 on `docs/plans/2026-12-04-chart-prune-at-recognition.md`. All three participants found that §5 claimed rulings for two test changes that no ruling covered (findings D1, A1 and K1). perigrin's answers:

- **`TestBuildReadsNoRefusedRule`, toy half:** "Same as the six (Recommended)". Its failure has the same mechanism as the six V1-equality differentials: a refused rule in a state that can still shift. It becomes the same superset check: every V1 alternative present, perl's reading surviving, and the extras counted.
- **`set-digest.golden`:** "Regenerate, with reason (Recommended)". The golden's comment forbids regenerating it to make a change pass. Here the judged sets lose dead items by design, so it is regenerated in the same commit as the prune and its tests, and the message gives that reason. The no-precedence golden stays byte-identical.

## 2026-12-05: the prune milestone's exit, sequencing and readings key

perigrin answered these before refinement of `docs/plans/2026-12-04-chart-prune-at-recognition.md`. They answer the assessment residuals D2, D3, A9, D5 and F2.

- **Exit:** "Aggregate and forest stage (Recommended)".
  - The reading is quiet and interleaved, B A B A B A. Before is pu at refinement, `2992548e`; after is pu with the milestone's code.
  - On both `speed-ratio-aggregate-longlived` and `speed-stage-forest-aggregate-longlived`, the after-median must fall below the before-minimum.
- **Sequencing:** "Prune first (Recommended)". The milestone `chart-prune-at-recognition` lands before issue `01a2200c-112e` (`chart-string-token-class`), whose criteria are reworked afterwards.
- **Readings key:** "Add a reported key (Recommended)". A reported, not gated, `readings-total` ratchet key sums the readings per statement.

## 2026-12-05: anchoring the PASS-count criteria

During execute of `chart-prune-at-recognition`, the worker on `01a243c1-5dbd` stopped: two criteria counted `grep -c -- "--- PASS: Test"` over `go test -v` output, which also matches indented subtest lines, so the counts could not hold even on pu. perigrin's answer:

- **"Anchor the pattern (Recommended)".** The pattern becomes `^--- PASS: Test`, counting only top-level tests. It was applied to `01a243c1-5dbd` and to the then-unstarted `01a243c1-7788`, `01a243c1-7964`, `01a243c1-7c4a` and `01a243c1-7daa`, and recorded in the milestone's Records.

## 2026-12-06: the ambiguity probe

Step 2 of `01a2200c-112e` (`chart-string-token-class`) asked for the ambiguity probe behind the issue's 3671ebda figures (32,127 of 57,455 ambiguous forest nodes) to be re-run at the issue's base. The probe was a session tool and was never committed, so it could not be reproduced from the repository. The issue recorded `readings-collapsed`, `readings-total` and the extras, before and after, in its place. perigrin's answer:

- **"Don't worry about an ambiguity probe right now".** No probe is committed, and the substitute record stands for that step.

## 2026-12-06: the chart replaces recursive descent

perigrin, in conversation after `chart-string-token-class` closed, on moving `psc` from the recursive-descent parser to the chart. The decision is `docs/plans/2026-12-06-chart-replaces-rd-design.md`.

- **Retiring RD:** "Don't kill it yet. Let's fix the partial parse issues first". Then, on the work to shift: "Yep, let's do all the work you cited to shift to Chart from RD".
- **One goal:** "I want a single goal for all the milestones though".
- **Speed against RD:** "Yes, thought "as good as what we have now" I think is a little too strict … I'm willing to trade speed for accuracy and maintainability".
- **The tree `lower` reads:** "That works, and B Lowe reads the chart's tree … I think the chart is a more accurate representation of the parse than RD's tree". B is `lower` reading the chart's tree, not the chart emitting RD's.
- **Declarations:** "The point of the tpm declarations is to give us as much compile time information as we can up front …".
- **Tables from CORE.tpm:** "The generated tables should be generated from CORE.tpm anyway".
- **Keywords:** "Do, goto,dump,catch,method shouldn't be in CORE.tpm they should be in the grammar I think along with the other keywords".
- **Operators:** "We moved infix operators out of the grammar into the builtins I think … + should have an entry in CORE.tpm".
- **The stubs:** "Have CORE.tpm keep the stubs". The prototype-only entries for `catch`, `method`, `isa` and `dump` stay; the grammar wins wherever it claims a word.
- **Modules with no `.tpm`:** "The argument of the type system is that the .tpm is derivable from unannotated Perl based on static analysis of how the code is actually used…". A missing `.tpm` is derived from the module's source; the marked default is left for what that analysis cannot recover.
- **What a `.tpm` is:** ".tpm are effectively cached inferences". Inference is the source; a `.tpm` caches it, and a hand-written one (`CORE.tpm`) holds what inference cannot reach.
- **Edges:** "There are some other edges like Kegler's BEGIN block with a prototype in an if". A prototype decided by a branch taken at compile time is undecidable statically, and is the defining case of the marked default.
- **Source of truth for operators:** "Ok I want CORE.tpm to be the source of truth, but let's make a test that checks CORE.tpm against perly.y/perl so we can see if it slips out of sync". The generator reads operator classes and precedence from `CORE.tpm`; a sync test compares it with perly.y and with perl's behaviour.
- **Declared, then inferred:** "Once a .tpm holds something it becomes a declared entry … I think otherwise that squares the circle. So if someone writes a .tpm or if we are parsing a .tpm file we should be able to have all of its facts as declared (including types!) … inference happens after the naive parse". Then: "It runs after any parse and fills in the missing data, and it doesn't write a .tpm but it fills in the CST with the missing data … which we could use to generate a .tpm if we wanted". Parsing reads declared facts only; inference annotates the tree afterwards.
- **What a `.tpm` is, in the source:** ".tpm's are considered part of the source … they're effectively forward declarations of things that may have implementations define later or via XS or FFI".
- **Choosing perl's reading (option 1):** "That sounds right", to three rules: declarations decide what names mean (the source, `.tpm` forward declarations included); the grammar and the lexer rules decide how syntax reads; anything still undecided is marked. Before it, on a fourth clause ("and a forward declaration resolves it"): "This is circular with the first bullet … anything that has a forward declaration would have been decided … so anything still undecided is marked".
- **The design, before assessment:** "Yeah that seems right", to `docs/plans/2026-12-06-chart-replaces-rd-design.md` at 4de0423c with its marked calls. Acceptance is assessment's, so the decision stays `proposed`.
- **What parses `.tpm` once RD is retired** (assessment round 1, K3 = D1): asked to choose between extending the chart grammar, keeping a `.tpm`-only reader cut from RD, and changing `.tpm`'s syntax, perigrin answered: "Make a new parser based on the existing chart parser to parse the tpm files". A separate parser on the chart's engine, with its own grammar for the `.tpm` dialect; perly.y's grammar is not extended.
- **Refinement of the umbrella** (answers to four questions at refinement, 2026-12-06, each quoted as chosen):
  - What refinement produces, given that each of M1 to M6 is its own decision: "M1's decision next (Recommended)". The umbrella is recorded as accepted and gets no chain; M1 Bridge gets its own decision, assessment and chain.
  - G3's budget: "Keep 50/100 ms (Recommended)", superseding the governing spec §6.10.1's 10 ms p99.
  - Process start-up: "Add a start-up row (Recommended)". A G7 row bounds a one-shot `psc check`'s start-up, with the figure set in M1's decision.
  - M5 and M6: "M6 before M5 (Recommended)". The editor path moves while RD can still be diffed against; the RD comparisons retire afterwards, then RD is deleted. In the design the milestones are renumbered so the order reads M5 Editor path, M6 New reference and retire RD.

## 2026-12-06: M1a, declarations

- **Splitting M1:** asked whether M1 Bridge should be split into M1a Declarations (the `.tpm` parser, tables from `CORE.tpm`, the chart's own imports and loader) and M1b Lowering, perigrin: "Nope that looks right I think".
- **The `.tpm` grammar's extent:** "Can we start with declarations only and do all of Perl + Types later?" The first `.tpm` grammar covers `sub`, `multi sub`, `package` and `our` with types and attributes; a full Perl-plus-types grammar comes later. `CORE.tpm` stays within the declarations subset, since it is read before any table exists.
- **How imports reach the lexer:** "A", to: lex up to the end of each `use` statement, resolve it, add the imported names to the lexer's state, and resume (`lexer.Checkpoint`, `lexer.Resume`).
- **M1a's exit bar:** "Strict bar", to: with its own scope the chart's `oracle-exact` is at least what it scores with RD's scope (8,524 on the corpora at the time), `oracle-wrong` 0, every module the chart refuses listed; if a refused module blocks the bar, M1a stops and reports rather than closing on a regression.
- **G7's bound:** "100ms", to: a one-shot `psc check` on a typical module reaches its first parse result within 100 ms of process start (RD: about 18 ms).
- **Facts `CORE.tpm` lacks for the generator:** "Add the facts to CORE.tpm (Recommended)", to: `CORE.tpm` gains perl's facts in its own terms (`:assoc(nonassoc)` on `~~` and `<=>`, classes on the bare `:infix` lines such as `&`, `|`, `^`, `<<`, `..`), the generator derives each terminal from them, and RD, which reads the same file, keeps its verdicts or changes them only where perl agrees, golden and test together.
- **The M1a design, before assessment:** "Yep", to `docs/plans/2026-12-06-chart-m1a-declarations-design.md` at `542deb4d` with its marked calls. Acceptance is assessment's, so the decision stays `proposed`.
- **Imports positional, not file-wide** (M1a assessment round 1, D1): asked whether to keep the 2026-11-10 "File-wide for now" shortcut and narrow M1a's anti-goal, or make the chart's imports positional, perigrin: "Lift file-wide: positional (Recommended)". The chart's import records where its `use` is and resolve honours it, as the lexer does under ruling A. This lifts the 2026-11-10 shortcut and the umbrella's non-goal that kept it.
- **Build-time work for G7:** "We can do an offline pass to embed the G7 tables rather than doing it at startup … ultimately it would be done during compilation". Everything that depends only on the grammar and `CORE.tpm`, the tables and what `recognize.New` derives from them, is computed at build time and embedded.
- **A fix-up pass considered:** perigrin proposed "we are just building a cst not a IR (yet) so we can do a fix up pass after everything is loaded to make sure the CST metadata is correct after each use". Asked to choose between that fix-up (with or without re-lexing where an import flips segmentation) and ruling A, perigrin: "Keep A (pause at each use)".
- **Where a `require` takes effect** (M1a assessment round 2, K6 = F1): "As perl compiles (Recommended)", to: a fact applies from the end of the statement or `BEGIN` block that brings it in at compile time, and the pause falls there; a run-time `require` gives nothing, as perl's compiler sees it; if the bar falls for that reason alone, it is re-based on those sites, each listed.
- **A branching token stream, decided after loading** (after M1a assessment round 3): perigrin, on the choice between pausing the lexer and a fix-up pass: "This decision feels like it was a false dichotomy … and that maybe we are allowing the current lexer implementation steer us into a local maximum". A throwaway spike was run ("Yes run the spike"; report in the M1a assessment's `spike/`). Then, asked whether M1a should have the chart lexer emit both readings at name-dependent points and a fix-up pass after loading pick the branch by positional declarations, replacing ruling A: "Adopt branching + fix-up (Recommended)". This supersedes "Keep A (pause at each use)" and ruling A.
- **Splitting M1a into two milestones** (M1a refinement, residuals D22, F12, G15, H8): asked whether to keep the 32-issue chain as one milestone, move the branching track into a second milestone under the same accepted decision, or cut branching into its own decision, perigrin: "Two milestones, one decision". The declarations track closes on its own with the bar measured on a linear stream; the branching track becomes a second milestone that inherits that bar as a floor. The decision (revision 4) is unchanged.
- **Paths outside `internal/chart` for M1a** (M1a execute, issue O1, under the README's Isolation §11 rule): asked whether to rule in the paths M1a's decision needs — `internal/parse` (`export_test.go` and a differential test for §5.2; an exported accessor for the embedded `.tpm` files), `internal/parse/declarations/CORE.tpm` with `internal/parse/operators.go` and the RD goldens that move with them, the typed lexer where a `CORE.tpm` edit needs it, `internal/lexer` `expect.go`, `checkpoint.go` and `lexer.go` with their tests for the opt-in branching mode, `docs/rfcs/0001-type-libraries.md`, `internal/parse/declarations/README.md`, `docs/contributing/core-module-declarations.md`, `docs/contributing/development-workflow.md`, `internal/parse/testdata/tpm-differences.txt`, the two verdict-reading files under `docs/assessments/chart-m1a-declarations/`, and `Makefile` only if embedding needs a target — perigrin: "Rule all in (Recommended)". The Isolation rule itself stays; these paths are ruled in for M1a only.
- **Execution waits for the decision on pu:** asked whether to start M1a's execution before the decision PRs merge, perigrin: "I'll merge #722 and #724 first (Recommended)".
- **A3's `.tpm` differential, at its gate** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-07). The gate reviewer found one unruled difference and three questions; perigrin ruled each:
  - **`loadsXS`:** RD's `readDeclaration` sets it on `DynaLoader.tpm` and `XSLoader.tpm`, reading their declared `sub bootstrap` as a call that loads C; the chart's reader has no such fact and no import reads it from these files. perigrin: "Accept as difference (Recommended)" — RD misreads a declaration as a call; the two lines are listed in `tpm-differences.txt` and `loadsXS` is compared as a fact.
  - **Errors and warnings in the differential:** every shipped `.tpm` reads cleanly, so the comparison checked nothing and RD's error-only checks the chart omits were never exercised. perigrin: "Add an error corpus".
  - **`internal/chart/tpm/derive.go`, a copy of RD's derivation:** perigrin: "Accept copy until RD goes (Recommended)". The differential catches drift in prototypes and types until then.
  - **`:equiv(<=>)` refused whole (residual N3):** perigrin: "Accept loud refusal (Recommended)", until the full grammar exists.
- **A3's `.tpm` differential, at its second gate** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-08):
  - **A bad file the chart refuses whole, where RD keeps the good statements' facts beside its errors:** perigrin: "Equivalent (Recommended)" — under D13 a chart refusal of the file matches RD reporting an error; it is not listed as a difference.
  - **`sub g; sub f (Scalar \$x = g || 1) Int;`, which the chart refuses as perl 5.42.0 does ("must be scalar (not null operation)") and RD reads cleanly:** perigrin: "List: chart matches perl (Recommended)" — listed in `tpm-differences.txt` as a ruled difference where RD is wrong.
- **A3's `.tpm` differential, at its third gate** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-08). Three repairs had matched RD's default-expression checks input by input and each gate found more (`= 1 2`, `= (1,)`, `= g->[0]`); RD parses a default as a Perl expression and the `.tpm` reader reads a token run.
  - **How A3 closes the default checks:** asked whether to admit a closed set of default shapes, keep defaults as opaque text, or keep porting RD's checks, perigrin: "Keep porting checks".
  - **`sub abs;` then `\$x = abs`, which the chart refuses as perl 5.42.0 does ("must be scalar (not abs)") and RD accepts:** perigrin: "List: chart matches perl (Recommended)".
- **A3's `.tpm` differential, at its fifth gate** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-08). The fourth repair ported RD's default-expression reading and a generated differential; probes outside its alphabet found nine more classes (file tests, nested ternary, `&$c(1)`, `$v->$m`, `isa`, `sort {…}`, `print STDERR`, `sprintf "%d", 1`, `<FH>`). No shipped `.tpm` uses them. Asked how A3 ends, perigrin: "Subset: shipped default forms (Recommended)" — the declarations subset admits exactly the default forms the 55 shipped files and RD's error checks use; any other default refuses the file whole, one class difference listed once whatever RD says. This supersedes "Keep porting checks" for defaults.
- **A3's `.tpm` grammar, after its fifth gate** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-08). Before the subset ruling was built, perigrin: "the tpm reader can grab the existing perl grammar and extend it ... that would pick up the differences I think". Asked whether to switch A3 to a `.tpm` grammar extending the chart's Perl grammar, with perly's tables read from the committed or embedded copy and a fixed-point drift check (read `CORE.tpm`, regenerate the tables, they must equal the committed ones), amending M1a §5.1 and replacing the subset ruling, perigrin: "Switch: extend perly (Recommended)". This supersedes "Subset: shipped default forms (Recommended)"; the amendment is `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md`, assessed before A3 is redone.
- **A3's redo on perly's grammar, its generated default shapes** (M1a execute, issue 01a24d84-bc88, PR perigrin/pvm#729, 2026-12-08). Against perl 5.42.0 the generated differential found 403 shapes where the chart errors or refuses and perl compiles, none in a shipped `.tpm`: 382 ambiguities the chart has in `.pl` code too (`abs + $v` after `sub abs;` reads two ways), and 21 `h %v` that perl lexes as modulus. Asked how A3 treats them, perigrin: "List as shared-in-code (Recommended)" — each is listed in `tpm-differences.txt` as a chart-vs-perl disagreement the chart also has in code, naming the milestone that closes it (M2 for the ambiguities, the branching milestone for `h %v`); the stale lines go, and A3 closes.
- **After A4 and A5's gates, before the generator and RFC 0001 issues** (M1a execute, 2026-12-08):
  - **`isa` does not chain:** perly.y puts `isa` in NCRELOP. In perl 5.42.0, `$x isa A isa B` and `$a < $b isa C` are both syntax errors. CORE.tpm does not say so, and M1a's design admits a non-chaining operator only on a level whose operators all do not chain, while `isa` shares a level with `<`, which chains. perigrin: "Amend: per-operator nonassoc (Recommended)". CORE.tpm states `isa :assoc(nonassoc)`, and the generator gives a nonassoc operator its own non-chaining terminal even on a chaining level, as perly.y does with NCRELOP. This calls for an amendment to M1a's design, assessed before the generator issue starts.
  - **Superseding the K3 = D1 gloss** ("perly.y's grammar is not extended", under "2026-12-06: the chart replaces recursive descent"): perigrin: "Append a new entry (Recommended)". The old line stays as it was written, and this entry records that it is superseded. The switch ruling above ("Switch: extend perly (Recommended)") and the accepted amendment `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md` contradict it, and they govern.
  - **Who may name the class names A4 added** (`BITAND`, `BITOR`, `SHIFT`, `RANGE`, `COMMA`): A4 made them spellable in any `.tpm` file, while RFC 0001 allows a library only XS::Parse::Infix's own class names. perigrin: "CORE.tpm only (Recommended)". They are CORE.tpm's spelling of perly's classes. A library `.tpm` that names one is refused, and RFC 0001 says so.
  - **Whether a library `.tpm` may state `nonassoc` inside a chaining level** (isa amendment, assessment residual R4): the amendment's §2.3 would widen RFC 0001's rule for every `.tpm` file. RD would then read such a library operator as plain left-associative, because RD keys non-chaining by spelling. perigrin: "CORE.tpm only (Recommended)". A library `.tpm` that states `:assoc(nonassoc)` inside a chaining level is refused with a reason, and RFC 0001 says the exception is CORE.tpm's. This is the same line as the class-name ruling above.
- **Terminals that differ from their level-mates only in the op perl builds** (M1a execute, the generator issue 01a24d84-bcf5, 2026-12-09). The generator derives each terminal from the class, fixity, associativity and chaining that `CORE.tpm` declares, and those facts cannot reach perly.y's `DORDOR` (`//` beside `||`'s `OROR`), `PREDEC`/`POSTDEC` (beside `++`), and the prefix `PERLY_MINUS`, `PERLY_PLUS`, `PERLY_EXCLAMATION_MARK`, `PERLY_TILDE` and `REFGEN`. Each has rules of its own in perly.y. Asked to choose between binding them by name in the grammar, new classes in `CORE.tpm`, and collapsing the terminals, perigrin chose "Bind by name in perly.go (Recommended)". `grammar/perly.go` names the `CORE.tpm` operator each such terminal stands for. This is §5.3's anchored-by-name mechanism, and it keeps the generator free of spellings and the tables byte-identical. These bindings are the only spelling-keyed facts left beside `CORE.tpm`.
- **`CORE::or`, `CORE::xor` and `CORE::and` before `=>`** (the generator issue, 2026-12-09). Hand-kept `perly.go` gave `or`, `xor` and `and` a `NotNext` fat-comma suppression that `CORE.tpm` has nothing to derive from. The generated tables could not equal the committed ones while it stayed. Removing it changes no chart verdict: perl 5.42.0 refuses `(CORE::or => 1)`, and the chart refuses it with or without the suppression. It does raise the chart ratchet's `tdt-unseen` by three keys, one each for `CORE::or`, `CORE::xor` and `CORE::and` before `=>`. Every other word operator already lists such a key in `unseen-reviewed.txt`, under "no corpus file writes CORE::kw =>". perigrin: "List the 3, raise baseline (Recommended)". The three keys are listed under that reason, and the `tdt-unseen` baseline rises from 2967 to 2970.
- **Builtin classes `CORE.tpm` does not distinguish** (the generator issue, at its first gate, 2026-12-09). The generator derives 371 of the 372 hand-kept builtin class entries from `CORE.tpm`'s shapes and signatures, including `any`/`all` as `BLKLSTOP`. Two facts are not stated. First, `__FILE__`, `__LINE__`, `__PACKAGE__` and `__SUB__` lex as `FUNC0OP`, with rules of their own in perly.y, while the other niladics are `FUNC0`. Second, `return` is always `LSTOP` and never `FUNC` before `(` (toke.c's OLDLOP), so `return (1) + 2` returns 3. In `CORE.tpm` all of them are ordinary `sub NAME (...)` lines. Asked to choose between binding them by name, new `CORE.tpm` attributes, and collapsing them in the grammar, perigrin chose "Bind 5 names in perly.go (Recommended)". This extends the bind-by-name ruling above. `grammar/perly.go` binds `FUNC0OP` for the four names and LSTOP-only for `return`. A binding is refused if `CORE.tpm` does not declare that sub. These five and the earlier bindings are the only spelling-keyed facts left beside `CORE.tpm`, and they are held in one listed binding table.
- **`plugop.go`'s `parse.InfixInfo` at the swap** (M1a execute, the swap issue 01a24d84-bd10, 2026-12-09). The swap issue replaced `plugop.go`'s `parse.InfixInfo` (RD's binding powers) with the chart's level order from `tpm/levels.go`. The worker found two obstacles. `grammar` cannot import `tpm`, because `tpm` imports `grammar`. And a library operator arrives as `parse.LibraryOperator`, which carries only RD's binding power on RD's scale, not a chart level; it gets the chart's own types only in the issue "Give forest.Scope the chart's own types and apply each fact from its position and package". Asked to choose between moving the criterion to that issue, reordering the chain so that issue lands first, and stopping to redesign, perigrin: "Move it to forest.Scope (Recommended)". The swap keeps `parse.InfixInfo` in `plugop.go`. The step and its criterion ("`grammar` no longer reads RD's binding powers") move to the forest.Scope issue, where the operator first carries its chart level.
- **The perly.y half of the `CORE.tpm` sync after the swap** (M1a execute, the swap issue 01a24d84-bd10, 2026-12-09). The perly.y side of `TestCORESyncWithPerly` came from `grammar.Committed()`, the hand-kept lists the swap deletes. After the swap it would compare `CORE.tpm` with itself, and the three listed level-25 differences (perly.y gives `PERLY_MINUS` and `PERLY_PLUS` no level of `!`'s) would go stale. perly.y's 32 precedence lines can be extracted, but the operator-to-terminal mapping is toke.c's, and the deleted lists were its only record here. Asked to choose between keeping a perly.y oracle as test data, retiring the perly.y half, and stopping to redesign, perigrin: "Keep perly.y oracle as test data (Recommended)". An offline script writes perly.y's precedence lines (perly.y:150-182) and the toke.c operator-to-terminal facts into test data. The sync test reads that oracle, so `CORE.tpm` stays checked against an independent perly.y record and the three differences stay live. The perl 5.42.0 half (`perl-levels.txt`) is unchanged.
- **The embedded load budget, and whether it covers the `.tpm` set** (M1a execute, the embed issue 01a24d84-bd30, residual R5 of the tpm-grammar amendment, 2026-12-09). The issue bounds the embedded load at 40 ms. The figure came from G7's 100 ms, less round 1's 26 ms for the median chalk module's closure parse, with half the remaining 74 ms left for loading. It was set for perly's set alone. Five fresh-process runs on a shared 4-CPU machine measured perly's set at a median of 18.2 ms (min 16.1) and the `.tpm` set at 28.9 ms (min 26.1), about 47 ms together. Asked to choose between bounding perly's set and reporting the `.tpm` set, fitting both under 40 ms, a joint budget at a higher figure, and redesigning, perigrin: "40 ms for perly, .tpm reported (Recommended)". `TestEmbeddedLoadWithinBudget` bounds perly's embedded set at 40 ms. The `.tpm` set's load is measured and recorded in the pull request and the issue's Records, not bounded by the test. The total is judged from process start by the G7 issue against 100 ms.
- **Where the loader's RD differential lives** (M1a execute, the loader issue 01a24d84-bd66, 2026-12-10). `TestLoaderMatchesRDModuleFacts` and its `…NonEmpty` partner were to run under `./internal/chart/load` against RD's `moduleFacts`, which is unexported. So are `readModule` and the resolver, and no public RD function reports a module's exports, tags or flags. `export_test.go` is ruled in, but it compiles only for `internal/parse`'s own tests, and the Isolation ruling allows exporting only an accessor for the embedded `.tpm` files and directory roots. Asked whether to move the differential into `internal/parse`, export an RD facts accessor, or compare against a committed golden of RD's facts, perigrin: "Move it into internal/parse (Recommended)". The differential becomes an external-package test in `internal/parse` (`parse_test`) that reaches `moduleFacts` through `export_test.go` and imports `internal/chart/load`, as §5.2's differential did. The two criteria's commands move to `./internal/parse`. Nothing new is exported from RD.
- **Where the chart's loader gets `builtin::`** (the loader issue, 2026-12-10). `use builtin` imports functions whose prototypes exist only in RD's unexported `interpreterSubs` (`internal/parse/shape.go`). They appear in no `.tpm` and nowhere in the chart. Asked whether to keep a chart copy until RD goes, declare them in a `.tpm`, or export an RD accessor, perigrin: "Chart copy until RD goes (Recommended)". The chart keeps its own copy of the `builtin::` table, checked equal to RD's by a differential test and listed for M6, as `derive.go` was under "Accept copy until RD goes (Recommended)".
- **The loader's per-module fact check and Guacamole's stubs** (M1a execute, the loader issue 01a24d84-bd66, at its first gate, 2026-12-10). The criterion reads "at least 69 modules compared, each with non-empty facts on both sides". Three of those modules are stubs that `internal/chart/testdata/guacamole/extract.pl` writes for the Guacamole `use` cases (`Module`, `My::Module`, `My::Module::Foo`). Each holds only `package` and `our $VERSION`. The cases import `foo` and `bar` from them, but the stubs export nothing, so perl imports nothing and neither RD nor the loader reads any fact beyond the module being declared. Asked to choose between exempting the three by name, accepting "read on both sides", and changing the count, perigrin: "I’m not sure I understand fully the issue, I really don’t like special cases and this sounds like something we should just fix". With the cause explained, he was asked whether to fix it at the source, by making the stubs export what the cases import, or to reword the criterion. perigrin: "Stubs export what's imported (Recommended)". `extract.pl` writes each stub with `use Exporter 'import'`, an `@EXPORT_OK` naming what the cases import (`foo` and `bar`), and those subs. The per-module rule holds with no exception. Any Guacamole golden or ratchet key that moves is listed with this reason.
- **The loader's disagree branch for a sub's readings** (the loader issue 01a24d84-bd66, after its first gate, 2026-12-10). When two readings of one `sub` statement agree on its name and prototype, the loader counts them as one fact. When they disagree, it leaves the module uncertain. The worker found no Perl that perl 5.42.0 compiles in which two readings disagree on a prototype: the only ambiguity is `sub f { ... }`, read as a traditional sub or a signature sub, and both give an empty prototype. The one input that reaches the branch, `Helper::x { sub f ($) { 1 } };`, is refused by perl 5.42.0 and accepted by the chart. Asked whether to remove the branch and record that acceptance as a chart defect, test the branch with the perl-invalid input, or keep it untested, perigrin: "Remove it; log chart defect (Recommended)". The branch goes. A disagreement then falls to the general certainty guard, which is tested: a fact not in every reading leaves the module opaque. The chart's acceptance of `Helper::x { sub f ($) { 1 } };` is recorded as a residual for the milestone that owns it.
- **Correction to the entry above** (the loader issue, 2026-12-10). The orchestrator's gloss "A disagreement then falls to the general certainty guard" was wrong. The traditional and signature readings of one `sub` statement are a single node, so the general guard never sees them. If they ever disagreed, the later reading would overwrite the earlier one without warning. The ruling stands on its own premise: perl 5.42.0 accepts no input in which they disagree. The silent overwrite is recorded as a residual beside the chart's acceptance of `Helper::x { sub f ($) { 1 } };`. perigrin's words in the entry above are unchanged.
- **The lexer's hand-kept builtin tables beside `CORE.tpm`** (M1a execute, issue 01a24d84-bd4c, F4, 2026-12-10). `internal/lexer` keeps `niladic`, `unidor`, `xterm` and `blockTaking` (`keyword.go`) and `handleTakers` (`lexer.go`) by hand, and each states a fact `CORE.tpm` states too. `TestLexerHandKeptTablesAgainstCORE` compares them, and `internal/chart/testdata/m1a/lexer-hand-kept-tables.txt` lists every difference. `blockTaking` and `handleTakers` equal `CORE.tpm`. `niladic` lacks six words `CORE.tpm` gives an empty prototype. `unidor` is nine of 84 named unaries, a distinction `CORE.tpm` does not state. `xterm` lacks fifteen words. The lexer lexes `CORE.tpm` itself, so these tables fall outside the bootstrap of `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md` §2.2.
  - **Derive or list:** asked whether to derive the tables from `CORE.tpm` now, which needs a lexer bootstrap of its own and a `CORE.tpm` fact for UNIDOR, or to list them for a later milestone, perigrin: "List until M6 (Recommended)". The five tables stay. The list file names M6, the step that retires RD, as where they are revisited, and the test fails if a table or `CORE.tpm` moves a difference.
  - **`glob` missing from `xterm` and `continue` missing from `niladic`:** both are lexer defects against perl 5.42.0 (`glob { a => 1 }` is an anonymous hash, and `continue / 2` is division). Asked whether to file them as lexer issues or leave them recorded in the list, perigrin: "File as lexer issues (Recommended)". Two chain issues outside this milestone fix them in `internal/lexer` with RD tests, and F4's list file records them.
- **F4's list, after the bootstrap premise was measured** (M1a execute, issue 01a24d84-bd4c, 2026-12-10). The entry above said the lexer's tables would need a bootstrap of their own. Measured on 2026-12-10, that is not so. With all five tables emptied, `TokenizeTyped` over the 17 `internal/parse/declarations/*.tpm` files, `CORE.tpm` included, gives the same tokens as with them. As a control, untyped `pop // 2` and `time / 2` change when the tables are emptied. So there is no bootstrap cycle. `CORE.tpm` records feature gating only in a comment, and it has no fact for `unidor`'s words. Asked whether "List until M6 (Recommended)" stands, perigrin: "Keep list until M6 (Recommended)". F4 ships as ruled. The list file says there is no bootstrap cycle, as measured, and that deriving waits on `CORE.tpm` stating feature gating and `unidor`'s fact as data. The entry above is unchanged.
- **Where feature gating goes when M6 derives the lexer's tables** (M1a execute, issue 01a24d84-bd4c, F4, 2026-12-10). perigrin asked: "Feature gating can happen via optional loading in a feature.tpm no?" When it was proposed to add that to the list file's header as a direction for M6, perigrin: "yes, add it to the header". It is a direction for M6, not a ruling on how M6 will do it.
- **`->` in a library's relation, which CORE.tpm does not declare** (M1a execute, issue 01a2612a-1897, 2026-12-10). The libops fixture `internal/chart/testdata/libops/declarations/My/Ops.tpm` states `:looser(->)`. CORE.tpm has no `->` line: RD reads it only through the stopgap `undeclaredOperators` in `internal/parse/operators.go` (waiting on 01a11923-baeb), which puts `->` tighter than `++`, and the chart's order has no `->` level, so the relation has nothing to order against. Asked whether to declare `->` in CORE.tpm and remove RD's stopgap for it, have the chart copy the stopgap, or drop `:looser(->)` from the fixture, perigrin: "Declare -> in CORE.tpm (Recommended)". Chain issue 01a26254-7404 does it ahead of 1897; the form of the line is proposed to perigrin before it is declared. `?:` stays with 01a11923-baeb.
- **The form of `->`'s CORE.tpm line** (M1a execute, issue 01a26254-7404, 2026-12-11). perl 5.42.0 measures `->` as left associative, looser than the terms and tighter than `++`. Three forms were proposed, each needing a new CORE-only class name `ARROW` (like `BITAND`) and the term level re-anchored as tighter than `->` in both parsers, with the postfix `(`, `[`, `{` staying in RD's stopgap because neither reader can read a line for them: B, untyped `sub -> :infix(ARROW) :tighter(++) :assoc(left);`, which both readers refuse today; A, `sub -> :infix(ARROW) :tighter(++) :assoc(left) (Any $x, Any $y) Any;`, which neither reader needs changed but which states an unmeasurable right-side type, needing a recorded upper-bound row in the measured-types test; C, a postfix form that moves RD's level label and the chart's tables. perigrin: "A: typed infix, Any", then: "Except it's not Any .... Ref Code Unknown". Asked whether that means `(Ref $x, Code $y) Unknown`, perigrin: "(Ref $x, Code $y) Unknown". The line is `sub -> :infix(ARROW) :tighter(++) :assoc(left) (Ref $x, Code $y) Unknown;`.
- **Correction to `->`'s right-side type** (M1a execute, issue 01a26254-7404, 2026-12-11). After the entry above, perigrin: "Technically I think it's CodeRef|String". CORE.tpm has `CodeRef` but spells its string type `Str`, with no type named `String`. Asked whether he meant `(Ref $x, CodeRef|Str $y) Unknown` or a new type `String`, perigrin: "(Ref $x, CodeRef|Str $y) Unknown (Recommended)". The line is `sub -> :infix(ARROW) :tighter(++) :assoc(left) (Ref $x, CodeRef|Str $y) Unknown;`; the entry above is unchanged.
- **`->`'s result type, and its measured-types row** (M1a execute, issue 01a26254-7404, 2026-12-11). The ruled line's result `Unknown` cannot be read: `internal/types/names.go` keeps `Unknown` out of the names a `.tpm` may write ("a declaration that knew nothing would say nothing"), and both readers refuse it. Asked whether to write the result as `Any`, make `Unknown` writable, or omit it, perigrin: "Returns List". The line is `sub -> :infix(ARROW) :tighter(++) :assoc(left) (Ref $x, CodeRef|Str $y) List;`. Asked how `TestCoreOperatorTypesMatchMeasured`, whose rows are all measured goldens, treats `->`, whose right side cannot be measured, perigrin: "Add a row restating it (Recommended)": an `infix ->` row equal to the ruled line, commented as restating the ruling. The entries above are unchanged.
- **The scope swap's verdict-key moves** (M1a execute, issue 01a24d84-bddd, 2026-12-11). With the ratchet's verdicts graded under the chart's loader scope instead of an imports-only scope, three keys moved that the bar issue's run had not: `chart-accepted-perl-refused` 225→223 (`T1/mojolicious_mount_lifecycle_regression.t` and `T1/mojolicious_skipped_closure_lifecycle_regression.t`, which perl refuses, are now refused by the chart too), `readings-collapsed` 100→92 and `readings-total` 232577→226878 (23 perl.git files change reading counts, none changes verdict). `bar-lost`, `refused-unlisted` and `oracle-wrong` stay 0. Asked whether to accept the moves into the baseline with their reasons or stop and investigate, perigrin: "Accept, record reasons (Recommended)".
- **Widening `->`'s left side** (M1a execute, issue 01a265a2, 2026-12-11). 01a26254-7404's gate 1 found that `Ref $x` does not cover a class-method call (`Foo->new`), whose invocant is a string; nothing types `->` from CORE.tpm, so no inference moves. Asked whether to widen it to `Ref|Str`, perigrin: "Widen -> to Ref|Str". The line is `sub -> :infix(ARROW) :tighter(++) :assoc(left) (Ref|Str $x, CodeRef|Str $y) List;`; the entries above are unchanged.
- **Where a library operator stops applying (K12)** (M1a execute, after issue 01a24d84-bdf4, 2026-12-12). A library operator applies from the end of its `use` statement to the end of the file (the 2026-11-10 "File-wide for now", which M1a §5.5 lifts only for where an operator or import starts). perl's `%^H` is lexical. Asked to explain K12, which the orchestrator first framed as whether an operator ends at a block's `}` or at `no`, perigrin: "`no` doesn't end a scope". Asked whether that makes `no` a positional off (as `unimport` deletes the operator's `%^H` key from that point), has no effect, or leaves only `}` as an end, perigrin: "`no` is a positional off". Asked whether an operator should stop at the `}` of the block it was imported in, perigrin: "} isn’t the only scope end". The orchestrator's reading, put to perigrin: the operator lasts to the end of the lexical scope enclosing its `use` (a block's `}`, including a sub body, a `package NAME { }` block or a control block; the end of a string `eval`; the end of the file), and a `no` naming its module switches it off from its own position. Asked whether that lands in M1a or a later milestone, perigrin: "Later milestone, name it in the README". Chain issue 01a2678e carries it, filed in chart-perly-w4-followups until a later chart milestone exists, and the README's `TestLibraryOperatorsLimits` passage names the difference until then.
- **Correction to the entry above: the README** (2026-12-12). The orchestrator edited the README's `TestLibraryOperatorsLimits` passage to restate the ruling and cite 01a2678e. perigrin: "This doesn't belong in the README … It's just a know issue/defect for now". The edit was dropped; the defect is carried by chain issue 01a2678e, and the README is unchanged by this ruling. perigrin's words in the entry above are unchanged.
- **What `internal/chart/README.md` holds** (M1a execute, during issue 01a24d84-be15, 2026-12-12). perigrin: "The README should just explain the directory it's in and the context of the files … nothing about process … it should be evergreen". The README is 4,270 lines, about 240 of which carry process (rulings, chain issue ids, assessment K-numbers, design § references, `shortcut:` and upgrade notes), and every chain issue's "README first" step adds more. Asked when it becomes evergreen, perigrin: "New issue, before close-out (Recommended)": an issue in chart-m1a-declarations, ahead of the README close-out issue, rewrites it. Asked where a known defect lives, which the README states today as `shortcut:` lines, perigrin first chose "Chain issues only (Recommended)", then: "No I was wrong on that last answer. It should just be evergreen." The ruling is that the README is evergreen; no separate rule for known defects was made.
- **Known differences from perl and the chart README** (M1a execute, issue 01a267bb, 2026-12-12). The rewritten README kept a short "Where the chart and perl differ" section; its gate found about 30 differences pinned by tests dropped from it, while those tests' failure messages still say to update the README line. Asked whether the README carries none of them, a complete evergreen list, or a one-sentence pointer to the tests, perigrin: "None in the README". The section is removed; the tests that pin each difference are the record, and their failure messages stop pointing at the README.
- **The oracle subject names in the final bar run's criteria** (M1a execute, issue 01a24dbb-0068, 2026-12-13). Its criteria and the milestone's expected a subject `chart-ownscope`; since the scope swap the oracle prints `chart` for the chart under its own scope and `chart-rdscope` under RD's. Asked whether to reword the criteria or rename the subject in code, perigrin: "Reword criteria (Recommended)". The criteria read `chart` as own scope and `chart-rdscope` as RD scope; the anchor still reads `chart` from `bar-rdscope.txt`, which was RD scope when taken.
- **Drift, the declarations close-out, and branching before M1b** (2026-12-13). perigrin: "This feels like we have drifted from the main goal of integrating the chart parser / replacing the RD parser". Offered to collapse the close-out and to assess whether branching has to land before M1b, perigrin: "Collapse the close-out and assess whether branching blocks M1b". 01a24dbb-0068 absorbs the verdict reading (01a24dbb-008b, cancelled) and the milestone close (01a24dbb-00c0, cancelled); the README close-out (01a24dbb-00a1) is cancelled, its work done by the evergreen rewrite. The verdict reading uses the bar run's own oracle and ratchet runs rather than six interleaved ones. The branching assessment is under way.
- **Whether `psc check` keeps RD as its default until M3** (after chart-m1a-declarations' close, 2026-12-13). The orchestrator's assessment of whether branching blocks M1b found that the chart refuses a whole file at its first error, so on a file with a syntax error `psc check` on the chart would lose that file's other diagnostics until M3's recovery lands, and asked whether `psc check` keeps RD as its default until then. perigrin: "We aren't going to do a release until the cut over so there is no reason to keep psc check on RD". `psc check` moves to the chart at M1b; no RD default is kept for the gap before M3.
- **What `lower` does at a site the chart reads more than one way** (M1b's open question, 2026-12-13). Asked whether `lower` takes the first reading, refuses the site with a diagnostic, or carries both readings into the analysis, at a site with several readings or one the chart marks as undecidable, perigrin: "Refuse the site with a diagnostic."
- **Where to start after chart-m1a-declarations** (2026-12-13). Asked whether to start M1b's decision now, with the census (01a24d84-be2e) and the forest issues be50, be66 and be81 running beside it, or to land all of chart-m1a-branching first, perigrin: "Start with the census".
- **What comes after the census** (2026-12-13). The census (01a24d84-be2e, perigrin/pvm#764) merged and chart-m1a-declarations closed. Of the 275 branch points, the linear stream matches perl at 249, differs at 15 and 11 are unknown; chalk has none. Asked whether to design M1b next, execute the branching issues be50, be66 and be81 first, or do both in parallel, perigrin: "Design M1b (Recommended)".
- **What M1b does about multi-reading sites before `psc check` switches** (2026-12-13). Measured on origin/pu `31a74534`, chart scope from `load.Load`: an input has a site with more than one reading in 52 of 270 conformance cases, 19 of 29 `internal/psc/testdata` files and 163 of 224 chalk `lib/` files. Most sites are a `sub` name token (bareword or lexical) or a `sub` body read with and without signatures; without those two kinds, 39 of 307 static test inputs and 95 of 224 chalk files still have one. Asked whether M1b narrows the readings features and declarations decide before the switch, M2 comes before M1b, or `psc check` switches and the expected outputs show the refusals, perigrin: "Narrowing first (Recommended)". The option as offered: the switch waits until the conformance corpus has no refused site, and chalk's remaining sites are listed as M2's.
- **The chart's consumer API** (M1b design, 2026-12-13). The orchestrator proposed a second `lower` reader for the chart beside RD's, with positions read only through the forest's own functions. perigrin: "This sounds like we didn't design the api right". Asked whether the gap was the chart's output or `lower`'s input, perigrin: "The SPPF and the CST should have the same interface/API".
- **RD in M1b** (M1b design, 2026-12-13). Asked whether RD's tree implements that interface through an adapter, so `lower` has one reader and the RD-vs-chart comparison stays at `lower.File`, perigrin: "No, let's drop RD entirely now".
- **The route after dropping RD** (M1b design, 2026-12-13). perigrin: "Why have we picked the order of M1-6 that we've picked? This seems suboptimal". The orchestrator answered that the order assumed RD as a safety net until M6, and proposed: the consumer API, narrowing, cut over and delete RD, error recovery, the rest of M2, then incremental if needed. Asked for that order or another, perigrin: "Consumer API -> M3 -> cut over". This answers the open question of what the editor does on a broken buffer between the cut-over and M3: with M3 before the cut-over, there is no such gap.
- **Narrowing for `psc`** (M1b design, 2026-12-13). After the route ruling, the orchestrator placed narrowing beside M3 as the cut-over's precondition, per "Narrowing first (Recommended)". perigrin: "I don't think narrowing serves our purpose for psc/pvm". Asked what `psc` should do at a site with several readings, perigrin asked: "What does lower do exactly?" After the orchestrator's answer (`lower` turns RD's CST into the vocabulary `infer` reads, with `Hole` for what it cannot interpret, and the two largest kinds of site probably lower identically, unmeasured), perigrin: "Yeah I don't think we can lower *without* inference …". This supersedes "Narrowing first (Recommended)" and "Refuse the site with a diagnostic." for M1b; how `lower` and `infer` carry readings is open.
- **How readings reach inference** (M1b design, 2026-12-13). Offered either `lower` adding an `Alternatives` node whose readings `infer` types and filters (the orchestrator's pick), or `infer` walking the forest directly with `lower` dissolved into it, perigrin: "Infer walks the forest".
- **A site inference cannot settle** (M1b design, 2026-12-13). Asked whether `psc` reports a node where more than one reading stays consistent with what `infer` knows as a diagnostic, or types it `Any` silently as it treats a `Hole`, perigrin: "Report things we can't infer as a diagnostic".
- **The shape of the consumer API** (M1b design, 2026-12-13). Offered (1) one generic view, a CST being a view whose every node has one reading; (2) accessors generated per rule over that view (the orchestrator's pick); or (3) a Go interface with separate SPPF and CST types behind it, perigrin: "3".
- **What rules a reading out** (M1b design, 2026-12-13, from the builder check on `2026-12-13-chart-consumer-api-design.md`). Asked whether only declared facts rule a reading out (the orchestrator's pick, so a bug in the user's code is reported rather than steering the parse) or type errors too, perigrin: "Type errors too".
- **Survivors that agree** (same date and source). Asked whether several surviving readings that give the same analysis are still a diagnostic, perigrin: "No diagnostic (Recommended)".
- **What `psc` runs on during the consumer-API milestone** (same date and source). Asked whether `psc` keeps the old `lower` and `infer` on RD until the cut-over (the orchestrator's pick) or moves to the chart and the new `infer` at the consumer-API milestone, with no recovery on broken buffers until error recovery lands, perigrin: "Move psc at A".
- **Features an imported module turns on** (M1b design, 2026-12-13). The orchestrator's example of "type errors too" hiding a bug assumed `psc` cannot tell whether `use My::Base` enables signatures. perigrin: "Why not?" The orchestrator found the chart's lexer marks every feature "maybe on" after any `use` of a module that is no quiet pragma, without reading the module (`featuresAfter`, `internal/chart/lex/lex.go`). perigrin: "`perl` handles this by parsing the import immediately no?", then: "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope". The loader tags a module's `import` with the hint calls it makes, and the lexer applies them from the `use` onward.
- **"Type errors too" at its measured size** (chart-consumer-api assessment, round 2, 2026-12-13). The ruling was made on the orchestrator's example, which claimed import tags would leave few sites for `infer` to choose; round 2 found 2,275 sites in 163 of 224 chalk files still reach `infer`, and the tags settle almost none. Asked whether to keep the ruling at that size, rule out readings by declared facts only, or keep it with a note at every site a type error decided, perigrin: "Keep, report the misses". `infer`'s picks are graded against perl's and wrong picks are reported as their own figure, not gated.
- **`strict` barewords** (same session). Asked whether a "Bareword not allowed" error under `use strict` counts as a type error that rules a reading out, perigrin: "No, report it (Recommended)".
- **The CST built from `infer`'s choices** (same session). Asked whether a CST built from `infer`'s choices satisfies the 2026-11-28 ruling "Even the CST differing isn't bad as long as our CST is more accurate to the actual source", perigrin: "Yes, it's our best reading".
- **How `infer` settles a fact many sites share** (chart-consumer-api assessment, round 7, 2026-12-13). Finding K1: the design did not say whether `infer` chooses one node at a time or one unknown fact at a time, where many sites rest on one unknown (a hint an unreadable `use` may set, or whether a name is a sub); per node admits combinations perl cannot produce (`use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}`, accepted by the chart, refused by perl 5.42.0 with signatures on and off). Asked per fact or per node, perigrin: "Neither seems correct". Offered either that `resolve` settles hints and an undetectable one is a diagnostic at the `use`, or that the guess is the wrong frame, perigrin, quoting "The guess is the wrong frame.": "We just discussed how we aren't guessing we need to parse the use line and detect the facts it brings". `infer` never chooses a fact a `use` brings: it is detected from the `use` line and the module and settled in `resolve` once per fact; one the loader cannot detect is a diagnostic at the `use` (the orchestrator's wording of the consequence).
- **A module the loader cannot read** (same assessment, round 8, 2026-12-13). perigrin: "We aren't guessing we are building the SPPF based on our best understanding of the code". Asked whether, for `use Unread` where the loader cannot read the module, the SPPF is built as if `Unread` brings nothing (one reading, and a diagnostic at the `use`) or keeps both readings, perigrin: "Build it as if Unread brings nothing", and: "We can't "keep both" since one reading is nonexistent". The orchestrator applies the same to the rest of the loader's undetectable cases (an `import` it cannot tag, a run-time argument, a string `eval`, a call through a variable, a source filter).
- **G1 against "taken as absent"** (same assessment, confirmation round, 2026-12-13). Participants found that building as if an unreadable source brings nothing drops perl's reading wherever that source is real, against G1's `oracle-wrong` 0 (e.g. `T1/feature_import_in_begin_eval.t`). Offered: exclude such sites from G1 and report them; keep G1 and return to keeping both readings; or keep G1 and make the loader detect these sources well enough that nothing in the oracle corpora is taken as absent, perigrin: "Detect more".
- **What an undetected export is** (same assessment, confirmation round, 2026-12-13). Participant L found that building as if an unreadable module brings nothing makes the chart refuse a file at the first call to one of its exports (`use Carp; croak "bad";`), where today the chart treats an unread import as a sub of unknown prototype. Asked whether an undetected export is a sub of unknown prototype or absent, perigrin: "What does Perl do? My guess it assumes it's got the default prototype". The orchestrator reported, on 5.42.0: an undeclared `croak "bad"` is a syntax error; an imported sub with no prototype is a list operator; a module perl cannot locate aborts compilation at the `use`. perigrin: "That's the answer to all of these questions … "what does Perl do?"".
- **Where the loader looks for a module** (same assessment, second confirmation round, 2026-12-13). Participants found that "searching perl's own `@INC`" refuses files perl compiles: `psc` often has no perl to ask (the e2e harness runs with none), it searches the file's own directory as a stand-in for `-I`, and its `.tpm` stubs (Moose, Mojolicious::Lite, Future::AsyncAwait, the tests' `My::Lib`) declare modules perl cannot load. Asked whether a `.tpm` locates a module whose `.pm` cannot be found, perigrin: "Yes, .tpm locates (Recommended)". The option as offered: a module is located if its `.pm` is on `@INC` or a `.tpm` declares it, and "Can't locate" applies only when neither holds. Asked which `@INC` the loader searches, perigrin: "Invocation's @INC (Recommended)". The option as offered: `@INC` as perl would have it for this invocation — `psc`'s roots (the file's directory, `-I`, `PERL5LIB`, the project's `lib`), `use lib` and `BEGIN { unshift @INC }` earlier in the file, then the resolved perl's default; where `psc` has no perl, a miss is a loader gap (a diagnostic at the `use`), not a refusal.
- **`psc`'s extra roots** (after the chart-consumer-api assessment, 2026-12-14). Participants noted that the loader's `@INC` as accepted included the file's own directory and a project `lib`, which perl does not search (perl dropped `.` in 5.26), so `psc` could locate a module perl reports as "Can't locate". The orchestrator had read "Invocation's @INC (Recommended)" as covering them, because the option as offered named them, and asked whether that was meant. perigrin: "It should follow Perl". The loader searches only what perl would for the invocation: `use lib` and `BEGIN { unshift @INC }` earlier in the file, `-I` as passed, `PERL5LIB`, then the resolved perl's default. "Yes, .tpm locates (Recommended)" stands.
- **A's start: G7 projected over 100 ms** (chart-consumer-api-a, issue 01a272ea-9fec, 2026-12-14). The start record (`docs/assessments/chart-consumer-api/a-start.md`) measured G7 on this machine before any A work at medians of 94.6 to 108.7 ms, against committed medians of 81.1 and 87.3 ms, and tagging every sub a module defines at no more than 4.5 ms, projecting 99.1 to 113.2 ms. The question as asked said four of six runs were over 100 ms; it is three, and the record was corrected. Offered: tag every sub as designed and judge G7 at the re-time issue against the conditions the committed medians were taken under, a real overrun stopping for perigrin then; or make the loader's tagging lazy or cached first, perigrin: "Proceed; G7 at re-time (Recommended)". G7's 100 ms bound is unchanged.
- **A's start: refused inputs and absent imports** (chart-consumer-api-a, issue 01a27252-eab2, 2026-12-14). Stop J-R14: building as if an import the loader cannot tag brings nothing changes the reading at 0 oracle sites, 16 sites in 3 chalk `script/` files and 207 sites in 89 T1 files (mostly behind `use threads`). Offered: proceed, listing the changed sites and giving each `use` its loader-gap diagnostic, with closing gaps such as `threads` left as ordinary loader work in A; or hold dependent work until the loader detects more, perigrin: "Proceed, report them (Recommended)". Stop K-R10: "Can't locate" would refuse 6 T1 files perl 5.42.0 compiles, because %INC already holds the module (four set `$INC{...}` in a BEGIN before the `use`, two reach it through `BEGIN { X->import }`). Asked what the loader should do, perigrin: "Do we even track %INC?" The orchestrator reported that the loader keeps its own table of the modules it has read, which acts as %INC for those modules only, and ignores the file's own writes to %INC. Offered: follow perl by reading literal `$INC{'M.pm'} = ...` writes in a BEGIN before the `use` (and the `X->import` paths that make them), treating M as located with its facts from the same-file package, and making a miss a loader gap where a write cannot be computed; or a loader gap only; or refuse the 6 files, perigrin: "Follow Perl: read %INC writes (Recommended)".
- **Hints a shipped `.tpm` cannot yet carry** (chart-consumer-api-a, issue 01a27252-eb21, 2026-12-14). The loader reads the hints a module's `import` turns on from its `.tpm` through a `:hint(...)` attribute, and a declared `import` with no `:hint` was read as setting none. Moose.tpm, Moose/Role.tpm and Mojolicious/Lite.tpm then stated "sets no hints", where the real modules turn on strict and warnings (Lite also utf8 and a feature bundle). Adding the `:hint` lines breaks RD's `.tpm` reader, which refuses the attribute, and changing RD is the design's anti-goal (§6). Offered: leave the shipped `.tpm` files and RD alone, read a `.tpm` `import` with no `:hint` as a loader gap at the `use` rather than as setting none, and add the `:hint` lines at the cut-over when RD is gone; or let RD ignore `:hint`; or keep these hints in a chart-only file, perigrin: "Gap until RD retires (Recommended)".
- **Perl's compile-time state in the loader** (chart-consumer-api-a, during execution, 2026-12-14). perigrin: "Do we need to pick up some of the compile time MOP from chalk to model application state?" The orchestrator answered that the shape, not the code, should be taken: one compile-time state per load (a stash per package, `%INC`, `@INC`, the hint scope), each entry known, unknown with a reason, or absent, because every blocking finding in eadc's and eb21's review gates was a route the loader's per-module records did not model. It recommended an amendment for perigrin to rule on before eb47 starts. perigrin: "Yes, write up the amendment before eb47". The amendment is `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, proposed; its content is not yet ruled on.
- **The amendment's direction after round 1** (assessment of `2026-12-14-chart-compile-time-state-amendment.md`, round 1, 2026-12-14). All four participants (direction, architecture and rulings, perl semantics, loader codebase) said modify; three said the direction was sound. Three (D2, P1, L2) found that its central promise, that a route the loader does not model lands as unknown, needs one rule rather than a list: code perl runs at compile time that the loader has not shown to leave the state unchanged writes unknown. Participant D found that rule needs no state model; participant L measured the restructure at about 3,288 of the loader's 3,790 non-test lines, with G7 already at 3 of 6 runs over 100 ms. Offered: the rule now, with per-package open/closed status, folded into eb47 on the existing loader and the full state model deferred to a later amendment once RD's differentials retire at C; or the full state model in A with the participants' fixes; or either plus a test-only perl differential, perigrin: "Rule now, model later (Recommended)". Module-wide `Dynamic`/`Opaque` stay until C under the option as offered.
