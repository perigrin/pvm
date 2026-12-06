# crochet:assess — round 1 brief: "M1a: the chart reads its own declarations"

You are an independent participant in a crochet:assess session. You did not author the subject and hold no view on it yet. A round airs views; it does not decide.

## Subject (holds still for the round)

- `docs/plans/2026-12-06-chart-m1a-declarations-design.md`, branch `docs/chart-m1a-declarations` at `f1c03773` (status: proposed, revision 1). Read it with `git -C /home/user/pvm show f1c03773:docs/plans/2026-12-06-chart-m1a-declarations-design.md`.
- Its parent, accepted: `docs/plans/2026-12-06-chart-replaces-rd-design.md` (revision 5) and its minute `docs/assessments/chart-replaces-rd.md`, including the residual list the umbrella's assessment left for M1. M1a is the first half of the umbrella's M1, split by perigrin's ruling.
- Rulings that bind: `docs/assessments/chart-precedence-v2/rulings.md` at `f1c03773`, every entry, especially "2026-12-06: the chart replaces recursive descent" and "2026-12-06: M1a, declarations". Only perigrin's words are rulings; the design marks the author's own calls "(my call)", and those are open to challenge.
- Context: `internal/chart/README.md` (test data under CLAUDE.md), `internal/chart/` (grammar, lex, forest, cmd/ratchet), RD in `internal/parse` (`declarations.go`, `declarations/CORE.tpm`, `exports.go`, `module.go`, `use.go`, `xs.go`, `operators.go`), `internal/lexer` (`checkpoint.go`), RFC `docs/rfcs/0001-type-libraries.md`. perigrin/chalk is cloned at `/home/user/perigrin/chalk`.

Work read-only in /home/user/pvm, or in a scratch worktree you create under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/wt-<you>` and remove at the end. Never edit, commit or push. Never `git config`, `--no-verify`, `pkill`/`killall`, bare `git stash`. Do not call MCP tools. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command. The machine has 4 CPUs shared with other participants: at most one heavy job at a time; prefer targeted `go test -run`.

## The author's blind spot

The orchestrating session wrote this through dialogue with perigrin, and also wrote the umbrella. It is likely to have:
- assumed the `.tpm` declarations grammar can run on the chart's engine without the engine's perly.y-specific parts (token table, `forest/facts.go`, `scopeGrammar`) getting in the way;
- assumed the pause-at-each-`use` lexer change can be opt-in and leave RD's tokens and `State.Equal` byte-identical;
- underestimated how much of RD's loader (Exporter lists, XS, `use if`, `require`, opaque/dynamic modules) the strict bar forces the chart's loader to match;
- assumed `CORE.tpm` can gain the facts the generator needs without moving RD's verdicts;
- assumed the G7 measure (tables load + uncached transitive imports + first parse within 100 ms) is achievable at all.

Test those first, with commands where you can.

## The three axes (answer each, with evidence)

1. **Codebase** — does the proposal align with the code as it stands at `f1c03773`?
2. **Architecture** — does it align with the accepted umbrella, the decisions in force, the chart README's invariants, and every ruling?
3. **Direction** — is it the right first step of the route, scoped right, with an exit that can be checked?

## The blocking test (classify every finding against it)

A finding is **BLOCKING** only if:
- it shows the **direction is wrong** — the wrong problem, the wrong move, or a conflict with an accepted decision, a ruling or the codebase that the direction cannot survive; or
- it shows the **subject says something wrong** — a factual claim about the code, the evidence or the rulings that is false.

Everything else — how to implement it, an edge case, a missing test, a sharper sentence, a sizing worry — is **RESIDUAL**: it goes to refinement and chain-review, not into the decision.

## Report

Write to the path your dispatch names (if the write is refused, put the full report in your reply):
- **Recommendation at the top: reject, modify or accept**, with the findings behind it, and the revision assessed (`f1c03773`).
- The three axes, each with evidence (commands, file:symbol).
- Findings: id (your prefix + number), BLOCKING or RESIDUAL, where (section), evidence, grounds, suggested remedy.
- A "Not checked" line.

Final reply: only the report path and one line: "recommendation: X; blocking: N; residual: M".
