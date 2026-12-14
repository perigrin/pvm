# Consumer-API amendment: compile-time code the loader does not evaluate

**Status:** accepted, 2026-12-14, by crochet:assess fixed point at round 7 on revision 8 (`5917614a`); the outstanding residuals are listed in the minute's "Fixed point" section. Before acceptance: proposed, revision 8. Revision 2 (`c47575d4`) was assessed in round 1, revision 3 (`104d1300`) in round 2 and revision 4 (`f2e62769`) in round 3, revision 5 (`9e747318`) in round 4 and revision 6 (`d4a3d190`) in round 5 and revision 7 (`08e69cf4`) in round 6 (minute: `docs/assessments/chart-compile-time-state.md`). After round 1, perigrin ruled the direction: "Rule now, model later (Recommended)". Revisions 3 to 8 answer the blocking findings of rounds 1 to 6 under that ruling; the ledger maps each finding to its answer.

**Amends:** `2026-12-13-chart-consumer-api-design.md`, accepted at `d261df6d`. Only §5.2a changes. It gains the rule in §3.1 and the open or closed status of a package in §3.2. The section, `Facts` and every goal row are otherwise unchanged. Detection does change, and §3.4 says how.

**Rulings.**
- perigrin asked for the amendment with "Yes, write up the amendment before eb47", after asking "Do we need to pick up some of the compile time MOP from chalk to model application state?"
- He ruled its direction after round 1: "Rule now, model later (Recommended)". The option as offered was the rule now, with per-package open/closed status, folded into eb47 on the existing loader. The full state model is deferred to a later amendment once RD's differentials retire at C (rulings.md, "The amendment's direction after round 1").

Everything below that is not quoted from perigrin or from an earlier ruling is the orchestrator's proposal.

## 1. Why

### 1.1 What perl does

perl runs `use M LIST` as `BEGIN { require M; M->import(LIST) }` the moment the statement is parsed. Code that runs at compile time leaves state behind, and the rest of the file is parsed against it. That state covers:
- package stashes;
- `%INC` and `@INC`;
- the compiling scope's hints;
- lexically scoped names (`my sub`, `our`, `builtin::export_lexically`).

On perl 5.42.0:

```
package M; sub g {1}
package main;
BEGIN { *M::import = sub { no strict "refs"; *{caller()."::g"} = \&M::g }; $INC{"M.pm"} = 1 }
use M;
g 1, 2;
```

This compiles, and `g 1, 2` deparses as a list-operator call. Without the `BEGIN` line, perl stops at the `use` with "Can't locate M.pm in @INC". Without both that line and the `use`, `g 1, 2;` is a syntax error at line 3, near "g 1". A glob assigned at compile time, through a closure, decides whether a later statement parses at all.

### 1.2 What the loader does today

The loader reads compile-time code with a statement reader: `forestReader` in `internal/chart/load/begin.go`, and the import reader in `hints.go`. A statement the reader recognises is evaluated: a literal glob assignment, an `@EXPORT` push, a `feature->import`, an `@INC` edit. A statement it does not recognise is skipped. It counts as a gap only if `mayDefine`, a list of a few token shapes that may define names, matches it. Anything outside that list writes nothing and produces no gap. That makes it a deny-list: unrecognised code is assumed to be harmless.

### 1.3 The evidence: A's review gates

Several of the blocking findings in A's review gates are this default at work. perl changed the state by a statement the reader did not recognise, and the loader stated a fact with no gap:

| issue | statement the reader passed over | perl 5.42.0 | the loader |
|---|---|---|---|
| eadc, round 1 | `BEGIN { push @M::EXPORT, 'f' }` from `main` | imports `f` | imported nothing, no gap |
| eadc, round 2 | `BEGIN { *M::import = sub {...} }` from `main` | imports `f` | imported nothing, no gap |
| eb21, round 1 | a helper's `return` inside `import` | say on | stopped reading; no hint, no gap |
| eb32, round 1 | `my $n="M::f1"; *$n = sub {1}` | defines `M::f1` | nothing, no gap |
| eb32, round 1 | `BEGIN { if (1) { *b3 = sub {1} } }` | defines `M::b3` | nothing, no gap |

Other blocking findings had different causes:
- **Statements the reader recognised but evaluated wrongly:** eb21's `$flag` guard, and eb32's `*a1 = *nosuch`.
- **A question a ruling settled:** Moose.tpm's hints, under "Gap until RD retires (Recommended)".
- **Fixes of other kinds:** wording, `Q'R`, nested quotes, and phasers recorded as subs.

This amendment addresses only the first kind. Each finding of that kind was fixed by teaching the reader one more statement. eb32's review still passes over a top-level string `eval`, a guarded `require` and accessor generators. With the deny-list kept, each is another fact the reader did not earn, found only when a reviewer or a user meets it.

## 2. Approaches

1. **Keep the deny-list, and add statements to it issue by issue.** This costs nothing up front. Every statement the reader does not know remains a silent wrong fact.
2. **Reverse the default (ruled).** In code that runs at compile time, a statement is either evaluated or known to leave the state unchanged, and anything else writes unknown. Each package is marked open or closed. This goes into eb47, on the existing loader and its `Facts`.
3. **Model the whole compile-time state (deferred).** This means one state per load: stashes, `%INC`, `@INC`, hints and lexical names, each entry known, unknown or absent, with a seal at the end of compilation, after chalk's MOP. Round 1 found it touches about 3,288 of the loader's 3,790 non-test lines. It also cannot replace `Facts` while `TestLoaderMatchesRDModuleFacts` compares them with RD, and the accepted design keeps that comparison until C. perigrin's ruling defers it to a later amendment.
4. **Ask perl.** This is ruled out: "Nothing is run" (§5.2a), and `psc` often has no perl to ask.

A test-only check comparing the loader with perl over T1 and chalk was offered alongside approaches 2 and 3. It was not chosen.

## 3. What is decided

### 3.1 The rule

**Compile-time code** is any code perl runs while compiling the file. The lists below name the cases known so far; they are not exhaustive, and a case they miss is still compile-time code. It includes:
- a `BEGIN` block's body;
- a `UNITCHECK` block's body in a module, which runs when that module's compilation ends, before the `use` that loaded it returns. A `UNITCHECK` in the analysed file runs only after the whole file is compiled, so it is not compile-time code for the file's own parse: on 5.42.0, `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` is a syntax error;
- a `use` or `no` statement's argument list;
- a module's top level as it loads;
- an `import` or `unimport` that a `use` or `no` runs;
- a `class` declaration's `:isa(BASE)`. It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. It loads nothing when a class `BASE` is already defined. It never calls `BASE`'s `import`, and a version after `BASE` is a `VERSION` check. On perl 5.42.0:
  - `class K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm";
  - a sub that a class `IsaBase` in `IsaBase.pm` defines is callable after `class Kid :isa(IsaBase) {}`;
  - a sub that `IsaBase`'s `import` would define is not callable.

  The base must be a class: a plain package is a compile error;
- any sub the loader reads that such code calls.

It also covers code perl calls implicitly while compiling. On perl 5.42.0, each of these defines a sub that changes a later parse:
- an attribute handler (`MODIFY_CODE_ATTRIBUTES`, `MODIFY_SCALAR_ATTRIBUTES` and the rest of `MODIFY_*_ATTRIBUTES`). It is called at compile time for a sub declaration (named, anonymous or lexical) or an `our` declaration that carries an attribute perl does not define itself, in the analysed file as well as in a module, so that declaration is compile-time code wherever it appears. For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code: on 5.42.0, `my $x :Foo` with a handler that defines `ma` leaves `ma 1, 2` a syntax error;
- a `DESTROY` run when a `BEGIN` block's scope ends;
- a hook on the end of a `%^H` scope;
- an `overload::constant` handler;
- an overloaded or tied value used in an expression.

In compile-time code, each statement is one of three things:
- **Evaluated.** The loader applies its effect, as it does today for the statements it recognises.
- **Known to leave the state unchanged.** A list in the loader names these forms, an allow-list, with each form's reason. A form that may call user code implicitly, such as one of the five cases above, is not on it.
- **Neither.** Anything else is an unknown write. Its reason is the statement's position and kind.

The rule covers every kind of state the parse reads: definitions and exports, `%INC`, `@INC`, hints and lexically scoped names. A statement the loader recognises but cannot fully evaluate writes unknown for the part it could not evaluate. Examples are a guard it cannot decide, a computed name, or a call through a variable.

### 3.2 How far an unknown write reaches

The loader bounds an unknown write where it can see the bound. Where it cannot, it leaves the write unbounded.

- **To one name.** A write whose target is known, but whose value is not, reaches that name. The name is recorded as today, as declared with what the loader cannot read unknown. For example, `BEGIN { *f = $x }` declares `f` with an unknown prototype.
- **Names perl calls later.** perl calls some names itself later in the compile:
  - `CORE::GLOBAL::*`;
  - `UNIVERSAL::import` and `UNIVERSAL::unimport`;
  - an `import` or `unimport` reached through `@ISA`;
  - `MODIFY_*_ATTRIBUTES`;
  - `VERSION`, including `UNIVERSAL::VERSION`, which perl calls for `use M VERSION` and for `:isa(BASE VERSION)`. On 5.42.0, `use VM 1; v 1, 2;` compiles when `VM`'s `VERSION` defines `v`, and so does `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;`;
  - `DESTROY`, and an `AUTOLOAD` that stands in for it;
  - a `%SIG` handler.

  A write to one of these names, with a sub the loader does not read, installs an unread helper. Each later call perl makes to it is an unbounded unknown write at that call. On perl 5.42.0, `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles.

  `DESTROY` (and an `AUTOLOAD` standing in for it) and `%SIG` handlers are the exception: perl calls them at points the loader cannot locate, such as any compile-time warning reaching `$SIG{__WARN__}`. A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub. On 5.42.0, `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` compiles.
- **To one package.** A write the loader can confine to one package's stash marks that package **open**. A computed glob name is confined to package `M` only when its computed part is known to hold no package separator, because `*{"M::$x"}` with `$x = "X::y"` defines `M::X::y`. Otherwise it is unbounded.
- **Unbounded.** A string `eval`, a call through a variable, an unread helper or an unrecognised statement may write anything perl's compile-time state holds. From that point:
  - every package is open, including packages no statement has named yet;
  - names already recorded may have been redefined or deleted;
  - the hints in force may have changed;
  - `@INC`, `%INC` and the lexically scoped names may have changed.

A package is **closed** when every statement that could write it has been evaluated or allow-listed.

A package perl fills before the file's first statement is open from the start, because the loader records none of its subs. On perl 5.42.0 these include `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`, `Regexp::` and `DynaLoader::`. A `.tpm` that declares one of them, as `CORE.tpm` does for `CORE::`, makes it backed by a `.tpm` rather than closed.

A package backed by a `.tpm` is open. A `.tpm` declares what a module exports and what callers see, not every sub the module defines. For example, after `use Carp ()`, perl 5.42.0's `Carp::` holds 31 subs, and the loader records 6.

A module loaded from its `.tpm` can also create packages the `.tpm` does not name. On perl 5.42.0, `use Scalar::Util (); List::Util::max 1, 2;` compiles, while `List::Util::max 1, 2;` alone is a syntax error. A module can also add names to a package that evaluated code has already written: on 5.42.0, `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles, while the same file without the `use` is a syntax error. So after the first load of a module from its `.tpm`, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it. A load is any of `use`, `no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other modules. On 5.42.0, `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles. Names already recorded keep their facts; it is an unrecorded name read from such a package that gives a gap (§3.3).

All three open-package rules (start-up packages, `.tpm` packages, and every package after a `.tpm` load) are the orchestrator's proposal. They extend "Gap until RD retires (Recommended)" from hints to definitions; that ruling covered hints only.

### 3.3 What an unknown write gives

**One gap per unknown write in the analysed file, at the write.** The loader gives the gap at the statement that wrote unknown. Reads add no further diagnostic for that write.

**One gap per module, at the analysed file's `use`.** Unknown writes in a module's compile-time code, its top level included, give one gap together. It goes at the `use` or `no` in the analysed file through which the module was loaded, directly or through other modules. That gap is the definition gap eb32 added ("M may define a sub that is not read: …"), which already reaches the analysed file's `use` for writes in modules loaded through others, and it names the writes. Where the module is also `Dynamic`, the module-wide `Dynamic` line §3.4 keeps stays beside it at a direct `use`. That line is an existing diagnostic, not the write's gap, and is not counted as one. On perl 5.42.0, with `TA.pm` holding `use TB;` and `TB.pm` holding `eval q{*main::h = sub {1}}`, the file `use TA; h 1, 2;` compiles, so the gap for `TB`'s write goes at the file's `use TA`.

**The parse goes on as if the write brought nothing.** This is "Build it as if Unread brings nothing", unchanged. It applies to what an unknown write may have changed; a name the write targets by name is recorded as §3.2's "to one name" says.
- names already recorded keep their facts;
- hints in force stay in force;
- `@INC` and `%INC` keep their entries;
- lexically scoped names stay as they were.

A read never turns an unknown into a new fact. A wrong fact the unknown write might have caused is covered by that write's gap.

**One exception to "Can't locate".** After an unknown write to `@INC` or `%INC`, or a write to `CORE::GLOBAL::require` that the loader does not read, a module the loader cannot locate is a loader gap at its `use`, not a "Can't locate" refusal, because the write may have made it locatable.

**Open packages with no unknown write.** A qualified name read from an open package with no unknown write has no write to carry a gap. That is the case for a package perl fills at start-up, for a `.tpm` package, and for a package opened by a `.tpm` load. If the loader has not recorded that name, the read gives the gap. For a package opened by a load, it goes at the analysed file's statement that led to the load (the `use`, `no`, `BEGIN` or `class` statement, directly or through other modules); for a package a `.tpm` load opened, that is the first such statement before the read. For a package perl fills at start-up, it goes at the read. This read happens where qualified names are settled, in `resolve`, not in the statement reader.

### 3.4 What changes, and what does not

**What changes is detection.** Statements that wrote nothing before now give gaps, which are diagnostics `psc` gains under G5. Two existing diagnostics can be lost:
- **"does not export X, so it is not imported."** A module the rule newly marks `Dynamic` stops giving this per-name diagnostic. Today `exports.go` gives it only for a module that is not `Dynamic`, and the module-wide gap takes its place.
- **"Can't locate."** After an unknown `@INC` or `%INC` write, a "Can't locate" refusal becomes a gap (§3.3).

No other diagnostic is removed.

**What does not change:**
- **`Facts`, `ModuleFacts`, `Opaque` and `Dynamic`.** These keep their shape and are built and cached as today. Every source that makes a module `Dynamic` today stays: an unread `BEGIN` or write in its own code, a file it requires, and a `BEGIN` glob naming a same-file `%INC` package. The rule adds one more source: an unknown write in the module's own compile-time code, its top level included, that reaches its own packages or is unbounded. The rule adds no load-order dependence of its own, because a package opened by another module's write does not change this module's `Facts`.
- **`rd-differences.txt`.** Wherever the rule makes a module `Dynamic`, a line in `TestLoaderMatchesRDModuleFacts`'s `rd-differences.txt` may appear or change. Each such line follows the existing protocol: the test and the golden change together, with the reason. A line that changes for any other reason is a stop to perigrin.
- §5.1's consumer API, every goal row, and every ruling.
- RD (§6 of the accepted design).

## 4. Where it lands

The rule goes into eb47, per the ruling, and covers both the statement reader's classification and the gaps it writes. eb47's own statements are written under the rule rather than added to the deny-list:
- `@INC` edits;
- `no lib`;
- `use if`;
- compile-time `require` and `do FILE`;
- globs in `BEGIN`;
- a `class` declaration's `:isa(BASE)`.

The read-side gap for open packages (§3.3's last paragraph) lands where qualified names are settled.

## 5. Goals, non-goals, anti-goals

**Goals**
- **Every unknown write gives a gap.** A statement in compile-time code that the reader neither evaluates nor allow-lists gives a gap, at the place §3.3 says, and no more gaps than §3.3 says: one per write in the analysed file, one per module, not counting the module-wide `Dynamic` line. A test checks this with a statement kind the reader does not know.
- **Each route gives perl's fact or a gap.** Each of these gives perl 5.42.0's fact or a gap:
  - each statement-kind input in §1.3;
  - `$main::{PI} = \3`;
  - `delete $main::{f}`;
  - a top-level string `eval`;
  - a call through a variable;
  - `*UNIVERSAL::import`;
  - `BEGIN { eval q{unshift @INC, "lib"} } use Foo;`;
  - `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;`;
  - `use TA; h 1, 2;`, with `TA.pm` holding `use TB;` and `TB.pm` holding `eval q{*main::h = sub {1}}`;
  - `use Scalar::Util (); List::Util::max 1, 2;`;
  - `our $x :Foo;`, with a `MODIFY_SCALAR_ATTRIBUTES` in scope;
  - `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;`;
  - under `use feature "class"`, `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, with `IsaBase.pm` declaring `class IsaBase` and defining `ib`; the same with a sub that `IsaBase`'s `import` defines, which perl does not import; and `class K2 :isa(NoSuchBase) {}`;
  - `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` in the analysed file, which perl refuses;
  - `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;`;
  - `BEGIN { require Scalar::Util } List::Util::max 1, 2;`;
  - `use TS; List::Util::max 1, 2;`, with `TS.pm` holding `use Scalar::Util ();`;
  - `use VM 1; v 1, 2;`, with `VM`'s `VERSION` defining `v`;
  - `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;`;
  - `utf8::encode 1, 2;`, which perl 5.42.0 compiles.
- **Unrecorded names in an open package give a gap.** That holds for a qualified name the loader has not recorded, read from an open package, `.tpm` packages included.

**Non-goals**
- The compile-time state model (approach 3), deferred by ruling.
- Running perl or any code (ruled).
- Run-time state.

**Anti-goals** (failures even if every goal is met)
- Compile-time code that is neither evaluated nor allow-listed, and gives no gap.
- A fact that an unknown write may have changed, read with no gap given for that write.
- RD extended or adapted.

## 6. Open for assessment

- How many uses the rule turns into gaps over chalk and T1. For example, Moo's `has` and `mk_accessors` may open whole packages. The count decides whether eb47's criteria need gaps the oracle corpora would feel under G1.
- Whether a `.tpm` should be able to declare its package closed.
