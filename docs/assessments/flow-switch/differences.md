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
