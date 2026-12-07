# crochet:chain-review: chart-m1a-declarations and chart-m1a-branching, round 2 brief

`brief-r1.md` still governs: subject, sources, rules, the blocking test, the report form. Re-derive from the live chain (`git zhi`), not from this brief; name what you read.

## What changed since round 1

The live chain was edited between rounds to answer round 1's blocking findings only. The change, as a diff of the exported bodies and dependency fields, is `r1-repair.diff` in this directory. Read it **last**, after the chain and your checks. Fresh dry-runs: `dryrun-declarations-r2.txt`, `dryrun-branching-r2.txt`.

| Finding | Repair (as the repairer reports it) |
|---|---|
| L1 = P2 | C4 now blocks B7; B7's Context says the orchestrator completes chart-m1a-declarations before dispatching B7; the branching milestone body says the same |
| L3 = P1 | A14, C4 and F5's milestone checks read `jq -r .resolution`, or `jq -r .body \| awk "/^## Records/,0"`, or `.state` |
| L4 = P3 | `g7.sh` prints by default and records only under `G7_RECORD=1`; each median line carries `branching=on|off` read from the binary; F2 and the branching G7 criterion key on `branching=on`; A17 gained a negative that a run without `G7_RECORD=1` leaves the record unchanged |
| L5 = P4 | O1 lists every path outside `internal/chart` the bodies edit (three docs paths, `internal/parse/testdata/tpm-differences.txt`, two verdict-reading files); O1 now blocks A2 and B1 |
| L2 | B1 has a `.tpm` `:infix` library-word construct row with a census disposition; B7 has `TestFixupLibraryInfixWord` |
| P5 | A5 says the 27 file tests are added; it lists `TestTPMStatementCounts` as moved (`sub` 2,920 → 2,947) with a guard; A2 states both counts |

Two edits go beyond the letter of a finding; judge whether they stay within it: the extra O1 paths found by grep (L5 asked that every such path be listed), and A17's added negative (L4's fix enforced).

## This round

**Resumed participants (alignment L, pushback P):**
1. Say whether each of your blocking findings is settled. Only you may release your own. You are biased toward finding your own bar met; say so where you release. Predict what each repair would also have to change before checking it; hunt for what the repair broke; re-run what proved each finding.
2. Read every residual row in both round-1 reports, not only your own, and promote any you judge blocking, with grounds.
3. Raise anything new. Declare what you did not re-examine.

**Fresh reader (F):** you have not seen round 1. Do not read `r1-*.md`, `r1-repair.diff` or this table until your report is written. Read the chain cold. Your job is to find a blocker, not to find something.

Report as `brief-r1.md` says, to the path your dispatch names.
