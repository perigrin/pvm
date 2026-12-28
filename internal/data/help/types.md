# PVM Types

Perl has types even though it never asks you to write them: `"42" + 1`
works because `"42"` is a number, and under `use warnings` `"hello" + 1`
warns because it is not. PVM finds those types in ordinary Perl, so your
code needs no annotations.

## How PVM Finds Types

PVM reads what each value is from how it is written and used, and orders
the types the way Perl's own coercions do:

```
Int <: Num <: Str <: Scalar <: List
```

Every integer is a number, every number stringifies, and every scalar is
a one-element list. Alongside these sit `Undef`, `Boolean`, the reference
types (`ScalarRef`, `ArrayRef`, `HashRef`, `CodeRef`, `GlobRef`,
`BlessedRef` -- any blessed reference, with `Object`, an instance of a
`class`, and `Regex`, a `qr//`, under it), the containers `Array` and
`Hash`, and `IO`, what a filehandle's IO slot holds. A filehandle is a `FileHandle`: a bareword
handle (`Glob`), a lexical one (`GlobRef`) or an `IO`.

A check such as `defined($x)` or `ref($x)` narrows a value's type inside
the branch it guards.

## Checking a File

`psc check` reports where a value reaches an operation that cannot use
it:

```perl
my $count = 42;
my $sum   = $count + "example";
```

```
$ psc check script.pl
script.pl:2:22: warning: right operand of "+": expected Num, got Str [coercion-mismatch]
```

`psc check` accepts a file or a directory. With `--strict`, it also
reports values whose type it could not work out, instead of accepting
them.

`psc check` finds the modules a file uses where perl would, in `@INC`:
each `-I DIR`, in the order given, then `PERL5LIB`, then the library
directories of the perl your project names. Like perl, it puts each
`-I` and `PERL5LIB` directory's version and architecture
subdirectories, where they exist, ahead of it, so `-Ilocal/lib/perl5`
finds the compiled modules under `local/lib/perl5/<archname>`. It does
not add your project's `lib`, any more than perl does, so name it as
you would to perl:

```
$ psc check -Ilib -I t/lib script.pl
```

A `-I` on the file's `#!` line is added too, ahead of these, as perl
adds it. `psc analyze`, `psc parse` and `psc lsp` take `-I` the same
way.

Three more flags widen what `psc check` reports, each silent by
default:

- `--warn-lossy-coercion` reports a coercion perl makes silently but
  that loses the value, such as a reference printed as a string.
- `--warn-possible-undef` reports an `Undef` a declared call's return
  may carry, when the call's own arguments do not prove it: `blessed($x)
  eq 'Foo'` is silent by default, whatever `$x` is, since
  `Scalar::Util::blessed` always returns `Str|Undef`. A call whose
  arguments force the `Undef` outright, such as `sum()`, still reports
  either way.
- `--warn-possible-mismatch` reports an argument whose union type has a
  member that fits the parameter beside one that does not, left silent
  by default.

## Changing an Array a Loop Runs Over

perl's documentation warns against it (perlsyn, "Foreach Loops"), and
`psc check` reports it as `[loop-changes-array]`:

```perl
for my $job (@queue) {
    shift @queue;
}
```

```
script.pl:2:5: warning: this changes `@queue` while a loop runs over it: perl then skips elements of the loop or gives one again [loop-changes-array]
  hint: loop over a copy, `for my $x (my @copy = @queue)`, or take the elements with `while (@queue) { my $x = shift @queue; ... }` in place of this `shift`
```

After a `pop` the loop ends early, and after an assignment to the array
it goes on at the same position in what the array then holds. In a loop
over more than one array, or over `reverse`, `sort` or `grep` of one,
perl may die with "Use of freed value in iteration", or give undef or
another value. Where the loop writes its variable there is no hint, as
the writes would not reach the array through a copy.

To warn only where perl does harm, nothing is reported for a `push`, for
`@a = (@a, ...)` in a loop over `@a`, or where the loop both removes and
adds elements, which may only move one. Nor for one `shift` a pass of the
first array in a longer list, or one `pop` a pass of `@a` in a loop over
`reverse @a`: each takes only elements the loop has been to. Nor is
anything reported where something that may leave the loop, such as
`last`, `return` or `die`, stands in the statement of the change or
anywhere after it in the loop, nor where `psc check` cannot be sure it is
the same array. A change made by a sub that the loop calls is not looked
for.

## Syntax Errors and Missing Modules

A syntax error is reported where perl stops. The statement it is in is
not checked, and the message says which lines that is. The rest of the
file is checked as if that statement were not there:

```
script.pl:3:9: error: syntax error: `;` cannot follow `=` here; line 3 was not checked [syntax]
script.pl:7:12: error: left operand of "+": expected Num, got Undef [coercion-mismatch]
```

Nothing is reported about a name that the unchecked lines use, because
what they do to it is not known, nor after a quote or a here-document that
may have lost its end: the message then says after which line nothing else
was checked. A missing `}` is taken to stand where the indentation says it
belongs, and nothing is reported about a name used in that block. A
second place perl would stop at is a note, since the first error may be
its cause. Where `psc check` finds no way past the errors, the message
ends with "nothing else in the file was checked".

In an editor, `psc lsp` reads a broken file the same way. The syntax
error is shown at once, and the outline, the types and the errors of the
rest follow. In the lines that were not checked, and for errors that
psc cannot be sure of while they are broken, the editor keeps the results
of the last version without a syntax error, and the message says so. Such
an error goes when you change something else in the file, unless psc finds
it again.

A module perl cannot find is an error with perl's own message, "Can't
locate Foo.pm in @INC", and the rest of the file is still checked.
Install the module, or name its directory with `-I`. If your project
names no perl that PVM can find, `psc check` does not know all of
`@INC`, and a missing module is a note at most. If PVM finds the perl but
not its `Config.pm`, each file with a missing module gets one such note.
After an import that may change `@INC`, a missing module is a note at
most too. A missing `./` or `../` file is never an error, because
`psc check` does not know which directory perl will run in.

`psc analyze` lists the modules a refused file names before the error
with `use` or `no`, but not with `require`, prints the error, and goes
on to the next file. `psc parse` prints the error and no tree. Both then
exit with a failure.

## Notes

An `info` line says what `psc check` could not tell. It is not an error,
and a file with nothing but notes passes:

```
script.pl:2:1: info: psc cannot tell what `foo` and `bar` are; they may come from Dyn, which psc cannot read in full [unread-import]
  hint: if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`; likewise for the others
```

Here `Dyn` builds its exports while it runs, and `psc check` never runs
your code. There is one note for each module, `BEGIN` block or required
file, at the first name it may bring, however many names there are. With
`--verbose` a note ends with all that `psc check` could not read there.
Check that the module does define the name: a misspelt one gets the same
note.

A missing module is a note where perl may look for it somewhere
`psc check` cannot tell:

```
script.pl:2:17: info: Really::Gone is not found, but perl may look elsewhere: the file's use lib [unread-import]
  hint: install Really::Gone, or name its directory with -I
```

Each missing module gets one, at the first `use` of it, and later names
it might have brought get none.

The hint says what would settle a note:

- A module that is not found: install it, or name its directory with
  `-I`.
- A `./` or `../` file that is not found: run `psc` from the directory
  perl runs in.
- A sub that a module, a `BEGIN` block or a required file brings:
  `sub foo;` before what brings it, in the package that uses it. Your
  program runs as before. If the real sub has a prototype, give the line
  the same one, or perl warns "Prototype mismatch". Write it only for a
  sub you know is defined: after it, perl finds a misspelt name only when
  it runs the call.
- A variable that a module brings: `our $foo;` in the same way.
- A word such as `say` or `class`, which a module may have turned on:
  `use feature 'say';`.
- An error that a module may take back, "unless Dyn, which psc cannot
  read in full, changes that": correct the call. Where you mean perl's
  own builtin, `CORE::hex($x)` says so.
- Code perl reads one way and `psc check` could read in two, whose
  results differ (`[ambiguous]`): a form with one reading, `Foo->new(1)`
  for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and
  `(sub :lvalue { 1 })`.

After such a module, a place where the file cannot be read may also be a
note, "psc cannot read the file past this point", since the module may
bring what is missing. `psc check` then passes though the rest of the
file was not checked, and perl may still refuse it: `perl -c` says. A
bracket that is never closed is an error all the same, unless a module
may filter the source, or the bracket may stand in a quote after a word
such a module may bring.
