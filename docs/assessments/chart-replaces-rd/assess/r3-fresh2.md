# Round 3 — fresh reader 2 (prefix F)

**Recommendation: accept.** Revision assessed: `8de75f68` (revision 3).

All six round-2 blocking rows are settled, and the repair introduced nothing false that I could find. I hold no blocking finding and promote none. Eight residual rows of mine go to refinement; one of them (F5) I still ask to be closed with a sentence in the decision before refinement starts.

Blocking: 0. Residual: 8 (F5–F10 standing, F11–F12 new).

## Round 2's blocking rows

| Row | Settled? | Evidence at `8de75f68` |
|---|---|---|
| K13 = A11 = F1 | **Yes.** | §4.2 now cites the two files with 122 and 48 entries. `grep -vc '^#'` gives 122 and 48. |
| F2 | **Yes.** | §2 says the chart reads `use` for features and package names and does not resolve one to imports or load a module. `lex.Map` exists (`internal/chart/lex/lex.go:30`) and calls `featuresAfter`. M1's row now says "resolves … to imports". |
| D3c | **Yes.** | G5 no longer names something to pass: the benchmarks "report and do not gate". What gates G3 is still unbuilt; that is D3's remainder, residual. |
| D4 | **Yes.** | §3 says every row holds at the end of M6, each judged where its row says. G1 is dated to the start of M6 against RD's last recorded figure, and may not fall after. G4 is tied to RD's time recorded at M5. The rows can now all hold. One weakness in G4's form: F11. |
| F3 | **Yes.** | "5× is my call", with the 3× ceiling cited to governing design §10 and the 2026-11-15 ruling cited to the README ("Status: waypoint 2", line 49). Both citations say what the design says they say. |
| F4 | **Yes.** | §1 now says the grammar and lexer rules are hand ports checked against perl's sources, and that a release means re-porting, then regenerating tables. The three checks it names exist: `ledger-gaps`, `TestPrecedenceReferee` / `precedence-disagree`, and the `-DT` token alignment (README line 228). One nit on the RD half: F12. |

## The three axes

Unchanged from round 2, with the false sentences gone.

- **Codebase:** aligned. Every code claim I checked in rounds 2 and 3 now matches the tree.
- **Architecture:** aligned with every ruling. The supersessions A2 lists are still unstated, and the governing design is still not a file in the tree; both are residual and A's rows.
- **Direction:** right. The goal table is now satisfiable.

## Promotions

None.

I considered the cluster F5 = A12 = A13 = K15 (four participants, one gap: "declarations must reach the lexer" has no mechanism and no owner). I leave it residual, because nothing the design says there is false and a way out exists in the code: `lex.Map` already acts on `use` at token level, before recognition. It is still the residual most likely to come back as a stop, since if no token-level route works, §4.3's interleaving reopens. A sentence in §9 closes it: which lexer is meant (`internal/lexer` decides segmentation; `internal/chart/lex` only classes tokens), that how a `use`'s imports reach it before the parse is the builder's, and that failure there reopens §4.3.

I also considered D2 (the editor's incremental analysis has no milestone and no gate). It stays residual on its raiser's own grounds: an omission, not a false statement, and M6's decision can carry it.

## My residual rows

- **F5** (which lexer; how a declaration reaches a lexer that runs before the parse): stands. See above.
- **F6** (M1's module loader lands before M2's one reading and M3's recovery; a refused module gives no declarations): stands. K14 and D13 reach the same point.
- **F7** (`.tpm` parser "replaces RD's typed mode" in M1 while RD runs to M6: an import cycle, or two readers for five milestones; needs a differential): stands. D12 asks for the same differential.
- **F8** (the `.tpm` dialect's extent: RFC 0001 says "Perl whose declarations carry types"; the 55 shipped files use four statement forms; a small grammar narrows the RFC and is perigrin's to confirm): stands.
- **F9** (the "stated limit" on "perl's parse is among the readings" narrows a ruling on the author's word; §8 still states the ruling unqualified): stands.
- **F10**: its G5 half is answered by D3c's repair. What remains is G3: 50 and 100 ms are unmarked author's figures, they replace spec §6.10.1's 10 ms p99 without naming it, and no test holds them. That is D3's remainder and A3; I keep the row only as a pointer to theirs.

### F11 — RESIDUAL (new, from the repair) — §3 G4

G4's alarm is now "5× RD's time, as recorded when M5 retires `speed-ratio-*`". The ratchet times chart and RD alternately in one process because the machine drifts (governing design §9.3; README "The machine also drifts"). A recorded absolute time loses that: the alarm then moves with the machine it runs on. It is an alarm and not a gate, so this is refinement's: record the ratio's last value and the chart's own time beside it, and judge later runs against the chart's own figure on the same machine.

### F12 — RESIDUAL (new, from the repair; wording) — §1

"RD has no such check" is true of a check against perl's sources. RD is checked against perl's behaviour: the oracle grades it (`oracle-exact-rd`, the WRONG bucket). "RD is checked against perl's behaviour only, not its sources" says it without the reader taking RD for unchecked.

## Method and what I did not check

- Read the round-3 repair as a word diff (`git diff e3e9cd8a 8de75f68 -- docs/plans/`), the other three round-2 reports, and the README lines the repair cites. Counts and symbols checked with `git show` and `git grep` at `8de75f68`.
- **Not checked:** no test or timing was run this round. Round 2's scratch measurements were not repeated at `8de75f68`; only the design changed between the two revisions under `docs/plans/`, and I did not diff the code trees.
