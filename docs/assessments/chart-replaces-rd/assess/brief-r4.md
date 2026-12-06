# crochet:assess — round 4 brief: "The chart replaces recursive descent"

`brief-r1.md` still governs: rules, the blocking test, the report form.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-replaces-rd-design.md` at `0664278b` (revision 4). The repair is `git -C /home/user/pvm show 0664278b -- docs/plans/`.

## Round 3

Codebase, architecture, fresh2 and fresh3 recommended accept with no blocking rows. Direction recommended modify with one:

| Row | Finding | Repair in `0664278b` |
|---|---|---|
| D2 (narrowed) | G5 said "G3 is their gate" of all eight `psc` latency benchmarks; G3 gates the parse only. And running them on the chart needs `analyzeEdit`, the tree diff, `lower.Relower`, `lower.NewPositions` and `infer.Reanalyze` on the chart's tree, which no milestone owned | G5: "G3 gates the parse; the rest report". M6: the editor path moves "including the incremental analysis path (`analyzeEdit`, the tree diff, re-lowering by damaged sub) on the chart's tree" |

Whether the edit-to-analysis interval gets a figure was left residual by its raiser. All other rows stand as residual in the round-1 to round-3 reports in this directory.

## This round

1. Say whether the D2 repair settles it, and whether it introduces anything.
2. You may **promote** any residual row to BLOCKING, with grounds against the blocking test. Only the raiser may demote or withdraw.
3. Raise anything new.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
