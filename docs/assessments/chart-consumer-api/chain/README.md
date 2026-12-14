# chart-consumer-api-a chain export

`milestone.json` and `issues.json` hold the output of two commands:
- `git zhi milestone show chart-consumer-api-a --format json`
- `git zhi issue list --milestone chart-consumer-api-a --all --format json`

This export was taken on 2026-12-14, after refinement and before crochet:chain-review.

## What refinement produced

The milestone delivers milestone A of the accepted decision `docs/plans/2026-12-13-chart-consumer-api-design.md` (§5.2a amended by perigrin's "It should follow Perl"). Its assessment minute is `docs/assessments/chart-consumer-api.md`, copied into the milestone body.

The milestone has 42 issues, written by four roles:
- the architect wrote the milestone body, its acceptance criteria and the dispositions of the minute's residuals and of the older chain;
- the decomposer wrote 32 issues and moved in 10 (be50, be66, be81, bea2, bebf, bed5, bf19 and bf9a from chart-m1a-branching; 1aa9 and dd0e from chart-perly-w4-followups), rewriting their bodies;
- the SQE added 212 negative scenarios;
- the technical writer added documentation steps to 12 issues.

Five chart-m1a-branching issues were cancelled with their reasons in their bodies: bef8 (keep-both-and-mark, superseded by the design header), bf39, bf77 and bfb8 (they measured against the RD-scope floor or handed work to M2), and bf59 (folded into A's G7 issue).

The orchestrator corrected two defects the SQE reported: the `chart-accepted-perl-refused` guard in eb5c and ecca now uses the committed 223 (the SQE had read a stale checkout), and the milestone's G1 chalk line no longer wraps a path in a backtick span that git-zhi-verify would run.

The chain itself, `refs/zhi/*`, cannot be pushed from these sessions. These files are the durable copy.
