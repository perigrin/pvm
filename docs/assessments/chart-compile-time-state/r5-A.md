**Recommendation: modify** — revision d4a3d190

Participant A (architecture and rulings), round 5. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `d4a3d190` (revision 6), and `git diff 9e747318 d4a3d190`. Ledger read: `docs/assessments/chart-compile-time-state.md`, my rows A14, A16, A18, A19 and A20. Loader read at origin/pu `0e7904a1`, which now includes eb32 (#783). perl 5.42.0 re-run for every perl claim revision 6 adds.

Revision 6 stays inside the ruled direction and labels its calls. Its new reference to eb32's definition gap holds on origin/pu:
- `exports.go` emits `"%s may define a sub that is not read: %s"` at `u.end`, the `use` that loads the module.
- `facts.subGaps` concatenates the `defGaps` of the modules a module itself loads (`exports.go:247`), so a transitive module's gap does reach the analysed file's `use`.

Three of its new perl claims hold on 5.42.0:
- `my $x :Foo` with a handler defining `ma` leaves `ma 1, 2` a syntax error.
- The `$SIG{__WARN__}` input compiles.
- `class K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm".

One claim does not hold, and it changes what a builder builds (A21).

## My open findings

| Id | Disposition | Revision 6's text |
|---|---|---|
| A14 (`.tpm`-open has no end) | **Kept, residual** | Unchanged: "Both open-package rules are the orchestrator's proposal. They extend 'Gap until RD retires (Recommended)' …". |
| A16 (count rule for the `.tpm` read gap) | **Kept, residual** | Unchanged: "If the loader has not recorded that name, the read gives the gap." |
| A18 (implicit-call exclusions may empty the allow-list) | **Kept, residual** | Narrowed for `my`/`state` ("For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code"). It is widened by the new `DESTROY`/`%SIG` exception, which is now "an unbounded unknown write at the write itself, whether or not the loader reads the sub". See A24. |
| A19 (the `.tpm`-load rule's breadth and gap placement) | **Kept, residual** | Unchanged. |
| A20 (§3.4's list of `Dynamic` sources is incomplete) | **Kept, residual** | §3.4 is unchanged: "Every source that makes a module `Dynamic` today stays: an unread `BEGIN` or write in its own code, a file it requires, and a `BEGIN` glob naming a same-file `%INC` package." It still omits the module's own `import`, `noteBase`'s non-Exporter base, and `useFacts`' versioned or computed `parent`/`base`. |

## New findings on revision 6

### A21 — BLOCKING (a one-clause fix) — `:isa(BASE)` is a `require`, not a `use`: perl calls no `import`

**Claim.** §3.1: "a `class` declaration's `:isa(BASE)`, which loads `BASE` as `use BASE` would. … It is a module load like a `use`, under the same rule." §4 lists it among eb47's statements.

**Evidence, perl 5.42.0.** `lib/IsaB2.pm` holds:

```perl
use v5.40; use experimental "class";
class IsaB2 { }
sub IsaB2::import { *main::h = sub {1} }
1;
```

Then:

```
perl -Ilib -e 'use v5.40; use experimental "class"; class Kid :isa(IsaB2) {} package main; h 1, 2;'
```

gives `Number found where operator expected (Do you need to predeclare "h"?) … syntax error … near "h 1"`. `IsaB2::import` is never called. `:isa` loads `BASE` as `require BASE` would: its top level runs, and no `import` is called. That is the same as perlclass's "attempts to load … via `require`".

**Consequence if it ships.** A builder following "as `use BASE` would" runs `BASE`'s `import`.
- Where that `import` is read and defines a sub in the caller, the loader states a fact perl does not have. In the case above, `h` becomes a list operator where perl refuses the line. That is a wrong reading against perl, which G1 forbids.
- Where the `import` is unread, the result is a gap perl gives no cause for.

**Repair.** "which loads `BASE` as `require BASE` would: its top level runs, and no `import` is called. It is a module load like a compile-time `require`, under the same rule."

### A22 — RESIDUAL — "One gap per module" is not what eb32's definition gap is today

§3.3: "Unknown writes in a module's compile-time code … give one gap together. … That gap is the definition gap eb32 added … and it names the writes." On origin/pu, eb32 emits one `Unread` per reason: `for _, why := range e.facts.subGaps { … sc.unread = append(sc.unread, Unread{…}) }` (`exports.go:276`). A module with three skipped statements gives three lines at the `use`, not one that names three. Goal 1's "one per module" therefore means eb47 merges them. That is an eb32 golden change, permitted by G5's protocol, and nothing goes wrong against perl. eb47's criteria should say it is intended, or the text should say "the gaps eb32 gives". It does not block.

### A23 — RESIDUAL — Goal 2's `:isa` input fails for a reason other than the one it tests

The input is "`class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, with `IsaBase.pm` defining `ib`". On 5.42.0, if `IsaBase.pm` is a plain package that defines `ib`, perl refuses: `Class :isa attribute requires a class but "IsaBase" is not one`. It compiles only when `IsaBase.pm` declares `class IsaBase`; I checked both forms. The fixture should say so, and a negative input with an `import` (A21's) should sit beside it. This is eb47's fixture to write.

### A24 — RESIDUAL — The `DESTROY` exception makes every module that defines `DESTROY` unbounded

§3.2: "A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub." `sub DESTROY { … }` is a write to `DESTROY`, and most OO modules define one. Under the text, each of those modules is then `Dynamic`, opens every package, and swaps its per-name "does not export" lines for the module-wide one (§3.4). This is sound against perl, since the call site cannot be located, and it causes no wrong fact, so it does not block. But it may be the largest single source of §6's count, and it should be measured as its own figure. A narrower rule a later amendment might consider: a `DESTROY` matters only for a class some compile-time code blesses into.

## Verdict

**modify.** A21 blocks: following the text, a builder states a sub perl does not define. The fix is one clause. A14, A16, A18, A19, A20 and A22 to A24 are residuals.
