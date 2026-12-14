# Second confirmation round (10), fresh participant I

**Revision read:** `e3dd4f0a`. I read only `git diff ac3e083b e3dd4f0a -- docs/plans/`.

**Recommendation: modify.** There is one blocking finding: §5.2a's new "Can't locate" rule.

The diff's perl claims hold on 5.42.0:
- `use Nope::Mod` gives "Can't locate Nope/Mod.pm in @INC … BEGIN failed--compilation aborted".
- `croak "bad"` with `croak` undeclared gives "String found where operator expected".
- An imported `frob` with no prototype deparses as `frob('bad', 2)`.

The answer to I-R9 is sound: an export takes its prototype, or perl's default, a list operator. G5's new clause and the M1a supersession note are consistent with §5.2.

## Blocking

### I3: §5.2a treats "the loader did not find M on psc's search path" as perl's "Can't locate", and refuses the file. psc's search path is not perl's, and a `.tpm` can stand in for the `.pm`

**The new text:** "A module perl cannot locate is perl's compile error at the `use` … so the loader, searching perl's own `@INC`, reports that error there and the file is refused as perl refuses it; until B's recovery that is the file's only diagnostic."

`psc` does not know perl's `@INC` in general:
- **It never runs perl.** `incRoots` (`internal/psc/check_command.go:98-115`) says it is "built once per run, and never by running perl". With no resolved perl, `@INC` "is PERL5LIB alone, and with no PERL5LIB either it is empty". `psc` prints that as a note: "@INC is PERL5LIB alone".
- **Today an empty `@INC` is a normal case.** `.tpm` declarations, embedded or overlaid, supply the facts instead.
- **The e2e suite runs exactly that case on purpose.** `runPSCCheck` (`test/e2e/psc_check_test.go:46-60`) copies the fixture to a fresh directory "with PERL5LIB empty: the copy names no perl".
  - `declared_fit.pl` and `declared_single.pl` do `use strict; use warnings; use Carp …`. Carp's facts come only from the embedded `internal/parse/declarations/Carp.tpm`.
  - `undecided_declared.pl`'s `My::Lib` exists only as a `.tpm` overlay (`parse.OverlayDeclarations` over `internal/parse/testdata`). There is no `.pm` anywhere.

**What a builder would build:** the loader searches psc's `@INC` (empty, or PERL5LIB only), does not find `Carp.pm`, `strict.pm` or `My/Lib.pm`, reports "Can't locate", and refuses the file. Perl itself would locate `Carp` and `strict` without trouble. The results:
- `TestPSCCheckSingleCandidateMismatchIsCoercion` expects `coercion-mismatch` and fails.
- `TestPSCCheckDeclarationsNoFalsePositive` and `TestPSCCheckUndecidedCallReportsNothing` expect empty stderr and fail.
- The editor with no project perl refuses nearly every file.
- G5 cannot pass, because it admits "a `use` gains §5.2a's diagnostic", not the whole file being refused.

This also contradicts the design's other bullets and the binding rulings:
- §5.2a says "its `.tpm` if one exists … a `.tpm` governs where present".
- perigrin's ".tpm's are … forward declarations of things that may have implementations define later or via XS or FFI".

**Fix:** a module counts as one perl cannot locate only when no `.tpm` declares it and psc knows perl's `@INC` (a resolved perl) and does not find it there. Where psc's `@INC` is incomplete (no resolved perl, PERL5LIB only), not finding a module is a loader gap: taken as absent, with a diagnostic at the `use` naming the gap. The file is not refused.

## Residuals

- **I-R9: answered.** An export takes its prototype, or perl's default. An undeclared name is perl's error.
- **I-R10, new:** "A string `eval` or `BEGIN` block" now appear among the gaps "A closes until none costs an oracle site". Detecting hints set inside a `BEGIN` block (`BEGIN { require feature; feature->import('try') }`, which `lex.go`'s `mayBeOn` handles today) is new loader work beyond tagging a module's `import`. A's refinement should size it.
- **I-R7, I-R1 to I-R4, I-R6 and F10** stand.

## What I did not examine

- Anything outside the diff, except `incRoots` and the e2e harness, which the new rule touches.
