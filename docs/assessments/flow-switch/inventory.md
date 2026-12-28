# From internal/infer to internal/flow: what has to come along

`internal/infer` finds the types and errors that `psc check` and the editor show today. `internal/flow` replaces it. This
is the list of what `infer` gives, who asks for it, which decisions are built into it, and what becomes of its tests. It
is for the builder of the reports (issue be129211) and for the comparison before the switch (1a57ca1a). "The design" is
`docs/plans/2026-12-28-flow-analysis-design.md`, and "the specification" is its section "Type Inference by Flow Analysis".

Every output and every count below is of a build of c17373a3e.

## 1. The reports

Each report is in one of three groups:

- **(a)** the specification gives it from the finished types;
- **(b)** the design, §6, says to carry it over;
- **(c)** neither says what becomes of it, or they disagree. What was decided is in section 2.

The counts are over perl 5.42.0's library (`lib`, 1,457 files), perl's own tests (`t`, 661) and PerlOnJava's unit tests
(`unit`, 1,528), as errors (E), warnings (W) and notes (N), with no `--` option set. They need
`-I /opt/perl-5.42.0/lib/5.42.0 -I /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi`, perl's own two directories:
without them no core module is found, and rows 11 and 14 are far larger. No project named a perl, so a module that is not
found is an error only where the file sets `@INC` itself.

| | Report | Code | Group | lib | t | unit |
|---|---|---|---|---|---|---|
| 1 | an operand does not fit its operator | `coercion-mismatch` | a | 4 N | 3 E, 20 W, 3 N | 1 E, 355 W |
| 2 | an argument does not fit a builtin | `type-mismatch` | a | 0 | 1 E, 14 N | 1 E |
| 3 | an argument does not fit a sub with a declaration | `coercion-mismatch` | a | 0 | 4 E | 3 E |
| 4 | an array index is a reference | `type-mismatch` | a, severity c | 0 | 0 | 0 |
| 5 | a value is lost and perl is silent | `lossy-coercion` | a, in part c | 0 | 0 | 0 |
| 6 | a value has no known type (`--strict`) | as 1 to 3 | c | 0 | 0 | 0 |
| 7 | the declaration takes another number of arguments | `arity-mismatch` | b | 0 | 0 | 0 |
| 8 | perl refuses the number of arguments as it compiles | `call_arity` | b | 0 | 0 | 0 |
| 9 | perl refuses the operand as no scalar it can write to | `ref_scalar_slot` | b | 0 | 0 | 0 |
| 10 | the source can be read in several ways | `ambiguous` | b | 0 | 3 N | 0 |
| 11 | a name that nothing declares | `unread-import` | b | 216 N | 623 N | 109 N |
| 12 | strict refuses a bare word or a variable | `strict-subs`, `strict-vars` | b | never shown | | |
| 13 | a syntax error | `syntax` | not by `infer` | 0 | 3 E, 22 N | 1 E, 2 N |
| 14 | a module is not found | `missing-module` | not by `infer` | 0 | 34 E | 0 |
| 15 | a loop changes the array that it runs over | `loop-changes-array` | c | 1 W | 0 | 2 W |
| 16 | the code that nothing gives | `unknown-builtin` | c | 0 | 0 | 0 |

Of the notes in row 11, those that say "psc cannot tell what" rest on what `infer` hands out: 216, 102 and 109. The
other 521 in `t` are of the loader alone, mostly `./test.pl is not found from .`.

With `--strict --warn-lossy-coercion --warn-possible-undef --warn-possible-mismatch` these change:

| | Report | lib | t | unit |
|---|---|---|---|---|
| 1 | operands | 100 E, 10 W, 4 N | 29 E, 28 W, 3 N | 26 E, 420 W |
| 2 | builtin arguments | 24 E, 44 N | 1 E, 72 N | 98 E, 39 N |
| 3 | arguments of declared subs | 16 E | 8 E | 23 E |
| 5 | lost values | 259 W | 337 W | 416 W |
| 6 | no known type | 7097 E, 1253 W, 2250 N | 2777 E, 126 W, 2595 N | 3191 E, 81 W, 150 N |
| 10 | several readings | 44 N | 4 N | 0 |

Where each comes from, and what holds it. A file without a directory is in `internal/infer`; `psc/` is `internal/psc`.

| | Given by | Severity, and what changes it | Tests |
|---|---|---|---|
| 1 | `checkOperand` (`node.go`), judged by `operandMismatch` (`judge.go`) | error; a warning where perl can convert the value, for an object, which may overload, and for a comparison of numbers. A note where one path of several gives an undef. The three `--warn-` options and `--strict` add some; `no warnings` takes some away | `ops_test`, `core_test`, `flow_test`, `nowarnings_test`, `node_open_test`, `node_elem_test`, `mutation_test` |
| 2 | `checkArg` (`node_args.go`), `argumentSeverity` | the same but for the comparisons; adds a guard as hint | `calls_test`, `core_test`, `lowered_r2_test`, `node_calls_test`, `warnpossiblemismatch_test`, `diagnostics_test` |
| 3 | `declaredCall`, `checkArg` | the same | `declared_test`, `warnpossibleundef_test`, `narrow_lib_test` |
| 4 | `checkIndex` (`node_elem.go`) | error; a warning for an object, `$a[$object]`; no option | `node_elem_test`, the golden `vars/index_ref` |
| 5 | `lossyCoercion` (`node.go`) | a warning, only with `--warn-lossy-coercion` | `ops_test`, `vars_test`, `dualvar_test`, `psc/check_command_test` |
| 6 | `skipUnknownOperand`, `satisfies` (`judge.go`) | an error, only with `--strict` | `infer_test` (`TestStrictSeesUnresolvedValue`), `lowered_test`, `psc/check_command_test` |
| 7 | `declaredCall` | error | `declared_test`, `returntypes_test` (one) |
| 8 | `checkBuiltinArity` (`node_args.go`), `checkPrototype` (`node_readings.go`), through `refuse` | error; a note where an import that was not read may change it | `refusal_codes_test`, `handle_oracle_test`, `node_readings_test`, `internal/conformance` |
| 9 | `checkPrototype`, `checkAliased` (`node_readings.go`) | the same | `refusal_codes_test`, `internal/conformance` |
| 10 | `ambiguous` (`node_agree.go`) | note | `node_agree_test`, `node_readings_test`, `psc/chart_check_test` |
| 11 | `undeclared`, `mayBring` (`node.go`), then `loaderDiagnostics` (`psc/chart_check.go`) | note; `--verbose` says more | `node_calls_test`, `node_packages_test`, `psc/chart_check_test`, `psc/inc_roots_test` |
| 12 | `checkBareword`, `checkGlobal` (`node_readings.go`) | kept in `NodeAnalysis.Strict` | `node_readings_test` |
| 13 | `refusal`, `refusedAt`, `recovery.go` in `internal/psc` | error; a note where an import that was not read may allow it, and for a second one | `psc/recovery_test`, `psc/syntax_diagnostics_test`, `psc/check_command_test` |
| 14 | `importErrors`, `unsearched` (`psc/chart_check.go`) | error; a note where perl may look elsewhere | `psc/inc_roots_test`, `psc/chart_check_test` |
| 15 | `psc/loop_change.go`, from what `infer` found of names and loops | warning; no option | `psc/loop_change_test`, `psc/testdata/loop_change_cases.txt` |

### Examples

**1. An operand.** The value, and an undef for certain. perl warns of each and goes on.

```perl
my $count = 42 + "example";
my $x = 1 + undef;
```

```
$ psc check x.pl
x.pl:1:18: warning: right operand of "+": expected Num, got Str [coercion-mismatch]
x.pl:2:13: error: right operand of "+": expected Num, got Undef [coercion-mismatch]
```

One path of several gives the undef: a note, with the line and a hint.

```perl
sub f { return if $_[0]; 5 }
my $x = f(1);
print $x + 1;
```

```
$ psc check x.pl
x.pl:3:7: info: left operand of "+": expected Num, got Undef|Int; line 1 gives the undef, on one path of several [coercion-mismatch]
  hint: test the value with `defined`, or give it a default with `//`
```

A declaration says that undef may come. Nothing is said without the option.

```perl
use Scalar::Util "blessed";
print "a" if blessed($ARGV[0]) eq "Foo";
```

```
$ psc check --warn-possible-undef x.pl
x.pl:2:14: error: left operand of "eq": expected Str, got Undef|Str [coercion-mismatch]
```

**2. An argument of a builtin.**

```perl
my $h = {};
close $h;
my $n = abs("abc");
print lc undef;
```

```
$ psc check x.pl
x.pl:2:7: error: call to close: argument 1 expects Glob, got HashRef [type-mismatch]
x.pl:3:13: warning: call to abs: argument 1 expects Num, got Str [type-mismatch]
x.pl:4:10: error: call to lc: argument 1 expects Str, got Undef [type-mismatch]
```

The hint how to guard it, `SuggestGuard`:

```perl
my $x = @ARGV ? {} : "x";
bless $x;
```

```
$ psc check --warn-possible-mismatch x.pl
x.pl:2:7: error: call to bless: argument 1 expects Ref, got Str|HashRef [type-mismatch]
  hint: Add guard: if (ref($x)) { ... }
```

```perl
use Scalar::Util "blessed";
my $x = blessed($ARGV[0]);
print lc($x);
```

```
$ psc check --warn-possible-undef x.pl
x.pl:3:10: error: call to lc: argument 1 expects Str, got Undef|Str [type-mismatch]
  hint: Add guard: if (defined($x)) { ... }
```

`SuggestGuard` can also name `builtin::is_bool`. No program was found that makes it.

Some of the values that the type has fit, and some do not. Nothing is said without the option.

```perl
use Symbol "qualify";
my $r = tell(qualify({}, "main"));
```

```
$ psc check --warn-possible-mismatch x.pl
x.pl:2:14: error: call to tell: argument 1 expects Glob, got Ref [type-mismatch]
```

**3. An argument of a sub with a declaration.**

```perl
use POSIX "floor";
my $n = floor("abc");
```

```
$ psc check x.pl
x.pl:2:15: warning: call to floor: argument 1 expects Num, got Str [coercion-mismatch]
```

**4. An index.** perl only warns here: "Use of reference "ARRAY(0x...)" as array index". An object may overload, so it
is a warning here too.

```perl
my @a = (1);
my $x = $a[[]];
my $o = bless {}, "Foo";
my $y = $a[$o];
```

```
$ psc check x.pl
x.pl:2:12: error: array index expects Num, got ArrayRef [type-mismatch]
x.pl:4:12: warning: array index expects Num, got BlessedRef [type-mismatch]
```

**5. A value that is lost.** Nothing without the option.

```perl
my $h = {};
print "x" . $h;
my $s = $ENV{X} . "";
my $n = $s + 1;
```

```
$ psc check --warn-lossy-coercion x.pl
x.pl:2:13: warning: lossy coercion of HashRef to Str [lossy-coercion]
x.pl:4:9: warning: lossy coercion of Str to Num [lossy-coercion]
```

**6. No known type.** Nothing without the option.

```perl
my $n = Foo->compute + 1;
```

```
$ psc check --strict x.pl
x.pl:1:9: error: left operand of "+": expected Num, got Unknown [coercion-mismatch]
```

**7. The declaration takes another number.**

```perl
use POSIX "floor";
my $n = floor(1, 2);
```

```
$ psc check x.pl
x.pl:2:9: error: call to floor: no declared candidate takes 2 argument(s) [arity-mismatch]
```

**8. The number of arguments, as perl compiles.**

```perl
my @x = each();
sub f($$) { }
f(1);
```

```
$ psc check x.pl
x.pl:1:9: error: Not enough arguments for each [call_arity]
x.pl:3:1: error: Not enough arguments for main::f [call_arity]
```

An import that is not read makes it a note:

```perl
BEGIN { eval compute() }
my $n = hex(1, 2);
```

```
$ psc check x.pl
x.pl:2:9: info: Too many arguments for hex, unless the BEGIN block at line 1, which psc cannot follow, changes that [call_arity]
  hint: correct the call; where it is meant for perl's own builtin, write that as `CORE::hex($x)` for `hex($x)`, and psc knows which sub is called
```

**9. Not a scalar that can be written to.**

```perl
sub sref(\$) { }
sref(1);
my @a;
@a += 1;
```

```
$ psc check x.pl
x.pl:2:1: error: Type of arg 1 to main::sref must be scalar (not constant item) [ref_scalar_slot]
x.pl:4:1: error: Can't modify array in += [ref_scalar_slot]
```

**10. Several ways to read it.** The other text is given where such places are nested seven deep: `this is nested in
more than 64 combinations of readings, so its 2 readings are not told apart`.

```perl
map { sub :lvalue { $_ } } 1;
```

```
$ psc check x.pl
x.pl:1:12: info: this has 2 readings left, and they differ in type [ambiguous]
  hint: write it in a form that has one reading: `Foo->new(1)` for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and `(sub :lvalue { 1 })`
```

**11. A name that nothing declares.** The second program says this only in a project that names a perl which is installed,
as by a `.perl-version`: all examples here were run in one.

```perl
BEGIN { eval compute() }
foo(1);
```

```
$ psc check x.pl
x.pl:2:1: info: psc cannot tell what `foo` is; it may come from the BEGIN block at line 1, which psc cannot follow [unread-import]
  hint: if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`
```

```perl
use lib $ENV{X};
use No::Such;
1;
```

```
$ psc check x.pl
x.pl:2:13: info: No::Such is not found, but perl may look elsewhere: the file's use lib [unread-import]
  hint: install No::Such, or name its directory with -I
```

**12. Strict.** perl refuses this file. `infer` finds both and says nothing, as most such findings over real code are
false: 2,206 were held back over the three corpora (`docs/assessments/2026-12-26-psc-notes.md`).

```perl
use strict;
$y = foo;
```

```
$ psc check x.pl
(nothing)
```

**13 and 14. By `internal/psc` itself.** `infer` only hands the refusal on. The second needs a project that names a perl
too: without one psc does not know all of `@INC`, and only a note on `foo` is left.

```perl
my $x = ;
my $n = 1 + undef;
```

```
$ psc check x.pl
x.pl:1:9: error: syntax error: `;` cannot follow `=` here; line 1 was not checked [syntax]
x.pl:2:13: error: right operand of "+": expected Num, got Undef [coercion-mismatch]
```

```perl
use No::Such;
foo(1);
```

```
$ psc check x.pl
x.pl:1:13: error: Can't locate No/Such.pm in @INC (you may need to install the No::Such module) (@INC entries checked: /opt/perl-5.42.0/lib/site_perl/5.42.0/x86_64-linux-thread-multi /opt/perl-5.42.0/lib/site_perl/5.42.0 /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi /opt/perl-5.42.0/lib/5.42.0) [missing-module]
```

**15. A changed loop.**

```perl
my @a = 1 .. 4;
for my $x (@a) {
    shift @a;
}
```

```
$ psc check x.pl
x.pl:3:5: warning: this changes `@a` while a loop runs over it: perl then skips elements of the loop or gives one again [loop-changes-array]
  hint: loop over a copy, `for my $x (my @copy = @a)`, or take the elements with `while (@a) { my $x = shift @a; ... }` in place of this `shift`
```

## 2. What was open, and what was decided

c2 is perigrin's decision. The others are the orchestrator's calls, of 2026-12-28.

| | Question | Today | What the documents say | Decision |
|---|---|---|---|---|
| c1 | **Is it an error or a warning where perl warns and goes on?** `1 + undef`, `lc undef`, `$a[[]]` | an error for all three. `judge.go` gives the reason for undef: it is no value that is converted | the design's table says "a warning where perl only warns", and below it "rulings on what is an error stand" | **The orchestrator's call:** keep the errors, and correct the table in the design, which is done. Else nearly every type error would become a warning at the switch, and each such line a lost and an added report in the comparison |
| c2 | **What does `--strict` mean?** | it reports an operand whose type is not known | nothing. `flow` has no "not known": it has any value, with the reason "unseen" | **perigrin, 2026-12-28:** "Drop strict option", and later "We can add strict back when we figure out what it means". It gives some 19,500 reports over the three corpora, and says where psc knows little more than where a program is wrong. `flow` gets no such option, and `psc` loses it at the switch |
| c3 | **A string of unknown content where a number is wanted** | `lossy-coercion`, with `--warn-lossy-coercion` (program 5, last line): 363 of its 1,012 reports have a `Str` in the type | the specification calls it "may fit"; a value from outside is said with `--warn-possible-mismatch` | **The orchestrator's call:** move it to `--warn-possible-mismatch`, and leave references under `--warn-lossy-coercion`. The help text in `internal/data/help/types.md` does not mention strings, so it stays true |
| c4 | **Which code do the new reports get?** The specification wants reports that no code is for: a dereference, a method call, a hash key, the number of values in a list, the number of arguments of a sub with a signature | psc says nothing of any of them | "with the codes of today" | **The orchestrator's call:** `type-mismatch` for a dereference, a method call and a key. `arity-mismatch` for a signature, as for a declaration: both die as they run. A new code, `value-count`, for lists. perigrin sees the texts before they are built |
| c5 | **The warning on a loop that changes its array** (`loop-changes-array`) | a warning of `internal/psc`, which asks `infer` four things (section 3) | nothing: it is newer than both | **The orchestrator's call:** carry it over as it is, and add it to §6, which is done |
| c6 | `unknown-builtin` | no code gives it | nothing | **The orchestrator's call:** delete it with `infer` |
| c7 | **`NodeProjectIndex.FollowSource`**, types from the source of a module without a declaration | only tests turn it on | the design: such a module is code that cannot be read | **The orchestrator's call:** drop it, with the tests that need it |
| c8 | **Reports accepted as lost** (`TestAcceptedLostReports`), such as `my @e = (undef); print $e[0] + 1` | silent, by the orchestrator's decision of 2026-12-25, not perigrin's | the specification follows the positions of an array and what a reference leads to, so it finds most of them | **The orchestrator's call:** `flow` reports them. Each comes with perl's words already |

A plain `my $u;` is one more place where `flow` will say more. `infer` types `$u` as Scalar, so `my $u; print $u + 1`
gives nothing today, and perl warns. The specification has it as Undef, written: a certain error. That is group (a), but
it will be among the most frequent added reports.

## 3. Everything else that asks infer

| Who | What it asks for |
|---|---|
| `psc check` (`check_command.go`, `chart_check.go`) | `NewNodeProjectIndex(inc)`, with `Options`, `Cache` and `Stop` set; `AnalyzeSource(path, src)`; of the result `Diagnostics`, `Undeclared` and `Loaded`; the error `*NodeRefusal` (`source.Refusal`); `FormatDiagnostic` |
| Hover (`lsp.go`, `lsp_handler.go`) | `TypeAt(byte)`: the type of the smallest node there. No answer where it is `Unknown`, so an editor shows nothing. `flow` always has an answer; "any value" from code that cannot be read should stay "nothing" |
| Definition | `DefinitionAt(byte)`: a `Symbol`, of which `Name`, `Kind`, `StartByte`, `EndByte` are read. A sub, a variable, an element's variable |
| Outline | `Outline()`: each declaration once, in the order of the source, with the four kinds variable, sub, method and package |
| `moved.go`, for a text edited since | the same `Symbol`s and `Diagnostic`s, moved. It needs `Kept` (the words without a line number), `UndefAt`, `Unread` and `Names`. It has no question of its own |
| `recovery.go`, for a broken file | `AnalyzeBlanked(path, src, names, unread)`: an analysis in which the named subs and variables are not trusted; and `NodeRefusal`. It filters `Diagnostics` and `Undeclared` by those names |
| The editor's reports (`lsp_handler.go`) | `Diagnostics`, each with its range. Where an analysis fails in itself, by an error that is no refusal or by a panic, the editor gets that error on the whole file, without a code: an analysis has to return such an error, not a report |
| `psc lsp` | that an analysis can be **stopped** (`Stop`) and leaves its cache whole. `flow.Analyze` has no such thing, and the design does not say it |
| `psc parse` | `CST(SPPF)`: one tree, in which a node of several readings has the one that was settled, or the mark "unsettled". So `Settled` for every such node |
| `psc analyze` | `SPPF.Root()` alone; for a refused file, `Loaded.File.Uses`. No type and no report: it can use `source.Parse` today |
| `psc fmt` (`fmt_command.go`), and a test of `internal/format` | `NodeRefusal` and `FormatDiagnostic`, to say why a file stays as it is. No type |
| `internal/conformance` | `AnalyzeSource`; its `refused_inputs_test` `AnalyzeNode(root, src, Options{Loaded})`, a parse without a file; `NodeRefusal.Reason`; the errors `call_arity` and `ref_scalar_slot`, as errors and not as notes. It must say the same on every machine, so it uses no perl |
| `internal/chart` (`perl_verdicts_test.go`), `test/e2e` | the same four codes; `NewNodeProjectIndex` |
| `BenchmarkLatencyAnalyze` (`psc/latency_bench_test.go`) | `AnalyzeNode`, to time the analysis alone |
| The warning on changed loops (`loop_change.go`) | `Settled`; `NoReturn[node]`, a call that never comes back; `LoopVarWritten[loop]`; `NameOf(node)`, the variable and where it is declared; and four helpers that read a parse's shape: `Unwrap`, `Items`, `Parenthesized`, `RuleText`. No types. The helpers can move to `internal/chart/cst` or into `psc` |

## 4. Decisions that are built in

| Decision | Whose, when | Where |
|---|---|---|
| A report that rests on an import that was not read is a note that names it: "accepted with a note unless we know exactly why" | perigrin, 2026-12-24 | `report` (`node.go`); `refusal` (`psc/chart_check.go`) |
| An undef that one path of several gives: "Give a note", with the line and a hint | perigrin, 2026-12-26 | `report`, `undefFrom`; `Diagnostic.UndefAt` |
| An undef that a declaration allows is silent, unless the arguments prove it | perigrin, 2026-10-20 | `WarnPossibleUndef`, `markPossibleUndef`, `forcedUndef` (`judge.go`) |
| A union with a member that fits is silent, and that member never hides an undef | perigrin, 2026-10-21 | `possibleMismatch`, `excusesMismatch` |
| Which arguments count as one value is read from the expression, not its type | perigrin, 2026-10-21 | `flattens` (`node_args.go`) |
| `no warnings` silences `uninitialized` and `numeric`; a list that is worked out silences both | | `warningsOff` (`judge.go`), `silenced` |
| One report to a place: one note on readings to a stretch of source, each report once, one note to a cause | issue 80670419, 2026-12-26 | `said`, `ambiguousAt` (`node.go`, `node_agree.go`); `loaderDiagnostics` |
| No report of a type after a loop that never ends, `while (1) { }`. After `die`, `exit` or `return` and in `if (0)` there is one all the same | | `dead` in `report` |
| Strict errors are found and held back until the core modules have declarations | issue 01a29c69-c17a | `strictError`, `NodeAnalysis.Strict` |
| A strict error and a type error of a warning's weight never rule a reading out | | `node_readings.go` |
| What a module turns on is read from its source or its declaration's `:hint` | 2026-12-23 | the loader, `internal/chart/load`: stays |
| Text for users never names declaration files | issue 67c8e722 | `TestNoTypeLibraryInUserText` in `internal/psc`: stays |
| The rest of a file is checked after a missing module; a broken file is checked past its error, and names in what was skipped are not trusted | perigrin, 2026-12-24; 2026-12-28 | `Options.Untrusted`, `recovery.go` |
| A list keeps the type of each position; a string is taken as a pattern where one is wanted | issue 9b676884 | `node_elem.go`, `judge.go`: by the specification now |
| Known faults, kept: `@a ^^= 1` is refused and perl compiles it; `TestRefScalarSlotMissed` has what is missed | | `node_readings.go` |

## 5. The tests

- **goes**: it tests how `infer` is built, or what the specification now says otherwise;
- **as it is**: programs and expectations stay, and only the helper that runs the analysis changes (`diagsOf`,
  `diagsWithOptions`, `indexed`, `analyzeNode`);
- **new form**: the programs stay, and what is expected is written again, mostly since types are wider or said otherwise.

"To flow" says where. There are 58 files with 635 tests. They were sorted by what each file says of itself, the names of
its tests and the helpers it calls, and not test by test.

| File | Becomes |
|---|---|
| `returntypes`, `parametertypes`, `oraclestderr` | **as it is**, to `internal/declarations`. They hold the declarations to perl and ask `infer` in one test only, `TestPOSIXOptionalParametersMatchPerl`, whose last part stays behind. 103 tests, 3,690 lines: they can go now |
| `refusal_codes`, `handle_oracle`, `node_packages` | **as it is**, to flow: tables recorded from perl |
| `node_readings` | **new form**, to flow: which reading stays; built on hand-made nodes. The strict half is as it is |
| `node_agree` | **new form**, to flow: the notes and "unsettled" stay; the comparison of what two walks did goes, as readings are joined now |
| `node_position` | **as it is**, to flow: hover, definition, outline |
| `node_stop` | **new form**, to flow, when it can be stopped |
| `node_parse_once` | goes: `source.Parse` is the one parse |
| `nowarnings`, `node_open`, `node_eval`, `node_bits`, `node_late`, `node_loops`, `node_reached`, `node_flow` | **as it is**, to flow: programs with what perl prints. A silence that becomes a note is looked at one by one |
| `calls`, `flow`, `join`, `scope`, `returns`, `flow_regressions_round2`, `_round3`, `_round5`, `lowered_r2`, `lowered_r2flow`, `lowered_r3` | **as it is**, to flow: a silent program beside one that is reported. `TestFrameBookkeepingIsLinear`, `TestNestedFrameKeepsFirstTouch` go |
| `warnpossibleundef`, `warnpossiblemismatch`, `narrow_lib` | **as it is**, to flow: they are the rule of what an option adds |
| `ops`, `vars`, `dualvar`, `core`, `declared`, `lowered`, `narrowing_regressions` | reports **as it is**; types in **new form** (about half of each). All of `declared` runs with `FollowSource` on; only `TestInferUndeclaredImportFromSource` is about it, and **goes** |
| `node_calls` | 38 tests: calls, notes and arity **as it is**; the six that need `FollowSource` and the two about it **go** |
| `node_elem` | **new form**, to flow: what is reported stays, but "not relied on" and "forgotten" are no rules any more |
| `node`, `node_symbols` | the ported rows **as it is**; the walk's own rules (every grammar rule, trivia, one token) **go** |
| `infer` | 112 tests, most of a type after a guard: **new form**, as programs with `#:` in `testdata/programs.md`; the reports as it is |
| `golden`, `knownmiss`, and the package `knownmiss` | **new form**, to flow, below |
| `mutation` | **as it is**, to flow: it breaks programs and perl says which |
| `precision` | **new form**: it asks for 65 exact types of 76. `flow` is held by "nothing too narrow" and by its count of widest answers |
| `open_differences` | **new form**: each row is tried on flow, and leaves when it is right |
| `diagnostics` | severities, codes and printing **as it is**, to `internal/source`; `SuggestGuard` with that function |
| `calls_internal`, `node_agree_internal`, `node_export`, `node_longlist`, `remap`, `retired`, `symbols` | **goes** |

| Under `testdata` | Becomes |
|---|---|
| `oracle/`, `return_oracle.pl`, `parameter_oracle.pl`, `observe_types.pl` | **as it is**, to `internal/declarations`. `precision_test` reads the last too |
| `refusal_codes`, `builtin_arity`, `compiled_calls`, `flattened_args`, `handle_oracle`, `package_names` (`.pl` and `.txt`) | **as it is**, to flow: perl's verdicts on 204, 218, 765, 92, 15 and 96 lines. `internal/conformance` names `refusal_codes.txt` |
| `reports/`: 227 programs, each with its `.golden` | **as it is** where it is a report, but those are 5 lines in 5 files. The other 222 hold types of variables (`sym $x Int`). `flow` may say wider, so the harness has to ask that the recorded type is within flow's. The files do not change. `TestLSPDiagnosticsMatchGolden`, `TestCheckCommandOnLoweredTree` and `TestCheckGoldensUseResolvedParse` in psc read them too |
| `known-miss.txt`, `never-matched.txt` | **goes**: both are empty. `matching.txt` is then all of them |
| `precision_corpus.pl` | with `precision` |

In `internal/psc`, one test holds the reports themselves: `TestPSCCheckLibBaseline` runs `psc check` over perl's library
and fails on an error or a warning that is neither in `testdata/lib_baseline.txt` (6 lines) nor in
`testdata/lib_true_positives.txt` (2, each with perl's words or a program), and on more than 220 notes. It stays **as it
is**, and it is the first thing to look at when psc runs on `flow`. A line that is gone does not fail it; the comparison
shows that.

`internal/flow/corpus_test.go` reads `../infer/testdata` and expects 1,500 files over all its directories.

## 6. The parts of be129211

What a report needs decides the order. Two things are missing on both branches of the new analysis:

- **the reason beside a type** (written, declared, unseen, ...). Every report that is only possible is decided by it, and
  the line that gives the undef comes from the same record;
- **what the analysis hands out**: today only the types that a test asked for.

| Part | What | Needs | Can a second person build it at the same time? |
|---|---|---|---|
| 1 | **The result and its frame.** `Analysis` gives `Diagnostics`, `Undeclared`, `Strict`, the parse and what was loaded; `Options`; each report once and one to a place; a note where an unread import may change it; `no warnings`. **`Analyze` can be stopped partway**, as the editor does at each key, and leaves the cache whole. One report through all of it, `call_arity` of a builtin | nothing: can start now | first, alone |
| 2 | **The reasons.** Each member of a type carries why it is there and from where. No report yet | the places branch merged, since it changes the same types (`values.go`, `loop.go`) | beside 3, 4 and 5, not beside work on places |
| 3 | **What perl refuses as it compiles**, and names: 7, 8, 9, 11, 12; and that handles, bare words and the reach of a `my` in its own statement read as they do today. With the recorded tables and `internal/conformance` | 1 | **yes**: it needs no types, only declarations and scope, and has files of its own |
| 4 | **What the editor asks**: hover, definition, outline, untrusted names, and the four questions of the changed-loop warning | 1 | **yes**: a table from byte to operation |
| 5 | **Several readings**: the note, and the tree of `psc parse` | 1 | **yes** |
| 6 | **Operands and arguments**: 1 to 6, certain and possible, the hints. Here the counts of the programs go up | 1, 2, the builtins branch | no: this is the core |
| 7 | **psc on flow, in a build of its own**, so that two builds can be compared. Merged with psc still on `infer` | 1, 3 to 6 | |
| 8 | **The new reports**: dereferences, keys, indexes; then lists with the wrong number of values; then methods | 6; methods need fbfbe30b; c4 decided | the three can be split |
| 9 | **The list of four** for perigrin (design §6), and what the comparison marked "to be fixed" | 7 | |

Each part adds its programs to `TestCarriedOver`, which the issue asks for.

And one that needs none of this and can go at once: the tests of the declarations to `internal/declarations`.

So the longest way is 1, 2, 6, 7, 8. A second person takes 3, 4 and 5 after 1. Part 7 stands before 8 on purpose: what is
compared first should hold only the reports of today, so that each difference is a fault or a gain of the analysis and
not a new kind of report.

## 7. The comparison

`internal/psc/cmd/compare` holds two builds of psc to each other: `go run ./internal/psc/cmd/compare OLD/psc NEW/psc
FILE|DIR...`. Its first lines say how it is used. A side may be a record that `-record` wrote, which holds its `-I`, its
options and what of the environment decides `@INC`, and is refused for any other. `-opt` passes an option such as
`--warn-lossy-coercion` on.

It compares the reports of `psc check` and their order; the hover and the definition at each place, blanks too; the
outline; the reports as the editor is sent them, with ranges, order and hints; and the tree of `psc parse`, by its
checksum. Whatever is lost or another needs a mark, once for each time, and so does a hover type that is neither wider
nor narrower. Types that are wider or narrower, and hovers and definitions that are new, are counted. Where one line
stands for several differences, it holds a checksum of them, so that its mark is for no others. A report that is lost or
added shows twice, in `psc check` and in the editor, and needs both marks. A failure of psc is never passed, though both
builds have it.

What it says of itself that it leaves out: of a file with more than 10,000 places it asks of 10,000, chosen by chance but
always the same, and prints how many it left. Before the switch one run takes `-most 150000`, against a record made with
the same. Past a syntax error psc reads for a limited time. Where it gave up, it is asked again when all other files are
done, up to three times; the files where it still did are listed, and answers that the old build does not give twice are
counted and not compared. It does not see `psc analyze`, `psc fmt`, `--verbose`, the editor after an edit, or speed.

**Speed** is measured with `BenchmarkLatencyAnalyze` in `internal/psc`, which times inference alone, without the parse. It
runs over one file of 5,000 lines today. When `flow` gives a result, it is extended to both analyses, over the 253 files
of the design's §7, one at a time.
