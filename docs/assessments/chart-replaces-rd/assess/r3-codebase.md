# Round 3 — codebase participant (K)

**Recommendation: accept.** Subject: `docs/plans/2026-12-06-chart-replaces-rd-design.md` at `8de75f68` (revision 3).

I have no blocking findings. Every round-2 blocking row is settled, the repair introduced no false claim about the code that I could find, and I promote nothing. My ten residual rows stand and go to refinement.

Checked read-only with `git show 8de75f68:<path>`; no tests or timings were run this round.

## Round 2's blocking rows

| Row | Settled? | Evidence at `8de75f68` |
|---|---|---|
| K13 = A11 = F1 | **Yes** | `testdata/tdt/lexer-rooted.txt` has 122 entries and `overrides.txt` has 48 (non-comment, non-blank lines). The text now cites the files, not the README. |
| F2 | **Yes** | `internal/chart/lex/lex.go` reads `use`/`no` for features (`featuresAfter`, called where the word is `use` or `no`) and for package names (the `stashes` pass, `prev == "use"`). It resolves no import and loads no module; `forest.Scope`'s doc still says "the forest never loads a module". §2 and M1 now say exactly that. |
| D3c | **Yes** | `internal/psc/latency_bench_test.go` only calls `b.ReportMetric`. G5 now says the benchmarks report and G3 gates. |
| D4 | **Yes, from the code's side** | The keys the rows are dated against exist: `oracle-exact-rd` and `speed-ratio-*` in `testdata/ratchet/baseline.txt`. Whether the dating reads well is the direction participant's to confirm. |
| F3 | **Yes** | README "Status: waypoint 2" (lines 46–50) says what the text now says: stopped by spec §10's speed kill, resumed 2026-11-15 under perigrin's ruling "that no speed ceiling stops it". The 3× figure is in the governing design, which is not in this tree (K12), so I could not check the number itself. |
| F4 | **Yes** | The three checks named exist: `ledger-gaps` (ratchet key, 0 in the baseline), the perly.y referee behind `precedence-disagree`, and the `-DT` alignment behind `tdt-aligned`/`tdt-mismatch`. "RD has no such check" is true in the sense meant: RD has no ledger against perl's sources. It is graded against perl's verdicts (`oracle-exact-rd`), which the sentence does not deny. |

## The two rows marked "close before refinement" (F5, A12)

I do not promote either. Neither is a false claim, and the code shows the direction survives them. Two facts for whoever closes them:

- **Which lexer.** A13 and F5 are right: segmentation is fixed in `internal/lexer`, which RD shares, and `internal/chart/lex` is `Map` over `lexer.Tokenize`. The file's own declarations already reach it from inside: `lexer.go` sets `declaredNiladic` from its own `constSubs` while lexing. Nothing outside the lexer feeds it a declaration today, for RD or for the chart, apart from `TokenizeBarewords(src, coreBarewordOperators())`, which RD passes up front.
- **The circle has a way out that is not interleaving.** `internal/lexer` already has `Checkpoints` and `Resume(src, cp)` (`checkpoint.go`), which Repair's token cache uses to re-lex from a point. So "lex, read the `use` at token level as `featuresAfter` does, load, resume lexing with the new declarations" needs no parser state and does not reopen §4.3. That makes F5's first option concrete. It is implementation, so it belongs in §9 or M1's first issue, as A12 and F5 ask.

## My residual rows

Unchanged by the repair; none promoted.

| Row | Status |
|---|---|
| K4 | Withdrawn in round 2. |
| K5 | Stands. §2's typing row still shows Repair without saying `IncrementalRepair` is off in shipped `psc`. |
| K6 | Stands. "~42 ms already meets the p50" against my 50–52 ms on a shared machine. |
| K7 | Stands. 2.75 against the committed 3.4309. |
| K8 | Stands. What `lower`, `infer`, `psc` and the chart itself read from `parse`; D2 covers the editor half. |
| K9 | Stands. `CORE.tpm` carries RFC classes, not perly.y terminals, and no file tests yet. |
| K10 | Stands. "236 files" of 244 under `lib/` and `script/`. |
| K11 | Stands. "RD WRONG 4" and the token-width split have no committed source. |
| K12 | Stands. The governing design is cited but is not in the tree. |
| K14 | Stands. M1's size; F6 and F7 sharpen it and I agree with both. |
| K15 | Stands, and is the same question as A12 and F5. The note above answers part of it. |

## Other participants' rows

F7 is correct on the code: RD builds its operator tables through typed mode (`internal/parse/operators.go`, `facts.operators` and `facts.relations`), and `internal/chart/grammar`, `lex` and `forest` import `internal/parse`, so rewiring RD onto a chart-engine `.tpm` parser in M1 would be an import cycle until those uses move. F8's count of statement forms in the shipped `.tpm` files I did not re-count.

## Not checked

No test or timing was rerun. The 3× ceiling in governing design §10 was not read, since that file is on another branch. D4's wording was checked only for whether the keys it names exist.
