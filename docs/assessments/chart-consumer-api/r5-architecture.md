# Round 5, participant A (architecture lens): chart-consumer-api

**Revision read:** `e6e5db29`. I read `git diff 42329567 e6e5db29 -- docs/plans/`, then re-read §5.2a and §5.3 in full, and the paragraphs that cite them.

**Recommendation: accept.** I hold no blocking finding and raise none.

## What I held

### R6 / F8 / N6 / G4 / P18, which I promoted in round 4: released

**What the fix had to do:**
- make "maybe" two-way, so that a hint which may turn a feature off has a "maybe" too;
- make the lexer emit both readings of any token it decides by a feature while that feature is "maybe", `isa` and `class` among them;
- assign the lifting of the `On`-only shortcut to a milestone;
- leave §5.2a's "Those keep both readings and reach `infer`" true, without bringing back a lexer that consults the loader.

**What landed, all in §5.2a:**
- "'Maybe' runs both ways: a hint that may turn a feature off is marked 'maybe' as one that may turn it on is."
- "while a feature is 'maybe' the lexer emits both readings of every token it decides by that feature (`isa` and `class` included)".
- "the shortcut that decides them from `On` alone (`internal/chart/lex/lex.go`) is lifted in A".

The sentence before still reads "Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)", and the tags still settle in `resolve` after loading. So the fix adds no conflict with M1a, and the "maybe" bullet's "keep both readings" now holds by construction.

I set this bar, and I release against it: a builder following §5.2a literally now changes `lex.Map` where it must.

**What the edit costs.** A two-way "maybe" widens the forest wherever a module cannot be read. That can lower `oracle-exact` against G1's absolute floor. The ledger records it under R2 / H-R2 ("measure at A's start; if it falls, re-base the floor on listed sites"). That is the disposition I asked for, so it stays residual.

## H1, new this round: checked, nothing raised

§5.3 A now moves any refusal code whose input perl refuses at compile time, but the chart accepts, into `infer` as a diagnostic that keeps its code. It names `call_arity` and `ref_scalar_slot` as the known cases. The edit is consistent with the rest of the design:

- **§5.2.** A reading that a declared prototype contradicts is ruled out by a declared fact. Where every reading is ruled out, the "none left" case reports the errors. That agrees with "the error is reported with its code".
- **G5.** The codes are kept, so these analysis results do not change.
- **"Inference never feeds a parse".** Unaffected: the chart still accepts the input, and `infer` only reports.
- **The strict-subs ruling.** The orchestrator's call ("as strict subs is") is marked as a call, not as a ruling. It also does not use the error to prefer another reading, which is what perigrin ruled for strict subs.

## The residual rows

The Round 4 residuals are refinement work and wording: R2 / H-R2, N2, F13, and H-R1 to H-R5. None would make a builder build the wrong thing, so I promote none. Earlier residuals stand as recorded.

## What I did not re-examine

- §2, the evidence file, §5.1 and §8, which are unchanged since round 4.
- perl's behaviour on H1's probes, which are H's and are recorded in the ledger.

I ran no tests.
