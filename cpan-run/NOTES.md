# The CPAN run, as it stands on 2026-12-31

Not for `pu`: take this folder out before the pull request. It says how far the run is, for the README, and has the
scripts to go on with it. `/WORK` stands for the scratch folder, `/TREE` for the worktree, `/PERL544` for perl 5.44.0.

## Numbers so far

Each part of `parts.tsv` that has numbers is through; a `-` is to be run. All of them were made with commit 1ed8e65f5.

| | perl 5.42.0 | perl 5.44.0 |
|---|---|---|
| parts through, of 73 | 55 | 63 |
| parts to run | 026 to 034b | 030 to 034b |
| files, of 13,787 | 10,400 | 12,000 |
| answers that are not Scalar | 63,613 | 70,599 |
| answers in all | 405,149 | 440,747 |
| questions | 846,881 | 943,421 |
| of which perl refuses | 173,861 | 192,226 |
| files with a test cut off after 30 seconds | 5 | 7 |
| files whose every answer is Scalar | 2,693 | 2,989 |
| files with no answer | 2,721 | 3,643 |
| files with a type too narrow | 4 | 4 |

Too narrow, on both perls: `t/pipe.t`, `t/seek.t` and `t/synopsis1.t` of IO-All-0.87 (an overloaded operator writes its other
operand, which the README names), and `t/14package.t` of Module-Pluggable-6.4, which f6bde1f1f fixes (#982). With f6bde1f1f
that file and the 93 others in which the list of a `use` names a package of the file ran again on both perls: nothing is too
narrow.

Cut off on both perls: DBD-SQLite `t/43_fts3.t`, File-Slurp `t/large.t`, Mojolicious `lib/Mojolicious/Renderer.pm`, YAML-Syck
`t/str-type-regression.t`. On 5.42.0 only: DBIx-Class-Schema-Loader `t/lib/make_dbictest_db_plural_tables.pm`. On 5.44.0 only:
Text-Xslate `lib/Text/Xslate/Runner.pm` and `Symbol.pm`, XML-Twig `t/test_additional.t`. Each has to run again alone.

## Silent files

An earlier version ran over all 13,787 files: 4,192 were silent on 5.42.0 and 4,194 on 5.44.0. The reasons, about, in files
of one perl: none of the up to 12 tests that are run reaches a probe in the module 1,800; nothing to ask for 1,427; the tests
of DBIx-Class stop in a copy with no Makefile 271; psc does not read the file 100; Type-Tiny wants the module `boolean` 68;
Module-Build and YAML-LibYAML want a `blib` 49 and 39; Net-DNS wants its `t` in @INC 39; perl refuses the file with the
probes 35; Tk has no display 33; Test-Class runs with `-T`, which drops PERL5LIB 29; perl-ldap wants `.` in @INC 20. The rest
are optional modules that are not there, and fewer than ten that are not known.
Mostly silent: Date-Manip, DBIx-Class, Net-DNS, DBIx-Class-Schema-Loader, Module-Build, perl-ldap, Test-Class, YAML-LibYAML.

### The 682 files that need a set-up of their own

Not run yet. They are the silent files of these five distributions, but for those with nothing to ask for, that psc does not
read, or that perl refuses. Copy the five to `/WORK/tmp/more/cpan` and change the copies:

- DBIx-Class-0.082844 (426 files): an empty `Makefile`
- Module-Build-0.4234 (65): `blib/lib` as a copy of `lib`, and an empty `blib/arch`
- YAML-LibYAML-v0.910.0 (41): empty `blib/lib` and `blib/arch`
- Net-DNS-1.58 (97): nothing
- perl-ldap-0.68 (53): nothing

Run them with `PERL5LIB=<the library>:t PERL_USE_UNSAFE_INC=1`, as `one8m.sh` does, in five lists `cp/more.0` to `cp/more.4`.
Their results take the place of those of the lanes; `final.py` does that.

## The distributions

`order.txt` has the candidates, the most used first, `wanted.txt` the 250 taken from it, and
`internal/flow/testdata/cpan.txt` those that gave answers that are not Scalar on both perls in the earlier run, 239.

- Not built, for want of a C library: XML-LibXML-2.0213 (libxml2), DBD-mysql-5.015, DBD-Pg-3.21.2, GD-2.92 and
  Image-Magick-7.1.2-38.
- Ran, but gave no answer that is not Scalar: aliased-0.34, MRO-Compat-0.15, Dist-Zilla-Plugin-PodWeaver-4.010,
  Test-Pod-Coverage-1.10, TermReadKey-2.38 and List-AllUtils-0.19.
- 190 test files were left out: those that Dist::Zilla writes the same for each distribution, that run only for an author or
  a release, and that others have with the same text. One of each was kept.
- Installed for the tests besides what the distributions ask for: Test::LeakTrace, Capture::Tiny and Test::MockRandom.

## To go on

1. `fetch.py @LIST` fetches and unpacks, and writes `cp/plan.json`; `build.sh TAG PERL DIST...`, run in the box, installs into
   `tmp/libTAG` and says for each whether it was built. `lists.py` reads those as `cp/plan250.json`, `cp/build.TAG` and
   `cp/build3.TAG`, and writes the parts. Copy them to `cp/lists8`, with 013b split by `split -d -a1 -n l/5`.
2. `box8.sh` runs a command as nobody, with its own /tmp (`/WORK/tmp`), no network, and a read-only copy of the tree
   (`/WORK/t7`). The test binary is `tmp/flowd.test`: `go test -c ./internal/flow` at 1ed8e65f5.
3. `cp8.sh TAG PERL LANE` runs the parts that are not through, one after another, and stops after 95 minutes: start it again.
   A part counts as through when `out/cp8.TAG.PART` ends in `exit=0` or `exit=1`. `watch8.sh` ends at the first new file that is
   too narrow, dies or is cut off; `final.py TAG` sums up.
4. Then: `aftercp8.sh TAG PERL LANE more` for the 682 files, the cut-off files alone (records `tmp/rec.alone.TAG`), both with
   pu f6bde1f1f, and all of core on both perls (`aftercp8.sh ... core`) with a binary of pu once the fix of `defined *{"name"}`
   is merged. The lists of core are those that the README of internal/flow describes, as `lists/t.0?` and so on.
5. Write the numbers, the two tables of silent files and the distributions left out into `internal/flow/README.md`, with the
   commit of each binary, and write `silent-5.42.0.txt` and `silent-5.44.0.txt` anew from the run of core.

`own-new.diff` belongs to another ticket: a sub of its own in a package that a module may fill comes before that of a file
handle. It is against 4c4fd9a2f, and only its own test has been run on it.
