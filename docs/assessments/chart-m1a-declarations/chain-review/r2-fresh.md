# chain-review round 2: fresh reader (F)

**Read:** worktree HEAD `d07bf9af`. Both milestones and all 36 issues were read through `git zhi milestone show … --format json`, `git zhi issue list --milestone … --all --format json` and `git zhi issue show <id> --format json`. The last `updated` stamp on any issue was 2026-12-07T00:17:45Z. I also read the decision (revision 4, `64420d21`), the minute's "Residuals for refinement", the two 2026-12-06 rulings sections, the chain README, RFC 0001's class rules and the code under `internal/chart`, `internal/lexer` and `internal/parse`. `internal/` is unchanged from `100d59c8` to HEAD (`git diff --stat 100d59c8 HEAD -- internal/` is empty). I read no `r1-*.md` report, no `r1-repair.diff` and no part of brief-r2 beyond the F paragraph.

Key map used: O1 `aacf`, A1 `bc40` … A17 `be15`, C1–C4 `0068/008b/00a1/00c0`, B1 `be2e` … B9 `bf19`, F1–F5 `bf39/bf59/bf77/bf9a/bfb8`. All ids carry the prefix `01a24d84-` or `01a24dbb-`.

## Recommendation: modify

The structure holds. Declarations depends on no branching issue. B7 (the fix-up) waits for C2 and C4, and F1 waits for C4. Every "command named by its issue" line in both milestone bodies has an issue that replaces it. Every residual row in the minute is carried into an issue. Two criteria are defects in what the chain asserts. Each is a one-line fix.

## Blocking

### F1. BLOCKING — declarations, O1 (`01a24d84-aacf`): a guard criterion is red on the base and stays red on a correct edit

- **Criterion:** "The Isolation rule itself survives the edit" (`grep -q "unless perigrin rules another path in" internal/chart/README.md`).
- **Evidence:** at HEAD the sentence wraps across a line break: "…changes only `internal/chart/` unless perigrin rules another⏎path in for it." The single-line `grep` therefore fails today. `grep -n "unless perigrin rules another path in" internal/chart/README.md` printed nothing.
- **Bracket:**
  - Pass case: the builder also reflows that line, which the issue does not ask for. O1's only step is "add one sentence … after the existing chart-perly-w3 sentence".
  - Fail case: the builder does exactly what the step says and the criterion stays red.
- **Why blocking:** a guard meant to pass both before and after the work fails on the base. That is a criterion that cannot pass when the work is done as written.
- **Action:** key the guard on a phrase that sits on one line, for example `grep -q "unless perigrin rules another" internal/chart/README.md`, or on the paragraph through the same `awk "/^\*\*Isolation/,/^\$/"` range the other three criteria use, joined with `tr '\n' ' '`.

### F2. BLOCKING — branching, B1 (`01a24d84-be2e`): the census stop applies an aggregate-derived threshold per corpus, where the spike's own perl.git rate already sits at 94% of it

- **What B1 says:** the threshold is "0.42 per thousand tokens (twice K18's full-field 0.21)". K18's 0.21 is the aggregate over all three corpora: 287 sites in 1,337,093 tokens (`assess/r4-codebase.md` K18).
- **What the criterion checks:** every corpus separately: `awk "\$1 == \"rate\" { n++; if (\$3 > 0.42) bad = 1 } END …" census.txt`.
- **The spike's per-corpus rates** (`spike/report.md` §1): T1 0.08, chalk 0, perl.git `t/` 0.39 (217 sites in 550,041 tokens).
- **Why the perl.git figure will rise:** the spike's count is a lower bound (D21: one toggle, with `foo (`, `-bar`, `foo ?`, print handles and indirect objects excluded). B1 is told to count by toke.c's rule over more constructs (`*`, `.5`, `x`, `//`, `-e`, `[`, `<$fh>`, the handle slot) and every token field. K18's field comparison alone added 28 sites.
- **Bracket:**
  - Pass case: perl.git has at most 231 points, only 14 more than the narrow spike count.
  - Fail case: perl.git has 232 or more. If K18's extra 28 sites split the way the spike's did (217 of 259 in perl.git), perl.git reaches about 240 points, a rate of 0.44, before any new construct is counted.
- **Consequence:** a correct census very likely trips the stop on a figure the assessment already knew and judged "rare and cheap" (K18 grounds). B1's criterion then cannot go green without being edited. Branching stalls at its first issue on a misapplied number, not on a real departure from the spike.
- **Why blocking:** the stated basis ("twice" the rate) is false for the corpus that matters, where the margin is 1.08×. This is one of the decomposer's five calls, marked for chain-review, and it does not hold.
- **Action:** pick one of these and say which in B1:
  - state the stop on the aggregate rate over the three corpora, at 0.42, which matches its stated basis;
  - keep it per corpus at twice each corpus's own spike rate, so perl.git's limit is about 0.78.

  Change the criterion's awk to match. Also correct "the spike's highest aggregate, 1.14": 1.14 is perl.git's forked files. The aggregates were 1.03 and 1.09, and chalk was 1.12, recorded as noise.

## Residual

- **F3. RESIDUAL — A14, A15, C1: the oracle-mode subject names after the scope swap are unstated, and the naming inverts.**
  - A14 defines the oracle lines `chart` (RD's scope) and `chart-ownscope`.
  - A15 makes the baseline key `oracle-exact-chart` the *own*-scope figure. Its step also swaps `defaultSubjects`, where the `chart` subject is built, to the loader's builder.
  - If a builder follows A15 literally and renames the subjects so they match, A14's "both sums positive" criterion goes red at declarations' completion gate, and so do C1's `chart-ownscope` checks.
  - If they don't rename, `chart` means RD's scope in oracle lines and the chart's own scope in baseline keys, and `bar-linear.txt` records both under that inversion.
  - **Action:** A15 names the oracle-mode subjects after the swap.
- **F4. RESIDUAL — A4, A6: the class additions contradict RFC 0001 text that A6's trigger does not cover.**
  - RFC 0001 says the levels of `&`, `|`/`^`, `<<`/`>>` and `..`/`...` "have no class: they are named by their operators" (perigrin, 2026-10-06, around line 605).
  - perigrin's later "Add the facts to CORE.tpm (Recommended)" overrides that.
  - A6 writes the second amendment only for "a new attribute, `:prefix`, a non-chaining spelling", so the RFC can be left false.
  - A4's `TestCOREEachOperatorOneClass` ("every infix spelling has exactly one class"), read literally, also requires classes on `,`, `=>`, `&.`, `|.` and `^.`. Those lines are bare `:infix` at `CORE.tpm` lines 1034–1036, 1098–1099 and 1110–1111, and no list names them.
  - **Action:** name the RFC passage in A6's trigger. Say whether "class" counts a level inherited through `:equiv`.
- **F5. RESIDUAL — A13, B7, B8: how the RD-scope conversion maps `PrototypeKnown: false` once the fix-up runs is unstated.**
  - The own scope marks such sites, and a marked site is graded not exact.
  - If the RD-scope subject decides those same sites, `bar-lost` rises by construction: 811 of 60,126 imports are opaque, dynamic or XS.
  - That stops the milestone through a path G12 already sends to perigrin, but late.
  - **Action:** say which mapping applies before F1.
- **F6. RESIDUAL — B9: `tdt-branch-miss` and `tdt-branch-absent` cover T1 and in-tree only.** `measureTDT` drops perl.git (`tdt.go:438`, `f.Corpus == "perlgit"`). perl.git holds 217 of the spike's 259 points. The milestone criterion says "at every decided point". B6 covers absence everywhere, but nothing checks a miss on perl.git.
- **F7. RESIDUAL — B-milestone body, A14, B7, C1, F1: the `oracle-wrong` criteria pass with a single scope.** They check `n < 3`. Three corpora give three lines per subject, so "under both scopes" is not enforced. Use `n < 6` while both scopes exist.
- **F8. RESIDUAL — A9: `TestEmbeddedLoadWithinBudget` puts a 40 ms wall-clock assertion inside `make test`.** That is `go test ./...` with package parallelism, on a shared 4-CPU machine, and CLAUDE.md requires 100%. Consider a build tag, or keeping the bound in `offline/` as G7 does.
- **F9. RESIDUAL — B7: two `{` cases are not covered.**
  - B7's `{` rule says a declared word that is not `(&…)` gives a hash. The minute says `()` refuses.
  - Without `indirect`, perl refuses an undeclared `foo {`. B7 does not say which branch the fix-up keeps when perl refuses both, or whether such a site is marked.
  - `TestFixupPerConstructRule` is table-driven, so the table wins, but the prose should agree with it.
- **F10. RESIDUAL — B7, A12: no API for loading in compile order.** B7 says "a module named only on a dead branch is not loaded … interleaved with loading". A12's build-then-load split reads every `use` from the file's forest before the fix-up, and the forest never loads. Name the caller-side loop or incremental fix-up API that reconciles the two, or weaken B7's claim to "does not apply".
- **F11. RESIDUAL — A11, `TestLoaderMatchesRDModuleFactsNonEmpty`.**
  - The criterion requires "each [module] with non-empty facts on both sides".
  - Pass case: every one of the 69 modules carries at least a package.
  - Fail case: a pragma or an empty module RD loads has empty facts. Then the criterion cannot pass.
  - **Action:** check against RD's 69 before writing it.
- **F12. RESIDUAL — wording left from the rewire and stale paths.**
  - O1 still says "under a split (D22, perigrin's, not asked here) it goes with whichever chain starts first". The split has been ruled.
  - B4 names `internal/chart/cmd/ratchet/precedence.go`, which does not exist.
- **F13. RESIDUAL — milestone G1/G6 criterion, A15, A13: the `git grep` guards also match comments.**
  - `parse\.(Imports|…)\b` matches comments: `forest/facts.go:294`, `forest/facts.go:1189` and several in `resolve.go`.
  - A13 names the line-294 comment but not 1189.
  - Harmless once seen, but the criterion is red for a comment.
- **F14. RESIDUAL — A9's last criterion (`grammar.Generate` not under `cmd/` or `internal/psc`) passes trivially in M1a.** `psc` does not run the chart until M1b. Keep it as a regression guard and label it that way.
- **F15. RESIDUAL — A14: `oracle-bar-lost` and `loader-refused-unlisted` are added as baseline keys but not to `compare.go`'s `mayNotRise`.** The ratchet itself would not catch a later regression. Only the milestones' greps of the committed value would.
- **F16. RESIDUAL — B7: "the orchestrator completes chart-m1a-declarations before dispatching" is prose, not an edge (rung 4).** B7 says so itself. If B7 lands first, declarations' completion gate re-runs `bar-lost 0` on a branching head. Record it in the execute plan.

## The calls that are not rulings

| Call | Contradicts the decision or a ruling? | Marked as a call? |
|---|---|---|
| G11 `{` by prototype and features (B7) | No. B1's table verifies it on perl 5.42.0. See F9 on two cases | Yes |
| G12 doubly-kept site counts as not exact (B8) | No. §3 has no exception for it, and drops go to perigrin. See F5 | Yes |
| A15 unread exports mean "cannot be known" (A11, B8) | No. It matches §4.2's "a site whose deciding declaration cannot be known … is marked" | Yes |
| D11 "no cache" means once per parse (A11) | No. Nothing outlives a parse, and reading once within it is needed for cycles | Yes |
| The file's own subs stay in the lexer (B7) | No. Those subs are positional, and nothing is injected mid-lex | Yes |
| A library operator's end is unchanged (A13) | No. The ruling decides where a fact starts, and the end is listed for perigrin | Yes |
| Census thresholds (B1) | Their stated basis is false. See F2 | Yes |
| Build then load (A12) | No. The caller still supplies `Scope` and the forest never loads. See F10 | Yes |
| B9's keys put to perigrin | Matches `main.go`'s `keys` convention. A14's keys rely on §8 instead, which is defensible | n/a |

## What I did not check

- I ran no tests and no ratchet, as the brief rules.
- The construct table, the census and every perl reading quoted in the issues are taken as written.
- The F2 bracket rests on the spike's per-corpus split. I did not recount K18's 287 sites per corpus.
