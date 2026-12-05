# crochet:assess — round 1 brief: "Chart: prune dead completions at recognition, retire Build's context walk"

You are an independent participant in a crochet:assess session. You did not author the subject and hold no view on it yet. A round airs views; it does not decide.

## Subject (holds still for the round)
- `docs/plans/2026-12-04-chart-prune-at-recognition.md` in /home/user/pvm, at pu `2992548e` (status: proposed).
- Evidence: `docs/assessments/chart-prune-at-recognition/prototype.diff.gz` (apply with `zcat … | git apply` in a scratch worktree) and `cst-check.md`.
- Rulings that bind: `docs/assessments/chart-precedence-v2/rulings.md`, entries dated 2026-11-28 (perl's parse is the arbiter; a reading perl would not make is a cost; "Superset + perl present"; "Accept, rewrite test"). Only perigrin's words are rulings.
- Context: `internal/chart/README.md` (the chart's live document, incl. "What a difference means"), the V2 decision `docs/plans/2026-11-25-chart-precedence-v2-design.md`, the chart code under `internal/chart/` (recognize, forest, prectab), and the V2 postmortem `docs/postmortems/chart-perly-w4.md`.

Work read-only in /home/user/pvm, or in a scratch worktree you create under `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/prune-assess/wt-<you>` and remove at the end. Never edit, commit or push. Never `git config`, `--no-verify`, `pkill`/`killall`, bare `git stash`. Do not call MCP tools. Set `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` explicitly on any test command.

## The three axes (answer each, with evidence)
1. **Codebase** — does the proposal align with the code as it stands at pu?
2. **Architecture** — does it align with the decisions in force (V2 decision, its §7 "no item fact beyond the canonical spine top", rule 12's refusal-record lift, and the 2026-11-28 rulings)?
3. **Direction** — is it where the repository is going (a faster chart parser whose arbiter is perl's own parse; maximise agent autonomy in delivery)?

## The blocking test (classify every finding against it)
A finding is **BLOCKING** only if:
- it shows the **direction is wrong** — the wrong problem, the wrong move, or a conflict with an accepted decision or the codebase that the direction cannot survive; or
- it shows the **subject says something wrong** (a factual claim about the code, the evidence or the rulings that is false).

Everything else — how to implement it, an edge case, a missing test, a sharper sentence, a fixture — is **RESIDUAL**: it goes to refinement and chain-review, not into the decision. A finding about implementation is answered by moving it to the implementing issue; if the decision already carries implementation detail, the finding is that it should not.

## Report
Write to the path your dispatch names (if the write is refused, put the full report in your reply):
- **Recommendation at the top: reject, modify or accept**, with the findings behind it, and the revision assessed (`2992548e`).
- The three axes, each with evidence (commands, file:symbol).
- Findings: id (your prefix + number), BLOCKING or RESIDUAL, where, evidence, grounds, suggested remedy.
- If you have no blocking findings, say so plainly.

Final reply: only the report path and one line: "recommendation: X; blocking: N; residual: M".
