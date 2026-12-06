# chain-review r1: coverage lens (crochet:alignment), `chart-string-token-class`

Read at `origin/pu` = `6b135fb7`. The chain was read with `git zhi milestone show`, `git zhi issue list --milestone chart-string-token-class --all` and `git zhi issue show` on `01a2200c-112e`, `01a2481e` and the third blocker `01a243c1-8390`. Code was read with `git show origin/pu:<path>`. I made no worktree and ran no heavy command.

## Verdict: findings (blocking 2, residual 4)

## Check 1: requirements coverage

I count 16 applicable spec requirements. All 16 (100%) are addressed by an issue's steps. 13 of 16 (81%) are verified by a criterion, a recorded premise run or a closed prerequisite.

| # | Requirement (source) | Issue | Verified by |
|---|---|---|---|
| R1 | `"…"` split, constant to THING and interpolating to FUNC (ruling B; 112e Context) | 112e steps 3–5 | crit 01, 02 |
| R2 | `qq` rule written down (112e step 1) | 112e | already FUNC-only (`perly.go` 'Q' row). Nothing needs to change |
| R3 | heredoc openers by toke.c's rule (ruling B; issue title) | 112e steps 1, 3, 5 | **no criterion** (A1) |
| R4 | readline vs glob by toke.c's rule (ruling B; issue title) | 112e steps 1, 3, 5 | **no criterion** (A1) |
| R5 | the accepted language does not change (112e "Language check") | 112e | crit 06 freezes the verdict keys |
| R6 | prune first, then rework (12-05 "Prune first") | milestone | prune closed, 112e blocked by `01a243c1-8390` (done). Rework recorded |
| R7 | goldens committed with their reason (D5; "Test + golden together") | 112e step 6 | crit 03, 09 |
| R8 | timing base moves to the prune's (D5) | 112e | crit 04, 06 exclude the timing keys. The base is `a5085fb0` |
| R9 | superset differentials named, extras recorded, not gated (F2) | 112e step 8 | crit 08 |
| R10 | `readings-total` reported, not gated (12-05 "Add a reported key") | 112e step 8 | exempt in crit 06 |
| R11 | pin the Leo and branch-set `advanced = true` paths (review Q1) | 2481e | crit 1, 2 |
| R12 | the perl.git twins on a forest-moving issue (postmortem 1) | 112e | crit 05 |
| R13 | premise run of every criterion (postmortem 2) | — | 112e: done. 2481e: **not run** (brief). This is chain-review's own duty, so it is not filed |
| R14 | each `advanced = true` either pinned or argued unreachable (postmortem 4) | 2481e steps 1–3 | crit 1, 2 |
| R15 | PASS pattern anchored (12-05 "Anchor the pattern") | 112e, 2481e | 112e yes. 2481e no (A4) |
| R16 | extras have no bound (12-05; brief) | 112e | respected: no criterion bounds extras |

Postmortem change 3 does not apply. The new prefix values are `grammar` constants alongside `PackageName` and `CoreQualified`, not an option or a production switch.

## Check 2: scope compliance

Both issues trace to the spec, and there are 0 phantom features. 112e traces to ruling B and the rework. 2481e traces to review Q1 and postmortem 4. 2481e step 3 may replace a production line with an assertion, which traces to postmortem 4's "argued unreachable".

## Check 3: dependency direction

The chain has 3 edges, and none is wrong.
- `01a2481e` blocks `01a2200c-112e`. There is no code dependency. This is risk ordering that the spec itself states (Q1: "This lands before `01a2200c-112e`, which moves the forests again"). It holds.
- `01a243c1-8390` (done, prune milestone, README rewrite) blocks 112e. It stands in for "prune first" and is already satisfied.
- Neither issue's criteria depend on the other's output. 2481e is meant to leave `baseline.txt` unchanged, and 112e then re-baselines.

## Check 4: acceptance criteria completeness

Both issues have positive and negative scenarios. 112e has 5 positive and 4 negative. 2481e has 3 positive and 1 negative. The problems are with what two of them check (A1, A2).

## Findings

### A1: BLOCKING (`01a2200c-112e`): heredoc and readline/glob classification has no criterion

- **Evidence.** `lex.prefix` (`internal/chart/lex/lex.go`) returns 0 for every kind but Quote, Number, Variable and Word (`case k != lexer.Quote || tx == "": return 0`). So `HeredocOpen` and `Readline` tokens currently match both `{"THING", Kind: HeredocOpen}` / `{"THING", Kind: Readline}` (`perly.go`, rows after the Quote THING rows) and `{"FUNC", Kind: HeredocOpen|Readline, NotNext: nextNotParen}`. Each such token is therefore both THING and FUNC, which is the same defect as `"…"`.
- The issue's title, its Context and step 1 all name heredocs and readline/glob. Its criteria do not:
  - crit 01 is `TestQuotePrefixFollowsToke`, which by name and subject is `lexer.Quote`;
  - crit 02 is "No `"…"` token is both THING and FUNC".
- `tdt-mismatch` (frozen at 0) would catch a heredoc or readline split that went the *wrong* way. It cannot catch a split that was *never made*, because a set that still holds both terminals never mismatches (`tdt.go`: a mismatch needs the set to lack the aligned type).
- So a change that splits only `"…"` passes all 9 criteria while delivering 1 of the title's 3 forms. Its verification is incomplete.
- **Suggested action.** Widen crit 02 to "No string, heredoc or readline token is both THING and FUNC". Keep the test name or give it a neutral one, such as `TestQuoteHeredocReadlineHaveOneClass`. The test should iterate `<<'E'`, `<<"E"`, `<<E`, `<<~E`, `<FH>`, `<$fh>` and `<*.c>` as well as `"…"`. Alternatively, add one criterion for the heredoc and readline forms.

### A2: BLOCKING (`01a2481e`): the negative criterion passes vacuously

- **Evidence.** The criterion compares `git show a5085fb0:…/baseline.txt` with the committed `internal/chart/testdata/ratchet/baseline.txt`. Nothing in 2481e's steps edits `baseline.txt`, and `make test` does not run the ratchet. In `Makefile`, `test:` is separate from the `chart-ratchet:` target (`go run ./internal/chart/cmd/ratchet`), and the Makefile calls that target advisory.
- So the criterion is green whatever the change does to the forest. That includes 2481e step 3's path, which edits `recognize.go`'s `builder.complete`. "The ratchet's answer keys do not move" is never measured.
- **Suggested action.** Give it the measured form that 112e's crit 04 already uses: run the ratchet, filter to the same non-timing keys and compare with the committed baseline. Then keep the file-equals-`a5085fb0` comparison, so that a re-baseline cannot satisfy it. This costs about 455 s. The alternative is to drop the criterion and say so, because the toys and `make test` carry the issue.

### A3: RESIDUAL (`01a2200c-112e`): `tdt-aligned` cannot be moved by this change, so its exemption is unneeded

- **Evidence.** `tdtKeys` (`internal/chart/cmd/ratchet/tdt.go`) counts `total` over `lexer.Tokenize(f.Src)` (package `internal/lexer`) and `aligned` over the fixture's pair lines (`TDT_FIXTURES`). Both are counted before the token table `tt` is consulted. 112e changes `internal/chart/lex` and `internal/chart/grammar`, not `internal/lexer`.
- The rework says "a change to token classes can move each of them". That is false for `tdt-aligned`.
- The `ge` direction keeps the exemption safe, but freezing the key would be stricter at no cost.
- **Suggested action.** Move `tdt-aligned` back to the frozen set. Crit 06's count then becomes 23, and crit 07 keeps three movers. Otherwise, correct the rework's sentence.

### A4: RESIDUAL (`01a2481e`): PASS patterns are unanchored

- **Evidence.** 2481e's crit 1 and 2 grep `"--- PASS: TestPruneKeeps…("` with no `^`, unlike 112e and the 12-05 "Anchor the pattern" ruling.
- The pattern is harmless here, because a subtest line reads `TestX/sub (` and so cannot match `TestX (`. It is inconsistent all the same.
- **Suggested action.** Prefix `^`.

### A5: RESIDUAL (`01a2200c-112e`): a new token-class key that no fixture sees stops the issue

- **Evidence.** `tdtKeys` treats each distinct `(terminal, keyText)` as a key, and `keyText` includes `Prefix`. 112e adds prefix constants, so it adds or renames keys.
- With a 1:1 split under a correct rule, seen-ness carries over, and `tdt-unseen` does not rise. Each old key's aligned tokens are exactly the new key's.
- If the worker gives a form its own prefix that no fixture holds (for example `<<~'E'` apart from `<<'E'`), then:
  - `tdt-unseen` rises, which fails crit 07 and the ratchet's own `mayNotRiseWhenComplete` gate;
  - `tdt-unseen-unlisted` leaves 0, which fails crit 06.
- Listing the key in `unseen-reviewed.txt` fixes only the second.
- This is the gate working as designed, not a criterion error.
- **Suggested action.** Add one sentence to step 3: each new prefix's class must be seen in the TDT fixtures, so prefer one constant prefix per toke.c token type over one per spelling.

### A6: RESIDUAL (`01a2481e`): premise run not done (postmortem 2)

The brief says 2481e's criteria have not been run. Its toy criteria are red by construction. Its ratchet criterion is green, but vacuously (A2). This is noted for chain-review's own step and is not a chain defect.

## The open question: the four added movers

I traced each key to the code that computes it.

- **`terminals-per-token`: legitimate; `le` is right.** It is `terminals/tokens` over non-perl.git files (`verdicts.go`, `measureVerdicts`), where `terminals` is the size of each mapped token's terminal set. The split removes one of {THING, FUNC} from every string, heredoc and readline token. So it falls, and it cannot rise unless the change adds rows elsewhere.
- **`tdt-unseen`: legitimate; `le` is right.** The keys are renamed or added (A5). Under a correct 1:1 split it holds, and it can fall if keys merge. A rise means a key that no fixture sees, which the ratchet itself forbids.
- **`oracle-exact-chart`: legitimate; `ge` is right.** It is the chart's EXACT call sites against perl's facts (`oracle.go`, `measureOracle`). Removing the reading toke.c never produces can turn WIDER into EXACT. EXACT into WRONG is held by the frozen `oracle-wrong`. EXACT into no-answer is held by the frozen verdict keys.
- **`tdt-aligned`: cannot move.** It is computed only from `internal/lexer` and the fixtures (A3). The exemption is harmless under `ge`, but it should stay frozen.

**Should any of the 22 frozen keys move? No.** I checked each one a token-class split could touch:
- `lex-unmapped` (`lex.Lex` over `tt`) must stay 9: each new prefix must have a class;
- `tdt-mismatch`, `tdt-unseen-unlisted` and `tdt-unaligned-unlisted` must stay 0 (`zeroWhenComplete`), and `tdt-mismatch` is in effect a free check that the split follows toke.c;
- `precedence-covered` comes from the fixture alone (`precedenceCoverage(dir)` in `internal/chart/precedence.go`), so it cannot move;
- `chart-beats-rd`, `chart-accepted-perl-refused`, `rd-accepted-chart-refused`, `chart-accepted-both-refused`, `superset-recognized`, `superset-population(-perlgit)` and `collapse-over-limit` are verdicts, which the language check says hold;
- `oracle-exact-rd` and `rd-accepted-perl-refused` are recursive descent's, so they cannot move.

**Is a key missing? No.** No legitimate move would hit a frozen key. Beyond the four, the exempt set holds `items-per-token`, `set-reuse`, `readings-total`, `readings-collapsed` and the timing keys. That covers the original "readings-collapsed, the digests (goldens, not ratchet keys) and the reported keys" for every reported key this change can move.

**Count check.** At `a5085fb0` there are 30 non-timing keys. 8 are exempt, which leaves 22 frozen, and that matches crit 06's assertion.
