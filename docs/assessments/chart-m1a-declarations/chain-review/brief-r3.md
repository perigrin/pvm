# crochet:chain-review: chart-m1a-declarations and chart-m1a-branching, round 3 brief

`brief-r1.md` still governs: subject, sources, rules, the blocking test, the report form. Re-derive from the live chain (`git zhi`), not from this brief; name what you read.

## What changed since round 2

The live chain was edited between rounds to answer round 2's blocking findings only. The change is `r2-repair.diff` in this directory (`r1-repair.diff` is round 1's). Read it **last**. Fresh dry-runs: `dryrun-declarations-r3.txt`, `dryrun-branching-r3.txt`.

| Finding | Repair (as the repairer reports it) |
|---|---|
| L19 | `TestFixupLibraryInfixWord` removed from B7; B7 says `TestFixupPerConstructRule` covers the `:infix` row like the others, and that no branch point arises if the census decides the row is not branched |
| L20 = P16 | B6 lists `internal/chart/cmd/g7/main.go` and `main_test.go`, with a step that `cmd/g7` prints `branching=` from the options it passes to the entry point and a criterion `TestG7ReportsBranchingOption`; A17 says its binary prints `branching=off` until B6 |
| P6 | `--timeout 900`, with its reason, quoted in B7's Context, C4's and F5's close text, and both completion mentions in the branching milestone body |
| F1 | O1's Isolation guard reads the `awk` Isolation paragraph joined with `tr "\n" " "`; green on today's README |
| F2 | B1's census stop is on one `aggregate-rate` line over the three corpora at 0.42; "1.14" corrected (perl.git's forked files; aggregates 1.03 and 1.09); the 1.25 cost threshold kept, its basis restated |

## This round

**All three participants are resumed (L, P, F).** For each of your own blocking findings, say whether it is settled; only you may release it. You are biased toward finding your own bar met; say so where you release. Predict what each repair would also have to change before checking it; hunt for what it broke; re-run what proved each finding, including findings you released in earlier rounds.

Read every residual row in all round-1 and round-2 reports (`r1-*.md`, `r2-*.md`), not only your own, and promote any you judge blocking, with grounds. Fresh reader: you may now read everything.

Raise anything new. Declare what you did not re-examine.

A fresh reader joins this round as well (prefix G), reading cold.

Report as `brief-r1.md` says, to the path your dispatch names.
