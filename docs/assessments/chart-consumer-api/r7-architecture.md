# Round 7, participant A (architecture lens): chart-consumer-api

**Revision read:** `52a18bb4`. The only change since `3b5ec2f2` is the G5 row in §3 (`git diff 3b5ec2f2 52a18bb4 -- docs/plans/`).

**Recommendation: accept.** I raise no blocking finding. I note one residual.

## Does the new G5 sentence hold up against the code and the decisions in force?

The new sentence is: "A G1a miss never edits a golden that records perl's answer (`internal/infer/testdata/lowered` …): the fixture leaves `matching.txt` and is listed as a known miss with its reason, the one way that list may shrink."

- **It matches the code on origin/pu.** `internal/infer/golden_test.go` says that a new fixture's golden "is written by hand, from what perl does with the fixture", that "A golden is never edited to make a fixture match", and that `matching.txt` "lists the fixtures that match, and the test fails in both directions".
  - So a G1a miss there is a fixture that stops matching, not a golden that changes.
  - G5 now says exactly that, and it keeps the golden as the record of perl's answer, as the arbiter ruling requires ("The arbiter is perl's own parse").
- **It agrees with "Keep, report the misses".** A fixture that leaves `matching.txt` with its reason is a miss that is reported and not gated.
- **It does not conflict with "Test + golden together".** No golden changes for a G1a miss, and the list change carries its reason.
- **Goldens that record what `psc` reports** still change with their reason, as before. The two classes are named separately, so a builder can tell which rule applies to which golden.

A builder following the text literally builds the right thing.

## Residual

**R8. "The one way that list may shrink" and G8 diagnostics.**

Some lowered fixtures may hold a site whose readings both survive and disagree. G8 then adds a diagnostic that perl's answer does not contain, so the fixture stops matching. G5 says a G1a miss is the only way `matching.txt` may shrink. G5 also allows analysis results to change "where a node `infer` cannot settle becomes a diagnostic". Editing a perl-answer golden to add that diagnostic would make it no longer perl's answer.

So for a lowered fixture that gains a G8 diagnostic, the text does not say whether:

- the fixture is a known miss;
- its golden gains the diagnostic with a `Diagnostics-changed:` trailer;
- or the site has to be settled.

This is for A's refinement to decide. The likeliest fit is to treat it like a G1a miss, listed with its reason. It does not make a builder build the wrong thing: whichever way the builder goes, the fixture is reported and not hidden.

**A note on the path name.** The directory is called `testdata/lowered`, and `lower` is deleted in A. The fixtures and their perl-derived goldens outlive the name, and renaming the directory is A's to do.

## Other residuals

The earlier residuals stand as the ledger records them. I promote none.

## What I did not re-examine

Everything outside G5, which is unchanged since round 6. I ran no tests.
