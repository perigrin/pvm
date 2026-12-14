# Round 6, participant I

**Subject:** revision 7 (`08e69cf4`) of `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`. I read the diff
from `d4a3d190`, the ledger through round 5, perl 5.42.0, and `internal/chart/load` at `origin/pu`.

**Verdict: modify.** Revision 7 fixes I1, I2 and I3 correctly, and I release all three. One new blocking finding, N1,
is left in the same rule I3 was about. Its fix is one word plus a position. The residuals are unchanged.

## My open findings

### I1: released

Revision 7, §3.1: "It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. It loads nothing when a class
`BASE` is already defined. It never calls `BASE`'s `import`, and a version after `BASE` is a `VERSION` check." It
adds: "The base must be a class: a plain package is a compile error."

I re-checked this on 5.42.0:
- `:isa(Imp)` does not call `Imp->import`.
- `class IsaB {} class Kid :isa(IsaB) {}` compiles with no `IsaB.pm`.
- A class declared *later* in the file does not count. `class Kid :isa(LaterB) {} class LaterB {}` gives "Can't
  locate LaterB.pm", which matches "already defined".
- An existing plain package is still required. `package PP {...} class Kid :isa(PP) {}` gives "Can't locate PP.pm",
  which matches "a class `BASE`".

The goal row now says `IsaBase.pm` declares `class IsaBase` and includes the `import` counter-case. Both match perl.

### I2: released

Revision 7: "A `UNITCHECK` in the analysed file runs only after the whole file is compiled, so it is not compile-time
code for the file's own parse: on 5.42.0, `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` is a syntax error". The module
case is kept: "runs when that module's compilation ends, before the `use` that loaded it returns." The added goal row
covers the analysed-file case.

### I3: released

Revision 7 replaces both exclusions: "after the first `use` of a `.tpm`-backed module, every package is open, whether
or not evaluated code has written it or a `.tpm` file exists for it. Names already recorded keep their facts". The
rule now handles both of my cases:

- `bytes` is open, so `bytes::import` gives a gap at `use Data::Dumper`.
- `List::Util` is open, so `max` gives a gap at `use Scalar::Util ()`.

The contradiction with the definition of "closed" is gone. The trigger for the rule is N1 below.

### Kept

These are unchanged in the subject:
- **I4:** §3.2 still lists `CORE::GLOBAL::*` only as "names perl calls later".
- **I5:** §3.2's list still has no `VERSION`. §3.1 now says "a version after `BASE` is a `VERSION` check", which is
  one more place where perl calls `VERSION` while compiling.
- **I6:** §3.2 still says "no package separator".
- **I-R1 to I-R4 and I-R6 to I-R9:** unchanged.
  - I-R2 matters more now. `class K2 :isa(NoSuchBase) {}` is a "Can't locate" at a statement that is neither a `use`
    nor a `no`, while §3.3 still positions gaps only at "the `use` or `no`".

### I-R5: partly released

The `IsaBase.pm` part is fixed, and I release it. The rest is kept:
- `$main::{PI} = \3` and `delete $main::{f}` still lack `BEGIN { }`.
- "With a `MODIFY_SCALAR_ATTRIBUTES` in scope" is unchanged.

## New findings on revision 7

### N1 (blocking): the open-package rule fires only on a `use`, but loads of a `.tpm` module that are not a `use` in the analysed file also create packages

§3.2 says "after the first **`use`** of a `.tpm`-backed module". §3.3 puts the gap "at the analysed file's `use` of the
`.tpm`-backed module that opened the package". On 5.42.0, both of these compile, while `List::Util::max 1, 2;` alone
is a syntax error:

- `BEGIN { require Scalar::Util } List::Util::max 1, 2;`
- `use TS; List::Util::max 1, 2;`, where `TS.pm` is `package TS; use Scalar::Util (); 1;`

In the first case there is no `use` at all. Under the text as written, no package is opened, the read gives no gap,
and the loader states that `List::Util::max` is not a sub, which is a fact perl does not have. This is an eb47 route:
`BEGIN { require M; M->import(...) }` is one of eb47's steps. The loader already loads a `.tpm` for a `BEGIN` require,
through `loadEffect` and `session.module`.

In the second case the `use` of `Scalar::Util` is in `TS`, and the analysed file has no `use` of a `.tpm`-backed module
to put the gap at. A builder either opens nothing, which gives the same wrong fact, or has nowhere to put the gap.

The justification sentence ("A module loaded from its `.tpm` can also create packages") points the right way, but the
rule and the position both say `use`.

**Fix:** use "after the first load of a `.tpm`-backed module, by a `use`, `no`, compile-time `require` or `:isa`,
directly or through other modules". Put the gap at the analysed file's statement through which that load happened, as
§3.3's module paragraph already says for writes.

### N2 (residual): "a package backed by a `.tpm`" still has no definition

Revision 7's "whether or not … a `.tpm` file exists for it" implies that "backed" means *loaded from its `.tpm`*, not
*has a `.tpm` on disk*. The text does not say so. Under the other reading, `List::Util::max 1, 2;` with no load at all
makes `List::Util` open, with no `use` to carry its gap. The fact (absent) matches perl either way, so this is
residual. One clause fixes it: "loaded from its `.tpm`".

### N3 (residual, no action): perl itself crashes on one `:isa` case

`BEGIN { $INC{"Q2.pm"} = 1 } class Kid :isa(Q2) {}` makes perl 5.42.0 segfault (exit 139). There is no perl behaviour
to follow there. I record it only so that nobody uses it as a fixture.

## Summary of statuses

| id | status |
|---|---|
| I1, I2, I3 | released |
| I4, I5, I6 | kept |
| I-R1 to I-R4, I-R6 to I-R9 | kept |
| I-R5 | partly released (`IsaBase.pm`); the rest kept |
| N1 | new, blocking |
| N2, N3 | new, residual |
