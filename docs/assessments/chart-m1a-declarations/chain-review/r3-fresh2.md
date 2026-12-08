# chain-review round 3: fresh reader (prefix G)

**Recommendation: modify.** Blocking: 2. Residual: 6.

## What I read

- Revision: worktree HEAD `e2cd8588`; base `100d59c8` (an ancestor). Chain read live on 2026-12-07 through `git zhi milestone show <m> --format json` and `git zhi issue list --milestone <m> --all --format json` for both milestones: 22 issues in declarations and 14 in branching, all pending. I read every body. I took the dependency edges from each issue's `blocks` field and checked them against each issue's Prerequisites.
- `git zhi verify <m> --dry-run` on both milestones, my own run: 195 and 125 rows.
- The decision's §3 and §4.2, the minute (copied into both bodies), the 2026-12-06 rulings sections, and `r1-direction.md` D4. Code: `internal/chart/cmd/ratchet/{oracle,main,compare}.go`, `internal/lexer/proto.go`, `forest.ParseWith`.
- Before writing this report I read no r1-\*/r2-\* report, repair diff, brief-r2 or brief-r3.
- I ran every criterion that needs no go test, ratchet or make (84 commands) at HEAD, to find any that pass before their work exists. Nine pass. All are guards, or survival checks of text that exists today, except one, which is R2.

## Blocking

### G1: BLOCKING. Branching step 4 (`bebf`) needs `cmd/g7`, which only declarations' G7 issue (`be15`) creates, and no edge orders them

- **Where:** chart-m1a-branching, "Build the chart's branching lattice from the lexer's mode, behind a chart option" (`01a24d84-bebf`). chart-m1a-declarations, "Time G7 on the chosen chalk module…" (`01a24d84-be15`).
- **Evidence:**
  - `bebf`'s paths are `internal/chart/cmd/g7/main.go` and `internal/chart/cmd/g7/main_test.go`, given as existing files. One step writes `TestG7ReportsBranchingOption` (`cmd/g7`), and one criterion runs `go test ./internal/chart/cmd/g7 -run "^TestG7ReportsBranchingOption$"`.
  - `be15` lists `internal/chart/cmd/g7/main.go (new)` and says "chart-m1a-branching's lattice-option issue makes `cmd/g7` report the option". That assumes `be15` lands first.
  - The edges (`blocks`) disagree. `bebf`'s only prerequisites are `be81` and `bea2`, and their ancestors are `be66`, `be50`, `be2e` and `aacf`. `be15` blocks only `bf59` and `008b`. `be15` itself waits on `bc40`, `bd30` and `bddd`, which sit deep in the declarations track behind the table swap and the scope swap.
  - At HEAD, `ls internal/chart/cmd/` shows only `ratchet`.
  - The branching body says steps 1 to 4 "need nothing from chart-m1a-declarations beyond the opening issue's Isolation ruling … so they run in parallel with it from the start". That claim is false for step 4.
- **Consequence:** `bebf` turns ready long before `cmd/g7` exists. Its criterion cannot pass at its own commit. The worker has two ways out, and both are wrong. It can stall. Or it can create `cmd/g7` itself, which takes over `be15`'s deliverable (a loader-driven, timed binary that needs `bd66` and `bd30`) and makes `be15`'s "(new)" and its "Here it prints `branching=off`: the chart has no branching option yet" false.
- **Suggested action:** move the `TestG7ReportsBranchingOption` step and its criterion out of `bebf` into the fix-up (`bed5`) or `bf59`. Both already descend from `be15`, through `00c0` and directly. The other fix is a `be15 → bebf` edge, but that serialises track (b)'s parallel steps behind the scope swap and falsifies the body's parallelism claim. Either way, correct the branching body's "Steps 1 to 4 need nothing…" sentence.

### G2: BLOCKING. No runnable criterion in either milestone checks §3's bar figure. The chain calls that figure the bar and the bar ruling quotes it, yet every command compares against a moving in-run arm

- **Where:** chart-m1a-declarations body, Design Rationale ("Re-measuring the RD-scope figure at `100d59c8` … That figure is the bar") and its exit-bar line ("is at least the chart's `oracle-exact` with RD's scope, as re-measured at M1a's start"). Issues `bc40`, `bdbd`, `0068`. chart-m1a-branching body ("The bar, as a floor"). Issues `bef8`, `bf39`, `bf77`.
- **Evidence:**
  - Decision §3 reads: "the ratchet's `oracle-exact` is at least what the chart scores with RD's scope, measured on the same corpora at M1a's start (… re-measure at the start rather than quote this)". The ruling "Strict bar" reads: "at least what it scores with RD's scope (8,524 on the corpora at the time)".
  - `bc40` records that start figure in `bar-rdscope.txt` and calls it "the figure §3 names".
  - `grep bar-rdscope` over every issue and both dry-runs finds only two kinds of reader. `bc40` checks that the record is well formed. `bca2` and `bcbd` guard the `rd` subject, which is RD the parser and not the chart under RD's scope.
  - No criterion compares the chart's own-scope exact, or the in-run RD-scope arm, against the `chart` lines in `bar-rdscope.txt`. `bdbd` says only that the figure "is reported beside it".
  - The bar `bdbd` builds, and that `0068`, `bf39` and both bodies run, is `bar-lost 0` against the RD-scope arm of the same run, plus own ≥ in-run RD-scope in the baseline. That is D4's remedy, and D4 is a residual, not a ruling: "Compare in one run, not against the figure frozen at the start". The chain adopts D4 without calling it a call, and it drops the decision's comparison instead of adding D4's beside it.
- **The case that passes and should fail:**
  - **Branching.** H5's one perl.git branch never rejoins. `bef8` marks unrejoined branches whatever the scope, so the site is marked, and not exact, under both the `chart` and `chart-ownscope` arms. Say that site was exact on the linear stream. The result:
    - `bar-lost` stays 0;
    - own ≥ in-run RD-scope still holds, and every `bf39` criterion passes;
    - own-scope exact falls one below the start figure;
    - `bf39` says to "leave each movement's cause to the verdict reading", and `bf77` explains the movement as "marked sites", so nothing goes to perigrin.

    `bef8` says "any drop below the bar is listed per site with its cause and goes to perigrin". As written, no step ever detects such a drop.
  - **Declarations.** If the RD-scope arm is converted lossily, both arms fall together and `bar-lost` stays 0. K10 shows `chartInputs` already drops library operators. Nothing pins the in-run arm to the base.
- **The case that fails correctly:** a site exact under RD's scope in the run and not under the chart's own gives `bar-lost 1`, and every bar criterion goes red. The per-site check itself is sound. What is missing is the anchor.
- **Suggested action:** keep `bar-lost 0` and add an anchor, as a criterion in `bdbd` (and the milestone's exit-bar line), `0068` and `bf39`. In the same oracle run, the `chart-ownscope` exact sum over the three corpora must be at least the `chart` exact sum in `bar-rdscope.txt`, per corpus or in total. That is the same awk shape `bca2` already uses for RD, keyed on `chart`. If the chain means to replace §3's start figure with the in-run arm, that changes the accepted decision's bar and goes to perigrin, not to refinement. Then remove "That figure is the bar" and "as re-measured at M1a's start" from the body, so the text stops asserting it.

## Residual

- **R1: residual, declarations body.**
  - The RFC criterion line still yields `docs/rfcs/0001-type-libraries.md` as a command, which would exit 126 at completion. `bcd8` replaces it.
  - The refused-module line ("Every module the chart refuses…") has no backtick span, so `verify --dry-run` drops it entirely. It is not even listed as `unverifiable:`, so the completion gate would not notice if `bdbd` left it unreplaced. `bdbd`'s last step names it.
  - Give the refused-module line a placeholder backtick span, or check both lines at the close (`00c0`).
- **R2: residual, `bcf5`.** `! git grep … -- internal/chart/grammar/generate_core.go` passes today and passes for good if the generator gets another name. §8 leaves file homes to the builder. `TestGeneratorIgnoresSpelling` carries the property behaviourally. Pair the grep with `test -f` on the named path, or key it on the package.
- **R3: residual, `bd30` and `be2e`.** `TestEmbeddedLoadWithinBudget` (40 ms) runs inside `make test` on a shared 4-CPU machine, and `TestBranchCensusWithinStop` may too if it re-times rather than reading `census.txt`. A timing test inside `make test` is flake risk against the 100% rule. Read the recorded values, or keep timing out of `go test ./...`.
- **R4: residual, `bdbd` and `bddd`.** After `bddd`:
  - in oracle mode, `chart` is still the RD-scope arm (`0068`, `bf39` and the body all key on `chart` and `chart-ownscope`);
  - the full-run key `oracle-exact-chart` becomes own-scope;
  - `bdbd`'s `oracle-exact-chart-ownscope` key is left undefined.

  This is consistent enough to pass, but a builder who reads "rename the keys" as renaming the subjects breaks `bdbd`'s and `0068`'s `chart-ownscope` criteria at completion. Say in `bddd` that the oracle-mode subject names do not change.
- **R5: residual, `bed5`.** I confirm the "own declarations stay in the lexer" call: `proto.go` records `subs` and `constSubs` as it lexes, so they are positional. One edge remains. `bed5` also says a `sub` on a discarded branch does not apply, which holds only if the branching lexer clones `subs` and `constSubs` per branch (`checkpoint.go` clones them). Add a fixture: `sub foo;` on one branch only, then `foo / 2` after the rejoin.
- **R6: residual, the calls.** These are presented as calls and do not contradict the decision or a ruling, so I confirm them:
  - D11, no cache beyond one parse;
  - K12, the library-operator end stays and is listed for perigrin;
  - A4, build then load;
  - the census thresholds of 0.42 per thousand tokens and 1.25, each derived from the spike's figures with its arithmetic shown.

  The orchestrator's G11, A15 and G12 calls are marked as calls. G12's "drops … go to perigrin" has no detector; see G2.

## Not checked

I ran no go test, ratchet or `make` target. I did not walk `bc66`, `bc88`, `bd66` or `bd83` criterion by criterion beyond the new-path dependency scan, and I made no perl one-liner checks of `constructs.txt`'s `{` rules.
