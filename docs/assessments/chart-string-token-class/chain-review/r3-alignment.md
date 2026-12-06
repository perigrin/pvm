# chain-review r3: coverage lens (crochet:alignment), `chart-string-token-class`

I re-read `01a2481e` with `git zhi issue show 01a2481e --format json`, including its full `body`, and the milestone body with `git zhi milestone show`. I also read `r2-pushback.md`. I reran nothing; I used the premise run the brief records.

## Verdict: pass (blocking 0; residual 1 open, P7)

## Open rows

| Row | Raiser's state | Repair | Settled? |
|---|---|---|---|
| P6 | BLOCKING (P) | 2481e's key criterion is now `112e` crit 04's exact command: the measured non-timing keys equal the committed `baseline.txt`. A note in the issue body makes "`baseline.txt` untouched" a review check: `git diff --quiet <base> -- internal/chart/testdata/ratchet/baseline.txt` | **Yes.** Details below |
| P7 | RESIDUAL (P) | the milestone Records will gain the `--timeout 1800` line together with the gate's result | **Repair is adequate, but not yet in Records.** The milestone body I read ends at the 2026-12-06 rework record and has no timeout line. 1800 s covers the longest recorded run, about 8 min, with room for load queueing. P7 stays open until the line is written; I do not promote it, because the cure is an invocation flag |
| P2 | withdrawn by P in r2 | — | closed. I had held it as residual only because its raiser did |
| A1–A6, P1, P3–P5 | settled in r2 | unchanged by this round's repair, except A2, re-checked below | settled |

## Re-check of A2 under the P6 repair

A2's point was that 2481e's key criterion must *measure*, not just read a file. The new criterion still does, and it holds on every tree verify will judge.

- **At 2481e's own commit.** If 2481e moves an answer key without re-baselining, the measurement differs from the unchanged `baseline.txt`, so the criterion goes red. An empty ratchet output is red through `[ -n "$m" ]`.
- **Re-baselining is the remaining gap.** 2481e could re-baseline to make a moved key pass. That case has moved from a criterion to the review gate's `git diff --quiet` check, which the issue states and which the review gate reads. The criterion therefore no longer catches it by itself, but the chain still checks it.
- **At milestone close, after `112e` re-baselines.** `112e` crit 04 requires that same equality, so 2481e's criterion is green exactly when `112e`'s crit 04 is. This removes the cross-issue contradiction P6 found.
- **`112e`'s `a5085fb0` comparisons** (crit 06, 07) are safe at close. `112e` is the last issue and `a5085fb0` is a fixed commit, so nothing moves under them.

## New from the repairs

Nothing blocking. One observation, which I do not file as a row: at milestone close, verify runs the identical ratchet command twice, once as 2481e's key criterion and once as `112e` crit 04, each about 455 s. That cost is covered by P7's `--timeout 1800`, and it is a consequence of P6's chosen fix (a), not a defect.

## Coverage (unchanged from r2)

- **Requirements.** 16 of 16 are addressed. 15 of 16 are verified by a criterion. The 16th, 2481e's "fails when lost", is assigned to the review gate by postmortem change 4 and recorded in the issue.
- **Scope.** 0 phantom features.
- **Dependencies.** 3 edges, none wrong.

## Open question

My r2 answer stands. There are three movers, and each is legitimate:
- `terminals-per-token` must fall (`lt`);
- `tdt-unseen` may not rise (`le`);
- `oracle-exact-chart` may not fall (`ge`).

There are 23 frozen keys, and none of them is one a token-class split legitimately moves. No key is missing.
