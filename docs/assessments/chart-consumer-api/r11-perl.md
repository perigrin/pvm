# Third confirmation round (round 11), participant P (perl semantics and direction)

**Read:** only `git diff e3dd4f0a 7034dc0d -- docs/plans/`, which changes one paragraph of §5.2a.

**Recommendation: modify, by one phrase.** I release P25. The diff introduces one new perl error: the order of the `@INC` search (P27).

All observations below are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). The probes are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/`, in `A/Sh/M.pm` and `B/Sh/M.pm`.

## P25: released

**My bar.** "A name nothing declares is perl's error" was false as a rule.

**The fix.** It now reads: "a name nothing declares is read as perl reads an undeclared word, which is an error only where perl's grammar has no reading for it (`croak "bad"` …) or under strict subs; `foo(1)`, `Foo->new` and `foo $x` compile undeclared". That is my wording, and the examples were verified in round 10.

One caveat, a residual (R-P28): `foo $x` compiles only while the `indirect` feature is on. `use v5.36; my $x; foo $x;` gives `Scalar found where operator expected`. The rule itself covers this, since under `no indirect` the grammar has no reading. Only the example is unconditional.

## P27 (blocking, a false perl claim a builder would build; one-phrase fix): the `@INC` order

The diff says the loader searches "`@INC` as perl would have it for this invocation" in this order:

1. `psc`'s roots: the file's directory, `-I`, `PERL5LIB`, the project's `lib`;
2. then `use lib` and `BEGIN { unshift @INC, ... }` earlier in the file;
3. then the resolved perl's default.

Perl puts the in-file additions **first**, because `use lib` and `unshift` prepend.

```
PERL5LIB=/p5 perl -I/dashI -e 'use lib "/uselib"; BEGIN { unshift @INC, "/unshift" } print "@INC[0..4]"'
```

prints `/unshift /uselib /dashI /p5 /opt/perl-5.42.0/lib/site_perl/…`. That is the most recent in-file addition first, then `-I`, then `PERL5LIB`, then the defaults.

**Consequence:** where one module exists in two places, the loader reads a different copy from the one perl loads. Shadowing like this is common in development, with a checkout's `lib` against an installed version.

| Setup | perl loads | The design's order reads |
|---|---|---|
| `-IA`, with `A/Sh/M.pm` and `B/Sh/M.pm`; `use lib "B"; use Sh::M; print Sh::M::which()` | `B` | `A` |

The two copies can differ in their exports, prototypes and hints, so `resolve` would settle facts perl does not have. That breaks G1's forest rule silently, with no loader gap reported.

**Fix:** order the search as "`use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, most recent first; then `psc`'s roots; then the resolved perl's default".

## Residuals

- **R-P28:** the `foo $x` example holds only with `indirect` on (above).
- **R-P29:** "The file's directory" is not in perl's `@INC`. Perl removed `.` in 5.26 and never adds the script's own directory. So the loader can locate a module there that perl reports as "Can't locate".

  This is within perigrin's "Invocation's @INC" ruling, if `psc`'s roots are what he meant. Worth confirming, since it makes `psc` accept a file perl refuses.

## What I did not examine

Anything outside this diff. I did not probe how `psc` resolves "the resolved perl".
