# Round 5, participant I (fresh reader)

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 6 (`d4a3d190`), against
`2026-12-13-chart-consumer-api-design.md` §5.2a and §3, the rulings in
`docs/assessments/chart-precedence-v2/rulings.md`, the loader at `origin/pu` (`internal/chart/load`, 3,790 non-test
lines, matching §2's figure), issue `01a27252-eb47`, and perl 5.42.0. I did not read the ledger or any earlier round
report before writing this.

**Verdict: modify.** The direction holds and follows "Rule now, model later (Recommended)". Most claims about perl and
about the code check out (list at the end). Three places would lead a builder who follows the text to build something
wrong against perl. Each needs a sentence or two to fix, and none changes the direction.

## Blocking

### I1. `class :isa(BASE)` is not "a module load like a `use`"

§3.1 says `:isa(BASE)` "loads `BASE` as `use BASE` would" and "is a module load like a `use`, under the same rule". §4
puts it into eb47. On perl 5.42.0 it differs from `use BASE` in two ways, and following the text gets both wrong:

- **No `import`.** With `lib4/Imp.pm` = `class Imp; sub import { *{caller()."::imp"} = sub {1} } 1;`:
  - `use Imp; imp 1, 2;` compiles.
  - `class Kid :isa(Imp) {} imp 1, 2;` is a syntax error.
  - `class Kid :isa(Imp) {} Kid::imp 1, 2;` is a syntax error too.

  A builder who reuses the loader's `use` path would import `imp`. That is a fact perl does not have, and no gap goes
  with it.
- **No load when BASE is already a class.** `class IsaB { } class Kid :isa(IsaB) {}` compiles with no `IsaB.pm`
  anywhere. "As `use BASE` would" gives "Can't locate IsaB.pm", which refuses a file perl compiles. `use` always
  requires the module; the loader only skips that when a same-file `%INC` write covers it (`locate`).

Two more facts the builder needs. A version argument runs a version check:
`class Kid :isa(Imp 99) {}` fails with "Imp does not define $Imp::VERSION--version check failed". And a BASE that loads
but is not a class is perl's error: `:isa(Plain)` fails with "Class :isa attribute requires a class but "Plain" is not
one". For the same reason, the goal row's fixture `IsaBase.pm` has to declare `class IsaBase`. A plain package defining
`ib` makes perl refuse the file.

**Fix:** "`:isa(BASE)` requires BASE as `require BASE` would, with no `import`, and only when no class BASE exists yet.
`:isa(BASE VERSION)` also calls `BASE->VERSION`."

### I2. `UNITCHECK` in the analysed file runs after the file is parsed

§3.1 lists "a `BEGIN` or `UNITCHECK` block's body" together, and §1.1 says such code leaves state "the rest of the file
is parsed against". That holds for a `UNITCHECK` in a **module**. Perl runs it when the module's compilation unit ends,
which is during the `use`. On 5.42.0, `lib5/UC.pm` = `UNITCHECK { *main::uc = sub {1} }`, and `use UC; uc 1, 2;`
compiles.

It does not hold in the **analysed file**. Perl runs that block after the whole file has compiled, so it reaches
nothing later in the same file: `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` is a syntax error. The amendment does not
say where an evaluated effect applies. The loader today applies a `BEGIN` block's effects from the block's end
(`session.begin`, `blk.end`). A builder who extends that to `UNITCHECK`, which is the natural reading, would declare
`uu` and accept a call that perl refuses.

**Fix:** "A `UNITCHECK` body applies at the end of its compilation unit. In a module that is the `use` that loads it.
In the analysed file it changes nothing the file's own parse reads."

### I3. The `.tpm` open-package rule leaves out packages perl writes, including in the amendment's own goal case

§3.2: "after the first `use` of a `.tpm`-backed module, every package that evaluated code has not written, and no
`.tpm` declares, is open as well". Both exclusions let a wrong fact through with no gap.

- **"that evaluated code has not written".** If evaluated code has written a package, a `.tpm` module's real load can
  still add subs to it. On 5.42.0:
  - `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles.
  - Without the `use`, it is a syntax error.

  The `BEGIN` glob is a literal assignment the loader evaluates (`globEffect`). So `bytes` is excluded from the clause.
  `bytes` has no `.tpm` and is not in `tpm.Pragmas`. The read of `bytes::import` then gives no gap, and perl's call
  reading is missing.

  The clause also contradicts §3.2's own definition: "closed when every statement that could write it has been
  evaluated or allow-listed". Data::Dumper's load is neither evaluated nor allow-listed, so by that definition `bytes`
  is open. A builder cannot follow both texts.
- **"no `.tpm` declares".** In the accepted design, "a `.tpm` declares it" means that a `.tpm` exists for the module:
  §5.2a, "located if its `.pm` is found there or a `.tpm` declares it", which is what `session.locate` does through
  `s.module`. `internal/parse/declarations/List/Util.tpm` exists. Read in that sense, `List::Util` is excluded here. It
  is "backed by a `.tpm`" only if "backed" also means "exists". In that case its gap goes "at the analysed file's `use`
  of the `.tpm`-backed module that opened the package", and in `use Scalar::Util (); List::Util::max 1, 2;` there is no
  such `use` of `List::Util`.

  So on the amendment's own goal input, a builder either gives no gap (a wrong fact: perl 5.42.0 compiles it) or has
  nowhere to put the gap. It works only under an unstated reading, "no `.tpm` the load has read declares".

**Fix:** state that after the first `.tpm`-backed load, every package is open, written or not, except those whose
facts come from a `.tpm` the load has read. Define "backed by a `.tpm`" as "loaded from its `.tpm`". Put the read gap
at the first `.tpm`-backed load before the read, at the analysed file's `use` that leads to that load.

## Should fix (not blocking under the severity rule)

**I4. An evaluated `CORE::GLOBAL::NAME` write changes how `NAME` parses.** §3.2 treats `CORE::GLOBAL::*` only as a name
perl calls later, which becomes unknown only "with a sub the loader does not read". On 5.42.0, after
`BEGIN { *CORE::GLOBAL::time = sub ($) { 1 } }`:

- `print time + 1` deparses as `&CORE::GLOBAL::time(1)`; without the override it is `time + 1`.
- `time 1, 2;` compiles; without the override it does not.

The loader evaluates that glob (an `anonSub` target), and nothing under `internal/chart` reads `CORE::GLOBAL` when it
parses a builtin. The result is a wrong reading with no gap, from a statement the rule calls evaluated. T1 has real
cases of this (`internal/chart/testdata/tdt/overrides.txt`: `core_global_additional_overrides.t`,
`core_global_dynamic_goto.t`).

This is not blocking because the amendment does not make it worse. It is also arguably covered by §3.1's "recognises
but cannot fully evaluate". The amendment should still say so: "a write to `CORE::GLOBAL::NAME` writes unknown for
`NAME`'s parse, at the write, until `resolve` reads overrides".

**I5. `VERSION` is a name perl calls during the compile.** On 5.42.0:

- `BEGIN { *UNIVERSAL::VERSION = sub { *main::v = sub {1}; 1 } } BEGIN { $INC{"Q.pm"}=1 } use Q 1.0; v 1, 2;` compiles.
- So does `package Q; sub VERSION { *main::w = sub {1}; 1 } ... use Q 1.0; w 1, 2;`.

§3.1's list says it is not exhaustive, but §3.2's list of names perl calls does not say that, and `use M VERSION` reads
as a `use` the loader evaluates. Add `VERSION` (and `UNIVERSAL::VERSION`) to §3.2. Since `use` silently skips a missing
`import`, `AUTOLOAD` is correctly left out: `sub AUTOLOAD` is not called for `use Q`, as observed.

**I6. "Package separator" includes `'` on 5.42.0.** `BEGIN { my $x = "X'y"; *{"M::$x"} = sub {1} } M::X::y 1, 2;`
compiles and creates `M::X::`. §3.2's confinement test should name both separators. The damage is limited: every
unknown write in the analysed file gives its gap whatever it reaches, so a wrong confinement costs only Dynamic and the
read-side gaps.

## Residual (eb47's issue or refinement can settle these)

- **R1. "One gap per module" against today's channels.**
  - `session.define` gives one `Unread` per `subGaps` reason, not one per module.
  - The tagger's hint gaps are per `use` and per flag (`gap.flag`).
  - An `import`'s writes recur at every `use`, while a module's top level runs once (`e.ran`).
  - `session.begin` gives one gap per `BEGIN` block, not one per write.

  §3.3 and the goal row "no more gaps than §3.3 says" need a statement of which of these are merged and whether a
  second `use M` repeats the gap. §3.4's "No other diagnostic is removed" should say that merging counts as not
  removing.
- **R2. Gap positions for loads that are not a `use` or `no`.** These are `BEGIN { require M }` (commit `3d1a216e`
  already puts the gap at the block) and `class :isa`. §3.3 names only "the `use` or `no`".
- **R3. §6 is still open.** An accepted decision should not carry "open for assessment". Say instead that eb47
  measures the count, and that a gap costing an oracle site is a stop under §5.2a. Also say that this amendment gives
  no way to declare a `.tpm` package closed.

  As written, §6's link from the count to G1 is misleading. These gaps change no fact (§3.3, "as if the write brought
  nothing"), so they can cost an oracle site only where the existing "taken as absent" already did.
- **R4. The read-side gap's shape.**
  - It covers qualified names only, while §3.2 opens every package, `main` included. Say that unqualified names are
    deliberately out.
  - Say whether it fires once per read or once per name.
  - `forest.Scope` has no package-status field and no diagnostic channel. `resolve` returns an `int`. Both have to be
    added; that is the builder's call, but name it.
  - The volume is high. Chalk's class-name sites (812 of them, §2 of the design) under any file that uses `Carp` or
    `Scalar::Util` become gaps wherever the package prefix holds no sub that evaluated code recorded.
- **R5. Goal inputs.** `$main::{PI} = \3` and `delete $main::{f}` need `BEGIN { }`. At top level they run at run time
  and leave nothing to check. Fix `IsaBase.pm` as in I1. "With a `MODIFY_SCALAR_ATTRIBUTES` in scope" should say "in
  the declaring package or its `@ISA`", because method lookup is not lexical scope.
- **R6. "May call user code implicitly" needs an operational reading.** Without one, any expression that reads a
  variable could be tied or overloaded, and the allow-list is close to empty. Both readings are safe against perl; one
  is far noisier. A workable statement: a value can be tied or overloaded only through code the loader did not
  evaluate, and that code has already written unknown.
- **R7. G5's permitted change says "where a `use` gains" a diagnostic.** The rule adds gaps at `BEGIN` blocks, at
  attributed declarations and at `class` statements. The loader already places `BEGIN` gaps at `blk.end`, so there is
  precedent. Say so rather than "every goal row unchanged".
- **R8. Dynamic sources.** §3.4's list of today's Dynamic sources leaves out a module's own `import` and a base other
  than Exporter (`noteBase`). "Every source … stays" covers them, but the list reads as complete.
- **R9. `DESTROY`.** Say whether a `sub DESTROY` declaration counts as "a write of any sub" to it. Either reading is
  safe. If it counts, every class with a `DESTROY` becomes Dynamic.

## Claims checked and found true

All of these were observed on perl 5.42.0 or read on `origin/pu`.

- **§1.1:** with the `BEGIN` line, `g 1, 2` deparses as a list-operator call. Without it, "Can't locate M.pm".
  Without the `use` as well, a syntax error near "g 1".
- **Attribute handlers:**
  - An attribute on `our $x`, `our @x`, a named sub, a lexical sub (`my sub q1 :Foo`) or an anonymous sub runs the
    handler at compile time and defines the sub.
  - `my $x :Foo` leaves `ma 1, 2` a syntax error.
  - A handler declared with `sub` works without a `BEGIN`, in the file and in a module (`use AT; at 1, 2;`).
- **Other implicit calls:**
  - `DESTROY` at a `BEGIN` scope's end defines a sub.
  - A `%^H` value's `DESTROY` at the end of the block's scope defines a sub.
  - An `overload::constant` handler defines a sub.
  - An `import` reached through `@ISA` defines a sub.
  - `*UNIVERSAL::import` defines a sub.
- **Routes in §3.2 and the goal rows:**
  - `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles.
  - The `$SIG{__WARN__}` example compiles, and is a syntax error without the handler.
  - The `TA`/`TB` example compiles.
  - `use Scalar::Util (); List::Util::max 1, 2;` compiles, and is a syntax error alone.
  - `*{"M::$x"}` with `$x = "X::y"` defines `M::X::y`.
  - `BEGIN { eval q{unshift @INC, "lib2"} } use Foo;` compiles.
  - `class K2 :isa(NoSuchBase) {}` gives "Can't locate NoSuchBase.pm".
- **Carp:** `Carp::` holds 31 subs after `use Carp ()`. `Carp.tpm` declares 6 names.
- **Code claims:**
  - `forestReader` and `mayDefine` are in `begin.go`, and the import reader (`tagger`) is in `hints.go`.
  - At a loaded file's top level, only an unread glob assignment is a reason (`stmtReader.read`).
  - `exports.go` gives "does not export X" only when not `Dynamic`. `Dynamic` changes diagnostics, not imports
    (`importsFrom`).
  - The definition gap text is "M may define a sub that is not read", and it reaches the outer `use` through
    `subGaps` and `defGaps`.
  - `testdata/rd-differences.txt` exists.
  - `strict`, `warnings`, `feature` and `lib` are native and not `.tpm`-backed, so `use strict` does not trigger the
    `.tpm` open rule.

Not checked: the history in §1.3 (which review gates found what), and §2's figure of about 3,288 lines touched.
