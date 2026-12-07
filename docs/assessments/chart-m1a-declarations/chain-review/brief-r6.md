# crochet:chain-review: chart-m1a-declarations and chart-m1a-branching, round 6 brief

`brief-r1.md` still governs: subject, sources, rules, the blocking test, the report form. Re-derive from the live chain (`git zhi`), not from this brief; name what you read.

## What changed since round 5

One repair, answering J1 (the "hand-kept precedence table is gone" grep could never go green, because `internal/chart/precedence_test.go` declares an unrelated test-local `var perlyPrecedence`). The change is `r5-repair.diff`, to A8 (`01a24d84-bd10`) only: `internal/chart/precedence_test.go` added to its paths; "Tests this change moves" names the rename; the deletion step renames that variable. The criterion, the milestone line and the resolution are unchanged. Bracketed in a scratch worktree: with the rename and the grammar deletions, the grep exits 0; without the rename, 1. Fresh dry-run: `dryrun-declarations-r6.txt`. Read the diff **last**.

## Where the session stands

Round 5: alignment, pushback and the first three fresh readers (F, G, H) recommended accept with nothing blocking or promoted, releasing P20 = G3 = H1. The round-5 fresh reader (J) raised J1. This round resumes J and adds one fresh reader (K). L, P, F, G and H are not resumed: the round-6 change touches one issue's paths and steps, and their accept stands on everything else.

## This round (keep it lean)

**J (resumed):** say whether J1 is settled (only you may release it; you are biased toward your own bar). Hunt for what the repair broke. Scan every residual row in all reports for promotion. Raise only blockers.

**K (fresh):** reads cold, per its dispatch.

Report as `brief-r1.md` says, to the path your dispatch names.
