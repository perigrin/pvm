# chain-review round 4: fresh2, resumed (prefix G)

**Recommendation: modify.** Blocking: 1 (G3 = P20, which the G2 repair introduced). Residual: 6 (R1 to R6 from round 3, all standing; none promoted).

## What I read

- Worktree HEAD `60ce774f`. I read the live chain through `git zhi issue show` and `git zhi milestone show`, for the issues and parts the repair touches: `bebf` (B6), `bed5` (B7), `be15` (A17), `bdbd` (A14), `0068` (C1), `bf39` (F1), `bef8` (B8), and the declarations exit-bar block.
- I read `r3-repair.diff` last, then `r4-pushback.md`.
- To keep this round lean, I did not re-walk every issue.

## My held findings

### G1: settled, released

- **B7 now does the `cmd/g7` work.** B7 (`bed5`) carries `TestG7ReportsBranchingOption`, its step and the `cmd/g7` paths. B7 waits on `008b` (C2), which waits on `be15`, so `cmd/g7` exists before B7 runs.
- **B6 no longer touches `cmd/g7`.** B6 (`bebf`) has no `cmd/g7` path, step or criterion, and the paths it keeps exist at HEAD.
- **A17 hands off correctly.** A17 (`be15`) names the fix-up issue as the one that makes `cmd/g7` report the option.
- **The body's claim is now true.** "Steps 1 to 4 need nothing from chart-m1a-declarations…" holds again.
- **Against my own bar:** I set this bar, so I am biased toward finding it met. I checked the edge chain myself rather than reading the repairer's description.
- **What the repair might have broken:**
  - `bf59` still descends from B7 through `bf19`, so its `branching=on` record follows the flip.
  - A17 still says "the chart has no branching option yet". Since B6 may land first, that sentence can be stale when A17 runs. A17 prints `off` either way, so this is residual wording.

### G2: the hole I raised is closed; the repair opened G3

- **What is added.** The anchor criterion now stands in A14, C1, F1 and the declarations exit-bar line. B8 and F1 make a red anchor the stop that goes to perigrin.
- **Both bounds of the criterion work:**
  - **Pass:** `bar-rdscope.txt` has three `chart` exact lines, the run has three `chart-ownscope` lines, and own ≥ base.
  - **Fail:** own < base. A missing or empty `bar-rdscope.txt` also fails: with an empty first file, `FNR == NR` holds for the second file, so `m` stays 0 and the check exits 1.
- **My constructed case now fails, as it should.** That case was an unrejoined branch marked under both scopes, dropping own-scope below the start figure. The anchor goes red and F1 stops.

## New blocking finding

### G3 = P20: BLOCKING. The anchor ignores §3's re-base, so a re-base the decision allows becomes a stop

I reached this independently before reading `r4-pushback.md`, and it matches P20.

- **Where:** A14 (`bdbd`), C1 (`0068`), F1 (`bf39`), B8 (`bef8`), and the declarations exit-bar line.
- **Evidence:**
  - §3 says: "If the bar falls only because a run-time `require` no longer supplies facts that RD's file-wide scope gave, it is re-based on those sites, each listed."
  - `bar-lost` is defined "less listed re-based sites". The anchor's awk is `o >= b` against the raw `chart` sum in `bar-rdscope.txt`, with no deduction for `rebased-sites.txt`.
- **Failing case:**
  - k sites are lost only to run-time `require`, and each is listed, so `bar-lost` is 0 and `TestRebasedSitesListed` passes.
  - If no positional gain covers them, own-scope is k below the base, the anchor goes red, and F1 and B8 make that a stop to perigrin.
  - The minute estimates up to about 108 such sites (codebase) against 0 (fresh2). The decision allows exactly this outcome, and the chain forbids it.
- **Suggested action:** lower the base by the listed re-based sites, as `bar-lost` already is. The comparison becomes `o + r >= b`, where `r` counts the entries in `rebased-sites.txt`, taken only where the site was exact under RD's scope at the base. Then reword F1 and B8 to say that a red anchor *after* re-base is the stop.

## The unedited A14 step: residual

A14's step still says to replace the exit-bar line "with this issue's commands". A worker could replace it with `bar-lost` alone and drop the anchor from the milestone body. The anchor still survives in A14's and C1's own criteria, and the completion gate runs both, so this is residual (as P21). Saying "keep the anchor command on the exit-bar line" closes it.

## Residuals

- **Mine:** R1 to R6 stand as in round 3. I re-read them and promote none. R4, the oracle-subject naming, now also governs the anchor (P14 with P20): if the subjects were renamed, the anchor's `chart` and `chart-ownscope` reads would invert. It stays residual, because nothing renames the subjects today.
- **Others':**
  - I read the headings and bodies of the residuals in `r3-*` and `r4-pushback.md`: P21, F18 and L24, among others. I promote none.
  - I did not re-read the r1 and r2 residual rows in full this round.

## Not re-examined

- Issues the repair did not touch, beyond the edges G1 depends on.
- No test, ratchet or `make` target was run.
