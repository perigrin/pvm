# Assessment: M1a amendment, the `.tpm` grammar extends perly's

**Subject:** `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md`. Round 1 read revision 1 (`00aa91bf`); round 2 reads revision 2 (`2a62246f`).

**Outcome:** in progress. Round 1: both participants recommend **modify**.

**Session.** A short pass, at perigrin's direction to lower expensive-model usage ("let's lower our fable usage"). Participants run on `opus`, not `fable` as `crochet:assess` names. The author of the subject (the orchestrating session) drafts this ledger. It holds no finding and releases none; participants confirm it. `paad:pushback` (Step 0.5) was not run, for the same reason.

| Participant | Lens | Round 1 |
|---|---|---|
| P1 | codebase and architecture feasibility of the bootstrap | modify (`chart-m1a-tpm-grammar-amendment/r1-P1.md`) |
| P2 | consistency with decisions in force and with the chain | modify (`chart-m1a-tpm-grammar-amendment/r1-P2.md`) |

## Ledger

| id | raiser | round | class | section | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| B1 | P2 (2-1) | 1 | blocking | header, §2.1, §2.2 | umbrella §5 says "not an extension of perly.y's" and "must not depend on the tables it generates from CORE.tpm"; two accepted documents contradict | umbrella §5; rulings K3 = D1 | answered in rev 2 (§2.6, header, umbrella back-link); held until P2 releases | 2a62246f |
| B2 | P1 (1-1), P2 (2-2) | 1 | blocking | §2.2 rows 2–3 | the LR(0) tables `make chart-tables` writes hold no precedence and only id-keyed classes; after the swap the reader has nothing to read | `grammar/tables.go` `Files`; `refuse.go` `Committed`; `prectab.buildParsed` | answered in rev 2 (§2.2: a committed derivation of classes, levels, rule precedence and refused rules); held until P1 and P2 release | 2a62246f |
| B3 | P2 (2-3) | 1 | blocking | §2.1, §1 | the engine judges precedence only for tables equal to perly's, so the extended grammar keeps both groupings | `recognize/judge.go` `deriveJudgement`; P1's probe: `NewJudged` with explicit precedence judges (err nil) | answered in rev 2 (§2.1); held until P2 releases | 2a62246f |
| B4 | P1 (1-2), P2 (2-4) | 1 | blocking | header; M1a §4.1, §6 | §4.1's reason and §6's non-goal contradict the amendment | M1a §4.1, §6 | answered in rev 2 (§2.4); held until P1 and P2 release | 2a62246f |
| B5 | P1 (1-3) | 1 | blocking | §1 | the quoted rule is not in §5.1 (it is A2's issue body); not every gate found default forms | M1a §5.1 text; rulings, gates 1–5 | answered in rev 2 (§1); held until P1 releases | 2a62246f |
| B6 | P1 (1-4) | 1 | blocking | §2.3 | wrong cost named; `Generate` refuses the extended grammar | P1's probe | answered in rev 2 (§2.3); held until P1 releases | 2a62246f |
| R1 | P1 (1-5) | 1 | residual (promoted in substance by B3) | §2.1 | — | — | absorbed by B3 | 2a62246f |
| R2 | P1 (1-6) | 1 | residual, blocking if a separate mapper is meant | §2.1 | a separate token mapper moves the second reader down a layer | `lex/lex.go`; A3 `tokens.go` | rev 2 §2.1 says the mapping is `lex.Map`'s, adjusted | 2a62246f |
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
