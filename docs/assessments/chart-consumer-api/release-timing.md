# How long `psc check` takes: rc77, the last RD check, and pu

Measured on 2026-12-26, before the release candidate.

## The builds

- **rc77**: v1.0.0-rc77, the latest release, its linux-amd64 binary. It parses with Go tree-sitter.
- **RD**: pu at e18c3b99a3ee7b87e2d6cd54a6b60fe5f10f5496 (#880), the last commit whose `psc check`
  ran on the recursive-descent parser. The next one, 03d47fd87 (#881), moved it to the chart.
- **pu**: 958a5e512060e844f4677c2d044c5337950bd611 (#905), which checks with the chart and the new infer.

## In short

- pu is slower than RD everywhere: 1.7 to 6.7 times on single files, 2.9 to 6.9 times on whole sets.
- pu is much faster than rc77 on real modules, 79 times on one of 479 lines and 30 times on
  B/Deparse.pm. On two or three lines rc77 is faster, by 11 and 174 ms.
- rc77's times are for much less work. It reported nothing in a file with a syntax error that
  perl refuses.

## Single files

Medians of 5 runs.

| File | Build | Wall | CPU | Peak memory | Reports |
|---|---|---|---|---|---|
| Two lines, nothing used | rc77 | 0.042 s | 0.051 s | 44 MB | none |
| | RD | 0.032 s | 0.040 s | 29 MB | none |
| | pu | 0.053 s | 0.068 s | 41 MB | none |
| Three lines, `use Test::More` | rc77 | 0.040 s | 0.048 s | 42 MB | none |
| | RD | 0.032 s | 0.041 s | 29 MB | none |
| | pu | 0.214 s | 0.265 s | 81 MB | none |
| CPAN/Tarzip.pm, 479 lines | rc77 | 5.97 s | 6.03 s | 159 MB | none |
| | RD | 0.034 s | 0.046 s | 30 MB | none |
| | pu | 0.076 s | 0.095 s | 43 MB | none |
| B/Deparse.pm, 7,371 lines | rc77 | 19.3 s | 20.3 s | 1,979 MB | none |
| | RD | 0.150 s | 0.208 s | 72 MB | none |
| | pu | 0.653 s | 0.751 s | 152 MB | 4 notes |

## Whole sets

Medians of 3 runs. rc77 was left out of these because of its times on
single files. It is in the samples below.

| Set | Build | Wall | CPU | Peak memory | Errors | Warnings | Notes |
|---|---|---|---|---|---|---|---|
| Chalk's lib, 224 files | RD | 1.26 s | 1.96 s | 55 MB | 15 | 0 | 0 |
| | pu | 3.62 s | 4.09 s | 236 MB | 0 | 0 | 1 |
| Unit corpus, 1,528 files | RD | 1.84 s | 2.87 s | 212 MB | 47 | 366 | 0 |
| | pu | 12.6 s | 14.1 s | 439 MB | 73 | 355 | 80 |
| All of Chalk, 13,928 files | RD | 5.03 s | 8.01 s | 75 MB | 28 | 32 | 0 |
| | pu | 27.0 s | 29.7 s | 479 MB | 32 | 27 | 30 |
| perl's lib, 1,457 files | RD | 5.32 s | 8.40 s | 455 MB | 10 | 2 | 0 |
| | pu | 17.5 s | 19.1 s | 768 MB | 0 | 0 | 220 |

## A sample of each set, for all three

A random sample with a fixed seed, the same files for each build. Medians of 3 runs.

| Sample | Build | Wall | CPU | Peak memory | Errors | Warnings | Notes |
|---|---|---|---|---|---|---|---|
| Chalk's lib, 20 files | rc77 | 14.2 s | 14.8 s | 1,878 MB | 0 | 0 | 0 |
| | RD | 0.307 s | 0.460 s | 52 MB | 6 | 0 | 0 |
| | pu | 1.12 s | 1.33 s | 205 MB | 0 | 0 | 0 |
| Unit corpus, 200 files | rc77 | 6.52 s | 6.88 s | 576 MB | 1 | 0 | 0 |
| | RD | 0.417 s | 0.642 s | 53 MB | 10 | 8 | 0 |
| | pu | 2.59 s | 2.97 s | 279 MB | 7 | 0 | 14 |
| All of Chalk, 300 files | rc77 | 5.55 s | 6.35 s | 1,164 MB | 3 | 0 | 0 |
| | RD | 0.318 s | 0.480 s | 39 MB | 0 | 0 | 0 |
| | pu | 1.19 s | 1.40 s | 202 MB | 2 | 0 | 1 |
| perl's lib, 40 files | rc77 | 9.39 s | 9.77 s | 1,570 MB | 0 | 0 | 0 |
| | RD | 0.304 s | 0.458 s | 36 MB | 0 | 0 | 0 |
| | pu | 0.774 s | 0.917 s | 122 MB | 0 | 0 | 7 |

A sample does not scale to its set by the number of files. Files differ in size, and pu reads a
module that many files use once for all of them.

## What each build checks

A time says little without this.

- **rc77** infers each file without facts from the modules it uses, and has no `-I`. It says nothing about `my $x = (1 + ;`, which
  perl refuses, nor about `my $r = {}; push $r, 1;`. The other two report both. On the four samples
  it gives four errors, and perl 5.42.0 warns at none of the four lines. In one it takes the `x` of
  `$_[0] .= "x"` for the operator; in another it takes the slash of `'/tmp'` for a division.
- **RD** reports missing modules and unread imports nowhere in these sets. Its 15 errors in Chalk's
  lib are all gone on pu: 13 say that `keys`, `values` or `push` got an Int, and 2 that `eq` got an
  undef. Its 12 lines in perl's lib are gone too.
- **pu** also reports modules that are not found (67 errors in the unit corpus) and leaves a note
  where it could not read an import in full. That is most of its 220 notes in perl's lib.

This compares counts. Whether each report is right was not checked here.

## How it was measured

- One machine with 4 cores (Intel Xeon, 2.30 GHz), nothing else in the test lanes, load 0.92 at the
  start. `GOMAXPROCS` was left at its default.
- The builds ran in turn, and another one went first in each round. The single files had one run
  each before the counted ones, so that the files were in memory. The sets had none.
- Wall time is from start to exit; CPU time is user plus system; memory is the peak resident size.
- The same perl 5.42.0, `XDG_DATA_HOME` and working directory for each build. RD and pu got
  `-I lib` for Chalk, `-I unit/lib` for the unit corpus and perl's own directories for perl's lib.
- Chalk is a copy of b425f556. Most of its files, 12,680, are small `.pl` programs.
- Each build gave the same reports in every run.
