# Round 6, participant H

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 7, at `08e69cf4`. Changes since revision 6 are from `git diff d4a3d190 08e69cf4`.

**Checked against:** perl 5.42.0, with test modules in a scratch `lib/`.

**Verdict: accept.** I have no blocking finding open. Revision 7 answers H5-B1, and it also answers two of my residuals, H-R2 and the rest of H-R4. Every new perl claim I re-ran holds. My remaining residuals are for eb47's refinement.

## My open findings

| Finding | Status | Revision 7's text, and why |
|---|---|---|
| H5-B1 | **released** | §3.1 now reads: "It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. It loads nothing when a class `BASE` is already defined. It never calls `BASE`'s `import`, and a version after `BASE` is a `VERSION` check." The goal routes add "the same with a sub that `IsaBase`'s `import` defines, which perl does not import". All of this holds on 5.42.0. `class Kid :isa(IB2) {} … imp2 1, 2;` is a syntax error when `IB2`'s `import` defines `imp2`. `class InFile {} class Kid :isa(InFile) {}` compiles. `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;` under `use feature "class"` compiles. |
| H-R2 | **released** | §3.2: "after the first `use` of a `.tpm`-backed module, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it." The package that was neither open nor closed is gone, and my `List::Util::foo` input now gets its gap. The new example holds on 5.42.0: `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles, and is a syntax error without the `use`. |
| H-R4 | **released** (the `UNITCHECK` half, which was the part still open) | §3.1: "a `UNITCHECK` block's body in a module … A `UNITCHECK` in the analysed file runs only after the whole file is compiled, so it is not compile-time code for the file's own parse". The stated example (`UNITCHECK { *main::uu = sub {1} } uu 1, 2;`) is a syntax error on 5.42.0, as stated. The `my` half was released in round 5. |
| H-R3 | kept | §3.3 is unchanged: "It goes at the analysed file's `use` of the `.tpm`-backed module that opened the package". The case of a `.tpm` load reached only through a module read from source, the count, and the order against lifting the shortcut are all still open. Now that every package opens after the first `.tpm` `use`, the count matters more. That is for eb47 and eb70. |
| H-R6 | kept | §3.2 still says "known to hold no package separator" without naming `'`. This is a wording point. |
| H-R7 | kept | §3.4 still says "diagnostics `psc` gains under G5". G5 is unchanged and names only "where a `use` gains §5.2a's diagnostic". Gaps at `BEGIN` writes, at attributed declarations and at `:isa` are not at a `use`. |
| H-R8 | kept | `field … :reader` and `method` are still not classified. `:isa` is now settled; the rest is for eb47. |
| H5-R1 | kept | §3.3 still places a module's gap "at the `use` or `no` in the analysed file through which the module was loaded", and an `:isa` load has neither. |

## New findings on revision 7

### H6-R1 (residual). "A plain package is a compile error" gives two different errors, and the loader's refusal has one shape

On 5.42.0 the error depends on where the plain package is.

- **A plain package in the same file** is not a class, so perl tries to `require` it:

  ```
  perl -c -e '… package NotClass { sub x {1} } class Kid :isa(NotClass) {}'
  Can't locate NotClass.pm in @INC …
  ```

- **A plain package in a `.pm` file** loads and then fails with a different message:

  ```
  perl -Ilib -c -e '… class Kid :isa(PlainP) {}'
  Class :isa attribute requires a class but "PlainP" is not one at -e line 1.
  ```

The loader's only compile-error refusal today is `CompileError` for "Can't locate". A builder needs to know two things:
- that a package in the file counts as already loaded only if it is a class;
- whether the "requires a class" error becomes a second refusal or a loader gap.

Neither changes what the amendment decides, so eb47 can settle both. This is residual.
