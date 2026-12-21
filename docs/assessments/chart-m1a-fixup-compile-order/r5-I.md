# Round 5, participant I (fresh reader)

**Subject:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, revision 5 (commit `847c843b`, blob `b494d783`).

**Recommendation: accept.** No blocking finding. The direction follows the 2026-12-21 rulings, every "Was:" in §5 matches M1a at `64420d21` word for word, and each "Now:" is true of the tree or describes what issues (b) to (d) land.

**Disclosure.** A repository-wide `grep` for "264 points" printed one line of the minute (line 71, the round-4 summary). I had not read the minute or any earlier report before that. I did not open either, and I did not use that line.

## What I checked

1. **The "Was:" quotes against M1a at `64420d21`** (`git show 64420d21:docs/plans/2026-12-06-chart-m1a-declarations-design.md`). I checked all eight against lines 17, 58, 66, 75, 76, 78, 148 and 149. Each matches character for character, ellipses aside. That includes §1's row C quote, which, like M1a, has no closing full stop. The header's list of what changes (line 5) matches §5's entries. M1a's "Amended by" line at HEAD names the same sections.
2. **The rulings** (`rulings.md` lines 346, 417, 462 and 466–470). The quoted answers are verbatim. The paraphrase of "Retire it, amend §4.2" matches the option as offered: (d) deletes the code, and the amendment is a docs PR before (c), "the loader issue". The heredoc and no-forest limits in §3 match "Known gap, test + issue". The "taken as absent" rule in bullet 2 matches "Build it as if Unread brings nothing" (line 417, and `2026-12-13-chart-consumer-api-design.md` line 125). §8's new ordering, with the fix-up before `Parse` decides by default, matches the ruled order (b) before (d).
3. **Code claims.**
   - `forest.Parse` and `ParseWith` pass `Options{}`, and no non-test caller sets `Branching`. `parseBranches`, `resolveBranches` and `branchFacts` are reached only through `parseChart`, which runs only under `Branching`. So "`forest.Parse` never turned branching on" is true.
   - `TestNoConsumerImportsChartInternals` (`internal/chart/cst/api_test.go:63`) forbids `forest` imports outside `internal/chart`.
   - `session.imports` (`internal/chart/load/begin.go:1445`) resolves `use` and `BEGIN` "in compile order, each as it ends". That supports §2's "The loader already resolves `use` and `BEGIN` in compile order".
4. **Bullet 2's gap placement.** `2026-12-14-chart-compile-time-state-amendment.md` lines 135 and 137 put the gap at the write, or at the analysed file's `use`. That supports "sits at its source, where … places it". It also keeps the decision from being silent, as §6's anti-goal requires.
5. **§3's perl claims, probed on perl 5.42.0.** The probes are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/i5/`.
   - **Heredoc.** In `print <<E; sub foo($);` followed by a body line `@{[ foo / 2 ]}`, perl reads division: the body is compiled before the declaration that precedes it in the file. With `sub foo($);` on an earlier line, perl reads a pattern ("Search pattern not terminated"). Byte order is not compile order there, as §3 says.
   - **Circular `use`.** In `CA.pm` (`use CB; sub foo($)…`) and `CB.pm` (`use CA; … CA::foo / 2`), `use CA` first gives division in CB, because CA's `foo` is not yet declared. `use CB` first gives a pattern. So perl decides a point in a module before the outer module finishes compiling, as the third difference says.
   - **Cross-package declaration.** `sub M::foo($); use M;` and `BEGIN { *M::foo = sub($){1} } use M;` both make M's `foo / 2` a pattern. That is the fourth difference.
6. **The spike figure.** "264 points perl reaches" matches the ruling at line 466. "275 decisions" at line 467 is the census, of which 11 perl does not reach.

## Findings

**I1 (residual).** §3 says the spike matched perl "under today's loader". The spike was a re-load-until-stable loop on today's loader (ruling line 466), not the incremental loader this amendment adopts. The decisions should be the same, because both decide each point under what precedes it, but the figure is evidence about a different loop. Re-measuring under (c) belongs in that issue's criteria, not in the subject.

**I2 (residual).** §1 item 3's new text says the declarations pick "as the loader reaches each point in perl's compile order". This is unqualified, but the loader goes by byte order, which differs from compile order in a heredoc body. Bullet 1 qualifies the claim by pointing at §3, and the row C cell says "at its byte", so M1a as amended is consistent overall. Only the intent line reads more strongly than the mechanism. Old row C had the same gap.

**I3 (residual).** Bullet 4's new text drops the citation "(`TestForestLinearLatticesOnly`; README, "Linear lattices only")" along with "today". "The README changes first" then names no change. If the stages read only the decided path, the README's "Linear lattices only" may need no edit beyond its rationale. The builder should know which; the decision need not say.

**I4 (residual, for issue (c)).** §2 decides a point "before it handles a statement that ends past a branch point". A `use` nested inside a `BEGIN` block that also holds a later point is a statement inside one that ends past the point. Perl runs the inner `use` before compiling the point. This is correct only if the loader handles nested statements as each ends, which `session.imports`' doc comment suggests ("each as it ends"). I did not confirm this for nesting. (c) should carry a test for it.

## What I did not check

- Whether the second listed difference (a `use` seen only on a kept reading) holds. I did not build a probe for it.
- Whether issue (a)'s "fork inside non-plain readings" has landed. §2 describes the target either way.
- The spike's raw data (`bed5-cmp.tsv`). I relied on the ruling's figures.
- `make test`, corpus jobs and the ratchet, as instructed.
