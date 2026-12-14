# chart-review r1: pushback (plan quality): chart-consumer-api-a

Participant: pushback, round 1. Chain read through `git zhi` 0.7.2 (`milestone show`, `issue list --all --format json`, `issue show`) on pu `5a54ef4b`. Each criterion that runs cheaply was run with `sh -c` in a shared clone at `5a54ef4b`. The clone is in the scratchpad, not the repo. `make test`, `make chart-ratchet`, `g7.sh` and the chalk scripts were not run. The ratchet oracle was run once, to answer item 6.

## Recommendation: **modify**

The plan's structure is sound. Every issue has at least two negative scenarios. The graph is a DAG. The six prose milestone lines are each owned by an issue. Three criteria are wrong as written, and two of them pass on today's tree for a reason that has nothing to do with the work. Each fix is one line.

## Blocking

### PB1: ecde's "no prose criterion left" check cannot fail (blocking)
- **Issue:** `01a27252-ecde`, Close chart-consumer-api-a, negative scenario 1.
- **Evidence:** the `sed` range is `/^## Acceptance criteria/` (lower-case c), but the milestone heading is `## Acceptance Criteria`. The range is empty, so the pipeline ends in `exit 0`. Run against today's milestone, which still has 6 prose lines, the check exits **0**. With `Criteria` capitalised, the same pipeline counts the 6 lines.
- **Consequence:** ecde can close green while prose lines remain. Only the `--state complete` verify gate then reports them as "unverifiable", at the last step. That is the only backstop for ec5a (PB6).
- **Action:** change `Acceptance criteria` to `Acceptance Criteria` in the `sed` range. Then run it once against today's body and confirm it goes red.

### PB2: the K-R2 guard in eb5c and ecca has an escape hatch that is already open (blocking)
- **Issues:** `01a27252-eb5c` (two-way maybe), negative "`chart-accepted-perl-refused` is not above its committed 223 … unless a ruling on the rise is recorded". `01a27252-ecca` carries the same line.
- **Evidence:** the escape is `|| grep -q "chart-accepted-perl-refused" docs/assessments/chart-precedence-v2/rulings.md`. On pu, that string is already in rulings.md, in the 2026-12-11 entry "The scope swap's verdict-key moves" (01a24d84-bddd). So the check passes whatever the baseline says. A rebaselined rise to 400 would still be green.
- **Consequence:** K-R2 ("a rise goes to perigrin with its cause") has no guard. eb5c is exactly the change that can widen what the chart accepts.
- **Action:** key the escape on a heading this milestone writes, paired with perigrin's quoted words, as eaa1, eab2 and eac8 already do. For example: `grep -qE "A: chart-accepted-perl-refused rise.*perigrin: \"" …`.

### PB3: ec5a's `TestRecoverySkipsCarryReason` asks a Go test to read an issue body (blocking; SQE item 4)
- **Issue:** `01a27252-ec5a`, positive 2: "every test skipped for recovery skips with 'error recovery, milestone B', **and the list in this issue matches them**". Step 1 also writes that list into the issue body.
- **Evidence:** the list lives only in the chain. A Go test can reach it only by shelling out to `git zhi`, which makes a durable test depend on transient work state (ARCHITECTURE: "nothing durable cites [the chain]"). Otherwise the second half is silently dropped. Both outcomes are cheaper than the work, and the criterion's text then claims something its test does not check.
- **Action:** commit the list to a file, for example `internal/psc/testdata/recovery-skips.txt`. The test then checks two directions: the set of tests that skip with the reason equals the file, and each file entry skips with exactly that reason. Change step 1 to write the file instead of the body, and change the milestone "between A and B" line to match. The last negative (`! git grep 't\.Skip(Now)?\(\)'`) passes today as a regression guard, but it misses `t.Skip("")`. The file-based test covers that case too.

## Residual

### PB4: eaa1, eab2 and eac8: does the positive pass on a heading alone? (residual; SQE item 1)
- Each positive passes on the ruling heading alone. Each is paired with a negative that needs the heading and `perigrin: "` on the **same line**. Rulings entries are one-line bullets: on pu every entry is `- **Title** (context). … perigrin: "…"`. So the pair does require a quoted ruling. Mitigated.
- What remains: the `stop <id>: none|perigrin` lines in `a-start.md` and `a-loader-gaps.md` are typed by the builder, not derived from the figure. Nothing checks that `stop R2: none` agrees with the measured `oracle-exact-chart`. The resolution's `>= 8524` and ecca catch an R2 lie at the end. Nothing catches a K-R10 or J-R14 lie.
- **Action (optional):** have ea8d write the figure next to the stop (`R2 oracle-exact-chart N`). Then add a check that `N < 8524` implies `stop R2: perigrin`.

### PB5: eaed's "no golden edited" goes blind after eca6 (residual; SQE item 2)
- **Evidence:** `git diff --name-only --diff-filter=M 4413be47 -- "internal/infer/testdata/lowered/*.golden"`. After eca6 renames the directory, each golden shows as `R` (rename detection) or `D` (without it), never `M`. A golden that is moved and edited is also `R`. The non-vacuity check reads the tree at 4413be47, not HEAD, so it stays green.
- **Why only residual:** ec34's `TestPerlRecordedGoldensUnedited` and `TestPerlRecordedGoldensManifestComplete` hold the property durably, and eca6 re-runs both after the move. eaed's line is only a guard for the eaed→ec34 window.
- **Action:** note in eaed that the line is superseded by `TestPerlRecordedGoldensUnedited`. Optionally add `--no-renames --diff-filter=MD`.

### PB6: ec5a has no criterion that it replaced its milestone line (residual)
- eb11, ebfb, ec34 and ec80 each carry a `git zhi milestone show … | grep -q <test>` criterion. ec5a's step 27 says to replace the "between A and B" line, but no criterion checks that it did. Since ecde's check is vacuous (PB1), the only catch is the final verify.
- **Action:** add `sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestEditorKeepsLastParsedAnalysis"'`.

### PB7: the six prose milestone lines and who replaces each
| Milestone line | Owner | Criterion that checks the replacement |
|---|---|---|
| G1 chalk acceptance | eb11 | yes (`offline/chalk-accept.sh`) |
| G5 known-miss list | ec34 (half names ec46's test) | **no**: ec34 greps only `TestPerlRecordedGoldensUnedited` |
| G5 no golden edited | ec34 | yes |
| G8 | ebfb | yes (`TestG8SurvivorsDisagreeDiagnostic`) |
| §5.3 refusal codes | ec80 | yes (`TestRefusalCodesAsInferDiagnostics`) |
| between A and B | ec5a | **no** (PB6) |

Every line has an owner. Two replacements are not checked.
- **Action:** add `grep -q TestKnownMissListTwoWay` to ec34's milestone check.

### PB8: ec34 writes a test name into the milestone that ec46 creates (residual; SQE item 5)
- This is not a false red: milestone criteria run only at completion, after ec46, and ec46 → ec34 is a dependency edge. The risk is that ec46's builder renames `TestKnownMissGovernsPSCReaders` without editing the milestone line. Nothing in ec46 says to keep the name or update the line.
- **Action:** add a criterion to ec46: `git zhi milestone show chart-consumer-api-a | grep -q TestKnownMissGovernsPSCReaders`. Alternatively, have ec46 append its own half of the line.

### PB9: be81's SPPF check is pinned to `./internal/chart/...` (residual; SQE item 3)
- **Evidence:** be81's `TestSPPFViewOnBranchingLattice` runs `go test ./internal/chart/... -run …`. §9 lets the builder put the API package outside `internal/chart` (the milestone offers `internal/syntax`). In that case zero tests run, the `grep "--- PASS"` fails, and the result is a false **red**, not a silent pass.
- eb96 (13 criteria) and eba9 (9) use the same pattern, but each has a step to rewrite its own criteria. be81 has no such step.
- **Action:** use `go test ./... -count=1 -run "^TestSPPFViewOnBranchingLattice$"` in all 23 lines. The test name already selects the test, and that drops the rewrite steps.

### PB10: eca6 can break earlier criteria by renaming tests named for `lower` (residual)
- eca6 renames the "directory named for `lower`" and "repoints the ratchet". eaed and ec34 criteria name `TestLoweredGoldenRatchet`, and eaed and the milestone G5 line name `TestCheckCommandOnLoweredTree`. Completion re-runs every done issue's criteria. A natural rename in eca6 therefore turns these into false regressions at close.
- **Action:** in eca6, say that test names are kept, or list every criterion line that a rename must edit.

### PB11: bed5's "under both scopes" wording, and the oracle checks' subject regex (residual; SQE item 6)
- bed5's line is the only one with `n < 3`. All seven oracle-grade checks (bed5, eb5c, eb70, eaff, eac8, ec21, ecca) match `$2 ~ /^chart/`, and that matches both `chart` and `chart-rdscope` (`printOracle` in `internal/chart/cmd/ratchet/oracle.go` emits `chart`, `chart-rdscope`, `rd`). So every one of them also requires RD-scope `wrong` to be 0. That is the RD-era reading.
- I ran it on pu `5a54ef4b` (`go run ./internal/chart/cmd/ratchet oracle`, exit 0). It prints 6 lines matching `/^chart/` with NF 11: `chart` and `chart-rdscope` × {in-tree, T1, perl.git}. Every one has `wrong 0`, and the two subjects are identical today (8,524 exact). So `n < 3` and the regex both pass today, and the bed5 line is runnable.
- The risk is that bed5 turns branching on and decides branch points from the loader's tags, which `chart-rdscope` (RD's scope) does not see. An RD-scope wrong reading then fails seven issues for a reason outside A's G1.
- **Action:** say which is meant. If G1 means the chart under its own scope, use `$2 == "chart"`, require at least one line per corpus instead of `n < 3`, and drop "both scopes" from bed5. If the RD-scope zero is wanted until C, say so in the milestone, because it is an RD comparison carried through A.

### PB12: ecb7's G7 criteria check wording, not the invocation (residual; SQE item 7)
- `grep -q -- '-Ilib' internal/chart/offline/g7.sh` fails today (0 matches). Yet g7.sh already times with chalk's `lib/` as the first root and then perl 5.42.0's default @INC (`set -- "$chalk/lib" $perl_lib`; `g7-module.txt` `perl-lib:`). That is the same invocation as `-Ilib` from chalk's root. The cheapest path to green is a comment that contains `-Ilib`.
- The real question is whether `cmd/g7` → `load.Load(roots...)` adds the file's directory. A grep of g7.sh cannot answer it.
- `branching=on` is reachable honestly: bed5's `TestG7ReportsBranchingOption` replaces the `fmt.Println("branching=off")` that cmd/g7 hardcodes today. ecb7 depends on bed5.
- Headroom: recent medians are 81.1 and 87.3 ms against a 100 ms bound (13–19%), before the tags for every sub and branching are added. The convention says "cost criteria carry stated headroom", and G7 states none. The step's stop to perigrin covers an overrun, but a wall-clock bound run inside the completion verify, on a machine that is also running `make test`, can be flaky.
- **Action:** have cmd/g7 print its roots, and grep the recorded timing for chalk's `lib` first and no module directory. Record the headroom.

### PB13: critical chain and bottlenecks (residual)
- Critical chain: **16 issues**: ea8d → eadc → eb21 → eb47 → eb70 → ebc0 → ebd4 → ebe8 → ebfb → ec34 → ec46 → ec5a → eca6 → ecca → bf9a → ecde. That is well over the 6-issue warning line. It is the order §5 forces and the milestone's Design Rationale states, so I do not ask for it to be shortened.
- Fan-out: ea8d blocks 9 issues (a deliberate measurement gate). eadc blocks 6.
- Parallel lanes: branching (be50 → be66 → be81, bea2 → bebf), the API types (eb85 → eb96 → eba9), the refusal probe (ec6d) and eb11.
- No cycles. Dead edges: bed5 → 01a24dbb-008b and -00c0, and bf9a → 01a24dbb-00a1, all **cancelled**. On 0.7.2 a cancelled blocker does not block (observed in a scratch chain), so they are noise.
- **Action:** drop the edges to cancelled issues.

### PB14: sizing (residual)
- bed5 has 20 criteria (9 negative) and a 15 KB body. eb21, eaed and eb47 have 15–17 each. eb47's title joins four compile-time forms and a diagnostic with "and". These are all on or next to the critical chain.
- **Action:** consider splitting eb47 into the forms and the loader-gap diagnostic, and bed5 into the fix-up and the G7/cmd/g7 reporting.

### PB15: cost of the completion verify (residual)
- `--state complete` re-runs every done issue's criteria plus the milestone body. That includes `make test` about 4 times (milestone body, bf9a, ecde, and the resolution inside ecde's `--resolve`), `make chart-ratchet` about 8 times, the oracle 7 times, g7.sh twice, and two full copies of chalk (eb11). ecde plans `--timeout 900` per command; the total wall time is not stated. Measured: one oracle run took 3m00s wall here, against git-zhi's default `--timeout 300` per command, so an issue closed without `--timeout` has under 2 minutes of margin on each oracle criterion.
- **Action:** none required. Note the expected duration in ecde.

## Not checked
- Did not run `make test`, `make chart-ratchet`, `g7.sh` or chalk-accept, and did not run any of the `go test -run <name>` criteria. Those name tests that do not exist yet, so they are red by construction.
- Did not judge spec coverage. That belongs to the alignment lens.
