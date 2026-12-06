# Round 4 — fresh reader 3 (prefix G)

**Recommendation: accept.** Revision assessed: `0664278b` (revision 4).

The D2 repair settles the row and introduces nothing false. I promote nothing. My round-3 rows G1 to G7 stand as residual, with part of G2 answered. One new residual row, G8, is wording the repair left behind.

Blocking: 0. Residual: 8 (G1–G7 standing, G8 new).

## The D2 repair

`git diff 8de75f68 0664278b -- docs/plans/` changes three lines: the status line, G5 and M6's row.

| Part | Settled? | Evidence |
|---|---|---|
| G5: "G3 gates the parse; the rest report" | **Yes** | G3's own words gate "the per-edit parse" and leave `lower` and `infer` "timed and reported, not gated". `internal/psc/latency_bench_test.go` holds eight benchmarks that only report. The sentence now says what both say. |
| M6: the editor path moves "including the incremental analysis path (`analyzeEdit`, the tree diff, re-lowering by damaged sub) on the chart's tree" | **Yes** | Each named thing exists and takes `*parse.Node` today: `analyzeEdit` and `damageFromTreeDiff` (`internal/psc/incremental_analyze.go`), `lower.Relower` (`internal/lower/relower.go`). The work now has an owner, before RD is deleted in the same milestone. |

"Including" is not a full list: `lower.NewPositions` and `infer.Reanalyze` also take RD's tree or sit on that path. That is M6's refinement to enumerate, not a fault in the decision.

## What the repair leaves or introduces

### G8 — RESIDUAL (wording, from the repair) — §5, M6's row

M6's "Moves" column still reads G6 alone. With the editor path and the incremental analysis path in it, M6 is where G2, G3 and G5 are finally met for the editor, so the column should list them. This also bears on G3 of my round-3 report: those rows must hold before RD is deleted inside M6, and the row does not order the two halves. D6 says the same from the sequencing side.

## My round-3 rows

- **G2: narrowed.** The "G3 is their gate" half is answered by the repair. What remains is the measurement: the whole keystroke is 102.8 ms at p50 and 142.9 ms at p99 on RD today (`BenchmarkLatencyEdit`), and G3 lets the parse alone take 50 and 100 ms with nothing bounding the rest. The brief says the raiser of D2 left the edit-to-analysis figure residual; I leave mine there too, as one to close before refinement. G3's 50 and 100 ms are still unmarked.
- **G1** (process start-up, about 7 s against 18 ms, in no row) **stands**, as one to close before refinement. It is the row I would least like refinement to lose, because no milestone owns §3.
- **G3 to G7 stand** unchanged. G3's second bullet (G4's frozen RD time) is the same point as F11.

## Other rows

I promote none of the rows in the round-1 to round-3 reports. Each is an omission, a sizing matter or an unmarked call, and none shows a false statement or a wrong direction at `0664278b`.

## Method and what I did not check

Read the diff and the changed rows at `0664278b`, the round-3 reports' findings, and checked the three named symbols with `grep` in the branch's tree, whose code is unchanged from `8de75f68`. Nothing was run this round: no timing, test or ratchet. The round-3 figures quoted above are from that round, one machine and one session.
