# Round 2, participant P (perl 5.42.0 semantics)

**Recommendation:** modify. P1 is released. Revision 2 adds three blocking findings: P-N1, P-N2 and P-N3. In each, a new sentence states a perl outcome that perl 5.42.0 does not give, or that contradicts another of revision 2's sentences. Each fix is text only. The direction is still not in question.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `dc7dee82`, blob `fceb423f`, on branch `docs/assess-m1a-fixup`. Accepted M1a was read at HEAD; its text matches `64420d21` apart from the status and "Amended by" lines. The probes are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assessP/`.

## P1: released

**What the fix had to change.** It had to change three things:
- §3's claim that deciding as compilation reaches a point equals deciding after every module is loaded;
- "the one difference";
- any other sentence resting on that equivalence. The candidates were §2's "up to that byte" and any replacement row C cell that says "after loading".

**Bar I set in round 1.** "Say that the mechanism follows perl's compile order", list the differences (a discarded branch, a circular `use`, a declaration from another file), and drop "one".

**Score.**
- §3 is retitled, and "one" is gone.
- It says the mechanism follows perl's compile order.
- It lists a circular `use` and an importer's declaration. Both match my round-1 probes, and I re-ran them: `use A` prints `late:operator`, and `sub M::bar {} use M` flips main's `foo / 2` to `('foo' / 2)`.
- The new row C cell and §1 item 3 no longer say "after loading".

The bar is met, so I release P1. I wrote the bar, so I may be inclined to find it met. Against that bias: in meeting the bar, §3 also gained a stronger claim, which I take up as P-N3 rather than counting it as met.

## New findings

**P-N1 (blocking), §5 "What follows", bullet 1, Now.**

The new text reads: "…lifts the umbrella §4.2's stated limit for lexer-fixed sites, Kegler's case included: the fix-up keeps the reading perl's compile order gives."

This is false for Kegler's case. It also contradicts bullet 2's Now.

The umbrella states the limit at `2026-12-06-chart-replaces-rd-design.md` line 113. Where the lexer fixed a site, perl's parse may be absent. "Kegler's case is a test: it yields exactly one marked site, never a silent choice."

Kegler's reading is decided by code that runs at compile time and that no loader can evaluate:
- `perl -MO=Deparse,-p -e "BEGIN { if (0) { eval 'sub whatever() {}' } else { eval 'sub whatever {}' } } whatever / 25 ; # / ; die 'this dies!';"` gives `whatever(/ 25 ; # /); die('this dies!');`.
- With `if (1)` it gives `(&whatever() / 25);`.

Under bullet 2's own Now, such a site "is decided with that fact taken as absent". That keeps the undeclared reading, which is perl's in only one of the two runs. So the fix-up does not keep perl's reading there.

The umbrella's limit is also no longer lifted. One branch is kept, so perl's parse can be absent from the forest again. That is exactly the limit the umbrella states. M1a's original bullet lifted it only because both readings were held.

**Consequence if shipped:** the accepted M1a would claim Kegler's case is solved. But the umbrella records Kegler's case as the defining example of a site no declaration decides, and keeps it as a test.

**Fix:** the bullet should say that perl's parse is in the lattice at every such point. The fix-up keeps it wherever the deciding declaration is known. Kegler's case keeps the undeclared reading under bullet 2, with its gap diagnostic, so the umbrella's limit stands for it. That fits the ruling "Build it as if Unread brings nothing".

**P-N2 (blocking), §5 "What follows", bullet 2, Now.**

The new text reads: "…is decided with that fact taken as absent, and the loader's gap diagnostic sits at the `use`."

The bullet's own parenthetical includes "compile-time code that rewrites the symbol table". That is a `BEGIN` block: Kegler's case, `eval "sub foo ($) {}"` in BEGIN, `set_prototype` at compile time. Such a block is not a `use`.

The loader places that gap at the block's end. `internal/chart/load/begin.go`:
- `Unread{Module: "BEGIN", … Pos: blk.end …}` (around line 1635);
- `Unread{Module: blk.name(), Pos: blk.end, …}` (around line 1556);
- `Skipped{… Pos: blk.end …}` (line 143).

perl decides by the BEGIN block. `perl -MO=Deparse,-p -e 'BEGIN { eval "sub foo {}" } foo / 2; #/'` gives `foo(/ 2; #/)`.

**Consequence if shipped:** the decision names the wrong place for the diagnostic in half of its own examples. An implementer of (c) or (d) following it literally would look for a `use` that does not exist.

**Fix:** "sits at the `use` or `BEGIN` block that brings it in". That is §5.5's own wording for where a fact applies.

**P-N3 (blocking), §3 paragraph 1: "This mechanism decides each point at that moment of perl's compile order, so it gives perl's branch."**

This is new in revision 2. It is false in three cases, and the subject itself states two of them:
1. **A declaration that cannot be known.** §5 bullet 2's Now decides it "with that fact taken as absent". In Kegler's case that is not perl's branch half the time (P-N1).
2. **A heredoc body.** Here byte order is not compile order. The mechanism decides "under the declarations the loader has brought in up to that byte" (§2), and the new row C cell says "in force at its byte". But perl compiles an interpolated heredoc body when it reads the marker, before the rest of the marker's line. Each of these was run with `perl -MO=Deparse,-p`:
   - `h1.pl`, which is `print <<"EOT"; sub foo;` then the body line `@{[ foo / 2 ]} #/ ]}`, gives `print("@{[('foo' / 2)];} …")`. After the heredoc, `foo / 2; #/` gives `foo(/ 2; #/)`.
   - `h2.pl` uses `BEGIN { *foo = sub {} }` on the marker line and gives `('foo' / 2)` in the body.
   - `h3.pl` uses `use POSIX "floor";` and gives `('floor' / 2)` in the body.

   In each, the declaration is at a lower byte than the point but is not in force there. A decision by byte reads the term, and perl reads the operator. This is L6, which round 1 left residual because row C has the same limit. That was fair against revision 1's claim about row C. Revision 2 now claims perl's branch outright, so I promote L6 into this finding and hold it.
3. **The ruled no-forest gap** (A3; rulings, "A decision with no forest"). Every word there is read as package main.

**Consequence if shipped:** the decision overclaims fidelity to perl. A test oracle or a later decision could rely on "gives perl's branch" with no exceptions. And §3 would contradict both §5 bullet 2 and the "in force at its byte" of the new row C cell.

**Fix (text only):** "so it gives perl's branch wherever the deciding declaration is known, the point is outside a heredoc body, and the file has a forest". Alternatively, drop "so it gives perl's branch" and keep "follows perl's compile order", with the heredoc body named as a known limit shared with row C. Either is enough. What a test should do about the heredoc is (c)'s business.

**P-N4 (residual), §3 list item 4.**

The item reads: "a point inside a module after the importing file has declared a sub in the module's package: perl decides it with that sub in force."

What it says about perl is true. It is narrower than perl, though, and it sits awkwardly under its own lead clause, "sees only part of what is finally declared". It describes a declaration that is seen, not one that is missing.

In perl, any file's declaration in any package counts, if it was compiled before the module:
- `lib4/M4.pm` has `main::helper / 1; print "op\n"; #/`. `perl -Ilib4 -e 'sub helper {} use M4;'` prints nothing, which is the term. `use M4; sub helper {}` prints `op`.
- With a third file, `use M5; use N5;` gives the term for `M5::x / 1` in N5, and `use N5;` alone prints `op`.

Whether row C differs depends on reading "from its position (§5.5)" across files. That ambiguity is row C's, not the subject's. Better wording: "a point inside a module, decided with exactly the declarations any file compiled before it, in any package". The wording can go to the ledger. My round-1 P1 example is the source of the narrow form.

## The rest of revision 2

- **The "Was:" quotes.** All 8 match accepted M1a word for word: `grep -cF` returns 1 for each, run on §1 item 3, the heading, the row C cell, the three bullets, the §4.2 bullet 4 fragments and §8's third bullet.
- **§3 list items 1–3** hold against perl 5.42.0:
  - Item 1: f3 shows a discarded `sub bar;` and `BEGIN { *baz = … }` never apply. f1/f2 show a discarded `use v5.36` never turns `indirect` off.
  - Item 2: f4 fails `perl -c` with "Can't locate NoSuchModXYZ.pm" only when the term reading is kept.
  - Item 3: a circular `use`, as for P1.
- **Row C cell, Now.** It is consistent with M1a's anti-goal "A branch point decided other than by the declaration in force at its position" and with §5.5. It conflicts only with §3's overclaim (P-N3).
- **Bullet 4, Now, and §8, Now.** Nothing in my lens.
- **Unchanged paragraphs.** §2 and §4 read correctly on their own terms. The sentence about the spike's 264 points is accurate (P3 stands as residual).

## Ledger

I read every row.

- **Promoted:** L6. It is blocking against revision 2's new §3 sentence and is held by me as part of P-N3.
- **A3:** it is also cited in P-N3, but A holds A3.
- **Not promoted:** D2–D7, A4–A9, L2–L5, L7 and L8 are implementation or wording, and correctly sit with the issues or the ledger.
- **My own rows stay residual:** P2 (the check-time `&` refusal, consistent with "Now" saying "segmentation" in substance), P3 and P4.

## Findings summary

| id | class | section | status |
|---|---|---|---|
| P1 | blocking | §3 | released |
| P-N1 | blocking | §5 bullet 1 Now | new |
| P-N2 | blocking | §5 bullet 2 Now | new |
| P-N3 | blocking | §3 ¶1 (promotes L6) | new |
| P-N4 | residual | §3 item 4 | new |
| P2, P3, P4 | residual | — | unchanged |
