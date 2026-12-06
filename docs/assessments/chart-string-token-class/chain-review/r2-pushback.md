# chain-review round 2: pushback (plan-quality lens), `chart-string-token-class`

**Verdict: findings.** Blocking: 1 (P6, new). Residual: 1 (P7, new). Every round-1 row is settled.

I re-read both issues with `git zhi issue show … --format json` from `/home/user/pvm`, and read `git zhi verify --help` and `git zhi milestone edit --help`. I relied on the recorded premise runs and reran no heavy command.

## Round-1 rows: does the repair settle each?

| Row | Repair | Settled? |
|---|---|---|
| A1 (BLOCKING) | `112e` crit 02 now covers string, heredoc and readline. It names ten spellings, checked against step 1's rule. | **Yes.** The criterion's subject now matches the title's three forms. The command still checks only that the named test passes, so it is as strong as the test. Review owns the test's content, as for crit 01. |
| A2 (BLOCKING) | `01a2481e`'s criterion now runs the ratchet and compares both the measured keys and the committed baseline with `a5085fb0`. | **It settles the vacuity at 2481e's own commit.** The repair carries forward a defect from the original criterion, and makes it worse. See **P6**. |
| A3 / P3 | `tdt-aligned` is frozen (23 keys) and the Rework text is corrected. | **Yes.** 30 non-timing keys minus 7 exempt leaves 23, which matches crit 06. The premise run is green. The `oracle-exact-chart` rationale is now stated as this issue's own choice. |
| A4 | 2481e's greps are anchored. | **Yes.** |
| A5 / P5 | Step 3: replace keys one for one, one prefix per toke.c token type; on an unseen key, stop and report. | **Yes.** |
| A6 | 2481e's premise run is done; the measured criterion is green (about 8 min). | **Yes**, as a premise. The run's length feeds **P7**. |
| P1 | Crit 07 requires `terminals-per-token` to strictly fall (`lt`). | **Yes.** It is red at the base by design ("1.243 to 1.243") and green on a lowered baseline. It now witnesses the split in the corpus. `lt` at three decimals is safe, because every constant and interpolating string, heredoc and readline token loses a terminal. |
| P2 | No criterion change; 2481e now says the criteria pin only that the named tests pass, and that the review gate repeats step 2's mutation. | **Yes. I withdraw P2.** The ownership is now recorded where an executor and a reviewer will read it. |
| P4 | `112e` is relabelled `model:opus`. | **Yes.** |

## New findings

### P6: BLOCKING. `01a2481e`: its key criterion goes red permanently once `01a2200c-112e` lands, and so blocks the milestone's close

**Evidence.**

1. `git zhi verify --help` says the verify gate "finds all done issues, extracts … commands from their Acceptance Criteria sections, and executes each". `milestone edit --state complete` runs that gate. So when the milestone closes, `01a2481e`'s criteria run against the tree as it stands **after** `112e`, not at 2481e's own commit.
2. `01a2481e`'s criterion requires two things to equal `git show a5085fb0:…/baseline.txt`, minus only the timing keys, `items-per-token`, `set-reuse` and `readings-total` (27 keys):
   - the committed `baseline.txt`;
   - the ratchet's measured keys.
3. `112e` is required to move several of those 27 keys, in both the measured output and the committed baseline:
   - crit 07 demands that `terminals-per-token` strictly falls;
   - step 7 re-baselines;
   - its exempt set lets `readings-collapsed`, `tdt-unseen` and `oracle-exact-chart` move.
4. So after `112e` is done, 2481e's criterion fails with "an answer key moved in baseline.txt". Verify reports that as a regression and the milestone cannot complete. The two issues' criteria cannot both be green on one tree.
5. This was latent in round 1: the original committed-baseline comparison already included `readings-collapsed` and the three movers. I missed it then. The A2 repair adds a second comparison that breaks the same way.

**Action.** Make 2481e's criterion stable across `112e`. Either option keeps A2's point, which is to measure rather than only read the file:
- **(a)** Compare the measured keys with the committed baseline, not with `a5085fb0`, as `112e`'s crit 04 does. Exclude only the timing keys, plus `items-per-token`, `set-reuse` and `readings-total` if 2481e may move those without re-baselining. That stays true after `112e` re-baselines. "2481e does not edit `baseline.txt`" then becomes a review check of its diff, recorded in the issue.
- **(b)** Restrict the `a5085fb0` comparison to `112e`'s 23 frozen keys, so the two issues share one frozen set. This loses `readings-collapsed` as a guard for 2481e. A lost reading still shows in `oracle-wrong` and the differentials that `make test` runs.

Option (a) is the smaller change.

### P7: RESIDUAL. Three criteria run longer than verify's default per-command timeout

**Evidence.**
- `git zhi verify --help` gives `--timeout int  per-command timeout in seconds (default 300)`, and counts "criterion that timed out" as exit 1. `milestone edit` takes the same `--timeout`, where 0 means verify's default.
- Recorded runs that exceed 300 s:
  - `112e` crit 04 (ratchet): 455 s;
  - `112e` crit 09 (`make test`): 341 s;
  - 2481e's key criterion (ratchet): about 8 min.
- 2481e's `make test` is the same command as `112e` crit 09.
- Nothing in the crochet 0.9.0 skills passes `--timeout` (`grep -rn -- --timeout skills/` finds nothing). So a close run as execute runs it times these criteria out, which reads as a failure.
- I missed this in round 1.

**Why it is RESIDUAL, not BLOCKING.** It is cured by an invocation flag, not by the chain's content.

**Action.** Add a line to the milestone Records: issue close and milestone close must pass `--timeout 900` or more. The ratchet refuses above load 4, so allow for queueing.

## Summary

| Row | State this round |
|---|---|
| A1, A3, A4, A5, A6 | settled |
| A2 | settled as stated; its remaining defect is filed as P6 |
| P1, P3, P4, P5 | settled |
| P2 | withdrawn by its raiser |
| P6 | **BLOCKING**, new |
| P7 | RESIDUAL, new |

I demote nothing from the other lens.
