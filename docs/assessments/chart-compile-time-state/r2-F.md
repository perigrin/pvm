# Round 2, participant F: can eb47 be built from revision 3, and would it be correct against perl?

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 3 at `104d1300`. Read against the
accepted design's §5.2a and goal rows, the last entry in `rulings.md` ("Rule now, model later (Recommended)"), the
loader at `origin/pu` (`internal/chart/load`), and issues eb47 (`01a27252-eb47`) and eb70 (`01a27252-eb70`) on the
chain. Every perl claim below was observed on perl 5.42.0. I did not read the ledger or the round-1 reports.

**Verdict: modify.** The direction matches the ruling, and the rule in §3.1 is the right shape. But a builder cannot
take eb47 from this text without coming back to perigrin. §3.3 contradicts the goals on when a gap is given. One goal
cannot be met in eb47 because of where the chain puts the reads. And four parts of §3.1 and §3.2, applied as
written, produce wrong facts that perl contradicts, which is this amendment's own anti-goal.

## Claims checked and found true

- §1.1's example: it compiles and deparses as `g 1, 2;`. Without the `BEGIN` line, perl stops with "Can't locate
  M.pm". Without that line and the `use`, perl gives "syntax error … near "g 1"" at line 3.
- §1.3's eb32 rows: `my $n="M::f1"; *$n = sub {1}` and `BEGIN { if (1) { *b3 = sub {1} } }` define `M::f1` and
  `M::b3`.
- §3.2's Carp figures: after `use Carp ()`, `Carp::` holds 31 defined subs. `Carp.tpm` declares 6 names (`croak`,
  `confess`, `carp`, `cluck`, `longmess`, `shortmess`).
- §3.4 matches the ruling's "Module-wide `Dynamic`/`Opaque` stay until C".

## Blocking

### B1. §3.3 contradicts Goal 1 and Anti-goal 1 on when a gap is given

§3.3 says: "Gaps are reported when a read reaches them." Goal 1 says: "A statement in compile-time code that the
reader neither evaluates nor allow-lists gives a gap." Anti-goal 1 is: "Compile-time code that is neither evaluated nor
allow-listed, and gives no gap."

Take `BEGIN { mystery() }` with nothing after it that reads an unknown. Under §3.3 it gives no gap. Under Goal 1 it
must give one, and under Anti-goal 1 giving none is a failure. The builder has to choose which one to implement and
which one to test. These are two different products: a gap per writer, or a gap only where the unknown matters.

### B2. Goal 3 cannot be met in eb47, because reads of qualified names are settled in eb70

§4 puts the whole rule in eb47. Goal 3 is: "A qualified name read from an open package that the loader has not
recorded gives a gap."

On the chain, qualified-name reads belong to eb70, which eb47 blocks. eb70 is "Settle every maybe in resolve … and
settle sub-ness of qualified names". Its context reads: "lift the shortcut that keeps every reading of a qualified
name". Until eb70 lands, `resolve` keeps every reading of a qualified name, so no read of one reaches the loader's
open/closed status. B1's "when a read reaches them" has the same problem, because the reads are in `resolve`. eb70's
own text says the gap "already sits at the `use`", which fits a gap per writer and not a gap per read.

The amendment needs to say which part lands in eb47 (recording open/closed status and the unknowns) and which in eb70
(reporting gaps on reads), and move Goal 3 to match.

### B3. A recorded name in an open package stays a fact with no gap, and "taken as absent" is undefined for anything but an unrecorded name

§3.2 only makes unrecorded names unknown: "A name read from a closed package that the loader has not recorded is
absent … The same name read from an open package is unknown." It says nothing about a name the loader has recorded.
But an unbounded write can delete or change a recorded sub, and perl then parses differently:

```
perl -c -e 'sub f {} f 1, 2;'                                        # syntax OK
perl -c -e 'sub f {} BEGIN { eval q{delete $main::{f}} } f 1, 2;'    # Number found where operator expected … syntax error
perl -MO=Deparse -e 'sub f {} BEGIN { eval q{no warnings; *f = sub ($) {}} } f 1, 2;'   # &f(1), '???';
```

Read literally, §3.2 makes `f` a fact with no gap in both cases. That is the anti-goal "An unknown that reaches a read
as a fact."

There is a second problem with §3.3's "The name is then taken as absent". "Build it as if Unread brings nothing" means
the state before the unknown write. For a recorded name, that is the recorded fact, not absence. Taking `f` as absent
would make the chart refuse `f 1, 2`, which perl compiles in the common case. The phrase also has no stated meaning
for the other kinds of state the rule covers:
- **Hints.** Does absent mean the hint is off, or as it was before the write? After `use v5.36; BEGIN { eval $s }`,
  "off" would turn `say` off.
- **`%INC`.** Is a module not in `%INC`, so that a later `use` of a missing module is still perl's "Can't locate"
  refusal? Or is it a gap, as the accepted §5.2a treats an `@INC` the loader does not know?

The amendment should state the rule once: an unknown write is applied as if it brought nothing, and every read that
reaches it gives a gap, whether or not the name was recorded.

### B4. The unbounded list leaves out `@INC` and lexically scoped names

§3.1 says the rule covers `@INC` and lexically scoped names. §3.2's list of what an unbounded write reaches names only
packages, hints and `%INC`. perl shows that both omitted kinds are reached:

```
# lib/Foo.pm exists; perl's @INC does not hold lib
perl -c -e 'BEGIN { eval q{unshift @INC, "lib"} } use Foo;'          # syntax OK
perl -c -e 'use Foo;'                                                 # Can't locate Foo.pm

perl -MO=Deparse -e 'BEGIN { eval q{builtin::export_lexically(h => sub {1}); 1} } h 1, 2;'
# CORE::state sub h {…}  h 1, 2;   (without the BEGIN, "h 1, 2" is a syntax error)
```

A builder who follows §3.2's list keeps `@INC` known after the `eval`. The loader would then report "Can't locate"
and refuse a file that perl compiles, which is a wrong refusal, not just a missing gap. An unbounded write must also
make `@INC` unknown, so that a module not found there is a gap, as the accepted §5.2a already rules where `@INC` is
not known. It must also make lexically scoped names in force unknown.

### B5. `*{"M::$x"}` is not confined to package M

§3.2 uses `*{"M::$x"}` as its example of a write confined to one package. It is not confined to M: `$x` can contain
`::` (or `'`), which reaches every package under M.

```
perl -MO=Deparse -e 'BEGIN { my $x = "X::y"; no strict "refs"; *{"M::$x"} = sub {1} } M::X::y 1, 2;'   # M::X::y(1, 2);
perl -c -e 'M::X::y 1, 2;'                                            # Number found where operator expected
```

Applied as written, only M is opened. `M::X::y` is then an unrecorded name in the closed package `M::X`, so it is read
as absent with no gap, which is a wrong fact. The bound is M and every package nested under it.

### B6. §3.1's definition of compile-time code leaves out code perl runs while compiling

§3.1 lists `BEGIN`/`UNITCHECK` bodies, a module's top level, `import`/`unimport`, and the subs they call. Each case
below runs while the file is being compiled, and each makes a later `f 1, 2` parse:

```
perl -MO=Deparse -e 'use Carp do { *main::f = sub {1}; () }; f 1, 2;'                       # f(1, 2);  a use's LIST
perl -c -e 'sub MODIFY_CODE_ATTRIBUTES { *main::f = sub {1}; () } sub h :Foo {} f 1, 2;'     # OK: an attribute handler
perl -c -e 'package D; sub DESTROY { *main::f = sub {1} } package main;
            { BEGIN { my $o = bless [], "D" } } f 1, 2;'                                      # OK: DESTROY at BEGIN's end
perl -c -e 'package D; sub DESTROY { *main::f = sub {1} } package main;
            { BEGIN { $^H{x} = bless [], "D" } } f 1, 2;'                                     # OK: a %^H scope-end hook
perl -MO=Deparse -e 'BEGIN { require overload; overload::constant(integer => sub { *main::f = sub {1}; $_[0] }) }
                     my $x = 5; f 1, 2;'                                                      # f('1', '2');
```

(For contrast: `CHECK { *main::f = … } f 1, 2` is still a syntax error, so leaving out `CHECK` and `INIT` is right.)

None of these is in §3.1's list, so the rule never examines them and they write nothing with no gap. That is
Anti-goal 1. The common cases are a `use`/`no` argument list and `sub … :Attr` (Catalyst-style attributes, and
`attributes`' own handlers). The definition needs these added, or a catch-all for "a sub perl calls implicitly while
compiling" (attribute handlers, `DESTROY`, `%^H` hooks, `overload::constant`) that is unbounded unless the loader
reads it.

### B7. "No existing diagnostic is removed" (§3.4) is false under the rule as written

There are two ways the rule removes or replaces a diagnostic the loader gives today:

- **`Dynamic` suppresses a per-name diagnostic.** In `exports.go`, the per-name `unread` "M does not export X, so it
  is not imported" is guarded by `!facts.Dynamic`, and a `Dynamic` module gets the module-wide "may define subs in its
  caller …" instead. §3.4 makes a module `Dynamic` whenever an unknown write reaches its packages. Every module whose
  top level holds a statement the reader neither evaluates nor allow-lists therefore loses the per-name diagnostic. At
  a loaded file's top level, `stmtReader.read` passes over what `mayDefine` matches today, and the rule turns each of
  those into an unknown, so this will not be rare.
- **Unknown `%INC` can turn refusals into gaps.** If an unknown `%INC` is read as the accepted §5.2a reads an unknown
  `@INC` (a missing module is a gap, not a refusal), then every "Can't locate" refusal after an unbounded write
  becomes a gap. If it is not read that way, see B3.

Either §3.4 says which diagnostics are replaced and why, as G5 requires, or the rule must not do this. As written, the
builder's guardrail contradicts the rule it guards.

## Residual

- **R1. The allow-list has no test for membership.** "Known to leave the state unchanged" is left to the builder,
  form by form, and plausible entries are wrong:
  - `my $o = bless …` in a `BEGIN` runs `DESTROY` (B6).
  - `my $x = f(…)` calls `f`.
  - Whether a call to a `.tpm`-declared or XS sub counts as an "unread helper", and so is unbounded, is not said. If it
    does, any module top level that calls `Scalar::Util::blessed`, `__PACKAGE__->meta->make_immutable` or Moo's `has`
    opens every package.

  State the test: a form is allow-listed only if none of its subexpressions calls a sub (explicitly or implicitly) and
  it writes no state kind in §3.1. Give the first entries (`1;`, `our $VERSION = LITERAL`, `package`, `use`).
- **R2. The list of state kinds leaves out `@ISA`** (inheritance decides which `import` a `use` runs: `noteBase`) and
  package variables such as `$VERSION` (`use M 2.0` is a compile-time die). A builder applying the allow-list test
  could pass `@M::ISA = @computed` as "not one of the listed kinds".
- **R3. How many gaps, and where.** Neither §3.3 nor B1 says whether there is one diagnostic per write or one per read.
  An unbounded write at a module's top level makes every later bareword in every package a candidate. §6 frames the
  count as a G1 question. But under "as if nothing" a gap does not move any reading, so G1 and `oracle-wrong` are
  unaffected. The count bears on G5's diagnostics and on the volume a user sees. Settle that framing before eb47's
  criteria are written. G7 is not mentioned. The cost is probably small, since the statements are already walked, but
  this is not measured.
- **R4. `.tpm` packages being open is left loose.**
  - Is an open `.tpm` package `Dynamic`? §3.4's definition is "an unknown write reaches its own packages", and openness
    here comes from a declaration, not a write. If it is `Dynamic`, every `use` of a `.tpm` module gets the
    module-wide unread (B7).
  - Do `CORE::`, `builtin::` and `UNIVERSAL::` count as `.tpm`-backed?
  - The amendment says this part extends "Gap until RD retires" from hints to definitions as the orchestrator's
    proposal. The accepted §5.2a says "a `.tpm` governs where present". This needs to be accepted explicitly, not
    inherited.
- **R5. `Dynamic` is redefined.** Today it means "may define subs in its caller" (the comment on `Facts`): its own
  `import`, a base other than Exporter, a computed glob. §3.4 says "an unknown write reaches its own packages". These
  differ: a write into the caller only, or a write into the module's own package only. Say that the existing triggers
  stay and that this adds one.
- **R6. "From that point" for a module's top level.** That code runs after the module is compiled, and its effect on
  the importer starts at the end of the `use`. Say that, so the module's own sub bodies are not treated as compiled
  after the write.
- **R7. `*UNIVERSAL::import`.** A literal glob assignment into `UNIVERSAL` reaches every `use` of a package without its
  own `import`. Goal 2 names this case, but §3.2 does not say that writes to `UNIVERSAL` count as unbounded for
  imports. A builder could "evaluate" it as one recorded sub.
- **R8. §1.2's citations.**
  - `forestReader` is in `forest.go`, not `begin.go`. The statement reader in `begin.go` is `stmtReader`.
  - A `mayDefine` match is a gap only in a `BEGIN` block. At a loaded file's top level it is passed over
    (`stmtReader.read`).
  - Other gaps come from guards and from "reads more than one way", not only from `mayDefine`.

## What would make it buildable

1. Pick one meaning for when a gap is given (B1). Split the work between eb47 (record) and eb70 (read), and move Goal 3
   to match (B2).
2. Restate §3.2 and §3.3:
   - an unknown write is applied as if it brought nothing;
   - any read that reaches it, recorded or not, gives a gap (B3);
   - unbounded also covers `@INC` and lexically scoped names (B4);
   - a stash-confined write covers nested packages (B5).
3. Add `use`/`no` argument lists, attribute handlers and implicit calls to §3.1 (B6).
4. Make §3.4 list the diagnostics that are replaced, or bound `Dynamic` so that none is (B7).
