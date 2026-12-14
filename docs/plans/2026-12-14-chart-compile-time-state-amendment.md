# Consumer-API amendment: compile-time code the loader does not evaluate

**Status:** proposed, 2026-12-14, revision 3. Revision 2 (`c47575d4`) was assessed in round 1 (minute: `docs/assessments/chart-compile-time-state.md`). After round 1, perigrin ruled the direction: "Rule now, model later (Recommended)". Revision 3 narrows the amendment to that ruling and answers round 1's blocking findings; the ledger maps each finding to its answer.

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

**Compile-time code** is:
- a `BEGIN` or `UNITCHECK` block's body;
- a module's top level as it loads;
- an `import` or `unimport` a `use` or `no` runs;
- any sub that code calls which the loader reads.

In compile-time code, each statement is one of three things:
- **Evaluated.** The loader applies its effect, as it does today for the statements it recognises.
- **Known to leave the state unchanged.** Such forms are named on a list in the loader, an allow-list, with each form's reason.
- **Neither.** Anything else is an unknown write, with the statement's position and kind as the reason.

The rule applies to every kind of state the parse reads: definitions and exports, `%INC`, `@INC`, hints and lexically scoped names. A statement can be recognised and still not be fully evaluated, such as a guard the loader cannot decide, a computed name or a call through a variable. That statement writes unknown for the part it could not evaluate.

### 3.2 How far an unknown write reaches

The loader bounds an unknown write where it can see the bound, and otherwise does not.

- **To one name.** A write whose target name is known, but whose value is not, makes that name unknown.
- **To one package.** A write the loader can confine to a package's stash (`*{"M::$x"}`) marks that package **open**.
- **Unbounded.** A string `eval`, a call through a variable, an unread helper or an unrecognised statement may write anything:
  - every package from that point is open, including packages no statement has named yet;
  - the hints in force from that point are unknown;
  - any module it could load counts as an unknown `%INC` write.

A package is **closed** when every statement that could write it has been evaluated or allow-listed. A name read from a closed package that the loader has not recorded is absent, as today. The same name read from an open package is unknown.

A package backed by a `.tpm` is open. A `.tpm` declares what a module exports and what callers see, not every sub the module defines. For example, after `use Carp ()`, perl 5.42.0's `Carp::` holds 31 subs, and the loader records 6. This is the orchestrator's proposal, extending "Gap until RD retires (Recommended)" from hints to definitions; that ruling covered hints only.

### 3.3 Reads

When a read reaches an unknown, the result is a loader gap. It is reported at the `use`, `no` or `BEGIN` that wrote the unknown, or at the `use` of the open `.tpm` package. The name is then taken as absent: "Build it as if Unread brings nothing", unchanged. A read never turns an unknown into a fact.

Gaps are reported when a read reaches them. The module-wide gap that `Dynamic` and `Opaque` give at the `use` today stays as it is (§3.4).

### 3.4 What changes, and what does not

**What changes is detection.** Statements that wrote nothing before now give gaps. These are diagnostics `psc` gains, under G5's "gains". No existing diagnostic is removed.

**What does not change:**
- `Facts`, `ModuleFacts`, and the meaning of `Opaque` and `Dynamic`. A module is `Dynamic` when an unknown write reaches its own packages, which is what "may define subs" says today. Wherever the rule causes this, a line appears or changes in `TestLoaderMatchesRDModuleFacts`'s `rd-differences.txt`. Each such line follows the existing protocol: the test and the golden change together, with the reason. A line that changes for any other reason is a stop to perigrin.
- §5.1's consumer API, every goal row, and every ruling.
- RD (§6 of the accepted design).

## 4. Where it lands

The rule goes into eb47, per the ruling. eb47's own statements (`@INC` edits, `no lib`, `use if`, compile-time `require` and `do FILE`, and globs in `BEGIN`) are written under the rule rather than added to the deny-list.

## 5. Goals, non-goals, anti-goals

**Goals**
- A statement in compile-time code that the reader neither evaluates nor allow-lists gives a gap. A test can check this with a statement kind the reader does not know.
- Each statement-kind input in §1.3, and these round-1 routes, gives perl 5.42.0's fact or a gap:
  - `$main::{PI} = \3`;
  - `delete $main::{f}`;
  - a top-level string `eval`;
  - a call through a variable;
  - `*UNIVERSAL::import`.
- A qualified name read from an open package that the loader has not recorded gives a gap. This includes a `.tpm` package.

**Non-goals**
- The compile-time state model (approach 3), which is deferred by ruling.
- Running perl or any code (ruled).
- Run-time state.

**Anti-goals** (failures even if every goal is met)
- Compile-time code that is neither evaluated nor allow-listed, and gives no gap.
- An unknown that reaches a read as a fact.
- RD extended or adapted.

## 6. Open for assessment

- How many uses the rule turns into gaps over chalk and T1. For example, Moo's `has` and `mk_accessors` may open whole packages. The count decides whether eb47's criteria need gaps the oracle corpora would feel under G1.
- Whether a `.tpm` should be able to declare its package closed.
