# chain-review chart-consumer-api-a, round 1: alignment (coverage lens)

**Recommendation: modify.** Four blocking findings: AL1, AL2, AL3 and AL4. Each is small to fix. The chain covers milestone A, and the old issues are disposed as the design says. The failures are in the routing of stops and in two statements the chain makes that are false.

**What I read.** origin/pu `5a54ef4b`. That covers the design `docs/plans/2026-12-13-chart-consumer-api-design.md`, the minute `docs/assessments/chart-consumer-api.md` and the rulings `docs/assessments/chart-precedence-v2/rulings.md` from 2026-12-13 to 2026-12-14. I also read `git zhi milestone show chart-consumer-api-a` (42 issues) and all 42 bodies from `git zhi issue list --milestone chart-consumer-api-a --all --format json`. Finally I read the issue lists of chart-m1a-branching and chart-perly-w4-followups. I edited nothing.

## Coverage, by the numbers

| Input | Count | Covered | Notes |
|---|---|---|---|
| Goal rows assigned to A (G1, G1a, G5, G7, G8) | 5 | 5 | G1: eb11, ecca and the `oracle-wrong` guards. G1a: ec21. G5: ec34, ec46, ec93. G7: ecb7. G8: ebfb |
| §5.3 row A deliverables (counted separately) | 15 | 15 | Import tags (eb21, eb32, eb47, 1aa9). Settling in `resolve` (eb70, dd0e). G1a. `Node` with the SPPF and CST types (eb96, eba9). `infer` on `Node` (ebc0, ebd4, ebe8, ebfb). `Reanalyze` (ec0f). Delete `lower` and the old `infer` (eca6). `psc` batch (ec46) and editor (ec5a). Probe (ec6d). Perl-refused codes moved to `infer` (ec80). Re-key (ec93). Prototype rule-out (ebe8). Behaviour between A and B (ec46, ec5a) |
| 2026-12-14 ruling ("It should follow Perl") | 1 | 1 | eadc (loader `@INC`), eaed (`-I`, roots and fixtures), eaff (ratchet roots), eb11 and ea8d (chalk measured with `-Ilib`) |
| Minute, "To perigrin" | 4 groups | 4 | R2 goes to eaa1. K-R10 goes to eab2. R-P21 / L-R3 go to eac8. The R-P29 group was answered by the ruling and goes to eadc and eaed. The stop routing is incomplete: see AL1 |
| Minute, "To A's start" | 5 | 5 | All five are in ea8d's table. K-R2 is there too |
| Minute, "To A's refinement" rows | 50 | 50 dispositioned; 49 carried as stated | F3's "A times `infer` and reports it" has no issue: see AL2 |
| chart-m1a-branching open issues | 13 | 13 | Absorbed: be50, be66, be81, bea2, bebf, bed5, bf19, bf9a (8). Cancelled, each with its reason: bef8, bf39, bf59, bf77, bfb8 (5). The census be2e is done |
| chart-perly-w4-followups open issues | 13 | 13 | 1aa9 and dd0e absorbed, 11 stand. The minute's A5 says 12: see AL7 |
| Issues with both positive and negative criteria | 42 | 42 | No criterion line is prose. Every prose line in the milestone has an issue that replaces it (eb11, ebfb, ec34, ec5a, ec80) |
| Scope creep beyond A | — | 0 | Nothing builds B's recovery or C's retirement. bea2's mode-off token differential is the milestone's own stated disposition |

I checked in a scratch repo on the installed binary that a cancelled blocker releases the issue it blocks. So bed5's blockers 008b and 00c0 and bf9a's blocker 00a1, all cancelled, strand nothing.

## Findings

### AL1 — blocking — the K-R10 stop does not hold the work that triggers it (eadc, eaff)

- **Issues:** `01a27252-eadc` (loader `@INC` and "Can't locate"), `01a27252-eaff` (ratchet roots), `01a27252-eab2` (the K-R10 / J-R14 stop).
- **Evidence:** eab2's body says: "`psc`'s `-I` (which makes 'Can't locate' reachable) and the loader's export and gap work wait for this issue." eab2 blocks eaed, eb21 and eb32 only. eadc is blocked only by ea8d. Yet eadc is the issue that builds "Can't locate" and the loader-gap rule (`TestLoadCantLocateWhenINCKnown`, `TestLoadGapWhenINCUnknown`). eaff is blocked only by eadc. It gives the ratchet a known `@INC` for every corpus, which is exactly where "Can't locate" starts refusing whole files. K-R10 measures those refusals over mdtest, T1 and chalk.
- **Consequence:** If the chain is followed literally, eadc and eaff can land "Can't locate" refusals in the loader and the ratchet before perigrin rules on K-R10. That bypasses a "To perigrin" stop. eaff's "ratchet holds its baseline" criterion would go red, but that is a failure discovered after the fact, not a hold before the work starts.
- **Suggested action:** Add an edge so that eab2 blocks eadc. eaff and eb11 are then held transitively.

### AL2 — blocking — the milestone says A times `infer` and reports it; no issue does (F3, G3)

- **Issues:** the milestone body (the F3 row under "To A's refinement"). Candidates for the step: `01a27252-ec5a` and `01a27252-ec46`.
- **Evidence:** The milestone reads: "F3 | **Not taken** in A: G3 is B's row; A times `infer` and reports it (G3's 'timed and reported')." I searched all 42 bodies for `latency`, `keystroke`, `p50`, `p99`, `edit5k` and `timed`. Nothing times `infer` or reports a figure.
- **Consequence:** The milestone states something that is not true of its chain. Under the discernment rules a false claim in the subject is a defect.
- **Suggested action:** Pick one of two fixes. (a) Add a step and a report-only criterion to ec5a, the editor issue, that times `infer` on `edit5k.pl` and records the figure, ungated. (b) Change the F3 row to "Not taken in A; G3, `infer`'s timing included, is B's."

### AL3 — blocking — the F23 and K-R2 stops have no issue that waits for or records perigrin's ruling, and ea8d's guard passes on another stop's ruling

- **Issues:** `01a27252-ea8d`, `01a27252-ecb7` (G7), `01a27252-eb5c` (two-way "maybe").
- **Evidence:** ea8d writes `stop F23:` and `stop K-R2:` lines. Its only guard is `! grep -qE "^stop .*: perigrin$" … || grep -q "A.s start:" rulings.md`. The R2 ruling heading that eaa1 writes ("A's start: oracle-exact below the floor") satisfies that guard, and so does eab2's heading. So a `stop F23: perigrin` with no ruling passes whenever R2 or K-R10 has one. No issue waits for an F23 or K-R2 ruling: ecb7 and eb5c are not blocked on one. eb5c only "send[s] a rise … to perigrin", and ecb7 only "stop[s]" on its own re-timing. ecde's "every stop sent to perigrin has a ruling recorded" runs only at the close.
- **Consequence:** A criterion passes before its work exists, which is a defect. In addition, two of the milestone's own stops ("G7 over 100 ms after the tags (F23)", and a K-R2 rise going to perigrin) hold nothing until the very end of the milestone.
- **Suggested action:** Give ea8d's guard one named heading per stop, for example `A's start: F23` and `A's start: K-R2`, and check each against its own `stop <id>: perigrin` line. Also add either one "Put … to perigrin" issue covering F23 and K-R2, or a wait on that ruling in ecb7 and eb5c. Note that F23 and K-R2 are not "To perigrin" residuals in the minute. The milestone made them stops, so the chain has to route them.

### AL4 — blocking — bea2 hands work to M5, a milestone this design removed (§5.4)

- **Issue:** `01a24d84-bea2` (absorbed).
- **Evidence:** The body says: "**G15:** checkpoints in branching mode are left to M5 by name; say so in `checkpoint.go`." Under the design the route is A → B → C. Incremental reparse, which was M5's, is "built after C only if G3 fails without it" (§5.3). §5.4 says an issue that hands work to a removed milestone is re-scoped. The milestone's own disposition table names M2 and M6 explicitly, and M5 was missed.
- **Consequence:** Followed literally, the step ships a code comment that names a milestone which does not exist.
- **Suggested action:** Re-scope it to "left to incremental reparse, which is built after C only if G3 fails without it (§5.3)". Make the same change to the comment `checkpoint.go` is told to carry.

### AL5 — residual — an RD test imports `lower`, and the chain does not say what happens to it (eca6)

- **Issue:** `01a27252-eca6`.
- **Evidence:** At origin/pu, `internal/parse/parenpos_test.go` imports `tamarou.com/pvm/internal/lower`. eca6 requires "Nothing anywhere in the tree imports `internal/lower`", and its step says "report any importer rather than deleting". eaed says RD's own tests are not touched. Nothing names this file.
- **Consequence:** eca6 will stop on a known importer. Resolving it means editing an RD test in A, which pulls against the anti-goal that RD is not adapted.
- **Suggested action:** Name `parenpos_test.go` in eca6 and give it a disposition: delete it with the reason that `lower` is gone, or move its assertion to C. Get perigrin's ruling if either reading touches the anti-goal.

### AL6 — residual — chart-m1a-branching is not completed and has no record of the move

- **Evidence:** `git zhi milestone list` shows chart-m1a-branching at 6/6 done but not complete. Its Records carry no line saying its work moved to chart-consumer-api-a. bfb8's cancellation reason says "the orchestrator closes chart-m1a-branching, recording that in its Records".
- **Suggested action:** This is the orchestrator's job, not the chain's. Do it before execute starts so that `git zhi milestone list` does not show an apparently live sibling.

### AL7 — residual — the count of chart-perly-w4-followups issues

- **Evidence:** The minute's A5 says "the 12 chart-perly-w4-followups issues". The milestone disposes of 13: 2 absorbed and 11 that stand. All 11 that stand are still pending in that milestone with their reasons.
- **Suggested action:** None for the chain, because every open issue is covered. Note the discrepancy in the chain-review minute.

### AL8 — residual — "Inference never feeds a parse" (§5.2) has no pin

- **Evidence:** No body names it, and no test checks that `infer` never re-runs the chart. The anti-goals copied into Conventions do not include it.
- **Suggested action:** Optionally add a negative criterion to ebc0 or ebfb, for example that the new `infer` package does not import the chart's `forest.Parse` or `recognize` entry points.

## Dispositions checked against the design

- **Absorbed issues are re-scoped.** No body says `bar-lost`, `rdscope`, M2, M6, "keep both" or "cannot be known", except to deny them. bed5 reads the loader's tags and takes a fact it cannot detect as absent. bf19 drops `tdt-branch-marked`. be81 adds `TestSPPFViewOnBranchingLattice`. bea2 keeps the mode off for RD. bf9a records what M1a lost under `docs/assessments/`.
- **Cancelled issues carry a `## Cancelled` reason** that matches the milestone table: bef8, bf39, bf59, bf77 and bfb8.
- **"To A's start" is in one issue.** All of it is in ea8d, with sections for R2, K-R10, J-R14, F23, I-R7, H-R15, C7 and K-R2, and `stop` lines for R2, K-R10, J-R14, F23 and K-R2.
- **"To perigrin" holds for a ruling except where AL1 and AL3 say otherwise.** eaa1 holds eb21 and eb5c. eab2 holds eaed, eb21 and eb32. eac8 holds ecca. Each records perigrin's words under a fixed heading and has a criterion checking for `perigrin: "`.
