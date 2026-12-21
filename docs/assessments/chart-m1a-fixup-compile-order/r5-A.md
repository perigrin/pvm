# Round 5, participant A (architecture and rulings): M1a §4.2 row C amendment

**Recommendation:** accept. I release A-N6. I raise no new blocking finding and promote nothing.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `847c843b` (blob `b494d783`). I compared it with revision 4 (`373d30ea`) using `git diff 373d30ea HEAD -- docs/plans/`. The only changes are the status line and the "Now:" text of bullet 1 in §5.

## A-N6: released

**What the fix had to change.** The second sentence of bullet 1 had to carry the exceptions listed in §3 (a heredoc body, the no-forest gap, a fact taken as absent), or point to them, without restating any mechanism. Once applied, the text sits in M1a, which has its own §3, so the pointer also had to name the amendment's file. Nothing else in the subject needed to change.

**What landed.** "…wherever the loader has read what perl compiled before the point, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites…".

**Against my bar.** This is the second form I offered in rounds 3 and 4, and it names the file, as D-N5 required. §3 of the amendment is unchanged and still lists all three exceptions. I re-checked the heredoc exception against my round-2 perl 5.42.0 probe: the body's `foo / 1` deparses as `('foo' / 1)` when the `BEGIN` block that declares `foo` sits on the marker line.

Bullet 1 no longer contradicts §3. Read alone, as M1a will be, the bullet now says where perl's reading is not kept. The bar is met. I may be biased toward finding my own fix sufficient, but the fix is the text I asked for, and I checked that its target still holds what it is pointed at.

## Rest of revision 5

Nothing else changed. My round-4 checks stand:
- Every "Was:" is quoted word for word.
- Every other "Now:" is true and consistent.
- The rulings are quoted verbatim.
- The amendment and M1a's "Amended by" line agree on what changes.
- There is no conflict with the consumer-API decision or the compile-time-state amendment.

## New residual

**A-N8 (wording).** In bullet 1's new sentence, "which lifts the umbrella §4.2's stated limit for those sites" now follows the "except" clause. As a result, "those sites" reads as if it might mean the excepted sites. "…for the sites it keeps perl's reading at" would be unambiguous. This does not block: the intended reading is the natural one.

My residuals A4–A9 and A-N7 stay residual. I promote no other participant's residual.
