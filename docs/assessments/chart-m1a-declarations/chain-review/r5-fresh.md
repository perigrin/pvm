# Chain review, round 5: fresh reader (F)

**Recommendation: accept.** Blocking: 0. Residual: 16 (F3–F16, F18, F19, all carried from round 4 unchanged).

I re-derived the chain from the live data through `git zhi milestone show` and `git zhi issue list`/`issue show` with `--format json`, for both milestones and all 36 issues. I read `r4-repair.diff` last.

## Held findings

I held nothing going into this round: my round-4 report had no blocking findings. P20 = G3 = H1 belongs to its raisers, so I do not release it. My earlier released findings were F1 (O1's README guard), F2 (B1's census line) and F17 (`cmd/g7` ordering). The repair does not touch the criteria behind any of them, so I did not re-run those.

## The repair

**What I expected it to touch.** Every criterion that compares own scope against RD scope had to change: the anchor in A14, C1, F1 and the declarations exit-bar line, and the baseline in C1, F1 and the branching floor. The re-base list also needed a format that can be parsed, and the stop wording in F1 and B8 had to match. The live chain has all of these.

- The anchor command is the same text in A14 (`bdbd`), C1 (`0068`), F1 (`bf39`) and line 130 of the declarations body. The md5 of the extracted command matches across all four.
- C1's baseline criterion is the same text as the branching floor (line 99). F1's baseline is its own variant, and it uses the same `r` computation.

**Bracket of the anchor.** I ran it on synthetic data, with the `go run` replaced by `cat` and the `git checkout` replaced by `true`. Each corpus has a `chart` exact count of 100 in `bar-rdscope.txt`.

| Case | Expected | Exit |
|---|---|---|
| own scope equal, no list file | pass | 0 |
| own scope equal, empty list file | pass | 0 |
| own scope 1 lower on one corpus, no list | fail | 1 |
| 1 lower, one listed site with bucket `exact` | pass | 0 |
| 1 lower, one listed site with bucket `wider` | fail | 1 |
| 1 lower, list holds only an indented `# exact` comment | fail | 1 |
| 6 lower in total, two `exact` sites listed | fail | 1 |

The `r=${r:-0}` fallback covers an awk that aborts on a missing file without printing.

**Bracket of the floor.** It reads `chart-ratchet: <key> <value>` lines, which is the real `baseline.txt` layout:

| Case | Expected | Exit |
|---|---|---|
| a = 290, b = 300, r = 1 | fail | 1 |
| a = 290, b = 300, r = 10 | pass | 0 |

**Looking for what it broke.** The obvious exploit is to pad `rebased-sites.txt` with extra `exact` lines and lower the anchor that way. It is closed by A14's `TestRebasedSitesListed` ("each list equals the run's over the corpora"), by `TestRebasedSitesRejectsNonRequireCause`, and by the mutation proof. I found nothing else the repair breaks.

**The format definition beyond the finding.** A14 now defines the line format `<site> <rd-bucket> <cause>`, with `#` marking comments. I judge this within the finding. The count cannot run without a parseable field 2, and the format only states what D18 already required each line to carry (a bucket and a cause).

## Residuals

None is promoted. I re-scanned F3–F16, F18 and F19, alignment's L rows, pushback's P rows, and the R and round-4 rows of the other fresh readers.

- **F3** (A15 does not say the oracle subject names stay the same) is still the costliest of them. The repair keeps every anchor keyed on `chart-ownscope`, so the risk is unchanged from round 4. It is caught at the completion gate.

## Not re-examined

- I ran no `go test`, no ratchet and no `make` target.
- I checked bodies outside the six repair hunks only by grep.
- I did not check whether `TestRebasedSitesListed`, as written, compares field 2 to the run's RD-scope bucket or only checks that a bucket is present. If it only checks presence, a mislabelled `exact` would still lower the anchor.
