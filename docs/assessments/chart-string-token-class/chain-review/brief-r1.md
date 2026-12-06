# crochet:chain-review: chart-string-token-class, round 1 brief

You are one independent participant in crochet:chain-review. You did not write this chain. A round airs views; it does not decide them.

## Subject

The subject is the chain for milestone `chart-string-token-class` in `/home/user/pvm`. Read it through the `git zhi` CLI, run from `/home/user/pvm`:
- `git zhi milestone show chart-string-token-class --format json`. The body holds a short Context and the Records.
- `git zhi issue list --milestone chart-string-token-class --all --format json`
- `git zhi issue show <id> --format json`, for both issues:
  - `01a2200c-112e`: classify string, heredoc and readline tokens THING or FUNC by toke.c's rule. It was refined 2026-11-28. Its criteria were reworked on 2026-12-06, after `chart-prune-at-recognition` closed; the issue's own "Rework" section says what changed and why.
  - `01a2481e`: pin the prune's Leo and branch-set `advanced = true` paths. Filed by crochet:review of `chart-prune-at-recognition` (finding Q1). It blocks `01a2200c-112e`.

There is no decision document for this milestone. Its spec is:
- perigrin's 2026-11-28 ruling for option B, toke.c's rule ("Honestly we should do B because it's more accurate regardless of the RD CST"), in `docs/assessments/chart-precedence-v2/rulings.md`, together with `01a2200c-112e`'s own Context;
- for the sequencing and the rework: the 2026-12-05 rulings in the same file, especially "Prune first (Recommended)"; the prune decision `docs/plans/2026-12-04-chart-prune-at-recognition.md`; its assessment minute `docs/assessments/chart-prune-at-recognition.md` and round reports under `docs/assessments/chart-prune-at-recognition/assess/` (findings D5 and F2);
- for `01a2481e`: the prune review, `docs/assessments/chart-prune-at-recognition/review/` (finding Q1);
- the prune postmortem `docs/postmortems/chart-prune-at-recognition.md`, "What Will We Change", changes 1 to 4.

Run `git -C /home/user/pvm fetch -q origin pu` first and read everything at `origin/pu` (`6b135fb7`). The local `pu` checkout is stale (`c383f861`); do not read code from it. `origin/pu`'s `internal/` tree is identical to `a5085fb0`, the prune milestone's close.

## What has already run

- **Step 2.5's mechanical dry run.** `git zhi verify chart-string-token-class --dry-run` extracted 13 commands: 9 from `01a2200c-112e` and 4 from `01a2481e`. All pass `bash -n`, and none is a placeholder. The output is at `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-cr/dryrun.txt`.
- **A premise run of `01a2200c-112e`'s 9 criteria** on a clean tree at `6b135fb7`, each run once in sequence:
  - 01 and 02 are red, because the tests they name do not exist yet;
  - 03 to 09 are green. 04, the ratchet against the baseline, took 455 s; 09, `make test`, took 341 s.

  Criteria 06 and 07 were also run against a deliberately mutated baseline, and each went red with the message it names.
- `01a2481e`'s criteria have not been run. Its `make test` criterion is the same command as 112e's 09.

You may rerun anything, but these are the heavy commands. The machine has 4 CPUs, and the ratchet refuses to run above load 4. Run at most one heavy command (a full package test, the ratchet, `make test`) at a time, and prefer reading the recorded results to rerunning.

## The open question

Judge it explicitly. The rework widened `01a2200c-112e`'s list of answer keys allowed to move.
- **The original list:** `readings-collapsed`, the digests, and "the reported keys".
- **Added by the rework:** `terminals-per-token`, `tdt-aligned`, `tdt-unseen` and `oracle-exact-chart`. Each is held only to the direction its ratchet gate already enforces (`internal/chart/cmd/ratchet/compare.go`).

Is each of the four one that a token-class split can legitimately move? Should any of them stay frozen? Is any key missing, so that the issue would hit a stop on a legitimate move? Ground the answer in the code that computes each key.

## Rules

- Work read-only, or in a scratch worktree at `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-cr/wt-<you>` (`git -C /home/user/pvm worktree add --detach <path> origin/pu`). Remove the worktree when you finish.
- Never edit the chain. Never commit or push.
- Never use `git config`, `--no-verify`, `pkill` or `killall`, or a bare `git stash`. No MCP tools.
- Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on every test command. The shell's default is the wrong directory.
- Only perigrin's words are rulings. Extras are a cost, not a stop, and perigrin declined a bound on them, so a finding that asks for an extras bound contradicts a ruling.

## Classifying findings

A finding is **BLOCKING** if any one of these holds:
- The chain cannot deliver its spec: something is missing, or contradicted.
- An issue cannot be executed or verified as written. For example:
  - a criterion can never pass, or passes vacuously;
  - a criterion is keyed on an issue id;
  - a dependency is wrong, so an issue cannot go green at its own commit;
  - a criterion would stop the issue on a move the spec expects.
- The chain violates a binding ruling or a CLAUDE.md rule.

Anything else is **RESIDUAL**: wording, nicer sizing, or an extra test that would be nice to have.

## Report

Write the report to the path your dispatch names. If writing it is refused, put the full report in your reply instead. The report contains:
- a verdict for your lens: pass, or findings;
- each finding with: id (your prefix plus a number), BLOCKING or RESIDUAL, the issue id, evidence (the commands you ran and what they showed), and a suggested action;
- an explicit answer to the open question.

Your final reply is only the report path and one line: "blocking: N; residual: M".
