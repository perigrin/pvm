# Round 5, participant F: M1a §4.2 row C amendment, revision 5

**Recommendation:** accept. I hold no blocking finding, raise no new one, and make no promotion.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `847c843b`, blob `b494d783`. `git diff --stat 373d30ea 847c843b` confirms that the subject changes in only two lines: the Status line and §5's bullet-1 entry. Everything else in that commit is assessment records.

## The change

Bullet 1's second sentence now reads: "The fix-up keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites; …"

I checked it on four counts:
- **True.** The amendment's §3 says "It does not where: …" and names three cases. The new clause defers to that list and claims nothing beyond it. One of the three, a fact that cannot be known, is already excluded by "wherever the loader has read…". That overlap is redundant but not false.
- **Consistent.** The sentence no longer says perl's branch is kept at a heredoc-body point or a no-forest point, so it no longer contradicts §3. That was the substance of A-N6, which A holds.
- **Names the file rather than "§3".** This is correct. Once applied, the sentence sits in M1a, whose own §3 is the exit bar (D-N5).
- **"Was:" quote.** It is unchanged from revision 4 and matches line 77 of the M1a design word for word.

## Residual (wording, not blocking)

**F-N2, residual.** "…except where … §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites" can be read with "which" attached to the exception clause rather than to the whole keeping. The intended reading is clear from "for those sites", so a literal reader is not led to a wrong step. Swapping the two clauses would remove the ambiguity: "…before the point, which lifts the umbrella §4.2's stated limit for those sites, except where … §3 says it does not". This is ledger only and does not belong in the subject.

## Ledger

- I have no blocking finding open. F1, F2, F3 and F-N1 are released.
- I promote no residual row.
