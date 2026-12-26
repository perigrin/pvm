<!-- ABOUTME: Orientation for internal/infer's walk over the chart's consumer API, AnalyzeNode: what it reads, its -->
<!-- ABOUTME: rules, readings, strict errors, trivia, parentheses, damage, CORE.tpm, calls, subs, packages, NodeProjectIndex and goldens. -->

# internal/infer

Type inference. Two walks live here side by side: `Analyze` and its kin read
`lower`'s kinds over RD's parse, and `AnalyzeNode` reads the chart's parse
through the consumer API, `cst.Node`, and nothing else. This file is about
`AnalyzeNode`.

## What it reads

`AnalyzeNode(root, src, opts)` takes the root of a parse, any type that
implements `cst.Node`, so an SPPF and a CST are walked by the same code, and
the source the parse spans. It imports neither `internal/lower` nor RD's
parser, and no chart internal (`forest`, `lex`, `recognize`): its files, with
the judgements it shares with the other walk, type-check as a package of their
own (`TestNodeInferImportsNoLowerOrRD`, `TestNodeInferImportsOnlyAPI`).

`cst.Node` gives a terminal as its span and not as its text, so the walk reads
the source for one token at a time: a terminal, or a node whose every reading
is one terminal, such as an operator, a literal or a variable's name. A wider
node reads as nothing, so the walk learns a construct from the parse and never
from the bytes around it (`TestNodeInferTextReadsOneToken`).

It returns a `NodeAnalysis`, keyed by each node's `cst.ID`: each node's type,
each reading's type, the readings kept and the one settled on where a node has
several, the parentheses fact, the diagnostics, the strict errors and the symbol table.

## Rules

Rules match the committed grammar's rules, by each rule's text: `term ::=
term ADDOP term` is one rule whichever `perly.y` line it cites. `nodeRules`
gives each rule its kind (a literal, a variable, an infix operator, an
assignment, a block, an `if`, ...), and the walk types a reading by its rule's
kind. `nodeUnported` lists the rules it does not type, each with why: the
start symbols only perl's own sub-parses use. Every rule of the grammar is in
one of the two (`TestNodeInferCoversEveryGrammarRule`).

- `node.go`: the walk, the frames readings and branches run in, and the
  helpers that read a node's bytes, its variable and its list items.
- `node_elem.go`: elements, slices, what fills an aggregate, a map block, captures.
- `node_expr.go`: literals, variables, operators, assignment,
  declarations, builtins, and what a condition proves.
- `node_bits.go`: which form of `&`, `|`, `^` and `~` runs, on numbers or on strings.
- `node_readings.go`: ruling readings out, the strict pragma's errors, and
  whether the bitwise feature is on.
- `node_agree.go`: whether the readings left agree, the note where they do
  not, the bound on nested readings, and the CST.
- `node_flow.go`: blocks, `if` and `unless`, loops and statement modifiers.
- `node_loops.go`: what `next`, `last` and `redo` leave the code after a loop,
  and whether a loop ends.
- `node_calls.go`: calls of subs and methods, subs and their signatures,
  packages, classes and `use`.
- `node_params.go`: a named sub's parameters, typed by how its body uses them.
- `node_project.go`: `NodeProjectIndex`, the analyses of other modules.
- `node_core.go`: the `CORE.tpm` tables.
- `node_rules.go`: `nodeRules` and `nodeUnported`.
- `judge.go`, `symbols.go`, `diagnostics.go`: the judgements, the symbol
  table and the diagnostics both walks share.

## Readings

A node of the SPPF can hold several readings. The walk types each one, from
the symbol table as it stands at the node (`TestNodeInferTypesEachReading`),
and then rules readings out in two steps, the second over what the first
leaves:

1. **A declared fact the reading contradicts**, as perl has it at that byte in
   compile order (`TestRuleOutDeclaredFactsFirst`):
   - the reading takes a word in a handle slot otherwise than perl does. The
     slot is the grammar's, the `indirob` of a `listop`
     (`TestHandleSlotIsEveryRulesIndirob`). perl's answer is one of three, and
     each reading that disagrees with it is contradicted, whether it is the
     call or the handle. The word is **a call** where `CORE.tpm` gives the
     builtin no such slot (`die bar (1)`), where a sub of its name is declared
     before it (`sub bar {1} print bar 1`), and where a `(` follows it with no
     space (`print STDERR("x")`). Else it is **the handle**
     (`print STDERR ($x)`, `TestRuleOutHandleByAbsentDeclaration`). It is
     **unknown** where something the loader could not read before it, an
     import or a `BEGIN` block, may have declared it: every reading then stays,
     and type errors do not choose (`TestUnreadDeclarationLeavesBoth`). In
     `sort`'s slot the word names the sub that compares.
     `testdata/handle_oracle.txt` records what perl 5.42.0 reads after every
     builtin (`TestHandleGridKeepsPerlsReading`). The object of `new Foo (1)`
     is a call where `Foo` is a sub (`TestObjectSlotReads`). Else it is an
     object where `new` is no sub, or where something before it names a package
     or a handle `Foo`: a statement, a variable or a sub in the package, one in
     a string that interpolates, or a module a `use` loads. A string that only
     holds `Foo::x`, and `$Bar::Foo::x`, name none, and then it is `new(Foo(1))`
     (`TestNewReadsByPackage`). perl starts with some packages, `IO::File` one
     (`TestStartPackages`). It is unknown after something unread too, and where
     a loaded module may have the package (`TestLoadedModuleMayHavePackage`).
     Where only such a package would make it an object, no type error chooses,
     but the node is settled on the call though its readings differ, as if
     nothing brings the package, and has no type where they differ in type: `ok count(3) == 3` with `count` defined later
     (`TestSettledWithoutUnreadPackage`);
   - the reading takes a word for a bare word where a sub of its name is
     declared before it, a constant or an import or `sub X();` too: perl calls
     it, `X->new` included. Where the parse keeps both readings perl has the
     bare word only as the name in `*{X}` and `&{X}`; before `=>`, alone in a
     hash subscript, ending in `::`, or as a label, the parse has no call. The
     list of a `use` is read this way too, though nothing is reported of it
     (`TestDeclaredWordIsACall`), and of what it does only the subs it declares
     are kept: no variable's type, package or strict
     (`TestUseListLeavesNoState`);
   - a call has more or fewer arguments than the declared prototype takes.

   A sub is declared from the end of its body, or from a `sub f($$);` before
   it. A declaration after the node, or in another package, does not count
   (`TestRuleOutLaterDeclarationDoesNotCount`,
   `TestRuleOutOtherPackageDeclarationDoesNotCount`), and of an import and a
   sub of the file's own the later one does (`TestOwnSubAndImport`). Subs match by
   qualified name: `BEGIN { *main::f = sub ($$) {1} }` declares main's `f`
   whatever package it is in, and a `sub f` in the scope of an `our sub f` or a
   `my sub f` declares that one. Inside its body, the name is still what was
   declared before it, as in perl: `my sub f; sub f($$) { f(1) }` compiles.
   `main::A::f` and `::A::f` are `A::f` (`TestQualifiedGlobDeclares`). A
   `sub f($$);` changes nothing where `f` already has a body: perl only warns
   "Prototype mismatch". A prototype is not used after something unread that may
   have changed it, `BEGIN { undef *f }`
   (`TestPrototypeContradictsEveryReading`). A feature is a declared fact too,
   but the chart knows every feature before it reads a construct one gates, so
   the walk consults none.
2. **A type error the reading has and another reading left lacks**
   (`TestRuleOutByTypeError`). Only a diagnostic of `Error` severity counts, so
   an option that adds a `Warning` never changes which readings are kept
   (`TestRuleOutOnlyErrorSeverity`, `TestWarningOptionDoesNotChangeCST`).

`NodeAnalysis.Kept` is the readings left, at every node with several
(`TestKeptHasEveryNodeOfTwoReadings`). One left is the node's reading, and its
own type errors are reported (`TestRuleOutDeclaredFactLeavesOneThenReport`).
Several left tie, and each one's errors are reported where every one has an
error. Where one has none, perl may take it, so no error is certain and none is
reported (`TestUnreadDeclarationLeavesBoth`). Where they differ on a word that
an unread import may declare, `print bar ($u), $u + 1`, only an error that every
one has is reported (`TestNoErrorRestsOnUnreadImport`). What they leave a
variable is the join of theirs, since exactly one of them is perl's. So is the
node's type where it is settled; an unsettled node whose readings give different
types has none, so that no error rests on it, and neither has one settled only as
if nothing unread brings the package it turns on. All tie where the second step would rule every one out
(`TestRuleOutNoneLeftReportsAll`). A reading that takes a word in a handle slot
otherwise than perl does is ruled out before any is walked, unless every one
does (`TestRuleOutAllContradictedKeepsAll`). Of the rest, all tie where every
one contradicts a declared fact, and the second step is not taken, so a
prototype no reading fits is reported as perl's error, `Too many
arguments for main::f` or `Not enough arguments for main::f`, with the code
`call_arity` (`TestPrototypeContradictsEveryReading`).

## Readings that tie

Several readings left are compared on all the analysis records by each: the
node's type and the types of the nodes under it both hold, their errors, what
they leave each variable, what they give the returns of the sub around them, and
what they declare, a variable or a sub with its prototype
(`TestG8DisagreeOnSymbolTableEffect`). A field `Symbol` or `walkState` gains is
compared without being named (`TestReadingsComparedOnEveryField`). A prototype,
or a sub, that only some of the readings left have is one perl may not have, so
it rules on nothing after the node, and what a variable that only some declare
holds is not known. What one reading declares is not there for another, and what
a ruled-out one declares is not declared (`TestReadingsWalkedApart`). Strict
errors are left out, and so are warnings, so that no option changes the CST.
There are three outcomes:

- **They agree.** The node is settled, always on the same reading for the same
  source, and nothing is reported (`TestG8SurvivorsAgreeNoDiagnostic`). It is
  settled on the one that needs nothing from an import the loader did not read:
  the handle in `print STDERR (1)`. A word the import's list names is taken as
  the sub it brings: `use Dyn qw(bar); print bar (1)` has the call, also from an
  `import` in a `BEGIN` block, but not after `!bar`, nor for a name a tag or a
  pattern may bring (`TestSettledAsIfUnreadBringsNothing`). Where perl may not
  run that import, `use if $x, 'Dyn', 'bar'` or one under an `if` in a `BEGIN`
  block, the node stays unsettled, and nothing is reported
  (`TestImportPerlMayNotRunIsUnsettled`).
  That import may do otherwise, so this rules no reading out. Where that leaves
  several, or none, the first is taken. A node under two of the readings has
  the choice made in the one settled on (`TestSettledChoicesGoTogether`), and
  an ambiguity under another is not reported (`TestG8OnlyOfWhatIsSettled`).
- **They differ only where one has no type, or none has one.** A type the walk
  does not know is no evidence either way. The node has no type and stays
  unsettled, and nothing is reported
  (`TestG8UnknownIsSilentAndUnsettled`, `TestG8BothUnknownIsUnsettled`). A name,
  as the `Foo` of `new Foo`, has no type to know, and settles. A type unknown
  under the node counts at the node it is unknown at, not again around it.
- **They disagree.** The node stays unsettled, has no type where theirs differ,
  and gets a note with the code `ambiguous`, which is G8. It says what they disagree
  on. perl has one of the readings, so the note never fails a check. Where one module's `.tpm` would decide the site, the hint names it: a
  module with no `.tpm`, used with a literal list in the site's package, whose
  import is all that is unread there
  (`TestG8NamesDecidingDeclaration`). There is one for each stretch of source,
  however many nodes span it and however many readings around it reach it
  (`TestG8NestedSitesOneDiagnosticEach`).

A node inside a reading of another is walked once for each combination of the
readings around it, so nesting multiplies. The walk bounds the product at
`maxCombinations`, 64. A node past it is not walked: it is typed `Any`, the
variables it names are widened to their sigils' types, the subs declared in it
are declared after it (`TestG8SubDeclaredInCutNode`) and return what is not
known (`TestG8CutForgetsWhatItMayChange`), and it is unsettled and gets the same
note, never a silent pick (`TestG8BranchingBoundCut`,
`TestG8BoundCutIsUnsettled`).

`NodeAnalysis.CST` builds the `cst.CST` from these choices: the reading settled
on at each node of several, and an unsettled node, opaque to a walk, where
there is none (`TestInferBuildsCST`).

Known limits. They can give a G8 where perl has one reading, keep the wrong
reading, report nothing or name the sub's package wrongly:

- `new Foo (1)` with a sub `new` keeps both readings after a module other than a
  pragma is loaded, unless something before it names `Foo` or a module loaded
  before it defines a sub there (`TestLoadedAfterTheWord`): the loader does not
  list each package a module names, and a file need not have the package it is
  named for (`TestLoadedFileNeedNotHavePackage`). `new Foo::Bar (1)` does so after a pragma
  too, since the loader lists no gap in what a loaded module defines, which may
  be a sub `Foo::Bar`;
- in `new Foo (1)` with a sub `new`, the package `Foo` is not found where only a
  here-document's body, the code of an `s///e`, or a module the file loads, in
  another package's code, names it; and `sort Foo::x 1, 2` is taken to name it;
- a prototype in parentheses after anything unread, the hints of `use Test::More`
  too, is not checked, since that may have turned signatures on, and
  `sub f ($) {1} f(1, 2)` then compiles
  (`TestParenthesizedPrototypeMayBeSignature`); nor is that of a module's sub or
  a required file's after anything unread there, or of another name for such a
  sub (`TestModulePrototypeMayBeSignature`);
- `sub f($$); use subs 'f'; f(1)`;
- a `my sub` in a node past the bound is not declared after it, and a sub under
  a node with a `package` statement in it, past the bound too, has no known
  prototype;
- a sub removed at compile time, `sub X() {3} BEGIN { undef *X } X`, is still
  read as a call, where perl has a bare word: the loader says that it did not
  read the block, not that the block removes a sub;
- the package in the message is the exporting module's, where perl gives
  `main::O_RDONLY` for a constant, `builtin::blessed` for an alias, and the
  module a sub comes from where another exports it again. After
  `BEGIN { *main::f = \&g }` it is `main::f`, where perl gives `main::g`; a
  `sub blessed` after `use builtin 'blessed'` is `main::blessed`, where perl
  gives `blessed`; `sub main::A::f` is `A::f`, where perl gives
  `main::A::f`; and a `sub f` after `package main::;` is `::f`, where perl
  gives `main::::f`;
- some of perl 5.42.0's arity errors are missed: a call after `f(1,2);
  sub f($$); sub f;`, a call of a builtin after an import into `CORE::GLOBAL`,
  whose sub's prototype is not looked up, and a builtin's count where an argument
  may be a list (below, "Refusal codes").

Nesting costs little: a hundred `print bar (`, or a hundred `new Foo (`, take
about 0.03 s, since a reading perl does not take is not walked and the rest are
bounded as above.

What a ruled-out reading reports is dropped, and so is what it finds of the
nodes under it. A subtree two readings share is walked under each, each time
afresh: what is found of it is what the readings kept find, whichever is walked
first (`TestKeptFactsWhicheverReadingIsFirst`), and what it reports is reported
once (`TestNodeInferSharedSubtreeDiagnosedOnce`).

## Refusal codes

A call or an operand perl 5.42.0 refuses at compile time, and the chart accepts,
is an `Error` diagnostic here, whose code is the code the refusal has in
`internal/parse` (`TestRefusalCodesAsInferDiagnostics`). A reading perl refuses
contradicts a declared fact, so another reading perl compiles is kept in its
place.

- `call_arity`: a sub's call with a count of arguments its prototype does not
  take (above), and a builtin's with one no candidate of `CORE.tpm` takes, or
  its prototype where that is all `CORE.tpm` says: `each()`, `localtime(1, 2)`,
  `select(1, 2)`. perl 5.42.0 compiles some builtins with more arguments than
  they use, `close($x, $x)`, and `not()` and `do()` with none.
  `testdata/builtin_arity.txt` records perl's verdict on every builtin with none
  to six (`TestBuiltinArityIsPerls`). An argument of a builtin counts as one
  only where it certainly is one: a variable, or a form that gives one value.
  perl takes a list as its items for some, `rename qw(a b)`, and as one for
  others, so a call with any other argument, `rename(f())`, is not judged. Where
  the readings of the arguments count differently, `f(new Foo (1), 2)`, only a
  count none of them has right is an error
  (`TestCallArityOnlyWhenEveryReadingContradicts`).
- `ref_scalar_slot`: an operand that is no scalar lvalue where perl takes a
  reference to one, which is an argument in a `\$` slot of a prototype, and the
  operand of `++`, `--` and of an assignment operator whose first parameter
  `CORE.tpm` declares `\$`: `sref(1)`, `++1`, `@a += 1`. Only these are: a
  literal, a whole array or hash, `!$x`, and a call of a sub this file declares
  before it without `:lvalue` (`notScalarLvalue`). perl 5.42.0 also refuses the
  following, which the walk misses (`TestRefScalarSlotMissed`): a list in
  parentheses, `(1)++`, `(@a) x= 3`; a command and a `<STDIN>`; the value of
  another operator, `($x++)++`, of a reference, `sref(\$x)`, or of a block,
  `sref(do { $x })`; `__LINE__++`; a glob, `*x .= 1`; a slice of keys and
  values, `%a[0]++`; and a constant or an imported sub, since the loader does
  not say whether that is `:lvalue`. One error is false: perl compiles `@a ^^=
  1` and dies when it runs, but `CORE.tpm` declares the left of `^^=` `\$`
  (issue 01a2aaeb-0cb5).

Only what is certain is an error. A call that some import overrides, `use subs
'each'`, is that sub's call; and one after an import or a `BEGIN` block that may
bring a name the loader did not read is held, since that may have overridden the
builtin: nothing is reported and no reading is ruled out. The same holds after
any import into `CORE::GLOBAL`, and where the file declares a sub by the
builtin's name before the call: perl calls it in place of `lock`, and of no
other builtin, which `CORE.tpm` does not say. An import `use builtin` makes is
lexical and ends with its block (`ended`). `use Test::More`, whose names are
read and whose hints are not, overrides nothing; only a word that is a keyword
under a feature, as `fc` is, is held after it, and the chart says which those
are (`load.FeatureGated`). `CORE::each()` is always the builtin
(`TestBuiltinArityOverridden`).

What is written in parentheses after a sub's name is a prototype only where
signatures are certainly off. After anything unread that may have turned them
on, the hints of `use Test::More` too, it says nothing of the sub's arguments;
`:prototype($$)` always does (`TestParenthesizedPrototypeMayBeSignature`).

`testdata/compiled_calls.txt` has a call that perl 5.42.0 compiles for each way
to write the arguments and each count a builtin or a prototype takes, and none
has an error (`TestNoRefusalOfCompiledCalls`).

`testdata/refusal_codes.txt` records what perl 5.42.0 says of 204 sources, both
those it refuses and near ones it compiles, which raise no error
(`TestRefusalCodesNotOnValidInput`). A call the signatures of a declaration file
refuse is another matter: perl compiles `floor(1, 2)`, which dies when it runs,
and its code is `arity-mismatch`.

That count is of values, so an argument that may be other than one makes it a
least count: `floor(@a)`, `floor(<STDIN>)`. A form is one value only where it
certainly is (`flattens`). `&is(...)` passes its prototype by, and a bare `&is`
passes on the caller's `@_`, or calls nothing in `\&is` and `defined &is`, so it
is not counted (`TestAmpersandNameArity`).

## Strict errors

Under `use strict`, a bare word (`Bareword "foo" not allowed`) and an
undeclared variable (`Global symbol "$y" requires explicit package name`) are
perl's compile errors. The walk finds both and never rules a reading out by
one (`TestStrictSubsReportedNotRuledOut`,
`TestStrictVarsRefsReportedNotRuledOut`). It does not report them as
diagnostics either: it lists them in `NodeAnalysis.Strict`. An export the
loader misses reads as a bare word or an undeclared variable, so on perl
5.42.0's own modules most of what it finds is false until those modules have
`.tpm` libraries (issue 01a29c69-c17a). perl 5.42.0 has no compile error for
strict refs, so there is none to find.

Strict is on where a `use strict`, a `use VERSION` of 5.11 or later, or the
import of a module the loader read turned it on, to the end of the block or
file. An import the loader could not read turns nothing on
(`TestNoStrictSubsAfterUnreadImport`). A constant and a call of a sub declared
before it are not bare words (`TestConstantKeepsBarewordReading`), and neither
is a word where perl takes a name: a method's class, a hash key, a filehandle,
a glob after a named unary operator, the handle `open(my $f, ">&", STDOUT)`
duplicates (`TestStrictSubsWordPlaces`). A variable an import declares, as
`use Config` does `%Config`, is declared, and so is an `our` variable in the rest
of its own statement.

`NodeAnalysis.Undeclared` lists, strict or not, each name the file uses that
nothing read declares: a sub it calls, a bare word, and a variable strict vars
refuses. Each has the unread imports that may bring it: those whose list names
it, or else all of them. A sub of a package the file loads C code for
(`XSLoader::load`, `bootstrap`) is not listed, since that code may define it,
and neither is one only asked for, `defined &f`. An import that is on no name's list changes nothing in
the file, so `psc check` gives a note for the others only
(`TestUnreadImportNote` in `internal/psc`). One limit: a bare word as the separator
of a join of one value, `join FH, 1`, is listed, though perl 5.42.0 drops the
separator there and accepts it.

## Trivia, parentheses and damage

Trivia (whitespace, comments, POD) is no node of the parse, so the walk never
sees it, and no typed node's span starts or ends in it
(`TestNodeInferDropsTriviaKeepsParens`).

Parentheses are a fact on the term they enclose, `NodeAnalysis.Parens`. An
assignment reads it as perl does: parentheses on the left make a list
assignment, so `my ($x) = @a` is an element of `@a` and `my $x = @a` its count
(`TestNodeInferParensDecideListAssignment`).

A node marked `cst.Damaged` is opaque: it is typed `Any`, nothing inside it is
read, and nothing inside it is reported (`TestNodeInferDamagedIsAny`,
`TestNodeInferNoDiagnosticsInsideDamage`).

## CORE.tpm

Builtins and operators are typed from `CORE.tpm` as `tpm.CORE` reads it: a
builtin's candidates by its name, an operator's by its spelling and fixity,
and whether an operator yields an operand (`||`, `and`) by the class
`CORE.tpm` puts it in. No file of the walk keeps a table of builtins or
operators beside it (`TestNodeInferCoreTablesFromTpm`). The builtins perl
compiles with extra arguments are those `CORE.tpm` marks `:extra_args`, and
those whose prototype is one handle or one reference (`takesExtra`).
An operand may be an empty list, so `not()`, whose `not` `CORE.tpm` also
declares a prefix operator, and `do()` have one (`TestEmptyListIsAnOperand`).

`&`, `|`, `^`, `~` and their assignments have two candidates, one on numbers
and one on strings (`TestBitOperatorsOnStrings`). Perl runs the one on numbers
where an operand is a number or the bitwise feature is on, and the one on
strings where every operand is a string. The type does not say which an operand
is, since a string of digits is typed `Int`, so the walk goes by how the value
was made. A scalar that holds a string may have been used as a number, which
makes it one. Where the walk cannot tell, or cannot tell whether the feature is
on, it reports nothing of two strings and the result is open.

An operator that gives one of two operands, `?:` included, has a type only
where both have one, so an undef in one says nothing of a value that may be
the other's (`TestNodeInferUnknownOperand`).
Two conditions still list builtins by name, and
`TestNodeInferCoreTablesFromTpm` allows no other: `eval` and `sort`, whose
block a `return` leaves; and `pop` and `shift`, which give one element. What
the elements of a builtin's list are is `CORE.tpm`'s `:elements(...)`, and its
signatures say the rest: `map`, `grep` and `sort` take a block in their first
slot (`blockFirst`), and `push`, `unshift` and `splice` take an array by
reference and a list, which goes into it (`fills`).

What a true call of a sub proves of its argument, `blessed $x`, is its
module's `.tpm`'s `:guard(...)`, and counts only where the call resolves to
that sub (`callee`); the same test refuses a table of any module's subs.

## Where paths part and meet

A condition narrows what it tests where it holds, and what follows a branch that
always leaves (`node_guard.go`, `node_flow.go`). Six rules bound that, each held
to perl in `TestNodeInferFlowIsPerls` but where another test is named:

- A write under a test of the variable itself, `$x = 5 unless defined $x`,
  joins what the variable was where the write did not run, not what it was
  before.
- A loop may run no times. An undef its body replaces is only possible past it,
  so it is silent unless `WarnPossibleUndef` is set, and so is an undef only a
  `catch` gives. A body that cannot reach the write, `while (defined $x) { $x = 5 }`
  of an undef `$x`, replaces nothing.
- What a variable holds at a `last`, a `next` or a `redo` joins what it holds
  after the loop it leaves, by label where there is one
  (`TestLoopExitsCarryTheirState`). A loop with a literal condition that always
  holds, or with none, ends at its `last`s alone. Where it has none, nothing after
  it in its block runs, so no mismatch is reported there. A sub that jumps out of
  its caller's loop is not followed (`TestOpenDifferences`).
- A die an `eval` or a `try` catches proves nothing past it, except where the
  `eval` is itself tested and is true.
- A condition that writes a variable after testing it proves nothing of it, and
  a sub that may write its parameter is no guard: one that writes it, takes a
  reference to it, or passes `@_` on. A call given the parameter has a copy.
- `defined prototype($n)` proves the same call defined where the condition holds,
  as long as nothing there writes `$n`. Another builtin may give something else
  the second time, as `pos` and `glob` do.
- `no warnings` is read as `warnings.pm` reads it. A list that is not literal
  turns both categories off, since which it names is not known.

## Elements and captures

The symbol table holds the type of an aggregate's elements, a constant hash
key's own where one is written, and those of the anonymous array or hash a
scalar was given (`node_elem.go`, `TestElementTypeOfListBuiltins`). What fills an array gives
it elements, not its count: `my @k = keys %h` holds strings. A subscript, a
slice, a `foreach` and a parenthesized declaration read them. An assignment
replaces them, and a write to an element, `push`, `unshift`, `splice` and a
`foreach` whose body writes its variable add to them. An element of no known
type is a `Scalar`, and so is one whose list has an item of no known type.

An element's `undef` is not relied on, since what fills `{ name => undef }` is
mostly a sub handed the reference (`TestElementsReported`). What an aggregate
holds is not known once code out of sight may write it: after a reference is
taken to it or to an element, a call of a sub that no `.tpm` declares is given
it, a loop, `map` or `grep` writes it through its variable, or a sub writes it
by name (`TestNodeInferEscapedElements`). A copy of a reference is not followed:
after `my $r = [1]; my $q = $r; $q->[0] = []`, `$r->[0]` is still an `Int`.

A builtin may write an argument, `open($h{fh}, ...)`, `read(F, $b, 3)`,
`delete $h{fh}`, as `CORE.tpm`'s `:writes(...)` says. That slot may hold `undef`
before the call, and a hash key no type is known for is taken as empty; after
it is a `Scalar` (`TestWrittenSlots`). A key known to hold `0`, `''` or a
reference is reported, since `open` takes a string for a handle's name, which
strict refs refuse. Which element of an array holds one, or which key a variable
names, is not known, so nothing is reported there, though perl may die. After a
`delete` the slot is unknown, not empty: `delete $h{a}; close $h{a}` is not
reported.

Three kinds of true report the old walk gives are not given here, by the
orchestrator's call of 2026-12-25, not a ruling of perigrin's:

- a write to an element of an array or under a key a variable names, as above:
  `my @h = (5); open($h[0], '<', $f)`;
- a string where a handle is read, `my $h = "nope"; seek $h, 0, 0`, since no
  type says whether a handle of that name is open. A slot the builtin puts a
  handle in is still reported, `opendir` and `pipe`, as perl dies there under
  strict refs. `my $h = "3"; close $h` is a string too, though perl warns;
- contents forgotten once a reference is taken or a sub gets the container,
  `my @a = (5); f(@a); close $a[0]`, also where nothing writes them.

A list assignment gives each variable the item at its place, and an array the
rest, wherever the list was written: in place, by a ternary or a `do` block, or
by a sub of the file, whose returns are joined place by place
(`TestReturnedListKeepsPositions`). Behind an item that may be any number of
values, `(@a, 1)`, no place is known, and neither is one of a sub that asks
`wantarray`. An array keeps no places: `my @y = f()` holds the join.

As a scalar a list assignment is the count of its right side, an Int. Where it
is true, in `if (my ($p, $q) = f())` or before `or die`, its right side gave
something, so a return of nothing leaves no undef there
(`TestListAssignmentCounts`). `my ($e) :shared = @n`, one scalar with an
attribute, is a scalar assignment, as in perl.

`$1` and the like are the groups of the last match or substitution before them
in the same block or one around it: a `Str`, and an `Int` where the group can
match digits alone. They are a `Str` where the pattern is not a literal, or has
a variable, a comment or a named group, which may change the count; and where
the readings around them leave different matches.

## Calls, subs and packages

Calls, subs and packages are typed on `Node`. A named sub is defined by its
qualified name, in the package in force where it is written, and its return
type is the join of what its `return`s and its last statement give; a sub
written in a `package` block or after a `package` statement is that
package's, and the package ends with its block. A call is typed from what
the name means where it is written, as perl compiles it:

- a lexical sub (`my sub`) in scope;
- an import later than any sub of that name in this file, as the loader
  declares it (`Options.Loaded`, the file's
  `load.Result`): from the signatures its `.tpm` gives, else from the
  analysis of the module that exports it;
- a sub this file defined before the call;
- a sub of another module, by its qualified name, from that module's
  analysis in the project index (`Options.Index`).

A name the loader could not read is taken as absent, as the loader takes it:
it is the undeclared word perl would read, and is not typed from a sub of the
module that might have exported it (`TestNodeInferUndetectedExportAbsent`).
A call no rule types, into a module no `@INC` entry holds or through a code
reference, has no type. `Class->new` is a blessed reference of its class,
and a method on it, or on the class by name, is typed as a call of
`Class::method`.

A sub's body runs when it is called. Its own variables keep the types it
gives them; what it does to a variable around it is not kept where it is
written, except that a variable it assigns is widened to its sigil's type
after it, and the body reads a variable that any assignment in the file
writes at its sigil's type. A body ending in an `if` with an `else` returns
what each branch gives. A `return` inside an `eval` or `sort` block is that
block's. A sub that gives an empty list, by `()` or a bare `return`, gives undef
in scalar context and nothing in list context, where a call of it adds no
element (`TestNodeInferEmptyListReturn`). A named sub's parameters -- its signature's scalars, `my (...) =
@_`, leading `my $v = shift`s, or `$_[0]` -- are typed by what the operators
and builtins they are handed expect (`Symbol.ParamTypes`).

## The project index

`NodeProjectIndex` analyses the modules a call reaches. It is made with the
invocation's `@INC` (`load.INC`) and searches it, in perl's order, and
nothing else: not the file's directory and not a `lib` beside it
(`TestNodeProjectIndexNoImplicitRoots`); a module two entries hold is read
from the earlier (`TestNodeProjectIndexFirstINCMatch`). A module is loaded
through the chart's loader (`load.LoadINC`), parsed under the scope the
loader gives (`cst.Parse`) and analysed by `AnalyzeNode` with the same index
(`TestNodeProjectIndexLoadsThroughLoader`). A module with a `.tpm` is typed
from it, and its source is not analysed: the `.tpm` governs
(`TestNodeInferTpmGovernsModuleParse`). One without is analysed only where
the index's `FollowSource` is on. `psc check` leaves it off, since a module's
source reaches many more: a call into such a module then has no type
(`TestNodeProjectIndexFollowSourceOff`). What the loader reads of a module,
its exports and their prototypes, does not depend on it. Every load reads modules through the
index's `Cache`, a `load.ModuleCache`, which parses each once and changes no
result; indexes on different `@INC`s may share one
(`TestNodeProjectIndexSharedCache`). Each module is analysed once, and a
call back into one still being analysed has no type, so modules that use
each other are indexed and indexing ends (`TestNodeProjectIndexCycle`).

## Goldens

`testdata/lowered` holds fixtures and, beside each, what must be reported for
it, written from what perl does. `TestLoweredGoldenRatchet` runs
`AnalyzeNode` over them. Each fixture is on exactly one of three lists there
(`TestLoweredFixturesPartitioned`):

- `matching.txt`: it matches its golden;
- `known-miss.txt`: it does not, because infer picked a reading perl does not
  have. An entry names the node, the rule that picked, the reading kept,
  perl's, and why. One that starts to match fails, so it goes back. Moving a
  fixture here is the only way `matching.txt` shrinks;
- `never-matched.txt`: it has never matched. A fixture that did cannot go here:
  the first two lists together never hold fewer than `matchedFloor`.

A golden is not edited to match infer: `goldens.sha256` holds each to its
checksum (`TestPerlRecordedGoldensUnedited`), and one perl disagrees with is
changed only under a ruling of perigrin's, named there. `TestInferencePrecision`
reads the known misses too: a variable of its corpus listed there does not
count against its floor. Both walks type 65 of its 76 variables exactly, but not
the same 65: this one gains `$ss`, `$sorted_s[0]` after a string sort of words,
and loses `$first`, `$sorted[0]` after `sort { $a <=> $b } @nums`. That is a
`Scalar` where the old walk has an `Int`, since a reference to `@nums` was taken
before the sort and its contents are then forgotten. Another reader of the
goldens holds itself to the list with `internal/infer/knownmiss`.

A true report the old walk gives and this one does not (see "Elements and
captures") is no known miss, since infer had no reading to pick there. Each
kind is a row of `TestAcceptedLostReports`, which fails once it is reported.
