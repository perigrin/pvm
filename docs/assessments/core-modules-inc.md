# Which core modules change @INC

Measured on 2026-12-26 with perl 5.42.0 on x86_64 Linux, for issue 79428a11.

After `use M;`, psc withholds perl's "Can't locate" for a missing module when it
cannot tell that `M` left `@INC` and `%INC` alone. It gives a note instead. Of the
763 modules of perl 5.42.0's library tried, 274 keep the error and 489 get the
note. This is what perl does with those 489;
[modules.tsv](core-modules-inc/modules.tsv) has a row for each.

| | `use M;` | `use M ();` |
|---|---|---|
| `@INC` the same, nothing odd in `%INC` | 468 | 482 |
| `@INC` changed | 1 | 1 |
| dies | 14 | 6 |
| exits | 6 | 0 |

`ExtUtils::testlib` is the one that changes `@INC`, in both forms. The six that
exit are `Test2::Require::*` modules, whose import skips the test file.

## Columns

- **`@INC`** is `same` or `changed`: the entries, in order, compared as text in a
  `BEGIN` block before the `use` and one after it. `dies` and `exits` are programs
  that did not reach the second block.
- **`%INC` odd** lists the entries whose value does not contain the entry's own
  name, as `$INC{'M.pm'} = 1` leaves one; `none` where there are none, `-` where
  the program did not reach the check.

Two made-up modules, one writing such an entry and one whose import changes
`@INC`, were both caught.

## What it does not show

- An import with arguments. A module listed `same` may change `@INC` when given
  some.
- Any other perl version or platform.
- A module that puts itself or another in `%INC` under a path containing that
  name, which the check takes for a file read.
- A project's own module of the same name, which is another module.
- Whether a changed environment matters: each ran with an empty one but for
  `PATH` and `HOME`, and with no input.
