# crochet:review, chart-string-token-class, round 1: coverage lens (prefix C)

Subject: `git diff 67a74bec b938783f` (the #716 and #717 PRs), read in `.claude/worktrees/s-review` at `b938783f`. The runs below were made in a scratch worktree at `b938783f`. That worktree has been removed.

## Summary

- **One BLOCKING finding (C1).** `internal/chart/README.md` still says a string literal reads as `THING` or `FUNC`, and names this as one of the two main sources of collapse ambiguity. The diff made that false.
- **One RESIDUAL finding (C2).**
- **No milestone stop seen.**
  - Of the 39 non-timing keys, only the five on 112e's allowed list moved, in the directions allowed.
  - `oracle-wrong` is still 0.
  - No file's verdict changed. Two port snippets changed from a `grammar` refusal to a `table` refusal, but both are still refused.
  - The perl.git twins compared 620 of 620 files, with 0 extras.

## Spec coverage, item by item

### 01a2481e (Q1 of the prune review)

| Spec item | Delivered | How I checked |
|---|---|---|
| Step 1: a Leo toy and a branch-set toy in `judge_test.go`, built with the existing helpers and compared with `NoPrune` | `TestPruneKeepsLeoAdvancedItem` and `TestPruneKeepsBranchSetAdvancedItem`, sharing `checkPinned` | I read the diff. Each toy checks that it reached its path: a memo and `leoSteps > 0`, or a nil core and no memo. |
| Step 2: each mutation goes red for the named reason | yes | I repeated it at `b938783f` (below) |
| Step 3: the unreachability fallback | not needed, since both paths are reachable | the toys reach both paths |
| Positive criteria (2 tests pass) | pass | the unmutated run of `-run '^(TestPrune.*)$'`: ok, 9.0 s |
| Negative criterion (the baseline equals what the ratchet measures) | the gate and the runner ran it; I did not rerun the ratchet (load rule) | — |
| Review check: 2481e leaves `baseline.txt` untouched | yes | `git diff --quiet 67a74bec 07df8bb1 -- internal/chart/testdata/ratchet/baseline.txt` exits 0. 2481e's only file is `judge_test.go`. |
| The PR records each mutation | yes, #716 has a mutation table | `gh api repos/perigrin/pvm/pulls/716` |

I repeated the mutation on `recognize.go` (`advanced = true` replaced by `_ = advanced`, one line at a time), running `go test ./internal/chart/recognize -count=1 -run '^(TestPrune.*)$'`:

| Mutated line | Failing tests |
|---|---|
| line 522 (Leo) | only `TestPruneKeepsLeoAdvancedItem` |
| line 538 (core) | only `TestPruneJudgesPerLHS` |
| line 551 (branch-set) | only `TestPruneKeepsBranchSetAdvancedItem` |

Q1 is fully covered.

### 01a2200c-112e (ruling B, and the criteria as reworked)

| Spec item | Delivered | How I checked |
|---|---|---|
| Step 1: toke.c's rule, by function, for `"…"`, `qq`, heredocs, and readline or glob | the table in the #717 body, and the comments in `perly.go` and `lex.go` | I checked it against `/opt/corpora/perl5/toke.c`, in `yyl_dblquote` and `S_scan_heredoc`. It matches: whitespace may come before a quoted tag, `<<\E` is a constant, and `<<~` is handled. |
| Step 2: the probe | waived by ruling (2026-12-06) | not raised |
| Step 3: `lex.prefix` gets the new constant `grammar.ConstantString`, keys are replaced one for one, and `tdt-unseen` does not rise | `ConstantString = '\''`, which reuses the key `'…'` already had. `tdt-unseen` stays at 2967. | diff; baseline |
| Step 4: `refPrefix` restates the rule independently | regular expressions (`refConstDblQuote`, `refConstHeredoc`, `refReadline`). It also runs over the corpus through the reference test at `intern_test.go:329`. | diff |
| Step 5: in `perly.go`, THING takes the constant forms and FUNC the rest, and the comment is corrected | yes. Toke.c is now cited by function, not by line. | diff |
| Step 6: regenerate the tables and commit them with the goldens; the commit message says why each golden moved | yes (`af88d216`'s message lists each one) | `make -s chart-tables && git diff --quiet -- internal/chart/grammar` exits 0 |
| Step 7: re-baseline, recording before and after values with reasons | `5e86e3ce`, and the tables in the PR and the milestone | the frozen-key criterion exits 0 (23 keys). The mover criterion exits 0 (`terminals-per-token` 1.243 to 1.189; `tdt-unseen` and `oracle-exact-chart` unchanged). The baseline diff from `a5085fb0` is exactly the five allowed keys. |
| Step 8: record the extras next to the base figures | in-tree, judged and T1 3/4; guacamole, std5k and edit5k 0; perl.git 0 | the #717 body. The 617/620 "compared" count in `TestPrecedencePerlGitMatchesReference` was the same at the base: the worker re-ran it at `a5085fb0`, see `stc-exec/112e-worker.md:80`. `TestForestEqualityPerlGit` compared 620 of 620. |
| Positive criteria 1 and 2 (the two new tests) | they pass, and neither is vacuous | runs and mutations (below) |
| Criteria 4, 5 and 6, and the negative criteria 3 and 4 (the ratchet, the twins, the differentials, `make test`) | the runner passed 10 of 10 at `5e86e3ce`, and the gate reran them | not rerun (load rule) |

Checks that the two new tests are not vacuous. The baseline run passes both `TestQuotePrefixFollowsToke` and `TestStringTokenHasOneClass`. Then I mutated `lex.go` three ways:

| Mutation in `lex.go` | Result |
|---|---|
| removed the escaped-`"` skip in `constantDoubleQuote` | both tests fail on `"a\"b"` |
| made every readline constant | both fail on `<*.c>`, `<$x[0]>` and `<$>` |
| removed the `\` case in `constantHeredoc` | `TestStringTokenHasOneClass` fails on `<<\E` |

`terminalsAt` calls `t.Fatalf` when no token is at the offset, so the class test cannot pass by finding nothing.

The sequencing ruling was followed. #716 (2481e) merged before #717. The session windows recorded in the milestone are `67a74be..742d6e9` and `07df8bb..d17e1f6`.

## Findings

### C1: BLOCKING. The README still names string literals as a THING-or-FUNC ambiguity

- **Where:** `internal/chart/README.md`, in the `forest.Readings` bullet: "Most of the ambiguity that multiplies into a collapse is two token-table widths resolve does not decide: a string literal reads as `THING` or `FUNC`, and a named sub's name as `BAREWORD` or `PRIVATEREF`."
- **Evidence:**
  - `grep -n "string literal" internal/chart/README.md` finds it at line 2675, unchanged by the diff.
  - Since `af88d216`, `TestStringTokenHasOneClass` requires that each `"…"`, `'…'`, `qq`, heredoc opener and `<…>` carries exactly one of THING and FUNC. It passes.
  - The diff's own README edit, at line 1292, now says "so each such token admits one".
  - `readings-collapsed` fell from 835 to 100. The PR gives the reason as "the THING-or-listop choice on a string no longer multiplies readings".
- **Grounds:**
  - The live document now contradicts itself, and it contradicts the code.
  - The sentence names, as a current main source of collapse, the very ambiguity this milestone removed.
  - Under doc-first, the live layer must be true when the delivery merges.
  - The fix is cheap. But a reader of this sentence would aim the next ambiguity milestone at a problem that no longer exists.
- **Remedy:** remove the string-literal clause. Restate what makes up most of the remaining collapse (100 statements) only if that is measured. Otherwise say only that the named-sub `BAREWORD`/`PRIVATEREF` width remains.

### C2: RESIDUAL. Step 1's forest assertion is met by implication, not stated directly

- **Where:** `internal/chart/recognize/judge_test.go`, `checkPinned`.
- **Evidence:**
  - Step 1 of 2481e asks to "assert the item survives the prune and the forest holds the advanced parent's alternative (compare with `Options.NoPrune`)".
  - `checkPinned` asserts that the item survives, and that every chart set equals NoPrune's set item for item. It never calls `Build`, and never inspects a forest.
- **Grounds:**
  - If every set equals NoPrune's, then `Build` gets the same chart, so this is stronger than the step requires. The intent is met, and step 2's mutations go red on the chart assertion.
  - Two things are still recorded:
    - The criterion's wording ("the forest holds") describes something the test does not literally check.
    - The test would not notice a future change that makes `Build` read something other than the sets, such as refusal records, differently under the prune.
- **Remedy:** none needed for acceptance. If wanted, add one `Build` comparison with NoPrune in `checkPinned`, or reword the step in the postmortem.

## Observations (not findings)

- `internal/chart/lex` now imports `internal/parse`, for `parse.IsReadlineTerm`. The README's isolation paragraph ("The chart reads `internal/lexer` and `internal/parse`") allows this, so no live document is falsified.
  - It does mean the chart lexer's readline rule is the RD parser's rule.
  - `refPrefix`'s independent regular expression is the only cross-check, and the corpus reference test runs it.
- The `shortcut:` comment in `lex.go` covers non-ASCII readline names. The README's quote-likes "Known limits" list mentions neither that limit nor the known `<Foo'Bar>` limit. The latter is already known, so I do not raise it again.
- `CLAUDE.md`: the diff touches nothing it describes.
- `README.md`: no claim describes as pending work that this diff has completed.

## Counts

1 BLOCKING (C1), 1 RESIDUAL (C2).
