# Round 6, fresh reader J

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 7 (`08e69cf4`), amending §5.2a of `2026-12-13-chart-consumer-api-design.md`.
**Checked against:** perl 5.42.0 on PATH; `internal/chart/load` and `internal/chart/forest/resolve.go` at origin/pu `0e7904a1`; rulings.md through "The amendment's direction after round 1".
**Read before writing:** the amendment, the accepted design, rulings.md. The ledger and other round reports were not read.

**Verdict: modify.** The direction holds and matches the ruling. Two findings are blocking: a builder following the text would get perl wrong and give no gap. Each needs a sentence or two, not a rethink.

## Claims verified on perl 5.42.0

Each of these holds as the amendment states it:
- §1.1's `M`/`g` example. It compiles and deparses `g 1, 2`. Without the `BEGIN` line perl stops with "Can't locate M.pm". Without both lines it is a syntax error near "g 1".
- §3.1 `UNITCHECK`:
  - in the analysed file, `uu 1, 2` is a syntax error;
  - in a module (`UC.pm`), the sub it defines is callable after `use UC`.
- §3.1 `class :isa`:
  - `NoSuchBase` fails with "Can't locate";
  - `IsaBase::ib` is callable;
  - names that `import` defines are not;
  - a plain package is "Class :isa attribute requires a class";
  - a base already defined in the file loads nothing.
- §3.1 attribute handlers. `our $x :Foo`, a named sub, an anonymous sub (closure or not) and `my sub` all define `ma` at compile time. `my $x :Foo` and `state $x :Foo` do not.
- §3.1 implicit calls:
  - a `DESTROY` at the end of a `BEGIN` scope;
  - a `%^H` value's `DESTROY` at the end of a block;
  - an `overload::constant` handler.

  Each defines a sub that a later parse sees.
- §3.2 examples:
  - `CORE::GLOBAL::require`;
  - `UNIVERSAL::import`;
  - the `$SIG{__WARN__}` example;
  - `*{"M::$x"}` with `$x` holding a separator.
- §3.2 `.tpm` examples:
  - `use Carp ()` leaves 31 subs in `Carp::`;
  - `use Scalar::Util (); List::Util::max 1, 2;` compiles, and the line alone does not;
  - the `bytes::mine` / `Data::Dumper` pair behaves as stated.
- §3.3: `use TA; h 1, 2;` through `TB`'s string `eval` compiles.
- §5 goal row: `BEGIN { eval q{unshift @INC, "lib"} } use Foo;` compiles.
- Code claims:
  - `mayDefine` is the deny-list (`begin.go`);
  - `exports.go` gives "does not export X" only when the module is not `Dynamic` (`if !quiet && !facts.Dynamic`);
  - `Decl.PrototypeKnown` exists, so "declared with an unknown prototype" (§3.2, `BEGIN { *f = $x }`) is what the loader does today. In resolve it keeps every reading (`unknown`), so perl's reading survives whether `$x` turns out to hold code or not. I checked both cases.

## Blocking

### J1. `VERSION`, and `AUTOLOAD` standing in for `DESTROY`, are implicit compile-time calls the text omits

**What the text says.** §3.1 lists the code perl runs while compiling. §3.2 lists the "names perl calls later". Neither list names `VERSION`. §3.1 even describes `:isa(BASE VER)` as only "a `VERSION` check". But perl calls the user's `VERSION` method:

```
# v/VM.pm: package VM; our $VERSION = 1; sub VERSION { *main::v = sub {1}; 1 } 1;
perl -Iv -c -e 'use VM 1; v 1, 2;'      # syntax OK
perl -Iv -c -e 'use VM; v 1, 2;'        # compilation errors
perl -c -e 'BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 1 } } use strict 1; w 1, 2;'   # syntax OK
# w/VB.pm: class VB { sub VERSION { *main::vv = sub {1}; 1 } }
perl -Iw -c -e 'use v5.38; use experimental "class"; class Kid :isa(VB 1) {} vv 1, 2;'   # syntax OK
```

**What a builder would build.** They would follow the lists:
- `*UNIVERSAL::VERSION = sub {...}` is a literal glob assignment of an anonymous sub. `begin.go` already evaluates that form (`anonSub`), and §3.2 does not list the name, so the write is evaluated and gives no gap.
- `VM`'s `sub VERSION` is a sub statement, and nothing marks its body as compile-time code.

In both cases the loader states that `v` and `w` are undeclared, and gives no gap. perl compiles the file. That hits the anti-goal "compile-time code … neither evaluated nor allow-listed, and gives no gap". §3.1's "not exhaustive" disclaimer does not save it: a case missing from the list is exactly what a builder does not build.

**`AUTOLOAD` has the same problem.** §3.2 makes a write to `DESTROY` an unbounded unknown write, because perl calls it at points the loader cannot locate. perl calls `AUTOLOAD` in `DESTROY`'s place:

```
perl -c -e 'BEGIN { *O::AUTOLOAD = sub { *main::d = sub {1} } } BEGIN { my $o = bless {}, "O" } d 1, 2;'   # syntax OK
```

A builder who allow-lists `my $o = bless …` would give no gap here. A bare `bless` calls no user code itself, so allow-listing it is plausible. (`AUTOLOAD` is not called for a missing `import`: I checked, and none of those cases compiled.)

**Fix.**
- In §3.1, add "the `VERSION` method that `use M VERSION` and `:isa(BASE VERSION)` call".
- In §3.2's list, add `VERSION`, including `UNIVERSAL::VERSION` and one reached through `@ISA`.
- Put `AUTOLOAD` beside `DESTROY` in §3.2's exception.
- Add the three cases above to §5's goal rows.

### J2. Packages perl fills before the file's first statement count as "closed"

**What the text says.** §3.2 says a package is closed "when every statement that could write it has been evaluated or allow-listed". §3.3 then gives no gap for an unrecorded name read from a closed package.

**What perl does.** perl populates `UNIVERSAL::`, `utf8::`, `re::`, `version::` and others at start-up. No statement in the file writes them, so under the text they are closed and empty:

```
perl -c -e 'UNIVERSAL::isa 1, 2;'   # syntax OK
perl -c -e 'utf8::upgrade 1, 2;'    # syntax OK
perl -c -e 're::is_regexp 1, 2;'    # syntax OK
perl -c -e 'version::qv 1, 2;'      # syntax OK
perl -c -e 'Nope::f 1, 2;'          # compilation errors
perl -MO=Deparse -e 'my $s; utf8::encode $s;'   # utf8::encode($s);
perl -MO=Deparse -e 'my $s; Foo::enc $s;'       # $s->Foo::enc;
```

**What the loader has.** Nothing on origin/pu records these subs:
- `CORE.tpm` declares only `package CORE`;
- `git grep 'UNIVERSAL::isa\|"utf8::'` under `internal/chart` finds nothing;
- `lex.go`'s `startStashes` names stashes, not subs.

**What a builder would build.** A lifts resolve's shortcut that keeps every reading of a qualified name (`resolve.go`, `lookup`). From then on, `utf8::encode $s` reads as the method call `$s->utf8::encode`, with no gap. perl reads it as a function call. A builder following the closed/open definition builds exactly this: a silent wrong reading, and a G1 risk.

**Fix.** Say that perl's start-up stashes are open from the first statement, or that they are seeded from a list of what perl defines in them. Either is one sentence.

## Residual

**J3. Pragmas the loader models in code.** These are `strict` and `warnings` (`tpm.Pragmas`, `quietPragmas`), plus `constant`, `if`, `lib` and `parent`. They are neither `.tpm`-backed nor clearly "read from source". The rule still reaches them in two ways:
- **No perl resolved** (the e2e harness, and many `psc` runs). `strict.pm` is not found, and `quiet` suppresses any diagnostic today. Under the rule, its unread top level is compile-time code that is neither evaluated nor allow-listed. So every `use strict` and every `use warnings` must give a gap (anti-goal 1).
- **Perl resolved.** `session.module` parses `strict.pm` and `warnings.pm` from perl's lib. Their `BEGIN` and top-level statements include `die sprintf … if …`, hash assignments and `$bits |= $_ for values %bitmask`. Each gives a gap unless the allow-list covers it. An unbounded unknown write would also suspend "Can't locate" for the rest of the file (§3.3).

perl does define names in these packages: `use strict; strict::bits 1, 2;` and `use warnings; warnings::enabled 1, 2;` compile, and neither compiles without its `use`. Chalk's `use v5.40` loads nothing (`%INC` is empty), so chalk does not feel this. T1-style files with explicit `use strict; use warnings` do. State which way pragmas go, and count them in §6.

**J4. Where the gap goes when a module is loaded without a `use`.** §3.3 places the module gap, and the first-`.tpm`-use point, at "the analysed file's `use` … through which the module was loaded". eb47 adds two loads that have no `use`:
- `class K :isa(BASE)`: 143 of chalk's 224 `lib/` files use `:isa`;
- `BEGIN { require M }`.

The existing `loadEffect` places its gap at the `BEGIN` block's end, which suggests an analogue. eb47's refinement can name the place.

**J5. Two analysed-file diagnostics overlap.** "One gap per unknown write … at the write" overlaps the existing `BEGIN` "not read" diagnostic. That diagnostic is one `Unread{Module: "BEGIN"}` per block at the block's end, plus `Skipped`, with the reasons joined. Keeping it breaks goal 1's count. Replacing it contradicts §3.4's "No other diagnostic is removed". Say that the per-write gap replaces it.

**J6. "Package separator" in §3.2 must include `'`.** On 5.42.0, `*{"M::$x"}` with `$x = "X'y"` defines `M::X::y`, even under `use v5.42`.

**J7. The read-side gap (§3.3, last paragraph) leaves two things open:**
- whether it gives one gap per read or one per opening `use`;
- why it covers only qualified names. `main` is open too, so `main::foo` gives a gap and `foo` does not.

Either can be settled in the issue.

**J8. `CORE::GLOBAL::X` also changes how the builtin `X` parses.** perl reads the global stash for it (toke.c `yyl_secondclass_keyword`):

```
perl -MO=Deparse -e 'BEGIN { *CORE::GLOBAL::sleep = sub (;$$) {1} } my @a = (sleep 1, 2);'
# my(@a) = &CORE::GLOBAL::sleep(1, 2);
```

§3.2 treats these names only as names perl calls later. A write whose sub the loader reads is "evaluated", but nothing applies its effect on the parse. T1 has about 48 such sites, excluded from the TDT comparison (`overrides.txt`, "Exclude from comparison"). Under §3.1's "cannot fully evaluate", this should be an unknown write at the write. Say so.

Relatedly, the "Can't locate" exception covers only an *unread* `CORE::GLOBAL::require`. A builder who counts `sub {1}` as read must model it as the override for `use Nonexistent` to stay perl's fact. The simpler reading, that any write to it suspends "Can't locate", should be stated.

**J9. Wording:**
- `forestReader` is defined in `forest.go`; `begin.go` holds `stmtReader`, `mayDefine` and the rest (§1.2).
- §3.4's list of today's `Dynamic` sources leaves out a module's own `import` and a base other than `Exporter`. The operative claim, "every source … stays", is true.

## Rulings

I found no conflict:
- The amendment keeps module-wide `Dynamic` and `Opaque`, as "Rule now, model later (Recommended)" offered.
- It keeps "Build it as if Unread brings nothing".
- It labels the extension of "Gap until RD retires (Recommended)" to definitions as the orchestrator's proposal, which is honest.
- A read-side gap does not change how a name reads, so a `.tpm` still governs facts.
