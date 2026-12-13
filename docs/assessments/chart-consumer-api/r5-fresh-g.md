# Round 5, participant G (fresh reader, resumed)

**Revision read:** `e6e5db29`. I read the change since `42329567` (`git diff 42329567 e6e5db29 -- docs/plans/`), checked it against §5.2, §5.2a, §6, §8 and G5 in the full text, and read the Round 4 section of the ledger.

## Recommendation: accept

I hold no blocking finding and raise no new one.

## The two answers

### The two-way "maybe" (§5.2a): it holds together

**It closes R6.** Today `mayBeOn` (`lex.go`) only adds "maybe on". `isa` (line 195) and `class` (line 329) are decided from `On` alone. The new text makes "maybe" two-way and has the lexer emit both readings of every token a "maybe" feature decides. That puts perl's reading back in the forest in the cases R6 named.

**It stays inside M1a §4.2.** The lexer still decides nothing mid-lex from loaded facts: it emits both readings, and `resolve` settles them after loading. "Nothing is injected … nothing is re-lexed" still holds, and so does the §9 bullet about `resolve`.

**It agrees with "Maybe is left wherever the loader cannot say".** Where the loader can tag the module, `resolve` settles the feature. Where it cannot, both readings reach `infer`.

**Its cost is real but already recorded.** After any non-quiet `use`, a feature that is `On`, such as signatures under `use 5.42.0` in 216 chalk files, becomes "maybe" until `resolve` settles it. That widens the forest before settling. Where the loader reads the module, the tags settle it again. Where it cannot, both readings reach `infer`. Two figures can move:
- `oracle-exact` can fall. H-R2 records this, and A's refinement handles it.
- `readings-total` and the number of multi-reading sites can grow.

This is cost, not a wrong build, so it stays residual. One addition to H-R2 is worth carrying to A's refinement: §2 already concedes that the multi-reading width a resolved import leaves to `infer` is unmeasured, so measure it with the two-way "maybe" in place.

### The H1 refusal codes (§5.3 A): they hold together

**The prototype clause matches perl and §5.2.** "A reading a declared prototype contradicts is ruled out" applies §5.2's declared-fact rule. It is also what toke.c does: with `sub foo($)` declared before the site, `foo $x, $y` lexes as UNIOPSUB, so the list reading is not perl's.

**The report when every reading is ruled out is consistent.** That case is §5.2's "None left" with the error reported. It follows the same logic as the strict-subs ruling: report perl's own compile error, and never use it to prefer another reading.

**`++1` and `push();` are covered.** `++1` is not a prototype contradiction; with one reading it is simply a diagnostic `infer` reports with its code, which the first sentence of the change covers. `push();` is a contradiction of `CORE.tpm`'s declaration, which is a declared fact.

**It agrees with the rest of the design:**
- **G5:** the goldens keep their codes.
- **§6's anti-goal on silent choice:** a declared prototype is one of §5.2's rules.
- **"Inference never feeds a parse":** these are diagnostics only.

## What I did not examine

- I did not probe the five H1 inputs myself; I relied on H's probes.
- I did not measure how much the two-way "maybe" widens the forest.
- I ran nothing beyond `git diff` and the ledger read.
