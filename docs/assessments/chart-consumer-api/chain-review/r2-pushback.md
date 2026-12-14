# chain-review r2: pushback (plan quality): chart-consumer-api-a

Participant: pushback, round 2. I re-read the chain with `git zhi issue list --all --format json` (44 issues). `git zhi verify chart-consumer-api-a --dry-run` exits 0 and prints 434 lines. Every command it extracts passes `sh -n` (0 failures). The 6 "unverifiable" lines are still the milestone's prose lines, which issues replace later (see the table below).

I re-ran round 1's checks against the edited criteria. I did not rely on the diff.

## Recommendation: **pass**

No blocking finding is held, and the edits add no new blocking defect.

## Releases

- **PB1: released.** I ran ecde's corrected check against the live milestone. It now exits **1** with the 6 prose lines present; round 1's version exited 0. Replacing all 6 lines is what turns it green, as intended.
- **PB2: released.** In eb5c and ecca, the escape is now `grep -qE "A(.s start)?: chart-accepted-perl-refused rise.*perigrin: \""`. The only existing mention of the metric in `rulings.md` (the 2026-12-11 scope-swap entry) does not match this heading. A rise therefore needs a ruling written in this milestone, with perigrin's quoted words. a242's negative #3 uses the same form. I relied on the fixer's four fixtures for this regex and did not re-run them. The heading-plus-quote shape is the same one I checked in round 1 for eaa1, eab2 and eac8.
- **PB3: released.** In ec5a, the list is now `internal/psc/testdata/recovery-skips.txt`, compared both ways by `TestRecoverySkipsCarryReason`, with "an empty reason included". `test -s` confirms the file is not empty. Step 22 writes the file, not the issue body.

Round 1 residuals also addressed:
- **PB6 / PB7:** ec34 now checks `TestKnownMissListTwoWay` in the milestone.
- **PB8:** ec46 checks `TestKnownMissGovernsPSCReaders` itself.
- ec5a's line is now owned through ec46 and ec34.

The six prose lines are each now replaced by an issue that also checks the replacement:

| Prose line | Replaced by |
|---|---|
| G1 chalk | eb11 |
| G5 known-miss | ec34 + ec46 |
| G5 no golden edited | ec34 |
| G8 | ebfb |
| §5.3 refusal codes | ec80 |
| between A and B | ec5a |

ec5a's milestone line names ec5a's own tests. ecde's check, now working (PB1), is the catch-all for that line.

## What the edits added, checked

**ea8d's per-stop guard is correct.** I ran it against fixtures:

| Fixture | Exit |
|---|---|
| R2 at `perigrin`, only K-R10's heading recorded | 1 |
| R2's heading recorded without a quote | 1 |
| R2's heading recorded with a quote | 0 |
| K-R2 has its ruling, R2 is `perigrin` with none | 1 |
| Every stop `none` | 0 |

`grep -qx "stop $k: …"` is an exact-line match, so `R2` does not match `K-R2`.

**New stop issues 9fec (F23) and a242 (K-R2)** have the same shape as eaa1: an exactly-one-stop-line check, plus their own heading with perigrin's quoted words. 9fec also guards G7's 100 ms bound in the milestone text, and a242 guards the 223 baseline. Their edges are F23 → eb32 and K-R2 → eb5c. These match what each stop gates.

**ec5a's timing additions:**
- `BenchmarkLatencyAnalyze` exists on pu (`internal/psc/latency_bench_test.go`). The criterion's `-run "^\$"` quoting survives `sh -c`. Run on pu it reports `25.00 ms/p50 28.94 ms/p99`, so it is **green today**.
- That is a regression guard, not a vacuous check. The benchmark imports `lower` and `parse` today, and ec5a's own `! git grep … internal/lower\"|parse\.(…)` over `internal/psc` forces step 27's repoint onto the new `infer`. A `b.Fatal` emits no `ms/p99`, so the check goes red.
- The figure line in `a-infer-timing.md` is report-only, as G3 is B's row.

## The fixer's open question: ecde's "every stop sent to perigrin has a ruling"

**Residual (R2-1), not blocking.** It still passes on any `A.s start:` heading. But it is now redundant, not the guard:
- ea8d's loop checks each of R2, K-R10, J-R14, F23 and K-R2 against its own heading and quote.
- eaa1, eab2, 9fec, a242 and eac8 (R-P21) each check their own stop.
- `--state complete` re-runs every done issue's criteria, so a mismatched ruling fails the close whatever ecde's line says.

The weak line is only a misleading summary. **Suggested:** replace it with ea8d's loop plus an R-P21 clause against `a-loader-gaps.md`, so it states what it claims. Otherwise, reword it to "at least one ruling entry".

## New residuals

- **R2-2: the critical chain is now 17 issues**: ea8d → **eab2** → eadc → eb21 → … → ecde. The cause is the alignment fix "eab2 blocks eadc". The second link on the critical chain is now a human ruling. It costs nothing when both stops read `none`, but it waits on perigrin otherwise. ea8d now blocks 11 issues. Both follow from the design, so I note them and do not block on them.
- Round 1 residuals not touched here stay as recorded and are not promoted: PB4, PB5, PB9, PB10, PB11, PB12, PB13 (cancelled-blocker edges), PB14, PB15.

## Not checked

- I did not run `make test`, the ratchet, `g7.sh`, the chalk scripts, or any `go test` criterion that names a test not yet written.
- I re-read the bodies of the edited issues only where their criteria changed, plus the ec5a steps that the new criteria depend on. Issues whose acceptance criteria did not change were not re-read in full.
