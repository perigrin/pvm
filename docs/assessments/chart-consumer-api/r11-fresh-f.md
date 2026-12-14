# Round 11 (third confirmation), participant F

**Read:** only `git diff e3dd4f0a 7034dc0d -- docs/plans/`, which is one paragraph of §5.2a. I checked its perl claims on 5.42.0.

**Recommendation: accept.**

**F24: released. New blocking: none.**

## F24: released

My bar was that the decision name the roots the "Can't locate" refusal searches, so that `calls/imported_block.pl` and chalk's `script/` files are not refused by a literal build. The diff meets it.

- **The roots are named.** `psc`'s roots come first: "the file's directory, `-I`, `PERL5LIB`, the project's `lib`". Then `use lib` and `BEGIN { unshift @INC, … }`, then the resolved perl's default. This is perigrin's ruling: "Invocation's @INC (Recommended)".
- **The fixture.** `My/` sits in the file's directory, which is now the first root, so `calls/imported_block.pl` is located, and its perl-recorded golden and pin stand.
- **Chalk's `script/`.**
  - `use lib 'lib'` is now honoured.
  - `$FindBin::Bin/../lib` is either computed, or falls under "a `use lib` argument it cannot compute". Then a module the loader does not find "is a loader gap … not a refusal".
  - So no chalk file is refused for a root the loader could not work out, and G1's "every file … accepted" is not put at risk by this rule.
- **`.tpm`.** "A module is located if its `.pm` is found there or a `.tpm` declares it" is perigrin's "Yes, .tpm locates". It agrees with §5.2a's "a `.tpm` governs where present".

F25's wording is fixed too. The clause now reads: "an error only where perl's grammar has no reading for it … or under strict subs".

## Checked on 5.42.0

| Input | Result |
|---|---|
| `foo(1);` | `syntax OK` |
| `use strict; foo(1);` | `syntax OK` |
| `Foo->new;` | `syntax OK` |
| `use strict; Foo->new;` | `syntax OK` |
| `my $x; foo $x;` | `syntax OK`; deparses to `$x->foo` |
| `use v5.36; my $x; foo $x;` | `Scalar found where operator expected (Do you need to predeclare "foo"?)` |

## Residual

- **F27 (wording):** "`foo $x` … compile[s] undeclared" holds only where the `indirect` feature is on. The `use v5.36` bundle and later turn it off, and then `foo $x` is an error, as the table shows. Chalk's files all start `use 5.42.0`, so there it is an error.
  - The general rule in the same sentence ("an error only where perl's grammar has no reading for it") covers this correctly, so a builder applying the rule builds the right thing.
  - The example should carry "(without the v5.36 bundle; observed on 5.42.0)". That also meets §7's version rule.
  - The chart does not read `indirect` today (P7, and `resolve.go`'s shortcut comment). That is existing residual work.

## What I did not examine

- Anything outside this diff.
- I ran no ratchet, oracle or tests.
