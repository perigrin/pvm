# chart-prune-at-recognition chain export

`milestone.json` and `issues.json` hold the output of two commands:
- `git zhi milestone show chart-prune-at-recognition --format json`
- `git zhi issue list --milestone chart-prune-at-recognition --all --format json`

This export was taken on 2026-12-05, at close:
- all 11 issues are `done`: the nine refined issues and two filed during execution;
- the milestone is `completed`, and its verify gate passed 107 of 107 criteria;
- crochet:review passed at round 2 (`../review/`);
- the postmortem is in `docs/postmortems/chart-prune-at-recognition.md` and is attached to the milestone.

The exports taken after refinement and after crochet:chain-review (`../chain-review/`) are in git history.

## What refinement produced

The milestone has nine issues, written by four roles:
- the architect wrote the milestone body and its acceptance criteria;
- the decomposer wrote the issues and the residual mapping;
- the SQE added 57 negative scenarios;
- the technical writer assigned an owner to every README section.

The milestone delivers the accepted decision `docs/plans/2026-12-04-chart-prune-at-recognition.md`. Its assessment minute is `docs/assessments/chart-prune-at-recognition.md`.

The chain itself, `refs/zhi/*`, cannot be pushed from these sessions. These files are the durable copy.
