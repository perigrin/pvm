# Round 2, participant A (architecture and rulings): M1a §4.2 row C amendment

**Recommendation:** modify. I release A1 and A2: the subject now names every replaced text and gives its replacement. Revision 2 adds new claims, and three of them are wrong:
- In §5, bullet 2's new text puts every gap at a `use` (A-N1).
- In §5, bullet 4's new text cites a test and a README section that no longer exist, in the present tense (A-N2).
- M1a's back-link still gives the old scope (A-N3).

§3's new "so it gives perl's branch" is also false. Perl 5.42.0 shows this inside a heredoc body. I promote L6 and fold it into A-N4. All four fixes are one-liners. None of them touches the direction.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `dc7dee82` (blob `fceb423f`), branch `docs/assess-m1a-fixup`, worktree `/home/user/pvm/.claude/worktrees/asm`. I read the subject first and compared it with the diff from `062b495d` last. M1a was read in the same tree; its accepted text is `64420d21` plus the 2026-12-08 amendments.

## My round-1 blocking findings

### A1: "Only §4.2 changes" was false

- **What the fix had to change.** The subject's Amends line had to name §1 item 3, §4.2's heading and §8's third bullet. It also had to drop "only" or make it true. **And the back-link on M1a's "Amended by" line had to give the same scope.** The other two amendments on that line list their sections; an archive document is read alone, so the relation has to be legible from either end (`docs/ARCHITECTURE.md`).
- **Against my bar.** The subject's Amends line now lists §1 item 3, §4.2's heading, row C's cell, bullets 1, 2 (second sentence) and 4, and §8's third bullet. I checked the rest of M1a for text the mechanism falsifies and found none:
  - §5.4's "through the §4.2 branch and fix-up" and §5.5's "the §4.2 fix-up honour that position" stay true.
  - "What follows", bullet 5 ("Nothing is injected … nothing is re-lexed") stays true.
  - The spike bullets are history.
  - §6's anti-goals are met: a fact taken as absent carries a diagnostic, so it is not "decided silently", and perl's segmentation stays in the lattice.
- **But M1a's line 9 still reads** "(proposed 2026-12-21; §4.2 row C's mechanism: …)". So the narrower scope survives at the other end of the link.
- **Verdict.** Released as far as the subject goes. The back-link is a new finding, A-N3, because it was not in my round-1 text. I may be biased toward my own bar here: my round-1 fix text named only the Amends line, and I should have named the back-link too.

### A2: the bullets were not named, and no replacement text was given

- **What the fix had to change.** Name each bullet, give each replacement, and make each replacement true and consistent with the rest of M1a and the rulings.
- **Against my bar.** The bullets are named, and §5 gives a Was/Now pair for each of the seven texts. That meets the bar as I set it. The pairs' content is new and is checked below; two of them carry new findings (A-N1, A-N2).
- **Verdict.** Released.

## §5's Was quotes, word for word against the accepted M1a text

| Text | Accepted M1a | Was | Verdict |
|---|---|---|---|
| §1 item 3 | "…the chart's lexer emits every segmentation a name's declaration could decide, so the declarations pick among them after loading, at the positions perl's compile order gives them." | "…so the declarations pick among them after loading, at the positions perl's compile order gives them." | exact (elided prefix) |
| §4.2 heading | "(decided: a branching token stream, decided after loading)" | same | exact |
| row C cell | the cell | "the text quoted in §1" | exact; §1's quote was already checked in round 1 |
| bullet 1 | "…Kegler's case included: both readings are held and the site is marked." | same | exact |
| bullet 2, second sentence | "A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) keeps both branches and is marked, as the umbrella's marked default says." | the same, with the parenthesis elided | exact |
| bullet 4 | "…read one linear token stream today (`TestForestLinearLatticesOnly`; README, "Linear lattices only"). M1a teaches them a branching one; the README changes first." | the same, with the parenthesis elided | exact |
| §8, third bullet | "How the chart's lexer emits a branch and finds where the branches rejoin, and how the forest stages index a branching stream." | same | exact |

All seven Was quotes are faithful.

## New findings

### A-N1 (blocking): bullet 2's new text puts the gap at the `use`, but its own examples have no `use`

- **Section:** §5, "What follows", bullet 2.
- **Claim:** "A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) is decided with that fact taken as absent, and the loader's gap diagnostic sits at the `use`."
- **Evidence:**
  - The elided parenthesis names compile-time code that rewrites the symbol table. A `BEGIN` block is such code, and it has no `use`.
  - The accepted compile-time-state amendment (§3.3) says: "One gap per unknown write in the analysed file, at the write". An open package with no unknown write "the read gives the gap".
  - The code matches those rules:
    - `internal/chart/load/begin.go:1556` records `Unread{Module: blk.name(), Pos: blk.end, …}` for an unread `BEGIN` write.
    - `begin.go:1635` records `Unread{Module: "BEGIN", …, Pos: blk.end}`.
    - `forest/resolve.go:526` records `Gap{Pos: at, Name: q}` at the read.
  - "At the `use`" is the wording of the "Build it as if Unread brings nothing" ruling. That ruling was about `use Unread`. Bullet 2 generalises it to sites the ruling did not concern.
- **Consequence if it ships:** M1a as amended contradicts the accepted compile-time-state amendment about where a gap is reported. An issue that implements M1a literally puts a `BEGIN`-block gap at a nonexistent `use`.
- **Fix:** say "…and the loader's gap diagnostic names it", or "sits where the compile-time-state amendment puts it". Do not specify where.

### A-N2 (blocking): bullet 4's new text re-asserts, in the present tense, a citation that no longer exists

- **Section:** §5, "What follows", bullet 4.
- **Claim:** "…read one linear token stream (…), and still do: each reads the decided path." The "(…)" keeps the accepted parenthesis "(`TestForestLinearLatticesOnly`; README, "Linear lattices only")". The new text drops "today", so the citation becomes a present-tense claim.
- **Evidence:**
  - `grep -rn TestForestLinearLatticesOnly internal/` and `grep -n "Linear lattices only" internal/chart/README.md` both return nothing.
  - `git log -S"TestForestLinearLatticesOnly"` shows `21bf13c0` ("chart: teach forest.Build and Narrow a branching lattice") as the last commit to touch the test. That is the work the accepted bullet promised.
  - So "still do" is also untrue as history. Those stages were taught a branching lattice (`internal/chart/README.md:406`, `:496`, `:519` describe the branching behaviour on pu today), and after (d) they read one decided path again.
- **Consequence if it ships:** the amended M1a cites a test and a README section that do not exist, and says nothing changed where it did.
- **Fix:** replace the bullet whole, without the elision. For example: "`forest.build`, `forest.Narrow`, resolve, `ChartRefusal` and the readings count read one linear token stream: the decided path." Which test pins this belongs in (d).

### A-N3 (blocking): M1a's back-link still gives row C as the scope

- **Section:** the companion edit to M1a's header, line 9.
- **Evidence:** M1a's line 9 reads "(proposed 2026-12-21; §4.2 row C's mechanism: branch points are decided as the loader compiles, …)". The subject now changes §1, §4.2's heading, row C's cell, three bullets and §8. The other entries on the same line list their sections ("§4.1 whole, §5.1, §6's first non-goal, §7's RFC 0001 line").
- **Consequence if it ships:** a reader who starts at M1a, which is the usual case for an archive document, is told that only row C changed. That is round 1's A1 again, at the other end of the link.
- **Fix:** list the same sections as the subject's Amends line.

### A-N4 (blocking; I promote L6 and fold it in): §3's "so it gives perl's branch" is false

- **Section:** §3, first paragraph: "This mechanism decides each point at that moment of perl's compile order, so it gives perl's branch". Read with §5's row C text, "under the declarations and features in force at its byte (§5.5)". Revision 1 claimed only equivalence with row C. Revision 2 makes the stronger claim, and it is false in two ways.
- **Byte order is not compile order inside a heredoc body.** This is L6, and perl 5.42.0 shows it:

  ```
  $ printf 'print <<EOF; BEGIN { *foo = sub ($) {1} }\n@{[ foo / 1 ]} #/ ]}\nEOF\n' > h.pl
  $ perl -MO=Deparse,-p h.pl
  print("@{[('foo' / 1)];} #/ ]}\n");      # perl decides before the BEGIN: division
  $ printf 'BEGIN { *foo = sub ($) {1} }\nprint <<EOF;\n@{[ foo / 1 ]} #/ ]}\nEOF\n' > h2.pl
  $ perl -MO=Deparse,-p h2.pl
  print("@{[&foo(scalar(/ 1 ]} #/))];}\n"); # declaration in force: pattern
  ```

  In `h.pl` the `BEGIN` block ends at a byte before the point, so "in force at its byte" applies `foo ($)` and picks the pattern. perl picks division. Row C has the same limit, which is why L kept it residual. Revision 2 now asserts that perl's branch is always given, so the limit becomes a false claim.
- **A fact taken as absent can differ from perl's branch.** §5's own bullet 2 says such a site "is decided with that fact taken as absent". Where the fact is real, perl's branch differs. Also, the ruled known gap "A decision with no forest" (rulings.md, "Known gap, test + issue (Recommended)"; this is my residual A3) reads every word as package `main`.
- **Consequence if it ships:** two parts of the amended M1a contradict each other: §3 against bullet 2. And §3 says something perl refutes.
- **Fix:** qualify the sentence in the decision. For example: "so it gives perl's branch wherever the loader detects every fact in force and byte order is compile order (a heredoc body is not)". Leave the heredoc mechanism to the ledger or an issue.

## Unchanged paragraphs, re-read

- **Rulings block.** The four quotes are still verbatim; rulings.md's entries, now committed in `dc7dee82`, are unchanged in text. "already superseded row C's keep-both-and-mark" (A6) now also disagrees with the subject's own §5, which places that text in bullet 2. It is still residual, but a one-word fix.
- **§2.** True as before. D3, P4 and A8 stand as residuals.
- **§3's last line,** "under today's loader". A4 stands.
- **§4,** "Rows A and B, and the reasons C was chosen over them". A7 stands. Revision 2's bullet 2 text makes A7 sharper: amended C, like A, can miss perl's parse where a fact is unknowable.

## Residual rows in the ledger

- **L6:** promoted to blocking, folded into A-N4. I now hold it.
- **A3:** stays residual. Its substance is used in A-N4.
- **D7, L5, L7, L8, P2, P3:** read; residual is right for each.
- **D2–D6, L2–L4, P4:** read; residual is right, since each is implementation that belongs in issues (b)–(d).
- **A5–A9:** mine, kept residual.

## Axes

- **Codebase.** §5's new texts are true of the code, except A-N1 (gap placement) and A-N2 (the citations no longer exist).
- **Architecture.** Rulings are quoted faithfully. There is still no conflict with consumer-API §5.1, §5.2, §5.2a or §5.4, or with the compile-time-state amendment, except A-N1's disagreement with that amendment's §3.3. The links break only at the back-link's scope (A-N3).
- **Direction.** Unchanged and right.

Not checked: §3's four listed differences against perl. That is P's and L's lens. I probed only the heredoc case.
