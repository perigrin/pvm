# Assessment: M1a amendment, the `.tpm` grammar extends perly's

**Subject:** `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md`. Round 1 read revision 1 (`00aa91bf`); round 2 read revision 2 (`2a62246f`); round 3 read revision 3 (`13d1ed35`); round 4 read revision 4 (`51491d50`); round 5 read revision 5 (`5b632d4f`); round 6 read revision 6 (`597a270b`); round 7 read revision 7 (`6c3a694d`).

**Outcome: accept, at revision 7 (`6c3a694d`), the fixed point of round 7.** No blocking finding is held; round 7's fresh reader (P8) raised none; the resumed participants (P4, P7) promoted none. Every participant's last recommendation is accept.

**History.** Round 1: P1 and P2 **modify**. Round 2: P1 and P2 **accept**, P3 (fresh) **modify** on one blocking finding (B7). Round 3: P1 and P2 **accept**; P3 **modify**, holding B7 (the row's "What it is" cell); P4 (fresh) **modify** on B8, the same cell. Round 4: P3 **accept**, releasing B7; P4 released B8; P1, P2 and P4 **modify**, promoting R31 (P4 also R22/R32); P5 (fresh) **modify** on B9. Round 5: P1, P2, P3 and P6 (fresh) **accept**; P4 and P5 **modify**, promoting R35; R31, R22/R32 and B9 released. Round 6 (P4, P5, P6 resumed; P7 fresh; P1 to P3, holding nothing, not resumed to save usage): P5, P6 and P7 **accept**; P4 **modify**, promoting R39; R35 released. Round 7 (P4 and P7 resumed; P8 fresh; the others, holding nothing, not resumed): P4, P7 and P8 **accept**; R39 released.

**Session.** Asked for as a short pass, it ran seven rounds, past the point (round three) where `crochet:discernment` says a minute should say a session is still raising blockers. It was run at perigrin's direction to lower expensive-model usage ("let's lower our fable usage"). Participants run on `opus`, not `fable` as `crochet:assess` names. The author of the subject (the orchestrating session) drafts this ledger. It holds no finding and releases none; participants confirm it. `paad:pushback` (Step 0.5) was not run, for the same reason.

| Participant | Lens | Round 1 |
|---|---|---|
| P1 | codebase and architecture feasibility of the bootstrap | modify (`chart-m1a-tpm-grammar-amendment/r1-P1.md`); round 2 accept (`r2-P1.md`) |
| P2 | consistency with decisions in force and with the chain | modify (`chart-m1a-tpm-grammar-amendment/r1-P2.md`); round 2 accept (`r2-P2.md`) |
| P3 | fresh reader, round 2 | modify (`chart-m1a-tpm-grammar-amendment/r2-P3.md`); round 3 modify (`r3-P3.md`) |
| P8 | fresh reader, round 7 | accept (`chart-m1a-tpm-grammar-amendment/r7-P8.md`) |
| P7 | fresh reader, round 6 | accept (`chart-m1a-tpm-grammar-amendment/r6-P7.md`); round 7 accept (`r7-P7.md`) |
| P6 | fresh reader, round 5 | accept (`chart-m1a-tpm-grammar-amendment/r5-P6.md`) |
| P5 | fresh reader, round 4 | modify (`chart-m1a-tpm-grammar-amendment/r4-P5.md`) |
| P4 | fresh reader, round 3 | modify (`chart-m1a-tpm-grammar-amendment/r3-P4.md`); read the worktree copy before being pinned to `13d1ed35`, and confirmed by `git diff` that it matched |

## Ledger

| id | raiser | round | class | section | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| B1 | P2 (2-1) | 1 | blocking | header, §2.1, §2.2 | umbrella §5 says "not an extension of perly.y's" and "must not depend on the tables it generates from CORE.tpm"; two accepted documents contradict | umbrella §5; rulings K3 = D1 | answered in rev 2 (§2.6, header, umbrella back-link); released round 2 by P2 | 2a62246f |
| B2 | P1 (1-1), P2 (2-2) | 1 | blocking | §2.2 rows 2–3 | the LR(0) tables `make chart-tables` writes hold no precedence and only id-keyed classes; after the swap the reader has nothing to read | `grammar/tables.go` `Files`; `refuse.go` `Committed`; `prectab.buildParsed` | answered in rev 2 (§2.2: a committed derivation of classes, levels, rule precedence and refused rules); released round 2 by P1 and P2; held released round 3 | 2a62246f |
| B3 | P2 (2-3) | 1 | blocking | §2.1, §1 | the engine judges precedence only for tables equal to perly's, so the extended grammar keeps both groupings | `recognize/judge.go` `deriveJudgement`; P1's probe: `NewJudged` with explicit precedence judges (err nil) | answered in rev 2 (§2.1); released round 2 by P2 | 2a62246f |
| B4 | P1 (1-2), P2 (2-4) | 1 | blocking | header; M1a §4.1, §6 | §4.1's reason and §6's non-goal contradict the amendment | M1a §4.1, §6 | answered in rev 2 (§2.4); released round 2 by P1 and P2; held released round 3 | 2a62246f |
| B5 | P1 (1-3) | 1 | blocking | §1 | the quoted rule is not in §5.1 (it is A2's issue body); not every gate found default forms | M1a §5.1 text; rulings, gates 1–5 | answered in rev 2 (§1); released round 2 by P1 | 2a62246f |
| B6 | P1 (1-4) | 1 | blocking | §2.3 | wrong cost named; `Generate` refuses the extended grammar | P1's probe | answered in rev 2 (§2.3); released round 2 by P1 | 2a62246f |
| R1 | P1 (1-5) | 1 | residual (promoted in substance by B3) | §2.1 | — | — | absorbed by B3 | 2a62246f |
| R2 | P1 (1-6) | 1 | residual, blocking if a separate mapper is meant | §2.1 | a separate token mapper moves the second reader down a layer | `lex/lex.go`; A3 `tokens.go` | rev 2 §2.1 says the mapping is `lex.Map`'s, adjusted; released round 2 by P1 | 2a62246f |
| R3 | P1 (1-7) | 1 | residual | §2.1 | "widened" could mean editing perly's rules; after the swap `Committed()` bundles rules with generated classes; the `.tpm` grammar skips `Generate`'s refusal checks | `perly.go`, `refuse.go` | rev 2 §2.1: added rules and alternatives only. The rest goes to A3 and A8 | — |
| R4 | P1 (1-8) | 1 | residual | §2.2 | the fixed point passes trivially today (no `CORE.tpm` default uses a derived infix level); needs a mutation proof | grep of `CORE.tpm` defaults | to the issue that adds the fixed-point check | — |
| R5 | P1 (1-9) | 1 | residual | §2.2, §2.3 | nothing covers corrupt committed files before embedding; the 40 ms budget was set for one table set | K13 | rev 2 §2.2 recovery covers the committed form; the budget goes to the embedding issue (rev 2 drops "40 ms") | — |
| R6 | P2 (2-5) | 1 | residual | old §3 | chain text that depends on the old wording: milestone criterion (RFC line), File Structure, Non-goals; issues RFC 0001, F4 (lexer tables fall outside the bootstrap), README close-out, G7 (per-file recognition cost); A2's done criterion goes red | milestone body; issue bodies | to refinement; rev 2 moves the chain list here | — |
| R7 | P2 (2-6) | 1 | residual | M1a back-link | the accepted decision says it is amended while the amendment is proposed | M1a header | rev 2 marks both back-links "proposed"; they merge only with acceptance | 2a62246f |
| R8 | P2 (2-7) | 1 | residual | §2.2 row 1 | reading `perly.go`'s lists departs from the ruling's words without marking it | ruling text | rev 2 marks it "(my call)" | 2a62246f |
| R9 | P2 (2-8) | 1 | residual | §2.2, §2.3, §3 | chain labels, test names and a 40 ms promise in a durable decision | — | rev 2 keys rows to events and drops the labels, test names and 40 ms | 2a62246f |
| R10 | P2 (2-9) | 1 | residual | §2.4 (rev 1) | "until the full grammar exists" names nothing | — | rev 2 §2.5 | 2a62246f |
| R11 | P2 (2-10) | 1 | residual | §2.1 | `internal/lexer` paths beyond the Isolation ruling may be needed | rulings, Isolation | to A3: flag early as a stop to perigrin | — |
| R12 | P2 (2-11) | 1 | residual | §2.3 | `Generate` refuses the added rules; after the swap `Generate` is the `CORE.tpm` derivation; about 6.7 s per test binary until embedding | `refuse.go` | to A3 and A9 | — |
| R13 | P2 (2-12) | 1 | residual | old §3 | after the subset ruling is withdrawn, a default the chart reads but RD and perl both refuse is a defect, not a listed difference | "perl's parse is the arbiter" | to A3 | — |
| B7 | P3 | 2 | blocking | header, §2.4; M1a §4.1 heading and chosen row | §4.1's heading ("declarations only" for the grammar) and the chosen row's "needs no operator table, so it can read CORE.tpm before any table exists" still state the withdrawn rule; `tpm/grammar.go` already quotes it | M1a lines 51, 55; `internal/chart/tpm/grammar.go` | answered in rev 3 (§2.4, header); held by P3 at round 3: the row's "What it is" cell was left; answered in rev 4 (the row replaced whole); released round 4 by P3 | 51491d50 |
| R14 | P1 (r2 N1), P2 (r2 N1) | 2 | residual | header | "perly.y's grammar is not extended" is the minute's gloss on K3 = D1, not perigrin's words; the rulings record should mark the gloss superseded too | rulings, K3 = D1 | to the rulings record at refinement | — |
| R15 | P1 (r2 N2) | 2 | residual | §2.1 | §2.1 names levels and rule precedences but not the refused rules §2.2 lists; without them refused groupings return in defaults | `prectab.NewPrecedence` | to A3's redo | — |
| R16 | P1 (r2 N3) | 2 | residual | §2.2, §2.3 | "derivation" names both the committed classes and levels and `recognize.New`'s judgement; committed classes must not be keyed to symbol ids, which shift when rules are added | `symbols.txt` order | to A8 and A9 | — |
| R17 | P1 (r2 N6) | 2 | residual | §2.2 | no table drift check runs in `make test` before embedding; between deletion and embedding the fixed point has no home | `tables-drift` runs only in the ratchet | to A8: the check arrives with the committed derivation's loader | — |
| R18 | P2 (r2 N2) | 2 | residual | §2.6 | before the swap the source is `perly.go`'s lists, not a derivation from `CORE.tpm`; cite the umbrella's revision 5 | umbrella header | wording; to the record | — |
| R19 | P2 (r2 N3), P3 (r2 R3) | 2 | residual | header | M1a §8 and umbrella §9 leave the grammar's form and token mapping to the builder, which §2.1 now decides in part; harmless overlap | M1a §8, umbrella §9 | recorded | — |
| R20 | P2 (r2 N4) | 2 | residual | §2.1 | the adjusted `lex.Map` must be opt-in, or `.pl` tokens and the ratchet's verdicts move | `lex/lex.go` | to A3 | — |
| R21 | P2 (r2 N5) | 2 | residual | §3 | the chain list lacks A3's redo, A8's switch step, A9's embedding of the `.tpm` grammar and the RFC issue's grep | rev 1 §3 | carried below under "Chain" | — |
| R22 | P3 (r2 R1) | 2 | residual | §2.2 | `tokens.txt` holds classes compiled to terminal-id sets, so "hold none of these" invites misreading | `grammar/tables.go` `Files` | wording | — |
| R23 | P3 (r2 R2) | 2 | residual | §2.2 | a `CORE.tpm` edit the previous derivation cannot read fails with nothing written; the route is a staged two-commit edit | — | to A8 | — |
| R24 | P3 (r2 R4) | 2 | residual | §1 | the ratchet does not run on `.tpm` defaults; default differences still go through §5.2's differential | M1a §5.2 | recorded | — |
| R25 | P3 (r2 R5) | 2 | residual | §2.1 | perl's check-time refusals ("must be scalar …") are not grammar and stay with the fact reader | A3 rulings | to A3 | — |
| R26 | P3 (r2 R6) | 2 | residual | §2.1 | added rules without `%prec` take precedence from their last terminal under explicit judging (`\|` in `Int\|Undef`) | bison default | to A3: a test | — |

| B8 | P4 | 3 | blocking | §2.4; M1a §4.1 chosen row | duplicate of B7, raised independently: the row still describes the grammar as declarations-only | M1a line 55 | answered in rev 4; released round 4 by P4 | 51491d50 |
| R27 | P1 (r3 N7) | 3 | residual | §2.4 | the chosen row still called the option "a grammar" | — | answered by rev 4's whole-row replacement | 51491d50 |
| R28 | P2 (r3 N1), P3 (r3 N2) | 3 | residual | §2.4 | the trade-off replacement doubled "Chosen" | — | answered by rev 4 | 51491d50 |
| R29 | P2 (r3 N2), P3 (r3 N1), P4 (r3 3) | 3 | residual | M1a back-link | the back-link names fewer sections than the header amends | — | answered by rev 4 | 51491d50 |
| R30 | P2 (r3 N3) | 3 | residual | Chain | the first committed derivation must exist before `perly.go`'s lists go; `tpm/tokens.go` goes; A9 embeds the derivation too | — | carried under "Chain" | — |
| R31 | P4 (r3 2) | 3 | residual, raiser says "bordering on blocking" | header, §2.4 | §2.4 does not quote the reason it replaces: §4.1's sentence 2 ("A later full grammar may use the generated tables because `CORE.tpm` is not read by it") and sentence 3's "until then" are left undecided | M1a §4.1 paragraph | promoted to blocking at round 4 by P1, P2 and P4 (P3 keeps it residual): sentence 2 is false and in force; answered in rev 5 (§2.4 replaces §4.1 whole); released round 5 by P1, P2 and P4 | 5b632d4f |
| R32 | P4 (r3 4) | 3 | residual | §2.2 | "hold none of these" is loose (as R22) | — | promoted with R22 to blocking at round 4 by P4: false, `tokens.txt` holds compiled classes; answered in rev 5 (§2.2 row 2); released round 5 by P4 | 5b632d4f |
| R33 | P4 (r3 5) | 3 | residual | §2.1 | `prectab.Feasible` on the extended automaton, and `rulePrec` for added rules, are unproven | P1's probe built `NewPrecedence` (err nil) over one added rule | to A3's first test | — |
| R34 | P4 (r3 6) | 3 | residual | M1a §8, umbrella §9, §4.1 rejected row | each reads stale; `isolation_test.go` must be inverted | — | as R19; the test to A3 | — |

| B9 | P5 | 4 | blocking | §2.4; M1a §4.1 | the replaced reason has no stated bounds, and the rejected row's trade-off ("a second copy of perly.y's grammar … a bootstrap loop") contradicts amended §5.1 and §2.2 | M1a §4.1 | answered in rev 5 (§4.1 replaced whole); released round 5 by P5 | 5b632d4f |
| R35 | P5 (r4 2) | 4 | residual, promoted to blocking at round 5 by P4 and P5 | §2.4 (new §4.1), §2.6 | both say without condition that `CORE.tpm` is read with the committed derivation; before the swap §2.2 reads `perly.go`'s lists, so the amended decisions contradict §2.2 (as R18) | §2.2 row 1 | answered in rev 6 (both sentences name both phases); released round 6 by P4 and P5 | 597a270b |
| R36 | P5 (r4 3) | 4 | residual | M1a §8, umbrella §9 | as R19 | — | recorded | — |
| R37 | P5 (r4 5) | 4 | residual | §1 | `infixBP` is on A3's branch (perigrin/pvm#729), not in this revision's tree | `internal/chart/tpm/defaults.go` on `chart/m1a-tpm-facts` | recorded | — |

| R38 | P1 (r5 N8) | 5 | residual | §2.2 | "the cycle §4.1 avoided" now refers to the pre-amendment §4.1 | — | wording | — |
| R39 | P6 (r5 2) | 5 | residual, promoted to blocking at round 6 by P4 | §2.1 | "judges precedence only for tables whose rules equal perly's" is true of the derived form only; the explicit form judges any tables, and §2.1's next sentence relies on it | `recognize/judge.go` `JudgesAsNew`; `forest/judged_test.go` | answered in rev 7; released round 7 by P4 | 6c3a694d |
| R40 | P6 (r5 3) | 5 | residual | §2.1 | K9 named only the typed `our` word; operator-spelled sub names are not K9's | README K9 paragraph | wording | — |
| R41 | P6 (r5 6) | 5 | residual | §2.3 | the 4.87 s breakdown and "about 2 s" are cited to round 1's probe, not to the tree | `r1-P1.md` | recorded | — |

| R42 | P7 (r6 1) | 6 | residual | §2.2 | the "Fixed point" paragraph names no phase | — | wording | — |
| R43 | P7 (r6 2) | 6 | residual | §2.2, §2.6 | the committed derivation holds grammar facts (refused rules, anchors) `CORE.tpm` does not | — | wording | — |
| R44 | P7 (r6 3) | 6 | residual | §2.4 | the new §4.1's closing sentence points at the wrong claim | — | wording | — |
| R45 | P7 (r6 4) | 6 | residual | §2.1 | "as it does today": today recognition, not the fact reader, refuses a fifth statement form; under the amendment the refusal moves to the fact reader and needs its own test | `tpm/grammar.go` | answered in rev 7 by an equal-length correction ("as the `.tpm` reader does today"): an exception to "a residual never adds to the subject", taken because it replaces a false phrase rather than growing the text; the test goes to A3 | 6c3a694d |
| R46 | P7 (r6 5) | 6 | residual | §2.1 | `lex.Map` classes tokens the lexer has segmented; operator-spelled sub names need the typed tokenizer beneath it | `tpm/tokens.go` `mapTokens` | to A3, with R11 and R20 | — |
| R47 | P7 (r6 6, 7) | 6 | residual | M1a §8, umbrella §9; §1 | duplicates R19/R34 and R37 | — | recorded | — |

| R48 | P8 (r7) | 7 | residual | §2.2 row 1 | before the swap the refused rules come from the committed ledger (`ledger.txt`), not `perly.go`'s lists | `grammar/refuse.go` | wording; to A8 | — |
| R49 | P8 (r7) | 7 | residual | §2.5 | "a shipped `.tpm` file" where §2.1 refuses any `.tpm` file holding other statements | — | wording; to the RFC 0001 issue | — |
| R50 | P8 (r7) | 7 | residual | §2.1 | the zero-width `;` and feature handling change under `lex.Map`'s mapping | `tpm/tokens.go` | to A3, with R46 | — |

**Pattern.** Every blocking finding from round 2 to round 4 (B7, B8, B9, R31, R22) was a sentence that a partial replacement left behind, or a sentence a replacement made false. Revision 5 replaces M1a §4.1 whole rather than in parts. Round 5's one blocker (R35) was the replacement's own sentence, stating one bootstrap phase where §2.2 has two. Round 6's (R39) was a claim about the engine, unchanged since revision 2 and read past by five readers before P6 raised it as residual.

## Chain

What refinement edits, from R6 and R21. A3 is redone on the extended grammar. Its hand-written default reader, `infixBP` and `TestTPMReadsNoPerlyClasses` go. In their place: a test that the `.tpm` grammar's rules include perly's; a test that reading `CORE.tpm` never calls the class-and-precedence generator; and a test that the `.tpm` recognizer judges precedence. The generated default-shape differential stays. The RFC 0001 issue writes §2.5's wording, and its `declarations subset` grep changes to match. A7 is unchanged. A8 adds the committed derivation, its loader and its fixed-point check (with a mutation proof, R4), and switches the `.tpm` reader to it. A9 embeds the `.tpm` grammar's tables, judgement and committed derivation beside perly's, within G7. The first committed derivation is written before `perly.go`'s lists are deleted, and A2's separate token mapper (`tpm/tokens.go`) goes (R30). Further edits: the milestone's RFC criterion, File Structure and Non-goals lines; the F4 issue (the lexer's own tables fall outside §2.2's bootstrap); the README close-out issue; G7's per-file recognition cost; A2's done criterion, which goes red; and A3's package doc and `internal/chart/README.md`, which quote the withdrawn phrase.

## Weaknesses of this session, recorded

- Participants ran on `opus`, not `fable`, at perigrin's direction to lower expensive-model usage.
- `paad:pushback` was not run.
- The author drafted this ledger. Participants confirmed their own rows round by round through their reports; nobody confirmed the minute as a whole.
- From round 6, participants holding nothing were not resumed. Round 7's convergence rests on P4 and P7 (resumed) and P8 (fresh); P1, P2, P3, P5 and P6 last read revision 5 or 6, and each recommended accept then.
- Revision 4 was committed while P4 was reading revision 3 from the worktree; P4 was then pinned to `13d1ed35` and confirmed by `git diff` that what it had read matched.
- R45, a residual, was answered in the subject by an equal-length correction of a false phrase.
