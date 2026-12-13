# Round 6, participant A (architecture lens): chart-consumer-api

**Revision read:** `3b5ec2f2`. The only change since `e6e5db29` is §3's G5 row, per `git diff e6e5db29 3b5ec2f2 -- docs/plans/`.

**Recommendation: accept.** I raise no blocking finding.

## Is G5 consistent with the decisions in force?

G5 now lets a golden change in four cases, each in the same commit as its reason:

1. where perl's oracle settles a difference in the chart's favour;
2. where a node that `infer` cannot settle becomes a diagnostic;
3. where `infer`'s pick is a G1a miss;
4. where milestone A re-keys a refusal code or moves one into `infer`.

I checked the two new cases against what they rest on.

- **A G1a miss** (case 3) follows from perigrin's "Keep, report the misses". That ruling accepts that `infer` can keep a reading perl would not take. A golden produced through RD from perl's reading would then change. Without this clause, G5 would forbid what the ruling accepts. That was I1's point, and an exit row cannot be loosened at refinement.
- **Re-keyed or moved refusal codes** (case 4) follow from §5.3 A, which re-keys refusal codes to the chart's and moves compile-error codes the chart accepts into `infer`. Changing a golden there is that row's own work. The clause cites §5.3 A, so the two parts agree.
- **The pairing rule is kept.** The ruling "Test + golden together (Recommended)" still holds, because the row still requires each golden to change in the same commit as its reason.
- **Nothing breaks elsewhere.** The anti-goal on comparing against RD is unaffected: the ledger's round-1 §8 call says goldens produced through RD are compared as files, not by running RD.

## Is there a loophole a builder could use?

G1a grades `infer`'s picks only at oracle sites. `psc` testdata and the mdtest cases are not oracle sites. In those goldens, "a G1a miss" cannot be told apart from a change that is correct, or from a regression. This is the ledger's G5-oracle residual (G, I).

A builder reading G5 literally would still build the right thing: each changed golden must carry its reason. The gap is in how that reason is checked, not in what gets built. So it stays residual, and it belongs to A's refinement. The refinement should require that a golden claiming a G1a miss names the reading perl takes there, measured on the perl version it names.

## Residuals

The Round 5 rows are all refinement or measurement work, and I promote none:

- H-R6
- P-H-R4
- N10
- N11
- I-R1 to I-R4
- G5-oracle

F14 has already gone to perigrin after measurement. Since it bears on the cost of the two-way "maybe" I asked for, I support the routing.

## What I did not re-examine

Everything outside G5, which is unchanged since round 5. I ran no tests.
