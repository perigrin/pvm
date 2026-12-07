# chart-m1a-declarations chain export

`milestone.json` and `issues.json` hold the output of two commands:
- `git zhi milestone show chart-m1a-declarations --format json`
- `git zhi issue list --milestone chart-m1a-declarations --all --format json`

This export was taken on 2026-12-06, after crochet:refinement and before crochet:chain-review. All issues are pending.

## What refinement produced

The milestone delivers the accepted decision `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (revision 4, `64420d21`). Its assessment minute is `docs/assessments/chart-m1a-declarations.md`. Four roles wrote it:
- the architect wrote the milestone body, its acceptance criteria and its resolution command;
- the decomposer wrote 32 issues in two separable tracks, declarations (A1–A17) and branching (B1–B9), joined at the fix-up (B7), plus an opener (O1) and a close (F1–F5), with the residual mapping;
- the SQE added 124 negative scenarios;
- the technical writer added doc-update steps to seven issues.

The critical chain is 14 issues: A2 → A3 → A4 → A5 → A7 → A8 → A15 → B7 → B8 → B9 → F1 → F3 → F4 → F5.

## The split

perigrin ruled after refinement: "Two milestones, one decision" (`docs/assessments/chart-precedence-v2/rulings.md`). The chain was re-wired:
- `chart-m1a-declarations` (`milestone.json`, `issues.json`): 22 issues, O1, A1–A17 and its own close C1–C4. C1 records the bar on a linear stream in `internal/chart/testdata/m1a/bar-linear.txt`.
- `chart-m1a-branching` (`milestone-branching.json`, `issues-branching.json`): 14 issues, B1–B9 and F1–F5. It inherits the declarations bar as a floor. B1–B6 may start in parallel with the declarations track; B7, which turns branching on, waits for C2, and F1 for C4.

Cross-milestone edges are kept (B5 on O1, B7 on A12, A15 and C2, F1 on A16 and C4, F2 on A17). Each milestone's critical chain is 12 issues; across both it is 17.

## Chain-review

crochet:chain-review passed on 2026-12-07, at the fixed point of round 7, for both milestones. The minute is `docs/assessments/chart-m1a-declarations/chain-review.md`; reports, briefs, repair diffs and dry-runs are in `../chain-review/`. The result is recorded in each milestone's Records. These exports were taken after it; the exports after refinement and after the split are in git history.

## Open at export

- The residuals chain-review recorded are listed in its minute and carried to execute; none was answered in the chain.
- The "settle before refinement" residuals G11, G12 and A15 are settled in their issues as the orchestrator's calls, not rulings; chain-review confirmed them as calls. The decomposer's calls are marked in their issues.

The chain itself, `refs/zhi/*`, cannot be pushed from these sessions. These files are the durable copy.
