# Round 4, participant A (architecture lens): chart-consumer-api

**Revision read:** `42329567` (branch `docs/chart-consumer-api`). I read `git diff 43449354 42329567 -- docs/plans/`, then re-read the whole live file.

**Recommendation: modify.** One blocking finding remains. I promote it from the residual that all five participants raised (R6 / F8 / N6 / G4 / P18). It can be fixed in a sentence.

## Findings I held

**A2, the hint-tag bullet in §9: released.** The bullet now reads "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)".

- That matches §5.2a ("settle each 'maybe' in `resolve` … Nothing is injected into the lexer mid-lex").
- It matches §5.3 A ("settling hints in `resolve`").
- A grep of the file finds no other "lexer gets / applies tags" wording.
- I set this bar; it is met.

**A17, the builtin bundle's version: released.** The text now says "`use v5.39` and later import (observed on 5.42.0)". I re-ran it on perl 5.42.0:

- `use v5.38; true` gives "Bareword not allowed".
- `use v5.39; true` and `use v5.40; true` both print `t`.

So the claim is true and names its perl version. My own round-3 fix, "v5.40", was itself wrong, and C's "v5.39" is right. I set the bar and am releasing against it.

**F5, which I promoted (rule and children per node): released.** §5.1 now gives each node a symbol, a span, an identity, its readings and marks.

- A reading is "a **rule** … and its **children** as a flat list". No per-node rule or children remain.
- The other mentions of children are consistent with that: §5.1 line 118 and §9 line 200 are both about whether children are reached by index or by accessor.
- G's companion fix makes a CST node hold "at most one reading: none only at a G8 node". That agrees with §8's "the CST node holds no chosen reading" at a G8 node.

**What the F5 edit could have broken.** I checked §5.2 ("Rules match on the grammar's symbols and rules"), §6's anti-goal on rule-position nodes, and §8's account of where a CST comes from. None of them assumes a per-node rule.

## Promoted to blocking: R6 / F8 / N6 / G4 / P18, the lexer's "maybe" state

**Where:** §5.2a, the hints bullet and the "Maybe" bullet.

**The text:**

- "The lexer marks a hint it cannot read as 'maybe', **as `featuresAfter` does today**; after loading, the module's hint tags settle each 'maybe' in `resolve`."
- "Those keep both readings and reach `infer`."

**Why a builder who follows it literally builds the wrong thing.** "As … today" tells the builder that the lexer needs no change. The code shows that today's "maybe" does not keep both readings in two cases.

1. **`isa` and `class`.** `lex.Map` decides both from `On` alone.
   - `isa`: `plainIsa = on.On&FeatureIsa == 0 && …` (`internal/chart/lex/lex.go:195`). The comment at `lex.go:193` records it as a shortcut: "an isa a BEGIN block or a module may turn on (Maybe) is refused where perl accepts it."
   - `class`: `prev == "class" && on.On&FeatureClass != 0` (`lex.go:329`).

   Under "maybe", perl's reading never enters the forest, so `resolve` has nothing to settle. After `use M` where `M`'s `import` turns either feature on, G1 ("perl's reading is always among the forest's readings") fails at every such site.

2. **An import that turns a feature off.** `mayBeOn` sets `f.Maybe |= featureAll &^ f.On` (`lex.go:451-453`). A feature already on can never become "maybe off". So a hint tag that turns one off, whether through `unimport` or a `no Module`, has no "maybe" for `resolve` to settle. §5.2a tags `->unimport(...)` explicitly, yet the stated mechanism cannot carry it.

Both gaps sit in the mechanism the decision prescribes. They are not implementation detail the decision leaves open, and G1 is where the result would surface: as a regression found after the work is built.

**Fix, one sentence in §5.2a.** "maybe" runs both ways (a module's `import` may turn a feature on or off), and wherever the lexer decides a token from a feature (`isa`, `class`) it emits both readings while the feature is "maybe". Lifting the `lex.go:193` shortcut is then A's work, and the "as `featuresAfter` does today" wording becomes "extending `featuresAfter`".

## The other residual rows

- **R2 (reopened).** The fix-up's marked sites may push the forest's `oracle-exact` below the absolute floor of 8,524. Still residual; I have no measurement showing it will happen. Re-basing on listed marked sites, as M1a does, remains my recommendation for A's refinement.
- **F10 / P17, F11 / G6, N7, N8, N9, G5, R5, R7, F12, R1 / N2, R3, R4, R-P15, F3.** All residual. Each concerns how A is refined or the wording, and none would make a builder build the wrong thing.
- **N7** comes closest. Ending a lexical export at its block is unassigned work, and `TestResolveLexicalImportEndLimit` pins the opposite behaviour. But §5.2a states the property, so A's refinement will meet that test as a test that moves.

## What I did not re-examine

- §2's tables and the evidence file.
- perl claims beyond the builtin bundle version, which I re-ran on 5.42.0.
- Whether any chalk or corpus module actually turns `isa` or `class` on through its `import`. The exposure in the promoted finding is shown by mechanism, not measured.

I ran no tests.
