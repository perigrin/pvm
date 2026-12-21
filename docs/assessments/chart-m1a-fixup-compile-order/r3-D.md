# Round 3, participant D (direction): M1a §4.2 row C amendment

**Recommendation:** modify. D-N1 and D-N2 are released. Revision 3's new §8 bullet 4 makes a claim that is false and that contradicts the amendment's own §2 and §3 (D-N4, blocking). I also promote F4, because it has the same root.

**Read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at revision 3, commit 8cd4bd97 (blob 287e27dc), on branch `docs/assess-m1a-fixup`. I compared it with M1a as it stands at that commit. I read the subject first and the diff last.

## D-N1 (blocking, round 2): released

**What else the fix had to change.** The fix had to do three things: drop the elided citation, drop "still", and keep the README-first instruction that the accepted bullet carried.

**Scored.** The Was text, "…read one linear token stream today (…). M1a teaches them a branching one; the README changes first.", matches M1a line 80 word for word. The Now text, "…read one linear token stream: the decided path. The README changes first.", names no removed test, claims no continuity, and keeps README-first. Doc-first allows it to describe the end state that (d) builds. My bar is met. One residual sharpening falls under D-N4: resolve, inside the fix-up, reads the *current* path before the decision is complete.

## D-N2 (blocking, round 2): released, with a new defect raised as D-N4

**What else the fix had to change.** §8 bullet 4 had to be added to the Amends line, to §5, and to M1a's Amended-by line. The proviso also had to stay what it is, an order of issues, and not turn into a claim about runtime.

**Scored.**
- The Amends line now lists "§8's third and fourth bullets", and M1a line 9 does too.
- The Was text, "…tables before the scope swap, and the forest stages accept a branching stream before the lexer emits one.", matches M1a line 151 word for word.
- The proviso no longer asks for branching-stream forest stages.

My bar for D-N2, that the bullet is amended and no longer asks for what (d) deletes, is met, so I release it. The replacement text is a new claim, and it fails on its own terms. That is D-N4 below. I may be inclined to find my own bar met. That is why I score the new text separately rather than fold it into D-N2.

## New findings

**D-N4 — blocking. §5's new text for §8 bullet 4 says "the fix-up decides each point before any forest stage reads the stream". That is false, and it contradicts §2 and §3. I promote F4 into this finding.**
- **§2 says** "The fix-up applies resolve's lookup". Resolve is one of the forest stages that M1a bullet 4 names ("`forest.build`, `forest.Narrow`, resolve, `ChartRefusal`…").
- **Issue (b) says the same.** Its loop builds "a resolver over the current path, as `newResolver` does", "given the current path's forest". The forest is built from the plain path, and from each partly decided path, before the later points on it are decided.
- **§3 depends on it too.** Its third exception is "the file's plain path has no forest, the ruled known gap". That gap exists only because a forest stage reads the plain path before the fix-up decides.

So the amendment says, in one place, that no forest stage reads the stream before the fix-up decides, and relies, in two others, on forest stages doing exactly that. F4's point, that "only the decided path is parsed" in row C's Now overstates because the plain path is parsed first, has the same root. Read with D-N4, it is a contradiction rather than a sharper sentence, so I promote it. F raised it, but under this round's rules I now hold it.

*Consequence if it ships:* §8 is the builder's brief. A builder who follows it literally cannot call resolve's lookup from the fix-up. That is the "one port" the issues require (b553: "it calls the function resolve uses").

*Fix:* §8 is about the order of issues, so state an order: "…and the fix-up lands before `forest.Parse` decides by default". Row C's Now could say "the forest a consumer receives is parsed from the decided path". How the fix-up reads a partial path belongs to (b) and (c), not to the decision.

## §3's three new exceptions, checked on perl 5.42.0

- **The heredoc exception holds, and my round-2 probe was wrong.** I tested with `@{[ BEGIN {…} ]}`, which perl does not compile as a BEGIN block. With `do { BEGIN {…} 1 }`:
  ```
  $ cat d5.pl
  print <<"E", do { BEGIN { print STDERR "marker-line\n" } 1 };
  @{[ do { BEGIN { print STDERR "body\n" } 1 } ]}
  E
  $ perl -c d5.pl
  body
  marker-line
  ```
  The body is compiled before the rest of its marker line. And `print <<"E", foo / 1; #/;` with `@{[ do { BEGIN { *main::foo = sub { 7 } } 1 } ]}` in the body deparses as `foo(/ 1; #/)`. The declaration from the body decides a point that sits *earlier* in the file. Byte order would read `('foo' / 1)`. So the exception is real, and "row C has the same limit" holds, because §5.5 positions are byte offsets. I withdraw what I said in round 2, that byte order agrees with perl at heredocs. A-N4, P-N3 and L6 were right.
- **"taken as absent"** agrees with §5 bullet 2's Now and with the ruling "Build it as if Unread brings nothing".
- **The no-forest gap** cites "Known gap, test + issue (Recommended)" correctly. It is the root of D-N4.

## The other rewritten replacement texts

- **§5 bullet 1.** The Was text matches M1a line 77 exactly. The Now text no longer claims Kegler's case gets perl's reading. It hands unknowable sites to bullet 2, so there is no contradiction.
- **§5 bullet 2.** The Now text, "the loader's gap diagnostic sits at its source: the `use`, or the `BEGIN` block", agrees with A-N1's finding that a BEGIN's gap sits at the BEGIN. The M1a anti-goal "decided silently where no declaration can be known" (line 133) still holds, because a diagnostic exists.
- **§3, consumers.** "`forest.Parse` never turned branching on" is true: `forest.go:175` passes `Options{}`, and no non-test file sets `Branching: true` except `forest.go`'s own call into `lex`. "Nothing outside `internal/chart` may import `forest`" is true (`TestNoConsumerImportsChartInternals`). This answers my D7 and F3, so I release D7.

## Unchanged paragraphs

§2 still carries loader mechanics ("Before it handles a statement that ends past a branch point"). D3 stays residual, for (c). §4 is unchanged, and A7 stays residual, for the reasons I gave in round 2.

## The ledger's residuals

I read every row, rows 59–100. Besides F4 (now part of D-N4), I promote none.
- **P-N4:** the fourth difference is narrower than perl. A list of "differences known" that names a narrower true case is not false, so it stays residual.
- **L-N3:** module scope is file-wide today. That is (c)'s to build, so it stays residual.

I demote nothing of my own except D7, which is released as answered. D2–D6 stand.

## Findings, round 3

| id | class | section | status |
|---|---|---|---|
| D-N1 | blocking | §5 bullet 4 | released |
| D-N2 | blocking | Amends, §5 (M1a §8 bullet 4) | released |
| D-N4 | blocking | §5 §8-bullet-4 Now; row C Now (F4 promoted) | open |
| D7 | residual | §3 | released (answered by revision 3) |
| D2–D6 | residual | as round 1 | open |
