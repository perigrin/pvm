# Third confirmation round (round 11), participant K

**Read:** `git diff e3dd4f0a 7034dc0d -- docs/plans/` only. It changes one paragraph of §5.2a.

**Recommendation: accept.** K1 stays met, the diff answers K-R9, and it introduces no blocking defect.

## K1: still met

The new text decides where the loader looks for a module and what counts as located. It does not change how a fact is settled. Every case is either a fact settled once in `resolve` or one of the outcomes already in place:
- **Located:** a `.pm` found on the invocation's `@INC`, or a module a `.tpm` declares. Its tags settle the facts.
- **"Can't locate":** the module is found nowhere and the loader knows the whole `@INC`. This is a refusal at the `use`, as perl gives.
- **Loader gap:** no perl was resolved, or a `use lib` argument cannot be computed. The undetected facts are taken as absent, with a diagnostic.

No reading is left resting on an unknown, so the inconsistent combinations K1 was about still cannot form.

## K-R9: answered

"`@INC` as perl would have it for this invocation", with `psc`'s roots and the project's `lib`, puts chalk's `lib/` and the `-I` roots on the search path. G1's "every chalk file accepted" is no longer at risk from the wording. The fallback is also safe: a module not found where the `@INC` is not fully known becomes a gap, not a refusal.

## Claims checked on perl 5.42.0

| Input | Result |
|---|---|
| `use strict; foo(1);` | compiles |
| `use strict; Foo->new;` | compiles |
| `use strict; my $x; foo $x;` | compiles (indirect object) |
| `use strict; my $x = Foo;` | "Bareword not allowed" (strict subs), as the clause says |
| `use v5.36; my $x; foo $x;` | "Scalar found where operator expected (Do you need to predeclare "foo"?)", then a syntax error |

## Residuals (new, none blocking)

| id | residual | goes to |
|---|---|---|
| K-R11 | **Problem.** "`foo $x` … compile[s] undeclared" holds only while the `indirect` feature is on. Under `use v5.36` and later it is an error, as the last row above shows. The governing clause, "an error only where perl's grammar has no reading for it", covers this only if the builder reads "grammar" as feature-dependent, and the lexer does not track `indirect` today (P7).<br>**Fix.** Qualify the example ("with `indirect` on"). This is wording; P7 carries the work. | refinement (wording) |
| K-R12 | **Problem.** The search order is stated as `psc`'s roots, then `use lib` and `BEGIN { unshift @INC, … }`, then perl's default. In perl, `use lib` and `unshift` put their directories in front of `-I` and `PERL5LIB`. The file's directory is also not on perl's `@INC` since 5.26, though it is among `psc`'s roots. Order matters only where one module exists in two places with different exports.<br>**Fix.** State perl's order (`use lib`/`unshift` first, then `-I`, `PERL5LIB`, default), and name the file's directory as `psc`'s addition, not perl's. | A's refinement |

K-R1 to K-R3 and K-R10 stand as the ledger records them. K-R8 and K-R9 are answered.

## What I did not examine

- Anything outside this diff.
