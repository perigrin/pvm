# appendix-a: checking the formal paper against perl

Every claim the formal paper (`2-perl-types-formal.md`) makes about perl's
behaviour is checked here, against perl 5.44.0. The tests fail on any
mismatch. The practical guide is not checked here; it points to the formal
paper for the precise claims.

## Running the checks

```sh
prove appendix-a/
```

`prove` runs the test files. `paper-oracle.t` in turn runs every script below
and compares its output with the committed table, and runs `lattice-check.pl`;
`doctest.t` runs `paper-oracle.t` again to collect which claims it proves.
Requirements:

- perl 5.44.0
- taint support (`perl -V:taint_support`), for `magic-taint-check.pl` and
  taint fences

## Tests

| file | checks |
|---|---|
| `paper-oracle.t` | the formal paper: observational equivalence, the observer rule, the membership verdicts for Str, Num, Int, Undef, Boolean, Glob, Ref[T] and Tied[C], every edge, non-edge and meet of the hierarchy below Scalar, and every tagged claim, section by section. Runs under `use warnings FATAL => 'all'`. |
| `doctest.t` | the formal paper's own text, through `Doctest.pm`: runs every oracle fence, checks every table excerpt, and requires every claim tag to be proved by a passing test, and every test's claim id to name a tag. |
| `doctest-harness.t` | `Doctest.pm` itself: each rule below, with a passing and a failing case. |
| `flow.t` | `flow-cases.md`: runs each program and holds its expected types to the values perl has: every value is in the type, and every member of the type is needed. `FlowCases.pm` reads the cases, here and for the tests of the demo; `flow-lib/Unseen.pm` stands for code an analysis cannot read. |

`Membership.pm` has the paper's coercions, equivalence and membership tests as perl code, for all of these.

## How the paper is tied to the tests

`Doctest.pm` reads the paper's markdown. Three kinds of mark connect the text
to perl:

- **Code.** Every ` ```perl ` fence says `oracle` or `illustrative`; an
  unmarked one fails. An oracle fence runs in its own perl 5.44.0 under
  `use v5.44` and `use warnings FATAL => 'all'`, and its comments are its
  assertions:

  | annotation | asserts |
  |---|---|
  | `# prints: TEXT` | the next line of output is TEXT; all output must be announced |
  | `# refused` or `# refused: TEXT` | the program dies on this line (with this message) |
  | `# warns: TEXT` | this line warns TEXT; needs the `nonfatal` option, and every warning must be announced |

  Options after `oracle`: `nonfatal` (plain `use warnings`) and `taint` (`-T`).
  An illustrative fence is not run: it is a sketch, and says so. One
  annotation per line: a line that warns twice, or warns and prints, is proved
  in `paper-oracle.t` instead.
- **Claims.** `<!-- oracle: id -->`, invisible when rendered, tags a sentence,
  table or item that says what perl does. A test proves it by carrying `[[id]]`
  in its name (a subtest's name covers everything in it). Ids are unique.
- **Tables.** `<!-- table: FILE -->` before a fence makes the fence an excerpt
  of a committed table: its lines must appear in FILE, in order.

What no mark can check: that every claim is tagged. A reader who finds an
untagged claim about perl has found a gap.

## The lattice

| file | what it is |
|---|---|
| `lattice.pl` | the formal paper's Complete Type Hierarchy as data: each type and its immediate supertypes. It is a DAG. Edit the hierarchy here; both checkers read it. |
| `lattice-check.pl` | computes join and meet from the definitions by exhaustive search, and checks totality, leastness and greatestness, the identity laws and `A <: B ⟺ A ⊔ B = B ⟺ A ⊓ B = A` over every pair. Prints `PASS: properties 1-5 hold over all N pairs`. |

## Measurement scripts and their tables

Each script measures perl and prints a table; the table is committed beside it,
and `paper-oracle.t` requires the committed table to equal what the script
prints now. After a deliberate change, regenerate with
`perl appendix-a/SCRIPT > appendix-a/TABLE` (with `-T` for
`magic-taint-check.pl`) and review the diff.

| script | table | measures | cited in |
|---|---|---|---|
| `coercion-spec.pl` | `measured-table.txt` | every source type under `⇓^Str`, `⇓^Num`, `⇓^Int`, `⇓^Boolean`, marking refused cells ⚠, and the arity coercions | formal paper, Appendix A |
| `context-dispatch-check.pl` | `context-dispatch-table.txt` | which builtins dispatch on context and which project a list result | formal paper, Appendix B.5 |
| `opsrules-check.pl` | `opsrules-table.txt` | the contracts of every operation Appendix B states a rule for | formal paper, Appendix B |
| `lvalue-check.pl` | `lvalue-table.txt` | which operations have an lvalue form, and why lvalue position is not a context | formal paper, Appendix B.6 |
| `given-back-check.pl` | `given-back-table.txt` | which builtins and operators give the variable they were given, and which write it; names those it does not call | formal paper, Type Inference by Flow Analysis |
| `overload-return-check.pl` | `overload-return-table.txt` | what perl does with an overload handler that returns the wrong type | formal paper, Appendix A.8 |
| `magic-taint-check.pl` (run with `-T`) | `magic-taint-table.txt` | the magic types on tied, `%ENV`, `%SIG`, v-string, tainted and `pos` values; how taint propagates; which sinks refuse it | formal paper, Tied Containers and Taint |
