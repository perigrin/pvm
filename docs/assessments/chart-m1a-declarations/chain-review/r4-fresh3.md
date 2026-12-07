# chain-review round 4: fresh reader H (fresh3)

Read cold. I read no r1–r3 report, repair diff or brief-r2/r3/r4 before writing this. The worktree was at `60ce774f`. I read the chain live through `git zhi` on 2026-12-07: `milestone show` for both milestones, and `issue list --all --format json` for both (22 + 14 issues, all pending). I also read the decision §3, the rulings (both 2026-12-06 sections), the minute as copied into the milestone body, and `internal/chart/cmd/ratchet/{oracle,compare}.go`. Dry-run evidence: `dryrun-*-r4.txt`.

**Recommendation: modify.** One blocking finding.

## Findings

### H1: BLOCKING. The aggregate bar criteria ignore §3's re-base, so a legal close cannot pass them

**Where:** chart-m1a-declarations: the milestone's exit-bar line, the bar issue (`01a24d84-bdbd`, "anchor"), and C1 (`01a24dbb-0068`, "anchor" and "committed baseline carries the own-scope figure at or above the RD-scope one"). chart-m1a-branching: the milestone's floor line `a >= b` on `oracle-exact-chart` against `oracle-exact-chart-rdscope`.

**Evidence.**
- Decision §3, bullet 4: "If the bar falls only because a run-time `require` no longer supplies facts that RD's file-wide scope gave, it is re-based on those sites, each listed." A re-base exists to lower the figure the own scope is held to.
- The bar issue defines `bar-lost` as sites "exact under RD's scope in this run and not exact under the chart's own, **less listed re-based sites**". The per-site check honours the re-base. C1's prose does too ("a re-base only for §3's run-time `require` sites, each listed").
- The aggregate criteria do not subtract the re-base:
  - `o >= b`: the `chart-ownscope` exact sum against the `chart` exact sum in `bar-rdscope.txt` (bdbd, C1, the milestone's exit-bar line);
  - `a + 0 >= b + 0`: baseline `oracle-exact-chart` against `oracle-exact-chart-rdscope` (C1; branching's milestone floor line).

**Bracket.**
- *Passes:* the re-base is empty (R = 0), or positional gains G elsewhere are at least R.
- *Fails:* R > 0 and G < R. Take 108 run-time-`require` sites re-based (codebase's regex estimate, minute F6) with no offsetting gains. Then `bar-lost 0` and `TestRebasedSitesListed` pass, because the decision's rule is met. But `o >= b` and `a >= b` are red. They can never go green without un-re-basing, which §3 does not ask.

So the chain contradicts itself. The milestone cannot close on the path §3 sanctions, and the executor is pushed to report a stop that is not one, or to remove the criterion. The size of R is unmeasured (minute: "two regex estimates, which disagree"). This is a live case, not a hypothetical one.

**Suggested action:** subtract the listed re-based count from the RD-side figure in each aggregate criterion. For example, `o >= b - $(grep -vc '^#' rebased-sites.txt)`, or a `rebased` count line the ratchet prints. The alternative is to drop the aggregate lines and rely on `bar-lost 0` plus a positive-sides check. Apply it in bdbd, C1, the declarations milestone body and the branching milestone body alike.

### H2: RESIDUAL. Nothing pins the oracle-mode `chart-ownscope` lines through the scope swap

**Where:** `01a24d84-bddd`, the scope swap.

The issue renames baseline keys: `oracle-exact-chart` becomes own-scope, and the RD figure becomes `oracle-exact-chart-rdscope`. It says nothing about the `oracle-grade:` subjects in oracle mode. A symmetric rename would be `chart` = own and `chart-rdscope` = RD, with `chart-ownscope` dropped. That rename passes every bddd criterion. But it turns red later criteria that require `n == 3` `chart-ownscope` lines: the bdbd and C1 anchors, `TestM1aRecords`' `bar-linear.txt` check, and the declarations milestone's exit-bar line.

The later criteria would catch it, so this is not blocking. **Suggested action:** in bddd, state that the oracle-mode subjects `chart` and `chart-ownscope` keep their bdbd meaning, or add one criterion asserting three `chart-ownscope` exact lines after the swap.

### Checked and found sound (no finding)

- **Oracle line format.** `printOracle` prints `oracle-grade: <subject> <corpus> exact N wider N wrong N no-answer N`, which has NF = 11 with `$9` = wrong. Per-marker lines have NF = 12. The awk criteria key on this correctly.
- **Timing keys.** `Compare` never compares timing keys ("Timing keys have no rule here"). So the `make chart-ratchet` guards (bd10, bddd) do not go red on noisy speed keys. Only `lex-overhead`'s absolute gate applies.
- **`lexer-rooted.txt`.** It is 122 lines at the base, which matches branching's `-le 122` criterion.
- **Cross-milestone edges.**
  - B7 (`bed5`) is blocked by C2 and C4, plus bddd and bd83, so the fix-up cannot land before the linear bar is recorded.
  - B8 (`bf39`) is blocked by C4.
  - Nothing in declarations waits on branching.
- **Milestone-body rows.** Every "Command named by its issue" row has an issue whose step replaces it: bc88, bca2, bcd8, bcf5, bd10, bd30, bd83/bda3, bdbd, bdf4, be15, and in branching be81, bea2, bef8, bf19.
- **The RD guard in bca2/bcbd.** It compares per corpus against the `rd` lines in `bar-rdscope.txt`, and bc40 requires those lines to be non-empty, so it is not vacuous.

## Not checked

No test or ratchet was run. I sampled issues and did not read all 36 bodies in full. A15/G11/G12 and the decomposer's five calls were not re-judged.
