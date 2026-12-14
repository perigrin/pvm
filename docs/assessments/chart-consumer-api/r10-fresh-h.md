# Second confirmation round, participant H: chart-consumer-api

**Revision read:** `e3dd4f0a`. I read `git diff ac3e083b e3dd4f0a -- docs/plans/` only.

## Recommendation: modify

I release H3. I raise one new blocking finding, H4, which this diff introduces.

## H3: released

G1 holds unchanged. A closes the loader's gaps ("Detect more"), and a gap that costs an oracle site stops work and goes to perigrin, as M1a treats a refused module. That removes the conflict: the builder can no longer reach a state where the ruling forces `oracle-wrong` above 0 without a stop. G5 allows the `use` diagnostics as a reason for a golden to change.

## Blocking

### H4: "a module perl cannot locate … the loader, searching perl's own `@INC`, … refuses the file" contradicts the `.tpm` lookup in §5.2a, and it is silent on `psc`'s own library roots

**What the new text says (§5.2a, §5.2).** A module perl cannot locate is perl's compile error. The loader searches "perl's own `@INC`", reports "Can't locate", and refuses the file; until B, that is the file's only diagnostic.

**What it contradicts.**
- §5.2a's first bullet: the loader reads a module from "its `.tpm` if one exists, else its chart parse".
- "A `.tpm` governs where present".
- The accepted ruling the header says stands: "`.tpm`'s are considered part of the source … forward declarations of things that may have implementations define later or via XS or FFI".

A `.tpm` exists precisely for modules whose source is not on hand, so the two rules disagree on exactly those modules.

**Evidence.**
- psc ships declarations in `internal/parse/declarations/` for four modules that perl 5.42.0 on this machine cannot locate (`perl -e 'require M'` fails): `Moose`, `Moose::Role`, `Mojolicious::Lite` and `Future::AsyncAwait`. `Future::AsyncAwait` brings syntax (`async` and `await`), so it changes the parse, not only the types.
- `test/e2e/testdata/check/undecided_declared.pl` does `use My::Lib`, which exists only as `internal/parse/testdata/declarations/My/Lib.tpm`. perl 5.42.0 says "Can't locate My/Lib.pm". `TestPSCCheckUndecidedCallReportsNothing` (`test/e2e/psc_check_test.go:319`) asserts no error and an empty stderr.
- `internal/psc/testdata/analyze/main.pl` also fails perl's lookup ("Can't locate Foo/Bar.pm"). It resolves only through psc's `lib` root.
- Today psc resolves a `use` against the file's own directory and then the configured `inc` roots (`infer.NewProjectIndex`, and `load.Load(src, dirs...)` in the chart). That is not "perl's own `@INC`", since perl has had no `.` in `@INC` since 5.26.

**Consequence if it ships.** A builder following the new sentence refuses every file that uses a module known only through a `.tpm`, whether shipped or the user's own. That includes Moose code on any machine without Moose installed. The builder may also refuse project modules under `lib/` unless psc's roots count as `-I`. G5's new allowance ("a `use` gains … perl's 'Can't locate'") then turns those golden changes into permitted ones, so nothing stops the regression. Following §5.2a's first bullet instead builds the opposite. Only the author, or perigrin, can say which is meant.

**Fix.** Say that a module is located when any of these holds:
- perl's `@INC`, as psc's configured roots extend it (the `-I` a user would pass, and the file's `lib/`), holds its `.pm`;
- an embedded `.tpm` declares it;
- a `.tpm` on those roots declares it.

"Can't locate" applies only when none of these holds. This is what "`.tpm` as forward declarations" already implies. If that departs from "what does perl do?", put it to perigrin as the question "does a `.tpm` locate a module perl cannot?"

## What I did not examine

- The rest of the design beyond this diff.
- Whether `Future::AsyncAwait`'s keywords reach the chart through the `.tpm` today.
