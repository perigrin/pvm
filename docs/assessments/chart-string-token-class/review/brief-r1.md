# crochet:review: chart-string-token-class, round brief

You are one independent participant in crochet:review, the gate between execute and postmortem. You did not write this code, and you hold no view on it yet. A round airs views rather than deciding. Raise anything you see; classification comes next.

## Subject (it holds still for the round)

- **Repository:** /home/user/pvm. Read the delivery in the detached worktree `/home/user/pvm/.claude/worktrees/s-review`, at `b938783f`. If you need to run code or mutate anything, make your own scratch worktree at `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-review/wt-<you>` and remove it at the end. Do not edit, commit or push anything in the repository.
- **The delivery:** `git diff 67a74bec b938783f`. That is 19 files and about ±40.7k lines, almost all of it the regenerated `tokens.txt` table. It arrived as two PRs:
  - #716: `01a2481e-5097-7752-b610-5b65388a3556`, which adds toys pinning the prune's Leo and branch-set `advanced = true` paths. Tests only.
  - #717: `01a2200c-112e-78a9-bf2c-833ee92d38e9`, which classifies string, heredoc and readline tokens THING or FUNC by toke.c's rule: the lexer, grammar, reference, tables, goldens and a re-baseline.
- **The spec.** There is no decision document. The spec is:
  - perigrin's 2026-11-28 ruling for option B, toke.c's rule ("Honestly we should do B because it's more accurate regardless of the RD CST"), in `docs/assessments/chart-precedence-v2/rulings.md`;
  - each issue's body, read with `git zhi issue show <id> --format json` in /home/user/pvm. `112e`'s criteria were reworked on 2026-12-06 and repaired at chain-review (see its "Rework" section);
  - the 2026-12-05 sequencing ruling "Prune first (Recommended)";
  - finding Q1 of the prune review, `docs/assessments/chart-prune-at-recognition/review/`, for `01a2481e`;
  - perigrin's 2026-12-06 ruling on 112e's step 2, which could not be reproduced: "Don't worry about an ambiguity probe right now". Do not raise the missing probe as a finding.
- **The milestone's record:** `git zhi milestone show chart-string-token-class --format json | jq -r .body`. Its Records hold the chain-review minute and each issue's gate result. The chain-review reports are under `docs/assessments/chart-string-token-class/chain-review/`.
- **Execute's scratch evidence** (the runner logs, gate reports and worker reports) is under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-exec/`. The gates' claims are evidence to check, not conclusions.
- **Project rules:** `/home/user/pvm/CLAUDE.md`, and `internal/chart/README.md`, which is the chart's live document and is test data under CLAUDE.md.

The shell's default `T1_CORPUS` is the wrong directory. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on every test command. The machine has 4 CPUs, and the ratchet refuses to run above load 4. Run at most one heavy command at a time (a full package test, the ratchet, `make test`), and prefer reading over running. The gates already ran the ratchet, the differentials and `make test`.

## Milestone stops

Each of these is a STOP finding for perigrin:
- perl's reading is lost: a base reading is missing from the candidate forest;
- a non-timing answer key moves outside `112e`'s allowed list (`readings-collapsed`, `readings-total`, `items-per-token`, `set-reuse`, `terminals-per-token` falling, `tdt-unseen` not rising, `oracle-exact-chart` not falling);
- a file's verdict (accept or refuse) changes;
- `oracle-wrong` is not 0.

Extras are a cost, not a stop. Count them; do not classify them BLOCKING for existing.

## What a round produces

Write a report file at the path your dispatch names. For every finding, give:
- **id:** your prefix and a number;
- **classification:** BLOCKING (the delivery should not be accepted until it is fixed) or RESIDUAL (real, but it holds no round open, and goes to the postmortem or a follow-up issue);
- **where:** the file and symbol;
- **evidence:** the commands you ran and what they showed;
- **grounds**, and a suggested remedy.

If you have no blocking findings, say so plainly. "No blocking findings" is a normal outcome, and worth recording.

These are already known, so do not re-raise them as new. You may promote one to BLOCKING, with grounds.
- `<Foo'Bar>` is classed FUNC, though perl reads it as a readline by default. No corpus key moves.
- `checkPinned` in `judge_test.go` takes an unused `pinnedLHS` parameter.
- `pinLattice` repeats the terminal-set pattern of `lhsLattice` and `opLattice`.

Your final reply is only the report path, plus one line giving the number of findings by class.
