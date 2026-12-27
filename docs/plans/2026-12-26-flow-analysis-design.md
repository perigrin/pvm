# Flow analysis and type inference: one algorithm for pvm and Chalk

**Status:** proposed, not accepted. This file holds the decisions. The algorithm
itself is in the formal types paper, section "Type Inference by Flow Analysis",
with its tests beside it.

## Goal

perigrin, 2026-12-26:

> the goal here is to generate a single documented flow analysis type inference
> algorithm that both pvm *and* chalk can implement to ensure every value is typed

> and to document that algorithm in the paper

> with a test suite against 5.44

## Rulings

All perigrin's, 2026-12-26, in their words.

- On what to check against: "We have tests in the paper's repo for this work
  *too* ... we need to validate what _actually_ happens with perl 5.44 (the
  latest released version as of right now)"
- On the paper: "The paper can be wrong, it's a draft that needs to be proven
  against real world projects which Chalk and psc *are* those real-world projects"
- On what is found wrong: "So let's fix the paper when we find an issue with the
  paper, and file bugs with Chalk and PVM when we find issues with their
  implementations compared to each other and to Perl and the Paper"
- On the approach, of the three below: "Rules on values"
- On speed: "Don't worry about performance, focus on correct ness"

- On whether a variable that other code can reach gets one type for everything
  written to it: "Chalk uses ssi/SSA form so … one type maybe?"
- On `$r == $r` over two references being reported, though perl accepts it: "Ultimately
  this is acceptable because this is one of the kinds of bugs we are looking to find"
  (2026-12-27)
- On whether psc reports it by default: "Not by default initially but eventually"
  (2026-12-27, pvm #910)
- On which perl: "Everything needs to be verified against perl 5.44 â¦ but CORE.tpm was
  derived from it for pvm/Chalk", and "There isn't a huge delta from 5.42 to 5.44".
  Measured: no line of CORE.tpm fails because of 5.44, but four declare too narrow a
  result on any perl (pvm #907), and pvm's checks still ask for 5.42.0 (pvm #908)
- On loosening that later: "Leave an issue on chalk to re -explore references and
  SSA lifetimes in the future" (Chalk #753)
- On whether Inf and NaN become types, under Str: "Yes. Eventually I'd like to go
  all the way to TypeScript style value types"
- On what declares the builtins: "Relevant to this discussion is CORE.tpm"
- On numbers: "Don't let float inaccuracy affect the types here …" and "We can
  implement Num as Rat in some environments"
- On numbers, earlier, from their notes: "Num is a Num â¦ when we get to T2 Num might
  be double or i64 or float or whatever T2 decides" (2026-08-29); "Int is analogous
  to the category of integers and Num to the real numbers â¦ and integers *are* a
  subset of real numbers" (2026-08-31); "Chalk can pick the best representation for
  the values no?" (2026-12-07)

## Approaches

| Approach | Trade-off |
|---|---|
| One type to a variable | simplest; every read gets the join of every write, and a test teaches it nothing |
| Walk in program order, loops repeated until nothing changes | close to pvm today; a compiler's graph has no single order to walk |
| **Rules on values** (picked) | each read, operation and merge has one rule, and the answer is the smallest set of types that satisfies them all, whatever order the work is done in; both projects must agree on which writes a read can see |

## Read as settled, to be confirmed

From "ensure every value is typed": a value that cannot be worked out is Scalar,
or a List, with a reason beside it. `Unknown` is not a result.

## Proposed, for perigrin to rule on

- A `my` variable that only its own code can reach is followed step by step. One
  that anything else may reach has one type for its whole life: the join of every
  write. This is the line Chalk draws between values in SSA and memory (its spec
  of 2026-08-26, section 5: "a refinement holds only on a value that never leaves
  value-SSA"). perigrin's answer above leans this way; it is not yet a final yes.
- `CORE.tpm`, in pvm, declares the builtins and operators for both projects, as
  B::SoN's copy of it does now. It needs four more facts for the analysis
  (pvm #906).
- Chalk and B::SoN get `Inf` and `NaN` as pvm has them (Chalk #754).

- Code that cannot be read does not tie a variable it was given. A reference that
  comes from such code may still lead to a tied array, so `reftype` does not prove
  it an ArrayRef.

## How far it has been checked

The rules were checked three times by a reader told to break them, against perl
5.44.0, on 2026-12-26 and 2026-12-27. The findings were 20, then 32, then 17; the
last four serious ones and the rest are corrected, most with a program in the
paper's tests. The rest are changes of wording, or cases no program there covers,
such as `DESTROY` on an object of a subclass. Nobody has read the corrections of the last round but their
author, and no implementation has been held to the tests yet.

## Bugs filed on the way

- pvm #902: `!ref` rules a glob out
- pvm #903: a sub that calls itself has no type
- pvm #904: `!ref` rules out an object of a class named `0`
- pvm #907: eight lines of `CORE.tpm` leave out a value perl gives
- Chalk #752: the lattice says no scalar can hold a glob

## Not in this design

Building it. pvm builds its part after the release in progress, and Chalk its
part in its own plan.
