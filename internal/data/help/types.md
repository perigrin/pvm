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
my $name  = "example";
my $sum   = $count + $name;
```

```
$ psc check script.pl
script.pl:3:22: warning: right operand of "+": expected Num, got Str [coercion-mismatch]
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

## Syntax Errors and Missing Modules

A syntax error is reported where perl stops, and nothing else in that
file is checked, so an error further down shows only once the first one
is fixed:

```
script.pl:3:9: error: syntax error: `;` cannot follow `=` here; nothing else in the file was checked [syntax]
```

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
script.pl:2:1: info: nothing psc read declares `foo`; it may come from Dyn, not read in full: Dyn may define subs in its caller that no list shows (its own import, a base's, or a computed glob) [unread-import]
  hint: a declaration file, Dyn.tpm, would say what it brings; PVM does not read one of your own yet
```

Here `Dyn` builds its exports while it runs, and `psc check` never runs
your code. The note names the word, the module it may come from, and
what was not read. Check that the module does define the word: a
misspelt name gets the same note.

A missing module is a note where perl may look for it somewhere
`psc check` cannot tell:

```
script.pl:2:17: info: Really::Gone is not found, but perl may look elsewhere: the file's use lib: an entry is computed [unread-import]
  hint: install Really::Gone, or name its directory with -I
```

Each missing module gets one, at the first `use` of it, and later names
it might have brought get none.

The hint says what would settle a note:

- A module that is not found: install it, or name its directory with
  `-I`.
- A `./` or `../` file that is not found: run `psc` from the directory
  perl runs in.
- A module whose exports are computed: a declaration file (see below).
- An import that depends on a condition: a plain `use` with the names.
- Code perl reads one way and `psc check` could read in two, whose
  results differ (`[ambiguous]`): a form with one reading, `Foo->new(1)`
  for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and
  `(sub :lvalue { 1 })`. Where what one module exports decides it, the
  hint names that module's declaration file instead.

With `--strict`, a value whose type could not be worked out is reported
too, and where one module's declaration file would give the type, that
hint names it as well: `declare in Dyn.tpm what its import brings in`.

After such a module, a place where the file cannot be read may also be a
note, "psc cannot read the file past this point", since the module may
bring what is missing. `psc check` then passes though the rest of the
file was not checked, and perl may still refuse it: `perl -c` says.

## Declaration Files

Some modules define subs that their source never shows. Moose builds
`has` and `extends` when it is imported, and Mojolicious::Lite installs
`get` and `post` into your package when you import it. Some add syntax:
Future::AsyncAwait's `async sub` and `await`.

For these, PVM ships **declaration files**, which state what a module
defines. A declaration file is named for its module with a `.tpm`
extension (`Moose/Role.tpm` for Moose::Role), and PVM reads it in place
of the module's source, whether or not the module is installed. PVM
ships declarations for:

- the 50 core modules perl 5.42's own library imports most, measured
  (`Carp`, `Exporter`, `Scalar::Util`, `Config`, `File::Spec`, `POSIX`,
  `List::Util` and 43 more; `internal/parse/testdata/core_module_ranking.txt`
  pins the list)
- Moose and Moose::Role
- Mojolicious::Lite
- Future::AsyncAwait
- perl's own builtins, in `CORE.tpm`

Declaration files are written in **typed Perl**, a superset of Perl
whose declarations can carry types. A module's file states what it
exports and each sub's prototype:

```perl
package Mojolicious::Lite;

sub get :export;
sub group :export :prototype(&);
```

`:export` marks a sub a bare `use` imports, and `:export_ok` one that
must be asked for by name. A declaration file has no `@EXPORT` list.

`CORE.tpm` carries typed declarations: each parameter's type, and the
type the builtin returns. The prototype comes from the types, so
`bless` needs no `:prototype($;$)`:

```perl
sub bless (Ref $ref, Str $class = __PACKAGE__) BlessedRef;
```

A library's declaration file is typed the same way, and `psc check`
types a call to a sub it declares from that declaration: the call's
arity, its arguments' types and its context choose the candidate, and
the call has that candidate's return type. Carp's declares:

```perl
sub carp :export (List[Str] @message) Boolean;
```

so an argument `carp` would join as a string is checked as one:

```
declared_mismatch.pl:7:19: error: call to carp: argument 2 expects Str, got Undef [coercion-mismatch]
```

for `carp("no name: ", undef);`, where perl warns "Use of uninitialized
value in join or string".

Typed Perl is valid only in `.tpm` files, and you cannot yet add your
own. The design, including the typed declarations still to come, is in
`docs/rfcs/0001-type-libraries.md`.
