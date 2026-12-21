# Round 4, participant A (architecture and rulings): M1a §4.2 row C amendment

**Recommendation:** modify, on a single remaining point. I release A-N1 and A-N5. I keep A-N6, narrowed to the second sentence of bullet 1: as revision 4 words it, it still gives perl's reading in two of §3's own exceptions, the heredoc body and the no-forest gap. The fix is one clause. I raise no new blocking finding.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `373d30ea` (blob `b845be1f`), and M1a's line 9 at the same commit. I read the subject first and the diff last.

## My round-3 blocking findings

### A-N1: where the gap sits (released)

- **What the fix had to change.** Bullet 2 had to stop listing gap sites, or list them completely, deferring to the compile-time-state amendment.
- **What landed.** "…and the loader's gap diagnostic sits at its source, where `2026-12-14-chart-compile-time-state-amendment.md` places it."
- **Verdict.** This defers rather than lists, which meets the bar exactly. It also answers L-N6 (`class :isa` and attribute handlers) and P-N6, since the cited amendment covers both.

### A-N5: the decision reads a parse (released)

- **What the fix had to change.** Row C's text had to stop saying "only the decided path is parsed". §8's fourth bullet had to become an order of issues, or go. And nothing else could still claim that the decision precedes every forest stage.
- **What landed.**
  - Row C: "…the fix-up decides each point under the declarations and features in force at its byte (§5.5), reading the parse of the path decided so far, and the path is re-parsed when a decision changes it". This agrees with §2 ("applies resolve's lookup", "re-parses the file's decided path"), with §3's no-forest exception, and with the ruling "A decision with no forest".
  - §8, fourth bullet: "…and the fix-up lands before `forest.Parse` decides each point by default". This is an order of issues, and it matches perigrin's "Split into (a)–(d) (Recommended)": (b) before (d).
- **Verdict.** I checked for any remaining "before any forest stage" claim and found none. Bar met. F4, which I held, is released with it.

### A-N6: bullet 1 (first sentence released; second sentence kept)

- **What the fix had to change.**
  - The first sentence had to stop claiming perl's parse survives in the parse.
  - The second sentence had to carry every exception §3 makes, or point at them. My round-3 bar named both forms: "…and byte order is compile order (§3 of the amendment)", or "…except where the amendment's §3 says not".
- **First sentence, now.** "Perl's parse is among the readings the lexer emits at every such point." This is now a claim about the lattice and is true; it is what §6's anti-goal protects. Calling the lexer's output a "parse" is loose, but that is residual (A-N7 below). Released.
- **Second sentence, now.** "The fix-up keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point". This repeats the first clause of §3 but drops the exceptions §3 lists after it. Two of those exceptions satisfy the condition and still miss perl's reading:
  - **The heredoc body.** The loader has read everything perl compiled before the point. It has also read a `BEGIN` block on the marker line, which perl compiles after the body, and positional facts apply that block by byte. My round-2 probe on perl 5.42.0 shows the result. With `print <<EOF; BEGIN { *foo = sub ($) {1} }` the body's `foo / 1` deparses as `('foo' / 1)`, division, while a by-byte decision gives the pattern. §3 names this exception itself.
  - **The no-forest gap.** The loader has read the earlier code, but the decision reads every word as package `main`. This is §3's third exception, ruled "Known gap, test + issue (Recommended)".
- **Consequence if it ships.** M1a's bullet 1, read alone (as an archive document is read), claims perl's reading in exactly the cases the amendment's §3 says it does not get. Two parts of the amended text contradict each other.
- **Fix.** Append "…, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says not (a heredoc body, the no-forest gap)". Or narrow the condition to "…and byte order is compile order".
- **Verdict.** Kept, for the second sentence only. I am holding revision 4 to the bar I set in round 3, not raising it. The condition revision 4 chose is necessary for perl's reading but not sufficient, and §3 states that itself.

## Revision 4's new texts

| Text | Was (word for word) | Now: true? consistent? |
|---|---|---|
| Row C cell | the §1 quote; exact (checked in round 1) | True, and consistent with §2, §3 and the rulings (see A-N5) |
| Bullet 1 | exact, quoted whole | First sentence true; second sentence contradicts §3 (A-N6) |
| Bullet 2, second sentence | exact, parenthesis elided | True; defers to the accepted amendment |
| §8, fourth bullet | exact, prefix elided | An order of issues, matching the split ruling |

Nothing in revision 4 brings back anything that was ruled out. Keep-both-and-mark stays gone, and the all-branches parse stays retired.

## Unchanged paragraphs, re-read

- **§3.**
  - The first paragraph's "wherever … It does not where: …" is consistent within itself.
  - The four listed differences are unchanged and are not in my lens.
  - The last line, "under today's loader", is A4, residual.
- **The Rulings block.** It is verbatim. A6 is residual.
- **§2 and §4.** Unchanged. A7 and A8 are residual.
- **The Amends line and M1a's line 9.** They still match each other. G4 is a fair point (line 9 says "bullets 1, 2 and 4" where only bullet 2's second sentence changes), but the subject's own Amends line is exact, so it is residual wording.

## Residual rows in the ledger

All read. I promote none:
- P-N7 (a point on the marker line), L-N5 (the loader reads no heredoc body code), L-N7, G2, G3 and G4: residual is right. L-N5 predates the amendment and needs its own issue.
- P-N6 and L-N6: answered by A-N1's fix.
- Earlier rows: unchanged in status.
- A4–A9: mine, kept residual.

**A-N7 (residual, new).** Bullet 1's "Perl's parse is among the readings the lexer emits" applies a parse word to lexer output. "Perl's segmentation is among those the lexer emits" would say it exactly.

## Axes

- **Codebase.** Matches the code, including row C's reading of the provisional parse (`buildAs` and the ruled no-forest gap).
- **Architecture.** Rulings are verbatim, links agree at both ends, and there is no conflict with consumer-API or the compile-time-state amendment. The one remaining contradiction is internal (A-N6).
- **Direction.** Right.
