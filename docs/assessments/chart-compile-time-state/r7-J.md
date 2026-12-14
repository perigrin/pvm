# Round 7, reader J

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 8 (`5917614a`), diffed against revision 7 (`08e69cf4`).
**Checked against:** perl 5.42.0; `internal/chart/load` at origin/pu.

**Verdict: accept.** Revision 8 answers both of my blocking findings, and its new text holds against perl 5.42.0. I found nothing new that is blocking.

## New claims checked on perl 5.42.0

All of these hold:
- `use VM 1; v 1, 2;` compiles, with `VM`'s `VERSION` defining `v`.
- `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles.
- `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles.
- `use TS; List::Util::max 1, 2;` compiles, with `TS.pm` holding `use Scalar::Util ();`.
- `utf8::encode 1, 2;` compiles.
- Every package §3.2 names as filled at start-up holds subs before the file's first statement. The counts of defined subs are: `UNIVERSAL` 6, `utf8` 8, `re` 5, `version` 33, `Internals` 5, `PerlIO` 1, `mro` 1, `Regexp` 1, `DynaLoader` 1.

## My findings

### J1: released

My finding was that `VERSION`, and `AUTOLOAD` standing in for `DESTROY`, are implicit compile-time calls the text left out. Revision 8 covers both.

§3.2's "names perl calls later" list now includes:

> "`VERSION`, including `UNIVERSAL::VERSION`, which perl calls for `use M VERSION` and for `:isa(BASE VERSION)`"

The unbounded exception now reads:

> "`DESTROY` (and an `AUTOLOAD` standing in for it) and `%SIG` handlers are the exception"

§5 adds my two `VERSION` cases as goal rows.

A module's own `sub VERSION` that the loader reads is still handled correctly. §3.1 already makes "any sub the loader reads that such code calls" compile-time code, and this bullet now says perl makes that call. The goal row `use VM 1; v 1, 2;` holds the builder to it.

### J2: released

My finding was that packages perl fills at start-up counted as closed, so their names read wrongly with no gap. Revision 8 opens them. §3.2 says:

> "A package perl fills before the file's first statement is open from the start, because the loader records none of its subs."

§3.3 places the gap:

> "For a package perl fills at start-up, it goes at the read."

The goal row `utf8::encode 1, 2;` pins the case. The list of start-up packages is incomplete; that is R7-J-a below, and it is residual.

### J3 to J9: kept, all residual

Revision 8 leaves the text these findings cite unchanged.

- **J3 (pragmas the loader models in code), kept.** §3.1 to §3.3 still do not say how `strict`, `warnings` and the like are treated.
- **J4 (where the gap goes for a load with no `use`), kept.** The read-side gap is now placed at "the `use`, `no`, `BEGIN` or `class` statement". But §3.3's module-gap paragraph still places that gap only at "the `use` or `no` in the analysed file through which the module was loaded". So the two paragraphs now differ: one names `BEGIN` and `class` and the other does not. The refinement can align them.
- **J5 (the `BEGIN` "not read" diagnostic against one gap per write), kept.** §3.4 still says "No other diagnostic is removed".
- **J6 (`'` as a package separator), kept.** §3.2 still says only "no package separator".
- **J7 (one read-side gap per read or per `use`, and why only qualified names), kept.** Unchanged.
- **J8 (`CORE::GLOBAL::X` changing how a builtin parses), kept.** Unchanged.
- **J9 (wording), kept.** Unchanged.

## New findings on revision 8

**R7-J-a (residual): the start-up package list is incomplete.** The new paragraph says the packages "include" its nine names, so its definition is "a package perl fills before the file's first statement". On 5.42.0 these also fit that definition:
- `builtin::` (22 subs);
- `constant::` (`_make_const`);
- `Tie::Hash::NamedCapture::` (11 subs). `Tie::Hash::NamedCapture::FETCH 1, 2;` compiles.

`builtin::` is a special case. The loader keeps a `builtin::` table (`builtins.go`), but uses it only for imports, so it is unclear whether a qualified `builtin::trim` counts as recorded. A builder can enumerate the set offline from perl 5.42.0; the product never runs perl, so this is not ruled out. Name the set, or say how it is derived.

**R7-J-b (residual): it is unclear when a write to `AUTOLOAD` counts as standing in for `DESTROY`.** Whether an `AUTOLOAD` stands in depends on there being no `DESTROY` in the package's method resolution, which a later write can change. A builder will most likely treat every `AUTOLOAD` write as unbounded. That is safe against perl, but it adds gaps, so it belongs in §6's count.
