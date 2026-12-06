# Round 4 — codebase participant (K)

**Recommendation: accept.** Subject: `docs/plans/2026-12-06-chart-replaces-rd-design.md` at `0664278b` (revision 4).

I have no blocking findings. The D2 repair matches the code and introduces nothing false. I promote nothing; my ten residual rows stand for refinement.

Checked read-only with `git show 0664278b:<path>`; no tests or timings were run.

## The D2 repair

**Settled, from the code's side.** Whether it settles the row is the direction participant's call as raiser; what I can confirm is that both changed sentences are true of the code.

| Repaired text | Evidence at `0664278b` |
|---|---|
| G5: "the `psc` latency benchmarks run on it (G3 gates the parse; the rest report)" | `internal/psc/latency_bench_test.go` has eight benchmarks: `BenchmarkLatencyParse`, `Lower`, `Analyze`, `Open`, `Edit`, `AnalyzeFull`, `AnalyzeEdit`, `Damage`. All report; none fails on a figure. G3 names the parse only, so the new wording is accurate. |
| M6: "the incremental analysis path (`analyzeEdit`, the tree diff, re-lowering by damaged sub) on the chart's tree" | `analyzeEdit`, `damageFromTreeDiff` and `damageFromRepair` in `internal/psc/incremental_analyze.go`; `lower.Relower` and `lower.NewPositions`; `infer.Reanalyze`. Each takes `*parse.Node` or is fed from one, so each must be rebuilt on the chart's tree, as M6 now says. |

**One fact that makes the repair matter more than round 1 suggested.** This path is shipped, not test-only. `LSPServer.analyze` (`internal/psc/lsp.go`) calls `analyzeEdit` whenever a previous tree exists. With `parse.IncrementalRepair` off, the damage argument is nil and `analyzeEdit` reads the damage off the two trees with `damageFromTreeDiff`. So today every edit is a full RD parse followed by incremental lowering and analysis. My K5 was about the parse and stays correct; but anyone reading K5 as "nothing incremental runs in production" should not. The tree-diff half of M6's list is what users have now.

**Nothing introduced.** The repair adds no figure and no new claim about the chart.

## My residual rows

Unchanged; none promoted. K5–K12, K14 and K15 as listed in `r3-codebase.md` (K4 withdrawn in round 2).

One sizing note on K8 for refinement, following from the above: `damageFromTreeDiff` compares subtrees with `parse.TreeDiffShifted`, which relies on RD's tree being a deterministic function of the bytes. On the chart, the tree `lower` reads is one reading chosen from a forest (M2), so the diff needs the choice to be stable across edits outside the damaged sub. That is implementation and belongs in M6's chain, not the decision.

## Not checked

No test or timing was rerun. The other participants' round-3 reports were not re-read against the code this round.
