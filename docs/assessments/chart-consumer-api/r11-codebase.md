# Round 11 (third confirmation round): participant C, codebase lens

Subject: `git diff e3dd4f0a d261df6d -- docs/plans/`. It is one §5.2a paragraph, the same text as 7034dc0d. I read only this diff.

**Verdict: accept. The diff introduces no new blocking defect.**

## Checked against the code and perl 5.42.0

- **The `@INC` order probe reproduces.** `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN { unshift @INC, "/s" } print "@INC"'` prints `/s /u /i /p5`, then the four defaults. The text's order (in-file prepends most recent first, then `-I`, then `PERL5LIB`, then the default) matches perl.
- **The N20 rewording holds.**
  - `perl -MO=Deparse -e 'foo(1); Foo->new'` reports "syntax OK", as `foo(1); 'Foo'->new`.
  - `use v5.36; foo $x` gives "Scalar found where operator expected".
  - Without v5.36, `foo $x` compiles and reads as an indirect method call.
  - The g7 chart already accepts `foo(1);` (round 10 probe).
  - **N20 is released.**
- **`incRoots`** (`internal/psc/check_command.go:108-115`) returns `perl.INC(StaticPerl(dir), $PERL5LIB)`, which is `PERL5LIB` followed by the resolved perl's Config dirs. It already returns `why` when no perl resolves. That is the hook the text needs for "the loader does not know the whole `@INC`", which makes a missing module a gap. The file's directory is added by `parse.Session.ParseSourceFrom` (`internal/parse/module.go:256-271`).
- **psc unit tests:** `isolatePerl` (`check_command_test.go:325-334`) clears every perl selector. No perl resolves, so under the text every missing module in those tests is a gap, not a refusal. Inputs such as `use Foo::Bar` (`testdata/analyze/main.pl`) stay unrefused. That is correct.
- **The e2e harness** resolves perl 5.38.2 (`test/e2e/.perl-version`), so the loader does know the whole `@INC` there.
  - `undecided_declared.pl` does `use My::Lib`. No `My/Lib.pm` exists anywhere on that `@INC`.
  - The module is supplied only by `internal/parse/testdata/declarations/My/Lib.tpm`, through `parse.OverlayDeclarations` (`test/e2e/psc_check_test.go:324`).
  - Under the ".tpm locates" ruling it is located, and the test keeps passing. Without that ruling the text would refuse this file. The ruling is load-bearing for an existing test, and the text gets it right.

## Residuals (not blocking: the ruling fixes the intent, so a builder does not build the wrong thing)

- **R11-a.** The text lists psc's roots as "the file's directory, `-I`, `PERL5LIB`, the project's `lib`".
  - psc today has no `-I` flag. Its only flags are `--strict` and `--warn-*` (check_command.go:86-92, lsp_command.go:42-48). It also has no project-`lib` root.
  - Two of the four roots are therefore new CLI and LSP surface that A must add. The text does not say they are new.
  - A's refinement should either open an issue for them (`-I` on `psc check` and `psc parse`, plus an equivalent for the LSP) or drop them from the list.
- **R11-b.** "The file's directory" is not in perl's `@INC`: `.` was removed in 5.26.
  - A module beside the file is therefore located where perl would say "Can't locate". This is a small, permissive deviation from the "what does perl do" rule in the same paragraph.
  - It sits within "Invocation's @INC" as perigrin ruled it, and the parse already searches this directory, so I am recording it, not holding it.
- **R11-c.** The project's `lib` is listed after `PERL5LIB`. If it stands in for `perl -Ilib`, perl would put it before `PERL5LIB`. This only matters when both define the same module.

The residuals carried forward unchanged are N2, N10, N11, N14, N16, N17, N18 and N19. N15 is moot.

## Not re-examined

I read nothing outside this paragraph. I did not run the `.tpm` overlay path end to end; my e2e claim comes from reading the test code. I ran no make test, ratchet, oracle or census.
