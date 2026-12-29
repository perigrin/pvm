# What `internal/flow` reports differently from `internal/infer`

Each place where the two say something else of the same program, with what perl 5.42.0 does there. It is for perigrin, before
psc runs on `flow`. It covers the reports that `flow` has so far: what perl refuses as it compiles, `use strict`, and the names
that nothing read declares.

## What was compared

| Input | How many | Differences |
|---|---|---|
| perl's recorded refusals and calls, and every `.pl`, `.pm` and `.t` under the `testdata` directories | 4,129 | 2, both on one line (1) |
| every string in the tests of `infer`, `conformance` and `psc`, as a program, without modules and with perl's library | 13,092 | 3, on two programs (2, 3) |
| perl's library, perl's own tests and the PerlOnJava tests | the run is not finished | |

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
