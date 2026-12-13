# Round 7, participant G (fresh reader, resumed)

**Revision read:** `52a18bb4`. I read the change since `3b5ec2f2` (`git diff 3b5ec2f2 52a18bb4 -- docs/plans/`), which touches only G5 in §3, and checked it against `internal/infer/golden_test.go` and `internal/infer/testdata/lowered/` at origin/pu.

## Recommendation: accept

I hold no blocking finding and raise no new one.

## The G5 change: it holds together, and it matches the code

**The claim about these goldens is true.** `golden_test.go` says a golden is "written by hand, from what perl does with the fixture", and "A golden is never edited to make a fixture match". So "goldens … written from what perl does" describes the code as it is.

**The mechanism already exists.**
- `matching.txt` (229 entries) is the ratchet's list of fixtures that match. `TestLoweredGoldenRatchet` holds it in both directions, and `-infer.ratchet.update` rewrites it.
- A fixture leaving `matching.txt` is therefore an existing operation. A G1a miss now takes that route instead of editing perl's answer.
- This is the right split. A G1a miss is `psc` disagreeing with perl, and these goldens are perl. Editing one would turn a reported miss into a silent one, which breaks "Keep, report the misses" and §6's anti-goal on silent choice.

**It does not collide with the refusal-code clause.** I checked the 229 goldens: they hold symbol types (`sym $x Int` and similar), with no refusal code, `call_arity` or `ref_scalar_slot`. So A's re-keying never touches them. "The one way that list may shrink" is therefore consistent with the other G5 reasons, which apply to the goldens that record what `psc` reports.

**It agrees with G1a.** G1a reports misses as a figure, and here a miss becomes a listed, reasoned entry instead of a golden edit. Both report the miss and neither gates it.

## Residual

- **G7-R1: the known-miss list is a new artifact.** `matching.txt` carries no reasons, and fixtures not on it today are not-yet-matching rather than misses. A's refinement should say where the reasons live: a second file, or comments in `matching.txt`. It should also keep a fixture that has never matched separate from a G1a miss.
- **G7-R2: names that outlive `lower`.** The fixture directory and the test are named `lowered`, and the test calls `lower.Lower` (`golden_test.go:101`). Both outlive `lower`'s deletion at A, so the builder repoints the ratchet at the new `infer`. That is a rename, not a design issue.

## What I did not examine

- I ran no tests.
- I read the ledger only as it bears on G5.
