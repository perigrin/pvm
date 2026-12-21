# Round 4, participant L (loader codebase): M1a §4.2 row C amendment

**Recommendation:** accept. I hold no blocking finding: I released all of mine by round 3. Revision 4's four new texts are true against the code at bd77cb2c and the accepted decisions, and they close my wording residuals L-N6 and L-N7. I raise no new finding and promote no ledger row.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 373d30ea (blob b845be1f), branch `docs/assess-m1a-fixup`, worktree `.claude/worktrees/asm`. I read the subject first and the diff last. Code is origin/pu bd77cb2c, which the branch only adds docs to.

## My blocking findings

None open. L1 was released in round 2, and L-N1 and L-N2 in round 3. Revision 4 does not touch §3's exceptions, so L-N2's release stands. Bullet 2 is rewritten, so I re-checked L-N1's grounds below. They still hold.

## Revision 4's new texts

**Row C's cell.** Now: "…decides each point under the declarations and features in force at its byte (§5.5), reading the parse of the path decided so far, and the path is re-parsed when a decision changes it: one branch is kept per point."
- This matches §2 and the loader: `buildAs` parses the plain path first, and a decision re-parses.
- It answers F4, A-N5 and G1.
- "At its byte (§5.5)" still leaves the module case to (c): today a module's scope is file-wide, with every import at position 0 (L-N3, residual).

**Bullet 1.** Now: "Perl's parse is among the readings the lexer emits at every such point. The fix-up keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point…"
- The second sentence now uses §3's own qualifier, so the two agree. That includes the heredoc case, where the loader has not read the body (hb.pl).
- The first sentence describes the target state. At bd77cb2c the lexer does not fork inside a non-plain reading, but issue (a) fixes that under the ruling "Yes, on bebf's terms (Recommended)". So it is not false of the decision.
- The "Was:" quote matches M1a line 77 word for word.

**Bullet 2.** Now: "…is decided with that fact taken as absent, and the loader's gap diagnostic sits at its source, where `2026-12-14-chart-compile-time-state-amendment.md` places it."
- That amendment is accepted. It places the gap at the write in the analysed file ("One gap per unknown write in the analysed file, at the write"), and at the analysed file's `use` for a module ("One gap per module").
- It also names a class `:isa` and attribute handlers as compile-time code. So the pointer covers the sources my L-N6 said the colon list missed. **L-N6 closed.**
- It also covers the computed-glob BEGIN probe from L-N1 (`Unread{Module:"BEGIN", Pos:75}`, at the write's block).
- A heredoc-body BEGIN still gets no gap (L-N5). That is the loader falling short of the accepted rule, not the text being wrong, so it stays a residual for an issue.

**§8, fourth bullet.** Now: "…tables before the scope swap, and the fix-up lands before `forest.Parse` decides each point by default."
- It is now a proviso on the order of issues, and it holds: (b), the fix-up behind an opt-in option, comes before (d), where Parse decides by default.
- It no longer contradicts bebf's branching-stream stages or the plain-path parse. **L-N7 closed.**
- The "Was:" quote matches M1a line 151 from "tables before the scope swap".

The remaining "Was:" quotes are unchanged from round 3, where they matched. The Amends line and M1a's Amended-by line still name the same set. G4's "bullet 2, not its second sentence" is wording.

## Unchanged paragraphs

§2, §3 and §4 are unchanged from revision 3. My round-3 reading stands:
- §3's heredoc exception is true as worded;
- its consumer sentence is true;
- the 264-point spike is accurately worded.

## Ledger

I read every row. I promote none:
- the round-3 rows P-N6, P-N7 and G2 to G4 are each implementation or wording;
- D-N4, A-N1, A-N5, A-N6, P-N5, F-N1 and G1 belong to their raisers.

My residuals:
- **Closed by revision 4's text:** L-N6 and L-N7. L-N4 and L5 were already closed in round 3.
- **Still open:** L2, L3, L4, L7 and L8 → (c)/(d); L-N3 → (c); L6, ledger; L-N5 → a new issue (the loader reads no heredoc-body code and records no gap for it).

I did not check: corpus-wide runs.
