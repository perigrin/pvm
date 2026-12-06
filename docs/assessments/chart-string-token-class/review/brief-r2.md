# crochet:review: chart-string-token-class, round 2

All three round-1 reports are in this directory: `r1-coverage.md` (C), `r1-quality.md` (Q) and `r1-ponytail.md` (P). Read all three.

## Round 1's rows

| Row | Class | Short |
|---|---|---|
| C1 | BLOCKING | the README's `forest.Readings` bullet still names a string literal as a THING-or-FUNC ambiguity |
| C2 | RESIDUAL | `01a2481e`'s step 1 forest assertion is met by implication; `checkPinned` never calls `Build` |
| P1 | RESIDUAL | the end-to-end class test repeats the lexer prefix table case for case |
| P2 | RESIDUAL | prose names a table set id that drifts, with a history note beside it |
| P3 | RESIDUAL | the set count `1878` is written into three tests and the README |
| P4 | RESIDUAL | two adjacent comments tell the same story about the no-precedence golden |
| P5 | RESIDUAL | `pinnedLHS` exists only to return three values |
| Q1 | RESIDUAL | "set 1626" names now refer to set 1624 |
| Q2 | RESIDUAL | `refPrefix`'s readline side restates `IsReadlineTerm`, shortcut included |
| Q3 | RESIDUAL | the `<Foo'Bar>` limit is not in the code's `shortcut:` comment, though the PR says it is |
| Q4 | RESIDUAL | the no-precedence golden was regenerated from the code it pins |

## The C1 repair

C1 is repaired on branch `docs/stc-review` (worktree `/home/user/pvm/.claude/worktrees/s-docs`). Its `make test` is running, and the fix is not yet committed. Read the working-tree file `internal/chart/README.md` there, in the `forest.Readings` bullet, around line 2675. The sentence now says:
- a string literal no longer adds to collapse ambiguity, because each string, heredoc and readline token is THING or FUNC by toke.c's rule;
- that took `readings-collapsed` from 835 to 100;
- the named-sub `BAREWORD`/`PRIVATEREF` width remains, and it does not change what the chart accepts.

It makes no unmeasured claim about what makes up the remaining 100.

## This round

1. Read every row above, not only your own. For each, say whether it stands and, for C1, whether the repair settles it.
2. You may **promote** any row to BLOCKING, with grounds.
3. Only the raiser of a row may **demote** or withdraw it.
4. Raise anything new, including anything the repair introduced.

Write your report to the path your dispatch names. Your final reply is only the path and one line giving the number of findings by class.
