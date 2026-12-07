# chain-review round 5: alignment (coverage) lens, prefix L

**Recommendation: accept.** Blocking: 0. I hold nothing and promote nothing. I add one residual, L26. Residual: 18.

## What I read

- **Live chain, through `git zhi`:** `milestone show --format json` for both milestones, and every live line that names `rebased-sites.txt` or a re-base, across all 36 issues and both bodies.
- **Round documents:** `brief-r5.md`, and the finding rows in `r4-pushback.md`, `r4-fresh.md`, `r4-fresh2.md` and `r4-fresh3.md`.
- **The repair:** `r4-repair.diff`, read last. It changes the two milestone bodies, A14, C1, F1 and B8, and only the re-base clauses in them.

**Against my own bar.** I recommended accept in round 4 and missed P20 = G3 = H1. My G2 bracket covered no fixture with a re-based site, so it could not have caught the gap. I do not release anything here; the finding belongs to P, G and H. This round's bracket adds the case I missed.

## The repair, read for coverage

**It matches §3.**
- §3 allows a re-base only where a run-time `require` no longer supplies the facts RD's file-wide scope gave.
- Every aggregate criterion now credits only the listed sites whose RD-scope bucket is `exact`. That is the only kind of site whose loss lowers the own-scope exact sum against RD's.
- `TestRebasedSitesListed` and `TestRebasedSitesRejectsNonRequireCause` keep the list from widening beyond `require` (A14). C1 and F1 re-run the first of these at their own runs. So `r` cannot grow past what §3 allows without a red test.

**Bracket of the live anchor awk.** Synthetic `bar-rdscope.txt` with a `chart` sum of 30; own-scope output summing to 28:

| `rebased-sites.txt` | Expected | Result |
|---|---|---|
| missing (`r=0`) | fail | fail |
| one `exact` line and one `wider` line (`r=1`) | fail | fail |
| two `exact` lines plus a `#` line holding `exact` (`r=2`) | pass | pass |
| three `exact` lines, empty oracle output | fail | fail |

So comments are skipped, only field-2 `exact` lines are counted, and the requirement of three lines on each side still guards against empty output.

**The added format definition stays within the finding.**
- A14 already owned `rebased-sites.txt`, with "bucket and cause" for each site (D18).
- `<site> <rd-bucket> <cause>` only fixes the order those fields were already required to have, so that the count can be run.
- It adds no new requirement on the decision and drops none.

**What the repair could have broken, checked:**
- **The baseline criteria in C1, F1 and the branching body** keep `b + 0 > 0` and `l == 0`, so they still cannot pass on an empty baseline.
- **`bar-lost`** keeps its per-site meaning ("less listed re-based sites") and is unchanged.
- **C4 and F5** still require the re-based list to be handed to M2.
- **Isolation (L5):** the change adds no path outside `internal/chart`.
- **Ordering (L1):** the change adds no edge.

## New residual

### L26: RESIDUAL. `r` counts buckets from this run, but `b` is the figure recorded at `100d59c8`
- **Where:** the anchor criteria in A14, C1, F1 and the declarations exit-bar line.
- **The mismatch:** `r` counts sites whose RD-scope bucket is `exact` *in this run*, since `TestRebasedSitesListed` makes the list equal the run's. `b` is the `chart` exact sum *at M1a's start*. A site that became RD-exact after `100d59c8` and is then re-based is credited against a figure that never counted it.
- **Size:** the anchor loosens by at most the number of such sites, and only for `require` sites that §3 already allows.
- **Why it is not blocking:** per-site `bar-lost 0` is checked in the same run and is unaffected.
- **Suggested action:** none required. If wanted, the verdict reading should name any re-based site that is absent from `bar-rdscope.txt`'s run.

## Residual rows, scanned; none promoted

- **My rows** L6 to L18, L21, L22, L24 and L25 stand. L25 is the same as F19.
- **F3 = P14 = R4 = H2** (oracle-mode subject names through the scope swap). Fresh now rates it at higher risk, because more criteria key on `chart` and `chart-ownscope`. A rename turns those criteria red at the issue's own gate rather than letting them pass falsely, so it fails loud. Residual.
- **F18 and the r1 to r4 pushback, fresh and G rows:** my earlier dispositions stand. The r4 repair touches none of them.

## Not re-examined

- Criteria outside the re-base clauses, and my round-1 coverage enumeration.
- The `dryrun-*-r5.txt` files.
- No tests, `make` or ratchet were run. The awk was bracketed only against synthetic fixtures in scratch, which has since been removed.
