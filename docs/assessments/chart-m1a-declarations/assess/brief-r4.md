# crochet:assess — round 4 brief: "M1a: the chart reads its own declarations"

`brief-r1.md` still governs: rules, the blocking test, the report form.

## Subject (holds still for the round)

`docs/plans/2026-12-06-chart-m1a-declarations-design.md` at `64420d21` (revision 4). The change is `git -C /home/user/pvm show 64420d21 -- docs/plans/`.

## Why there is a round 4

Round 3 reached a fixed point on revision 3: five accepts, nothing blocking. perigrin then judged the choice it rested on a false dichotomy: "This decision feels like it was a false dichotomy … and that maybe we are allowing the current lexer implementation steer us into a local maximum". A throwaway spike measured a branching token stream; its report and raw output are in `../spike/` (`report.md` first). perigrin then ruled: "Adopt branching + fix-up (Recommended)", superseding ruling A. All rulings are at the end of `docs/assessments/chart-precedence-v2/rulings.md`.

**This is a direction change in §4.2, not a repair.** Judge revision 4's §4.2 afresh, with everything that depends on it: §1 item 3, §5.4's library infix words, §5.5's position rule, the anti-goals, §8. Revision 3's §4.2 and its residuals about pausing (K5's `Checkpoint`/`Resume`, D3, A4 and the like) may now be moot; say so per row.

## What revision 4 says, in short

- The chart's lexer emits both segmentations wherever toke.c's choice depends on what a name is; the stream branches until they rejoin; the chart parses every branch.
- After every module is loaded, a fix-up pass applies each declaration from its compile-time position and keeps the branch perl's order gives. With no declaration in force, perl's undeclared reading is kept, which corrects today's lexer (`expect.go` reads a term after any undeclared word). An unknowable declaration keeps both and marks the site.
- The branching is an opt-in mode RD does not use. `forest.build`, `Narrow`, resolve, `ChartRefusal` and the readings count learn a branching stream; the README changes first.
- Spike evidence: 0.19 branch points per thousand tokens (0 in chalk); `recognize` already accepts branches; cost within noise on aggregates; both branches parse at 85% of tested points.

## Test first

- Is the spike's evidence sound enough for a decision (its own "not checked" list: toggle definition, constructs excluded, forks from two whole-file lexes rather than lexer state, perl not run on any site)?
- Can "keep perl's undeclared reading with no declaration in force" be stated as a rule perl actually follows for each construct (`&`, `{`, `<<`, `/`, `<`, `%`)?
- Does revision 4 contradict anything still in the umbrella (§4.2's limit, §4.3's interleaved lexing) or a ruling, in a way it does not say?

## This round

1. Classify revision 4's findings against the blocking test.
2. For each earlier residual row of yours, say whether it stands, is moot, or changes.
3. You may promote; only the raiser may demote or withdraw.

Write your report to the path your dispatch names. Final reply: only the path and "recommendation: X; blocking: N; residual: M".
