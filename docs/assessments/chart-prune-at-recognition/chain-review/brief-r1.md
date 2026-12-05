# crochet:chain-review: chart-prune-at-recognition, round 1 brief

You are one independent participant in crochet:chain-review. You did not write this chain. A round airs views; it does not decide them.

## Subject

The subject is the refined chain for milestone `chart-prune-at-recognition` in `/home/user/pvm`. Read it through the `git zhi` CLI, run from `/home/user/pvm`:
- `git zhi milestone show chart-prune-at-recognition --format json`. The body holds the Context, the Design Rationale, the copied assessment minute, the Records with the residual mapping table, and the milestone-level `## Acceptance Criteria`.
- `git zhi issue list --milestone chart-prune-at-recognition --format json`
- `git zhi issue show <id> --format json`, for each of the nine issues.

Also read:
- The decision: `docs/plans/2026-12-04-chart-prune-at-recognition.md` at origin/pu. Run `git -C /home/user/pvm fetch -q origin pu` first; the local `pu` is stale.
- The minute: `docs/assessments/chart-prune-at-recognition.md`.
- The rulings: `docs/assessments/chart-precedence-v2/rulings.md`, its 2026-11-28 and 2026-12-05 entries. Only perigrin's words are rulings. If the 2026-12-05 "exit, sequencing and readings key" entry is not on origin/pu yet, read it from `origin/docs/chart-prune-chain-refined`.
- The prototype: `docs/assessments/chart-prune-at-recognition/prototype.diff.gz`.
- The code at origin/pu, under `internal/chart/`.

Step 2.5's mechanical dry-run has already run. `git zhi verify chart-prune-at-recognition --dry-run` extracted 104 commands: at least 4 for every issue, and 8 from the milestone body. All of them pass `bash -n`, and none contains a placeholder. The output is in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/prune-cr/dryrun.txt`.

## Rules

- Work read-only, or in a scratch worktree under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/prune-cr/wt-<you>`. Remove the worktree when you finish.
- Never edit the chain. Never commit or push.
- Never use `git config`, `--no-verify`, `pkill` or `killall`, or a bare `git stash`. No MCP tools.
- Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command.

## Classifying findings

A finding is **BLOCKING** if any one of these holds:
- The chain cannot deliver the decision or its exit: something is missing, or contradicted.
- An issue cannot be executed or verified as written. For example:
  - a criterion can never pass, or passes vacuously;
  - a criterion is keyed on an issue id;
  - a dependency is wrong, so an issue cannot go green at its own commit.
- The chain violates a binding ruling or a CLAUDE.md rule.

Anything else is **RESIDUAL**: wording, nicer sizing, or an extra test that would be nice to have.

## Report

Write the report to the path your dispatch names. If writing it is refused, put the full report in your reply instead. The report contains:
- a verdict for your lens: pass, or findings;
- each finding with: id (your prefix plus a number), BLOCKING or RESIDUAL, the issue id, evidence (the commands you ran and what they showed), and a suggested action.

Your final reply is only the report path and one line: "blocking: N; residual: M".
