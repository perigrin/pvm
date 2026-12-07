# chain-review round 2: alignment (coverage) lens, prefix L

**Recommendation: modify.** Blocking: 2 (both new, both in the repairs). Residual: 15.

## What I read

- **Tree:** worktree `s-m1a` at `d07bf9af`.
- **Live chain, through `git zhi`:** both `milestone show --format json` outputs and `issue show --format json` for all 36 issues (all still `pending`, both milestones `open`). I fetched it fresh into a new scratch directory.
- **Dry runs:** `dryrun-*-r2.txt`.
- **Round-1 reports:** both, read in full.
- **`r1-repair.diff`:** read last, after my checks. The live chain matches what it describes.
- **Key map:** unchanged from round 1.

**Method.** For each of my blocking findings I first predicted what the repair would also have to touch. I then re-ran the check that proved the finding, and looked for what the repair broke.

**Bias.** I wrote L1 to L5, so I am inclined to find them met. Each release below rests on a command I re-ran, not on the repair table.

## My round-1 blocking findings

### L1 (= P2): released
- **Predicted:** B7 gains C4 as an ancestor; no cycle; the branching body's "waits for" text is updated; F1's C4 edge becomes redundant.
- **Re-run:** the dependency graph from the live `blocks` fields.
  - B7 now depends on A12, A15, B6, C2 and C4.
  - Every declarations issue is still an ancestor of C4, and no declarations issue has a branching ancestor.
  - So C4, which runs every declarations criterion, runs before any branching change can be in production.
  - The branching body and B7's Context now add that the orchestrator completes chart-m1a-declarations, so its completion gate also runs on the linear stream.
- **Released.** What remains is prose (L21).

### L2: released for coverage; the repair introduced L19
- §5.4's library `:infix` word now has a row in B1's construct table and a test in B7, `TestFixupLibraryInfixWord`.
- See L19 for the new defect.

### L3 (= P1): released
- **Re-run:** I extracted every `milestone show` criterion of A14, C4 and F5 from the live bodies and ran each today.
  - All are red except F5's "resolution still carries `tdt-branch-miss`". That one is meant to pass now: it guards that an existing resolution clause is not removed.
  - Each milestone body contains `## Records` exactly once, so `awk "/^## Records/,0"` reads only the Records section.
  - `jq` is installed (1.7).
- A tree where the Records have been written turns these criteria green.

### L4 (= P3): released for the record mutation; the repair introduced L20
- **Re-run:** A17's spec now prints by default and appends only under `G7_RECORD=1`.
  - Steps use the flag and criteria do not.
  - A17 gained a `cksum` negative: a run without the flag leaves the record unchanged.
  - F2 and the branching milestone criterion now key on a `median … branching=on` line, which no linear-stream run can write.
- A17's added negative stays within L4: it enforces the fix L4 asked for.
- See L20 for the new defect.

### L5 (= P4): released
- **Re-run:** I collected every backticked path outside `internal/chart` from all `paths:` lines and Steps.
  - Each one is either on O1's list or covered by its wording: "`expect.go`, `checkpoint.go`, `lexer.go` and their tests"; "a differential test in `internal/parse`"; `keyword.go`/`lexer.go`.
  - The remaining "missing" hits are relative paths inside `internal/chart`.
  - O1 now blocks A2 and B1.
- The extra O1 paths, the verdict readings and `tpm-differences.txt`, stay within L5, which asked for every such path.

## New findings

### L19: BLOCKING. B7's library-infix criterion is unconditional, but B1 allows the outcome under which it cannot pass
- **Where:** branching B1 (`01a24d84-be2e`) and B7 (`01a24d84-bed5`).
- **Evidence.**
  - B1: "If the census shows on perl 5.42.0 that no library infix word decides a segmentation, the `:infix` row's disposition records that". So the row may be "same segmentation" or "excluded".
  - B7's criterion still requires `TestFixupLibraryInfixWord`: "a `.tpm`-declared `:infix` word … decides a branch point after its import and not before".
  - Under B1's negative outcome there is no branch point to decide, so this criterion can never pass.
  - Its subject is already covered, conditionally, by B7's table-driven `TestFixupPerConstructRule`, which reads `constructs.txt`.
- **Suggested action:** make the test follow the row's disposition. If the row is branched, the word decides after its import. Otherwise no branch point arises at the word. Or drop the separate test and let `TestFixupPerConstructRule` cover the row.

### L20: BLOCKING. No issue makes `cmd/g7` report `branching=on`, so F2 and the branching G7 criterion cannot pass
- **Where:** declarations A17 (`-be15`); branching B6 (`-bebf`), B7 and F2 (`-bf59`); the branching milestone's G7 line.
- **Evidence.**
  - A17 says the `branching=` state is "the chart's branching option as `cmd/g7` reports it from the run, read from the binary … (`off` until chart-m1a-branching adds the option)".
  - The option does not exist when A17 writes `cmd/g7`, so A17's binary cannot read it.
  - A search of every branching body for `g7` or `G7` finds no issue that touches `cmd/g7`. B6 adds the option, B7 turns it on, and F2's paths are only `g7-timings.txt` and its steps only run the script.
  - F2's positive and negative criteria and the branching milestone line all require `^median .* branching=on`.
- **Suggested action:** give B6 or B7 the change "`cmd/g7` reports the chart's branching option", with a criterion that pins it. For example, the binary's output carries `branching=on` once the fix-up turns the option on. Alternatively, have A17's `cmd/g7` read the state from the same entry point B6 extends, and name that entry point.

### L21: RESIDUAL. Completion before the fix-up is prose; and the declarations postmortem is ambiguous
- B7 depends on C4 being done. Completing the declarations milestone before B7 is dispatched is the orchestrator's duty, stated in the branching body and in B7's Context. No criterion checks it.
  - B7 could carry `jq -r .state` = `completed` on chart-m1a-declarations, as F5 already does.
- Two statements pull against each other:
  - C4 says declarations is "ready for `crochet:review` and `crochet:postmortem`";
  - F5 says "M1a's postmortem covers both milestones".
- Completing declarations without its own postmortem is a skip, and it should be recorded as one.

### L22: RESIDUAL. The branching milestone's G7 timing line passes with branching off
- "… with branching on, median of seven runs (`sh internal/chart/offline/g7.sh`)" checks the bound only.
- The preceding line carries the `branching=on` record check, so this is weak rather than wrong.

## Round-1 residuals, re-read

**Mine.** L6 to L18 stand, with two changes:
- **L14:** the branching body's "starts after … bar is met" contradiction is fixed. O1's "under a split (D22, perigrin's, not asked here)" is unchanged.
- **L6:** unchanged. `dryrun-*-r2.txt` still show 19 and 16 milestone rows. Declarations still has 13 "Command named by its issue" lines and branching 4, and three of those lines yield no dry-run row.

**Pushback's (P6 to P15).** I promote none.
- **P13** is my L6, and it remains residual. Every line has an owner, and the gap is a missing backstop. Its suggested `jq -r .body | grep` check in C4 and F5 would also close L6.
- **P6** (verify's 300 s default timeout against `make test`'s recorded 341 s) could make many criteria time out. I confirmed only `verify --timeout` (default 300). I did not establish what timeout `issue edit --state done` applies, so I cannot ground a promotion. It is pushback's lens.
- **P14:** if A15 renames the oracle-mode subject lines, A14's re-run criterion goes red at completion. Plausible, but it stays a wording fix. Residual.

## Not re-examined

- My round-1 coverage enumeration and residual mapping, beyond the L2 row. The repair diff touches nothing else in coverage.
- The export README's edge list.
- A2 and A5's statement-count repair (P5), beyond reading the two counts. It is pushback's finding to release.
- No tests or ratchet were run.
