# Round 6, fresh participant I

**Revision read:** `3b5ec2f2`. I started from `git diff e6e5db29 3b5ec2f2 -- docs/plans/`. The design changes in one place: the G5 row in §3.

**Recommendation: accept.**

## I1: released

G5 now allows a golden to change in two more cases:
- where `infer`'s pick is a G1a miss, citing the ruling;
- where A re-keys a refusal code or moves one into `infer` (§5.3 A).

Each changed golden still changes in the same commit as its reason. That settles both halves of I1:
- **G1a against G5:** a miss no longer fails G5's gate, which matches "reported, not gated".
- **A's own golden changes:** the re-keyed codes, and the move of `call_arity` and `ref_scalar_slot` into `infer`, are now covered. That includes the type diagnostics such a refusal used to gate out of its statement, since "moves one into `infer`" names that move.

One case is still not named: a strict-subs report at a site that stays "maybe" after an import nothing could read. That is the existing residual F10. It concerns whether such a report is correct, so it belongs in A's refinement and is not a gate defect. It does not block.

## New blocking findings

None. The edit touches only G5. It contradicts no other row and no other section, and it agrees with G1a, §5.3 A and §8.

## Residuals

I-R1 to I-R4 from round 5 stand unchanged, all for A's refinement or A's first measurement:
- **I-R1:** a constant's `BAREWORD` reading is the constant's value, not a strict-subs bareword.
- **I-R2:** in the mixed rule-out case, apply declared facts first.
- **I-R3:** the indirect-object extras will show up as G8 noise on chalk.
- **I-R4:** the SPPF interface's allocation and flat-children claims need care.

## What I did not examine

- Anything outside the diff, beyond rechecking that G5 is consistent with G1a, §5.3 A and §8.
- The other round 5 reports in this commit.
