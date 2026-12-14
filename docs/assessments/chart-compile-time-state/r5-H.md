# Round 5, participant H

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 6, at `d4a3d190`. Changes since revision 5 are from `git diff 9e747318 d4a3d190`.

**Checked against:** perl 5.42.0. The loader at origin/pu `0e7904a1` is unchanged since round 4.

**Verdict: modify.** I raise one new blocking finding. Revision 6's `:isa` bullet answers H-B1's omission, but it describes the load wrongly. A builder following "as `use BASE` would" gets two things wrong against perl: an import perl does not run, and a "Can't locate" refusal perl does not make.

## My open findings

| Finding | Status | Revision 6's text, and why |
|---|---|---|
| H-B1 | **released** | §3.1 now includes "a `class` declaration's `:isa(BASE)`", and the list is declared "not exhaustive, and a case they miss is still compile-time code". `:isa` is also in §4's list and in the goal routes. The omission is answered. What the new bullet says about the load is wrong, and that is H5-B1 below. |
| H-R1 | **released** | §3.3: "That gap is the definition gap eb32 added … which already reaches the analysed file's `use` for writes in modules loaded through others". Also: "the module-wide `Dynamic` line … is not counted as one". Goal 1 now says "not counting the module-wide `Dynamic` line". Both of my points are answered: the counting, and the route TA/TB takes. §3.4's sentence that "a package opened by another module's write does not change this module's `Facts`" concerns opening a package, not where a gap is carried, so I no longer read it as contradicting `subGaps`. |
| H-R2 | kept | §3.2 is unchanged: "every package that evaluated code has not written, and no `.tpm` declares, is open as well". A package that evaluated code wrote and that a `.tpm` load also writes is still neither open nor closed. |
| H-R3 | kept | §3.3 is unchanged: "It goes at the analysed file's `use` of the `.tpm`-backed module that opened the package". A `.tpm` load reached only through a module read from source still has no such `use`. The count and the order against lifting the shortcut are also still unstated. |
| H-R4 | **partly released** | The `my` half is answered: "For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code". I confirmed on 5.42.0 that `my $x :Foo` and `state $s :Foo` with a defining handler both leave the later call a syntax error. I also confirmed that anonymous subs (`sub :Foo {1}`) and lexical subs (`my sub f :Foo {1}`) call the handler at compile time, as the new text says. **Kept:** "a `BEGIN` or `UNITCHECK` block's body" still counts a `UNITCHECK` in the analysed file, which runs after the file has compiled. This only over-reports. |
| H-R5 | **released** | §3.2: "`DESTROY` and `%SIG` handlers are the exception … A write of any sub to one of them is therefore an unbounded unknown write at the write itself". The new example `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` compiles on 5.42.0, as stated. |
| H-R6 | kept | §3.2 still says "known to hold no package separator", without naming `'`. |
| H-R7 | kept, widened | §3.4 still says the new gaps are "diagnostics `psc` gains under G5". G5 still permits only "where a `use` gains §5.2a's diagnostic". Revision 6 adds another place a gap can land that is not a `use`: a `class … :isa(BASE)` declaration. |
| H-R8 | kept | §3.1 and §6 still do not classify `class`, `field … :reader` or `method`. Revision 6 adds `:isa` only. |

## New findings on revision 6

### H5-B1 (blocking). `:isa(BASE)` does not load `BASE` "as `use BASE` would"

§3.1 says `:isa(BASE)` "loads `BASE` as `use BASE` would", and "It is a module load like a `use`, under the same rule". On perl 5.42.0 it differs from `use` in two ways that change the parse.

**1. It does not call `BASE->import`.** I gave `lib/IsaBase.pm` a `sub import { *main::imp = sub {1} }`:

```
perl -Ilib -c -e 'use IsaBase; imp 1, 2;'
-e syntax OK
perl -Ilib -c -e 'use v5.38; no warnings; use experimental "class"; class Kid :isa(IsaBase) {} package main; imp 1, 2;'
syntax error at -e line 1, near "imp 1"
```

A builder who applies `use`'s machinery gives `:isa` the module's exports and hint tags. The loader would then declare `imp`, and turn on any feature the import sets, where perl does neither. That is a wrong fact with no gap. For `:isa`, a module's import is not compile-time code at all.

**2. It requires nothing when `BASE` is already a class.**

```
perl -c -e '... class InFile {} class Kid :isa(InFile) {}'
-e syntax OK
perl -c -e '... package NotClass { sub x {1} } class Kid :isa(NotClass) {}'
Can't locate NotClass.pm in @INC ...
perl -c -e '... class Kid :isa(InFile2) {} class InFile2 {}'
Can't locate InFile2.pm in @INC ...
```

`use InFile` would refuse the first file with "Can't locate", because nothing put `InFile.pm` in `%INC`. A builder following "as `use BASE` would" therefore refuses a file perl compiles. In the other direction, a plain `package` of that name does not satisfy `:isa`.

**Fix.** `:isa(BASE)` requires `BASE` (a `require`, not a `use`) unless `BASE` is already a class at that point, and runs no `import`. Its "Can't locate" and its gaps follow the same rule as a `require`. The goal route should add `class InFile {} class Kid :isa(InFile) {}` (compiles) and a `BASE` whose `import` defines a sub that stays undefined. A version argument, as in `:isa(IsaBase 9)`, is a version check like `use`'s ("IsaBase does not define $IsaBase::VERSION--version check failed"). eb47 can settle that.

### H5-R1 (residual). Where an `:isa` load's gap goes

§3.3 places a module's gap "at the `use` or `no` in the analysed file through which the module was loaded". An `:isa` load has neither. The obvious reading is the `class` declaration, or the `use` through which the module declaring that class was loaded, but the amendment should say which. This is also one more place G5 does not cover (H-R7).
