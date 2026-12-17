# A's start measurements

Issue `01a27252-ea8d` of milestone `chart-consumer-api-a`. Every "To A's start" residual, measured before anything it
could change is built. The figures, not the reading of them, are the record: where a figure trips a stop, the stop line
at the end says `perigrin`, and the figure, its sites and its causes go to him. Nothing here is a ruling.

**Base.** pu at `5f99e17d875eca6c36a59feb46993c3380560ce3`.

**Prototype.** Branch `scratch/a-start-proto` (pushed, never merged), off the base:

- `a1fa8b3bc285399210d8f0fe65dbe045acd49639`: two-way "maybe" and the loader's hint tags.
- `3bc8018197a2869c138ae9c5eba71e1994e3f4f3` (head): the scan below also searches a file's computable `use lib`.
  Nothing in the lexer, forest or loader changes between the two.

`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` passed at both commits before each was made.

What the prototype does, selected by `CHART_PROTO`:

- unset: today's lexer (the base's behaviour; the ratchet reproduces the committed baseline under it, below).
- `maybe2`: **two-way "maybe" alone.** After a `use` of a module that is no quiet pragma, and after a `BEGIN` block,
  every feature may be on *or off* (`lex.Features.Maybe` set for all of them, not only those known off).
- `tags`: **two-way "maybe" settled from the loader's tags.** `load.HintTags` tags each such `use` and each `BEGIN`
  block with the hint calls its `import` makes on the caller: `feature->import`/`unimport` and
  `experimental->import`/`unimport` with literal names (a computed argument makes every feature maybe),
  `->import::into`, a transitive `Other->import`, a parent's `import` where the module has none of its own, and
  `use if` (the condition is not evaluated, so its module's tag becomes maybe). A call on every path of `import` is
  on or off; one under a block or a postfix condition is maybe. A `use M ()` makes no call. A module the loader cannot
  find, or cannot tag, is taken as absent: the features are unchanged ("Build it as if Unread brings nothing").
- `CHART_OPEN=1` (J-R14 only): an undeclared bare word after an import the loader could not read, in its package,
  keeps a sub's readings instead of being taken as absent.

Prototype shortcuts, each named so a reader knows what the figures do not cover:

- The tags are applied where the lexer reads the `use`, not by `resolve` over the hint's span. For every feature
  `resolve` decides, the kept readings are the same; for `isa`, which the lexer decides, it is the settled reading.
- `maybe2` does not give `isa` both readings (the lexer's existing shortcut stands). No file perl refuses in any
  ratchet corpus (in-tree 68, T1 153, perl.git 44 labelled refusals) holds a bare infix `isa`, so this cannot move
  `chart-accepted-perl-refused` on these corpora.
- The tags cover hint calls only. Sub-ness from "every sub a module defines" (C10, R-P24) is not prototyped; F23
  measures its cost instead.
- The loader does not read `use lib`. The scan below searches a file's literal `use lib` arguments (relative ones
  against the invocation's directory, `$FindBin::Bin` as the script's own) before the invocation's `-I`, as perl does.

**perl.** 5.42.0 (`/opt/perl-5.42.0/bin/perl`), default `@INC` `/opt/perl-5.42.0/lib/site_perl/5.42.0/x86_64-linux-thread-multi`,
`/opt/perl-5.42.0/lib/site_perl/5.42.0`, `/opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi`,
`/opt/perl-5.42.0/lib/5.42.0`, no `PERL5LIB`. The committed oracle facts and labels were recorded by perl 5.45.0
(`94e50866`, debug); verdicts below that are not the committed labels are 5.42.0's.

**Invocations** (the scan, `CHART_PROTO=tags go run ./internal/scratch/astart scan <list>`, one line per file:
path, `-I` roots, cwd):

| input | count | cwd | `@INC` |
|---|--:|---|---|
| chalk `lib/**/*.pm` and `script/**` | 224 + 20 | `/home/user/perigrin/chalk` | `-Ilib`, then perl's default |
| T1 `*.t` | 986 | `/opt/corpora/PerlOnJava` (as labelled) | perl's default |
| `internal/psc/testdata` and `test/e2e/testdata` `.pl`/`.pm` | 40 | the repository root | `-I` the file's directory (and its `lib/` where one exists, as the fixtures' harnesses will pass), then perl's default |
| conformance cases expecting `parses` (`conformance.AllCases`) | 267 | the repository root | perl's default |

## R2

Chart `oracle-exact` with two-way "maybe" and the loader's tags as prototyped (R2 / H-R2 / J-R3).

Commit `a1fa8b3bc285399210d8f0fe65dbe045acd49639`. Command, from the repository root:
`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit CHART_PROTO=<mode> [CHART_EXTRA_INC=<perl's @INC>] go run ./internal/chart/cmd/ratchet oracle`
(built once and run per mode). `oracle-exact-chart` is the sum of the chart subject's `exact` over in-tree, T1 and
perl.git.

| configuration | in-tree | T1 | perl.git | **oracle-exact-chart** | wrong |
|---|--:|--:|--:|--:|--:|
| unset (base behaviour) | 815 | 2,153 | 5,556 | **8,524** | 0 |
| `maybe2` | 815 | 2,153 | 5,556 | **8,524** | 0 |
| `tags`, the ratchet's corpus roots | 815 | 2,153 | 5,556 | **8,524** | 0 |
| `tags`, the corpus roots then perl 5.42.0's default `@INC` | 815 | 2,160 | 5,561 | **8,536** | 0 |
| unset, the corpus roots then perl 5.42.0's default `@INC` | 815 | 2,160 | 5,561 | **8,536** | 0 |

The +12 comes from `@INC`, not from the tags: the same rise appears with the prototype off. With perl's `@INC` added,
`refused-unlisted` is 1: the loader refuses `Test2::API::Instance` ("scope at line 159"). Two-way "maybe", alone or
settled, moves no oracle site.

## K-R10

Inputs that "Can't locate" or an export gap would refuse whole until B (K-R10 / G10-R2 / J-R17 / F26 / L-R7), chalk
from its root with `-Ilib`.

Commit `3bc8018197a2869c138ae9c5eba71e1994e3f4f3`. Command: the scan above (`CHART_PROTO=tags go run
./internal/scratch/astart scan <list>`); a "Can't locate" candidate is an input with an unread import whose reason is
"not found"; an export-gap candidate is an input the chart refuses with untaggable imports taken as absent and accepts
with them opened (`CHART_OPEN=1`). Each candidate was then checked with
`cd <cwd> && env -i PATH=/usr/bin:/bin /opt/perl-5.42.0/bin/perl <-I as above> -c <file>`; for chalk that is
`perl -Ilib -c`.

| input | candidates (module not found) | export-gap candidates | perl 5.42.0 refuses | perl stops at a `skip_all` in `BEGIN` | **perl compiles ("syntax OK")** |
|---|--:|--:|--:|--:|--:|
| psc and e2e testdata | 2 | 0 | 2 | 0 | **0** |
| conformance cases | 0 | 0 | 0 | 0 | **0** |
| chalk, `-Ilib` | 2 | 0 | 2 | 0 | **0** |
| T1 | 65 | 2 | 56 | 5 | **6** |

The psc and e2e pair: `internal/psc/testdata/analyze/main.pl` (`Foo::Bar`) and
`test/e2e/testdata/check/undecided_declared.pl` (`My::Lib`, which the milestone says its `.tpm` locates; the scan
found no `.tpm` for it on these roots). The chalk pair: `script/chalk-emit-son-json` and `script/chalk-fixup-audit`
(`TestPipeline`, which `perl -Ilib -c` cannot locate either). The two export-gap candidates are
`mojolicious_mount_lifecycle_regression.t` and `mojolicious_skipped_closure_lifecycle_regression.t` (refused for
scope at lines 54 and 22; their `BEGIN` block's `require Mojolicious::Lite` is not read); perl stops both at a
`skip_all`.

**The six T1 inputs perl 5.42.0 compiles and "Can't locate" would refuse:**

| file | module the loader cannot locate | how perl has it |
|---|---|---|
| `builtin_export_lexically.t` | `LexicalExportSource` | defined in the file; `BEGIN` sets `$INC{'LexicalExportSource.pm'} = __FILE__` before the `use` |
| `typeglob_redefine_warning.t` | `FatalRedefinePragma` | the same |
| `source_filter_caller_line.t` | `CallerLineFilter` | the same |
| `source_filter_delete_oneshot.t` | `OneShotFilter` | the same |
| `defined_cached_code_ref.t` | `DefinedCachedCodeRefExporter` | defined in the file; reached by `BEGIN { DefinedCachedCodeRefExporter->import }`, no `require` |
| `attribute_method_named_sub_deparse.t` | `LocalMethodAttribute` | defined in the file; reached by `BEGIN { LocalMethodAttribute->import }`, no `require` |

Perl searches `@INC` for none of these: four are already in `%INC`, and two are never required. The loader reports
each as not found. The figure is 6 inputs, all T1. No export gap refuses an input perl compiles.

## J-R14

Chalk and T1 sites that change reading because untaggable imports are taken as absent (J-R14 / H-R14, F14).

Commit `3bc8018197a2869c138ae9c5eba71e1994e3f4f3`. Command: the scan above, chalk from its root with `-Ilib`. Each
file is parsed twice, untaggable imports taken as absent (A) and opened (B, `CHART_OPEN=1`); a site is the
multi-reading site of `evidence-multi-reading-sites.md` (a node reached from the root through live alternatives that
keeps two or more), and a changed site is one in A or B but not both (same span, symbol and live rules).

| input | sites A | sites B | **changed sites** | files with one | verdicts changed |
|---|--:|--:|--:|--:|--:|
| chalk `lib/` | 2,275 | 2,275 | **0** | 0 | 0 |
| chalk `script/` | 94 | 110 | **16** | 3 | 0 |
| T1 | 2,796 | 3,003 | **207** | 89 | 2 |

The chalk sites are in `script/diff-codegen-goldens` (12), `script/chalk-fixup-audit` (2) and
`script/lib/B/RegexCensus.pm` (2). In T1 the untaggable import behind them is most often `threads` (55 of the 89
files, 128 sites), then a `BEGIN` block the loader does not read (16 files, 42 sites), `threads::shared` (16 files),
`DBI` (10), `version` (3), `re` (4) and `B` (3). The two verdicts that change are the two mojolicious files above,
which perl does not compile.

**Oracle sites.** Graded with the ratchet's oracle mode at commit `a1fa8b3bc285399210d8f0fe65dbe045acd49639`, `tags`,
perl's `@INC` after the corpus roots, with `CHART_OPEN=1` and without: every chart line (in-tree, T1, perl.git, and
each marker) is identical. One T1 changed site shares a line with an oracle site
(`foreach_implicit_topic_callback.t` lines 56 and 63, `match`), and its grade does not change. No changed site is an
oracle site.

## F23

Tagging every sub of every loaded module, projected against G7's 100 ms.

Commit `a1fa8b3bc285399210d8f0fe65dbe045acd49639`, chalk at `b425f55` (as `g7-module.txt` records). Commands:
`sh internal/chart/offline/g7.sh` (the module `lib/Chalk/IR/Node/Negate.pm`, from `lib/` then perl 5.42.0's
default `@INC`), run six times on this machine (nproc 4), and `go run ./internal/scratch/astart subs
/home/user/perigrin/chalk/lib/Chalk/IR/Node/Negate.pm /home/user/perigrin/chalk/lib <perl's @INC>` for the tagging
cost.

- G7 today (the prototype off, the base's behaviour): medians of seven **99.5, 104.0, 102.9, 94.6, 97.7, 108.7 ms**.
  Three of six are over 100 ms before anything is added. `g7-timings.txt`'s last committed medians are 87.3 and
  81.1 ms.
- Tagging every sub: the module's load reads 10 module sources (Carp from its `.tpm`) holding 60 sub and glob
  definitions. Re-lexing all 10 and recording each definition takes **4.5 ms** (median of seven, in-process). It is an
  upper bound: the loader already builds each module's chart forest, so reading the subs from it re-lexes nothing.
  One `load.Load` of the module takes 34.1 ms of the total.
- **Projection:** 94.6 + 4.5 to 108.7 + 4.5, so **99.1 to 113.2 ms**, five of six runs over 100 ms. Against the
  committed medians it is 85.6 to 91.8 ms.

## I-R7

§5.2's 2,275 multi-reading sites in chalk `lib/` after `resolve` settles from tags (I-R7 / H-R10 / N14 / F20).
Report, no gate.

Commit `3bc8018197a2869c138ae9c5eba71e1994e3f4f3`. Command: the scan above over chalk `lib/` (224 files) from chalk's
root, `-Ilib` then perl's default `@INC`, once per mode.

| mode | sites | files with one |
|---|--:|--:|
| unset (base behaviour) | 2,275 | 163 |
| `maybe2` (two-way "maybe", unsettled) | 2,519 | 163 |
| `tags` (settled from the hint tags) | **2,275** | **163** |

Two-way "maybe" alone adds 244 sites; settling from the hint tags takes all of them away again and leaves §5.2's
figure exactly (every chalk `lib/` file opens with a `use` of a version, and no chalk module defines `import`, so none
calls a hint). The 2,275 do not fall, because the kinds that make them up (sub-ness of
`subname`, of a qualified name, and `BAREWORD | FUNC0SUB`, per `evidence-multi-reading-sites.md`) settle from the
tags of every sub a module defines (C10), which the prototype does not tag.

### Re-measured after eb70 (issue 01a27252-eb70)

The same 224 chalk `lib/` files from chalk's root (chalk commit `b425f55`), `-Ilib`, each parsed by `forest.Parse`
under the loader's scope, counting a-start's sites (a forest node with two or more live alternatives). Base is
`origin/pu` at `238a287b` with the ratchet's scope of that commit (the loader's declarations and operators); eb70 is
`load.Result.Scope()`, which settles from the hint tags, the start-up and pragma subs and every sub a loaded module
defines. A scratch test, never committed, ran both.

| tree | sites | files with one | refused |
|---|--:|--:|--:|
| base (`origin/pu`, two-way maybe since eb5c) | 2,521 | 163 | 0 |
| eb70 | **1,020** | **148** | 0 |

Base matches the `maybe2` row above within 2 sites. Settling takes away 1,501 sites (60%); the 1,020 left are not
classified here.

## H-R15

`use lib` arguments the loader cannot compute, in chalk (from its root, `-Ilib`) and T1 (H-R15 / J-R19). Report.

Commit `3bc8018197a2869c138ae9c5eba71e1994e3f4f3`. Command: the scan above (its `L` lines: each `use lib`, `no lib`
and `@INC` statement); compile-time placement read from the source.

- **chalk:** 23 `use lib` statements in 13 files. 22 are literal (`'lib'` 11, `'t/bootstrap/lib'` 11); 1,
  `script/t2-case`, is `use lib "$FindBin::Bin/../lib", "$FindBin::Bin/../t/lib"`, computable only by reading
  `FindBin` as the script's directory. Two `@INC` statements, neither at compile time: `script/build-chalk-so`'s
  `unshift @INC, "$repo_root/lib"` (run time) and a read in `lib/Chalk/Bootstrap/Runtime.pm`. **Not computable from
  literals: 1 statement (2 arguments), both `$FindBin::Bin`.**
- **T1:** 16 `use lib` statements. 15 are literal and relative to the labelled cwd (`'src/test/resources/unit/lib'`
  11, `'src/main/perl/lib'` 4); 1, `use_lib_inc_hook.t`, is `use lib map { ... sub { ... } }`, code hooks. `@INC`
  edits at compile time, inside `BEGIN`: `encoding_pragma.t` (`unshift @INC, $stub_dir`, a computed path),
  `interpreter_coderef_does_not_load_module.t` and `list_util_does_not_mark_sub_util_loaded.t` (each `unshift @INC,
  sub { ... }`, a code hook). The other 27 `@INC` statements (`local @INC = (...)`, a run-time `unshift`) run after
  compilation. **Not computable: 1 `use lib` statement and 3 compile-time `@INC` edits; 3 of the 4 are code hooks.**

## C7

The size of A's rewrite, to inform the decomposer; no gate.

Commit `5f99e17d875eca6c36a59feb46993c3380560ce3` (the base; the prototype does not touch either package). Commands,
over the tracked non-test files: `git ls-files 'internal/lower/*.go' | grep -v _test.go | xargs cat | wc -l`, the same
for `internal/infer`, and `grep -cE '^\s*case .*\*lower\.'` over `internal/infer`'s.

| figure | value |
|---|--:|
| `internal/lower` non-test files, lines | 15 files, **2,696** |
| `internal/infer` non-test files, lines | 10 files, **6,812** |
| together | **9,508** |
| `case` clauses in `infer` naming a `*lower.` type | **139** (156 type names in them; 45 distinct types) |
| `infer` type switches (`switch … .(type)`) | 33 |
| `infer` non-test files importing `lower` | 9 |
| `lower.ID` uses in `infer` non-test files | 18 |

The design's 137 is not this count's definition: 139 holds at `4413be47` as well.

## K-R2

`chart-accepted-perl-refused` under two-way "maybe" (lower-better).

Commit `a1fa8b3bc285399210d8f0fe65dbe045acd49639`. Command:
`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit CHART_PROTO=<mode> go run ./internal/chart/cmd/ratchet skip-tdt`
(built once), then `git checkout -- test/e2e/.perl-version`.

| configuration | chart-accepted-perl-refused | oracle-wrong | oracle-exact-chart | readings-total | readings-collapsed |
|---|--:|--:|--:|--:|--:|
| unset (base behaviour; the baseline's 223) | 223 | 0 | 8,524 | 226,878 | 92 |
| `maybe2` | **223** | 0 | 8,524 | 229,913 | 93 |
| `tags` | **222** | 0 | 8,524 | 168,859 | 43 |

No rise. Settled from the tags the key falls by one, and readings fall by a quarter (the base's one-way "maybe"
after every unread `use` is gone). Unsettled two-way "maybe" raises `readings-collapsed` by one, which the ratchet
gates.

## Stops

stop R2: none
stop K-R10: perigrin
stop J-R14: perigrin
stop F23: perigrin
stop K-R2: none

- **R2:** 8,524 (8,536 with perl's `@INC`), not below 8,524.
- **K-R10:** 6 T1 inputs perl 5.42.0 compiles would be refused by "Can't locate": the module is defined in the file
  itself and either already in `%INC` (4) or reached by `BEGIN { X->import }` with no `require` (2). Files and modules
  in the K-R10 table.
- **J-R14:** no changed site is an oracle site. The count, 16 chalk sites (all in `script/`, none in `lib/`) and 207
  T1 sites in 89 files, most behind `use threads`, goes to perigrin, because whether that is large enough to change
  his ruling is his to judge; it travels with K-R10, which shares its ruling issue.
- **F23:** G7 already measures 94.6 to 108.7 ms here before tagging; tagging every sub adds up to 4.5 ms; projected
  99.1 to 113.2 ms, over 100 ms in five of six runs.
- **K-R2:** 223 unsettled, 222 settled, against 223; no rise.
