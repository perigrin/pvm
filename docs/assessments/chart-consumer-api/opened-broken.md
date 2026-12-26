# A file opened with a syntax error: psc and rc77

Issue `da85266f`, 2026-12-26. psc at `cf35c33e1` against the release candidate rc77, on real files with one line broken.

**Method.** 429 files were drawn at random, up to 70 from each of seven sources: perl 5.42.0's library, Chalk, the
PerlOnJava unit tests and four CPAN distributions. Each was opened whole, and then up to three times with one broken line
at a random place, each time as a document the editor server had not seen. The forms were `my $n = ;`, `my $`, `if ($x`,
`foo(1, `, `my $s = "abc;`, `$h->`, `sub zz_open {`, and a line that is only `}` taken away. Each time the outline was
asked for, and hover and definition at up to 40 names of the file.

"Right" means the same answer as the same server gave for the whole file. It does not say that the answer for the whole
file is right.

## psc: 946 broken files, from 354 files

Left out are the breaks that did not make a syntax error and the files psc cannot read whole.

| | right | not shown | different |
|---|---|---|---|
| outline, before the broken line | 10111 | 151 | 0 |
| hover, before | 8821 | 272 | 0 |
| definition, before | 5834 | 118 | 0 |
| outline, after the broken line | 1894 | 7872 | 6 |
| hover, after | 2156 | 9668 | 19 |
| definition, after | 1424 | 6024 | 0 |

The syntax error was shown for all 946. The server never ended, and none of the 1100 broken files it was given made it
report an internal error.

Answers after the broken line come from errors that perl's grammar only meets later: an open `sub zz_open {` is an error
at the end of the file.

**Different, after the line.**
- Hover, 19 in 8 files: the broken line or the missing `}` puts the name in another block or file scope than before.
  10 of them are in one file.
- Outline, 6: the form `my $` takes the next line's first word as its name, as perl 5.42.0 does. In 4 of them a comment
  stands between, and the outline's name has the comment's text in it. A file without an error shows the same fault, so it
  is not this change's.

**Not shown in the outline before the line, 151 entries in 40 broken files.**

| entries | broken files | cause |
|---|---|---|
| 78 | 4 | the file has a `my sub`: the statements after its block are not cut at until the next `;` outside a block |
| 39 | 4 | no part, below |
| 34 | 32 | the variable the unfinished statement itself declares |

**No part at all, 68 of 946.**

| broken files | cause |
|---|---|
| 63 | no whole statement stands before the error, so nothing is lost |
| 3 | a here-document whose text lies after the cut |
| 2 | the broken line is read on into later lines, and the error is met only there |

None was refused because of `try`.

## Both servers: 310 broken files, from 118 files

rc77 takes up to 12 seconds for a file, so it was stopped after the first 118. The counts are of what is shown at all.

| | psc | rc77 | rc77 only |
|---|---|---|---|
| broken files with any answer | 251 | 88 | |
| the syntax error reported | 310 | 0 | |
| outline, before the broken line | 4094 | 31 | 9 |
| hover, before | 2656 | 30 | 0 |
| definition, before | 1841 | 16 | 0 |
| outline, after | 828 | 1 | 0 |
| hover, after | 635 | 25 | 25 |
| definition, after | 444 | 0 | 0 |

- rc77 also shows 57 entries named only `package`, which are not counted.
- The 9 outline entries only rc77 has are the variable of the broken line itself, `$n` or `$s`.
- The 25 hovers only rc77 has are in two files of one line, and all say `Scalar`. psc's reading of the whole file agrees
  with 9 of them, gives another type for 15 and none for 1.
- rc77 gives little for the whole files too: an outline for 77 of the 310, where psc gives one for 291.

## The wait

Seconds from opening the file to the outline, one processor, median of 5. "Before" is `603f17a49`, which gives no outline
for a broken file. The two were asked in turn, so under the same load, which went from 1.3 to 5.7 during the run.

| file | lines of code | whole, before / now | broken at the end | broken in the middle |
|---|---|---|---|---|
| `perl5db.pl` | 10434 | 0.25 / 0.24 | 0.26 / 0.50 | 0.19 / 0.27 |
| `Math/BigInt.pm` | 7439 | 0.33 / 0.32 | 0.30 / 0.62 | 0.27 / 0.45 |
| `Math/BigFloat.pm` | 7229 | 0.35 / 0.34 | 0.33 / 0.67 | 0.30 / 0.49 |
| `B/Deparse.pm` | 6870 | 0.61 / 0.61 | 1.05 / 1.67 | 0.65 / 0.86 |
| `CPAN/Distribution.pm` | 4931 | 0.41 / 0.40 | 0.55 / 0.93 | 0.35 / 0.48 |
| `ExtUtils/MM_Unix.pm` | 4163 | 0.23 / 0.23 | 0.23 / 0.38 | 0.15 / 0.24 |
| `JSON/PP.pm` | 1723 | 0.09 / 0.08 | 0.11 / 0.19 | 0.07 / 0.09 |
| `Module/CoreList.pm` | 26255 | 0.37 / 0.38 | 0.52 / 0.86 | 0.43 / 0.44 |

The syntax error is shown when the part has been read, so it waits as long: at most 0.62 seconds more here. A file that
can be read waits no longer than before.

rc77 was timed on one file in the same way, `Chalk/Regex/Graph.pm` with 889 lines, median of 3: 12.3 seconds whole and
12.2 broken, where psc took 0.12 and 0.20.
