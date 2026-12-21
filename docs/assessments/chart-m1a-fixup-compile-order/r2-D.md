# Round 2, participant D (direction): M1a §4.2 row C amendment

**Recommendation:** modify. D1 is released. Revision 2's own replacement text adds two blocking defects, D-N1 and D-N2. Each is a one-line fix, and both have the same cause as D1: accepted M1a text that now contradicts the amendment.

**Read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at revision 2, commit dc7dee82 (blob fceb423f), on branch `docs/assess-m1a-fixup`. I read the subject first. I compared it against `docs/plans/2026-12-06-chart-m1a-declarations-design.md` as it stands on that branch, and against `internal/chart/README.md` and git history. I read the diff last.

## D1 (blocking, round 1): released

**What else the fix had to change.** My bar was: name each replaced sentence and give its replacement, so that the accepted text read with the amendment does not contradict it. To meet that, every M1a sentence that says either "decide after loading" or "keep both" had to be found, not only the ones in §4.2. I grepped M1a for `fix-up|branch|rejoin|marked|after every|both readings|both segment` and found:
- **Already replaced:** §1 item 3 (line 19), the heading (60), row C (68), bullets 1, 2 and 4 (77, 78, 80), and §8 bullet 3 (150).
- **Not affected:** lines 72–74 (the spike's measurements), 79 (the branching is the chart's own), 109 (infix words go "through the §4.2 branch and fix-up", which is still true), 115 (§5.5), and the anti-goal at 133. That anti-goal forbids a point "decided silently where no declaration can be known". The new bullet 2 puts a gap diagnostic at the `use`, so such a point is not silent, and there is no contradiction.
- **Missed:** §8 bullet 4 (line 151); see D-N2.

**Scored against the bar.** The Amends line now names every text that changes, and §5 gives each replacement. I checked each "Was:" quote against M1a word for word: §1 item 3, the heading, the row C cell, bullet 1's tail, bullet 2's second sentence, bullet 4, and §8 bullet 3 all match exactly, with `…` and `(…)` marking only elisions. The bar is met, so D1 is released. I may be inclined to find my own bar met. The two defects I found are new claims, not D1 left unfixed, so I raise them under new ids rather than keep D1 open.

## New findings

**D-N1 — blocking. §5, "What follows" bullet 4, Now: "…read one linear token stream (…), and still do: each reads the decided path."**
This sentence makes two claims that are false today.
- *"(…)" keeps the accepted citation,* which is "`TestForestLinearLatticesOnly`; README, 'Linear lattices only'". Neither exists any more. `git log -S TestForestLinearLatticesOnly -- internal` shows the test removed in 21bf13c0 ("chart: teach forest.Build and Narrow a branching lattice"). The README has no "Linear lattices only" section. It now says the stages work "on linear lattices and on branching ones" (README line 1084), and it has a "Branch points" section (line 1419).
- *"and still do"* states continuity. In fact bebf taught these stages a branching lattice, and they read one today through `parseBranches`. They go back to one linear stream only when issue (d) retires that parse.

Doc-first allows the end state to be described before it is built. It does not allow a false history or a dead citation. Issue (d) cites §4.2 to delete `parseBranches`.
*Consequence if it ships:* the accepted decision cites a test and a README section that cannot be found, and says something about today that the code contradicts.
*Fix:* "…read one linear token stream: the decided path. The README changes first." Drop the "(…)" and "still".

**D-N2 — blocking. §8 bullet 4 (M1a line 151) is not in the Amends line or in §5.**
That bullet reads: "The order of issues, provided … the forest stages accept a branching stream before the lexer emits one." Under the new row C and bullet 4, the forest stages never accept a branching stream. The fix-up takes the decided path from the lattice first. Read literally, the proviso now asks for a capability the amendment retires. It contradicts the new bullet 4 in the same document, which is exactly the class D1 was about.
*Consequence if it ships:* a builder who reads §8 is told to make the forest accept a branching stream. That is the code (d) deletes.
*Fix:* add §8 bullet 4 to the Amends line and to §5. Either change the proviso to "the fix-up decides a point before the lexer emits one on `Parse`'s path", or mark the proviso as met under M1a's issues and as no longer applying.

**D-N3 — residual (A's to weigh, under A1). M1a's "Amended by" header (line 9) still summarises revision 1.**
It reads "§4.2 row C's mechanism…". The amendment now also changes §1 item 3 and §8. The header is a pointer and §5 is the authority, so I class it as residual. If A judges the pointer to be part of A1's bar, it should be promoted.

## §3's new list, checked on perl 5.42.0

- **Item 1, compile-time code on a discarded branch.** `sub foo; foo / 1; BEGIN { push @INC, "x" } 1 / 2;` gives "syntax error … near "/ 1; BEGIN { push @INC…"". Perl never compiled the BEGIN. The same holds with `use NoSuchMod` in that position: a syntax error, and no "Can't locate". This confirms item 1.
- **Item 2, a `use` only on the kept reading.** `foo / 1; use NoSuchMod; 1 / 2;` with `foo` undeclared gives "Can't locate NoSuchMod.pm … BEGIN failed". Perl compiles the `use` that the plain lex hides inside a pattern. This confirms item 2.
- **Items 3 and 4** (points inside modules) belong to P's lens. I did not re-probe them.
- **Unchanged-paragraph check, a heredoc.** `print <<"E", foo / 1; #/;` with `@{[ BEGIN { *main::foo = sub {7} } ]}` in the body: perl reads `('foo' / 1)`, so the BEGIN in the body did not decide the earlier word. Byte order agrees with perl here. I found no case that falsifies §3's new sentence "decides each point at that moment of perl's compile order". L6 stays residual.

## Unchanged paragraphs, re-read on their own terms

- **§2 bullet 2** still says "Before it handles a statement that ends past a branch point". §3 now says "code compiled before it", which narrows my D3. §2 is still loader mechanics, and it would be wrong if "statement" meant the top-level statement. D3 stays residual and goes to (c).
- **§3 "the consumer API never exposed them"** is unchanged. D7 stays residual.
- **§4** says the reasons C was chosen over A are unchanged; A7 questions this. See below.

## The ledger's residuals

I read every row. I promote none.
- **A7** (M1a's reason for C over A no longer separates them in outcome) is the closest call. Once a fact that cannot be known is taken as absent, row C's outcome at such a point equals row A's. But the consumer-API decision made that change, not this amendment. And C still differs from A in architecture: the lexer is not given new state, RD is untouched, and there is one port of the lookup. §4 is therefore not false, so A7 stays residual.
- **A3** (the no-forest known gap) is a limit that row C and this mechanism share, not a difference between them. It is correctly left out of §3's list, so it stays residual.
- **A4 and P3:** §3's spike sentence is true as worded, so both stay residual.
- **L6:** see the heredoc probe above; it stays residual.

I demote none of my own. D2–D7 stand as filed, with D3 narrowed as described above.

## Findings, round 2

| id | class | section | status |
|---|---|---|---|
| D1 | blocking | Amends, §4.2 | released |
| D-N1 | blocking | §5, bullet 4 Now | open |
| D-N2 | blocking | Amends, §5 (M1a §8 bullet 4) | open |
| D-N3 | residual | M1a header line 9 | open, offered to A |
| D2–D7 | residual | as round 1 | open (D3 narrowed) |
