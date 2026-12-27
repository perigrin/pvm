<!-- ABOUTME: Minute of the crochet:assess session on the flow analysis and type inference design for pvm and Chalk. -->
<!-- ABOUTME: Holds the outcome, the three axes, what each project has to build, who took part, and what stays open; the findings are in its ledger. -->

# Assessment: one flow analysis for pvm and Chalk

**Recommendation: modify**, from all three participants of the last review. **No fixed point was reached:** all eight rounds, which is the
bound, and the short review after them raised blocking findings.

**Outcome:** the last findings were answered afterwards, and nobody but the author has read those answers. perigrin, who approved the design on
2026-12-27, was told this and ended the review the same day ("Yes", to stopping and writing this up). What is delivered is the spec: "we are just building the spec for the other two projects to use to
implement their own implementations of the type inference" (perigrin, 2026-12-27). Each project plans and builds its own.

- **Subject:** [the design](../plans/2026-12-26-flow-analysis-design.md), and the section "Type Inference by Flow Analysis" of the formal types
  paper, whose repository is private.
- **Last revision read by a participant:** design `ff2d2a6`, paper `d43b139`. **Revision with the answers:** design `6e9b547`, paper `5eeab92`.
- **Findings:** [the ledger](flow-analysis-design/ledger.md), one row each.
- **Decision-maker:** perigrin. **Drafter:** the session that wrote the design. It did not sit, but it is no neutral drafter.

## What to know before building from it

- **Expect to find more faults in the rules.** No participant objected to the approach; single rules were faulted every time. Most
  faults were in text that the round before had added.
- **The tests help more than another reading.** The paper's 287 cases are held to perl 5.44.0. A throwaway program that applied the rules to them found
  eleven wrong marks and a rule that spoiled the type of every loop counter, which eight rounds had missed.
- **Passing the cases is not enough.** In three findings of the last review the program was right and the text was wrong. The program had the
  author's reading in it, checked no reported errors, and knew only the Perl that the cases use.
- **A fault in a rule is fixed in the paper first**, with a case, and then in both projects.

## The three axes

1. **Codebase: it fits, with real work on both sides.** The table below lists it. C read both code bases in round 1. O checked in the last review that a
   graph and a walk over source can both follow the text, but for constant subs (O9), answered since. Chalk needs a table beside its graph that says which memory operations leave a
   place the same version; pvm needs version numbers in its table of variables.
2. **Architecture: it changes decisions in force, and lists them.** They are under "Earlier decisions it touches" in the design. The largest is that the work
   starts from None and widens, where Chalk's T1 spec starts from the frontend's types and narrows. Chalk's spec is to be amended when Chalk
   takes up its part.
3. **Direction: it fits.** C and S held so in round 1, and nobody has since held otherwise. One documented algorithm, with tests against perl, is what
   lets two projects check each other.

## Requirements against the code

From C's reading in round 1, at pvm `707a612` and Chalk `5f083eab`, brought up to date by the drafter for what the design has since settled. The code was
not read again. "Blocking" means that code has to be changed or removed before the rest can be built on it.

### Blocking

| Requirement | pvm | Chalk and B::SoN |
|---|---|---|
| start from None, and repeat until nothing changes | a loop body is walked once (#912) | starts at `Unknown` and fills once |
| `Unknown` is never a result | an unsettled reading has no type | a join with `Unknown` gives `Unknown` |
| a type is a set | ready, but for True, False and Glob | one name to a stamp, and on the wire too |
| several readings of the source are all analyzed before a type rules one out | drops a reading on a type that may not be finished | does not arise |
| a parameter has what its arguments have, and what a sub wants is judged at the call | typed by its use alone | `_infer_backward` types it by its use, for values that are not passed on |

### Missing

| Requirement | pvm | Chalk and B::SoN |
|---|---|---|
| the places a reference may lead to | a copied reference is not followed | partial, for other uses |
| versions for elements and fields, by path | partial: types for constant keys of a named hash, joined where paths meet, without versions or longer paths | partial, by memory version and for scalars by name |
| which places a sub may write, and what others write | missing | partial |
| the calls that perl makes itself, and the contract of overloads | missing | partial |
| the length and positions of a list | partial | missing |
| the reason beside each type | partial, for undef | missing |

### Partial

| Requirement | pvm | Chalk and B::SoN |
|---|---|---|
| what a test proves | ready for more tests than the paper has; #902 and #904 are wrong | `defined` only in B::SoN; Chalk's Pi is not built |
| what a sub returns, recursion too | #903 | a sub that calls itself is `Unknown` |
| shared declarations | the file is there; facts and types are missing (#906, #907) | an older copy, of which only the result of a plain `sub` is read |
| `Inf` and `NaN` | ready | missing (Chalk #754) |
| input is a Str | #911 | not looked at |
| the tests accept perl 5.44.0 | #908 | not looked at |

### Ready

A type at each read, and a join where paths meet, in both.

## Corrections to these tables

From the reviews by the two projects, after this minute was confirmed. The rows above are left as they were.

- **pvm:** which places a sub may write is partial and not missing, as a `my` variable that a named sub or a closure writes loses its type. A type also lacks what a
  blessed reference is made of. Constant keys are also followed through a variable that holds the reference.
- **Chalk and B::SoN,** in work that is not on its main branch yet: a stamp is an object, on the wire too, but its union holds at most one plain type. Calls start from no type and are repeated until nothing changes, so none gives
  `Unknown`, a sub that calls itself included. Other operations still start at `Unknown`.

## Who took part

| Participant | Lens | Rounds |
|---|---|---|
| C | codebase and architecture | 1 to 7 |
| S | soundness, the spec, direction | 1 to 7 |
| F, G, H, I, J, K | fresh readers, each kept on | from 2, 3, 4, 5, 6 and 7 |
| M | soundness, in place of S | 8 and the short review |
| N | versions and test cases | 8 and the short review |
| O | codebases and the design | 8 and the short review |
| L | fresh reader | 8 |

Round 8 was stopped once before anyone had reported, and the first eight participants could not be resumed after that. What they still held is `raiser absent`. M, N
and O derived it again. In round 8 they reproduced none of it; in the short review N found that half of G18 still stood, which is now N6. M, N and O confirmed this minute, with corrections that are in it. The only recommendations to accept were F's in round 4 and C's in round 6.

## What stays open

- **Answered, and not released, as nobody has read the answers:** blocking, R1, M2, O1, O9, N6, N7 and N8 with R3; residual, N5, N9, O10, O12, O13, R2 and R4.
- **Residuals for the two projects:** every row of the ledger marked "carried". The ones that a project's own plan has to settle:
  - what each project builds, in what order (C33), and what a graph that refuses a program answers to the tests (C9);
  - what counts as the program when one file of a library is checked (C11);
  - an import that replaces a builtin (M6), and tied handles, `nomethod` and refaliasing (M7);
  - the counts of traps in the design, which are older than the rules (S25, G21).
- **Not ruled on yet:** what a module's declarations may say of overloads and of where a returned reference leads; who owns the shared declarations file; that code
  which cannot be read writes nothing from a signal handler or a `DESTROY`.
