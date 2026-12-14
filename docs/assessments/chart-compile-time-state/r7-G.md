# Round 7, participant G

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 8, at `5917614a`.
**Read:** the change from `08e69cf4`, the ledger through round 6 (`fc9148c9`), and my round 6 report. I checked claims against perl 5.42.0 and the loader at `origin/pu`.

**Verdict: accept.** I have no open blocking findings, and revision 8 gives me no new ones. Every new perl claim holds on 5.42.0. My residuals stay in the ledger for eb47's issue and refinement.

## My open findings

**G-N5 (residual): kept, for refinement.** I raised it in round 6: once every package is open after one `.tpm` load, read-side gaps multiply.

Revision 8 widens the trigger. It now reads "after the first load of a module from its `.tpm`, every package is open … A load is any of `use`, `no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other modules". It also adds a second source of read-side gaps: "For a package perl fills at start-up, it goes at the read".

Both are correct against perl (checked below). Both make the count question bigger: one gap per name per statement, or one per read, as A16 asks, and the related G5 goldens. That belongs to the issue, so the finding stays residual.

**Kept residuals, unchanged in revision 8 and for refinement:**
- **G-R1.** §3.2 still reads "known to hold no package separator". On 5.42.0, `'` is one.
- **G-R2 (`CORE`).** The new paragraph now confirms it: "A `.tpm` that declares one of them, as `CORE.tpm` does for `CORE::`, makes it backed by a `.tpm` rather than closed". perl's `CORE::` is closed (`CORE::nosuch is not a keyword`). The rule gives a gap where perl gives a compile error. That is a gap, not a wrong fact, so it stays residual.
- **G-R3.** §6 still frames the count against G1.
- **G-R4.** §1.2 and §4 still say "the statement reader".
- **G-N3 (perl's own attribute list).** §3.1 still says "an attribute perl does not define itself" without giving the list.

## Revision 8's new claims, checked on 5.42.0

All are true. Each result is from `perl -c`, with fixtures in the scratchpad's `ib/`.

| claim | result |
|---|---|
| `use VM 1; v 1, 2;`, with `VM.pm` = `package VM; sub VERSION { *main::v = sub {1}; 1 } 1;` | syntax OK |
| `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` | syntax OK |
| `AUTOLOAD` stands in for `DESTROY`: `BEGIN { package AD; sub AUTOLOAD { *main::ad = sub {1} } package main; my $o = bless {}, "AD"; } ad 1, 2;` | syntax OK |
| `BEGIN { require Scalar::Util } List::Util::max 1, 2;` | syntax OK |
| `use TS; List::Util::max 1, 2;`, with `TS.pm` = `package TS; use Scalar::Util (); 1;` | syntax OK |
| `utf8::encode 1, 2;` | syntax OK |
| `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`, `Regexp::` and `DynaLoader::` exist before the first statement | true: `perl -e` lists these stashes, and also `CORE::`, `DB::`, `Exporter::`, `IO::`, `Tie::`, `builtin::`, `constant::` and `main::` |

## New findings

**G-N6 (residual): the start-up list is not complete.**

§3.2 gives the start-up packages with "these include", so the list is open-ended by its own wording. The definition, "A package perl fills before the file's first statement", is the operative rule. The list misses two filled packages:
- **`constant::`** holds `_make_const` at start-up, with the prototype `\[$@]`. On 5.42.0, `constant::_make_const 1, 2;` reaches a prototype error, `Type of arg 1 to constant::_make_const must be one of [$@]`, so perl reads it as a call.
- **`builtin::`** holds 23 subs at start-up. The loader records them in `builtins.go`. The text should say whether a start-up package whose subs the loader does record is closed. A package with every sub recorded can be closed safely, and the definition's reason, "because the loader records none of its subs", already implies that.

`DB::`, `Exporter::`, `IO::` and `Tie::` exist but hold no subs at start-up.

This is residual. A builder enumerating perl's start-up stashes, as the definition directs, finds both. A missed one yields a gap or an error reading, never a wrong fact, because the parse goes on as if the name were undeclared. The issue's fixture list should name `constant::` and say how `builtin::` is handled.

## Summary

| finding | disposition |
|---|---|
| G-N5 | kept, residual, for refinement |
| G-R1, G-R2 (`CORE`), G-R3, G-R4, G-N3 (attribute list) | kept, residual, for refinement |
| G-N6 | new, residual |

Verdict: **accept**.
