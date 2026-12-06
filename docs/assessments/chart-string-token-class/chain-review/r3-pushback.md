# chain-review round 3: pushback (plan-quality lens), `chart-string-token-class`

**Verdict: pass.** Blocking: 0. Residual: 0.

I re-read `01a2481e` with `git zhi issue show 01a2481e --format json` and read `r2-alignment.md`. I reran no command.

## Open rows

| Row | Repair | Settled? |
|---|---|---|
| P6 (BLOCKING, mine) | `01a2481e`'s key criterion now runs the same command as `112e`'s crit 04: the measured non-timing keys must equal the committed `baseline.txt`. It no longer compares with `a5085fb0`. | **Yes.** `112e` re-baselines to its own measurement, so after it lands the committed baseline still equals what the ratchet measures, and 2481e's criterion stays green at milestone close. At 2481e's own commit, "measured = committed" plus an untouched `baseline.txt` means the answer keys did not move. The issue now records the untouched file as a review check, and gives the exact command: `git diff --quiet <base> -- internal/chart/testdata/ratchet/baseline.txt`. The premise for this command is recorded green at `6b135fb7` (455 s). The dry run still extracts 13 commands for 13 lines. |
| P7 (RESIDUAL, mine) | Issue close and milestone close pass `--timeout 1800`. This goes in the milestone Records with the gate's result. | **Yes.** 1800 s covers the longest recorded criterion, about 8 min, with margin for load queueing. It is the value the prune milestone used to close with the same ratchet and `make test` criteria. |
| P2 | Withdrawn by me in round 2. Alignment holds it as residual, which is its own call. | No change. |

## Anything the repairs introduced

None that rises to a row. I checked three things:

- **2481e's criterion now allows a re-baseline.** A worker who edited `baseline.txt` to match a moved forest would pass the criterion. The review check named in the issue closes that gap. The issue's steps have no reason to touch the baseline, and step 3's assertion changes no item count, so the cheapest path to green is still the work itself.
- **`112e`'s `a5085fb0` comparisons stay stable at milestone close.** `112e` is the chain's last issue, so nothing moves the baseline after it.
- **One command shared by two issues.** At milestone close, verify runs the same ratchet command for both issues, which doubles the slowest criterion's cost. That is a cost, not a defect.
