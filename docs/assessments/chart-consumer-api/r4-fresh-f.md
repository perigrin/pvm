# Round 4, participant F

**Revision read:** `42329567`. I read the diff from `43449354` in `docs/plans/` and the ledger's Round 3 section, then re-grepped the live file for every sentence the edits should have reached.

**Recommendation: accept.**

**Released:** F7. **Held:** none. **Raised:** none. **Promoted:** none.

## F7: released

My bar from round 3 was "`use v5.39` and later (5.42.0)". §5.2a now reads "the builtin bundle `use v5.39` and later import (observed on 5.42.0)".
- That matches perl 5.42.0. `use 5.36.0` and `use 5.38.0` followed by `true` both fail with "Bareword not allowed", and `use 5.39.0` and `use 5.40.0` work.
- It matches `internal/chart/load/builtins.go`.
- It names the version, so it now meets §7's constraint.

No other sentence in the file cites v5.36 (grep).

## Checking that the other round-3 edits broke nothing

- **§9's lexer line.** It is now "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)". This agrees with §5.2a's "nothing is injected into the lexer mid-lex". My F9 is answered.
- **§5.1: rule and children now belong to a reading.** I grepped for every other use of "children" and "rule":
  - §5.1's builder note and §9 speak of reaching children "by index … or accessors named per rule". That still reads correctly per reading.
  - §5.2's "Rules match on the grammar's symbols and rules" is unaffected.
  - My F5 is answered.
- **CST "at most one reading, none only at a G8 node".** This agrees with §8: the CST node holds no chosen reading, is marked unsettled, is typed as the join, and is opaque to later passes.
  - It follows that a G8 node exposes no children. The cursor maps to the node's type, not to anything inside it, which is what "opaque, as a `Hole` is today" already implies.
  - Residual for A's refinement: say whether an editor cursor inside an unsettled node reports the join type.

## Ledger residuals

I read every Round 3 residual row. I promote none.

**R6 / F8 / N6 / G4 / P18** is the ledger's strongest candidate: settling in `resolve` misses `isa` and `class`, imports that turn a feature off, and `no Module`. It is not blocking by this round's test, which asks whether a builder would build the wrong thing. My grounds:
- Each gap exists today in the lexer: `plainIsa` reads `On` alone, and `featuresAfter` treats `no Module` as changing nothing.
- §5.2a's mechanism does not make any of them worse.
- A builder who follows §5.2a builds correct settlement of "maybe on". What remains are gaps in coverage, a known edge, not a wrong build.
- It belongs in A's refinement as a listed task: every lexer decision that reads `On` without `Maybe`, and every hint an import turns off.

The remaining rows (R2, R5, R7, F10/P17, F11/G6, F12, N7, N8, N9, G5) are implementation or wording, already routed.

## What I did not re-examine

- I did not re-verify paragraphs unchanged since round 3 beyond the greps above.
- I did not re-run any perl beyond confirming F7's versions in round 3.
- I ran no ratchet, oracle or tests.
