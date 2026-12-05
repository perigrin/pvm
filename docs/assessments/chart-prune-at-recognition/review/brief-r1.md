# crochet:review: chart-prune-at-recognition (prune dead completions at recognition), round brief

You are one independent participant in crochet:review, the gate between execute and postmortem. You did not write this code, and you hold no view on it yet. A round airs views rather than deciding. Raise anything you see; classification comes next.

## Subject (it holds still for the round)

- **Repository:** /home/user/pvm. Read the delivery in the detached worktree `/home/user/pvm/.claude/worktrees/p-review` (at a5085fb0). If you need to run code or mutate anything, make your own scratch worktree under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/prune-exec/review/wt-<you>` and remove it at the end. Do not edit, commit or push anything in the repository.
- **The delivery:** `git diff 2992548e a5085fb0`. That is 81 files, about +5.1k/−0.5k lines, merged to pu as PRs #699–#713.
  - 2992548e is pu at refinement, before the prune ("before" in the verdict reading).
  - a5085fb0 is pu with the milestone complete.
  - #699–#701 are the acceptance minute and the chain exports; the code is #702–#711; #712 is the verdict reading; #713 is the README rewrite.
  - `git log 2992548e..a5085fb0 --format='%(trailers:key=Implements,valueonly)'` lists the 11 issues.
- **The authorising decision:** `docs/plans/2026-12-04-chart-prune-at-recognition.md` (accepted 2026-12-05 at assess round 4).
  - Assessment minute: `docs/assessments/chart-prune-at-recognition.md`, with its residual list; round reports under `docs/assessments/chart-prune-at-recognition/assess/`.
  - perigrin's rulings: `docs/assessments/chart-precedence-v2/rulings.md` (the 2026-11-28 and 2026-12-05 entries bind). Only perigrin's words are rulings.
- **The milestone's record:** `git zhi milestone show chart-prune-at-recognition --format json | jq -r .body` (run in /home/user/pvm). Its Records list every issue's gate, reopens and out-of-scope residuals.
- **The verdict reading:** `docs/assessments/chart-prune-at-recognition/verdict/README.md` records `exit: met`.
- **Project rules:** `/home/user/pvm/CLAUDE.md`, and `internal/chart/README.md`, which is the chart's live document and is test data under CLAUDE.md.

The shell's default `T1_CORPUS` is the wrong directory. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command you run. The machine has 4 CPUs and the ratchet refuses above load 4: run at most one heavy command (full package test, ratchet) at a time, and prefer reading over running.

## Milestone stops

Any of these is a STOP finding for perigrin:
- perl's reading is lost (a base reading missing from the candidate forest);
- a non-timing answer key moves (items-per-token and readings-total excepted);
- a file's verdict (accept/refuse) changes;
- oracle-wrong is not 0;
- `Expected`'s output changes;
- a cost bound goes red;
- a strict comparison goes red on extras alone.

Extra readings and extra alternatives are a cost, not a stop (perigrin's rulings). Count them; do not classify them BLOCKING for existing.

## What a round produces

Write a report file at the path your dispatch names. For every finding, give:
- **id:** your prefix and a number;
- **classification:** BLOCKING (the delivery should not be accepted until it is fixed) or RESIDUAL (real, but it holds no round open and goes to the postmortem or a follow-up issue);
- **where:** file and symbol;
- **evidence:** the commands you ran and what they showed;
- **grounds**, and a suggested remedy.

If you have no blocking findings, say so plainly. "No blocking findings" is a normal outcome, and it is worth recording.

Already known, so do not re-raise these as new; you may promote one to BLOCKING with grounds:
- two commits (aa1ba752, 2c1bb631) carry the short trailer `Implements: 01a243c1-7788` rather than the full id;
- the `semiAt` builder never judges, so the same-set assertion cannot fire there (7daa worker, mutation M4);
- the README's 19,245 figure lacks its provenance; "the first three imply the fourth" is observational; the cst-check note's quotation is near-verbatim; "Status: waypoint 2"'s first bullet may read as covering the forest (8390 gate);
- 808c's issue says "three F4 keys" where Context names two; a quiet deadline hit mid-reading leaves earlier run files on disk (808c gate);
- the other residuals listed in the milestone Records.

Your final reply is only the report path, plus one line: the number of findings by class.
