# Round 6, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `3b5ec2f2`. I read `git diff e6e5db29 3b5ec2f2 -- docs/plans/`, which changes only G5, and the ledger's Round 5 section.

**Recommendation: accept.** I hold nothing and raise no blocking finding.

## G5 against my lens

The new G5 adds two reasons a golden may change, each in the same commit as its reason.

### "Where `infer`'s pick is a G1a miss"

This lets a golden record an analysis built on a reading perl would not take.

That moves away from "perl as arbiter" only as far as perigrin's ruling "Keep, report the misses" already moved it. The clause cites that ruling. A miss is still graded against perl and reported as G1a's own figure.

The forest stays gated. G1 keeps "`oracle-wrong` 0 over the forest", so perl's reading always remains available. A golden cannot change because perl's reading went missing.

This is consistent with §5.2's cost paragraph and with §8's CST paragraph, which says the CST "may differ from perl's where G1a counts a miss".

A builder cannot use the clause to excuse an arbitrary change. A G1a miss exists only at an oracle site, where perl's reading is known. The gap outside oracle coverage (psc testdata, mdtest) is ledger residual G5-oracle. It concerns how a change is justified there, not something that would be built wrongly.

### "Where A re-keys a refusal code or moves one into `infer` (§5.3 A)"

This matches the §5.3 text I checked on 5.42.0 in round 5. Each moved case is a perl compile error, and each control compiles:

- `push();`, `each();` and `f(1)` under `($$)` give "Not enough arguments".
- `++1` gives "Can't modify constant item".
- `sref(1)` under `(\$)` gives "Type of arg 1 … must be scalar".

Those diagnostics stay in the analysis under `infer`. A golden changes only in its code's key or source, not in whether perl's error is reported.

C's residual N11 notes that `++1` is an lvalue check rather than a prototype error. §5.3 does not call it a prototype error, so the text is not wrong.

## Breakage check

- G5 still lists the two original reasons unchanged.
- No other row or anti-goal refers to G5's list.
- The anti-goal "a reading chosen silently … other than by §5.2's rules" is untouched and still agrees: a G1a miss is a rule-made choice, and it is reported.

## What I did not re-examine

Everything outside G5. I ran no new perl probes, because G5 makes no new claim about perl. I did not run the chart or the oracle.
