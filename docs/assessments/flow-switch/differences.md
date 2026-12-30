# What `internal/flow` reports differently from `internal/infer`

Each place where the two say something else of the same program, with what perl 5.42.0 does there. It is for perigrin, before
psc runs on `flow`. It covers the reports that `flow` has so far: what perl refuses as it compiles, `use strict`, and the names
that nothing read declares.

## What was compared

| Input | How many | Differences |
|---|---|---|
| perl's recorded refusals and calls, and every `.pl`, `.pm` and `.t` under the `testdata` directories | 4,129 | 2, both on one line (1) |
| every string in the tests of `infer`, `conformance` and `psc`, as a program, without modules and with perl's library | 13,092 | 3, on two programs (2, 3) |
| every `.pl`, `.pm` and `.t` of perl's library, perl's own tests and the PerlOnJava tests | 7,273 | 65 lines: 2 (1), 28 (5), 1 (6), 1 (7), 1 (8), and 16 variables, each once with and once without the other modules (9) |

## 1. A class after `new`, where the package has a sub `new`

```perl
package IndirectObjectWithRequire;
use strict;
sub new($$;$) { die "direct new should not be called" }
sub make_required {
    require IndirectObject::ReqCtor;
    my $obj = new IndirectObject::ReqCtor;
    return ref($obj);
}
```

`testdata/perlonjava/unit/indirect_object_constructor.t`, line 29.

- **infer:** the error `Bareword "IndirectObject::ReqCtor" not allowed while "strict subs" in use`, and that nothing declares
  the name.
- **flow:** nothing.
- **perl:** compiles it and calls the method `new` of the class. The error is wrong.

## 2. The same without strict

```perl
package P; use NoSuchModule; sub new ($$;$) { 1 } sub f { require Foo::Bar; my $o = new Foo::Bar; }
```

- **infer:** that nothing declares `Foo::Bar`.
- **flow:** nothing.
- **perl:** calls `Foo::Bar->new`, tried with a `Foo::Bar` and a `NoSuchModule` that are there.

### 2.1 A class word after a sub that wants more: errors that are lost

```perl
sub f($$) {1} print "a"; my $x = f foo;
```

- **infer:** the error `Not enough arguments for main::f`.
- **flow:** nothing. It gives the error only where all that the file holds before the word is known to make no package and no
  handle: plain statements and subs, `use strict`, `use warnings`, `use utf8`, `use feature` and `use VERSION`. After a
  builtin such as `print`, a string with an escape or a variable in it, a `BEGIN` block or any other `use`, it says nothing.
- **perl:** refuses it. But with a package or a handle `foo` it takes `f foo` for a method call, and compiles it:

```perl
sub f($$) {1} BEGIN { my $n = "f"."oo"; open $n, "<", "/dev/null" } my $x = f foo;
```

There the error of `infer` is wrong, and so it is after `$!{ENOENT}` or a `glob` where the word is one of
the packages that these load, as `f Carp`.

## 3. Prose that happens to parse

```perl
loads a real compiled extension's bootstrap function or dies; the oracle's call cases cannot safely supply one
```

- **infer:** that nothing declares `function` and `dies`.
- **flow:** nothing.
- **perl:** compiles it. `function` is the class of a method call and `dies` a string: neither is a call of a sub.

## 4. A call that does not fit, after a module that was not read

No input had this one. It is a decision.

```perl
use POSIX 'floor'; use NoSuchModule 'floor'; floor(1, 2);
```

- **infer:** the error `arity-mismatch`.
- **flow:** the same as a note, `unless NoSuchModule, which is not found, changes that`.
- **perl:** runs it, if `NoSuchModule` has a `floor` that takes two. Without that module it dies: `Usage: POSIX::floor(x)`.

Where the module that was not read comes before `use POSIX 'floor'`, both say the error.

## 5. A variable that `our \$x` declares

```perl
use strict; use feature qw{ refaliasing declared_refs };
our \$TODO = \$::TODO; $::TODO = 5; print $TODO;
```

`t/re/opt.t` of perl, 14 places.

- **infer:** the error `Global symbol "$TODO" requires explicit package name`, and that nothing declares `$TODO`.
- **flow:** nothing.
- **perl:** prints 5. The error is wrong.

## 6. A constant that a `BEGIN` block makes, after the name of a sub

```perl
use strict; sub ok {1} sub tainted ($) {1}
BEGIN { no strict "refs"; my $v = 1; *{"::C"} = sub () { $v }; }
ok(tainted C, "x");
```

`t/op/taint.t` of perl, line 2475.

- **infer:** the error `Bareword "C" not allowed while "strict subs" in use`.
- **flow:** that nothing declares `C`, and no error, since `C` may be the class of a method call.
- **perl:** compiles and runs it. The error is wrong. For a `C` anywhere else, as in `ok(1, C)`, **both** say that wrong
  error. It is one of those for which strict errors are held back (issue 01a29c69-c17a).

## 7. `stat` without an argument, where the module's own file says that it takes `$_`

```perl
use File::stat; my $st = stat;
```

`lib/File/stat.t` of perl's development tree, line 243, whose `File::stat` has `sub stat :prototype(_) ($arg)`.

- **infer:** the error `arity-mismatch`: no declaration takes no arguments. It goes by what pvm knows of the older module.
- **flow:** nothing. The prototype that was read decides, and it gives `$_`.
- **perl:** a sub with that prototype is given `$_`. With the `File::stat` of 5.42.0, whose prototype is `($)`, perl
  refuses the program, and both say so.

## 8. Open, comes back: a name with `::` after the name of a sub

```perl
use Test::More tests => 1; is Foo::Bar(1), 2;
```

`cpan/ExtUtils-Manifest/t/Manifest.t` of perl, line 277, with `Data::Dumper::Dumper(...)`, where perl has that sub.

- **infer:** that nothing declares `Foo::Bar`.
- **flow:** nothing. Where there is a package `Foo::Bar`, this is the method `is` of it, and `flow` does not look for one.
- **perl:** calls the sub `Foo::Bar`, and dies as there is none. With a package of that name it calls the method.

The note is true, so it is not to be lost. It comes back when `flow` knows the packages of a program, before the switch.

## 9. What may bring a variable: `flow` names the one module that says so

```perl
use strict; use Auto; use Maint qw(%Modules); print $Modules{x};
```

with neither module found. 15 places in nine files of perl's tree, mostly `%Modules` of `Maintainers`, and one in its
library, `B/Terse.pm`.

- **infer:** that nothing declares `%Modules`, which either of `Auto` and `Maint` may bring.
- **flow:** the same note, with `Maint` alone. `infer` does this for subs, and misses it for variables.
- **perl:** an import list is what the program asks a module for by name. With an `Auto` whose `import` does nothing and a
  `Maint` that exports `%Modules` on demand, perl prints its element. Without the list, or with another name in it, perl
  refuses the program. So the program itself says that `Maint` brings `%Modules`.

## 10. The type under the cursor

Counted over 62 files, 24 of perl's library and 38 of the PerlOnJava tests, at the first byte of every word: 46,350 places.
Of those, `infer` has a type at 13,297 and `flow` at 14,702.

At first `flow` said nothing at 1,055 places where `infer` says something:

| places | why | now |
|---|---|---|
| 962 | a call of code that was not read; at 411 of them `infer` shows the type of the expression around it | any value, or what is declared |
| 87 | a real loss: conditions, matches, `return`, subs that nothing calls | built |
| 6 | code that no run comes to | nothing, see 10.1 |

Asked at every punctuation mark as well, `infer` has a type at 20,642 places of these 62 files and `flow` has none at 13 of
them: all are 10.1. Files outside the 62 showed two more, both built since: the variable of `foreach $x (@l)` where it is named,
and `and` and `or` in a test, as in `pop @w if (@w and !defined $w[-1])`.

`flow` says any value (`Scalar`) at 3,618 of its 14,702 places, 2,331 of them in perl's library:

| places | what `infer` says there |
|---|---|
| 1,371 | `Scalar` too |
| 883 | the name in a `my` or an `our`, where both say what may be put there |
| 652 | nothing |
| 712 | more: these are looked at below |

They are not spread evenly. A module whose subs nobody in the file calls has the most, as what they are given may be
anything: `TAP/Parser.pm` has 921 of the 3,618.

The 712 where `infer` says more:

| places | what is there | `infer`'s answer | |
|---|---|---|---|
| 245 | a call of a method, or a variable that has its result | a guess | 10.2 |
| 173 | a call by a name that other code may give another sub | false in the programs shown, but for 21 places, a loss | 10.3 |
| 110 | a variable or an element that other code can write, mostly as it was given to a sub that was not read | right as a rule | 10.4 |
| 35 | an assignment to an element | false in the program shown | 10.5 |
| 83 | `unpack` | false | 10.6 |
| 31 | `eval` of a string | the same | 10.8 |
| 28 | an expression whose value nobody takes, such as `push` as a statement | right | 10.7 |
| 7 | `//` and `caller`, each for a cause above | | |

Methods, objects and what perl calls by itself came later. Asked before and after at 96,602 words of 90 files (45 of perl's
library, 45 PerlOnJava tests), `flow` says the same at 96,478 of them, more at 26, less at 97, and nothing at one where it had
a type: `handlers` in `use constant handlers => []`, a name that was given as `Str`, which is no use to anybody. The 97 are in
seven files. In most of them one cause makes the difference: a builtin (`ref`, `keys`, `die`) is any code where a `BEGIN` block
puts subs into place by names that it works out, as `CPAN/Meta.pm` does. In `CPAN/Tarzip.pm` it is that the file has a
`TIEHANDLE`.

### 10.1 Code that no run comes to

```perl
sub f { return 1; my $g = sub { die }; }
```

- **infer:** `CodeRef` for the inner `sub`. **flow:** nothing. **perl:** never comes there.

### 10.2 The result of a method

```perl
package P; sub new { bless {}, shift } package main; my $o = P->new;
```

- **infer:** `BlessedRef`, for `new` of any class, read or not, whatever it gives. **flow:** any value.
- **perl:** an object of `P`. For a class that is read this comes back with methods and objects (`feat/flow-objects`).

### 10.3 A sub that other code may replace

Each program prints `ARRAY` on perl 5.42.0 and 5.44.0, where `infer` says `Int`, or `Undef|Boolean` for `print`.

An `import` puts its own sub in the place of a builtin: 76 places, all in `Storable.pm`, where a `BEGIN` block imports from
`Log::Agent`, which is not there to be read.

```perl
# Log2.pm: package Log2; sub import { *{caller() . '::ord'} = sub { [] } } 1;
BEGIN { require Log2; Log2->import } my $x = ord 'a'; print ref($x), "\n";
```

The file itself puts a sub in place, by a name or a text that is made as it runs: 71 places.

```perl
sub f { 1 } my $n = 'f'; *{$n} = sub { [] }; my $x = f(); print ref($x), "\n";
```

A handle is tied, and `print` gives what the class says: 5 places.

```perl
package H; sub TIEHANDLE { bless [] } sub PRINT { [] } package main;
tie *OUT, 'H'; select(OUT); my $x = print 'a'; print STDOUT ref($x), "\n";
```

Two are a loss, 21 places in two test files:

- 9 calls of `utf8::is_utf8`, which nothing declares to `flow`;
- 12 calls in a file with `*{'audit_void'} = \&{'audit_source'};`. The names are constants there, and `flow` does not read them.

### 10.4 What a sub was given

```perl
use Scalar::Util 'blessed'; my $x = 'a'; blessed($x); print $x;
```

- **infer:** `Str` for the last `$x`. **flow:** any value, as a sub may write to its arguments through `@_`.
- **perl:** `blessed` does not write to `$x`. A file that describes a module can say so of a sub, with a mark. The ten subs of
  `Test::More` that compare or judge have it, each after reading its source, and are held to it on both perls. Others may get
  it as they are read.

### 10.5 An assignment to an element

```perl
package T; sub TIEHASH { bless {} } sub STORE { } sub FETCH { [] } package main;
sub f { my $self = shift; my $x = ($self->{mode} = '=='); print ref($x), "\n" }
tie my %h, 'T'; f(\%h);
```

- **infer:** `Str` at the `=`. **flow:** any value. **perl:** `ARRAY`: the value of an assignment is the element, which is
  read again.
- At the `=` of an assignment to a scalar by its name, or to a handler in `%SIG`, `flow` shows what was written, as `infer`
  does. Both are wrong there for a variable that other code has tied; `flow` sees a `tie` in the file itself.

### 10.6 `unpack`

```perl
my $u = unpack('a5', 'hello');
```

- **infer:** `Int`. **flow:** any value. **perl:** `hello`. `infer` is wrong: `Int` is not what this format gives.

### 10.7 A value that nobody takes

```perl
push @INC, 'a'; 1;
```

- **infer:** `Int`. **flow:** any value, or `Void`. **perl:** throws the value away.

### 10.8 `eval` of a string

```perl
my $r = eval '5';
```

- **infer:** `Any`. **flow:** `Scalar`. The two say the same.

### 10.9 Both say something, and not the same

At 3,290 places. Mostly two spellings (`Boolean` and `True | False`), or `flow` says the more: a reference may have been
blessed since (`HashRef | Blessed[Ref[Hash]]`), `s///` gives a count or false and not `Str`. In the pairs that contradict each
other (`HashRef` and `Str`, `Str` and `Num`), `infer` shows the type of the expression around the word: on the key in
`{ exec => $x }` it shows the hash. `flow` shows that of the key.

### 10.10 A sub that never comes back

```perl
use Carp; my $x = shift; croak 'a' unless defined $x; print $x;
```

- **infer:** `Boolean|Str|DualVar|Ref` for the last `$x`. **flow:** `Str`. **perl:** prints it, or dies.
- `flow` takes `None` for the word only from a sub with parameters. `Fcntl::O_SHLOCK` is `None` in our files because Linux
  has none, and gives a number on a system that has it, so there `flow` says any value and `infer` says `None`.

## 11. A sub that `BEGIN` may put in the place of a builtin or a constant

`infer` does not look for this. `flow` takes a builtin, and a constant sub of the file, for a call of unknown code where the
file has a `BEGIN` block and writes a glob by a name that is worked out, in a sub or in another part that may run before the
whole file is compiled. It does not ask whether the block gets to that code. Counted over 1,454 files of perl's library, with 570,647 operations that have a type:

| rule | operations that became the widest type | files |
|---|---|---|
| for the builtins alone, by the few spellings of a glob that were known before | 725 | 9 |
| every spelling, a glob by its plain name, the constant subs and an `import` in any form | 1,270, and 39 fewer in 2 files | 32 |
| also an `eval` of a text that is not known or has a `use`, and an `export` | 2,120 more, and 4 fewer in one file | 33 |
| as it is: a glob or a text in the main part of the file is not counted | 659 fewer than that, and 4 more in one file | 12 |

The globs by their plain names are 8 of these. `Pod/Simple.pm` has the most, 203, then `ExtUtils/MakeMaker.pm`, 179, and
`Pod/Simple/Search.pm`, 152. In the seven files that were read for this, the `BEGIN` block does not get to the glob, so the
types lost there could come back with a rule that follows what the block calls.

Of the 2,120, some 1,920 come from a text that is not known. Where such a text stands in the main part, as
`$VERSION = eval $VERSION` does in many modules, it costs nothing with the last rule.
