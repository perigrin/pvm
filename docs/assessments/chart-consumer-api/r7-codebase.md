# Round 7, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `52a18bb4`. The diff `3b5ec2f2..52a18bb4 -- docs/plans/` touches only G5's row in §3, and I checked it against `internal/infer/golden_test.go`.

**Recommendation: accept.** I release N12 and hold nothing. I found no new blocking finding.

**Bias declared.** I set N12's bar, so I am inclined to find it met.

## N12: released

### What the fix had to change
- **G5 must separate the two kinds of golden.**
  - **perl's answer:** `internal/infer/testdata/lowered`, which is never edited for a miss.
  - **psc's report:** `analyze.golden`, the lib baseline, the e2e expected lists. These change with their reason.
- **G5 must give a G1a miss a legal place to go.**

### What landed
- G5 now says a G1a miss "never edits a golden that records perl's answer (`internal/infer/testdata/lowered`, whose goldens are written from what perl does)".
- It says "the fixture leaves `matching.txt` and is listed as a known miss with its reason, the one way that list may shrink".
- It says "Goldens that record what `psc` reports change with the reason".
- Both halves of the bar are met.

### Checked against the test
`TestLoweredGoldenRatchet` (`golden_test.go:169-183`) already tolerates an unlisted fixture that doesn't match: it only logs "does not match yet". So removing a fixture from `matching.txt` keeps the test green. The fails-in-both-directions checks still hold for every listed fixture.

What A has to add is the known-miss list and the rule that it is the only way to shrink `matching.txt`. Today nothing stops a fixture from being dropped silently, because `-infer.ratchet.update` rewrites the list from whatever matches. This is the builder's work, now directed correctly. It is not a defect in the text.

## Residuals (not blocking)
- **R12a.** The known-miss list needs a check of its own. A listed miss that starts matching should be moved back into `matching.txt`, the way an unlisted fixture that matches already fails. Otherwise misses outlive their fixes. This belongs to A's refinement.
- **R12b.** The directory `internal/infer/testdata/lowered` and the test's name are tied to `lower`, which A deletes, and the test harness imports `lower` and `parse`. A rewrites the harness. If it renames the directory, G5's path reference goes stale. This is cosmetic, for refinement.
- **G5-oracle (unchanged residual).** For a fixture, the miss is established by the perl-derived golden itself, not by the oracle. G1a's figure counts oracle sites, so fixture misses are a separate count. A's refinement should say whether G1a's report includes them.
- **N2.** The caching clause in the header is still there, now in its sixth round. It is harmless.

## What I did not re-examine
- Paragraphs this round didn't change.
- perl-side questions.
- The e2e and psc tests one by one.
