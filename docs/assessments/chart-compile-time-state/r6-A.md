**Recommendation: accept** — revision 08e69cf4

Participant A (architecture and rulings), round 6. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `08e69cf4` (revision 7), and `git diff d4a3d190 08e69cf4`. Ledger read: `docs/assessments/chart-compile-time-state.md`, my open rows. perl 5.42.0 re-run for every claim revision 7 adds.

Revision 7 stays inside "Rule now, model later (Recommended)" and keeps the open-package rules labelled as the orchestrator's proposal. Every new perl claim holds on 5.42.0:
- `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` gives "Number found where operator expected … near "uu 1"". A module's `UNITCHECK` does run before its `use` returns: `UM.pm` with `UNITCHECK { *main::uv = sub {1} }` lets `use UM; uv 1, 2;` compile.
- `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles. Without the `use`, it gives "Number found where operator expected … near "bytes::import 1"".
- `class NoFile {} class Kid :isa(NoFile) {}` compiles with no `NoFile.pm` on `@INC`, so an already-defined class is not loaded.
- `class Kid :isa(IsaBase 9) {}` fails with "IsaBase does not define $IsaBase::VERSION--version check failed", so the version is a `VERSION` check.
- The `import`-not-called case is as I reported in round 5.

## My open findings

| Id | Disposition | Revision 7's text |
|---|---|---|
| A21 (`:isa` is a `require`, not a `use`) | **Released** | §3.1: "It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. … It never calls `BASE`'s `import` …" Goal 2 adds "the same with a sub that `IsaBase`'s `import` defines, which perl does not import". |
| A23 (the `:isa` fixture must declare a class) | **Released** | Goal 2: "with `IsaBase.pm` declaring `class IsaBase` and defining `ib`". §3.1: "The base must be a class: a plain package is a compile error". |
| A14 (`.tpm`-open has no end) | **Kept, residual** | Unchanged: "Both open-package rules are the orchestrator's proposal …". |
| A16 (count rule for the `.tpm` read gap) | **Kept, residual** | §3.3's last paragraph is unchanged: "the read gives the gap". |
| A18 (implicit-call exclusions) | **Kept, residual** | Unchanged. |
| A19 (the `.tpm`-load rule's breadth) | **Kept, residual, now wider** | §3.2: "after the first `use` of a `.tpm`-backed module, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it." It is still sound: the `bytes::` input shows why written packages are included. The cost my round-4 note describes now covers every package. See A25. |
| A20 (§3.4's `Dynamic` source list) | **Kept, residual** | §3.4 is unchanged. |
| A22 (one gap per module, against eb32's one line per reason) | **Kept, residual** | §3.3 is unchanged: "give one gap together … That gap is the definition gap eb32 added". |
| A24 (`DESTROY` makes every module that defines it unbounded) | **Kept, residual** | §3.2 is unchanged. |

## New findings on revision 7

### A25 — RESIDUAL — §3.2's new sentence says "an unrecorded name", while §3.3 and goal 3 say "qualified"

§3.2 now reads: "Names already recorded keep their facts; it is an unrecorded name read from such a package that gives a gap (§3.3)." Since "every package is open" after any `.tpm` `use`, `main` is open too. Read literally, every undeclared bare word after `use Carp` would give a gap: `foo(1)`, a class name before `->new`. §3.3's last paragraph ("A qualified name read from an open package …") and goal 3 ("a qualified name the loader has not recorded") limit the gap to qualified names, and the "(§3.3)" reference shows that is what was meant. Neither reading is wrong against perl, since a gap changes no reading, so this does not block. Repair: "an unrecorded qualified name". Otherwise eb47's criteria should state it.

## Verdict

**accept.** None of my findings blocks on revision 7. A14, A16, A18 to A20, A22, A24 and A25 are residuals for the ledger and eb47's refinement.
