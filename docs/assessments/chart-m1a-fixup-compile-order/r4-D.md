# Round 4, participant D (direction): M1a §4.2 row C amendment

**Recommendation:** accept. I release D-N4, together with F4, which I promoted into it. I raise nothing new that is blocking.

**Read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at revision 4, commit 373d30ea (blob b845be1f), on branch `docs/assess-m1a-fixup`. I compared it against M1a and against `2026-12-14-chart-compile-time-state-amendment.md` as they stand at that commit. I read the subject first and the diff last.

## D-N4 (blocking, round 3, with F4 promoted into it): released

**What else the fix had to change.** It had to do three things:
- make §8 bullet 4 an order of issues rather than a claim about what happens at run time;
- stop row C's replacement text from saying that only the decided path is ever parsed (F4);
- leave §2 and §3, which rely on the fix-up reading the parse of the path decided so far, consistent with both.

**Scored.**
- §8 bullet 4 now reads "…and the fix-up lands before `forest.Parse` decides each point by default". That is an order, it is true of issues (b) to (d), and it matches the old bullet's Was text at M1a line 151.
- Row C's new text reads "the fix-up decides each point … reading the parse of the path decided so far, and the path is re-parsed when a decision changes it". That agrees with §2 ("applies resolve's lookup") and with issue (b)'s loop. It also explains why §3's no-forest gap exists, where before it contradicted it.

My bar is met, and I release D-N4 and F4. I may be inclined to find my own bar met. Against that, I checked the new row C text against §2, against §3's three exceptions and against (b)'s body, not only against the wording I asked for.

## The other rewritten replacement texts

- **Bullet 1.** Its Was text matches M1a line 77 word for word. The Now text says "among the readings the lexer emits", which is true: the lattice still holds every segmentation. Its condition is "wherever the loader has read what perl compiled before the point", the same words §3 uses. A-N6 holds the question of whether that phrase covers §3's heredoc and no-forest exceptions when M1a is read on its own; that is A's to score. My view, D-N5 below, is that under the natural reading the condition fails at those points, so the claim is not false. A reader of M1a alone would still benefit from a pointer to §3.
- **Bullet 2.** It now defers to `2026-12-14-chart-compile-time-state-amendment.md` for where a gap diagnostic sits. That amendment is accepted, and its §3.3 places a gap at the write, at the analysed file's `use` for a module, or at the read for an open package. Citing it, rather than restating it, cannot drift. That answers A-N1/L-N1 better than revision 3's "the `use`, or the `BEGIN` block", which missed the read-side case. The anti-goal at M1a line 133, "decided silently", still holds.
- **Unchanged replacement texts.** §1 item 3, the heading, bullet 4 and §8 bullet 3 are unchanged since round 3, and I released them there.

## Unchanged paragraphs

- **§2** still carries the loader mechanics ("Before it handles a statement that ends past a branch point"). D3 stays residual, assigned to (c), and G3 adds the test it needs.
- **§3's differences list** is unchanged. I confirmed items 1 and 2 on perl 5.42.0 in round 2, and the heredoc exception in round 3 (`d5.pl`, `d7.pl`).
- **§4** is unchanged; A7 stays residual.

## New findings

**D-N5 — residual (wording; A-N6 holds the blocking question).** Bullet 1's condition, "wherever the loader has read what perl compiled before the point", depends on §3 for what it excludes: heredoc bodies, which by L-N5 the loader does not read at all, and the no-forest gap. Once applied, M1a has no §3, so the reader cannot see those exceptions. A clause such as "(the amendment's §3 lists where it has not)" would close that.

**D-N6 — residual (wording).** Bullet 4's "read one linear token stream: the decided path" is loose for resolve, which inside the fix-up reads the path decided *so far*. That path is still one linear stream, so the claim is not false. I noted this as a sharpening in round 3; I am filing it here as a row.

## The ledger's residuals

I read every row through line 133 and promote none.
- **G2** (the anti-goal and row A at unknowable sites) is covered by "Build it as if Unread brings nothing"; I agree it is residual.
- **G4** (the Amended-by line says bullet "2", not its second sentence) is a pointer, not an amendment; residual.
- **L-N5** (the loader reads nothing in a heredoc body) predates this amendment, and §3 names the limit; residual.
- **P-N6** (an implicit `use attributes`) belongs to (c); residual.

I demote none of my own. D2 to D6 stand as filed; D7 was released in round 3.

## Findings, round 4

| id | class | section | status |
|---|---|---|---|
| D-N4 (with F4) | blocking | §5 §8 bullet 4, row C | released |
| D-N5 | residual | §5 bullet 1 | open (A-N6 holds the blocking question) |
| D-N6 | residual | §5 bullet 4 | open (wording) |
| D2–D6 | residual | as round 1 | open |
