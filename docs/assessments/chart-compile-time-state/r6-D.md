**Recommendation: accept** — revision 08e69cf4

Participant D (direction), round 6. I read revision 7 at 08e69cf4 and its diff from d4a3d190, and the ledger through round 5. I checked revision 7's new perl claims on 5.42.0. My accept stands.

## My open findings

**D-R6 — released.** §5 now reads: "under `use feature "class"`, `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, with `IsaBase.pm` declaring `class IsaBase` and defining `ib`". §3.1 adds "The base must be a class: a plain package is a compile error."

**D-R4 — kept, residual, and widened.** §3.2 now says: "after the first `use` of a `.tpm`-backed module, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it."

The claim behind it holds on 5.42.0. `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` gives "syntax OK", and without the `use` it has compilation errors. So the rule is right against perl. The text adds "Names already recorded keep their facts", so no reading moves.

The cost grows, though. After `use Carp` every package is open, so every unrecorded qualified-name read gives a gap. §3.3 still does not bound how many such gaps there are. My suggestion is unchanged and belongs to refinement: one read-side gap per pair of `use` and package (or per name), counted with §6.

**D-R1, D-R3, D-R5, D-N2 — kept, residual.** The text they address is unchanged in revision 7.

**D8 — kept, residual**, for eb47's review gate.

## New findings on revision 7

None. I checked the `UNITCHECK` split on 5.42.0, and it is right:
- `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` in the analysed file has compilation errors.
- With `UM.pm` holding `package UM; UNITCHECK { *main::uu = sub {1} } 1;`, the file `use UM; uu 1, 2;` gives "syntax OK".

That is §3.1's distinction between a `UNITCHECK` in the analysed file and one in a module. I did not re-run the `:isa` `import` claim. Round 5 covered `:isa` loading, and the "not callable" case agrees with perl's documented `:isa` semantics (it requires the base and does not import from it).

## Verdict

Accept. Revision 7's changes are correct on 5.42.0 and within the ruling. None lets a builder state a wrong fact without a gap. The remaining items are about cost and gap counting, for refinement and eb47.
