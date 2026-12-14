<!-- ABOUTME: Minute of the crochet:assess session on the chart's consumer API and the route to retiring RD. -->
<!-- ABOUTME: Covers rounds 1 to 12 and revisions c1bdd2d9 to d261df6d, ending in a fixed point at round 12: outcome, rulings, the orchestrator's calls, rounds and the residual list. -->

## Assessment: The chart's consumer API, and the route to retiring RD

**Recommendation: accept**, at revision `d261df6d`. This is the fixed point of round 12: all ten participants (A, C, P, F, G, H, I, J, K, L) accept, and none holds a blocking finding. The decision is accepted.

- **Subject:** `docs/plans/2026-12-13-chart-consumer-api-design.md`, branch `docs/chart-consumer-api`, perigrin/pvm#772
- **Ledger:** `chart-consumer-api/ledger.md`, rounds 1 to 12
- **Brief, evidence and every participant's report, by round:** `chart-consumer-api/` (`brief.md`, `evidence-multi-reading-sites.md`, `r<round>-<participant>.md`)
- **Rulings:** `docs/assessments/chart-precedence-v2/rulings.md`, 2026-12-13 entries from "The chart's consumer API" onward (on branch `docs/rulings-assess-r7`)

How the fixed point was reached on `d261df6d`: in round 11, A, F, G, H, I, J and K accepted, each having read `git diff e3dd4f0a 7034dc0d`; C accepted having read to `d261df6d`. `d261df6d` answered P27 / L3 (the `@INC` order; P27 was only the order) and the residual R-P28 / F27 / G11-R1 / K-R11 / L-R8 (the indirect qualifier). P and L read it in round 12, released P27 and L3 and accepted. At minute confirmation, A, C, F, G, H, I, J and K each read `d261df6d` and confirmed that their accept stands there.

## Participants

| Participant | Role | Rounds | Final recommendation |
|---|---|---|---|
| A | architecture | 1–11 | accept (round 11; stands on `d261df6d`) |
| C | codebase | 1–11 | accept (round 11, read to `d261df6d`) |
| P | perl semantics | 1–12 | accept (round 12) |
| F | fresh | 2–11 | accept (round 11; stands on `d261df6d`) |
| G | fresh | 3–11 | accept (round 11; stands on `d261df6d`) |
| H | fresh | 4–11 | accept (round 11; stands on `d261df6d`) |
| I | fresh | 5–11 | accept (round 11; stands on `d261df6d`) |
| J | fresh | 6–11 | accept (round 11; stands on `d261df6d`) |
| K | fresh | 7–11 | accept (round 11; stands on `d261df6d`) |
| L | fresh | 8–12 | accept (round 12) |

Only P and L sat round 12. The other eight end at round 11; each read `d261df6d` when confirming this minute and confirmed that their accept stands there.

**Model.** Every participant ran on `opus`, not `fable`, which the skill names for assessment participants. perigrin said "let's lower our fable usage" (as reported by the orchestrator; the ledger records it as asking to "lower our fable usage"). This is not in `rulings.md`.

**Authorship.** The orchestrating session wrote the design and every repair, and did not sit. This minute was drafted by a separate agent, which judged nothing.

## The bound

The bound of 8 rounds was reached at round 8 without a fixed point (K accepted; nine recommended modify). perigrin authorised a confirmation round past the bound with "Yes" before round 9, and a second with "Yes" before round 10 (ledger; these answers are not in `rulings.md`). Rounds 11 and 12 continued the same confirmation under that authorisation; that they fall under it is the orchestrator's reading, and the ledger records the fixed point as reached "with perigrin's authorisation for each extra round".

## Rounds

| Round | Read | Recommendations | Blocking raised or promoted | Answered by | Commit(s) |
|---|---|---|---|---|---|
| 1 | `c1bdd2d9` | 3 × modify | A1/C2/P1 export scoping; A2 M1a option A returns; A3 supersedes list; A4 "the rest stand"; A6/C3 G1 floor below chart; A7/P2 anti-goal vs §5.2; A8/P3 nothing grades `infer`'s pick; C1 editor path; C4 false claims; P4 compile order | Repairs | `4e6aca8f` |
| 2 | `4e6aca8f` | 4 × modify | A2 narrowed (lexer mid-lex); A14/A10 anti-goal; P9 promoted (ties); A15/P12 gate vs "Type errors too"; F1 grading `infer`'s pick sat under C, with no milestone delivering it (G1a was created as the answer); P8/F2 "small residue"; P11 lexical exports; P13 unreadable module; N1 | Repairs; perigrin: "Keep, report the misses", strict barewords, CST | `43449354` |
| 3 | `43449354` | 5 × modify | A2/N5/P16/G2 §9 lexer bullet; A17/F7/N4/P11 `use v5.39`; F5 promoted (rule per reading); G1 CST reading count | One sentence each | `42329567` |
| 4 | `42329567` | 4 accept, 2 modify | R6/F8/N6/G4/P18 promoted (two-way "maybe", `isa`/`class`); H1 refusal codes perl refuses | Repairs; H1's last clause is the orchestrator's call | `0b36e0d1`, `e6e5db29` |
| 5 | `e6e5db29` | 6 accept, 1 modify | I1 (promotes G5): G5 forbids accepted golden changes | G5 widened | `3b5ec2f2` |
| 6 | `3b5ec2f2` | 7 accept, 1 modify | N12: G5 would rewrite perl-recorded goldens | Known-miss route | `52a18bb4` |
| 7 | `52a18bb4` | 7 accept, 2 modify | J9 tests read goldens unfiltered; K1 per node or per fact | Known-miss list governs all readers; perigrin: "Neither seems correct" … | `ca1d59e8`, `779af97f` |
| 8 (bound) | `779af97f` (L: `c0089005`) | 1 accept, 9 modify | A18/G8-1/I2/H2/J10/F17/N13/P20 K1 not carried through; L1 sub-ness of qualified names | Repairs, then perigrin: "Build it as if Unread brings nothing"; loader tags every sub | `08042ed3`, `c0089005`, `d92f7d76`, `8eaac0ee`, `ac3e083b` |
| 9 | diff `779af97f..ac3e083b` | 5 accept, 5 modify | A19/H3/P23 "absent" vs G1; L2 absent export refuses `croak`; J11 G5 vs new `use` diagnostic | perigrin: "Detect more"; "What does Perl do?" | `f739ed3f`, `e3dd4f0a` |
| 10 | diff `ac3e083b..e3dd4f0a` | 5 accept, 5 modify | F24/H4/I3/J12 "perl's own `@INC`"; P25 undeclared word | perigrin: ".tpm locates", "Invocation's @INC" | `7034dc0d` |
| 11 | diff `e3dd4f0a..7034dc0d` (C to `d261df6d`) | 8 accept, 2 modify | P27/L3 `@INC` order | Orchestrator's fix, perl's order | `d261df6d` |
| 12 | `d261df6d` (P and L) | **P, L accept; all ten accept** | none | none | none |

## Rulings made during the assessment

Quoted verbatim from `rulings.md`. Rulings made in the design session before assessment (from "The chart's consumer API" to "Features an imported module turns on") are quoted in the design and not repeated here.

| Round | Ruling (perigrin's words) | What it answered |
|---|---|---|
| 2 | "Keep, report the misses" | A15/P12: "Type errors too" at its measured size (2,275 sites in 163 of 224 chalk files). Gave G1a: `infer`'s wrong picks reported, not gated. |
| 2 | "No, report it (Recommended)" | P10: whether a strict-subs "Bareword not allowed" error rules a reading out. |
| 2 | "Yes, it's our best reading" | A9, N3: whether a CST built from `infer`'s choices satisfies the 2026-11-28 ruling. |
| 7 | "Neither seems correct", then "We just discussed how we aren't guessing we need to parse the use line and detect the facts it brings" | K1: whether `infer` chooses per node or per unknown fact. |
| 8 | "We aren't guessing we are building the SPPF based on our best understanding of the code"; "Build it as if Unread brings nothing"; "We can't "keep both" since one reading is nonexistent" | A18 group: how sites resting on an undetected fact are built; a module the loader cannot read. |
| 9 | "Detect more" | A19/H3/P23: building as if absent drops perl's reading against G1's `oracle-wrong` 0. |
| 9 | "What does Perl do? My guess it assumes it's got the default prototype", then "That's the answer to all of these questions … "what does Perl do?"" | L2: whether an undetected export is a sub of unknown prototype or absent. |
| 10 | "Yes, .tpm locates (Recommended)" | F24/H4/I3/J12: whether a `.tpm` locates a module whose `.pm` cannot be found. |
| 10 | "Invocation's @INC (Recommended)" | F24/H4/I3/J12: which `@INC` the loader searches. |

Also perigrin's, not in `rulings.md`: "Yes" twice, authorising rounds 9 and 10 past the bound (ledger); and the model instruction above.

## The orchestrator's own calls

None of these is perigrin's; each is labelled as the orchestrator's in the design or ledger.

- **Strict-subs errors are reported, not used to rule out.** In H1's answer (`e6e5db29`), where every reading is contradicted by a declared prototype the error is reported "as strict subs is". That wording was the orchestrator's, following "No, report it (Recommended)"; H held in round 5 that it applies existing rulings and needs no new one.
- **"Build it as if Unread brings nothing" extended** to the loader's other undetectable cases: an `import` it cannot tag, a run-time argument, a string `eval`, a call through a variable, a source filter (`8eaac0ee`).
- **`@INC` in perl's order** when applying "Invocation's @INC" (`d261df6d`): in-file additions first, most recent first, then `psc`'s roots, then perl's default. The ruling as offered listed `psc`'s roots first.
- Also recorded in the ledger as the orchestrator's: the wording that an undetectable fact is a diagnostic at the `use` (round 7), and the calls in the design's §8.

## Residuals

None is blocking. The decision is not edited for them. Full text is in the ledger and the raiser's report.

**To perigrin** (each after a measurement at A's start, or only if a condition holds):

| Ids | Residual | Goes to |
|---|---|---|
| R2 / H-R2 / J-R3 | `oracle-exact` may fall below the 8,524 floor at marked sites and where two-way "maybe" widens; refinement cannot re-base an exit row. | Measure at A's start; perigrin if it falls |
| K-R10 / G10-R2 / J-R17 / F26 / L-R7 | A missing module or export gap refuses the whole file until B; count the affected psc testdata, mdtest, chalk and T1 inputs. | A's start; perigrin if large |
| R-P21 / L-R3 | Facts from `BEGIN { require; import }`, `no Module`, `require` and `do FILE`; L-R3 adds globs assigned in `BEGIN`. | A's refinement, or perigrin |
| R-P29 / G11-R2 / L-R9 / R11-b / J-R20 / K-R12 (second half) | The file's directory and project `lib` are `psc`'s roots, not perl's (K-R12: the file's directory is `psc`'s addition); define "project"; an `@INC` hook is a loader gap. | A's refinement; perigrin if he meant otherwise |

**To A's start** (measurements):

| Ids | Residual |
|---|---|
| I-R7 / H-R10 / N14 / F20 | §5.2's 2,275-site cost of "type errors too" is overstated; re-measure. |
| H-R15 / J-R19 | Count `use lib` arguments the loader cannot compute in chalk and T1; measure chalk from its root. |
| J-R14 / H-R14 | F14's cost under the absent frame; count chalk and T1 sites that change reading because untaggable imports are taken as absent. |
| F23 | Tagging every sub of every loaded module adds to G7's 100 ms start-up budget. |
| C7 | A is a rewrite of about 9.5k lines; `infer` has 137 type-switch cases on `lower`'s types (A's sizing). |

**To A's refinement:**

| Ids | Residual |
|---|---|
| A5 | Dispose of the 12 chart-perly-w4-followups issues; `01a2612a` overlaps §5.2a. |
| A13 | G5's re-judging of RD's recorded skips is dropped. |
| C5 / J-R4 | Declared facts must reach `infer` from the loader (`nil` index in production); `ProjectIndex`'s replacement is larger than stated. |
| C6 | `forest.Parse` returns no byte offsets. |
| C8 | `TestPSCCheckLibBaseline` and `psc parse --tree lowered` after `lower` is deleted. |
| C9 | Tagging a module with its own `import` is new loader work. |
| C10 / H-R3 / J-R2 | `subname ::= BAREWORD \| PRIVATEREF` should settle in `resolve`; "survivors agree" should cover symbol-table effects. |
| C11 | Identity must survive an edit for `Reanalyze`. |
| C12 / H-R5 | Tests skipped between A and B: incremental, didChange, `TestCheckCommandOnBrokenFile`, `TestTypeDiagnosticsGatedOnParseErrors`. |
| P5 | Hints via transitive `import`, module bodies, `BEGIN { X->import }`, `export_lexically`. |
| P6 | A small evaluator for `experimental.pm` and `use if`. |
| P7 | Lexer does not track `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator`, `utf8`. |
| R1 / N2 / F6 / F12 / R5 / R7 / K-R3 / R9 / H-R11 / F20 / J-R8 / N8 | Wording: stale caching clause; header PR pointers and #773; RD-era §8 wording; §8's reason for two types; "barely reduce"; §1/§3 on what `infer` decides; `${^WARNING_BITS}`; G1's gloss. |
| R3 | Name `bed5` as standing. |
| R4 | §5.1's "incremental reparse reuses a CST" is stale. |
| R-P15 | "Before the site" should count files compiled earlier into the same package. |
| F3 | G3 gated at B, incremental reparse after C. |
| N7 | Ending a lexical export at its block; `TestResolveLexicalImportEndLimit` pins the opposite. |
| N9 | The loader differential is not a new RD comparison. |
| F10 / P17 / J-R7 / K-R1 | Strict-subs report after an unreadable import may be false; "maybe strict"; strict vars and refs. |
| F11 / G6 | G1a grading where survivors agree and at G8 nodes. |
| F13 | Cursor inside an unsettled G8 node. |
| H-R1 | Damage step over a forest takes the union over readings. |
| H-R4 / P-H-R4 | A hint call in only some readings is "maybe", on or off. |
| H-R6 | Probe `missing_operand`, `ambiguous_sigil`. |
| H-R7 | Every input RD refused where perl refuses still gets a diagnostic after A. |
| N10 | Representation of "maybe off"; audit `FeaturesAt` readers (`hashScopes`). |
| N11 | `class` "both readings" is a stash note; `++1` is an lvalue check. |
| I-R1 / J-R1 | Constants and `()`-prototype calls keep BAREWORD; no false strict-subs error. |
| I-R2 | Apply declared facts before type errors. |
| I-R3 | Indirect-object extras (138 chalk sites) as G8 noise. |
| I-R4 | SPPF no-allocation and flat-children claims. |
| J-R5 | Typed signatures come from the `.tpm` reader. |
| J-R6 | Only Error-severity diagnostics rule a reading out. |
| K-R2 | Two-way "maybe" raises chart-accepted-perl-refused; measure at A's start. |
| R8 | A lowered fixture that gains a G8 diagnostic. |
| R12a / H-R8 / I-R5 / J-R9 / G7-R1 | Home, format and two-way check for the known-miss list. |
| R12b / H-R9 / I-R6 / G7-R2 | Repoint the golden directory and test when `lower` goes; settle 227 vs 229. |
| P19 / F15 / J-R10 / F16 | Known-miss entries record the node, the rule, the reading kept and perl's. |
| J-R11 | The ratchet comment says `matching.txt` only grows. |
| N16 / J-R13 | Settling sub-ness in `resolve` is new work row A should name. |
| F18 | `TestInferencePrecision`'s perl floor has no known-miss route. |
| R11 / N19 | Name the perl and modules environment; wire each corpus's `@INC` into the ratchet (`corpusRoots`). |
| J-R16 | Severity and noise of the loader-gap diagnostic (about 119 of 300 privlib files in J's sample). |
| R-P24 | Record every sub a module defines transitively, literal glob assignments included, applied from the `use` onward. |
| I-R10 | Hints set inside a `BEGIN` block are new loader work; size it. |
| L-R10 | ".tpm locates" is a ruled exception to "what does perl do?"; not a miss. |
| R11-a / R11-c | `psc` has no `-I` flag or project-lib root today; project `lib` before `PERL5LIB`. |
| I-R11 | With no perl, `strict` and `warnings` have no `.tpm`. |
| L-R11 | `no lib`, `shift @INC`, `push @INC`. |

**To C's decision:** A12, M6's obligations (the lexer's hand-kept tables, `parse-calls-m6.txt`).

**Closed, answered or moot:**

- A9, N3, P10: perigrin's round-2 rulings.
- A10, A11, R2 (first), R-P14, F4, F9, G3, G5, G5-oracle, C13, J-R18: answered by repairs or measurement.
- R10 (A, released round 11): the undeclared-name wording.
- F21: "Detect more" (G1 holds). G9-R1, J-R15, K-R8, L-R5, N17: answered with A19 / H3 / P23 by "Detect more" and the stop to perigrin.
- I-R9, L-R6: answered by, or overtaken by, "What does Perl do?". N18: the list-operator default in L2's answer.
- F22 (`BEGIN` maybes) and L-R2 (G5 clause): answered at `e3dd4f0a`.
- F25 (undeclared word): answered at `7034dc0d`.
- G10-R1, K-R9, R-P26: which `@INC`, answered at `7034dc0d`; the order at `d261df6d`. K-R12's order half: `d261df6d`. R-P28 / F27 / G11-R1 / K-R11 / L-R8: the indirect qualifier at `d261df6d`.
- F14: moot after `ac3e083b`; the reframed cost is J-R14's alone.
- K-R4..K-R7, G8-R1, G8-R2, I-R8, H-R12, H-R13, J-R12, F19, N15, R-P22, L-R1: moot after `8eaac0ee` ("Build it as if Unread brings nothing").
- R-P21's "subs defined into other packages": released in round 9 via L1.
- L-R4: noted.

## Outcome

**Accepted**, at the fixed point of round 12, revision `d261df6d`, past the bound of 8 with perigrin's authorisation. Refinement records the acceptance and carries the residuals above.
