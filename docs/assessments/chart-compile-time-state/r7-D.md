**Recommendation: accept** — revision 5917614a

Participant D (direction), round 7. I read revision 8 at 5917614a and its diff from 08e69cf4, and the ledger through round 6 (fc9148c9). I checked revision 8's new perl claims on 5.42.0. My accept stands.

## My open findings

**D-R4 — kept, residual, widened again.** §3.2 now opens every package after "the first load of a module from its `.tpm`", where "A load is any of `use`, `no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other modules". It also opens the start-up packages "from the start".

This is right against perl, and I checked both claims on 5.42.0:
- `BEGIN { require Scalar::Util } List::Util::max 1, 2;` gives "syntax OK".
- `utf8::encode 1, 2;` gives "syntax OK".

The cost grows again. Almost every real program loads Carp, Exporter or List::Util somewhere in its dependencies, so after its first `use` every package is open, and every unrecorded qualified-name read gives a gap. The start-up packages give one "at the read", so their read-side gaps are unbounded by construction. §5's goal still bounds only gaps from writes. No reading moves ("Names already recorded keep their facts"), so this remains a question of counting diagnostics, for refinement. My suggestion is unchanged: one read-side gap per pair of statement and package (or per name), counted with §6.

**D-R5 — kept, residual.** §3.2 now reads "`DESTROY` (and an `AUTOLOAD` standing in for it) … A write of any sub to one of them is therefore an unbounded unknown write at the write itself". Every class with a destructor, and now every package with an `AUTOLOAD`, becomes unbounded and `Dynamic`. That is conservative, not wrong. Refinement can narrow it.

**D-R1, D-R3, D-N2 — kept, residual.** The text they address is unchanged.

**D8 — kept, residual**, for eb47's review gate.

## New findings on revision 8

### D-R7 — residual — §3.2: the start-up list leaves out `builtin::` and `constant::`

**Claim.** "On perl 5.42.0 these include `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`, `Regexp::` and `DynaLoader::`."

**Check on 5.42.0.** Before the first statement of `perl -e`, `builtin::` holds 22 subs and `constant::` holds 1 (`_make_const`). `Tie::`, `IO::`, `Exporter::`, `DB::` and `CORE::` hold none.

**Consequence.** The list says "include", so it does not claim to be complete, and the rule ("a package perl fills before the file's first statement is open") covers these two. The loader already seeds `builtin::` natively (`Builtins()` in `builtins.go`), which may make it seeded rather than open. eb47's issue should say which it is, since §3.1 records "the loader seeded it" provenance only implicitly. This is wording.

### Verified, no finding

- `use VM 1; v 1, 2;` with `VM`'s `VERSION` defining `v` gives "syntax OK".
- `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` gives "syntax OK".

Both support adding `VERSION` to the names perl calls later.

## Verdict

Accept. Revision 8's additions (`VERSION`, `AUTOLOAD` for `DESTROY`, start-up packages, transitive `.tpm` loads) are each correct on 5.42.0 and within the ruling. None lets a builder state a wrong fact without a gap. The open items are about the volume of gap diagnostics and about wording, and they belong to refinement and eb47.
