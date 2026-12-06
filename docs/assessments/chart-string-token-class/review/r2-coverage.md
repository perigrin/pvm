# crochet:review, chart-string-token-class, round 2: coverage lens (prefix C)

I read `r1-coverage.md`, `r1-quality.md` and `r1-ponytail.md`, and the C1 repair. The repair is uncommitted, in the working tree of `/home/user/pvm/.claude/worktrees/s-docs`, as shown by `git diff -- internal/chart/README.md`.

## C1: the repair settles it

- **The old claim is gone.** The repaired bullet no longer says a string literal reads as `THING` or `FUNC`.
- **What the bullet now says is true at `b938783f`.**
  - Each string, heredoc and readline token is one of `THING` or `FUNC`. `TestStringTokenHasOneClass` pins this, and in round 1 I mutated `lex.prefix` and saw it go red.
  - `readings-collapsed` went from 835 to 100. That is the baseline diff from `a5085fb0`. The `baseline.txt` move is attributable to `01a2200c-112e` alone, because `01a2481e` is tests only and leaves `baseline.txt` untouched (`git diff --quiet 67a74bec 07df8bb1 -- …/baseline.txt` exits 0).
  - The `BAREWORD`/`PRIVATEREF` clause keeps the original wording's claim, that the width does not change what the chart accepts.
- **The repair says nothing about what the remaining 100 consist of.**

So C1 is satisfied, and I count it as repaired. Its classification stays BLOCKING until the repair is committed on `docs/stc-review` and `make test` passes there. The brief says that run is still in progress. If both happen, I have no objection to closing C1.

There is one wording point, raised below as C3. It does not reopen C1.

## Round 1's rows

| Row | Stands? | Note |
|---|---|---|
| C1 | repaired (above) | close once committed with `make test` green |
| C2 | stands, RESIDUAL | Comparing every set with NoPrune's, item for item, is stronger than step 1 asks. The gap is only that no forest is built. |
| P1 | stands, RESIDUAL, with a constraint on the remedy | `01a2200c-112e`'s criterion 2 says the test lexes `"…"`, `'…'`, `qq`, `<<'E'`, `<<"E"`, `<<E`, `<<~E`, `<FH>`, `<$fh>` and `<*.c>`. A cut to one form per (kind, prefix) pair must keep all ten, or the test no longer does what the criterion says. In practice that leaves only about 11 of the 21 forms removable. |
| P2 | stands, RESIDUAL | It overlaps Q1, since both are about the drifting set id. They can go to one follow-up. |
| P3 | stands, RESIDUAL | — |
| P4 | stands, RESIDUAL | — |
| P5 | stands, RESIDUAL | Fix it together with the known unused-`pinnedLHS` item. |
| Q1 | stands, RESIDUAL | Not a coverage gap: `newPairObserver` finds the set by its members, and I confirmed that in round 1. |
| Q2 | stands, RESIDUAL | — |
| Q3 | stands, RESIDUAL | It also touches my lens: the #717 body says the limit "is filed for the `shortcut:` comment", and the code does not bear that out. A PR body is not a live document, so I do not promote it. |
| Q4 | stands, RESIDUAL | The independent evidence for the no-precedence sets is criterion 08, the superset differentials. The runner and the gate passed it. |

I promote nothing. None of the RESIDUAL rows moves a milestone stop, leaves a spec step undone or makes a live document false at `b938783f`.

## New

### C3: RESIDUAL. Two phrases in the repaired sentence are loose

- **Where:** `internal/chart/README.md`, in the `forest.Readings` bullet, in the s-docs working tree around line 2673.
- **Evidence:**
  - "A string literal no longer adds to it" comes straight after "the ratchet's `collapse-over-limit` is the gate". So "it" reads first as `collapse-over-limit` or "the gate", not as the collapse ambiguity it means. The antecedent the old text had, "the ambiguity that multiplies into a collapse", was deleted.
  - "One token-table width resolve does not decide remains" can be read as the *only* remaining width. The old text said those two widths were "most" of the ambiguity, not all of it. Nothing measured shows that `BAREWORD`/`PRIVATEREF` is all that is left in the 100.
- **Grounds:** Neither phrase is false on its intended reading, so this is not BLOCKING. But a live sentence that can be read as an unmeasured claim is exactly what the brief asked the repair to avoid.
- **Remedy:** two edits, worth folding into the same uncommitted change:
  - "A string literal no longer adds to collapse ambiguity: …";
  - "Of the two token-table widths resolve does not decide, one remains: …".

## Counts

0 BLOCKING open (C1 is repaired, pending its commit and `make test`). RESIDUAL rows standing: C2 and C3 (mine), P1 to P5 and Q1 to Q4.
