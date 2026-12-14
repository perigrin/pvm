# Second confirmation round (round 10), participant G

**Read:** `git diff ac3e083b e3dd4f0a -- docs/plans/`. I checked each new perl claim on `/opt/perl-5.42.0/bin/perl`.

## Recommendation: accept

I hold nothing and raise no blocking finding.

## Perl claims (observed on 5.42.0): all true

- **`use No::Such::Mod;`** gives "Can't locate No/Such/Mod.pm in @INC … BEGIN failed--compilation aborted at -e line 1."
- **A module whose `import` installs `frob` with no prototype:** `use Fr; frob "bad", 2;` deparses to `frob('bad', 2);`. I used a scratch module for this.
- **`croak "bad";` with `croak` undeclared** gives "String found where operator expected (Do you need to predeclare "croak"?)", then a syntax error.

## Coherence: it holds

**G9-R1 is answered.**
- A BEGIN block's `maybe` now "follows the same rules".
- A loader gap that costs an oracle site is "a stop to perigrin, as M1a treats a refused module".
- G1 is unchanged, and now has the escalation route it lacked.

**"Can't locate" fits the rest.**
- It is perl's own refusal, so the file is refused as perl refuses it.
- "Until B's recovery that is the file's only diagnostic" matches §5.3's rule for a broken buffer between A and B.
- G5 now admits the new diagnostic at the `use`.

**The M1a supersession is named.** Its §4.2 kept an unknowable declaration both ways and marked it (`bef8`). That is replaced by "taken as absent", which agrees with §5.2 and §8.

**"A string `eval` at run time brings nothing, as in perl" is right.** Run-time code cannot change compile-time parsing.

## Residual

- **G10-R1: "perl's own `@INC`" needs the project roots.** Chalk's `lib/` files `use Chalk::…` modules that are on `@INC` only with `-Ilib` or `PERL5LIB`. Read as the bare `@INC` of the installed perl, "searching perl's own `@INC`" would refuse every chalk file and fail G1's "every file of chalk's lib/ and script/ is accepted". `psc` already passes `PERL5LIB`-style roots, and G1 would catch the mistake. A's refinement should still say that `@INC` means perl's `@INC` as the project invokes it: `PERL5LIB`, `-I`, and `use lib` in the file.
- **G10-R2: a loader gap on an export can refuse a whole file.** Under "taken as absent", an untagged export such as `croak` becomes perl's syntax error ("String found where operator expected"). The chart then refuses the whole file, and until B that is its only diagnostic. This is the ruling followed through, and G1 and its stop route bound it on the corpora. For a `psc` user it means one missed tag hides a file's whole analysis. A's refinement should measure gaps on chalk and T1 at A's start, alongside R2, K-R2 and F14.

## What I did not examine

- I read only the diff.
- I ran no tests or ratchet.
