<!-- ABOUTME: How the flow analysis fits together, for whoever adds an operation or takes over a gap. -->
<!-- ABOUTME: The reasons for the design are in docs/plans/2026-12-28-flow-analysis-design.md. -->

# internal/flow

It finds what values each variable and expression of a Perl file may have, at each point of the file. `psc` does not use
it yet; `internal/infer` does that work today, and this package does not import it.

## The parts

A file goes through four steps, and `Analyze` (`analyze.go`) runs them. A file that does not parse gives a
`*source.Refusal`. No input should make this package panic; where one does, `Analyze` gives an error that says where,
and no types, so the other files are still analysed.

1. **Load and parse**, with `internal/source`, as `psc` does.
2. **Lower** (`lower.go`, `expressions.go`, `strings.go`). One walk over the tree writes a `Program` down: operations in
   blocks, with edges between the blocks. The tree is not looked at again. Subs are lowered after the code around them.
   Code in a string, a here-document or a pattern is parsed by itself and lowered where it stands. Where a node has
   several readings, `readings` drops those that a declaration rules out; what stays is lowered side by side, as arms
   of which nobody knows the one that is taken. `pick.go` has the names of places, and `eval`, `try` and `return`.
3. **Finish** (`program.go`, `graph.go`): for each place, which operations may write it by any of its names, and from
   where on other code may have a name for it; for the blocks, where versions meet.
4. **Solve** (`loop.go`), with the rule of each kind of operation (`rules.go`) and what places hold (`places.go`).

`values.go` has the types. A `Members` is a set of kinds of values, one bit each, so a union is `|` and a type that
grows is a superset. The empty set is None: no value arrives. A `value` is what is known of one scalar, and goes with it
wherever it is copied: its `Members`, and the places that a reference in it leads to. An object's class will join them
there. A `Type` is a value or a list of them, with up to 8 positions of their own, the last of which may be absent, and
a `rest`. `constants.go` works constants out.

## Operations and operands

An `Op` has a `Kind`, a `Name` where the kind has several (`+`, `push`), operands, the bytes it stands at, and what the
source alone says of its result. It also says what it does to variables:

- `writes`, and `sure` where it writes each time it runs;
- `lends`, for variables that other code may keep a name for (`\$x`, an argument);
- `runs`, for code it may run that is not its own: none, a write to a place that is not known, an overload where an
  operand is an object, or anything;
- `names`, for a result that is a variable and not a copy of its value, as that of `$c ? $x : $y` is.

## Places

A place is what can hold values: a variable, an array or a hash, a sub, or what `[...]`, `{...}`, `\` or an undef that
is looked into makes at one operation. All are a `cell` in `Program.vars`. Place 0 is any that outside code can reach.

What a place holds is known in two ways.

- **By versions**, as each block and operation finds it: a scalar, the list of an array, and a *path*, which is an element
  or `@$x`, where the source has it. A write by another name, or by code that runs, makes a new version too: `struck`.
  A path is only followed where the program writes or tests it.
- **All that was ever put there**, wherever: `heldFact`, by key where that is a constant. Every write by a reference goes
  there (`put`), and what is not followed is read from there.

A place is *out* (`outFact`) when outside code can reach it, and has any value from then on. So a rule that gives
something to code that is not known has to `leak` it. A write that goes to a place that is not known, by a string, a glob
or a name that a glob or a loop may have moved, is one to every place that is out.

A write is seen though nobody asks for it. The rule of every operation is worked out in any case, and what it writes
elsewhere it hands over itself (`give`, `put`, `leak`). The one other fact that hands something over is `outFact`, by
which all that a place leads to is out with it: the loop starts it for each place that outside code finds by name, and
`leak` for the others. A new fact whose answer has an effect on others has to be started there too.
`TestAskingDoesNotMatter` compares a question alone with all questions and all facts.

A sub has one body for all of its calls: `argsFact` and `givenFact` join what they give, `returnFact` what it gives
back in each context. So recursion needs no bound.

An operand is a variable, a constant, or the result of an operation, and has the bytes that say it. A variable
has what it has when the operation runs: in `$x + ($x = [])` both reads come last. An element is picked first
(`opPlace`) and read later.

A test ends a block. `Op.Keep` is what is left of its operand where it holds and where it fails, and each edge knows by
which arm it leaves.

## Facts

A fact is the answer to one `question`: the result of an operation, whether a block is reached, what a place has when a
block is entered or after an operation, everything it ever has, whether it is out, and the like; `loop.go` lists them. A
fact is worked out when it is first asked for. Whoever reads one is noted as its
reader, and is worked out again when it has grown. Facts only grow, so the loop ends, and its order cannot show in the
types; `TestOrderDoesNotMatter` shuffles it, for random programs too. The lowest number goes first, which only saves time.

So a rule must be a plain function of what it reads through `r.result`, `r.typeOf`, `r.variable` and `r.reached`, and
give more when it reads more: also the places, which any value (`Scalar`) does not stand for, as they may not be out. A
difference in order has mostly been a value that was left out so. It must not ask `facts` directly, or keep anything.

## Adding an operation

1. Add a `Kind`, or for an operator or builtin only a name in `operator` or `builtin` (`rules.go`). Most builtins need
   nothing: what `CORE.tpm` declares is used.
2. Emit it in the lowering, with its writes, lends and runs. If it may write a variable and says so nowhere, types come
   out too narrow; when in doubt, say more.
3. Give it a rule.
4. Write a program for it in `flow_test.go`, and record what else is right now:
   `go test ./internal/flow -run TestPrograms -update`.

## The tests

`testdata/programs.md` has programs with the type of an expression after `#:` or `#~`. The test **asks for the state at
that point**: the comment gives a `Question` with its byte, the lowering puts an `opAsk` there, and the expression is
lowered as code that writes, lends and runs nothing. Code that is lowered once for each of several ways in is asked in
each, and the answers are joined. A point that nothing reaches answers None, and one in code that is not lowered answers
the widest type.

`testdata/passing.txt` has the counts and the names of the programs with every type right. The test fails when a program
is right that is not there, and when one is not right that is. It also has how many answers are the widest type: those
are right by saying nothing, so that number has to fall. `TestNothingTooNarrow` holds all programs, right or not.

`TestEveryWay` has a program for each way to write a place but by its name: add yours there.

`TestAgainstPerl` makes random programs, runs them, and holds each value that perl has at a probe against the type
there. It needs a perl of 5.40 or later: `PVM_FLOW_PERL=/usr/bin/perl go test ./internal/flow -run AgainstPerl`, with
`PVM_FLOW_PROGRAMS` for how many and `PVM_FLOW_SEED` for the first. Run some thousands after a change to the lowering,
and add what you lower to its lists of parts.

`TestCodeAgainstPerl` does the same for real code: it copies a distribution, puts probes between the statements of a test
or a module, and runs the tests. It takes some dozens of files of `T1_CORPUS` and `PERL5_CORPUS`, or those that the file
`PVM_FLOW_FILES` lists. The corpora are their tests' own, so run it where they may write and start what they like.

`TestLessCertainIsNotNarrower` needs no perl: it changes a program so that it may do one thing more, and no type may
get narrower by that. It finds rules that are not monotone.

## Not done yet

`opNotDone` stands for code that is not lowered. It gives any value, may write and keep every variable that its tokens
name (all in sight, where code is made from a string), run anything, and leave each loop around it. These are such gaps
today: `eval` with a string, `given`, aliases made by `\my $x = ...`, `class` fields, formats.

These are lowered, and have a wide type:

- methods, objects, overloads and tied variables: any value;
- a sub with a prototype that takes references, counts or `$_` takes any value, and so does one that outside code may
  call. In a file whose name does not end in `.pl` or `.t`, or that loads a module that cannot be read, all package
  variables and named subs are such;
- after a jump out of a block with a `defer`, or a `try` with a `finally`, what these write has any value;
- `goto` to an expression is a call of it, and may reach any label too;
- where the file assigns to a glob or looks into a package (`$main::{x}`), a package variable has any value, and a named
  sub may be any code. Where it only uses `*x` as a value, that is so for the variables called `x`;
- what is sorted by a sub with a name has any value from then on, as that has it as `$a` and `$b`;
- what an overload gives to look into, and what `use` gives to a module, is out;
- `*x{ARRAY}` and the like: any value;
- where the file ties by another name (`tie $$r`, `tie $_[0]`), all that is out has any value;
- after `local` on an element, or with `weaken`, a tie or a handler in the file, paths are not followed;
- a value that may lead to more than 30 places may lead anywhere, and lists keep 8 positions.

A type is meant to leave out nothing that a run may have. It is known to do so here:

- number literals under `bigint`, `bignum`, `bigrat` and `bigfloat` are objects, and are taken for numbers;
- `is_bool`, `blessed` or `reftype` may be another sub of that name, where a glob puts it in, and are taken for the
  one of `builtin` or `Scalar::Util`;
- a handler, a `DESTROY` or an overload may leave a loop with `last`, as a sub may, and is taken not to;
- a hash that code outside of the file ties may have keys that are not strings, and they are taken for strings;
- a handle that code outside of the file ties: what is read from it is taken for text;
- `my ($x, $y) = (1, 2); my @l = ($x, \undef $y);`: perl 5.42.0 and 5.44.0 lose `$x` from the list where the two
  variables were declared side by side, and give one element. It is taken to have both;
- a module that cannot be seen to do so may weaken a reference that it was given;
- a loop over a list such as `reverse @x` that takes elements out of `@x`: the loop variable may be a freed scalar that
  perl has used again, and have any value. This is to stay so, as perl's own documentation warns against such code:
  perlsyn, "Foreach Loops", and perldiag, "Use of freed value in iteration";
- a sub that is called with `@x`, takes elements out of `@x` and reads `@_` after that: `$_[0]` may be such a scalar too.
  Perl does not count what `@_` and its stack refer to. This has no such warning in perl's documentation that we know
  of. `TestAgainstPerl` makes no program that does either of the two.

One more is an assumption. After a bare `use Unread;` of a module that could not be read, a builtin's name is taken for
the builtin, as the parse does. After `use Unread qw(time)`, `time` is a call of unknown code, and where the list has a
tag, an option or a name that is worked out, so is every builtin whose place a sub can take. One that comes by `use if`
or by a call of `import` is missed. Nothing is reported yet; stage 3 has to lower a report that rests on the assumption
to a note, as `psc` does today.

For the stages that follow:

- `version` and `lent` go by where the operations stand in the text, and not by which are reached.
- The literal pieces of a string have the bytes of the whole string, and what a here-document gives has those of its
  opener.

## Work and time

`maxSteps` limits the work on one file, that of lowering too where it grows faster than the file. Past it
`Analysis.GaveUp` says so, and every answer is any value. The most that a file of perl's library takes is about a
sixth of it, and `TestCorpus` fails when one reaches it.

The time of this analysis alone, without loading and parsing, against `internal/infer`, over the 1,457 files of perl
5.42.0's library that parse (28 December 2026, commit 1f5da4b52, 4 CPUs of which 2 were used, nothing else running,
fastest of three):

| | flow | `internal/infer` | flow / infer |
|---|---|---|---|
| all files | 4.67 s | 8.68 s | 0.54 |
| median file | 0.075 ms | 0.113 ms | 0.66 |
| slowest file | 508 ms (`Pod/Simple/BlackBox.pm`) | 1,388 ms (`unicore/TestNorm.pl`) | 0.37 |

The target is at most 1.5 for each. Single files may be over it: `BlackBox.pm` takes infer 72 ms. Lowering is about
half of the time. A file with 4,000 variables and 4,000 blocks takes about a second, and `TestMuchWork` has one.

`grep -rn shortcut: internal/flow` lists the smaller ones.
