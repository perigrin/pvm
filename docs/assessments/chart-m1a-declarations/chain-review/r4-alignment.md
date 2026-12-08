# chain-review round 4: alignment (coverage) lens, prefix L

**Recommendation: accept.** Blocking: 0. L20 is settled. I promote no residual. I raise one new residual (L25). Residual: 17.

## What I read

- **Live chain, through `git zhi`:**
  - `milestone show --format json` for both milestones;
  - `issue show --format json` for all 36 issues, fetched fresh this round.
- **Round documents:**
  - `brief-r4.md`;
  - `r3-pushback.md`, `r3-fresh.md` and `r3-fresh2.md`, residual and blocking rows;
  - `r3-repair.diff`, read last. It touches the milestone body and A14, A17, C1, B6, B7, B8 and F1, and nothing else.
- **Key map:** unchanged from earlier rounds.

**Bias.** L20 is mine, and I want it closed. The release below rests on the graph, recomputed from the live `blocks` fields, not on the repairer's table.

## My blocking finding

### L20 (= P16 = P19 = F17 = G1): released
- **Predicted:** the `cmd/g7` step, its two paths and `TestG7ReportsBranchingOption` leave B6 and land in an issue with A17 as an ancestor. No `cmd/g7` mention is left in B6. A17's forward reference names the new owner.
- **Re-run:**
  - B6's parents are B4 and B5. No line of B6 mentions `g7`.
  - B7 carries the `cmd/g7` step and the `TestG7ReportsBranchingOption` criterion.
  - A17 is an ancestor of B7, through C4.
  - No declarations issue has a branching ancestor. The L1 split holds.
- **A17's wording:** it still prints `branching=off` until the fix-up issue changes it. That agrees with B7 being the owner.

## Earlier releases, re-run

- **L1:** re-run above. Still released.
- **L19:** `TestFixupLibraryInfixWord` is still absent. Still released.
- **L3, L4 and L5:**
  - The round-3 repair touches none of their lines, apart from the added anchor criteria. Those carry the `T1_CORPUS` setting and the `.perl-version` restore.
  - No criterion uses `G7_RECORD=1`.
  - No new path falls outside `internal/chart`.
  - Still released.

## G2, read for coverage (G's to release, not mine)

The anchor is §3's bar figure. In round 3 I did not hold its absence as a coverage gap; G did. Read for coverage, it now covers §3.

- **The criteria:**
  - The milestone's exit-bar line, and A14, C1 and F1, each compare one in-run `chart-ownscope` exact sum against the `chart` sum recorded in `bar-rdscope.txt`.
  - That file is created by A1, which is an ancestor of A14, C1 and F1.
  - A1's record format, `oracle-grade: chart <corpus> exact N wider N wrong N no-answer N` with NF 11, matches the awk.
- **Fixture bracket of the awk:**

  | Fixture | Expected | Result |
  |---|---|---|
  | Own-scope sum equal to the record, with the in-run `chart` arm higher | pass | pass |
  | Own-scope sum one below the record | fail | fail |
  | Two corpora only | fail | fail |
  | Empty output | fail | fail |

  So the check reads the recorded figure, not the moving in-run arm.
- **F1 and B8** route a red anchor to perigrin as §3's stop, not into the verdict reading. That matches §3.

## New finding

### L25: RESIDUAL. A14's body-replacement step can drop the anchor from the milestone body
- **Where:** declarations A14 (`01a24d84-bdbd`); the milestone's "The exit bar" line.
- **The step:** "replace the milestone's 'The exit bar', `oracle-wrong` per-run, refused-module and re-base criterion lines with this issue's commands".
- **What could go wrong:** the exit-bar line is now runnable and is A14's anchor command. A builder who reads "this issue's commands" as `bar-lost` alone would remove the anchor from the body. Milestone completion would then no longer re-check §3's figure.
- **Why it is not blocking:**
  - A14's own criteria include the anchor, so a faithful copy keeps it.
  - C1 runs the anchor on the linear stream at the close that feeds completion.
  - F1 runs it again on the branching stream.
  - §3 stays checked whichever way the step is read.
- **Suggested action:** add "keep the anchor line" to the step. Alternatively, have C4 check that the body still contains `bar-rdscope.txt`.

## Residual rows, re-read; none promoted

- **My own rows:** L6 to L18, L21, L22 and L24 stand.
  - L24, nothing ties `cmd/g7`'s options to the flip, now sits in the right issue: B7 both flips the option and tests `cmd/g7`. It is still residual, because no criterion asserts `branching=on` after the flip. F2 catches it late.
- **r3-pushback P7 to P18:** carried as stated. None asserts something false about the decision's coverage.
- **r3-fresh F18:** the position half of a library `:infix` word is untested. Residual. B7's `TestFixupPerConstructRule` covers the row. The position half is a test-depth gap, not a missing requirement.
- **r3-fresh2 (G) R1 to R6:**
  - R1 is the same gap as my L6 and P13.
  - R4 is the same as F3 and P14.
  - R5 is a fixture suggestion; R2 and R3 concern check strength or flake risk; R6 confirms the calls.
  - None is blocking.
- **Earlier rounds (F5, F7, F10, F11 and the rest):** my round-3 dispositions stand. Nothing in the round-3 repair touches them.

## Not re-examined

- My round-1 coverage enumeration beyond the rows the round-3 repair touches.
- The criteria runs of L3, beyond confirming that the repair left those lines untouched.
- The fresh dry runs (`dryrun-*-r4.txt`), beyond the brief's statement that they exist. The L6 row counts were not recounted.
- No tests, `make` or ratchet were run. The anchor awk was run only against synthetic fixtures in scratch.
