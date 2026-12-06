# crochet:review r2: quality lens (prefix Q)

I read `r1-coverage.md`, `r1-ponytail.md` and `r1-quality.md`, and the C1 repair: the working-tree diff of `internal/chart/README.md` in `/home/user/pvm/.claude/worktrees/s-docs`, which is uncommitted.

**I promote nothing to BLOCKING, and I have no blocking findings.** One finding is new, Q5 (RESIDUAL), and it is about the repair's wording.

## Row by row

| Row | Stands? | Note |
|---|---|---|
| C1 | **The repair settles it, subject to the `make test` result.** | The false clause, "a string literal reads as `THING` or `FUNC`", is gone, and the new text agrees with line 1292 and with `TestStringTokenHasOneClass`. `grep -n "string literal" internal/chart/README.md` finds only the repaired sentence. No other passage claims the dual width: I also searched for "admit both", "both THING" and "THING and FUNC". The figure "835 to 100" matches the `baseline.txt` diff, and the README already records moves this way ("`tdt-unseen` from 860 to 915", line 1144). The repair is not committed yet. I cannot see the `make test` result, which CLAUDE.md requires because this README is test data. The settlement holds only once that run passes and the commit lands. One wording point is raised as Q5. |
| C2 | Stands, RESIDUAL. | I agree. Sets equal to NoPrune's, item for item, imply the same `Build` input today. |
| P1 | Stands, RESIDUAL. | I would not take the remedy as written. The end-to-end cases also cover the lexer's real token text, for example that `internal/lexer` emits `<<>>` as Readline rather than HeredocOpen, and the whole opener text for `<<~'E'`. `quotePrefixes` feeds hand-written text, so it cannot catch those. Duplication there is cheap insurance. The raiser may still want to trim the cases that differ only in body text. |
| P2 | Stands, RESIDUAL. | Same root as Q1. P2 covers the prose ids and Q1 the observer names. One follow-up should fix both. |
| P3 | Stands, RESIDUAL. | Agreed: `len(before)` already carries what the narrowing tests need. |
| P4 | Stands, RESIDUAL. | |
| P5 | Stands, RESIDUAL. | It goes with the known `checkPinned` item. |
| Q1 | Stands, RESIDUAL. | See P2. |
| Q2 | Stands, RESIDUAL. | P's round-1 note ("the explicit returns keep it independent") is right for `"…"` and heredocs. On readline it does not hold: the regex there is `IsReadlineTerm`'s rule restated. |
| Q3 | Stands, RESIDUAL. | The coverage lens's observation (the quote-likes Known limits list in the README names neither limit) adds a second place where the `<Foo'Bar>` and non-ASCII readline limits could be recorded. Its remedy: add both to that list when the `shortcut:` comment is extended. |
| Q4 | Stands, RESIDUAL. | |

## New

### Q5: RESIDUAL. "One token-table width … remains" claims a count that was not measured

- **Where:** `internal/chart/README.md`, the `forest.Readings` bullet, in the working tree of `s-docs`. The new sentence reads: "One token-table width resolve does not decide remains: a named sub's name reads as `BAREWORD` or `PRIVATEREF`".
- **Evidence:** I read the diff and searched the README for other widths. Nothing in the delivery, the runner logs or the gate report counts the undecided token-table widths. The repair removed one of the two that the old text named. It did not establish that only one is left. The old text had also said "most of the ambiguity" was those two, which never claimed there were only two.
- **Grounds:** The brief says the repair "makes no unmeasured claim about what makes up the remaining 100". This sentence makes no claim about the composition of the 100, but it does make an exclusivity claim ("one … remains"), and nothing measured supports it. This is a small form of C1's own defect: a live sentence a later change could falsify silently.
- **Remedy:** Drop the count, for example: "A named sub's name still reads as `BAREWORD` or `PRIVATEREF`, a width resolve does not decide, and it does not change what the chart accepts." Make the change in the same uncommitted commit, then rerun `make test`. The README is test data, although a prose-only change cannot move a test.

## Counts

0 BLOCKING; 12 RESIDUAL in play (C2, P1 to P5, Q1 to Q5). My own: Q1 to Q5, all RESIDUAL.

What I skipped: I did not wait for or rerun `make test` on `docs/stc-review`. The C1 settlement depends on its result.
