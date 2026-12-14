# Round 5, fresh participant I

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `e6e5db29` (branch `docs/chart-consumer-api`).

**Recommendation: modify.** There is one blocking finding, and a single sentence in G5 fixes it. Without that blocker I would accept. Before reading the ledger I checked the design's claims against the code and perl 5.42.0. The checks are listed at the end. Every factual claim I tested holds.

## Blocking

### I1: G5 gates the misses that G1a, by ruling, does not gate (§3 G5 against G1a and §5.3 A)

This promotes round 3's residual G5, with an argument the ledger does not record.

- **G1a** follows perigrin's "Keep, report the misses". Where `infer` keeps a reading that is not perl's, the miss is "reported as their own figure, not gated".
- **G5** says: "Analysis results change only where perl's oracle settles a difference in the chart's favour, or where a node `infer` cannot settle becomes a diagnostic". G5 is an exit row of milestone A (§5.3).

A miss is a site where perl's reading is not the one `infer` kept. The goldens were recorded through RD (§8, "Goldens recorded from RD"). At a miss, then, the analysis moves away from perl's reading, the opposite of "in the chart's favour". G5 forbids that golden change, while G1a and the ruling say the miss does not block. The conflict will happen in practice, because the gated goldens sit on inputs full of multi-reading sites:
- 19 of the 29 `internal/psc/testdata` files, with 543 sites (§2);
- 668 of the 1,454 privlib files walked by `TestPSCCheckLibBaseline` (`lib_baseline.txt`), with 21,970 sites (`evidence-multi-reading-sites.md`).

Round 3 sent this to "A's refinement". Refinement cannot settle it. Refinement copies a decision's exit criteria onto the milestone; it does not get to relax one. So the builder at A's gate would have three choices:
- stop on the first such golden;
- tune `infer` until it matches RD's goldens, which is the silent, overfitted choice the anti-goals forbid;
- break G5's wording.

Only the author can say which reason is legitimate.

The list in G5 is also narrower than A's own text. Several golden changes that §5.3 A and §5.2 call for fall under neither of its two reasons:
- the refusal codes re-keyed to the chart's;
- `call_arity` and `ref_scalar_slot` moving from parse refusals to `infer` diagnostics. A parse refusal also gates type diagnostics in its statement today (`internal/psc/diagfilter.go`, `parseErrors` and `gates`), so moving them changes which diagnostics are published;
- a strict-subs report at a site that stays "maybe" after an import nothing could read (residual F10).

**Fix (one sentence in G5):** "Analysis results change only for a stated reason: perl's oracle settles a difference in the chart's favour; a node `infer` cannot settle becomes a diagnostic (G8); `infer`'s pick differs from RD's at a site G1a grades, counted there; or a refusal is re-keyed or moved to `infer` under §5.3 A. Each changed golden changes in the same commit as its reason."

## Residuals

| id | section | finding | goes to |
|---|---|---|---|
| I-R1 | §5.2 | Kind 3 in chalk is `term ::= BAREWORD \| FUNC0SUB`: 613 sites, for example `true` at Bindings.pm:155. `resolve` keeps both readings deliberately for a sub declared with `()` ("a constant, or a sub of no arguments: either completes a term", `forest/resolve.go`, `called`). In toke.c, `yyl_constant_op` makes a constant sub's name a `BAREWORD` token that carries the constant's value, not a bareword string. If the builder types that `BAREWORD` as a string, then under `strict` every constant use either gets a "Bareword not allowed" report (which §5.2 reports and does not use to choose) or becomes a G8 disagreement. A's refinement should state that a `BAREWORD` for a declared `()` sub is the constant's value. | A's refinement |
| I-R2 | §5.2 | "None left" names only the two pure cases. It does not cover the mixed case: one reading contradicts a declared fact while the other has a type error. Read as written, both are ruled out, both tie, and G8 fires. perl takes the reading its declarations allow and reports that reading's error. Applying declared facts first, and type errors only among the readings that survive them, keeps "declarations decide what names mean" (the accepted §4.2, which stands). | A's refinement (or a one-clause edit) |
| I-R3 | §3 G8, §6 non-goals | Kind 4 is `listop ::= LSTOP indirob listexpr \| LSTOP optlistexpr`: 138 chalk sites, for example `return _make_var_const($factory, $1)`. These are readings perl cannot produce: a word followed directly by `(` is a call, and perl 5.42.0's Deparse gives `return _m($a, $1)`. The two readings disagree on the analysis, so each such site becomes a G8 diagnostic on code perl decides. The non-goal allows the chart to fix this as a lexer bug but does not require it. A's start-of-milestone measurement should count G8 diagnostics on chalk by kind. | A's first measurement |
| I-R4 | §5.1 | Behind a Go interface, "allocates no node per read" and "children as a flat list" need care. Boxing a view value into `Node` allocates unless handles are pointers into storage made once. A flat list loses the SPPF's sharing at rule-position nodes: on a branching lattice, splits multiply across a list's elements. The second point is bounded by `infer`'s own bound (§5.2a). | A's refinement |

## What I checked

- §2's importer table matches the code: `lower` 13 files, `infer` 6, `psc` 8 with 52 `parse.Node` references, `conformance` 5, ratchet 5, `g7` 1, `parseoracle`, and the chart's own 5 (`levels.go`, `load.go`, `begin.go`, `lex.go`, `facts.go`). Line counts: `lower` 2,696, `infer` 6,812.
- `featuresAfter`, `mayBeOn` (adds "maybe on" only) and the `On`-only decision for `isa` (`lex.go:195`) and `class` (`lex.go:329`) match §5.2a's account of what A lifts.
- `forest.Forest` holds pointer-free int32 `Nodes` and `Alts`, with binarised rule-position nodes. `CollapseAbove = 1<<10` only counts: the forest keeps every reading, as §5.2a says.
- On perl 5.42.0:
  - `{ use List::Util qw(max); } max 1,2` deparses to `&max(1, 2)`;
  - `use v5.39` brings `reftype` and `use v5.38` does not; `{ use v5.40; }` leaves no glob;
  - `push();`, `each()`, `f(1)` under `($$)`, `++1` and `sref(1)` under `(\$)` are all compile errors.
- The editor's damage step today (`damageFromTreeDiff`, `writes`, `outerSubs`) depends on `lower.AnchorKey` and `infer.AssignedNames`. This is consistent with the existing residuals H-R1 and C11.

## What I did not examine

- I did not run the chart on new inputs. I copied the source to the scratchpad but did not use it.
- I did not check chalk's `script/`, `be50`, `be66` or `be81`, or the M1a design beyond its headings.
- I did not reread the earlier rounds' reports. I read only the ledger.
