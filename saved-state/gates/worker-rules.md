# Worker rules (rewritten 2026-12-25 after the container was replaced)

The old disk is gone. pu is 630ddbcf. Recovered material: $S/recovered/<agent>/ (S=/tmp/claude-0/s/688227450205/scratchpad).

## Backing up (perigrin, 2026-12-25)
- After EVERY commit: `git push origin HEAD:refs/heads/wip/<branch>`. No `make test` needed for wip/. Never force; never open a PR from wip/; never merge one.
- Commit at least every hour of work, even if incomplete (say so in the message), so the next lost machine loses nothing. The pre-commit hooks must still pass; an intermediate commit still needs `go test` on the packages it changes, except a commit whose header starts `chore(wip):`, which only goes to wip/ and is always followed by a passing one.
- The repository is PUBLIC. Commit code, tests, fixtures and docs only. Never commit transcripts, raw command output, or anything from recovered/*/raw.

## Rebuilding
- Exact material is replayed, not retyped. Whatever is rewritten from memory is listed in the final report by file and function: it gets a full review.
- Never invent a perl result. Fixtures "recorded from perl" are recorded again by running perl 5.42.0 (/opt/perl-5.42.0).
- Keep the decisions already made. If one is unclear, ask the orchestrator instead of choosing again.

## Git
- Work in your own worktree under /home/user/pvm/.claude/worktrees/. Before any commit, merge or push, assert `git branch --show-current`.
- Never push to pu/main/master or the final branch name. Never --no-verify, SKIP=, core.hooksPath, git config, rebase, amend, bare stash. To take in pu: merge origin/pu.
- Commit trailer, only this: `Claude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N`. No Co-Authored-By. No model names. Conventional type, short header.
- refs/zhi only through the git zhi CLI. Do not merge PRs, close issues or edit the milestone.

## Tests
- Heavy jobs (whole packages, corpus runs, make test, ratchet, mutation runs, fuzz over a minute) run behind `flock $S/heavy.lock`, one job per hold, started with `setsid nohup` and logged with a final `exit=N`. Outside the lock: single named tests of a few seconds.
- 4 CPUs. Prototype runs at most 6 GB. T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit is needed by some tests and by make test. GOFLAGS=-timeout=30m is allowed locally.
- One commit per round of fixes. A test and its golden change together. Never edit a perl-recorded golden. No ratchet baseline goes up without perigrin.
- Paths: internal/chart, internal/lexer, internal/infer only. internal/parse is not changed. Anything else: ask.
- Kill by PID only.

## The rule for "we cannot tell" (perigrin, 2026-12-24)
Accept with a note unless we know exactly why perl would refuse. An error needs perl's reason named and everything it rests on read. It does not license inventing: what we cannot tell about is not declared or turned on. What counts is the kind of thing left unread. Rulings are in docs/assessments/chart-precedence-v2/rulings.md on branch docs/rulings-dec24 (PR 864).

## The formatter on this machine
The machine's gofmt and goimports are 1.27.5; the repo and CI pin Go 1.24.4, and the hook then complains about five files that are right on pu. Do not reformat them. Put the pinned tools first and the hook runs in full: `export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH`

## Issue numbers
51 issues are back under their old ids. These have new ones; cite the new one in new text: see docs/assessments/chart-consumer-api/issue-numbers.md on branch wip/issues.

Add a label with `git zhi issue edit <id> --label`, never with `issue add --label` or an import: those write refs that break git fetch. After changing an issue run `sh /tmp/claude-0/s/688227450205/scratchpad/save-issues.sh`.

## Two lanes (01:25 UTC, 25 December)
- `heavy.lock`: whole-package tests, make test, the ratchet: anything that uses several cores. Set GOMAXPROCS=3.
- `single.lock`: one process, GOMAXPROCS=1, at most 3 GB: corpus counts, comparisons, fuzz, surveys, mutation runs (with `go test -p 1` and GOMAXPROCS=1).
- Timings and budget checks need the machine to themselves: `flock scratchpad/heavy.lock scratchpad/jump.sh <job>`. It queues for the heavy lane like any job, then pauses the job in the single lane, runs, and resumes it. At most 15 minutes per job; split longer ones. both.sh is retired.
- One waiting job per agent and lane; you decide the order of your own. Do not queue a run of a commit that a later commit of yours replaces.
- Order of worth: package tests that let a branch be reviewed, then comparisons, then mutation runs.

## The ratchet's -DT fixtures

`make chart-ratchet` needs `TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr` (the old /var/tmp/pvm-chart-tdt was lost with the container). They are ready when `/tmp/claude-0/s/688227450205/scratchpad/dbg/done` says `exit=0`; do not start a ratchet before that. A gate script's last line is 0 only when make test AND the ratchet passed.

## Shared use of the heavy lane (orchestrator, 2026-12-25)

When the heavy lane is empty, a one-process job may run there with `flock -s $S/heavy.lock` (GOMAXPROCS=1, 3 GB, turns of at most 20 minutes), at most two at a time and only with the orchestrator's word. Suites, `make test` and the ratchet keep taking it exclusively, without `-s`.
