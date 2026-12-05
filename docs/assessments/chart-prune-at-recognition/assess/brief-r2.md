# crochet:assess: round 2 brief

The round-1 brief still applies: /tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/prune-assess/brief-r1.md. That includes the blocking test, the tools rules, and the instruction to set `T1_CORPUS` explicitly.

## Subject, changed only to answer the round's one blocking finding

Read the subject at **branch `docs/prune-assess-r1-repair`, commit `2cdfc234`**, in a detached scratch worktree: `git -C /home/user/pvm fetch -q origin docs/prune-assess-r1-repair && git -C /home/user/pvm worktree add --detach <path> 2cdfc234`.

Round 1 had three participants: codebase (K), architecture (A) and direction (D). All three recommended **modify**, and each raised the same single blocking finding: **D1 = A1 = K1**. §5 said perigrin had ruled on four test changes, but `rulings.md` covered only two.

perigrin then ruled on the other two, on 2026-12-05:
- `TestBuildReadsNoRefusedRule`'s toy half: "Same as the six (Recommended)".
- `set-digest.golden`: "Regenerate, with reason (Recommended)".

The edit, `git diff 2992548e 2cdfc234`, makes two changes and nothing else:
- §5 now attributes each bullet to its ruling.
- `rulings.md` records the two new rulings.

The round-1 reports, in the same directory as the round-1 brief:
- `r1-codebase.md` (K1–K7)
- `r1-architecture.md` (A1–A9)
- `r1-direction.md` (D1–D9)

Every other finding is RESIDUAL. Residuals go to refinement and chain-review, not into the decision, so the decision was not edited for them.

## This round

1. Check whether the edit answers D1/A1/K1. **Release** the finding if you raised it and it is answered. Only the participant who raised a finding can release it.
2. Read **every** residual row, from all three reports, not only your own. **Promote** a row to BLOCKING if you judge it blocking under the brief's test. Give your grounds and the evidence. Note in particular that D2, D3 and A9 ask for an exit and stops. Decide whether that is direction or implementation, and say which.
3. Raise anything new, classified the same way.
4. Give your recommendation (reject, modify or accept) and the revision you assessed.

Write the report to the path your dispatch names. If writing the file is refused, put the full report in your reply. Your final reply is only the path and one line: "recommendation: X; blocking held: N; promoted: …; new: …".
