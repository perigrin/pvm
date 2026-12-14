# Second confirmation round (round 10), participant K

**Read:** `git diff ac3e083b e3dd4f0a -- docs/plans/` only.

**Recommendation: accept.** K1 stays met. The diff contains no blocking defect, and it answers K-R8.

## K1: still met

The diff changes what happens when the loader cannot detect a fact. It does not change how a fact is settled: each fact is still settled once, in `resolve`, before `infer` runs, and no site or type error picks its value. The three cases are now:
- **A module perl cannot locate** is perl's compile error at the `use`, and the file is refused.
- **A loader gap** (a module perl can read but the loader cannot tag) is taken as absent, with a diagnostic at the `use`.
- **A `maybe` left by a `BEGIN` block** follows the same rules.

None of these leaves a reading resting on an unknown. So the inconsistent combinations K1 was about still cannot form, and my example is still decided once.

## K-R8: answered

G1 "holds unchanged". A loader gap that costs an oracle site goes to perigrin as a stop, the way M1a treats a refused module. "A closes gaps until none costs an oracle site" ("Detect more").

So "perl's reading is always among the forest's readings" becomes a gate on the loader's gaps. It is no longer a claim that the absent rule could quietly break.

## Claims checked on perl 5.42.0

- `use Nope;` gives "Can't locate Nope.pm in @INC (you may need to install the Nope module) … BEGIN failed--compilation aborted at -e line 1." The text matches §5.2a.
- `BEGIN{*main::frob = sub {1}} frob "bad", 2;` deparses to `frob('bad', 2)`. An imported sub with no prototype is a list operator.
- `croak "bad";` with `croak` undeclared gives "String found where operator expected (Do you need to predeclare "croak"?)", then a syntax error.

## Residuals (new)

| id | section | residual | goes to |
|---|---|---|---|
| K-R9 | §5.2a "searching perl's own `@INC`" | **Problem.** Read literally, "perl's own `@INC`" means the interpreter's default `@INC`. That holds neither chalk's `lib/` nor the Guacamole stubs that `extract.pl` writes. A loader searching only that list would refuse every chalk file that uses `Chalk::*`, which breaks G1's "every file of chalk's `lib/` … is accepted". It would also refuse files perl compiled under `-I` when the oracle facts were recorded. Today the loader searches the file's directory plus the roots it is given (the evidence ran chalk with `chalk/lib`, and `psc` passes roots).<br>**Fix.** Say "`@INC` as perl would have it for that invocation: `psc`'s roots (`-I`, `PERL5LIB`, the project's `lib`), then perl's default". G1 would stop a builder before long, so this is not blocking. | A's refinement (wording) |
| K-R10 | §5.2a, §5.3 "Between A and B" | A `use` of a module that is not installed now refuses the whole file, so `psc` gives no analysis of it until B. That is what perl does, but it is a large editor cost for a user whose dependencies are not installed where `psc` looks. It is F14's concern in a sharper form. G5 admits the golden changes. Measure how many `internal/psc/testdata` and mdtest inputs use a module perl cannot locate, since each becomes a refusal-only golden. | A's start measurement; perigrin if the count is large |

K-R1 to K-R3 stand as the ledger records them. K-R8 is answered.

## What I did not examine

- Anything outside this diff.
- How many current fixtures or corpus inputs `use` a module that is absent from the roots.
