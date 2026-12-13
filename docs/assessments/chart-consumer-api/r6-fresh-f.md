# Round 6, participant F

**Revision read:** `3b5ec2f2`. I read the diff from `e6e5db29` in `docs/plans/`, which touches only G5 in §3, and the ledger's Round 5 section. I re-read the parts G5 interacts with: G1a, G8, §5.2's rules and its cost paragraph, §5.3 A and the "between A and B" paragraph.

**Recommendation: accept.**

**Held:** none. **Raised blocking:** none. **Promoted:** none.

## Whether the new G5 holds together

The two added reasons:
- "where `infer`'s pick is a G1a miss (reported, not gated …)";
- "where A re-keys a refusal code or moves one into `infer` (§5.3 A)".

Checked against the rest of the design:

- **G1a.** G1a says misses are "reported, not gated". G5 used to forbid the golden change that such a miss causes, so this fixes I1's contradiction. The quote is perigrin's ruling verbatim, as on `docs/rulings-assess-r2`.
- **§5.3 A.** A re-keys refusal codes and moves `call_arity` and `ref_scalar_slot` into `infer`. Each golden that carries those codes now has a named reason. The "(§5.3 A)" cross-reference points to the right cell.
- **G8 and agreeing survivors.** A node G8 reports was already an allowed reason. Agreeing survivors change no analysis, so they need no reason. Nothing is double-counted or left out.
- **The anti-goal "a reading chosen silently".** A G1a miss is a pick made by §5.2's rules, which the anti-goal exempts. So allowing its golden change does not license a silent pick.
- **"Between A and B".** The tests on broken buffers are skipped, not changed, so G5's list need not cover them. H-R5's two extra tests are already routed to A's refinement to join the skip list.
- **How a builder would read it.** "A G1a miss" is a site G1a graded against perl and found wrong. Read literally, the clause cannot excuse a golden outside the oracle's coverage, because there is no G1a verdict there. That is strict, not loose. A builder cannot use it to wave through an unexplained change. The open question of how to justify such a golden is the existing residual G5-oracle (routed to A's refinement). I agree it is residual.

The change touches nothing else in the file.

## Ledger residuals

I read Round 5's rows (H-R6, P-H-R4, F14, N10, N11, I-R1 to I-R4, G5-oracle). I promote none. Each is A's refinement or measurement, or, for F14, perigrin's after measurement.

## What I did not re-examine

- I did not re-read paragraphs unchanged since round 5 beyond those listed above.
- I ran no ratchet, oracle or tests.
