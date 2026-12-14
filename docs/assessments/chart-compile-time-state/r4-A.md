**Recommendation: accept** — revision 9e747318

Participant A (architecture and rulings), round 4. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `9e747318` (revision 5), and `git diff f2e62769 9e747318`. Ledger read: `docs/assessments/chart-compile-time-state.md`, my rows A14 to A18. Loader read at origin/pu `c6909bfa`. perl 5.42.0 re-run for each new perl claim revision 5 adds.

Revision 5 stays within "Rule now, model later (Recommended)". Every proposal of the orchestrator's is labelled, including both open-package rules: "Both open-package rules are the orchestrator's proposal. They extend 'Gap until RD retires (Recommended)' from hints to definitions; that ruling covered hints only." It adds no implementation detail beyond what a decision needs.

The four perl claims it adds hold on 5.42.0:
- `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles.
- `use Scalar::Util (); List::Util::max 1, 2;` compiles. `List::Util::max 1, 2;` alone gives "Number found where operator expected … near "List::Util::max 1"".
- A `MODIFY_SCALAR_ATTRIBUTES` that assigns `*main::h` lets `our $x :Bar; … h 1, 2;` compile.
- The TA/TB input is as I reported in round 3.

## My open findings

| Id | Disposition | Revision 5's text |
|---|---|---|
| A15 (a transitive module's gap lands outside the analysed file) | **Released** | §3.3: "**One gap per module, at the analysed file's `use`.** … It goes at the `use` or `no` in the analysed file through which the module was loaded, directly or through other modules. … the gap for `TB`'s write goes at the file's `use TA`." Goal 2 adds the TA/TB input. This is the repair I proposed. |
| A17 (is the `Dynamic` line the write's gap, or extra) | **Released** | §3.3: "That gap is the module-wide `Dynamic` gap §3.4 keeps, and it names the writes." Goal 1: "no more gaps than §3.3 says: one per write in the analysed file, one per module." |
| A16 (a count rule for the `.tpm` read gap) | **Kept, residual** | §3.3: "If the loader has not recorded that name, the read gives the gap." It still does not say whether ten reads of one unrecorded `Carp::x` give one gap or ten. Goal 1's count covers writes, not this read path. Suggested, as before: one gap per unrecorded name per `use`. |
| A18 (the implicit-call exclusions may empty the allow-list) | **Kept, residual** | §3.1 now also brings attribute declarations in the analysed file under the rule ("that declaration is compile-time code wherever it appears"), which widens the clause. §6's first bullet is still where it gets measured. The count should report this clause's share. |
| A14 (the `.tpm`-open extension has no end) | **Kept, residual** | "Both open-package rules are the orchestrator's proposal …". It is labelled, but there is still no end parallel to "until RD retires". §6's second bullet ("Whether a `.tpm` should be able to declare its package closed") remains the natural end. |

## New findings on revision 5

### A19 — RESIDUAL — The `.tpm`-load rule opens almost every package in ordinary files, and its gaps are placed at an unrelated `use`

**Claim.** §3.2: "after the first `use` of a `.tpm`-backed module, every package that evaluated code has not written, and no `.tpm` declares, is open as well". §3.3: the gap "goes at … the first such `use` before the read."

**Evidence.** 55 shipped `.tpm` files include `Carp`, `Exporter`, `Data/Dumper`, `Scalar/Util`, `List/Util`, `Test/More`, `POSIX` and `File/Spec` (origin/pu `internal/parse/declarations/`). After `use Carp;`, every qualified name the loader has not recorded is a gap attributed to `use Carp`. That includes `Some::Class->new` for a class not loaded in this file, and a class defined later in the same file and read before its `package` block. That holds even though the real Carp creates neither.

**Why it does not block.**
- It is sound. perl's `use Scalar::Util ()` does create `List::Util::`.
- It is labelled as the orchestrator's proposal.
- By §3.3 a gap changes no reading, so it costs no oracle site under "Detect more" or G1.
- G5 permits gained diagnostics.

The cost is diagnostic noise, with each gap naming a `use` that is rarely the cause.

**Suggested for the ledger.** §6's count should report this rule's gaps separately. The gap's reason should say that "a `.tpm`-backed module may have created this package", not that the `use` wrote it. Both are eb47 criteria, not decision text.

### A20 — RESIDUAL — §3.4's list of "every source that makes a module `Dynamic` today" is incomplete

**Claim.** §3.4: "Every source that makes a module `Dynamic` today stays: an unread `BEGIN` or write in its own code, a file it requires, and a `BEGIN` glob naming a same-file `%INC` package."

**Evidence, origin/pu.** These set `Dynamic` too:
- the module defining its own `import` (`forest.go`: `if _, ok := r.facts.Protos["import"]; ok { r.facts.Dynamic = true }`, and the same in `load.go`);
- a base other than `Exporter` or `Test::Builder::Module` (`exports.go`, `noteBase`, `default: facts.Dynamic = true`);
- `use parent` or `use base` with a version or a computed list (`forest.go`, `useFacts`);
- a decl with an unknown prototype from a top-level require or import (`begin.go`, `topLevel`, `case !d.PrototypeKnown`).

The operative words "Every source … stays" already keep them, so nothing is lost. But a list after a colon reads as exhaustive, and a builder checking eb47's `rd-differences.txt` against it would find these unaccounted for. Repair: "including", or name the four. This is wording only.

## Verdict

**accept.** No finding of mine blocks on revision 5. A14, A16, A18, A19 and A20 are residuals for the ledger and eb47's refinement.
