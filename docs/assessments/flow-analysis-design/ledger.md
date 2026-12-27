# Ledger: assessment of the flow analysis design

Subject: `docs/plans/2026-12-26-flow-analysis-design.md`, and the section of the formal types paper that it
adopts. The session that wrote both also keeps this ledger and does not sit. Only a finding's raiser may
release it.

Round 1 read the design at `17ee8a4`. Participants: C (codebase and architecture) and S (the algorithm, the
spec, direction), both of whom reported. Both recommend **modify**. Both hold that the direction is right.

| Id | Class | Section | Consequence if it ships | Status after round 1 |
|---|---|---|---|---|
| C1 | blocking | the loop | Chalk's spec narrows from the frontend's stamps, and `Unknown` absorbs a join; the algorithm widens from None | answered in the design, not yet released |
| C2 | blocking | parameters | both projects type a parameter by how its body uses it; the algorithm, by its arguments | answered by perigrin's ruling of 2026-12-27, not yet released |
| C3 | blocking | the loop | pvm drops a reading on a type error, and no rule said when | answered, not yet released |
| C4 | blocking | approaches | the design said pvm repeats loops; it walks a body once | answered (pvm #912), not yet released |
| C5 | blocking | proposed | the design said both projects read `CORE.tpm` now | answered, not yet released |
| C6 | blocking | private and shared | sharing was said to be known from the text, and for a call it is not | answered: told from the text and declarations, by perigrin's ruling of 2026-12-27; not yet released |
| C7 | residual | SSA form | the two kinds are not already in a graph as the section says | carried |
| C8 | residual | types | neither lattice holds all the types | carried |
| C9 | residual | conformance | a graph has no node for some marked lines; B::SoN refuses 18 of 168 programs | carried |
| C10 | residual | proposed | #906 lists three facts of those needed | carried |
| C11 | residual | calls | what counts as the program when one library file is checked | carried; see S2 |
| S1 | blocking | calls | `AUTOLOAD` may run where the rules said it cannot | answered, not yet released |
| S2 | blocking | calls | a sub with no caller in view has parameters of no type | answered with C2, not yet released |
| S3 | blocking | private and shared | as C6 | answered: told from the text and declarations, by perigrin's ruling of 2026-12-27; not yet released |
| S4 | blocking | declarations | `any`, `all`, `shmctl`, `msgctl` and `semctl` write a variable the rules leave alone | answered, not yet released |
| S5 | blocking | calls | `//=` and `\|\|=` in a signature; `@_` in a sub with one | answered, not yet released |
| S6 | blocking | calls | no rule for the class of an object | answered, not yet released |
| S7 | blocking | what an operation wants | correct code reported as a certain error | answered, not yet released |
| S8 | residual | reasons | three rules turn on where a value came from, which reasons may not say | carried |
| S9 | residual | conformance | passing the cases does not show that the algorithm was built; "every value is typed" has no measure | carried |
| S10 | residual | the loop | a `return` run in two contexts has two types | carried |
| S11 | residual | calls | a method or sub named at run time | carried |
| S12 | residual | writes to a hash | a word before `=>` need not be a key | carried |
| S13 | residual | several | the promise is stated without its conditions | carried |

The orchestrator ran ten of S's programs, for S1 and S3 to S7, on perl 5.44.0, and the program in C4 on psc.
All gave what the reports say.

Round 2 reads the design at the commit that adds this line, and the paper's section at `21e9f96`.
