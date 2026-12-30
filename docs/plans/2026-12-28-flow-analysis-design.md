# Flow analysis: a new type analysis beside the current one

**Status:** accepted, 2026-12-28, by perigrin directly; the plan was then read by one reviewer, who had no part in it, and corrected. Asked "Shall I build the flow analysis as a new analysis beside the current one, and switch over when it's better?", perigrin: "Yes". The proposal as put and the answer are in `docs/assessments/chart-precedence-v2/rulings.md`. What is marked as the orchestrator's call below was not put.

**The rules are not here.** pvm and Chalk build from one specification, which is kept outside this repository. Where this document and the specification differ on a type, the specification wins. This document says how pvm is to follow it: the parts, the order, and when the switch is made.

## 1. Why

`internal/infer` reads a file once, from top to bottom, and reports as it goes. So it does not know what a later turn of a loop, a later call or another sub writes. Most false and missed reports of the last weeks have that cause (issue 1bda51d3 collects them).

The specification has 404 programs: 379 that name the type of an expression at a line, and 25 that only say what must be reported. On 2026-12-28 the current analysis gave every type right in 49 of the 379. Of 577 types it had 105 right, 320 too wide, and 148 too narrow. Too narrow is the bad kind: it is where a false error comes from. The specification has grown since; `internal/flow/testdata/passing.txt` has the counts of today.

The programs may be public (perigrin, 2026-12-28), so they are copied into `internal/flow/testdata`, and GitHub's checks run them. The specification's text is not copied.

## 2. Approaches

| Approach | For | Against |
|---|---|---|
| **A new package beside `internal/infer`; switch when it is better (chosen)** | Each stage can be held to the specification. psc works as it does today until the switch. | Two analyses for some weeks. What the old one knows and the specification does not say has to be carried over. |
| Rework `internal/infer` rule by rule | One analysis at any time. | Nearly every rule changes, and the form of a type, of a list and of the walk with them. Between the first change and the last, psc runs on a mixture that neither the specification nor the old tests describe. |

## 3. The parts

The package is `internal/flow`. What it shares with the current analysis moves to a package of its own first, without a change to what psc does: the form of a report with its codes, the refusal of a file, and the half of `NodeProjectIndex` that loads and parses.

| Part | What it does |
|---|---|
| **readings** | Drops the readings of a node that a declared fact contradicts, before anything else: about half of the library's files have a node with several, and nearly all of them are settled so. |
| **lower** | Goes through the tree once and writes the program down as *operations* in *blocks*: write, call, test, jump, each with its operands and its place in the source. |
| **text** | Answers the questions about the program's text: what others may see, which code a constant leaves out, which parameters are only read, and which are read only as a number or only as a string, so that the arguments do not matter, what a sub wants of its parameters. It works on the operations, before the loop, and again after a reading is dropped. What asks whether something is there needs one reading that has it; what asks whether nothing is there needs all. |
| **values** | Types as sets of members, lists with a type to each position, the places a reference leads to, and the joins of all three. |
| **rules** | One rule to an operation, from the types of its operands to the type of its result. What a builtin takes, gives and writes comes from `CORE.tpm`. |
| **loop** | Runs the operations until no type changes. Nothing is concluded before that. |
| **reports** | Looks at the finished types and says what does not fit. Where a member of a type came from is worked out here, by going back from the operand, and not kept during the loop. |
| **lookup** | What the editor asks by byte: the type there, the declaration, the outline. |

**What the operations must hold,** so that the specification's harder rules can be followed:

- *Code in strings.* The inside of a quote, a here-document, a pattern and `s///e` is lowered too. The chart gives each as one leaf, so its variables and code are parsed at their own bytes. What cannot be parsed is code that cannot be read, which may reach every variable in sight.
- *Operands.* A variable is read when its operator runs, and not where it is written. So there is no operation for reading an operand. An operand is a value, a `my` variable, a place that was picked with the version it had then, or a name that stands for other variables, as `?:` gives.
- *Paths.* A path is a version of its container and a key, which is a constant or a version. A copy, and an arm of a test, know the version they came from.
- *Facts.* The type of a whole place, what a sub may write, move or lengthen, its result in each context, where a reference leads, the classes of an object, whether anything may write between two versions: each is a fact that only grows. An operation is run again when a fact it has read grows. A result is joined with the one before.
- *Matches.* `$1` and its like are places that only a match writes, where it succeeds: each has what its group takes, as the text of the pattern tells it. At the end of a block, of a loop and at a jump out of one, they are what they were before, so that is an operation too, which reads the versions of an earlier point. A sub has its own. Where a call may run the same match once more, what the outer one left is not known.
- *Clean numbers.* A string that a test has shown to read as a number carries that with it wherever its value goes, and loses it where it meets one that was not tested. The reports ask for it.
- *Contexts.* What a sub returns is lowered for list, scalar and no context, and each waits until a call asks for it.
- *Failures.* An `eval` that failed goes on from before each operation that may die, and from after it if it writes. That an operation may die can turn out late.
- *Ways out.* `defer`, `finally` and the end of a `local` are written once for each way out.

**Its types are its own until the switch.** The specification has True and False, with True an Int; `internal/types` has one bit for both. A change there would change what psc says today. So `flow` has its own members and join, and **lookup** gives them as `types.Type`.

**Text that error recovery blanked** is code that cannot be read, which may reach each name in it.

## 4. What the specification leaves to pvm

These are the orchestrator's calls.

- **Which code is read.** The file that is asked for. A module with declarations is what they say, and any other module is code that cannot be read.
- **Who may call a sub from outside.** In a `.pm` file, anybody. In a program nobody, unless code that cannot be read can reach the sub.
- **Constants found as the program is compiled.** pvm does not run code, so it has the value where the text alone gives it, and otherwise the type only. The operators that it does not work out early are listed.
- **An undecided reading.** A type error rules a reading out only where nothing unread decides it, as today. The bound on nested readings stays; a piece past it is taken for a call that cannot be read.
- **What is said about each finding:**

| Finding | What psc says |
|---|---|
| certain, and perl dies or warns | an error, also where perl warns and goes on, as for `1 + undef`; a warning where perl converts the value, as in `42 + "x"`, or an object may overload, and where numbers are compared with an undef, as in `[] < undef`; with the codes of today |
| possible, and the value was written in the program | a note (perigrin, 2026-12-26: "Give a note") |
| possible, and the value was declared, read from outside, absent, computed, brought back after a test, or past the eighth position | nothing, unless `--warn-possible-undef` or `--warn-possible-mismatch` asks |
| possible, and the value comes from code that cannot be read | nothing |
| a value is lost and perl is silent | what `CodeLossyCoercion` gets today |
| a list has the wrong number of values | certain: an error where perl warns, as for a hash given an odd number of values, and a warning where perl says nothing; possible: a note, also where a declaration gives the list |

- **How new reports are said** is the orchestrator's call, shown to perigrin on 2026-12-29, and no ruling: where perl dies, the report is an error in perl's own words; where perl runs the program without a word, as when a list puts three values under one key, it is a warning. That what perl warns about is an error is perigrin's ruling (2026-12-29: "It's an error").
- **Rulings on what is an error stand.** An error needs perl's reason named, and everything it rests on read. An unread import still makes a note of what it may supply.
- **Not now:** what can never happen, as a test that always goes one way or a key that nothing writes. It gets an issue after the switch.

## 5. The order

Two counts are recorded from the first stage on, and each only goes up: programs with every type right, and programs with every report right.

1. **The frame** (one builder): the shared package of §3; the operations, operands, facts and blocks; the loop; readings by declared facts; code in strings; literals, operators and `my` variables, `if`, loops and jumps; the copied programs and the test that reads them.
2. **Two builders at once,** cut so that only one changes what a point of the program knows:
   - *A:* places and versions, the lists of arrays, what a call may write, calls and their results, then `eval`, `local` and `defer`.
   - *B:* what needs no state: the rest of **lower**, the facts that `CORE.tpm` lacks (each measured on perl 5.42.0 and 5.44.0, with no change to what psc says today), constants, the rules of the operators, the order of classes, what each test proves, what a sub wants.
3. **Two builders:** *A* finishes methods, objects, overloads, `class` and what perl calls by itself. *B* does the reports, the lookup, and what §6 carries over.
4. **The switch.**

## 6. What the current analysis knows and the specification does not say

It is carried over, each with its tests: calls that perl refuses as it compiles (arity, a slot for a scalar reference), which `internal/conformance` asks for; the arity of declared subs; handles and bare words; from where in its own statement a `my` is in force; `no warnings` by category; names that nothing declares, with the imports that may bring them; the errors of strict that are held back; the note on readings that differ; what `psc parse` needs to show one tree; one report to a place, with the line that gives the undef and the hint how to guard it; the warning on a loop that changes the array it runs over.

In four things it is narrower than the specification: a sub of the program that only wraps a test, a group of digits in a pattern (the specification now has its string as one that reads as a number, and not as an Int), a constant string under `eval`, and the formats of `sprintf`. Before stage 3 ends they are put to perigrin as one list: drop them, or propose them for the specification.

## 7. When it is switched

All of these hold:

- Every program of the specification has its types and reports, or is named here with the reason. Where perl 5.44.0 disagrees with the specification, perigrin is told which program shows it.
- Random programs, made and run on perl, have no value that is not in the type given.
- On perl's library, perl's own tests and the unit tests, each error that the current analysis does not give comes with a small program that shows it on perl. One without such a program blocks. The notes are not more than today, or perigrin has agreed.
- Each report that is lost is marked: false, accepted by perigrin, or to be fixed. None is unmarked, and none is left to be fixed.
- The recorded reports, moved out of `internal/infer`, change only with perigrin's word.
- What the editor shows on hover, as definition and as outline is there wherever it is there today; so are the refusals that `internal/conformance` counts, and what `psc parse` prints.
- **Speed:** inference takes at most 1.5 times as long as today, in total, for the median file and for the slowest, on perl's library. Today that is 2.9 seconds of 5.9 over 253 files, 2.5 ms and 326 ms. It is measured from stage 2 on. If it cannot be held, perigrin is asked.

Then `internal/infer` is deleted, in the same way as the old parser was.

## 8. What can go wrong

- **It may be slow.** Nobody has measured the loop yet, and it cannot be stopped early, since the types are too narrow before its end. Past a limit on work a file gets the widest types and no report that rests on a type, and psc says so. No file of perl's library may reach it.
- **Wider is not always better to read.** A type that is right and wide says little in the editor. The programs mark where that is accepted; anything wider than they say is a fault.
- **The old analysis knows things that no document says.** Its tests are the list; §6 is what a first reading of it found.
