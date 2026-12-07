# chain-review round 5: fresh2, resumed (prefix G)

**Recommendation: accept.** Blocking: 0. Residual: 7 (R1 to R6 standing, plus R7 below). I promote none.

## What I read

- Worktree HEAD `8eb2c12f`, chain read live through `git zhi`:
  - A14 (`bdbd`), C1 (`0068`), F1 (`bf39`) and B8 (`bef8`);
  - the declarations exit-bar line;
  - the branching floor line.
- I read `r4-repair.diff` last.

## G3 = P20: settled, and I release it

- **The repair holds in every place I checked.** Every aggregate criterion now subtracts `r` from the RD side:
  - the anchor `o >= b - r` in A14, C1, F1 and the exit-bar line;
  - the baseline check `a >= b - r` in C1, F1 and the branching floor line.

  `r` counts the non-comment lines of `rebased-sites.txt` whose second field is `exact`.
- **I ran the command against fixtures rather than reading it.** I took the anchor exactly as written, outer `sh -c` quoting included, and ran it in a scratch directory, with three `chart` lines in `bar-rdscope.txt` summing to 600 and a per-marker line (NF 12) added on the own side:

  | `rebased-sites.txt` | own-scope sum | exit | correct? |
  |---|---|---|---|
  | missing | 600 | 0 | yes |
  | missing | 599 | 1 | yes |
  | a `#` comment, two `exact` lines, one `wider` line | 598 | 0 | yes, `r` = 2 |
  | same file | 597 | 1 | yes |
  | empty | 599 | 1 | yes |

  So the comment and the `wider` line are not counted, and the NF 12 line is ignored.
- **The case I constructed in round 4 now passes, as §3 allows.** Re-based sites with no positional gain to cover them no longer turn the anchor red.
- **The round-2 case still fails.** An unrejoined branch marked under both scopes is not a listed re-base, so the anchor goes red and F1 stops.
- **Against my own bar:** I set this bar, so I am biased toward finding it met. That is why I ran the command on fixtures rather than reading it.

## What the repair might have broken

- **The line format.** A14 now defines `rebased-sites.txt` as `<site> <rd-bucket> <cause>`. It is inside the finding: without it, `r` has nothing to count. G2's anchor, A14's `bar-lost` and the release of G1 are unaffected.
- **The subtraction cannot hide a loss.**
  - `r` counts only listed sites.
  - `TestRebasedSitesListed` and `TestRebasedSitesRejectsNonRequireCause` hold the list to run-time `require` sites by the tree.
  - `bar-lost` still subtracts the same list per site.

## New residual

- **R7: residual, A14.** The format does not say that `<site>` is a single token with no whitespace. The oracle's own site naming is `<file>:<line> <marker>`, two tokens. A builder who copies that form shifts the bucket into field 3, and `r` reads 0. The anchor then errs strict, never loose, so this is not a blocker. Saying "`<site>` is `<file>:<line>:<marker>`, no spaces", or having `TestRebasedSitesListed` check that field 2 is a bucket name, closes it.

## Residuals

- **Mine:** R1 to R6 stand as in round 3.
- **Others':** I scanned the residual rows of round 4 and promote none, P21 among them: the anchor survives in A14's and C1's own criteria.

## Not re-examined

- Issues the repair did not touch.
- G1's edges: the repair touched none of the criteria they rest on.
- No test, ratchet or `make` target was run.
