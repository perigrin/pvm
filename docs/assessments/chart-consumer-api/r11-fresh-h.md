# Third confirmation round (round 11), participant H: chart-consumer-api

**Revision read:** `7034dc0d`. I read `git diff e3dd4f0a 7034dc0d -- docs/plans/` only: one paragraph of §5.2a. I also checked the two rulings at `97fb9b49`.

## Recommendation: accept

I release H4. The diff introduces no new blocking defect.

## H4: released

- **A `.tpm` now locates a module** (perigrin: "Yes, .tpm locates (Recommended)"). That keeps the four shipped declarations perl cannot load working: `Moose`, `Moose::Role`, `Mojolicious::Lite` and `Future::AsyncAwait`. It also keeps the e2e test's `My::Lib`, which exists only as a `.tpm`.
- **The loader searches `@INC` as this invocation would have it** (perigrin: "Invocation's @INC (Recommended)"). That is `psc`'s roots, `use lib` and `BEGIN { unshift @INC }`, then perl's default. So the file's directory and the project's `lib/` are searched, which covers `internal/psc/testdata/analyze/main.pl`.
- **"Can't locate" now needs the whole `@INC` to be known.** With no perl resolved, as in the e2e harness, a module that is not found is a loader gap, not a refusal. That stops the regression H4 described.
- **Both answers follow the rulings as offered.**

## Checked in the rest of the diff

- **The undeclared-name clause (P25).** "`foo(1)`, `Foo->new` and `foo $x` compile undeclared" holds on perl 5.42.0. `perl -Mstrict -c` accepts all three, and `foo $x` deparses as `$x->foo`.
- **An error is limited** to where perl's grammar has no reading, or to strict subs. That agrees with §5.2's strict-subs ruling.

## Residual (for A's refinement)

- **H-R15.** "A `use lib` argument it cannot compute" makes the whole `@INC` unknown. From that `use` onward, every module the loader does not find becomes a gap, not a refusal. That is correct by the ruling. A's refinement should still count how often it happens in chalk and T1, because each such gap must be closed or stopped under "Detect more".

## What I did not examine

- Anything outside this paragraph.
