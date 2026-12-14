# Round 7, participant H: chart-consumer-api

**Revision read:** `52a18bb4`. I read `git diff 3b5ec2f2 52a18bb4 -- docs/plans/`; the only change is to G5 (§3). I also checked the change against `internal/infer/golden_test.go`.

## Recommendation: accept

I raise no blocking finding.

## The G5 edit, checked against the code

**The edit agrees with how `internal/infer/golden_test.go` works today.**
- The file's comment says each golden under `testdata/lowered` is written by hand "from what perl does with the fixture".
- "A golden is never edited to make a fixture match"; a commit that changes one carries a `Diagnostics-changed:` trailer.
- `TestLoweredGoldenRatchet` holds `matching.txt` in both directions:
  - a listed fixture that stops matching is a regression;
  - an unlisted fixture that starts matching must be added.

So the new rule is right. A G1a miss is `infer` departing from perl, and the old rules would have pushed a builder to fix that by editing perl's answer. Under the new rule, the golden stays, the fixture leaves `matching.txt`, and it is listed as a known miss with its reason.

**The other allowances keep their path.** Goldens that record what `psc` reports (psc testdata, e2e) still change with their reason in the same commit. That includes my H1's moved refusal codes. The two kinds of golden are kept apart, and a builder can tell them apart: one directory is named.

## Residuals (for A's refinement)

- **H-R8.** The known-miss list is new; nothing holds it today. Give it the same two-way check `matching.txt` has:
  - a known miss that starts matching must leave the list and return to `matching.txt`;
  - every entry names an existing fixture and a reason.

  Without that check, the list can go stale silently, which is exactly what the ratchet's own comments warn against.
- **H-R9.** `testdata/lowered` is named after `lower`, which A deletes. Whatever the directory becomes, G5's pointer should follow it. This is wording only.

H-R1 to H-R7 stand as the ledger records them.

## What I did not examine

- Anything outside this diff and `golden_test.go`.
- I ran no tests.
