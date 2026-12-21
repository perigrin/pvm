# Round 3, participant F: M1a §4.2 row C amendment, revision 3

**Recommendation:** modify. I release F1, F2 and F3. Revision 3's new §8 fourth-bullet "Now:" contradicts §2, so I raise one new blocking finding, F-N1. Its fix is one line.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `8cd4bd97`, blob `287e27dc`, in `/home/user/pvm/.claude/worktrees/asm`. I read the M1a design at the same commit; its Amended-by line is the one revision 3 changed. I read the subject first and the diff (`assess-fixup-r3.diff`) last. The diff changes nothing I had not already found in the live file.

## My round-2 findings

A note on bias: I am scoring fixes against bars I set myself, so I may lean toward finding them met. To offset that, for each finding I first say what else the fix had to reach, and I re-derive from code before scoring.

**F1, the gap diagnostic's place. Released.**
- *What else the fix had to reach:* the bullet's two examples, so the import case and the BEGIN case each get a true source. The anti-goal "decided silently where no declaration can be known" (M1a §6) must still hold. Every kind of gap the loader emits has to sit at its source, not only `Unread` and `Skipped`.
- *Check:* the "Now:" reads "sits at its source: the `use`, or the `BEGIN` block".
  - BEGIN writes become `Skipped` at the block's end (`begin.go:143`). L's probe also shows `Unread{Module:"BEGIN", Pos:75}` for one.
  - Resolve's open-package gaps, the remaining kind, are placed at `scope.Loaded.Opened` (`resolve.go:525`). That is "the end of the file's statement that led to the first load of a module from its .tpm" (`load.go`, `Result.Opened`), which is again the `use`.
  - Nothing is silent, so the anti-goal holds.
- *Left over:* issue 01a29987-b553 still says "at its source, the `use`" (R2, residual, for the issue).

**F2, bullet 4 and §8's fourth bullet. Released for what I raised. Its fix introduced F-N1.**
- *What else the fix had to reach:* the dead citations, "still do", and §8's fourth bullet. The fix also had to add that bullet to the Amends line and to M1a's Amended-by line.
- *Check:*
  - Bullet 4 now reads "read one linear token stream: the decided path. The README changes first". The citations and "still do" are gone.
  - §8's fourth bullet appears in the Amends line and in §5.
  - M1a's line 9 names "§8's third and fourth bullets".
- *Result:* the defect I raised is gone. The replacement text for §8's fourth bullet is a new claim, and it fails (F-N1).

**F3, "the consumer API never exposed them". Released.**
- *What else the fix had to reach:* the argument in §3 that parsing every branch bought nothing, which has to rest on a claim that is true.
- *Check:* the new sentence says "no consumer did before: `forest.Parse` never turned branching on, and nothing outside `internal/chart` may import `forest`". Both halves are true:
  - I checked every version of `forest.go` since `6426439a`, which added the option. In none does `Parse` pass `Branching: true`.
  - No non-test code outside `forest`, `lex` and `lexer` sets `Branching`.
  - `TestNoConsumerImportsChartInternals` (`internal/chart/cst/api_test.go`) enforces the import rule, and it fails on a scratch tree, so the rule is checked rather than only stated.

## New findings

**F-N1, blocking. §5's §8 fourth bullet, "Now:", contradicts §2.**
The new text reads "…and the fix-up decides each point before any forest stage reads the stream." It contradicts the mechanism in three places:
- §2 says "The fix-up applies resolve's lookup and the features in force". Bullet 4's "Now:" lists resolve among the forest stages ("`forest.build`, `forest.Narrow`, resolve, `ChartRefusal` and the readings count").
- `lookup` reads a forest of the path it is deciding on. The binding ruling "A decision with no forest" says so: "On a path with no derivation … resolve's `lookup` has no forest to read package statements from, so a decision there reads every word as package main". Issue 01a29987-b553 builds that resolver "over the current path … given the current path's forest and stream".
- The point is therefore decided *after* `forest.build` and resolve have read the stream up to it: the current path, decided before the point and plain after it. The text says the opposite.

*Consequence:* the text is false when read literally. An implementer who follows it cannot call `lookup` before deciding, yet the mechanism and the ruled known gap both assume a forest exists before the decision.

*Fix:* the bullet is about the order of issues ("The order of issues, provided …"), so state an order of issues rather than a run-time order. For example: "…tables before the scope swap, and the fix-up before `forest.Parse` decides by default." That is the (b) → (c) → (d) order the chain already has.

## Revision 3's other new text, checked

**"Was:" quotes.**
- Bullet 1's quote now gives the whole bullet, and it matches line 77 word for word.
- §8 fourth bullet's quote matches the end of line 151 word for word.
- The other six quotes are unchanged from revision 2, which I checked in round 2. They still match.

**Bullet 1, "Now:". True and consistent.**
- Kegler's case is the umbrella's defining example of compile-time code that rewrites the symbol table, decided by `rand()` (umbrella `2026-12-06-chart-replaces-rd-design.md:113`). So it does belong under bullet 2's "cannot be known".
- "Lifts the umbrella §4.2's stated limit for those sites" is narrower than before, and correct. Where the deciding declaration is known, perl's reading is kept.
- The lattice still holds perl's reading at every point, so the anti-goal "Perl's reading missing from the token stream" holds.

**Bullet 4, "Now:". Residual only.**
"read one linear token stream: the decided path" holds for `forest.Parse`. During loading, resolve also reads a current path that is not yet fully decided. That is F4's point (residual, below), and I do not hold it as blocking apart from F-N1.

**§8 third bullet, "Now:".** Fine.

**§3's three exceptions.**
- **A fact that cannot be known.** True, and it matches bullet 2.
- **A heredoc body.** It is true that perl parses an interpolated heredoc body when it reaches the `<<` marker, before the rest of the marker line. L reports there is no branch point inside such a body today. The parenthetical "row C has the same limit" holds. I did not probe this further; it is P's lens.
- **No-forest gap.** "The file's plain path has no forest" matches the ruling's example, "on the plain path". The ruling speaks of any path with no derivation, so this is slightly narrow, but it is not false. Residual at most, and I do not raise it.

**"Gives perl's branch wherever the loader has read what perl compiled before the point."** True. It no longer overclaims.

## Unchanged paragraphs, re-read

- §2, §4 and the rulings block hold as they are, apart from F-N1's tension with §2.
- §3's four differences: I confirmed two of them on perl 5.42.0 in round 2 (scratchpad `f2probe/`). Nothing changed them.
- The 264-point sentence still matches `bed5-cmp.tsv`.

## Residual rows

I read every row and promote none. The two I looked at hardest:
- **A7** (the reason C was chosen over A no longer separates them in outcome). C's lattice still holds perl's reading where A's token stream can lack it, and the anti-goal on line 134 is stated about the token stream. The rows still differ on that axis, so A7 stays residual.
- **P-N4** (the fourth difference is narrower than perl). The list is introduced as "the differences known". An example narrower than the general rule is not a false claim, so P-N4 stays residual.

My own residual F4 ("only the decided path is parsed" in row C's "Now:") stays residual. It describes the result, and F-N1 carries the part that matters. I hold F4 as residual and do not demote it further.

## Probes

- `grep -n "Gap{" -B12 internal/chart/forest/resolve.go`: `gap()` places `Gap{Pos: r.scope.Loaded.Opened}`.
- `git log --format=%h 6426439a~1..HEAD -- internal/chart/forest/forest.go`, then for each commit `git show $c:…forest.go | grep -A3 '^func Parse('`: no version of `Parse` passes `Branching: true`.
- `grep -rn Branching --include=*.go internal`, leaving out tests, `forest`, `lex` and `lexer`: no hits.
- `sed -n 55,90p internal/chart/cst/api_test.go`: `TestNoConsumerImportsChartInternals`.
- `grep -n "A decision with no forest" docs/assessments/chart-precedence-v2/rulings.md`: line 467.
