# Round 11 (third confirmation), participant L

**Read:** `git diff e3dd4f0a 7034dc0d -- docs/plans/` only (§5.2a, "Each case is answered by what perl does"). I probed perl 5.42.0; nothing in the repository was touched.

**Recommendation: modify.** There is one blocking finding, and it is a one-phrase fix.

## Blocking

### L3: the `@INC` order the paragraph gives is not perl's

**Claim:** "The loader searches `@INC` as perl would have it for this invocation: `psc`'s roots (the file's directory, `-I`, `PERL5LIB`, the project's `lib`), then `use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, then the resolved perl's default."

**Evidence (perl 5.42.0):** `PERL5LIB=/p perl -I/i -e 'use lib "/b"; BEGIN{print "@INC[0..3]"}'` prints `/b /i /p /opt/perl-5.42.0/lib/site_perl/...`. `use lib` and `unshift` put their directories in front of `-I` and `PERL5LIB`, not after them.

**Consequence:** order decides which file is loaded when a module name exists in two places. The common case is a test file's `use lib 't/lib'`, which shadows a real module with a double. A builder who follows the stated order loads the shadowed module and settles exports and prototypes from the wrong file. That breaks the paragraph's own rule ("what does perl do?") in code that the text tells them to write.

**Fix:** "`use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, ahead of `psc`'s roots (`-I`, `PERL5LIB`, …), then the resolved perl's default, as perl orders them."

## Residuals

| id | residual | goes to |
|---|---|---|
| L-R8 | "`foo(1)`, `Foo->new` and `foo $x` compile undeclared" is unconditional, but `foo $x` is an indirect-object reading. Under `use v5.36` and later (the bundle turns `indirect` off), 5.42.0 gives `Scalar found where operator expected … syntax error`. The governing rule ("as perl reads an undeclared word") is correct, so this is an example to qualify, not a different build. | refinement (wording) |
| L-R9 | perl puts neither "the file's directory" nor "the project's `lib`" in `@INC` (no `.` since 5.26). They are `psc`'s invocation choices under perigrin's "Invocation's @INC" ruling, which is fine, but they are labelled as if perl had them. An `@INC` hook (a coderef in `@INC`) is also a case where the loader does not know the whole `@INC`, so it is a gap, not "Can't locate". | A's refinement |
| L-R10 | "A `.tpm` locates" departs from perl on purpose, by ruling: perl dies "Can't locate" where only a `.tpm` exists. Record it as a ruling-backed exception to "what does perl do?", so G1a and oracle grading don't count it as a miss. | A's refinement |

## What I did not examine

Anything outside this diff.
