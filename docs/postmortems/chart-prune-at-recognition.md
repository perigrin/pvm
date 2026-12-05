# Milestone chart-prune-at-recognition Postmortem

The milestone delivered `docs/plans/2026-12-04-chart-prune-at-recognition.md`: 11 issues (the 9 refined issues and 2 filed during execution), PRs #702–#713, `2992548e..a5085fb0`.

- **Exit met.** The forest stage went from a before-minimum of 1.1088 to an after-median of 0.6847, and `speed-ratio-aggregate-longlived` went from 3.2069 to 2.7416.
- **Answer keys.** No answer key moved, `oracle-wrong` stayed 0, and `Expected` is byte-identical.
- **Cost.** `readings-total` is +2, which is a cost, not a stop.
- **Review.** crochet:review passed at round 2 with 12 distinct residuals.

## What Worked Well

- **Clean execution.** Ten of the 11 issues closed without a reopen. sanbao's rework rate is 9.1%, from the one reopen, and its average review cycles are 0.09.
- **Accurate decomposition.** No issue was split, merged or cancelled. 7964, 7c4a and 7daa took 2 commits each.
- **The superset harness came first.** 5dbd and 7788 converted the differentials before 7964 moved the forest, so the prune landed under checks that already accepted extras and refused a lost perl reading.
- **The paired check gave the prune teeth.** 7f04's `TestPruneHoldsExtrasDown` counts 3 extras with the prune and 591 under `NoPrune`.
- **Mutation-first gates found real gaps.** The 7788 gate reopened the issue because its negative tests could not fail as named. The fix was `1b9a29ee`.
- **The stops held.** None fired. The gate recomputed the exit from the 18 committed raw run files.

## What Didn't Work

- **Some issue steps asserted outcomes nobody had observed.**
  - 7daa's mutation step M4 expected `TestPruneSameSetSkipsSlipper` to go red. It cannot, because `semiAt`'s builder never judges.
  - 808c says "three F4 keys" where its Context names two.

  Both slipped past refinement and chain-review.
- **Some properties were pinned by no criterion.**
  - Q1: the Leo and branch-set `advanced = true` in `builder.complete` survive deletion across every suite. The review filed this as `01a2481e`.
  - C2: no issue after 7964 ran `make chart-precedence-reference`, so the perl.git twins were last run before the prune until review ran them. They pass: 620 of 620 files, 0 extras.
- **Refinement widened the production API.** `Options.NoPrune` (C3/P2) is not in the decision. It entered as F1's carrier, only tests set it, and it doubled `optionCombos` from 8 to 16.
- **Issues closed before their gate.** Execute marks an issue `done` (running verify) before the runner and gate, so 7788's REOPEN reopened a `done` issue.
- **Telemetry misread the run.** The fever chart is RED (7.63 of a 5.5 buffer burned), and sanbao flags 7788's sentiment. Both trace to 7788's reopen window, `c383f861..f7333a8b`: it counts 60 commits because it spans other PRs' merges, though the fix was one commit.

## What Puzzles Us

- **Possibly unreachable code.** No input the project has reaches a refused item that advanced a parent only through a Leo top or only through the branch-set path. A probe at both points never fired. Yet perly.y has 7 states where the tables permit it. Whether either path is reachable at all is still open, and `01a2481e` is meant to answer it.
- **A key blind where it matters most.** `readings-total` counts each of the 835 collapsed statements once (C1), so it cannot see extras where they multiply most. Refinement chose that, and no round questioned it.

## Where A Human Had To Act

- **Collaboration.** perigrin made five rulings before execute, all recorded in `rulings.md` on 2026-12-05. Two were at assess: the toy half and the set-digest golden. Three came before refinement: exit, sequencing and the readings key. Each was a judgment the protocol reserves for perigrin.
- **Friction: a criterion could not hold on pu.** The 5dbd worker stopped because `grep -c -- "--- PASS: Test"` also counts indented subtest lines. perigrin ruled "Anchor the pattern". The question was answerable from the repository: running the criterion on pu at chain-review would have shown it red (change 2).
- **Friction: a container restart.** The restart killed the 808c runner's `make test`, and nobody noticed until the user asked "Still running?". The agent's wait looked the same as progress (change 6).
- **Friction absorbed without a human.** A Windows CI flake on #707 was rerun, a README conflict between #708 and #709 was resolved, an `$EDITOR` hang on `issue add` was stopped, and a runner that returned early was waited out.

## What Will We Change

1. **Refinement must name each forest-moving issue's reference twins.** Any issue that changes what the forest holds carries `make chart-precedence-reference` in its own criteria, not only the issue that introduced the twins (C2).
2. **Observe a criterion's or step's premise before shipping it.** Chain-review runs each criterion on the base, and each mutation step's premise, once. This would have caught 5dbd's subtest-counting grep and 7daa's M4, which cost a 167 s run to learn it could not fail.
3. **Every new production switch is authorised by the decision or recorded as refinement's addition.** Chain-review flags any exported field or option the decision does not name (C3/P2), so the widening is chosen rather than inherited.
4. **At the gate for any change to the prune's bookkeeping, delete each `advanced = true` in turn.** Each line is either pinned by a test or argued unreachable.
5. **Execute closes after the gate.** It should run verify as a dry check, then transition to `done` only once the gate passes, so a REOPEN never reopens a `done` issue.
6. **Background waits record a heartbeat file.** On resume, the orchestrator checks uptime against the job's start before trusting a silent job. A restart then reads as a dead job, not a slow one.
7. **Discount reopen-session windows that span other merges** when reading MPG and fever. This is a git-zhi limitation worth raising there.

---
Generated by crochet:postmortem on 2026-12-05
Data sources:
- issue list;
- milestone telemetry and Records;
- the 8 milestone criteria, run at a5085fb0 (8/8);
- the sanbao report;
- the review reports;
- docs health, which checked 0 documents and so says nothing about drift.
