# Milestone chart-string-token-class Postmortem

The milestone delivered two issues in PRs #716 and #717 (`67a74bec..b938783f`), plus one README repair from review.

- **`01a2481e`** pins the prune's Leo and branch-set `advanced = true` paths with toy grammars.
- **`01a2200c-112e`** makes the lexer classify string, heredoc and readline tokens THING or FUNC by toke.c's rule (perigrin, 2026-11-28, option B).
- **`readings-collapsed` went from 835 to 100**, and `readings-total` from 633,019 to 232,577. All 23 frozen answer keys held, the extras did not rise, and `oracle-wrong` stayed 0.
- **crochet:review passed at round 2.** It found one blocking defect, which was repaired before close.

## What Worked Well

- **No rework.** Both issues passed their gate on the first try. sanbao reports a 0% rework rate, 0.0 review cycles and 100% agent autonomy.
- **Telemetry was clean.** The fever chart is GREEN, with 0.2 of a 1.0 buffer burned. Each issue was started and closed in its worker's own worktree, after the gate, so the session windows were 2 and 3 commits. That avoided the stale-checkout window that turned the prune milestone RED.
- **Chain-review earned its cost.** Round 1 found two vacuous criteria:
  - `112e`'s one-class check covered only `"…"`;
  - `01a2481e`'s key check never ran the ratchet.

  Round 2 found that the A2 repair would have gone permanently red at milestone close, because verify reruns every done issue after a later issue re-baselines (P6). Without that, the milestone could not have closed.
- **The strict-fall criterion witnessed the work.** Criterion 07 required `terminals-per-token` to fall (P1). It was red on pu until the split happened, so the corpus itself shows the change.
- **One prefix per toke.c token type.** The worker reused `'\''` as `ConstantString` rather than minting one prefix per spelling. `tdt-unseen` held at 2967, and `unseen-reviewed.txt` stayed untouched.
- **The prune postmortem's puzzle was answered.** Both the Leo and the branch-set paths are reachable on toy grammars. Each mutation turns only its own toy red.

## What Didn't Work

- **A live sentence the delivery falsified survived two gates.** `internal/chart/README.md` still named a string literal as THING or FUNC. The worker edited the README's quote-likes paragraph but missed the `forest.Readings` bullet. The issue gate did not read the README against the diff. crochet:review's coverage lens did (C1).
- **The first draft of the repair overreached.** It copied a ratchet figure and a history into the live document, and claimed that only one width remained. All three lenses flagged the wording in round 2 (C3, Q5, P6).
- **Step 2 asked for a tool the repository does not have.** The ambiguity probe behind the issue's 3671ebda figures was a session tool. Neither the rework nor chain-review checked that it existed. perigrin ruled: "Don't worry about an ambiguity probe right now".
- **Two `make test` runs overlapped.** The orchestrator took a short `uptime` for a container restart and started a second run while the first was alive. Both passed, but they shared one log and broke the one-heavy-command rule. The heartbeat (postmortem change 6) records a start time, but not the process.
- **The P7 timeout note was partly wrong.** `issue edit --state done` takes no `--timeout`, and its verify is advisory. Chain-review asserted the flag for issue closes without checking `--help`.

## What Puzzles Us

- **What makes up the remaining 100 collapsed statements?** The named-sub `BAREWORD`/`PRIVATEREF` width is one candidate. No measurement says it is most of them.
- **The `<Foo'Bar>` case.** Perl reads it as a readline by default (the apostrophe package separator), and this change classes it FUNC. No corpus file exercises it. How often does real code depend on it?

## Where A Human Had To Act

- **Collaboration:** "Prune first (Recommended)" set the order and the rework. perigrin settled the probe question with "Don't worry about an ambiguity probe right now". Both were judgments the protocol reserves for perigrin.
- **Collaboration:** perigrin asked "What do we do to fix the chart?" That surfaced the stale-checkout diagnosis, which the prune postmortem had wrong.
- **Friction:** none beyond those. The probe question could have been answered from the repository at rework time, with `git log -S` (change 2).

## What Will We Change

1. **A gate that passes a change to `internal/chart/` reads every README sentence about what that change moves.** Grep the README for the token, key or concept the diff changes, at the issue gate, not only at crochet:review.
2. **A step that names a tool names where it lives.** Chain-review checks that each step's tool exists in the tree (`git log -S`, `ls`), as it already runs each criterion.
3. **Check every flag a Records line commits a later step to, with `--help`,** before writing it down (P7's `--timeout`).
4. **Background heavy jobs write a pid file next to the start-time file.** Resume checks the pid, not `uptime`, before starting a second copy.
5. **A live-document repair states the present only:** no ratchet figures, no "no longer" and no unmeasured exclusivity. The ratchet key is the authority for a number.
6. **Name sets by their members, not their ids** (Q1/P2), in prose and test messages, so that table regeneration does not falsify them.

---
Generated by crochet:postmortem on 2026-12-06
Data sources:
- the issue list;
- milestone telemetry (fever GREEN, MPG 2.5) and Records;
- each issue's runner and gate;
- the sanbao report;
- the chain-review and review reports;
- `docs health` was not run.
