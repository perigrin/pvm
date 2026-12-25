# Consumer-API amendment: a missing module does not end the reading

**Status:** accepted, 2026-12-25, by perigrin directly ("Yes", asked "Do you approve that wording?"), on `7bf128af6`. Before acceptance: proposed, 2026-12-25.

**Amends:** `2026-12-13-chart-consumer-api-design.md`, §5.2a: the sentence quoted in §1.

**Ruling.** perigrin's, 2026-12-24, recorded in `docs/assessments/chart-precedence-v2/rulings.md`. Asked "When a module isn't installed, should psc still check the rest of the file?": "Yes".

## 1. What the design says now

"A module perl cannot locate is perl's compile error at the `use` […], so the loader reports that error there and the file is refused as perl refuses it; until B's recovery that is the file's only diagnostic."

## 2. What it becomes

- The loader reports perl's error at the statement, one for each module or file a statement cannot locate (`use parent 'Nope', 'Gone'` has two), and the check still fails.
- The rest of the file is read as after any import that is not followed. What the module would have brought is a gap at the statement.
- Which `@INC` is searched and that a `.tpm` locates a module stand. So does when a miss is an error: only where the whole `@INC` is known, except that a `./` or `../` file the working directory does not hold is one whatever `@INC` holds.

The loader's other two compile errors at an import, a pragma's version that is too low and a list `use autouse` refuses, are reported in the same way, and the rest of the file is read. The refused list is a gap too. The pragma's version is not: the pragma is applied as if its version were enough, so `use strict 99;` turns strict on.

## 3. What stays open

- A loaded module that cannot locate one of its own is a gap at the `use` that loads it, not an error, though perl may die there.
- A word the missing module may have declared is read as any undeclared word, so the chart can still refuse the file for it (the issue "Accept a word or feature that an unread import may have supplied, with a gap").
- An error after the first supposes that the missing module would not have changed `@INC`.
