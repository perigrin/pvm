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
| C13 | blocking | what a sub wants | a string read as a number is typed as one, and the type leaves the sub | released in round 4 |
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
| F1 | blocking | what a sub wants | the first use overruled the type of the value | released in round 4 |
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
| C17 | blocking | what a parameter has | unary minus, a number that is also text, and a key of a tied hash show more than what is read | released in round 4 |
| C18 | residual | calls | `\&f = \&g`, and `sub f { &g }` | carried |
| C19 | residual | private and shared | a variable that a method is called on is always shared | released in round 5 |
| S26 | blocking | what a parameter has | a value passed on to another sub, as C13 | released in round 4 |
| S27 | blocking | what a parameter has | unary minus | released in round 4 |
| S28 | blocking | callers out of sight | what a module gives out by reference may be written | released in round 4 |
| S29 | blocking | what fits | false in a string, and undef where perl makes a container, were certain errors | released in round 4 |
| S30 | residual | private and shared | as C19; S suggests asking the name test of methods too when no code is out of sight | released in round 5 |
| S31 | residual | calls | a function for which the text shows no sub | carried |
| S32 | residual | what a parameter has | an Int where a Str is read | dropped by S in round 4 |
| F6 | blocking | what a parameter has | unary minus | released in round 4 |
| F7 | blocking | the licence to convert | it allowed `3.0` to become `3` | released in round 4 |
| F8 | residual | private and shared | as C19 | released in round 5 |
| F9 | residual | callers out of sight | a test for undef in a sub that wants none | carried |
| G1 | blocking | what a parameter has | a value passed on, and unary minus | released in round 4 |
| G2 | blocking | the licence to convert | as F7 | released in round 4 |
| G3 | residual | classes | a Str that is only read should keep its class names | dropped by G in round 4 |
| G4 | residual | readings | as F5 | carried |
| G5 | residual | the loop | whether an operation that is not reached writes | carried |
| G6 | residual | the loop | the sketch leaves out writes and new readers | carried |

This is the third round with blocking findings. They no longer spread: C13, C17, S26, S27, F1, F6, F7, G1 and G2
are all about one paragraph, on when a parameter counts as what it is read as. It listed what is unsafe. It now
lists what is safe, as all four asked. Outside it only S28 and S29 are left.

## Round 4

Read the design at `20df2ab` and the paper's section at `edcd4b0`. C, S, F and G were resumed, and H joined as a
fresh reader. All five reported. F recommends **accept**; C, S, G and H recommend **modify**, each for a sentence
or two. Everything held from earlier rounds was released, and nobody promoted a residual.

| Id | Class | Section | Consequence if it ships | Status after round 4 |
|---|---|---|---|---|
| C20 | blocking | what a parameter has | a default in a called sub never sees the undef that was passed on | released in round 5 |
| C21 | residual | what a parameter has | code in a pattern, and an operator made from another | met, said its raiser in round 5 |
| S33 | blocking | what a parameter has | an overload reached by another operator, or by `nomethod`, gets the value | released in round 5 |
| S34 | blocking | what fits | `"1.50" * 2` and `-text => 1` were certain errors | released in round 5 |
| S35 | residual | what a sub wants | a path that cannot be taken makes a sub want nothing | carried |
| F10 | residual | what a parameter has | a parameter that nothing reads counts as only read | carried |
| G7 | blocking | what a parameter has | as C20 | released in round 5 |
| G8 | residual | what a parameter has | code in a pattern | met, said its raiser in round 5 |
| H1 | blocking | private and shared | `substr`, `vec` and `weaken` were missing from the facts that decide privacy | released in round 5 |
| H2 | residual | declarations | `print` and its kin were not measured; as S21 | carried |
| H3 | residual | readings | as F5 | carried |
| H4 | residual | calls | `my %opt = @_;` is not among the ways to copy arguments | answered with S37, which needs it |
| H5 | residual | writes | `pos` writes no value | carried |

For H1, the orchestrator compared the whole of the measured table with the facts in the paper: `substr` and `vec`
were the only two missing.

This is the fourth round with blocking findings, and each of them now takes a sentence or two. Round 5 is owed.

Between rounds 4 and 5 perigrin ruled on C19, S30 and F8: a variable is narrowed as part of the flow, also when a
method is called on it. That adds a rule to the subject, which round 5 reads for the first time.

## Round 5

Read the design at `ea2d9a5` and the paper's section at `d6641ad`. C, S, F, G and H were resumed, and I joined as a
fresh reader. All six reported, and all six recommend **modify**. Everything held was released, and nobody promoted
a residual. S, C, H and G worked out that the new rule still ends with one answer; C finds that it can be built in both projects.

| Id | Class | Section | Consequence if it ships | Status after round 5 |
|---|---|---|---|---|
| C22 | blocking | graphs | a variable that a call kept is no chain of values, and Chalk's section 5 says otherwise | released in round 6 |
| C23 | residual | what a call does | as G9 | answered with G9 |
| C24 | residual | design | pvm closes a variable again at an assignment | carried |
| S36 | blocking | what a call does | the Scalar did not lead where the variable led | released in round 6 |
| S37 | blocking | classes | an inherited constructor gave every object every class | released in round 6 |
| S38 | blocking | tests | a file handle passes `can` | released in round 6 |
| S39 | residual | calls | an accessor with `$_[0]{name}` | answered with F13 |
| S40 | residual | what a call does | a `goto` back over a `my` | answered with the rule it concerns |
| S41 | residual | what a sub wants | which mentions let others write | carried |
| F11 | blocking | tests | as S38 | released in round 6 |
| F12 | blocking | tests | a guard by `isa`, by `ref`, or on an element was ignored | released in round 6 |
| F13 | blocking | errors | an object of any class was reported at most methods | released in round 6 |
| F14 | residual | calls | methods under a name made at run time | answered: a false error by the letter |
| G9 | blocking | what a call does | a declared sub may also lend or keep what it is given | released in round 6 |
| G10 | residual | calls | as S39 and H4 | answered with F13 and S37 |
| G11 | residual | private and shared | a sentence left behind, and `($x) x 2` | the first answered, the second carried |
| H6 | blocking | what a call does | as G9 | released in round 6 |
| H7 | blocking | tests | as S38 | released in round 6 |
| H8 | residual | what a call does | reading through a kept reference | answered with S36 |
| I1 | blocking | what a call does | as G9 | released in round 6 |
| I2 | residual | declarations | True has no row | carried |
| I3 | residual | builtins | `print` to a tied handle | carried |
| I4 | residual | what a call does | as S40 | answered with S40 |
| I5 | residual | graphs | as C22 | answered with C22 |
| I6 | residual | design | as C22 | answered with C22 |

This is the fifth round with blocking findings. All of them are in the rule that the ruling between the rounds added,
or in the errors on missing methods that came with it. Nothing older was found wrong.

## Round 6

Read the design at `b5a317a` and the paper's section at `72e3e13`. C, S, F, G, H and I were resumed, and J joined as
a fresh reader. All seven reported. C recommends **accept**; the others recommend **modify**. Everything held was
released, and nobody promoted a residual.

| Id | Class | Section | Consequence if it ships | Status after round 6 |
|---|---|---|---|---|
| C25 | residual | classes | as S42 | answered with S42 |
| C26 | residual | classes | as I9 | answered with I9 |
| C27 | residual | design | a set of classes on a value is work that no issue names | carried to refinement |
| S42 | blocking | classes | one `bless` can bless one object twice | answered, not yet released |
| S43 | blocking | tests | `ref` and `isa` also know names that are no class | answered, not yet released |
| S44 | blocking | calls | a sub that follows its first argument can be called as a function | answered, not yet released |
| F15 | blocking | tests | as S43 | answered, not yet released |
| F16 | blocking | tests | where a class test fails, the class stayed | answered, not yet released |
| F17 | residual | calls | `shift->{name}` loses the object's class | carried |
| G12 | blocking | calls | an accessor that counts `@_` failed its own case | answered, not yet released |
| G13 | blocking | calls | as S44 | answered, not yet released |
| G14 | residual | calls | a `""` overload may write through `my %h = @_;` | answered: too narrow a type, in text of round 5 |
| G15 | residual | classes | a default class | answered with S42 |
| H9 | blocking | tests | as S43 | answered, not yet released |
| H10 | blocking | calls | as S44 | answered, not yet released |
| H11 | blocking | classes | a constructor may return an object it was given | answered, not yet released |
| I7 | blocking | tests | as S43 | answered, not yet released |
| I8 | blocking | graphs | a call that is not handed the variable ended a test's proof | answered, not yet released |
| I9 | blocking | classes | the class may be written by a call | answered, not yet released |
| I10 | residual | classes | as G15 | answered with S42 |
| I11 | residual | calls | as S44 | answered with S44 |
| J1 | blocking | calls | cases needed two rules for which method runs | answered, not yet released |
| J2 | blocking | calls | an operator on a reference depended on the order of the work | answered, not yet released |
| J3 | blocking | graphs | as I8, for a call that is handed the variable | answered, not yet released |
| J4 | residual | builtins | a tied handle, as I3 | carried |
| J5 | residual | readings | as F5 | carried |
| J6 | residual | declarations | a handle keeps its Undef after `open ... or die` | carried |

This is the sixth round with blocking findings. All but J1 and J2 are in text that round 5 added. J2 is older, and
is the first finding against the one answer since round 2.

The subject changed between rounds 6 and 7 for another reason than a finding. perigrin ruled
on 2026-12-27 that everything is in SSA/SSI form, so the two kinds of variable, on whose
border most findings of rounds 5 and 6 lay, are now one. The rows marked "answered" above
were answered in the text before that, and round 7 judges them against the new one.

Round 7 read the design at `8b8410b`, and the paper's section at `dfe9935`.

## Round 7

Participants: C, S, F, G, H, I, J and a fresh reader, K. All recommend **modify**. Every blocking finding held
from round 6 (S42 to S44, F15, F16, G12, G13, H9 to H11, I7 to I9, J1 to J3) is **released**. All eight keep the one rule on
versions and find gaps in its lists. Seven looked for an answer that depends on the order of the work. J found one (J7),
and I another (I15).

| Id | Class | Section | What | Status |
|---|---|---|---|---|
| S45, C28, F19, G17, H13, J8 | blocking | operands | perl picks an operand's place before the operator runs; the text read it by its path | answered, not yet released |
| S46, G16, I14, J9, K5 (b) | blocking | giving out | the condition on overloads was on one bullet of the list | answered, not yet released |
| K5 (a), (c) | blocking | giving out | an assignment hands its variable on; tied handles are given the variable | answered, not yet released |
| C29, G18, I13, K6 | blocking | paths | a key can change though its variable is not written | answered, not yet released |
| C30 | blocking | paths | a graph cannot tell a copy from what it copied, so types differed | answered, not yet released |
| F19, K3 | blocking | paths | an index from the end names another element after `push` | answered, not yet released |
| H12, I12, K4 | blocking | versions | `state` was lost in the rewrite | answered, not yet released |
| K1 | blocking | versions | `my $x;` does not undo what a `BEGIN` wrote | answered, not yet released |
| F18, K2 | blocking | aliases | the end of an alias, and an alias read from another sub, had no rule | answered, not yet released |
| F20, H14, J10, S20 (promoted by S, H and J) | blocking | writes at any time | `__DIE__`, and `AUTOLOAD` in place of `DESTROY` | answered, not yet released |
| J10, S11, C18 (promoted by J) | blocking | calls | a method named at run time, `\&f = \&g`, and a call with no known sub | answered, not yet released |
| J7 | blocking | ties | a `tie` replaced the type of reads made before it | answered, not yet released |
| S47 | blocking | overloads | perl drops the result of a `++` overload | answered, not yet released |
| S48 | blocking | calls | a default may run a sub between two shifts | answered, not yet released |
| S49 | blocking | classes | `UNIVERSAL` is above every class | answered, not yet released |
| I15 | blocking | classes | the default class was left out where the argument may be undef | answered, not yet released |
| I3, J4 (promoted by H) | blocking | ties | tied handles | answered with K5 |
| S50, H15, J11 | residual | paths | as C29 | answered with it |
| S51, C31 | residual | writes at any time | string `eval`; `__DIE__` | answered with F20 |
| C32, I16 | residual | versions | more ways to move elements | answered with F19 |
| G20 | residual | aliases | as F18 | answered with it |
| K7 | residual | declarations | `formline` writes its operand; `given-back-check.pl` does not measure that | answered in the text; the measurement is carried |
| K8 | residual | globs | a scalar written to a glob leaves a glob | carried |
| C33 | residual | design | what each project has to build is not listed | carried to planning |
| G19 | residual | arrays | whether the Undef of a hole reaches a variable that `@_` stands for | carried |
| G21 | residual | design | the trap counts are older than the rewrite, as S25 | carried |
| S31 | residual | calls | a name with no sub in the text | answered with J10 |

This is the seventh round with blocking findings. They come to about sixteen distinct faults, all but S47, S49, S48 and I15
in text that the rewrite added or made to carry more. Each was run again on perl 5.44.0 by the drafter.

Round 8, the last within the bound, reads the design at the commit that adds this section, and the paper's section at `8850d06`.

perigrin stopped round 8 on 2026-12-27 before anyone reported, and then ruled on what decides the types where Perl and
perl differ. The subject has changed for that ruling, so round 8, if it is run, reads a later revision than the one above.

## Round 8

Round 8 was started again at perigrin's word, on the design at `0122c4e` and the paper's section at `0694c56`. The eight earlier
participants could not be resumed after the stop, so their open findings are **raiser absent**. Three new
participants, M, N and O, derived each of them again from its evidence, and L read without the earlier findings. All four recommend **modify**.

**No finding of round 7 was reproduced** at `0694c56`, each for the programs its raiser gave. That is not a release by the raiser.

| Id | Class | Section | What | Status |
|---|---|---|---|---|
| M1, N2 | blocking | calls | "a call with no known sub cannot be read" is asked of the whole call, so a wider input can give a narrower type, and the answer depends on the order of the work | held |
| N1, O1 | blocking | paths | two copies of `$1` count as one key | held |
| M3, N3, O2, O3 | blocking | a variable changed twice | the old value is lost where no write ran; two marks in the suite disagree with the rule; "statement" takes in a `for (;;)` | held |
| L1 | blocking | order of work | perl runs the right side of `=` first, against perlop's general rule; the text does not say so | held |
| L2 | blocking | references | what a reference from a declared module leads to has no type but Undef; a CodeRef from `can` leads nowhere | held |
| O4 | blocking | constants | whether `60*60*24` is folded is said in two ways | held |
| O5 | blocking | paths | whether `$h{$k}` keeps its type after a test of `$k` is not settled | held |
| O6 | blocking | Perl and perl | four rows say "perl" where the documentation speaks, and no ruling covers perl doing something else than is documented | held |
| M2 | blocking | calls | a call among the values before `@_` may write an argument | held |
| M4 | blocking | classes | every class also has `import` and `unimport` | held |
| L3 | blocking | paths | an overloaded dereference may give another container each time | held |
| M5 to M7, L4 to L6, N4, N5, O7, O8 | residual | several | in the reports | carried |

No residual was promoted. M and N looked for a rule that a wider input makes narrower, and found only M1. The drafter ran the programs of
N1, L1, L2, O3, M4, L3 and M2 again, with the results reported.

The bound of eight rounds is reached **without convergence**. Every round had blocking findings. Whether to stop or to go on is
perigrin's decision.

## After round 8

The drafter proposed not to run a ninth round of reading, and instead to fix the faults, to write a throwaway program that applies the
rules to the test cases, and to have one short review of what that turns up. perigrin: "Yeah" (2026-12-27).

Every blocking row of round 8 but O6 was given an answer in the paper's section and a test case; the review below found those to O1 and M2 incomplete. O6 needs a ruling: what decides the types where
perl does something else than is documented. M5, N4, L4, L5 and a part of N5 are answered too. None of these is released yet.

**The program** walks source, with pvm's parser, and works out the types of all 276 cases of the suite, 17 of them new. It was run in seven
different orders of work. It agrees with every mark, and every order gives the same types. Getting there took:

| What disagreed | What it was |
|---|---|
| 11 marks | wrong marks, two of them known from round 8. Ten were too narrow or named types that the rules do not give. One was too wide |
| a loop counter had `Num`, `Inf` and `NaN` | a rule that was too coarse, and that no round had found: anything added to infinity counted as any number. An addition now gives `NaN` only from two infinities, and a counter is `Int` or `Inf` |
| paths after a call | the text did not say that a call that cannot write a variable leaves it the same version, so a graph could have lost a path that source keeps |
| `\&$name`, and a signature in a sub that uses `@_` | said too little to be coded |
| all others | faults of the program |

What this does not show: the program was written by the author of the rules, so a misreading may be in both. It does not check the errors
that the suite marks, only types. It knows only the Perl that the cases use: no `sort` block, `for (;;)` or `try`. The suite itself is held
to perl 5.44.0 and passes.

### The short review

M, N and O read the paper's section at `d43b139`, and were told that the author of the rules had also written the program. All three
recommend **modify**.

**Released by their raisers:** M1, M3, M4, M5; N1, N2, N3, N4; O2, O3, O4, O5, O7. **Held at `d43b139`:** M2 and O1, blocking; M6, M7, N5, O8,
residual. O6 waits for perigrin.

| Id | Class | Section | What | Status |
|---|---|---|---|---|
| R1 | blocking | calls | a method that the text does not show was taken to die, so an accessor that a module makes was an error, and all after it unreachable | answered, not yet released |
| M2 | blocking | calls | a value before `@_`, or a default, may also write a variable without running a sub | answered, not yet released |
| O1 | blocking | paths | two copies of a named capture count as one key | answered, not yet released |
| O9 | blocking | constants | a constant sub was a call and not its constant | answered, not yet released |
| N6 | blocking | paths | a test of `$@->{code}` outlived the next `eval` | answered, not yet released |
| N7 | blocking | numbers | `+=` was left out of the new rule on infinity | answered, not yet released |
| N8, R3 | blocking for N, residual for M | constants | `!1` had no type among those that the row on literals allows | answered, not yet released |
| N5, N9, O10, O12, O13, R2, R4 | residual | several | loops with several variables, a `state` passed by, callable objects, where versions start, two orders of work, two outdated claims | answered, not yet released |
| M6, M7, O8, O11 | residual | several | in the reports | carried |

R1 comes from a change that M had proposed for M1. In N6, N7 and N8 the program gave the right type where the text did not, so the agreement of the
program with the marks is no proof that the text is enough. N derived the marks of the 11 changed and 17 new cases from the text. The
new values were hidden, but N knew the old values of the changed ones. N differed only by N7, and found that the text allows two readings in two more:
`$p` in "an assignment gives the variable and not its value", and "a function named at run time or a default".

The answers are in the paper with 11 more cases. perl 5.44.0 and the program agree with all 287, in seven orders of work. **Nobody but the author has read
these last answers.** Every review so far has found blocking faults, in ever smaller numbers of rules but not in the approach.

**O6** asked which decides where perl does something else than is documented. Of its two examples neither is such a case. perigrin: "I'm not sure
the problem here because BEGIN executes during compile so $x ends up initialized before the say runs" (2026-12-27). perlsub says that the
variable is created undefined, and not that `my $x;` clears what a `BEGIN` wrote. For `=`, perigrin: "Perl also documents
it evaluates the RHS before an assignment" (2026-12-27). perlfunc does, under `goto`: the first operand of `=` is its right-hand one. So perl does
what is documented in both, and the types stay as they are. The question can be asked again if a real case turns up. O released O6 on reading this.

## Reviews by the two projects

perigrin asked the pvm session and the B::SoN session, which has Chalk too, whether each could implement the spec from its text alone. These come after
the assessment and are no round of it.

### pvm

Read paper `3bfeae4` and design `a9b11a4`. Recommends **modify**: it can be built in pvm, but not from the text alone. The author ran the programs for W1 to W6
on perl 5.44.0, and all of them do what the review says. "Answered" means that the text is changed, in paper
`8669867`, and has a program in the paper's tests where a program can show it. The reviewer has not read the answer, so nothing is released.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| W1 | blocking | order of `=` | list, array and hash assignment also work out the right side first; only `+=`, `//=` and their kin pick the place first | answered |
| W2 | blocking | what may die | a write through a name that may stand for something read-only, or to an element of a locked hash, may die | answered; the case is for an argument, not for a locked hash |
| W3 | blocking | `class` | `ADJUST` and field initialisers run at `new`. The author found the order on perl to be all fields, from the top class down, and then every `ADJUST` | answered |
| W4 | blocking | methods | the order in which classes are searched is not said, nor `use mro 'c3'`, `next::method` and `$o->K::m` | answered; the author measured the order on perl |
| W5 | blocking | `use` | `import` and `unimport` are called with the list | answered; the case is for `import` only |
| W6 | residual | subs | `sub m;` with an `AUTOLOAD`; a `my sub` is no method; an empty body or arm; a declaration is not the last statement | answered |
| G1 | blocking | reasons | which possible errors are worth a report is not said for three reasons, nor for input | answered: only "written" is worth a report, and input if it is asked for |
| G2 | blocking | errors | "error" covers what perl accepts. Proposed by both: the spec classifies, and a checker picks the severity | answered as proposed |
| G3 | blocking | readings | what is taken from the text, when there are several readings; which facts may rule one out before types; pvm's bound of 64 | answered: readings are analyzed side by side, and an implementation may refuse a program by name; no case, as each program there has one reading |
| G4 | blocking | tests | `blessed` proves nothing, by the text; nor can a declaration say what a true result proves | answered |
| G5 | residual | constants | which operators have to be folded is not named | answered: all that perl marks as foldable, or the declared type and a list of which |
| C-a | residual | arrays | the spec forgets positions, against a ruling | answered, by the ruling in the design |
| C-b | residual | conformance | the cases are in a private repository, so pvm's CI cannot run them | for perigrin |
| C-c | residual | pvm | places and versions replace pvm's symbol table, and do not extend it | for pvm's plan |

It corrects three rows of the minute about pvm: which places a sub may write is partial, as a `my` that a named sub or a closure writes loses its type; types also lack what a
blessed reference is made of; and constant keys are followed through a variable that holds the reference. It did not read most of the cases.

It lists what `CORE.tpm` needs beyond #906, #907 and #911, in short: whether a write always happens, and of which type; blocks run for each operand; results that are a part
of an operand; where a kept value goes; use of a handle; folding; the `defined` that `while` adds; what a true result proves; types of the members of list results; results
for builtins that declare none; lines for `s///`, `tr///` and the dereferences; perl's own variables; the rules for Int, Inf and NaN; and the methods of file handles and of `UNIVERSAL`.

### Chalk and B::SoN

Read paper `3bfeae4` and design `94d30b6`. Recommends **modify**: yes to the approach, but not from the text alone. It reads perl's compiled program and not the source. The author ran its programs on
perl 5.44.0. All do what the review says but one: under `use integer`, `++` of 2.5 gives 3.5 and not 3, as the pragma leaves `++` alone. The spec follows perl there.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| B1 | blocking | numbers | `use integer` makes an Int of infinity, where the text gave Inf | answered |
| B2 | blocking | hash keys | a compiled program does not show how a constant key was written, so the two would differ | answered: every constant key is a place |
| B3 | blocking | "the text" | not defined for a reader of the compiled program, which has lost dead code | answered: such code is no part of the program |
| B4 | blocking | unread code | a program of which all is read could not be described | answered |
| B5 | blocking | context | no type for a call made for its effect, nor one result for each context | answered, by a ruling that the review reports; see the design |
| B6 | blocking | proofs | a method call that came back proves its receiver, against "every other test proves nothing" | answered, for calls and dereferences too |
| B7 | blocking | versions | a graph that has one node for a value cannot hold a type on each side of a test | answered in the text; how B::SoN stores it is for B::SoN |
| R1 | residual | references | how a finished reference is written, as `ArrayRef[Int]` | answered; no case |
| R2 | residual | literals | whether `"007"` or `"1e3"` is a number | answered: no |
| R3 | residual | calls | `__SUB__` | answered |
| R4 | residual | `pos` | a write to it leaves the string alone | answered |
| R5 | residual | `while` | `readline` is `<>` | answered |

By its own count, 252 of the 287 programs there were then can be turned into a graph today, 34 are refused by name and one crashes the compiler. It compared no types. The analysis is to be built in B::SoN, and
Chalk is to read finished types.

### Chalk and B::SoN, second look

Read paper `8669867`. Recommends **modify**, and would accept with N1 to N3 put right. It releases B1 to B7 and R1 to R5, B1 with its own remark on `++` withdrawn. The author ran its
programs on perl 5.44.0, and all of them do what it says. The answers are in paper `fe68fff`, each with a program; the reviewer has not read them.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| N1 | blocking | elements | two constant indexes of `@_`, or two refaliased elements, may be one variable, and an index is a whole number; the correction for C-a gave too narrow a type there | answered; the author found the same for refaliased elements of a hash |
| N2 | blocking | proofs | `$x->$m` with a CodeRef in `$m` takes any invocant and proves nothing; `defined &$x` is no call | answered |
| N3 | blocking | constants | a constant may get its value while the program is compiled, which a reader of source cannot know | answered as proposed: it is an input |
| N4 | residual | `next::method` | is there only if `mro` is loaded, which its case did not do | answered. The author ran every case without the test program, and no other depends on it |

### pvm, second look

Read paper `8669867`, before the corrections for the second look above. Recommends **modify**: small edits, and none to the approach. It releases W1, W3, G2, G4, G5 and C-a, W6 but for P4,
and most of G1. Its 25 programs pass on perl 5.44.0, and so do the claims it ran elsewhere. Its own numbers are N1 to N12; they are P1 to P12 here. The answers are in paper `3c566e7`; the reviewer has not read them.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| P1 | blocking | elements | the same as N1 above | answered there |
| P2 | blocking | all code is read | functions that perl itself defines, handles by their bareword, a Scalar that is a handle, and `->&m` had no rule, and so gave None | answered |
| P3 | blocking | constants | a dropped arm leaves its statement behind, which gives the value of the test | answered |
| P4 | blocking | methods | `sub m;` ends the search, and does not pass it on to the class above | answered; the correction for W6 was wrong |
| P5 | blocking | methods | `SUPER::m` follows the order of the package it is written in | answered; the author found the same for `$o->K::m` |
| P6 | residual | proofs | `defined &$x`, `exists &$x` and `\&$x` come back on undef | answered |
| P7 | blocking | what may die | filling a hash, and writing a variable of perl's own | answered |
| P8 | blocking | methods | the same as N2 above | answered there |
| P9 | residual | `use` | `use M 1.0` calls `VERSION` | answered |
| P10 | residual | arrays | `shift @y` and `my ($p, $q) = @y` lose the positions, which reports ordinary code | answered in paper `9c3cdf8`, by the ruling in the design |
| P11 | residual | constants | the same as N3 above | answered there |
| P12 | residual | Void | the paper gives it one value, the empty list | answered |
| G1 | residual | reasons | none for a Str that the program makes | answered: "computed", which is not worth saying |
| G3 | blocking | readings | which finished types rule a reading out, and what a piece is; and refusing a program past a bound is too hard for an editor | answered as proposed. No case: a file of perl programs cannot hold two readings |

Last statements that are empty, as `{ ; }`, are in the text too.

### What the author did with both

30 programs joined the paper's tests, which are now 317. All pass on perl 5.44.0. The throwaway program that applies the rules has the new ones as well: it gives the expected type at every
mark, in six orders of work. No earlier expectation had to change. The second looks added seven programs and then 16, so there are 340. The ruling on P10 added 12, so there are 352, and the rule program was also compared with
perl on random programs that fill, read, shift and write arrays. It found one fault in the new rule, which is put right: an element that is picked before the array moves is still the same one. Neither project has read the answers to its second look.

## The full reads

perigrin asked that both projects read the whole design again: "No, let's show them the whole plan/design again" (2026-12-27). Both read design `332516c` and paper `9c3cdf8`, and both recommend
**modify**: the approach holds, and what is missing is rows and sentences. Every program in both reports does on perl 5.44.0 what its report says. The answers are in paper `1c4cac9`. Neither reviewer has read them.

### pvm, full read

It releases P1 to P12, W2, W4 to W6, G1 and G3. F1 to F4 are blocking.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| F1 | blocking | calls | no rule calls the sub that `sort` is given, so its body has no types and its writes are lost | answered |
| F2 | blocking | elements | a use such as `for ($a[1])`, `\$a[2]` or `$h{n} =~ s///` makes an element, and no rule said so | answered: one table of the uses that make an element |
| F3 | blocking | arrays | `state @a` had no rule for its list | answered: not known |
| F4 | blocking | arrays | an element was recorded as a path and as a position, and the two could disagree | answered: while the list is known, the positions are the only record |
| F5 | residual | arrays | `[1, undef]` kept no positions | answered, by the ruling in the design |
| F6 | residual | arrays | cases that had to be guessed: `shift` of a rest, a list that is not known, `my ($x, @a);`, the lists that builtins give | answered |
| F7 | residual | calls | other subs that perl calls, as those in `@INC` | answered by one general sentence |

### Chalk with B::SoN, full read

It worked out 62 cases by hand and found no wrong mark. B1 to B8 are its numbers 1 to 8, which are blocking.

| Id | Class | Subject | Finding | Status |
|---|---|---|---|---|
| B1 | blocking | arrays | `push` had no row in the table of paths | answered as F4 |
| B2 | blocking | arrays | `state @a`, and the list of an array that a sub only captures | answered: not known |
| B3 | blocking | hashes | a name before `=>` is no key if a value before it may be missing. S12, raised | answered |
| B4 | blocking | calls | the named parameters of 5.44 | answered |
| B5 | blocking | Undef | `$$x` makes a scalar in more uses than the text said | answered |
| B6 | blocking | arrays | two rows for one write, and whether "not known" lasts | answered: the first row that fits, and it lasts until a new list is put there |
| B7 | blocking | declarations | no type for the lists that builtins give | answered: a table |
| B8 | blocking | calls | the subs of `sort`, and `$a` in `reduce` | answered |
| 9 | residual | literals | `'Inf'` is text, and `++` makes `Ing` of it | answered |
| 10 | residual | elements | the elements of `@_` by a third name. The rest of N1 | answered |
| 11 | residual | arrays | a `foreach` over an array that grows | answered |
| 12 | residual | arrays | the end of a `local $a[4]` | answered |
| 13 | residual | lists | a slice of an empty list is empty | answered |
| 14 | residual | places | whether an element of a `my` array counts as a `my` variable | answered: no |
| 15 | residual | arrays | the same as F4 | answered there |
| 16 | residual | arrays | the same as F5 | answered there |
| 17 | residual | `wantarray` | whether it has a type to each context | answered: it has in a `return`. The author found that neither the rules nor the rule program gave it a type at all |
| 18 | residual | limits | a `map` that makes pairs | in the limits |
| 19 | residual | writing types | a type that contains itself | answered: brackets go one level deep |
| 20 | residual | writing types | two ways to write one list | answered |
| 21 | residual | reasons | keeping them costs more than the types do | answered: they may be worked out afterwards |
| 22 | residual | cases | the marks do not name a class | not done. A class shows in what a method call on the object gives, and a program that loses it gets those marks wrong |
| 23 | residual | the design | it said five facts, and the spec six | put right |

It would move the side-by-side readings, `next::method` and private methods to an appendix. They have not been moved: that changes no rule.

What it found on its own side is for that project and not for the spec: what its wire format cannot write yet, passes that only fill in and never widen, two loops that stop early, and a union cut off at eight classes.

### What the author did with the full reads

23 programs joined the paper's tests, which are now 375. All pass on perl 5.44.0, and the throwaway rule program gives the expected type at every mark in six orders. Two marks of earlier cases became narrower, and
none became wider. The random comparison now also has tests of elements, `[...]`, elements that are made, `sort`, `reverse` and a state array. It found one fault, which was in the program and not in the rules, and none in the
last four thousand comparisons.

## pvm's re-check of the changes

pvm checked what changed since its full read. Six of its seven findings were settled. It raised four blocking findings and four that do not block, and says that it can build
from the spec once the four are put right. Each was run on perl 5.44.0 before it was answered. Its recommendation was modify; it has not yet released the answers.

| id | class | where | finding | status |
|---|---|---|---|---|
| N1 | blocking | elements | perl makes no element for a sort block that only compares; what `?:`, `||` and `do` hand on was not stated | answered: such a sort, and constructs like `do`, may make it or not; an arm of `?:` makes it; `||`, `&&` and `//` never do |
| N2 | blocking | places | a write by index or a `push` moves what `$a[-2]` names, but an earlier row fitted first | answered: the rows on moving elements come first. The author found that a `push` in a sub had the same fault, and the rows cover it now |
| N3 | blocking | arrays | the row on an argument hid that the sub writes the array in another way | answered |
| N4 | blocking | fields | `DESTROY` sees fields unset after a `new` that died | answered: such a field has Undef as well |
| N5 | residual | calls | whose `$a` and `$b` a sort sets | answered: those of the package where the sort is written |
| N6 | residual | hashes | keys after a hash that is spread into another were lost | answered: a hash gives an even number of values, and only its values go into the elements |
| N7 | residual | lists | which places keep the list of a `[...]` | answered: a scalar variable only. The rest is in the limits |
| N8 | residual | places | whether `push` and `shift` give the array out | answered: no |
| - | residual | limits | nothing on `async` and `await` | in the limits, without rules |

The demo had three faults of its own: a `defined` without an operand never ended, `$f->( $a[0] )` was read as an element, and `sort Other::by` was not seen as a call. They are fixed.
Nine cases joined the tests.

## The re-check for Chalk and B::SoN

It released all 23 findings of its full read, holds the answers to N1 to N8 to be right but for the gaps C and E, and says that Chalk can build from the spec now. It raised two blocking findings
and four that do not block. Each was run on perl 5.44.0 before it was answered.

| id | class | where | finding | status |
|---|---|---|---|---|
| A | blocking | `wantarray` | in an `eval` block it is the context of the `eval` | answered. `do`, `try`, `map` and `sort` blocks leave it alone |
| B | blocking | lists | a pattern in a variable, and an empty one, may have groups that the text does not show | answered: a pattern has none only if its whole text is known and shows none |
| C | residual | elements | a constant before `\|\|` leaves the element itself | answered: it may be made. The same goes for `&&` |
| D | residual | elements | `tied` and `lock` make the element | answered. The author ran 118 builtins one by one and found `untie` and a `select` with one argument too |
| E | residual | fields | `exit` in an initialiser leaves later fields unset as well | answered |
| F | residual | arrays | the list of `@$r` after `state $r = [1]` | answered: not known |

Six cases joined the tests, and the mark of an earlier one became exact.

## pvm's last finding, and what the author found with it

pvm released N1 to N4. It held one sentence to be wrong and said that it needs no further look once that is right.

| id | class | where | finding | status |
|---|---|---|---|---|
| N9 | blocking | elements | what `\|\|`, `&&` and `//` give may be made without a constant too, if the right side is a list or a choice | answered as proposed: the three fall under "after any other construct", so it may be made or not |
| own | | lists | nothing said that the right side of `\|\|`, `&&` and `//` may give a list, as in `my @a = $x \|\| (1, 2)` | a row added, with a case |
| own | | older text | "Future Work" still had an unknown overload give anything, against the ruling that its contract holds | corrected. Notes that called context and lvalues untreated now say what the flow analysis treats |

## The second re-check for Chalk and B::SoN

It released A to F and found nothing broken that it had released. It asked for one fix, and said that the spec is
ready to build from with it and needs no further look.

| id | class | where | finding | status |
|---|---|---|---|---|
| G | blocking | `wantarray` | in the block of a `sort` it is Undef, where the text said that the block leaves it alone. In a sub that `sort` calls, and in code in a pattern, it is False | answered. The author's own check of `sort` for finding A had been wrong. A run of 24 kinds of block added that it is False in the blocks of `List::Util`, and unchanged in `s///e`. perlfunc leaves it open in phase blocks and `DESTROY`, so all three hold there |
| demo | | patterns | the demo took `=~ ''` for a pattern without groups | corrected in the demo. The spec was right, and has a case now |

With this no finding of either project is open.
