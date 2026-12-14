# Round 4, participant G (fresh reader, resumed)

**Revision read:** `42329567`. I read the change since `43449354` (`git diff 43449354 42329567 -- docs/plans/`), checked it against the text around it in the full document, and read the Round 3 section of the ledger at `42329567`.

## Recommendation: accept

I release both of my blocking findings. I hold no blocking finding and raise no new one.

## Released

- **G1 (§5.1 against §8): released.** §5.1 now says "A tree in which every node has at most one reading: none only at a G8 node, which is marked unsettled (§8)", and the readings bullet says "at most one for a CST node". This matches §8's G8 node, which "holds no chosen reading", and §5.2's rule that tied readings are treated as survivors. Moving rule and children onto the reading (the answer to F5) keeps the interface consistent: a CST node with no reading has no rule and no children, so it is opaque, as §8 says. A builder now gets one invariant that holds everywhere it is stated.
- **G2 (§9 against §5.2a): released.** The §9 bullet now reads "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)". That agrees with §5.2a ("settle each 'maybe' in `resolve` … Nothing is injected into the lexer mid-lex") and with M1a §4.2. No text left in the subject asks for mid-lex injection: I grepped §9 and §5.3 for "lexer".

## Residuals checked

- **G3 (the builtin bundle version):** answered. The subject now says "`use v5.39` and later import (observed on 5.42.0)". That matches my 5.42.0 run (v5.38 does not import `true`, v5.40 does) and `load/exports.go`.
- **R6 (the ledger's candidate for promotion):** I do not promote it. The defect is real but narrower than the text it qualifies. Resolve-settling only works where the lexer produced both readings, which excludes `isa` and `class` (decided from `On`) and a feature an import turns off. I don't promote it, for two reasons:
  - **It does not make a builder build the wrong thing.** §5.2a's mechanism is correct for the readings the lexer emits. Each gap is fixed by extending what the lexer marks "maybe" (the upgrade path in lex.go's own shortcut comment), not by a different design.
  - **A gate catches it if it bites.** A miss would drop perl's reading from the forest, which G1 gates as `oracle-wrong` > 0.
- **G5 and G6:** still residual, and correctly routed to A's refinement.

## What I did not examine

- I re-read only the change and the text around it, not the whole document again.
- I ran nothing beyond `git diff` and the ledger read.
