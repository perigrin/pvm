# Second confirmation round (round 10), participant A (architecture lens): chart-consumer-api

**What I read:** `git diff ac3e083b e3dd4f0a -- docs/plans/` only.

**Recommendation: accept.** I release A19. I raise no blocking finding. Two residuals.

## A19: released

My bar had two parts.

1. **The header must name M1a §4.2's keep-both-and-mark as superseded.** It now does: "except that a site whose declaration cannot be known is no longer kept both ways and marked (its §4.2 and `bef8`): it is taken as absent (§5.2 here)." Met.
2. **G1's forest gate must not fail by design wherever a fact is taken as absent.** perigrin ruled "Detect more". §5.2a now says that A closes the loader's gaps "until none costs an oracle site", that "G1 holds unchanged", and that "a gap A cannot close that costs an oracle site is a stop to perigrin, as M1a treats a refused module".
   - The gate stays. The cost becomes A's work to remove, with a stop if it cannot be removed. That is a coherent position, and the decision is perigrin's.
   - It also matches M1a's precedent for refused modules, so the builder has a pattern to follow.
   - Met.

The other parts of the design agree with this:
- §5.2's bullet now separates perl's compile error (a module perl cannot locate) from a loader gap (taken as absent).
- G5 admits the new diagnostic at the `use`.
- The anti-goal's "detected or taken as absent" still holds.

I set this bar, and I release against it.

## The perl claims in the diff

I checked each one on perl 5.42.0.

- `use Not::There;` gives "Can't locate Not/There.pm in @INC …". True.
- An export with no prototype: `BEGIN{*frob=sub{}} frob "bad", 2` deparses to `frob('bad', 2)`. True.
- An undeclared `croak "bad"` gives "String found where operator expected (Do you need to predeclare "croak"?)". True.

## Residuals

**R10. One sentence in §5.2a over-generalises.** It says "a name nothing declares is perl's error". On 5.42.0, `foo; print "ok\n"` runs. An undeclared word gets toke.c's undeclared reading. It is an error only where that reading does not parse, as in the `croak "bad"` example.

A builder will most likely read the example as setting the scope, and `resolve` already gives an undeclared word perl's undeclared reading (M1a's fix-up). So this is wording. It should read: "a name nothing declares takes perl's undeclared reading, which is an error where it does not parse (`croak "bad"` …)".

**R11. "Searching perl's own `@INC`" makes a missing dependency refuse the whole file.** Until B lands, that refusal is the file's only diagnostic. It is what perl does, and it was ruled, so it is not a defect. Two things follow for A's refinement:
- G1's "every file of chalk's `lib/` and `script/` is accepted", G7's timing module and the editor tests all now depend on which perl, and which installed modules, the run sees. A's refinement should name that environment.
- The editor experience on a machine without a project's dependencies installed should be recorded as a known cost.

## What I did not examine

Anything outside this diff. I ran no tests. The only perl I ran was the three one-liners above.
