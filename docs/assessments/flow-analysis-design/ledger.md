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
| C6 | blocking | private and shared | sharing was said to be known from the text, and for a call it is not | released in round 3 |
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
| C12 | blocking | what a sub wants | the search for wants need not end | released in round 3 |
| C13 | blocking | what a sub wants | a string read as a number is typed as one, and the type leaves the sub | held in round 3 (a value passed on to another sub); answered again, not yet released |
| C14 | residual | earlier decisions | B::SoN stamps a sum Num, which Chalk would hold against the wider result | carried |
| C15 | residual | earlier decisions | "kept" hides work in both projects | said in the design |
| C16 | residual | readings | which kind of error rules a reading out is not said | carried; with F5 |
| S14 | blocking | what a sub wants | as C12, and the answer depends on the order | released in round 3 |
| S15 | blocking | parameters | as C13; also an object, Inf and NaN are lost, and the step is not monotone | released in round 3 |
| S16 | blocking | private and shared | writers that the text test misses | released in round 3 |
| S17 | blocking | what a sub wants | a parameter written through a reference before its use | released in round 3 |
| S18 | blocking | calls | a package variable of a module may be set from outside | released in round 3 |
| S19 | blocking | what fits | `5 < "inf"` was a certain error | released in round 3 |
| S20 | residual | calls that perl makes | `AUTOLOAD` runs for a missing `DESTROY` | carried |
| S21 | residual | declarations | `print` and `say` were not measured, so count as doing everything | carried |
| S22 | residual | classes | a number may name a class | carried |
| S23 | residual | calls | `Foo->import` with no `import` gives an empty list | carried |
| S24 | residual | what a sub wants | a path may end before the use | dropped by its raiser in round 3 |
| S25 | residual | design, traps | counted before parameters were typed by use | carried |
| F1 | blocking | what a sub wants | the first use overruled the type of the value | held in round 3 (a value passed on to another sub); answered again, not yet released |
| F2 | blocking | what a sub wants | as S14 | released in round 3 |
| F3 | residual | parameters | what an argument that does not fit becomes | dropped by its raiser in round 3 |
| F4 | residual | parameters | the example broke the section's own rules | dropped by its raiser in round 3 |
| F5 | residual | readings | a reading goes only for an error that another lacks | carried |

C6, C12, C13, S14 to S17, F1 and F2 are all in rules written after round 1. The change from round 2 also
puts back, by perigrin's ruling, that unread code may write what it is passed.

## Round 3

Read the design at `f249f37` and the paper's section at `9336022`. C, S and F were resumed, and G joined as a
fresh reader. All four reported, and all four recommend **modify**. Nobody promoted a residual.

| Id | Class | Section | Consequence if it ships | Status after round 3 |
|---|---|---|---|---|
| C17 | blocking | what a parameter has | unary minus, a number that is also text, and a key of a tied hash show more than what is read | answered, not yet released |
| C18 | residual | calls | `\&f = \&g`, and `sub f { &g }` | carried |
| C19 | residual | private and shared | a variable that a method is called on is always shared | carried; with S30 and F8 |
| S26 | blocking | what a parameter has | a value passed on to another sub, as C13 | answered, not yet released |
| S27 | blocking | what a parameter has | unary minus | answered, not yet released |
| S28 | blocking | callers out of sight | what a module gives out by reference may be written | answered, not yet released |
| S29 | blocking | what fits | false in a string, and undef where perl makes a container, were certain errors | answered, not yet released |
| S30 | residual | private and shared | as C19; S suggests asking the name test of methods too when no code is out of sight | carried |
| S31 | residual | calls | a function for which the text shows no sub | carried |
| S32 | residual | what a parameter has | an Int where a Str is read | said in the rule |
| F6 | blocking | what a parameter has | unary minus | answered, not yet released |
| F7 | blocking | the licence to convert | it allowed `3.0` to become `3` | answered, not yet released |
| F8 | residual | private and shared | as C19 | carried |
| F9 | residual | callers out of sight | a test for undef in a sub that wants none | carried |
| G1 | blocking | what a parameter has | a value passed on, and unary minus | answered, not yet released |
| G2 | blocking | the licence to convert | as F7 | answered, not yet released |
| G3 | residual | classes | a Str that is only read should keep its class names | carried |
| G4 | residual | readings | as F5 | carried |
| G5 | residual | the loop | whether an operation that is not reached writes | carried |
| G6 | residual | the loop | the sketch leaves out writes and new readers | carried |

This is the third round with blocking findings. They no longer spread: C13, C17, S26, S27, F1, F6, F7, G1 and G2
are all about one paragraph, on when a parameter counts as what it is read as. It listed what is unsafe. It now
lists what is safe, as all four asked. Outside it only S28 and S29 are left.

Round 4 reads the design at the commit that adds this section, and the paper's section at `edcd4b0`.
