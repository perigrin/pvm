# Second confirmation round (r10), participant C (codebase lens): chart-consumer-api

**Read:** only `git diff ac3e083b e3dd4f0a -- docs/plans/`. I checked it against the code, the chart's own pipeline (the `g7` binary built in round 5) and perl 5.42.0.

**Recommendation: accept.** I held nothing coming in and I raise no blocking finding. There are two residuals for A's refinement.

## The perl claims in §5.2a: all hold on 5.42.0

- **A module perl cannot locate.** `perl -c -e 'use No::Such::Mod;'` prints "Can't locate No/Such/Mod.pm in @INC … BEGIN failed--compilation aborted". This matches the text.
- **An imported sub with no prototype.** `BEGIN { *main::frob = sub {} } frob "bad", 2;` deparses to `frob('bad', 2);`, a list operator. This matches the text.
- **An undeclared name.** `perl -c -e 'croak "bad";'` prints "String found where operator expected (Do you need to predeclare "croak"?) … syntax error". This matches the text.

## Against the chart as it stands

Results from the chart's own pipeline (`internal/chart/cmd/g7`: `load.Load`, then `forest.Parse`):

| Input | Today |
|---|---|
| `croak "bad";` | refused, `scope` |
| `foo(1);` | accepted |
| `use No::Such::Mod; foo(1);` | accepted |

What this shows:

- **"A name nothing declares is perl's error"** already holds in the chart where perl's undeclared reading is an error. A call with parentheses to an undeclared name stays legal, as it is in perl.
- **A missing module is new behaviour.** The chart accepts the file today: the loader leaves the module `Unread`, and `chartScope` drops `Unread` (`internal/chart/cmd/ratchet/scope.go`). Under the new text the file is refused at the `use`. That is A's work, and the text assigns it.
- **The header's supersession** of M1a §4.2's keep-both-and-mark and `bef8` is consistent with §5.2. A site whose declaration can't be known is no longer marked; it is taken as absent or is perl's error.
- **G5's new allowance**, "where a `use` gains §5.2a's diagnostic", covers the psc goldens that will change. One example is `lib_baseline.txt` over privlib, where a privlib module that `use`s an uninstalled one now refuses.

## Residuals

### N19. The ratchet must search each corpus's perl `@INC`, or "Can't locate" refusals appear that perl never raised
- **What changes.** The text has the loader search "perl's own `@INC`". The ratchet's scope today searches the file's own directory plus `corpusRoots`, which gives T1 no roots at all and gives in-tree only `guacamole/stubs` (`internal/chart/cmd/ratchet/verdicts.go:252-260`). A module that is missing on those roots is harmless today, because it is just `Unread`. Under §5.2a it refuses the file.
- **What that breaks.**
  - `rd-accepted-chart-refused` would rise. The README gates it as "may not rise" (`README.md:591`; `cmd/ratchet/compare.go:28`), over the 2,214-file superset population.
  - Oracle sites in those files would become no-answer, which pulls against G1's 8,524 floor.
  - In both cases the cause is that the loader's path differs from perl's, not that perl refuses.
- **Why it's residual.** The text's instruction ("perl's own `@INC`") is correct, so the builder isn't misdirected. A's refinement should still name the ratchet wiring explicitly: the oracle corpora were recorded with the pinned perl `/opt/perl-94e50866-debug`, 5.45.0 (`internal/chart/testdata/oracle/t1.txt` header), and that perl's `@INC` is what each corpus must be searched with.

### N20. "A name nothing declares is perl's error" overstates, as wording
- **Why it overstates.** It's perl's error only where perl's reading of an undeclared word fails, as with `croak "bad"`. `foo(1)`, `Foo->new` and `$x isa Foo` with `Foo` undeclared all compile.
- **Why it's residual.** The chart's `resolve` already encodes the undeclared reading (`resolve.go`, the `undeclared` path), and the `croak` example scopes the sentence. A builder won't go wrong. A tightening for refinement: "where perl's reading of an undeclared name is an error".

## Still open from earlier rounds

N2, N10, N11, N14, N17 and N18 are unchanged by this diff. One exception: N17's concern (a feature taken as absent costing an oracle site) is now answered in process by "A closes gaps until none costs an oracle site" and "a stop to perigrin".

## What I did not examine

- Anything outside the diff.
- perl's handling of `use if`.
- BEGIN-time arguments and source filters.
- How many superset files `use` a module the ratchet's roots cannot locate. That count, N19, is what A's first measurement should report.
