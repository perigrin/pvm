# Round 7, fresh participant I

**Revision read:** `52a18bb4`. I started from `git diff 3b5ec2f2 52a18bb4 -- docs/plans/`. The design changes in one place: the G5 row in §3.

**Recommendation: accept.** There are no new blocking findings.

## Checked against the code

- **Goldens record perl's answer.** `internal/infer/golden_test.go` says each golden is written by hand "from what perl does with the fixture". It also says a golden "is never edited to make a fixture match", and that changing one needs a `Diagnostics-changed:` trailer. So G5's claim that these goldens record perl's answer is true. Keeping them fixed on a G1a miss is the right rule: editing one would record `infer`'s wrong pick as perl's answer.
- **The list only grows today.** `TestLoweredGoldenRatchet` fails in both directions, and its comment says the list "only grows". Today all 227 fixtures are listed in `matching.txt`. G5 now names exactly one way the list may shrink: a G1a miss, recorded with its reason. That exception is explicit and bounded, and it contradicts nothing else in the design.
- **The other goldens are unaffected.** Goldens that record what `psc` reports still change with their reason under the G5 sentence before. The new rule touches only the perl-recorded goldens.

## Residuals

- **I-R5:** nothing in the test infrastructure records a known miss yet. `matching.txt` is rewritten by `-infer.ratchet.update` and held in both directions. A's refinement needs to choose where the known-miss list lives and to stop `TestLoweredGoldenRatchet` from failing on a fixture that is listed there. This is implementation; the decision states what must hold.
- **I-R6 (minor wording):** the directory `testdata/lowered` keeps `lower`'s name after `lower` is deleted. A rename at A is harmless, but G5 cites the path, so a rename needs G5 or the refinement to follow it.
- **I-R1 to I-R4** from round 5, and F10, stand unchanged, for A's refinement.

## What I did not examine

- Anything outside the G5 diff.
- The other participants' round 6 reports. The coordinator pointed to the ledger's Round 6 section, but no "Round 6" heading came up in the ledger at `52a18bb4`.
