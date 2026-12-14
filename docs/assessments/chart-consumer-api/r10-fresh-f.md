# Second confirmation round (r10), participant F

**Read:** only `git diff ac3e083b e3dd4f0a -- docs/plans/`. I checked the diff's perl claims on 5.42.0, and its new refusal rule against `internal/psc` and the fixtures the diff's own G5 names.

**Recommendation: modify.** I raise one blocking finding, F24: the new "Can't locate" refusal does not say which `@INC` it searches. Read literally, it refuses a perl-recorded fixture that G5 forbids editing. One sentence fixes it.

**Held:** F24 (new). Nothing earlier is held.

## What holds

- **perl claims, all true on 5.42.0:**
  - `use Fr; frob "bad", 2;`, with `frob` exported and no prototype, deparses to `frob('bad', 2);`.
  - `croak "bad";` undeclared gives `String found where operator expected (Do you need to predeclare "croak"?)`.
  - `Can't locate … BEGIN failed--compilation aborted` is perl's text (seen below).
- **My r9 residuals are answered:** F21 by "G1 holds unchanged; a gap A cannot close that costs an oracle site is a stop to perigrin", and F22 by "A `maybe` a `BEGIN` block leaves follows the same rules".
- **The header.** It supersedes M1a §4.2's keep-both-and-mark (and `bef8`), which agrees with "taken as absent".
- **G5's new reason** ("where a `use` gains §5.2a's diagnostic") agrees with §5.2 and §5.2a, for goldens that record what `psc` reports.

## F24: blocking. "Searching perl's own `@INC`" refuses `calls/imported_block.pl`, a perl-recorded fixture G5 forbids editing

- **What the diff says** (§5.2a): "A module perl cannot locate is perl's compile error at the `use` …, so the loader, searching perl's own `@INC`, reports that error there and the file is refused as perl refuses it; until B's recovery that is the file's only diagnostic."
- **What psc does today.** `internal/psc/check_command.go` builds `incRoots` from PERL5LIB plus the resolved perl's library directories. `checkFile` "parses path against its own directory and roots". The file's own directory is psc's addition: perl does not search it, since `.` is not in `@INC` and neither is the script's directory.
- **The fixture.** `internal/infer/testdata/lowered/calls/imported_block.pl` starts `use My::Block;`, with `My/` beside it. Plain perl 5.42.0, with PERL5LIB unset, gives: `Can't locate My/Block.pm in @INC … BEGIN failed--compilation aborted at …/imported_block.pl line 1.`
  - Its golden was "written from what perl does", with the module resolved: it records 5.42's `-w` warning from `block`'s body.
  - `TestCheckGoldensUseResolvedParse` (`check_command_test.go:449-490`) pins exactly that, under `isolatePerl`, which clears PERL5LIB.
- **Consequence if built as written:**
  - A builder searching "perl's own `@INC`" drops the own-directory root, and the fixture is refused.
  - Its golden records perl's answer, so G5 forbids editing it. The known-miss list admits only G1a misses. The `calls/imported_block.pl` pin, which the diff's G5 itself names, goes red with no legal way out.
  - The alternative, keeping the own-directory root, contradicts the sentence.
- **The same question decides G1's chalk row.** Chalk's `script/` files reach `lib/` through `use lib 'lib'` (11 files, relative to the working directory) and `use lib "$FindBin::Bin/../lib"`. Today the loader treats `lib` as a quiet pragma (`load/exports.go:152`), so it adds nothing to the search path. Under the new rule, every one of those files is refused unless `use lib` is honoured and the working directory or `$FindBin::Bin` is defined. That puts "Every file of chalk's `lib/` and `script/` is accepted" at risk.
- **Fix:** one sentence naming the `@INC` the loader searches, as psc's invocation of perl would have it. For example:

  > PERL5LIB and the resolved perl's directories, then `use lib` as perl applies it (with `$FindBin::Bin` as the file's directory), then the file's own directory, standing in for the `-I` psc is run with (as today).

  Whether that last root counts as "what perl does" is perigrin's to rule on. What matters is that the decision names the roots, since a refusal now rests on them.

## Residuals

- **F25 (wording):** "a name nothing declares is perl's error" overreaches. An undeclared bareword is an error only in some positions: `croak "bad"` is, while `Foo->new` and, without strict, a bare `foo;` are not. The example is right; the general clause should say "where perl needs a declaration".
- **F26:** "until B's recovery that is the file's only diagnostic" means `psc check` on a project with uninstalled dependencies reports nothing but "Can't locate". That is what perl does, and the ruling is perigrin's, but the cost is worth naming beside F14's history.

## What I did not examine

- Anything outside the diff, apart from the code and fixtures cited above.
- I did not check which `-I` the lowered goldens were recorded with, beyond the fixture's comment and the test.
- I ran no ratchet, oracle or tests.
