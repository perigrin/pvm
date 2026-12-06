# crochet:assess — round 3 brief: "M1a: the chart reads its own declarations"

`brief-r1.md` still governs: rules, the blocking test, the report form.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-m1a-declarations-design.md` at `8f4504fa` (revision 3). The repair is `git -C /home/user/pvm show 8f4504fa -- docs/plans/`.

## Rulings made during round 2

At the end of `docs/assessments/chart-precedence-v2/rulings.md`:
- **G7:** "We can do an offline pass to embed the G7 tables rather than doing it at startup … ultimately it would be done during compilation".
- **A fix-up pass** over the finished CST was proposed by perigrin and, once its limit was put (the lexer fixes segmentation before the chart), declined: "Keep A (pause at each use)".
- **Where a `require` takes effect:** "As perl compiles (Recommended)".

## Round 2's blocking row and its repair

| Row | Finding | Repair in `8f4504fa` |
|---|---|---|
| K6 = F1 | Revision 2 gave an import a position only through `use`; most of the bar's facts arrive by `BEGIN { require './test.pl' }`, and a run-time `require` had no rule, so the bar and the anti-goal could not both hold | §5.5: a fact applies from the end of the statement or `BEGIN` block that brings it in at compile time; a run-time `require` gives nothing. §4.2's option A pauses there. §3: if the bar falls only for run-time `require`s, it is re-based on those sites, each listed |

Also in `8f4504fa`, applying perigrin's G7 ruling (it answers residual K3): §4.3 moves what `recognize.New` derives from the tables (1.79 s) to build time with the tables (4.87 s), both drift-checked. And §4.2 records the declined fix-up pass.

Round 2: architecture and direction accepted; codebase and fresh2 recommended modify on K6 = F1 only.

## This round

1. Say whether the repair settles K6 = F1, and whether revision 3 introduces anything.
2. You may **promote** any residual row to BLOCKING, with grounds against the blocking test. Only the raiser may demote or withdraw.
3. Raise anything new.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
