# Flow analysis: a new type analysis beside the current one

**Status:** accepted, 2026-12-28, by perigrin directly. Asked "Shall I build the flow analysis as a new analysis beside the current one, and switch over when it's better?", perigrin: "Yes". The proposal as put and the answer are in `docs/assessments/chart-precedence-v2/rulings.md`. What is marked as the orchestrator's call below was not put.

**The rules are not here.** pvm and Chalk build from one specification, which is kept outside this repository. Where this document and the specification differ on a type, the specification wins. This document says how pvm is to follow it: the parts, the order, and when the switch is made.

## 1. Why

`internal/infer` reads a file once, from top to bottom, and reports as it goes. So it does not know what a later turn of a loop, a later call or another sub writes. Most false and missed reports of the last weeks have that cause (issue 1bda51d3 collects them).

The specification has 404 programs that name the type of an expression at a line. On 2026-12-28 the current analysis gave every type right in 49 of them. Of 577 types it had 105 right, 320 too wide, and 148 too narrow. Too narrow is the bad kind: it is where a false error comes from.

## 2. Approaches

| Approach | For | Against |
|---|---|---|
| **A new package beside `internal/infer`; switch when it is better (chosen)** | Each stage can be held to the specification. psc works as it does today until the switch. | Two analyses for some weeks. What the old one knows and the specification does not say has to be carried over. |
| Rework `internal/infer` rule by rule | One analysis at any time. | Nearly every rule changes, and the form of a type, of a list and of the walk with them. Between the first change and the last, psc runs on a mixture that neither the specification nor the old tests describe. |

## 3. The parts

The package is `internal/flow`. It imports the chart's consumer API and `internal/types`, and nothing of `internal/infer`.

| Part | What it does |
|---|---|
| **lower** | Goes through the tree once and writes the program down as *operations* in *blocks*: read, write, call, test, jump, each with its operands and its place in the source. Questions about the program's text are answered here, once: what may be seen by others, which code a constant leaves out, which parameters are only read. |
| **values** | Types as sets of members, lists with a type to each position, the places a reference leads to, and the joins of all three. |
| **rules** | One rule to an operation, from the types of its operands to the type of its result. What a builtin takes, gives and writes comes from `CORE.tpm`. |
| **loop** | Runs the operations until no type changes. Nothing is concluded before that. |
| **reports** | Looks at the finished types and says what does not fit, with where it came from. |
| **lookup** | What the editor asks by byte: the type there, the declaration, the outline. |

**The loop runs over operations and not over the tree** (the orchestrator's call). The tree is a forest with several readings at a node, and going through it is a large part of today's time. An operation is small, is made once, and knows which others read its result, so only those are looked at again.

**Several readings of a piece of source** become side-by-side arms, as in the specification. When the types are finished, a reading that perl would refuse goes, if another one is left, and the loop starts again. The bound on nested readings stays (`maxCombinations`); a piece past it is taken for a call that cannot be read.

## 4. What the specification leaves to pvm

These are the orchestrator's calls.

- **Which code is read.** The file that is asked for, and what today's analysis reads: a module with declarations is what they say, and any other module is code that cannot be read, unless `FollowSource` is on.
- **Who may call a sub from outside.** In a `.pm` file, or one that another file loads, anybody. In a program nobody, unless code that cannot be read can reach the sub.
- **Constants found as the program is compiled.** pvm does not run code, so it has the value where the text alone gives it, and otherwise the type only.
- **The members of a type** are those of `internal/types`. Where the specification has a member that `types` lacks, `types` gets it.
- **What is said about each finding:**

| Finding | What psc says |
|---|---|
| certain, and perl dies or warns | an error, or a warning where perl only warns, with the codes of today |
| possible, and the value was written in the program | a note (perigrin, 2026-12-26: "Give a note") |
| possible, and the value was declared, read from outside, or absent | nothing, unless `--warn-possible-undef` asks |
| a value is lost and perl is silent | what `CodeLossyCoercion` gets today |
| what can never happen: a test that always goes one way, a key nothing writes | nothing yet; an issue of its own after the switch |

- **Rulings on what is an error stand.** An error needs perl's reason named, and everything it rests on read. An unread import still makes a note of what it may supply.

## 5. The order

Each stage has its programs from the specification. The number of programs that pass is recorded, and it only goes up.

1. **The frame:** values, joins, lists, the loop; literals, operators and `my` variables; `if`, loops and jumps; the test that reads the programs.
2. **Places:** elements, fields, references, aliases, package variables, what may write a variable.
3. **Calls:** parameters, returns by context, methods and classes, overloads, the `class` feature, what perl calls by itself.
4. **Tests and failures:** what a test proves, `eval`, `try`, `die`, `local`, `defer`.
5. **Declarations:** what `CORE.tpm` must say in addition, each line measured on perl 5.42.0 and 5.44.0.
6. **Reports:** the findings of §4, and the checks of `internal/infer` that the specification has no rule for: arity, handles, declared modules, strict, the several readings.
7. **The switch**, §6.

Stages 2 to 5 can be worked on by two builders at a time once stage 1 is merged. psc does not use the package before stage 7.

## 6. When it is switched

All of these hold:

- Every program of the specification has its types, or the program is named here with the reason. Where perl 5.44.0 disagrees with the specification, perigrin is told which program shows it.
- On files that perl accepts (perl's library, perl's own tests, the unit tests), it gives no error that the current analysis does not give, unless perl says the same when the line runs.
- What the current analysis reports and the new one does not is listed and looked at. The tests of `internal/infer` that hold a report pass, or their change is put to perigrin.
- The recorded reports (`testdata/reports`) change only with perigrin's word.
- **Speed:** `psc check` over perl's library takes at most a quarter longer than today. Today inference takes 2.9 of 5.9 seconds over 253 files, 2.5 ms for the median file and 326 ms for the slowest. If stage 3 shows that this cannot be held, perigrin is asked.

Then `internal/infer` is deleted, in the same way as the old parser was.

## 7. What can go wrong

- **It may be slow on large files.** The loop cannot be stopped early, since the types are too narrow before its end. So past a limit on work the file gets the widest types and no report that rests on a type, and psc says so.
- **Wider is not always better to read.** A type that is right and wide says little in the editor. The programs mark where that is accepted; anything wider than they say is a fault.
- **The old analysis knows things that no document says.** Its tests are the list. That is why stage 6 is a stage, and not a clean-up.
