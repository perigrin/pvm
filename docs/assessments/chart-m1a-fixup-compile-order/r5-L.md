# Round 5, participant L (loader codebase): M1a §4.2 row C amendment

**Recommendation:** accept. I raise no new blocking finding, hold none, and promote no ledger row.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 847c843b (blob b494d783), worktree `.claude/worktrees/asm`. The diff from revision 4 touches only the status line and §5's "What follows" bullet 1.

## The one change

Bullet 1's second sentence, "Now:" adds: "…wherever the loader has read what perl compiled before the point, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not, …".

**It is true.** §3 (line 29) lists three cases where the mechanism does not give perl's branch: a fact that cannot be known, a heredoc body, and the no-forest gap. Only the heredoc case can arise even where the loader has read the code: byte order is not compile order there. The new clause carries exactly that case into the bullet. The other two are covered by "wherever the loader has read…" and by bullet 2.

**Bullet 1 and §3 now agree.** My round-3 evidence still applies: `hb.pl` (perl compiles a BEGIN block in the body before the point on the marker line), and the lattice having no point inside heredoc code.

**Naming the file rather than "§3" is right.** Once applied, the text sits in M1a, whose own §3 is the exit bar.

The "Was:" quote is unchanged and matches M1a line 77. No other text changed, so my round-4 reading stands.

## Releases

None due: all of my blocking findings (L1, L-N1, L-N2) were released by round 3.

## Residuals

None new. My open residuals are unchanged:
- L2, L3, L4, L7 and L8 → (c)/(d);
- L-N3 → (c);
- L-N5 → a new issue (the loader reads no heredoc-body code and records no gap for it);
- L6 → the ledger.
