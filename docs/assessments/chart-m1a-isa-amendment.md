# Assessment: M1a amendment, `isa` does not chain

**Subject:** `docs/plans/2026-12-08-chart-m1a-isa-nonchaining-amendment.md`. Round 1 read revision 1 (`98fffed4`).

**Outcome: accept, at revision 1 (`98fffed4`), the fixed point of round 1.** Neither participant raised a blocking finding, and both recommend accept.

**Session.**
- Both participants ran on `opus`, not `fable`, at perigrin's direction to lower expensive-model usage ("let's lower our fable usage").
- Neither participant authored the subject; the orchestrator drafted it from perigrin's ruling.
- `paad:pushback` was not run.

| Participant | Lens | Round 1 |
|---|---|---|
| P1 | codebase and perl 5.42.0 fidelity | accept (`chart-m1a-isa-amendment/r1-P1.md`) |
| P2 | architecture: decisions in force, the ruling's scope, the chain | accept (`chart-m1a-isa-amendment/r1-P2.md`) |

## The three axes

1. **Codebase:** every factual claim held on perl 5.42.0 (P1). `isa` chains neither with itself nor with `<` or `lt`, in either order. That matches `<=>`'s relation to `==`. RD's verdicts and goldens do not move, and the generator can derive `NCRELOP` with no spelling key.
2. **Architecture:** the amendment is consistent with M1a §5.3, the tpm-grammar amendment and perigrin's ruling (P2).
3. **Direction:** the chart refuses what perl refuses, so perl stays the arbiter.

## Blocking ledger

None.

## Residuals

These are answered here or carried to refinement, not added to the subject.

| Row | Raised | Disposition |
|---|---|---|
| R1 | P2 R1 | No `Amended by:` back-link in M1a. Answered here: the back-link is added in the commit that accepts this amendment. |
| R2 | P2 R2 | The `Amends:` line says §5.3 only, but §2.2 states a level rule M1a never stated. A sharper sentence; recorded, the subject unchanged. |
| R3 | P2 R3 | §2.1 cites "Add the facts to CORE.tpm" where the governing ruling is "Amend: per-operator nonassoc"; the header cites the latter. Recorded. |
| R4 | P1 R3, P2 R4 | Library `.tpm` scope. §2.3 widens RFC 0001's rule for every `.tpm` file, while the ruling speaks of `CORE.tpm` and the generator. A library `:equiv(<) :assoc(nonassoc)` would be admitted, and RD would read it as left-associative with no non-chaining check. To the RFC 0001 issue, which already carries "CORE.tpm only" for class names. Whether libraries may use the exception goes to perigrin there. | **Ruled** after the session: perigrin, "CORE.tpm only (Recommended)" (rulings.md); the RFC 0001 issue carries it. |
| R5 | P1 R1, P2 R5 | The widened exception must be order-independent, as `chainNA` is. Test both declaration orders in `precedenceOrder` and in `tpm.Levels`. To the issue that edits RD's exception. |
| R6 | P1 R2, P2 R8 | RFC 0001 states neither exception yet. Once both exist, `chained` and `chain_na` differ only in which perly pair the generator derives, and the `:equiv` sentence needs the same exception. To the RFC 0001 issue. |
| R7 | P1 R4 | The generator reads per-operator `Assoc` from `tpm.Operator`, since `tpm.Level` drops it. To the generator issue. |
| R8 | P1 R5, P2 R6 | Tests. Pin `<`'s level's `nonassoc` set as exactly {`isa`}, beside `==`'s {`<=>`, `cmp`, `~~`}. Extend `TestGeneratorDerivesNonassocFromCORE` to refuse `$x isa A isa B`, `$a < $b isa C`, `$a isa A < $b` and the `lt` pair, and to accept `$a < $b < $c`, `$x isa A == 1` and `$a <=> $b isa A`, all on 5.42.0. Extend `TestCOREDeclaresNonChaining` with `isa`. To the generator issue. |
| R9 | P2 R7 | Placement. The generator issue's paths do not include `operators.go` or `CORE.tpm`, so the `isa` edit and RD's widened exception need an owner. To refinement. |
| R10 | P1 R6 | Stale prose: `internal/parse/chain.go:105-108` says `isa` binds tighter than `<`, `expr_test.go:33-36`'s note, and CORE.tpm's comment at 1042-1047. To whichever issue edits CORE.tpm's `isa` line. |
| R11 | P1 R7 | rulings.md's preamble to the `isa` ruling says the design "admits a non-chaining operator only on a level whose operators all do not chain". That is the recorder's gloss, not perigrin's words, and the current rule admits `nonassoc` inside a `chain_na` level. The subject's §1 states it correctly. Recorded. |

## Chain

Refinement edits the generator issue (R7, R8, R9), the RFC 0001 issue (R4, R6, §2.3) and an owner for the `CORE.tpm` and RD edit (R5, R9, R10).
