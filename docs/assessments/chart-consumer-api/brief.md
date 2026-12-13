# Assessment brief: chart-consumer-api

You are a participant in a crochet:assess session (the discernment loop). You did not write the subject.

## The subject

`docs/plans/2026-12-13-chart-consumer-api-design.md`, branch `docs/chart-consumer-api`, revision `c1bdd2d9`, in the worktree `/home/user/pvm/.claude/worktrees/rul-m1b`. Read it from the file, not from this brief. Name the revision you read.

It is a proposed decision that supersedes parts of the accepted `docs/plans/2026-12-06-chart-replaces-rd-design.md`. The rulings it quotes are perigrin's, verbatim, in `docs/assessments/chart-precedence-v2/rulings.md`, in the 2026-12-13 entries from "Whether `psc check` keeps RD" onward. The last one, on import tags, is on branch `docs/rulings-import-tags` (open PR perigrin/pvm#771); read it with `git show origin/docs/rulings-import-tags:docs/assessments/chart-precedence-v2/rulings.md`. The evidence for §2 is `docs/assessments/chart-consumer-api/evidence-multi-reading-sites.md`.

**A ruling is perigrin's to make, not yours to overturn.** If a ruling leads somewhere wrong, say so as a finding with its consequence, and the orchestrator will take it back to perigrin. Do not treat a ruling as a defect in the subject.

## The author's likely blind spot

The orchestrator wrote this design in one sitting, while perigrin changed direction several times in a row: drop RD now, `infer` walks the forest, type errors rule readings out, `psc` moves at milestone A, import hints are tagged. Look especially for:

- parts written before a later ruling that the later ruling silently contradicts;
- places where the design says less than it seems to, such as "infer types each reading" over a 6,800-line inference engine;
- costs the design does not name: G5's golden churn, the editor regression between A and B, the size of milestone A.

## What to judge

The three axes: does the design align with the **codebase** as it stands (origin/pu), with the **decisions in force**, and with the **direction**: `psc` on the chart alone, with perl as the arbiter?

**The blocking test.** A finding is blocking if either:

- it shows the direction is wrong: the wrong problem, the wrong move, or a conflict with an accepted decision or the codebase that the direction cannot survive; or
- the subject says something wrong: a false claim, two parts that contradict, a criterion that cannot pass or passes before its work exists, or a step that does the wrong thing when followed literally.

How to implement it, an edge case not yet covered, a missing test, or a sharper sentence is a residual. A residual is answered in the ledger, never in the subject. A decision says what must become true; the milestone says how. A finding that asks the decision to specify implementation is a residual, and if the decision already carries such material, the finding is that it should not.

## How to work

- Read the code yourself (`git show origin/pu:...` or the worktree, which is at origin/pu plus docs). Every claim must cite evidence.
- Do not run `make test`, the ratchet, the oracle or the census: this machine has 4 CPUs. Small targeted `go test -run` or `go run` commands are fine. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` if you need it, and afterwards run `git checkout -- test/e2e/.perl-version`.
- Do not modify, commit or push anything, and do not touch `refs/zhi`.
- This round airs views; it does not decide.

## How to report

Write your report to `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/r<round>-<your lens>.md`. Then send a short message with `SendMessage` to `main`, giving the path, your recommendation and how many blocking findings you raised. Do not leave the report as your final text, because it gets truncated.

The report contains:

- **The revision you read.**
- **A recommendation: reject, modify or accept.**
- **Findings**, each with an id (your lens's initial and a number), whether it is blocking or residual, the section of the subject, the consequence if it ships, and the evidence.
- **What you did not examine.**
