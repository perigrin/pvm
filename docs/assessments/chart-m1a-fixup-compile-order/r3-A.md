# Round 3, participant A (architecture and rulings): M1a §4.2 row C amendment

**Recommendation:** modify.

- **Released:** A-N2, A-N3 and A-N4.
- **Kept:** A-N1. Revision 3 again lists where a gap sits, and the list is incomplete against the accepted compile-time-state amendment.
- **New blocking findings,** both in text revision 3 rewrote:
  - A-N5: §8's new fourth bullet, together with row C's "only the decided path is parsed", contradicts §2, §3 and the ruled no-forest gap. I promote F4 and fold it in.
  - A-N6: bullet 1's new text keeps "Perl's parse is among the readings at every such point", which no longer holds once one path is parsed. Its new second sentence also contradicts §3's heredoc exception.

Each fix is a phrase. The direction stands.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `8cd4bd97` (blob `287e27dc`), branch `docs/assess-m1a-fixup`. I also read M1a's line 9 at the same commit. I read the subject first and the diff last.

## My round-2 blocking findings

### A-N1: where the gap diagnostic sits (kept)

- **What the fix had to change.** My bar was "say the diagnostic names it, or sits where the compile-time-state amendment puts it, without specifying where". If the subject did list places, the list had to match that amendment's §3.3 in full.
- **What landed.** "…and the loader's gap diagnostic sits at its source: the `use`, or the `BEGIN` block."
- **Against the bar.** The list is still closed and still incomplete. `2026-12-14-chart-compile-time-state-amendment.md` places the gap in several other places:
  - "at the write". A write can sit in a `no` statement's arguments or in a `class` statement as well as in a `use` or `BEGIN` (line 149: "the `use`, `no`, `BEGIN` or `class` statement").
  - "at the read" for a package perl fills at start-up (line 149: "For a package perl fills at start-up, it goes at the read … in `resolve`"). An example is a branch point on an unrecorded `utf8::…` word. In code, that gap is `Gap{Pos: at, Name: q}` in `forest/resolve.go:526`.
  - "at that call" for an unread helper perl calls itself (line 111), such as a sub declaration whose attribute calls an unread `MODIFY_CODE_ATTRIBUTES`.
- **Consequence.** M1a as amended still contradicts an accepted decision about where a gap is reported, and an issue following it literally would misplace the read-site gaps.
- **Fix.** "…and the loader's gap diagnostic names it, where the compile-time-state amendment places it." This avoids a second list to keep true.
- **Verdict.** Kept. My bar asked for no list or a complete one, so this is not me raising the bar.

### A-N2: dead citation and "still do" (released)

The fix had to drop the parenthesis and "still do" without leaving an elision that carries them. The new text "…read one linear token stream: the decided path. The README changes first." has no "(…)", so the citations of `TestForestLinearLatticesOnly` and "Linear lattices only" are gone, along with "still do". The bar is met.

### A-N3: M1a's back-link (released)

The fix had to make M1a line 9 list the same sections as the subject's Amends line, including any added since. Line 9 now reads "§1 item 3, §4.2's heading, row C and 'What follows' bullets 1, 2 and 4, §8's third and fourth bullets", which matches the Amends line. The bar is met.

### A-N4: "so it gives perl's branch" (released)

The fix had to qualify the claim for facts taken as absent, for heredoc bodies and for the no-forest gap, without specifying a mechanism. §3 now reads "so it gives perl's branch wherever the loader has read what perl compiled before the point", followed by the three exceptions.
- The heredoc wording, "which perl compiles before the rest of its marker line", agrees with my round-2 probe on perl 5.42.0. With `print <<EOF; BEGIN {…}` the body's `foo / 1` deparses as division, as `('foo' / 1)`.
- The ruling is quoted verbatim: "Known gap, test + issue (Recommended)".

The bar is met. A3, my residual on the no-forest gap, is answered by this too, and I close it.

## Revision 3's "Was:" quotes, word for word

| Text | Verdict |
|---|---|
| Bullet 1 (now quoted whole): "Perl's parse is among the readings at every such point, which lifts the umbrella §4.2's stated limit for lexer-fixed sites, Kegler's case included: both readings are held and the site is marked." | exact |
| §8, fourth bullet: "…tables before the scope swap, and the forest stages accept a branching stream before the lexer emits one." | exact (the prefix "The order of issues, provided the `.tpm` parser…" is elided) |
| Bullet 2 and bullet 4 | unchanged from round 2; exact |

## New findings

### A-N5 (blocking; I promote F4 and fold it in): the decision reads a parse, but two new texts say it does not

- **Sections:**
  - §5, §8's fourth bullet, which now says "…and the fix-up decides each point before any forest stage reads the stream".
  - §5's row C text: "…the fix-up decides each point … and only the decided path is parsed".
- **Evidence from the amendment itself:**
  - §2 says "The fix-up applies resolve's lookup". Resolve is a forest stage: bullet 4 lists it with `forest.build`, `forest.Narrow` and `ChartRefusal`.
  - §2 says "the loader re-parses the file's decided path". A re-parse presupposes an earlier parse of a path that was not yet decided. Issue (c) says so directly: "only its statements come from one whole-file read of the plain lex".
  - §3 names "the file's plain path has no forest" as an exception. That only makes sense if a decision reads the forest of a provisional path.
  - The ruling "A decision with no forest" says it outright: resolve's `lookup` reads package statements from the forest, so a decision reads a forest stage's output.
- **Consequence if it ships:** §8 and row C as amended contradict §2 and §3 of the same amendment. An issue that enforces §8's ordering literally ("before any forest stage reads the stream") is unbuildable under §2. §8's bullet is about the order of issues, and as rewritten it reads as a runtime claim.
- **Fix:**
  - Row C: "…and one branch is kept per point: only the decided path survives." That is F4's fix.
  - §8's fourth bullet: drop the clause, or state an order of issues. For example, "and the fix-up lands before `forest.Parse` decides by default". That is what perigrin's "Split into (a)–(d) (Recommended)" orders.

### A-N6 (blocking): bullet 1's new text contradicts bullet 2 and §3

- **Section:** §5, "What follows" bullet 1, Now.
- **Claim 1:** "Perl's parse is among the readings at every such point." This was true when the chart parsed every branch. Under row C's new text only the decided path is parsed. Where bullet 2 applies (a fact taken as absent that is real in perl, Kegler's case being the defining example), perl's parse is not among the readings. Bullet 1's own third clause sends Kegler's case to bullet 2, so the bullet contradicts itself.
- **Claim 2:** "The fix-up keeps the reading perl's compile order gives wherever the deciding declaration is known". §3's heredoc exception is a case where the declaration is known (the `BEGIN` block is read) and the decision is still not perl's.
- **Consequence if it ships:** two sentences of amended M1a contradict each other, and bullet 1 contradicts §3.
- **Fix:**
  - First sentence: "Perl's segmentation is in the lattice at every such point". That is what §6's anti-goal ("Perl's reading missing from the token stream") protects.
  - Second sentence: "…wherever the deciding declaration is known and byte order is compile order (§3 of the amendment)", or simply "…except where the amendment's §3 says not".

## Unchanged paragraphs, re-read

- **§3's consumer sentence.** It now reads "no consumer did before: `forest.Parse` never turned branching on, and nothing outside `internal/chart` may import `forest`". This is true: `TestLinearParseReasonsWhileParseLinear` guards the first part, and `TestNoConsumerImportsChartInternals` the second. F3 is answered.
- **The Rulings block.**
  - The quotes are still verbatim.
  - A6 stands: the block says "row C's keep-both-and-mark", but §5 places that text in bullet 2.
- **§3's last line,** "under today's loader": A4 stands.
- **§4,** "the reasons C was chosen over them": A7 stands, and bullet 1's new "where it cannot be known … the next bullet applies" sharpens it. Amended C, like A, can lose perl's parse where a fact is unknowable.
- **§2:** unchanged and true. D3, P4 and A8 are still residual.

## Residual rows in the ledger

- **F4** (row C's "only the decided path is parsed" overstates): promoted, folded into A-N5. I hold it.
- **P-N4** (the fourth listed difference is narrower than perl): residual is right, because the list says "the differences known".
- **L-N3:** residual, an implementation matter for (c).
- **L-N4 and D-N3:** answered by A-N2 and A-N3.
- **Rounds 1's D2–D7, L2–L8 and P2–P4:** read again; residual is right.
- **A3:** I close it, as answered in §3.
- **A4–A9:** mine; kept residual.

## Axes

- **Codebase.** True, except A-N1 (gap places) and A-N5 (the decision reads a provisional parse).
- **Architecture.** Rulings are quoted faithfully and the links match at both ends. Conflict with the compile-time-state amendment remains in A-N1 only.
- **Direction.** Right, and unchallenged.

Not re-checked: §3's four listed differences against perl. That is P's and L's lens.
