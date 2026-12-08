# crochet:assess — round 2 brief: "The chart replaces recursive descent"

The round-1 brief (`brief-r1.md`) still governs: rules, the blocking test, the report form. This brief adds what changed.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-replaces-rd-design.md` at branch `docs/chart-replaces-rd` commit `e3e9cd8a` (revision 2). The branch is now rebased on `origin/pu`, so perigrin/pvm#720 is in its tree (K4). Read with `git -C /home/user/pvm show e3e9cd8a:docs/plans/2026-12-06-chart-replaces-rd-design.md`; the repair is `git -C /home/user/pvm show e3e9cd8a -- docs/plans/`.

## A ruling made during round 1

Recorded at the end of `docs/assessments/chart-precedence-v2/rulings.md` (2026-12-06 section). Asked what parses `.tpm` once RD is retired, perigrin answered: "Make a new parser based on the existing chart parser to parse the tpm files".

## Round 1's blocking rows and their repairs

| Row | Finding | Repair in `e3e9cd8a` |
|---|---|---|
| K1 | §6: 37 differences, 28 file tests; the file holds 36 and 27 | Counts corrected |
| K2 | §1/§2/G1: the chart's accuracy is measured with RD's imports | §1 qualified; §2 says the accuracy rows use RD's scope; G1 requires the chart's own scope; M1 has the chart find `use`/imports and load modules without RD |
| K3 = D1 | Nothing parses `.tpm` once RD is gone; RD's parser *is* the reader | Per the ruling: a `.tpm` parser on the chart's engine with its own grammar, built in M1, not depending on the tables it generates; G6 and §9 reworded |
| A1 | §4.2 "every remaining reading comes from token width" is false: the lexer fixes segmentation before the chart; precedence leaves readings; `tdt-mismatch` 0 has exclusions | "Where a reading is fixed": lexer, chart, resolve; declarations must reach the lexer; a lexer-fixed marked site holds one segmentation, a stated limit; `tdt-mismatch` cited with exclusions |

## Round 1's residual rows

All reports are in this directory: `r1-codebase.md` (K), `r1-architecture.md` (A), `r1-direction.md` (D). Residuals: A2–A10, K4–K12, D2–D10. Direction marked D2, D3 and D4 "close in the decision" while classing them residual.

## This round

1. Read every round-1 row, not only your own. For each blocking row, say whether the repair settles it.
2. You may **promote** any residual row to BLOCKING, with grounds against the blocking test.
3. Only the raiser of a row may **demote** or withdraw it.
4. Raise anything new, including anything the repair introduced. Repairs between rounds answer blocking findings only.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
