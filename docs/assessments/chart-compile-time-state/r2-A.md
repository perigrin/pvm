**Recommendation: modify** — revision 104d1300

Participant A (architecture and rulings), round 2. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `104d1300` (revision 3), and `git diff c47575d4 104d1300`. Ruling read: rulings.md, "The amendment's direction after round 1". Loader read at origin/pu `c6909bfa`. perl 5.42.0 re-run where noted.

The ruling is quoted correctly. "Rule now, model later (Recommended)" is verbatim, and the revision restates the option as offered accurately: per-package open/closed, folded into eb47 on the existing loader and `Facts`, the model deferred until RD's differentials retire at C, and the test-only differential not chosen. Every call that is not perigrin's is labelled, including the extension of "Gap until RD retires" to definitions ("This is the orchestrator's proposal … that ruling covered hints only"). The revision is now a decision rather than a plan: §4 is one sentence, and the issue ids, PR numbers and restructuring criteria are gone.

## Round-1 findings

| Id | Disposition | Revision 3's text |
|---|---|---|
| A1 (order attributed to perigrin) | **Released** | §4: "The rule goes into eb47, per the ruling." That is the ruling's own option ("folded into eb47"). The header separates "asked for the amendment" from "ruled its direction". |
| A2 (§3.1 against §6; unlabelled generalisation) | **Released** | (a) §3.2: "A package backed by a `.tpm` is open". §6 now asks only "Whether a `.tpm` should be able to declare its package closed", which does not contradict §3.2. (b) The hint scope is no longer moved; §3.1 applies the rule to hints in place. (c) It is labelled: "This is the orchestrator's proposal, extending 'Gap until RD retires (Recommended)' from hints to definitions; that ruling covered hints only." |
| A3 (§3.5 false; gap at write or read) | **Partly released; one clause kept as A10 below** | §3.3: "Gaps are reported when a read reaches them. The module-wide gap that `Dynamic` and `Opaque` give at the `use` today stays as it is." §3.4: "What changes is detection." Write versus read is answered. The new sentence "No existing diagnostic is removed" is not true; see A10. |
| A4 (dropping `Opaque`/`Dynamic` against the RD differential) | **Released** | §3.4: "`Facts`, `ModuleFacts`, and the meaning of `Opaque` and `Dynamic`" do not change. `rd-differences.txt` lines change "with the reason", under the existing protocol. That is not RD adapted, and the "second table" anti-goal is gone with the model. The way `Dynamic` is computed raises a new problem; see A11. |
| A5 (how far an unknown write reaches) | **Released** | §3.1 now counts "any sub that code calls which the loader reads" as compile-time code, and §3.2 states the reach: one name, one package, or unbounded. The count I asked for is §6's first bullet, and the "Detect more" stop backs it. |
| A6 (implementation detail in the decision) | **Released** | §1.2's issue and PR column, §4's order, corpus and risk text, and §3.5's builder line are all gone. |
| A7 (§1.1 counterfactual) | **Released** | "Without the `BEGIN` line, perl stops at the `use` with 'Can't locate M.pm in @INC'. Without both that line and the `use`, `g 1, 2;` is a syntax error at line 3, near 'g 1'." Re-run on 5.42.0, both messages match. The second reads `syntax error at p3.pl line 3, near "g 1"`. |
| A8 (checkability, evidence) | **Released** | The goals are now testable ("A test can check this with a statement kind the reader does not know"). §1.3 no longer says "every", and it sorts the findings by cause, putting Moose.tpm under the ruling. The review rounds still have no durable citation; that stays a ledger residual and is not mine to hold. |
| A9 (Amends scope) | **Released** | "Only §5.2a changes. … Detection does change, and §3.4 says how." That is accurate for revision 3. |

## New findings on revision 3

### A10 — BLOCKING (a one-clause fix) — §3.4 "No existing diagnostic is removed" is false wherever the rule makes a module `Dynamic`

**Claim.** §3.4: "These are diagnostics `psc` gains, under G5's 'gains'. No existing diagnostic is removed." Also: "A module is `Dynamic` when an unknown write reaches its own packages."

**Evidence.** origin/pu `internal/chart/load/exports.go`, in the `use` path:

```go
if !quiet && !facts.Dynamic {
    for _, name := range refused {
        unread(name, fmt.Sprintf("%s does not export %s, so it is not imported", u.module, name))
```

A module the rule newly makes `Dynamic` loses every per-name "does not export X" diagnostic at its `use`. The `use` gains the module-wide "may define subs" line in exchange. The same holds for `Opaque`: `importsFrom` returns nothing for an `Opaque` module, so where the rule makes `@EXPORT` unknown and that sets `Opaque`, the module's imports and their per-name diagnostics go.

**Consequence if it ships.** The swap is the right behaviour, and G5 permits it: "analysis results change … where a `use` gains §5.2a's diagnostic". But eb47's gate, reading "No existing diagnostic is removed" literally, has to block the first golden that loses a "does not export" line. And §3.4's "the meaning of `Opaque` … does not change" gives no rule for when the rule sets `Opaque`; see A12.

**Repair.** "No diagnostic is removed except where a module becomes `Dynamic` or `Opaque` under the rule, where its per-name lines give way to the module-wide one at the same `use`, under G5's 'gains'."

### A11 — BLOCKING — An unbounded write opens "every package from that point" while `Facts` and `Dynamic` stay per module: order-dependence is not resolved

**Claim.**
- §3.2, unbounded: "every package from that point is open, including packages no statement has named yet".
- §3.4: "A module is `Dynamic` when an unknown write reaches its own packages", and `Facts` and `ModuleFacts` are unchanged.

**The problem.** perl's compile order is global to the load. An unrecognised statement in module A's top level opens, "from that point", the packages of every module loaded after A, and those of the user's file. `Facts` are per module: built once by `s.module(path)` and cached for the session (begin.go, `e := s.module(path)`). `ModuleFacts`, which the RD differential calls, loads one module alone. If B's `Dynamic` depends on whether A loaded first, B's cached `Facts` either:
- depend on load order, so the same module has different facts in different files, and the differential, which loads B alone, disagrees with what `psc` sees; or
- do not reflect the opening, so "reaches its own packages" counts only writes made by B's own code.

The revision does not say which.

**Consequence if it ships.** eb47's builder must choose, and either choice leaves part of the text false. The first makes `TestLoaderMatchesRDModuleFacts` order-dependent and sends `rd-differences.txt` lines through "a line that changes for any other reason is a stop to perigrin". The second makes "every package from that point is open" true of reads but not of `Facts`, so the module-wide `use` gap does not appear for B.

**Repair, in one sentence.** `Facts.Dynamic` records only unknown writes made by the module's own compile-time code. Packages opened by another module's unbounded write are a session-level openness that gives gaps on read (§3.3), never a change to another module's `Facts`.

### A12 — RESIDUAL — "Open" bounds additions; the text does not say whether a recorded entry survives a later unbounded write

§3.2 says a name "that the loader has not recorded" in an open package is unknown, so recorded names stay facts. But an unbounded write "may write anything", which includes replacing a recorded sub's prototype or emptying a literal `@EXPORT` written before it. Read strictly, anti-goal 2, "An unknown that reaches a read as a fact", forbids treating them as known. Read as written, §3.2 does.

Treating "open" as *may add names* is a defensible approximation. Overwrites through unbounded code are rare, and the one-name case already covers `delete $main::{f}`. But it is the orchestrator's call, and it should say so. It also bears on A10: whether a later unbounded write sets `Opaque` on a module whose `@EXPORT` was literal. Repair: "An open package may gain names; an entry recorded before the unbounded write stays known (orchestrator's call)", or the opposite, stated.

### A13 — RESIDUAL — Gap volume: one per read, or one per writer

§3.3 reports a gap "at the `use`, `no` or `BEGIN` that wrote the unknown" whenever a read reaches it. After an unbounded write opens `main`, every undeclared word read after it reaches an unknown. The decision does not say whether that is one diagnostic per read or one per writer and name. This is the builder's choice, but G5's goldens record the answer, so eb47's criteria should fix it. It also feeds §6's count, which should count gapped *uses*, not reads.

### A14 — RESIDUAL — The `.tpm`-open extension has no end, unlike the ruling it extends

"Gap until RD retires (Recommended)" was temporary by its terms ("add the `:hint` lines at the cut-over when RD is gone"). §3.2's "A package backed by a `.tpm` is open" has no such end. §6's second bullet ("Whether a `.tpm` should be able to declare its package closed") is the natural end, and like `:hint` it would break RD's `.tpm` reader until C. It is labelled as the orchestrator's call, so this is not a misattribution. A sentence saying the open status holds until a `.tpm` can declare its package closed, at or after C, would keep it parallel to the ruling it extends.

## Verdict

**modify.** A10 and A11 block. Both are one-sentence repairs, and neither questions the ruled direction. A12 to A14 are residuals.
