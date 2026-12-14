# Round 7, participant I

**Subject:** revision 8 (`5917614a`) of `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`. I read the diff
from `08e69cf4`, the ledger at `fc9148c9`, perl 5.42.0 and `internal/chart/load` at `origin/pu`.

**Verdict: accept.** Revision 8 answers I-N1 and I5, and I release both. I have no blocking finding left. What I keep
is residual, and the two new findings below are residual too.

## My open findings

### I-N1: released

§3.2 now reads: "So after the first load of a module from its `.tpm`, every package is open … A load is any of `use`,
`no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other
modules. On 5.42.0, `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles."

§3.3 adds: "it goes at the analysed file's statement that led to the load (the `use`, `no`, `BEGIN` or `class`
statement, directly or through other modules)".

Both of my cases are goal rows now (`BEGIN { require Scalar::Util } …` and `use TS; …`). I re-ran both on 5.42.0 and
both compile.

### I5: released

§3.2's list of names perl calls now includes "`VERSION`, including `UNIVERSAL::VERSION`, which perl calls for
`use M VERSION` and for `:isa(BASE VERSION)`". I checked on 5.42.0:
- `use VM 1; v 1, 2;` compiles, with `VM.pm`'s `sub VERSION` defining `v`.
- `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles.
- The new "an `AUTOLOAD` that stands in for" `DESTROY` also holds:
  `package D; sub AUTOLOAD { *main::d = sub {1} } … BEGIN { my $o = bless {}, "D" } d 1, 2;` compiles.

### I-N3: released

This was a record, not a request: perl segfaults on `BEGIN { $INC{"Q2.pm"} = 1 } class Kid :isa(Q2) {}`. It stays in
the ledger so the case is not used as a fixture.

### I-R2: partly released

The read-side position now names the other loads: "the `use`, `no`, `BEGIN` or `class` statement". I release that
half.

The write-side paragraph is unchanged and still positions only at the `use` or `no`: "It goes at the `use` or `no` in
the analysed file through which the module was loaded". That leaves out a module loaded through `BEGIN { require M }`
or `:isa`. I keep that half as residual. The fix is the same parenthesis as the read-side paragraph.

### I-N2: kept, as residual

Revision 8 now uses "backed by a `.tpm`" in two senses:
- In the rule, a package is opened by a module "loaded from its `.tpm`".
- In "A `.tpm` that declares one of them, as `CORE.tpm` does for `CORE::`, makes it backed by a `.tpm`", nothing loads
  `CORE.tpm` through a `use`, so "backed" there means "declared".

This is harmless against perl. A `.tpm` package that nothing has loaded is not given its gap anywhere, but nothing has
loaded it either, so "absent" is perl's answer. It is still worth one defining clause.

### Kept unchanged

These are untouched by revision 8:
- **I4:** §3.2 still lists `CORE::GLOBAL::*` only as "names perl calls later".
- **I6:** "known to hold no package separator" is unchanged.
- **I-R1, I-R3, I-R4, I-R5's remainder, I-R6, I-R7, I-R8:** unchanged.
- **I-R9:** "A write of any sub to one of them" still does not say whether a `sub DESTROY` declaration counts. With
  `AUTOLOAD` added, the same question now applies to a `sub AUTOLOAD` declaration.

## New findings on revision 8

### I-N4 (residual): the list of start-up packages is incomplete

§3.2: "On perl 5.42.0 these include `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`,
`Regexp::` and `DynaLoader::`."

I walked the stashes in a bare `perl -e` on 5.42.0, with no `strict` loaded and `%INC` empty. Several packages hold
subs that the list leaves out:

| package | subs |
|---|---|
| `Tie::Hash::NamedCapture::` | 11 |
| `PerlIO::Layer::` | 2 |
| `constant::` | 1 (`_make_const`) |
| `builtin::` | 22 |

Both `Tie::Hash::NamedCapture::FETCH 1, 2;` and `PerlIO::Layer::find 1, 2;` compile on 5.42.0.

`builtin::` is the exception: the loader already keeps a table of it (`builtins` in `builtins.go`), so it is not "none
of its subs".

This is residual because the rule is stated by its definition ("A package perl fills before the file's first
statement") and the list says "include". The risk is a builder who takes the list as the whole set. eb47 can name the
measured set.

### I-N5 (residual): the start-up rule puts a gap on common reads

Under "For a package perl fills at start-up, it goes at the read", every `UNIVERSAL::isa(...)` and
`UNIVERSAL::can(...)`, which older code calls often, becomes a loader gap at the read. So does `utf8::encode(...)`,
`utf8::upgrade(...)`, `re::is_regexp(...)` and the like.

No fact changes, so this costs no oracle site. It is noise in `psc` and in G5 goldens. That belongs with §6's open
count, I-R3 and I-R4.

The start-up subs are fixed for a given perl and could be recorded the way `builtin::` already is. That would turn
these reads into facts and leave the gap only for unrecorded names. Whether to do so is eb47's call. The decision
reads correctly either way.

## Summary of statuses

| id | status |
|---|---|
| I-N1, I5, I-N3 | released |
| I-R2 | partly released (read-side positions); the write-side "`use` or `no`" is kept |
| I4, I6, I-N2, I-R1, I-R3, I-R4, I-R5 (remainder), I-R6 to I-R9 | kept, residual |
| I-N4, I-N5 | new, residual |
