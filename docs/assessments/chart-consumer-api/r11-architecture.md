# Round 11, participant A (architecture lens): chart-consumer-api

**What I read:** only `git diff e3dd4f0a 7034dc0d -- docs/plans/`, which is one paragraph of §5.2a.

**Recommendation: accept.** The diff introduces no new blocking defect.

## The @INC and .tpm rulings

- **Where the loader searches.** It now searches "`@INC` as perl would have it for this invocation", in this order: `psc`'s roots, then `use lib` and `BEGIN { unshift @INC }` earlier in the file, then the resolved perl's default. This applies perigrin's ruling "Invocation's @INC (Recommended)". It also answers my R11 about which environment the measurements run in: the invocation defines it.
- **A `.tpm` locates a module.** This applies "Yes, .tpm locates (Recommended)". It knowingly departs from perl, which cannot see a `.tpm`. That is consistent with `.tpm` as forward declarations, which the accepted §4.2 keeps.
- **When "Can't locate" applies.** It refuses a file only "when neither holds and the loader knows that whole `@INC`". Otherwise a module the loader cannot find is a loader gap, handled by the existing "Detect more" and stop-to-perigrin route.
  - This keeps a refusal to the cases where perl would refuse.
  - It gives a builder an unambiguous rule.
  - It stays consistent with G1's "stop to perigrin" clause.

## R10 (the undeclared-name clause): released

The clause now reads "read as perl reads an undeclared word, which is an error only where perl's grammar has no reading for it … or under strict subs". It gives `foo(1)`, `Foo->new` and `foo $x` as words that compile undeclared.

I checked this on perl 5.42.0:
- `perl -c -e 'use strict; my $x; foo(1); Foo->new; foo $x;'` reports "syntax OK".
- `foo $x` deparses to `$x->foo`.

So the examples are true, and the clause now states what `resolve` must do.

## Residuals

None new.

The phrase "the project's `lib`" leaves A's refinement to define what the project root is. That is a matter of how A is built, not of what the decision says.

## What I did not examine

Anything outside this diff. I ran no tests. The only perl I ran was the two one-liners above.
