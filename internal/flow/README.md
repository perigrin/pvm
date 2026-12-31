<!-- ABOUTME: How the flow analysis fits together, for whoever adds an operation or takes over a gap. -->
<!-- ABOUTME: The reasons for the design are in docs/plans/2026-12-28-flow-analysis-design.md. -->

# internal/flow

It finds what values each variable and expression of a Perl file may have, at each point of the file, and reports what is
wrong there. `psc` uses it only where it is built with the tag `flow`: `go build -tags flow -o DIR/psc ./cmd/psc`. Without the tag
`internal/infer` does that work, and this package does not import it.

## The parts

A file goes through five steps, and `Analyze` (`analyze.go`) runs them. A file that does not parse gives a
`*source.Refusal`. No input should make this package panic; where one does, `Analyze` gives an error that says where,
and no types, so the other files are still analysed.

1. **Load and parse**, with `internal/source`, as `psc` does.
2. **Compile** (`compile.go`). One walk over the tree in the order of the text, as perl compiles it, reports what perl
   then refuses. See [Reports](#reports).
3. **Lower** (`lower.go`, `expressions.go`, `strings.go`). One walk over the tree writes a `Program` down: operations in
   blocks, with edges between the blocks. The tree is not looked at again. Subs are lowered after the code around them.
   Code in a string, a here-document or a pattern is parsed by itself and lowered where it stands. Where the compile walk
   left a node several readings, they are lowered side by side, as arms of which nobody knows the one that is taken.
   `pick.go` has the names of places, and `eval`, `try` and `return`.
4. **Finish** (`program.go`, `graph.go`): for each place, which operations may write it by any of its names, and from
   where on other code may have a name for it; for the blocks, where versions meet.
5. **Solve** (`loop.go`), with the rule of each kind of operation (`rules.go`) and what places hold (`places.go`).

`values.go` has the types. A `Members` is a set of kinds of values, one bit each, so a union is `|` and a type that
grows is a superset. The empty set is None: no value arrives. A `value` is what is known of one scalar, and goes with it
wherever it is copied: its `Members`, the places that a reference in it leads to, and the classes that an object has or a
string names. A `Type` is a value or a list of them, with up to 8 positions of their own, the last of which may be absent, and
a `rest`. A `Str` may carry the mark `numeric`: its coercion to Num gives no warning. It is no type; the reports ask for it.
`looks_like_number`, a pattern that only a number matches, or a group of digits shows it, and it is lost where paths meet and
one of them did not show it.
`constants.go` works constants out, and knows the subs that only give one: a test of such a constant takes one
way, and the other is no part of the program.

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
  A path is only followed where the program writes or tests it, by this name or by a copy of what it starts from:
  `origin` finds the version that a scalar was copied from, and two of one origin lead to one place.
- **All that was ever put there**, wherever: `heldFact`, by key where that is a constant. Every write by a reference goes
  there (`put`), and what is not followed is read from there.

A place may have other names. `standsFor` says what a loop variable, or a variable that a glob or a refalias gave another
place, may be a name for; `passed` adds what the elements of an `@_`, or of an array or hash with a refaliased element, are.

A place is *out* (`outFact`) when outside code can reach it, and has any value from then on. So a rule that gives
something to code that is not known has to `leak` it. A write that goes to a place that is not known, by a string, a glob
or a name that a glob or a loop may have moved, is one to every place that is out.

`$1` and its like are places of their own (`groups.go`), which two operations write by name: `opTook`, on the way out of
a match that is for its success, with what the pattern's text says of each group, and `opPutBack`, which gives them what
they had at an earlier point. perl does that at the end of each block and loop, and at a jump out of one; `scoped` and
`putGroupsBack` lower it, and `TestWhatAMatchLeaves` has the list, as perl 5.42.0 and 5.44.0 do it. perl keeps what a
match took with the match and not with the call, so an operation that may run the match once more writes them too
(`matchesRun`): from then on a group has what the match leaves, which a second place of each group (`cell.left`) knows,
and no longer what a test proved. In a sub that has not matched yet the groups are of a caller's match, and any match may
be that one. Where code may run between any two operations, a test of a group in a sub proves nothing.

A write is seen though nobody asks for it. The rule of every operation is worked out in any case, and what it writes
elsewhere it hands over itself (`give`, `put`, `leak`). The one other fact that hands something over is `outFact`, by
which all that a place leads to is out with it: the loop starts it for each place that outside code finds by name, and
`leak` for the others. A new fact whose answer has an effect on others has to be started there too.
`TestAskingDoesNotMatter` compares a question alone with all questions and all facts, and the program with and without them.

A sub has one body for all of its calls: `argsFact` and `givenFact` join what they give, `returnFact` what it gives
back in each context. So recursion needs no bound. `wantedFact` is what the calls want of it, by which `wantarray` is
known there (`saysFact` for each block, as a test of it leaves less), and only what is reached for a context is given
back in it. What a call gives by name, to a sub with named parameters, is written to a hash of the sub (`body.byName`),
as a list is to a hash in `fill`.

A parameter that the text of its sub only reads as a number, or only as a string, has that type whatever the calls pass,
and beside it only an object (`params.go`). `readOnly` finds them before the loop, by all operations that mention the
variable; one that it does not know takes the value as it is. **A question is a mention too**, so a type asked of such a
parameter is that of the arguments, and what the sub does with it shows in its result only. In `TestAgainstPerl` a sub
that is to have such a parameter must have no probe on it.

A method call finds its subs in the loop (`callees` in `classes.go`): in the classes of what it is called on, and those over
them. A class is a `cell` too. What is over one is what its `@ISA` holds, and in order only where the file says that once
and before anything runs; else the subs of all are called. Where other code may give a class methods (a module that is not
read, a glob, a sub with a name that is not known, called by the package itself) that is an unknown sub beside them. Each
sub has a class of its own that stands for that of its first argument (`body.mine`), so that `bless {}, $class` gives each
caller its own class though the sub has one body; `settled` puts all of the classes in its place where a value outlives the
call.

What the keyword `class` declares is lowered as the subs that perl makes for it (`fields.go`). `creates` writes the body of
`new`: it makes the object, sets the fields of the classes over it and then its own, and calls their ADJUST blocks in the
same order. A field is one variable for all objects (`cell.field`), as a parameter is one for all calls; a method finds in
it what any object has. It has no Undef from before `new`, unless the file has a `DESTROY`, which a `new` that dies may
leave an object to. What `new` is given goes by name, as named parameters do: `missedFact` has whether a call may leave a
name out, and so whether the initialiser runs. A method takes its object off `@_`, and dies where that is none of its
class. perl 5.44 leaves the object in the `@_` of a method with a signature and 5.42 does not, so both may be.

What perl calls for an object by an overload is found in the loop too (`overloads.go`). The lowering makes each key of a
`use overload` that the source says a method of the package, as perl does: `"(+"`. `looksFor` has the keys that perl
tries for an operation, in order, `loads` finds their subs, and `overload` makes the calls, with the operands that perl
gives them, and says what of the result is the operation's. `through` is where a dereference leads by an overload. An
operand of the kind `runsObject` lends what it is given, in a file with an overload. Where a list of `use overload` is
worked out, or `overload->import` is called, any method may be there.

An operand is a variable, a constant, or the result of an operation, and has the bytes that say it. A variable
has what it has when the operation runs: in `$x + ($x = [])` both reads come last. An element is picked first
(`opPlace`) and read later.

A call runs the subs that its operand leads to, and those that they call: `ranFact` has them for each sub. Only what
these write is written by it, unless one of them runs code that is not known.

What an `eval`, a `try` or a scope with a `defer` or a `local` does where it is left by a `die` starts with an `opFailed`.
It has what the variables have at each operation of the code before it that may die. `mayDie` (`loop.go`) names those
that do not, and takes any other to.

A test ends a block. `Op.Keep` is what is left of its operand where it holds and where it fails, and each edge knows by
which arm it leaves.

## Facts

A fact is the answer to one `question`: the result of an operation, whether a block is reached, what a place has when a
block is entered or after an operation, everything it ever has, whether it is out, and the like; `loop.go` lists them. A
fact is worked out when it is first asked for. Whoever reads one is noted as its
reader, and is worked out again when it has grown. Facts only grow, so the loop ends, and its order cannot show in the
types; `TestOrderDoesNotMatter` shuffles it, for random programs too. The lowest number goes first, which saves time.

**One limit does show.** A value that may lead to more than 30 places (`maxPlaces`) may lead anywhere, and has all of them
out. When it gets there depends on the order of the work. Of the 1457 files of perl 5.42.0's library 69 reach it, and 3 of
those have other printed types, of 5 to 11 operations each, in another order. No type is narrower than without the limit
(`TestLimitIsNotNarrower`). `psc` has one order: by the number of the fact, and facts are numbered as they are asked for,
places and operations as the source is lowered. **None of these may come from the order of a Go map**, or two runs of one
file give different types; `TestTwoRunsAreTheSame` checks that.

The questions come last: `loop` works the program out first, and what is only asked after it gives outside code nothing to
reach. So a type is the same whoever asks for others. The exceptions are a question that itself calls a sub, one with `ref`
beside a module that is not read, which may have brought another, and one about a parameter that is typed by its use, as above.

So a rule must be a plain function of what it reads through `r.result`, `r.typeOf`, `r.variable` and `r.reached`, and
give more when it reads more: also the places, which any value (`Scalar`) does not stand for, as they may not be out. A
difference in order has mostly been a value that was left out so. It must not ask `facts` directly, or keep anything.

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
true result of its subs proves (`:guard`), and what a call of one gives, where a `Num` may be a string that reads as one,
as "0 but true", and so may a `DualVar`; what the call does is not declared, so it may do anything. This is in Go, for these reasons:

- **It depends on the operand in a way that no declaration can say:** `ref`, `length`, `int`, `abs`, `bless`, `reverse`,
  `sort`, `grep`, `map`, `s///r`, a slice and `..` in `builtin`; the operators in `operator`, with `use integer`; and
  that a function may give an object where its operand is one with an overload. Which functions those are is declared:
  the ones whose parameters are all `Num`.
- **It is part of the language and no sub:** `return`, `die`, `exit`, `scalar`, `undef`, `defined`, `eval`, `do`,
  `require`, `tie`, and the places that `shift`, `pop`, `splice`, `values`, `each`, `delete`, `substr` and `vec` give,
  in `function` and `declaredBuiltin`; what a match proves of the string and of its groups (`groups.go`); what the tests `defined`, `ref`, `isa` and `eq` with the name of a kind prove, in
  `proof` and `isKind`.
- **`:guard` has no word for it:** that `looks_like_number` proves a number that converts without a warning (`asks`).
- **The right declaration changes what `psc` shows today:** `substr` gives undef past the end, `chop` gives it for an
  empty list, and `select` may give a glob. `CORE.tpm` says `Str` of the three. Each has a `shortcut:` comment, and moves
  there when `psc` uses this package.

## Reports

`Analysis.Diagnostics` has what is reported, each once, in the order of the file. `Options` says what to warn of besides,
and its `Stop` ends an analysis partway: it is asked every thousand steps and before each file is read, and the cache
holds only whole files after it.

What perl refuses as it compiles needs no types, and is said of code that is never reached too. So it has its own walk,
which knows the package, the scope, the declarations so far (`compile_subs.go`) and the warnings that are off, and what
each node is by its rule (`shape.go`). Where a node has several readings it walks each, drops those that a declaration
rules out, and drops an error that a reading perl may take does not have.

An error says what perl does, for certain. Where a module that was not read, or a list that is worked out, may change
that, `refuse` takes it as `rests`: the report is a note then, which names it.

`compile_names.go` has what is said of names: whether a call fits a prototype or what a module's declarations say, what
cannot be written, a bare word or a variable that `use strict` refuses (`Analysis.Strict`), and the names that nothing
read declares, with what may bring each (`Analysis.Undeclared`). A variable is in scope from the statement after its own
`my`; only an `our` counts at once. Which word is a handle, a string or a call goes by `CORE.tpm` and by the subs
declared so far. Where perl may take `new Foo` for a method call, no error rests on it. With a sub `new` too, perl does
so only where it has a package or a handle `Foo` by then. `compiler.unnamed` says that it has none, if the file does not
say the word before and holds nothing before it but what is known to make none: `plainToken` and `plainUse` say what that is.

What a value does not fit is found last, from the types. `reports.go` has what each operation asks of its operands
(`wants`), and `judge` holds the types to it: certain where no value fits, possible where some do not. `demands.go` has
what a sub of the file reads its parameters as (`findDemands`): a call is held to that, and the sub itself says nothing of
it where all its calls are known. `arity.go` has the calls that a signature refuses, and `counts.go` the lists of
another number of values than their place takes. `texts.go` has every text of these reports. What rests on the
undef that a package variable has from the start (`started` in `why.go`) is a note, as code that reads the file may have
given it a value. A string that is proven to be no number is told of where a number is asked for, and one whose text is not
known with `--warn-possible-mismatch` only, also at a call. That is the orchestrator's call of 2026-12-30, not perigrin's,
and departs from the specification, by which a call is told without being asked: perl warns by the text, of which the type
has no proof, and over 8,183 files all 4 such reports were false. No program in `testdata/programs.md` asks for one without
the option. Of an undef on one path a note is made where the rest of the type is known, and only by a way that the program
itself shows (`told` in `why.go`): not by an element that is one of several, not by `$1`, and not by what only code that is
not read may do, as a `last` out of the block or another sub in the place of `die`. With `--warn-possible-undef` all are
said. What a
method is called on is no argument: what is wrong with it is said where the sub reads it, and the arguments are counted
after it. `lacking` in `arity.go` has the calls of a method that no class of the object has, or not each. `misgiven` in `overloads.go`
has the overloads that give a reference where a text or a number is wanted, with `--warn-lossy-coercion`, and something other
than a number for a sum, with `--warn-possible-mismatch`: perl says nothing of either.

Two of the 37 programs in `testdata/programs.md` that ask for a report do not have it. `localtime after => gives nine values` is a
gap: `CORE.tpm` says only that it is a list. `an overload that breaks its operator's contract is an error perl does not report` has
its report at the operation, `bless({}, 'Money') + 1`, and asks for one at the line below, which is a comment.

Known gaps, where perl complains, or a value goes astray, and nothing is said:

- where a sub of a module that was not read may take a `/` or a `<` after its name for the start of a pattern or a glob:
  `FOO / 2` is read as a division. Before `+`, `-`, `*`, `%`, `&` and `~` what may be its arguments is any value;
- of a list: `join`, `sprintf`, `pack`, `reverse`, `splice`, `die`, `exit`, `chomp`, `kill` and `chmod` with an undef or a
  string that is no number, as `CORE.tpm` says of these only that they take a list;
- `$w *= 2` and `"abc" & 10`, and `-e`, `readline`, `require`, `eval` and `print {$u}` with an undef;
- in a sub, `$_[0]` that is read where it stands, and `@_` that `&f;` hands on. What may not fit in `$_[0]{x}` is held to what
  the calls give at that place, also after a `shift`, which moves the places;
- an overload that gives a reference for a text in `join`, `sprintf` and other builtins that take a list;
- a constructor of a `class` that is given a hash, or an odd number of values, or that may end the program before it looks at
  the names;
- a call with a list of a length that is not known, by a signature, or such a list in a hash; and what may be an empty
  list, as a match that may fail: `ok($x =~ /re/, 'name')` (17 places in the corpora, left out on purpose);
- a builtin that gives a list of a known length, `{ at => localtime(0) }`, as `CORE.tpm` says of it only that it is a list;
- a call that may be of several subs, as a method of two classes: none of them is held to its arguments, nor says anything of them;
- a method called on `""` or on a false value, by a name in a variable (`$o->$m`), or on the name of a class that is not in the file;
- a `method` of a `class` that is given another number of arguments is told in the words of perl 5.42, which does not count
  the object. perl 5.44 does: "got 1; expected 2" for "got 0; expected 1";
- `$1` after a match that may have failed, or a group that it may pass over, without `--warn-possible-undef`: 97 such
  notes over perl's files and PerlOnJava's were looked into, and close to half were false, as what the program did since
  tells which group matched;
- `$a` and `$b` outside of a `sort`: they have any value, and so nothing is said of `$a x undef`. Nor is anything said of what is
  done to a handle in a file with the word `tied` or `dbmopen`;
- `$_` that no `for`, `map` or `grep` gives its value, as in `while (<STDIN>) { f($_) }`: it has any value, even right after
  the write, and so nothing is said of it (`internal/infer` says nothing there either);
- an operator after a bare name that nothing declares, `is +$x`: perl may read an argument there.

What comes into a sub, as an argument or in a variable of the code around it, is an error only where each run that has it comes to
the line that reads it. Else it is a note, on one path of several: `if ($k eq 'A') { @{ shift() } }` may never run for the call that
gives a hash. `byCall` sees to it once for all: for each way to read an argument, for one that is missing, for a read in another sub
or a closure that is called there, and where a sub of the file that is called before may `exit` or `die`.

So it is with a call that is handed the variable and may tell of it, `if (has($u)) { $u->foo }` or `check($u); $u->foo` where `check` may
`die` (`guarded`): what it found is not followed, and the read behind it is a note. A variable that keeps the answer guards too,
`my $ok = has($u); if ($ok) { $u->foo }` or `$ok = 1 if defined $u`, until `$ok` or `$u` is written again. So does an array, a hash
or a reference that one is put into, `push @err, 'no u' unless defined $u; exit if @err`, whatever is asked of it. Only where both
have a constant key of a hash it has to be the same: `$s->{ok} = defined $u` guards nothing behind `if ($s->{debug})`. That holds
while nobody else can have written there: where a run may come to the test after the variable was handed to a call, copied, or lent to
a reference or a loop, or where two subs write to it (`exposed`), an answer under one key guards behind any. So it does, wherever the
hand-over stands, in a sub with a variable that is there still at the next call: `our`, `state` or a `my` around the sub. What an
answer says is not followed, so that a true error is a note where it says that `$u` is undef,
`my $err = defined $u ? 0 : 1; if ($err) { "bad $u" }`. Nothing before a test of the variable itself guards a read that this test
lets a run come to, `print "bad '$f'" unless defined $f`: the undef is certain there. What stands between the two does, and so does
a call that is itself the test: `exit unless has($f)`.

A call that ends the program behind a test of the variable is one too, `$usage->() unless defined $v; $v + 1`.

A builtin or a sub of a module that may end the program has `:may_exit` where it is declared, as `exec` and `pod2usage`. Only `mayEnd`
reads it: what follows the call is reached.

`eval "require Socket"` is taken as `require Socket` is. `eval "require $m"` is not, as `$m` may hold any code: after it nothing is said of
the variables that it can name.

Known false errors, each at a line that no run comes to, where nothing tells `flow` so. `internal/infer` says nothing at any of these:

- after a call that ends the program where nothing declares it: `GetOptions` with `auto_help` or `auto_version`, `getopts` with
  `$STANDARD_HELP_VERSION`, and a sub of a module without a `.tpm`;
- after a call of a sub of the file that may call `POSIX::_exit`, as `sub leave { POSIX::_exit($_[0]) if $_[0] }` does. An
  `exit` in its place is seen;
- in a loop over a list that is empty, `my @k = grep { $_ eq 'b' } keys %h; for (@k) { ... }`, and behind a value that is 0 or `''`
  each time: `my $debug = 0; if ($debug) { ... }`. Behind a constant, `if (0)` or `use constant`, nothing is said;
- behind another key of an object or a reference that the sub was given, where an earlier call of the sub handed it on after the
  test: `sub f { my $self = shift; my $u; $self->{ok} = defined $u; if ($self->{ready}) { "$u" } $self->sync }`;
- behind an answer that is found in another sub, `sub chk { $ok = defined $u } chk(); if ($ok) { "$u" }`, or in the block of a
  `grep`, `if (grep { $h{$_} } qw(ok))` and `push @e, map { 'no u' } grep { !defined } $u; exit if @e`;
- after an `exit` or a `die` that the file puts a sub of its own in the place of, where that sub ends the program: `$z + 1` after
  `BEGIN { *CORE::GLOBAL::exit = sub { CORE::exit(0) } } sub ck { &{"x"} if 0; exit 0 } my $z; ck();`, or after the `die` in
  `BEGIN { *CORE::GLOBAL::die = sub { CORE::die(@_) } } my $z; eval { die "x"; my $q = $z + 1; };`.

Known false ones, all notes: half of the notes on an undef on one path, where another test of the program rules that path out
(`docs/assessments/flow-switch/differences.md`, 17.2), and `sub g { my ($u) = @_; f(@$u) or die "@$u" }`, where the call has
made the array. So is one after a write by another name, `my $r = \$x; $$r = 5` or `$_ = 3 for $x`, which leaves what `$x` had
as well.

`TestReportsAgainstPerl` holds each report to perl, over some 20,000 small programs, and `TestSignaturesAgainstPerl` the
calls that a signature refuses, and `TestCountsAgainstPerl` lists in hashes. `PVM_FLOW_MISSED=1` lists what perl
alone complains of.

Known gaps, each a program that perl refuses and of which nothing is said, by `internal/infer` neither:

- under `use strict`, a variable that nothing declares as `$#x`, and one in a string: `"$x"`, `"$h{a}"`, `"@y"`. **These
  must be there before strict errors are shown to anybody** (issue 01a29c69-c17a), or a file looks clean that is not;
- a literal in parentheses that is written: `(1)++`;
- `sort(f(1))` where the prototype of `f` takes two: the parse reads it as sorting by `f`.

Known false ones, that `internal/infer` has too, both under `use strict` and both of what a `BEGIN` block puts into a glob: the
bare word `C` after `BEGIN { no strict 'refs'; *{"::C"} = sub () { 1 } }`, whose name stands in a string, and `$x` after
`BEGIN { package Q; *main::x = \my $y }`, which declares it as an import does. They are among those for which strict errors are
held back. So is a third, of `flow` alone: `FOO` in `*{do { FOO }}`, which perl takes for a name; and the constants that a
module makes in its `import` by names that it is given, as `Test2::Util::HashBase` does: `use Test2::Util::HashBase qw(foo);`
and `$self->{+FOO}`.

`f CORE` is `CORE->f`, as perl always has that package; the parse has no such reading, so `flow` reads nothing of what
is around it. `TestMethodWordsAgainstPerl` holds each sub, class and rest of a call against perl.

`TestCarriedOver`, with `TestCarriedOverNames`, holds what was found true of the reports of `internal/infer`. Add yours
there, with what perl says.

## Several readings

`f (1)` may be two calls or one, where a module that was not read may declare `f`. `compiler.readings` leaves those that no
declaration rules out (`compiler.kept`), and `several.go` compares them once the types are finished: what each declares,
what perl refuses of it, and what it gives. Where these are known and the same, one is taken (`Analysis.settled`); where
they are known to differ, the report `ambiguous` says in what; else none is taken and nothing is said. `Analysis.CST` is
the parse as one tree, in which a node that no reading was taken for has no children. That nothing shows a package `Foo`
for `ok Foo (1)` is enough to take the call, but not to rule the other out, so no report rests on it. A reading that is
taken takes the note `ambiguous` with it: over the generated programs about 290 notes of `internal/infer` have none here.

Known gaps: that two readings differ in the operands that are refused is not seen yet, as no operand is checked; and in
more than 64 nested combinations no reading is taken around the innermost ones either.

## The reason beside a type

`why.go` says of an operand where the members of its type came from and how each was made: `written` in the program,
`input`, what a builtin or a module `declares`, `computed`, `absent`, `unseen`, `ruledOut` by a test and perhaps brought
back since, or `cut` from the end of a long list. No rule reads it, and the loop keeps nothing for it. It is asked for a
report, once the types are finished: `run.why` answers the question of a fact again, by the same rule, while the members
it asks after are hidden in all that the rule reads. If the answer still has them, the rule made them, and `made` says
how. Then one read at a time keeps them, and where the answer has them again, they came by that one, and it goes on from
there. A new kind of operation needs a line in `made` alone, and gets `unseen` without one.

What decides which way a branch goes, where a reference leads or what code runs is read under `lookBack.whole`, which hides
nothing. A rule that reads something for such an end and not for its value has to do so too.

## What an editor asks

`position.go` answers by byte. Names come from the compile walk, which knows what is in scope where it reads each one: it
notes what a node names (`compiler.named`) and what one declares (`compiler.declares`), and `DefinitionAt` and `Outline`
go down the readings that are left. `TypeAt` takes the innermost expression there that the lowering noted a value of
(`Program.values`), and joins the values, as an expression may be lowered more than once. An operation with the same
bytes will not do: `qr/a/` also reads `$_`. A call of code that was not read answers with any value. `TypeAt` says nothing
only of code that no run comes to, and of what is no expression. At the `=` of an assignment to a scalar by its
name it shows what was written, where the file ties nothing (`written`). The answer for a variable by itself is its type, and that
of `@a` and `%h` is `Array` and `Hash`.

A sub that nothing in the file calls is called with anything once all else is done (`run.callUnused`): in a module that is
most of them.

`Options.Untrusted` has the names in text that was taken out of a broken file: variables and subs of these may be anything.

`Settled`, `NameOf`, `NeverReturns` and `WritesLoopVar` are for the warning on a loop that changes its array, which goes
over the parse by itself. They answer for code that no run comes to as well.

A variable may be `written` by code that may run at any time: a handler or a `DESTROY`. No rule holds that back, as it is
rare: over perl's library, 218 of 1,457 files have such code, 1,750 operands that may be undef have it from what is written,
and 40 of these, in 5 files, only by such code.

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
`PVM_FLOW_PROGRAMS` for how many, `PVM_FLOW_SEED` for the first, and `PVM_FLOW_PART` for a text whose group of parts each has. Run some thousands after a change to the lowering,
and add what you lower to its lists of parts. See too that it notices: break the rule on purpose, and count the programs
that fail. **What stands in the frame of every program may hide a fault from all of them.** It had a helper that lent `@_`,
by which every array and hash was taken to have places of others, and the call `::c()` was not known inside a package, so
that each program with a class had any value everywhere. The counts of programs that were run before that prove little for
elements of elements and for objects. So the frame has only the helpers and classes that a program uses, and the test prints
how many types are not the widest. A part that binds a variable or proves something of it has to read it too
(`W`), or nothing shows that it is wrong. A part that dies on its way shows nothing either: some did for want of a feature or
of a helper's full name. `TestEachPart` runs each alone until perl has got to its end and to each probe in it, and needs the same `PVM_FLOW_PERL`.
Two rules are held by programs of their own only, as random ones do not notice when they are broken: that `next::method`
goes on past a class which is not in the order of the object, and what a variable has that one statement writes twice. `TestCallsAgainstPerl` does the same for each builtin, as it succeeds and as it
fails, and `TestOperatorsAgainstPerl` for each operator with each two of the literals.

`TestDeclaredAgainstPerl` calls the subs that the shipped `.tpm` files declare, with arguments good and bad, but for those
that end or change something. Run it after a change to a `.tpm`; a file for another module is called too, unless you
put it in `notCalled`.

`TestCodeAgainstPerl` does the same for real code: it copies a distribution, puts probes between the statements of a test
or a module, and runs the tests. It takes some dozens of files of `T1_CORPUS` and `PERL5_CORPUS`, or those that the file
`PVM_FLOW_FILES` lists. The corpora are their tests' own, so run it where they may write and start what they like.
An answer whose type is Scalar proves nothing, as any value fits it. So the test counts the others first, and names each
file that gave no answer or only Scalar. `PVM_FLOW_RECORD` names a file that this is added to: compare it with the one of the run
before, or a file that falls silent is not noticed. The test itself only fails where more than half of the files are silent.

To run all of core, list each `.pm` and `.t` under `cpan`, `dist`, `ext`, `lib` and `t` of perl's source in
`PVM_FLOW_FILES`, some 200 files at a time, and set `PVM_FLOW_PERL` to an installed perl. A module is run as that perl has it, and
a test as the source has it. `t/op/taint.t` is given up: it takes 11.9 million steps, and `maxSteps` is 5 million.
psc cannot read five files of `cpan/Test-Simple/t`, which call subs without parentheses that a module names only as it
runs: `modules/Compare/Custom.t`, `modules/Compare/Delta.t`, `modules/Tools/Compare.t`, `modules/Tools/Subtest.t` and
`regression/10-set_and_dne.t`.

The last run of all of core, 3,966 files of perl's source as of July 2026, was made on commit a13b1b0e7:

| | perl 5.42.0 | perl 5.44.0 |
|---|---|---|
| answers that are not Scalar | 42,891 | 43,122 |
| answers in all | 261,354 | 265,254 |
| questions | 436,178 | 439,662 |
| of which perl refuses | 73,855 | 74,540 |
| tests cut off after 30 seconds | 6 | 10 |
| files whose every answer is Scalar | 799 | 801 |
| files with no answer | 643 | 637 |

Any value fits Scalar, so only the first line proves something, and a type that is not Scalar may still be wide. Of the
questions that perl took, 101,000 on 5.42.0 and 100,000 on 5.44.0 were never come to by a run. What was changed since that commit is
not covered: how fast types are found, `given` and `when`, and the guards. On both perls no value was outside its type but for that of
`Test2::API::Breakage`, which "Not done yet" names. `testdata/silent-5.42.0.txt` and `testdata/silent-5.44.0.txt` name each file with
no answer, and why: 277 have nothing to ask for, some 150 are modules in which none of the up to 12 tests that are run reaches a probe,
66 need `XS::APItest`, which is not installed, and 18 psc does not read. perl 5.42.0 itself crashes on `t/class/inherit.t`,
`t/class/threads.t` and `t/perf/opcount.t`, and with the probes on `t/class/destruct.t` and `t/class/utf8.t`: 5.44.0 has the
answers there.

`TestLessCertainIsNotNarrower` needs no perl: it changes a program so that it may do one thing more, and no type may
get narrower by that. It finds rules that are not monotone. Only where the change has a sub called that nothing called
before, which is given anything then, may the types be narrower.

## Not done yet

`opNotDone` stands for code that is not lowered. It gives any value, may write and keep every variable that its tokens
name (all in sight, where code is made from a string), run anything, and leave each loop around it. These are such gaps
today: `eval` with a string, formats, and of the aliases that `\my $x = ...` makes those of a
list, of a sub, in a `foreach` and of an element that is reached by a reference.

These are lowered, and have a wide type:

- a function in C such as `first` runs its block again without leaving it, and a `my` in it that is given nothing then
  has what the last round left. That is held of each function of a module, as one in Perl may hand its block on to
  `first`: `sub mine (&@) { my $c = shift; &first($c, @_) }`, and of what a reference or `can` gives, where that is no sub of
  the file. That is seen where the sub is made in the call, not where it comes by a variable:
  `my $f = sub { my $d; $x = $d if defined $d; $d = [] }; &first($f, 1..3)`, by an element, as a list: `&first(@all)`, or
  by a sub of the file: `sub w (&@) { my $c = shift; &first($c, @_) }`, or `goto &first` in it. An
  undef that the first round reads is an error where no round ends without coming by, else a note, so
  `if (@ARGV) { $x = $d + 1 } else { $x = $d + 2 }` has two notes, and perl warns for sure;
- a module that is not found, or that the loader does not read in full, as `version`, `JSON::PP` and `Math::BigInt`, may
  call each sub of the file that has a name, and bless what it gives. So with `use version; package Foo { sub new { bless
  {}, 'Foo' } } my $o = Foo->new; $o->szie;` the class of `$o` is not known and nothing is reported, but `Foo->szie` is.
  Such a module may have `INIT { my $new = \&Foo::new; *Foo::new = sub { bless $new->(@_), 'Other' } }`, and `$o` is an
  `Other` then. In one that is read in full an `INIT` is not seen to: where `new` gives the same object each time, as
  `$one //= bless {}, 'Foo'`, and the module blesses it into another class, `$o->szie` is a false error. Where
  psc has no perl whose @INC it knows, and only `-I`, `$o->szie` is silent beside `Test::More` and `Getopt::Long` too: of
  those only what their import sets is not read, and any module that is noted as unread counts here;
- `wantarray` in a sub that a sort, a module or an unknown call runs is any of its three values;
- what a `when` or a `~~` matches with, where that is no literal, may be a sub or have one in it: a sub of the file is given the
  value, and an array that holds a sub or a reference calls any. The match proves nothing of either side;
- tied variables: any value, but for a scalar that is tied by its own name (`tie my $x, ...`) to a class of the file, where
  no other kind of `tie`, no `tied` and no `TIEHANDLE` is in the file: that has what `FETCH` gives, at any time
  (`perlcalls.go`). So these programs come out wider than they ask for: "a tied hash gives what FETCH gives", "a tied handle
  calls its class", "a read before the tie" and "a STORE that dies ends the path";
- what perl calls by itself (a `DESTROY`, an `AUTOLOAD` in its place, a handler in `%SIG`) may run between any two
  operations, and what it writes is seen everywhere. It is given each object that the file makes, and each message or object
  of a `warn` or a `die`. A `DESTROY` in a class whose objects perl makes itself (`UNIVERSAL`, those of a handle, and those
  whose names start with a small letter), or in any class where code that is not in the file runs, is given any value.
  "perl calls a warn handler" has an Undef that it does not ask for, as elements of `@_` are not followed in such a file;
- a name as a handler (`$SIG{INT} = "main::f"`, and `"IGNORE"` too) may be that of any sub;
- the body of `new` is one for all of its calls: "a field that is given runs no initialiser" has a call that gives the field
  and one that does not, and what the initialiser writes is seen after the first too;
- "the names given to new may not be known" asks for no Undef, and perl gives one: a name without a value only warns
  (`Box->new('size')`), and the field is undef. The program is as it was, and does not come out right;
- `use experimental 'class'` is known only as perl 5.42.0 has it (`load.INC.Version`), else it is a module that is not read;
  `use feature 'class'` is known in any case;
- what an operator gives for an object of a class that is not known: what the operator says, or an object;
- an overload whose sub writes to an element of what it is given, as in `${ $_[0] } = 1`, has any of its arguments in each
  element of `@_` from then on;
- a method of a class that is not in the file, or that a package which the file loads (or one inside that) may add to, and
  a method that no class of the file has, on an object or a name whose class is not known: code that is not known, which
  gives any value. That a call dies for want of a method is said only of a class that is known, with all over it;
- `can` with the full name of a sub (`A->can("B::m")`, or `"B'm"`): a CodeRef or undef, and it says nothing of the object;
- where the file calls `overload->import` in any form, each class may have any overload;
- in a file with a `BEGIN` block, a sub may stand in the place of any builtin that gives way to one, and of any constant
  sub, if the file writes a glob by a name that is worked out (`*$n = ...`, `\*{"main::$n"}`); of the builtins too
  if it calls a method by such a name (`M->$m`), asks `can` for one, takes a sub by one (`\&{"M::$n"}`), or names an `import`
  or an `export`; and if it evaluates a text that is not known, that has a `require` or a `do` of a file, or that loads by a `use` or a `no` a
  module of which the loader cannot tell all that it brings. One of which it can opens the names that it brings.
  Of a text that does no more than `require` one module, the loader could say what that module writes, as it does for a
  `require` that is no text: that would make most of 141 operations of perl's library narrower again. A glob
  with its name in the text (`*main::time`, `*{"main::time"}`) opens that one name. A glob or a text in the main part of the file, outside each sub,
  block such as `BEGIN`, field, format and `use`, is not counted: it runs when perl has compiled the file, and has chosen
  each builtin in it. Which sub `BEGIN` calls, and how, is not asked: there are too many
  ways to come to code. A glob that is only read (`${*$fh}{x}`, `*$fh{IO}`) is none of these. After a glob by a worked-out
  name, a class that is named by a bare word (`F->new`) may be a call of a sub with that name;
- an `open` for writing to what may be a reference, and a `warn` where the file opens or replaces STDERR, write any
  variable that a reference leads to;
- what a bless makes of a reference is seen by the name that it is given, and by others only beside what they had: "a class
  may have a number for a name" and "a bless into a class that is not known";
- a call that writes one element of what it is given writes each one of the same key: "an element is narrowed until a sub
  that may write it runs";
- a sub with a prototype takes any value where a call stands before the prototype, or the text has two of them for the
  name, or one with `*`; and so does a sub that outside code may call. In a file whose name does not end in `.pl` or `.t`, or that loads a module that cannot be read, all package
  variables and named subs are such;
- after a jump out of a block with a `defer`, or a `try` with a `finally`, what these write has any value;
- `goto` to an expression is a call of it, and may reach any label too. Where the file has one, or a `goto` that is not
  lowered, each variable has at each label what it ever has; and so at a label that a `goto` in another sub names;
- a package variable has what it ever has, wherever it is read, where the file has a `local` of it in a list, in an
  expression or behind a test, one whose scope a `last`, `next`, `goto` or a `return` in an `eval` leaves, or one while
  something has a reference to it. The same holds for each `local` where the file loads a module;
- where the file assigns to a glob or looks into a package (`$main::{x}`), a package variable has any value, and a named
  sub may be any code. `*x = \$y`, `\@y`, `\%y`, `\&f` and `sub {...}` are followed, with `local` too, where `x` is a plain
  name; `*x = *y` and `*x = $ref` are not, and nor is `*x = \$y` where a scalar of the file may have a glob, as perl then gives
  `x` that glob. Where it only uses `*x` as a value, that is so for the variables called `x`;
- what is sorted by a sub with a name has any value from then on, and so has the result, as the sub reads it as `$a` and
  `$b`, unless it has the prototype `$$`;
- what `use` gives to a module is out;
- `*x{ARRAY}` and the like: any value;
- where the file ties by another name (`tie $$r`, `tie $_[0]`), all that is out has any value;
- after `local` on an element, or with `weaken`, a tie or a handler in the file, paths are not followed;
- a call of a sub of a module may write what it is given, unless its `.tpm` has `:writes(none)` on it, and run what it can
  reach.
  So these programs of `programs.md` have wider types than they ask for: "a block in a call may write what `$_` stands
  for", "a declared sub called through a variable may lend what it is given" and "what the block of a reduce gave last
  time" (`first` and `reduce` of `List::Util`), and the three with `weaken`: "a weak reference becomes undef",
  "a weak reference may go after it was tested" and "weaken called through a variable". That a sub only
  calls its block, with `$_` or with `$a` and `$b`, or that what it is given may be undef later, needs an attribute that
  `internal/chart/tpm` does not read, and a list of such subs in Go is no place for it;
- a name that a module is asked for has any result once the file calls an `import` itself, as `My::Module->import('f')`;
- once other code may have a reference to what a variable leads to, it may have blessed it, and that is said for the time
  before too: "a write before the variable is given out is not seen by others". To tell the two apart, what each place
  holds would have to be known by point and not once for the run;
- the variable that a call of an `:lvalue` sub stands for: a call gives a value and not the names of it, so an
  assignment to it is a write to every place that is out. Following it needs the names that each `return` has, from
  every sub, as an operand that only the loop knows (the program "an lvalue sub gives the variable");
- where the file loads a module that is not read, that may call each named sub, and what these write has any value a call
  may give ("wantarray in a sort block is undef", which loads `List::Util`);
- a match in a list whose pattern has no group gives `Int`, as the program "a match gives what its groups found" says.
  Perl gives its true value there, which is an `Int` too;
- a slice keeps the positions of its keys where all are constants, and one that is deleted keeps none;
- a string with `\N`, `\c`, `\U` and the like, or with an escape for a character that is not ASCII, is any string;
- where a package has an import that is not read, as `use Test::More import => ['!pass'];`, `is $u[0]->m, 1` may be a
  call of `is` or of a method of `$u`. Its value is any, and so is each variable that it names from there on. In
  Dancer's `t/02_request/14_uploads.t`, 15 answers are not Scalar by that, and 17 with `use Test::More;` alone, so the
  two come back once the loader reads such names (ed3944a5). A true error in it is not given either: `is $u[0], 1 + $q;`
  says nothing of an undefined `$q`;
- a package of the file with the name of a module that perl finds may have any method, unless the file is that module,
  as code that is not followed may load it. That is so too where the file loads nothing: in `dev/examples/GameClient.pl`
  of PerlOnJava, which has a `package Socket` of its own, the true error on line 21, `Can't locate object method "new"
  via package "Socket"`, is not given, and the one on line 24 is. Nor would `$o->zz` be, after `my $o = Socket->new;`.
  To know which files load nothing, the pragmas that load no other module would have to be told apart, and that takes a
  list of them in Go. It costs this one report in some 23,000 files;
- a value that may lead to more than 30 places may lead anywhere (see "Facts"), and lists keep 8 positions.

A type is meant to leave out nothing that a run may have. It is known to do so here:

- a number or a string as it is written may be an object, where a module that the file uses calls `overload::constant`
  for it. `bigint` and its like, a `:constant` tag and a call in the file itself are seen. With a module
  `package My::Ints; sub import { bigint->import }`, `use My::Ints; my $x = 3;` gives an `Int`, where perl has a `Math::BigInt`;
- what a comment of a pattern has is read as code where not the pattern but a `use re '/x'` before it has the flag, as in
  `use re '/x'; my $x = 1; "a" =~ /a # @{[ $x = {} ]}` with the end of the pattern on the next line;
- code in a pattern that is put in as text is not seen to run where a module that the file uses says `re->import('eval')` for it, as
  in `use My::Patterns; my $x = 1; my $s = '(?{ $x = [] })'; "a" =~ /a$s/;`. A `use re 'eval'` in the file itself is seen;
- `use integer` is seen only in the file, and not where a module turns it on for the file;
- a value that a test shows to be no object may be one all the same where something blesses what it leads to, unless that
  is `bless {}` or `bless []`: which comes first is not looked at;
- `if ($x)`, `$x == 1` and the like prove what they say of an object from another module too, whether that module was read or
  not. An overload of its truth, `eq` or `==` that writes to `$_[0]` changes `$x` itself (perl 5.42.0 and 5.44.0), so
  `$x` may be undef after `if ($x)`. Only the overloads of the file's own classes are followed, and in a file that has any,
  a test of an object whose class is not known proves nothing. To say so everywhere would leave no guard of an argument.
  `defined $x`, `ref $x` and `blessed $x` call no overload;
- `is_bool`, `blessed`, `reftype` or `looks_like_number` may be another sub of that name, where a glob puts it in, and are
  taken for the one of `builtin` or `Scalar::Util`;
- where one statement declares a name twice (`my $x = [ my $x = 1 ]`, of which perl warns), the last one in the text has the
  name from there on in perl, and the first one here;
- a handler, a `DESTROY` or an overload may leave a loop with `last`, as a sub may, and is taken not to. So is a sub of a
  module, but for one that its `.tpm` says never comes back, as `skip` of `Test::More` does;
- a `try` that ends in the declaration of a named sub, where its value is wanted as a list, as in
  `my @z = do { try { ctx(); sub zz { 1 } } catch ($e) { } };`: perl calls `ctx` in list context, and it is taken to be void;
- a handle, an array or a hash that a module or a string that is run ties, where the file itself has no `tie`, is read
  as one that is not tied;
- a sub of a module that has a `.tpm` gives what that declares, though another module that the file loads may put its own
  in that name, as a mock does (`*{$name} = sub {...}`, or `*POSIX::floor = ...`). `Exporter`, `constant` and
  `Test::Builder` write to such names too, so to widen for each module that does would leave nothing declared. The same
  holds of a sub of the file that a module puts another in the place of, or a test: that of `Test2::API::Breakage` has
  `local *Test2::API::Breakage::upgrade_suggested = sub {...}`, and `$want` in the module then has a string of another kind.
  What the file itself does to the name is seen;
- a builtin is taken for perl's own where a file that `BEGIN` loads by its path puts a sub in its place
  (`BEGIN { require "./NoExit.pm" }`, with `*CORE::GLOBAL::exit = sub { 1 }` in it), or a module does by a name that is
  worked out (`*{"CORE::GLOBAL::$_"} = sub { 1 } for qw(exit die);`). So what follows an `exit` that comes back is taken as
  not reached. The loader would have to read such a file, and to say of a module that it writes a glob whose name begins
  with `CORE::GLOBAL::`. A module that writes the name out is seen;
- a package of the file has only the methods that the file gives it, those that a module, or a file that `BEGIN` loads,
  may bring where it is loaded in that package, and those that a module which a `use` or a `BEGIN` loads names in full,
  as `sub Foo::filled`, `*Foo::filled = sub` or `sub UNIVERSAL::filled`, also with the old separator. One that writes
  `*{"Foo::filled"} = sub { 1 }` or `@Foo::ISA = 'Other'` is not seen to, so `Foo->filled` is a false error then.
  One that a `require` loads as the program runs
  is not seen to, as in `require My::Filler; Foo->filled;`, nor one that has the sub in a text it runs. But where `Foo`
  is itself a module that perl finds, and this isn't its file, it may have any method. A folder that is
  worked out, as in `use lib "$FindBin::Bin/lib"`, or that is added as the program runs, as by `push @INC, 't/lib'`
  outside of a `BEGIN`, is not looked in. So `use lib "$FindBin::Bin/lib"; use_ok('My::Thing'); package My::Thing { sub f
  { 1 } } My::Thing->made;` has a false error where the module there has `made`. A module that is loaded elsewhere
  and works out the name, as `*{"${class}::filled"} = sub`, is not seen to, as in `package Foo { sub f { 1 } } use
  My::Filler; Foo->filled;`, unless it is called with the package's name written out: `My::Filler->fill('Foo')`,
  `My::Filler->$method('Foo')`, or `use My::Filler (package => 'Foo')`, and not `patch($_) for 'Foo'`.
  Nor is it seen where the list of the `use` has the name as a constant (`use constant F => 'Foo'; use My::Filler F;`), as
  `'Foo::'`, or worked out (`use My::Filler 'F' . 'oo'`). Nor is a package seen to be
  filled where the call is of a reference to a sub, or on a variable that has the module's name, as in
  `$class->$method('Foo')`, nor by a module by the name of `BEGIN`. Where the file has a sub of that name too, it is
  taken for the one that is called, also where the module puts its own in its place.
  A sub that is declared to fill a package, as `struct` of `Class::Struct` and `load` of `XSLoader` are, is not seen
  where it is called by a reference, by what `can` gives or by a `goto`: `Foo->new` is a false error in
  `my $f = \&struct; $f->(Foo => { a => '$' }); package Foo { sub k { 1 } } Foo->new;`, and so it is after
  `XSLoader->can('load')->('Foo')` and `goto &XSLoader::load`. Where such a sub is called with a name that is worked out,
  as in `struct($name, { a => '$' })`, it may be that of any class, so a misspelt method is given for none of the file:
  `Bar->mthod` is not then, though perl dies of it. A bare word with `::` in it, as in `struct(Foo::Bar => { a => '$' })`,
  is such a name here;
- an overloaded operator may write its other operand, as that of IO::All does in `use IO::All; my $x < io('file');`,
  where `$x` is an `Undef` here. To follow it, each operand would have to be wide wherever the other one may be an
  object. Three files of IO-All have it: `t/pipe.t`, `t/seek.t` and `t/synopsis1.t`;
- the loader does not read a name after a `!` in an import list, which asks for all the others: with `use POSIX
  '!floor';`, `ceil $u[0]->m` is taken for the method `ceil` of `$u`;
- nor is a module seen to put a sub in the place of a builtin that a constant asks for, which is common:
  `use constant HAS => eval { require NoExit; 1 };`, or `eval "require NoExit; 1"` there. The same holds of a module that is
  loaded by a sub that `BEGIN` calls (`sub ld { require NoExit } BEGIN { ld() }`), by a sub of another module that is given its name
  (`BEGIN { MyLoad::require_module('NoExit') }`, or the same in a text), or in a `BEGIN` block by the code of a
  pattern (`(?{ require NoExit })`) or of a substitution with `ee`;
- the same holds where code that runs as the file is compiled, in the file but in no `BEGIN` block, puts a sub in the
  place of a builtin by a name that is worked out: in the arguments of a `use`, as in `use constant Q => do { R->$m; 1 }`; in the
  `import` of a package of the same file, as in `use lib do { $INC{'Own.pm'} = 1; () }; use Own;`; or in a
  handler of attributes (`MODIFY_CODE_ATTRIBUTES`). To count each `use` whose arguments may call a sub of the file as a
  `BEGIN` block made some 3,650 more operations of perl's library the widest type;
- nor is it seen where a file runs its own main part before all of it is compiled, or runs it twice
  (`BEGIN { require $0 unless $in++ }`, `do __FILE__ unless $in++;`), and that part puts a sub in the place of a builtin;
- nor is it seen where the reference to the glob comes from a module (`my $r = Symbol::qualify_to_ref('time', 'main');
  $$r = sub {...}`), or where the entry of a package is given a glob that has an import
  (`BEGIN { $main::{time} = *Z::foo }`) or, in the place of a sub of the file, a sub (`BEGIN { $main::{c} = \&Z::zz }`): to look for each use of such an entry cost some 370 operations;
- a sub of the file that is replaced through another name for its glob, as in `$_ = sub { [] } for *main::c;`, in a `map`, or
  by `$_[0]` in a sub that is given `*main::c`, keeps its own body. To take each glob that is used as a value for one that
  is written loses what `my $g = *f; $g->()` gives;
- where a `BEGIN` block calls a sub by a name in a variable without `strict` (`my $n = "M::im" . "port"; $n->('M', 'time')`):
  it looks like the call of any code. Nor is a text seen that a substitution with `ee` runs there;
- nor is an `import` seen that a `BEGIN` block finds by a name that is put together
  (`BEGIN { UNIVERSAL::can('Time::HiRes', 'im' . 'port')->(...) }`), nor a sub that a text puts into the entry of a package
  (`BEGIN { eval q($main::{c} = sub { [] }) }`);
- a warning that perl gives of itself, as of `1 + undef`, is not seen to write to the variable that STDERR was opened to;
- `$p += 1` where `$p` is a sub that was blessed, with a `nomethod` that writes to `$_[0]`: perl copies the object by it
  first, and what that writes is not seen;
- a constant that a module of the file redefines as it is loaded keeps the value that the file gives it;
- `my ($x, $y) = (1, 2); my @l = ($x, \undef $y);`: perl 5.42.0 and 5.44.0 lose a value from a list that starts with
  variables declared side by side, where the last of them stands in an `undef` that is an operand, as in
  `($x xor (undef $y))` too. The list is taken to have all of them;
- `my $x = undef $g;` leaves what `$g` had where that is a package variable, an element or `$$r`, and so does an
  assignment to a variable that is there (perl 5.42.0 and 5.44.0). `$g` is taken to be undef after it, as it is after
  `undef $g;` and `[undef $g]`;
- a module that cannot be seen to do so may weaken a reference that it was given;
- a loop over a list such as `reverse @x` that takes elements out of `@x`: the loop variable may be a freed scalar that
  perl has used again, and have any value. This is to stay so, as perl's own documentation warns against such code:
  perlsyn, "Foreach Loops", and perldiag, "Use of freed value in iteration";
- a sub that is called with `@x`, takes elements out of `@x` and reads `@_` after that: `$_[0]` may be such a scalar too.
  Perl does not count what `@_` and its stack refer to. This has no such warning in perl's documentation that we know
  of. `TestAgainstPerl` makes no program that does either of the two, and none whose `nomethod` writes to `$_[0]` where perl
  has it copy the object (`=`): perl 5.42.0 frees something twice then.

One more is an assumption. After a bare `use Unread;` of a module that could not be read, a builtin's name is taken for
the builtin, as the parse does. After `use Unread qw(time)`, `time` is a call of unknown code, and where the list has a
tag, an option or a name that is worked out, so is every builtin whose place a sub can take. The same holds after a
bare `use` of a module that was found and whose list of exports is worked out, as that of `Math::Complex` is, after
`use if`, and where the file has a `BEGIN` and calls an `import`, there or in a sub. One that a sub of another file brings by such a call is missed.
What is reported as perl compiles is a note then; a report that needs types has to be one too.

For the stages that follow:

- `version` and `lent` go by where the operations stand in the text, and not by which are reached.
- The literal pieces of a string have the bytes of the whole string, and what a here-document gives has those of its
  opener.

## Work and time

`maxSteps` limits the work on one file, that of lowering too where it grows faster than the file. Past it
`Analysis.GaveUp` says so, and every answer is any value. The most that a file of perl's library takes is 1.9 million of
the 5 million, and `TestCorpus` fails when one reaches it. `run.step` counts it: a loop that may grow with the file asks
it, and so does a function that leads back to itself.

What an operation may write to a path like `$x->{a}{b}{c}`, and where a reference that was picked by another leads, is
asked at each part of the path, of the part before it, and more than once. These are facts for that reason (`hitFact`,
`targetsFact`); without them each more key took 3.5 times the work, and 13 keys some 20 seconds. `TestDepth` repeats
about fifty constructs, and fails where the work grows by a factor for each time.

The time of this analysis alone, without loading and parsing, which cost both the same, against `internal/infer`, over the 1,457
files of perl 5.42.0's library that parse (30 December 2026, commit fdc1ea883, the time of one CPU, both in turns on each file,
the fastest of several passes):

| | flow | `internal/infer` | flow / infer |
|---|---|---|---|
| all files | 12.7 s | 9.6 s | 1.33 |
| median file | 0.371 ms | 0.298 ms | 1.25 |
| slowest file of each | 584 ms (`Pod/Simple/BlackBox.pm`) | 1,238 ms (`unicore/TestNorm.pl`) | 0.47 |
| `Pod/Simple/BlackBox.pm` | 584 ms | 79 ms | 7.4 |
| `ExtUtils/MM_Unix.pm` | 471 ms | 90 ms | 5.2 |
| `perl5db.pl` | 522 ms | 185 ms | 2.8 |

The first three are to be at most 1.5, as [the design](../../docs/plans/2026-12-28-flow-analysis-design.md) has it: in
total, for the median file and for the slowest.

Single files are over it against themselves, the last three by far. That is a known limit: in `BlackBox.pm` each fact is
worked out about five times, because the places that a value may lead to arrive a few at a time, and each time all that
reads them is worked out again. `MM_Unix.pm` spends its time in the same rules. To solve a sub before its callers may save
some of that; nobody has built or measured it. Another order of the queue is no way out: near `maxPlaces` it may change
an answer.

A file with 4,000 variables and 4,000 blocks takes about a second, and `TestMuchWork` has one.

`grep -rn shortcut: internal/flow` lists the smaller ones.
