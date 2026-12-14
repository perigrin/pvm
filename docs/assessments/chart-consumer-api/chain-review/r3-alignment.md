# chain-review chart-consumer-api-a, round 3: alignment (coverage lens, resumed)

**Recommendation: pass.** I release AL9. None of my findings is still blocking, and these edits add no new blocking finding.

**What I read.** I re-read `git zhi issue show` for ea8d, ecde, eca6, eaa1 and eab2. I also re-pulled `git zhi issue list --milestone chart-consumer-api-a --all --format json`, which returns 44 issues, and scanned the whole graph for criteria that need work from an issue they block. I read the edits before reading the coordinator's summary of them.

## AL9 — released

- **The loop is gone.** ea8d no longer checks for any ruling. Its criteria cover only these: every section is present, every stop reads `none` or `perigrin`, each stop has exactly one line, every section names a commit, the chalk sections name `-Ilib`, and the record's commit changes nothing outside `docs/`. ea8d can now pass on its own work alone.
- **The check moved to the end.** The per-stop ruling loop is now in ecde. It covers R2, K-R10, J-R14, F23, K-R2 and R-P21, reading both `a-start.md` and `a-loader-gaps.md`. For each stop that reads `perigrin`, it requires that stop's own heading with `perigrin: "` on the same line. It also requires the eca6 ruling, `A: parenpos_test.go without lower`, unconditionally. That is right, because eca6 always puts the question to perigrin. ecde blocks nothing, so this check cannot form a loop.
- **The four "Put … to perigrin" issues** (eaa1, eab2, 9fec, a242) each still guard their own heading. So a stop that reads `perigrin` is held at the issue that records its ruling, and is checked again at the close.
- **Bias, stated:** this was my own bar. Beyond confirming that the removed criterion is gone, I checked that what replaced it did not move the loop somewhere else. The scan below covers that.

## Scan for other loops

I scanned all 44 issues for two kinds of loop, using the issue graph and a script:

1. A criterion that names a file which an issue it transitively blocks marks as "(new)".
2. A criterion that runs a `Test…` named only in the bodies of issues that are neither upstream of it nor itself.

**Result: no case found.** The ruling headings are now checked only by the issues that write them and by ecde, which is last.

## Residuals

- **AL10 — answered.** eaa1 and eab2 now say "heading and `perigrin: "` on one line", which matches their criteria and those of 9fec and a242.
- **AL11 — answered.** ecde's guard now checks each stop and includes the parenpos ruling.
- **AL12 (new, residual).** The positive criterion in eaa1 and eab2 ("…or perigrin's ruling is recorded") still greps only for the heading. Their negative criterion and ecde both require the quote on the same line, so nothing passes on the heading alone. This is cosmetic.
- **AL6, AL7 and AL8** stand as in round 1. The most important of them is AL6: the orchestrator should complete chart-m1a-branching and record that its work moved, before execute starts.

## Not re-examined this round

I did not re-read the issues outside the five named above beyond the loop scan. Round 2's releases of AL1 to AL4 rest on the bodies as I read them then. I spot-checked the edges for AL1 (eab2 blocks eadc) and AL3 (9fec blocks eb32, a242 blocks eb5c) in the re-pulled JSON, and both edges are still there.
