# crochet:assess — round 1 brief: "The chart replaces recursive descent"

You are an independent participant in a crochet:assess session. You did not author the subject and hold no view on it yet. A round airs views; it does not decide.

## Subject (holds still for the round)

- `docs/plans/2026-12-06-chart-replaces-rd-design.md`, branch `docs/chart-replaces-rd` at `3395df69` (status: proposed, revision 1). Read it at that revision: `git -C /home/user/pvm show 3395df69:docs/plans/2026-12-06-chart-replaces-rd-design.md`.
- Rulings that bind: `docs/assessments/chart-precedence-v2/rulings.md` at `3395df69`, every entry, and especially the section "2026-12-06: the chart replaces recursive descent". Only perigrin's words are rulings; the design marks the author's own calls "(my call)", and those are open to challenge.
- Context: `internal/chart/README.md` (the chart's live document, test data under CLAUDE.md), the governing chart design `docs/plans/2026-10-30-chart-parser-v2-design.md`, `docs/plans/2026-11-25-chart-precedence-v2-design.md`, RD in `internal/parse` (incl. `declarations/CORE.tpm`, Repair, module loading), lowering in `internal/lower`, `internal/psc`, and perigrin/pvm#720 (merged: isa precedence in CORE.tpm).
- Measured evidence (scratch, untrusted as to method — re-measure what you rely on): `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/chalk.tsv`, `abs.tsv`; perigrin/chalk at `b425f55` is cloned at `/home/user/perigrin/chalk`. A core-only perl 5.44.0 is at `.../scratchpad/perl544/perl`.

Work read-only in /home/user/pvm, or in a scratch worktree you create under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/rd-assess/wt-<you>` and remove at the end. Never edit, commit or push. Never `git config`, `--no-verify`, `pkill`/`killall`, bare `git stash`. Do not call MCP tools. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command. The machine has 4 CPUs and other participants share it: run at most one heavy job (full test suite, benchmark) at a time, and prefer targeted `go test -run`.

## The author's blind spot

This design was written by the orchestrating session through dialogue with perigrin, and that session also took the measurements. It is likely to have:
- taken its own measurements as settled (single quiet runs; chart timed with an empty `forest.Scope`);
- underestimated what RD does besides parsing — module loading, `.tpm` reading and imports, Repair, the CST that `internal/lower` and `psc` consume — and so how much the bridge (M1) and B ("lower reads the chart's tree") must rebuild;
- assumed that §4.2's three rules (declarations decide names; grammar and lexer rules decide syntax; anything undecided is marked) are enough to bring the chart's lattice to one reading in practice;
- assumed the CORE.tpm sync test (CORE.tpm as source of truth, checked against perly.y and perl) is buildable as described.

Test those first. Check every factual claim about the code against the code.

## The three axes (answer each, with evidence)

1. **Codebase** — does the proposal align with the code as it stands at `3395df69`?
2. **Architecture** — does it align with the decisions in force (the governing chart design, the precedence V2 decision, the closed prune and string-token-class milestones) and with every ruling?
3. **Direction** — is it where the repository is going: psc on a parser whose arbiter is perl's own parse, accuracy and maintainability over speed, one goal across the milestones?

## The blocking test (classify every finding against it)

A finding is **BLOCKING** only if:
- it shows the **direction is wrong** — the wrong problem, the wrong move, or a conflict with an accepted decision, a ruling or the codebase that the direction cannot survive; or
- it shows the **subject says something wrong** — a factual claim about the code, the evidence or the rulings that is false.

Everything else — how to implement it, an edge case, a missing test, a sharper sentence, a sizing worry — is **RESIDUAL**: it goes to refinement and chain-review, not into the decision. A finding about implementation is answered by moving it to the implementing issue; if the decision already carries implementation detail, the finding is that it should not.

## Report

Write to the path your dispatch names (if the write is refused, put the full report in your reply):
- **Recommendation at the top: reject, modify or accept**, with the findings behind it, and the revision assessed (`3395df69`).
- The three axes, each with evidence (commands, file:symbol).
- Findings: id (your prefix + number), BLOCKING or RESIDUAL, where (section), evidence, grounds, suggested remedy.
- If you have no blocking findings, say so plainly.

Final reply: only the report path and one line: "recommendation: X; blocking: N; residual: M".
