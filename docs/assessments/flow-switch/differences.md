# What `internal/flow` reports differently from `internal/infer`

Each place where the two say something else of the same program, with what perl 5.42.0 does there. It is for perigrin, before
psc runs on `flow`. It covers what perl refuses as it compiles, `use strict`, the names that nothing read declares (1 to 12),
a value that does not fit what reads it (13), and calls of a method (15). 16 is what is lost, and 17 the verdict on each
report that `infer` does not have. 19 has a mark for all that is lost, and what is left for perigrin to decide.

**The numbers in 12, 16, 17, 18.2 and 19 are of an earlier count.** The last one is in 20 and is still to be worked into them.
Where the two differ, 20 holds.

## What was compared

| Input | How many | Differences |
|---|---|---|
| perl's recorded refusals and calls, and every `.pl`, `.pm` and `.t` under the `testdata` directories | 4,129 | 2, both on one line (1) |
| every string in the tests of `infer`, `conformance` and `psc`, as a program, without modules and with perl's library | 13,092 | 3, on two programs (2, 3) |
| every `.pl`, `.pm` and `.t` of perl's library, perl's own tests and the PerlOnJava tests | 7,273 | 65 lines: 2 (1), 28 (5), 1 (6), 1 (7), 1 (8), and 16 variables, each once with and once without the other modules (9) |

The first rows are of the reports of 1 to 12. For 13, 15, 16 and 17 both ran over 8,183 files outside our own test data: every
`.pl`, `.pm` and `.t` of perl 5.42.0's library, of perl's sources and of PerlOnJava. The chart refuses 49 of them whole, and
`flow` gave up on two (IO-Compress's `generic.pl` and perl's `t/op/taint.t`): of these 51 nothing is compared.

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

**How often:** in the 10,934 files of perl's library and the corpora the error shows in none, neither with this rule nor
with the wider one that `flow` had before it. The loss is seen only in programs written to show it.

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

## 8. No difference any more: a name with `::` after the name of a sub

```perl
use Test::More tests => 1; is Foo::Bar(1), 2;
```

Both say that nothing declares `Foo::Bar`. Where the program has a package `Foo::Bar` with a sub `is`, `flow` calls that
method, as perl does, and says nothing of the name. The number keeps its place, as other sections are named by theirs.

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
| 173 | a call by a name that other code may give another sub | false in the programs shown, but for 12 places, a loss | 10.3 |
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

One is a loss, 12 calls in one test file with `*{'audit_void'} = \&{'audit_source'};`. The names are constants there, and
`flow` does not read them. The other 9 were calls of `utf8::is_utf8`, which is declared since.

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

## 11. `utf8::is_utf8` is declared: what `psc` stops saying

`flow` needs to know that `utf8::is_utf8` gives true or false. So `utf8` has a file of its own now, like `Carp` and `List::Util`,
and `psc` no longer looks for `utf8.pm` itself. Of the 110 files of the corpora that call `utf8::is_utf8`, and a quarter of the
others that name `utf8`, that takes away two notes and changes nothing else.

| Where | `psc` said | perl |
|---|---|---|
| perl's `lib/locale.t`, line 2401, `no utf8;` | utf8 is not found, but perl may look elsewhere | run from its directory `t`, as it is meant to be: finds it |
| perl's `lib/utf8.t`, line 18, `no utf8;` | the same | the same |

It takes away one true error as well, which no file of the corpora has:

```perl
BEGIN { @INC = '../lib' } no utf8;
```

- **before:** error: Can't locate utf8.pm in @INC. **now:** nothing.
- **perl:** refuses the program where there is no `../lib/utf8.pm`, and runs it where there is one.
- It is so today for `use Carp` and `use List::Util`, and for each other module that has a file of its own. For `use strict`, which has
  none, the error is there.

## 12. `psc parse`: a reading taken where none was

`psc parse` shows `unsettled` where it cannot tell how perl reads something. `flow` can tell in these, and takes what perl takes.
Over 8,505 files that parse, each text once, 13.5 million nodes, the trees differ in seven files.

| Program | Where | infer | flow, and perl (`-MO=Deparse`) |
|---|---|---|---|
| `isa Local::Child("x")` without the feature `isa` | PerlOnJava's `indirect_isa_feature_gate.t`, lines 10 and 11, and three small programs of our own | unsettled | the method: `'Local::Child'->isa('x')` |
| `$t = Tgetent Term::Cap ({OSPEED => 9600});` | perl's `Term/ReadLine.pm`, line 379, and `ext/re/re.pm`, line 44 | unsettled | the method: `'Term::Cap'->Tgetent({'OSPEED', 9600})` |
| `sub _and($) {...} is _and native_to_uni("waf"), native_to_uni('# '), 'x';` | perl's `t/op/bop.t`, lines 99 to 104 | unsettled | the sub `_and`, with one argument |

No file has a node where the two take different readings. Not compared: nine files over 400,000 bytes, and two that `flow` gives
up on (`generic.pl` of IO-Compress and `t/op/taint.t`).

## 13. A value that does not fit what reads it

Two rules say how much each weighs:

- **perigrin's ruling** (2026-12-29): what perl runs but warns about is an error, as `1 + undef` is today. A string that
  is no number stays a warning.
- **The orchestrator's call**, shown to perigrin on 2026-12-29 and not objected to, but no ruling: where perl dies, the
  report has perl's own words and is an error; what perl runs without a word is a warning.

Compared over the 1,508 files of the unit corpus, without
an option. No line of that corpus has a report of 13.11. The counts over all 8,183 files are in 16 and 17. Every program below was run by perl 5.42.0 and 5.44.0 with `-w`, and both say the same.

### 13.1 Lost: a conversion that the program asks for (23 places, true reports)

By the specification, `$x + 0` and `"" . $x` ask for a conversion, and nothing is said of one. Perl still warns where the
text is no number, so these are **true reports that the rule loses**, and not false ones.

```perl
my $x = "" + .0;
my $y = " " / 0.1e1;
my $s = "3abc"; my $z = $s + 0;
```

`code_too_large.t`, 23 places without an option; `numification.t` and others with `--warn-lossy-coercion`.

- **infer:** `left operand of "+": expected Num, got Str`; for the last, `lossy coercion of Str to Num` with the option.
- **flow:** nothing.
- **perl:** `Argument "" isn't numeric in addition (+)`, and the like for each. A reference (`0 + $r`, `"" . $r`,
  `"" . qr/a/`) is converted without a word: there the silence is right.

### 13.2 Lost: infinity as a number (3 places)

```perl
use POSIX; my $x = POSIX::HUGE_VAL() > 1;
```

- **infer:** `left operand of ">": expected Num, got Inf`.
- **flow:** nothing.
- **perl:** nothing. The warning is wrong.

### 13.3 Lost: a sub of a module, where anything may be assigned to a glob (1 place, a true report)

```perl
use Scalar::Util qw(weaken);
Scalar::Util->import('unweaken');
my $n = 42; weaken($n);
```

`refcount/weaken_edge_cases.t:19`.

- **infer:** `call to weaken: argument 1 expects Undef|Ref, got Int`.
- **flow:** nothing: a method that is not read may give `weaken` another sub. Without the second line it says the same as
  `infer`.
- **perl:** `Can't weaken a nonreference`.

### 13.4 Lost with an option: a file handle that a sub gives

```perl
use File::Temp "tempfile"; my ($fh, $name) = tempfile(); close $fh;
```

- **infer**, with `--warn-possible-undef`: `call to close: argument 1 expects Glob, got Scalar`.
- **flow:** nothing. That a handle may be undef is said only where it is certain (13.6).
- **perl:** nothing. The error is wrong.

### 13.5 An undef on one path: a note without an option

```perl
my $e = @ARGV ? 1 : undef;
my $x = "n $e";
```

- **infer:** nothing without `--warn-possible-undef`, except of an operand and an argument.
- **flow:** the note `part of a string: expected Str, got Undef|Int; line 1 gives the undef, on one path of several`,
  where the program itself writes the undef, or leaves the variable without a value, and nothing in between may have
  replaced it, and where the rest of what the value may be is known. Of a value that may be anything nothing is said: the
  undef is one that some element of a shared hash was given, most of the time. Nor is there a note, without
  `--warn-possible-undef`, of an element that is one of several, of `$1`, of what a `read` that fails leaves, or of what only
  code that is not read may bring about, as a `last` out of the block or another sub in the place of `die`.
- `my $x; $x = 1 if $c; $x + 1` keeps its note. 17.2 says how many of them are right.
- **perl:** `Use of uninitialized value $e in concatenation (.) or string`, when that path is taken.

### 13.6 New: undef where infer does not look (25 places with 13.7)

`infer` says nothing of any of these. It knows the undef of `my $u = undef;`, but not that of `my $u;`.

| Program | flow | perl |
|---|---|---|
| `my $u; my $x = $u + 1;` | `left operand of "+": expected Num, got Undef` | `Use of uninitialized value $u in addition (+)` |
| `my $u; my $x = "a $u";` | `part of a string: expected Str, got Undef` | `… in concatenation (.) or string` |
| `my $u; $u =~ /x/;` | `left operand of "=~": expected Str, got Undef` | `… in pattern match (m//)` |
| `my $u; my $x = -$u;` | `operand of "-": expected Num, got Undef` | `… in negation (-)` |
| `my $u; my @x = 1 .. $u;` | `end of the range: expected Int, got Undef` | `… in range (or flop)` |
| `my %h; my $u; my $x = $h{$u};` | `hash key expects Str, got Undef` | `… in hash element` |
| `my $u; close $u;` | `call to close: argument 1 expects Glob, got Undef` | `… in ref-to-glob cast` |
| `use strict; my $u; my @l = @$u;` | `Can't use an undefined value as an ARRAY reference` | the same, and dies |

### 13.7 New: what is not the kind of reference that is asked for

| Program | flow | perl |
|---|---|---|
| `my $r = {a => 1}; my $x = $r->[0];` | `Not an ARRAY reference: this is a HashRef` | `Not an ARRAY reference` |
| `use strict; my $s = "abc"; my @l = @$s;` | `Can't use a string as an ARRAY ref while "strict refs" in use: this is a Str` | `Can't use string ("abc") as an ARRAY ref while "strict refs" in use` |
| `my $s = "abc"; my $x = $s + 1;` | `left operand of "+": expected Num, got Str`, a warning | `Argument "abc" isn't numeric in addition (+)` |

### 13.8 One fault, one report

```perl
my $u = undef; my $x = $u + 1; my $y = $u + 2;
```

- **infer:** two errors.
- **flow:** one, at the first. The others say nothing new of the same value.
- **perl:** warns twice.

### 13.9 A question for the switch: a number compared with an undef, and a string that is no number

```perl
my $u = undef; my $x = $u == 1;
my $y = 42 + "x";
```

- **infer and flow:** `left operand of "==": expected Num, got Undef`, a **warning**, for `==`, `!=`, `<`, `>`, `<=`,
  `>=` and `<=>`; and `right operand of "+": expected Num, got Str`, a **warning**. For `$u + 1`, and for `$u eq "a"`, it
  is an error.
- **perl:** `Use of uninitialized value $u in numeric eq (==)`, and `Argument "x" isn't numeric in addition (+)`. It warns
  of both, and goes on.
- **Why they are warnings today:** of the comparisons, the comment in `internal/infer/judge.go` says that these operators
  "execute via coercion in every case". No ruling names them. By the words of the ruling of 2026-12-29 on the new reports
  both would be errors; as recorded results of today they stay as they are until perigrin says otherwise.
- **How many lines of today's records would go from a warning to an error**, without an option:

| Record | a comparison with an undef | a string that is no number |
|---|---|---|
| the unit corpus (1,508 files) | 0 | 351; without `code_too_large.t`, 4: `postderef.t` 3, `compile_warning_handler.t` 1 |
| `internal/psc/testdata/lib_baseline.txt` | 2 | 0 |
| perl's `t` (no record of today, for the measure) | 12 | 8 |
| perl's library, `lib/5.42.0` (the same) | 0 | 0 |

### 13.10 New: what a sub of the file reads its parameters as, said at the call

`infer` says nothing of these. `flow` says at the call what the sub does with the argument, once, and nothing inside
the sub then, where every call of it is known.

| Program | flow | perl, inside the sub |
|---|---|---|
| `sub f { my ($x) = @_; $x * 2 } f(undef);` | `call to f: argument 1 expects Num, got Undef; line 1 reads it with "*"`, an error | `Use of uninitialized value $x in multiplication (*)` |
| the same with `f()` | `call to f: argument 1 is missing; line 1 reads it with "*"`, an error | the same |
| the same with `f("abc")` | `call to f: argument 1 expects Num, got Str; line 1 reads it with "*"`, a warning | `Argument "abc" isn't numeric in multiplication (*)` |
| `use strict; sub f { my ($l) = @_; $l->[0] } f({});` | `call to f: argument 1 expects ArrayRef, got HashRef; line 1 reads it with "->[0]"`, an error | `Not an ARRAY reference`, and dies |
| `sub f { my ($x, $y) = @_; return 1 if $y; $x + 1 } f(undef, 0);` | the text of the first, with `, on one path of several`: a note | warns when it comes there |
| `use strict; my $c = []; $c->();` | `Not a CODE reference: this is an ArrayRef`, an error | `Not a CODE reference`, and dies |

A string whose content is not known, as in `f("a" . $x)`, is said of with `--warn-possible-mismatch` only, at a call as
anywhere else. A string that is proven to be no number, `f("abc")` or `f("")`, needs no option. **This is the orchestrator's
call of 2026-12-30, not a ruling by perigrin, and it departs from the specification, by which a call is told without being
asked.** Over 8,183 files outside our own test data (perl's library, perl's sources and PerlOnJava) it was said 4 times
without an option, and all 4 were false. Perl warns by what the string holds, and the type has no proof of that:

| Program | the string is | perl |
|---|---|---|
| `f(sprintf "%d", 3.5)` | always a number | no word |
| `my ($n) = $s =~ /(\d+)/; f($n)` (3 of the 4) | a number, but for digits of another script | no word |
| `f(lc $x)` | anything | by its content |

The fourth was a wrong type, which is right now: `for my $row (0 .. $height - 1)` counts, whatever the end is.

`while (<STDIN>) { f($_) }` is not reported, by `infer` neither: the type of `$_` is any value there. `for (@ARGV) { f($_) }`
is.

The hint `Add guard: if (defined($x)) { ... }`, or `ref($x)`, is given at such a call too. `infer` has it at a call of a
builtin only; its third one, `builtin::is_bool`, is dropped, as no program was found that makes it.

### 13.11 New: a call that the signature refuses

`infer` says nothing of these. `flow` has perl's own words, and perl dies of each. Named parameters are of perl 5.44.

| Program | flow and perl |
|---|---|
| `use v5.36; sub f ($x, $y) { 1 } f(1);` | `Too few arguments for subroutine 'main::f' (got 1; expected 2)` |
| `use v5.36; sub f ($x, $y = 5) { 1 } f(1, 2, 3);` | `Too many arguments for subroutine 'main::f' (got 3; expected at most 2)` |
| `use v5.36; sub f ($x, %h) { 1 } f(1, 2);` | `Odd name/value argument for subroutine 'main::f'` |
| `use v5.44; sub f ($x, :$y) { 1 } f(1);` | `Missing required named parameter 'y' to subroutine 'main::f'` |
| `use v5.44; sub f ($x, :$y) { 1 } f(1, y => 1, z => 2);` | `Unrecognized named parameter 'z' to subroutine 'main::f'` |

Nothing is said of a call with a list of unknown length, or with a name that is worked out. 200 random files of 60 calls
each, on perl 5.42.0 and 5.44.0, had each such report in perl's words and none that perl does not have.

### 13.12 New: a list of another number of values than its place takes

`infer` says nothing of these. Perl itself warns of the first two, and of the third and fourth where
the whole list is odd. The code is `value-count`.

| Program | flow | perl |
|---|---|---|
| `my %h = (1, 2, 3);` and `{ 1 }` | `Odd number of elements in hash assignment`, `... in anonymous hash`, an error; quiet under `no warnings 'misc'` | the same words, a warning |
| `my %h = {};` | `Reference found where even-sized list expected`, an error | the same words, a warning |
| `sub e { return } my %h = (name => e(), role => 1);` | `the value of "name" is an empty list here: the next key becomes its value`, an error | `Odd number of elements in hash assignment`, or no word where the whole is even |
| `sub p { return (7, 'role', 8) } my %h = (name => p());` | `the value of "name" is 3 values here: the others become keys and values of their own`, a warning; an error where the whole list is odd | no word where the whole is even |
| `sub e { return } sub f { my ($x, $y) = @_; ... } f(e(), 1);` | `argument 1 of f is an empty list here: the arguments after it move`, a warning | no word |
| `sub p { return (1, 2) } my $x = p();` | `this keeps the last of 2 values`, a warning | no word |

A list that is written out at the call, `f(@x[0, 1], 1)` or `f((1, 2), 3)`, is meant, and so is `scalar p()`: nothing is
said of these. Something is said only where the number is known for certain. Nothing is said of what may be an empty list, as in
`ok($x =~ /re/, 'name')`, where a match that fails gives none. A sub's `return` that hands on what another gives is said
of only where every caller wants one value. Random lists in hashes were held to perl 5.42.0 and 5.44.0: no report that
perl does not have, and none missing where the number is known.

### 13.13 New: an undef that a package variable has from the start

```perl
$self->{CCFLAGS} = $Config{ccflags} . ' -DSTRUCT_TM_HASZONE';    # the whole of a hints/*.pl of perl
```

- **infer:** nothing.
- **flow:** `left operand of ".": expected Str, got Undef, unless other code gives %Config a value`, a **note**.
- **perl:** warns `Use of uninitialized value` where the file runs by itself. `ExtUtils::MakeMaker` reads it with `do` and
  has given `%Config` and `$self` their values before.

Where the file assigns the variable as a whole, or has `local` or `my` of it, it is an error as for any other. In a sub it is
the same note as outside one.

`my $f; my $is = defined &$f;` is new too: `operand of "&": expected CodeRef, got Undef`, an error, where perl warns `Use of
uninitialized value $f in subroutine dereference`. `infer` says nothing.

So is the key of a list that fills a hash. `my $u; my %h = ($u => 1);` and `{ $u => 1 }` say `hash key expects Str, got Undef`,
an error, where perl warns `Use of uninitialized value $u in list assignment`, or `in anonymous hash ({})`. For a reference,
`my %h = ($r => 1)`, it is the note of `$h{$r}`, and with `--warn-lossy-coercion` only. `infer` says nothing of either.

### 13.14 No difference, for the record: three errors of today that `flow` has too

Found when the errors over perl's own files and PerlOnJava's tests were read by hand.

- **False:** `use IO::Select; IO::Select::has_error();`, in perl's `dist/IO/t/io_sel.t`, lines 120 and 127. Both say
  `no declared candidate takes 0 argument(s)`, an error. Perl runs it, gives an empty list, and warns only that the method
  is deprecated. The declaration asks for an object in every candidate. One more in `IO/Select.tpm` ends it:
  `multi sub has_error () List[FileHandle|BlessedRef|Int|ArrayRef];` (tried, and not built in).
- **False:** `my $u; my @f = glob($u);` and `glob(undef)`. Both say `argument 1 expects Str, got Undef`, an error. Perl 5.42.0
  and 5.44.0 run it and say nothing, also under `use warnings`. `Str|Undef $pattern` in `CORE.tpm` ends it (not built in).
- **True:** `ok(defined $str || $str eq '', ...)`, in PerlOnJava's `dereference_syntax.t`, line 143. The right side runs only
  where `$str` is undef, and perl warns there each time: `Use of uninitialized value $str in string eq`. The value never
  is undef in that test, so nobody sees it.

## 14. A sub that `BEGIN` may put in the place of a builtin or a constant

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

## 15. New: calls of a method

`infer` says nothing of these. Where perl dies, `flow` has perl's words and an error. Both perls say the same but for the last.

| Program | flow | perl |
|---|---|---|
| `my $u; $u->m;` | `Can't call method "m" on an undefined value` | the same |
| `my $r = []; $r->m;` | `Can't call method "m" on unblessed reference: this is an ArrayRef` | `Can't call method "m" on unblessed reference` |
| `package A { sub new { bless {}, shift } } A->new->m;` | `Can't locate object method "m" via package "A"` | the same |
| `my $o = @ARGV ? A->new : B->new; $o->m;`, where only `B` has `m` | the text above with `, on one path of several`: a note | dies when it is an `A` |
| `class P { method m ($x) { } } P->new->m;` | `Too few arguments for subroutine 'P::m' (got 0; expected 1)` | 5.42.0 the same; 5.44.0 counts the object: `got 1; expected 2` |

Nothing is said where a class has a parent that is not in the file, an `AUTOLOAD`, or a method that a module or a worked-out name may have added.

## 16. Lost: what `infer` reports and `flow` does not

By line, over the 8,183 files, without an option:

| Reports | What they are |
|---|---|
| 76 `missing-module`, 59 and 23 `syntax` | from psc and the chart, not from `infer`; they stay with the switch |
| 3 `loop-changes-array` | made by psc itself, in the same way |
| 58 warnings `coercion-mismatch` | 25 true: `code_too_large.t` 23 (13.1), `repeat.t` 2; 33 false |
| 23 errors | 9 true: `reduce.t` 6, `weaken_edge_cases.t` 2, `repeat.t` 1; 14 false |
| 14 notes | 7 on one path, below; 3 more true, of a handle; 4 false |

The true ones, each with its reason:

- `cpan/Scalar-List-Utils/t/reduce.t`, lines 121, 124, 154, 156, 160 and 162: `reduce` with what is no code. The file runs
  `eval "$a + $b"`, a text that nobody has read, and that may define a `reduce`.
- `weaken_edge_cases.t:19`, in two copies: 13.3.
- `t/op/repeat.t`, lines 34 to 36: `$a x undef`, `$a x "foo"`, `$a x "3rd"`. `$a` and `$b` belong to `sort`, so they have any
  value, also an object with an `x` of its own. With `$v` in the place of `$a` all three are said.
- `t/op/dbm.t:67`, `t/op/readline.t:280`, `t/op/tiehandle.t:274`: an undef given to `dbmopen`, `readline` and `print`. Where the
  word `tied` or `dbmopen` stands in the file, a handle may be tied, and what is done to it is a call of its class.

One that an earlier state of `flow` had as an error, and `infer` never, is a note now: `$found = $found + 1` in `t/test.pl:1333`, of a
`my $found;`. perl warns there. Further down in the loop stands `die "Could not find ..." unless $found;`, a call that ends the program
behind a test of `$found`, and so it is taken for a guard: it comes after the line in each turn, and before that of the next one.

**Seven notes on one path**, of an undef that the program shows. The rest of what the value may be is not known there, and by the
rule of 13.5 nothing is said without `--warn-possible-undef`:

| Place | Why the rest is not known |
|---|---|
| `Term/ANSIColor.pm` 533 and 538, `$attr . $_` | another sub may stand in the place of `color` |
| `lib/perl5db.pl:2518`, `"$_" . (defined(${...}) ? ... : undef)` | a variable that is found by a name that is worked out |
| `t/op/pack.t` 582 and 583, `$total - $mult` | `$total` may be an object, and so what `/` gives |
| `t/test.pl:1091`, `"tmp_" . _num_to_alpha($$)` | another sub may stand in the place of `_num_to_alpha` |
| `JSON/PP.pm:875`, `$ch !~ /[0-9a-fA-F]/` | another sub may stand in the place of `next_chr` |

The false ones: `attrs.t` 12 and `coretests.pm` 10; `CompTestUtils.pm` 3 and `is_deeply` in `bless.t` 2, which take a list for a value;
NaN and Inf as numbers, 6 (13.2); `POSIX::kill` and `raise` with the name of a signal, 2; `splitpath` with a number as a
truth, 2; `File/stat.t:243`, `Getopt/Std.t:38`, `<<` before a text, 2, `scalarutil-proto.t:69`, `defined.t:19` and `parser.t:580`.

Seven more are false, each looked at alone:

- `coreamp.t` 352, 353, 475 and 488, `&CORE::bind('foo', 'bear')`, `&CORE::close('tototootot')` and `&CORE::connect('foo', 'bar')`:
  "expects Glob, got Str". perl takes the string as the name of a handle. It says nothing of its kind, but warns that the handle is
  not open.
- `CPAN/Distribution.pm:3555`, `die $provider`: the `undef` comes with the status 0, and this line only with a status below 0.
- `term_demo.pl:45`: `findConsole` gives two names on every path.
- `clean_perlonjava_unicode_collate.pl:57`, `unlink $p`: `next unless -e $p` stands before it.

## 17. New: each report that `infer` does not have, with a verdict

Over the same files `flow` has 352 reports on lines where `infer` has none: 167 errors, 7 warnings and 178 notes. All were read
by hand, the notes with their source.

### 17.1 Errors and warnings: 174, none false in these files

That holds for the files that were read, and is no proof for others. `aggregate.pl`, one of `psc`'s own tests, had a false error that
none of these files showed:

```perl
sub d { my $k = shift; if ($k eq 'A') { my @d = @{ shift() } } }
d('H', {});    # perl says nothing; flow said: error: Not an ARRAY reference: this is a HashRef
```

What a call gives, read where that call may not come, is no error since: it is a note, "on one path of several". The same
goes for an argument that is missing, for a variable of the code around the sub, for a sub or a closure that the branch calls, and
where a sub that is called before may `exit` or `die`. One place in the code (`byCall`) sees to all of it. Of the errors in these files
four became notes, in `TestThread2.pl` and `TestThreadEval.pl`: a closure, given to a thread, reads a variable of the file.

Most stand in tests that ask for the very fault: `avhv.t`, `range.t`, `hashwarn.t`, `lvref.t`, `array_autovivification.t`. The ones that
can be argued about, one by one:

| Place | Line | Text and level | Why |
|---|---|---|---|
| `t/op/do.t:98` | `$x = sub { do { return do { 1; @a }, do { 2; @b } }; 3 }->()` | `this keeps the last of 2 values`, a warning | perl says nothing; the test wants it so |
| `caller_wantarray_context.t:20` | `my $scalar = context_sensitive_function();` | the same with 3 values, a warning | perl says nothing |
| `Devel/OverloadInfo.pm:82` | `stash_with_symbol($class, '&()')` | the same with 2 values, a warning | the sub is written to `return ($stash, $value_ref)`; perl says nothing |
| `Net-SSLeay/t/local/11_read.t:46` | `next if skip_round($round);` | the same with 2 values, a warning | perl says nothing |
| `examples/japh.pl:1` | `sin sort split \| not exp` | `call to sin: argument 1 expects Num, got Undef`, an error | perl warns of it, in a program made to look odd |

`dereference_syntax.t:143` (13.14) is one that `infer` has too.

### 17.2 Notes: 178, of which 90 tell of what cannot happen

A note says that the program has a path that leaves an undef. The path is there in all 178. In 88 a run may take it. In 90
something else in the program rules it out, and `flow` does not see that:

| Why it cannot happen | Example | Notes |
|---|---|---|
| another variable or test tells the same | `$best_similarity < 0.7` and `die`, then `$best_match` | 65 |
| the sub that ends the program is not read | `unless (defined $nm) { skip_all "..." }`, in `libperl.t` | 8 |
| a loop that runs once at least, or a match that cannot fail | `while (defined ...)` over the file's own `__DATA__` | 16 |
| a call creates the array | `f(@$u) or die "@$u"`, where `$u` is a parameter: `Encode/t/piconv.t:37` | 1 |

So a new note of this kind is right about as often as not. On 22 more lines `flow` has a note where `infer` has a report today.
It is said without an option, as perigrin ruled for `my $x; $x = 1 if $c; $x + 1`. Question 13 in 19.3 asks whether that is still right,
with the numbers of perl's library.

### 17.3 Notes on an argument that a sub reads on one path of several

14 of the notes of 17.2 say this at a call. In all 14 the argument is an undef or is missing; none is of a wrong kind of reference, so
the common sub that asks `ref $x eq 'ARRAY'` gives none here. 5 can happen: `Porting/bench.pl:1859`, `CPAN/FirstTime.pm:2103`,
`t/comp/multiline.t:86` and `:90`, `benchmark_memory.pl:164`. 9 cannot, as the sub tests another argument, or another variable made of
this one, first: `run_ci_evidence.pl` (4), `ExtUtils/MakeMaker.pm` (2), `audit_regex_warn_mode_retirement.t` (2), `Encode/t/piconv.t` (1).

Of the 8,183 files, 51 are not in these counts: the parser refuses 49 when it is given the whole file, as it is
for `infer`, and `flow` gave up on 2, `generic.pl` of IO-Compress and `t/op/taint.t`.

### 17.4 The new reports of the plan

`infer` has none of these. perl 5.42.0 and 5.44.0 do as the table says:

| Program | Report | perl |
|---|---|---|
| `class P { field $x :param = 0; } P->new(y => 1);` | error `Unrecognized parameters for "P" constructor: y` | dies so; 5.42.0 spells it `Unrecognised` |
| `class P { field $x :param; } P->new;` | error `Required parameter 'x' is missing for "P" constructor` | dies so, and names the class that has the field |
| `package N { use overload '""' => sub { [] } } "$n"` | with `--warn-lossy-coercion`, a warning ``the overload of `""` in N gives ArrayRef, of which the address is taken`` | silent: the text is `ARRAY(0x...)` |
| `package M { use overload '+' => sub { 'nope' } } $m + 1` | with `--warn-possible-mismatch`, a warning ``the overload of `+` in M gives Str, and no number`` | silent |

The second pair is told only where perl can call no other overload, which hangs on `fallback`, on `nomethod` and on what else the
class has; `TestOverloadsAgainstPerl` holds that to what perl calls. A `class` that a module brings, as that of Object::Pad, is not
perl's: nothing is said of its `new`, and its objects are any value.

`P->new(%h)`, an odd number of values, and a class with an ADJUST block that may end the program are passed over.
`TestConstructorsAgainstPerl` holds 300 calls to what perl says of them, on both.

With `--warn-possible-mismatch`, or as a note, `$_[0]{x}` was told of what the calls give at another place of `@_`:
`sub f { $_[0]{x} } f({}, 5)`. It is held to its own place now, but where the sub changes `@_`.

## 18. The tests of `psc` in a build with `flow`

The switch is the day when psc runs on `flow` and no longer on `infer`. `go test -tags flow ./internal/psc` runs psc's own tests as
they will be then, and 12 of them fail. No test and no recorded text was changed for it. Each row is one question: is the new answer
right, and may the test say so? "perl" is what 5.42.0 and 5.44.0 both do.

**Tests 1 and 2**, `TestCheckCommandOnLoweredTree` and `TestLSPDiagnosticsMatchGolden`: the same seven programs, checked on the command
line and in the editor. Proposed for all seven: record the new text and level.

| Program | Today | With `flow` | perl |
|---|---|---|---|
| `my @a = (1, 2); my $l = length(@a);` | error `call to length: argument 1 expects Undef\|Str, got Array` | warning `length() used on @a (did you mean "scalar(@a)"?)` | warns, in the same words |
| `length(@ARGV)`, in a block given to a sub of a module | error `call to length: argument 1 expects Undef\|Str, got Array` | warning `length() used on @ARGV (did you mean "scalar(@ARGV)"?)` | warns, in the same words |
| `length(1 ? @a : "x")` | error `call to length: argument 1 expects Undef\|Str, got Str\|Array` | warning `length() used on @a (did you mean "scalar(@a)"?)` | warns, in the same words |
| `my $obj; $obj->method();` | nothing | error `Can't call method "method" on an undefined value` | dies, in the same words |
| `my $x; my $y = $x + 1;` | nothing | error `left operand of "+": expected Num, got Undef` | warns: `Use of uninitialized value $x in addition (+)` |
| `my $s = "abc"; my $n = $s * 2;` | nothing | warning `left operand of "*": expected Num, got Str` | warns: `Argument "abc" isn't numeric in multiplication (*)` |
| `my $s = "abc"; my $b = $s == 1;` | nothing | warning `left operand of "==": expected Num, got Str` | warns: `Argument "abc" isn't numeric in numeric eq (==)` |

**Tests 3 to 12:**

| Test | Program | Today | With `flow` | perl | Proposed |
|---|---|---|---|---|---|
| 3, `TestReviewFixesAddNoFalsePositives`, first part | `my %h = (a => 1); my @x = %h; print length(@x);` | error `call to length: argument 1 expects Undef\|Str, got Array` | warning `length() used on @x (did you mean "scalar(@x)"?)` | warns, in the same words | the test looks for the warning |
| 3, second part, which asks for no report at all | `if ($k eq 'HASH') { @d = %{ shift() } } elsif ($k eq 'ARRAY') { @d = @{ shift() } }`, called as `decls('HASH', { a => 1 })` | nothing | note `Not an ARRAY reference: this is a HashRef, on one path of several` | nothing: `'HASH'` always comes with a hash, so the note is false | the note stays, and the test asks for no error and no warning |
| 4, `TestCheckOneRefusedOtherAnalysed` | `my $u = undef; my $x = $u + 1; my $y = $u + 2;` | error `left operand of "+": expected Num, got Undef`, on both sums | the same error, on the first sum only: one fault, one report | warns at both | the test asks for the first. It is about something else: that a file is checked where the one beside it cannot be read |
| 5, `TestBlankedTextKeepsAnswers` | `%all = (two => $none + 2);` and below it `print $none . 'a';`, with `my $none = undef;` | an error at each: `left operand of "+": expected Num, got Undef` and `left operand of ".": expected Str, got Undef` | the first only | warns at both | the second line reads another undef, so that there are two errors again. The test is about what stays while a line is being typed |
| 6, `TestKeptErrorGoesWithItsCause` | `print $x . 'a';` and below it `print $x + 1;`, with `my $x = undef;`; the test then breaks the first line | an error at each, as in 5 | the first only, and that line is broken, so that no error is left to watch | warns at both | the line that is broken reads another undef |
| 7, `TestCheckNoPerlMissIsGapNotRefusal` | `length(@ARGV)` in a block given to `block` of `My::Block`, a module that is not found | note `call to length: argument 1 expects Undef\|Str, got Array, ...` | note `length() used on @ARGV (did you mean "scalar(@ARGV)"?), unless My::Block, which is not found, changes that` | dies at the `use`; with the module it warns in these words | the test looks for the new text |
| 8, `TestShebangInclude` | the same program, with the module in a directory that the `#!` line names | error `call to length: argument 1 expects Undef\|Str, got Array` | warning `length() used on @ARGV (did you mean "scalar(@ARGV)"?)` | warns, in the same words | the test looks for the new text, by which it sees that the module was found |
| 9, `TestTouchedTextHasNoAnswer` | `die $foo; warn ${foo};` | the hover of `${foo}` says `Int` | the hover says nothing | never comes to the `warn` | `warn` in the place of `die`. The test is about what an edit touched |
| 10, `TestCheckStrictReportsUnknown` | `print frobnicate();` with `--strict` | error `call to print: argument 1 expects Str, got Unknown` | nothing | dies: `Undefined subroutine &main::frobnicate called` | the test goes, as `--strict` is dropped at the switch |
| 11, `TestLSPHonoursOptions` | the same line in the editor, with `--strict` | the same error | nothing | the same | its part on `--strict` goes. Its other parts pass and stay |
| 12, `TestPSCCheckLibBaseline`, first part | `Test.pm:264` of perl's library, `$str =~ s<[^ ...]><sprintf('\\x%02X',ord($1))>eg;` | nothing | error `call to ord: argument 1 expects Str, got Undef` | the pattern has no group, so `$1` is undef and perl would warn. The branch is for EBCDIC: here no run comes to it | the error is true: it goes into `lib_true_positives.txt`, the list of errors in perl's library that are right |
| 12, second part | all files of perl's library | 220 notes, and 220 is the limit | 244 notes: 5 are gone and 29 new, of which 11 are true and 18 false (18.1) | | the limit goes to 244 |

### 18.1 The notes over perl's own library

The error, `Test.pm:264`: `call to ord: argument 1 expects Str, got Undef`. It is true, as the pattern there has no group. The
branch is for EBCDIC, so here perl never comes to it. Proposed: it goes into the list of true ones.

The notes, all read:

| | Today | With `flow` | Gone | New | New and true | New and false |
|---|---|---|---|---|---|---|
| of an import that is not read | 216 | 215 | 1 | 0 | | |
| of an undef on one path | 4 | 29 | 4 | 29 | 11 | 18 |
| together | 220 | 244 | 5 | 29 | 11 | 18 |

The one import that is gone is one of two in `B/Terse.pm`, whose names now stand in one note, as both come from `B`. Nine others are
the same note at another place or with another text. The four undefs that are gone are true, and stand in 16. "True" is
that a run can do it, not that one often does.

**True, 11.** `CPAN/FirstTime.pm:2103` and `CPAN/Index.pm:295`, with `$CPAN::DEBUG` only; `CPAN/Mirrors.pm` 522 and 523;
`ExtUtils/CBuilder/Platform/VMS.pm:142` and `ExtUtils/Liblist/Kid.pm:477`, a group that may not take part;
`ExtUtils/Install.pm:1249`, of an object that nothing was added to; `File/Fetch.pm:719`; `I18N/LangTags.pm:197`;
`Unicode/Collate.pm` 406 and 433.

**False, 18.** In each, two facts of the program go together, and `flow` knows them only one by one. Each says that
one line gives an undef that reaches another, and here the program sees to it by other means that it does not. Question 13 in 19.3 asks
whether such notes are worth having.

| Kind | Places | Short | What the code makes sure of |
|---|---|---|---|
| a number says how far the program is | `Pod/Simple/PullParser.pm` 376, 378, 402, 434, 436 | `if ($n == 0) { $t = ''; $n++ } elsif ($n == 1) { $t .= $x }` | `$n` is 1 only after `$t` was set |
| a list is not empty | `ExtUtils/Constant/Base.pm:560`, `Math/BigInt/Calc.pm:991`, `Net/Netrc.pm` 66 and 70 | `$s += $_ for values %h; $s / keys %h` | the loop has run; and a `stat` that gives anything gives all 13 |
| another value was tested | `Pod/Perldoc.pm:819`, `Sys/Syslog.pm:507`, `Math/BigInt/Calc.pm:1122` | `if ($p or $q) { my $n; $n++ if $p; $n++ if $q; $n > 1 }` | one of the two holds; two variables that are set together; an empty `$@` after the `eval` that assigns |
| what a sub was given has been looked at | `I18N/LangTags.pm` 800 and 808, `ExtUtils/MM_VMS.pm:1036` twice | `for (grep ok($_), @_) { $h{code($_)} = 1 }` | `code` gives undef only for what `ok` keeps out; `split` gives a first part of each text but an empty one |
| the data are known | `Unicode/Collate/CJK/Korean.pm:35` | `while (<DATA>) { if (/^A/) { $p = [1] } else { f(@$p) } }` | the first line of the data starts with `A` |
| a sub may have been replaced | `Net/Ping.pm:1549` | `croak('no') unless defined $x; vec($w, $x, 1) = 1` | nothing puts another sub in the place of `croak`, but the file writes globs by names it works out |

Two more stood here, `ExtUtils/CBuilder/Platform/VMS.pm:280` and `ExtUtils/Liblist/Kid.pm:635`, `@{$h{a}} if exists $h{a}`: the hash that
`my` makes empty gives no undef to an element that is there. They are gone. Where the program puts an undef there, the note stays.

Proposed: the limit goes to 244 at the switch, with the counts above beside it.

### 18.2 The hover and the definition

Asked of every place of 759 files of the library, all but the tables of `unicore` and `Unicode::Collate`. At commit 2543e1540
2,275 places had lost their hover, and 150,818 had one that had none before. No definition was lost, and 254 were new.

Most of the 2,275 were the brackets of a condition, `if (defined $host)`, the name of a sub that a condition asks, as `blessed`, and
what stands in the braces of `use constant { ... }`. They have their type again.

945 were left at 559e132d1, and 140 of those have it again: the name in `goto &f`, and the parts of a call without parentheses of a
sub from a module that is not found, `release $ctx, $self->ok(1);`. For the other 805 there is no answer in the place of these but that of `infer`, which was a guess:

| Places | Kind | Example |
|---|---|---|
| 718 | code that no run comes to, so nothing there has a value: below a `return`, `die` or `croak` | `return $self->SUPER::init_tools(@_); $self->{SHELL} \|\|= '/bin/sh';`, `ExtUtils/MM_Unix.pm:2003` |
| | in a condition that is written so | `if (0) { ... $xml->serialize(2) }`, `CPAN/Shell.pm:1959` |
| | behind a constant that is false | `warn "Flushed ..." if DEBUG;`, `CPAN/Locale.pm:151` |
| | behind a variable that nothing gives a value that lets a run in | `$switch ? " $switch" : ""`, where `$switch` is only ever `""`, `CPAN/Distribution.pm:2007` |
| 47 | the name of a glob that is worked out: a gap | `*{caller(1) . '::' . $_[1]}`, `FileCache.pm:137` |
| 40 | `next` and `return` in the place of a value, the arm of `?:` that no run takes, and the parentheses of `foreach (@_)`, which are a gap | `$tag->{$n} \|\| next`, `Pod/Simple/HTML.pm:487` |

`given`, `when`, `default`, `break`, `continue` and `~~` are followed. Before that, `simplehost.pl` of `Amiga-ARexx` had lost 44 places
and `t/op/switch.t` 2,061. The first has lost none now, and the second 53: the words `break` and `continue` themselves, as `next`.
In `switch.t` three definitions are others, and are right now: after `given (my $x = ...) { ... }` a `$x` is the one from before it.

### 18.3 Two errors that the last changes brought

Both are true, on 5.42.0 and 5.44.0:

| Place | Report | perl |
|---|---|---|
| `demo.t:108`, `$count = ($first, $second, %lvalue_hash) = @array;` with five values | `Odd number of elements in hash assignment` | warns so, at that line |
| `GameServer.pl:21`, `ServerSocket->new(2001)`, a package with nothing in it | `Can't locate object method "new" via package "ServerSocket"` | dies so |

## 19. The marks, and what is left to decide

Four words, as they are used below:

- **the switch**: the day when psc runs on `flow`, the new analysis, and no longer on `infer`. Nothing here changes psc before that;
- **a note**: what psc prints as `info:`. It says that something may go wrong on one path of the program, or that psc could not read
  something. A note may be false. An error or a warning may not;
- **a gap**: a place where `flow` does not follow the program, and so says nothing of it. In `*{caller(1) . '::' . $_[1]} = sub { ... }`
  the name of the sub is worked out as the program runs, so the hover over it is empty;
- **a number in brackets**, as (13.1), is a section of this file, where there is more. The questions can be answered without it.

**The questions.** Each has its program and what a yes changes below. "Yes to all but 3" is an answer.

1. `flow` misses 44 true reports that psc gives today. Do you accept that? Proposed: yes (19.1).
2. `flow` also misses three kinds of true report that are not among the 44, and has no hover at 87 places where psc has one today. Do
   you accept that? Proposed: yes (19.1).
3. Is `$u == 1` with an undef `$u` an error, and no longer a warning? Proposed: yes (19.3).
4. May `IO::Select::has_error()` be declared as a call without arguments? Proposed: yes (19.3).
5. May `glob` be declared to take an undef? Proposed: yes (19.3).
6. May psc's own tests say what `flow` says? Section 18 has the 12 tests, each with a proposal; this is about all of them but for what 7
   and 8 ask. Proposed: yes (19.3).
7. May one false note stay in a test that asks for no report? Proposed: yes (19.3).
8. May the error at `Test.pm:264` go into the list of true ones, and the limit of the notes over perl's library from 220 to 244?
   Proposed: yes (19.3).
9. In three places the hover of `infer` says something else than that of `flow`: a test in a sub, a group of digits, the `eval` of a
   constant. Do you accept the answer of `flow`? Proposed: yes (19.2).
10. Shall the specification be asked to give `sprintf('%d', $v)` a type that reads as a number? Proposed: yes (19.2).
11. Are the new texts right? Proposed: yes (19.4).
12. May one mark in `programs.md` move up by a line? Proposed: yes (19.4).
13. Are notes on one path worth having, though about half of them are false? Proposed: yes (19.3).

### 19.1 A mark for each report that is lost

The table has all that `infer` says and `flow` does not. **False** means that the report of `infer` was wrong. **To accept** means that
it was true, and that perigrin has not said yet whether it may go. None is left to be fixed.

**Question 1, reports in the 8,183 files:** 44 true ones, 25 warnings, 9 errors and 10 notes. A yes changes nothing in `flow`.
A no can be for one row alone, and costs this:

- **`"" + .0`**: `flow` warns where the program asks for a conversion, and the specification has to be changed first;
- **`reduce` and `weaken`**: `flow` has to take it that code it has not read leaves the subs of a module alone. Then it calls a
  program wrong that does bring its own;
- **`$a x undef`**: `$a` has to be followed as any other variable, and what a `sort` puts there with it. That is not built;
- **handles**: the note comes also where a class handles the call, and is false there;
- **the 7 notes on one path**: `flow` tells of an undef where it does not know what else the value may be. How many false notes
  that brings was not counted.

| Program | What `infer` says | How many | Mark, and why it is lost |
|---|---|---|---|
| `my $x = "" + .0;` | warning `left operand of "+": expected Num, got Str` | 23, all in `code_too_large.t` | to accept: by the specification `$x + 0` and `"" . $x` ask for a conversion, and nothing is said of one. perl warns (13.1) |
| `eval { &reduce('foo', 1, 2) }` | error `call to reduce: argument 1 expects Code, got Str` | 6, all in `reduce.t` | to accept: the file runs `eval "$a + $b"`, a text that nobody has read and that may define another `reduce` (16) |
| `Scalar::Util->import('unweaken'); my $n = 42; weaken($n);` | error `call to weaken: argument 1 expects Undef\|Ref, got Int` | 2, one file in two copies | to accept: an `import` that is not read may bring another `weaken` (13.3) |
| `$a x undef`, `$a x "foo"`, `$a x "3rd"` | an error and two warnings: `right operand of "x": expected Int, got ...` | 3, `repeat.t` 34 to 36 | to accept: `$a` belongs to `sort` and has any value, so also an object with an `x` of its own. With `$v` for `$a` all three are said (16) |
| `readline undef;`, `print undef;`, `dbmopen(%h, $file, undef);` | a note, `call to readline: argument 1 expects Glob, got Undef, unless ...`, and the like | 3 | to accept: the files tie handles, and then the call is one of the handle's class (16) |
| `$total - $mult`, where a path leaves `$mult` undef | note `right operand of "-": expected Num, got Undef\|Int; line 580 gives the undef, on one path of several` | 7 | to accept: the rest of what the value may be is not known. Said with `--warn-possible-undef` (16) |
| `our \$TODO = \$::TODO; print $TODO;` | error `Global symbol "$TODO" requires explicit package name`. `infer` finds it, but psc holds it back and prints nothing | 14 | false: perl runs it (5) |
| `ok(tainted C, "x")`, where a `BEGIN` block makes the constant `C` | error `Bareword "C" not allowed while "strict subs" in use` | 1 | false: perl runs it (6) |
| `use File::stat; my $st = stat;`, where that `stat` takes `$_` | error: no declaration takes no arguments | 1 | false: perl runs it (7) |
| `POSIX::HUGE_VAL() > 1`, and NaN | `left operand of ">": expected Num, got Inf` | 6 | false (13.2) |
| all others of section 16 | | 33 warnings, 14 errors and 4 notes. The 6 of `HUGE_VAL` and the 1 of `stat` in the rows above are among them | false |
| `use B` in `B/Terse.pm` | two notes that an import is not read | 1 | false: the one that is left names both (18.1) |

**Question 2, the reports that are not among the 44, and the hover.** No file of the 8,183 shows the first two; the third was not
counted. A yes changes nothing in `flow`. A no costs this:

- **`f foo`**: `flow` says the error also where `foo` is a class, and refuses a program that perl runs;
- **`no utf8`**: psc has to look for the file of each module whose declarations it brings along, and to say where it is missing;
- **the second report of one fault**: easy to build, and a variable that is undef in ten lines has ten errors;
- **the hover**: a guess has to be built for these places, as `infer` has one. It is no type that `flow` worked out.


| Program | What `infer` says | Mark, and why it is lost |
|---|---|---|
| `sub f($$) {1} print "a"; my $x = f foo;` | error `Not enough arguments for main::f` | to accept: `foo` may be the class of a method call, `foo->f`, and then perl compiles it (2.1) |
| `BEGIN { @INC = '../lib' } no utf8;`, where there is no `../lib/utf8.pm` | error `Can't locate utf8.pm in @INC` | to accept: today it is so for `Carp` and each other module that has a file of its own (11) |
| `my $u = undef; $u + 1; $u + 2;` | an error at each sum | to accept: `flow` has the first, and that says all there is to know. perl warns at both (13.8) |
| hover over `next` in `$tag->{$n} \|\| next`, a `return` in such a place, an arm of `?:` that no run takes, the parentheses of `foreach (@_)` | a guess | to accept: 40 places. The first three never have a value. The parentheses have one, but `flow` does not follow them there: a gap (18.2) |
| hover over a name that is worked out, `*{caller(1) . '::' . $_[1]}`, `FileCache.pm:137` | a guess | to accept: 47 places. A gap (18.2) |
| hover over code that no run comes to, `return 1; $self->{SHELL} = '/bin/sh';` | a guess | false: 718 places. Nothing there has a value (18.2) |
| `new Foo` with a sub `new` in the package (1, 2), prose in one of our tests that parses (3), `close $fh` of a handle that a sub gave, with an option (13.4) | | false |

### 19.2 Four things that `infer` knows and the specification does not say

In three rows `infer` has a narrower type than the specification: the test in a sub, the group of digits, and `sprintf`. In the row of
`eval` it has a wider one, and no program was found where it knows more than `flow`.

| Program | Hover of `infer` | `flow` | perl |
|---|---|---|---|
| `sub is_array { my ($r) = @_; return ref $r eq 'ARRAY' } if (is_array($x)) { $x }` | `ArrayRef` | what `$x` had before | `$x->{a}` there dies: `Not a HASH reference` |
| `if ($s =~ /^(\d+)$/) { $1 }` | `Int` | `Str` | `$1 + 1` has no warning for `12`, and one for the Arabic digit three, which `\d` matches too |
| `my $x = eval '1 + 2';` and `eval '[]'` | `Any` | `Scalar` | 3, and an array |
| `sprintf('%d', $v)`, `sprintf('%5.2f', $v)` | `Int`, `Num` | `Str` | a string that reads as a number, for `Inf` and `NaN` too; `%x` gives `ffffffffffffffff`, which does not |

What it costs to drop them: with `--warn-possible-mismatch` `flow` warns of `sprintf('%d', $v) + 1`, falsely, and of `$1 + 1` after `\d+`,
which is right for the digits of other scripts only. After `[0-9]+` it says nothing. Without the option there is no difference in the reports.

**Question 9:** do you accept the answers of `flow` in the first three rows? A yes changes nothing in `flow`: after the switch the hover
says what its column has. Proposed: yes.

- **The test in a sub**, `is_array($x)`: the author can say in a declaration what a sub proves, and `flow` reads that.
  A no means that `flow` has to find out by itself what the result of a sub proves of its argument. That is not built.
- **A group of digits**, `(\d+)`: the specification has `[0-9]` as a string that reads as a number, and `flow` does so.
  A no means that `\d` gets a type that is wrong for the digits of other scripts, or that the specification says otherwise.
- **A constant string under `eval`**: there is nothing to lose. A no means that `flow` has to read the text as a program, which is not built.

**Question 10:** shall we ask for the last in the specification? Proposed: yes. `sprintf` would give a string that reads as a number, and
not an `Int`, where the format is a constant with one `%d`, `%i`, `%u`, `%e`, `%f` or `%g` and nothing else but blanks before it. A yes
changes `flow` once the specification has it: `sprintf('%d', $v) + 1` has no false warning with `--warn-possible-mismatch`.

### 19.3 What to decide on errors, declarations and tests

| Question | Program | What psc says today, and `flow` too | perl | What a yes changes |
|---|---|---|---|---|
| **3.** An undef as a number in a comparison: an error? | `my $u = undef; my $x = $u == 1;` | a **warning**, `left operand of "==": expected Num, got Undef`. For `$u + 1` and `$u eq "a"` it is an error | warns: `Use of uninitialized value $u in numeric eq (==)` | the warning is an error, at the switch, for `==`, `!=`, `<`, `>`, `<=`, `>=` and `<=>`. On 2026-12-29 perigrin ruled that a new report of an undef in an operation is an error. This warning is older than the ruling, so it was left as it was. It is an error then at 12 lines of perl's own tests. In perl's library no error is new: psc has this warning at two lines there today, `IO/Zlib.pm:623` and `TAP/Parser/Iterator/Process.pm:249`, and both go at the switch, whatever the answer is, as the undef comes on one path only |
| **4.** `has_error` without arguments | `use IO::Select; IO::Select::has_error();` | an error, and a false one: `no declared candidate takes 0 argument(s)` | runs it, and warns only that the method is deprecated | one line more in `IO/Select.tpm`: `multi sub has_error () List[FileHandle\|BlessedRef\|Int\|ArrayRef];`. The error goes, in a change of its own before the switch, as psc has it today |
| **5.** `glob` of an undef | `my $u; my @f = glob($u);` | an error, and a false one: `call to glob: argument 1 expects Str, got Undef` | runs it without a word, under `use warnings` too | `Str\|Undef $pattern` in the place of `Str $pattern` for `glob` in `CORE.tpm`. The error goes, in the same change |

| Question | What it is about | What a yes changes |
|---|---|---|
| **6.** psc's own tests | 12 tests ask for what `infer` says. Section 18 has the tests: each program with the old answer, the new one and what perl does. Two parts have a question of their own, 7 and 8 | the tests, as proposed there, in the pull request of the switch |
| **7.** A false note in a test | `if ($k eq 'HASH') { @d = %{ shift() } } elsif ($k eq 'ARRAY') { @d = @{ shift() } }`, called as `decls('HASH', { a => 1 })`. `flow` has the note `Not an ARRAY reference: this is a HashRef, on one path of several`, as it does not see that `'HASH'` always comes with a hash | the test `TestReviewFixesAddNoFalsePositives` asks for no error and no warning in the place of no report. The note stays |
| **8.** perl's library | `Test.pm:264`, `s<[^ ...]><sprintf('\\x%02X',ord($1))>eg`: the new error `call to ord: argument 1 expects Str, got Undef` is true, as the pattern has no group. And 244 notes where there are 220: 5 are gone and 29 are new, of which 11 are true and 18 false | one line more in `lib_true_positives.txt`, and the limit in `TestPSCCheckLibBaseline` is 244 |
| **13.** Notes on one path | `if ($n == 0) { $t = ''; $n++ } elsif ($n == 1) { $t .= $x }`: a note says that `$t` may be undef, and here it never is, as `$n` is 1 only after `$t` was set. In perl's library 18 of the 29 new notes are false like this and 11 are true (18.1). In all files 90 of 178 are false (17.2) | nothing. With a no such notes come with `--warn-possible-undef` only: the 18 false ones go, and the 11 true ones with them, and the limit of question 8 is 215 |

Decided already, and here for the record: a string that is no number, `42 + "x"`, stays a warning (perigrin, 2026-12-29).

### 19.4 Texts that are new

**Question 11:** are these right? A yes keeps them.

| Program | Text | perl |
|---|---|---|
| `package N { use overload '""' => sub { [] } } "$n"` | with `--warn-lossy-coercion`, a warning ``the overload of `""` in N gives ArrayRef, of which the address is taken`` | silent: the text is `ARRAY(0x...)` |
| `package M { use overload '+' => sub { 'nope' } } $m + 1` | with `--warn-possible-mismatch`, a warning ``the overload of `+` in M gives Str, and no number`` | silent |
| `@$x` under `use strict`, where `$x` is an undef or a string | `Can't use an undefined value or a string as an ARRAY reference: this is an Undef\|Str` | dies with one of the two |
| `%$x` under `use strict`, where `$x` is a string or an array's reference | `Can't use a string or another reference as a HASH reference: this is a Str\|ArrayRef` | dies with `Can't use string ("a") as a HASH ref` or `Not a HASH reference` |
| `$x->m`, where `$x` is an undef or an array's reference | `Can't call method "m" on an undefined value or unblessed reference: this is an Undef\|ArrayRef` | dies with one of the two |

**Question 12:** may a mark move? In `internal/flow/testdata/programs.md` the program "an overload that breaks its operator's contract is
an error perl does not report" ends so:

```perl
my $sum = bless({}, 'Money') + 1;
#! $sum  Num | Inf | NaN | Blessed[Ref]
#: $sum  Str
```

`#!` asks for a report on the line below it, and that is a comment. `flow` has its report on the line above, where the `+` is, and so
the program counts as one that misses a report. A yes puts the line with `#!` above `my $sum = ...`, and nothing else changes.

### 19.5 The slowest files

User time of the analysis by itself, one processor, the fastest of five, at commit 559e132d1:

| File | `flow`, ms | against `infer` |
|---|---|---|
| `Pod/Simple/BlackBox.pm` | 584 | 7.4 times |
| `TestNorm.pl` | 552 | 0.4 |
| `perl5db.pl` | 522 | 2.8 |
| `ExtUtils/MM_Unix.pm` | 471 | 5.2 |
| `B/Deparse.pm` | 393 | 1.4 |
| `Math/BigInt.pm` | 369 | 0.9 |
| `Math/BigFloat.pm` | 344 | 1.2 |
| `CPAN/Distribution.pm` | 294 | 1.7 |
| `Pod/Perldoc.pm` | 276 | 4.0 |
| `ExtUtils/ParseXS.pm` | 247 | 3.8 |

## 20. The last count, not yet worked into the sections above

Of commit 87693461f, both programs built from it. Over the same 8,183 files, of which 51 are not compared: the parser refuses 49
whole and `flow` gave up on 2, `generic.pl` of IO-Compress and `t/op/taint.t`. Neither program crashed.

Each file was read twice: with perl 5.42.0's library (`-I`), as somebody who has a perl gets it, and without. **The count with the
library is the main one.** The one without is there to compare with the earlier numbers.

Two changes came after this commit: `defined *{"name"}`, which may be false, and `use lib`. The first changed no report of the 87 files
that have `defined *` or `->**`, 60 of these 8,183 and 27 of CPAN distributions; that was tried before its last commit. The second is
not in these numbers. So they are final for 87693461f, and not yet for what is switched on.

### 20.1 Lost reports

| Reports | With the library | Without |
|---|---|---|
| warnings `coercion-mismatch` | 58: 25 true, 33 false | 56: 25 true, 31 false |
| errors | 22: 9 true, 13 false | the same |
| notes | 14: 7 on one path, 3 true of a handle, 4 false | the same |
| `missing-module` / `syntax` notes / `syntax` errors, which are not from `infer` | 74 / 59 / 19 | 76 / 59 / 23 |
| `loop-changes-array`, made by psc itself | 3 | 3 |

- The two warnings that only the first count has are `POSIX::kill` and `POSIX::raise` with the name of a signal,
  `ext/POSIX/t/wrappers.t:215` and `:217`. Both are false. Without the library `flow` has a note there.
- One false error less than in 16: `flow` says that of `coretests.pm:379` again. So the 44 true ones of 16 are the same 44.
- Another level: `prompt("Foo?", undef)` in `ExtUtils-MakeMaker/t/prompt.t`, 21 and 33, is an error of `infer` and a note of `flow`.
  perl says nothing at 33: the declaration of `prompt` has `Str $default`, and `Str|Undef` would be right. `eval undef` in
  `t/op/eval.t:498` is a note of `infer` and an error of `flow`; that one is true.

### 20.2 New reports

361 on lines where `infer` has none: 166 errors, 7 warnings and 188 notes, the same with and without the library. The reports of names
that nothing read declares (`unread-import`, 9) are not in them. None of the errors is false. Against 17.1 seven are gone, of which
six are notes now and one, `Socket->new` in `GameClient.pl:21`, is not said. Six are new, each tried as a small program on 5.42.0 and
5.44.0, which die so:

| Place | Line | Report |
|---|---|---|
| `t/class/construct.t:36` | `Testcase1->new(x => 123, y => 456)` | Unrecognized parameters for the constructor: y |
| `t/class/destruct.t:72` | `Testcase2->new( f1 => "field 1" )` | Required parameter 'f2' is missing |
| `t/class/field.t:248` | a `new` without `y` | Required parameter 'y' is missing |
| `GameClient.pl:24` | `InputStreamReader->new` | no such method |
| `TestConcurrent.pl:9` | `ConcurrentLinkedQueue::Of::String->new` | no such method |
| `mapreduce2.pl:89` | `Boolean->false` | no such method |

**Of the 188 notes 89 can happen and 99 cannot.** This is what question 13 rests on:

| Why it cannot happen | Example | Notes | What `flow` would have to know |
|---|---|---|---|
| another variable or test tells the same | `$best_similarity < 0.7` and `die`, then `$best_match` | 61 | how two variables hang together |
| the sub that ends the program is not read | `unless (defined $nm) { skip_all "..." }` | 8 | that sub |
| a loop that runs once at least, or a match that cannot fail | `while (defined ...)` over the file's own `__DATA__` | 16 | what the loop or the match gets |
| a call creates the array | `f(@$u) or die "@$u"` | 1 | what the sub does to its argument |
| an `eval` around a pattern without a variable | `my $r = eval { qr/a(b)/ }; "x" =~ $r` | 3 | that such a pattern is compiled with the file, so that the `eval` cannot fail |
| an `eval` around a pattern from a text of the program | `my $p = '%{once}'; my $r = eval { qr/$p/ };` | 5 | that perl accepts this text: to read patterns as perl does |
| a class that has no such method | `package A {} my $x = A->new(0); start(sub { $x->inc });` | 4 | that the program ends at a method that is not found |
| a pattern that cannot fail, where `use charnames` was not read in full | `unless (/^([^ ]*)/) { die } my $n = $1; die "no $n" unless defined $n` | 1 | what `charnames` does |

On 22 more lines, 24 without the library, `flow` has a note where `infer` has a report.

### 20.3 `psc parse`

All 8,183 files, 18.87 million nodes, none left out for its size. The trees differ in five files: `Term/ReadLine.pm`, `ext/re/re.pm`,
`t/op/bop.t` and `indirect_isa_feature_gate.t`, which are in 12, and PerlOnJava's `Crypt/PRNG.pm`, line 84:

| Program | infer | flow, and perl (`-MO=Deparse,-p`, on both) |
|---|---|---|
| `return $n * $limit;` | unsettled | the product: `return ($n * $limit);` |

### 20.4 The hover and the definition

With the library. The 759 files of perl's library were asked at every place, up to 150,000 in a file. **Of the other files this is a
sample, and not all of them:** of a list of 7,708 every twelfth, chosen by its position, and then every twelfth again, six further on.

| | Library | First sample | Second sample |
|---|---|---|---|
| files | 759 | 643 | 642 |
| places asked | 4,828,528 | 1,365,378 | 1,664,437 |
| places left out by the limit | 337,498 | 0 | 590,189 |
| hover narrower | 71,435 | 16,129 | 17,271 |
| hover wider | 199,691 | 94,722 | 76,057 |
| neither | 460,564 | 175,680 | 179,822 |
| hover new | 271,472 | 99,312 | 102,679 |
| hover lost | 1,556 | 10,292, of which 9,693 in `generic.pl`, on which `flow` gave up | 3,595 |
| definition lost | 0 | 12 | 6 |
| definition new | 533 | 242 | 155 |

Of each kind of narrower type some lines were read by hand, chosen at random: no type was too narrow. Nearly all lost hovers are in
code that no run comes to, the first four rows of the table in 18.2. The kinds that are not in 18.2 are gaps, and none of them makes
a type wrong:

| Kind | Example |
|---|---|
| the ` = ` before the default of a parameter; the 12 definitions of the first sample are here | `sub header_pos ($tree, $pos = 0)`, `merge-deltas.pl:7` |
| what stands in braces after a name whose sub is not known: a block or a hash | `like(dies { die 'xyz' }, ...)`, in tests on `Test2::Tools` that is not found |
| the expression that names a handle | `fileno(*{$_[0]})`, `YAML/Types.pm:69` |
| a variable in a call of the old form after a name whose sub is not known: it has its type, but no definition; the 6 of the second sample | `ok my $k = new Compress::Raw::Zlib::Inflate(-Dictionary => $dictionary)`, `02zlib.t:327` |

One loss was a fault: `defined *{$this . '::ISA'} or defined &{...}` in Pod-Simple's `00about.t:84`. The right side counted as never
reached, but perl makes no glob for `defined`, and comes to it where nothing has the name. That is the change named above.

`uniqnum.t:35` and `:51` to `:59` count as never reached because `flow` counts with numbers of 8 bytes, as most perls do.
