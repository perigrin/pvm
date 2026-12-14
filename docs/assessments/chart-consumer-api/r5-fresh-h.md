# Round 5, participant H: chart-consumer-api

**Revision read:** `e6e5db29`. I read the whole of `git diff 42329567 e6e5db29 -- docs/plans/` and the ledger's Round 4 section.

## Recommendation: accept

I release H1 and raise no new blocking finding.

## H1: released

**What A now says.** §5.3 A keeps RD's refusal codes when perl refuses the input but the chart accepts it. Those codes move to `infer` as diagnostics, keeping their codes; `call_arity` and `ref_scalar_slot` are named. A's refinement probes every code to find the rest. This closes the defect I raised: nothing is dropped, and G5 holds. `TestPSCCheckDiagnostics` and `TestRefusalIsReported` keep a producer.

**Checked against my own bar.** A builder following the new text builds the right thing:

- **Single-reading cases** (`push();`, `each()`, `++1`, `sref(1)`): `infer` reports the error with its code. Nothing has to be chosen.
- **Multi-reading cases:** a reading whose argument count contradicts a declared prototype is ruled out under §5.2's declared facts. §5.2 already lists "prototype" among those facts, so this adds no new rule. If every reading is ruled out, the error is reported. This agrees with §5.2's "none left" branch, where tied readings stay survivors and G8 applies if they disagree. The two clauses add up and do not conflict.

**Whether the call needs perigrin.** I don't think it does. It may be worth showing him for awareness:

- Treating a prototype contradiction as a declared fact is already ruled (§5.2's list, perigrin's "Type errors too" set).
- Reporting the error when every reading fails matches the strict-subs precedent ("No, report it").
- The call creates no new kind of choice among readings.

The one point he might weigh differently is a builtin's arity from `CORE.tpm`. The call treats it as a declared prototype, which counts as a declared fact. That is consistent with "`.tpm` as forward declarations" (accepted §4.2), so I don't see a conflict.

## New findings

There are no blocking findings. The diff changes only §5.2a's two-way "maybe" sentence (round 4's R6 answer) and §5.3 A. I found no contradiction with §5.2, G5, G8 or §8.

One residual, **H-R6**, which needs no edit to the subject. When A's refinement probes every code, it should probe the codes `perlRefuses` leaves out as well, `missing_operand` and `ambiguous_sigil`. RD under-refuses some of those inputs and over-refuses others, so the chart and perl may disagree there in either direction. This is for A's refinement only.

My round-4 residuals H-R1 to H-R5 stand as the ledger records them.

## What I did not examine

- Anything outside the diff and the ledger's Round 4 section.
- I ran no new probes this round.
