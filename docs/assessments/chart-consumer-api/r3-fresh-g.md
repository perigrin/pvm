# Round 3, participant G (fresh reader)

**Revision read:** `43449354` (`docs/plans/2026-12-13-chart-consumer-api-design.md`, branch `docs/chart-consumer-api`), read with `git show 43449354:…`. Code read at origin/pu `02a681cb` (worktree). Rulings read from `origin/docs/rulings-assess-r2`, including the round 2 entries for 2026-12-13. Perl claims checked on `/opt/perl-5.42.0/bin/perl`.

I read the subject end to end and did my own reading before I opened the ledger (`8de941e7`). The findings below are the ones the ledger does not already record.

## Recommendation: modify

There are two blocking findings. Both are contradictions inside the subject, and each needs about one sentence to fix. Neither challenges the direction. Everything else I found is residual.

## Blocking

### G1. §5.1 says every CST node has exactly one reading; §8 says a G8 node has none. (blocking; §5.1 against §8)

- §5.1 says: "**The CST.** A tree in which every node has exactly one reading". Under what every node gives a consumer, it lists "its **readings**: one for a CST node".
- §8, "Where a CST comes from", says: "At a G8 node, the CST node holds no chosen reading: it is marked unsettled, typed as the join, and opaque to later passes".

**Why it matters.** The interface is milestone A's main deliverable, and the CST type's invariant is the thing every consumer relies on. G8 nodes are not rare. 2,275 multi-reading sites in 163 of 224 chalk files reach `infer`, and survivors that disagree become G8 nodes.

**Consequence if it ships.** Suppose a builder follows §5.1 literally and builds a CST that always has one reading. That builder must then pick a reading at each G8 node. Picking one contradicts §8, and it comes close to the anti-goal "a reading chosen silently where the choice changes the analysis". The other option is to break §5.1's contract. An accepted decision freezes, so whichever way the builder goes, the conflict ends in a later supersession.

**Fix.** Have §5.1 say that a CST node holds one reading, or none where it is marked unsettled (G8). This is a decision-level fix: it states the invariant and leaves the representation to §9.

**Not in the ledger.** F5 covers the SPPF side of §5.1 (one rule, one list of children). C1, N3 and A9 cover where the CST comes from and whether it may differ from perl's reading. None of them covers this.

### G2. §9 still has the lexer getting a module's hint tags, which §5.2a now rules out. (blocking; §5.2a against §9)

- §5.2a says: "The lexer marks a hint it cannot read as 'maybe', as `featuresAfter` does today; after loading, the module's hint tags settle each 'maybe' in `resolve`, over the same span. Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)."
- §9, left to the builder, says: "How the lexer gets a module's hint tags from the loader at a `use`."

**How it got there.** This bullet was rewritten in the same commit, `43449354`, that answered A2 (narrowed). The old text was "How the lexer reaches the loader at each `use` (whether `load.Load` is called per statement or restructured)". The bullet still assumes the mechanism that A2 found M1a §4.2 excludes, and that the answer to A2 claims to have removed.

**Consequence if it ships.** Followed literally, §9 asks A's refinement to design a way to inject tags into the lexer at a `use`. That is M1a's option A, which M1a superseded and which the accepted M1a §4.2 forbids ("Nothing is injected into the lexer's state mid-lex"). So the issue would contradict the decision it implements.

**Fix.** Delete the bullet, or reword it as "how `resolve` matches each 'maybe' span to the `use` whose module's tags settle it".

## Residual

None of these is in the ledger.

- **G3 (§5.2a): the builtin bundle starts at 5.39, not 5.36.** §5.2a gives "the builtin bundle `use v5.36` and later import" as an example. On perl 5.42.0, `use v5.36; true` and `use v5.38; true` both fail with "Bareword "true" not allowed while "strict subs" in use", while `use v5.40; true` imports `true`.
  - The loader already does this correctly: `internal/chart/load/exports.go:199` has "use VERSION: from 5.39 it imports the builtin bundle".
  - The claim names no perl version, which §7 requires of every claim about perl.
  - A builder who followed the text would regress the loader, and `oracle-wrong` would probably catch it.
  - I class it residual only because the code is right and a gate stands behind it. Correct it in the same edit as G1 and G2.
- **G4 (§5.2a): `isa` and `class` are decided by the lexer alone, so `resolve` cannot settle a "maybe" for them.** `internal/chart/lex/lex.go:195` sets `plainIsa = on.On&FeatureIsa == 0 …`, and line 329 checks `prev == "class" && on.On&FeatureClass != 0`. Both read only `On`. Under `Maybe` the lexer gives one reading, and the code's own shortcut comment says so. If a module's tags turn `isa` or `class` on, §5.2a's "settle each 'maybe' in `resolve`" has no second reading to keep.
  - The fix is the shortcut's stated upgrade: give `isa` both readings while it is "maybe". That is how-to-build work, so it belongs to A's refinement.
  - It is close to P7, but P7 lists only features the lexer does not track. `isa` and `class` are tracked; they are decided in the wrong place.
- **G5 (§3 G5 against G1a and §5.2): G5 does not allow the analysis changes that the ruled cost produces.** G5 allows an analysis result to change only "where perl's oracle settles a difference in the chart's favour, or where a node `infer` cannot settle becomes a diagnostic".
  - It does not cover a G1a miss: a reading chosen by "type errors too" that differs from perl's, which perigrin accepted ("Keep, report the misses").
  - The oracle corpora (`testdata/oracle/in-tree.txt`: guacamole, plus one latency file) do not include `internal/psc/testdata` or `mdtest`. So no golden change there can be justified by the oracle without a new perl run.
  - The psc fixtures are deliberately buggy code. `review_regressions/*` holds pairs of repros and controls, which is exactly where a type-error-steered pick would drop an expected diagnostic.
  - §2's static kinds suggest this rarely bites, but nobody has measured it. A's refinement should either name a G1a miss as a recorded reason for a golden to change, or state that goldens must hold perl's reading.
- **G6 (§3 G1a against §8): two cases make G1a's figure ill-defined.**
  - Where survivors agree, the CST "keeps any one of them". A grade of that pick against perl measures an arbitrary choice, not `infer`.
  - At a G8 node no reading is kept, and G1a does not say how such a node is graded.
  - A's refinement should state that G1a grades only sites where `infer` ruled readings out.

## Ledger rows

I promote none. P5, P6, P7, C10, C12 and F3 are correctly placed as residuals. R4 (stale "reuses a CST" in §5.1) touches the same paragraph as G1. The fix for G1 could absorb it, but R4 is not blocking on its own.

## What I did not examine

- I did not run `make test`, the ratchet, the oracle or the census, and I measured nothing.
- I did not check §2's figures against the per-input TSV. I checked them only against the evidence file's summary tables, and they match.
- I did not read `infer` in depth, so I have not checked whether "`infer` types each reading" is feasible.
- I did not read the r1 and r2 reports, only the ledger.
- I did not look at chalk's `script/`.
