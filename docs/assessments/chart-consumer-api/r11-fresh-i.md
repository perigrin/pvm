# Third confirmation round (11), fresh participant I

**Revision read:** `7034dc0d`. I read only `git diff e3dd4f0a 7034dc0d -- docs/plans/`, one paragraph of §5.2a, together with the two rulings at `97fb9b49`.

**Recommendation: accept.** I release I3, and the diff introduces no new blocking defect.

## I3: released

Three rules replace the one I objected to, and each matches the ruling recorded for it:
- **A `.tpm` locates a module** ("Yes, .tpm locates"). The e2e harness's `Carp` (embedded `Carp.tpm`) and `My::Lib` (a `.tpm` overlay) are located, so those files are not refused.
- **"Can't locate" now requires knowing the whole `@INC`** ("Invocation's @INC"). With no resolved perl, which is the harness's setting, a miss is a loader gap: a diagnostic at the `use`, not a refused file.
- **The search order is perl's for this invocation.** The file's directory, `-I`, `PERL5LIB` and the project's `lib` come first, then `use lib` and `BEGIN { unshift @INC }` earlier in the file, then the resolved perl's default. That matches `incRoots`, extended by what the file itself adds.

## P25's rewording: holds

On 5.42.0:
- `perl -Mstrict -c -e 'my $x; foo(1); Foo->new; foo $x;'` reports "syntax OK";
- `croak "bad"` undeclared gives "String found where operator expected".

So the clause "an error only where perl's grammar has no reading for it, or under strict subs" is accurate.

## Residuals

- **I-R11, new: core pragmas when no perl is resolved.** There is no `strict.tpm`, `warnings.tpm` or `feature.tpm` among the declarations. With no resolved perl, `strict.pm` is not found, so a literal reading makes every `use strict` and `use warnings` a "loader gap" with a diagnostic. That is exactly the e2e harness's setting, and `TestPSCCheckDeclarationsNoFalsePositive` and `TestPSCCheckUndecidedCallReportsNothing` expect empty stderr. G5 would admit the changed goldens, so nothing fails a gate, but the output would be noise.

  The intended reading is clear from the text. The loader detects these pragmas' facts natively (§5.2a tags `strict` and `warnings`; `quietPragmas` and `featuresAfter` read them), so nothing is undetected and there is no gap to name. A's refinement should state that a pragma or core module whose facts the loader detects natively is located. Alternatively, ship `.tpm` stubs for them, since a `.tpm` now locates. This is not blocking.
- **I-R10, I-R7, I-R1 to I-R4, I-R6 and F10** stand.

## What I did not examine

- Anything outside the diff, except the declarations directory and `load/exports.go`'s `quietPragmas`, for I-R11.
