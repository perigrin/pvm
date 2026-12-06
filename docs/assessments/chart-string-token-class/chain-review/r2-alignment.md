# chain-review r2: coverage lens (crochet:alignment), `chart-string-token-class`

I re-read both issues with `git zhi issue show <id> --format json` from `/home/user/pvm`, and both round-1 reports. I ran no heavy command; I used the premise runs the brief records.

## Verdict: pass (blocking 0; residual 1 open, P2, which its raiser holds as residual by design)

## Round-1 rows

| Row | Was | Repair | Settled? |
|---|---|---|---|
| A1 | BLOCKING | crit 02 now names "string, heredoc or readline" and ten spellings: `"…"`, `'…'`, `qq`, `<<'E'`, `<<"E"`, `<<E`, `<<~E`, `<FH>`, `<$fh>` and `<*.c>`. Each is checked against step 1's rule | **Yes.** Every form in the title is now covered. A split that leaves heredocs or readlines with both classes fails crit 02. Crit 07's strict `terminals-per-token` fall now also checks the split over the corpus, though only in aggregate |
| A2 | BLOCKING | 2481e's key criterion runs the ratchet. Both the measured keys and the committed baseline must equal `a5085fb0`'s 27 answer keys | **Yes.** At `a5085fb0` there are 30 non-timing keys; 30 minus 3 (`items-per-token`, `set-reuse`, `readings-total`) is 27, and the count is asserted. An empty ratchet output gives `m=""`, which differs from `b`, so the criterion goes red rather than vacuous. The brief records it green at `6b135fb7` |
| A3 | RESIDUAL | `tdt-aligned` is frozen again. Crit 06 asserts 23, and the Rework is corrected | **Yes.** 30 minus 7 exempt (`items-per-token`, `set-reuse`, `readings-total`, `readings-collapsed`, `terminals-per-token`, `tdt-unseen`, `oracle-exact-chart`) is 23, which matches the assertion. The brief records crit 06 green |
| A4 | RESIDUAL | 2481e's PASS greps anchored with `^` | **Yes** |
| A5 | RESIDUAL | step 3: replace class keys one for one, one constant prefix per toke.c token type, and stop and report rather than list a key in `unseen-reviewed.txt` | **Yes** |
| A6 | RESIDUAL | 2481e premise run done; its measured criterion is green | **Yes** |
| P1 | RESIDUAL | crit 07 now requires `terminals-per-token` to fall strictly (`lt`) | **Yes.** It is red at base for the stated reason and green on a lowered baseline. The fall is guaranteed: every string, heredoc and readline token goes from {THING, FUNC} to one class (`verdicts.go`, `measureVerdicts`). Those tokens are far more than the 0.0005 that `%.3f` needs to register a change |
| P2 | RESIDUAL | no criterion change. 2481e now names the review gate as owner of the mutation check (postmortem change 4) | **Stands as RESIDUAL.** I do not promote it. Postmortem change 4 places the deletion check "at the gate", so the spec assigns it there and coverage holds. Only P can demote or withdraw it |
| P3 | RESIDUAL | Rework now says `oracle-exact-chart`'s `ge` is this issue's own choice, and `tdt-aligned` is frozen | **Yes.** This matches `compare.go`: `oracle-exact-chart` is in no gate map |
| P4 | RESIDUAL | relabelled `model:opus` | **Yes** |
| P5 | RESIDUAL | same as A5 | **Yes** |

I promote no row.

## New from the repairs

I found none that is blocking or worth a row. Checked:
- **Crit 07's `lt` arm.** `awk` compares the values as numbers, because `-v a=1.243` is a numeric string, so "1.243" against "1.100" is handled correctly. The `le` and `ge` arms are unchanged.
- **2481e's frozen set includes `readings-collapsed` and `terminals-per-token`.** That is correct for 2481e, which must not move the forest. 112e re-baselines only after 2481e is done, so the two criteria never judge the same baseline.
- **Step 3's "one constant prefix per toke.c token type".** A key is `(terminal, Kind, Prefix, …)`, so one THING-constant prefix shared across Quote, HeredocOpen and Readline still gives one key per kind. Every key it replaces or merges was seen before, so `tdt-unseen` cannot rise for that reason.
- **The heredoc and readline FUNC rows.** These currently carry no `Prefix`. They must gain an interpolating prefix, or they would still admit a constant heredoc or readline. Step 5 ("FUNC the interpolating ones") and crit 02 together require that, so nothing more is needed.
- **The dry run.** It still extracts 13 commands for 13 checkbox lines, per the brief.

## Coverage (updated)

- **Requirements.** 16 applicable; 16 addressed (100%). 15 are verified by a criterion, a recorded premise run or a closed prerequisite (94%). The one that is not is the 2481e "fails when lost" property. The spec assigns it to the review gate (P2), so it is covered by design.
- **Scope.** 2 issues, both traced, so 0 phantom features.
- **Dependencies.** 3 edges, none wrong.
- **Scenarios.** 112e has 5 positive and 4 negative; 2481e has 3 positive and 1 negative.

## The open question (restated after the repairs)

There are now three movers, and each is one a token-class split legitimately moves.
- **`terminals-per-token`** must fall, so `lt` is right.
- **`tdt-unseen`** may not rise, so `le` is right; it is the ratchet gate.
- **`oracle-exact-chart`** may not fall, so `ge` is right. The issue imposes it; WIDER can become EXACT. EXACT becoming WRONG or no-answer is held by the frozen `oracle-wrong` and verdict keys.

`tdt-aligned` is correctly frozen, because it is computed only from `internal/lexer` and the fixtures. No frozen key is one the split legitimately moves, and no key is missing.
