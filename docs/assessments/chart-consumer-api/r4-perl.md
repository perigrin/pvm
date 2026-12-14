# Round 4, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `42329567`. I read the diff `43449354..42329567 -- docs/plans/` and the ledger's Round 3 section at that revision. I also grepped the whole file for every remaining mention of "lexer", "exactly one", "v5.3", "rule" and "children".

**Recommendation: accept.** I release both blocking findings I held (P11 narrowed, P16). I raise no new blocking finding, and I do not promote P18.

I set both bars myself, so I state what else each fix had to change before releasing it.

## P11 (narrowed): released

**Bar.** §5.2a named `use v5.36` as importing the builtin bundle, which is false on 5.42.0.

**What else the fix had to change.** It needed nothing else. No other line in the subject names a bundle version. A grep for `v5.3` at `42329567` finds only the corrected line.

**The fix.** The text now reads "the builtin bundle `use v5.39` and later import (observed on 5.42.0)". It also names the perl version, as §7 requires.

**Re-run on perl 5.42.0**, `use V; my $x = true;`:

| `V` | Result |
|---|---|
| `v5.38` | `Bareword "true" not allowed while "strict subs" in use` |
| `v5.39` | `[1]` |
| `5.039` | `[1]` |
| `5.039000` | `[1]` |

This matches the loader's `builtinBundle` in `internal/chart/load/builtins.go`. The lexical-export clauses were re-proved in rounds 2 and 3 and are unchanged:

- they end with the block;
- they are bound to no package;
- `export_lexically` behaves the same way.

## P16: released

**Bar.** §9 left "how the lexer gets a module's hint tags from the loader at a `use`", which contradicts §5.2a's "nothing is injected into the lexer mid-lex".

**What else the fix had to change.** Every other place that hands tags to the lexer had to go. At `42329567` the lexer is mentioned in two places only:

- §5.2a: it marks "maybe" and nothing is injected.
- The non-goal: a lexer rule fixed as a bug fix.

§5.3's row for milestone A says "settling hints in `resolve`". None of these contradicts §5.2a.

**The fix.** §9 now reads "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)", which is consistent with §5.2a.

## P18 (ledger R6 / F8 / N6 / G4 / P18): not promoted

**The test.** Would it make a builder build the wrong thing?

**What it covers.** Three cases, all observed on 5.42.0 in round 3:

- an import that turns a feature off;
- a `no Module` whose `unimport` turns a feature on;
- `isa` and `class`, which the lexer decides from `On` alone.

In each case a literal builder reproduces `featuresAfter`'s one-directional "maybe". The forest would then lack perl's reading at that construct.

**Why it stays residual.**

1. Each is an edge of a stated mechanism, not a false statement. The `isa` gap is already a recorded shortcut in `lex.go`.
2. None of the three occurs in chalk or T1 as far as I found.
3. A forest that lacks perl's reading is exactly what G1's gated "`oracle-wrong` 0 over the forest" catches. The decision therefore already forbids the wrong outcome, even though it does not spell out the mechanism.

It is still the strongest residual. A's refinement should state two things: that "maybe" holds in both directions (including `no Module`), and that a lexer-gated feature yields both lexings under "maybe".

## Edits checked for breakage (outside my lens, read for consistency)

- **F5:** rule and children now belong to a reading. §5.1's "Whether children are reached only by index…" and §9's matching bullet still read correctly against that.
- **G1:** "at most one reading, none only at a G8 node". This agrees with §8's unsettled G8 CST node, and with the anti-goal, since a G8 node is not a silent choice.

## Other residuals

No other row is promoted.

- **P17 / F10** (the scope of the strict-subs report) stays with A's refinement. It scopes perigrin's ruling and does not contradict it.
- **N7** (the lexical-export end against `TestResolveLexicalImportEndLimit`) is A's work, now that the subject states the requirement.

## What I did not re-examine

§5.3's editor text, §5.4, G2 to G7, and the "Supersedes in part" list. I did not run the chart or the oracle.
