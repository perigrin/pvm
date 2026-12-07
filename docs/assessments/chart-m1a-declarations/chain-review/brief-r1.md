# crochet:chain-review: chart-m1a-declarations and chart-m1a-branching, round 1 brief

You are one independent participant in crochet:chain-review. You did not write this chain. A round airs views; it does not decide them. Re-derive everything from the live chain and the tree, never from this brief's description of them; name the revision you read.

## Subject (holds still for the round)

Two milestones under one decision, per perigrin's ruling "Two milestones, one decision". Read them through the `git zhi` CLI, run from `/home/user/pvm/.claude/worktrees/s-m1a`:
- `git zhi milestone show chart-m1a-declarations --format json` and `git zhi milestone show chart-m1a-branching --format json`. Each body holds an opening, Context, File Structure, Design Rationale, `## Acceptance criteria`, the copied assessment minute and an empty Records.
- `git zhi issue list --milestone <m> --all --format json`, then `git zhi issue show <id> --format json` for every issue: 22 in declarations, 14 in branching. Dependencies cross the milestones.

Also read:
- The decision: `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (accepted, revision 4, `64420d21`).
- The minute: `docs/assessments/chart-m1a-declarations.md`, especially "Residuals for refinement". Every residual row must be carried into an issue or into a recorded decision not to.
- The rulings: `docs/assessments/chart-precedence-v2/rulings.md`, the two 2026-12-06 sections. Only perigrin's words are rulings.
- The umbrella: `docs/plans/2026-12-06-chart-replaces-rd-design.md`.
- The chain export and its README: `docs/assessments/chart-m1a-declarations/chain/` (key map O1, A1–A17, C1–C4, B1–B9, F1–F5).
- The code at this worktree's base under `internal/chart/`, `internal/lexer/`, `internal/parse/`. CLAUDE.md binds.

## Who wrote it, and where they are likely blind

Refinement agents directed by the orchestrating session, which also wrote the decision. The chain was then re-wired into two milestones after refinement by a further agent. Look hardest at:
- **The re-wire.** Text that still assumes one milestone; a dependency that stops a milestone closing on its own, or lets branching (B7) land before the declarations bar is recorded (C1/C2); criteria in one milestone whose work is in the other.
- **Criteria that pass before their work or can never pass.** About 100 named tests do not exist yet; that is expected for a red-first criterion, but check a sample against a tree where the work is done (construct it mentally or in a scratch worktree). Guards that need `make chart-ratchet` to exit 0 may go red on noisy speed keys rather than a regression. One `psc` start-up grep may pass trivially if its paths do not exist.
- **Calls that are not rulings.** The orchestrator settled G11 (`{` by prototype and features), G12 (a site with both readings kept counts as not exact; drops listed and sent to perigrin) and A15 (unread exports mean "cannot be known", both readings kept and marked). The decomposer made five: what "no cache" covers, the file's own declarations staying in the lexer, a library operator's end staying file-wide, the census stop thresholds (0.42 points per thousand tokens; cost ratio 1.25), and splitting the loader's entry point into build then load. New branching ratchet keys are said to need perigrin's ruling. Judge each: does it contradict the decision or a ruling, and is it presented as a call rather than a ruling?

## Step 2.5, already run

`git zhi verify <m> --dry-run` on both milestones: `chain-review/dryrun-declarations.txt` (193 rows) and `dryrun-branching.txt` (124 rows). `dryrun-check.txt` is a mechanical pass: every issue in both milestones yields at least one command; every command passes `bash -n`. Two things it flagged:
- the declarations milestone body yields a bare path, `docs/rfcs/0001-type-libraries.md`, as a command;
- 12 milestone-body rows are `unverifiable:` prose marked "Command named by its issue" (11 in declarations, 1 in branching). At completion the verify gate will report them unverifiable unless their issues replace them with commands.

## Rules

- Work read-only, or in a scratch worktree under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-cr/wt-<you>`; remove it when you finish.
- Never edit the chain. Never commit or push. Never use `git config`, `--no-verify`, `pkill`, `killall` or a bare `git stash`. No MCP tools.
- Do not run `make test` or `make chart-ratchet`: the machine has 4 CPUs and is shared. Targeted `go test -run X ./pkg` is fine. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command.

## Classifying findings

**BLOCKING** if, as the chain stands, proceeding is the wrong thing to do:
- the chain cannot deliver the decision or a milestone's exit: something missing or contradicted;
- an issue cannot be executed or verified as written: a criterion that can never pass, passes vacuously or before its work, is keyed on an issue id, or a dependency that stops an issue going green at its own commit;
- the chain violates a binding ruling or a CLAUDE.md rule;
- anything the chain asserts that is false, or two parts that contradict each other.

Anything else is **RESIDUAL**.

## Report

End with a recommendation for your lens: reject, modify or accept. Each finding: id (your prefix plus a number), BLOCKING or RESIDUAL, milestone and issue (key and id prefix), evidence (commands run and what they showed), suggested action.

Write the report to the path your dispatch names. Your final reply is only the path and one line: "recommendation: X; blocking: N; residual: M".
