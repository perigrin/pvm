# assess round 2 — architecture (prefix A)

**Recommendation: modify.** Revision assessed: `e3e9cd8a` (revision 2).

The four round-1 blocking rows are settled in substance. One blocking row remains, and it is trivial and partly my own doing: a count the repair copied from my round-1 report is wrong (A11). Fix that number and I recommend accept. Residuals: A2–A10 stand unchanged, plus two new ones (A12, A13).

## Round 1's blocking rows

| Row | Settled? | Why |
|---|---|---|
| K1 | Yes | §6 now reads 36 and 27; the rows sum to 36. |
| K2 | Yes | §1 is qualified, §2 says the accuracy rows use RD's scope, G1 requires "the chart's scope derived without RD", M1 carries the work. No conflict with the README's layering ("the forest never loads a module"; the caller supplies `Scope`), provided the loader stays a caller of the forest. |
| K3 = D1 | Yes | The ruling is quoted exactly ("Make a new parser based on the existing chart parser to parse the tpm files"). A second grammar on the engine fits the code: the recognizer and forest are grammar-generic (the toy grammars; README "The forest": "Over other tables `recognize.New` judges nothing"). "Must not depend on the tables it generates" answers the bootstrap. The `.tpm` grammar's form is rightly left to the builder. |
| A1 | Yes, with A11 | "Where a reading is fixed" names the three places, says declarations must reach the lexer, and states the limit at a lexer-fixed marked site. Each cited README passage says what the design says it says. The count in the `tdt-mismatch` clause is wrong (A11). |

## Findings

### A11 — BLOCKING (factual, trivial) — §4.2 "Resolve, after the chart"

**Claim.** "`tdt-mismatch` 0, excluding the 122 lexer-rooted and 51 override tokens the README lists".

**Evidence.** At `e3e9cd8a`, `grep -vc '^#\|^$'` gives 122 for `internal/chart/testdata/tdt/lexer-rooted.txt` and **48** for `overrides.txt`. 51 is the file's line count, comments included. My round-1 report gave 51; that was my error and the repair carried it over. The README does not list either number: its one count for `lexer-rooted.txt` is 97 (ratchet contract, "The lexer lists"), a different population.

**Grounds.** Same standard as K1: a count stated about the evidence is false.

**Remedy.** "48 override tokens", and cite the files, not the README, for the counts. Or drop the counts and name the two lists.

### A12 — RESIDUAL (new, from the repair) — §4.2 first bullet against §5 M1

§4.2 now says declarations "must reach the lexer", which runs before the chart. M1 says "the chart finds a file's own `use` statements and imports". Read together they are circular: the lexer needs the imports that the chart finds from the lexer's tokens. perl breaks the circle by interleaving, which §4.3 declines. A way out exists in the code: chart/lex already reads `use` statements before recognition, for features and `isa` (README "Scope-decided words": "chart/lex's, which reads `use` statements"; `Stream.FeaturesAt`). Say which stage finds `use` for the lexer, or leave it to M1 by name.

### A13 — RESIDUAL (new, from the repair) — §4.2 "The chart lexer, before the chart"

Segmentation is decided by `internal/lexer`, the lexer RD also uses, not by chart/lex, which only maps tokens to terminal sets (README "The thin chart/lex"). Name it. Feeding it declarations changes a package outside `internal/chart` that governing §11 keeps read-only, so it belongs in A2's supersession list. The §4.2 table's "applied using what the parser expected at that position, read from the chart's own state" cannot hold for a lexer-fixed site: the lexer runs first and has its own PL_expect machine.

## My round-1 residuals

A2–A10 stand as written; revision 2 answers blocking rows only, as the brief says. None promoted. Three overlap other raisers' rows and are best closed in the decision text with them:

- **A2** (supersession unstated) with D3(b): G3 replaces the 10 ms p99 target of spec §6.10.1 and governing §13 without naming it. Add `internal/lexer` to the list (A13).
- **A3** (unmarked calls: 50/100 ms, 5×) with D3(b).
- **A8** (positional declarations against "File-wide for now") with K12.

## Other raisers' residual rows

Read all of K4–K12 and D2–D10. No promotion from this lens. K4 is closed by the rebase: `CORE.tpm` at `e3e9cd8a` reads `isa :infix(ISA) :equiv(<)`. I agree with direction that D2, D3 and D4 belong in the decision, not refinement.

## Not checked

`readDeclaration` and `resolver.read` as the repair cites them, beyond `newParser(src, res, true)` in `internal/parse/declarations.go`. No test was run this round; the counts are from `git show e3e9cd8a:` and `grep`.
