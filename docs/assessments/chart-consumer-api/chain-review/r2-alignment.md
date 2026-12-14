# chain-review chart-consumer-api-a, round 2: alignment (coverage lens, resumed)

**Recommendation: modify.** I release AL1, AL2, AL3 and AL4, and I raise one new blocking finding, AL9.

**What I read.** I re-read the live chain: `git zhi issue list --milestone chart-consumer-api-a --all --format json` returns 44 issues, plus `git zhi milestone show chart-consumer-api-a`. For each affected issue I read the body and checked its edges in the graph. I read the coordinator's list of changes only after that. I checked git-zhi's behaviour in a scratch repository, not from the documentation.

## Releases

### AL1 — released

eab2 now blocks eadc. eadc's blocked-by list is ea8d and eab2, and eaff and eb11 are held through eadc. eab2 is still blocked only by ea8d, so the edge creates no cycle.

Bias, stated: this was my own bar. I re-checked the other path into "Can't locate". eb47's `TestLoaderNoMissingModuleCantLocate` depends on eb21 and eb32, both of which eab2 holds. The ratchet's oracle runs in eac8 and the issues after it all come after eadc.

### AL2 — released

ec5a has a step that repoints `BenchmarkLatencyAnalyze` to time the new `infer` on `edit5k.pl`. It records `infer edit5k.pl: p50 <n> ms, p99 <n> ms` in `a-infer-timing.md`, ungated. It has two criteria: a grep on the record, and a run of the benchmark that checks the output for `ms/p99`.

At origin/pu, `internal/psc/latency_bench_test.go` already reports `ms/p50` and `ms/p99`. It imports `lower` today, which is why the step says "repoint", so the criterion has something real to check. The milestone's F3 row ("A times `infer` and reports it") is now true of the chain.

### AL3 — released

The routing is fixed:
- `01a272ea-9fec` takes F23 under the heading `A's start: G7 projected over 100 ms`, and blocks eb32. ecb7 is held through eb32 and eb70.
- `01a272ea-a242` takes K-R2 under the heading `A's start: chart-accepted-perl-refused rise`, and blocks eb5c.
- Each of the two requires its own heading and perigrin's quoted words on the same line.

ea8d's guard now loops over the five stops. Each stop that reads `perigrin` needs its own heading plus `perigrin: "`, so one stop's ruling no longer passes for another's. I checked the five heading strings in the guard against the headings named in eaa1, eab2, 9fec and a242, and they match. The fixed guard has a new problem, which is AL9.

### AL4 — released

bea2's G15 line now reads "left to incremental reparse, which is built after C only if G3 fails without it (design §5.3; M5 is removed, §5.4)". The comment it asks for in `checkpoint.go` names incremental reparse, not M5. The only remaining mention of M5 in any body is that sentence saying it is removed.

## New finding

### AL9 — blocking — ea8d's ruling guard cannot pass on ea8d's own work when a stop reads `perigrin`

- **Issues:** `01a27252-ea8d`, together with `eaa1`, `eab2`, `01a272ea-9fec` and `01a272ea-a242`.
- **Evidence:**
  - ea8d's last negative criterion requires a heading such as `A's start: <h>.*perigrin: "` in `rulings.md` for every stop that reads `perigrin`.
  - ea8d's steps only *send* the figure to perigrin and report to the orchestrator. Recording the ruling is the job of eaa1, eab2, 9fec and a242.
  - All four of those issues are blocked by ea8d.
  - So whenever any stop reads `perigrin`, ea8d's criterion stays red until an issue that cannot start before ea8d closes has done its work.
- **Measured on the installed git-zhi:** `issue edit --state done` does not refuse a failing criterion. It printed "1/1 acceptance criteria could not be verified, marking done anyway". So this is not a hard deadlock inside git-zhi. But under crochet:execute the criteria are run at review, so ea8d would be reopened against a red that only a later issue can turn green, up to three times, and then reported stuck. That is a criterion that cannot pass on its own issue's work, and a step that strands work, so it is a defect.
- **When it arose:** round 1's generic guard (`grep -q "A.s start:"`) had the same cycle. I missed it there. The AL3 fix sharpened the guard but kept it.
- **Suggested action:** remove the ruling check from ea8d. Each ruling is already guarded in its own issue with its own heading. In its place, ea8d can assert that every `perigrin` stop names the issue that will carry it, or simply that the stop lines exist, which its other criteria already check.

## Residuals (carried, not blocking)

- **AL10 (new):** 9fec and a242 say "heading and `perigrin: "` on one line". eaa1 and eab2 still say "under a dated entry headed …". Their criteria grep for `heading.*perigrin: "` on one line, so an entry written as a heading with the quote on the next line goes red. Align the wording in eaa1 and eab2.
- **AL11 (new):** ecde's "Every stop sent to perigrin has a ruling recorded" still accepts any `A's start:` heading for every stop, and it does not cover the `parenpos_test.go` ruling that eca6 now asks perigrin for. It is backstopped by ecde's "no other issue open" check and by each stop issue's own guard, so the gap is coverage, not correctness. Optionally, reuse ea8d's per-stop loop there and add the eca6 ruling.
- **AL5:** answered. eca6 names `parenpos_test.go` and the two tests in it, and routes the choice between deleting them and moving them to C to perigrin, to be applied in the deletion commit. There is no criterion for the ruling; see AL11.
- **AL6, AL7 and AL8** stand as in round 1. AL6 is the orchestrator's job of completing chart-m1a-branching and recording that its work moved.

## Coverage after the edits

- **New issues:** 2 (9fec and a242). Both trace to milestone stops, F23 and K-R2, and both say they are not "To perigrin" in the minute. There is no scope creep.
- **Prose milestone criteria:** each still has an issue that replaces it. eb11 takes G1 chalk, ebfb takes G8, ec34 takes the two G5 golden lines, ec5a takes the line about behaviour between A and B, and ec80 takes the refusal-code line.
- **Stops and their gates:**

| Stop | Issue that records the ruling | What it gates |
|---|---|---|
| R2 | eaa1 | eb21 and eb5c |
| K-R10 / J-R14 | eab2 | eadc, eaed, eb21 and eb32 |
| F23 | 9fec | eb32, and through it ecb7 |
| K-R2 | a242 | eb5c |
| R-P21 | eac8 | ecca |

- **Round 1 counts still hold:** 5 of 5 goal rows, 15 of 15 §5.3 deliverables, and all 5 "To A's start" residuals in ea8d. The 50 rows of "To A's refinement" are now all as stated.

## Not re-examined this round

I did not re-read the bodies the edits did not touch beyond grepping for M5 and stale hand-offs. That covers the loader, `resolve`, the API, `infer` and the refusal-code issues. I also did not re-run round 1's coverage greps over the unchanged issues.
