# crochet:review round 1: over-engineering lens (prefix P)

Subject: `git diff 67a74bec b938783f` in `/home/user/pvm/.claude/worktrees/s-review` (b938783f). I only read; I ran nothing heavy and mutated nothing.

**No blocking findings.** The production change is small and reuses what the codebase already has:
- `lex.prefix` gets one new `case`, and two small helpers (`constantDoubleQuote`, `constantHeredoc`).
- It reuses `parse.IsReadlineTerm` instead of writing a new readline rule.
- `grammar.ConstantString` is `'\''`, the prefix `'…'` already has. That merges a constant `"…"` into the existing `'…'` THING class, so `perly.go` ends up one class line shorter.
- `tokens.txt` and the goldens are generated output.
- `holdsReduce` went from 5 lines to 1 because it now delegates to the shared `holdsFrom`.

Not findings:
- **The regexp extension of `refPrefix`** (`refConstDblQuote`, `refConstHeredoc`, `refReadline`, and the two early returns) can look like a duplicate of `prefix`, but it is needed. `refPrefix` is the independent reference that `TestInternMatchesReference` (intern_test.go:329) checks keys against. If it fell through to `prefix` for these tokens, it would agree with `prefix` by construction. The explicit `return 0` and `return '"'` lines are what keep it independent.
- **The three items the brief already lists** (`<Foo'Bar>`, `checkPinned`'s unused `pinnedLHS`, and `pinLattice` repeating the terminal-set pattern of `lhsLattice` and `opLattice`). I do not promote any of them.

Deletable lines across all findings: about 15, all in tests or comments. None are in production code.

---

### P1: RESIDUAL. The end-to-end class test repeats the lexer prefix table case for case

- **where:** `internal/chart/port_quote_likes_test.go` `TestStringTokenHasOneClass`; `internal/chart/lex/intern_test.go` `quotePrefixes` and `TestQuotePrefixFollowsToke`.
- **evidence:** I read both case lists in the diff. 19 of `TestStringTokenHasOneClass`'s 21 forms have the same text in `quotePrefixes`. Examples: `"a b"`, `"a\"b"`, `"é"`, `'…'`, `q`, `qq`, `<<'E'`, `<<\E`, `<<~'E'`, `<<"E"`, `<<E`, `<<~E`, `<FH>`, `<$fh>`, `<>`, `<<>>`, `<*.c>` and `<$x[0]>`. The lexer test already pins every text-to-prefix mapping against both `prefix` and `refPrefix`.
- **grounds:** The chart test adds one thing: the class declarations in `perly.go` map each prefix value to exactly one of THING or FUNC. That property needs one case per (kind, prefix) pair, not every text variant:
  - Quote: ConstantString, `"`, `q`, `Q`
  - HeredocOpen: ConstantString, 0
  - Readline: ConstantString, 0

  The other cases re-test the lexer's text rule through a slower path. When that rule changes, two tables have to change together.
- **remedy:** Cut the chart test to one form per (kind, prefix) pair, about 8 forms. That deletes about 3 lines of case literals. Leave the text-level cases in `quotePrefixes`.

### P2: RESIDUAL. The prose names a table set id that drifts, with a history note beside it

- **where:** `internal/chart/forest/feasibility_test.go`, the comment above `TestFeasibilityNarrowedMixedSets`; `internal/chart/README.md` around line 3439.
- **evidence:** The diff rewrites both places to "set 1624 (1626 when the set-1626 observers were named)". The test's own comment says the set "is named by its members and rule, so a renumbered table cannot pass by coincidence". `cmd/ratchet/set1626_test.go`'s `newPairObserver` also finds the set by its members (`for id, members := range tab.TerminalSets`), not by id.
- **grounds:** Nothing checks the number. It changed in this delivery and will change at the next regeneration that adds or removes a set. The parenthetical exists only to explain why the number no longer matches the observer names. Each regeneration adds another sentence to maintain.
- **remedy:** Name the set by its members, `{HASHBRACK, PERLY_BRACE_OPEN}`, in both places, and drop the id and the parenthetical. That deletes about 2 lines in each place.

### P3: RESIDUAL. The set count `1878` is written into three tests and the README

- **where:**
  - `internal/chart/forest/feasibility_test.go` `TestFeasibilityNarrowedMixedSets`
  - `internal/chart/narrow_test.go` `TestNarrowLeavesCommittedTerminalSetsUnmutated`
  - `internal/chart/precedence_test.go` `TestRefereeSingletonSetIdsOutsideCommittedTables`
  - their doc comments, and `README.md`
- **evidence:** The diff changes `1880` to `1878` in 10 places: three assertions, three error strings, three comments, and the README.
- **grounds:** Two of the tests compare the tables before and after narrowing (`slices.EqualFunc(..., before, ...)`). That comparison already proves that narrowing did not grow the tables. The literal count adds only a pin on the table's size, and `tokens.txt` and the feasibility test already pin that. This is not new in this delivery, but this delivery paid the cost of it. Every token-class change costs another edit in ten places.
- **remedy:** As a follow-up, keep the literal in `TestFeasibilityNarrowedMixedSets` only. In the two narrowing tests, compare against `len(before)`. That removes about 4 literal edits per future regeneration.

### P4: RESIDUAL. Two adjacent comments tell the same story about how the no-precedence golden was rewritten

- **where:** `internal/chart/recognize/setdigest_test.go`, the comment on the `setDigestNoPrecedencePath` var and the comment on `TestSetDigestNoPrecedenceGolden`. `internal/chart/lex/map_test.go` adds a third telling of the same history above `mapHashes`.
- **evidence:** Both setdigest comments say the file began as e3432c0f's and was rewritten by hand when string tokens were split. They are a few lines apart.
- **grounds:** One telling is enough. The var comment, which cites 112e, is the better place for it. The repeated narrative makes the test comment run past 120 columns, and it is history that the commits d17e1f6d and af88d216 already record.
- **remedy:** Keep the var comment. Cut the test comment back to "equal testdata/set-digest-noprecedence.golden; nothing regenerates it …". That deletes about 2 lines.

### P5: RESIDUAL. `pinnedLHS` is a type that exists only to return three values

- **where:** `internal/chart/recognize/judge_test.go`: `pinnedLHS`, `pinToy`, `checkPinned`.
- **evidence:** `checkPinned` never reads `pt`; that is the known item. The two tests use `pt.tab`, `pt.p` and `pt.l` once each. The struct and its comment take 9 lines.
- **grounds:** This extends the known unused-parameter item rather than repeating it. Once `checkPinned`'s parameter is dropped, the named type and its three-line doc comment do nothing that `tab, p, l := pinToy(...)` would not.
- **remedy:** Return `(tab, p, l)` from `pinToy` and delete the type. That deletes about 6 lines. Do it when the known `checkPinned` item is fixed.

---

What I skipped: I did not judge the correctness of `constantDoubleQuote`, `constantHeredoc` or `refReadline` against `parse.IsReadlineTerm`; other lenses own correctness. I did not run any tests, and I did not check the regenerated `tokens.txt` or the goldens line by line.
