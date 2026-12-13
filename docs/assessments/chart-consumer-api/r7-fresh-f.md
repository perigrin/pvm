# Round 7, participant F

**Revision read:** `52a18bb4`. I read the diff from `3b5ec2f2` in `docs/plans/`, which touches G5 only, the ledger's Round 6 section, C's N12 in `r6-codebase.md`, and `internal/infer/golden_test.go`.

**Recommendation: accept.**

**Held:** none. **Raised blocking:** none. **Promoted:** none. **New residuals:** F15 and F16.

## Whether the new G5 sentence holds together

The added text: "A G1a miss never edits a golden that records perl's answer (`internal/infer/testdata/lowered`…): the fixture leaves `matching.txt` and is listed as a known miss with its reason, the one way that list may shrink. Goldens that record what `psc` reports change with the reason, as above."

- **The house rule.** `golden_test.go` says a golden "is never edited to make a fixture match", is written "from what perl does with the fixture", and `matching.txt` "only grows". The new sentence keeps the first two. It makes one stated exception to the third, which answers both of N12's consequences:
  - perl's answer is never overwritten;
  - a miss now has a legal place to go.
- **G1a.** "Reported, not gated" still holds. The miss is listed, not fixed, and not hidden.
- **§7, "test and golden change together".** This now applies to psc-report goldens only, and the sentence says so.
- **G5's earlier clause, "where `infer`'s pick is a G1a miss".** For perl-answer goldens it now means that the fixture moves to the known-miss list. For psc-report goldens it means a golden edit. The two cases are distinguished explicitly.
- **What a builder has to build.** `TestLoweredGoldenRatchet` fails in both directions. A needs a known-miss list it reads, and a rule that a fixture leaving `matching.txt` must appear there. That is A's refinement work, which is where the decision leaves it ("listed as a known miss with its reason"). The test is rewritten at A anyway, since `analyzeLoweredReport` runs `lower` and `parse`.

Nothing else in the file refers to these goldens.

## New residuals

- **F15 (wording):** G1a defines its grading over "oracle sites", and the oracle's corpora hold no infer fixtures (N12's scope point). The new sentence names `internal/infer/testdata/lowered` as a place a "G1a miss" occurs, which widens the term by context. In practice a builder will read it the intended way: a wrong pick, judged against the perl-recorded golden. The ledger, or A's refinement, should say that at these fixtures a miss is judged against the golden, not by the ratchet's oracle.
- **F16 (guard):** "with its reason" is the only thing that stops a fixture failing for an ordinary `infer` regression from being filed as a known miss. A's refinement should require each entry to name the node and the rule that picked the reading (a declared fact or a type error), so the list holds only §5.2 picks.

Neither would make a builder build the wrong thing, so both are residual.

## Ledger residuals

I read Round 6's rows (H-R7, J-R1 to J-R8, C13). I promote none.
- J-R1 overlaps my F10 (false strict-subs reports), and J-R7 is adjacent to it. Both are already routed to A's refinement.
- J-R3 is with perigrin, conditional on measurement.

## What I did not re-examine

- I did not re-read paragraphs unchanged since round 6.
- I did not count the 227 fixtures or `matching.txt`'s entries myself.
- I ran no ratchet, oracle or tests.
