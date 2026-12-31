p='docs/assessments/flow-switch/differences.md'
s=open(p).read()
i=s.index('## 18. The tests of `psc`')
s=s[:i]+'''## 18. The tests of `psc` in a build with `flow`

`go test -tags flow ./internal/psc` fails in 12 tests. No test and no recorded text was changed for it. Each row is one question:
is the new answer right, and may the test say so? "perl" is what 5.42.0 and 5.44.0 both do.

| | Test, program | Today | With `flow` | perl | Proposal |
|---|---|---|---|---|---|
| 1 | `TestCheckCommandOnLoweredTree`: `length_array`, `my @a = (1, 2); my $l = length(@a);` | `call to length: argument 1 expects Undef\\|Str, got Array`, an error | `length() used on @a (did you mean "scalar(@a)"?)`, a warning | warns, in the same words | take the new text and level |
| | `imported_block`, `length(@ARGV)` in a block given to a sub of a module that is not found | the same error | the same warning | dies at the `use`; with the module it warns in these words | the same |
| | `ternary_arg`, `length(1 ? @a : "x")` | `... got Str\\|Array`, an error | the same warning | warns, in the same words | the same |
| | `method_instance`, `my $obj; $obj->method();` | nothing | `Can't call method "method" on an undefined value`, an error | dies, in the same words | take the new report |
| | `bare_arith`, `my $x; my $y = $x + 1;` | nothing | `left operand of "+": expected Num, got Undef`, an error | `Use of uninitialized value $x in addition (+)` | take the new report |
| | `str_arith`, `my $s = "abc"; my $n = $s * 2;` | nothing | `left operand of "*": expected Num, got Str`, a warning | `Argument "abc" isn't numeric in multiplication (*)` | take the new report |
| | `str_compare_num`, `my $s = "abc"; my $b = $s == 1;` | nothing | `left operand of "==": expected Num, got Str`, a warning | `Argument "abc" isn't numeric in numeric eq (==)` | take the new report |
| 2 | `TestLSPDiagnosticsMatchGolden`: the same seven programs, in the editor | as in 1 | as in 1 | as in 1 | goes with 1: the recorded texts are the same files |
| 3 | `TestReviewFixesAddNoFalsePositives`: `aggregate_control.pl`, `my @x = %h; print length(@x)` | an error at 8:14 | `length() used on @x ...`, a warning at 8:14 | warns there | the control looks for a warning |
| | `aggregate.pl`: `if ($t eq 'HASH') { ... } elsif ($t eq 'ARRAY') { @d = @{ shift() } }`, called with `'HASH', {...}` too | nothing | a note: `Not an ARRAY reference: this is a HashRef, on one path of several` | says nothing: the two arguments go together | **to decide.** The note is false, of the kind in 17.3. Proposed: the test asks for no error and no warning, and the note stays |
| 4 | `TestCheckOneRefusedOtherAnalysed`: `my $u = undef; my $x = $u + 1; my $y = $u + 2;` | two errors | one, at the first (13.8) | warns twice | the test asks for the first only: what it is about is that the file beside it is still checked |
| 5 | `TestBlankedTextKeepsAnswers`: `two => $none + 2` and below it `print $none . 'a'` | two errors | one, at the first (13.8) | warns twice | give the second line an undef of its own, so that there are two again |
| 6 | `TestKeptErrorGoesWithItsCause`: `print $x . 'a'` and below it `print $x + 1`; the first line is then broken | an error at each | one, in the line that is broken, so nothing is left to keep | warns twice | the same: the broken line reads another undef |
| 7 | `TestCheckNoPerlMissIsGapNotRefusal` | looks for `info: call to length` | `info: length() used on @ARGV (did you mean "scalar(@ARGV)"?), unless My::Block, which is not found, changes that` | warns, with the module | take the new text |
| 8 | `TestShebangInclude` | looks for `error: call to length`, to see that a module was found | `warning: length() used on @ARGV ...` | warns | take the new text |
| 9 | `TestTouchedTextHasNoAnswer`: `die $foo; warn ${foo};` | the hover of `${foo}` says `Int` | says nothing (18.2) | never comes there | `warn` in the place of `die`: the test is about what an edit touched |
| 10 | `TestCheckStrictReportsUnknown`: `print frobnicate();`, `--strict` | `... got Unknown` | nothing | dies: `Undefined subroutine &main::frobnicate called` | goes with the option at the switch |
| 11 | `TestLSPHonoursOptions`: the same, in the editor | the same | nothing | the same | its part on `--strict` goes, that on `--warn-lossy-coercion` passes and stays |
| 12 | `TestPSCCheckLibBaseline` | no error, 220 notes at most | the error `Test.pm:264` and 246 notes | see 18.1 | **to decide**, see 18.1 |

### 18.1 The notes over perl's own library

The error, `Test.pm:264`: `call to ord: argument 1 expects Str, got Undef`. It is true, as the pattern there has no group. The
branch is for EBCDIC, so here perl never comes to it. Proposed: it goes into the list of true ones.

The notes, all read:

| | Today | With `flow` | Gone | New | New and true | New and false |
|---|---|---|---|---|---|---|
| of an import that is not read | 216 | 215 | 1 | 0 | | |
| of an undef on one path | 4 | 31 | 4 | 31 | 11 | 20 |
| together | 220 | 246 | 5 | 31 | 11 | 20 |

The one import that is gone is one of two in `B/Terse.pm`, whose names now stand in one note, as both come from `B`. Nine others are
the same note at another place of the same line or the next one. The four undefs that are gone are true, and stand in 16. "True" is
that a run can do it, not that one often does.

**True, 11.** `CPAN/FirstTime.pm:2103` and `CPAN/Index.pm:295`, with `$CPAN::DEBUG` only; `CPAN/Mirrors.pm` 522 and 523;
`ExtUtils/CBuilder/Platform/VMS.pm:142` and `ExtUtils/Liblist/Kid.pm:477`, a group that may not take part;
`ExtUtils/Install.pm:1249`, of an object that nothing was added to; `File/Fetch.pm:719`; `I18N/LangTags.pm:197`;
`Unicode/Collate.pm` 406 and 433.

**False, 20.** In each, two facts of the program go together, and `flow` knows them only one by one:

| Places | What goes together |
|---|---|
| `VMS.pm:280`, `Kid.pm:635`: `@{$found{OBJ}} if exists $found{OBJ}` | the element is there, and no undef is ever put into it. This is the one kind with a rule: `exists` would have to narrow the element, as `defined` does |
| `Constant/Base.pm:560`: `$ss += ... foreach values %spread`, then `$ss / keys %spread` | the hash is not empty, so the loop has run |
| `Math/BigInt/Calc.pm:991`: `my $a; while (--$j >= 0) { last if $a = ... }` | the array is not empty, so the loop has run |
| `Math/BigInt/Calc.pm:1122`: `eval { $n = @$x }; return ... unless $@ eq ''` | an empty `$@`, and the assignment before it |
| `Pod/Perldoc.pm:819`: `$count++ if $self->opt_f`, three such | one of the three holds, as the `if` around them asked |
| `Sys/Syslog.pm:507`: `$failed && (time - $fail_time)` | two variables that are set together |
| `CJK/Korean.pm:35` | the first line of the data sets `$prim` |
| `MM_VMS.pm:1036`, twice; `I18N/LangTags.pm` 800 and 808; `Net/Netrc.pm` 66 and 70; `Pod/Simple/PullParser.pm` 376, 378, 402, 434 and 436 | the undef is what another path has set or left, and a test of another variable leaves that path out |
| `Net/Ping.pm:1549`: `croak(...) unless defined $host_fd` | the file puts subs in place by names it works out, so `croak` may be one that comes back |

Proposed: the limit goes to 246 at the switch, with the counts above beside it.

### 18.2 The hover and the definition

Asked of every place of the 759 files of the library, but for the tables of `unicore` and `Unicode::Collate`: 500,498 places had a type
or have one now. 2,275 have none now, 150,818 have one that had none. No definition is lost there, and 254 are new.

| Lost | What they are |
|---|---|
| 736 | code that no run comes to, in 34 places: below a `return` or a `die` (14 places), in `if (0)`, `if (DEBUG)` and the like (15), and brackets of a condition on a path that is not taken (5) |
| 418 | 332 in the braces of `use constant { ... }` and in a list of constants, where every blank said `HashRef`; the rest at `goto &sub` and at brackets of a condition |
| 1,121 | the brackets of a condition, `if (defined $host)`: the bracket itself said `Boolean`. What stands in it has its type |

'''
open(p,'w').write(s)
