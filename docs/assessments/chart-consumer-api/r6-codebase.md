# Round 6, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `3b5ec2f2`, starting from `git diff e6e5db29 3b5ec2f2 -- docs/plans/`. The only change is in G5's row in §3. I checked it against the golden files and the tests that hold them, and read the ledger's Round 5 section.

**Recommendation: modify.** I raise one new blocking finding, N12. It meets the round's test: it would make a builder build the wrong thing. The fix is one clause.

## The new G5 against the goldens

The goldens that `make test` holds psc's analysis to:

- **`internal/infer/testdata/lowered/*/*.golden`.** These are 227 fixtures, each with a hand-written golden. `TestLoweredGoldenRatchet` (`internal/infer/golden_test.go`) checks them, and `matching.txt` lists all 227 today.
  - The test's own rule (`golden_test.go:24-43`) is that a golden is written by hand "from what perl does with the fixture", that it "is never edited to make a fixture match", and that a changed golden carries a `Diagnostics-changed: <golden>: <why the old answer was wrong>` trailer.
  - `matching.txt` "only grows" (`golden_test.go:125-128`): a listed fixture that stops matching is "a regression".
- **`internal/psc/testdata/analyze.golden`, `lib_baseline.txt` / `lib_true_positives.txt`, and the e2e `expectedDiagnostics` lists** (`test/e2e/psc_check_test.go:103`). These are records of what psc reports, not of what perl does. Editing them for a stated reason is how they are already maintained.

### G5's second new case: "where A re-keys a refusal code or moves one into `infer`"
This is sound against the code.
- A re-key changes the code a golden or expected list names. That is a legitimate same-commit change.
- A code moved into `infer` keeps its name, so most goldens see no change.
- The infer goldens hold only type codes (4 `type-mismatch` and 1 `coercion-mismatch` across all 227), so neither case reaches them.

### G5's first new case: "where `infer`'s pick is a G1a miss". This raises N12.

## N12. Blocking (§3 G5 against the infer golden ratchet): G5 lets a G1a miss rewrite a golden that records perl's answer

- **What G5 now says.** A golden may change "where `infer`'s pick is a G1a miss", in the same commit as its reason.
- **What the house rule says.** The infer goldens are perl's answer by construction: a golden is "never edited to make a fixture match", and only a golden that was *wrong* changes. A G1a miss is the opposite case. The golden is right, and psc picked a reading perl does not take.
- **Consequence 1: wrong answers recorded as right.** A builder following G5 would rewrite the golden to psc's miss, so the ratchet would then hold a wrong answer as the right one. "Keep, report the misses" asks for the misses to be *reported* as their own figure, not written into the truth set.
- **Consequence 2: no legal place for a miss.** The ratchet's other channel is closed too. `matching.txt` only grows, and dropping a fixture from it is a "regression". All 227 fixtures match today, so the first miss at an infer fixture can be recorded only by breaking one rule or the other. The decision has to say which.
- **Why it's blocking, not residual.** Refinement can't relax an exit row; that was I1's own argument. As G5 stands, it directs the golden edit.
- **A related scope point.** G1a grades only oracle sites (`internal/chart/cmd/ratchet/oracle.go:142-153`: the in-tree, T1 and perl.git corpora). The in-tree list holds guacamole files, one chart file and `edit5k.pl`, and no infer fixtures, no psc testdata and no mdtest. So at those goldens a "G1a miss" can't be shown at all, only asserted. This is the residual G5-oracle; N12 is the part of it the text now directs.
- **Fix.** One clause, for example: "where `infer`'s pick is a G1a miss, a golden that records perl's answer is left as it is, and the fixture is listed as a known miss with its reason (the infer ratchet's `matching.txt` gains a miss list); goldens that record what psc reports change in the same commit as the reason". Which file carries the miss list is the builder's call. What the decision must settle is that perl's answer is never edited.

## What else the G5 edit had to reach

- **§5.3 row A.** It cites "G5". The new cases name A's own work, re-keying and moving codes, so no further change is needed there.
- **G1a.** Its "reported, not gated" is consistent with the reporting half of G5. N12 is about where a miss goes, not about whether it is gated.
- **§7 ("test and golden change together").** This is consistent for the psc-report goldens. For perl-answer goldens it is exactly the edit N12 forbids.

## Ledger residuals

- **G5-oracle.** Its covering part is promoted inside N12, as above. The rest stays residual: how a psc-report golden's change is justified where the oracle does not cover it.
- **None other promoted.** N10 and N11 (mine) stay with A's refinement. N2's caching clause is still in the header, now in its fifth round, and is harmless.

## What I did not re-examine

- The e2e and psc tests one by one, to see which hold codes A will re-key.
- Every other paragraph, which this round did not change.
- perl-side questions, which are P's lens.
