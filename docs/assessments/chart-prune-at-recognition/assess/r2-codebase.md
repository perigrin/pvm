# Round 2, participant codebase (prefix K)

**Recommendation: accept.** I hold no blocking finding. K1 is released, nothing is promoted, and my one new finding is residual.

**Revision assessed:** `2cdfc234` (branch `docs/prune-assess-r1-repair`), read in a detached scratch worktree, now removed.

## 1. K1: released

The edit answers it.

- `git diff 2992548e 2cdfc234` touches two files and nothing else: `docs/plans/2026-12-04-chart-prune-at-recognition.md` (§5 only, 3 lines) and `docs/assessments/chart-precedence-v2/rulings.md` (7 lines added).
- `rulings.md` now has "2026-12-05: the prune proposal's remaining test changes", with perigrin's words for both: "Same as the six (Recommended)" and "Regenerate, with reason (Recommended)".
- §5's lead sentence now dates each pair of bullets, and each bullet quotes its own ruling.
- The new code claim in §5 is true. The toy's failing half is a refused rule in a state that still shifts: the grammar in `TestBuildReadsNoRefusedRule` has `E ::= E PLUS NUM | E PLUS NUM TIMES NUM`, so the state after `E PLUS NUM` holds both the reduce and the shift on TIMES. My round-1 run failed at `judged_test.go:227`, the toy half, with the perly half passing.
- §5 also now quotes the golden's own prohibition and the ruling that lifts it, which was the second half of K1.

The edit is docs only, so my round-1 test and probe results stand unchanged. I did not rerun them.

## 2. The other participants' residuals

I read every row of A1–A9 and D1–D9. I promote none. The blocking test asks for a wrong direction or a false statement; none of these rows shows either.

**D2, D3, A9 (exit and stops): direction in subject matter, implementation under the test. Not promoted.**

- What "done" means and what goes back to perigrin are decision-level questions, so I would rather the decision carried them. On that I agree with D.
- But their absence is an omission. No sentence in the subject becomes false for lacking them, and the move (prune at recognition, delete the walk) does not change with them.
- D3's sharper point is that §2 says the cost is "tracked by keys such as `readings-collapsed`" while no key sees this change's cost. §2 is restating the ruling, which is true in general, and §3's "§4 measures it" is true: §4 reports 633,017 → 633,019. So it is a gap, not a false claim.
- The form is already ruled ("Relative only", after-median below before-minimum), so writing the exit is applying a ruling, which refinement can do as milestone criteria. A9 says the same.
- Two of the candidate stops are cheap to make mechanical, on my round-1 probe: a dead item outside `judge.completed` (observed 0), and an extra alternative of any rule other than a refused one in a live state (observed: all six inputs are rule 168 in state 50).

**Rows where my round-1 run adds evidence:**

| Row | What I can add |
|---|---|
| A4, D4 ("which six"; "only two fail") | Exactly six differentials fail on the prototype: `TestForestEqualityCorpus`, `TestForestEqualityCorpusJudgedRecognizer`, `TestPrecedenceCorpusMatchesReference` (`cmd/ratchet`), `TestForestEqualityGeneratedSentences`, `TestForestEqualityJudgedRecognizer`, `TestPrecedenceChainSentencesMatchReference` (`forest`). The "two" came from `cst-check.md`, which did not run the whole tree. Every other equality test passed |
| D's dropped candidate (two causal accounts of the extras) | §3's account is the right one. Every extra is rule 168 on a `listexpr` node that also has rule 166, and the probe saw zero items kept alive by a second LHS. `cst-check.md`'s "refused into one parent and allowed into another" does not match the code: a rule-level refusal refuses into every parent and advances none |
| A6 (digests against "6 inputs differ") | Agreed and confirmed: no digest test in `forest` failed on the prototype |
| A7, D8 (§3.1 against §6.3) | Same as K2. In a node's own builder the same-set case cannot occur, and the prototype prunes at set close anyway |
| A8 (`TestBuildWalksNodeUnderSecondContext`) | It passes on the prototype. Its subject is gone, so it is a rename or a deletion, not a failure |
| D6 (56% against −42.8%) | Not settled by me. I ran no timing |

**The rest** (A2, A3, A5, D5, D7, D9) are text or sequencing for refinement. I have no codebase evidence against any of them.

## 3. New

### K8. RESIDUAL. `cst-check.md` carries two statements the full run does not support.

- **Where:** `cst-check.md` §1 "Probable cause", and §4's list of failing tests.
- **Evidence:** as in the table above. The probable cause is marked untested in the file, and §4 says `make test` was not run, so neither is a false claim. But two round-1 findings (A4, D4) were built on the count of two.
- **Remedy:** refinement takes the six test symbols above, and the note at the head of `cst-check.md` points at §3 of the plan for the cause.

## Blocking findings

None.

## Not checked this round

No test, probe or timing was rerun. The round-1 gaps remain: `make test` as a whole, the perl.git leg, the timings, and the post-resolve reading counts.
