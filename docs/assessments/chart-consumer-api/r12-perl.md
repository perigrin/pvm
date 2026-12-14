# Round 12, participant P (perl semantics and direction)

**Read:** only `git diff 7034dc0d d261df6d -- docs/plans/`, which changes one paragraph of §5.2a.

**Recommendation: accept.** I release P27 and raise no new blocking finding.

All observations below are on **perl 5.42.0**.

## P27: released

**My bar.** The in-file `use lib` and `BEGIN { unshift @INC }` additions had to be searched first, most recent first, before `psc`'s roots and the default.

**The fix.** The text now gives that order and says why: "since they prepend". It also quotes the probe. I re-ran it:

```
PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN { unshift @INC, "/s" } print "@INC"'
```

This prints `/s /u /i /p5` before the defaults, exactly as quoted. Within `psc`'s roots, `-I` precedes `PERL5LIB`, which also matches perl.

## R-P28: answered

The text now says `foo $x` compiles "while the `indirect` feature is on (under `use v5.36` it is 'Scalar found where operator expected')". Re-run: `use v5.36; my $x; foo $x;` gives `Scalar found where operator expected (Do you need to predeclare "foo"?)`. The quotation is correct.

## New blocking findings

None. The diff only reorders the search, moves the ruling's citation and qualifies the example. It makes no other perl claim.

## Still open (residual)

R-P29 remains for perigrin to confirm: "the file's directory" is not in perl's `@INC`, so `psc` can locate a module perl cannot.

## What I did not examine

Anything outside this diff.
