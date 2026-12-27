# Ledger: assessment of the flow analysis design

Subject: `docs/plans/2026-12-26-flow-analysis-design.md`, and the section of the formal types paper that it
adopts. The session that wrote both also keeps this ledger and does not sit. Only a finding's raiser may
release it.

Round 1 read the design at `17ee8a4`. Participants: C (codebase and architecture) and S (the algorithm, the
spec, direction), both of whom reported. Both recommend **modify**. Both hold that the direction is right.

| Id | Class | Section | Consequence if it ships | Status after round 1 |
|---|---|---|---|---|
| C1 | blocking | the loop | Chalk's spec narrows from the frontend's stamps, and `Unknown` absorbs a join; the algorithm widens from None | released in round 2 |
| C2 | blocking | parameters | both projects type a parameter by how its body uses it; the algorithm, by its arguments | released in round 2 |
| C3 | blocking | the loop | pvm drops a reading on a type error, and no rule said when | released in round 2 |
| C4 | blocking | approaches | the design said pvm repeats loops; it walks a body once | released in round 2 |
| C5 | blocking | proposed | the design said both projects read `CORE.tpm` now | released in round 2 |
| C6 | blocking | private and shared | sharing was said to be known from the text, and for a call it is not | held in round 2 (a named sub put into a glob); answered again, not yet released |
| C7 | residual | SSA form | the two kinds are not already in a graph as the section says | carried |
| C8 | residual | types | neither lattice holds all the types | carried |
| C9 | residual | conformance | a graph has no node for some marked lines; B::SoN refuses 18 of 168 programs | carried |
| C10 | residual | proposed | #906 lists three facts of those needed | dropped by C in round 2 |
| C11 | residual | calls | what counts as the program when one library file is checked | carried; see S2 |
| S1 | blocking | calls | `AUTOLOAD` may run where the rules said it cannot | released in round 2 |
| S2 | blocking | calls | a sub with no caller in view has parameters of no type | released in round 2 |
| S3 | blocking | private and shared | as C6 | released in round 2 |
| S4 | blocking | declarations | `any`, `all`, `shmctl`, `msgctl` and `semctl` write a variable the rules leave alone | released in round 2 |
| S5 | blocking | calls | `//=` and `\|\|=` in a signature; `@_` in a sub with one | released in round 2 |
| S6 | blocking | calls | no rule for the class of an object | released in round 2 |
| S7 | blocking | what an operation wants | correct code reported as a certain error | released in round 2 |
| S8 | residual | reasons | three rules turn on where a value came from, which reasons may not say | carried |
| S9 | residual | conformance | passing the cases does not show that the algorithm was built; "every value is typed" has no measure | carried |
| S10 | residual | the loop | a `return` run in two contexts has two types | carried |
| S11 | residual | calls | a method or sub named at run time | carried |
| S12 | residual | writes to a hash | a word before `=>` need not be a key | carried |
| S13 | residual | several | the promise is stated without its conditions | carried |

The orchestrator ran ten of S's programs, for S1 and S3 to S7, on perl 5.44.0, and the program in C4 on psc.
All gave what the reports say.

## Round 2

Read the design at `1386465` and the paper's section at `21e9f96`. C and S were resumed, and F joined as a
fresh reader. All three reported, and all three recommend **modify**. C released C1 to C5, and S released S1 to
S7. Neither promoted a residual.

| Id | Class | Section | Consequence if it ships | Status after round 2 |
|---|---|---|---|---|
| C12 | blocking | what a sub wants | the search for wants need not end | answered, not yet released |
| C13 | blocking | what a sub wants | a string read as a number is typed as one, and the type leaves the sub | answered, not yet released |
| C14 | residual | earlier decisions | B::SoN stamps a sum Num, which Chalk would hold against the wider result | carried |
| C15 | residual | earlier decisions | "kept" hides work in both projects | said in the design |
| C16 | residual | readings | which kind of error rules a reading out is not said | carried; with F5 |
| S14 | blocking | what a sub wants | as C12, and the answer depends on the order | answered, not yet released |
| S15 | blocking | parameters | as C13; also an object, Inf and NaN are lost, and the step is not monotone | answered, not yet released |
| S16 | blocking | private and shared | writers that the text test misses | answered, not yet released |
| S17 | blocking | what a sub wants | a parameter written through a reference before its use | answered, not yet released |
| S18 | blocking | calls | a package variable of a module may be set from outside | answered, not yet released |
| S19 | blocking | what fits | `5 < "inf"` was a certain error | answered, not yet released |
| S20 | residual | calls that perl makes | `AUTOLOAD` runs for a missing `DESTROY` | carried |
| S21 | residual | declarations | `print` and `say` were not measured, so count as doing everything | carried |
| S22 | residual | classes | a number may name a class | carried |
| S23 | residual | calls | `Foo->import` with no `import` gives an empty list | carried |
| S24 | residual | what a sub wants | a path may end before the use | said in the rule |
| S25 | residual | design, traps | counted before parameters were typed by use | carried |
| F1 | blocking | what a sub wants | the first use overruled the type of the value | answered, not yet released |
| F2 | blocking | what a sub wants | as S14 | answered, not yet released |
| F3 | residual | parameters | what an argument that does not fit becomes | said in the rule |
| F4 | residual | parameters | the example broke the section's own rules | corrected |
| F5 | residual | readings | a reading goes only for an error that another lacks | carried |

C6, C12, C13, S14 to S17, F1 and F2 are all in rules written after round 1. The change from round 2 also
puts back, by perigrin's ruling, that unread code may write what it is passed.

Round 3 reads the design at the commit that adds this section, and the paper's section at `9336022`.
