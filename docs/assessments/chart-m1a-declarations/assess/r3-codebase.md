# Round 3, codebase participant (K): "M1a: the chart reads its own declarations"

**Recommendation: accept.** Revision assessed: `8f4504fa` (design revision 3).

The repair settles K6. Nothing in revision 3 is false against the code or against perl 5.42.0. Nine residuals go to refinement; none is promoted.

`8f4504fa` changes only `docs/` relative to `39ba09a6`, so earlier measurements stand. The one new check ran perl only; its fixture is in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/k-notes/r3/`.

## K6 = F1: settled

§5.5 now gives a position to every compile-time source and says a run-time `require` gives nothing. §4.2's pause falls at the same places, and §3 re-bases the bar for the run-time case. The three parts no longer conflict.

The rule matches perl 5.42.0 (`perl -MO=Deparse,-p`, with `x.pl` declaring `sub foo() { 4 }`):

| Source | perl reads `foo / 2` as |
|---|---|
| `BEGIN { require "./x.pl" } foo / 2;` | division by a call to `foo` (folded to a constant) |
| `require "./x.pl"; foo / 2;` | `'foo' / 2`: `foo` is undeclared at compile time |
| `BEGIN { require "./x.pl"; print foo / 2; … }` | a pattern, then a syntax error: inside the block the `require` has not run yet |
| `{ BEGIN { require "./x.pl" } } foo / 2;` | division by the call: the fact outlives the enclosing block |

So "from the end of the `BEGIN` block" is right, including that the fact is not block-scoped.

**What the re-base is worth.** Round 2's estimate stands: about 108 sites move from exact to no-answer when a run-time `require` of `test.pl` gives nothing (8,524 to 8,416; 109 files by a regex). §3's "each listed" makes that checkable.

## What revision 3 introduces

Nothing blocking. Two notes, both residual:

### K13. RESIDUAL (new): "reading the committed tables takes about 9 ms" is the read, not the load (§4.3)

- **Evidence:** round 1 measured 9 ms to read the eight table files (4.9 MB) and a further 44 ms to parse their 85,514 integers as text. No function loads the committed files into a `*grammar.Tables` today; `TablesDrift` compares text.
- **Grounds:** the sentence is true as written but reads as the load cost. In the committed text format the load is about half of G7's budget before the judgement data is added.
- **Remedy:** say 9 ms is the file read, and that the loader and its format are new work. This replaces K3, which the G7 ruling and §4.3 otherwise answer; I withdraw K3.

### K14. Folded into K8: `BEGIN` effects §5.5 does not name

§5.5 names a `BEGIN` block that requires a file or calls `import`. RD's `noteBeginEffects` (`use.go`) also reads a glob alias in a `BEGIN` block (`*name = \&other`), and marks `eval` and `do FILE` there as opening the symbol table. These are facts brought in at compile time under the same rule. No new row: K8 already lists them.

## Residuals carried, unchanged

K4, K5, K7, K8, K9, K10, K11 from `r1-codebase.md` and K12 from `r2-codebase.md` stand as written. With K13 that is nine.

- **K4** (each `CORE.tpm` edit the generator needs panics RD unless RD's reader changes with it) should be settled before refinement, with A2: it adds work in `internal/parse/operators.go` and the shared typed lexer that §5.4 reads as untouched.
- **K5** gains scope from revision 3: the pause now also falls at a `BEGIN` block's `}`, which is never a `safe()` checkpoint state for a nested block, so `Checkpoints` still cannot express it and the stepping entry point is new API.

## Not checked

- How many sites change when a call before its compile-time import stops reading as imported; `parse.Imports` carries no position.
- Whether the judgement `recognize.New` derives can be serialised, and what a binary load costs.
- Everything listed as not checked in rounds 1 and 2.
