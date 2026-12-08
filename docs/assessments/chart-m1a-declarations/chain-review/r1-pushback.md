# chain-review round 1: pushback (plan quality), prefix P

**Recommendation: modify.** Blocking: 5. Residual: 10.

## What I read

- Tree at `3ae855b5` (worktree `s-m1a`). The live chain was read through `git zhi milestone show … --format json` and `git zhi issue list --milestone … --all --format json`. It matches the export in `chain/` (`5051f55d`) exactly: same bodies, edges and states, all 36 issues pending.
- Key map, taken from the edges the export README gives (O1→B5, B7 on A12/A15/C2, F1 on A16/C4, F2 on A17):

  | Key | Issue id prefix |
  |---|---|
  | O1 | `01a24d84-aacf` |
  | A1–A17 | `01a24d84-bc40` … `01a24d84-be15`, in creation order |
  | C1–C4 | `01a24dbb-0068`, `-008b`, `-00a1`, `-00c0` |
  | B1–B9 | `01a24d84-be2e`, `-be50`, `-be66`, `-be81`, `-bea2`, `-bebf`, `-bed5`, `-bef8`, `-bf19` |
  | F1–F5 | `01a24d84-bf39`, `-bf59`, `-bf77`, `-bf9a`, `-bfb8` |

- **Dependency graph.** It is a DAG; a topological sort succeeded. No issue directly blocks more than three others. No declarations issue depends on a branching issue, so declarations can close on its own as far as edges go. The longest chains I computed are 12 in declarations (O1 A3 A4 A5 A7 A8 A15 A16 C1 C2 C3 C4), 12 in branching (B1 B2 B3 B4 B6 B7 B8 B9 F2 F3 F4 F5) and 17 across both. These match the export README.
- **Step 2.5, folded in.** I confirmed the brief's mechanical pass:
  - every issue in both milestones yields at least one command;
  - I counted checkbox lines against paren spans in every issue body: no criterion line has zero spans or more than one;
  - no command is keyed on an issue id (`grep 01a2` over the extracted commands: 0).
- **Step 7.** I ran every extracted command except those that run `go test`, the ratchet, `make` or `milestone edit` (102 of 305), with `sh -c` from the repo root. The tree was clean before and after.
  - 21 are green today. Each is classified below: regression guards, or findings P1, P8 and P3.
  - For the 161 named tests, I grepped for `func TestX(` rather than running them. Only `TestBuildAllocsPerTokenBoundedJudged` (B2's guard) exists. Every other test-keyed criterion is red today for the right reason.
- **Brackets.** I built pass and fail fixtures in the scratchpad (since removed) and ran the criteria against them:
  - **A1's bar-record awk:** passes on 3 `chart` lines; fails on 2. The per-marker lines, with 12 fields, are correctly excluded by `NF == 11`, which matches `printOracle`'s format in `oracle.go`.
  - **A4/A5's RD-floor awk:** passes on an equal head. It fails when exact drops by 1, when wrong rises by 1, on an empty head, and on an empty base (no `FNR == NR` trap).
  - **C1/F1's baseline awk:** passes on own ≥ rdscope with `oracle-bar-lost 0`. It fails on `bar-lost na` and on a missing key.
  - **B1's census-rate awk:** passes under 0.42. It fails at 0.43, and on an extra `rate` row (for example a per-file row), which is a format trap worth knowing.
  - **P1's repaired form:** red today, as it must be.

## Blocking

### P1: BLOCKING. Every `milestone show | grep` criterion passes today, before its work, and always will

- **Milestones and issues:**
  - declarations: A14 (`01a24d84-bdbd`, positive 6) and C4 (`01a24dbb-00c0`, positives 2–3, negatives 1–2);
  - branching: F5 (`01a24d84-bfb8`, positive 2, negatives 1–3).
- **Evidence.** `git zhi milestone show <m> --format json` includes an `issues` array with every issue's full body. So each `grep -q "<string>"` matches the criterion's own text, or another issue's.
  - I ran all nine today, and all nine exit 0: rows 136, 179–182 and 301, 303–305 of the dry-run.
  - The declarations body alone already contains `oracle-grade: bar-lost 0`, from the bar-linear criterion, and `bar-linear.txt`.
- **Effect.** A14 can close without adding the bar to the resolution. C4 and F5 can close without writing Records.
- **Suggested action.** Read the field, not the document:
  - `sh -c 'git zhi milestone show chart-m1a-declarations --format json | jq -r .body | awk "/^## Records/,0" | grep -q "parse-calls-m6.txt"'`
  - `sh -c 'git zhi milestone show chart-m1a-declarations --format json | jq -r .resolution | grep -q "bar-lost"'`

  `jq` is installed. Both forms are red today (I bracketed this), and they turn green only when the Records or the resolution say it.

### P2: BLOCKING. The fix-up (B7) can land before chart-m1a-declarations completes, and its completion gate then re-runs the linear-stream criteria on a branching head

- **Milestones and issues:**
  - branching: B7 (`01a24d84-bed5`);
  - declarations: C1 (`01a24dbb-0068`), A14 (`01a24d84-bdbd`), A15 (`01a24d84-bddd`), C4 (`01a24dbb-00c0`).
- **Evidence.**
  - B7 is blocked by C2, not by C4. C4 says "Do not complete the milestone here; that is the orchestrator's". So the dispatch order lets B7 (and B8) merge while C3, C4 and the declarations `--state complete` are still pending.
  - `git zhi verify --help` says the gate "finds all done issues … and executes each command". So completing declarations re-runs, against the head of that moment:
    - C1's "The bar holds per site **on the linear stream**";
    - A14's and A15's live `ratchet oracle … bar-lost 0`;
    - the resolution's bar clause.
  - After B7 and B8, "doubly-kept sites are not `oracle-exact`" (branching body, "The bar as a floor"; B8's G12 grading). `bar-lost` can then rise above 0. Even if it stays at 0, the criterion no longer measures what its text says.
  - The result: declarations either cannot complete (a false regression), or completes on a measurement of the wrong stream. F5's positive 3 then needs declarations `completed`, so branching cannot close either.
- **Suggested action.** Give B7 a C4 blocker. Then either:
  - state in B7's Context that the orchestrator completes chart-m1a-declarations before dispatching B7; or
  - make C1's live criteria historical: read `bar-linear.txt` rather than re-running the oracle.

  The edge alone is not enough, because completion is not a chain node.

### P3: BLOCKING. F2's "a run taken after the fix-up" passes before F2's work, through A17's own criteria

- **Milestones and issues:** branching F2 (`01a24d84-bf59`); declarations A17 (`01a24d84-be15`).
- **Evidence.**
  - A17's `g7.sh` "appends the seven wall times, the machine and a `median <ms>` line to `g7-timings.txt`".
  - A17's positive (`sh internal/chart/offline/g7.sh`) and its negative (`! G7_BOUND_MS=1 sh …`) are re-run by A17's own close and by the declarations completion gate. Each run appends to the working tree.
  - F2's positive 1, `[ "$(grep -c "^median " …)" -ge 2 ]`, is then green with no post-fix-up run.
  - F2's negative, `grep -qiE "fix-up|branching"`, also matches any A17 header that says "re-timed after branching".
- **Suggested action.**
  - Have `g7.sh` print its result and write the record only when asked (for example with `G7_RECORD=1`), so a verification run never mutates the tree.
  - Have the script tag each median with the chart option's state, read from the binary, not typed: `median <ms> branching=on`.
  - Key F2 on `grep -q "^median .* branching=on"`.

### P4: BLOCKING. Paths outside `internal/chart` are edited without being on O1's question, and one of those edits comes before O1

- **Milestones and issues:** declarations O1 (`01a24d84-aacf`), A2 (`01a24d84-bc66`), A3 (`01a24d84-bc88`); branching B1 (`01a24d84-be2e`).
- **Evidence.** README Isolation (§11), line 444, binds: "a chart issue changes only `internal/chart/` unless perigrin rules another path in for it".
  - A2's Docs step edits `internal/parse/declarations/README.md`, and A2 has no O1 blocker. A2's only blockers are none; it blocks A3.
  - A3 edits the same README and `docs/contributing/core-module-declarations.md`.
  - Neither path is on O1's list. That list covers export_test, an accessor, `CORE.tpm`/`operators.go`, the lexer files, the RFC and `Makefile`.
  - B1 says "If the census needs a hook in `internal/lexer` … under the Isolation ruling", but B1 has no O1 edge.
- **Suggested action.**
  - Add both doc paths to O1's question.
  - Move A2's Docs step into A3, which is after O1, or add an O1 → A2 edge.
  - Add O1 → B1, or forbid lexer edits in B1 outright.

### P5: BLOCKING. A5 necessarily moves A2's pinned statement counts, says it moves no test, and names `CORE.tpm` entries that do not exist

- **Milestone and issues:** declarations A2 (`01a24d84-bc66`), A5 (`01a24d84-bcbd`).
- **Evidence.**
  - A2's `TestTPMStatementCounts` pins "`sub` 2,920, `multi sub` 381, `package` 55, `our` 27". I recounted over all 55 files: 2920 / 381 / 55 / 27.
  - A5 names "`internal/parse/declarations/CORE.tpm` (the file-test entries)" as its entrypoint. But `grep -E '^\s*(multi )?sub -[a-zA-Z]\b'` over `CORE.tpm` finds 0, and there is no `:prefix` file test anywhere. The 27 file tests are therefore new `sub` statements, and the count becomes about 2,947.
  - A5's "Tests this change moves. Expected: none in RD" omits A2's chart-side test. A2's criterion is re-run at completion.
- **Suggested action.**
  - Correct A5's entrypoint: the file tests are absent and are added.
  - List `TestTPMStatementCounts` among A5's moved tests, with the new count.
  - Or have A2 count against the files as shipped at that commit rather than the decision's figures.

## Residual

### P6: RESIDUAL. Completion gates will time out at verify's default 300 s

- **Milestones and issues:** both. Affected are the C4 and F5 closes, and every `make test` / `make chart-ratchet` / `--resolve` criterion, including those of the milestone bodies, A8, A13, B2, B3, B6, C3 and F4.
- **Evidence.**
  - `git zhi verify --help`: `--timeout` defaults to 300.
  - This repository's own records give `make test` 341 s and the ratchet 455 s ("about 8 min under load"), found in `docs/assessments`.
  - Postmortem `core-module-types.md` used `--timeout 900`.
  - No issue or milestone body names a timeout; `grep -- --timeout` over all bodies finds 0.
- **Suggested action.** C4 and F5 (and the orchestrator's completion step) name `--timeout 900` for `milestone edit --state complete`.

### P7: RESIDUAL. A `make chart-ratchet` exit of 0 is not the verdict guard the issues say it is, and its one timing gate is noisy

- **Milestones and issues:** declarations A8 (`bd10`) and A13 (`bda3`); branching B2 (`be50`), B3 (`be66`) and B6 (`bebf`).
- **Evidence.**
  - `compare.go` gates only `mayNotRise` (which includes `oracle-wrong`), `mayNotFall` (`tdt-aligned`, `precedence-covered`) and `lex-overhead` absolutely at ≤ 1.3.
  - `oracle-exact-chart` and `oracle-exact-rd` are in neither map. So "every ratchet answer key holds" (A13, B2, B3) is not what the exit tests: the chart's exact count can fall and the target still exits 0.
  - The only timing gate is `lex-overhead`, 1.202 in the baseline against 1.3. That is about 8% headroom on a shared 4-CPU machine.
  - After B7 the chart's lexing runs the branching mode. No issue measures `lex-overhead` then, yet B2, B3 and B6's ratchet criteria are re-run at branching's completion.
- **Suggested action.**
  - Where an issue claims verdicts unchanged, add an explicit equality on the answer keys against the committed baseline, from the run's own output.
  - In B5 or B6, measure `lex-overhead` with the mode on and state its headroom.

### P8: RESIDUAL. Checks that cannot fail, or that assert an exit code where they mean a message

- **A9** (`bd30`, negative 3): `! git grep -n "grammar\.Generate" -- cmd/… internal/psc/…`.
  - It is green today, and nothing in `cmd/` or `internal/psc` imports `internal/chart` at all (`git grep internal/chart -- cmd internal/psc`: none). So it cannot fail until M1b.
  - `TestStartupComputesNothingFromGrammar` is the real check. Drop this one, or say it is a forward guard.
- **B1** (`be2e`), **B5** (`bea2`), **B6** (`bebf`): `! env -u T1_CORPUS go test … | grep -q "--- PASS: …"` is green today, because no such test exists, and green on a compile failure.
  - Assert the skip text instead: `grep -q -- "--- SKIP: TestX"`.
- **A17 / F2** `! G7_BOUND_MS=1 sh g7.sh`: green when the script is missing or crashes.
  - Assert the script's failure message.
- **A7** (`bcf5`, negative 3): `! git grep … -- internal/chart/grammar/generate_core.go` is green if the generator lives in any other file, which is the builder's call.
  - Pair it with `test -f`, or grep the generator's package.

### P9: RESIDUAL. B9's miss and absent gates read only the committed baseline

- **Milestone and issue:** branching B9 (`01a24d84-bf19`), positive 3 and the milestone body's two lines.
- **Evidence.**
  - `grep -qx "chart-ratchet: tdt-branch-miss 0" baseline.txt` is satisfied by editing the baseline.
  - "Gated at 0" requires a `compare.go` change, which no criterion checks.
  - No issue after B9 runs the full ratchet; F1 runs oracle mode only.
  - `checkBaseline` and `keys_test` force the key to be printed, so this is partly guarded.
- **Suggested action.**
  - Add a `compare_test` case: `tdt-branch-miss` 1 against a baseline 0 is a regression.
  - Add one live `make chart-ratchet` to B9 or F1.

### P10: RESIDUAL. Sizing

The following issues have 12 or more criteria over several deliverables:

- **A11** (`bd66`, 20 criteria): `.tpm` and source resolution, Exporter tags, XS, custom and inherited import, builtin bundles, search order, cycles, unread imports, and the RD module-facts differential over the corpora.
- **A12** (`bd83`, 14).
- **B7** (`bed5`, 14).
- **B8** (`bef8`, 12).

Suggested action: split A11 into three issues: resolution with search order, cycles and unread; Exporter, custom import and builtin; the RD differential. The others are cohesive enough to keep.

### P11: RESIDUAL. Critical chain

- **Evidence.**
  - Chains of 12, 12 and 17 are each at least double the 6-issue warning.
  - C2's six interleaved full ratchets (about 45 minutes or more at 455 s each) sit on both milestones' path.
  - The highest-risk nodes on the path are A8 (the A9 stop on a verdict-moving swap) and A14/A15 (the `bar-lost 0` stop). Both are stops to perigrin, not estimates.
  - Unblocked starts: A1, A2, B1. Off-path work: A9, A10, B4, B5.
- **Suggested action.** None required. Note it in the execute plan.

### P12: RESIDUAL. Wall-clock assertions inside `make test`, and a criterion that mutates the tree

- **Milestone and issues:** declarations A9 (`bd30`) and A17 (`be15`).
- **Evidence.**
  - `TestEmbeddedLoadWithinBudget` (40 ms) runs under `go test ./...` beside the other packages on a shared 4-CPU machine.
  - A17's script appends to a committed file on every verification run (see P3).
- **Suggested action.** Keep the budget test out of the parallel suite, for example behind an env var that the issue's criterion sets. Fix A17's script as in P3.

### P13: RESIDUAL. Nothing checks that the "Command named by its issue" lines get replaced

- **Milestones:** both bodies.
- **Evidence.** Each of the 12 unverifiable lines has an owner:

  | Milestone | Owner | Line(s) |
  |---|---|---|
  | declarations | A3 | the differential |
  | declarations | A4 | RD verdicts |
  | declarations | A6 | RFC |
  | declarations | A7 | sync |
  | declarations | A8 | table swap, hand-kept classes |
  | declarations | A9 | start-up |
  | declarations | A12/A13 | positional |
  | declarations | A14 | bar, refused, re-base |
  | declarations | A16 | M6 list |
  | declarations | A17 | G7 |
  | branching | B4 | forest stages |

  B5 and B8 also replace lines that already carry a command.

  - No owner has a criterion that its replacement landed. C4 and F5 do not assert that none remain.
  - The suspect line yields `docs/rfcs/0001-type-libraries.md`, which `sh` runs with exit 126 until A6 replaces it.
- **Suggested action.** Add to C4 and F5:
  `sh -c '! git zhi milestone show <m> --format json | jq -r .body | grep -q "Command named by its issue"'`.
  It must read `.body`: the issue bodies quote the phrase, so a naive grep is vacuous in the other direction.

### P14: RESIDUAL. A15 renames the baseline keys but is silent on the oracle-mode subject names that later criteria depend on

- **Milestone and issues:** declarations A15 (`bddd`), with A14 and C1.
- **Evidence.**
  - A14's negative 4 and C1's records expect `chart` (RD scope) and `chart-ownscope` lines in oracle mode.
  - A15 makes `oracle-exact-chart` the own-scope figure.
  - If A15 also renames the oracle lines, A14's re-run criterion goes red at completion.
- **Suggested action.** A15's Context states that oracle-mode subject names stay as A14 defined them.

### P15: RESIDUAL. The calls, judged as plan items

None contradicts the decision or a ruling as far as plan quality reaches, and each is presented as a call:

- **G11, G12 and A15:** labelled "orchestrator's call".
- **D11 (no cache):** labelled a reading for chain-review.
- **Own declarations staying in the lexer** (B7) and **the library-operator end** (A13): the second is listed for perigrin in the pull request.
- **B1's thresholds:** 0.42 is 2 × K18's 0.21; 1.25 is 1.14 plus about 10% noise. They are encoded as B1's criteria, so an unconfirmed threshold is a hard gate. Confirming them here is what makes B1 executable. I see no reason to move them.
- **A12's build-then-load split:** it changes the chart's entry point, but A12's paths name only `load/begin.go`. Name where the entry point lives, since criteria key on test names in `./internal/chart/load`.

Lower-risk note: B5's golden is "captured at `100d59c8`". A4, A5 and A10 may legitimately touch the lexer, though A10 requires RD's tokens to stay identical. State that a declarations issue which moves the golden re-captures it with its reason.
