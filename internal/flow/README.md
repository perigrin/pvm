<!-- ABOUTME: How the flow analysis fits together, for whoever adds an operation or takes over a gap. -->
<!-- ABOUTME: The reasons for the design are in docs/plans/2026-12-28-flow-analysis-design.md. -->

# internal/flow

It finds what values each variable and expression of a Perl file may have, at each point of the file. `psc` does not use
it yet; `internal/infer` does that work today, and this package does not import it.

## The parts

A file goes through four steps, and `Analyze` (`analyze.go`) runs them.

1. **Load and parse**, with `internal/source`, as `psc` does.
2. **Lower** (`lower.go`, `expressions.go`, `strings.go`). One walk over the tree writes a `Program` down: operations in
   blocks, with edges between the blocks. The tree is not looked at again. Subs are lowered after the code around them.
   Code in a string, a here-document or a pattern is parsed by itself and lowered where it stands. Where a node has
   several readings, `readings` drops those that a declaration rules out; what stays is lowered side by side, as arms
   of which nobody knows the one that is taken.
3. **Finish** (`program.go`): for each variable, which operations may write it by any of its names, and from where on
   other code may have a name for it.
4. **Solve** (`loop.go`), with the rule of each kind of operation (`rules.go`).

`values.go` has the types. A `Members` is a set of kinds of values, one bit each, so a union is `|` and a type that
grows is a superset. The empty set is None: no value arrives. A `value` is what is known of one scalar, and goes with it
wherever it is copied; today that is its `Members`, and what a reference leads to and an object's class will join them
there. A `Type` is a value or a list of them, with up to 8 positions of their own, the last of which may be absent, and
a `rest`. `constants.go` works constants out, and knows the subs that only give one: a test of such a constant takes one
way, and the other is no part of the program.

## Operations and operands

An `Op` has a `Kind`, a `Name` where the kind has several (`+`, `push`), operands, the bytes it stands at, and what the
source alone says of its result. It also says what it does to variables:

- `writes`, and `sure` where it writes each time it runs;
- `lends`, for variables that other code may keep a name for (`\$x`, an argument);
- `runs`, for code it may run that is not its own: none, a write to a place that is not known, an overload where an
  operand is an object, or anything;
- `names`, for a result that is a variable and not a copy of its value, as that of `$c ? $x : $y` is.

An operand is a variable, a constant, or the result of an operation, and has the bytes that say it. A variable is read
when the operation runs, not where it is written: in `$x + ($x = [])` both reads come last. An element is picked first
(`opPlace`) and read later.

A test ends a block. `Op.Keep` is what is left of its operand where it holds and where it fails, and each edge knows by
which arm it leaves.

## Facts

A fact is the answer to one `question`: the result of an operation, whether a block is reached, what a variable has when
a block is entered or after an operation, what other code may write to a variable, everything it ever has, and what an
overload may write to an operand. A fact is worked out when it is first asked for. Whoever reads one is noted as its
reader, and is worked out again when it has grown. Facts only grow, so the loop ends, and its order cannot show in the
types; `TestOrderDoesNotMatter` shuffles it, and `TestAskingChangesNothing` does in random programs.

So a rule must be a plain function of what it reads through `r.result`, `r.typeOf`, `r.variable` and `r.reached`, and
give more when it reads more. It must not ask `facts` directly, or keep anything.

## Adding an operation

1. Add a `Kind`, or for an operator or builtin only a name in `operator` or `builtin` (`rules.go`). Most builtins need
   nothing: what `CORE.tpm` declares is used. The next section says what may stand in Go.
2. Emit it in the lowering, with its writes, lends and runs. If it may write a variable and says so nowhere, types come
   out too narrow; when in doubt, say more.
3. Give it a rule.
4. Write a program for it in `flow_test.go`, and record what else is right now:
   `go test ./internal/flow -run TestPrograms -update`.

## What is declared, and what is said in Go

`internal/declarations/CORE.tpm` says what a builtin gives in each context and for an array or a hash, which arguments it
takes whole, and which it writes; and what `++` and `--` give of each kind of operand. A module's own `.tpm` says what a
true result of its subs proves (`:guard`). This is in Go, for these reasons:

- **It depends on the operand in a way that no declaration can say:** `ref`, `length`, `int`, `abs`, `bless`, `reverse`,
  `sort`, `grep`, `map`, `s///r`, a slice and `..` in `builtin`; the operators in `operator`, with `use integer`; and
  that a function may give an object where its operand is one with an overload. Which functions those are is declared:
  the ones whose parameters are all `Num`.
- **It is part of the language and no sub:** `return`, `die`, `exit`, `scalar`, `undef`, `defined`, `eval`, `do`,
  `require`, `tie`, and the places that `shift`, `pop`, `splice`, `values`, `each`, `delete`, `substr` and `vec` give,
  in `function` and `declaredBuiltin`; what the tests `defined`, `ref`, `isa` and `eq` with the name of a kind prove, in
  `proof` and `isKind`.
- **The right declaration changes what `psc` shows today:** `substr` gives undef past the end, `chop` gives it for an
  empty list, and `select` may give a glob. `CORE.tpm` says `Str` of the three. Each has a `shortcut:` comment, and moves
  there when `psc` uses this package.

## The tests

`testdata/programs.md` has programs with the type of an expression after `#:` or `#~`. The test **asks for the state at
that point**: the comment gives a `Question` with its byte, the lowering puts an `opAsk` there, and the expression is
lowered as code that writes, lends and runs nothing. Code that is lowered once for each of several ways in is asked in
each, and the answers are joined. A point that nothing reaches answers None, and one in code that is not lowered answers
the widest type.

`testdata/passing.txt` has the counts and the names of the programs with every type right. The test fails when a program
is right that is not there, and when one is not right that is. It also has how many answers are the widest type: those
are right by saying nothing, so that number has to fall. `TestNothingTooNarrow` holds all programs, right or not.

`TestAgainstPerl` makes random programs, runs them, and holds each value that perl has at a probe against the type
there. It needs a perl of 5.40 or later: `PVM_FLOW_PERL=/usr/bin/perl go test ./internal/flow -run AgainstPerl`, with
`PVM_FLOW_PROGRAMS` for how many and `PVM_FLOW_SEED` for the first. Run some thousands after a change to the lowering,
and add what you lower to its lists of parts. A part that binds a variable or proves something of it has to read it too
(`W`), or nothing shows that it is wrong. `TestCallsAgainstPerl` does the same for each builtin, as it succeeds and as it
fails, and `TestOperatorsAgainstPerl` for each operator with each two of the literals.

## Not done yet

`opNotDone` stands for code that is not lowered. It gives any value, may write and keep every variable that its tokens
name (all in sight, where code is made from a string), run anything, and leave each loop around it. These are such gaps
today: `eval` with a block or a string, `try`, `defer`, `given`, `local`, the block of a `sort`, blocks given to a sub,
aliases made by `\my $x = ...`, `class` fields, formats, `goto` to an expression.

These are lowered, and have a wide type:

- an array, a hash, an element, a package variable: any value, but `@ARGV` and `%ENV` hold strings;
- a call: any value, it may write each argument from then on, and it may leave the loops around it. A sub's parameters
  have any value;
- a write through a reference: any variable that was lent may have any value.

A type is meant to leave out nothing that a run may have. It is known to do so here:

- a number or a string as it is written may be an object, where a module that the file uses calls `overload::constant`
  for it. `bigint` and its like, a `:constant` tag and a call in the file itself are seen;
- `use integer` is seen only in the file, and not where a module turns it on for the file;
- a result that is another name for a variable, as `(reverse $x)[0]` is, does not see what code that is run in the same
  statement writes to the variable, as `'a' =~ /a(?{ $x = [] })/` does (`late`);
- `is_bool`, `blessed` or `reftype` may be another sub of that name, where a glob puts it in, and are taken for the
  one of `builtin` or `Scalar::Util`;
- the block or sub of a `sort` may write the values that it compares through `@_`, its own or that of a sub it calls;
  a sort whose `$a` or `$b` stands anywhere but in a comparison, a read of a field or the like may give any value, where
  the file itself has the code;
- a handle, an array or a hash that a module or a string that is run ties, where the file itself has no `tie`, is read as one that is not tied;
- a constant that a module of the file redefines as it is loaded keeps the value that the file gives it;
- a handler, a `DESTROY` or an overload may leave a loop with `last`, as a sub may, and is taken not to.

One more is an assumption. After a bare `use Unread;` of a module that could not be read, a builtin's name is taken for
the builtin, as the parse does. After `use Unread qw(time)`, `time` is a call of unknown code, and where the list has a
tag, an option or a name that is worked out, so is every builtin whose place a sub can take. The same holds after a
bare `use` of a module that was found and whose list of exports is worked out, as that of `Math::Complex` is, after
`use if`, and where a `BEGIN` may call an `import`. One that a sub of another file brings by such a call is missed.
Nothing is reported yet; stage 3 has to lower a report that rests on the assumption to a note, as `psc` does today.

For the stages that follow:

- There is no limit on the work. Its cost is variables times blocks: a file with 4,000 of each takes half a minute.
- `version` and `lent` go by where the operations stand in the text, and not by which are reached.
- The literal pieces of a string have the bytes of the whole string, and what a here-document gives has those of its
  opener.
- A sub's `return` gives a value for each of three contexts; it needs a bound on how often a sub is worked out.

`grep -rn shortcut: internal/flow` lists the smaller ones.
