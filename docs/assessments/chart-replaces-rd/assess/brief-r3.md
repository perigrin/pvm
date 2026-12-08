# crochet:assess — round 3 brief: "The chart replaces recursive descent"

`brief-r1.md` still governs: rules, the blocking test, the report form.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-replaces-rd-design.md` at `8de75f68` (revision 3). The repair is `git -C /home/user/pvm show 8de75f68 -- docs/plans/`.

## Round 2's blocking rows and their repairs

| Row | Finding | Repair in `8de75f68` |
|---|---|---|
| K13 = A11 = F1 | "51 override tokens the README lists": `overrides.txt` holds 48 entries; the README states neither count | "the tokens that `tdt/lexer-rooted.txt` (122 entries) and `tdt/overrides.txt` (48 entries) skip" |
| F2 | §2/M1: "the chart does not yet find a file's own `use` statements": `lex.Map` reads them for features and package names | §2 says what it reads and what it does not (resolve to imports, load a module); M1 "resolves a file's own `use` statements to imports" |
| D3c | G5: "the `psc` latency suite pass": it is benchmarks, nothing passes or fails | G5: the benchmarks run on the chart and report; G3 is their gate |
| D4 | §3: the rows cannot "hold at once" once RD is deleted; "the switch" undefined | §3: every row holds at the end of M6, each judged where its row says; G1 at the start of M6 against RD's last recorded figure and not falling after; G4's 5× against RD's time recorded when M5 retires `speed-ratio-*` |
| F3 | "5× was the chart's own earlier speed ceiling": it was 3× | "5× is my call", citing the 3× ceiling and perigrin's 2026-11-15 ruling via the README (a paraphrase there, so not quoted) |
| F4 | §1: "a new perl release is followed by regenerating tables": the grammar and lexer are hand ports; only tables regenerate | §1: hand ports, each rule citing its source, checked by `ledger-gaps`, the bison referee and the `-DT` alignment; a release means re-porting what changed; RD has no such check |

## Residual rows

All in this directory's round-1 and round-2 reports: A2–A10, A12–A13; K4–K12, K14; D2, D3 (remainder), D5–D13; F5–F10. F5 (which lexer, and how a declaration reaches a lexer that runs before the parse) and A12 (the circularity between "declarations must reach the lexer" and "the chart resolves `use` to imports") were marked as ones to close before refinement; D2 likewise ("close in the decision").

## This round

1. For each round-2 blocking row, say whether the repair settles it.
2. You may **promote** any residual row to BLOCKING, with grounds against the blocking test.
3. Only the raiser of a row may **demote** or withdraw it.
4. Raise anything new, including anything the repair introduced. Repairs between rounds answer blocking findings only.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
