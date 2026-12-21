# Round 4, participant G

**Recommendation:** accept. I release G1. I raise no new blocking finding, and I promote no residual.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `373d30ea`, blob `b845be1f` (revision 4). I read it whole before the diff (`assess-fixup-r4.diff`). M1a is `docs/plans/2026-12-06-chart-m1a-declarations-design.md` at the same commit. Its "Amended by" line is unchanged since revision 3 and still names the eight texts §5 replaces.

## G1: released

**What a fix had to change, worked out before I read the revision.**
- **§8's fourth bullet.** It is an order of issues, so its last clause had to state an order the issues (a) to (d) can meet. "No forest stage before the fix-up" is not one.
- **Row C's last clause.** It had to admit that a path is parsed before the decision, and re-parsed after it.
- **Wording that could carry the same false claim.** I checked §2 bullet 4 ("parses the one decided path") and "What follows" bullet 4 ("read one linear token stream: the decided path").

**Scored against my bar:**
- **Row C's "Now:".** It now says "…reading the parse of the path decided so far, and the path is re-parsed when a decision changes it: one branch is kept per point." That agrees with §2 bullets 2 and 3, and with issue (b)'s shape ("start from the plain path … given the current path's forest and stream … re-parse the decided path only when a decision changes it"). The plain path is the path decided so far before any decision, so nothing claims it goes unparsed.
- **§8's fourth bullet, "Now:".** It now says "…and the fix-up lands before `forest.Parse` decides each point by default." That is an order of issues. The split ruling puts (b) before (d), and the chain does too: (b) "the fix-up in forest, behind an opt-in option", (d) "Parse decides by default". Both are recorded in rulings.md's "Splitting bed5".
- **§2 bullet 4 and "What follows" bullet 4.** Both describe the result: the one path that is kept, which the stages read. Neither claims that no other path was parsed on the way, so they needed no change.

I wrote the bar, so I may be biased toward finding it met. To check against that, I read the new row C from the code's side. `load/begin.go` `buildAs` parses the whole plain stream first (lines 80–94). Under the new row C that first parse is "the parse of the path decided so far", so the text no longer contradicts that code.

## The rewritten texts

**"Was:" quotes.** Every one is still word for word against M1a lines 19, 60, 68, 77, 78, 80, 150 and 151. Revision 4 changed no "Was:" text.

**Row C, "Now:".** True, as above. It describes the loader, and §2 bullet 4 covers `forest.Parse` without the loader, so the two do not conflict.

**Bullet 1, "Now:".**
- "Perl's parse is among the readings the lexer emits" is about the lattice. §2 bullet 1 holds that, and §4.2 bullet 5 holds it unchanged.
- "wherever the loader has read what perl compiled before the point" is the same condition as §3's.
- I tested it against §3's three exceptions:
  - A fact that cannot be known is a fact the loader has not read.
  - The heredoc case is code the loader reaches only after the point's byte.
  - In the no-forest case, the loader reads no statements at all. L7 says such a file "loads nothing", so the package statement was never read.

  So all three fall outside bullet 1's condition, and bullet 1 does not contradict §3.
- Kegler's case is a symbol-table rewrite in `BEGIN`. The umbrella's §4.2 (line 113) lists it under "what no declaration can decide", so sending it to bullet 2 is right.

A-N6 is A's finding. I'm reporting only what I found.

**Bullet 2, "Now:".** `2026-12-14-chart-compile-time-state-amendment.md` exists, is accepted, and places gaps in its §3.3:
- one per unknown write in the analysed file, at the write;
- one per module, at the analysed file's `use`;
- for open packages, at the statement that led to the load, or at the read for start-up packages.

"Where … places it" defers to that text instead of restating it, so it cannot drift from it. A-N1 is A's to release.

**§8 bullet 4, "Now:".** True, as above. Dropping the old "forest stages accept a branching stream before the lexer emits one" loses no constraint. After (d), nothing parses a branching stream, and (a)'s lexer mode stays opt-in.

## Unchanged paragraphs, re-read on their own

- **§2:** consistent with the new row C.
- **§3's module differences:** still true on perl 5.42.0. I re-ran my round-3 probes, `scratchpad/g3/m1.pl` and `m2.pl` (importer's declaration) and `lib/A.pm` with `lib/B2.pm` (circular `use`).
- **§3's heredoc exception:** true (`g3/h1.pl`).
- **"264":** true against `bed5-cmp.tsv` (275 rows, 11 that perl does not reach, 0 that differ).
- **§4:** row A's recorded reason ("perl's parse can be missing wherever a declaration is unknowable") still separates A from C. Under A the lexer drops perl's reading. Under C the lattice keeps it even where the fix-up decides the other way. A7 is right that the difference in outcome is smaller now. The claim is still true, so A7 stays residual.

## Ledger residuals

I read every row. I promote none:
- **D3 and G3 (a nested BEGIN before the point):** §2's "up to that byte" covers the case. Whether the trigger fires at statement or byte granularity is a question for (c).
- **P-N4:** §3 says "The differences known are", and a list of known differences that is narrower than perl's is not false.
- **L-N5:** predates the amendment, and §3's heredoc exception already admits the limit.
- **A7:** see §4 above.
- **F4:** answered by the new row C. It is F's to close.
- **G2, G4:** mine. I keep both residual. G2 is settled by "Build it as if Unread brings nothing", and G4 is wording.

## New findings

None.
