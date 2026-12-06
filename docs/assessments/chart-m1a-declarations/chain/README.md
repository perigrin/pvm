# chart-m1a-declarations chain export

`milestone.json` and `issues.json` hold the output of two commands:
- `git zhi milestone show chart-m1a-declarations --format json`
- `git zhi issue list --milestone chart-m1a-declarations --all --format json`

This export was taken on 2026-12-06, after crochet:refinement and before crochet:chain-review. All 32 issues are pending.

## What refinement produced

The milestone delivers the accepted decision `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (revision 4, `64420d21`). Its assessment minute is `docs/assessments/chart-m1a-declarations.md`. Four roles wrote it:
- the architect wrote the milestone body, its acceptance criteria and its resolution command;
- the decomposer wrote 32 issues in two separable tracks, declarations (A1–A17) and branching (B1–B9), joined at the fix-up (B7), plus an opener (O1) and a close (F1–F5), with the residual mapping;
- the SQE added 124 negative scenarios;
- the technical writer added doc-update steps to seven issues.

The critical chain is 14 issues: A2 → A3 → A4 → A5 → A7 → A8 → A15 → B7 → B8 → B9 → F1 → F3 → F4 → F5.

## Open at export

- **Splitting M1a** (residuals D22, F12, G15, H8) is perigrin's to confirm. The chain is one milestone laid out so the split cuts at the fix-up.
- The "settle before refinement" residuals G11, G12 and A15 are settled in their issues as the orchestrator's calls, not rulings. Five more calls are the decomposer's and are marked for chain-review.

The chain itself, `refs/zhi/*`, cannot be pushed from these sessions. These files are the durable copy.
