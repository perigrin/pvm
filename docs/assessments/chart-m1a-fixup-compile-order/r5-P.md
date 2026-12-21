# Round 5, participant P (perl 5.42.0 semantics)

**Recommendation:** accept.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `847c843b`, blob `b494d783`. The diff from revision 4 changes only the status line and bullet 1's "Now:".

## Releases

None are due. I hold no blocking finding: P1, P-N1 to P-N3 and P-N5 were released in rounds 2 to 4.

## Bullet 1's new clause, in my lens

The new clause reads: "except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not".

§3 names three exceptions:
- a fact that cannot be known, taken as absent;
- a heredoc body, where byte order is not compile order;
- the no-forest gap.

Against perl 5.42.0:
- **Unknowable facts.** Kegler's case is the instance: perl gives `whatever(/ 25 ; # /)` or `(&whatever() / 25)` depending on which branch the BEGIN takes. The chart takes the fact as absent, so it does not keep perl's reading there. The clause excludes it, and so does the bullet's own tail ("the next bullet applies"). The two agree.
- **Heredoc bodies.** In round 3's probes h1–h6, perl decides from code compiled before the rest of the marker line. The loader reads no body code (L-N5), so these cases already fail "the loader has read what perl compiled". The clause restates that and adds nothing false.
- **The no-forest gap.** The clause excludes it, consistent with §3 and the ruling.

Naming the file rather than "§3" is right once the text sits in M1a, whose own §3 is about something else.

The bullet makes no claim that perl contradicts, and it does not contradict §3, bullet 2 or the umbrella.

## New findings

No blocking finding. I promote nothing, and I raise no new residual.

My residuals P2, P3, P4, P-N4, P-N6 and P-N7 stay in the ledger unchanged.
