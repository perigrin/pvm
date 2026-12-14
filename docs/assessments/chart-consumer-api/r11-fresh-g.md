# Third confirmation round (round 11), participant G

**Read:** `git diff e3dd4f0a 7034dc0d -- docs/plans/`, one paragraph of §5.2a, and nothing else. I checked the new perl examples on `/opt/perl-5.42.0/bin/perl`.

## Recommendation: accept

The diff introduces no blocking defect.

## What holds

**`@INC` is now defined.** It is the invocation's `@INC`, per perigrin's "Invocation's @INC (Recommended)": `psc`'s roots, then `use lib` and `BEGIN { unshift @INC, … }` earlier in the file, then the resolved perl's default.
- That answers my G10-R1: chalk's `lib/` is reachable through the project's `lib`.
- An `@INC` the loader cannot fully know makes a missing module a gap rather than a refusal. That avoids a false "Can't locate", and it routes the case into the existing gap rules: a diagnostic at the `use`, and a stop to perigrin if it costs an oracle site.

**".tpm locates" is consistent** with "a `.tpm` governs where present".

**The undeclared-name clause is now right in principle.** It reads "as perl reads an undeclared word … an error only where perl's grammar has no reading for it, or under strict subs". On 5.42.0, under `use strict`, both `foo(1);` and `Foo->new;` give "syntax OK".

## Residual

- **G11-R1: the `foo $x` example needs its condition.** "`foo $x` … compile[s] undeclared" holds only while the `indirect` feature is on.
  - On 5.42.0, `use strict; my $x; foo $x;` gives syntax OK, and deparses to `$x->foo`.
  - `use v5.36; my $x; foo $x;` gives "Scalar found where operator expected (Do you need to predeclare "foo"?)", then a syntax error.
  - Chalk uses `use 5.42.0` throughout, so for chalk the example is false.

  The governing words, "as perl reads", are right, so I class this as residual. But §7 requires each perl claim to name its version and conditions. A wording fix would be: "`foo $x` compiles undeclared while `indirect` is on (not under `use v5.36` or later)". It ties to P7: the lexer does not track `indirect`.
- **G11-R2: `psc`'s roots go beyond what perl would search.**
  - Perl does not search the file's directory or the project's `lib` unless the invocation adds them: since 5.26, `.` is not in `@INC`.
  - So `psc` can locate a module where perl would report "Can't locate".
  - This is ruled ("Invocation's @INC") and favours analysis over refusal. Recording it here keeps it from being mistaken for a defect later.

## What I did not examine

- Everything outside this diff.
- I ran no tests.
