# Round 6, participant H: chart-consumer-api

**Revision read:** `3b5ec2f2`. I read `git diff e6e5db29 3b5ec2f2 -- docs/plans/` and the ledger's Round 5 section. The only change is to G5 (§3).

## Recommendation: accept

I raise no blocking finding.

## The G5 edit, judged against my lens

G5 now allows a golden to change in two more cases, each in the same commit as its reason.

**1. A G1a miss: correct.**
- Without this clause, perigrin's "Keep, report the misses" accepted a cost that G5 then forbade (I1).
- The new clause defines the miss as "reported, not gated", which matches G1a's row.

**2. Where A re-keys a refusal code or moves one into `infer`: correct.**
- It covers H1's moved codes (`call_arity` and `ref_scalar_slot`), whose code or position may change when `infer` emits them.
- It also covers the codes renamed to the chart's own.
- Read alone, "re-keys" could be taken to permit a diagnostic that disappears. But §5.3 A pins the disposition:
  - a code perl refuses on input the chart accepts moves to `infer` *with its code*;
  - the rest are re-keyed.
- So a builder who reads G5 together with §5.3 A, as the row's cross-reference tells them to, will not drop one. This is not blocking.

## Residuals

- **H-R7 (G5).** A's refinement could add a criterion that every input RD refused, where perl refuses too, still gets a diagnostic after A. A re-keyed or moved code then changes its name or wording only, never whether it is reported. That turns §5.3 A's intent into a test and closes the loose reading of "re-keys" mechanically. For A's refinement; the subject needs no edit.

H-R1 to H-R6 stand as the ledger records them.

## What I did not examine

- Anything outside this diff.
- I ran no new probes.
