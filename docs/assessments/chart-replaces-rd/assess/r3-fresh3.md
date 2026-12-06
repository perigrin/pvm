# Round 3 — fresh reader 3 (prefix G)

**Recommendation: accept.** Revision assessed: `8de75f68` (revision 3).

I read the subject and the rulings cold, checked the code, then read rounds 1 and 2. The direction is right on all three axes. All six round-2 blocking rows are settled by the repair. I found no remaining false statement and I promote nothing. Seven residual rows are new; two of them (G1, G2) are holes in the goal rows and belong on the "close before refinement" list beside D2, F5 and A12.

Blocking: 0. Residual (new): 7 (G1–G7). Promoted: none.

## The three axes, read cold

**1. Codebase: aligned.** Checked at `8de75f68` and true:

| Claim | Evidence |
|---|---|
| `oracle-exact` 8,524 / 8,345, `oracle-wrong` 0, RD WRONG 4 (§2) | Re-measured: `go run ./internal/chart/cmd/ratchet oracle`. chart exact 815 + 2153 + 5556 = 8,524, wrong 0. rd exact 809 + 2139 + 5397 = 8,345, wrong 3 (T1, `storable.t`) + 1 (perl.git, `hash-clear-placeholders.t`) = 4. This answers K11's first point: the 4 reproduces |
| `readings-total` 232,577, 100 statements above 2^10, `tdt-mismatch` 0 | `internal/chart/testdata/ratchet/baseline.txt` |
| The ratchet hands the chart RD's scope | `internal/chart/cmd/ratchet/oracle.go`, `defaultSubjects` |
| 36 differences: 5 + 27 + 2 + 1 + 1 (§6) | `grammar/testdata/core-shape-differences.txt` |
| 28 node kinds; `forest.Tree` is `Sym, Rule, From, To, Kids` | `internal/parse/parse.go` `Kind`; `forest/forest.go` |
| `readDeclaration`, `resolver.read`, `moduleFacts`, `perlyPrecedence`, `LevelDifferences`, `LevelsAccountedFor`, the four named tests, `BenchmarkRepairTyping` | `grep` at the revision; each exists where cited |
| `isa :infix(ISA) :equiv(<)` | `internal/parse/declarations/CORE.tpm` |
| perly.y has no conflicts under bison 3.8.2 | `bison -o /dev/null /opt/corpora/perl5/perly.y`: no conflict lines |
| `any $_, @l` is a syntax error; `0 < $o isa F` refused, `$o isa F == 1` accepted | perl 5.42.0, run here |
| README "Not built", "Linear lattices only", "What it leaves", "Scope-decided words", "Status: waypoint 2" | `internal/chart/README.md`, each passage says what the subject says |

**2. Architecture: aligned with every ruling; the supersessions are still unstated.** Each 2026-12-06 ruling is quoted exactly and followed. A2's table stands: the header says "Follows" a governing design whose rule 9, §11 and §13 measure the subject reverses or relaxes. Each reversal is covered by a ruling, so the direction survives. The governing design is still only on `origin/docs/chart-parser-v2-design` (K12).

**3. Direction: right.** perigrin's words order the move, the tree (B), the speed trade, `CORE.tpm` as source and the `.tpm` parser. RD stays until the last milestone. The goal rows still have holes (D2, D3, and G1 and G2 below), none of which changes course.

## Round 2's blocking rows

| Row | Settled? | Evidence |
|---|---|---|
| K13 = A11 = F1 | **Yes** | `grep -cv '^\s*\(#\|$\)'`: `tdt/lexer-rooted.txt` 122, `tdt/overrides.txt` 48. The text cites the files, not the README. |
| F2 | **Yes** | `lex.Map` reads `use` and `no` for features (`featuresAfter`, recorded in `Stream.Features`), and `stashes.note` reads `use`, `no` and `require` for package names. Nothing in `internal/chart` resolves an import or loads a module. M1's row matches. |
| D3c | **Yes** | `internal/psc/latency_bench_test.go` holds eight benchmarks and no gate. "They report and do not gate" is true. The clause "G3 is their gate" is loose: see G2. |
| D4 | **Yes** | G1 and G4 are dated and "the switch" is gone. Two leftovers are wording, not contradiction: see G3. |
| F3 | **Yes** | Governing design §10: "a long-lived ratio above **3×**". README "Status: waypoint 2": "perigrin's ruling that day that no speed ceiling stops it". 5× is marked "my call". |
| F4 | **Yes** | The sentence now says hand ports checked against perl's sources. `ledger-gaps 0` is in the baseline, the referee and the `-DT` keys are in the README's ratchet contract. "RD has no such check" is true of a check against perl's sources; RD is checked against perl's behaviour by the same oracle. |

## Residual rows from rounds 1 and 2

I promote none. Against the blocking test each is an omission, a sizing matter or an unmarked call, and none shows a false statement or a wrong direction.

- **D2, F5, A12, A13: close before refinement**, as their raisers asked. G2 adds a measurement to D2. G7 adds a missing stop to F5.
- **K6 supported.** I measured `edit5k.pl` on a quiet machine (load 0.08), median of 31: chart 46.8 ms, RD 27.6 ms. "~42 ms already meets the p50" has 3 ms of margin, on a valid buffer, with an empty scope, before recovery and before one reading is chosen.
- **F9 supported.** §4.2 states a limit on "perl's parse is among the readings" and §8 restates the ruling without it. Mark the limit "(my call)" and repeat it in §8.
- **A2, A3, D3b stand.** G3's 50 and 100 ms are the last unmarked numbers in §3.

## New findings

### G1 — RESIDUAL (close in the decision) — §2, §3 G4/G5: process start-up is in no row

**Evidence.** Measured in a fresh process at `8de75f68`:

| Step | Time |
|---|---|
| `grammar.Generate(g, ref)` | 5.04 s |
| First `forest.Parse` of `my $x = 1;` (derives precedence once per tables value) | 1.81 s |
| Second `forest.Parse` of the same | 44 µs |
| First `parse.Parse` of the same (RD) | 18 ms |

`grammar.Generate` is the only route to tables outside tests (`cmd/ratchet/main.go`, `cmd/ratchet/oracle.go`). The committed tables under `grammar/testdata/tables` are text for the drift check, not a loadable form. The `speed-ratio-*` keys time "a fresh recognizer per file over tables already derived" (README, ratchet contract), and §2's chalk row is one process over 236 files.

**Grounds.** A one-shot `psc check file.pl` would go from tens of milliseconds to about 7 s with G1 to G6 all green. That is "something that matters gets worse" with no row to catch it. No later milestone owns §3, which is the argument round 2 accepted for D4.

**Remedy.** Add a start-up row to §2. Add to G4 or G5 a stated figure for one-shot `psc check` wall time, or say it may regress. Say in M1 that the tables and the derived precedence ship precomputed.

### G2 — RESIDUAL (close in the decision, with D2 and D3) — §3 G3: the rationale does not match what the row gates

**Evidence.** `go test ./internal/psc -run '^$' -bench Latency -benchtime 30x`, RD, this machine:

| Benchmark | p50 | p99 |
|---|---|---|
| `BenchmarkLatencyParse` | 34.7 ms | 45.6 ms |
| `BenchmarkLatencyLower` | 48.0 ms | 60.9 ms |
| `BenchmarkLatencyAnalyze` | 35.0 ms | 40.1 ms |
| `BenchmarkLatencyEdit` (the whole keystroke, as `didChange` delivers it) | 102.8 ms | 142.9 ms |

**Grounds.** §3 justifies G3 by "~100 ms is roughly where typing starts to lag". The keystroke is already at that figure today, and the parse is a third of it. G3 lets the parse alone take 50 ms at p50 and 100 ms at p99, with `lower` and `infer` ungated. So G3 can be green while the keystroke passes 150 ms at p50. The D3c repair's "G3 is their gate" also overreaches: G3 gates the subject of one of the eight benchmarks.

**Remedy.** Gate the `BenchmarkLatencyEdit` interval against RD's recorded figure by a stated factor, or say in perigrin's words that the keystroke may regress. Mark 50 and 100 ms "(my call)". Reword to "G3 gates the parse; the others report".

### G3 — RESIDUAL — §3, §7: leftovers of the D4 repair

- §3 says every row holds "at the end of M6"; §7's anti-goal is "RD deleted before G1 to G5 hold". G2, G3 and G5 name no point, so read literally they are judged after the deletion the anti-goal says they must precede. Say "before RD is deleted in M6, and still at its end".
- G5's "analysis results are unchanged" is a comparison with RD, not a figure, so "RD-relative figures are fixed at the milestone that retires the comparison" does not cover it. This is D6 again: say the `lower.File` differential survives M5.
- G4 after M5 compares the chart's time with a frozen RD time. The ratchet's speed keys are ratios taken in one run because absolute times move with the machine and its load (README, speed protocol). Leave the form to M5's decision by name, or freeze the ratio and alarm on the chart's own previous figure.

### G4 — RESIDUAL — §3 G5, §9: `psc parse` and the lossless tree are in no row

`psc parse` displays `internal/parse`'s CST by default (`internal/psc/parse_command.go`). Under B its output changes wholesale, and "analysis results are unchanged" does not cover it. RD's tree holds every byte (`Trivia` nodes; `TestParsedFilesRoundTrip`); `forest.Tree` holds token indexes, with trivia on the `Stream`. perigrin's "it fills in the CST with the missing data" needs somewhere to put that data, and `forest.Tree` has no slot. Name these in §9, and say in G5 what `psc parse --tree cst` shows after M1.

### G5 — RESIDUAL — §3 G1: `no-answer` is in no row

From the oracle run above: chart no-answer 0 + 13 + 18 = 31, RD 4 + 9 + 8 = 21. The chart is behind RD on T1 and perl.git by that measure, with RD's scope. G1 names `oracle-exact` and `oracle-wrong` only. Either name `no-answer` as "no worse", or say exact is the measure. `TestOracleWrongZero` also holds chart ≥ RD per corpus, which is stricter than G1's sum; say which binds once the scope changes source in M1.

### G6 — RESIDUAL (trivial)

- §2 cites `cmd/ratchet/oracle.go`; the file is `internal/chart/cmd/ratchet/oracle.go`.
- §4.2 says 1.18 terminals per token; the baseline reads `terminals-per-token 1.189`.

### G7 — RESIDUAL (with F5 and A13) — §4.2, §5 M2: no stop if the three rules do not reach one reading

The marked default is defined for names no declaration decides. 60% of the width is positional, and §4.2's table says those sites are decided by lexer rules "applied using what the parser expected at that position, read from the chart's own state". toke.c's `PL_expect` is one value the lexer sets; an Earley set holds several states. Whether the set is enough is not shown, and M2's first issue only "sizes the rest". §4.3 reopens interleaving only for M3. Say that a positional site neither the grammar nor a ported rule decides is marked under the third rule and counted apart, and that a count above a stated figure in M2's first issue is a stop to perigrin that reopens §4.3.

## Method and what I did not check

- Read the subject and rulings at `8de75f68`, the governing design and the first-attempt design from `origin/docs/chart-parser-v2-design`, and the README passages cited.
- Ran, one at a time, on a quiet machine with `T1_CORPUS` set: the oracle grading; the `psc` latency benchmarks at 30 iterations; and one scratch test in a throwaway worktree at `8de75f68` (removed) timing `grammar.Generate`, `forest.Parse` and `parse.Parse`.
- **Not checked:** `make test` and the full ratchet were not run. The chalk rows, the 636,371-token width split and the Repair figures were not re-measured (one `BenchmarkRepairTyping` iteration is not a reading). The sync test's buildability was not tried; K9 and A9 carry what I would say. perl 5.44.0 behaviour was not run; the `isa` and `any` checks used 5.42.0. All timings are one machine, one session.
