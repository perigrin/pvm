**Recommendation: accept** — revision d4a3d190

Participant D (direction), round 5. I read revision 6 at d4a3d190 and its diff from 9e747318, and the ledger through round 4. I checked revision 6's new perl claims on 5.42.0. My accept from rounds 3 and 4 stands.

## My open findings

**D-R1 — kept, residual.** §3.1 still keeps off the allow-list any form that "may call user code implicitly". Revision 6 narrows the attribute case correctly: "For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code". I confirmed this on 5.42.0. With a `MODIFY_SCALAR_ATTRIBUTES` that defines `ma`:
- `my $x :Foo; ma 1, 2;` gives "had compilation errors";
- `our $x :Foo; ma 1, 2;` gives "syntax OK".

That narrowing is the kind I suggested. The general strict reading of "may" for tied and overloaded values is still for refinement.

**D-R3 — kept, residual.** This text is unchanged. Refinement should still measure how often "Can't locate" becomes a gap.

**D-R4 — kept, residual.** §3.3's read-side gap for open packages is unchanged, and §5's first goal still bounds only gaps from writes. The goal now adds "not counting the module-wide `Dynamic` line", which clarifies the write side only.

**D-N2 — kept, residual.** §6's first bullet is unchanged.

**D8 — kept, residual**, for eb47's review gate.

## New findings on revision 6

### D-R5 — residual — §3.2: a `DESTROY` or `%SIG` write is unbounded wherever it appears

**Claim.** "A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub."

**Check on 5.42.0.** The `%SIG` route holds: `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` gives "syntax OK".

**Consequence.** Read literally, every `sub DESTROY { ... }` in a module is a write of a sub to `DESTROY`. So every class that has a destructor becomes unbounded and `Dynamic`, and loses its per-name "does not export" lines (§3.4). perl calls `DESTROY` at compile time only if compile-time code creates and drops an object of that class. The rule is therefore conservative, not wrong against perl. It adds to the diagnostic cost in D-N2 and D-R4, and refinement or eb47 can narrow it. For example, `DESTROY` could be treated as unbounded only once compile-time code that the reader does not evaluate could have created an object.

### D-R6 — residual — §5: the `:isa` goal fixture must make `IsaBase` a class

**Check on 5.42.0.** With a plain `package IsaBase; sub ib {1}` in `IsaBase.pm`, `class Kid :isa(IsaBase) {}` fails with "Class :isa attribute requires a class but "IsaBase" is not one". With `class IsaBase2 { sub ib {1} }`, the same file gives "syntax OK", while `IsaBase2::ib 1, 2;` alone has compilation errors. `class K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm", as §3.1 says. All of these need `use feature "class"`; `use v5.42` alone does not enable it.

**Consequence.** The goal says only "with `IsaBase.pm` defining `ib`". A builder who writes a plain package would record a perl compile error as the expected result. eb47's issue should state that the fixture declares `class IsaBase`. It is wording, and the claim in §3.1 is correct.

## Verdict

Accept. Revision 6 adds `:isa` loads, `%SIG` and `DESTROY` writes, and the `my`/`our` attribute split. Each is correct on 5.42.0 and within the ruling, and none lets a builder state a wrong fact without a gap. What remains is cost and wording, for refinement and eb47.
