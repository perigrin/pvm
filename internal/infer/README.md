<!-- ABOUTME: Orientation for internal/infer's walk over the chart's consumer API, AnalyzeNode: -->
<!-- ABOUTME: what it reads, how its rules match the grammar, readings, trivia, parentheses, damage and CORE.tpm. -->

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
kind. `nodeUnported` lists the rules another set of rules types, each with
why: calls of subs and methods, subs and their signatures, packages, classes
and `use`. Every rule of the grammar is in one of the two
(`TestNodeInferCoversEveryGrammarRule`).

- `node.go`: the walk, the frames readings and branches run in, and the
  helpers that read a node's bytes, its variable and its list items.
- `node_expr.go`: literals, variables, elements, operators, assignment,
  declarations, builtins, and what a condition proves.
- `node_flow.go`: blocks, `if` and `unless`, loops and statement modifiers.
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
