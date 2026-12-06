# crochet:review: chart-string-token-class

**Outcome: passed at a fixed point in round 2.** One blocking finding was raised (C1) and repaired on this branch. All three participants agreed that the repair settles it, and none promoted a row. Fourteen residuals go to the postmortem.

- **Subject:** `git diff 67a74bec b938783f`. That is 19 files, almost all of it the regenerated `tokens.txt` table, arriving as PRs #716 and #717.
- **Spec:** there is no decision document. The spec is perigrin's 2026-11-28 ruling for option B (toke.c's rule), the two issue bodies, the 2026-12-05 sequencing ruling ("Prune first (Recommended)"), and finding Q1 of the `chart-prune-at-recognition` review. perigrin ruled on 2026-12-06 that step 2's missing ambiguity probe is not a finding: "Don't worry about an ambiguity probe right now".
- **Gate run:** 2026-12-06, by the orchestrator of execute run `b4c2`. It was not backfilled: execute ran in place, and this gate ran after it.

## Participants

Each lens was dispatched to a fresh participant on opus. Each round-1 participant was resumed for round 2, and all three reported in both rounds.

| Lens | Prefix | Round 1 | Round 2 |
|---|---|---|---|
| Coverage: spec, criteria, live documents | C | 1 blocking (C1), 1 residual | C1 settled by the repair; 0 promoted; new C3 |
| Quality: paad:agentic-review's taxonomy, applied inline | Q | 0 blocking, 4 residual | 0 promoted; new Q5 |
| Over-engineering: ponytail:ponytail-review, applied inline | P | 0 blocking, 5 residual | 0 promoted; new P6 |

## C1, the blocking finding, and its repair

- **The finding.** `internal/chart/README.md`'s `forest.Readings` bullet still named "a string literal reads as `THING` or `FUNC`" as a main source of collapse ambiguity. The delivery made that false.
- **The repair.** The sentence now says that each string, heredoc and readline token is `THING` or `FUNC` by toke.c's rule, never both, so a string literal adds nothing to that ambiguity. The named-sub `BAREWORD`/`PRIVATEREF` width is still named.
- **Folding in round 2's findings.** C3, Q5 and P6 were each about the wording of the first draft of this repair:
  - C3: the antecedent was unclear;
  - Q5: it claimed, without measurement, that this was the only width left;
  - P6: it copied a ratchet figure and gave a history in a live document.

  The committed text takes all three remedies. Each raiser had classed its row RESIDUAL, and no round was held open on them.
- **Committed** with `make test` passing, as CLAUDE.md requires, because the README is test data.

## Live documents

`CLAUDE.md` is not falsified. `internal/chart/README.md` was falsified at C1 and is repaired here. The diff's own README edits (the quote-likes paragraph, the key description, and the set count and id) are true, apart from the drifting set id that P2 and Q1 note.

## Residuals carried

| Id | Residual | Disposition |
|---|---|---|
| C2 | `01a2481e`'s step 1 asks for a forest assertion. `checkPinned` checks the chart's sets against NoPrune's but never calls `Build`, so the forest property holds only by implication. | postmortem |
| Q1 / P2 | Prose and test messages name "set 1626", which is now set 1624. The id drifts with every table regeneration. | postmortem: name the set by its members |
| P3 | The set count `1878` is written into three tests and the README. | postmortem |
| Q2 | `refPrefix`'s readline side restates `IsReadlineTerm`, shortcut included, so it is not independent there. `<<~\E` is missing from `quotePrefixes`. | postmortem |
| Q3 | `<Foo'Bar>` (perl's default apostrophe package separator) is classed FUNC, and the `shortcut:` comment does not name the case, though #717's body says it does. No corpus key moves. | postmortem |
| Q4 | `set-digest-noprecedence.golden`, "never regenerated", was rewritten from the code it pins. Any token-table change forces that. | postmortem |
| P1 | `TestStringTokenHasOneClass` repeats `quotePrefixes` case for case. | postmortem |
| P4 | The history of the no-precedence golden is told in three comments. | postmortem |
| P5 | `pinnedLHS` exists only to return three values. With the unused `checkPinned` parameter (already known), about 6 deletable lines. | postmortem |
| C3, Q5, P6 | wording of the C1 repair's first draft | folded into the committed repair |

The over-engineering lens counts about 15 deletable lines, all in tests and comments; none are in production code.
