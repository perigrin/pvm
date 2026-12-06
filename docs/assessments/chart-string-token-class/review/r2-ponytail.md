# crochet:review round 2: over-engineering lens (prefix P)

I read r1-coverage.md, r1-quality.md and r1-ponytail.md. I read the C1 repair as the working-tree diff of `internal/chart/README.md` in `/home/user/pvm/.claude/worktrees/s-docs` (`git diff`, one hunk, around line 2673). I ran nothing heavy.

**No blocking findings. I promote nothing.** One new RESIDUAL (P6), about the repair's wording.

## Every row

| Row | Stands? | Notes from this lens |
|---|---|---|
| C1 | **Settled by the repair.** | The false clause is gone, and the sentence now matches the code and the README's line 1292. The repair makes no claim about what the remaining 100 collapsed readings are made of. It does carry a measured before-and-after figure into live prose; see P6. That is a separate residual and does not reopen C1. |
| C2 | Stands, RESIDUAL. | Every set is equal to NoPrune's item for item, which is a stronger check than a forest comparison. Adding a `Build` call would add code to pin something the equality already implies. If anything changes, I would reword the step in the postmortem rather than add code. |
| P1 | Stands, RESIDUAL (mine). | In C's first two mutations, both tests failed on the same cases. For the `<<\E` mutation, C reports only the chart test failing, though `quotePrefixes` also holds `<<\E`. I did not rerun it, so I take nothing from that difference. The remedy (one form per (kind, prefix) pair) keeps `<<\E` either way. |
| P2 | Stands, RESIDUAL (mine). | It has the same root as Q1: a table id written into prose or names. The postmortem can record the two as one item: "name the set by its members everywhere". |
| P3 | Stands, RESIDUAL (mine). | |
| P4 | Stands, RESIDUAL (mine). | It touches the same file as Q4. Q4 is about evidence and P4 is about comment repetition, so they do not overlap. If Q4's postmortem note is written, the test comment's history sentence becomes the third place this story is told. |
| P5 | Stands, RESIDUAL (mine). | Do it together with the known `checkPinned` item. |
| Q1 | Stands, RESIDUAL. | Agreed. It has the same root as P2. |
| Q2 | Stands, RESIDUAL. | Agreed. Its remedy, adding `` <<~\E `` to `quotePrefixes`, adds one table entry. That is the right size. |
| Q3 | Stands, RESIDUAL. | Agreed. Fixing it is a one-line comment extension. |
| Q4 | Stands, RESIDUAL. | Agreed. |

## New

### P6: RESIDUAL. The C1 repair puts a ratchet figure and a change history into the live README

- **where:** `internal/chart/README.md`, the `forest.Readings` bullet, in the uncommitted working tree on `docs/stc-review`. The sentence is: "A string literal no longer adds to it: ... and that took `readings-collapsed` from 835 to 100."
- **evidence:** `git diff` in s-docs (the hunk quoted in the brief). `readings-collapsed` is a ratchet key in `testdata/ratchet/baseline.txt`. That key is the authority for the number, and nothing checks the README's copy of it.
- **grounds:** This is the same pattern as P2 and P3: a number that drifts, written into prose that nothing verifies. The next change that moves `readings-collapsed` makes the README wrong, and nothing will notice. "No longer" and "from 835 to 100" describe how the code got here, not how it stands. The commit 5e86e3ce and the #717 body already record that history. The sentence is also wordier than the claim needs.
- **remedy:** Use present tense, with no figure and no history. For example:

  > "Each string, heredoc and readline token is `THING` or `FUNC` by toke.c's rule, never both, so a string literal adds none. One token-table width resolve does not decide remains: a named sub's name reads as `BAREWORD` or `PRIVATEREF`, which does not change what the chart accepts."

  That is about 2 lines shorter. If perigrin wants the figure kept, point to the ratchet's `readings-collapsed` key instead of copying its value.

## Counts

Rows: 0 promoted, 0 withdrawn. New: 1 RESIDUAL (P6). Total this round: 0 BLOCKING, 1 new RESIDUAL. My round-1 rows P1 to P5 stand as RESIDUAL.

What I skipped: I did not wait for the s-docs `make test` result or check it. I assume no test reads the README's wording at that line.
