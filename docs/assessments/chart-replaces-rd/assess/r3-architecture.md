# assess round 3 — architecture (prefix A)

**Recommendation: accept.** Revision assessed: `8de75f68` (revision 3).

I hold no blocking finding. All six round-2 blocking rows are settled, the repair introduced nothing false that I can find, and I promote nothing. My residuals A2–A10, A12 and A13 stand and go forward; three of them are better closed in the decision text than in refinement, and I say which below.

## Round 2's blocking rows

| Row | Settled? | Evidence at `8de75f68` |
|---|---|---|
| K13 = A11 = F1 | Yes | §4.2 now cites the two files with 122 and 48 entries. `grep -vc '^#\|^$'` on each file gives 122 and 48. The README is no longer cited for the counts. |
| F2 | Yes | §2 says what the chart reads of `use` (features, package names) and what it does not. That matches README "Scope-decided words" ("chart/lex's, which reads `use` statements") and "Resolve" (`Stream.FeaturesAt`). M1's row matches. |
| D3c | Yes | G5 says the benchmarks report and do not gate. |
| D4 | Yes | Each RD-relative row now names when it is judged. No conflict with a decision in force: the README's key rule ("no key is … retired" without perigrin) is M5's to answer, already in A2. |
| F3 | Yes | "5× is my call", and the citation is exact: README "Status: waypoint 2" reads "finished under perigrin's ruling that day that no speed ceiling stops it", dated 2026-11-15. This also closes A3 for G4. |
| F4 | Yes | §1 now agrees with governing rule 7 ("Fitted, not faithful") and with §4.2's own "ported from perly.y". The three checks it names exist in the README (`ledger-gaps`, the precedence referee, the tdt alignment). |

## Promotions

None. I weighed three against the blocking test.

- **A12 with F5 and K15** (how a declaration reaches a lexer that runs before the parse). The design says two true things and does not say how they meet. It is an omission, not a false claim, and a route exists in the code: a token-level `use` scan, as chart/lex already does for features. Not blocking.
- **A2** (supersessions unstated). Every reversal is covered by a 2026-12-06 ruling; the text only fails to name them. Not blocking.
- **F9** (the lexer-fixed limit narrows "Perl's parse present, no bound" without "(my call)"). It is F's row. From this lens it describes the chart as it already is (README "Resolve", Limits), so it is not a new conflict with the ruling.

## Residuals carried

All stand as written in rounds 1 and 2.

| Row | State | Where it should close |
|---|---|---|
| A2 | open | In the decision: a "Supersedes, bounded" paragraph (governing §11, rule 9, rule 12's scope clause, §13's 10 ms p99, the README's no-partial-forest and key rules), plus `internal/lexer` from A13. Refinement cannot state a supersession. |
| A3 | narrowed | G4 is now marked. G3's 50 and 100 ms, and three of §6's resolutions, are still unmarked. In the decision, with D3. |
| A12, A13 | open | In the decision or §9: name `internal/lexer`, and say which stage finds `use` for it. With F5 and K15. |
| A4, A5, A6, A7, A8, A9, A10 | open | Refinement, or each milestone's own decision. A8 is the same row as K12. |

## Not checked

`lex.Map` and `ledger-gaps` were confirmed from the README, not the code. No test was run this round. Other raisers' residual rows were read, not re-verified.
