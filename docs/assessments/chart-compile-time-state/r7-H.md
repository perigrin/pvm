# Round 7, participant H

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 8, at `5917614a`. Changes since revision 7 are from `git diff 08e69cf4 5917614a`.

**Checked against:** perl 5.42.0, with test modules in a scratch `lib/`.

**Verdict: accept.** I have no blocking finding. Every new perl claim in revision 8 that I re-ran holds. Revision 8 answers the placement half of H-R3, which I release. The rest of my findings stay as residuals for eb47's refinement.

## My open findings

| Finding | Status | Revision 8's text, and why |
|---|---|---|
| H-R3 | **partly released** | §3.3 now reads: "For a package opened by a load, it goes at the analysed file's statement that led to the load (the `use`, `no`, `BEGIN` or `class` statement, directly or through other modules)". §3.2 defines a load as one "in the analysed file or in a module it loads, directly or through other modules". The new goal route `use TS; List::Util::max 1, 2;` is my round-4 case, and it compiles on 5.42.0. So placement for a nested `.tpm` load is answered. **Kept:** whether the read-side gap is one per read, per name or per package, and its order against lifting `resolve`'s shortcut for qualified names. Both are for eb47 and eb70. |
| H-R6 | kept | §3.2 still says "known to hold no package separator" and does not name `'`. |
| H-R7 | kept | §3.4 still says "diagnostics `psc` gains under G5", and G5 still names only a `use`. Revision 8 adds read-side gaps "at the read" for start-up packages and gaps at `BEGIN` and `class` statements, so more of them are not at a `use`. |
| H-R8 | kept | `field … :reader` and `method` are still not classified. |
| H5-R1 | kept, narrowed | The read-side paragraph now covers `class` statements. The write-gap paragraph still reads: "It goes at the `use` or `no` in the analysed file through which the module was loaded". A module loaded by `:isa` or by a compile-time `require` reaches neither. A builder can carry over the read-side wording, so this remains residual. |
| H6-R1 | kept | §3.1 still reads: "The base must be a class: a plain package is a compile error". As round 6 showed, a plain package in the same file fails with "Can't locate", and one in a `.pm` fails with "requires a class". |

## Revision 8's new claims, re-run on 5.42.0

All of these hold:
- `use VM 1; v 1, 2;` compiles when `VM`'s `VERSION` defines `v`.
- `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles.
- `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles.
- `utf8::encode 1, 2;` compiles.
- An `AUTOLOAD` stands in for a missing `DESTROY` when a `BEGIN` scope ends. `package D; sub AUTOLOAD { *main::al = sub {1} } … BEGIN { my $o = bless {}, "D" } al 1, 2;` compiles.
- The start-up packages that §3.2 names all hold subs before the first statement on this perl:

  | Package | Subs at start-up |
  |---|---|
  | `UNIVERSAL::` | 6 |
  | `utf8::` | 8 |
  | `re::` | 5 |
  | `version::` | 33 |
  | `Internals::` | 5 |
  | `PerlIO::` | 1 |
  | `mro::` | 1 |
  | `Regexp::` | 1 |
  | `DynaLoader::` | 1 |

## New finding on revision 8

### H7-R1 (residual). The start-up package list leaves out `constant::` and does not say where the builder's set comes from

On 5.42.0, before any module loads, `constant::` already holds `_make_const`. It is the only sub in that package at that point, and it is defined in perl's core, not by `constant.pm`. §3.2's list does not include `constant::`.

The text says "these include", so the list is not closed. A builder therefore needs a rule for the whole set. It depends on how perl was built:
- `DynaLoader::boot_DynaLoader` exists only on a build with dynamic loading;
- a Windows build adds `Win32::`;
- a `sitecustomize.pl` can add packages of its own.

The product may never run perl, so the set has to be fixed when the loader is built. The amendment should say that the set is measured on 5.42.0 and kept as a list, the way `CORE.tpm` is, and name `constant::` in it.

A start-up package left off the list becomes a closed package that holds subs the loader never recorded. A qualified call to one of those subs is then read as undeclared, with no gap. In practice only `constant::_make_const` is affected, and nobody calls it, so this is residual.
