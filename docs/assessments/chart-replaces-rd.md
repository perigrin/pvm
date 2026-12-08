<!-- ABOUTME: Minute of the crochet:assess session on moving psc from the recursive-descent parser to the chart, then retiring RD. -->
<!-- ABOUTME: Covers rounds 1 to 4 and revisions 3395df69 to 0664278b, ending in a fixed point at round 4: outcome, blocking findings and repairs, rulings, and the residual list for refinement. -->

## Assessment: The chart replaces recursive descent

**Recommendation: accept**, at revision `0664278b`. This is the fixed point of round 4: all six participants recommended accept, and no blocking finding was held or raised.

- **Subject:** `docs/plans/2026-12-06-chart-replaces-rd-design.md`
- **Briefs and every participant's report, by round:** `chart-replaces-rd/assess/`
- **Revision 1** was `3395df69`. The branch was later rebased onto pu to take in perigrin/pvm#720; the same text is at `a79b4fce`, the parent of `e3e9cd8a`.

## The three axes, as the participants found them

1. **Codebase.** The chart side was described accurately from round 1. The RD side was under-described: the `.tpm` reader and the module loader are RD's parser, not parts beside it, and the chart's accuracy figure was measured with RD supplying its scope (codebase K2, K3; direction D1). Those and the false counts were repaired. At round 4 every code claim the participants checked held (fresh4's table; codebase, rounds 3–4).
2. **Architecture.** No conflict with a decision in force or a ruling. Every ruling the design quotes matches `rulings.md` word for word (architecture, round 1, all 14 checked). Rule 2 and V2's item stop are untouched. The design reverses or relaxes clauses of the governing design without naming them. Each is covered by a 2026-12-06 ruling, so this is residual (A2).
3. **Direction.** The right move. RD refuses a chalk file perl accepts, from a hand-kept case; the chart reads it from the grammar. RD runs until the last milestone. After the D4 repair every goal row can be judged at a stated point, and after the D2 repair the editor's incremental analysis has a milestone (direction, round 4).

## Participants

All six ran on `fable`, the model assess calls for.

| Participant | Prefix | Rounds | Final recommendation |
|---|---|---|---|
| codebase | K | 1–4 | accept |
| architecture | A | 1–4 | accept |
| direction (ran `paad:pushback`'s lenses inline; the skill is interactive) | D | 1–4 | accept |
| fresh2 | F | 2–4 | accept |
| fresh3 | G | 3–4 | accept |
| fresh4 | H | 4 | accept |

No participant authored the subject. The orchestrating session wrote the design, through dialogue with perigrin, and drafted every repair. This minute was drafted by a separate agent, which judged nothing.

## Rounds

| Round | Revision | Recommendations | Blocking raised or promoted | Repair |
|---|---|---|---|---|
| 1 | `3395df69` | 3 × modify | K1: §6's counts were 37 and 28. K2: the accuracy figure used RD's scope. K3 = D1: nothing parses `.tpm` once RD is gone. A1: §4.2 "every remaining reading comes from token width" is false | perigrin ruled on `.tpm` (below). `e3e9cd8a` |
| 2 | `e3e9cd8a` | 4 × modify | K13 = A11 = F1: 51 override tokens, not 48. F2: the chart does read `use`. F3: the earlier ceiling was 3×, not 5×. F4: the grammar is a hand port, not regenerated. Direction promoted D3c (the latency suite has nothing to pass) and D4 (the goal rows cannot hold at once) | `8de75f68` |
| 3 | `8de75f68` | 4 accept, 1 modify | Direction promoted D2, narrowed: "G3 is their gate" is false of six of eight benchmarks, and the analysis port had no milestone | `0664278b` |
| 4 | `0664278b` | **6 × accept** | none | none |

Each repair answered recorded blocking findings only.

## Blocking ledger

| Id | Raiser | Round | Section | Consequence | Evidence | Status | Answered at |
|---|---|---|---|---|---|---|---|
| K1 | codebase | 1 | §6 | False count | `core-shape-differences.txt`: 36 entries, 27 file tests | settled | `e3e9cd8a` |
| K2 | codebase | 1 | §1, §2, G1 | Accuracy claim true only of chart plus RD; G1 unmeetable as written | `cmd/ratchet/oracle.go`: `forest.Scope{Imports: parse.Imports(rd), …}` | settled | `e3e9cd8a` |
| K3 = D1 | codebase, direction | 1 | §5 M1, G6, §9 | "Retire RD" false without a `.tpm` reader | `readDeclaration` is `newParser(src, res, true)`; `.tpm` is typed Perl perly.y cannot derive | settled, by perigrin's ruling | `e3e9cd8a` |
| A1 | architecture | 1 | §4.2 | The decidability argument rested on a false claim | `internal/lexer` fixes segmentation before the chart; README "Linear lattices only", "What it leaves"; `tdt-mismatch` has exclusions | settled | `e3e9cd8a` |
| K13 = A11 = F1 | codebase, architecture, fresh2 | 2 | §4.2 | False count, carried from A1's report | `overrides.txt`: 51 lines, 3 comments, 48 entries | settled | `8de75f68` |
| F2 | fresh2 | 2 | §2, M1 | False claim; misstated M1's work | `lex.Map` reads `use` and `no` (`featuresAfter`, `Stream.Features`) | settled | `8de75f68` |
| F3 | fresh2 | 2 | §3 | False claim used to justify G4's 5× | governing design §10: 3×; README "Status: waypoint 2" | settled | `8de75f68` |
| F4 | fresh2 | 2 | §1 | Overstated the maintainability half of the reason | `perlyRules` is a hand port, 63 rules `fitted:` | settled | `8de75f68` |
| D3c | direction (promoted) | 2 | §3 G5 | Exit names a pass with nothing to pass | `latency_bench_test.go` only reports; `EditBudget` gates absent | settled | `8de75f68` |
| D4 | direction (promoted) | 2 | §3 | Goal rows unsatisfiable once RD is deleted | G1 and G4 compare with RD; G6 deletes it | settled | `8de75f68` |
| D2 (narrowed) | direction (promoted) | 3 | §3 G5, §5 M6 | False sentence; goal required unowned work | Six of eight benchmarks time lowering, analysis and damage on `*parse.Node` | settled | `0664278b` |

## Rulings made during the session

One, recorded at the end of `docs/assessments/chart-precedence-v2/rulings.md`, 2026-12-06 section. Asked to choose between extending the chart grammar, keeping a `.tpm`-only reader cut from RD, and changing `.tpm`'s syntax (K3 = D1), perigrin answered:

- "Make a new parser based on the existing chart parser to parse the tpm files"

## Residuals for refinement

None of these is blocking. Each is answered in a milestone's own decision, in refinement or in chain-review. The decision is not edited for them. The full text of each is in its participant's report.

**Settle before refinement decomposes**, as the participants marked them:

- **F5, A12, A13, K15 — which lexer, and how declarations reach it.** Segmentation is fixed in `internal/lexer`, which RD shares; `internal/chart/lex` only classes tokens. A declaration must reach a lexer that runs before the parse. Fresh2 asks for a sentence in §9, and that failure there reopens §4.3. Codebase names a route that does not: `lexer.Resume` from a checkpoint (round 3).
- **D2 remainder, G2 — the edit-to-analysis interval has no figure.** The whole keystroke is 102.8 ms p50 on RD today (fresh3, round 3). G3 bounds only the parse. perigrin's call, at M6's decision.
- **D6 — M5 before M6.** M5 retires the RD comparisons before M6 moves the editor path and its analysis. F13 and G8 say the D2 repair sharpens it.
- **G1 — process start-up.** `grammar.Generate` takes 5.04 s and the first parse 1.81 s, against 18 ms for RD. No row catches a one-shot `psc check` getting slower. Fresh4 supports closing it first.
- **G2, D3b, A3 — G3's 50 and 100 ms are unmarked author's figures.** They replace spec §6.10.1's 10 ms p99 without naming it.
- **A2 — supersessions unstated.** Architecture: refinement cannot state a supersession.
- **K12 — the governing design is not in the tree.** `2026-10-30-chart-parser-v2-design.md` is only on `origin/docs/chart-parser-v2-design`. Codebase and fresh4 could not read it.

**Goal rows and their measures:**

- **D3 a, d, e:** §2's typing row reads as if Repair ships; G3 names no machine or command; the pending `IncrementalRepair` flip is not said to be dropped.
- **K5:** `IncrementalRepair` is off in shipped `psc`. Codebase, round 4: the tree-diff incremental analysis does ship.
- **K6:** "~42 ms already meets the p50". Codebase measured 50–52 ms, fresh3 46.8 ms.
- **K7:** 2.75 against the committed 3.4309.
- **K10:** "236 files" of 244. Fresh2 parsed the 8 others; all accepted.
- **K11:** the token-width split has no committed source. Fresh3 reproduced "RD WRONG 4".
- **D14, F11, G3:** where RD's recorded figure and time live; a frozen absolute time drifts with the machine.
- **G5:** `no-answer` is in no row: chart 31, RD 21.
- **D5:** chalk is not a pinned corpus.
- **D10:** G2 rests on one typing sequence.
- **H1:** `BenchmarkLatencyDamage` cannot run on the chart unless optional M4 is built.
- **D15, F13, G8, H3:** M6's "Moves" column lists G6 only.

**M1's scope and order:**

- **D7, D11, K14:** M1 bundles six deliverables.
- **F6, D13:** the loader lands before one reading (M2) and recovery (M3).
- **F7, D12:** two `.tpm` readers or an import cycle; no differential against `readDeclaration` over the 55 files.
- **F8:** the `.tpm` dialect's extent narrows RFC 0001; perigrin's to confirm.
- **D8:** no stall rule; two lowerings from M1 to M6.
- **D9:** per-keystroke scope with nothing cached; G6's reach over the chart's own imports of `internal/parse`.
- **K8:** what `lower`, `infer`, `psc` and the chart read from `parse`. Round 4 adds that the tree diff needs a stable reading choice.
- **K9:** `CORE.tpm` carries RFC classes, not perly.y terminals, and no file tests.
- **G4:** `psc parse` and the lossless tree are in no row.

**Wording and scope:**

- **A4:** M2's narrowing before recognition is implementation in the decision.
- **A5:** two `.tpm` rulings are not quoted.
- **A6:** precedence levels come from `CORE.tpm` alone, at generation time.
- **A7:** what happens to collapsed statements.
- **A8 = K12 (second half):** positional declarations against "File-wide for now".
- **A9:** where grammar-kept precedence lines meet `CORE.tpm` levels.
- **A10:** the "assumed" bucket has no pass condition; §4.3 cites the wrong rule.
- **F9:** the lexer-fixed limit narrows a ruling unmarked; §8 omits it.
- **F10:** a pointer to D3 and A3.
- **F12:** RD is checked against perl's behaviour, not unchecked.
- **G6:** a path and 1.18 against 1.189.
- **G7:** no stop if positional sites do not reach one reading.
- **H2:** the header says the decision builds what §7 declines.

**Released:** K1, K2, K3 = D1, A1, K13 = A11 = F1, F2, F3, F4, D3c, D4 and D2's blocking part. K4 was withdrawn after the rebase. A3's G4 half and F10's G5 half were answered by repairs.

## What no participant re-measured

- `make test` and the full ratchet: run by nobody.
- At revision 4: no test, timing or ratchet, by any participant.
- §2's chalk rows, the 636,371-token width split, the Repair figures and perl 5.44.0 behaviour: taken from the subject. Codebase reproduced the chalk refusal and the 2× ratio on three files in round 1; fresh3 ran the oracle and the latency benchmarks in round 3.
- The CORE.tpm sync test's buildability: tried by nobody.
- Every timing quoted above is one machine and one session.

## Outcome

**Accepted**, at the fixed point of round 4, revision `0664278b`. Refinement records the acceptance and carries the residuals above.
