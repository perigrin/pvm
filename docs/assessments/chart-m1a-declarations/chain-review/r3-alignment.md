# chain-review round 3: alignment (coverage) lens, prefix L

**Recommendation: modify.** Blocking: 1. L20 is still held: its repair moved the work to an issue that can run before the binary it edits exists. Residual: 16.

## What I read

- **Tree:** worktree `s-m1a` at `e2cd8588`.
- **Live chain, through `git zhi`:** both `milestone show --format json` outputs and `issue show --format json` for all 36 issues, fetched fresh. All issues are `pending` and both milestones `open`.
- **Dry runs:** `dryrun-*-r3.txt`.
- **Earlier reports:** every round-1 and round-2 report (`r1-alignment`, `r1-pushback`, `r2-alignment`, `r2-pushback`, `r2-fresh`).
- **`r2-repair.diff`:** read last.
- **Key map:** unchanged.

**Bias.** I raised L19 and L20, so I am inclined to find them met. Each release below rests on a command I re-ran.

## Findings released in earlier rounds, re-run

- **L1.** I recomputed the graph from the live `blocks` fields.
  - B7 depends on A12, A15, B6, C2 and C4.
  - Every declarations issue is an ancestor of C4, and every branching issue is an ancestor of F5.
  - No declarations issue has a branching ancestor.
  - Still released.
- **L3.** I extracted every `milestone show` criterion from the live bodies and ran each today. 9 are red. 1 passes: F5's "resolution still carries `tdt-branch-miss`", a guard that is meant to pass. Still released.
- **L4.** No criterion line runs `G7_RECORD=1`; only Steps do. A17's `cksum` negative is unchanged. Still released.
- **L5.** O1 is unchanged and still blocks A2 and B1. The only path the repair added outside the earlier set is `internal/chart/cmd/g7/`, which is inside `internal/chart`. Still released.

## My round-2 blocking findings

### L19: released
- **Predicted:** the test name is removed from B7's criteria, its Steps list and its mutation proof, with no stale mention left in either milestone body.
- **Re-run:** `TestFixupLibraryInfixWord` appears nowhere in the 36 bodies or in either milestone body.
- B7 now says `TestFixupPerConstructRule` covers the `:infix` row from `constructs.txt`, "where the census disposes it as not branched, no branch point arises at the word".
- With that, B1's two outcomes and B7's criteria agree.

### L20 (= P16): BLOCKING, still held. B6 edits `cmd/g7`, which only A17 creates, and B6 does not depend on A17
- **Where:** branching B6 (`01a24d84-bebf`); declarations A17 (`01a24d84-be15`).
- **Predicted:** wherever the `cmd/g7` change landed, that issue would need A17 as an ancestor, because A17 creates `cmd/g7` ("`internal/chart/cmd/g7/main.go` (new)").
- **Re-run:**
  - B6 depends on B4 and B5 only, and A17 is not among its ancestors.
  - B6's paths now include `internal/chart/cmd/g7/main.go` and `main_test.go`.
  - B6 adds the criterion `go test ./internal/chart/cmd/g7 -run "^TestG7ReportsBranchingOption$"`.
  - The branching body and B6's own Context place B6 among the work that "may run in parallel with chart-m1a-declarations".
- **Consequence:** dispatched in parallel as the chain intends, B6 reaches its `cmd/g7` step before A17 has written the package. Its criterion then cannot go green at its own commit, unless B6 creates `cmd/g7` itself and A17's "new" collides with it.
- **The repair's substance is right.** A17 now prints `branching=off` until "chart-m1a-branching's lattice-option issue" changes it, and B6 makes the binary read the option it passes rather than a fixed value. Only the ordering is wrong.
- **Suggested action:** either
  - move the `cmd/g7` step and `TestG7ReportsBranchingOption` from B6 to B7, which already has A17 as an ancestor through C2 and C4, and which is where the option first turns on; or
  - add the edge B6 → A17. That stalls B6 until late in declarations and defeats the parallel start, so the first fix is better.

## New findings

### L24: RESIDUAL. Nothing ties `cmd/g7`'s options to B7's flip
- B6's test pins that `cmd/g7` prints the option "from the options it passes to the entry point".
- If `cmd/g7` passes an explicit options value built while the option was off, B7's turning the option on does not reach it, and F2 reads `branching=off`.
- F2 would then stop, so this is caught late rather than wrong.
- **Suggested action:** in whichever issue carries the `cmd/g7` step (see L20), state that `cmd/g7` passes the entry point's production options. Or have B7 add one assertion that `cmd/g7` prints `branching=on` after the flip.

## Residual rows from all reports, re-read

I promote none.

**My own rows.**
- L6 to L18, L21 and L22 stand, unchanged by the round-2 repair.
- L6: the r3 dry runs still show 19 and 16 milestone rows, and the bodies still hold 13 and 4 "Command named by its issue" lines.
- L21 is the same gap as P18 and F16.
- The O1 wording in L14 is unchanged; F12 raises it too.

**Considered for promotion, each kept residual.**
- **F5 and F3.** How the RD-scope conversion maps `PrototypeKnown: false`, and the naming of the oracle subjects. These make a stop at F1 likely or late. They are not a false assertion: the stop goes to perigrin as the chain says. Residual, matching my L10.
- **F10.** B7's "a module named only on a dead branch is not loaded" against A12's build-then-load reading every `use` first. This is a tension in mechanism, which §8 leaves to the builder. B7's criterion (`TestFixupCompileOrderDiscardedBranch`, "does not apply") holds either way. The prose should be weakened or the API named. Residual.
- **F7.** The `oracle-wrong` criteria say "under both scopes" but check `n < 3`. Weaker than stated rather than wrong while both scopes print. Residual.
- **P6** (timeouts). Released by its raiser and repaired. Not my lens. Not re-examined.
- **P17, F4, F6, F8, F9, F11, F13 to F15.** Plan quality or wording. Residual as raised.

## Not re-examined

- The P6 timeout repair, the O1 `tr` guard repair (F1) and the B1 census-stop repair (F2). These are the raisers' to release. I read them only for coverage, and they add no new decision requirement and drop none.
- My round-1 coverage enumeration, beyond the rows the repairs touch.
- No tests, ratchet or `make` were run.
