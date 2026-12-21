# Round 3, participant P (perl 5.42.0 semantics)

**Recommendation:** modify. I release P-N1, P-N2 and P-N3. I raise one new blocking finding, P-N5: §8's new fourth bullet, read literally, forbids the forest the fix-up needs, and so contradicts §3's no-forest exception. Its fix is a few words. Everything else in my lens holds against perl 5.42.0.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `8cd4bd97`, blob `287e27dc`, on branch `docs/assess-m1a-fixup`. I also read M1a's Amended-by line at `8cd4bd97`. The "Was:" quotes were checked against `git show 64420d21:docs/plans/2026-12-06-chart-m1a-declarations-design.md`. The probes are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assessP/`.

## My round-2 blocking findings

**P-N1, bullet 1: released.**
- *What else the fix had to change:* bullet 1 could no longer claim the limit lifted for Kegler's case. It also had to agree with bullet 2, and with the umbrella's line "Kegler's case is a test: it yields exactly one marked site, never a silent choice".
- *Bar:* perl's parse is in the lattice at every point; the fix-up keeps it where the deciding declaration is known; Kegler's case falls under bullet 2.
- *Score:* the Now says exactly that. Under bullet 2, Kegler's case is decided as absent, with a diagnostic at the `BEGIN` block, so it is not a silent choice and the umbrella's test still stands. Met.

**P-N2, bullet 2: released.**
- *What else the fix had to change:* the diagnostic had to sit where §5.5 puts a fact's source.
- *Bar:* "at the `use` or `BEGIN` block that brings it in".
- *Score:* the Now says "sits at its source: the `use`, or the `BEGIN` block". That matches `begin.go`, which uses `Pos: blk.end` for a BEGIN gap. Met.
- The one compile-time source I found outside a literal `use`/BEGIN is an attribute handler. `sub MODIFY_CODE_ATTRIBUTES { *main::bar = sub {}; () } sub foo :X {} bar / 2; #/` gives `bar(/ 2; #/)`. But Deparse shows that perl implements it as an implicit `use attributes (...)`, so the Now's list is not false. It goes to the ledger as P-N6.

**P-N3, §3: released, but my own bar was too narrow.**
- *What else the fix had to change:* every sentence claiming perl's branch outright, and consistency with §5 bullet 2 and the "in force at its byte" of the row C cell.
- *Score:* §3 now says "gives perl's branch wherever the loader has read what perl compiled before the point". It names three exceptions: a fact taken as absent, a heredoc body, and the no-forest gap. That meets the bar.
- *My bias:* my round-2 bar said "the point is outside a heredoc body". That would have missed a case I have now measured:
  - `h4.pl` is `print <<"EOT", foo / 2; #/;` followed by a body holding `@{[ do { BEGIN { *foo = sub {} } 1 } ]}`. It gives `foo(/ 2; #/)`.
  - `h5.pl`, the same without the BEGIN, gives `('foo' / 2)`.
  - `h6.pl` does the same with a `use POSIX "floor"` in the body.

  In each, a point on the marker line, at a *lower* byte, is decided by code in the body. Revision 3 is broader than my bar: "the code sits in a heredoc body, which perl compiles before the rest of its marker line". Read as "the deciding code or the point", it covers h4. The wording is slightly ambiguous, so it goes to the ledger as P-N7 rather than blocking.

## Revision 3's new claims

- **"Was:" quotes.** All of them match `64420d21` word for word: §1 item 3, bullet 1 whole, bullet 2, the two fragments of bullet 4, and §8's fourth bullet. `grep -cF` returns 1 for each.
- **§3 exceptions against perl.**
  - The heredoc exception's mechanism is accurate. perl compiles an interpolated body when it reaches the marker: h1–h3 from round 2, and h4–h6 above.
  - "a deciding fact cannot be known": Kegler's case. Re-run, it gives `whatever(/ 25 ; # /)` for one branch of the BEGIN and `(&whatever() / 25)` for the other.
- **§3's list of differences** is unchanged from revision 2, and items 1–3 still hold (round 2's f1–f4 and circular probes). P-N4 still stands as a residual.
- **Bullet 1 and bullet 2** agree with each other, with the umbrella, and with M1a's anti-goal "decided silently where no declaration can be known".

**P-N5 (blocking), §5 "§8, fourth bullet", Now.**

The Now reads: "…the fix-up decides each point before any forest stage reads the stream."

The fix-up cannot decide before every forest stage, because it reads a forest. resolve's lookup takes package statements from the forest of the path already built. The spike calls `forest.SpikeLookup(tab, file.Forest, …)` on the plain path's forest. The ruling "A decision with no forest" records that a decision with no forest reads every word as package main.

§3's own third exception, "the file's plain path has no forest", only makes sense if a forest stage has read the plain path before the decision. So §8's Now, taken literally, orders the issues so that the fix-up runs without the forest §3 says it depends on. The two parts contradict, and the step does the wrong thing when followed literally.

F4, the residual on the row C cell saying "only the decided path is parsed", is the same overstatement in a softer place.

**Consequence if shipped:** (b), (c) or (d) could be scheduled, or reviewed, against an order the fix-up cannot meet. Or a reviewer could read the first forest build over the plain path as a breach of M1a §8.

**Fix:** "…and the fix-up decides each point before any forest stage reads the decided path". The same edit to row C's "only the decided path is parsed" would also answer F4, but F holds that row.

**P-N6 (residual), bullet 2's sources.** A compile-time attribute handler (`MODIFY_*_ATTRIBUTES`) is compile-time code that can rewrite the symbol table, and its trigger is an attributed declaration. perl runs it as an implicit `use attributes`, so "the `use`" covers it. Whether the loader sees it at all is an issue for (c), not for the decision.

**P-N7 (residual), §3's heredoc exception.** "the code sits in a heredoc body" should be read as covering both a point in the body and a point on the marker line that code in the body decides (h4–h6). This is wording, for the ledger.

## Unchanged paragraphs

§2, §4 and the spike sentence read correctly on their own terms. The new consumer sentence in §3 is outside my lens.

## Ledger

I read every row from rounds 1 and 2.
- **Promoted:** none. F4 overlaps P-N5 but stays F's.
- **My own rows stay residual:** P2, P3, P4 and P-N4.

| id | class | status |
|---|---|---|
| P-N1 | blocking | released |
| P-N2 | blocking | released |
| P-N3 | blocking | released |
| P-N5 | blocking | new: §8 fourth bullet's Now contradicts §3's no-forest exception |
| P-N6 | residual | new, to (c) |
| P-N7 | residual | new, wording |
| P2, P3, P4, P-N4 | residual | unchanged |
