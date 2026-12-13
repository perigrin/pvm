# Round 6, participant G (fresh reader, resumed)

**Revision read:** `3b5ec2f2`. I read the change since `e6e5db29` (`git diff e6e5db29 3b5ec2f2 -- docs/plans/`), which touches only G5 in §3, and the Round 5 section of the ledger.

## Recommendation: accept

I hold no blocking finding and raise no new one.

## The G5 change: it holds together

**It answers what I raised in round 3 as residual G5.**
- A golden changed by a G1a miss is now allowed, which is what "Keep, report the misses" accepts.
- A golden changed by A's own refusal-code work (§5.3 A) is now allowed. Without this, A's re-keying, and moving `call_arity` and `ref_scalar_slot` into `infer`, would fail A's own exit row.

**It agrees with the rest of the design:**
- **G1a** is still reported and not gated, and G5 quotes the same ruling.
- **§5.3 A's** two cases, re-keying and moving into `infer`, are exactly the two G5 names.
- **§6's anti-goal on silent choice** still applies. A miss is a pick made by §5.2's rules, and each changed golden carries its reason in the same commit, so no change is silent.
- **G1** is untouched: `oracle-wrong` stays at 0 over the forest, and the 8,524 floor stands.

**The one soft edge is already in the ledger as G5-oracle.** "A G1a miss" is defined at oracle sites, and the oracle corpora (`testdata/oracle/in-tree.txt`, T1, perl.git) do not cover `internal/psc/testdata` or `mdtest`. So for those goldens, calling a change a miss means running perl on the golden's input to show perl's reading. Without that, the new clause could become a label for any unexplained change.

That does not make a builder build the wrong thing. G5 still requires the reason in the same commit, and a "miss" is by definition checked against perl. It is how the reason is evidenced, and A's refinement owns that, so it stays residual.

## What I did not examine

- I ran nothing beyond `git diff` and the ledger read.
- I did not re-read sections the change does not touch.
