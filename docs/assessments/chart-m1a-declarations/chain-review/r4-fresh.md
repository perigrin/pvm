# Chain review, round 4: fresh reader (F)

Decision: `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (revision 4, `64420d21`).
Milestones: chart-m1a-declarations and chart-m1a-branching. I re-derived everything from the live chain through `git zhi … --format json`. I read `r3-repair.diff` last.

**Recommendation: accept.** Blocking: 0. Residual: 16.

## Held findings

### F17: released (B6 edited `cmd/g7` before A17 creates it)

The round-3 repair settles it. I checked it against the live chain:

- B6 (`be81`… `bebf`) no longer mentions `g7`.
- B7 (`bed5`) now carries `internal/chart/cmd/g7/main.go` and `cmd/g7/main_test.go` in its paths, the step, and the criterion `TestG7ReportsBranchingOption`.
- B7's `blocked_by` is `[bebf, bddd, bd83, 008b, 00c0]`. A17 (`be15`) reaches B7 through C2 (`008b`), so `cmd/g7` exists before B7 edits it.
- A17's text now hands the work over: "chart-m1a-branching's fix-up issue makes `cmd/g7` report the option from the options it passes to the entry point."

Because B7 both turns the option on and pins `cmd/g7`'s report of it, the same move also covers alignment's residual L24 (nothing tied `cmd/g7` to the flip). L24's raiser should confirm that.

Bias note: I raised F17, so I am the reader least likely to find a gap in its repair. I checked edge order only through the `blocked_by` lists, not with a topological sort over all 36 issues.

### F1 and F2: stay released

I released both in round 3, and the r3 diff does not touch O1's guard or B1's census line.

## The round-3 repair (G2 anchor)

The own-scope ≥ RD-scope anchor criterion is now in A14, C1 (linear stream), F1 (branching stream) and line 130 of the declarations body. I bracketed it against synthetic oracle output with the real `bar-rdscope.txt` layout:

| Case | Expected | Exit |
|---|---|---|
| own scope equal to RD scope on all three corpora | pass | 0 |
| own scope one lower on one corpus | fail | 1 |
| only two `chart-ownscope` lines | fail | 1 |
| subject renamed (no `chart-ownscope`) | fail | 1 |
| empty output | fail | 1 |

The `NF == 11` guard keeps the per-marker lines out, and `git checkout -q -- test/e2e/.perl-version` runs before the exit test, so a failed run does not leave the tree dirty. It works as intended.

## Residuals

No residual is promoted. I scanned F3–F16 and F18 (mine); L6–L18, L21, L22 and L24 (alignment); P7–P15, P17 and P18 (pushback); and R1–R6 (r3-fresh2). Each one either has a check that still catches it before completion or fails late rather than wrongly.

Changes since round 3:

- **F3 (= P14, R4): still residual, at higher risk.** A15 (`bddd`) still does not say that the oracle-mode subject names (`chart`, `chart-ownscope`, `rd`) stay the same when it renames the baseline keys. Four more criteria (A14, C1, F1, body line 130) now key on `chart-ownscope`. A builder who reads "rename the keys" as renaming the subjects fails all of them at the completion gate. That is caught, so it stays residual, but it costs more than it did. Add one sentence to A15.
- **F19 (new): A14's exit-bar step may drop the anchor from the body. Residual.** A14's step replaces the milestone's exit-bar line, and nothing says the replacement keeps the line-130 anchor. If it goes, the body loses one copy of the check. A14's and C1's own criteria still carry the anchor, and the completion gate re-runs them, so nothing is lost. **Suggested action:** have A14's step say the anchor line stays.

## Not re-examined

- I ran no tests and no ratchet (`go test`, `make test`, `make chart-ratchet` were not run).
- I checked issue bodies the r3 diff did not touch only by grep, not by a full reread.
