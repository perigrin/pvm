<!-- ABOUTME: Orientation for internal/infer's walk over the chart's consumer API, AnalyzeNode: what it reads, its -->
<!-- ABOUTME: rules, readings, trivia, parentheses, damage, CORE.tpm, calls, subs, packages and NodeProjectIndex. -->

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
each reading's type where a node has several, the parentheses fact, the
diagnostics and the symbol table.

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
- `node_expr.go`: literals, variables, elements, operators, assignment,
  declarations, builtins, and what a condition proves.
- `node_flow.go`: blocks, `if` and `unless`, loops and statement modifiers.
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
the symbol table as it stands at the node, and the node's type is their join
(`TestNodeInferTypesEachReading`). What each reading leaves a variable is
joined the same way, since exactly one of them is perl's. A subtree two
readings share is walked under each, and what it reports is reported once
(`TestNodeInferSharedSubtreeDiagnosedOnce`).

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
operators beside it (`TestNodeInferCoreTablesFromTpm`).

## Calls, subs and packages

Calls, subs and packages are typed on `Node`. A named sub is defined by its
qualified name, in the package in force where it is written, and its return
type is the join of what its `return`s and its last statement give; a sub
written in a `package` block or after a `package` statement is that
package's, and the package ends with its block. A call is typed from what
the name means where it is written, as perl compiles it:

- a lexical sub (`my sub`) in scope;
- an import, as the loader declares it (`Options.Loaded`, the file's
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
block's. A named sub's parameters -- its signature's scalars, `my (...) =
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
(`TestNodeInferTpmGovernsModuleParse`). Each module is analysed once, and a
call back into one still being analysed has no type, so modules that use
each other are indexed and indexing ends (`TestNodeProjectIndexCycle`).
