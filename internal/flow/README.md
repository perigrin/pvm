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
grows is a superset. The empty set is None: no value arrives. A `Type` is that or a list, with up to 8 positions of
their own, the last of which may be absent, and a `rest`. `constants.go` works constants out.

## Operations and operands

An `Op` has a `Kind`, a `Name` where the kind has several (`+`, `push`), operands, the bytes it stands at, and what the
source alone says of its result. It also says what it does to variables:

- `writes`, and `sure` where it writes each time it runs;
- `lends`, for variables that other code may keep a name for (`\$x`, an argument);
- `runs`, for code it may run that is not its own: none, a write to a place that is not known, an overload where an
  operand is an object, or anything;
- `names`, for a result that is a variable and not a copy of its value, as that of `$c ? $x : $y` is.

An operand is a variable, a constant, or the result of an operation. A variable is read when the operation runs, not
where it is written: in `$x + ($x = [])` both reads come last. An element is picked first (`opPlace`) and read later.

A test ends a block. `Op.Keep` is what is left of its operand where it holds and where it fails, and each edge knows by
which arm it leaves.

## Facts

A fact is the answer to one `question`: the result of an operation, whether a block is reached, what a variable has when
a block is entered or after an operation, what other code may write to a variable, everything it ever has, and what an
overload may write to an operand. A fact is worked out when it is first asked for. Whoever reads one is noted as its
reader, and is worked out again when it has grown. Facts only grow, so the loop ends, and its order cannot show in the
types; `TestOrderDoesNotMatter` shuffles it.

So a rule must be a plain function of what it reads through `r.result`, `r.typeOf`, `r.variable` and `r.reached`, and
give more when it reads more. It must not ask `facts` directly, or keep anything.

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
lowered as code that writes, lends and runs nothing. The other way, to turn the comment into a statement, would move
every byte after it and would have to be kept from writing all the same. Code that is lowered once for each of several
ways in is asked in each, and the answers are joined. A point that nothing reaches answers None, and one in code that
is not lowered answers the widest type.

`testdata/passing.txt` has the counts and the names of the programs with every type right. The test fails when a program
is right that is not there, and when one is not right that is. `TestNothingTooNarrow` holds all programs, right or not.

## Not done yet

`opNotDone` stands for code that is not lowered. It gives any value, may write and keep every variable it mentions and
run anything, and may leave by each jump in its text. A string `eval` may write every variable in sight. So a gap makes
types wider, never narrower. These are such gaps today: `eval` with a block, `try`, `defer`, `given`, `local`, the
block of a `sort`, blocks given to a sub, aliases made by `\my $x = ...`, `class` fields, formats, `goto` to an
expression.

These are lowered, and have a wide type:

- an array, a hash, an element, a package variable: any value, but `@ARGV` and `%ENV` hold strings;
- a call: any value, and it may write each argument from then on. A sub's parameters have any value;
- a write through a reference: any variable that was lent may have any value.

Nothing is reported. A name imported by a module that could not be read is taken for the builtin of that name. A `last`
that leaves a sub for a loop of its caller is not followed. `grep -rn shortcut: internal/flow` lists the smaller ones.
