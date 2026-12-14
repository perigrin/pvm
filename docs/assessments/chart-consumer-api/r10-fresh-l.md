# Round 10 (second confirmation), participant L

**Read:** `git diff ac3e083b e3dd4f0a -- docs/plans/` only.

**Recommendation: accept.** I release L2, and I raise no blocking finding against this diff.

## L2: released

L2 said that "taken as absent" refuses a file which the design described as getting only a diagnostic at the `use`. I offered two fixes: (a) state that refusal is the cost, or (b) give an unread export a default shape. The diff now takes each case where perl takes it, which covers both:

- **A module perl cannot locate:** it is perl's compile error at the `use` ("Can't locate … BEGIN failed"), and the file is refused as perl refuses it. §5.2a now states this as the file's only diagnostic until B. This is fix (a), with the cost stated and grounded in perl.
- **A module the loader can read:** an export with no prototype takes perl's default, a list operator, so `frob "bad", 2` parses. This is fix (b) for the population L2's probe hit: `use Carp; croak "bad";` with `croak` imported is accepted by the chart today.
- **An undeclared name:** this is perl's own error, and the text says so.
- **G5** now names the `use` diagnostic as an allowed golden change. That answers L-R2.
- **G1** stands. A loader gap that A cannot close and that costs an oracle site is a stop to perigrin. That answers L-R5.

## Residuals

| id | section | residual | goes to |
|---|---|---|---|
| L-R7 | §5.2a ("the loader's gap") | A gap is still taken as absent, so an export that an untaggable `import` brings and a file calls as a list operator still refuses the file (`scope`), as L2's probe showed. The text says only that "the `use` gets a diagnostic naming the gap". The builder builds the right thing per the ruling, but the stated cost understates it. In refinement, say that a gap can refuse the file at the first site that needs what it hid, and count such refusals in A's gap measurement next to oracle sites. | A's refinement |
| L-R3 | §5.2 | Stands: whether a name is a sub also depends on subs defined by `require`, `do FILE` or a glob assigned in `BEGIN`, which no `use` brings. "What does perl do?" now plausibly answers it (compile order), but the text covers only a `use`. | A's refinement |
| L-R6 | §5.2a | Overtaken: perigrin's "what does Perl do?" replaces the orchestrator's reading. | closed |

## What I did not examine

- Anything outside this diff.
- Which `@INC` `psc` searches for "perl's own `@INC`" (the `PVM_PERL_VERSION` perl, or the project's lib). That is implementation.
