# crochet:assess — round 2 brief: "M1a: the chart reads its own declarations"

`brief-r1.md` still governs: rules, the blocking test, the report form.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-m1a-declarations-design.md` at `39ba09a6` (revision 2). The repair is `git -C /home/user/pvm show 39ba09a6 -- docs/plans/`.

## A ruling made during round 1

At the end of `docs/assessments/chart-precedence-v2/rulings.md`. Asked whether to keep the 2026-11-10 "File-wide for now" imports and narrow the anti-goal, or make imports positional, perigrin: "Lift file-wide: positional (Recommended)".

## Round 1's blocking rows and their repairs

| Row | Finding | Repair in `39ba09a6` |
|---|---|---|
| D1 (= A3, residual) | The positional lexer (ruling A) and file-wide resolve disagree for a call before its `use`, tripping §6's anti-goal | Per the ruling, §5.5 makes imports positional: each import records its `use`'s position and resolve honours it; the 2026-11-10 shortcut and the umbrella's §7 non-goal are lifted, README first. The anti-goal says "at any position in the file" |
| A1 | §5.3 kept `,` and `++`/`--` in the grammar, though `CORE.tpm` declares them | Only tokens `CORE.tpm` does not declare stay in the grammar (`?:`, `->`, list-operator and named-unary levels, `PREC_LOW`, level-mates such as `POSTJOIN`); `,` and `++`/`--` derive from `CORE.tpm` |
| K1 | §4.2's `foo / 25` example was false | The perl 5.42.0 facts: division when undeclared or `()`, pattern when declared with no or a non-empty prototype; the lexer needs each import's name and whether its prototype is empty (`subs`, `constSubs`) |
| K2 | §5.4 routed library infix words through the bareword-operator list, which is for `=>`-like operators | That route is dropped: the lexer needs no input for them today; they reach resolve from their `use` onward; the anti-goal is the test (my call) |

## Residual rows

All in this directory's round-1 reports: A2–A9, K3–K11, D2–D14. Marked "settle before refinement" by their raisers: A2, A3 (now answered by the ruling), A4. Note K3 (G7 needs more than embedded tables: `recognize.New`'s first call costs 1.79 s) and K4 (every `CORE.tpm` edit the generator needs panics RD unless RD's reader changes with it).

## This round

1. For each round-1 blocking row, say whether the repair settles it, and whether it introduces anything.
2. You may **promote** any residual row to BLOCKING, with grounds against the blocking test. Only the raiser may demote or withdraw.
3. Raise anything new. Repairs between rounds answer blocking findings only.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
