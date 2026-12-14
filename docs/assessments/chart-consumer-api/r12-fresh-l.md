# Round 12, participant L

**Read:** `git diff 7034dc0d d261df6d -- docs/plans/` only.

**Recommendation: accept.** I release L3 and raise no new blocking finding.

## L3: released

§5.2a now puts `use lib` and `BEGIN { unshift @INC, ... }` first, most recent first, ahead of `psc`'s roots, then the default. I reran its cited command on 5.42.0: `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN { unshift @INC, "/s" } ...'` prints `/s /u /i /p5`, as the text says.

L-R8 is answered as well. `foo $x` is now qualified by the `indirect` feature, and 5.42.0 confirms "Scalar found where operator expected" under `use v5.36`.

## Residuals

| id | residual | goes to |
|---|---|---|
| L-R11 | "Earlier in the file" covers prepends. `no lib`, `shift`/`splice` on `@INC`, and a `push @INC` (which appends after the defaults) are not named. Under "what does perl do?" each follows perl, and one the loader cannot compute is a gap. That is implementation. | A's refinement |
| L-R9, L-R10 | Stand as recorded in round 11: the file's directory and the project's `lib` are `psc`'s additions, and an `@INC` hook is a gap; ".tpm locates" is an exception by ruling. | A's refinement |

## What I did not examine

Anything outside this diff.
