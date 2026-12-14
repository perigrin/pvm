# Round 4, fresh reader H

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 5, at `9e747318`.
**Checked against:** the loader at origin/pu `0e7904a1` (`internal/chart/load`, `internal/chart/forest/resolve.go`), perl 5.42.0 on PATH, the accepted design's §5.2a and goal rows, and `rulings.md` up to "The amendment's direction after round 1".
**Question:** could a builder implement this in eb47, plus the read-side gap, without coming back to perigrin, and would the result be correct against perl?

**Verdict: modify.** I found one blocking finding and eight residual ones. The direction follows "Rule now, model later (Recommended)", and the perl claims I re-ran hold. The rule is sound in principle. But its list of what counts as compile-time code leaves out a compile-time load that is common in chalk. Several of its counting and scoping terms also disagree with each other or with the loader they keep.

## What I verified and found true

- §1.1: the `M`/`g` example compiles and deparses `g 1, 2` as a list-operator call. Without the `BEGIN` line perl gives "Can't locate M.pm". Without both lines it is a syntax error near "g 1".
- §3.2: each of these holds on 5.42.0:
  - after `use Carp ()`, `Carp::` holds 31 defined subs;
  - `use Scalar::Util (); List::Util::max 1, 2;` compiles, and `List::Util::max 1, 2;` alone does not;
  - `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles;
  - `*{"M::$x"}` with `$x = "X::y"` defines `M::X::y`.
- §3.3: TA/TB compiles with `-Ilib`, and `h 1, 2;` alone does not. I also checked that a module's `UNITCHECK` defining `main::uh` makes `use UC; uh 1, 2;` compile.
- §3.1's implicit calls:
  - a `DESTROY` run when a `BEGIN` scope ends, and an `overload::constant` handler, each define a sub that a later parse uses;
  - a `MODIFY_SCALAR_ATTRIBUTES` handler runs at compile time for `our $x :Foo`;
  - a `MODIFY_CODE_ATTRIBUTES` handler runs at compile time for `sub z :Foo`.
- Goal inputs: `$main::{PI} = \3` deparses `PI + 1` to `4`. `sub f($) {1} BEGIN { delete $main::{f} } f 1, 2;` is a syntax error.
- The code:
  - the loader is 3,790 non-test lines;
  - `exports.go` gives "does not export X, so it is not imported" only when `!facts.Dynamic`;
  - `mayDefine` matches only a string eval, `do FILE`, `*{`, and a `require` or `import` that is not its statement's own;
  - at a loaded file's top level, only an unread glob assignment counts as a reason (`stmtReader.read`: `why != "" && (begin || glob)`);
  - `UNITCHECK` blocks are not read at all (`laterPhasers`);
  - an unrecorded qualified name keeps every reading in `resolve.lookup`, which is the shortcut A lifts.

## Blocking

### H-B1. `class NAME :isa(BASE)` is a compile-time load that §3.1 leaves out

§3.1 opens with a general definition ("any code perl runs while compiling the file") and then lists what it covers. The list names attributes only through user handlers: "an attribute perl does not define itself". `:isa` is an attribute perl defines, and it `require`s its argument at compile time. Nothing in the list covers it in the analysed file. It is not a `BEGIN`, not a `use` list, not a module's top level and not a handler call.

On perl 5.42.0, with `lib/IsaBase.pm` holding `class IsaBase {} *main::ib = sub {1};`:

```
perl -Ilib -c -e 'use v5.38; use experimental "class"; class Kid :isa(IsaBase) {} package main; ib 1, 2;'
-e syntax OK
perl -c -e 'use v5.38; use experimental "class"; class K2 :isa(NoSuchBase) {}'
Can't locate NoSuchBase.pm in @INC ... BEGIN failed--compilation aborted at -e line 1.
```

The loader at origin/pu has no handling of `:isa`. Searching `internal/chart/load` for `:isa` and `"isa"` finds nothing, and `stmtReader.statement` passes `bare_statement_class_declaration` over with no reason.

A builder who follows the list gets two things wrong against perl:
- `ib 1, 2` has no gap, and `ib` is read as undeclared;
- `K2` is accepted where perl refuses it with "Can't locate".

That breaks the amendment's own anti-goal, "Compile-time code that is neither evaluated nor allow-listed, and gives no gap". It also breaks §5.2a's "Can't locate" rule. It matters in practice: chalk's `lib/` has 342 `class ... :isa(...)` declarations across its 224 files.

**Fix:** add to §3.1's list: "a `class` declaration's `:isa(BASE)`, which requires `BASE` as `require` does, in the analysed file as well as in a module". Name it among eb47's statements in §4, and add it to the goal routes. More generally, the list should say that it is not exhaustive and that the opening definition governs.

## Residual

### H-R1. "One gap per module" contradicts the `Dynamic` gap it claims to be

§3.3 says a module's unknown writes give "one gap together", at the `use` through which the module was loaded, and that "that gap is the module-wide `Dynamic` gap §3.4 keeps". The goal row adds "no more gaps than §3.3 says: ... one per module". Two things in the code disagree.

- **`Dynamic` gives a gap at every `use`.** `session.use` emits `unread("", ... "may define subs in its caller ...")` on every `use M` of a `Dynamic` module, not only on the use that loaded it. So `use M; use M qw(x);` gives two gaps. A test of the goal row that uses a module twice fails if the builder makes the module `Dynamic` as §3.4 says.
- **For TA/TB, `Dynamic` puts the gap in the wrong place.** TB's `Dynamic` gap lands at TA's own `use TB`, inside TA's scope, not at the file's `use TA`. The route that actually reaches the file is `define`: TB's `subGaps` go into TA's `defGaps`, then into TA's `subGaps`, and appear at the file's first `use TA`. But that changes TA's `Facts`, since `subGaps` is a field of them. §3.4 says "a package opened by another module's write does not change this module's `Facts`".

The two also run on different schedules: a module's `import` runs once per `use`, and its top level runs once. §3.2 already treats an unread `import` as "an unbounded unknown write at that call", one per call.

**Fix:** state two gaps:
- the top-level gap, once, at the use that loaded the module, carried by `subGaps`/`define`;
- the import gap, per `use`, which is the `Dynamic` gap.

Then reword §3.4's `Facts` sentence to allow `subGaps` to carry a nested module's gap.

A builder can proceed with either reading, and neither yields a wrong fact without a gap, which is why this is residual.

### H-R2. §3.2's open-package definitions do not partition, and the literal one gives a wrong fact

"Closed" is defined as "every statement that could write it has been evaluated or allow-listed". The `.tpm`-load rule opens only packages that "evaluated code has not written, and no `.tpm` declares". A package that evaluated code wrote and that a `.tpm` load also writes is therefore neither open nor closed.

On 5.42.0, `BEGIN { *List::Util::foo = sub {1} } use Scalar::Util (); List::Util::max 1, 2;` compiles, and so does the same file with `sub List::Util::foo {1}` in place of the `BEGIN` block. Under the literal rule, `List::Util` is not open, so `List::Util::max` gets no read-side gap. Once A lifts the qualified-name shortcut, it is read as undeclared with no gap.

**Fix:** "every package not closed is open", using the closed definition. The input is rare.

### H-R3. The read-side gap's placement and count are not specified for every case

§3.3 places the read-side gap "at the analysed file's `use` of the `.tpm`-backed module that opened the package". Two cases are left open.

- **Nested `.tpm` load.** A `.tpm` module loaded only through a module read from source has no such `use` in the analysed file. On 5.42.0, with `lib/Foo.pm` holding `use Scalar::Util ();`, the file `use Foo; List::Util::max 1, 2;` compiles. The gap should go at the file's `use` through which the `.tpm` load happened, the same wording §3.3 uses for module writes.
- **Count.** Whether the gap is one per read, per name or per package is unstated. It is not covered by the goal row's "no more gaps than" either.

Separately, §5.2a and §4 do not name the issue that lifts `resolve`'s shortcut for qualified names. The read-side gap means nothing while that shortcut keeps every reading, so the order of the two should be stated.

### H-R4. `UNITCHECK` in the analysed file, and `my` attributes, are not compile-time code that can change the parse

These two cases give gaps where perl's parse cannot change. They are over-reports, not wrong facts.

- **`UNITCHECK` in the analysed file.** On 5.42.0, `UNITCHECK { *main::u = sub {1} } u 1, 2;` is a syntax error. The block runs after the file has been compiled. In a module it does matter, because it runs before `import`, as checked above.
- **`my` declarations.** §3.1 says an attribute handler "is called wherever a sub or variable declaration carries an attribute". On 5.42.0 that is true for `sub` and `our` but not for `my`. A `MODIFY_SCALAR_ATTRIBUTES` that defines `main::q2` leaves `my $y :Foo; q2 1, 2;` a syntax error. The `my` attribute is applied at run time.

**Fix:** "`UNITCHECK` in a module", and "a sub or `our` declaration".

### H-R5. "Each later call perl makes to it" cannot be located for `%SIG` and `DESTROY`

§3.2 makes each later call to an unread helper an unbounded write "at that call". For `MODIFY_*_ATTRIBUTES`, `CORE::GLOBAL::*` and `import`, the loader can find the call sites. For `%SIG` it cannot. On 5.42.0, `BEGIN { $SIG{__WARN__} = sub { *main::z = sub {1} } } use warnings; my $x = 1; my $x = 2; z 1, 2;` compiles: perl's own compile-time "masks earlier declaration" warning calls the handler. `DESTROY` is called wherever a compile-time value is freed, which the loader also cannot find.

A builder cannot apply "at that call" to either, and will fall back to something. **Fix:** say that for `%SIG` and `DESTROY` the install itself is an unbounded write, with its gap at the install.

### H-R6. "No package separator" should name `'` as well as `::`

On 5.42.0, `*{"M::$x"} = sub {1}` with `$x = "X'y"` defines `M::X::y`, and it does so under `use v5.42` as well. A builder reading "package separator" as `::` alone would wrongly confine such a write to `M`.

### H-R7. G5 lists no cause for gaps at statements other than `use`

The amendment says the new gaps are "diagnostics `psc` gains under G5". G5's list of permitted changes says "where a `use` gains §5.2a's diagnostic". The amendment adds gaps that are not at a `use`:
- at a `BEGIN` statement's write;
- at `sub z :Foo` and `our $x :Foo`;
- at `class ... :isa`, after H-B1.

§5.2a's mention of `BEGIN` blocks covers the first by a reasonable reading, but not the declarations. Before a golden changes for one of these, the amendment should say that it treats them as §5.2a diagnostics under G5, or a careful builder will stop.

### H-R8. §6's count depends on how `class`/`field`/`method` are classified, and the amendment is silent on them

Two facts set the scale:
- 201 of chalk's 224 `.pm` files use `class` or a `use v5.38`-and-later bundle;
- 98 files use `field ... :reader`, which defines an accessor sub at compile time (on 5.42.0, `defined &Cx::v` holds after `field $v :reader`).

The loader at origin/pu passes class and field declarations over with no reason. Under the rule they are either evaluated, with the reader subs, `new` and the methods recorded, or they are unknown writes to their own package. In the second case most of chalk becomes `Dynamic`, gets a gap at every `use`, and loses "does not export". The amendment should say they are evaluated. That is also what §5.2a's "every sub it defines" already requires. Otherwise §6's count, and so eb47's criteria under G1, cannot be settled.

### Minor inaccuracies in §1.2

- `forestReader` is declared in `forest.go`. `begin.go` holds `stmtReader`, which reads statements.
- An `@EXPORT` push is not evaluated. `packageFacts` marks a same-file `%INC` package `Dynamic` for it. In a module's `BEGIN` block, `push @EXPORT, 'f'` matches nothing in `expression` or `mayDefine` and is passed over silently.

Neither changes what a builder must build.

## Conflicts with rulings

None found.
- The amendment flags its extension of "Gap until RD retires (Recommended)" to definitions as the orchestrator's proposal.
- The "Can't locate" exception applies the accepted rule that a module not found while `@INC` is not known in full is a loader gap. It is consistent with "It should follow Perl" and "Follow Perl: read %INC writes (Recommended)".
- Keeping `Dynamic` and `Opaque` matches the option ruled "Rule now, model later (Recommended)".
