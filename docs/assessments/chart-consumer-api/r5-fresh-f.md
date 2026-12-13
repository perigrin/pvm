# Round 5, participant F

**Revision read:** `e6e5db29`. I read the diff from `42329567` in `docs/plans/` (§5.2a's hint-scoping bullet and §5.3 A's Delivers cell) and the ledger's Round 4 section, then re-read the paragraphs each change touches: §5.2 and §5.2a in full, G5, G8, §5.3's "Between A and B", and §8.

**Recommendation: accept.**

**Held:** none. **Raised blocking:** none. **Promoted:** none. **New residual:** F14.

## Answer 1: the two-way "maybe" in §5.2a holds

What it had to change, and whether it did:

- **Every token the lexer decides by a feature.** The subject now names `isa` and `class` and says the `On`-only shortcut is lifted in A. In `lex.go` the lexer reads `On` alone in three places:
  - `plainIsa`;
  - the `class` stash note in `note`;
  - `typedClass`'s `state` test, which already reads `On|Maybe`.

  So `isa` and `class` are the whole list. "Every token it decides by that feature" covers them.
- **Whether "both readings" is possible without re-lexing.** The lattice is linear, so this needs every tracked feature to change a token's terminal class and never its segmentation.
  - The lexer tracks these features: isa, signatures, try, defer, class, state, switch, current_sub, fc, evalbytes, keyword_any and keyword_all (`lex.go` constants; `resolve.go`'s `featureOf`).
  - All are keyword-class choices except signatures, which `resolve` already reads two ways (`fs.Maybe&lex.FeatureSignatures`, `resolve.go`).
  - None changes segmentation, so "nothing is re-lexed" stays true.
  - The segmentation-changing features (`bitwise`, `apostrophe_as_package_separator`) are not tracked at all. That is residual P7, unchanged.
- **Whether `resolve` reads "maybe" symmetrically.** `resolve.go` keeps "what either gives it" for a keyword under `Maybe`. A feature that was `On` and is now "maybe off" just moves from `On` into `Maybe`. `resolve` has no notion of direction, so §8's "where `resolve` cannot tell (`fs.Maybe` …) it keeps both" still holds word for word.
- **§5.2a's "Maybe is left wherever the loader cannot say" bullet.** It is consistent: an unreadable module now leaves both directions open.

## Answer 2: H1's refusal codes in §5.3 A hold

- **The perl claims are true on 5.42.0** under `perl -c`:

  | Input | perl 5.42.0 |
  |---|---|
  | `push();` | "Not enough arguments for push" |
  | `each()` | "Not enough arguments for each" |
  | `f(1)` under `($$)` | "Not enough arguments for main::f" |
  | `++1` | "Can't modify constant item in preincrement" |
  | `sref(1)` under `(\$)` | "Type of arg 1 to main::sref must be scalar" |

  I did not re-probe the chart's acceptance; that rests on H's probe.
- **Consistency with §5.2.** A declared prototype is a "declared fact" under §5.2, which rules a reading out. "Where every reading is [ruled out], the error is reported with its code" is §5.2's none-left branch.
  - The added "as strict subs is" refers only to the reporting, not to the ruling-out, since §5.2 says a strict error rules nothing out.
  - That phrase could be read as equating the two, but §5.2 is explicit, so a builder would not build differently.
- **Consistency with G5.** The codes keep their names and move from parse to `infer`. A golden that carries `call_arity` changes at most in where the diagnostic is produced, not in what `psc check` prints.
- **Consistency with the "between A and B" paragraph.** That paragraph is about refused input. These inputs are accepted by the chart, so they are not affected.
- **Conformance.** §2 says the corpus's 3 refused cases are refused by perl too, and the other 267 are accepted. No `parses` case is a perl compile error of this kind that the re-keying would flip. I did not re-check every mdtest case.

## New residual

**F14: the two-way "maybe" has an unnamed cost after an unreadable module.**
- **Before:** after `use v5.36; use Not::Installed;`, `On` features stayed `On`.
- **Now:** signatures, `isa`, `try` and the rest become "maybe off" too. Every later `sub f ($x) {…}` reaches `infer` as signatured or traditional, and those readings disagree on the analysis, so each is a G8 diagnostic.
- This is correct about perl, so it is not a defect. But for a `psc` user whose dependencies are not on the loader's path (C5: `psc` passes a nil project index today), it can mean a diagnostic on every sub.
- → Measure with R2 / H-R2 at A's start: G8 count on chalk and T1 with one dependency made unreadable. If the count is large, the choice (treat "maybe off" from an unreadable module as rare, or keep it) is perigrin's.

## Ledger residuals

I read Round 4's rows (R2 / H-R2, N2, F13, H-R1 to H-R5). I promote none. Each is A's measurement or refinement work, or header wording.

## What I did not re-examine

- I did not re-read paragraphs unchanged since round 4 beyond those listed above.
- I did not re-probe the chart's acceptance of the five H1 inputs.
- I ran no ratchet, oracle or tests.
