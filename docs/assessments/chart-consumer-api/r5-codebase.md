# Round 5, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `e6e5db29`, focused on `git diff 42329567 e6e5db29 -- docs/plans/` and checked against the code at the worktree (origin/pu in `internal/`). I also read the ledger's Round 4 section.

**Recommendation: accept.** I held no blocking findings coming into this round. I raise no new blocking finding and promote no residual. There are two new residuals, both for A's refinement.

## The two-way "maybe" (§5.2a; R6, promoted by A, which I had kept residual)

The new text says "maybe" runs both ways. While a feature is "maybe", the lexer emits both readings of every token it decides by that feature (`isa` and `class` included), and the `On`-only shortcut in `lex.go` is lifted in A.

**What else this had to reach, checked in the code:**

1. **The lexer's `On`-only decisions.** `grep` finds exactly two: `lex.go:195` (`plainIsa`) and `lex.go:329` (the `class` stash note). `lex.go:262` (`state`) already reads `On|Maybe`.
   - The text names `isa` and `class`, so it covers both.
   - Emitting both readings of `isa` is feasible. `plainIsa` only changes how the token is interned (`intern`, `lex.go:400-402`), so the token's terminal set can carry both, with no branch in the lattice.
2. **`resolve`'s readers of `Features`.**
   - `feature()` tests `Maybe` before `On` in every case (`resolve.go:439-455`). A two-way "maybe" therefore keeps both readings there without change.
   - `class` at `resolve.go:250` reads `On|Maybe`, which is also fine.
3. **Other readers of `Features` outside the lexer.** One misses the new invariant (residual N10 below).

**The perl side.** I didn't re-derive perl's behaviour for features an import turns off; that is P's lens.

**Verdict on R6.** Released: the fix landed where the code needs it. I had kept it residual in round 4, so I was not the one holding it.

## Compile-error refusals moved to `infer` (§5.3 A; H1)

**What the new text claims, checked:**

- **perl refuses all five at compile time** (perl 5.42.0, `perl -c -e`):

  | Input | perl 5.42.0 |
  |---|---|
  | `push();` | "Not enough arguments for push" |
  | `each();` | "Not enough arguments for each" |
  | `sub f($$){} f(1);` | "Not enough arguments for main::f" |
  | `++1;` | "Can't modify constant item in preincrement (++)" |
  | `sub sref(\$){} sref(1);` | "Type of arg 1 to main::sref must be scalar (not constant item)" |

- **The chart accepts all five.** I checked with the chart's own pipeline: `internal/chart/cmd/g7`, built to the scratchpad, which runs `load.Load` and then `forest.Parse` under the file's imports.
  - Each of the five is accepted.
  - The control, `my $x = (;`, is refused with `grammar`, which shows the probe can fail.
  - The text's examples are therefore accurate.

**What else this had to reach, checked:**

- **§5.2's rule-out.** It is consistent with the new text. A declared prototype (`CORE.tpm`'s for builtins) is a declared fact, so it rules a reading out. Where every reading is ruled out, the "none left" branch reports the error. Strict subs, by contrast, is reported without ruling anything out. The new sentence keeps that difference: "ruled out as §5.2 says; where every reading is, the error is reported".
- **G5.** The same code is reported, now by `infer` and not by the parser, so the analysis result is unchanged and no golden needs a reason. The ledger names the affected tests as `TestPSCCheckDiagnostics` and `TestRefusalIsReported`.
- **The conformance corpus.** It carries one refusal clause, `Refusal missing_operand`. Its three `parsent` cases are refused by the chart itself (2 precedence, 1 scope, per the evidence). No conformance case is therefore known to depend on a moved code, and the runner (`internal/conformance/run.go`) needs no `infer` input for the cases that exist. A's probe of every code settles this.
- **`++1` is not a prototype error.** "Can't modify constant item" is an lvalue check. `infer` needs an lvalue judgement for it, which neither `lower` nor `infer` has as a named check today. The text says "A's refinement probes every code to find them", which covers this as work. Not a defect in the decision.

## New residuals

### N10. Residual (§5.2a): one reader of `Features` tests `On` before `Maybe`
- **Where.** `hashScopes` in `internal/chart/forest/facts.go:1212-1218`, the oracle subject's hash scoping, returns `hashLexical` when `On` holds and only then checks `Maybe`.
- **Why it matters now.** Today `Maybe` and `On` are disjoint (`mayBeOn` sets `featureAll &^ f.On`). A two-way "maybe" may set both bits for a feature that is on and may be turned off, and then this code reads it as certainly on.
- **Consequence.** The oracle subject can commit where it should hedge, which would show as `oracle-wrong` on a file whose import turns a feature off.
- **For A's refinement.** It depends on representation. If maybe-off is represented by clearing `On` and setting `Maybe`, the code is fine as is. Either way, A should say which representation it uses and audit every `FeaturesAt` reader for it. The readers today are `resolve.go:249, 437` and `facts.go:1213`.

### N11. Residual (§5.2a): "both readings" for `class` is a stash note, not a token's terminal set
At `lex.go:329`, `class` decides whether the next word is added to `stashes`, the known package names that later decide `Foo->` readings. Stashes have no "maybe". So "emits both readings" for `class` means either a maybe-stash or adding the name unconditionally. A's refinement should choose one. It is a small decision, but it isn't the same mechanism as `isa`'s.

## Ledger residuals

- **None promoted.**
- **R2/H-R2** (the floor at sites a two-way "maybe" widens). Correctly sent to A's measurement. A two-way "maybe" can turn an EXACT site into WIDER, so it can lower `oracle-exact` against the 8,524 floor without anything being wrong.
- **N2** (the caching clause in the header). Still present (`grep -c 'Nothing is cached'` = 1). It's harmless, in its fourth round.

## Holds and releases

- **Held:** none.
- **Released this round:** none of mine were open. I agree with releasing R6 and H1 against the code.

## What I did not re-examine

- perl's behaviour for imports that turn features off, and the strict-subs wording. Both are P's lens.
- Every refusal code beyond the five probed.
- Chalk `script/`.
- Timings.
- The open chain.
- Paragraphs the diff didn't touch, beyond greps.
