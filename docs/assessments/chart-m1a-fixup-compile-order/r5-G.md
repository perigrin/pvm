# Round 5, participant G

**Recommendation:** accept.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `847c843b`, blob `b494d783` (revision 5). `git diff 373d30ea 847c843b -- docs/plans/` shows only two changes: the status line, and the second sentence of bullet 1's "Now:".

**Releases:** none due. I hold no blocking finding. I released G1 in round 4.

## The changed text

Bullet 1's "Now:" sentence now reads: "The fix-up keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites; where the deciding declaration cannot be known, Kegler's case included, the next bullet applies."

**It is true.** The amendment's §3, which revision 5 did not change, gives its exceptions in one sentence: a fact that cannot be known, a heredoc body, and the no-forest gap. Wherever none of those applies, the mechanism gives perl's branch. The new clause defers to that list and does not restate it, so the two cannot drift apart.

**It contradicts nothing.**
- §3's first exception and bullet 1's closing clause (cannot be known, so the next bullet applies) cover the same sites. Both send them to bullet 2, so the overlap is redundant, not contradictory.
- Naming the file, not a bare "§3", is right. Once applied, the sentence sits in M1a, whose own §3 is about something else. The amendment freezes when it is accepted, so the reference cannot move.
- "for those sites" now refers to the sites the sentence keeps, after the exceptions. That is the narrower and correct scope.

**It reintroduces nothing ruled out.** No keep-both, no mark, and no all-branches parse.

The "Was:" quotes are unchanged and still match M1a word for word (lines 19, 60, 68, 77, 78, 80, 150, 151).

## Promotions and new findings

- **Promotions:** none. Revision 5 adds no text that bears on any ledger residual.
- **New blocking findings:** none.
- **New residuals:** none.
