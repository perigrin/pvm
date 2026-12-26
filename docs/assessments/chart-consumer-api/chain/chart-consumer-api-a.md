<!-- zhi:milestone chart-consumer-api-a -->
# Milestone: chart-consumer-api-a

```yaml
name: chart-consumer-api-a
due: 2027-01-29T00:00:00Z
resolution: "sh -c 'set -e; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit; b=internal/chart/testdata/ratchet/baseline.txt; test ! -e internal/lower || { echo \"internal/lower still exists\"; exit 1; }; if git grep -nE \"internal/lower\\\"|parse\\.(Node|NewSession|Session|Parse\\(|ParseFileFrom|ParseSourceFrom|ReparseIncremental|IncrementalRepair|TreeDiffShifted|CoreBuiltin|CoreOperator|SlotAt)\" -- internal/infer internal/psc cmd/psc test/e2e; then echo \"lower or RD parser still read by infer, psc or e2e\"; exit 1; fi; go run ./cmd/psc check --help | grep -qE -- \"(^|[[:space:]])-I,\" || { echo \"psc check has no -I flag\"; exit 1; }; grep -qx \"chart-ratchet: oracle-wrong 0\" \"$b\" || { echo \"baseline oracle-wrong is not 0\"; exit 1; }; awk \"\\$2 == \\\"oracle-exact-chart\\\" { f = 1; if (\\$3 < 8524) bad = 1 } END { exit bad || !f }\" \"$b\" || { echo \"baseline oracle-exact-chart below 8524\"; exit 1; }; make test; sh internal/chart/offline/g7.sh'"
created: 2026-12-14T02:00:52.69578907Z
state: open
```

# chart-consumer-api-a

Deliver milestone **A** of decision `docs/plans/2026-12-13-chart-consumer-api-design.md`, "Consumer API, and `psc` moves" (§5.3), on pu from `4413be47`. The decision was accepted on 2026-12-14, when crochet:assess reached a fixed point at round 12 on revision `d261df6d` (minute `docs/assessments/chart-consumer-api.md`, copied in full below). §5.2a was amended the same day by perigrin's ruling on `@INC`, "It should follow Perl". Milestones B (error recovery) and C (retire RD) stay in the design; they are each their own decision and chain, and nothing here builds them.

**A delivers** (§5.3 row A): §5.2a's import tags, settling hints in `resolve`; §5.1's `Node` interface and its two types (SPPF view and CST); `infer` rewritten on `Node`, with `lower` and the old `infer` deleted; G8's diagnostics; `psc`'s batch and editor paths on the chart and the new `infer` (perigrin: "Move psc at A"); refusal codes and the conformance corpus re-keyed to the chart's, except codes whose input perl refuses and the chart accepts, which move to `infer` as diagnostics with their codes. **Rows:** G1, G1a, G5, G7, G8. G2 and G3 are B's; G4 and G6 are C's.

**Rulings bind.** perigrin's, in `docs/assessments/chart-precedence-v2/rulings.md`: the 2026-12-13 entries from "The chart's consumer API" onward, and the 2026-12-14 entry "`psc`'s extra roots" ("It should follow Perl"). Each is quoted in the design where it applies. The 2026-12-14 ruling removes the file's own directory and any project `lib` from the loader's `@INC`: the loader searches `use lib` and `BEGIN { unshift @INC }` earlier in the file (most recent first), then `-I` as passed, then `PERL5LIB`, then the resolved perl's default; "Yes, .tpm locates (Recommended)" stands.

## Acceptance Criteria

Each runnable line is one command. Commands that need the corpus set `T1_CORPUS` themselves. A path or key named "suggested" is the builder's to choose (§9); whoever renames it edits this line in the same pull request.

- [ ] G5: the whole suite passes on the chart (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test'`)
- [ ] G5 / §5.2: `lower` is deleted (`test ! -e internal/lower`)
- [ ] §5.3 A: `infer`, `psc` and the e2e harness read neither `lower` nor RD's parser (`sh -c '! git grep -nE "internal/lower\"|parse\.(Node|NewSession|Session|Parse\(|ParseFileFrom|ParseSourceFrom|ReparseIncremental|IncrementalRepair|TreeDiffShifted|CoreBuiltin|CoreOperator|SlotAt)" -- internal/infer internal/psc cmd/psc test/e2e'`)
- [ ] §5.2a (ruling 2026-12-14): `psc check` takes `-I` (`sh -c 'go run ./cmd/psc check --help | grep -qE -- "(^|[[:space:]])-I,"'`)
- [ ] G1: `oracle-wrong` is 0 over the forest in the committed baseline (`grep -qx 'chart-ratchet: oracle-wrong 0' internal/chart/testdata/ratchet/baseline.txt`)
- [ ] G1: chart `oracle-exact` is not below its figure at acceptance, 8,524 (`awk '$2 == "oracle-exact-chart" { f = 1; if ($3 < 8524) bad = 1 } END { exit bad || !f }' internal/chart/testdata/ratchet/baseline.txt`)
- [ ] G1: the ratchet shows no regression against the committed baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet'`)
- [ ] G1: every file of chalk's `lib/` and `script/` is accepted, measured from chalk's root, /home/user/perigrin/chalk, with `-Ilib`, as perl would be invoked there. The measuring command is the builder's; the issue that builds it replaces this line with it.
- G1a was dropped by perigrin on 2026-12-26 ("Drop it"): `docs/plans/2026-12-26-chart-inferred-readings-amendment.md`. Mentions of its figure below are history.
- [ ] G5: the known-miss list governs every reader of the perl-recorded infer goldens (the infer ratchet, `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden`, the `calls/imported_block.pl` pin): each skips a listed miss and fails if it starts matching. (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissListTwoWay$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissListTwoWay (" && T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestKnownMissGovernsPSCReaders$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissGovernsPSCReaders ("'`)
- [ ] G5: no perl-recorded golden under the infer golden directory (today `internal/infer/testdata/lowered`) is edited to match a pick of `infer`'s; a miss leaves `matching.txt` and enters the known-miss list. (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPerlRecordedGoldensUnedited$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRecordedGoldensUnedited ("'`)
- [ ] G7: a one-shot parse of the chosen chalk module reaches its first result within 100 ms of process start, median of seven (`sh internal/chart/offline/g7.sh`)
- [ ] G8: every node whose surviving readings disagree on the analysis is a diagnostic naming the site and, where one decides it, the declaration to add to a `.tpm`; survivors that agree produce no diagnostic; a node cut by `infer`'s branching bound is a G8 diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^(TestG8SurvivorsDisagreeDiagnostic|TestG8NamesDecidingDeclaration|TestG8SurvivorsAgreeNoDiagnostic|TestG8BranchingBoundCut)$" -v 2>&1 | grep -c -- "^--- PASS: TestG8" | grep -qx 4'`)
- [ ] §5.3 A: every refusal code whose input perl refuses at compile time but the chart accepts (`call_arity` and `ref_scalar_slot` at least) is an `infer` diagnostic with its code; the probe of every code is committed. (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRefusalCodesAsInferDiagnostics$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalCodesAsInferDiagnostics ("'`)
- [ ] §5.3 A, between A and B: on a broken buffer `psc check` reports the chart's refusal and no other diagnostic for that file, the editor keeps the last parsed version's analysis, and each repair test that needs recovery is skipped with the reason "error recovery, milestone B". (`test "$(go test ./internal/psc -run '^(TestCheckOnBrokenFileReportsRefusalOnly|TestEditorKeepsLastParsedAnalysis|TestRecoverySkipsCarryReason)$' -count=1 -v | grep -c '^--- PASS: ')" = 3`)

## Context

**The pipeline today.** `psc` runs RD: `internal/parse` parses to `*parse.Node`, `internal/lower` turns that into about 45 kinds (`lower.File`, about 2,700 non-test lines), and `internal/infer` types it (about 6,800 non-test lines; 137 type-switch cases on `lower`'s types, keyed by `lower.ID`, C7). `psc check`, `analyze`, `parse` and the LSP (`internal/psc/check_command.go`, `analyze_command.go`, `parse_command.go`, `lsp.go`, `incremental_analyze.go`) all go through `parse.Session` (`ParseFileFrom`, `ParseSourceFrom`, `ReparseIncremental`). `incRoots` builds `@INC` from `PERL5LIB` and the resolved perl's library (`perl.StaticPerl`, `perl.INC`); RD's session also searches the file's own directory. `psc` has no `-I` flag. `infer.NewProjectIndex(dir, inc...)` searches `dir/lib` and parses modules with `parse.ParseFileFrom`; `psc` passes a `nil` index in production (C5). `test/e2e/psc_check_test.go` imports `lower`.

**The chart today.** `internal/chart` (orientation: `internal/chart/README.md`, which is test data) runs `forest.Parse(tab, src, scope)`: lex (`lex.Lex` over `internal/lexer`), narrow, judged recognition, `forest.Build`, `forest.Resolve`, and the readings count. A refused file gets a `Refusal` and no forest. Scope comes from the loader (`internal/chart/load`: `Load(src, dirs...)`, `ModuleFacts`), which reads `use` statements and `BEGIN` blocks from the un-narrowed forest, reads a module's facts from its `.tpm` or its own chart forest, and records what it cannot read as unread with a reason. The lexer marks features "maybe on" after a `use` of a module that is no quiet pragma (`featuresAfter`, `mayBeOn` in `internal/chart/lex/lex.go`); "maybe" is one-way, and `isa` and `class` are decided from `On` alone. `forest.Parse` returns no byte offsets (C6). Nothing outside `internal/chart` consumes the forest. The stream is linear: the branching work of chart-m1a-branching has not landed (only its census, `01a24d84-be2e`, is done: 275 branch points, the linear stream matches perl at 249, differs at 15, 11 unknown; chalk has none).

**Measurement.** The ratchet (`make chart-ratchet`, `internal/chart/cmd/ratchet`) grades the chart per oracle site against perl's committed facts (`internal/chart/testdata/oracle/`; `go run ./internal/chart/cmd/ratchet oracle`); baseline `internal/chart/testdata/ratchet/baseline.txt` holds `oracle-exact-chart 8524`, `oracle-wrong 0`, `chart-accepted-perl-refused 223`. Corpus `@INC` comes from `corpusRoots` (`verdicts.go`, `oracle.go`). `make test` is `go test ./... -count=1` plus `make chart-absence-reference`; it never runs the ratchet. G7 is timed by `sh internal/chart/offline/g7.sh` on the module `internal/chart/testdata/m1a/g7-module.txt` records. The infer goldens under `internal/infer/testdata/lowered` (227 fixtures, 227 in `matching.txt`) are written from what perl does; `TestLoweredGoldenRatchet` lets `matching.txt` only grow.

**What reads RD today** is the design's §2 table: `lower` (13 files), `infer` (6), `psc` (8), `conformance` (5), `chart/cmd/ratchet` (5), `chart/cmd/g7`, `parseoracle`, and helpers the chart uses from `internal/parse` (`DeclarationFile`, `DirLoader`, `ReadSource`, `XSSubs`, `Shape*`, `IsReadlineTerm`, `InterpolatesCode`, `PerlLines`). At A, `lower`, `infer` and `psc` stop reading RD's parser. RD's parser, its helpers, the ratchet's RD subject and the RD differentials in `make test` stay until C (anti-goal: no new RD comparison; keeping the loader differential current is not a new one, N9).

**Conventions that bind every issue.** From `CLAUDE.md`, the design's §7 and the chart milestones before this one.
- **`make test` at 100%** before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set explicitly; closing an issue runs it, then restores `test/e2e/.perl-version`. An issue whose subject is a ratchet key or G7 names that run in its own criteria.
- **README first.** `internal/chart/README.md` is test data, evergreen, present tense, no rulings, ids, § references or dates. Each PR first corrects the README lines its change makes false. The new API package gets its own orientation in the same style.
- **Perl's parse is the arbiter.** Every claim about perl names its version (5.42.0 is installed). Each case of what the loader detects is answered by what perl does (perigrin: "That's the answer to all of these questions … 'what does Perl do?'").
- **Test + golden together**, the commit message giving the reason. A G1a miss never edits a perl-recorded golden.
- **Behaviour-change issues** start: apply the change alone; run `make test`; compare the red tests with the issue's list of tests the change moves; report any red test not on that list rather than fixing it silently.
- **Mutation proofs.** A test that pins a property is shown red under a mutation that breaks it.
- **No workarounds.** A cache, a heuristic pick, or any remedy outside the decision goes to perigrin.
- **Anti-goals** (design §6) are failures even with every row green: a silent choice that changes the analysis; `oracle-wrong` above 0 at any point; a consumer reading a lattice node, an `Alt` or a rule-position node; RD extended, adapted or newly compared against; a hand-kept builtin or operator table beside `CORE.tpm`.
- **Criteria form.** One runnable command per checkbox, keyed on test names, files or ratchet keys, never on issue ids. Cost criteria carry stated headroom.
- **Citations.** Decisions and issue bodies name symbols, never `file:line`.
- **Model labels.** Every issue carries `model:opus` or `model:sonnet` (see Model guidance).

## File Structure

Paths on pu at `4413be47`. "New" marks what does not exist; new homes are suggestions (§9 leaves the API package's name and location to the builder).

- **The consumer API (new).** One package outside the chart's internals (suggested `internal/chart/cst` or `internal/syntax`): `Node`; the SPPF view over `forest.Forest`'s arrays (no node allocated per read, no pointer layout); the CST type (outlives its forest); symbol and rule names from the committed grammar (`internal/chart/grammar`); byte spans; identity; marks. A test that no consumer outside `internal/chart` imports `forest`, `recognize` or `lex` internals.
- **`internal/chart/forest/` (modified).** Byte offsets out of `Parse` (C6); `resolve.go` settles every `fs.Maybe` from the loader's tags, lifts the qualified-name shortcut, and settles `subname ::= BAREWORD | PRIVATEREF` (C10/J-R2); hint and lexical-export ends at the enclosing block (`TestResolveLexicalImportEndLimit` changes, N7); `facts.go` (`SubjectFacts`). Branching: `forest.go` (`Build`, `Narrow`), `readings.go`, `ChartRefusal` (be50, be66, be81).
- **`internal/chart/lex/` and `internal/lexer/` (modified).** Two-way "maybe"; both readings of every token a "maybe" feature decides (`isa`, `class`); the features the lexer does not track (P7); the opt-in branching mode (bea2) and the branching lattice (bebf).
- **`internal/chart/load/` (modified).** `@INC` in perl's order from the invocation; "Can't locate" and the loader-gap diagnostic; a module's `import` tagged (hint calls, exports, every sub it defines, `use subs`, flag arguments, `import::into`, transitive imports, `BEGIN` hints); `.tpm` hint tags.
- **`internal/infer/` (rewritten).** Rules on `Node`; types per reading; rule-out by declared facts then type errors; G8 diagnostics; the branching bound; `ProjectIndex` through `load.Load`; `CoreBuiltin`/`CoreOperator` from `CORE.tpm`'s generated tables; `Reanalyze` on the new forest. Its goldens' directory and ratchet are repointed when `lower` goes (R12b), with the known-miss list (new).
- **`internal/lower/` (deleted).**
- **`internal/psc/`, `cmd/psc/` (modified).** `-I` (new flag); `incRoots` without the file's directory or a project `lib`; `check`, `analyze`, `parse` (no `--tree lowered`, C8) and the LSP on the chart and the new `infer`; broken-buffer behaviour until B; skipped-until-B tests.
- **`internal/conformance/` (modified).** Refusal codes and recorded skips re-keyed to the chart's.
- **`internal/chart/cmd/ratchet/` (modified).** `corpusRoots` as each corpus's perl invocation has `@INC` (R11/N19); possible new tdt branch keys (bf19).
- **`test/e2e/psc_check_test.go` (modified).** Off `lower`.
- **Records (new).** Under `internal/chart/testdata/` or `docs/assessments/chart-consumer-api/` (builder's call): A's start measurements; the refusal-code probe; the chalk acceptance run; A's verdict reading.

## Design Rationale

**The critical chain** is the one the design's §5 forces:

> start measurements (stops to perigrin) → `@INC` and `-I` → loader tags → lexer two-way "maybe" → `resolve` settles from tags → byte offsets → `Node` API (SPPF, then CST) → `infer` on `Node` (core rules, then rule-out and G8) → the known-miss list → `psc` batch on the new `infer` → `psc` editor → refusal codes and conformance re-key → delete `lower` and the old `infer` → G7 and G1 close-out run → README and close.

**Why this order.**
- *Measurements first.* Four residuals go to perigrin only after a figure exists (R2/H-R2/J-R3, K-R10 group, J-R14/F14, K-R2). A figure that trips a stop changes what A builds, so nothing that depends on it starts before the ruling.
- *`@INC` before the loader.* "Can't locate" applies only when the loader knows the whole `@INC`; the loader's tags are measured against modules it can find. The 2026-12-14 ruling removes the file's directory and project `lib`, so `-I` must exist before any fixture loses its implicit root, and the fixtures that relied on their own directory get an explicit `-I` in the same issue.
- *Loader tags, then the lexer, then `resolve`.* §5.2a: nothing is injected mid-lex. The lexer marks "maybe" both ways; `resolve` settles each "maybe" from the module's tags over the hint's span. The lexer change alone widens the forest (more readings), which is safe for G1 (`oracle-wrong` counts committed wrong readings) but can lower `oracle-exact` until `resolve` settles them, so the two land close together and the ratchet is read after each.
- *The API before `infer`.* `infer` reads only `Node` (anti-goal: no consumer sees a lattice node). The SPPF view needs byte spans (C6) and a stable identity that survives an edit (C11, for `Reanalyze`).
- *`infer` before `psc`.* `psc` moves when the new `infer` passes the known-miss-governed golden ratchet; `lower` is deleted last, when nothing imports it.
- *Branching (be50, be66, be81, bea2, bebf, bed5) runs beside the chain.* §5.1: branching changes what sits behind the interface, never the interface. be50/be66/be81 change the forest the SPPF views, so they land before the SPPF type is final or within A (§5.4); the fix-up (bed5) waits for the loader's tags, since it decides branch points from them.

**Parallelism.** After the start measurements: `-I` and the loader's `@INC` run beside the branching forest work (be50 → be66 → be81) and the lexer's branching mode (bea2). The API's SPPF and CST types can be built against today's forest while the loader tags land. Refusal-code probing (H1, H-R6) can run as soon as the measurements are in. Deleting `lower` and the close-out are serial at the end.

**Stops that end the milestone early.** Each goes to perigrin, not a workaround:
- A's start shows chart `oracle-exact` will fall below 8,524 (R2/H-R2/J-R3): refinement cannot re-base an exit row (I1's precedent).
- A's start shows a missing module or export gap refuses inputs perl compiles (K-R10 group), or that untaggable imports taken as absent change readings at oracle sites (J-R14/F14), at a size perigrin has not seen.
- A loader gap A cannot close that costs an oracle site (§5.2a, "Detect more").
- G7 over 100 ms after the tags (F23).
- A ratchet key added (the tdt branch keys) is put to perigrin once, as `main.go`'s convention requires, and his answer cited in the `keys` comment.

**The resolution command** is red today: `internal/lower` exists (checked on 2026-12-14 at `4413be47`; the clause fails first). It goes green only when `lower` is gone, `infer`/`psc`/e2e read neither `lower` nor RD's parser, `psc check` has `-I`, the committed baseline holds `oracle-wrong 0` and `oracle-exact-chart` at least 8,524, `make test` passes with the corpus, and G7 holds. It is not the G1 bar run: the close-out issue runs `make chart-ratchet` and the chalk measurement.

## Dispositions

For the decomposer and the orchestrator. "Issue" names a rough group; the decomposer sizes and splits.

### Required work from perigrin's 2026-12-14 ruling ("It should follow Perl")

- **A `-I` flag for `psc`** (`check`, `analyze`, `parse`, and the LSP's equivalent configuration), repeatable, in perl's order: in-file `use lib` / `BEGIN { unshift @INC }` (most recent first), then `-I` in the order given, then `PERL5LIB`, then the resolved perl's default. `incRoots` stops adding the file's directory; `NewProjectIndex(dir)`'s implicit `dir/lib` goes (the index takes the invocation's `@INC`). With no perl resolved, a module not found is a loader gap, not "Can't locate". Natively detected pragmas (`strict`, `warnings`, `feature`) count as located without a perl (I-R11). Issue: **`@INC` and `-I`** (model:opus).
- **Fixtures that relied on their own directory get an explicit `-I` in their test harness; no perl-recorded golden is edited.** Found so far:
  - `internal/infer/testdata/lowered/calls/imported_block.pl` (uses `My::Block` beside it: `calls/My/Block.pm`); its readers are the infer golden ratchet, `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `imported_block.pl` pin in `internal/psc/check_command_test.go`; each passes `-I internal/infer/testdata/lowered/calls`.
  - `internal/psc/testdata/analyze/main.pl` (with `lib/My/Child.pm`; `TestAnalyzeCommandMatchesGolden`): the harness passes `-I` for its `lib`. `analyze.golden` records what `psc` reports, so if it changes (e.g. `Foo::Bar` now "Can't locate"), it changes with the reason in the same commit.
  - `internal/infer` tests that build a temp project and rely on `NewProjectIndex(dir)` searching `dir/lib`: `TestLoweredUseAnalysesTheModule`, `TestLoweredCallsResolveThroughTheIndex` (`lowered_test.go`), the `NewProjectIndex(dir)` tests in `infer_test.go` and `project_test.go` (`TestProjectIndexParsesLikeCheck` relies on the file's own directory as well). Each passes the `lib` explicitly.
  - Every other test that parses a file and resolves a `use` against the file's directory: the issue greps for them (`NewProjectIndex(`, `ParseFileFrom`, `ParseSourceFrom`, `incRoots(` in tests, the e2e harness) and lists each in its body. `test/e2e/testdata/check/undecided_declared.pl`'s `My::Lib` is located by its `.tpm`, not by directory, and needs no `-I`.
- **G1's chalk measurement runs from chalk's root, `/home/user/perigrin/chalk`, with `-Ilib`** (relative `use lib` resolves against the invocation's cwd, H-R15/J-R19). Every measurement of chalk in A (start and close) uses that invocation, and `script/` files likewise.

### Pending chart-m1a-branching issues

Do not edit them from here; the orchestrator applies these. "Absorb" means move to `chart-consumer-api-a` and re-scope the body as noted; "supersede" means cancel with the reason recorded.

| Issue | Title (short) | Disposition |
|---|---|---|
| `01a24d84-be50` | forest.Build and Narrow on a branching lattice | **Absorb.** §5.4: it changes the forest §5.1's SPPF views, so it lands before or within A. Re-scope: drop RD-scope wording; prerequisite (census) is done. |
| `01a24d84-be66` | resolve, ChartRefusal, readings count, SubjectFacts on a branching lattice | **Absorb**, as be50. Re-scope: positions by byte (aligns with C6's byte offsets). |
| `01a24d84-be81` | every linear-only reader pinned | **Absorb**, as be50. Add the new API package's SPPF view to the list of readers. |
| `01a24d84-bea2` | lexer's opt-in branching mode, off for RD | **Absorb**, re-scoped. §5.2a resolves package exports "by M1a's branching and fix-up", which the design says stands. Keep "off for RD" (RD runs until C). Its prerequisites are done (`01a24d84-aacf` ruled the `internal/lexer` paths in). |
| `01a24d84-bebf` | branching lattice behind a chart option | **Absorb**, as bea2. |
| `01a24d84-bed5` | the fix-up: decide each branch point by declaration and features in compile order | **Absorb**, re-scoped: it reads the loader's tags (exports, every defined sub, hints) and, where the loader could not detect a fact, takes it as absent with the diagnostic at the `use` (design §5.2, "Build it as if Unread brings nothing"), never "cannot be known". Its chart-m1a-declarations prerequisites are done. R3 (name `bed5` as standing) is answered by this. |
| `01a24d84-bef8` | keep both branches and mark an undecidable site | **Supersede.** Reason: the design's header supersedes M1a's keep-both-and-mark (its §4.2 and `bef8`); a site whose declaration cannot be known is taken as absent (§5.2), perigrin: "We can't 'keep both' since one reading is nonexistent". |
| `01a24d84-bf19` | branching checks (`tdt-branch-*`, lexer-rooted not growing) | **Absorb**, re-scoped: drop `tdt-branch-marked` (no marks); keep `tdt-branch-miss` and `tdt-branch-absent` gated at 0 and `tdt-branch-points` reported; the "Rule them in" stop to perigrin stays. |
| `01a24d84-bf39` | final bar run on the branching stream, re-baseline | **Supersede** by A's G1 close-out run. Reason: its floor is the RD-scope bar (`oracle-bar-lost`, `chart-rdscope`) and its marked-site lists, both retired by this design; A's floor is chart `oracle-exact` 8,524 and `oracle-wrong` 0 (G1). |
| `01a24d84-bf59` | re-time G7 after branching | **Supersede** by A's G7 issue, which times after branching and the loader's tags (F23). Same module, command and bound. |
| `01a24d84-bf77` | verdict reading against `100d59c8` and the declarations floor | **Supersede** by A's verdict reading. Reason: it reads against the RD-scope floor and hands marked sites to M2 (A4); neither survives. |
| `01a24d84-bf9a` | README branching sections; name what M1a supersedes | **Absorb into A's README close-out**, re-scoped: describe the lattice, branching and fix-up as built, with no "keep both and mark"; what M1a's decision lost is recorded under `docs/assessments/`, not the README. |
| `01a24d84-bfb8` | close chart-m1a-branching and M1a, hand marked sites to M2 | **Supersede.** Reason: M2 no longer exists and there are no marked sites. The orchestrator closes chart-m1a-branching once its issues are moved or cancelled (only the census remains in it, done), recording in its Records that its work moved to `chart-consumer-api-a` under this design. |

### Open chart-perly-w4-followups issues (design §5.4, residual A5)

None stands by default; each that stands has its reason.

| Issue | Disposition |
|---|---|
| `01a2612a-1aa9` (`use subs` in the loader) | **Absorb** into the loader-tags issue: `use subs` is an import whose facts perl detects; A5 names the overlap. |
| `01a2678e-dd0e` (library operator ends at its lexical scope and at `no`) | **Absorb** into the `resolve` hint-scope issue: a library operator is a `%^H` hint, lexical from the `use` to the end of its enclosing block (§5.2a); with N7 (`TestResolveLexicalImportEndLimit` pins the opposite). perigrin's K12 rulings ("`no` is a positional off", "} isn't the only scope end") bind. |
| `01a21f97-c37e`, `-c4cc`, `-c61c`, `-c763`, `-c8b9`, `-ca0b`, `-cb54`, `01a21f98-a8bf` | **Stand** in chart-perly-w4-followups. Reason: recognizer and forest-equality internals; none measures against RD's scope or hands work to M2 or M6. (`c763`'s V1 is the chart's own reference pipeline, not RD.) `ca0b` touches `forest/equality.go` exports: it must not move anything the API package uses. |
| `01a25e59-de05`, `01a25e59-df28`, `01a25e81-b865` (lexer `xterm`/`niladic` gaps) | **Stand.** Reason: lexer defects perigrin ruled "File as lexer issues"; they do not depend on A. The hand-kept tables themselves are C's (A12). If A's G1 run is cost by one, that issue moves into A. |

### Residuals in the minute

**To perigrin, after a measurement at A's start.** One issue, **A's start measurements** (model:opus), takes every "To A's start" item and the measurements these need, and stops for perigrin's ruling before dependent issues start when a stop condition holds:

| Ids | Disposition |
|---|---|
| R2 / H-R2 / J-R3 | Start measurement: chart `oracle-exact` with two-way "maybe" and the loader's tags as prototyped. **Stop to perigrin** if it falls below 8,524; the floor is not re-based by refinement. |
| K-R10 / G10-R2 / J-R17 / F26 / L-R7 | Start measurement: count the `internal/psc/testdata`, mdtest, `test/e2e/testdata`, chalk (from its root, `-Ilib`) and T1 inputs that "Can't locate" or an export gap would refuse whole until B. **Stop to perigrin** if any input perl compiles under that invocation would be refused. |
| R-P21 / L-R3 | Loader-tags issues: `BEGIN { require; import }`, `no Module`, `require`, `do FILE`, globs assigned in `BEGIN`, each handled as perl does where statically detectable; otherwise a loader gap with its diagnostic. **Stop to perigrin** only if one costs an oracle site that A cannot close ("Detect more"). |
| R-P29 / G11-R2 / L-R9 / R11-b / J-R20 / K-R12 | **Answered** by perigrin's 2026-12-14 ruling, "It should follow Perl": no file directory, no project `lib`; "project" needs no definition. An `@INC` code hook is a loader gap. Becomes the `@INC` and `-I` issue. |

**To A's start** (all in the start-measurements issue):

| Ids | Measurement |
|---|---|
| I-R7 / H-R10 / N14 / F20 | Re-measure §5.2's 2,275 multi-reading sites after `resolve` settles from tags; report, no gate. |
| H-R15 / J-R19 | Count `use lib` arguments the loader cannot compute in chalk (from its root, `-Ilib`) and T1. |
| J-R14 / H-R14 (and F14) | Count chalk and T1 sites that change reading because untaggable imports are taken as absent. **Stop to perigrin** if any is an oracle site or the count is large enough to change his ruling (F14 was sent to him after measurement). |
| F23 | Estimate tagging every sub of every loaded module against G7's 100 ms; **stop to perigrin** if projected over. |
| C7 | Size A's rewrite (about 9.5k lines; 137 type-switch cases) to inform the decomposer; no gate. |
| K-R2 (from "To A's refinement") | Measure `chart-accepted-perl-refused` under two-way "maybe"; report; the ratchet key is lower-better, so a rise goes to perigrin with the cause. |

**To A's refinement**, by the issue that takes each:

| Ids | Disposition |
|---|---|
| A5 | Done above (chart-perly-w4-followups table). |
| A13 | **Not taken.** G5's re-judging of RD's recorded skips was dropped by the design; the conformance re-key carries each skip to the chart's code or drops it where the chart now accepts and perl agrees. |
| C5 / J-R4 | `infer` on `Node` issue (ProjectIndex): declared facts reach `infer` from the loader; `ProjectIndex` loads modules through `load.Load` and needs a per-module analysis it can index, larger than a declarations swap. |
| C6 | Byte-offsets issue (before the API). |
| C8 | `psc` batch issue: `TestPSCCheckLibBaseline` changes with the reason where a `use` gains §5.2a's diagnostic (G5); `psc parse --tree lowered` is removed or replaced by a CST dump. |
| C9 | Loader-tags issue: tagging a module that has its own `import` is new work. |
| C10 / H-R3 / J-R2, N16 / J-R13 | `resolve` issue: settle `subname ::= BAREWORD \| PRIVATEREF` and sub-ness of qualified names; "survivors agree" (G8 issue) covers symbol-table effects. |
| C11 | API issue: identity survives an edit, for `Reanalyze`. |
| C12 / H-R5 | `psc` editor issue: skip, with "error recovery, milestone B", the incremental and didChange tests, `TestCheckCommandOnBrokenFile`, `TestTypeDiagnosticsGatedOnParseErrors`, and each repair test that needs recovery; list them. |
| P5, I-R10, R-P24 | Loader-tags issue(s): hints via transitive `import`, module bodies (first load only, also under `use M ()`), `BEGIN { X->import }`, `builtin::export_lexically`, hints set inside `BEGIN` (size it), every sub defined transitively including literal glob assignments, applied from the `use` onward. |
| P6 | Loader-tags issue: a small evaluator for `experimental.pm` and `use if` conditions perl can decide statically; anything else is a loader gap. |
| P7, N10, N11, R6 group (done in design) | Lexer two-way "maybe" issue: track `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator`, `utf8`; represent "maybe off"; audit every `FeaturesAt` reader (`hashScopes`); `class` "both readings" as a maybe-stash or unconditional add. `++1` is an lvalue check (refusal-code issue). |
| R1 / N2 / F6 / F12 / R5 / R7 / K-R3 / R9 / H-R11 / F20 / J-R8 / N8 | **Not taken** as edits: the accepted design is frozen and not edited for wording. Where one bears on behaviour the issue carries it: J-R8, warnings live in `${^WARNING_BITS}` (loader-tags issue); N8, G1 is measured as `oracle-wrong` 0, nothing more (close-out). |
| R3 | Answered by bed5's disposition (absorbed). |
| R4 | **Not taken** as an edit; the API issue builds the CST to outlive its forest (the editor keeps one between keystrokes) and does not build incremental reparse (after C, only if G3 fails). |
| R-P15 | `resolve` issue: "before the site" counts files compiled earlier into the same package. |
| F3 | **Not taken** in A: G3 is B's row; A times `infer` and reports it (G3's "timed and reported"). |
| N7 | `resolve` hint-scope issue (with dd0e). |
| N9 | Context above: the loader differential is kept current and is not a new RD comparison. |
| F10 / P17 / J-R7 / K-R1 | G8 / rule-out issue: strict-subs under "maybe strict" and after an unreadable import follow perl (the import is taken as absent, so strict is what is detected); strict vars and strict refs are perl's compile errors, reported, not used to rule out. |
| F11 / G6 | G1a issue: define grading where survivors agree (exact if perl's reading is among them) and at G8 nodes (counted in their own figure, not as a miss). |
| F13 | `psc` editor issue: the cursor inside an unsettled G8 node reports the join type. |
| H-R1 | `psc` editor issue: the damage step over a forest takes the union of assigned names and call names over readings. |
| H-R4 / P-H-R4 | Loader-tags issue: a hint call in only some readings of the module is tagged "maybe", on or off. |
| H-R6 | Refusal-code issue: probe every code, `missing_operand` and `ambiguous_sigil` included. |
| H-R7 | Refusal-code issue: every input RD refused where perl refuses still gets a diagnostic after A (criterion). |
| I-R1 / J-R1 | G8 / rule-out issue: constants and `()`-prototype calls (builtin `true`/`false`) keep their BAREWORD/FUNC0SUB readings without a false strict-subs error. |
| I-R2 | Rule-out issue: declared facts apply before type errors. |
| I-R3 | G8 issue: measure the indirect-object extras (138 chalk sites) as G8 noise after P7's `indirect` tracking; report. |
| I-R4 | API issue: the SPPF's no-allocation and flat-children claims are tested (allocation benchmark, no rule-position node visible). |
| J-R5 | `infer` issue: typed signatures come from the `.tpm` reader. |
| J-R6 | Rule-out issue: only Error-severity diagnostics rule a reading out; an option-gated Warning never changes the CST. |
| R8 | Known-miss issue: a lowered fixture that gains a G8 diagnostic is a known miss with its reason, unless perl's reading is among agreeing survivors. |
| R12a / H-R8 / I-R5 / J-R9 / G7-R1 | Known-miss issue: home, format, two-way check, never-matched fixtures kept apart from misses. |
| R12b / H-R9 / I-R6 / G7-R2 | Known-miss issue / `lower` deletion: repoint the golden directory and test; settle the count (227 fixtures and 227 `matching.txt` lines on `4413be47`; reconcile with the 229 cited). |
| P19 / F15 / J-R10 / F16 | Known-miss issue: each entry records the node, the rule that picked, the reading kept and perl's. |
| J-R11 | Known-miss issue: the ratchet's comment no longer says `matching.txt` only grows. |
| F18 | Known-miss issue: `TestInferencePrecision`'s perl floor gets the known-miss route. |
| R11 / N19 | `@INC` issue (or a ratchet issue after it): name the perl and modules environment; `corpusRoots` becomes each corpus's invocation `@INC` as perl recorded the oracle facts. |
| J-R16 | `psc` batch issue: severity of the loader-gap diagnostic, measured on the privlib sample (about 119 of 300). |
| L-R10 | G1a issue: a module a `.tpm` locates is a ruled exception, never graded as a miss. |
| R11-a / R11-c | `@INC` and `-I` issue. R11-c's "project `lib` before `PERL5LIB`" is moot under "It should follow Perl": `-I` precedes `PERL5LIB`. |
| I-R11 | `@INC` issue (above). |
| L-R11 | Loader-tags issue: `no lib`, `shift @INC`, `push @INC` follow perl where computable, else a loader gap. |

**To C's decision:** A12 and M6's obligations (the lexer's hand-kept tables, `parse-calls-m6.txt`). Not taken in A.

**Closed, answered or moot** in the minute: nothing to do.

### Model guidance

Every issue carries one label.
- **model:opus**: anything that decides semantics or touches more than one package: the start measurements and their stops; `@INC` and `-I`; every loader-tags issue; the lexer two-way "maybe"; `resolve`; the API (SPPF and CST); every `infer` issue; G1a and the known-miss list; `psc` batch and editor; refusal codes and the conformance re-key; deleting `lower`; the absorbed branching issues (they already carry it).
- **model:sonnet**: contained, fully specified work: the fixture `-I` harness changes if split from the flag; G7 timing; README close-out sections; the verdict-reading write-up once its runs are specified; mechanical golden repoints.

## Records

- [x] **Chain-review satisfied** on 2026-12-14 by the orchestrator, through crochet:chain-review, at round 3. It ran in place and was not backfilled.
  - Participants: alignment and pushback, both on opus ("let's lower our fable usage"), resumed each round.
  - Round 1: alignment modify (AL1–AL4 blocking), pushback modify (PB1–PB3 blocking). Answered by eab2 blocking eadc; a report-only infer timing step on ec5a; new stop issues 01a272ea-9fec (F23) and 01a272ea-a242 (K-R2); bea2 no longer names M5; ecde's heading match fixed; the 223 guard keyed on a milestone heading plus perigrin's quote; ec5a's skip list in a committed file.
  - Round 2: pushback pass; alignment raised AL9 (ea8d's ruling guard needed rulings recorded by issues ea8d blocks, a loop). Answered by moving the per-stop ruling check to ecde, with the parenpos_test.go ruling.
  - Round 3: both pass, no blocking finding held or raised: fixed point.
  - Mechanical check: `git zhi verify chart-consumer-api-a --dry-run` lists 427 commands from 44 issues, all passing `sh -n`; the 6 prose milestone criteria are each owned by an issue that replaces and checks them. The criteria heading was renamed to `## Acceptance Criteria` so the extractor reads it.
  - Residuals: AL6 (chart-m1a-branching left open; its Records say its work moved), AL7, AL8, AL12, PB4–PB15 as in the reports, R2-2 (critical chain 17), R3-1 (eca6 does not itself check its parenpos ruling; ecde does).
  - Reports and minute: `docs/assessments/chart-consumer-api/chain-review/`.

## The assessment (minute `docs/assessments/chart-consumer-api.md`, copied in full)


### Assessment: The chart's consumer API, and the route to retiring RD

**Recommendation: accept**, at revision `d261df6d`. This is the fixed point of round 12: all ten participants (A, C, P, F, G, H, I, J, K, L) accept, and none holds a blocking finding. The decision is accepted.

- **Subject:** `docs/plans/2026-12-13-chart-consumer-api-design.md`, branch `docs/chart-consumer-api`, perigrin/pvm#772
- **Ledger:** `chart-consumer-api/ledger.md`, rounds 1 to 12
- **Brief, evidence and every participant's report, by round:** `chart-consumer-api/` (`brief.md`, `evidence-multi-reading-sites.md`, `r<round>-<participant>.md`)
- **Rulings:** `docs/assessments/chart-precedence-v2/rulings.md`, 2026-12-13 entries from "The chart's consumer API" onward (on branch `docs/rulings-assess-r7`)

How the fixed point was reached on `d261df6d`: in round 11, A, F, G, H, I, J and K accepted, each having read `git diff e3dd4f0a 7034dc0d`; C accepted having read to `d261df6d`. `d261df6d` answered P27 / L3 (the `@INC` order; P27 was only the order) and the residual R-P28 / F27 / G11-R1 / K-R11 / L-R8 (the indirect qualifier). P and L read it in round 12, released P27 and L3 and accepted. At minute confirmation, A, C, F, G, H, I, J and K each read `d261df6d` and confirmed that their accept stands there.

### Participants

| Participant | Role | Rounds | Final recommendation |
|---|---|---|---|
| A | architecture | 1–11 | accept (round 11; stands on `d261df6d`) |
| C | codebase | 1–11 | accept (round 11, read to `d261df6d`) |
| P | perl semantics | 1–12 | accept (round 12) |
| F | fresh | 2–11 | accept (round 11; stands on `d261df6d`) |
| G | fresh | 3–11 | accept (round 11; stands on `d261df6d`) |
| H | fresh | 4–11 | accept (round 11; stands on `d261df6d`) |
| I | fresh | 5–11 | accept (round 11; stands on `d261df6d`) |
| J | fresh | 6–11 | accept (round 11; stands on `d261df6d`) |
| K | fresh | 7–11 | accept (round 11; stands on `d261df6d`) |
| L | fresh | 8–12 | accept (round 12) |

Only P and L sat round 12. The other eight end at round 11; each read `d261df6d` when confirming this minute and confirmed that their accept stands there.

**Model.** Every participant ran on `opus`, not `fable`, which the skill names for assessment participants. perigrin said "let's lower our fable usage" (as reported by the orchestrator; the ledger records it as asking to "lower our fable usage"). This is not in `rulings.md`.

**Authorship.** The orchestrating session wrote the design and every repair, and did not sit. This minute was drafted by a separate agent, which judged nothing.

### The bound

The bound of 8 rounds was reached at round 8 without a fixed point (K accepted; nine recommended modify). perigrin authorised a confirmation round past the bound with "Yes" before round 9, and a second with "Yes" before round 10 (ledger; these answers are not in `rulings.md`). Rounds 11 and 12 continued the same confirmation under that authorisation; that they fall under it is the orchestrator's reading, and the ledger records the fixed point as reached "with perigrin's authorisation for each extra round".

### Rounds

| Round | Read | Recommendations | Blocking raised or promoted | Answered by | Commit(s) |
|---|---|---|---|---|---|
| 1 | `c1bdd2d9` | 3 × modify | A1/C2/P1 export scoping; A2 M1a option A returns; A3 supersedes list; A4 "the rest stand"; A6/C3 G1 floor below chart; A7/P2 anti-goal vs §5.2; A8/P3 nothing grades `infer`'s pick; C1 editor path; C4 false claims; P4 compile order | Repairs | `4e6aca8f` |
| 2 | `4e6aca8f` | 4 × modify | A2 narrowed (lexer mid-lex); A14/A10 anti-goal; P9 promoted (ties); A15/P12 gate vs "Type errors too"; F1 grading `infer`'s pick sat under C, with no milestone delivering it (G1a was created as the answer); P8/F2 "small residue"; P11 lexical exports; P13 unreadable module; N1 | Repairs; perigrin: "Keep, report the misses", strict barewords, CST | `43449354` |
| 3 | `43449354` | 5 × modify | A2/N5/P16/G2 §9 lexer bullet; A17/F7/N4/P11 `use v5.39`; F5 promoted (rule per reading); G1 CST reading count | One sentence each | `42329567` |
| 4 | `42329567` | 4 accept, 2 modify | R6/F8/N6/G4/P18 promoted (two-way "maybe", `isa`/`class`); H1 refusal codes perl refuses | Repairs; H1's last clause is the orchestrator's call | `0b36e0d1`, `e6e5db29` |
| 5 | `e6e5db29` | 6 accept, 1 modify | I1 (promotes G5): G5 forbids accepted golden changes | G5 widened | `3b5ec2f2` |
| 6 | `3b5ec2f2` | 7 accept, 1 modify | N12: G5 would rewrite perl-recorded goldens | Known-miss route | `52a18bb4` |
| 7 | `52a18bb4` | 7 accept, 2 modify | J9 tests read goldens unfiltered; K1 per node or per fact | Known-miss list governs all readers; perigrin: "Neither seems correct" … | `ca1d59e8`, `779af97f` |
| 8 (bound) | `779af97f` (L: `c0089005`) | 1 accept, 9 modify | A18/G8-1/I2/H2/J10/F17/N13/P20 K1 not carried through; L1 sub-ness of qualified names | Repairs, then perigrin: "Build it as if Unread brings nothing"; loader tags every sub | `08042ed3`, `c0089005`, `d92f7d76`, `8eaac0ee`, `ac3e083b` |
| 9 | diff `779af97f..ac3e083b` | 5 accept, 5 modify | A19/H3/P23 "absent" vs G1; L2 absent export refuses `croak`; J11 G5 vs new `use` diagnostic | perigrin: "Detect more"; "What does Perl do?" | `f739ed3f`, `e3dd4f0a` |
| 10 | diff `ac3e083b..e3dd4f0a` | 5 accept, 5 modify | F24/H4/I3/J12 "perl's own `@INC`"; P25 undeclared word | perigrin: ".tpm locates", "Invocation's @INC" | `7034dc0d` |
| 11 | diff `e3dd4f0a..7034dc0d` (C to `d261df6d`) | 8 accept, 2 modify | P27/L3 `@INC` order | Orchestrator's fix, perl's order | `d261df6d` |
| 12 | `d261df6d` (P and L) | **P, L accept; all ten accept** | none | none | none |

### Rulings made during the assessment

Quoted verbatim from `rulings.md`. Rulings made in the design session before assessment (from "The chart's consumer API" to "Features an imported module turns on") are quoted in the design and not repeated here.

| Round | Ruling (perigrin's words) | What it answered |
|---|---|---|
| 2 | "Keep, report the misses" | A15/P12: "Type errors too" at its measured size (2,275 sites in 163 of 224 chalk files). Gave G1a: `infer`'s wrong picks reported, not gated. |
| 2 | "No, report it (Recommended)" | P10: whether a strict-subs "Bareword not allowed" error rules a reading out. |
| 2 | "Yes, it's our best reading" | A9, N3: whether a CST built from `infer`'s choices satisfies the 2026-11-28 ruling. |
| 7 | "Neither seems correct", then "We just discussed how we aren't guessing we need to parse the use line and detect the facts it brings" | K1: whether `infer` chooses per node or per unknown fact. |
| 8 | "We aren't guessing we are building the SPPF based on our best understanding of the code"; "Build it as if Unread brings nothing"; "We can't "keep both" since one reading is nonexistent" | A18 group: how sites resting on an undetected fact are built; a module the loader cannot read. |
| 9 | "Detect more" | A19/H3/P23: building as if absent drops perl's reading against G1's `oracle-wrong` 0. |
| 9 | "What does Perl do? My guess it assumes it's got the default prototype", then "That's the answer to all of these questions … "what does Perl do?"" | L2: whether an undetected export is a sub of unknown prototype or absent. |
| 10 | "Yes, .tpm locates (Recommended)" | F24/H4/I3/J12: whether a `.tpm` locates a module whose `.pm` cannot be found. |
| 10 | "Invocation's @INC (Recommended)" | F24/H4/I3/J12: which `@INC` the loader searches. |

Also perigrin's, not in `rulings.md`: "Yes" twice, authorising rounds 9 and 10 past the bound (ledger); and the model instruction above.

### The orchestrator's own calls

None of these is perigrin's; each is labelled as the orchestrator's in the design or ledger.

- **Strict-subs errors are reported, not used to rule out.** In H1's answer (`e6e5db29`), where every reading is contradicted by a declared prototype the error is reported "as strict subs is". That wording was the orchestrator's, following "No, report it (Recommended)"; H held in round 5 that it applies existing rulings and needs no new one.
- **"Build it as if Unread brings nothing" extended** to the loader's other undetectable cases: an `import` it cannot tag, a run-time argument, a string `eval`, a call through a variable, a source filter (`8eaac0ee`).
- **`@INC` in perl's order** when applying "Invocation's @INC" (`d261df6d`): in-file additions first, most recent first, then `psc`'s roots, then perl's default. The ruling as offered listed `psc`'s roots first.
- Also recorded in the ledger as the orchestrator's: the wording that an undetectable fact is a diagnostic at the `use` (round 7), and the calls in the design's §8.

### Residuals

None is blocking. The decision is not edited for them. Full text is in the ledger and the raiser's report.

**To perigrin** (each after a measurement at A's start, or only if a condition holds):

| Ids | Residual | Goes to |
|---|---|---|
| R2 / H-R2 / J-R3 | `oracle-exact` may fall below the 8,524 floor at marked sites and where two-way "maybe" widens; refinement cannot re-base an exit row. | Measure at A's start; perigrin if it falls |
| K-R10 / G10-R2 / J-R17 / F26 / L-R7 | A missing module or export gap refuses the whole file until B; count the affected psc testdata, mdtest, chalk and T1 inputs. | A's start; perigrin if large |
| R-P21 / L-R3 | Facts from `BEGIN { require; import }`, `no Module`, `require` and `do FILE`; L-R3 adds globs assigned in `BEGIN`. | A's refinement, or perigrin |
| R-P29 / G11-R2 / L-R9 / R11-b / J-R20 / K-R12 (second half) | The file's directory and project `lib` are `psc`'s roots, not perl's (K-R12: the file's directory is `psc`'s addition); define "project"; an `@INC` hook is a loader gap. | A's refinement; perigrin if he meant otherwise |

**To A's start** (measurements):

| Ids | Residual |
|---|---|
| I-R7 / H-R10 / N14 / F20 | §5.2's 2,275-site cost of "type errors too" is overstated; re-measure. |
| H-R15 / J-R19 | Count `use lib` arguments the loader cannot compute in chalk and T1; measure chalk from its root. |
| J-R14 / H-R14 | F14's cost under the absent frame; count chalk and T1 sites that change reading because untaggable imports are taken as absent. |
| F23 | Tagging every sub of every loaded module adds to G7's 100 ms start-up budget. |
| C7 | A is a rewrite of about 9.5k lines; `infer` has 137 type-switch cases on `lower`'s types (A's sizing). |

**To A's refinement:**

| Ids | Residual |
|---|---|
| A5 | Dispose of the 12 chart-perly-w4-followups issues; `01a2612a` overlaps §5.2a. |
| A13 | G5's re-judging of RD's recorded skips is dropped. |
| C5 / J-R4 | Declared facts must reach `infer` from the loader (`nil` index in production); `ProjectIndex`'s replacement is larger than stated. |
| C6 | `forest.Parse` returns no byte offsets. |
| C8 | `TestPSCCheckLibBaseline` and `psc parse --tree lowered` after `lower` is deleted. |
| C9 | Tagging a module with its own `import` is new loader work. |
| C10 / H-R3 / J-R2 | `subname ::= BAREWORD \| PRIVATEREF` should settle in `resolve`; "survivors agree" should cover symbol-table effects. |
| C11 | Identity must survive an edit for `Reanalyze`. |
| C12 / H-R5 | Tests skipped between A and B: incremental, didChange, `TestCheckCommandOnBrokenFile`, `TestTypeDiagnosticsGatedOnParseErrors`. |
| P5 | Hints via transitive `import`, module bodies, `BEGIN { X->import }`, `export_lexically`. |
| P6 | A small evaluator for `experimental.pm` and `use if`. |
| P7 | Lexer does not track `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator`, `utf8`. |
| R1 / N2 / F6 / F12 / R5 / R7 / K-R3 / R9 / H-R11 / F20 / J-R8 / N8 | Wording: stale caching clause; header PR pointers and #773; RD-era §8 wording; §8's reason for two types; "barely reduce"; §1/§3 on what `infer` decides; `${^WARNING_BITS}`; G1's gloss. |
| R3 | Name `bed5` as standing. |
| R4 | §5.1's "incremental reparse reuses a CST" is stale. |
| R-P15 | "Before the site" should count files compiled earlier into the same package. |
| F3 | G3 gated at B, incremental reparse after C. |
| N7 | Ending a lexical export at its block; `TestResolveLexicalImportEndLimit` pins the opposite. |
| N9 | The loader differential is not a new RD comparison. |
| F10 / P17 / J-R7 / K-R1 | Strict-subs report after an unreadable import may be false; "maybe strict"; strict vars and refs. |
| F11 / G6 | G1a grading where survivors agree and at G8 nodes. |
| F13 | Cursor inside an unsettled G8 node. |
| H-R1 | Damage step over a forest takes the union over readings. |
| H-R4 / P-H-R4 | A hint call in only some readings is "maybe", on or off. |
| H-R6 | Probe `missing_operand`, `ambiguous_sigil`. |
| H-R7 | Every input RD refused where perl refuses still gets a diagnostic after A. |
| N10 | Representation of "maybe off"; audit `FeaturesAt` readers (`hashScopes`). |
| N11 | `class` "both readings" is a stash note; `++1` is an lvalue check. |
| I-R1 / J-R1 | Constants and `()`-prototype calls keep BAREWORD; no false strict-subs error. |
| I-R2 | Apply declared facts before type errors. |
| I-R3 | Indirect-object extras (138 chalk sites) as G8 noise. |
| I-R4 | SPPF no-allocation and flat-children claims. |
| J-R5 | Typed signatures come from the `.tpm` reader. |
| J-R6 | Only Error-severity diagnostics rule a reading out. |
| K-R2 | Two-way "maybe" raises chart-accepted-perl-refused; measure at A's start. |
| R8 | A lowered fixture that gains a G8 diagnostic. |
| R12a / H-R8 / I-R5 / J-R9 / G7-R1 | Home, format and two-way check for the known-miss list. |
| R12b / H-R9 / I-R6 / G7-R2 | Repoint the golden directory and test when `lower` goes; settle 227 vs 229. |
| P19 / F15 / J-R10 / F16 | Known-miss entries record the node, the rule, the reading kept and perl's. |
| J-R11 | The ratchet comment says `matching.txt` only grows. |
| N16 / J-R13 | Settling sub-ness in `resolve` is new work row A should name. |
| F18 | `TestInferencePrecision`'s perl floor has no known-miss route. |
| R11 / N19 | Name the perl and modules environment; wire each corpus's `@INC` into the ratchet (`corpusRoots`). |
| J-R16 | Severity and noise of the loader-gap diagnostic (about 119 of 300 privlib files in J's sample). |
| R-P24 | Record every sub a module defines transitively, literal glob assignments included, applied from the `use` onward. |
| I-R10 | Hints set inside a `BEGIN` block are new loader work; size it. |
| L-R10 | ".tpm locates" is a ruled exception to "what does perl do?"; not a miss. |
| R11-a / R11-c | `psc` has no `-I` flag or project-lib root today; project `lib` before `PERL5LIB`. |
| I-R11 | With no perl, `strict` and `warnings` have no `.tpm`. |
| L-R11 | `no lib`, `shift @INC`, `push @INC`. |

**To C's decision:** A12, M6's obligations (the lexer's hand-kept tables, `parse-calls-m6.txt`).

**Closed, answered or moot:**

- A9, N3, P10: perigrin's round-2 rulings.
- A10, A11, R2 (first), R-P14, F4, F9, G3, G5, G5-oracle, C13, J-R18: answered by repairs or measurement.
- R10 (A, released round 11): the undeclared-name wording.
- F21: "Detect more" (G1 holds). G9-R1, J-R15, K-R8, L-R5, N17: answered with A19 / H3 / P23 by "Detect more" and the stop to perigrin.
- I-R9, L-R6: answered by, or overtaken by, "What does Perl do?". N18: the list-operator default in L2's answer.
- F22 (`BEGIN` maybes) and L-R2 (G5 clause): answered at `e3dd4f0a`.
- F25 (undeclared word): answered at `7034dc0d`.
- G10-R1, K-R9, R-P26: which `@INC`, answered at `7034dc0d`; the order at `d261df6d`. K-R12's order half: `d261df6d`. R-P28 / F27 / G11-R1 / K-R11 / L-R8: the indirect qualifier at `d261df6d`.
- F14: moot after `ac3e083b`; the reframed cost is J-R14's alone.
- K-R4..K-R7, G8-R1, G8-R2, I-R8, H-R12, H-R13, J-R12, F19, N15, R-P22, L-R1: moot after `8eaac0ee` ("Build it as if Unread brings nothing").
- R-P21's "subs defined into other packages": released in round 9 via L1.
- L-R4: noted.

### Outcome

**Accepted**, at the fixed point of round 12, revision `d261df6d`, past the bound of 8 with perigrin's authorisation. Refinement records the acceptance and carries the residuals above.

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026; the records added after it are lost.

<!-- zhi:issue 01a27252-ea8d-760e-8946-74d9521038f5 -->
## Take A's start measurements, and stop for perigrin where a figure trips a stop

```yaml
title: Take A's start measurements, and stop for perigrin where a figure trips a stop
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a24d84-be50-796f-8c9b-4631b2b4f810
- 01a24d84-bea2-7fce-bb8b-c80569bccba0
- 01a2678e-dd0e-71d3-9bdf-7337a2d3838e
- 01a27252-eaa1-7aa7-9679-805c8eb1b584
- 01a27252-eab2-7205-9c46-c1f7a6a1fc65
- 01a27252-eadc-752b-a333-c78861ad67ac
- 01a27252-eb5c-704d-a0cf-698213bae990
- 01a27252-eb85-7216-a01a-999b4487c143
- 01a27252-ec6d-78e2-9e02-901c88ddf693
- 01a272ea-9fec-7280-9175-f3ba63f6c863
- 01a272ea-a242-761b-a1e1-41d63f678849
created: 2026-12-14T02:12:46.349408275Z
updated: 2026-12-25T01:23:00.349047077Z
```

## Context

- paths: `docs/assessments/chart-consumer-api/a-start.md` (new; the record), `internal/chart/cmd/ratchet/` (oracle mode, read only), `internal/chart/load/`, `internal/chart/lex/lex.go` (`featuresAfter`, `mayBeOn`), `internal/chart/forest/resolve.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`
- entrypoints: the milestone body ("Residuals in the minute", "To A's start"), `docs/assessments/chart-consumer-api/evidence-multi-reading-sites.md`, `internal/chart/cmd/ratchet/oracle.go`, `internal/chart/load/load.go` (`Load`, `ModuleFacts`)

Every "To A's start" residual is measured here, before anything it could change is built. A figure that trips a stop changes what A builds, so the issues that depend on it wait for perigrin's ruling. Each stop has a "Put … to perigrin" issue that records the ruling under its own heading in `docs/assessments/chart-precedence-v2/rulings.md`: R2 in `01a27252-eaa1` (`A's start: oracle-exact below the floor`), K-R10 and J-R14 together in `01a27252-eab2` (`A's start: refused inputs and absent imports`), F23 in `01a272ea-9fec` (`A's start: G7 projected over 100 ms`) and K-R2 in `01a272ea-a242` (`A's start: chart-accepted-perl-refused rise`).

The measurements need two-way "maybe" and the loader's tags **as prototyped**: build the prototype on a scratch branch that is never merged, and measure on it. Nothing in production changes here; the only commit is the record, under `docs/`, so `make test` is not needed for it (CLAUDE.md, documentation-only commits). Every measurement of chalk runs from chalk's root, `/home/user/perigrin/chalk`, with `-Ilib`, as perl would be invoked there (H-R15/J-R19); `script/` files likewise. T1 is `/opt/corpora/PerlOnJava/src/test/resources/unit`. perl is 5.42.0.

The record has one `## <id>` section per measurement, each naming the commit, the command and the figure:

| Section | Measurement | Stop |
|---|---|---|
| `## R2` | chart `oracle-exact` with two-way "maybe" and the loader's tags as prototyped (R2 / H-R2 / J-R3) | below 8,524 |
| `## K-R10` | count of `internal/psc/testdata`, mdtest, `test/e2e/testdata`, chalk and T1 inputs that "Can't locate" or an export gap would refuse whole until B (K-R10 / G10-R2 / J-R17 / F26 / L-R7) | any input perl compiles under that invocation refused |
| `## J-R14` | chalk and T1 sites that change reading because untaggable imports are taken as absent (J-R14 / H-R14, F14) | any is an oracle site, or the count is large enough to change the ruling |
| `## F23` | tagging every sub of every loaded module, projected against G7's 100 ms | projected over |
| `## I-R7` | §5.2's 2,275 multi-reading sites after `resolve` settles from tags (I-R7 / H-R10 / N14 / F20) | none; report |
| `## H-R15` | `use lib` arguments the loader cannot compute, in chalk and T1 (H-R15 / J-R19) | none; report |
| `## C7` | the size of A's rewrite: `lower` and `infer` non-test lines, `infer`'s type-switch cases on `lower`'s types | none; informs the decomposer |
| `## K-R2` | `chart-accepted-perl-refused` under two-way "maybe" (lower-better) | a rise goes to perigrin with its cause |

The record ends with one line per stop, exactly `stop <id>: none` or `stop <id>: perigrin`, for `R2`, `K-R10`, `J-R14`, `F23` and `K-R2`. A `perigrin` line means the figure, its sites and causes went to perigrin; dependent issues do not start until his ruling is recorded in `docs/assessments/chart-precedence-v2/rulings.md`.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Prototype two-way "maybe" and the loader's tags on a scratch branch off this issue's base; never merge it. Name the branch and its head in the record.
- [ ] Take each measurement in the table above, chalk from its root with `-Ilib`; write its section with commit, command and figure. Restore `test/e2e/.perl-version` after any ratchet run.
- [ ] Evaluate each stop and write the `stop <id>:` lines. For each `perigrin` line, send the figure with its sites and causes to perigrin, and report it to the orchestrator so dependent issues are held.
- [ ] Commit the record (documentation only), its message naming the prototype's head.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The record has a section for every start measurement (`sh -c 'f=docs/assessments/chart-consumer-api/a-start.md; for k in R2 K-R10 J-R14 F23 I-R7 H-R15 C7 K-R2; do grep -q "^## $k" "$f" || exit 1; done'`)
- [ ] Every stop is evaluated in the record (`sh -c 'f=docs/assessments/chart-consumer-api/a-start.md; for k in R2 K-R10 J-R14 F23 K-R2; do grep -qE "^stop $k: (none|perigrin)$" "$f" || exit 1; done'`)

### Negative Scenarios
- [ ] Each stop is evaluated exactly once: no stop id has two lines, so `none` and `perigrin` cannot both stand (`sh -c 'f=docs/assessments/chart-consumer-api/a-start.md; for k in R2 K-R10 J-R14 F23 K-R2; do test "$(grep -cE "^stop $k: " "$f")" -eq 1 || exit 1; done'`)
- [ ] Every section names the commit it measured: a section with no commit hash fails (`sh -c 'f=docs/assessments/chart-consumer-api/a-start.md; for k in R2 K-R10 J-R14 F23 I-R7 H-R15 C7 K-R2; do sed -nE "/^## $k( |$)/,/^## /p" "$f" | grep -qE "[0-9a-f]{7,40}" || exit 1; done'`)
- [ ] The chalk measurements ran from chalk's root with `-Ilib`, not with the file's directory as a root: the K-R10 and J-R14 sections name `-Ilib` (`sh -c 'f=docs/assessments/chart-consumer-api/a-start.md; for k in K-R10 J-R14; do sed -nE "/^## $k( |$)/,/^## /p" "$f" | grep -q -- "-Ilib" || exit 1; done'`)
- [ ] The prototype is never merged: the commit that first adds the record changes nothing outside `docs/` (`sh -c 'c=$(git log --diff-filter=A --format=%H -- docs/assessments/chart-consumer-api/a-start.md | tail -1); test -n "$c" && test -z "$(git show --format= --name-only "$c" | grep -v "^docs/")"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a24d84-be50-796f-8c9b-4631b2b4f810 -->
## Teach forest.Build and Narrow a branching lattice while nothing branches

```yaml
title: Teach forest.Build and Narrow a branching lattice while nothing branches
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a24d84-be66-7056-af66-89d10bc08597
created: 2026-12-06T22:41:14.832381173Z
updated: 2026-12-25T01:23:00.380700287Z
```

## Prerequisites

- [x] Census the name-dependent branch points against perl 5.42.0, with a stop if they leave the spike's range (01a24d84-be2e, done)
- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `internal/chart/README.md` (the `lex/` and `forest/` sections), `internal/chart/forest/forest.go` (`Build`, `leafAt`, `slipped`, edge indexing), `internal/chart/forest/resolve.go` (`Narrow`), `internal/chart/forest/forest_test.go` (`TestForestLinearLatticesOnly`), `internal/chart/forest/judged_test.go`, `internal/chart/lex/lattice.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest ./internal/chart/recognize -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/recognize/lattice_test.go` (`TestRecognizeToyLatticeRejoin`), `internal/chart/forest/forest.go` (`Build`), `internal/chart/forest/resolve.go` (`Narrow`), `internal/chart/testdata/branching/`

**In chart-consumer-api-a.** Absorbed from chart-m1a-branching by the consumer-API decision (`docs/plans/2026-12-13-chart-consumer-api-design.md`, §5.4): it changes the forest the consumer API's SPPF view reads, so it lands before or within A. Branching changes what sits behind the API, never the API (§5.1). The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

§4.2 of the M1a declarations design: `forest.build` and `forest.Narrow` read one linear stream today (`TestForestLinearLatticesOnly`; the token ending at node j is edge j). §8: the forest stages accept a branching stream **before** the lexer emits one, which holds `make test` green while nothing branches. `Build` requires edge k from node k to k+1 (`leafAt`, `slipped`, `l.Edges[p]`); `Narrow` narrows edge k as token k. Index edges by node (the removed README text, "Linear lattices only" in `docs/assessments/chart-readme-history.md`, names it).

Lattices come from hand-built forks of census points (for example `foo / 25 ; # /`, both segmentations) and from the toy in `TestRecognizeToyLatticeRejoin`.

**D21, forest half.** Measure `Build` and `Narrow` on the census's forked files built as branching lattices, against the same files linear (median of 7, interleaved). If the forest cost on forked files leaves 1.25 in aggregate, stop and report to perigrin before the next issue.

**Tests this change moves.** `TestForestLinearLatticesOnly` (rewritten as `TestForestBuildsBranchingLattice`). Nothing else: production still builds `lex.Linear` lattices, so every forest and set digest and every allocation bound holds.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `lex/` and `forest/` sections state the branching rule for `Build` and `Narrow` in present tense, kept short; the linear-readers issue rewrites the rest. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestForestBuildsBranchingLattice`: on the toy rejoin lattice and on a perly lattice forked at a census point, `Build` attaches every branch's derivation and `ForestSuperset` against each branch built linear gives "". Red.
- [ ] Write `TestNarrowBranchingLattice`: `Narrow` narrows each edge of a branching lattice by its own token. Red.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Index edges by node in `Build` and `Narrow`; green; commit.
- [ ] Measure the forest cost on forked files; record the seven-run medians in the pull request; apply the stop.
- [ ] **Mutation proof:** make `Build` read edge k as node k again; show `TestForestBuildsBranchingLattice` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `forest.Build` builds a branching lattice, every branch's derivation present (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsBranchingLattice ("'`)
- [ ] `forest.Narrow` narrows a branching lattice edge by edge (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestNarrowBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestNarrowBranchingLattice ("'`)
- [ ] guard: Build's allocation bound holds (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestBuildAllocsPerTokenBoundedJudged$" -v 2>&1 | grep -q -- "--- PASS: TestBuildAllocsPerTokenBoundedJudged ("'`)

### Negative Scenarios
- [ ] Branches of unequal token count, such as a heredoc branch against a shift, build correctly; edge index is not node index (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsUnequalLengthBranches$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsUnequalLengthBranches ("'`)
- [ ] A fork nested inside another branch builds every path (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsNestedBranches$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsNestedBranches ("'`)
- [ ] A branch that never rejoins before end of file builds without panic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsUnrejoinedBranchToEOF$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsUnrejoinedBranchToEOF ("'`)
- [ ] Narrowing one branch's edge leaves its sibling at the same byte unnarrowed (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestNarrowBranchesIndependent$" -v 2>&1 | grep -q -- "--- PASS: TestNarrowBranchesIndependent ("'`)
- [ ] While nothing branches the ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)
- [ ] A fork whose branches rejoin at the very next node, one edge each, builds both derivations (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsOneEdgeBranches$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsOneEdgeBranches ("'`)
- [ ] A fork at node 0, the file's first token, builds every branch (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestForestBuildsBranchAtFileStart$" -v 2>&1 | grep -q -- "--- PASS: TestForestBuildsBranchAtFileStart ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost. Blockers in finished milestones are left out: `01a24d84-be2e-7b75`.

<!-- zhi:issue 01a24d84-bea2-7fce-bb8b-c80569bccba0 -->
## Add the lexer's opt-in branching mode, off for RD, with a bounded rejoin

```yaml
title: Add the lexer's opt-in branching mode, off for RD, with a bounded rejoin
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a24d84-bebf-77f6-a54e-80dd3b05b5b6
created: 2026-12-06T22:41:14.914891849Z
updated: 2026-12-25T01:23:00.409677442Z
```

## Prerequisites

- [x] Census the name-dependent branch points against perl 5.42.0, with a stop if they leave the spike's range (01a24d84-be2e, done)
- [x] Put M1a's paths outside internal/chart to perigrin and record the ruling (01a24d84-aacf, done: the `internal/lexer` paths are ruled in)
- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `internal/lexer/expect.go`, `internal/lexer/checkpoint.go`, `internal/lexer/lexer.go`, `internal/lexer/branch_test.go` (new), `internal/lexer/testdata/mode-off-tokens.golden` (new), `internal/chart/README.md` (the `lex/` section)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer/ ./internal/parse/ -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run '^TestBranch' -v`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/lexer/expect.go` (the `Word` case), `internal/lexer/checkpoint.go` (`Checkpoint`, `State`, `Clone`, `Equal`), `internal/lexer/lexer.go` (`significantBefore`, `afterUserWord`, `endsTerm`), `internal/chart/testdata/branching/constructs.txt`, `internal/chart/testdata/branching/census.txt`, `docs/assessments/chart-m1a-declarations/assess/r4-codebase.md` (K17)

**In chart-consumer-api-a.** Absorbed, re-scoped, by the consumer-API decision (§5.4): §5.2a resolves package exports "by M1a's branching and fix-up", which stands. The mode stays **off for RD**: RD runs until milestone C, and RD is not adapted (anti-goal), so the mode-off differential below is what RD is owed, not a new comparison. The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

§4.2 of the M1a declarations design (its call): `internal/lexer` gains an opt-in mode that RD does not use, so RD's tokens, ratchet keys and incremental `State.Equal` convergence stay identical. At each point the census table marks **branched**, the mode emits both segmentations, and the stream branches until they rejoin. The mode emits; it decides nothing. Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed.

**K17:** the rejoin test includes the look-behind (`State.Clone` drops emitted tokens; `significantBefore`, `afterUserWord` and `endsTerm` read behind the cursor), not `State.Equal` alone. **Bound branch length:** set the bound from the census's span distribution (its max, 73 tokens at the spike, with stated headroom) and say in the code what happens at the bound or at end of file: the branch is closed there and reported; the fix-up decides it by the same rule as any point, and nothing is marked. Nested points (census) follow the same rule per branch. **G15:** checkpoints in branching mode are left to incremental reparse, which is built after C only if G3 fails without it (design §5.3; M5 is removed, §5.4); say so in `checkpoint.go`, naming incremental reparse and not M5.

**D12: what RD's consumers are owed.** With the mode off, RD's tokens are identical: a token-stream differential over T1, perl.git `t/` and chalk against a golden captured at `100d59c8`, committed with its reason; RD's own tests pass; convergence tests pass.

The path is ruled in by the opening Isolation issue.

**Tests this change moves.** None.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `lex/` section names the lexer's opt-in mode and that RD never enables it; the ruling that admits the paths outside `internal/chart` is cited from `docs/assessments/chart-precedence-v2/rulings.md`, not from the README. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLexerModeOffTokensUnchanged`: with the mode off, the token stream over the three corpora equals the golden captured at `100d59c8`. Capture the golden in a scratch worktree at `100d59c8`; commit test and golden together, the message saying where the golden came from.
- [ ] Write `TestBranchModeEmitsBothSegmentations`: for each branched row of `constructs.txt`, the mode emits both segmentations at a minimal case. Red, implement, green, commit.
- [ ] Write `TestBranchRejoinReadsLookBehind`: two branches reaching one byte with equal states but different last tokens do not rejoin there. Red, implement, green, commit.
- [ ] Write `TestBranchLengthBounded`: a branch at the bound or at end of file is closed and reported. Red, implement, green, commit.
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer/ ./internal/parse/ -count=1` and the convergence tests.
- [ ] **Mutation proof:** rejoin on `State.Equal` alone; show `TestBranchRejoinReadsLookBehind` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] With the mode off, the lexer's tokens over the corpora equal `100d59c8`'s (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestLexerModeOffTokensUnchanged$" -v 2>&1 | grep -q -- "--- PASS: TestLexerModeOffTokensUnchanged ("'`)
- [ ] The mode emits both segmentations at every branched construct (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchModeEmitsBothSegmentations$" -v 2>&1 | grep -q -- "--- PASS: TestBranchModeEmitsBothSegmentations ("'`)
- [ ] Rejoin reads the look-behind, not `State.Equal` alone (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchRejoinReadsLookBehind$" -v 2>&1 | grep -q -- "--- PASS: TestBranchRejoinReadsLookBehind ("'`)
- [ ] Branch length is bounded and an unrejoined branch is reported (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchLengthBounded$" -v 2>&1 | grep -q -- "--- PASS: TestBranchLengthBounded ("'`)
- [ ] guard: RD's own tests pass (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer/ ./internal/parse/ -count=1`)

### Negative Scenarios
- [ ] The token golden is not empty (`test -s internal/lexer/testdata/mode-off-tokens.golden`)
- [ ] The mode-off comparison cannot pass without the corpus: with `T1_CORPUS` unset it does not report PASS (`sh -c 'grep -q "func TestLexerModeOffTokensUnchanged(" internal/lexer/*_test.go && ! env -u T1_CORPUS go test ./internal/lexer -count=1 -run "^TestLexerModeOffTokensUnchanged$" -v 2>&1 | grep -q -- "--- PASS: TestLexerModeOffTokensUnchanged ("'`)
- [ ] The zero-value lexer has the mode off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestLexerBranchModeOffByDefault$" -v 2>&1 | grep -q -- "--- PASS: TestLexerBranchModeOffByDefault ("'`)
- [ ] RD never enables the mode: no `internal/parse` tokenise path turns it on (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/parse -count=1 -run "^TestParseNeverEnablesBranchMode$" -v 2>&1 | grep -q -- "--- PASS: TestParseNeverEnablesBranchMode ("'`)
- [ ] With the mode on, a file with no branch point yields exactly the mode-off tokens (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchModeNoPointsEqualsModeOff$" -v 2>&1 | grep -q -- "--- PASS: TestBranchModeNoPointsEqualsModeOff ("'`)
- [ ] A point nested inside another branch is bounded and reported like an outer one (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchNestedWithinBound$" -v 2>&1 | grep -q -- "--- PASS: TestBranchNestedWithinBound ("'`)
- [ ] The mode emits and decides nothing: supplying a declaration set does not change which segmentations it emits at a branched point (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer -count=1 -run "^TestBranchModeDecidesNothing$" -v 2>&1 | grep -q -- "--- PASS: TestBranchModeDecidesNothing ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost. Blockers in finished milestones are left out: `01a24d84-be2e-7b75`, `01a24d84-aacf-7bd4`.

<!-- zhi:issue 01a2678e-dd0e-71d3-9bdf-7337a2d3838e -->
## End a lexical hint, a lexical export and a library operator at the enclosing scope, and at a no naming the module

```yaml
title: End a lexical hint, a lexical export and a library operator at the enclosing scope, and at a no naming the module
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-12T00:02:25.678552055Z
updated: 2026-12-25T01:23:00.445014833Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `internal/chart/README.md` (the `TestLibraryOperatorsLimits` passage, `forest/`), `internal/chart/forest/resolve.go`, `internal/chart/forest/resolve_test.go` (`TestResolveLexicalImportEndLimit`), `internal/chart/library_operators_test.go` (`TestLibraryOperatorsLimits`), `internal/chart/load/`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart ./internal/chart/forest -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/forest/resolve.go` (scope ends of a hint, a lexical export, a library operator), `internal/chart/library_operators_test.go`
- rulings: `docs/assessments/chart-precedence-v2/rulings.md`, "Where a library operator stops applying (K12)" (2026-12-12)

**In chart-consumer-api-a.** Absorbed into A's `resolve` hint-scope work (design §5.2a, residual N7). §5.2a: a hint (`$^H`, `%^H`: features, `strict`, `warnings`) is lexical, from the end of the `use` statement to the end of its enclosing block; a lexical export (`use builtin`, the builtin bundle `use v5.39` and later import, `builtin::export_lexically`) ends with its block and is bound to no package; a library operator is a `%^H` hint, so it is lexical the same way. A package export is a glob and is **not** ended by a block (on 5.42.0, `{ use List::Util qw(max); } max 1,2` deparses to `&max`). This issue gives `resolve` those spans; the `resolve` settle issue settles maybes over them.

perigrin (2026-12-12), on K12: "`no` doesn't end a scope"; "`no` is a positional off"; "} isn't the only scope end". The scope ends: a block's `}` (including a sub body, a `package NAME { }` block and a control block's), the end of a string `eval`, the end of the file; and `no My::Ops` switches the operator off from its own position without ending that scope.

N7: `TestResolveLexicalImportEndLimit` pins the opposite of a lexical export ending at its block, and `TestLibraryOperatorsLimits` pins the shortcut: `{ use My::Ops; } 1 plus 2;`, `sub f { use My::Ops; } 1 plus 2;`, `if (1) { use My::Ops; } 1 plus 2;` and `use My::Ops; { no My::Ops; 1 plus 2; }` are accepted, where perl 5.42.0 refuses all four.

**Tests this change moves.** `TestResolveLexicalImportEndLimit` and `TestLibraryOperatorsLimits`'s four cases, each rewritten to perl 5.42.0's reading with the reason in the commit. A red test off this list is reported.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs; no workarounds.

## Steps

- [ ] **README first:** the `TestLibraryOperatorsLimits` passage and the `forest/` section say a hint, a lexical export and a library operator last to the end of the enclosing lexical scope, a package export does not, and `no` switches a hint off positionally. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestLibraryOperatorScopeEnds`: the four cases are refused, as perl refuses them, and the positive partners are accepted (`{ use My::Ops; 1 plus 2; }`, `use My::Ops; { 1 plus 2; }`, `use My::Ops; no My::Ops; use My::Ops; 1 plus 2;`). Red; implement; green; commit.
- [ ] Write `TestLibraryOperatorStringEvalScope`: an operator imported inside a string `eval` does not reach after it. Red; implement; green; commit.
- [ ] Write `TestResolveLexicalExportEndsAtBlock` (replacing `TestResolveLexicalImportEndLimit`'s pin) and `TestResolvePackageExportNotEndedByBlock`. Red; implement; green; commit with the reason.
- [ ] **Mutation proof:** end every hint at end of file; show `TestLibraryOperatorScopeEnds` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] An operator is accepted inside the scope that imported it and nested ones, refused after the scope ends (bare block, sub body, control block) and after `no`, and accepted again after a later `use` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorScopeEnds$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorScopeEnds ("'`)
- [ ] An operator imported inside a string `eval` does not reach after it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorStringEvalScope$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorStringEvalScope ("'`)
- [ ] A lexical export ends at its enclosing block (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveLexicalExportEndsAtBlock$" -v 2>&1 | grep -q -- "--- PASS: TestResolveLexicalExportEndsAtBlock ("'`)
- [ ] A package export is not ended by a block (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolvePackageExportNotEndedByBlock$" -v 2>&1 | grep -q -- "--- PASS: TestResolvePackageExportNotEndedByBlock ("'`)

### Negative Scenarios
- [ ] A `no My::Ops` inside a block switches the operator off only to that block's end: `use My::Ops; { no My::Ops; } 1 plus 2;` is accepted as perl 5.42.0 accepts it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorNoEndsAtBlock$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorNoEndsAtBlock ("'`)
- [ ] `no` naming another module does not switch My::Ops's operator off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorNoOtherModuleKeepsOperator$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorNoOtherModuleKeepsOperator ("'`)
- [ ] A `package NAME { }` block ends the operator's scope: `package P { use My::Ops; } 1 plus 2;` is refused (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorPackageBlockEnds$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorPackageBlockEnds ("'`)
- [ ] A `package NAME;` statement is not a scope end: `use My::Ops; package Q; 1 plus 2;` is accepted (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLibraryOperatorPackageStatementNotScopeEnd$" -v 2>&1 | grep -q -- "--- PASS: TestLibraryOperatorPackageStatementNotScopeEnd ("'`)
- [ ] A package export made inside a block is a glob of that package only: after the block, another package does not see it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolvePackageExportNotInOtherPackage$" -v 2>&1 | grep -q -- "--- PASS: TestResolvePackageExportNotInOtherPackage ("'`)
- [ ] A hint set by a `use` inside a loaded module's file ends at that file's end and does not reach the file that loaded it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveHintEndsAtModuleFileEnd$" -v 2>&1 | grep -q -- "--- PASS: TestResolveHintEndsAtModuleFileEnd ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eaa1-7aa7-9679-805c8eb1b584 -->
## Put A's start oracle-exact figure to perigrin if it falls below 8,524, and record his ruling

```yaml
title: Put A's start oracle-exact figure to perigrin if it falls below 8,524, and record his ruling
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-eb21-7f54-b749-0b6b72125727
- 01a27252-eb5c-704d-a0cf-698213bae990
created: 2026-12-14T02:12:46.369650567Z
updated: 2026-12-25T01:23:00.470009262Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `docs/assessments/chart-consumer-api/a-start.md`, `docs/assessments/chart-precedence-v2/rulings.md`
- commands: none (a ruling, not code)
- entrypoints: `docs/assessments/chart-consumer-api/a-start.md` (`## R2`, `stop R2:`)

Residual R2 / H-R2 / J-R3, "To perigrin". If two-way "maybe" and the loader's tags take chart `oracle-exact` below 8,524, refinement cannot re-base the exit row (I1's precedent): only perigrin can. The lexer's two-way "maybe" and the loader's hint tags wait for this issue.

If the record says `stop R2: none`, this issue closes citing that line. Otherwise put the figure, the sites it lost and their causes to perigrin, and record his answer verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A's start: oracle-exact below the floor` that carries his quoted words (`perigrin: "…"`) on that same line, on a docs branch, as the earlier entries were. Do not build around the stop.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Read `stop R2:` in `docs/assessments/chart-consumer-api/a-start.md`. If `none`, record that in the pull request or issue close note and close.
- [ ] Otherwise send perigrin the figure, the lost sites and causes; wait for the ruling; record it verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under `A's start: oracle-exact below the floor`, heading and `perigrin: "` on one line; commit (documentation only); tell the orchestrator what the ruling changes in A's chain.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The start figure holds the floor, or perigrin's ruling on it is recorded (`sh -c 'grep -qx "stop R2: none" docs/assessments/chart-consumer-api/a-start.md || grep -q "A.s start: oracle-exact below the floor" docs/assessments/chart-precedence-v2/rulings.md'`)

### Negative Scenarios
- [ ] The record holds exactly one `stop R2:` line, so a `none` cannot sit beside a `perigrin` (`sh -c 'test "$(grep -c "^stop R2: " docs/assessments/chart-consumer-api/a-start.md)" -eq 1'`)
- [ ] A ruling entry without perigrin's quoted words does not count: where the stop is not `none`, the entry carries `perigrin: "` (`sh -c 'grep -qx "stop R2: none" docs/assessments/chart-consumer-api/a-start.md || grep -qE "A.s start: oracle-exact below the floor.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)
- [ ] The floor is not re-based around the stop: the milestone's resolution still compares against 8524 (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -qF "< 8524"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eab2-7205-9c46-c1f7a6a1fc65 -->
## Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling

```yaml
title: Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-eadc-752b-a333-c78861ad67ac
- 01a27252-eaed-7ca4-be91-28b332b636a4
- 01a27252-eb21-7f54-b749-0b6b72125727
- 01a27252-eb32-7975-a771-79312845b5c9
created: 2026-12-14T02:12:46.386659173Z
updated: 2026-12-25T01:23:00.49521459Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `docs/assessments/chart-consumer-api/a-start.md`, `docs/assessments/chart-precedence-v2/rulings.md`
- commands: none (a ruling, not code)
- entrypoints: `docs/assessments/chart-consumer-api/a-start.md` (`## K-R10`, `## J-R14`, their `stop` lines)

Residual K-R10 / G10-R2 / J-R17 / F26 / L-R7, "To perigrin", with J-R14 / H-R14 (F14), which the milestone's stops list beside it. A missing module or an export gap refuses a whole file until B; untaggable imports taken as absent change readings. Either at a size perigrin has not seen goes to him. `psc`'s `-I` (which makes "Can't locate" reachable) and the loader's export and gap work wait for this issue.

If both `stop K-R10:` and `stop J-R14:` are `none`, close citing them. Otherwise send the counts, the inputs and the sites, and record his answer verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A's start: refused inputs and absent imports` that carries his quoted words (`perigrin: "…"`) on that same line.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Read `stop K-R10:` and `stop J-R14:` in `docs/assessments/chart-consumer-api/a-start.md`. If both are `none`, say so on close.
- [ ] Otherwise send perigrin the counts with the inputs and sites; record the ruling verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under `A's start: refused inputs and absent imports`, heading and `perigrin: "` on one line; commit (documentation only); tell the orchestrator what it changes.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Neither stop holds, or perigrin's ruling is recorded (`sh -c '(grep -qx "stop K-R10: none" docs/assessments/chart-consumer-api/a-start.md && grep -qx "stop J-R14: none" docs/assessments/chart-consumer-api/a-start.md) || grep -q "A.s start: refused inputs and absent imports" docs/assessments/chart-precedence-v2/rulings.md'`)

### Negative Scenarios
- [ ] The record holds exactly one `stop K-R10:` and one `stop J-R14:` line (`sh -c 'test "$(grep -c "^stop K-R10: " docs/assessments/chart-consumer-api/a-start.md)" -eq 1 && test "$(grep -c "^stop J-R14: " docs/assessments/chart-consumer-api/a-start.md)" -eq 1'`)
- [ ] One stop at `perigrin` with the other at `none` still requires the ruling, and the ruling carries perigrin's quoted words (`sh -c 'if grep -qE "^stop (K-R10|J-R14): perigrin$" docs/assessments/chart-consumer-api/a-start.md; then grep -qE "A.s start: refused inputs and absent imports.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md; fi'`)
- [ ] The stop is not built around: the accepted design is not edited (`sh -c 'git diff --quiet 4413be47 -- docs/plans/2026-12-13-chart-consumer-api-design.md'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eadc-752b-a333-c78861ad67ac -->
## Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known

```yaml
title: Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
- 01a27252-eab2-7205-9c46-c1f7a6a1fc65
blocks:
- 01a2612a-1aa9-7673-88b0-c172b73f7e4a
- 01a27252-eaed-7ca4-be91-28b332b636a4
- 01a27252-eaff-7643-9634-53eceaeeac94
- 01a27252-eb11-791c-9d27-c19df8f3649c
- 01a27252-eb21-7f54-b749-0b6b72125727
- 01a27252-eb32-7975-a771-79312845b5c9
created: 2026-12-14T02:12:46.428781295Z
updated: 2026-12-25T01:23:00.526937739Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop
- [ ] Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling

## Context

- paths: `internal/chart/README.md` (the `load/` section), `internal/chart/load/load.go` (`Load`, `ModuleFacts`), `internal/chart/load/scan.go`, `internal/chart/load/begin.go`, `internal/chart/load/load_test.go`, `internal/chart/load/begin_test.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/load/load.go` (`Load(src, dirs...)`), the design's §5.2a ("Each case is answered by what perl does")

perigrin, 2026-12-14: "It should follow Perl". The loader searches `@INC` as perl has it for this invocation, in perl's order: `use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, the most recent first (they prepend); then `-I` as the invocation passes it, in order; then `PERL5LIB`; then the resolved perl's default. Nothing else: not the file's own directory (perl has not searched it since 5.26), not a project `lib` the invocation does not name. On 5.42.0, `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN { unshift @INC, "/s" } print "@INC"'` prints `/s /u /i /p5` before the defaults.

A module is located if its `.pm` is found there or a `.tpm` declares it ("Yes, .tpm locates (Recommended)"). "Can't locate" is reported, as perl's compile error at the `use`, only when neither holds and the loader knows the whole `@INC`. Where it does not (no perl resolved, or a `use lib` argument it cannot compute), a module not found is a **loader gap** with its diagnostic, not a refusal. Natively detected pragmas (`strict`, `warnings`, `feature`) count as located without a perl (I-R11). An `@INC` code hook is a loader gap (R-P29 group, answered). `no lib`, `shift @INC` and `push @INC` are the compile-time-forms issue's (L-R11).

How the invocation's parts reach `Load` (the `-I` list, `PERL5LIB`, the perl default, whether the whole is known) is the builder's call; `psc` passes them in the next issue, and the ratchet in its own.

**Tests this change moves.** The builder lists them from a dry run before applying: expected are loader tests that find a module beside the file through its own directory. Each gets its directory passed explicitly, the commit giving the reason.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `load/` section says the loader searches the invocation's `@INC` in perl's order and nothing else, and when a module not found is "Can't locate" and when it is a loader gap. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestLoadINCInPerlOrder` (in-file `use lib` and `BEGIN { unshift @INC }` (most recent first), then `-I` as passed, then `PERL5LIB`, then perl's default, quoting the 5.42.0 one-liner). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadINCInPerlOrder$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadSearchesNoFileDirectory` (a module beside the file is not found unless its directory is on `@INC`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadSearchesNoFileDirectory$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadCantLocateWhenINCKnown` (with the whole `@INC` known, a module neither found nor declared by a `.tpm` is perl's "Can't locate" at the `use`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadCantLocateWhenINCKnown$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadGapWhenINCUnknown` (with no perl resolved, or a `use lib` argument the loader cannot compute, a module not found is a loader gap, not "Can't locate"). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadGapWhenINCUnknown$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadTpmLocates` (a module whose `.tpm` declares it is located though its `.pm` is not found). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadTpmLocates$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadPragmasLocatedWithoutPerl` (`strict`, `warnings` and `feature` are located with no perl resolved). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadPragmasLocatedWithoutPerl$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoadINCHookIsGap` (a code reference on `@INC` makes a module not otherwise found a loader gap). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoadINCHookIsGap$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** append `-I` before the in-file additions; show `TestLoadINCInPerlOrder` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] In-file `use lib` and `BEGIN { unshift @INC }` (most recent first), then `-I` as passed, then `PERL5LIB`, then perl's default, quoting the 5.42.0 one-liner (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadINCInPerlOrder$" -v 2>&1 | grep -q -- "--- PASS: TestLoadINCInPerlOrder ("'`)
- [ ] A module beside the file is not found unless its directory is on `@INC` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadSearchesNoFileDirectory$" -v 2>&1 | grep -q -- "--- PASS: TestLoadSearchesNoFileDirectory ("'`)
- [ ] With the whole `@INC` known, a module neither found nor declared by a `.tpm` is perl's "Can't locate" at the `use` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadCantLocateWhenINCKnown$" -v 2>&1 | grep -q -- "--- PASS: TestLoadCantLocateWhenINCKnown ("'`)
- [ ] With no perl resolved, or a `use lib` argument the loader cannot compute, a module not found is a loader gap, not "Can't locate" (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadGapWhenINCUnknown$" -v 2>&1 | grep -q -- "--- PASS: TestLoadGapWhenINCUnknown ("'`)
- [ ] A module whose `.tpm` declares it is located though its `.pm` is not found (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadTpmLocates$" -v 2>&1 | grep -q -- "--- PASS: TestLoadTpmLocates ("'`)
- [ ] `strict`, `warnings` and `feature` are located with no perl resolved (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadPragmasLocatedWithoutPerl$" -v 2>&1 | grep -q -- "--- PASS: TestLoadPragmasLocatedWithoutPerl ("'`)
- [ ] A code reference on `@INC` makes a module not otherwise found a loader gap (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadINCHookIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoadINCHookIsGap ("'`)

### Negative Scenarios
- [ ] A `use lib` later in the file than a `use` does not apply to that `use`: compile order, as perl 5.42.0 has it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadINCUseLibAfterUseDoesNotApply$" -v 2>&1 | grep -q -- "--- PASS: TestLoadINCUseLibAfterUseDoesNotApply ("'`)
- [ ] With -I, PERL5LIB and perl's default all known, one `use lib` argument the loader cannot compute makes a later miss a loader gap, not Can't locate (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadINCUncomputableUseLibMakesMissAGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoadINCUncomputableUseLibMakesMissAGap ("'`)
- [ ] The Can't locate diagnostic is perl 5.42.0's wording, with the module as a path such as `Foo/Bar.pm`, at the `use`, and it is the file's only diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadCantLocateMatchesPerlWording$" -v 2>&1 | grep -q -- "--- PASS: TestLoadCantLocateMatchesPerlWording ("'`)
- [ ] A `.tpm` locates a module even when the whole @INC is known and holds no `.pm` for it: no Can't locate (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadTpmLocatesWithINCKnown$" -v 2>&1 | grep -q -- "--- PASS: TestLoadTpmLocatesWithINCKnown ("'`)
- [ ] A module present in two @INC entries is read from the earlier one in perl's order (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadFirstINCMatchWins$" -v 2>&1 | grep -q -- "--- PASS: TestLoadFirstINCMatchWins ("'`)
- [ ] Neither the current directory nor `.` is searched, even when it holds the module: perl has not searched it since 5.26 (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadSearchesNoCurrentDirectory$" -v 2>&1 | grep -q -- "--- PASS: TestLoadSearchesNoCurrentDirectory ("'`)
- [ ] A relative `-I` resolves against the invocation's working directory, not the file's directory (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoadRelativeIncludeAgainstCwd$" -v 2>&1 | grep -q -- "--- PASS: TestLoadRelativeIncludeAgainstCwd ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a2612a-1aa9-7673-88b0-c172b73f7e4a -->
## Read use subs in the chart's loader, so a predeclared sub is a list operator from the end of the use

```yaml
title: Read use subs in the chart's loader, so a predeclared sub is a list operator from the end of the use
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
blocks:
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-10T18:14:39.017576524Z
updated: 2026-12-25T01:23:00.557485371Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known

## Context

- paths: `internal/chart/load/` (`load.go`, `begin.go`, `scan.go`), `internal/chart/load/load_test.go`, `internal/chart/forest/resolve.go` (the `use subs` shortcut), `internal/chart/README.md` (`load/`)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load ./internal/chart/forest -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/load/load.go` (`ModuleFacts`), `internal/chart/forest/resolve.go` (the `use subs` shortcut)

**In chart-consumer-api-a.** Absorbed into A's loader-tags work (design §5.2a; residual A5 names the overlap): `use subs` is an import whose facts perl detects, so the loader must detect it. Found at the forest.Scope issue's gate 1 (`01a24d84-bda3`, perigrin/pvm#748); filed by the orchestrator, not ruled by perigrin.

`use subs qw(foo)` predeclares `foo`, so a later `foo 1, 2` is a list-operator call, on perl 5.42.0. Today the chart's loader reports `subs` as Unread with reason "not found", and `resolve` keeps a `use subs` shortcut. Under A, `subs` is a pragma the loader reads natively (it needs no `.pm` found, as `strict` and `warnings` do not), recording each named sub as declared with no prototype from the end of the `use`; the shortcut in `resolve` is lifted.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs; no workarounds.

## Steps

- [ ] **README first:** the `load/` section names `use subs`. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLoaderUseSubs`: `use subs qw(foo); foo 1, 2;` declares `foo` with no prototype from the end of the `use`, as perl 5.42.0 reads it (keep the Deparse one-liner in the comment). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderUseSubs$'`, see it fail; implement; see it pass; commit.
- [ ] Write `TestResolveUseSubsFromLoader`: with the shortcut lifted, `resolve` reads `foo` as a list operator from the loader's fact alone. Red; lift the shortcut; green; commit.
- [ ] **Mutation proof:** start the declaration at the `use`'s first byte; show a case `foo` used inside its own `use` line red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The loader reads `use subs` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseSubs$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseSubs ("'`)
- [ ] `resolve` reads a `use subs` name from the loader's fact, with no shortcut (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveUseSubsFromLoader$" -v 2>&1 | grep -q -- "--- PASS: TestResolveUseSubsFromLoader ("'`)

### Negative Scenarios
- [ ] The loader's other tests still pass (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load/ -count=1`)
- [ ] A call before the `use subs` line is not a list-operator call: `foo 1, 2; use subs qw(foo);` reads as perl 5.42.0 reads it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseSubsNotBeforeUse$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseSubsNotBeforeUse ("'`)
- [ ] `use subs` declares a package glob: the name stays declared after the enclosing block ends, and is not declared in another package (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveUseSubsPackageScopedNotBlockScoped$" -v 2>&1 | grep -q -- "--- PASS: TestResolveUseSubsPackageScopedNotBlockScoped ("'`)
- [ ] `use subs` is located and read with no perl resolved: no Can't locate and no loader-gap diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseSubsNoPerlNeeded$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseSubsNoPerlNeeded ("'`)
- [ ] `use subs @names` with a list the loader cannot compute is a loader gap at the `use`, and no name is declared from it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseSubsComputedListIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseSubsComputedListIsGap ("'`)
- [ ] A qualified name in the list declares the sub in the named package, as perl 5.42.0's `subs.pm` does (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseSubsQualifiedName$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseSubsQualifiedName ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost. Blockers in finished milestones are left out: `01a24d84-bda3-7df0`.

<!-- zhi:issue 01a27252-eaed-7ca4-be91-28b332b636a4 -->
## Give psc a repeatable -I in perl's order, drop the file's directory and project lib from its roots, and pass -I in every fixture that relied on them

```yaml
title: Give psc a repeatable -I in perl's order, drop the file's directory and project lib from its roots, and pass -I in every fixture that relied on them
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
- 01a27252-eab2-7205-9c46-c1f7a6a1fc65
blocks:
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-14T02:12:46.445343498Z
updated: 2026-12-25T01:23:00.594882646Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known
- [ ] Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling

## Context

- paths: `cmd/psc/main.go`, `internal/psc/check_command.go` (`incRoots`), `internal/psc/analyze_command.go`, `internal/psc/parse_command.go`, `internal/psc/lsp_handler.go` (the LSP's equivalent configuration), `internal/psc/inc_roots_test.go`, `internal/infer/project.go` (`NewProjectIndex`), `internal/infer/project_test.go`, `internal/infer/infer_test.go`, `internal/infer/lowered_test.go`, `internal/infer/golden_test.go`, `internal/psc/check_command_test.go`, `internal/psc/lsp_inference_test.go`, `internal/psc/analyze_command_test.go`, `internal/psc/testdata/analyze/`, `internal/psc/diagcorpus_test.go`, `internal/psc/didchange_test.go`, `internal/psc/repair_damage_test.go`, `test/e2e/psc_check_test.go`, `internal/data/help/` (where `psc check` is described)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc ./internal/infer ./cmd/psc ./test/e2e -count=1`, `go run ./cmd/psc check --help`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/psc/check_command.go` (`incRoots`), `internal/infer/project.go` (`NewProjectIndex(root, inc...)`)

perigrin, 2026-12-14: "It should follow Perl" (R-P29 / G11-R2 / L-R9 / R11-b / J-R20 / K-R12, answered; R11-a / R11-c). `psc check`, `analyze`, `parse` and the LSP's configuration take `-I DIR`, repeatable, in the order given, and pass it to the loader as the invocation's `-I`, ahead of `PERL5LIB` and the resolved perl's default (R11-c's "project `lib` before `PERL5LIB`" is moot: `-I` precedes `PERL5LIB`). `incRoots` stops adding the file's own directory; `NewProjectIndex(dir)`'s implicit `dir/lib` goes, and the index takes the invocation's `@INC`. With no perl resolved, a module not found is a loader gap, not "Can't locate".

**RD is not adapted** (anti-goal). RD's session still searches the file's own directory internally until `psc` moves onto the chart; this issue removes only `psc`'s and the index's own additions, and the fixtures below gain their `-I` now so the move changes nothing for them.

**Fixtures that relied on their own directory get an explicit `-I` in their harness; no perl-recorded golden is edited.** Found so far:
- `internal/infer/testdata/lowered/calls/imported_block.pl` (uses `My::Block` beside it, `calls/My/Block.pm`): its readers, the infer golden ratchet (`TestLoweredGoldenRatchet`), `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `imported_block.pl` pin in `internal/psc/check_command_test.go`, each pass `-I internal/infer/testdata/lowered/calls`.
- `internal/psc/testdata/analyze/main.pl` (with `lib/My/Child.pm`; `TestAnalyzeCommandMatchesGolden`): the harness passes `-I` for its `lib`. `analyze.golden` records what `psc` reports: if it changes (for example `Foo::Bar` now "Can't locate"), it changes with the reason in the same commit.
- `internal/infer` tests that build a temp project and rely on `NewProjectIndex(dir)` searching `dir/lib`: `TestLoweredUseAnalysesTheModule`, `TestLoweredCallsResolveThroughTheIndex` (`lowered_test.go`), the `NewProjectIndex(dir)` tests in `infer_test.go` and `project_test.go` (`TestProjectIndexParsesLikeCheck` relies on the file's own directory as well). Each passes the `lib` explicitly.
- `incRoots(` callers in tests: `diagcorpus_test.go`, `didchange_test.go`, `inc_roots_test.go`, `repair_damage_test.go`; and the e2e harness (`test/e2e/psc_check_test.go`).
- `test/e2e/testdata/check/undecided_declared.pl`'s `My::Lib` is located by its `.tpm`, not by directory, and needs no `-I`.
- Every other test that parses a file and resolves a `use` against the file's directory: grep `NewProjectIndex(`, `ParseFileFrom`, `ParseSourceFrom`, `incRoots(` in tests outside `internal/parse` (RD's own tests are not touched), and add each found to this body's list (`git zhi issue edit <ref> --body -`) before applying.

**Tests this change moves.** The fixtures listed above, each given its `-I`; `inc_roots_test.go`'s cases that expect the file's directory, rewritten to expect none; `analyze.golden` only if it changes, with the reason. The builder confirms the list from a dry run.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Grep for the remaining fixtures (Context, last bullet) and add each to this issue's body before applying.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestIncRootsPerlOrder` (`-I` as given, then `PERL5LIB`, then the resolved perl's default, and no file directory or project `lib`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestIncRootsPerlOrder$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestCheckTakesRepeatableInclude` (`psc check -I a -I b` passes `a` then `b` to the loader as the invocation's `-I`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestCheckTakesRepeatableInclude$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestAnalyzeAndParseTakeInclude` (`psc analyze` and `psc parse` take `-I` the same way). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestAnalyzeAndParseTakeInclude$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLSPIncludeConfiguration` (the LSP's configuration carries the same `-I` list to the loader). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestLSPIncludeConfiguration$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNewProjectIndexNoImplicitLib` (`NewProjectIndex(dir)` does not search `dir/lib`; the index takes the invocation's `@INC`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNewProjectIndexNoImplicitLib$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Give each listed fixture its `-I`; run its test and see it pass; commit each harness change with the reason.
- [ ] Describe `-I` where the embedded help (`internal/data/help/`) describes `psc check`; it is test data, so `make test` runs.
- [ ] **Mutation proof:** restore the file's directory in `incRoots`; show `TestIncRootsPerlOrder` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `-I` as given, then `PERL5LIB`, then the resolved perl's default, and no file directory or project `lib` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestIncRootsPerlOrder$" -v 2>&1 | grep -q -- "--- PASS: TestIncRootsPerlOrder ("'`)
- [ ] `psc check -I a -I b` passes `a` then `b` to the loader as the invocation's `-I` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckTakesRepeatableInclude$" -v 2>&1 | grep -q -- "--- PASS: TestCheckTakesRepeatableInclude ("'`)
- [ ] `psc analyze` and `psc parse` take `-I` the same way (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestAnalyzeAndParseTakeInclude$" -v 2>&1 | grep -q -- "--- PASS: TestAnalyzeAndParseTakeInclude ("'`)
- [ ] The LSP's configuration carries the same `-I` list to the loader (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestLSPIncludeConfiguration$" -v 2>&1 | grep -q -- "--- PASS: TestLSPIncludeConfiguration ("'`)
- [ ] `NewProjectIndex(dir)` does not search `dir/lib`; the index takes the invocation's `@INC` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNewProjectIndexNoImplicitLib$" -v 2>&1 | grep -q -- "--- PASS: TestNewProjectIndexNoImplicitLib ("'`)
- [ ] `psc check` takes `-I` (the milestone's criterion) (`sh -c 'go run ./cmd/psc check --help | grep -qE -- "(^|[[:space:]])-I,"'`)
- [ ] The fixtures that relied on their directory pass with `-I`: the infer golden ratchet (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestLoweredGoldenRatchet$" -v 2>&1 | grep -q -- "--- PASS: TestLoweredGoldenRatchet ("'`)
- [ ] The analyze golden passes with its harness's `-I` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestAnalyzeCommandMatchesGolden$" -v 2>&1 | grep -q -- "--- PASS: TestAnalyzeCommandMatchesGolden ("'`)
- [ ] `TestCheckCommandOnLoweredTree` passes with `-I` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckCommandOnLoweredTree$" -v 2>&1 | grep -q -- "--- PASS: TestCheckCommandOnLoweredTree ("'`)
- [ ] `TestLSPDiagnosticsMatchGolden` passes with `-I` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestLSPDiagnosticsMatchGolden$" -v 2>&1 | grep -q -- "--- PASS: TestLSPDiagnosticsMatchGolden ("'`)
- [ ] No perl-recorded golden was edited (`sh -c 'test -z "$(git diff --name-only --diff-filter=M 4413be47 -- "internal/infer/testdata/lowered/*.golden")"'`)

### Negative Scenarios
- [ ] `psc check -I` with no directory is a usage error with a non-zero exit, and no file is checked (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckIncludeMissingArgument$" -v 2>&1 | grep -q -- "--- PASS: TestCheckIncludeMissingArgument ("'`)
- [ ] A `-I` naming a directory that does not exist is not an error, as with perl 5.42.0, and locates nothing (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckIncludeNonexistentDirectory$" -v 2>&1 | grep -q -- "--- PASS: TestCheckIncludeNonexistentDirectory ("'`)
- [ ] With no perl resolved the roots are `-I` then PERL5LIB only, still with no file directory and no project `lib` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestIncRootsNoPerlNoFileDirectory$" -v 2>&1 | grep -q -- "--- PASS: TestIncRootsNoPerlNoFileDirectory ("'`)
- [ ] A file using a module beside it, checked without `-I`, no longer finds it there (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckSiblingModuleNotFoundWithoutInclude$" -v 2>&1 | grep -q -- "--- PASS: TestCheckSiblingModuleNotFoundWithoutInclude ("'`)
- [ ] The LSP with no include configured passes no `-I` and adds neither the workspace root nor the file's directory (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestLSPNoIncludeConfiguredAddsNoRoots$" -v 2>&1 | grep -q -- "--- PASS: TestLSPNoIncludeConfiguredAddsNoRoots ("'`)
- [ ] The golden no-edit check is not vacuous: its pathspec matched perl-recorded goldens at 4413be47 (`sh -c 'git ls-tree -r --name-only 4413be47 -- internal/infer/testdata/lowered | grep -q "\.golden$"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eaff-7643-9634-53eceaeeac94 -->
## Give the ratchet each corpus's @INC as perl's invocation had it when the oracle facts were recorded

```yaml
title: Give the ratchet each corpus's @INC as perl's invocation had it when the oracle facts were recorded
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
blocks:
- 01a27252-ec21-76f2-95dc-07c1a4bbf9bb
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-14T02:12:46.463031917Z
updated: 2026-12-25T01:23:00.625826909Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known

## Context

- paths: `internal/chart/cmd/ratchet/verdicts.go` (`corpusRoots`), `internal/chart/cmd/ratchet/oracle.go`, `internal/chart/cmd/ratchet/verdicts_test.go`, `internal/chart/offline/oracle-facts.sh`, `internal/chart/README.md` (the ratchet's corpus roots)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/cmd/ratchet/verdicts.go` (`corpusRoots`), `internal/chart/offline/oracle-facts.sh` (how perl was invoked)

R11 / N19. The oracle's facts were recorded by running perl 5.42.0 over each corpus with some `@INC`; the ratchet's `corpusRoots` must give the loader that same invocation `@INC` (its `-I`, its `PERL5LIB`, the perl default), named per corpus, so the chart is graded under the `@INC` perl had. Name the perl and the modules environment in the code's comment. A corpus whose recording invocation is not known is a stop: say so rather than guess.

**Tests this change moves.** The builder lists them from a dry run: any ratchet test asserting today's roots. A change in an oracle figure is reported to the orchestrator with its sites, and `oracle-wrong` stays 0.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The ratchet's corpus roots are described as each corpus's invocation `@INC` as perl recorded the oracle facts. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestCorpusRootsMatchOracleInvocation` (each corpus's roots equal the `@INC` of the perl invocation that recorded its oracle facts, in perl's order). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run '^TestCorpusRootsMatchOracleInvocation$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`; restore `test/e2e/.perl-version`; report any figure that moved, with its sites.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Each corpus's roots equal the `@INC` of the perl invocation that recorded its oracle facts, in perl's order (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestCorpusRootsMatchOracleInvocation$" -v 2>&1 | grep -q -- "--- PASS: TestCorpusRootsMatchOracleInvocation ("'`)
- [ ] The ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)

### Negative Scenarios
- [ ] A corpus whose recording invocation is not known fails the ratchet with a message naming the corpus, rather than guessing roots (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestCorpusRootsUnknownInvocationFails$" -v 2>&1 | grep -q -- "--- PASS: TestCorpusRootsUnknownInvocationFails ("'`)
- [ ] No corpus's roots include a file's own directory or a project `lib` that the recording invocation did not pass (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestCorpusRootsNoImplicitDirectories$" -v 2>&1 | grep -q -- "--- PASS: TestCorpusRootsNoImplicitDirectories ("'`)
- [ ] Changing the roots commits no wrong reading: `oracle-wrong` stays 0 for the chart (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb11-791c-9d27-c19df8f3649c -->
## Build G1's chalk acceptance measurement, run from chalk's root with -Ilib, and name it in the milestone

```yaml
title: Build G1's chalk acceptance measurement, run from chalk's root with -Ilib, and name it in the milestone
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
blocks:
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-14T02:12:46.481145538Z
updated: 2026-12-25T01:23:00.658536842Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known

## Context

- paths: `internal/chart/offline/chalk-accept.sh` (new, suggested), `internal/chart/offline/README.md`, the milestone body (G1's chalk line)
- commands: `sh internal/chart/offline/chalk-accept.sh`, `git zhi milestone show chart-consumer-api-a --format json`
- entrypoints: `internal/chart/offline/g7.sh` (an existing offline script's shape), `internal/chart/load/load.go` (`Load`)

G1: "Every file of chalk's `lib/` and `script/` is accepted", measured from chalk's root, `/home/user/perigrin/chalk`, with `-Ilib`, as perl would be invoked there (relative `use lib` resolves against the invocation's cwd; H-R15 / J-R19). The milestone leaves the measuring command to the issue that builds it, which replaces that criterion line with it.

The script runs the chart (with the loader's `@INC` in perl's order) over every `.pm` under `lib/` and every file under `script/`, from chalk's root with `-Ilib`, prints one line `chalk-accept: <accepted> of <total>` and each refused file with the chart's refusal, and exits 0 only when every file is accepted. With `--report` it prints the same and exits 0 whatever the count, so the start and close records can quote it. It refuses to run, with a message naming the path, if chalk is not at `/home/user/perigrin/chalk` (or `CHALK` if set). The milestone's G1 criterion is the strict form; this issue's own criterion is the report form, since acceptance of every file is the close-out's to show.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write the script; run it with `--report`; check that the counts equal a by-hand count of `lib/**/*.pm` plus `script/*`.
- [ ] Show it can fail: point it at a scratch copy of chalk with one file broken; see the strict form exit non-zero naming that file; delete the copy.
- [ ] In the same pull request, replace the milestone's G1 chalk line ("The measuring command is the builder's; the issue that builds it replaces this line with it.") with a checkbox line whose paren-wrapped command is `sh internal/chart/offline/chalk-accept.sh`, reading the body with `git zhi milestone show chart-consumer-api-a --format json` and writing it with `git zhi milestone edit chart-consumer-api-a --body -`, preserving the rest exactly; check that the stored body has the line.
- [ ] Describe the script in `internal/chart/offline/README.md`; commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The chalk measurement reports a count from chalk's root with `-Ilib` (`sh -c 'sh internal/chart/offline/chalk-accept.sh --report | grep -qE "^chalk-accept: [0-9]+ of [0-9]+$"'`)
- [ ] The milestone's G1 chalk criterion names the command (`sh -c 'git zhi milestone show chart-consumer-api-a --format json | grep -q "offline/chalk-accept.sh"'`)

### Negative Scenarios
- [ ] With chalk absent, the script exits non-zero even with `--report` and names the missing path (`sh -c 'd=$(mktemp -d); out=$(CHALK=$d/absent sh internal/chart/offline/chalk-accept.sh --report 2>&1); s=$?; rmdir "$d"; [ $s -ne 0 ] && printf "%s" "$out" | grep -qF "$d/absent"'`)
- [ ] The strict form exits non-zero on a copy of chalk with one broken module, and names that module (`sh -c 'd=$(mktemp -d); cp -r /home/user/perigrin/chalk "$d/chalk"; m=$(find "$d/chalk/lib" -name "*.pm" -type f | head -1); printf "sub {\n" >> "$m"; out=$(CHALK=$d/chalk sh internal/chart/offline/chalk-accept.sh 2>&1); s=$?; rm -rf "$d"; [ $s -ne 0 ] && printf "%s" "$out" | grep -qF "$(basename "$m")"'`)
- [ ] The report form still exits 0 on that broken copy and reports fewer accepted than total (`sh -c 'd=$(mktemp -d); cp -r /home/user/perigrin/chalk "$d/chalk"; m=$(find "$d/chalk/lib" -name "*.pm" -type f | head -1); printf "sub {\n" >> "$m"; out=$(CHALK=$d/chalk sh internal/chart/offline/chalk-accept.sh --report 2>&1); s=$?; rm -rf "$d"; [ $s -eq 0 ] && printf "%s" "$out" | awk "/^chalk-accept: / { f = 1; if (\$2 >= \$4) bad = 1 } END { exit bad || !f }"'`)
- [ ] The total counts every `.pm` under `lib/` and every file under `script/`, so no file is silently skipped (`sh -c 'n=$(cd /home/user/perigrin/chalk && { find lib -name "*.pm" -type f; find script -type f; } | wc -l | tr -d " "); sh internal/chart/offline/chalk-accept.sh --report | grep -qE "^chalk-accept: [0-9]+ of $n$"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb21-7f54-b749-0b6b72125727 -->
## Tag the hint calls a module's import makes on the compiling scope, from its .tpm or its chart parse

```yaml
title: Tag the hint calls a module's import makes on the compiling scope, from its .tpm or its chart parse
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
- 01a27252-eaa1-7aa7-9679-805c8eb1b584
- 01a27252-eab2-7205-9c46-c1f7a6a1fc65
blocks:
- 01a27252-eb47-746a-9f8d-c0f6470d1a17
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-14T02:12:46.49742185Z
updated: 2026-12-25T01:23:00.690500944Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known
- [ ] Put A's start oracle-exact figure to perigrin if it falls below 8,524, and record his ruling
- [ ] Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling

## Context

- paths: `internal/chart/README.md` (`load/`, `tpm/`), `internal/chart/load/` (`load.go`, `exports.go`, `begin.go`, `forest.go`, new tag code), `internal/chart/tpm/` (hint tags in the `.tpm` grammar), their tests
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load ./internal/chart/tpm -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/load/load.go` (`ModuleFacts`), `internal/chart/load/exports.go`, the design's §5.2a ("The loader tags a module's `import`")

§5.2a. perl runs `use M LIST` as `BEGIN { require M; M->import(LIST) }` and lexes on with whatever hints `import` set. The loader reads the module (its `.tpm` if one exists, else its chart parse) and records, on the module, each hint call its `import` makes on the caller's compiling scope. Nothing is run. Hints are `$^H` / `%^H`: features, `strict`, and `warnings`, which perl keeps in `${^WARNING_BITS}` (J-R8).

Tagged (P5, I-R10, C9, H-R4): `feature->import(...)` and `->unimport(...)`, `strict` and `warnings` the same way, each also through `->import::into($target, ...)`; a flag argument (`use Mojo::Base -signatures`) tagged by which flag selects which call; hints reached through a transitive `import` (an `import` that calls another module's `import`); `BEGIN { X->import }` in the module; hints set inside a `BEGIN` block (size this in the pull request); a lexical export through `builtin::export_lexically`; a module that has its own `import` (C9: new work). A hint call made in only some readings of the module's parse is tagged "maybe", on or off (H-R4 / P-H-R4). A `.tpm` can declare the same tags and governs where present, as with prototypes. Each case is answered by what perl 5.42.0 does; one the loader cannot detect is a loader gap (the compile-time-forms issue gives it its diagnostic), never a guess. How `resolve` receives the tags is the builder's (§9); `resolve` settles from them in its own issue.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `load/` section says the loader tags each hint call a module's `import` makes, and the `tpm/` section that a `.tpm` can declare the same tags. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLoaderTagsFeatureImport` (`feature->import('signatures')` in a module's `import` is tagged as turning `signatures` on in the caller's scope). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsFeatureImport$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsUnimport` (`->unimport` of a feature, `strict` or `warnings` is tagged as turning it off). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsUnimport$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsImportInto` (hint calls through `->import::into($target, ...)` are tagged). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsImportInto$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsFlagArgument` (`use Mojo::Base -signatures` is tagged by which flag selects which call). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsFlagArgument$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsTransitiveImport` (a hint set by another module's `import` called from this one's is tagged). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsTransitiveImport$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsBeginImport` (`BEGIN { X->import }` and hints set inside a `BEGIN` block in the module are tagged). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsBeginImport$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsExportLexically` (`builtin::export_lexically` is tagged as a lexical export). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsExportLexically$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsMaybeInSomeReadings` (a hint call in only some readings of the module is tagged maybe, on or off). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsMaybeInSomeReadings$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTagsWarningBits` (`warnings` tags carry the categories perl keeps in `${^WARNING_BITS}`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTagsWarningBits$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestTpmHintTags` (a `.tpm` declares hint tags and governs over the module's parse). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/tpm -count=1 -run '^TestTpmHintTags$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** drop `import::into` from the tagger; show `TestLoaderTagsImportInto` red; revert.
- [ ] **Docs (technical writer).** With the `tpm/` section, state the `.tpm` hint-tag syntax where a declaration's syntax is already documented: `internal/parse/declarations/README.md` ("The syntax", beside the `:export` marks; test data, so `make test` runs) and `docs/contributing/core-module-declarations.md` ("Writing the `.tpm`", beside the declared `import`; documentation only). Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `feature->import('signatures')` in a module's `import` is tagged as turning `signatures` on in the caller's scope (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsFeatureImport$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsFeatureImport ("'`)
- [ ] `->unimport` of a feature, `strict` or `warnings` is tagged as turning it off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsUnimport$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsUnimport ("'`)
- [ ] Hint calls through `->import::into($target, ...)` are tagged (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsImportInto$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsImportInto ("'`)
- [ ] `use Mojo::Base -signatures` is tagged by which flag selects which call (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsFlagArgument$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsFlagArgument ("'`)
- [ ] A hint set by another module's `import` called from this one's is tagged (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsTransitiveImport$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsTransitiveImport ("'`)
- [ ] `BEGIN { X->import }` and hints set inside a `BEGIN` block in the module are tagged (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsBeginImport$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsBeginImport ("'`)
- [ ] `builtin::export_lexically` is tagged as a lexical export (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsExportLexically$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsExportLexically ("'`)
- [ ] A hint call in only some readings of the module is tagged maybe, on or off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsMaybeInSomeReadings$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsMaybeInSomeReadings ("'`)
- [ ] `warnings` tags carry the categories perl keeps in `${^WARNING_BITS}` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTagsWarningBits$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTagsWarningBits ("'`)
- [ ] A `.tpm` declares hint tags and governs over the module's parse (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/tpm -count=1 -run "^TestTpmHintTags$" -v 2>&1 | grep -q -- "--- PASS: TestTpmHintTags ("'`)

### Negative Scenarios
- [ ] `use M ()` calls no `import`, so M's hint calls are not applied, as perl 5.42.0 has it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderEmptyImportListNoHints$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderEmptyImportListNoHints ("'`)
- [ ] A run-time `require M` brings no hints into the requiring scope (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderRuntimeRequireNoHints$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderRuntimeRequireNoHints ("'`)
- [ ] A hint call in a sub that `import` never calls is not tagged (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderHintOutsideImportNotTagged$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderHintOutsideImportNotTagged ("'`)
- [ ] A hint call guarded by a condition the loader cannot decide statically is a loader gap at the `use` and taken as absent, not tagged on (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderConditionalHintIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderConditionalHintIsGap ("'`)
- [ ] A flag argument computed at `BEGIN` time is a loader gap, not read as any flag (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderComputedFlagArgumentIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderComputedFlagArgumentIsGap ("'`)
- [ ] Modules whose `import`s call each other in a cycle are tagged once each and the loader terminates, as perl's compile order answers the cycle (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTransitiveImportCycleTerminates$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTransitiveImportCycleTerminates ("'`)
- [ ] A `.tpm`'s hint tags apply when the module's `.pm` is not found, since the `.tpm` locates it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTpmHintTagsWithoutPm$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTpmHintTagsWithoutPm ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb85-7216-a01a-999b4487c143 -->
## Return byte offsets from forest.Parse

```yaml
title: Return byte offsets from forest.Parse
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a24d84-be66-7056-af66-89d10bc08597
- 01a27252-eb96-708b-88aa-d65fd411c94d
created: 2026-12-14T02:12:46.597032882Z
updated: 2026-12-25T01:23:00.717352223Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `internal/chart/README.md` (`forest/`), `internal/chart/forest/forest.go` (`Parse`, `Forest`), `internal/chart/forest/parsewith_test.go`, `internal/chart/lex/stream.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/forest/forest.go` (`Parse`), `internal/chart/lex/stream.go` (token byte positions)

C6: `forest.Parse` returns no byte offsets. The consumer API gives every node its byte span in the source, never a lattice node, and the branching readers count positions by byte; both need the forest to carry, for each token edge, its byte start and end. Keep the forest's no-pointer layout and its allocation bounds.

**Tests this change moves.** None expected: offsets are added, nothing is removed. Allocation and digest tests must hold; a red one is reported.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `forest/` section says the forest carries each token's byte span. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestParseReturnsByteOffsets` (every token edge in a parsed forest maps to its byte start and end in the source, across heredocs and trivia). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestParseReturnsByteOffsets$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** offset every span by one after a heredoc; show `TestParseReturnsByteOffsets` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Every token edge in a parsed forest maps to its byte start and end in the source, across heredocs and trivia (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseReturnsByteOffsets$" -v 2>&1 | grep -q -- "--- PASS: TestParseReturnsByteOffsets ("'`)
- [ ] Build's allocation bound holds (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestBuildAllocsPerTokenBoundedJudged$" -v 2>&1 | grep -q -- "--- PASS: TestBuildAllocsPerTokenBoundedJudged ("'`)

### Negative Scenarios
- [ ] Offsets are bytes, not runes: under `use utf8` a multibyte identifier and string give byte spans (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseByteOffsetsMultibyte$" -v 2>&1 | grep -q -- "--- PASS: TestParseByteOffsetsMultibyte ("'`)
- [ ] CRLF line endings count as two bytes each (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseByteOffsetsCRLF$" -v 2>&1 | grep -q -- "--- PASS: TestParseByteOffsetsCRLF ("'`)
- [ ] Tokens after POD and after `__END__` carry the byte offsets of their place in the source (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseByteOffsetsAfterPODAndEnd$" -v 2>&1 | grep -q -- "--- PASS: TestParseByteOffsetsAfterPODAndEnd ("'`)
- [ ] An empty source gives no edges and no panic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseByteOffsetsEmptySource$" -v 2>&1 | grep -q -- "--- PASS: TestParseByteOffsetsEmptySource ("'`)
- [ ] A leading UTF-8 byte order mark is counted in every following offset (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestParseByteOffsetsBOM$" -v 2>&1 | grep -q -- "--- PASS: TestParseByteOffsetsBOM ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a24d84-be66-7056-af66-89d10bc08597 -->
## Teach resolve, ChartRefusal, the readings count and SubjectFacts a branching lattice

```yaml
title: Teach resolve, ChartRefusal, the readings count and SubjectFacts a branching lattice
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-be50-796f-8c9b-4631b2b4f810
- 01a27252-eb85-7216-a01a-999b4487c143
blocks:
- 01a24d84-be81-714b-b0d5-dbf8bb97bdbf
created: 2026-12-06T22:41:14.854082063Z
updated: 2026-12-25T01:23:00.742996184Z
```

## Prerequisites

- [ ] Teach forest.Build and Narrow a branching lattice while nothing branches
- [ ] Return byte offsets from forest.Parse

## Context

- paths: `internal/chart/README.md`, `internal/chart/forest/resolve.go`, `internal/chart/forest/forest.go` (`ChartRefusal`, `diedAt`), `internal/chart/forest/readings.go`, `internal/chart/forest/facts.go` (`SubjectFacts`), their tests
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/forest/resolve.go` (23 uses of `*lex.Stream` or `s.Tokens[...]`), `internal/chart/forest/facts.go` (`SubjectFacts`, 14 uses), `internal/chart/forest/forest.go` (`ChartRefusal`, `diedAt`), `internal/chart/forest/readings.go`, `docs/assessments/chart-m1a-declarations/assess/r4-codebase.md` (K15)

**In chart-consumer-api-a.** Absorbed from chart-m1a-branching by the consumer-API decision (`docs/plans/2026-12-13-chart-consumer-api-design.md`, §5.4): it changes the forest the consumer API's SPPF view reads, so it lands before or within A. Branching changes what sits behind the API, never the API (§5.1). The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

§4.2 of the M1a declarations design names resolve, `ChartRefusal` and the readings count. **K15:** more readers are linear, chiefly `SubjectFacts` (`forest/facts.go`), the oracle's answer and so the instrument G1's `oracle-wrong` and `oracle-exact` are measured with. Tree nodes carry `From` and `To` as token indices, which the oracle facts and `ChartRefusal` read (F12). Each must take a branching lattice: per-branch tokens, and positions **by byte**, from the byte offsets `forest.Parse` returns (C6), never by token index.

**Tests this change moves.** None: production is linear, so the oracle's lines and every ratchet answer key hold.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `forest/` section and "Grading against perl: `forest/facts.go` and `cmd/ratchet/oracle.go`" say these stages take a branching lattice. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] For each, write the test on a lattice forked at a census point, red, implement, green, commit: `TestResolveBranchingLattice`, `TestChartRefusalBranchingLattice` (the refusal point is per branch), `TestReadingsCountBranchingLattice` (readings sum over branches), `TestSubjectFactsBranchingLattice` (each branch's facts, positions in bytes from `forest.Parse`'s offsets).
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Run the oracle mode; every `chart` line equals the previous run's. Restore `test/e2e/.perl-version`.
- [ ] **Mutation proof:** make `SubjectFacts` read the first branch only; show its test red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Resolve reads a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestResolveBranchingLattice ("'`)
- [ ] `ChartRefusal` reads a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestChartRefusalBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestChartRefusalBranchingLattice ("'`)
- [ ] The readings count reads a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestReadingsCountBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestReadingsCountBranchingLattice ("'`)
- [ ] `SubjectFacts`, the oracle's answer, reads a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestSubjectFactsBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestSubjectFactsBranchingLattice ("'`)

### Negative Scenarios
- [ ] A declaration on one branch does not leak to its sibling: `sub foo;` on branch A does not declare `foo` on branch B (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveBranchDeclarationDoesNotLeak$" -v 2>&1 | grep -q -- "--- PASS: TestResolveBranchDeclarationDoesNotLeak ("'`)
- [ ] The readings count does not double-count the span shared before and after a fork (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestReadingsCountSharedSpanNotDoubled$" -v 2>&1 | grep -q -- "--- PASS: TestReadingsCountSharedSpanNotDoubled ("'`)
- [ ] A file where one branch dies and the other parses is not refused (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestChartRefusalOneBranchDiesFileAccepted$" -v 2>&1 | grep -q -- "--- PASS: TestChartRefusalOneBranchDiesFileAccepted ("'`)
- [ ] `SubjectFacts` byte positions after a branch of different token count are correct on both paths (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestSubjectFactsPositionsAfterUnequalBranch$" -v 2>&1 | grep -q -- "--- PASS: TestSubjectFactsPositionsAfterUnequalBranch ("'`)
- [ ] The ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)
- [ ] When every branch dies the file is refused, and the refusal's position is a byte offset on a branch, never a token index (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestChartRefusalAllBranchesDieBytePosition$" -v 2>&1 | grep -q -- "--- PASS: TestChartRefusalAllBranchesDieBytePosition ("'`)
- [ ] On a linear lattice `SubjectFacts` positions equal the byte offsets `forest.Parse` returns, so a token-index slip is caught before any branch exists (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestSubjectFactsPositionsAreBytesOnLinear$" -v 2>&1 | grep -q -- "--- PASS: TestSubjectFactsPositionsAreBytesOnLinear ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb96-708b-88aa-d65fd411c94d -->
## Define the consumer API's Node interface and the SPPF view over the forest's arrays

```yaml
title: Define the consumer API's Node interface and the SPPF view over the forest's arrays
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb85-7216-a01a-999b4487c143
blocks:
- 01a24d84-be81-714b-b0d5-dbf8bb97bdbf
- 01a27252-eba9-7882-9d57-3712c4a40a23
created: 2026-12-14T02:12:46.614662802Z
updated: 2026-12-25T01:23:00.774367554Z
```

## Prerequisites

- [ ] Return byte offsets from forest.Parse

## Context

- paths: a new package outside the chart's internals (suggested `internal/chart/cst`; the builder names it and every later issue's paths follow), its `README.md` (new, the orientation), `internal/chart/forest/` (read only), `internal/chart/grammar/` (symbol and rule names)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the design's §5.1, `internal/chart/forest/forest.go` (`Forest`'s arrays), `internal/chart/grammar/`

§5.1. One interface, `Node`, implemented by two types; this issue builds the interface and **the SPPF**, a view over `forest.Forest`'s arrays that allocates no node per read and keeps the no-pointer layout. Every node gives: its **symbol**, named from the committed grammar (perly.y's or the `.tpm` grammar's); its **byte span** (never a lattice node); a **stable identity**, so `psc` maps a cursor to a type with no separate position map, and which survives an edit for `Reanalyze` (C11); its **readings** (one or more for an SPPF node), each a **rule** named from the grammar and its **children** as a flat list in source order, with no binarised rule-position node ever visible; its **marks** (a damaged region, M3, and anything else the parse knows it does not know). No consumer sees a lattice node, an Earley item, an `Alt` or a rule-position node (anti-goal). Children by index only, or also by per-rule accessors, the representation of identity and of marks: the builder's (§9).

I-R4: the no-allocation and flat-children claims are tested. The package gets its own README in the chart README's style (evergreen, present tense, no rulings, ids, § references or dates).

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** `internal/chart/README.md` names the API package and says nothing outside `internal/chart` reads the forest except through it; the package's own README orients a reader. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestSPPFNoAllocPerRead` (reading every node, reading and child of a forest allocates nothing (`testing.AllocsPerRun` 0)). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestSPPFNoAllocPerRead$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestSPPFNoRulePositionNodeVisible` (walking a forest's readings yields only grammar rules and flat children, never a binarised rule-position node). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestSPPFNoRulePositionNodeVisible$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestSPPFNamesFromGrammar` (every symbol and rule name a walk yields is in the committed grammar). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestSPPFNamesFromGrammar$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestSPPFByteSpans` (every node's span is its bytes in the source). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestSPPFByteSpans$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeIdentitySurvivesEdit` (a node outside an edited region keeps its identity in the new forest). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestNodeIdentitySurvivesEdit$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNoConsumerImportsChartInternals` (no package outside `internal/chart` imports `forest`, `recognize` or `lex` except through the API package). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestNoConsumerImportsChartInternals$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Replace the `internal/chart/...` package pattern in this issue's criteria with the API package's path (`git zhi issue edit <ref> --body -`), so each command names one package.
- [ ] **Mutation proof:** expose one rule-position node; show `TestSPPFNoRulePositionNodeVisible` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Reading every node, reading and child of a forest allocates nothing (`testing.AllocsPerRun` 0) (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFNoAllocPerRead$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFNoAllocPerRead ("'`)
- [ ] Walking a forest's readings yields only grammar rules and flat children, never a binarised rule-position node (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFNoRulePositionNodeVisible$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFNoRulePositionNodeVisible ("'`)
- [ ] Every symbol and rule name a walk yields is in the committed grammar (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFNamesFromGrammar$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFNamesFromGrammar ("'`)
- [ ] Every node's span is its bytes in the source (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFByteSpans$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFByteSpans ("'`)
- [ ] A node outside an edited region keeps its identity in the new forest (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestNodeIdentitySurvivesEdit$" -v 2>&1 | grep -q -- "--- PASS: TestNodeIdentitySurvivesEdit ("'`)
- [ ] No package outside `internal/chart` imports `forest`, `recognize` or `lex` except through the API package (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestNoConsumerImportsChartInternals$" -v 2>&1 | grep -q -- "--- PASS: TestNoConsumerImportsChartInternals ("'`)

### Negative Scenarios
- [ ] A node after an edit that changes the byte length keeps its identity though its span shifts (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestNodeIdentitySurvivesShift$" -v 2>&1 | grep -q -- "--- PASS: TestNodeIdentitySurvivesShift ("'`)
- [ ] A node inside the edited region whose content changed does not keep its old identity (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestNodeIdentityChangedNodeIsNew$" -v 2>&1 | grep -q -- "--- PASS: TestNodeIdentityChangedNodeIsNew ("'`)
- [ ] No two distinct nodes of one forest share an identity (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestNodeIdentityUniqueInForest$" -v 2>&1 | grep -q -- "--- PASS: TestNodeIdentityUniqueInForest ("'`)
- [ ] Every reading's children are in source order and their spans tile the node's span, through binarised nodes (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFChildrenTileSpanInOrder$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFChildrenTileSpanInOrder ("'`)
- [ ] An empty reading has zero children and an empty span at its position, with no panic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFEmptyReading$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFEmptyReading ("'`)
- [ ] No exported method of the API package returns or accepts a lattice node, an Earley item, an `Alt` or a rule-position type (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestAPIExposesNoChartInternals$" -v 2>&1 | grep -q -- "--- PASS: TestAPIExposesNoChartInternals ("'`)
- [ ] A node's readings never repeat the same rule over the same children (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFReadingsNoDuplicates$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFReadingsNoDuplicates ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a24d84-be81-714b-b0d5-dbf8bb97bdbf -->
## List every linear-only reader and pin each on a branching lattice or with its reason

```yaml
title: List every linear-only reader and pin each on a branching lattice or with its reason
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-be66-7056-af66-89d10bc08597
- 01a27252-eb96-708b-88aa-d65fd411c94d
blocks:
- 01a24d84-bebf-77f6-a54e-80dd3b05b5b6
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-06T22:41:14.881689715Z
updated: 2026-12-25T01:23:00.800441076Z
```

## Prerequisites

- [ ] Teach resolve, ChartRefusal, the readings count and SubjectFacts a branching lattice
- [ ] Define the consumer API's Node interface and the SPPF view over the forest's arrays

## Context

- paths: `internal/chart/README.md` ("The precedence constraint" (the set-1626 observers), the `recognize/` section (`judge.go`, `slipper.go`), the `lex/` section), `internal/chart/testdata/branching/linear-readers.txt` (new), `internal/chart/branching_test.go`, `internal/chart/recognize/slipper.go`, `internal/chart/recognize/slipper_test.go`, `internal/chart/forest/feasibility_test.go` (`TestFeasibilityNarrowedMixedSets`), `internal/chart/lex/lex.go` (`Map`), `internal/chart/lex/stream.go`, `internal/chart/cmd/ratchet/tdt.go`, `speed.go`, `leo.go`, `precedence.go`, `internal/chart/cmd/ratchet/set1626_test.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-precedence-reference`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `git grep -nE "\*lex\.Stream|lex\.Linear|\.Tokens\[" -- "internal/chart/*.go" ":!*_test.go"`, the README's set-1626 lines in "The precedence constraint" (the old claim, "holds on linear lattices … a branching lattice … is outside it", is in `docs/assessments/chart-readme-history.md`), `docs/assessments/chart-m1a-declarations/assess/r4-architecture.md` (A13), `r4-fresh2.md` (F12), `r4-fresh4.md` (H4)

**In chart-consumer-api-a.** Absorbed from chart-m1a-branching by the consumer-API decision (`docs/plans/2026-12-13-chart-consumer-api-design.md`, §5.4): it changes the forest the consumer API's SPPF view reads, so it lands before or within A. Branching changes what sits behind the API, never the API (§5.1). The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

**A13 / F12 / H4 + K15 (orchestrator's call, refinement).** One issue enumerates every linear-only reader, and each gets a test on a branching lattice or a stated reason it is unreachable. The list:
- the **set-1626 claim** (the README's "The precedence constraint" says no input reaches it; the old wording, "holds on linear lattices, the only kind production builds … a branching lattice … is outside it", is in `docs/assessments/chart-readme-history.md`). Set 1626 is `{HASHBRACK, PERLY_BRACE_OPEN}`, exactly the `{` branch's union. Re-establish it on branching lattices with `make chart-precedence-reference`'s inputs plus a branched `{` (A13). **Reaching set 1626 is a design §7 stop that goes to perigrin.**
- the **recognizer's lookahead union** at a fork (the README's `recognize/` section, `judge.go` and `recognize.go`: where edges with different sets leave one node, the lookahead is their union). H4's static argument (the six constructs' unions differ only in `PERLY_BRACE_OPEN` and `PERLY_BRACKET_OPEN`, through `indirob ::= scalar`, which a word does not complete) becomes a test: extend `TestFeasibilityNarrowedMixedSets` to every fork union the census's constructs emit;
- the **slipper's `;`** ("an inserted `;` is followed only by its `}`", `recognize/slipper.go`);
- `internal/chart/lex`'s **neighbour classes** (`NotNext`, the token before a `{`, `afterUse`): `lex.Map` reads two tokens back and one ahead, so the token before a fork and the two after a rejoin differ by branch; trivia, heredoc bodies and `Stream.Features` are indexed by token number;
- **tdt alignment** (`tdt-mismatch` aligns one token sequence with perl's `-DT`);
- `lex.Map`; `SubjectFacts`; `forest.build`, `Narrow`, resolve, `ChartRefusal`, readings (pinned by the two forest issues; cross-reference their tests);
- `cmd/ratchet/speed.go`, `leo.go`, `precedence.go`;
- **the consumer API's SPPF view** (the API package): it reads the forest's arrays, so it is pinned on a branching lattice like the forest stages (`TestSPPFViewOnBranchingLattice`: every branch's readings are visible through `Node`, and no lattice node is).

`linear-readers.txt`: one line per reader, then the test that pins it on a branching lattice or `unreachable:` and the reason.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** Correct the set-1626 text in "The precedence constraint", the `recognize/` lines on class keys and the slipper, and the `lex/` neighbour-class lines for branching lattices, or name each as pinned by a test, in present tense. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLinearReadersListed`: every non-test use of `*lex.Stream`, `lex.Linear` or `.Tokens[` in `internal/chart` belongs to a listed reader, and every test the list names exists. Red; write the list; green. Commit.
- [ ] For each reader still without a test, write it on a branching lattice, red, fix, green, commit; among them `TestSet1626UnreachedOnBranchingLattices`, `TestLookaheadUnionAtForkSafe`, `TestSlipperSemicolonOnBranchingLattice`, `TestLexMapNeighbourClassesPerBranch`, `TestSPPFViewOnBranchingLattice` (in the API package).
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-precedence-reference`; if set 1626 is reached, stop and report to perigrin.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Every linear-only reader is listed with a branching-lattice test or its reason (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLinearReadersListed$" -v 2>&1 | grep -q -- "--- PASS: TestLinearReadersListed ("'`)
- [ ] Set 1626 is not reached on branching lattices (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestSet1626UnreachedOnBranchingLattices$" -v 2>&1 | grep -q -- "--- PASS: TestSet1626UnreachedOnBranchingLattices ("'`)
- [ ] The lookahead union at every fork the census's constructs emit changes no reduce verdict (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestLookaheadUnionAtForkSafe$" -v 2>&1 | grep -q -- "--- PASS: TestLookaheadUnionAtForkSafe ("'`)
- [ ] The slipper's `;` holds on a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/recognize -count=1 -run "^TestSlipperSemicolonOnBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestSlipperSemicolonOnBranchingLattice ("'`)
- [ ] `lex.Map`'s neighbour classes are read per branch (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexMapNeighbourClassesPerBranch$" -v 2>&1 | grep -q -- "--- PASS: TestLexMapNeighbourClassesPerBranch ("'`)

- [ ] The SPPF view reads a branching lattice (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestSPPFViewOnBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestSPPFViewOnBranchingLattice ("'`)

### Negative Scenarios
- [ ] A `range` over `.Tokens` counts as a linear read, not only an index, so the listing cannot be dodged by the loop form (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLinearReadersListedRangeForm$" -v 2>&1 | grep -q -- "--- PASS: TestLinearReadersListedRangeForm ("'`)
- [ ] A listed test that does not exist fails the listing (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLinearReadersListedMissingTestFails$" -v 2>&1 | grep -q -- "--- PASS: TestLinearReadersListedMissingTestFails ("'`)
- [ ] The tdt alignment holds on a branching lattice or is listed with its reason (A13) (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestTDTAlignmentOnBranchingLattice$" -v 2>&1 | grep -q -- "--- PASS: TestTDTAlignmentOnBranchingLattice ("'`)
- [ ] A listed reader that no longer exists in the code fails the listing, so the list cannot go stale in the other direction (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestLinearReadersListedStaleEntryFails$" -v 2>&1 | grep -q -- "--- PASS: TestLinearReadersListedStaleEntryFails ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a24d84-bebf-77f6-a54e-80dd3b05b5b6 -->
## Build the chart's branching lattice from the lexer's mode, behind a chart option

```yaml
title: Build the chart's branching lattice from the lexer's mode, behind a chart option
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-be81-714b-b0d5-dbf8bb97bdbf
- 01a24d84-bea2-7fce-bb8b-c80569bccba0
blocks:
- 01a24d84-bed5-75d4-9287-0cfad16c6574
created: 2026-12-06T22:41:14.943508049Z
updated: 2026-12-25T01:23:00.832130386Z
```

## Prerequisites

- [ ] List every linear-only reader and pin each on a branching lattice or with its reason
- [ ] Add the lexer's opt-in branching mode, off for RD, with a bounded rejoin

## Context

- paths: `internal/chart/README.md`, `internal/chart/lex/lex.go` (`Map`), `internal/chart/lex/lattice.go` (`Rejoin`, its bound), `internal/chart/lex/stream.go`, `internal/chart/lex/lattice_test.go`, the chart's parse entry point (`internal/chart/forest/` `ParseWith` and its options)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/lex/lattice.go`, `internal/chart/lex/lex.go`, `internal/chart/testdata/branching/points/`

**In chart-consumer-api-a.** Absorbed from chart-m1a-branching by the consumer-API decision (`docs/plans/2026-12-13-chart-consumer-api-design.md`, §5.4): it changes the forest the consumer API's SPPF view reads, so it lands before or within A. Branching changes what sits behind the API, never the API (§5.1). The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

The chart turns the lexer's emission into a `lex.Lattice` with branches and a bounded rejoin. Production stays linear until the fix-up can decide: this issue puts the branching lattice behind a chart option, off by default, and the fix-up turns it on. With the option on, **perl's segmentation is among the branches at every census point** (the anti-goal "Perl's reading missing from the token stream at a point whose segmentation a declaration decides"). With it on, the corpus files are accepted as their linear runs are (the spike's step 3: 1506/1506, 617/617).

**Tests this change moves.** None with the option off.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** "The thin chart/lex" says the chart can build a branching lattice behind an option. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestChartLatticeHoldsPerlSegmentation`: with the option on, at every census point perl 5.42.0's segmentation (from `points/`) is one of the lattice's paths. Red, implement, green, commit.
- [ ] Write `TestChartBranchingAcceptsAsLinear`: with the option on, every corpus file the linear run accepts is accepted. Red, implement, green, commit.
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet` with the option off; every key holds. Restore `test/e2e/.perl-version`.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Perl's segmentation is a path of the chart's lattice at every census point (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestChartLatticeHoldsPerlSegmentation$" -v 2>&1 | grep -q -- "--- PASS: TestChartLatticeHoldsPerlSegmentation ("'`)
- [ ] The branching lattice accepts every file the linear one does (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart -count=1 -run "^TestChartBranchingAcceptsAsLinear$" -v 2>&1 | grep -q -- "--- PASS: TestChartBranchingAcceptsAsLinear ("'`)
- [ ] guard: with the option off, the ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)

### Negative Scenarios
- [ ] With the option off the chart's lattice equals `lex.Linear`'s, edge for edge (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestChartLatticeOptionOffIsLinear$" -v 2>&1 | grep -q -- "--- PASS: TestChartLatticeOptionOffIsLinear ("'`)
- [ ] Perl's segmentation check cannot pass on no points: the `points/` directory is non-empty (`sh -c 'test -n "$(ls -A internal/chart/testdata/branching/points 2>/dev/null)"'`)
- [ ] The acceptance comparison cannot pass without the corpus: with `T1_CORPUS` unset it does not report PASS (`sh -c 'grep -q "func TestChartBranchingAcceptsAsLinear(" internal/chart/*_test.go && ! env -u T1_CORPUS go test ./internal/chart -count=1 -run "^TestChartBranchingAcceptsAsLinear$" -v 2>&1 | grep -q -- "--- PASS: TestChartBranchingAcceptsAsLinear ("'`)
- [ ] With the option on, a file with no census point yields a linear lattice: no branch appears where no declaration decides a segmentation (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestChartLatticeOptionOnNoPointsIsLinear$" -v 2>&1 | grep -q -- "--- PASS: TestChartLatticeOptionOnNoPointsIsLinear ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eba9-7882-9d57-3712c4a40a23 -->
## Build the CST type, one reading per node, that outlives its forest

```yaml
title: Build the CST type, one reading per node, that outlives its forest
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb96-708b-88aa-d65fd411c94d
blocks:
- 01a27252-ebc0-7b90-a1c3-68b13109c62a
created: 2026-12-14T02:12:46.633082389Z
updated: 2026-12-25T01:23:00.860021212Z
```

## Prerequisites

- [ ] Define the consumer API's Node interface and the SPPF view over the forest's arrays

## Context

- paths: the API package (from the SPPF issue), its `README.md`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the design's §5.1 ("The CST") and §8 ("Where a CST comes from")

§5.1 and §8. The CST implements the same `Node`. Every node has at most one reading: none only at a G8 node, which is marked unsettled, typed as the join, and opaque to later passes, as a `Hole` is today. It is built from `infer`'s choices over the SPPF (where survivors agree it keeps any one of them). It outlives the forest it came from: the editor keeps one between keystrokes. R4: incremental reparse is not built (after C, only if G3 fails).

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The API package's README describes the CST: one reading per node, unsettled nodes, outliving its forest. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestCSTSatisfiesNode` (the CST and the SPPF both satisfy `Node`, and a walk written against `Node` reads either). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestCSTSatisfiesNode$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestCSTOutlivesForest` (a CST still answers every query after its forest is released). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestCSTOutlivesForest$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestCSTUnsettledNodeHasNoReading` (a node built as unsettled has no reading and carries its mark). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestCSTUnsettledNodeHasNoReading$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestCSTFromChoices` (building a CST from a choice per SPPF node keeps exactly the chosen readings). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run '^TestCSTFromChoices$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Replace the `internal/chart/...` pattern in this issue's criteria with the API package's path (`git zhi issue edit <ref> --body -`).
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The CST and the SPPF both satisfy `Node`, and a walk written against `Node` reads either (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTSatisfiesNode$" -v 2>&1 | grep -q -- "--- PASS: TestCSTSatisfiesNode ("'`)
- [ ] A CST still answers every query after its forest is released (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTOutlivesForest$" -v 2>&1 | grep -q -- "--- PASS: TestCSTOutlivesForest ("'`)
- [ ] A node built as unsettled has no reading and carries its mark (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTUnsettledNodeHasNoReading$" -v 2>&1 | grep -q -- "--- PASS: TestCSTUnsettledNodeHasNoReading ("'`)
- [ ] Building a CST from a choice per SPPF node keeps exactly the chosen readings (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTFromChoices$" -v 2>&1 | grep -q -- "--- PASS: TestCSTFromChoices ("'`)

### Negative Scenarios
- [ ] Building a CST node with two readings is refused with an error (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTRejectsTwoReadings$" -v 2>&1 | grep -q -- "--- PASS: TestCSTRejectsTwoReadings ("'`)
- [ ] A multi-reading SPPF node with no choice given is an error, never a silent pick of its first reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTFromChoicesMissingChoiceErrors$" -v 2>&1 | grep -q -- "--- PASS: TestCSTFromChoicesMissingChoiceErrors ("'`)
- [ ] A choice naming a reading the node does not have is an error, not a panic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTFromChoicesInvalidReadingErrors$" -v 2>&1 | grep -q -- "--- PASS: TestCSTFromChoicesInvalidReadingErrors ("'`)
- [ ] An unsettled node exposes no reading and no children to a walk: it is opaque (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTUnsettledNodeOpaque$" -v 2>&1 | grep -q -- "--- PASS: TestCSTUnsettledNodeOpaque ("'`)
- [ ] A CST answers unchanged after its forest's arrays are overwritten by another parse, so it shares no memory with them (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1 -run "^TestCSTDoesNotAliasForest$" -v 2>&1 | grep -q -- "--- PASS: TestCSTDoesNotAliasForest ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-ec6d-78e2-9e02-901c88ddf693 -->
## Probe every refusal code against perl 5.42.0 and the chart, and commit the probe

```yaml
title: Probe every refusal code against perl 5.42.0 and the chart, and commit the probe
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-ec80-7992-96c2-26e4cf2b8af8
created: 2026-12-14T02:12:46.829382368Z
updated: 2026-12-25T01:23:00.885801128Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `internal/conformance/testdata/refusal-probe.txt` (new, suggested), `internal/conformance/refusal_probe_test.go` (new), `internal/conformance/categories.go` (the code list), `conformance/mdtest/`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/conformance/categories.go`, `internal/conformance/croak.go`

§5.3 A and H-R6. For every refusal code the conformance corpus keys on (`missing_operand` and `ambiguous_sigil` included), probe a minimal input on perl 5.42.0 and on the chart, and record per code: what perl does (compiles, refuses at compile time with its message), what the chart does (accepts, refuses with its code), and the disposition: re-keyed to the chart's code, moved to `infer` as a diagnostic with its code (perl refuses, the chart accepts: `call_arity` and `ref_scalar_slot` at least, for `push();`, `each()`, `f(1)` under `($$)`, `++1` (an lvalue check, N11) and `sref(1)` under `(\$)`), or dropped (the chart accepts and perl agrees). H-R7: every input RD refused where perl refuses must still get a diagnostic after A; the probe names which issue gives it one.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestRefusalProbeCoversEveryCode` (every refusal code has one probe line with perl's behaviour, the chart's and a disposition). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run '^TestRefusalProbeCoversEveryCode$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Run each probe on perl 5.42.0 and the chart; write the record; commit it with the test.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Every refusal code has one probe line with perl's behaviour, the chart's and a disposition (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestRefusalProbeCoversEveryCode$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalProbeCoversEveryCode ("'`)
- [ ] The probe is committed (`test -s internal/conformance/testdata/refusal-probe.txt`)

### Negative Scenarios
- [ ] Every probe line's disposition is re-keyed, moved or dropped; a blank or unknown one fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestRefusalProbeDispositionsKnown$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalProbeDispositionsKnown ("'`)
- [ ] The probe's codes equal the corpus's code list exactly: an extra code fails as a missing one does (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestRefusalProbeCodesMatchCategories$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalProbeCodesMatchCategories ("'`)
- [ ] A code whose input perl refuses and the chart accepts is moved, never dropped (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestRefusalProbeNoDropWherePerlRefuses$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalProbeNoDropWherePerlRefuses ("'`)
- [ ] The probe covers the codes named in the decision and in H-R6 (`sh -c 'for c in missing_operand ambiguous_sigil call_arity ref_scalar_slot; do grep -q "$c" internal/conformance/testdata/refusal-probe.txt || exit 1; done'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a272ea-9fec-7280-9175-f3ba63f6c863 -->
## Put A's start G7 projection to perigrin if tagging every sub projects over 100 ms, and record his ruling

```yaml
title: Put A's start G7 projection to perigrin if tagging every sub projects over 100 ms, and record his ruling
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-eb32-7975-a771-79312845b5c9
created: 2026-12-14T04:58:28.716828765Z
updated: 2026-12-25T01:23:00.912637607Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `docs/assessments/chart-consumer-api/a-start.md`, `docs/assessments/chart-precedence-v2/rulings.md`
- commands: none (a ruling, not code)
- entrypoints: `docs/assessments/chart-consumer-api/a-start.md` (`## F23`, `stop F23:`)

Residual F23, made a stop by this milestone ("G7 over 100 ms after the tags (F23)"); it is not a "To perigrin" residual in the minute, so this issue routes it. If tagging every sub of every loaded module projects G7's one-shot parse of the chalk module over 100 ms, only perigrin can say what A does about it. The loader's work recording every sub a module defines (`01a27252-eb32`) waits for this issue, and with it every later G7-dependent issue, `01a27252-ecb7`'s re-timing among them.

If the record says `stop F23: none`, this issue closes citing that line. Otherwise put the projection, the modules it counts and the cause to perigrin, and record his answer verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A's start: G7 projected over 100 ms` that carries his quoted words (`perigrin: "…"`), on a docs branch, as the earlier entries were. Do not build around the stop, and do not relax G7's bound.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Read `stop F23:` in `docs/assessments/chart-consumer-api/a-start.md`. If `none`, record that in the pull request or issue close note and close.
- [ ] Otherwise send perigrin the projection, the modules and the cause; wait for the ruling; record it verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under `A's start: G7 projected over 100 ms`, heading and `perigrin: "` on one line; commit (documentation only); tell the orchestrator what the ruling changes in A's chain.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The G7 projection holds the bound, or perigrin's ruling on it is recorded (`sh -c 'grep -qx "stop F23: none" docs/assessments/chart-consumer-api/a-start.md || grep -q "A.s start: G7 projected over 100 ms" docs/assessments/chart-precedence-v2/rulings.md'`)

### Negative Scenarios
- [ ] The record holds exactly one `stop F23:` line, so a `none` cannot sit beside a `perigrin` (`sh -c 'test "$(grep -c "^stop F23: " docs/assessments/chart-consumer-api/a-start.md)" -eq 1'`)
- [ ] A ruling entry without perigrin's quoted words, or another stop's entry, does not count: where the stop is not `none`, this stop's own heading carries `perigrin: "` on the same line (`sh -c 'grep -qx "stop F23: none" docs/assessments/chart-consumer-api/a-start.md || grep -qE "A.s start: G7 projected over 100 ms.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)
- [ ] G7's bound is not relaxed around the stop: the milestone still states 100 ms (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -qF "within 100 ms of process start"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb32-7975-a771-79312845b5c9 -->
## Record every sub a module defines, in any package, and each export with the prototype the module gives it

```yaml
title: Record every sub a module defines, in any package, and each export with the prototype the module gives it
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eadc-752b-a333-c78861ad67ac
- 01a27252-eab2-7205-9c46-c1f7a6a1fc65
- 01a272ea-9fec-7280-9175-f3ba63f6c863
blocks:
- 01a27252-eb47-746a-9f8d-c0f6470d1a17
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-14T02:12:46.514881219Z
updated: 2026-12-25T01:23:00.936816186Z
```

## Prerequisites

- [ ] Search @INC in perl's order in the chart's loader, and say Can't locate only where the whole @INC is known
- [ ] Put A's start count of refused inputs and of readings changed by absent imports to perigrin if a stop holds, and record his ruling
- [ ] Put A's start G7 projection to perigrin if tagging every sub projects over 100 ms, and record his ruling

## Context

- paths: `internal/chart/README.md` (`load/`), `internal/chart/load/exports.go`, `internal/chart/load/forest.go`, `internal/chart/load/load.go` (`Facts`), their tests
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/load/exports.go`, `internal/chart/load/load.go` (`Facts`, `ModuleFacts`)

§5.2a. The loader records the subs a module exports, and **every sub it defines, in any package**, since perl reads a qualified name as a call once such a sub exists (on 5.42.0, `Foo::Bar->new` deparses to `'Foo::Bar'->new` before `sub Foo::Bar` is loaded and to `Foo::Bar()->new` after). R-P24: every sub defined transitively, literal glob assignments (`*name = sub {...}`, `*name = \&other`) included, applied from the `use` onward. P5: a module's body runs on first load only, and also under `use M ()`, so its definitions apply even with an empty import list.

An export is a sub with the prototype the module gives it, or the default (a list operator) where it gives none: on 5.42.0, an imported `frob` with no prototype makes `frob "bad", 2` read as `frob('bad', 2)` (L2, "What does Perl do?"). An export the loader cannot detect is a loader gap (the compile-time-forms issue), taken as absent with its diagnostic. `resolve` lifts its qualified-name shortcut from these facts in its own issue.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `load/` section says the loader records every sub a module defines, in any package, and each export's prototype. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLoaderRecordsEverySubAnyPackage` (a module defining `sub Foo::Bar` and `package Baz; sub qux` records both, from the `use` onward). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderRecordsEverySubAnyPackage$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderRecordsGlobAssignedSubs` (literal glob assignments of a sub are recorded as definitions). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderRecordsGlobAssignedSubs$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderTransitiveDefinitions` (subs defined by a module the module loads are recorded). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderTransitiveDefinitions$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderEmptyImportListStillDefines` (`use M ()` records M's definitions and no exports). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderEmptyImportListStillDefines$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderModuleBodyFirstLoadOnly` (a second `use M` adds no definitions the first did not). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderModuleBodyFirstLoadOnly$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderExportDefaultPrototype` (an export with no prototype is a list operator; one with a prototype keeps it, quoting 5.42.0's `frob` case). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderExportDefaultPrototype$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** record only the module's own package; show `TestLoaderRecordsEverySubAnyPackage` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A module defining `sub Foo::Bar` and `package Baz; sub qux` records both, from the `use` onward (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderRecordsEverySubAnyPackage$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderRecordsEverySubAnyPackage ("'`)
- [ ] Literal glob assignments of a sub are recorded as definitions (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderRecordsGlobAssignedSubs$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderRecordsGlobAssignedSubs ("'`)
- [ ] Subs defined by a module the module loads are recorded (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderTransitiveDefinitions$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderTransitiveDefinitions ("'`)
- [ ] `use M ()` records M's definitions and no exports (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderEmptyImportListStillDefines$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderEmptyImportListStillDefines ("'`)
- [ ] A second `use M` adds no definitions the first did not (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderModuleBodyFirstLoadOnly$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderModuleBodyFirstLoadOnly ("'`)
- [ ] An export with no prototype is a list operator; one with a prototype keeps it, quoting 5.42.0's `frob` case (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderExportDefaultPrototype$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderExportDefaultPrototype ("'`)

### Negative Scenarios
- [ ] A second `use M qw(b)` adds export `b`, since `import` runs on every `use`, though the body's definitions are not added again (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderSecondUseAddsExports$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderSecondUseAddsExports ("'`)
- [ ] A forward declaration such as `sub Foo::Bar;` in a module affects a later qualified name as perl 5.42.0 reads it, quoting the Deparse output (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderForwardDeclarationAsPerl$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderForwardDeclarationAsPerl ("'`)
- [ ] A glob assignment inside a sub the module never calls while loading is not recorded as a definition (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUncalledGlobAssignmentNotDefined$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUncalledGlobAssignmentNotDefined ("'`)
- [ ] A glob assignment to a computed name is a loader gap at the `use`, never a recorded sub (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderComputedGlobNameIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderComputedGlobNameIsGap ("'`)
- [ ] An export with an empty prototype reads as a term, so `FOO + 1` is `FOO() + 1`, as perl 5.42.0 reads it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderEmptyPrototypeExportIsTerm$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderEmptyPrototypeExportIsTerm ("'`)
- [ ] A sub a module defines does not apply before the `use` line: `Foo::Bar->new; use M;` keeps the class reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveDefinitionNotBeforeUse$" -v 2>&1 | grep -q -- "--- PASS: TestResolveDefinitionNotBeforeUse ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb47-746a-9f8d-c0f6470d1a17 -->
## Follow perl at use if, experimental, compile-time require and @INC edits, and give every undetectable fact a loader-gap diagnostic at its use

```yaml
title: Follow perl at use if, experimental, compile-time require and @INC edits, and give every undetectable fact a loader-gap diagnostic at its use
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb21-7f54-b749-0b6b72125727
- 01a27252-eb32-7975-a771-79312845b5c9
blocks:
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-14T02:12:46.535801198Z
updated: 2026-12-25T01:23:00.96315654Z
```

## Prerequisites

- [ ] Tag the hint calls a module's import makes on the compiling scope, from its .tpm or its chart parse
- [ ] Record every sub a module defines, in any package, and each export with the prototype the module gives it

## Context

- paths: `internal/chart/README.md` (`load/`), `internal/chart/load/begin.go`, `internal/chart/load/scan.go`, `internal/chart/load/load.go`, their tests
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/load/begin.go`, the design's §5.2a ("Where the loader fails to detect what perl would")

Each case is answered by what perl 5.42.0 does, where it is statically detectable; otherwise it is a loader gap.
- P6: a small evaluator for `experimental.pm` and `use if` conditions perl can decide statically (a constant, a version comparison against the resolved perl, `$] >= ...`); anything else is a gap.
- R-P21 / L-R3: `BEGIN { require M; M->import(...) }`, `no Module` (an `unimport`), `require` and `do FILE` at compile time, and globs assigned in `BEGIN`, each handled as perl does.
- L-R11: `no lib`, `shift @INC` and `push @INC` at compile time change the loader's `@INC` as they change perl's, where computable.
- **The loader gap.** Where the loader fails to detect what perl would (an `import` it cannot tag, an argument computed at `BEGIN` time, a string `eval` at compile time, a call through a variable, a source filter, an `@INC` hook), the facts are taken as absent (perigrin: "Build it as if Unread brings nothing") and the `use` gets a diagnostic naming the gap. A string `eval` at run time brings nothing, as in perl. Never "cannot be known", never both readings kept.

Whether a gap costs an oracle site is measured after `resolve` settles (the loader-gap stop issue).

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `load/` section lists the compile-time forms the loader follows and says what a loader gap is and where its diagnostic sits. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestLoaderUseIfStatic` (`use if $] >= 5.036, ...` and a constant condition are decided as perl decides them). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderUseIfStatic$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderExperimentalEvaluated` (`use experimental 'signatures'` turns on what `experimental.pm` turns on for the resolved perl). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderExperimentalEvaluated$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderBeginRequireImport` (`BEGIN { require M; M->import(...) }` brings what `use M ...` brings). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderBeginRequireImport$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderNoModuleUnimports` (`no Module` applies its `unimport` tags from its position). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderNoModuleUnimports$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderCompileTimeRequireAndDo` (`require` and `do FILE` at compile time load as perl loads them). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderCompileTimeRequireAndDo$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderBeginGlobAssignment` (a glob assigned in `BEGIN` defines the sub from there). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderBeginGlobAssignment$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderINCEditsFollowPerl` (`no lib`, `shift @INC` and `push @INC` change the loader's `@INC` as perl's). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderINCEditsFollowPerl$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLoaderGapDiagnosticAtUse` (an undetectable fact is taken as absent and its `use` carries a diagnostic naming the gap). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run '^TestLoaderGapDiagnosticAtUse$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** keep an undetectable export as present; show `TestLoaderGapDiagnosticAtUse` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `use if $] >= 5.036, ...` and a constant condition are decided as perl decides them (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseIfStatic$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseIfStatic ("'`)
- [ ] `use experimental 'signatures'` turns on what `experimental.pm` turns on for the resolved perl (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderExperimentalEvaluated$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderExperimentalEvaluated ("'`)
- [ ] `BEGIN { require M; M->import(...) }` brings what `use M ...` brings (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderBeginRequireImport$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderBeginRequireImport ("'`)
- [ ] `no Module` applies its `unimport` tags from its position (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderNoModuleUnimports$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderNoModuleUnimports ("'`)
- [ ] `require` and `do FILE` at compile time load as perl loads them (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderCompileTimeRequireAndDo$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderCompileTimeRequireAndDo ("'`)
- [ ] A glob assigned in `BEGIN` defines the sub from there (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderBeginGlobAssignment$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderBeginGlobAssignment ("'`)
- [ ] `no lib`, `shift @INC` and `push @INC` change the loader's `@INC` as perl's (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderINCEditsFollowPerl$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderINCEditsFollowPerl ("'`)
- [ ] An undetectable fact is taken as absent and its `use` carries a diagnostic naming the gap (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderGapDiagnosticAtUse$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderGapDiagnosticAtUse ("'`)

### Negative Scenarios
- [ ] A `use if` whose condition the loader cannot decide statically is a loader gap at the `use`, its module's facts taken as absent (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseIfDynamicIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseIfDynamicIsGap ("'`)
- [ ] `use if 0, 'Missing::Module'` loads nothing and reports no Can't locate, as perl 5.42.0 does (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderUseIfFalseLoadsNothing$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderUseIfFalseLoadsNothing ("'`)
- [ ] A string `eval` at run time brings nothing and gives no loader-gap diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderRuntimeStringEvalNotGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderRuntimeStringEvalNotGap ("'`)
- [ ] A `require` inside a sub body loads nothing at compile time and reports no Can't locate, even for a missing module (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderRequireInSubNotCompileTime$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderRequireInSubNotCompileTime ("'`)
- [ ] `no Missing::Module` with the whole @INC known is perl's Can't locate at the `no` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderNoMissingModuleCantLocate$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderNoMissingModuleCantLocate ("'`)
- [ ] A source filter is a loader gap at its `use`, and the rest of the file is read as written (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderSourceFilterIsGap$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderSourceFilterIsGap ("'`)
- [ ] A glob assigned in `BEGIN` applies from the end of that `BEGIN` block, not before it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/load -count=1 -run "^TestLoaderBeginGlobAppliesAfterBlock$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderBeginGlobAppliesAfterBlock ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a272ea-a242-761b-a1e1-41d63f678849 -->
## Put A's start chart-accepted-perl-refused figure to perigrin if two-way maybe raises it, and record his ruling

```yaml
title: Put A's start chart-accepted-perl-refused figure to perigrin if two-way maybe raises it, and record his ruling
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
blocks:
- 01a27252-eb5c-704d-a0cf-698213bae990
created: 2026-12-14T04:58:29.31417437Z
updated: 2026-12-25T01:23:00.989981109Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop

## Context

- paths: `docs/assessments/chart-consumer-api/a-start.md`, `docs/assessments/chart-precedence-v2/rulings.md`, `internal/chart/testdata/ratchet/baseline.txt` (read)
- commands: none (a ruling, not code)
- entrypoints: `docs/assessments/chart-consumer-api/a-start.md` (`## K-R2`, `stop K-R2:`)

Residual K-R2 (from "To A's refinement"), made a stop by this milestone: `chart-accepted-perl-refused` is lower-better, so a rise under two-way "maybe" goes to perigrin with its cause. It is not a "To perigrin" residual in the minute, so this issue routes it. The lexer's two-way "maybe" (`01a27252-eb5c`) waits for this issue.

If the record says `stop K-R2: none`, this issue closes citing that line. Otherwise put the figure against the committed 223, the inputs it adds and their causes to perigrin, and record his answer verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A's start: chart-accepted-perl-refused rise` that carries his quoted words (`perigrin: "…"`), on a docs branch, as the earlier entries were. An older entry that merely names the metric is not this ruling. Do not build around the stop, and do not raise the baseline here.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Read `stop K-R2:` in `docs/assessments/chart-consumer-api/a-start.md`. If `none`, record that in the pull request or issue close note and close.
- [ ] Otherwise send perigrin the figure, the inputs it adds and their causes; wait for the ruling; record it verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under `A's start: chart-accepted-perl-refused rise`, heading and `perigrin: "` on one line; commit (documentation only); tell the orchestrator what the ruling changes in A's chain.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The start figure does not rise, or perigrin's ruling on the rise is recorded (`sh -c 'grep -qx "stop K-R2: none" docs/assessments/chart-consumer-api/a-start.md || grep -q "A.s start: chart-accepted-perl-refused rise" docs/assessments/chart-precedence-v2/rulings.md'`)

### Negative Scenarios
- [ ] The record holds exactly one `stop K-R2:` line, so a `none` cannot sit beside a `perigrin` (`sh -c 'test "$(grep -c "^stop K-R2: " docs/assessments/chart-consumer-api/a-start.md)" -eq 1'`)
- [ ] A ruling entry without perigrin's quoted words, or an older entry that names the metric, does not count: where the stop is not `none`, this stop's own heading carries `perigrin: "` on the same line (`sh -c 'grep -qx "stop K-R2: none" docs/assessments/chart-consumer-api/a-start.md || grep -qE "A.s start: chart-accepted-perl-refused rise.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)
- [ ] The baseline is not raised around the stop: `chart-accepted-perl-refused` stays at or below 223 unless this ruling is recorded (`sh -c 'awk "\$2 == \"chart-accepted-perl-refused\" { f = 1; if (\$3 > 223) bad = 1 } END { exit bad || !f }" internal/chart/testdata/ratchet/baseline.txt || grep -qE "A.s start: chart-accepted-perl-refused rise.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb5c-704d-a0cf-698213bae990 -->
## Mark a hint the lexer cannot read as maybe in both directions, and emit both readings of every token a maybe feature decides

```yaml
title: Mark a hint the lexer cannot read as maybe in both directions, and emit both readings of every token a maybe feature decides
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ea8d-760e-8946-74d9521038f5
- 01a27252-eaa1-7aa7-9679-805c8eb1b584
- 01a272ea-a242-761b-a1e1-41d63f678849
blocks:
- 01a27252-eb70-7b61-9d55-e220b1453152
created: 2026-12-14T02:12:46.556818537Z
updated: 2026-12-25T01:23:01.016602732Z
```

## Prerequisites

- [ ] Take A's start measurements, and stop for perigrin where a figure trips a stop
- [ ] Put A's start oracle-exact figure to perigrin if it falls below 8,524, and record his ruling
- [ ] Put A's start chart-accepted-perl-refused figure to perigrin if two-way maybe raises it, and record his ruling

## Context

- paths: `internal/chart/README.md` (`lex/`), `internal/chart/lex/lex.go` (`featuresAfter`, `mayBeOn`, `Features`), `internal/chart/lex/stream.go` (`FeaturesAt`), `internal/chart/lex/lex_test.go`, `internal/chart/lex/map_test.go`, `internal/chart/forest/resolve.go` (readers of `fs.Maybe`), `internal/chart/port_feature_words_test.go`, `internal/chart/port_classes_test.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/lex/lex.go` (`featuresAfter`, `mayBeOn`), every `FeaturesAt` reader (`git grep -n FeaturesAt -- internal/chart`)

§5.2a. Nothing is injected into the lexer mid-lex and nothing is re-lexed. "Maybe" runs both ways: a hint that may turn a feature off is marked "maybe" as one that may turn it on is (N10: represent "maybe off"). While a feature is "maybe", the lexer emits both readings of every token it decides by that feature, `isa` and `class` included, so the shortcut that decides them from `On` alone is lifted. P7: the lexer also tracks `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator` and `utf8`. Audit every `FeaturesAt` reader (`hashScopes` among them) for "maybe off". N11: `class` "both readings" is a maybe-stash note or an unconditional add, the builder's choice, stated in the code; `++1` is an lvalue check and belongs to the refusal-code work.

The lexer change alone widens the forest. That is safe for G1's `oracle-wrong` (it counts committed wrong readings) but can lower `oracle-exact` until `resolve` settles the new maybes, so this lands close to the `resolve` issue and the ratchet is read after each. K-R2: `chart-accepted-perl-refused` is lower-better; a rise goes to perigrin with its cause.

**Tests this change moves.** The builder lists them from a dry run before applying: expected are `port_feature_words_test.go` and `port_classes_test.go` cases that pin one reading of `isa` or `class` decided from `On`, and lexer tests on `featuresAfter`.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `lex/` section says "maybe" runs both ways, which features the lexer tracks, and that a maybe feature's tokens are emitted in both readings. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestFeaturesMaybeOff` (a hint that may turn a feature off marks it maybe, not off). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run '^TestFeaturesMaybeOff$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLexBothReadingsUnderMaybeIsa` (under maybe `isa`, `$x isa Foo` is emitted as both the infix and the word). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run '^TestLexBothReadingsUnderMaybeIsa$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLexBothReadingsUnderMaybeClass` (under maybe `class`, `class Foo` is emitted in both readings). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run '^TestLexBothReadingsUnderMaybeClass$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestLexTracksFeaturesP7` (`indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator` and `utf8` are tracked on, off and maybe). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run '^TestLexTracksFeaturesP7$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestFeaturesAtReadersHandleMaybeOff` (every `FeaturesAt` reader, `hashScopes` among them, reads maybe-off as neither on nor off). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run '^TestFeaturesAtReadersHandleMaybeOff$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Run the oracle mode; restore `test/e2e/.perl-version`; record `oracle-wrong` (must be 0), `oracle-exact-chart` and `chart-accepted-perl-refused` in the pull request, and send a rise in the last to perigrin with its cause (K-R2). A rise does not enter the baseline until his ruling is recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A: chart-accepted-perl-refused rise` that carries his quoted words (`perigrin: "…"`), as the R2 ruling's entry (`01a27252-eaa1`) does; tell the orchestrator.
- [ ] **Mutation proof:** decide `isa` from `On` again; show `TestLexBothReadingsUnderMaybeIsa` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A hint that may turn a feature off marks it maybe, not off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestFeaturesMaybeOff$" -v 2>&1 | grep -q -- "--- PASS: TestFeaturesMaybeOff ("'`)
- [ ] Under maybe `isa`, `$x isa Foo` is emitted as both the infix and the word (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexBothReadingsUnderMaybeIsa$" -v 2>&1 | grep -q -- "--- PASS: TestLexBothReadingsUnderMaybeIsa ("'`)
- [ ] Under maybe `class`, `class Foo` is emitted in both readings (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexBothReadingsUnderMaybeClass$" -v 2>&1 | grep -q -- "--- PASS: TestLexBothReadingsUnderMaybeClass ("'`)
- [ ] `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator` and `utf8` are tracked on, off and maybe (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexTracksFeaturesP7$" -v 2>&1 | grep -q -- "--- PASS: TestLexTracksFeaturesP7 ("'`)
- [ ] Every `FeaturesAt` reader, `hashScopes` among them, reads maybe-off as neither on nor off (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestFeaturesAtReadersHandleMaybeOff$" -v 2>&1 | grep -q -- "--- PASS: TestFeaturesAtReadersHandleMaybeOff ("'`)
- [ ] `oracle-wrong` stays 0 for the chart (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)

### Negative Scenarios
- [ ] A `use` of a quiet pragma such as `strict` or `warnings` leaves no feature maybe, so the forest does not widen (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestFeaturesQuietPragmaNoMaybe$" -v 2>&1 | grep -q -- "--- PASS: TestFeaturesQuietPragmaNoMaybe ("'`)
- [ ] A maybe set by a `use` inside a block ends at that block's `}`; after it the feature is back to its earlier state (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestFeaturesMaybeEndsAtBlock$" -v 2>&1 | grep -q -- "--- PASS: TestFeaturesMaybeEndsAtBlock ("'`)
- [ ] With `isa` known on, `$x isa Foo` is emitted as the infix only: no spurious second reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexOneReadingWhenFeatureKnown$" -v 2>&1 | grep -q -- "--- PASS: TestLexOneReadingWhenFeatureKnown ("'`)
- [ ] After `use v5.36`, a `use M` that may turn `say` off makes `say "x"` emit both readings (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/lex -count=1 -run "^TestLexBothReadingsUnderMaybeOffSay$" -v 2>&1 | grep -q -- "--- PASS: TestLexBothReadingsUnderMaybeOffSay ("'`)
- [ ] `chart-accepted-perl-refused` is not above its committed 223 in the baseline unless perigrin's ruling on the rise is recorded under a heading this milestone writes (`A's start: chart-accepted-perl-refused rise` or `A: chart-accepted-perl-refused rise`) with his quoted words on the same line; an older entry that merely names the metric does not count (`sh -c 'awk "\$2 == \"chart-accepted-perl-refused\" { f = 1; if (\$3 > 223) bad = 1 } END { exit bad || !f }" internal/chart/testdata/ratchet/baseline.txt || grep -qE "A(.s start)?: chart-accepted-perl-refused rise.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-eb70-7b61-9d55-e220b1453152 -->
## Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname

```yaml
title: Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb21-7f54-b749-0b6b72125727
- 01a27252-eb32-7975-a771-79312845b5c9
- 01a27252-eb47-746a-9f8d-c0f6470d1a17
- 01a2612a-1aa9-7673-88b0-c172b73f7e4a
- 01a27252-eb5c-704d-a0cf-698213bae990
- 01a2678e-dd0e-71d3-9bdf-7337a2d3838e
blocks:
- 01a24d84-bed5-75d4-9287-0cfad16c6574
- 01a27252-eac8-7a96-9dbd-703971990d36
- 01a27252-ebc0-7b90-a1c3-68b13109c62a
- 01a27252-ecb7-7d24-b556-c7dfdf954cbb
created: 2026-12-14T02:12:46.576733206Z
updated: 2026-12-25T01:23:01.048654683Z
```

## Prerequisites

- [ ] Tag the hint calls a module's import makes on the compiling scope, from its .tpm or its chart parse
- [ ] Record every sub a module defines, in any package, and each export with the prototype the module gives it
- [ ] Follow perl at use if, experimental, compile-time require and @INC edits, and give every undetectable fact a loader-gap diagnostic at its use
- [ ] Read use subs in the chart's loader, so a predeclared sub is a list operator from the end of the use
- [ ] Mark a hint the lexer cannot read as maybe in both directions, and emit both readings of every token a maybe feature decides
- [ ] End a lexical hint, a lexical export and a library operator at the enclosing scope, and at a no naming the module

## Context

- paths: `internal/chart/README.md` (`forest/`), `internal/chart/forest/resolve.go`, `internal/chart/forest/resolve_test.go`, `internal/chart/forest/facts.go` (`SubjectFacts`), `internal/chart/testdata/ratchet/baseline.txt`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/forest/resolve.go` (every `fs.Maybe` reader, the qualified-name shortcut, `subname`)

§5.2a and §8 ("The chart's `resolve` stays"). After loading, each module's hint tags settle every `fs.Maybe` in `resolve`, over the hint's span (from the end of the `use` to the end of its enclosing block; the scope issue gives the span). Where the loader could not detect a fact, it is settled as absent (the loader's gap diagnostic already sits at the `use`). `infer` never chooses a fact: every site that rests on one fact gets the same answer here, once.

Also here:
- C10 / H-R3 / J-R2: settle `subname ::= BAREWORD | PRIVATEREF` in `resolve`.
- N16 / J-R13 and §5.2a: lift the shortcut that keeps every reading of a qualified name; a qualified name is a call once the loader records a sub of that name before the site (on 5.42.0, `Foo::Bar->new` reads `'Foo::Bar'->new` before `sub Foo::Bar` is loaded and `Foo::Bar()->new` after).
- R-P15: "before the site" counts files compiled earlier into the same package.
- I-R7: re-measure §5.2's 2,275 multi-reading chalk sites after settling (from chalk's root, `-Ilib`); report in the pull request and append to the start record's `## I-R7`.

G1 holds throughout: `oracle-wrong` 0, and `oracle-exact-chart` not below 8,524. If it falls below, that is P1's stop condition: report to the orchestrator and perigrin rather than re-base.

**Tests this change moves.** The builder lists them from a dry run: expected are `resolve_test.go` cases pinning every reading of a qualified name or of `subname`, the oracle's `chart` lines, and any `port_*_test.go` case that kept a maybe feature's reading unsettled.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The `forest/` section says `resolve` settles each maybe from the loader's tags, or as absent where a fact was not detected, and settles qualified names and `subname`. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestResolveSettlesMaybeFromTags` (a maybe feature after `use M` is settled on or off by M's tag over the hint's span). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestResolveSettlesMaybeFromTags$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestResolveUndetectedFactAbsent` (a fact the loader could not detect is settled as absent). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestResolveUndetectedFactAbsent$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestResolveQualifiedNameSubness` (`Foo::Bar->new` keeps only the call reading once a loaded module defines `Foo::Bar`, and only the class reading before). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestResolveQualifiedNameSubness$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestResolveSubnameSettled` (`subname ::= BAREWORD | PRIVATEREF` is settled to one reading). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestResolveSubnameSettled$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestResolveEarlierFileSamePackage` (a sub compiled earlier into the same package from another file counts as before the site). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run '^TestResolveEarlierFileSamePackage$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Run the oracle mode and `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`; restore `test/e2e/.perl-version`; record the figures and the I-R7 re-measure.
- [ ] **Mutation proof:** ignore the tags and keep every maybe; show `TestResolveSettlesMaybeFromTags` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A maybe feature after `use M` is settled on or off by M's tag over the hint's span (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveSettlesMaybeFromTags$" -v 2>&1 | grep -q -- "--- PASS: TestResolveSettlesMaybeFromTags ("'`)
- [ ] A fact the loader could not detect is settled as absent (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveUndetectedFactAbsent$" -v 2>&1 | grep -q -- "--- PASS: TestResolveUndetectedFactAbsent ("'`)
- [ ] `Foo::Bar->new` keeps only the call reading once a loaded module defines `Foo::Bar`, and only the class reading before (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveQualifiedNameSubness$" -v 2>&1 | grep -q -- "--- PASS: TestResolveQualifiedNameSubness ("'`)
- [ ] `subname ::= BAREWORD | PRIVATEREF` is settled to one reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveSubnameSettled$" -v 2>&1 | grep -q -- "--- PASS: TestResolveSubnameSettled ("'`)
- [ ] A sub compiled earlier into the same package from another file counts as before the site (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveEarlierFileSamePackage$" -v 2>&1 | grep -q -- "--- PASS: TestResolveEarlierFileSamePackage ("'`)
- [ ] The ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)

### Negative Scenarios
- [ ] A hint tag from a `use` inside a block does not settle maybes after that block's `}` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveTagSettlesOnlyOverHintSpan$" -v 2>&1 | grep -q -- "--- PASS: TestResolveTagSettlesOnlyOverHintSpan ("'`)
- [ ] A package export from a `use` inside a block still settles sites after the block, in that package (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolvePackageExportSettlesPastBlock$" -v 2>&1 | grep -q -- "--- PASS: TestResolvePackageExportSettlesPastBlock ("'`)
- [ ] A site resting on a fact the loader could not detect keeps exactly one reading, never both (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveGapFactKeepsOneReading$" -v 2>&1 | grep -q -- "--- PASS: TestResolveGapFactKeepsOneReading ("'`)
- [ ] Two sites resting on one fact settle the same way: the fact is settled once, not per site (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveSameFactSameAnswerEverySite$" -v 2>&1 | grep -q -- "--- PASS: TestResolveSameFactSameAnswerEverySite ("'`)
- [ ] `Foo::Bar->new; sub Foo::Bar {}` keeps the class reading: a later definition in the file does not count (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveQualifiedNameDefinedLaterInFile$" -v 2>&1 | grep -q -- "--- PASS: TestResolveQualifiedNameDefinedLaterInFile ("'`)
- [ ] A sub compiled earlier into a different package does not count as before the site (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestResolveEarlierFileOtherPackageDoesNotCount$" -v 2>&1 | grep -q -- "--- PASS: TestResolveEarlierFileOtherPackageDoesNotCount ("'`)
- [ ] `oracle-wrong` stays 0 for the chart after settling (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)
- [ ] The baseline's `oracle-exact-chart` is not below 8,524 after settling (`awk '$2 == "oracle-exact-chart" { f = 1; if ($3 < 8524) bad = 1 } END { exit bad || !f }' internal/chart/testdata/ratchet/baseline.txt`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a24d84-bed5-75d4-9287-0cfad16c6574 -->
## Decide each branch point by the declaration and features in force, in compile order: the fix-up

```yaml
title: "Decide each branch point by the declaration and features in force, in compile order: the fix-up"
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-bebf-77f6-a54e-80dd3b05b5b6
- 01a27252-eb70-7b61-9d55-e220b1453152
blocks:
- 01a24d84-bf19-7062-aa9d-391a7afa75f9
- 01a27252-ecb7-7d24-b556-c7dfdf954cbb
created: 2026-12-06T22:41:14.965125605Z
updated: 2026-12-25T01:23:01.083717094Z
```

## Prerequisites

- [ ] Build the chart's branching lattice from the lexer's mode, behind a chart option
- [ ] Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname
- [x] chart-m1a-declarations' prerequisites (scope swap, compile-time BEGIN effects, verdict reading, close): done or cancelled

## Context

- paths: `internal/chart/README.md`, `internal/chart/load/` (read: the loader's tags), `internal/chart/forest/fixup.go` (new), `internal/chart/forest/fixup_test.go` (new), `internal/chart/forest/resolve.go`, the chart's parse entry point (turns the branching option on), `internal/chart/port_*_test.go` (where the undeclared default moves them), `internal/chart/testdata/ratchet/baseline.txt`, `internal/chart/cmd/g7/main.go`, `internal/chart/cmd/g7/main_test.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/forest/resolve.go` (the port of `yyl_just_a_word` and `intuit_method`), `internal/chart/load/`, `internal/chart/testdata/branching/constructs.txt`, `docs/assessments/chart-m1a-declarations/assess/r4-architecture.md` (A14), `r4-fresh4.md` (H5), `r4-fresh2.md` (F11), `r4-fresh3.md` (G14), `r4-direction.md` (D24)

**In chart-consumer-api-a.** Absorbed, re-scoped, by the consumer-API decision (§5.4, §5.2, §5.2a). The fix-up reads **the loader's tags**: each module's exports with their prototypes, every sub it defines in any package, and its hints, applied from the `use` onward; where the loader could not detect a fact, the fact is **taken as absent**, and the loader's gap diagnostic sits at its source, the `use` (perigrin: "Build it as if Unread brings nothing"; "We can't 'keep both' since one reading is nonexistent"). Nothing is marked and no site is "cannot be known": the design supersedes M1a's keep-both-and-mark. This answers R3 (`bed5` stands). The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

**The join.** §4.2 of the M1a declarations design, perigrin: "Adopt branching + fix-up (Recommended)". After loading, the fix-up applies each declaration from its position (§5.5) and keeps the branch perl's compile order gives. It reads the loader's positional declarations (with package, G4) and the features in force.

**The rule per construct (orchestrator's call, refinement; G11 / H1 / K16 / F8 / D20).** From `constructs.txt`, verified on perl 5.42.0 by the census:
- `{` is decided by the declaration's **prototype**: a leading `&` keeps the block; otherwise toke.c's look-ahead decides as for a declared sub (a hash). For an **undeclared** word, `{` is decided by the **features** in force: under `indirect`, the block (indirect object); without it, perl refuses. So the fix-up reads features as well as declarations.
- A library's `:infix` word (§5.4: a `.tpm`-declared word reaching resolve through `forest.Scope` from its position) decides a segmentation through this fix-up like any declaration, by `constructs.txt`'s row for it. `TestFixupPerConstructRule` covers that row as it covers the others: where the census disposes it as not branched, no branch point arises at the word.
- `&`, `/`, `<`, `%`, `<<` and the other branched rows (K18's `*`, `.5`, `x`, `//`, `-e`, `[`, `<$fh>`, the handle slot, as the table disposes them): a declared word by its prototype; an undeclared word as `()` reads, an operator following.

**The default flips (orchestrator's call, refinement; G12 / H3 / F9).** An undeclared word's default flips from term to operator, so `foo / 25` reads division as perl 5.42.0 does, and T1 `fcntl_accmode.t`'s `O_RDONLY & O_ACCMODE` reads bitwise-and.

**Compile order (H5 / F11 / G14 / D24).** Points are decided in position order, interleaved with loading: a `use`, a `sub` or a pragma on a discarded branch does not apply, and a module named only on a dead branch is not loaded. A nested point is decided within its kept parent branch. A branch that reached the bound or end of file unrejoined is decided by the same rule; nothing is marked.

**Own declarations (G14 / D24; decomposer's reading, chain-review to confirm).** The file's own `sub NAME` and `use constant` keep deciding in the lexer as they do today (`subs`, `constSubs` in `proto.go`): they are positional already, so no branch point arises for a name the lexer holds, and that is "decided by the declaration in force at its position".

**One port (A14 / G13 / D25, first half).** The fix-up is resolve's lookup applied to branches, not a second port of `yyl_just_a_word`: it calls the function resolve uses. Choosing among readings no declaration decides is `infer`'s (§5.2), never the fix-up's.

**Tests this change moves.** The builder lists them from a dry run before applying: expected are the `port_*_test.go` cases pinning today's term-after-undeclared-word reading, `TestResolve*` cases that read an undeclared word before `/`, `&`, `%`, `<`, `<<`, the tdt keys, and the oracle's `chart` lines. A red test off the list is reported.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** Add "The fix-up" to the forest section: the rule per construct, compile order, features, own declarations, one port. Correct the lines saying the lexer reads a term after any undeclared word. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write, red: `TestFixupPerConstructRule` (table-driven from `constructs.txt`), `TestFixupIndirectFeature` (undeclared `foo { 1 }` with and without `indirect`), `TestFixupBracePrototype` (`(&@)` block, `($)` hash), `TestFixupImportedConstantBitAnd` (`fcntl_accmode.t`), `TestFixupCompileOrderDiscardedBranch` (perl 5.42.0: `foo / 25; use M; 1 / 2;`), `TestFixupNestedPoints`, `TestFixupUsesResolveLookup`, `TestFixupUndetectedFactTakenAbsent` (an export the loader could not detect is absent at the point, and the `use` carries the loader's gap diagnostic) (the fix-up's decision equals resolve's lookup at the same byte for every census point).
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestG7ReportsBranchingOption` (`cmd/g7`): `cmd/g7` prints `branching=on` or `branching=off` from the options it passes to the entry point, never a fixed value, so the G7 record reads the option this issue turns on. Red, implement, green, commit.
- [ ] Implement; turn the branching option on; rewrite the moved tests with perl 5.42.0's reading quoted. Green. Commit test changes with their reasons.
- [ ] Run the oracle mode and `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, restoring `test/e2e/.perl-version`. `oracle-wrong` stays 0 and `oracle-exact-chart` stays at or above 8,524; either off its bar is a stop to perigrin, reported with sites and causes.
- [ ] **Mutation proof:** decide `{` by empty-or-not; show `TestFixupBracePrototype` red; apply a discarded branch's `use`; show `TestFixupCompileOrderDiscardedBranch` red; revert.
- [ ] **Docs (technical writer).** The umbrella's §4.2 line "Declarations must reach the lexer as well as resolve" is superseded in mechanism here (nothing is injected into the lexer; the fix-up decides after loading), and its §4.3 "Interleaved lexing" is not what this is (A16, H7, D25). Do not edit `docs/plans/2026-12-06-chart-replaces-rd-design.md`: it is accepted and frozen, superseded or amended, never edited. Name both texts under `docs/assessments/` and not in the README: "The fix-up" in the README describes the mechanism as it is, in present tense, and cites no § reference. A's README close-out rewrites the section whole.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Each branched construct is decided by perl 5.42.0's rule for its declaration state (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupPerConstructRule$" -v 2>&1 | grep -q -- "--- PASS: TestFixupPerConstructRule ("'`)
- [ ] An undeclared word before `{` is decided by the `indirect` feature in force (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupIndirectFeature$" -v 2>&1 | grep -q -- "--- PASS: TestFixupIndirectFeature ("'`)
- [ ] A declared word before `{` is decided by its prototype's leading `&` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupBracePrototype$" -v 2>&1 | grep -q -- "--- PASS: TestFixupBracePrototype ("'`)
- [ ] An imported constant before `&` reads bitwise-and (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupImportedConstantBitAnd$" -v 2>&1 | grep -q -- "--- PASS: TestFixupImportedConstantBitAnd ("'`)
- [ ] A declaration on a discarded branch does not apply (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupCompileOrderDiscardedBranch$" -v 2>&1 | grep -q -- "--- PASS: TestFixupCompileOrderDiscardedBranch ("'`)
- [ ] Nested points are decided within their kept branch (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupNestedPoints$" -v 2>&1 | grep -q -- "--- PASS: TestFixupNestedPoints ("'`)
- [ ] The fix-up is resolve's lookup, not a second port (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupUsesResolveLookup$" -v 2>&1 | grep -q -- "--- PASS: TestFixupUsesResolveLookup ("'`)
- [ ] `cmd/g7` reports the branching option from the options it passes to the entry point (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/g7 -count=1 -run "^TestG7ReportsBranchingOption$" -v 2>&1 | grep -q -- "--- PASS: TestG7ReportsBranchingOption ("'`)
- [ ] `oracle-wrong` is 0 for the chart under both scopes (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 3 }" "$f"'`)

- [ ] An undetected fact is taken as absent, with the diagnostic at its `use`, never marked (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupUndetectedFactTakenAbsent$" -v 2>&1 | grep -q -- "--- PASS: TestFixupUndetectedFactTakenAbsent ("'`)
- [ ] The ratchet holds its baseline (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)

### Negative Scenarios
- [ ] A declaration later in the file does not decide an earlier point (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupLaterDeclarationDoesNotApply$" -v 2>&1 | grep -q -- "--- PASS: TestFixupLaterDeclarationDoesNotApply ("'`)
- [ ] A declaration in another package does not decide a point in this one (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupOtherPackageDeclarationDoesNotApply$" -v 2>&1 | grep -q -- "--- PASS: TestFixupOtherPackageDeclarationDoesNotApply ("'`)
- [ ] A `use` inside the kept branch applies from its end (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupUseInsideKeptBranchApplies$" -v 2>&1 | grep -q -- "--- PASS: TestFixupUseInsideKeptBranchApplies ("'`)
- [ ] A lexical `my sub foo` decides points in its scope and stops at its block's `}` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupLexicalSubScoped$" -v 2>&1 | grep -q -- "--- PASS: TestFixupLexicalSubScoped ("'`)
- [ ] A decided point keeps exactly one branch (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupDecidedPointKeepsOneBranch$" -v 2>&1 | grep -q -- "--- PASS: TestFixupDecidedPointKeepsOneBranch ("'`)
- [ ] RD is untouched by turning the chart's option on (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/lexer/ ./internal/parse/ -count=1`)
- [ ] A module named only by a `use` on a discarded branch is not loaded: no Can't locate and no loader-gap diagnostic for it, even when it does not exist (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupDiscardedBranchModuleNotLoaded$" -v 2>&1 | grep -q -- "--- PASS: TestFixupDiscardedBranchModuleNotLoaded ("'`)
- [ ] Where the loader could not detect a fact, the point keeps exactly one branch, the one perl takes with the fact absent, never both (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupGapFactKeepsOneBranch$" -v 2>&1 | grep -q -- "--- PASS: TestFixupGapFactKeepsOneBranch ("'`)
- [ ] An export the loader tagged with an `&` prototype keeps the block reading of a following brace; the same export tagged without a prototype reads a hash, as perl 5.42.0 does (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -count=1 -run "^TestFixupImportedPrototypeDecidesBrace$" -v 2>&1 | grep -q -- "--- PASS: TestFixupImportedPrototypeDecidesBrace ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost. Blockers in finished milestones are left out: `01a24d84-bddd-75bb`, `01a24d84-bd83-7d78`, `01a24dbb-008b-79b3`, `01a24dbb-00c0-78b3`.

<!-- zhi:issue 01a24d84-bf19-7062-aa9d-391a7afa75f9 -->
## Add the branching checks: branch points, perl's segmentation against the kept branch, and lexer-rooted not growing

```yaml
title: "Add the branching checks: branch points, perl's segmentation against the kept branch, and lexer-rooted not growing"
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-bed5-75d4-9287-0cfad16c6574
blocks:
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-06T22:41:15.033593263Z
updated: 2026-12-25T01:23:01.111190986Z
```

## Prerequisites

- [ ] Decide each branch point by the declaration and features in force, in compile order: the fix-up

## Context

- paths: `internal/chart/README.md` (output contract), `internal/chart/cmd/ratchet/tdt.go`, `internal/chart/cmd/ratchet/main.go` (`keys`), `internal/chart/cmd/ratchet/tdt_test.go`, `internal/chart/testdata/ratchet/baseline.txt`, `internal/chart/testdata/tdt/lexer-rooted.txt`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/cmd/ratchet/tdt.go` (`measureTDT`), `internal/chart/testdata/tdt/lexer-rooted.txt`, `docs/assessments/chart-m1a-declarations/assess/r4-direction.md` (D23)

**In chart-consumer-api-a.** Absorbed, re-scoped (§5.4): nothing is marked under this design, so there is no `tdt-branch-marked`. The milestone's "Conventions that bind every issue" (chart-consumer-api-a) apply.

**D23:** the two branching anti-goals have no check. Use the tdt keys (and D3's remedy):
- `tdt-branch-points`: branch points over the captures (reported);
- `tdt-branch-miss`: decided points where perl's `-DT` segmentation differs from the kept branch (gated at 0);
- `tdt-branch-absent`: points where perl's segmentation is on no branch (gated at 0);
- `lexer-rooted.txt` does not grow from `100d59c8`'s 122 lines.

New keys follow `main.go`'s convention, each added under a ruling: put the set to perigrin once ("Rule them in"), together with the G1a keys if both are ready, and cite his answer in the `keys` comment.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason; mutation proofs for pinned properties; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Put the key set to perigrin; record his answer.
- [ ] **README first.** The output contract names the three keys and the `lexer-rooted.txt` rule. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Write `TestTDTBranchKeys` (`cmd/ratchet`): on a fixture with one decided point, one miss and one absent point, `tdt-branch-points` reads 3, `tdt-branch-miss` 1 and `tdt-branch-absent` 1. Red, implement, green. Commit.
- [ ] Write `TestLexerRootedDoesNotGrow`: the file has at most as many lines as at `100d59c8`. Red, then green (check first whether the fix-up shrank it, and remove entries it fixed, each with its reason). Commit.
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, restore `test/e2e/.perl-version`, add the keys to the baseline with the reason. A miss or an absence above 0 is a stop to perigrin.
- [ ] **Mutation proof:** make the fix-up keep the wrong branch at one point; show `tdt-branch-miss` 1; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The branch keys count points, misses and absences (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestTDTBranchKeys$" -v 2>&1 | grep -q -- "--- PASS: TestTDTBranchKeys ("'`)
- [ ] `lexer-rooted.txt` does not grow (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestLexerRootedDoesNotGrow$" -v 2>&1 | grep -q -- "--- PASS: TestLexerRootedDoesNotGrow ("'`)
- [ ] Perl's segmentation equals the kept branch at every decided point, and is on a branch at every point (`sh -c 'grep -qx "chart-ratchet: tdt-branch-miss 0" internal/chart/testdata/ratchet/baseline.txt && grep -qx "chart-ratchet: tdt-branch-absent 0" internal/chart/testdata/ratchet/baseline.txt'`)

### Negative Scenarios
- [ ] The miss gate cannot pass on zero points: `tdt-branch-points` in the baseline is positive (`sh -c 'awk "\$2 == \"tdt-branch-points\" { f = 1; if (\$3 <= 0) bad = 1 } END { exit bad || !f }" internal/chart/testdata/ratchet/baseline.txt'`)
- [ ] `lexer-rooted.txt` holds at most `100d59c8`'s 122 lines (`sh -c 'test $(wc -l < internal/chart/testdata/tdt/lexer-rooted.txt) -le 122'`)
- [ ] A point where perl's segmentation is on no branch counts as absent, not as a miss or as nothing (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestTDTBranchAbsentCounted$" -v 2>&1 | grep -q -- "--- PASS: TestTDTBranchAbsentCounted ("'`)
- [ ] The re-scoped key set has no marked-site key: the baseline carries no `tdt-branch-marked` (`sh -c '! grep -q "tdt-branch-marked" internal/chart/testdata/ratchet/baseline.txt'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-eac8-7a96-9dbd-703971990d36 -->
## Measure whether a loader gap A cannot close costs an oracle site, and put any to perigrin

```yaml
title: Measure whether a loader gap A cannot close costs an oracle site, and put any to perigrin
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb70-7b61-9d55-e220b1453152
blocks:
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-14T02:12:46.408625024Z
updated: 2026-12-25T01:23:01.141153578Z
```

## Prerequisites

- [ ] Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname

## Context

- paths: `docs/assessments/chart-consumer-api/a-loader-gaps.md` (new), `docs/assessments/chart-precedence-v2/rulings.md`, `internal/chart/cmd/ratchet/oracle.go` (read only)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`
- entrypoints: `internal/chart/load/` (the loader-gap diagnostic), the oracle's per-site lines

Residual R-P21 / L-R3, "To perigrin", and the milestone stop "A loader gap A cannot close that costs an oracle site" (perigrin: "Detect more"). After the loader's tags, its compile-time forms and `resolve`'s settling have landed, list every loader gap the oracle's sites meet (an `import` the loader cannot tag, a `BEGIN`-time argument, a string `eval` at compile time, a call through a variable, a source filter, an `@INC` hook), and whether taking it as absent costs the site perl's reading.

Close the gaps that can be closed by detecting more, each in its own small pull request with a test, or file each as a follow-up in this milestone. A gap that costs an oracle site and that A cannot close goes to perigrin; record his answer verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under `A: a loader gap that costs an oracle site`. The record ends `stop R-P21: none` or `stop R-P21: perigrin`.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Run the oracle mode; for every site resting on a loader-gap diagnostic, record the gap, the module and whether perl's reading survives. Restore `test/e2e/.perl-version`.
- [ ] Close each gap A can close by detecting more, each with its own test (red, then green), or file it in this milestone and wire it before the close-out run.
- [ ] Write `docs/assessments/chart-consumer-api/a-loader-gaps.md` with the list and the `stop R-P21:` line; for `perigrin`, send the sites and record the ruling in `docs/assessments/chart-precedence-v2/rulings.md`. Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The loader-gap record evaluates the stop (`grep -qE '^stop R-P21: (none|perigrin)$' docs/assessments/chart-consumer-api/a-loader-gaps.md`)
- [ ] No gap costs an oracle site, or perigrin's ruling is recorded (`sh -c 'grep -qx "stop R-P21: none" docs/assessments/chart-consumer-api/a-loader-gaps.md || grep -q "A: a loader gap that costs an oracle site" docs/assessments/chart-precedence-v2/rulings.md'`)

### Negative Scenarios
- [ ] The record holds exactly one `stop R-P21:` line (`sh -c 'test "$(grep -c "^stop R-P21: " docs/assessments/chart-consumer-api/a-loader-gaps.md)" -eq 1'`)
- [ ] A `perigrin` stop has a ruling carrying perigrin's quoted words, not only a heading (`sh -c 'grep -qx "stop R-P21: none" docs/assessments/chart-consumer-api/a-loader-gaps.md || grep -qE "A: a loader gap that costs an oracle site.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)
- [ ] Closing a gap by detecting more never commits a wrong reading: `oracle-wrong` stays 0 for the chart after the gaps closed here (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)
- [ ] The record names the commit of the oracle run it lists: a record with no commit hash fails (`grep -qE '[0-9a-f]{7,40}' docs/assessments/chart-consumer-api/a-loader-gaps.md`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ebc0-7b90-a1c3-68b13109c62a -->
## Type the SPPF in the new infer: rules on the grammar's symbols, per reading, with CORE.tpm's tables

```yaml
title: "Type the SPPF in the new infer: rules on the grammar's symbols, per reading, with CORE.tpm's tables"
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eba9-7882-9d57-3712c4a40a23
- 01a27252-eb70-7b61-9d55-e220b1453152
blocks:
- 01a27252-ebd4-7dd8-a141-d783c533f393
created: 2026-12-14T02:12:46.656921017Z
updated: 2026-12-25T01:23:01.167812848Z
```

## Prerequisites

- [ ] Build the CST type, one reading per node, that outlives its forest
- [ ] Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname

## Context

- paths: `internal/infer/` (new files beside the old), `internal/infer/testdata/`, `internal/chart/tpm/` (the generated `CORE.tpm` tables)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/infer/infer.go`, `internal/infer/flow.go`, `internal/infer/ops.go`, `internal/infer/vars.go` (what the rules do today), the design's §5.2

§5.2. `infer` reads `Node` directly. Rules match on the grammar's symbols and rules, not on `lower`'s kinds. What `lower` did besides translating moves with it: dropping trivia, carrying parentheses as a fact on a node, and treating a damaged region as opaque, typed `Any`, as `Hole` is today. At a node with several readings, `infer` types each reading. This issue covers expressions, operators, variables, scopes and control flow; calls, subs, packages and the project index are the next issue's. `CoreBuiltin` and `CoreOperator` come from `CORE.tpm`'s generated tables (anti-goal: no hand-kept table beside `CORE.tpm`). `infer` keeps its types, type lattice, symbol table and per-construct judgements.

The new `infer` reads only `Node` and is built beside the old one (an entry point of the builder's naming) until `psc` moves; the old `infer` and `lower` are deleted in their own issue. Nothing here imports `lower` or RD's parser. C7 (start record) sizes the rewrite: about 9.5k lines, 137 type-switch cases on `lower`'s types.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestNodeInferTypesEachReading` (at a node with two readings, each reading is typed). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferTypesEachReading$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferDropsTriviaKeepsParens` (trivia is dropped and parentheses are a fact on the node). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferDropsTriviaKeepsParens$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferDamagedIsAny` (a damaged region is opaque and typed `Any`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferDamagedIsAny$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferCoreTablesFromTpm` (builtins and operators are typed from `CORE.tpm`'s generated tables, and no other table exists). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferCoreTablesFromTpm$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferImportsNoLowerOrRD` (the new entry point's dependencies include neither `internal/lower` nor RD's parser). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferImportsNoLowerOrRD$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Port the expression, operator, variable, scope and flow rules, each group test-first against its existing test's expectations on the same source; commit per group.
- [ ] **Docs (technical writer), README first.** Write `internal/infer/README.md` (new; test data, so `make test` runs) orienting a reader to the new `infer`: it reads the consumer API's `Node` and nothing else, its rules match the grammar's symbols and rules and how they are organised, trivia, parentheses and damaged regions as above, and builtins and operators typed from `CORE.tpm`'s tables. Present tense; no rulings, issue ids or design § references. Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] At a node with two readings, each reading is typed (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferTypesEachReading$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferTypesEachReading ("'`)
- [ ] Trivia is dropped and parentheses are a fact on the node (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferDropsTriviaKeepsParens$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferDropsTriviaKeepsParens ("'`)
- [ ] A damaged region is opaque and typed `Any` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferDamagedIsAny$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferDamagedIsAny ("'`)
- [ ] Builtins and operators are typed from `CORE.tpm`'s generated tables, and no other table exists (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferCoreTablesFromTpm$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferCoreTablesFromTpm ("'`)
- [ ] The new entry point's dependencies include neither `internal/lower` nor RD's parser (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferImportsNoLowerOrRD$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferImportsNoLowerOrRD ("'`)

### Negative Scenarios
- [ ] Every rule of the committed grammar has an `infer` rule, or is listed with its reason; an unlisted rule fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferCoversEveryGrammarRule$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferCoversEveryGrammarRule ("'`)
- [ ] A diagnostic in a subtree shared by two readings is reported once (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferSharedSubtreeDiagnosedOnce$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferSharedSubtreeDiagnosedOnce ("'`)
- [ ] The new entry point imports no chart internal: neither `forest`, `lex` nor `recognize` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferImportsOnlyAPI$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferImportsOnlyAPI ("'`)
- [ ] No type diagnostic comes from inside a damaged region (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferNoDiagnosticsInsideDamage$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferNoDiagnosticsInsideDamage ("'`)
- [ ] Parentheses decide list assignment as perl does: `my ($x) = @a` and `my $x = @a` type `$x` differently (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferParensDecideListAssignment$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferParensDecideListAssignment ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-ebd4-7dd8-a141-d783c533f393 -->
## Type calls, subs and packages in the new infer, with the project index loading through load.Load

```yaml
title: Type calls, subs and packages in the new infer, with the project index loading through load.Load
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebc0-7b90-a1c3-68b13109c62a
blocks:
- 01a27252-ebe8-75d8-a5bb-d260cf136d76
created: 2026-12-14T02:12:46.676841598Z
updated: 2026-12-25T01:23:01.196071153Z
```

## Prerequisites

- [ ] Type the SPPF in the new infer: rules on the grammar's symbols, per reading, with CORE.tpm's tables

## Context

- paths: `internal/infer/` (new files beside the old; `project.go`), `internal/chart/load/` (read only), `internal/chart/tpm/` (the `.tpm` reader)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/infer/calls.go`, `internal/infer/symbols.go`, `internal/infer/project.go` (`ProjectIndex`, `NewProjectIndex`)

§5.2a ("What `infer` keeps"). C5 / J-R4: declared facts reach `infer` from the loader, and `ProjectIndex` loads modules through `load.Load` (with the invocation's `@INC`) instead of `parse.ParseFileFrom`; it needs a per-module analysis it can index, larger than a declarations swap. J-R5: typed signatures come from the `.tpm` reader. `psc` passes a `nil` index in production today; the new index is what `psc` will pass.

The new `infer` reads only `Node` and is built beside the old one (an entry point of the builder's naming) until `psc` moves; the old `infer` and `lower` are deleted in their own issue. Nothing here imports `lower` or RD's parser. C7 (start record) sizes the rewrite: about 9.5k lines, 137 type-switch cases on `lower`'s types.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestNodeInferCallsThroughIndex` (a call to a sub in a module on `@INC` is typed from the index's analysis of it). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferCallsThroughIndex$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeProjectIndexLoadsThroughLoader` (the index loads modules through `load.Load` with the invocation's `@INC`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeProjectIndexLoadsThroughLoader$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferDeclaredFactsFromLoader` (a declared prototype or import reaches `infer` from the loader's facts). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferDeclaredFactsFromLoader$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeInferTypedSignaturesFromTpm` (a typed signature declared in a `.tpm` types the call). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeInferTypedSignaturesFromTpm$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Port the call, sub, package and method rules test-first; commit per group.
- [ ] **Docs (technical writer), README first.** `internal/infer/README.md` says calls, subs and packages are typed on `Node` and the project index loads modules through the chart's loader (`load.Load`). Run `make test` (test data), commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A call to a sub in a module on `@INC` is typed from the index's analysis of it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferCallsThroughIndex$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferCallsThroughIndex ("'`)
- [ ] The index loads modules through `load.Load` with the invocation's `@INC` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeProjectIndexLoadsThroughLoader$" -v 2>&1 | grep -q -- "--- PASS: TestNodeProjectIndexLoadsThroughLoader ("'`)
- [ ] A declared prototype or import reaches `infer` from the loader's facts (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferDeclaredFactsFromLoader$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferDeclaredFactsFromLoader ("'`)
- [ ] A typed signature declared in a `.tpm` types the call (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferTypedSignaturesFromTpm$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferTypedSignaturesFromTpm ("'`)

### Negative Scenarios
- [ ] The index searches neither the file's directory nor a `lib` beside it, only the invocation's @INC (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeProjectIndexNoImplicitRoots$" -v 2>&1 | grep -q -- "--- PASS: TestNodeProjectIndexNoImplicitRoots ("'`)
- [ ] A call into a module that is not found is typed without an invented signature, and nothing crashes (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferCallIntoMissingModule$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferCallIntoMissingModule ("'`)
- [ ] Modules that use each other are each analysed once, and indexing terminates (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeProjectIndexCycle$" -v 2>&1 | grep -q -- "--- PASS: TestNodeProjectIndexCycle ("'`)
- [ ] A name the loader could not detect is read as undeclared, never typed from a guessed signature (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferUndetectedExportAbsent$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferUndetectedExportAbsent ("'`)
- [ ] A `.tpm` signature governs over a conflicting signature in the module's own parse (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeInferTpmGovernsModuleParse$" -v 2>&1 | grep -q -- "--- PASS: TestNodeInferTpmGovernsModuleParse ("'`)
- [ ] A module present in two @INC entries is indexed from the earlier one in perl's order (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeProjectIndexFirstINCMatch$" -v 2>&1 | grep -q -- "--- PASS: TestNodeProjectIndexFirstINCMatch ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-ebe8-75d8-a5bb-d260cf136d76 -->
## Rule readings out by declared facts, then by type errors, and report strict errors without ruling out

```yaml
title: Rule readings out by declared facts, then by type errors, and report strict errors without ruling out
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebd4-7dd8-a141-d783c533f393
blocks:
- 01a27252-ebfb-7a7a-834b-c37132fc43e2
- 01a27252-ec80-7992-96c2-26e4cf2b8af8
created: 2026-12-14T02:12:46.696618628Z
updated: 2026-12-25T01:23:01.244020521Z
```

## Prerequisites

- [ ] Type calls, subs and packages in the new infer, with the project index loading through load.Load

## Context

- paths: `internal/infer/` (the new entry point), `internal/infer/diagnostics.go`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the design's §5.2 ("At a node with several readings")

§5.2. Two things rule a reading out: a declared fact it contradicts, as perl has it at that point in compile order (a declaration, prototype or import before the site, a feature in force there; a later declaration does not count), and a type error it produces where another reading produces none (perigrin: "Type errors too"). I-R2: declared facts apply before type errors. J-R6: only Error-severity diagnostics rule a reading out; an option-gated Warning never changes the CST. One left: that is the reading. None left: the readings that tie are survivors, and their errors are reported.

F10 / P17 / J-R7 / K-R1: a strict-subs error ("Bareword not allowed") is perl's compile error, reported and not used to rule out (perigrin: "No, report it (Recommended)"); under "maybe strict" and after an unreadable import, strict is what is detected (the import is taken as absent); strict vars and strict refs are perl's compile errors, reported, not used to rule out. I-R1 / J-R1: constants and `()`-prototype calls (builtin `true`/`false`) keep their BAREWORD / FUNC0SUB readings without a false strict-subs error. §5.3 A: where a declared prototype contradicts every reading, the error is reported with its code, as strict subs is.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestRuleOutDeclaredFactsFirst` (a reading contradicting an earlier declaration is ruled out before type errors are considered). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestRuleOutDeclaredFactsFirst$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestRuleOutLaterDeclarationDoesNotCount` (a declaration after the site rules nothing out). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestRuleOutLaterDeclarationDoesNotCount$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestRuleOutByTypeError` (a reading with a type error the other lacks is ruled out). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestRuleOutByTypeError$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestRuleOutOnlyErrorSeverity` (an option-gated Warning rules nothing out). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestRuleOutOnlyErrorSeverity$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestStrictSubsReportedNotRuledOut` (a strict-subs error is reported and the reading is kept). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestStrictSubsReportedNotRuledOut$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestConstantKeepsBarewordReading` (a constant and a `()`-prototype call raise no strict-subs error). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestConstantKeepsBarewordReading$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestPrototypeContradictsEveryReading` (where a prototype contradicts every reading, the error is reported with its code). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestPrototypeContradictsEveryReading$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** apply type errors before declared facts; show `TestRuleOutDeclaredFactsFirst` red; revert.
- [ ] **Docs (technical writer), README first.** `internal/infer/README.md` says how a reading is ruled out (a declared fact in force at the site in compile order, then a type error one reading has and another lacks), what happens when none or several survive, and that a strict-subs error is reported and never used to rule a reading out. Run `make test` (test data), commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A reading contradicting an earlier declaration is ruled out before type errors are considered (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutDeclaredFactsFirst$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutDeclaredFactsFirst ("'`)
- [ ] A declaration after the site rules nothing out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutLaterDeclarationDoesNotCount$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutLaterDeclarationDoesNotCount ("'`)
- [ ] A reading with a type error the other lacks is ruled out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutByTypeError$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutByTypeError ("'`)
- [ ] An option-gated Warning rules nothing out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutOnlyErrorSeverity$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutOnlyErrorSeverity ("'`)
- [ ] A strict-subs error is reported and the reading is kept (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestStrictSubsReportedNotRuledOut$" -v 2>&1 | grep -q -- "--- PASS: TestStrictSubsReportedNotRuledOut ("'`)
- [ ] A constant and a `()`-prototype call raise no strict-subs error (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestConstantKeepsBarewordReading$" -v 2>&1 | grep -q -- "--- PASS: TestConstantKeepsBarewordReading ("'`)
- [ ] Where a prototype contradicts every reading, the error is reported with its code (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPrototypeContradictsEveryReading$" -v 2>&1 | grep -q -- "--- PASS: TestPrototypeContradictsEveryReading ("'`)

### Negative Scenarios
- [ ] When every reading has a type error, the readings tie as survivors, every error is reported, and nothing crashes (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutNoneLeftReportsAll$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutNoneLeftReportsAll ("'`)
- [ ] A declaration in another package rules nothing out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutOtherPackageDeclarationDoesNotCount$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutOtherPackageDeclarationDoesNotCount ("'`)
- [ ] A feature turned on after the site, or inside a block that has closed, rules nothing out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutFeatureNotInForceAtSite$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutFeatureNotInForceAtSite ("'`)
- [ ] Strict vars and strict refs errors are reported and rule no reading out (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestStrictVarsRefsReportedNotRuledOut$" -v 2>&1 | grep -q -- "--- PASS: TestStrictVarsRefsReportedNotRuledOut ("'`)
- [ ] After an import the loader could not read, no strict-subs error is reported unless strict was detected (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNoStrictSubsAfterUnreadImport$" -v 2>&1 | grep -q -- "--- PASS: TestNoStrictSubsAfterUnreadImport ("'`)
- [ ] Turning an option-gated Warning on or off leaves the CST the same (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestWarningOptionDoesNotChangeCST$" -v 2>&1 | grep -q -- "--- PASS: TestWarningOptionDoesNotChangeCST ("'`)
- [ ] When declared facts leave one reading, type errors are not consulted, and that reading's type error is reported (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRuleOutDeclaredFactLeavesOneThenReport$" -v 2>&1 | grep -q -- "--- PASS: TestRuleOutDeclaredFactLeavesOneThenReport ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`). It is marked done because it was finished before 25 December; its history of transitions is lost.

<!-- zhi:issue 01a27252-ebfb-7a7a-834b-c37132fc43e2 -->
## Report survivors that disagree as G8 diagnostics, bound infer's branching, and build the CST from infer's choices

```yaml
title: Report survivors that disagree as G8 diagnostics, bound infer's branching, and build the CST from infer's choices
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebe8-75d8-a5bb-d260cf136d76
blocks:
- 01a27252-ec0f-70db-8076-3d37d60d94cf
- 01a27252-ec21-76f2-95dc-07c1a4bbf9bb
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
- 01a2a934-bc3f-7755-9f30-3c5e101dfcd9
created: 2026-12-14T02:12:46.715640481Z
updated: 2026-12-25T18:49:45.559032621Z
sessions:
- start_sha: d47bb73ca6d9214aedb8410346549d1fe031497c
  end_sha: d47bb73ca6d9214aedb8410346549d1fe031497c
  commits: 0
  started_at: 2026-12-25T18:36:24.824440304Z
  ended_at: 2026-12-25T18:49:17.162404125Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-176
  timestamp: 2026-12-25T18:36:24.824440304Z
- state: done
  actor: agent:83bb085ccd05-176
  timestamp: 2026-12-25T18:49:17.162404125Z
```

## Prerequisites

- [ ] Rule readings out by declared facts, then by type errors, and report strict errors without ruling out

## Context

- paths: `internal/infer/` (the new entry point), `internal/infer/diagnostics.go`, the API package (CST construction), the milestone body (G8's line)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the design's §3 (G8), §5.2a ("Branching is bounded"), §8

G8. More than one reading left: if they agree on the analysis (the types and diagnostics they produce, and their symbol-table effects, C10 / H-R3 / J-R2) the analysis continues with no diagnostic (perigrin: "No diagnostic (Recommended)"); if they disagree, a G8 diagnostic names the site and, where one decides it, the declaration to add to a `.tpm` (§8: named only where one would decide it), and the node is typed as the join. `infer`'s bound on branching is the builder's, measured on chalk (from its root, `-Ilib`) and T1; a node cut by it is a G8 diagnostic, never a silent pick. A node whose readings all fail is a diagnostic, not a crash. `infer`'s choices produce the CST: the kept reading per node, unsettled at a G8 node.

I-R3: after P7's `indirect` tracking, measure the indirect-object extras (138 chalk sites) as G8 noise; report in the pull request.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestG8SurvivorsDisagreeDiagnostic` (survivors that disagree on a type give a diagnostic naming the site, and the node is typed as the join). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestG8SurvivorsDisagreeDiagnostic$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestG8NamesDecidingDeclaration` (where a `.tpm` declaration would decide the site, the diagnostic names it, and only there). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestG8NamesDecidingDeclaration$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestG8SurvivorsAgreeNoDiagnostic` (survivors that agree on types, diagnostics and symbol-table effects give no diagnostic). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestG8SurvivorsAgreeNoDiagnostic$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestG8BranchingBoundCut` (a node cut by the branching bound is a G8 diagnostic). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestG8BranchingBoundCut$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestG8AllReadingsFailNoCrash` (a node whose readings all fail is a diagnostic). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestG8AllReadingsFailNoCrash$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestInferBuildsCST` (the CST from an analysis holds the kept reading per node and an unsettled node at each G8 site). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestInferBuildsCST$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Measure the bound on chalk and T1 and the I-R3 noise; record both in the pull request and in the code's comment on the bound.
- [ ] In the same pull request, replace the milestone's G8 line ("The issue that builds it names its tests here.") with one runnable command over this issue's G8 tests, through `git zhi milestone show` / `milestone edit --body -`, preserving the rest; check the stored body.
- [ ] **Mutation proof:** emit a diagnostic where survivors agree; show `TestG8SurvivorsAgreeNoDiagnostic` red; revert.
- [ ] **Docs (technical writer), README first.** `internal/infer/README.md` says when survivors are a G8 diagnostic (they disagree on the analysis, or the branching bound cut the node), names the bound, and says the CST is built from `infer`'s choices with a G8 node unsettled and typed as the join. Run `make test` (test data), commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Survivors that disagree on a type give a diagnostic naming the site, and the node is typed as the join (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8SurvivorsDisagreeDiagnostic$" -v 2>&1 | grep -q -- "--- PASS: TestG8SurvivorsDisagreeDiagnostic ("'`)
- [ ] Where a `.tpm` declaration would decide the site, the diagnostic names it, and only there (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8NamesDecidingDeclaration$" -v 2>&1 | grep -q -- "--- PASS: TestG8NamesDecidingDeclaration ("'`)
- [ ] Survivors that agree on types, diagnostics and symbol-table effects give no diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8SurvivorsAgreeNoDiagnostic$" -v 2>&1 | grep -q -- "--- PASS: TestG8SurvivorsAgreeNoDiagnostic ("'`)
- [ ] A node cut by the branching bound is a G8 diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8BranchingBoundCut$" -v 2>&1 | grep -q -- "--- PASS: TestG8BranchingBoundCut ("'`)
- [ ] A node whose readings all fail is a diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8AllReadingsFailNoCrash$" -v 2>&1 | grep -q -- "--- PASS: TestG8AllReadingsFailNoCrash ("'`)
- [ ] The CST from an analysis holds the kept reading per node and an unsettled node at each G8 site (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestInferBuildsCST$" -v 2>&1 | grep -q -- "--- PASS: TestInferBuildsCST ("'`)

### Negative Scenarios
- [ ] Survivors with the same types and diagnostics but different symbol-table effects give a G8 diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8DisagreeOnSymbolTableEffect$" -v 2>&1 | grep -q -- "--- PASS: TestG8DisagreeOnSymbolTableEffect ("'`)
- [ ] A node cut by the bound is unsettled in the CST, never given its first reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8BoundCutIsUnsettled$" -v 2>&1 | grep -q -- "--- PASS: TestG8BoundCutIsUnsettled ("'`)
- [ ] Nested multi-reading sites give one diagnostic per site, not one per combination (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8NestedSitesOneDiagnosticEach$" -v 2>&1 | grep -q -- "--- PASS: TestG8NestedSitesOneDiagnosticEach ("'`)
- [ ] The node's type is the lattice join of the survivors' types, not either survivor's type (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8NodeTypedAsJoin$" -v 2>&1 | grep -q -- "--- PASS: TestG8NodeTypedAsJoin ("'`)
- [ ] When every reading fails and the tied survivors agree, the errors are reported and there is no G8 diagnostic (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestG8AllFailAgreeNoG8$" -v 2>&1 | grep -q -- "--- PASS: TestG8AllFailAgreeNoG8 ("'`)
- [ ] The milestone's G8 line is no longer prose: it names this issue's tests (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestG8SurvivorsDisagreeDiagnostic"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ec0f-70db-8076-3d37d60d94cf -->
## Reanalyze on the new forest: find damaged subs by diffing the previous parse, and reuse the rest

```yaml
title: "Reanalyze on the new forest: find damaged subs by diffing the previous parse, and reuse the rest"
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebfb-7a7a-834b-c37132fc43e2
created: 2026-12-14T02:12:46.735625962Z
updated: 2026-12-26T06:54:01.888590904Z
```

## Prerequisites

- [ ] Report survivors that disagree as G8 diagnostics, bound infer's branching, and build the CST from infer's choices

## Context

- paths: `internal/infer/reanalyze.go` (the new path beside the old), its tests
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/infer/reanalyze.go` (`Reanalyze`), the design's §5.3 row A ("The editor's incremental analysis keeps its shape")

§5.3 A. The editor's incremental analysis keeps its shape: the damaged subs are found by diffing the previous parse against the new one, before inference, as today; `Reanalyze` walks the damaged subs on the new forest and reuses the previous analysis for the rest. Identity surviving an edit (C11, the API issue) is what maps a reused analysis onto the new forest. H-R1: the damage step over a forest takes the union of assigned names and call names over readings.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestNodeReanalyzeMatchesFullAnalysis` (after an edit, `Reanalyze` gives the same analysis as a full one on the new forest). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeReanalyzeMatchesFullAnalysis$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeReanalyzeReusesUndamagedSubs` (subs outside the damage are not re-walked). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeReanalyzeReusesUndamagedSubs$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestNodeDamageUnionOverReadings` (the damage step takes the union of assigned and called names over every reading). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestNodeDamageUnionOverReadings$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Mutation proof:** take one reading's names in the damage step; show `TestNodeDamageUnionOverReadings` red; revert.
- [ ] **Docs (technical writer), README first.** `internal/infer/README.md` says `Reanalyze` finds the damaged subs by diffing the previous parse against the new one, walks them on the new forest and reuses the previous analysis for the rest. Run `make test` (test data), commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] After an edit, `Reanalyze` gives the same analysis as a full one on the new forest (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeMatchesFullAnalysis$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeMatchesFullAnalysis ("'`)
- [ ] Subs outside the damage are not re-walked (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeReusesUndamagedSubs$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeReusesUndamagedSubs ("'`)
- [ ] The damage step takes the union of assigned and called names over every reading (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeDamageUnionOverReadings$" -v 2>&1 | grep -q -- "--- PASS: TestNodeDamageUnionOverReadings ("'`)

### Negative Scenarios
- [ ] An edit that adds a `use` changing a hint re-walks every sub that hint reaches, and the result equals a full analysis (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeUseEditReanalyzesDependents$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeUseEditReanalyzesDependents ("'`)
- [ ] Renaming a sub re-walks its callers (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeRenamedSubRewalksCallers$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeRenamedSubRewalksCallers ("'`)
- [ ] When the previous version was refused, the next parsed version gets a full analysis, with nothing reused from before the refusal (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeAfterRefusalIsFull$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeAfterRefusalIsFull ("'`)
- [ ] A reused analysis is never attached to a node whose identity did not survive the edit (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeNoReuseWithoutIdentity$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeNoReuseWithoutIdentity ("'`)
- [ ] An edit that leaves the source unchanged re-walks no sub and gives the same analysis (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNodeReanalyzeNoOpEdit$" -v 2>&1 | grep -q -- "--- PASS: TestNodeReanalyzeNoOpEdit ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ec21-76f2-95dc-07c1a4bbf9bb -->
## Grade infer's picks at multi-reading oracle sites as the G1a figure in the ratchet

```yaml
title: Grade infer's picks at multi-reading oracle sites as the G1a figure in the ratchet
state: cancelled
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebfb-7a7a-834b-c37132fc43e2
- 01a27252-eaff-7643-9634-53eceaeeac94
created: 2026-12-14T02:12:46.753210004Z
updated: 2026-12-26T15:08:28.480037929Z
sessions:
- start_sha: b77367a56638ce4035e91cb9ffb29b99ff06fdc8
  end_sha: 7825132afad7d53bc50eef2887d62acce4d45238
  commits: 5
  started_at: 2026-12-26T13:23:37.372475279Z
  ended_at: 2026-12-26T15:08:28.480037929Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-205
  timestamp: 2026-12-26T13:23:37.372475279Z
- state: cancelled
  actor: agent:83bb085ccd05-205
  timestamp: 2026-12-26T15:08:28.480037929Z
labels:
- model:opus
assigned: agent:83bb085ccd05-205
```

## Prerequisites

- [ ] Report survivors that disagree as G8 diagnostics, bound infer's branching, and build the CST from infer's choices
- [ ] Give the ratchet each corpus's @INC as perl's invocation had it when the oracle facts were recorded

## Context

- paths: `internal/chart/cmd/ratchet/oracle.go`, `internal/chart/cmd/ratchet/main.go` (`keys` and its comment), `internal/chart/cmd/ratchet/oracle_test.go`, `internal/chart/cmd/ratchet/keys_test.go`, `internal/chart/testdata/ratchet/baseline.txt`, `internal/chart/README.md` (output contract)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/cmd/ratchet/oracle.go`, `internal/chart/cmd/ratchet/main.go` (`keys`)

G1a. At every oracle site where the forest holds more than one reading, the reading `infer` keeps is graded against perl's, and the wrong picks are a reported figure, not gated (perigrin: "Keep, report the misses"): suggested key `oracle-infer-wrong`, with per-site lines naming the site, the reading kept and perl's. F11 / G6: where survivors agree, the pick is exact if perl's reading is among them; at G8 nodes, sites are counted in their own figure (suggested `oracle-infer-unsettled`), not as misses. L-R10: a module a `.tpm` locates is a ruled exception, never graded as a miss.

A new ratchet key follows `main.go`'s convention: put the set to perigrin once ("Rule them in"), together with the branching checks' keys if both are ready, and cite his answer in the `keys` comment. Whoever renames a suggested key edits the milestone's line in the same pull request.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **README first.** The output contract names the G1a figure, its per-site lines and the unsettled count. Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`, commit.
- [ ] Put the key set to perigrin; record his answer and cite it in the `keys` comment.
- [ ] Write `TestOracleInferGrading` (on a fixture with a right pick, a wrong pick, agreeing survivors with perl's among them and a G8 node, the figures read wrong 1, unsettled 1). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run '^TestOracleInferGrading$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestOracleInferTpmLocatedNotGraded` (a site resting on a module a `.tpm` locates is not graded as a miss). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run '^TestOracleInferTpmLocatedNotGraded$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`; restore `test/e2e/.perl-version`; add the keys to the baseline with the reason.
- [ ] **Mutation proof:** grade agreeing survivors as a miss; show `TestOracleInferGrading` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] On a fixture with a right pick, a wrong pick, agreeing survivors with perl's among them and a G8 node, the figures read wrong 1, unsettled 1 (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferGrading$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferGrading ("'`)
- [ ] A site resting on a module a `.tpm` locates is not graded as a miss (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferTpmLocatedNotGraded$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferTpmLocatedNotGraded ("'`)
- [ ] The baseline carries the G1a figure (the milestone's criterion) (`grep -qE '^chart-ratchet: oracle-infer-wrong [0-9]+$' internal/chart/testdata/ratchet/baseline.txt`)

### Negative Scenarios
- [ ] A site with one forest reading is not counted in the G1a figure (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferSingleReadingNotGraded$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferSingleReadingNotGraded ("'`)
- [ ] Agreeing survivors without perl's reading among them are a miss (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferAgreeingWithoutPerlIsMiss$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferAgreeingWithoutPerlIsMiss ("'`)
- [ ] A rise in the G1a figure does not fail the ratchet: it is reported, not gated (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferWrongNotGated$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferWrongNotGated ("'`)
- [ ] Each per-site line names the site, the reading kept and perl's (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/cmd/ratchet -count=1 -run "^TestOracleInferPerSiteLines$" -v 2>&1 | grep -q -- "--- PASS: TestOracleInferPerSiteLines ("'`)
- [ ] The key is not added without the ruling: the rulings record the G1a key (`grep -q 'oracle-infer-wrong' docs/assessments/chart-precedence-v2/rulings.md`)
- [ ] Grading `infer` leaves the chart's `oracle-wrong` at 0 (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ec80-7992-96c2-26e4cf2b8af8 -->
## Report each refusal perl makes and the chart accepts as an infer diagnostic with its code

```yaml
title: Report each refusal perl makes and the chart accepts as an infer diagnostic with its code
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec6d-78e2-9e02-901c88ddf693
- 01a27252-ebe8-75d8-a5bb-d260cf136d76
blocks:
- 01a27252-ec93-760c-b9fb-33e612619b81
- 01a2a8ea-e806-7e20-be8d-24d48ef21f49
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-14T02:12:46.848552875Z
updated: 2026-12-25T23:50:41.662429907Z
sessions:
- start_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  end_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  commits: 0
  started_at: 2026-12-25T23:50:08.978212976Z
  ended_at: 2026-12-25T23:50:09.324163733Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-182
  timestamp: 2026-12-25T23:50:08.978212976Z
- state: done
  actor: agent:83bb085ccd05-182
  timestamp: 2026-12-25T23:50:09.324163733Z
```

## Prerequisites

- [ ] Probe every refusal code against perl 5.42.0 and the chart, and commit the probe
- [ ] Rule readings out by declared facts, then by type errors, and report strict errors without ruling out

## Context

- paths: `internal/infer/` (the new entry point), `internal/infer/diagnostics.go`, `internal/conformance/testdata/refusal-probe.txt` (read), the milestone body (the refusal-code line)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer ./internal/conformance -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the probe's "moved to `infer`" lines

§5.3 A. Every refusal code whose input perl refuses at compile time but the chart accepts becomes an `infer` diagnostic carrying that code: `call_arity`, `ref_scalar_slot`, the `++1` lvalue check, and whatever else the probe moved. H-R7: every input RD refused where perl refuses gets a diagnostic after A, from the chart or from `infer`.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestRefusalCodesAsInferDiagnostics` (every code the probe moves to `infer` is reported on its probe input with that code). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestRefusalCodesAsInferDiagnostics$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestPerlRefusedInputsStillDiagnosed` (every input RD refused where perl refuses gets a diagnostic from the chart or `infer`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run '^TestPerlRefusedInputsStillDiagnosed$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] In the same pull request, replace the milestone's refusal-code line ("The issue that builds it names its test here.") with a runnable command over `TestRefusalCodesAsInferDiagnostics`, through `git zhi milestone show` / `milestone edit --body -`; check the stored body.
- [ ] **Docs (technical writer), README first.** `conformance/README.md` ("Naming the refusal") says which codes are reported as `infer` diagnostics rather than refused by the parser, and `internal/infer/README.md` lists them; both are test data, so `make test` runs. Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Every code the probe moves to `infer` is reported on its probe input with that code (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRefusalCodesAsInferDiagnostics$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalCodesAsInferDiagnostics ("'`)
- [ ] Every input RD refused where perl refuses gets a diagnostic from the chart or `infer` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestPerlRefusedInputsStillDiagnosed$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRefusedInputsStillDiagnosed ("'`)

### Negative Scenarios
- [ ] Valid partners raise nothing: `push @a, 1;`, `f(1, 2)` under `($$)`, `sref($x)` under a backslash-dollar prototype and `++$x` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRefusalCodesNotOnValidInput$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalCodesNotOnValidInput ("'`)
- [ ] Where one reading satisfies the prototype, no `call_arity` is reported (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestCallArityOnlyWhenEveryReadingContradicts$" -v 2>&1 | grep -q -- "--- PASS: TestCallArityOnlyWhenEveryReadingContradicts ("'`)
- [ ] These diagnostics are Error severity, as perl's compile errors are (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestRefusalCodeDiagnosticsAreErrors$" -v 2>&1 | grep -q -- "--- PASS: TestRefusalCodeDiagnosticsAreErrors ("'`)
- [ ] The milestone's refusal-code line is no longer prose: it names this issue's test (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestRefusalCodesAsInferDiagnostics"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a2a8ea-e806-7e20-be8d-24d48ef21f49 -->
## Report a finding that rests on an unread import as a note

```yaml
title: Report a finding that rests on an unread import as a note
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec80-7992-96c2-26e4cf2b8af8
blocks:
- 01a2a8eb-c808-7f29-b274-ee58d5da03f1
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-24T16:38:00Z
updated: 2026-12-26T15:17:29.920772071Z
sessions:
- start_sha: d61931250e4f929bc5d01ee605a184da3a87e8de
  end_sha: 9d3d398c52811e4feeacbd1e53b150ae24ea0e90
  commits: 0
  started_at: 2026-12-26T12:23:01.376431688Z
  ended_at: 2026-12-26T15:16:09.572651879Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-204
  timestamp: 2026-12-26T12:23:01.376431688Z
- state: done
  actor: agent:83bb085ccd05-204
  timestamp: 2026-12-26T15:16:09.572651879Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/diagnostics.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_longlist_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

perigrin, 2026-12-24: "I think a general rule of thumb is accepted with a note unless we know exactly why perl would reject something", and "we should guide people towards the right answers rather than rejecting them".

The new infer holds a finding that rests on an import the loader could not read: it reports nothing. The person never learns that the line looked wrong, nor what kept us from saying so. (This and what follows is the orchestrator's.)

## What

A finding that would be held is reported as a note that names the unread import it rests on. It carries enough for `psc` to say what we could not tell, why, and what would settle it. It never fails a check.

This covers every finding the new infer holds: arity and prototype errors, strict errors, readings that disagree, and type mismatches on a builtin's slots (`use Unread; hex("abc")`), which today are reported as plain errors although an unread import could have replaced the builtin.

What a finding rests on is the kind of thing left unread, not that anything was: an import whose names are known but whose hints are not cannot have replaced a builtin or declared a sub.

One unread import must not drown a file: where many findings rest on the same one, say how they are gathered, and measure the count on the corpora before and after.

## Acceptance criteria

- [ ] A finding that rests on an unread import is a note that names it, and an error where everything was read (`go test ./internal/infer/... -run TestFindingOnUnreadIsANote -v | grep -q -- "--- PASS: TestFindingOnUnreadIsANote"`)
- [ ] An import with only its hints unread leaves findings about names as errors (`go test ./internal/infer/... -run TestUnreadHintsLeaveNamesKnown -v | grep -q -- "--- PASS: TestUnreadHintsLeaveNamesKnown"`)
- [ ] The infer tests pass (`go test ./internal/infer/...`)

## Limits

The orchestrator's and the worker's, 2026-12-26:

- Strict errors that rest on an unread import stay hidden, in `Strict`.
- What is asked is whether the import may replace the builtin, not whether it may bring the argument's value. Both of these run on perl 5.42.0 and are errors here: `sub g { return undef } use if $ENV{X}, 'Named' => 'g'; CORE::bless(g(), 'F');` and `use if $ENV{X}, 'Named' => 'lc'; my $s = "x"; CORE::bless(lc($s), 'F');`. Without `CORE::` the same import covers the builtin, and each is a note. The same holds of an operand: `sub h { return undef } use if $ENV{X}, 'Named' => 'h'; my $y = 1 + h();` is an error here, as it was before this issue, though with X set perl may call the import's `h`.
- A wrong argument count for a sub of the file is not reported at all where the only unread import before the call stands in another package, though perl refuses it.

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a2a934-bc3f-7755-9f30-3c5e101dfcd9 -->
## Do not report a wrong argument count where a package may be named, and read import lists in parentheses

```yaml
title: Do not report a wrong argument count where a package may be named, and read import lists in parentheses
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebfb-7a7a-834b-c37132fc43e2
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-24T17:58:00Z
updated: 2026-12-26T08:10:26.048307381Z
sessions:
- start_sha: 26606b23ab0116a25c364e8dcc6e276227277dbb
  end_sha: 02a72a9171fe9209cc9ca39a4deefa0f424c888b
  commits: 0
  started_at: 2026-12-26T02:24:12.344717342Z
  ended_at: 2026-12-26T08:10:04.94108948Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-190
  timestamp: 2026-12-26T02:24:12.344717342Z
- state: done
  actor: agent:83bb085ccd05-190
  timestamp: 2026-12-26T08:10:04.94108948Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

Found in the last review of 01a27252-ebfb (Reports survivors that disagree), and left out of it because no corpus file shows them. The first is an error on valid Perl. perl is 5.42.0.

## What

1. **A false `call_arity` where the package is named in a form `namesPackage` misses.** `package P; sub new ($$;$) {} select(Foo); my $x = new Foo (1);` reports "Not enough arguments for P::new"; perl reads `'Foo'->new(1)`. The same where only one of these names it: `"@{[Foo::x()]}"`, `"${ Foo::x }"`, `<$Foo::x>`, `s/a/Foo::x()/e`, `use subs qw(Foo::x)`, a here-document's body. Without a prototype, `sub new { undef } select(Foo); my $x = new Foo (1); $x + 1` gives a false `Undef` operand. Preferred: a certain error only where we know no package is named, rather than one more form in a list.
2. **Import lists in parentheses or `q()` are not read.** `use ZDynP ('bar')`, `use ZDynP (qw(bar))`, `use ZDynP q(bar)`, `BEGIN { ZDynP->import(('bar')) }` before `print bar (1)` settle on the handle; perl calls `bar`. `use ZDynP 'bar'` is right.
3. **Text that is not code is taken to name a package.** `m'$Foo::x'`, `qr'...'`, `qx'...'`, `tr/$Foo::x/a/`, a comment under `/x`, `Foo::x` as a bareword, `Foo::->x`, `$x isa Foo::x`: perl reads `new(Foo(1))`, we settle on the object.
4. (Dropped 2026-12-26.) `use ZDynP; print bar (1);` keeps the handle: perigrin's ruling of 2026-12-13, "Build it as if Unread brings nothing", covers it, and settling refuses nothing. No error may rest on that reading, since `bar` may be the module's sub.

## Acceptance criteria

- [ ] No form in 1 gives an error, and each form in 2 to 4 settles as perl does or not at all (`go test ./internal/infer -run TestPackageAndImportNames -v | grep -q -- "--- PASS: TestPackageAndImportNames"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a2a945-45bf-7295-b5f8-77304eab1030 -->
## Report a missing module as an error and still read the rest of the file

```yaml
title: Report a missing module as an error and still read the rest of the file
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a2a8f4-8643-7cce-8758-de1240a0b8d1
created: 2026-12-24T18:16:00Z
updated: 2026-12-25T17:48:40.163125891Z
sessions:
- start_sha: fb92a03c73eede02134b47487658666e57af9b7a
  end_sha: fb92a03c73eede02134b47487658666e57af9b7a
  commits: 0
  started_at: 2026-12-25T17:40:05.044581597Z
  ended_at: 2026-12-25T17:48:34.675138613Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-171
  timestamp: 2026-12-25T17:40:05.044581597Z
- state: done
  actor: agent:83bb085ccd05-171
  timestamp: 2026-12-25T17:48:34.675138613Z
```

## Why

Asked 2026-12-24: "When a module isn't installed, should psc still check the rest of the file?" perigrin: "Yes". The option as put: report the missing module as an error, say how to fix it, and still check the rest of the file; anything that depends on the missing module is a note; "Can't locate" still fails the check, as in perl.

This replaces the part of `docs/plans/2026-12-13-chart-consumer-api-design.md` that refuses the file and makes "Can't locate" its only diagnostic. Which `@INC` is searched, and that a `.tpm` locates a module, stand.

In 5,510 library and CPAN files, chart/core-files at 129e1adf refuses 177 files that pu accepts, all for this error.

## What

1. Where the whole `@INC` is known and a module is not in it, the loader records perl's error at the `use` (or `require`, `no`, `use base`, `:isa`), with its place and wording, and goes on as after any import it could not read: a gap that may hide names and hints.
2. The file is parsed and its result carries both the error and the tree. More than one missing module gives one error each.
3. Where a loaded module cannot locate one of its own, the `use` of the loaded module carries the error, naming both; what that module had declared before the failure is not taken as certain.
4. Other compile errors of the loader (a version too low, a list an import refuses) are not changed here. List them with what each does today, and a proposal, for perigrin.
5. A short amendment under `docs/plans/` records the change with the ruling, and `rulings.md` holds the words.

Measure: the 177 files, the 5,510 and the corpora. The ratchet compares verdicts with perl's, and perl refuses such files: propose how it counts "error, and parsed" before changing any key; no baseline goes up without perigrin.

## Acceptance criteria

- [ ] A file with a missing module and a known `@INC` gives the error at the `use` and a tree for the rest (`go test ./internal/chart/load -run TestMissingModuleKeepsTheTree -v | grep -q -- "--- PASS: TestMissingModuleKeepsTheTree"`)
- [ ] Two missing modules give two errors (`go test ./internal/chart/load -run TestTwoMissingModules -v | grep -q -- "--- PASS: TestTwoMissingModules"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a2a8f4-8643-7cce-8758-de1240a0b8d1 -->
## Accept a word or feature that an unread import may have supplied, with a gap

```yaml
title: Accept a word or feature that an unread import may have supplied, with a gap
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a2a945-45bf-7295-b5f8-77304eab1030
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-24T16:48:00Z
updated: 2026-12-25T21:19:48.581334915Z
sessions:
- start_sha: 7f7ed0a9d27025773d4a60ad85ad2e3b8df904dd
  end_sha: 7f7ed0a9d27025773d4a60ad85ad2e3b8df904dd
  commits: 0
  started_at: 2026-12-25T21:19:21.7072127Z
  ended_at: 2026-12-25T21:19:22.681827756Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-179
  timestamp: 2026-12-25T21:19:21.7072127Z
- state: done
  actor: agent:83bb085ccd05-179
  timestamp: 2026-12-25T21:19:22.681827756Z
```

## Why

perigrin, 2026-12-24: "I think a general rule of thumb is accepted with a note unless we know exactly why perl would reject something".

The chart refuses a file where a module that could not be read may have supplied a word:

    use Missing;
    has name => (is => 'ro');     # also: extends 'Foo'; ok 1, 'x'; foo "a";

In a run over 5,510 library and CPAN files, 395 are refused for a scope reason after such a gap (commonest words: `has` 149, `sub` 63, `with` 50, `extends` 19). How many of them this fixes is not yet known. `psc check` on RD accepts each form above, and `use Missing; say 1;` and `use Missing; class Foo {}` too (run at pu 630ddbcf), so moving psc without this would refuse files it accepts today.

## What

(The orchestrator's reading of the ruling, from the worker's proposal. It departs from the earlier "Build it as if Unread brings nothing" only for files that would otherwise be refused.)

1. **Words.** Where a file would be refused, and an import before the word may hide names, read the word as a call to a sub we know nothing about, with a gap at the word that names the import.
2. **Features.** Where a file would still be refused, and an import before that point may hide hints, read it with the features that import may have turned on, with a gap that says so. "Off" stays the default: a file that parses with the feature off is read with it off. The setting in 01a2a658 is separate.
3. A file accepted today keeps its reading, its forest and its diagnostics.
4. With no such import before it, the refusal stands: `foo "a";` alone is an error whose reason we know.
5. No sub is declared: `defined &has`, strict subs and exports see nothing new.

6. **A sub whose prototype hangs on an import that may not have happened.** `package U; use Exporter 'import'; our @EXPORT=qw(f); M4->import; *::f = sub ($) {1}; 1;`, where `M4.pm` exports `sub f () {1}` and nothing loaded it: perl 5.42.0 compiles `use U; f 1, 2;`, and the chart refuses it once `chart/core-files` is in. The loader cannot know that `M4` was not loaded, so the prototype of `f` is one we do not know. Read it as in 1, with a gap.

Measure on the 5,510 files and the corpora: how many of the 395 are accepted, that no accepted file changed, and the cost in time and memory of the second attempt. Report what is still refused after a gap, by cause.

## Acceptance criteria

- [ ] The forms above are accepted with a gap that names the import, and refused without the `use` (`go test ./internal/chart/load -run TestWordFromUnreadImport -v | grep -q -- "--- PASS: TestWordFromUnreadImport"`)
- [ ] A feature-gated form after an unread import is accepted with a gap, and a file that parses with the feature off keeps that reading (`go test ./internal/chart/load -run TestFeatureFromUnreadImport -v | grep -q -- "--- PASS: TestFeatureFromUnreadImport"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a2a947-17e1-7d3d-89dd-808ce38a093b -->
## Read an attribute's argument as raw text

```yaml
title: Read an attribute's argument as raw text
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-24T18:18:00Z
updated: 2026-12-26T00:44:36.660873739Z
sessions:
- start_sha: 69675a99c2431dbe853a8cf69c3e249e0e94c5fb
  end_sha: 69675a99c2431dbe853a8cf69c3e249e0e94c5fb
  commits: 0
  started_at: 2026-12-26T00:44:03.317207167Z
  ended_at: 2026-12-26T00:44:03.697328859Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-188
  timestamp: 2026-12-26T00:44:03.317207167Z
- state: done
  actor: agent:83bb085ccd05-188
  timestamp: 2026-12-26T00:44:03.697328859Z
```

## Why

The chart refuses an attribute whose argument holds a comma or a space: `my $x :Foo(a,b);`, `sub f :ATTR(CODE,BEGIN) { 1 }`. perl 5.42.0 parses the argument as raw text up to the matching parenthesis, and `psc` on RD accepts both forms today. In 5,510 library and CPAN files it stops 9 (through `Dancer2::Plugin`). Found while planning 01a2a945.

## What

Read an attribute's argument as perl does: raw text with balanced parentheses and backslash escapes, for `sub`, anonymous subs, `my`/`our`/`state` and class syntax. Whether the attribute is a valid one is perl's (or a handler's) question at compile time, not the parser's.

## Acceptance criteria

- [ ] The forms above parse, with nested and escaped parentheses, and an unbalanced one is refused (`go test ./internal/chart/... -run TestAttributeText -v | grep -q -- "--- PASS: TestAttributeText"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

Done with perigrin/pvm#875; its test is TestAttributeText in internal/chart/forest.

<!-- zhi:issue 01a2aabe-82cc-74a0-a147-009216e25275 -->
## Do not read an operator after return, an opening parenthesis, a colon or a list comma

```yaml
title: Do not read an operator after return, an opening parenthesis, a colon or a list comma
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T01:09:01.772574656Z
updated: 2026-12-25T11:24:45.476858663Z
sessions:
- start_sha: 50a42cc67c3672b76bc4f4c8f22089892fea4ed4
  end_sha: 50a42cc67c3672b76bc4f4c8f22089892fea4ed4
  commits: 0
  started_at: 2026-12-25T11:17:32.356446674Z
  ended_at: 2026-12-25T11:17:32.713708732Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-168
  timestamp: 2026-12-25T11:17:32.356446674Z
- state: done
  actor: agent:83bb085ccd05-168
  timestamp: 2026-12-25T11:17:32.713708732Z
```

`return -1` and `push @a, -1` have only the term reading in perl. The chart kept an operator reading of the next token as well. Branch `chart/term-after-operator`.

Known limits: `*CORE::GLOBAL::hex` keeps both readings; `hex *{$y}` after an override of prototype `()`, `fc *{$y}` and `foo(-M x $y)` are refused.

## Acceptance criteria

- [ ] The chart and lexer tests pass (`go test ./internal/chart/... && go test ./internal/lexer/...`)

## Restored

This replaces issue `01a2a5c1`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-8a02-7528-b24b-e36b37b2aa48 -->
## Start a repeated word with the reading it was last decided to have

```yaml
title: Start a repeated word with the reading it was last decided to have
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T01:09:03.618787449Z
updated: 2026-12-25T11:17:32.280151089Z
sessions:
- start_sha: 50a42cc67c3672b76bc4f4c8f22089892fea4ed4
  end_sha: 50a42cc67c3672b76bc4f4c8f22089892fea4ed4
  commits: 0
  started_at: 2026-12-25T11:17:17.445444372Z
  ended_at: 2026-12-25T11:17:17.735117287Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-167
  timestamp: 2026-12-25T11:17:17.445444372Z
- state: done
  actor: agent:83bb085ccd05-167
  timestamp: 2026-12-25T11:17:17.735117287Z
```

Many divisions or repeated words in one file made the fix-up take a new path for each: 2,000 lines with 50 divisions took 3.7 s. Branch `chart/repeat-words`; it merges in one pull request with the issue that replaces 01a2a5c1.

## Acceptance criteria

- [ ] A guess changes no result (`go test ./internal/chart/forest -run TestGuessChangesNothing -v | grep -q -- "--- PASS: TestGuessChangesNothing"`)

## Restored

This replaces issue `01a2a5ac`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-90e7-7c14-90a9-1864e48a14de -->
## Read what a module's import turns on, from its source

```yaml
title: Read what a module's import turns on, from its source
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a2aabe-98a0-7c82-ba68-56dcf1ff74d4
- 01a2aabe-a19e-7b16-802d-a5f7f5d75301
created: 2026-12-25T01:09:05.383651304Z
updated: 2026-12-25T12:26:40.029082963Z
sessions:
- start_sha: 609a455c87616f5f383f901a925655a5b2d886cd
  end_sha: 609a455c87616f5f383f901a925655a5b2d886cd
  commits: 0
  started_at: 2026-12-25T12:25:54.3735312Z
  ended_at: 2026-12-25T12:25:54.972317303Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-169
  timestamp: 2026-12-25T12:25:54.3735312Z
- state: done
  actor: agent:83bb085ccd05-169
  timestamp: 2026-12-25T12:25:54.972317303Z
```

The loader reads the hints a module's `import` sets, such as Mojo::Base's, instead of leaving a gap. Only a write to `$^H` or `%^H` is a hint call; a sub assigned to a glob in the file's own BEGIN belongs to that file; `\&{...}` and `\&$x` are not calls. Branch `chart/real-imports`.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a4ae`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-98a0-7c82-ba68-56dcf1ff74d4 -->
## Cache the modules the chart loader has read

```yaml
title: Cache the modules the chart loader has read
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a2aabe-90e7-7c14-90a9-1864e48a14de
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T01:09:07.360766357Z
updated: 2026-12-26T03:14:23.155302452Z
sessions:
- start_sha: a4e86f4959fefbc6924ff7e6c728cc824e143397
  end_sha: da1f93a67b5188fffdc8c0060e12b16ccfb12c56
  commits: 0
  started_at: 2026-12-26T01:15:45.74910632Z
  ended_at: 2026-12-26T03:13:36.216835511Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-189
  timestamp: 2026-12-26T01:15:45.74910632Z
- state: done
  actor: agent:83bb085ccd05-189
  timestamp: 2026-12-26T03:13:36.216835511Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

perigrin: "Yes set up a cache like RD has so we stop re-parsing modules". Only the final path's build is kept; recorded statements are replayed; the limit is 80 MiB by its own estimate (160 at first; lowered by the orchestrator on 2026-12-26 after measuring: over the core library 190 MB less at the peak for 0.9 s more). A module where a BEGIN block that reads its own path ran on an abandoned path is not cached. Branch `chart/module-cache`.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a4e6`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-a19e-7b16-802d-a5f7f5d75301 -->
## Read a package statement inside a BEGIN block

```yaml
title: Read a package statement inside a BEGIN block
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a2aabe-90e7-7c14-90a9-1864e48a14de
created: 2026-12-25T01:09:09.662057459Z
updated: 2026-12-26T03:53:15.471043933Z
sessions:
- start_sha: e18c3b99a3ee7b87e2d6cd54a6b60fe5f10f5496
  end_sha: e18c3b99a3ee7b87e2d6cd54a6b60fe5f10f5496
  commits: 0
  started_at: 2026-12-26T03:52:30.472680821Z
  ended_at: 2026-12-26T03:52:30.762592685Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-192
  timestamp: 2026-12-26T03:52:30.472680821Z
- state: done
  actor: agent:83bb085ccd05-192
  timestamp: 2026-12-26T03:52:30.762592685Z
```

A `package` inside BEGIN decides which package the subs and imports after it belong to. It follows on the branch `chart/real-imports`.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a42d`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-acf7-7983-8a3c-4e0db1acda83 -->
## Leave a gap where use constant has a computed name

```yaml
title: Leave a gap where use constant has a computed name
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T01:09:12.567488989Z
updated: 2026-12-25T04:37:51.035387113Z
sessions:
- start_sha: f050dc3239a9ef3ffcfbcda309769c8af711af33
  end_sha: f050dc3239a9ef3ffcfbcda309769c8af711af33
  commits: 0
  started_at: 2026-12-25T04:37:40.808735967Z
  ended_at: 2026-12-25T04:37:41.531917383Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-166
  timestamp: 2026-12-25T04:37:40.808735967Z
- state: done
  actor: agent:83bb085ccd05-166
  timestamp: 2026-12-25T04:37:41.531917383Z
```

A name in `use constant` that the loader cannot compute was dropped without a word. It is a gap instead. Also: a module that exports a computed constant, `use constant "\x46OO" => 1`, `use constant ff, 1`. Branch `chart/constant-gap`.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a4cb-924d`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-b323-7e2b-b4c7-a16bc95a33cf -->
## Accept the core library modules the chart refuses: BEGIN, autouse and typed my

```yaml
title: "Accept the core library modules the chart refuses: BEGIN, autouse and typed my"
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a2aabe-b9ce-716b-bd3f-b6ef53dab030
created: 2026-12-25T01:09:14.14763176Z
updated: 2026-12-25T13:24:27.735020285Z
sessions:
- start_sha: 633e0220b1a9fb5fdad00eee6448e1f03566717f
  end_sha: 633e0220b1a9fb5fdad00eee6448e1f03566717f
  commits: 0
  started_at: 2026-12-25T13:15:34.083438622Z
  ended_at: 2026-12-25T13:23:23.935318438Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-170
  timestamp: 2026-12-25T13:15:34.083438622Z
- state: done
  actor: agent:83bb085ccd05-170
  timestamp: 2026-12-25T13:23:23.935318438Z
```

The first of two pull requests for perigrin's "those 12 and the 17 neither accept". An `if` or `eval` in BEGIN, `use autouse` by name, and `my Dog $spot` after a load that could not be followed. Branch `chart/core-files`.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a4e0`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-b9ce-716b-bd3f-b6ef53dab030 -->
## Accept the last seven core library modules the chart refuses

```yaml
title: Accept the last seven core library modules the chart refuses
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a2aabe-b323-7e2b-b4c7-a16bc95a33cf
created: 2026-12-25T01:09:15.854548584Z
updated: 2026-12-26T07:13:28.241103551Z
sessions:
- start_sha: 03d47fd878ef67ca9aa7905a55ed2c34ee42dfd2
  end_sha: 03d47fd878ef67ca9aa7905a55ed2c34ee42dfd2
  commits: 0
  started_at: 2026-12-26T06:49:02.932233145Z
  ended_at: 2026-12-26T06:49:03.238821183Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-178
  timestamp: 2026-12-26T06:49:02.932233145Z
- state: done
  actor: agent:83bb085ccd05-178
  timestamp: 2026-12-26T06:49:03.238821183Z
```

CPAN::Shell, Pod::Man, Pod::ParseLink, Pod::Text, Pod::Text::Color, Pod::Text::Overstrike, Pod::Text::Termcap, and `or {}` in Type::Utils. Lexer fixes. Branch `chart/core-lexer`.

## Acceptance criteria

- [ ] The chart and lexer tests pass (`go test ./internal/chart/... && go test ./internal/lexer/...`)

## Restored

This replaces issue `01a2a309`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aabe-c351-7ce4-b0b1-2d031ca24482 -->
## Let a type library say that a module adds a word

```yaml
title: Let a type library say that a module adds a word
state: pending
urgency: normal
milestone: chart-consumer-api-a
created: 2026-12-25T01:09:18.289869789Z
updated: 2026-12-26T12:23:00.092977517Z
```

For the modules that plug into perl's parser. The spelling is `sub try :keyword(CORE::try);`: the word reads as perl's own. A bare `:keyword` marks a word that is added and that we cannot read. The spelling is the orchestrator's choice of the worker's proposal; perigrin's answer to the question was "Try is a builtin now". Object::Pad's `role` reads as `class`: perigrin, "Read it as class (Recommended)". A form that perl's own construct lacks is a note. Object::Pad below 0.821 is a gap.

## Acceptance criteria

- [ ] The loader tests pass (`go test ./internal/chart/load/...`)

## Restored

This replaces issue `01a2a01c-8363`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.


## State, 2026-12-26

Left until after the release, and no longer blocking the milestone's close (orchestrator's call). Over Chalk, the unit corpus and perl 5.42.0's lib there is one use, `Object::Pad 0.66`, which the version rule leaves a gap anyway. Plain `try`/`catch ($e)` and `class` after an unread module are already accepted with a note.

RD's reader and the chart both accept the spelling; the chart then ignores it. Left are about 110 to 140 lines in tpm, lexer, lex, load and psc, the `.tpm` files and tests. The criterion above passes without the work, so it needs one that names a test:

- [ ] A word marked `:keyword(CORE::try)` reads as perl's own, and one marked `:keyword` leaves a gap (`go test ./internal/chart/load -run TestKeywordFromTypeLibrary -v | grep -q -- "--- PASS: TestKeywordFromTypeLibrary"`)

<!-- zhi:issue 01a2aabe-cf68-73fb-94eb-19540750edfe -->
## Find again the syntax the chart still gets wrong, and file it

```yaml
title: Find again the syntax the chart still gets wrong, and file it
state: pending
urgency: normal
milestone: chart-consumer-api-a
created: 2026-12-25T01:09:21.384563478Z
updated: 2026-12-25T02:47:57.185520632Z
```

Seventeen or so small issues waited until after the cutover, and their texts are lost. What is still known of them: `indirect` (01a29a03), the features in force inside a here-document and a qualified import (01a2a11f), an inherited `import` (01a2a4ee), `break` and bare `continue` before `/ < % &` (01a25e59-df28), `print $x \1` accepted though perl refuses it.

Run the chart and perl 5.42.0 over the corpora, the core library and the CPAN sets, group what differs by cause, and file an issue for each cause. Where the chart is worse than RD, it is fixed before the cutover.

## Found since

- A tab in an ordinary sub's empty prototype: `sub foo (<tab>) {5} $_ = foo - $y;` keeps only the negation where perl 5.42.0 subtracts. Four places in `internal/chart/forest` strip blanks only; `emptyProto`, from the `return -1` work, does it right.

## Acceptance criteria

- [ ] The report is there (`test -n "$(ls docs/assessments/*chart*syntax*.md 2>/dev/null)"`)

## Restored

This replaces issue `01a2993b, 01a29a03, 01a29a89, 01a29b13, 01a29b62 (two), 01a29c05, 01a29c69, 01a2a3c9, 01a2a3ef, 01a2a4cb (two), 01a2a11f, 01a2a17c, 01a2a4ee, 01a2a576, 01a2a5bf, 01a25e59-df28`, whose text was lost with a machine on 2026-12-25. It is written from the session's notes and is shorter than the original. The orchestrator wrote it.

<!-- zhi:issue 01a2aae4-d9fc-7cfb-91a4-38c35bc20369 -->
## Find a constant sub by its package as well as its name

```yaml
title: Find a constant sub by its package as well as its name
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-25T01:50:54.460509213Z
updated: 2026-12-26T12:13:12.03546493Z
sessions:
- start_sha: 589729c0dd7cd615407cd0587703a6370ffad258
  end_sha: 7408d62003bb45fcea6c62c4a2070d982719744e
  commits: 0
  started_at: 2026-12-26T00:37:29.948451334Z
  ended_at: 2026-12-26T12:10:38.080175548Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-185
  timestamp: 2026-12-26T00:37:29.948451334Z
- state: done
  actor: agent:83bb085ccd05-185
  timestamp: 2026-12-26T12:10:38.080175548Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

The chart refuses valid Perl where a constant sub is used from another package:

    sub A () {1}    package Z; my $x = main::A / 2;
    sub Z::A () {1} package Z; my $x = A / 2;

perl 5.42.0 compiles both, with `$x` as 0.5, and `psc check` on RD accepts both. The lexer keeps the subs with an empty prototype by bare name for the whole file (`constSubs` in `internal/lexer`, marked there as a shortcut), so a qualified name is not found, and a name of one package may be taken for another's. Found by the worker on `chart/constant-gap`; the defect is on `pu`.

## What

Key these subs by package and name, and look a word up as perl does: qualified as written, otherwise in the package in force. A `use constant` name follows the same rule. If the change breaks an RD, lower, infer or psc test, it goes behind the option the chart sets.

## Acceptance criteria

- [ ] Both programs parse with `/` as division, and `sub A () {1} package Z; my $x = A / 2;` reads `A` as perl does (`go test ./internal/chart/... -run TestConstantSubByPackage -v | grep -q -- "--- PASS: TestConstantSubByPackage"`)
- [ ] The lexer and RD tests pass (`go test ./internal/lexer ./internal/parse`)

<!-- zhi:issue 01a2aaeb-0cb5-720f-b5aa-c48ba073b50f -->
## Take every fact about a builtin from CORE.tpm

```yaml
title: Take every fact about a builtin from CORE.tpm
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecb7-7d24-b556-c7dfdf954cbb
created: 2026-12-25T01:57:40.661491313Z
updated: 2026-12-25T03:28:53.052751474Z
```

## Why

perigrin, 2026-12-25, on six builtins that the new inference listed by hand: "It should have been put into core.tpm when we build core.tpm". The earlier rulings say the same: the tables come from `CORE.tpm`. Facts about builtins are still written by hand in code that stays after the RD parser is deleted:

- `internal/lexer/keyword.go` and `lexer.go`: which builtins take no argument, one or a list, and which take a handle
- `internal/lexer/keyword.go`, `statementModifiers`: `if`, `unless`, `while`, `until`, `for`, `foreach`, which are keywords and come from the grammar
- `internal/chart/forest/resolve.go` (`fileOps`) and `facts.go` (the cases over `keys`, `push`, `print` and others)
- `internal/chart/grammar/perly.go` (`xrefListOperators` and the list beside it)
- `internal/infer/node_expr.go`: `eval` with `sort`, and `pop` with `shift`; `TestNodeInferCoreTablesFromTpm` names these two and fails when one goes
- the chart's `featureOf`: which feature turns on `fc`, `any`, `all` and others; `CORE.tpm` has no way to say it yet
- `internal/chart/load/builtins.go`: the prototypes of `builtin::`, a copy perigrin allowed until RD goes

`internal/infer/calls.go` has more, but it is part of the old inference and is deleted with it.

## What

List every hand-written table of builtins in the chart, the lexer and the new inference. For each, say whether `CORE.tpm` states the fact, could state it, or whether it belongs to the grammar (perigrin: keywords belong there). Read the first kind from `CORE.tpm`, add the second kind to it, and leave the third with one line saying why. `builtin::` gets a `.tpm` of its own. A test fails on any new list of builtins in Go, map or `case`, that is not on the short list of grammar tables.

Also correct `^^=` in `CORE.tpm`: its left side is `\$x`, but perl 5.42.0 compiles `@a ^^= 1` and dies only when it runs, so `ref_scalar_slot` claims a refusal perl does not make.

The list above comes from one search and is not complete.

## Acceptance criteria

- [ ] No hand-written builtin table is left outside the listed grammar tables, and the check fails when one is added (`go test ./internal/chart/... -run TestBuiltinTablesComeFromCore -v | grep -q -- "--- PASS: TestBuiltinTablesComeFromCore"`)
- [ ] The lexer, chart and inference tests pass (`go test ./internal/lexer ./internal/chart/... ./internal/infer`)

<!-- zhi:issue 01a2ab3e-884f-7c53-824e-ab8304bf9f23 -->
## Read a brace after a sub with a scalar prototype as perl does

```yaml
title: Read a brace after a sub with a scalar prototype as perl does
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-25T03:28:51.79159631Z
updated: 2026-12-26T12:13:41.249392366Z
sessions:
- start_sha: 589729c0dd7cd615407cd0587703a6370ffad258
  end_sha: 7408d62003bb45fcea6c62c4a2070d982719744e
  commits: 0
  started_at: 2026-12-26T00:37:30.421312306Z
  ended_at: 2026-12-26T12:13:18.043721116Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-186
  timestamp: 2026-12-26T00:37:30.421312306Z
- state: done
  actor: agent:83bb085ccd05-186
  timestamp: 2026-12-26T12:13:18.043721116Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

The chart refuses `sub f($) {1} f {1};`. perl 5.42.0 compiles it, reading `{1}` as an anonymous hash, and `psc check` on RD accepts it. Found in the review of `infer/refusal-codes`; the defect is in the chart, not on that branch.

## What

After a sub whose prototype wants a scalar, a `{` starts a term, so perl's own look-ahead decides between a hash and a block there. Follow it for every prototype whose first slot is not `&`: `$`, `_`, `;$`, `\%` and the others, each checked with perl.

## Acceptance criteria

- [ ] A table of prototypes against `f {1};`, `f {a => 1};` and `f {};` agrees with perl 5.42.0 (`go test ./internal/chart/... -run TestBraceAfterPrototypedSub -v | grep -q -- "--- PASS: TestBraceAfterPrototypedSub"`)

<!-- zhi:issue 01a2ab5e-9996-73fc-af87-7f64fb6e84e2 -->
## Read what follows an overridden builtin by the sub's own prototype

```yaml
title: Read what follows an overridden builtin by the sub's own prototype
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-25T04:03:53.366183006Z
updated: 2026-12-26T12:14:07.900643151Z
sessions:
- start_sha: 589729c0dd7cd615407cd0587703a6370ffad258
  end_sha: 7408d62003bb45fcea6c62c4a2070d982719744e
  commits: 0
  started_at: 2026-12-26T00:37:30.884083235Z
  ended_at: 2026-12-26T12:13:42.176054467Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-187
  timestamp: 2026-12-26T00:37:30.884083235Z
- state: done
  actor: agent:83bb085ccd05-187
  timestamp: 2026-12-26T12:13:42.176054467Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

    use subs 'hex'; sub hex () {5} sub foo {1} $_ = hex * foo 3, 4;

perl 5.42.0 compiles this and `psc check` on RD accepts it; the chart refuses it. With `sub foo ($)`, `hex * foo - 2` is accepted but read as a subtraction, where perl negates the 2. And `hex & 3` with an overridden `hex` is read as a call to `&3`. All three are on pu, and `chart/repeat-words` does not change them. Found in its review.

## What

A sub that takes a builtin's place brings its own prototype, and what may follow the word comes from that prototype, as for any other sub: after `()` an operator stands. Cover what the README lists as the limit on what follows an overridden builtin: `/`, `%`, `x`, `&`, `*{$y}` and `* foo`. Overrides by `use subs`, by an import, by `CORE::GLOBAL`, and a sub named `lock`. Which words can be overridden comes from the `:strong` marks, not from a list in Go.

## Acceptance criteria

- [ ] Each operator after each kind of override reads as perl 5.42.0 reads it (`go test ./internal/chart/... -run TestOperatorAfterOverride -v | grep -q -- "--- PASS: TestOperatorAfterOverride"`)

<!-- zhi:issue 01a2abc1-9bae-763f-9f8e-a5a03e47f728 -->
## Read x as a word wherever perl expects a term

```yaml
title: Read x as a word wherever perl expects a term
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T05:52:01.96606567Z
updated: 2026-12-26T00:15:33.846074174Z
sessions:
- start_sha: 680c40bf8fdcd00591a2a2ef575aef82cc3c8a00
  end_sha: 680c40bf8fdcd00591a2a2ef575aef82cc3c8a00
  commits: 0
  started_at: 2026-12-26T00:15:06.569006498Z
  ended_at: 2026-12-26T00:15:06.88000791Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-183
  timestamp: 2026-12-26T00:15:06.569006498Z
- state: done
  actor: agent:83bb085ccd05-183
  timestamp: 2026-12-26T00:15:06.88000791Z
```

## Why

`$z = x $y;` is `$z = $y->x` to perl 5.42.0, and `foo(x $y)`, `!x $y` and `abs(x $y)` are read the same way. `psc check` on RD accepts the first two. The chart refuses them: it reads a word `x` as a method call before its object only where a statement starts (`addStatementX` in internal/chart/grammar/perly.go). After a named operator such as `abs`, a wrong reading as repetition hid this until `chart/repeat-words`; `binmode x $y` is accepted only because `x` is taken as a filehandle, which is also wrong. A false error that RD does not give, so it goes in before `psc` moves to the chart.

## What

Read `x` as a word wherever perl's lexer expects a term (`KEY_x` in toke.c falls through to a plain word there), not only where a statement starts. `x` where an operator is expected stays repetition.

**Left out: `binmode x $y`** (the orchestrator, 2026-12-25). Whether a lowercase word after a filehandle operator is the handle depends on the handle being open and on the `indirect` feature. A first attempt refused `open(fh, "<x"); printf fh $y{a}, 1;`, which perl accepts. It keeps pu's reading, as a filehandle, and is a known gap in the README.

## Acceptance criteria

- [ ] The forms above except `binmode x $y`, and `$a x $b`, `(1) x 3` and `x => 1`, agree with perl 5.42.0 (`go test ./internal/chart/... -run TestWordXAsTerm -v | grep -q -- "--- PASS: TestWordXAsTerm"`)

<!-- zhi:issue 01a2ae49-8501-786f-8ef0-da72471a4806 -->
## Explain the growth of the chart's allocations and resolve time

```yaml
title: Explain the growth of the chart's allocations and resolve time
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-25T17:39:43.489497899Z
updated: 2026-12-26T14:27:14.074864629Z
sessions:
- start_sha: ff9a66113db8e5b30a4e57ccda3630594ca95f4b
  end_sha: 221f30be315f6127423c1319804f6add1646b4aa
  commits: 0
  started_at: 2026-12-26T00:07:52.370455724Z
  ended_at: 2026-12-26T14:27:13.989795069Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-184
  timestamp: 2026-12-26T00:07:52.370455724Z
- state: done
  actor: agent:83bb085ccd05-184
  timestamp: 2026-12-26T14:27:13.989795069Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_longlist_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Why

Two of the ratchet's figures grew over several merges without failing it, and nobody has explained them. The orchestrator wants the cause known before a release candidate.

- `alloc-per-token-chart`: baseline 6.753, 8.896 at perigrin/pvm#867, 9.436 at perigrin/pvm#868. It does not depend on the load of the machine.
- The resolve stage's speed: baseline 0.18, 0.83 at perigrin/pvm#867, 0.90 at perigrin/pvm#868.

## What

Measure both at the merges since the baseline was taken, name the merges that raised them and why, and fix what is waste. A baseline goes up only with perigrin's word.

## Acceptance criteria

- [ ] An assessment names the merge and the cause for each figure (`grep -rlq "alloc-per-token-chart" docs/assessments/chart-consumer-api/`)

<!-- zhi:issue 01a2ae4b-a73c-77ab-b3b2-32135f7909cc -->
## Read attribute arguments as text, and numbers before a concatenation

```yaml
title: Read attribute arguments as text, and numbers before a concatenation
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T17:42:03.32469448Z
updated: 2026-12-26T00:44:22.525647859Z
sessions:
- start_sha: 21567a261b11a5879c7cb33f377886749d909d10
  end_sha: 69675a99c2431dbe853a8cf69c3e249e0e94c5fb
  commits: 0
  started_at: 2026-12-25T17:42:24.987012932Z
  ended_at: 2026-12-26T00:43:42.62996495Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-172
  timestamp: 2026-12-25T17:42:24.987012932Z
- state: done
  actor: agent:83bb085ccd05-172
  timestamp: 2026-12-26T00:43:42.62996495Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Why

`psc check` on RD and perl 5.42.0 accept these, and the chart refuses them. Found by the count over 9,392 files for `chart/unread-word`, 2026-12-25. They are ordinary code, so the orchestrator placed them before the switch (01a27252-ec46).

- Attribute arguments that hold a comma or other text: `my $x :Foo(1,2);`, `sub t :Test(startup => 1) { }` (Test::Class), `sub Demo :ATTR(CODE,BEGIN) { }`. perl takes everything between the brackets as text, whatever it holds. RD refuses `:Regex(^foo$)`; perl accepts it.
- A hex, binary or octal number followed by the concatenation operator: `$x = 0x30."";`
- A version literal followed by the operator at the end of a line: `my $x = 1.2.3.`, a newline, `4;`

`<<` as an operator in code inside quotes (`s/a/1<<6/e`, `"@{[ 1<<6 ]}"`, `(?{ 1<<6 })`) belongs here too as far as `chart/ternary-sub` has not fixed it.

## What

An attribute's argument is one piece of text to its closing bracket, as perl's lexer scans it. The arguments perl itself reads, such as `:isa(A 1.0)` and `:prototype($$)`, keep their own reading.

## Acceptance criteria

- [ ] The forms above and their neighbours agree with perl 5.42.0 (`go test ./internal/chart/... -run TestAttributeText -v | grep -q -- "--- PASS: TestAttributeText"`)
- [ ] The numbers before `.` agree with perl 5.42.0 (`go test ./internal/chart/... -run TestNumberBeforeConcat -v | grep -q -- "--- PASS: TestNumberBeforeConcat"`)

<!-- zhi:issue 01a2ae74-6cf8-76c4-ad3f-99678dca2a10 -->
## Do not count arguments for an ampersand name without brackets

```yaml
title: Do not count arguments for an ampersand name without brackets
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T18:26:35.384195482Z
updated: 2026-12-25T23:50:07.15357369Z
sessions:
- start_sha: fef9a3a5a72594234c9fa82ef51085b57a051cda
  end_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  commits: 0
  started_at: 2026-12-25T18:26:38.174143215Z
  ended_at: 2026-12-25T23:49:46.079282203Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-173
  timestamp: 2026-12-25T18:26:38.174143215Z
- state: done
  actor: agent:83bb085ccd05-173
  timestamp: 2026-12-25T23:49:46.079282203Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/port_classes_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Why

`defined &floor` gives the new infer's error that `floor` is called without its argument. perl 5.42.0 calls nothing there: `defined &NAME` asks whether the sub exists. Seen on pu fb92a03c7 in T1's cpan_tooling_posix_yaml_syck.t, found by the author of perigrin/pvm#869, 2026-12-25. `defined &name` is ordinary code, so the orchestrator placed this before the switch (01a27252-ec46).

## What

`&name` without brackets is never checked against the sub's prototype or signature: not in `defined &name`, `exists &name`, `\&name`, `goto &name`, nor in `&name;`, which passes the caller's @_. `&name(...)` ignores the prototype too; a signature still counts the arguments.

## Acceptance criteria

- [ ] The forms above agree with perl 5.42.0 (`go test ./internal/infer/... -run TestAmpersandNameArity -v | grep -q -- "--- PASS: TestAmpersandNameArity"`)

<!-- zhi:issue 01a2ae78-0998-7e7b-9b9e-54e20ffdc57f -->
## Record narrowed variables and main's subs in the symbol table as before

```yaml
title: Record narrowed variables and main's subs in the symbol table as before
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
created: 2026-12-25T18:30:32.088276094Z
updated: 2026-12-25T23:48:58.814031476Z
sessions:
- start_sha: 92b71f09baefdc7dae73dabe1d05403cb79a586c
  end_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  commits: 0
  started_at: 2026-12-25T18:30:33.941006276Z
  ended_at: 2026-12-25T23:48:39.696194374Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-174
  timestamp: 2026-12-25T18:30:33.941006276Z
- state: done
  actor: agent:83bb085ccd05-174
  timestamp: 2026-12-25T23:48:39.696194374Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/port_classes_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Why

On dff9248a1 the new infer matches 121 of the 227 perl-recorded goldens in internal/infer/testdata/lowered. 63 of the 106 misses are in its symbol table, not in a type (measured by the author of 01a27252-ec34, 2026-12-25):

- 52 lack a symbol for a narrowed variable: in `if (defined $x) { ... }` the old infer also lists `$x` with its type inside the branch; the new one lists only the declaration.
- 11 differ in a name only: the new infer writes `main::foo`, the goldens `foo`.

psc's editor looks a symbol up by its name for hover, so both would show to a person. G5 forbids editing the goldens for this, and the known-miss list is only for a reading infer picks and perl does not have. So infer records both as the old one does; the test does not hide them.

## Acceptance criteria

- [ ] A narrowed variable has its symbol inside the branch, and a sub of main its plain name (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestSymbolsLikeGoldens$" -v 2>&1 | grep -q -- "--- PASS: TestSymbolsLikeGoldens ("'`)

<!-- zhi:issue 01a2ae78-12e0-785b-9beb-7609024a2c28 -->
## Give the new infer the types the perl-recorded goldens hold

```yaml
title: Give the new infer the types the perl-recorded goldens hold
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
created: 2026-12-25T18:30:34.464667252Z
updated: 2026-12-25T23:49:21.245079025Z
sessions:
- start_sha: 92b71f09baefdc7dae73dabe1d05403cb79a586c
  end_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  commits: 0
  started_at: 2026-12-25T18:30:36.046175337Z
  ended_at: 2026-12-25T23:48:59.640931377Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-175
  timestamp: 2026-12-25T18:30:36.046175337Z
- state: done
  actor: agent:83bb085ccd05-175
  timestamp: 2026-12-25T23:48:59.640931377Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/port_classes_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Why

On dff9248a1 the new infer matches 121 of the 227 perl-recorded goldens in internal/infer/testdata/lowered. 43 of the 106 misses are types, symbols of another kind, or a diagnostic (measured by the author of 01a27252-ec34, 2026-12-25):

- Most are wider than perl's answer: `$1` after a match, `$r->[0]`, slices, `\&f` and `sprintf("%d")` are Scalar or Str where the golden is exact.
- Some are false: an element of `keys %h`, `sort @n` or `map { "x$_" } @n` is typed Int, because `elemType` falls back to the type of the whole expression, which there is a count.
- One diagnostic is missing: `$a[$x]` with `$x` an array reference (vars/index_ref.pl).

G5 forbids editing the goldens for this, and the known-miss list is only for a reading infer picks and perl does not have. So they are fixed in infer.

## What

False types first, then the diagnostic, then the wide ones. Where perl 5.42.0's own answer speaks against a golden, stop and bring it to the orchestrator with that answer; perigrin decides about the golden.

## Acceptance criteria

- [ ] No element of a list-returning builtin is typed by the builtin's count (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestElementTypeOfListBuiltins$" -v 2>&1 | grep -q -- "--- PASS: TestElementTypeOfListBuiltins ("'`)
- [ ] Every golden the old infer matches is matched by the new one, or is named here with perigrin's ruling (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNewInferOnLoweredGoldens$" -v 2>&1 | grep -q -- "--- PASS: TestNewInferOnLoweredGoldens ("'`)

<!-- zhi:issue 01a27252-ec34-7872-8ea7-1ee72bf8ea89 -->
## Govern the perl-recorded infer goldens by a known-miss list, and run the infer golden ratchet on the new infer

```yaml
title: Govern the perl-recorded infer goldens by a known-miss list, and run the infer golden ratchet on the new infer
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ebfb-7a7a-834b-c37132fc43e2
- 01a27252-eaed-7ca4-be91-28b332b636a4
- 01a2ae78-0998-7e7b-9b9e-54e20ffdc57f
- 01a2ae78-12e0-785b-9beb-7609024a2c28
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a27252-eca6-7cdb-8c8c-015a74d7a787
created: 2026-12-14T02:12:46.772461107Z
updated: 2026-12-26T02:19:59.288822622Z
sessions:
- start_sha: d37ba6e3bf16ec3f822a2b33d072f6b00485f370
  end_sha: fde9733ae6a4e096e7bf943ed11a68585ccf1b8d
  commits: 0
  started_at: 2026-12-25T23:51:09.372870586Z
  ended_at: 2026-12-26T02:19:14.154161089Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-180
  timestamp: 2026-12-25T23:51:09.372870586Z
- state: done
  actor: agent:83bb085ccd05-180
  timestamp: 2026-12-26T02:19:14.154161089Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Prerequisites

- [ ] Report survivors that disagree as G8 diagnostics, bound infer's branching, and build the CST from infer's choices
- [ ] Give psc a repeatable -I in perl's order, drop the file's directory and project lib from its roots, and pass -I in every fixture that relied on them

## Context

- paths: `internal/infer/golden_test.go` (`TestLoweredGoldenRatchet`), `internal/infer/precision_test.go` (`TestInferencePrecision`), `internal/infer/testdata/lowered/matching.txt`, the known-miss list (new; home and format the builder's), a checksum manifest of the goldens (new), the milestone body (G5's two golden lines)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/infer/golden_test.go`, `internal/infer/testdata/lowered/`

G5. The goldens under `internal/infer/testdata/lowered` are written from what perl does. A G1a miss never edits one: the fixture leaves `matching.txt` and enters the known-miss list with its reason, the one way the list may shrink. The list governs every reader of those goldens: each skips a listed miss and fails if it starts matching. This issue builds the list, runs the infer ratchet on the new `infer` under it, and gives `psc`'s readers the shared check they adopt when `psc` moves.

- R12a / H-R8 / I-R5 / J-R9 / G7-R1: the list's home, format and two-way check (a listed miss that matches fails; a mismatch not listed fails); never-matched fixtures are kept apart from misses.
- P19 / F15 / J-R10 / F16: each entry records the node, the rule that picked, the reading kept and perl's.
- R8: a lowered fixture that gains a G8 diagnostic is a known miss with its reason, unless perl's reading is among agreeing survivors.
- R12b (count): settle 227 fixtures and 227 `matching.txt` lines on `4413be47` against the 229 cited; record which is right.
- J-R11: the ratchet's comment no longer says `matching.txt` only grows.
- F18: `TestInferencePrecision`'s perl floor gets the known-miss route.
- No perl-recorded golden is edited: a committed checksum manifest of every `.golden` at `4413be47`, and a test that every golden still matches it, wherever the directory later moves.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Write `TestKnownMissListTwoWay` (a listed miss that matches fails, and an unlisted mismatch fails). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestKnownMissListTwoWay$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestKnownMissEntriesComplete` (every entry names the node, the rule that picked, the reading kept and perl's, and a reason). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestKnownMissEntriesComplete$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestPerlRecordedGoldensUnedited` (every perl-recorded golden matches its checksum at `4413be47`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestPerlRecordedGoldensUnedited$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestInferencePrecisionKnownMiss` (`TestInferencePrecision`'s perl floor counts a listed miss as listed, not as a regression). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run '^TestInferencePrecisionKnownMiss$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Point `TestLoweredGoldenRatchet` at the new `infer` under the list; enter each miss with its reason; commit the list and the ratchet change together.
- [ ] In the same pull request, replace the milestone's two G5 golden lines ("The issue that builds the list names its test here." and the no-edit line) with runnable commands: the first over `TestKnownMissListTwoWay` (the `psc` batch issue, `01a27252-ec46`, extends that command with its own `psc` readers' test when it writes it; this issue does not name a test that does not yet exist), the second over `TestPerlRecordedGoldensUnedited`; through `git zhi milestone show` / `milestone edit --body -`; check the stored body.
- [ ] **Mutation proof:** edit one golden byte; show `TestPerlRecordedGoldensUnedited` red; revert.
- [ ] **Docs (technical writer).** The known-miss list opens with a header saying what a listed miss is (a G1a miss, with its reason), which tests read it and skip a listed fixture, that a listed fixture which starts matching fails, and that moving a fixture from `matching.txt` to this list is the only way `matching.txt` shrinks.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] A listed miss that matches fails, and an unlisted mismatch fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissListTwoWay$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissListTwoWay ("'`)
- [ ] Every entry names the node, the rule that picked, the reading kept and perl's, and a reason (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissEntriesComplete$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissEntriesComplete ("'`)
- [ ] Every perl-recorded golden matches its checksum at `4413be47` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPerlRecordedGoldensUnedited$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRecordedGoldensUnedited ("'`)
- [ ] `TestInferencePrecision`'s perl floor counts a listed miss as listed, not as a regression (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestInferencePrecisionKnownMiss$" -v 2>&1 | grep -q -- "--- PASS: TestInferencePrecisionKnownMiss ("'`)
- [ ] The infer golden ratchet passes on the new `infer` under the known-miss list (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestLoweredGoldenRatchet$" -v 2>&1 | grep -q -- "--- PASS: TestLoweredGoldenRatchet ("'`)

### Negative Scenarios
- [ ] Every golden has a manifest line and every manifest line a golden: an added or removed golden fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPerlRecordedGoldensManifestComplete$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRecordedGoldensManifestComplete ("'`)
- [ ] Every fixture is in exactly one of `matching.txt`, the known-miss list and the never-matched list (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestLoweredFixturesPartitioned$" -v 2>&1 | grep -q -- "--- PASS: TestLoweredFixturesPartitioned ("'`)
- [ ] A known-miss entry naming a fixture that does not exist fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissEntryForMissingFixtureFails$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissEntryForMissingFixtureFails ("'`)
- [ ] A fixture listed twice in the known-miss list fails (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissDuplicateEntryFails$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissDuplicateEntryFails ("'`)
- [ ] A fixture that gains a G8 diagnostic is a listed miss, unless perl's reading is among agreeing survivors (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissG8FixtureListed$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissG8FixtureListed ("'`)
- [ ] The milestone's G5 golden lines are no longer prose: they name the no-edit test (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestPerlRecordedGoldensUnedited"'`)
- [ ] The milestone's G5 known-miss line is no longer prose: it names the two-way list test (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestKnownMissListTwoWay"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a2ae83-703f-7f68-bef0-eaa2da9f35b1 -->
## Narrow on every condition the old infer narrows on

```yaml
title: Narrow on every condition the old infer narrows on
state: done
urgency: normal
milestone: chart-consumer-api-a
blocks:
- 01a27252-ec46-76bb-8dd2-399184d82f82
created: 2026-12-25T18:42:59.263665235Z
updated: 2026-12-25T23:49:45.154973432Z
sessions:
- start_sha: 6118d1fd0b66c78a1e12cc1bbeb2cae47bf2ae04
  end_sha: 71be5cbd2edc06784312c2e3885a3a76c63c90b3
  commits: 0
  started_at: 2026-12-25T18:43:01.094299578Z
  ended_at: 2026-12-25T23:49:22.08122254Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-177
  timestamp: 2026-12-25T18:43:01.094299578Z
- state: done
  actor: agent:83bb085ccd05-177
  timestamp: 2026-12-25T23:49:22.08122254Z
observed_paths:
- CLAUDE.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/port_classes_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/refusal_codes_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
```

## Why

The old infer narrows a variable on conditions that the new one does not know yet. No golden shows them except the first, but the old infer uses them to stay silent on ordinary code, so without them the switch (01a27252-ec46) could bring false errors. Found by the author of `infer/golden-symbols`, 2026-12-25.

- `defined $a[0]` (flow/element_guard): a read of `$a[0]` uses the test, a write to `@a` ends it
- an assignment as the condition: `if (my $x = f()) { ... }`
- `ref($x) eq 'ARRAY'` and the other names ref returns
- the else side of a ternary
- the class name in `$x isa Foo` and `$x->isa('Foo')`

## What

Compare with the old infer's narrowing code, case by case, so that this list is complete. A fact that perl does not guarantee is not taken over, only named here.

## Acceptance criteria

- [ ] Each condition above narrows as perl 5.42.0 guarantees, and a write ends it (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestNarrowingLikeOldInfer$" -v 2>&1 | grep -q -- "--- PASS: TestNarrowingLikeOldInfer ("'`)
- [ ] No diagnostic on the two corpora appears that the old infer does not give, unless perl agrees with it (the comparison's result is recorded here before closing)

## The comparison's result (code of 70d60efb9, merged with perigrin/pvm#873 as 71be5cbd2)

- **Larger collection, 2,291 files:** the old infer gives 424 diagnostics, the new one 378. None is new. Of the 46 that went, 12 were false and 34 are undef values that are only possible, which stay silent by default.
- **Chalk, 1,217 files:** old 18, new 16. None is new. All 16 that both give are false, 15 of them from unary plus (issue 01a2af1a, to be fixed before the release).
- **3,257 small programs:** the new infer gives no false report where the old one is silent. It loses 79 true ones, in the six groups that internal/infer/README.md and TestAcceptedLostReports list.

<!-- zhi:issue 01a27252-ec46-76bb-8dd2-399184d82f82 -->
## Move psc check, analyze and parse onto the chart and the new infer, and the e2e harness off lower

```yaml
title: Move psc check, analyze and parse onto the chart and the new infer, and the e2e harness off lower
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
- 01a27252-eaed-7ca4-be91-28b332b636a4
- 01a2a945-45bf-7295-b5f8-77304eab1030
- 01a2abc1-9bae-763f-9f8e-a5a03e47f728
- 01a2a8f4-8643-7cce-8758-de1240a0b8d1
- 01a2ae4b-a73c-77ab-b3b2-32135f7909cc
- 01a2ae74-6cf8-76c4-ad3f-99678dca2a10
- 01a27252-ec80-7992-96c2-26e4cf2b8af8
- 01a2ae83-703f-7f68-bef0-eaa2da9f35b1
blocks:
- 01a27252-ec5a-706d-a4a2-21b1fb6ac5ba
- 01a27252-ec93-760c-b9fb-33e612619b81
- 01a27252-ecb7-7d24-b556-c7dfdf954cbb
- 01a2a8eb-c808-7f29-b274-ee58d5da03f1
created: 2026-12-14T02:12:46.789981881Z
updated: 2026-12-26T06:49:01.302426395Z
sessions:
- start_sha: e36bcb9931f73a6a0ae02f41e4699c3cd92beb97
  end_sha: 03d47fd878ef67ca9aa7905a55ed2c34ee42dfd2
  commits: 0
  started_at: 2026-12-26T03:14:54.973512596Z
  ended_at: 2026-12-26T06:47:45.258834012Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-181
  timestamp: 2026-12-26T03:14:54.973512596Z
- state: done
  actor: agent:83bb085ccd05-181
  timestamp: 2026-12-26T06:47:45.258834012Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/README.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/refused_inputs_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_params.go
- internal/infer/node_project.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
```

## Prerequisites

- [ ] Govern the perl-recorded infer goldens by a known-miss list, and run the infer golden ratchet on the new infer
- [ ] Give psc a repeatable -I in perl's order, drop the file's directory and project lib from its roots, and pass -I in every fixture that relied on them

## Context

- paths: `internal/psc/check_command.go`, `internal/psc/analyze_command.go`, `internal/psc/parse_command.go`, `internal/psc/command.go`, `internal/psc/lib_baseline_test.go` (`TestPSCCheckLibBaseline`), `internal/psc/check_command_test.go`, `internal/psc/lsp_inference_test.go` (golden reader only), `internal/psc/parse_command_test.go`, `test/e2e/psc_check_test.go`, `internal/data/help/` (`psc parse`), the milestone body (G5's known-miss line)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc ./cmd/psc ./test/e2e -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/psc/check_command.go`, `internal/psc/analyze_command.go`, `internal/psc/parse_command.go`, `test/e2e/psc_check_test.go`

perigrin: "Move psc at A". `psc check`, `analyze` and `parse` run on the chart (with the loader's `@INC` from `-I`) and the new `infer`; RD's session and `lower` are no longer read by them, and RD's own file-directory search goes with them. C8: `TestPSCCheckLibBaseline` changes with the reason where a `use` gains §5.2a's diagnostic (G5); `psc parse --tree lowered` is removed or replaced by a CST dump. J-R16: the severity of the loader-gap diagnostic is measured on the privlib sample (about 119 of 300 files in J's sample) and set from it; record the figure. Between A and B, on a broken buffer `psc check` reports the chart's refusal and no other diagnostic for that file. `test/e2e/psc_check_test.go` stops importing `lower`.

`psc`'s three readers of the perl-recorded goldens (`TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden`, the `imported_block.pl` pin) adopt the known-miss list's check. Goldens that record what `psc` reports change with the reason, in the same commit.

**Presenting what could not be read.** perigrin, 2026-12-24: "Remember this is a development tool / language server not a compiler front end … we can present some ambiguity that perl itself doesn't accept"; and then, as the general rule: "I think a general rule of thumb is accepted with a note unless we know exactly why perl would reject something". Orchestrator's reading: `psc` reports an error only where perl's reason is known and everything it rests on was read; otherwise it is a note and does not fail the check. A file the chart cannot parse after an import it could not read is a note of that kind too, although nothing after it can be analysed until error recovery (milestone B). So: where a file is refused, or a finding rests on a name or feature, after an import the loader could not read, the report says that the import may be the reason and names it, and does not state the finding as plainly as one in a file that was read in full.

**Notes that guide.** perigrin, 2026-12-24: "Later we can add a strictness configuration that rejects more ambiguous things but this is a developer tool … ambiguity is inherent in the process and we should guide people towards the right answers rather than rejecting them". So each note says what we could not tell, why, and what would settle it: install the module or pass `-I`, write a type library for it, or write the line in the form that has one reading (`Foo->new` for `new Foo`, parentheses round the arguments). The builder lists every kind of note with its wording in the PR for perigrin to read. The strictness setting is its own issue, for later.

**Tests this change moves.** The builder lists them from a dry run before applying: expected are `TestPSCCheckLibBaseline`, `psc` goldens where a `use` gains a loader diagnostic, `parse_command_test.go`'s `--tree lowered` cases, and `test/e2e` cases on RD-specific output.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestCheckOnBrokenFileReportsRefusalOnly` (on a file the chart refuses, `psc check` reports the refusal and no other diagnostic for that file). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestCheckOnBrokenFileReportsRefusalOnly$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestKnownMissGovernsPSCReaders` (`TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `imported_block.pl` pin skip a listed miss and fail if it starts matching). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestKnownMissGovernsPSCReaders$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] In the same pull request, extend the milestone's G5 known-miss line (made runnable over `TestKnownMissListTwoWay` by `01a27252-ec34`) so its one command also requires `TestKnownMissGovernsPSCReaders` to pass, joined with `&&`, through `git zhi milestone show` / `milestone edit --body -`; check the stored body. This issue owns that test's name in the line: a rename here edits the line in the same pull request.
- [ ] Write `TestLoaderGapSeverity` (the loader-gap diagnostic carries the severity measured on the privlib sample). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestLoaderGapSeverity$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Remove `psc parse --tree lowered` or replace it with a CST dump; update the embedded help that names it.
- [ ] **Mutation proof:** let a refused file also report type diagnostics; show `TestCheckOnBrokenFileReportsRefusalOnly` red; revert.
- [ ] **Docs (technical writer).** Top-level `README.md`'s PSC section stops describing `psc parse --tree lowered` and a hand-written parser, and describes `psc parse` as it now is (documentation only). `internal/data/help/types.md` "Checking a File" names the diagnostics `psc check` gains on the chart: perl's "Can't locate" at a `use`, a loader gap at a `use`, and an uninferred site naming the `.tpm` declaration that would decide it (test data, so `make test` runs). Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] On a file the chart refuses, `psc check` reports the refusal and no other diagnostic for that file (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckOnBrokenFileReportsRefusalOnly$" -v 2>&1 | grep -q -- "--- PASS: TestCheckOnBrokenFileReportsRefusalOnly ("'`)
- [ ] `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `imported_block.pl` pin skip a listed miss and fail if it starts matching (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestKnownMissGovernsPSCReaders$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissGovernsPSCReaders ("'`)
- [ ] The loader-gap diagnostic carries the severity measured on the privlib sample (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestLoaderGapSeverity$" -v 2>&1 | grep -q -- "--- PASS: TestLoaderGapSeverity ("'`)
- [ ] `psc`'s batch commands and the e2e harness read neither `lower` nor RD's parser (`sh -c '! git grep -nE "internal/lower\"|parse\.(Node|NewSession|Session|Parse\(|ParseFileFrom|ParseSourceFrom)" -- internal/psc/check_command.go internal/psc/analyze_command.go internal/psc/parse_command.go cmd/psc test/e2e'`)
- [ ] The lib baseline passes on the chart (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestPSCCheckLibBaseline$" -v 2>&1 | grep -q -- "--- PASS: TestPSCCheckLibBaseline ("'`)

### Negative Scenarios
- [ ] With the whole @INC known, a missing module is an error that fails the check, and the rest of the file is still checked (perigrin, 2026-12-24) (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckMissingModuleChecksTheRest$" -v 2>&1 | grep -q -- "--- PASS: TestCheckMissingModuleChecksTheRest ("'`)
- [ ] With no perl resolved, as in the e2e harness, a module not found is a loader-gap diagnostic and the file is still analysed (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckNoPerlMissIsGapNotRefusal$" -v 2>&1 | grep -q -- "--- PASS: TestCheckNoPerlMissIsGapNotRefusal ("'`)
- [ ] When one of two files is refused, the other is still analysed in full, and the exit is non-zero (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckOneRefusedOtherAnalysed$" -v 2>&1 | grep -q -- "--- PASS: TestCheckOneRefusedOtherAnalysed ("'`)
- [ ] `psc parse --tree lowered` is a usage error naming the valid trees, never a silent fallback (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestParseTreeLoweredRejected$" -v 2>&1 | grep -q -- "--- PASS: TestParseTreeLoweredRejected ("'`)
- [ ] `psc check` on a file with a module beside it and no `-I` does not find the module (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCheckDoesNotSearchFileDirectory$" -v 2>&1 | grep -q -- "--- PASS: TestCheckDoesNotSearchFileDirectory ("'`)
- [ ] The milestone's G5 known-miss line is not left naming only the infer half: it names this issue's `psc` readers' test (`sh -c 'git zhi milestone show chart-consumer-api-a | grep -q "TestKnownMissGovernsPSCReaders"'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); the changes of 24 December are in it; any others are lost.

Names in the symbol table (review of the narrowing, 2026-12-25): the new infer records a sub of a package as `Foo::f` and a lexical sub as `&lex`, where the old one has `f` and `lex`. Every lookup by the written name in psc must allow for that.

<!-- zhi:issue 01a27252-ec5a-706d-a4a2-21b1fb6ac5ba -->
## Move psc's editor onto the chart and the new infer, keeping the last parsed analysis on a broken buffer until B

```yaml
title: Move psc's editor onto the chart and the new infer, keeping the last parsed analysis on a broken buffer until B
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec46-76bb-8dd2-399184d82f82
blocks:
- 01a27252-eca6-7cdb-8c8c-015a74d7a787
- 01a2a8eb-c808-7f29-b274-ee58d5da03f1
created: 2026-12-14T02:12:46.81025072Z
updated: 2026-12-26T18:12:16.914503094Z
sessions:
- start_sha: 52b3a996a37ef770c39cff4ea65f27e8199269c6
  end_sha: 18a8631a9eddffae1c392bb5d8accc25cfc608f5
  commits: 0
  started_at: 2026-12-26T06:54:02.482588871Z
  ended_at: 2026-12-26T18:11:53.940717131Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-194
  timestamp: 2026-12-26T06:54:02.482588871Z
- state: done
  actor: agent:83bb085ccd05-194
  timestamp: 2026-12-26T18:11:53.940717131Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/GLOSSARY.md
- conformance/README.md
- conformance/mdtest/FORMAT.md
- conformance/mdtest/adjacency-01_literals.md
- docs/assessments/2026-12-26-psc-notes.md
- docs/assessments/chart-consumer-api/a-infer-timing.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/measurements/2026-12-26-perl-coercions/README.md
- docs/measurements/2026-12-26-perl-coercions/rows.txt
- docs/measurements/2026-12-26-perl-coercions/run.sh
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- docs/plans/2026-12-26-chart-editor-amendment.md
- docs/plans/2026-12-26-chart-inferred-readings-amendment.md
- docs/rfcs/0001-type-libraries.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/categories.go
- internal/conformance/conformance_test.go
- internal/conformance/file.go
- internal/conformance/glossary_test.go
- internal/conformance/ratchet.go
- internal/conformance/refusal.go
- internal/conformance/refusal_probe_test.go
- internal/conformance/refusal_test.go
- internal/conformance/refused_inputs_test.go
- internal/conformance/run.go
- internal/conformance/testdata/corpus.ratchet
- internal/conformance/testdata/refusal-probe.txt
- internal/conformance/tier01_test.go
- internal/conformance/tier02_test.go
- internal/conformance/tier03_test.go
- internal/conformance/tier04_test.go
- internal/conformance/tier05_test.go
- internal/conformance/tier06_test.go
- internal/conformance/tier07_test.go
- internal/conformance/tier08_test.go
- internal/conformance/tier09_test.go
- internal/conformance/tier10_test.go
- internal/conformance/tier11_test.go
- internal/conformance/tier12_test.go
- internal/conformance/tier13_test.go
- internal/conformance/tier14_test.go
- internal/conformance/topic.go
- internal/conformance/topic_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/calls_test.go
- internal/infer/core_test.go
- internal/infer/declared_test.go
- internal/infer/diagnostics.go
- internal/infer/dualvar_test.go
- internal/infer/flow.go
- internal/infer/flow_regressions_round2_test.go
- internal/infer/flow_regressions_round3_test.go
- internal/infer/flow_regressions_round5_test.go
- internal/infer/flow_test.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/infer_test.go
- internal/infer/join_test.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/lowered_r2_test.go
- internal/infer/lowered_r3_test.go
- internal/infer/lowered_test.go
- internal/infer/narrow_lib_test.go
- internal/infer/narrowing_regressions_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_export_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_longlist_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/nowarnings_test.go
- internal/infer/old_walk_test.go
- internal/infer/open_differences_test.go
- internal/infer/ops.go
- internal/infer/ops_test.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/returntypes_test.go
- internal/infer/scope_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/infer/vars_test.go
- internal/infer/warnpossiblemismatch_test.go
- internal/infer/warnpossibleundef_test.go
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagcorpus_test.go
- internal/psc/diagfilter.go
- internal/psc/diagfilter_test.go
- internal/psc/didchange_test.go
- internal/psc/document.go
- internal/psc/document_test.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/incremental_analyze_test.go
- internal/psc/incremental_relower_test.go
- internal/psc/latency_bench_test.go
- internal/psc/latency_fixture_test.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp.go
- internal/psc/lsp_handler.go
- internal/psc/lsp_handler_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/lsp_protocol.go
- internal/psc/lsp_test.go
- internal/psc/moved.go
- internal/psc/moved_test.go
- internal/psc/owner.go
- internal/psc/owner_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/repair_damage_test.go
- internal/psc/review_regressions_test.go
- internal/psc/syntax_diagnostics_test.go
- internal/psc/testdata/lib_baseline.txt
- internal/psc/testdata/recovery-skips.txt
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- internal/psc/testdata/t1compiled.txt
- test/e2e/psc_check_test.go
- tools/mdtest/01_literals.py
```

## Prerequisites

- [ ] Move psc check, analyze and parse onto the chart and the new infer, and the e2e harness off lower
- [ ] Reanalyze on the new forest: find damaged subs by diffing the previous parse, and reuse the rest

## Context

- paths: `internal/psc/lsp.go`, `internal/psc/lsp_handler.go`, `internal/psc/document.go`, `internal/psc/incremental_analyze.go`, `internal/psc/owner.go`, `internal/psc/didchange_test.go`, `internal/psc/incremental_analyze_test.go`, `internal/psc/incremental_relower_test.go`, `internal/psc/repair_damage_test.go`, `internal/psc/lsp_*_test.go`, `internal/psc/latency_bench_test.go` (`BenchmarkLatencyAnalyze`), `internal/psc/testdata/recovery-skips.txt` (new; the committed skip list), `docs/assessments/chart-consumer-api/a-infer-timing.md` (new; the F3 record), the milestone body (the "between A and B" line)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/psc/incremental_analyze.go`, `internal/psc/lsp_handler.go`

§5.3, "Between A and B, on a broken buffer": the editor reports the chart's refusal as a syntax error and keeps the analysis from the last version that parsed. The editor's incremental analysis runs on the new forest through the new `Reanalyze`; `IncrementalRepair`, `TreeDiffShifted`, `Damage` and `Edit` from RD go. C12 / H-R5: skip, with the reason "error recovery, milestone B", the incremental and didChange tests, `TestCheckCommandOnBrokenFile`, `TestTypeDiagnosticsGatedOnParseErrors`, and each repair test that needs recovery; list every one, one test name per line, in `internal/psc/testdata/recovery-skips.txt` before applying. That file, not this issue, is the list: a durable test cannot read the chain. F13: the cursor inside an unsettled G8 node reports the join type. H-R1 is in `Reanalyze`'s damage step.

**Tests this change moves.** The skip list (`internal/psc/testdata/recovery-skips.txt`) and any LSP test asserting RD-specific positions; listed from a dry run before applying.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] List every test that needs error recovery (Context), one name per line, in `internal/psc/testdata/recovery-skips.txt` before applying; it is committed with the skips.
- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestEditorKeepsLastParsedAnalysis` (on a broken buffer the editor reports the chart's refusal and keeps the last parsed version's analysis). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestEditorKeepsLastParsedAnalysis$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestRecoverySkipsCarryReason` (the set of tests that skip with "error recovery, milestone B" equals `internal/psc/testdata/recovery-skips.txt`, in both directions: a test skipped with that reason that is not listed fails, and a listed test that does not skip with exactly that reason fails, an empty reason included). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestRecoverySkipsCarryReason$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] Write `TestCursorInUnsettledNodeReportsJoin` (hovering inside an unsettled G8 node reports the join type). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^TestCursorInUnsettledNodeReportsJoin$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Time `infer` (F3; G3's "timed and reported", not gated, since G3 is B's row).** Repoint `BenchmarkLatencyAnalyze` in `internal/psc/latency_bench_test.go` to time the new `infer` alone over `edit5k.pl`'s chart forest (the file leaves `lower`). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run '^$' -bench '^BenchmarkLatencyAnalyze$'`; record its `ms/p50` and `ms/p99` with the commit in `docs/assessments/chart-consumer-api/a-infer-timing.md` as the line `infer edit5k.pl: p50 <n> ms, p99 <n> ms`; commit. No bound applies and no figure stops the issue.
- [ ] In the same pull request, replace the milestone's "between A and B" line with one runnable command over `TestCheckOnBrokenFileReportsRefusalOnly`, `TestEditorKeepsLastParsedAnalysis` and `TestRecoverySkipsCarryReason`, through `git zhi milestone show` / `milestone edit --body -`; check the stored body.
- [ ] **Mutation proof:** clear the analysis on a broken buffer; show `TestEditorKeepsLastParsedAnalysis` red; revert.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] On a broken buffer the editor reports the chart's refusal and keeps the last parsed version's analysis (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestEditorKeepsLastParsedAnalysis$" -v 2>&1 | grep -q -- "--- PASS: TestEditorKeepsLastParsedAnalysis ("'`)
- [ ] The tests that skip with "error recovery, milestone B" are exactly those in `internal/psc/testdata/recovery-skips.txt`, in both directions (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestRecoverySkipsCarryReason$" -v 2>&1 | grep -q -- "--- PASS: TestRecoverySkipsCarryReason ("'`)
- [ ] Hovering inside an unsettled G8 node reports the type where its readings agree, and none where they differ (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestCursorInUnsettledNodeReportsJoin$" -v 2>&1 | grep -q -- "--- PASS: TestCursorInUnsettledNodeReportsJoin ("'`)
- [ ] The recovery skip list is committed and not empty (`test -s internal/psc/testdata/recovery-skips.txt`)
- [ ] `infer`'s time on `edit5k.pl` is recorded as a figure, not gated (`grep -qE '^infer edit5k\.pl: p50 [0-9.]+ ms, p99 [0-9.]+ ms' docs/assessments/chart-consumer-api/a-infer-timing.md`)
- [ ] The benchmark that times `infer` runs and reports percentiles (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^\$" -bench "^BenchmarkLatencyAnalyze\$" -benchtime 3x 2>&1 | grep -q "ms/p99"'`)
- [ ] `psc` reads neither `lower` nor RD's parser (`sh -c '! git grep -nE "internal/lower\"|parse\.(Node|NewSession|Session|Parse\(|ParseFileFrom|ParseSourceFrom|ReparseIncremental|IncrementalRepair|TreeDiffShifted|CoreBuiltin|CoreOperator|SlotAt)" -- internal/psc cmd/psc'`)

### Negative Scenarios
- [ ] When the first buffer opened is broken, the editor reports the refusal, has no analysis to show, and does not crash (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestEditorFirstBufferBroken$" -v 2>&1 | grep -q -- "--- PASS: TestEditorFirstBufferBroken ("'`)
- [ ] Across two broken edits in a row, the analysis kept is the last parsed version's, not the previous broken one's (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestEditorKeepsLastParsedAcrossBrokenEdits$" -v 2>&1 | grep -q -- "--- PASS: TestEditorKeepsLastParsedAcrossBrokenEdits ("'`)
- [ ] Once the buffer parses again, its analysis replaces the kept one and the refusal diagnostic clears (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/psc -count=1 -run "^TestEditorRecoversAfterFix$" -v 2>&1 | grep -q -- "--- PASS: TestEditorRecoversAfterFix ("'`)
- [ ] No test in `internal/psc` is skipped without a reason (`sh -c '! git grep -nE "t\.Skip(Now)?\(\)" -- internal/psc'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ec93-760c-b9fb-33e612619b81 -->
## Re-key the conformance corpus's refusal codes and recorded skips to the chart's

```yaml
title: Re-key the conformance corpus's refusal codes and recorded skips to the chart's
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec80-7992-96c2-26e4cf2b8af8
- 01a27252-ec46-76bb-8dd2-399184d82f82
blocks:
- 01a27252-eca6-7cdb-8c8c-015a74d7a787
created: 2026-12-14T02:12:46.867045044Z
updated: 2026-12-26T15:51:45.777504099Z
sessions:
- start_sha: 482df89897d0b94106797805ebc8cf3a32207a94
  end_sha: 4bf3bf816bb199a756d938977941fe9ccebd50df
  commits: 0
  started_at: 2026-12-26T09:34:18.319247499Z
  ended_at: 2026-12-26T15:50:28.953629713Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-198
  timestamp: 2026-12-26T09:34:18.319247499Z
- state: done
  actor: agent:83bb085ccd05-198
  timestamp: 2026-12-26T15:50:28.953629713Z
observed_paths:
- CLAUDE.md
- README.md
- conformance/GLOSSARY.md
- conformance/README.md
- conformance/mdtest/FORMAT.md
- conformance/mdtest/adjacency-01_literals.md
- docs/assessments/chart-consumer-api/chain/chart-consumer-api-a.md
- docs/assessments/chart-consumer-api/chain/labels.txt
- docs/assessments/chart-consumer-api/chain/v0.1.md
- docs/assessments/chart-consumer-api/issue-numbers.md
- docs/assessments/chart-consumer-api/resolve-cost.md
- docs/assessments/chart-precedence-v2/rulings.md
- docs/assessments/core-modules-inc.md
- docs/assessments/core-modules-inc/modules.tsv
- docs/plans/2026-12-13-chart-consumer-api-design.md
- docs/plans/2026-12-25-chart-missing-module-amendment.md
- docs/plans/2026-12-26-chart-inferred-readings-amendment.md
- internal/chart/README.md
- internal/chart/cmd/ratchet/keys_test.go
- internal/chart/cmd/ratchet/oracle.go
- internal/chart/cmd/ratchet/precedence_reference_test.go
- internal/chart/cmd/ratchet/scope.go
- internal/chart/cmd/ratchet/verdicts_test.go
- internal/chart/cst/parse.go
- internal/chart/forest/attributetext_test.go
- internal/chart/forest/corelexer_test.go
- internal/chart/forest/corelibrary_test.go
- internal/chart/forest/export_test.go
- internal/chart/forest/feasibility_test.go
- internal/chart/forest/fixup.go
- internal/chart/forest/fixup_test.go
- internal/chart/forest/forest.go
- internal/chart/forest/guess_test.go
- internal/chart/forest/known_features_test.go
- internal/chart/forest/resolve.go
- internal/chart/forest/resolve_test.go
- internal/chart/forest/termafter_test.go
- internal/chart/forest/testdata/constantsub.txt
- internal/chart/forest/testdata/forest-digest.golden
- internal/chart/forest/testdata/override.txt
- internal/chart/forest/testdata/protobrace.txt
- internal/chart/forest/testdata/resolved-forest-digest.golden
- internal/chart/forest/testdata/termafter.txt
- internal/chart/forest/testdata/wordx.txt
- internal/chart/forest/words_test.go
- internal/chart/grammar/cmd/gen/core_test.go
- internal/chart/grammar/cmd/gen/main.go
- internal/chart/grammar/cmd/gen/main_test.go
- internal/chart/grammar/derivation.go
- internal/chart/grammar/embed.go
- internal/chart/grammar/generate_core.go
- internal/chart/grammar/handkept_test.go
- internal/chart/grammar/perly.go
- internal/chart/grammar/testdata/strong.txt
- internal/chart/grammar/testdata/tables/derivation.json
- internal/chart/grammar/testdata/tables/expected.txt
- internal/chart/grammar/testdata/tables/items.txt
- internal/chart/grammar/testdata/tables/judged.gob
- internal/chart/grammar/testdata/tables/leo.txt
- internal/chart/grammar/testdata/tables/rules.txt
- internal/chart/grammar/testdata/tables/states.txt
- internal/chart/grammar/testdata/tables/tables.gob
- internal/chart/grammar/testdata/tables/tokens.txt
- internal/chart/grammar/testdata/tables/tpm-facts.gob
- internal/chart/grammar/testdata/tables/tpm-judged.gob
- internal/chart/grammar/testdata/tables/tpm-tables.gob
- internal/chart/grammar/testdata/tables/transitions.txt
- internal/chart/grammar/tokens.go
- internal/chart/grammar/versions.go
- internal/chart/grammar/xrule_test.go
- internal/chart/lex/branching.go
- internal/chart/lex/hint.go
- internal/chart/lex/hook.go
- internal/chart/lex/hook_test.go
- internal/chart/lex/intern_test.go
- internal/chart/lex/lex.go
- internal/chart/lex/map_test.go
- internal/chart/lex/stream.go
- internal/chart/load/again_test.go
- internal/chart/load/begin.go
- internal/chart/load/begin_test.go
- internal/chart/load/broughtin_test.go
- internal/chart/load/constant_test.go
- internal/chart/load/decide_test.go
- internal/chart/load/defined_test.go
- internal/chart/load/exports.go
- internal/chart/load/forest.go
- internal/chart/load/hints.go
- internal/chart/load/hints_test.go
- internal/chart/load/imports_test.go
- internal/chart/load/inc_test.go
- internal/chart/load/lexagain_test.go
- internal/chart/load/load.go
- internal/chart/load/load_test.go
- internal/chart/load/modulecache.go
- internal/chart/load/modulecache_test.go
- internal/chart/load/paths_test.go
- internal/chart/load/pragma_test.go
- internal/chart/load/pragmasubs.go
- internal/chart/load/reach.go
- internal/chart/load/reach_test.go
- internal/chart/load/scan.go
- internal/chart/load/shipped_test.go
- internal/chart/load/supply.go
- internal/chart/load/supply_test.go
- internal/chart/narrow_test.go
- internal/chart/port_classes_test.go
- internal/chart/port_indirect_objects_test.go
- internal/chart/port_list_operators_test.go
- internal/chart/port_my_attributes_test.go
- internal/chart/port_named_operators_test.go
- internal/chart/port_scope_decided_test.go
- internal/chart/port_subs_test.go
- internal/chart/port_subscripts_test.go
- internal/chart/port_terms_test.go
- internal/chart/precedence_test.go
- internal/chart/prectab/prectab_test.go
- internal/chart/prectab/semicolon_test.go
- internal/chart/recognize/embed_test.go
- internal/chart/recognize/setdigest_test.go
- internal/chart/recognize/testdata/set-digest-noprecedence.golden
- internal/chart/recognize/testdata/set-digest.golden
- internal/chart/testdata/branching/census.txt
- internal/chart/testdata/branching/linear-readers.txt
- internal/chart/testdata/lexer-defects.txt
- internal/chart/testdata/m1a/loader-unreached.txt
- internal/chart/testdata/m1a/parse-calls-m6.txt
- internal/chart/testdata/m1a/skipped-begin.txt
- internal/chart/testdata/port/indirect-objects-refused/sort-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-fh-x.pl
- internal/chart/testdata/port/indirect-objects-refused/sort-paren-space-fh-x.pl
- internal/chart/testdata/port/list-operators-refused/lstop-comma-x-word.pl
- internal/chart/testdata/port/named-operators-refused/filetest-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/notop-x-operator.pl
- internal/chart/testdata/port/named-operators-refused/uniop-x-operator.pl
- internal/chart/testdata/port/refused-where.txt
- internal/chart/testdata/ratchet/baseline.txt
- internal/chart/testdata/tdt/lexer-rooted.txt
- internal/chart/testdata/tdt/unseen-reviewed.txt
- internal/chart/tpm/core_package.go
- internal/chart/tpm/facts.go
- internal/chart/tpm/facts_test.go
- internal/chart/tpm/grammar.go
- internal/chart/tpm/levels.go
- internal/chart/tpm/shipped.go
- internal/chart/tpm/shipped_test.go
- internal/chart/tpm/tpm_test.go
- internal/conformance/categories.go
- internal/conformance/conformance_test.go
- internal/conformance/file.go
- internal/conformance/glossary_test.go
- internal/conformance/ratchet.go
- internal/conformance/refusal.go
- internal/conformance/refusal_probe_test.go
- internal/conformance/refusal_test.go
- internal/conformance/refused_inputs_test.go
- internal/conformance/run.go
- internal/conformance/testdata/corpus.ratchet
- internal/conformance/testdata/refusal-probe.txt
- internal/conformance/tier01_test.go
- internal/conformance/tier02_test.go
- internal/conformance/tier03_test.go
- internal/conformance/tier04_test.go
- internal/conformance/tier05_test.go
- internal/conformance/tier06_test.go
- internal/conformance/tier07_test.go
- internal/conformance/tier08_test.go
- internal/conformance/tier09_test.go
- internal/conformance/tier10_test.go
- internal/conformance/tier11_test.go
- internal/conformance/tier12_test.go
- internal/conformance/tier13_test.go
- internal/conformance/tier14_test.go
- internal/conformance/topic.go
- internal/conformance/topic_test.go
- internal/data/help/types.md
- internal/infer/README.md
- internal/infer/calls.go
- internal/infer/diagnostics.go
- internal/infer/flow.go
- internal/infer/golden_test.go
- internal/infer/infer.go
- internal/infer/judge.go
- internal/infer/knownmiss/knownmiss.go
- internal/infer/knownmiss_test.go
- internal/infer/node.go
- internal/infer/node_agree.go
- internal/infer/node_agree_internal_test.go
- internal/infer/node_agree_test.go
- internal/infer/node_args.go
- internal/infer/node_calls.go
- internal/infer/node_calls_test.go
- internal/infer/node_core.go
- internal/infer/node_elem.go
- internal/infer/node_elem_test.go
- internal/infer/node_eval_test.go
- internal/infer/node_expr.go
- internal/infer/node_flow.go
- internal/infer/node_flow_test.go
- internal/infer/node_guard.go
- internal/infer/node_late.go
- internal/infer/node_late_test.go
- internal/infer/node_longlist_test.go
- internal/infer/node_packages_test.go
- internal/infer/node_params.go
- internal/infer/node_parse_once_test.go
- internal/infer/node_position.go
- internal/infer/node_position_test.go
- internal/infer/node_project.go
- internal/infer/node_reached_test.go
- internal/infer/node_readings.go
- internal/infer/node_readings_test.go
- internal/infer/node_rules.go
- internal/infer/node_symbols_test.go
- internal/infer/node_test.go
- internal/infer/ops.go
- internal/infer/precision_test.go
- internal/infer/refusal_codes_test.go
- internal/infer/retired_test.go
- internal/infer/special.go
- internal/infer/symbols.go
- internal/infer/testdata/builtin_arity.pl
- internal/infer/testdata/builtin_arity.txt
- internal/infer/testdata/compiled_calls.pl
- internal/infer/testdata/compiled_calls.txt
- internal/infer/testdata/flattened_args.pl
- internal/infer/testdata/flattened_args.txt
- internal/infer/testdata/lowered/flow/blessed_bare.golden
- internal/infer/testdata/lowered/flow/elsif_exit_no_else.golden
- internal/infer/testdata/lowered/flow/user_signature.golden
- internal/infer/testdata/lowered/goldens.sha256
- internal/infer/testdata/lowered/known-miss.txt
- internal/infer/testdata/lowered/never-matched.txt
- internal/infer/testdata/lowered/special/ref_paren.golden
- internal/infer/testdata/package_names.pl
- internal/infer/testdata/package_names.txt
- internal/infer/testdata/refusal_codes.pl
- internal/infer/testdata/refusal_codes.txt
- internal/lexer/checkpoint.go
- internal/lexer/checkpoint_test.go
- internal/lexer/coreops.go
- internal/lexer/digitvar_test.go
- internal/lexer/expect.go
- internal/lexer/globcaretname_test.go
- internal/lexer/keyword.go
- internal/lexer/lexer.go
- internal/lexer/ondemand.go
- internal/lexer/pkgvstring_test.go
- internal/lexer/pod.go
- internal/lexer/proto.go
- internal/lexer/quote.go
- internal/lexer/replheredoc_test.go
- internal/lexer/samekey_test.go
- internal/lexer/scan.go
- internal/parse/declarations.go
- internal/parse/declarations/CORE.tpm
- internal/parse/declarations/IO/Socket.tpm
- internal/parse/declarations/Moose.tpm
- internal/parse/declarations/Moose/Role.tpm
- internal/parse/declarations/Scalar/Util.tpm
- internal/parse/declarations/Socket.tpm
- internal/parse/declarations/builtin.tpm
- internal/perl/inc.go
- internal/perl/inc_test.go
- internal/psc/analyze_command.go
- internal/psc/analyze_command_test.go
- internal/psc/chart_check.go
- internal/psc/chart_check_test.go
- internal/psc/check_command.go
- internal/psc/check_command_test.go
- internal/psc/diagfilter.go
- internal/psc/inc_roots_test.go
- internal/psc/include_test.go
- internal/psc/incremental_analyze.go
- internal/psc/lib_baseline_test.go
- internal/psc/lsp_inference_test.go
- internal/psc/parse_command.go
- internal/psc/parse_command_test.go
- internal/psc/review_regressions_test.go
- internal/psc/testdata/review_regressions/first_element_control.pl
- internal/psc/testdata/review_regressions/handle_name_control.pl
- test/e2e/psc_check_test.go
- tools/mdtest/01_literals.py
```

## Prerequisites

- [ ] Report each refusal perl makes and the chart accepts as an infer diagnostic with its code
- [ ] Move psc check, analyze and parse onto the chart and the new infer, and the e2e harness off lower

## Context

- paths: `internal/conformance/` (`run.go`, `ratchet.go`, `categories.go`, `croak.go`), `conformance/mdtest/*.md` (test data), `conformance/README.md` (test data)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/conformance/run.go`, `internal/conformance/ratchet.go`

§5.3 A, G5. The conformance corpus passes on the chart. Each refusal code is re-keyed to the chart's, per the probe; a code moved to `infer` is judged from `infer`'s diagnostic. A13 is not taken: each recorded skip is carried to the chart's code, or dropped where the chart now accepts and perl agrees, each with its reason in the commit. The corpus's markdown is test data: `make test` runs.

**Tests this change moves.** Every mdtest case whose expected code changes, listed from a dry run before applying, each changed with its reason.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] **Behaviour-change protocol.** (1) Apply the change alone, with no test edits except what compilation forces. (2) Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`. (3) Compare the red tests with "Tests this change moves" above. (4) Report any red test not on that list, in the pull request and to the orchestrator, rather than fixing it silently.
- [ ] Write `TestConformanceKeyedToChart` (every expected refusal code in the corpus is a chart code or an `infer` diagnostic code). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run '^TestConformanceKeyedToChart$'` and see it fail; implement; run it again and see it pass; commit.
- [ ] **Docs (technical writer), README first.** `conformance/README.md` ("Naming the refusal") names the chart's refusal codes and where they are defined, in place of `parse.RefusalSites` in `internal/parse/refusal.go`; it is test data, so `make test` runs. Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] Every expected refusal code in the corpus is a chart code or an `infer` diagnostic code (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestConformanceKeyedToChart$" -v 2>&1 | grep -q -- "--- PASS: TestConformanceKeyedToChart ("'`)
- [ ] The conformance corpus passes on the chart (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1`)

### Negative Scenarios
- [ ] A recorded skip is dropped only where perl compiles the input (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestConformanceDroppedSkipPerlAccepts$" -v 2>&1 | grep -q -- "--- PASS: TestConformanceDroppedSkipPerlAccepts ("'`)
- [ ] Every recorded skip carries a chart or `infer` code and its reason (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestConformanceSkipsCarryCodeAndReason$" -v 2>&1 | grep -q -- "--- PASS: TestConformanceSkipsCarryCodeAndReason ("'`)
- [ ] The cases perl refuses are still refused by the chart or diagnosed by `infer` (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/conformance -count=1 -run "^TestConformancePerlRefusedCasesStillRefused$" -v 2>&1 | grep -q -- "--- PASS: TestConformancePerlRefusedCasesStillRefused ("'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-eca6-7cdb-8c8c-015a74d7a787 -->
## Delete lower and the old infer, and repoint the infer goldens and their ratchet

```yaml
title: Delete lower and the old infer, and repoint the infer goldens and their ratchet
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec5a-706d-a4a2-21b1fb6ac5ba
- 01a27252-ec93-760c-b9fb-33e612619b81
- 01a27252-ec34-7872-8ea7-1ee72bf8ea89
- 01a2b1b3-4a2c-75bc-b873-9adcb4a6463e
blocks:
- 01a27252-ecca-7546-8a8c-568765606918
- 01a2a928-d1e1-7094-a1f2-7cb9481ea209
- 01a2aff8-4071-7c38-a891-6cd97841a698
created: 2026-12-14T02:12:46.886761229Z
updated: 2026-12-26T20:41:15.486094687Z
sessions:
- start_sha: 958a5e512060e844f4677c2d044c5337950bd611
  end_sha: 958a5e512060e844f4677c2d044c5337950bd611
  commits: 0
  started_at: 2026-12-26T20:40:37.601144764Z
  ended_at: 2026-12-26T20:40:37.946008161Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-219
  timestamp: 2026-12-26T20:40:37.601144764Z
- state: done
  actor: agent:83bb085ccd05-219
  timestamp: 2026-12-26T20:40:37.946008161Z
```

## Prerequisites

- [ ] Move psc's editor onto the chart and the new infer, keeping the last parsed analysis on a broken buffer until B
- [ ] Re-key the conformance corpus's refusal codes and recorded skips to the chart's
- [ ] Govern the perl-recorded infer goldens by a known-miss list, and run the infer golden ratchet on the new infer

## Context

- paths: `internal/lower/` (deleted), the old `infer` files, `internal/infer/testdata/lowered/` (repointed), `internal/infer/golden_test.go`, `internal/infer/*_test.go` reading `lower`, `internal/parse/parenpos_test.go` (an RD test that imports `lower`), `internal/chart/README.md` and any README naming `lower`
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./... -count=1`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `git grep -n 'internal/lower' -- '*.go'`

G5 / §5.2: `lower` is deleted, and the old `infer` with it, once nothing imports them. R12b / H-R9 / I-R6 / G7-R2: the infer goldens' directory and ratchet are repointed (a directory named for `lower` is renamed for what it holds; the known-miss list and checksum manifest follow, and `TestPerlRecordedGoldensUnedited` still passes, proving no golden changed). Tests of the old `infer` that have a new-`infer` equivalent go; any that pins behaviour the new one lacks is reported rather than deleted. The repoint is mechanical; the deletion is not until `git grep` shows no importer.

**A known importer outside `infer`, `psc` and e2e.** `internal/parse/parenpos_test.go`, an RD test, imports `lower` (`TestDroppedParenPositionsAreClassified` and `TestDroppedParenAfterBackslashIsContextChanging` compare `lower.Sexpr` output). The deletion must handle it, and either disposition touches RD's tests, which the anti-goal says A does not adapt: delete those two tests with the reason that `lower` is gone, or move their assertions to C. Put the choice to perigrin with that reason, record his words verbatim in `docs/assessments/chart-precedence-v2/rulings.md` as one dated bullet line headed `A: parenpos_test.go without lower` that carries his quoted words (`perigrin: "…"`) on that same line (the close, `01a27252-ecde`, checks for it), and apply it in the deletion commit; do not build around it.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Confirm nothing outside `internal/lower` and the old `infer` imports them, except `internal/parse/parenpos_test.go`, which is known (Context); report any other importer rather than deleting.
- [ ] Put `parenpos_test.go`'s disposition to perigrin (Context), record his ruling, and apply it with the deletion.
- [ ] Repoint the golden directory, the known-miss list and the manifest; run the infer ratchet and `TestPerlRecordedGoldensUnedited`; commit.
- [ ] Delete `internal/lower` and the old `infer`; run the whole suite; commit.
- [ ] **Docs (technical writer).** Remove `go test ./internal/lower` from `CLAUDE.md`'s test list; repoint any file or symbol `docs/contributing/core-module-declarations.md` names that this issue deletes or moves (its "See also" `internal/infer/returntypes_test.go`, `infer.Options.WarnPossibleUndef` under "Lib baseline"); `internal/infer/README.md` describes only the new `infer`. Confirm no live doc names `lower` (`sh -c '! git grep -nE "internal/lower|--tree lowered" -- README.md CLAUDE.md CONTRIBUTING.md docs/contributing internal/data/help'`). Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `lower` is deleted (`test ! -e internal/lower`)
- [ ] `infer`, `psc` and the e2e harness read neither `lower` nor RD's parser (`sh -c '! git grep -nE "internal/lower\"|parse\.(Node|NewSession|Session|Parse\(|ParseFileFrom|ParseSourceFrom|ReparseIncremental|IncrementalRepair|TreeDiffShifted|CoreBuiltin|CoreOperator|SlotAt)" -- internal/infer internal/psc cmd/psc test/e2e'`)
- [ ] No perl-recorded golden changed in the move (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPerlRecordedGoldensUnedited$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRecordedGoldensUnedited ("'`)

### Negative Scenarios
- [ ] Nothing anywhere in the tree imports `internal/lower` (`sh -c '! git grep -n "internal/lower" -- "*.go"'`)
- [ ] No golden directory is still named for `lower` (`test ! -e internal/infer/testdata/lowered`)
- [ ] The known-miss list still governs after the move (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestKnownMissListTwoWay$" -v 2>&1 | grep -q -- "--- PASS: TestKnownMissListTwoWay ("'`)
- [ ] The manifest still accounts for every golden after the move (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/infer -count=1 -run "^TestPerlRecordedGoldensManifestComplete$" -v 2>&1 | grep -q -- "--- PASS: TestPerlRecordedGoldensManifestComplete ("'`)
- [ ] Everything still builds (`go build ./...`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ecb7-7d24-b556-c7dfdf954cbb -->
## Re-time G7 after the loader's tags and branching, from chalk's root with -Ilib

```yaml
title: Re-time G7 after the loader's tags and branching, from chalk's root with -Ilib
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eb70-7b61-9d55-e220b1453152
- 01a24d84-bed5-75d4-9287-0cfad16c6574
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a2aaeb-0cb5-720f-b5aa-c48ba073b50f
blocks:
- 01a27252-ecca-7546-8a8c-568765606918
created: 2026-12-14T02:12:46.903885273Z
updated: 2026-12-25T01:57:42.999091999Z
```

## Prerequisites

- [ ] Settle every maybe in resolve from the module's tags, and settle sub-ness of qualified names and subname
- [ ] Decide each branch point by the declaration and features in force, in compile order: the fix-up
- [ ] Move psc check, analyze and parse onto the chart and the new infer, and the e2e harness off lower

## Context

- paths: `internal/chart/offline/g7.sh`, `internal/chart/testdata/m1a/g7-module.txt` (read), `internal/chart/testdata/m1a/g7-timings.txt`
- commands: `sh internal/chart/offline/g7.sh`
- entrypoints: `internal/chart/offline/g7.sh`

G7: a one-shot parse of the chosen chalk module (`g7-module.txt`) reaches its first result within 100 ms of process start, median of seven. F23: re-timed after branching and the loader's tags (tagging every sub of every loaded module adds to the budget). The timing runs with the invocation chalk would have, from its root with `-Ilib`, now that neither the file's directory nor a project `lib` is searched: check `g7.sh` does so and fix it if not, with the reason. Over 100 ms is a stop to perigrin, not a workaround: record the medians and send them with the cause.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Check that `g7.sh` invokes from chalk's root with `-Ilib`; if not, fix it and say why in the commit.
- [ ] Run `sh internal/chart/offline/g7.sh`; append the seven runs and the median to `g7-timings.txt` with the commit; commit.
- [ ] If the median is over 100 ms, stop: send the medians and cause to perigrin and the orchestrator.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] G7 holds (the milestone's criterion) (`sh internal/chart/offline/g7.sh`)

### Negative Scenarios
- [ ] The timing runs from chalk's root with `-Ilib` (`grep -q -- '-Ilib' internal/chart/offline/g7.sh`)
- [ ] A new timing is recorded rather than an old one reused (`sh -c '! git diff --quiet 4413be47 -- internal/chart/testdata/m1a/g7-timings.txt'`)
- [ ] The recorded timing was taken with branching on, not on the linear stream (`grep -q 'branching=on' internal/chart/testdata/m1a/g7-timings.txt`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

<!-- zhi:issue 01a27252-ecca-7546-8a8c-568765606918 -->
## Take A's G1 close-out run and verdict reading, with the chalk measurement, and update the baseline

```yaml
title: Take A's G1 close-out run and verdict reading, with the chalk measurement, and update the baseline
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eca6-7cdb-8c8c-015a74d7a787
- 01a27252-ecb7-7d24-b556-c7dfdf954cbb
- 01a24d84-bf19-7062-aa9d-391a7afa75f9
- 01a27252-eb11-791c-9d27-c19df8f3649c
- 01a27252-eac8-7a96-9dbd-703971990d36
- 01a27252-eaff-7643-9634-53eceaeeac94
- 01a24d84-be81-714b-b0d5-dbf8bb97bdbf
blocks:
- 01a24d84-bf9a-750c-99ee-8635cd6e2cfb
created: 2026-12-14T02:12:46.922357405Z
updated: 2026-12-26T15:08:28.440213351Z
```

## Prerequisites

- [ ] Delete lower and the old infer, and repoint the infer goldens and their ratchet
- [ ] Re-time G7 after the loader's tags and branching, from chalk's root with -Ilib
- [ ] Add the branching checks: branch points, perl's segmentation against the kept branch, and lexer-rooted not growing
- [ ] Build G1's chalk acceptance measurement, run from chalk's root with -Ilib, and name it in the milestone
- [ ] Measure whether a loader gap A cannot close costs an oracle site, and put any to perigrin
- [ ] Give the ratchet each corpus's @INC as perl's invocation had it when the oracle facts were recorded
- [ ] List every linear-only reader and pin each on a branching lattice or with its reason

## Context

- paths: `internal/chart/testdata/ratchet/baseline.txt`, `docs/assessments/chart-consumer-api/a-verdict.md` (new; A's verdict reading)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet`, `sh internal/chart/offline/chalk-accept.sh`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/testdata/ratchet/baseline.txt`, the milestone's G1 lines

G1, and the superseded bar run and verdict reading of chart-m1a-branching (`bf39`, `bf77`), whose RD-scope floor is retired. A's floor is chart `oracle-exact` 8,524 and `oracle-wrong` 0; N8: G1 is measured as `oracle-wrong` 0, nothing more. Run the ratchet on the finished A, take the chalk measurement from chalk's root with `-Ilib`, and commit the baseline: `oracle-wrong 0`, `oracle-exact-chart` at least 8,524. Write A's verdict reading: each row (G1, G5, G7, G8) with its command, figure and commit; the stops and how each was ruled; the I-R7 re-measure; what B and C inherit. Any figure off its bar is a stop to perigrin.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet` and the oracle mode; restore `test/e2e/.perl-version`; commit the baseline with the reason.
- [ ] Run `sh internal/chart/offline/chalk-accept.sh`; every file of chalk's `lib/` and `script/` must be accepted, or stop.
- [ ] Write the verdict reading; commit (documentation only).
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] `oracle-wrong` is 0 in the committed baseline (`grep -qx 'chart-ratchet: oracle-wrong 0' internal/chart/testdata/ratchet/baseline.txt`)
- [ ] Chart `oracle-exact` is not below 8,524 (`awk '$2 == "oracle-exact-chart" { f = 1; if ($3 < 8524) bad = 1 } END { exit bad || !f }' internal/chart/testdata/ratchet/baseline.txt`)
- [ ] The ratchet shows no regression (`sh -c 'T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make chart-ratchet >/dev/null 2>&1; s=$?; git checkout -q -- test/e2e/.perl-version; exit $s'`)
- [ ] Every chalk file is accepted from its root with `-Ilib` (`sh internal/chart/offline/chalk-accept.sh`)
- [ ] The verdict reading covers every row (`sh -c 'for r in G1 G5 G7 G8; do grep -q "^## $r" docs/assessments/chart-consumer-api/a-verdict.md || exit 1; done'`)

### Negative Scenarios
- [ ] A live oracle run agrees with the committed baseline: `oracle-wrong` is 0 for the chart now, not only in the file (`sh -c 'f=$(mktemp); T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle > "$f" 2>/dev/null; s=$?; git checkout -q -- test/e2e/.perl-version; [ $s -eq 0 ] || exit 1; awk "\$1 == \"oracle-grade:\" && \$2 ~ /^chart/ && NF == 11 { n++; if (\$9 != 0) bad = 1 } END { exit bad || n < 1 }" "$f"'`)
- [ ] The verdict names every stop and how it was ruled (`sh -c 'for k in R2 K-R10 J-R14 F23 K-R2 R-P21; do grep -q "$k" docs/assessments/chart-consumer-api/a-verdict.md || exit 1; done'`)
- [ ] `chart-accepted-perl-refused` is not above its committed 223 in the baseline unless perigrin's ruling on the rise is recorded under a heading this milestone writes (`A's start: chart-accepted-perl-refused rise` or `A: chart-accepted-perl-refused rise`) with his quoted words on the same line; an older entry that merely names the metric does not count (`sh -c 'awk "\$2 == \"chart-accepted-perl-refused\" { f = 1; if (\$3 > 223) bad = 1 } END { exit bad || !f }" internal/chart/testdata/ratchet/baseline.txt || grep -qE "A(.s start)?: chart-accepted-perl-refused rise.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.

perigrin dropped G1a on 2026-12-26 ("Drop it"); see `docs/plans/2026-12-26-chart-inferred-readings-amendment.md`.

<!-- zhi:issue 01a24d84-bf9a-750c-99ee-8635cd6e2cfb -->
## Rewrite the chart README for the consumer API, the loader's tags and branching as built, and close A's docs

```yaml
title: Rewrite the chart README for the consumer API, the loader's tags and branching as built, and close A's docs
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ecca-7546-8a8c-568765606918
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-06T22:41:15.162628459Z
updated: 2026-12-26T15:52:33.919861202Z
```

## Prerequisites

- [ ] Take A's G1 close-out run and verdict reading, with the chalk measurement, and update the baseline

## Context

- paths: `internal/chart/README.md`, the API package's `README.md`, `internal/chart/offline/README.md`, `internal/data/help/` (`psc`'s `-I` and broken-buffer behaviour, `psc parse`), `docs/assessments/chart-consumer-api/m1a-superseded.md` (new)
- commands: `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: `internal/chart/README.md` (the `lex/`, `load/`, `forest/` and `recognize/` sections, "The precedence constraint" for the set-1626 observers; the text those replaced is in `docs/assessments/chart-readme-history.md`), the design's §5.1, §5.2a, §5.3

**In chart-consumer-api-a.** Absorbed into A's README and docs close-out, re-scoped (§5.4). Each earlier issue made only the edits that made the README true. This issue brings the whole of `internal/chart/README.md` in line with the code as A leaves it: the lattice, branching and the fix-up **as built**, with no "keep both and mark" (a fact the loader could not detect is taken as absent, with a diagnostic at its `use`); the loader's `@INC` in perl's order and its tags; `resolve` settling each maybe; the consumer API (`Node`, the SPPF view and the CST) as the only way anything outside `internal/chart` reads the forest. The API package's own README is checked for the same style. `psc`'s embedded help describes `-I`, the broken-buffer behaviour between A and B, and `psc parse` as it now is.

Carried from the absorbed issue: describe, in present tense, that nothing is injected into the lexer; branching is **not** interleaved lexing (the lexer runs up front and asks the parser nothing); the lattice branches where a declaration decides a site; module-enabled features and keywords stay with the lexer's own pragma reading and are not branch points (A16 / H7 / D25); a declaration decides a site only where the lexer has not fixed its segmentation by position (F13 / G16). Branching's measured cost lives under `docs/assessments/` and in `g7-timings.txt`, not in the README.

**What M1a's decision lost** (its keep-both-and-mark, its RD-scope bar, the hand-off of marked sites to M2) is recorded in `docs/assessments/chart-consumer-api/m1a-superseded.md`, not in the README.

The README is evergreen: it describes `internal/chart` as it is, in present tense, with no rulings or their attributions, issue ids, assessment numbers, design § references, dates, measurements or milestone history. It and the embedded help are test data, so `make test` runs.

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); no workarounds.

## Steps

- [ ] Rewrite the README sections to describe the directory as it is; run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`; commit.
- [ ] Check the API package's README against the same rules; correct it; run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`; commit.
- [ ] Update `psc`'s embedded help (`-I`, broken buffers until error recovery, `psc parse`); run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`; commit.
- [ ] Write `docs/assessments/chart-consumer-api/m1a-superseded.md`; commit (documentation only).
- [ ] **Docs (technical writer): live docs outside the chart.** Check each against the code as A leaves it and correct it: `CLAUDE.md` ("Pure-Go Build": `psc` parses with the chart, and `internal/parse`'s parser remains until its retirement; the per-package test list names the chart and no `lower`), top-level `README.md` (PSC section), `internal/infer/README.md`, `conformance/README.md` ("Naming the refusal"), `internal/parse/declarations/README.md` and `docs/contributing/core-module-declarations.md` (the `.tpm` hint tags, and no name of a deleted file). Run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` for the test-data files; the `CLAUDE.md`, top-level `README.md` and `docs/` edits are documentation only. Commit.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The README no longer says the forest takes linear lattices only (`sh -c '! grep -n "Linear lattices only" internal/chart/README.md'`)
- [ ] The README says branching is not interleaved lexing (`grep -qi "not interleaved lexing" internal/chart/README.md`)
- [ ] The README describes no keep-both-and-mark (`sh -c '! grep -niE "keep both|marked site|marked point" internal/chart/README.md'`)
- [ ] The README names the consumer API's `Node` (`grep -q "Node" internal/chart/README.md`)
- [ ] What M1a's decision lost is recorded under docs/assessments (`test -s docs/assessments/chart-consumer-api/m1a-superseded.md`)
- [ ] The README carries no chain issue id, assessment K-number, design § reference or ruling attribution (`sh -c '! grep -nE "\b01a[0-9a-f]{5}\b|\bK[0-9]+\b|§|perigrin|shortcut:" internal/chart/README.md'`)
- [ ] The README and help pass as test data (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`)
- [ ] No live doc names `lower` (`sh -c '! git grep -nE "internal/lower|--tree lowered" -- README.md CLAUDE.md CONTRIBUTING.md docs/contributing internal/data/help'`)
- [ ] The new `infer` has an orientation README (`test -s internal/infer/README.md`)
- [ ] The conformance README names the chart's refusal codes, not RD's (`sh -c '! grep -n "parse.RefusalSites" conformance/README.md'`)
- [ ] The `.tpm` hint tags are documented where `.tpm` syntax is (`sh -c 'grep -qi "hint" internal/parse/declarations/README.md && grep -qi "hint" docs/contributing/core-module-declarations.md'`)

### Negative Scenarios
- [ ] The README does not describe `lower` as a stage, since it is deleted (`sh -c '! grep -nE "internal/lower|lower\.File" internal/chart/README.md'`)
- [ ] No README under `internal/chart` carries an issue id, a § reference or a ruling attribution; if the API package lives outside `internal/chart`, the builder adds its path here (`sh -c '! git grep -nE "\b01a[0-9a-f]{5}\b|§|perigrin" -- "internal/chart/**/README.md"'`)
- [ ] The README carries no dates (`sh -c '! grep -nE "20[0-9]{2}-[0-9]{2}-[0-9]{2}" internal/chart/README.md'`)
- [ ] The embedded help describes `-I` (`sh -c 'git grep -qE -- "-I[ ,]" -- internal/data/help/'`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so. Blockers in finished milestones are left out: `01a24dbb-00a1-78ee`.

The README says nothing about `.tpm` files, type libraries or Typed Perl until they are rolled out (perigrin, 2026-12-26; issue 67c8e722).

<!-- zhi:issue 01a2a8eb-c808-7f29-b274-ee58d5da03f1 -->
## Audit psc's notes over real code

```yaml
title: Audit psc's notes over real code
state: done
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-ec46-76bb-8dd2-399184d82f82
- 01a27252-ec5a-706d-a4a2-21b1fb6ac5ba
- 01a2a8ea-e806-7e20-be8d-24d48ef21f49
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-24T16:39:00Z
updated: 2026-12-26T20:41:18.571005929Z
sessions:
- start_sha: 958a5e512060e844f4677c2d044c5337950bd611
  end_sha: 958a5e512060e844f4677c2d044c5337950bd611
  commits: 0
  started_at: 2026-12-26T20:41:18.198784632Z
  ended_at: 2026-12-26T20:41:18.541965022Z
transitions:
- state: in-progress
  actor: agent:83bb085ccd05-221
  timestamp: 2026-12-26T20:41:18.198784632Z
- state: done
  actor: agent:83bb085ccd05-221
  timestamp: 2026-12-26T20:41:18.541965022Z
```

## Why

perigrin, 2026-12-24: "File a ticket to do an audit of the notes when we are done". The notes are to follow perigrin's rule of the same day: "ambiguity is inherent in the process and we should guide people towards the right answers rather than rejecting them".

## What

(The orchestrator's proposal for the audit.) Once `psc check`, `analyze`, `parse` and the editor run on the chart, run `psc` over real code (the corpora, the CPAN sets, perl's library, and one project as its author would run it) and go through the notes:

- **Every kind of note**, with its wording, a real example and its count, in one table.
- **Does it say** what could not be told, why, and what would settle it?
- **Does its advice work?** Follow it on the example: the module installed or `-I` passed, the type library written, the line rewritten. perl 5.42.0 must read a suggested rewrite as the note says it does.
- **Is it worth showing?** Kinds that are mostly noise, that repeat one cause many times, or that nobody can act on: gather, reword or drop them.
- **Is it in the right class?** A note that is certain should be an error; an error that rests on something unread should be a note.
- **What is still silent?** A finding dropped with no note.

The result is a report under `docs/assessments/` for perigrin to read, with a recommendation for each kind. The fixes are issues of their own.

## Acceptance criteria

- [ ] The report is there, with a row for every kind of note `psc` can give (`test -n "$(ls docs/assessments/*psc-notes*.md 2>/dev/null)"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a2a928-d1e1-7094-a1f2-7cb9481ea209 -->
## Write the chart parser's architecture and a catalogue of Perl's quirks

```yaml
title: Write the chart parser's architecture and a catalogue of Perl's quirks
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a27252-eca6-7cdb-8c8c-015a74d7a787
blocks:
- 01a27252-ecde-73cd-8f79-4d6c80951801
created: 2026-12-24T17:45:00Z
updated: 2026-12-25T01:23:02.052321861Z
```

## Why

perigrin, 2026-12-24, asked: "Do we have a detailed architecture document for the Chart Parser? Especially one that goes into the quirks required to parse Perl?" We do not. `internal/chart/README.md` is a reference by package; the designs under `docs/plans/` say why each decision was made, and later ones override earlier ones. perigrin agreed to this ticket.

## What

(The orchestrator's proposal.) Two linked documents, written after the cutover and before the release, describing the parser as it is then:

1. **How the chart parser works.** From source text to diagnostics: lexing with more than one reading, recognition, precedence, the forest, the loader and the fix-up, what `infer` rules out, the CST. Why a chart and not recursive descent or tree-sitter. What happens when something cannot be read: accepted with a note. One worked example followed all the way through.
2. **A catalogue of Perl's quirks.** One short entry each, which stands on its own and links to related ones: an example, what perl does (run on a named version), how the chart handles it, the symbol that does it, and the test that proves it. To cover at least: `/` and `?`, `{` as block or hash, `<` as less-than or readline, `%` and `&` and `*` as operator or sigil, `-bar` and `-e`, barewords and `=>`, `print bar (1)` and handles, `new Foo (1)`, prototypes and `&` blocks, words that depend on what was declared before them, `use` and `BEGIN` running before the next line is parsed, features and pragmas by scope, signatures against prototypes, heredocs, quote-like operators and interpolation, formats, `__END__` and POD, v-strings, source encodings and the BOM. Known limits are entries too.

**The reader** is a Go developer who may know neither Perl nor parsing theory. perigrin, 2026-12-24: "Dont even assume Perl … remember this is a very large Go project". So:

- The idea comes first, then the term, with diagrams where they help.
- Each piece of Perl is explained where it first matters: sigils, context, `use` and `BEGIN`, prototypes, packages and globs. Where Go has a near equivalent, say what is the same and what is not.
- A quirk's entry says what the example does in plain words before it says why it is hard to parse.
- It names the Go packages, types and functions involved, and says where to start reading and how to run one example through the parser.
- A short glossary covers the Perl and the parsing terms.
 The README stays the reference; what both would say is said once, and linked. Each document declares the paths it covers if the repository has such a mechanism by then. No example is taken from memory: each is run.

## Acceptance criteria

- [ ] The architecture document is there (`test -n "$(git ls-files 'docs/*chart*architecture*.md')"`)
- [ ] The catalogue is there (`test -n "$(git ls-files 'docs/*perl*quirks*.md')"`)
- [ ] Every example in the catalogue is checked against the chart (`go test ./internal/chart/... -run TestQuirksCatalogue -v | grep -q -- "--- PASS: TestQuirksCatalogue"`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is its full text, from the session that filed it.

<!-- zhi:issue 01a27252-ecde-73cd-8f79-4d6c80951801 -->
## Close chart-consumer-api-a: run every milestone criterion and the resolution, and leave it ready for postmortem

```yaml
title: "Close chart-consumer-api-a: run every milestone criterion and the resolution, and leave it ready for postmortem"
state: pending
urgency: normal
milestone: chart-consumer-api-a
blocked_by:
- 01a24d84-bf9a-750c-99ee-8635cd6e2cfb
- 01a2a8eb-c808-7f29-b274-ee58d5da03f1
- 01a2a928-d1e1-7094-a1f2-7cb9481ea209
- 01a2a8ea-e806-7e20-be8d-24d48ef21f49
- 01a2a8f4-8643-7cce-8758-de1240a0b8d1
- 01a2a934-bc3f-7755-9f30-3c5e101dfcd9
- 01a2a947-17e1-7d3d-89dd-808ce38a093b
- 01a2aae4-d9fc-7cfb-91a4-38c35bc20369
- 01a2ab3e-884f-7c53-824e-ab8304bf9f23
- 01a2ab5e-9996-73fc-af87-7f64fb6e84e2
- 01a2ae49-8501-786f-8ef0-da72471a4806
created: 2026-12-14T02:12:46.942358933Z
updated: 2026-12-26T12:23:00.088277116Z
```

## Prerequisites

- [ ] Rewrite the chart README for the consumer API, the loader's tags and branching as built, and close A's docs

## Context

- paths: the milestone body, `docs/assessments/chart-consumer-api/` (records), `test/e2e/.perl-version`
- commands: `git zhi milestone show chart-consumer-api-a --format json`, `git zhi milestone edit chart-consumer-api-a --resolve`, `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`
- entrypoints: the milestone's Acceptance criteria

Run every acceptance criterion in the milestone body, one by one, and the milestone's resolution command (`git zhi milestone edit chart-consumer-api-a --resolve`), restoring `test/e2e/.perl-version` after each run that changes it. Every criterion line must now be a runnable command (the issues that built G1's chalk measurement, the known-miss list, G8, the refusal codes and the broken-buffer behaviour each replaced theirs); a line that is still prose is reported, not run by hand. Check that every issue in the milestone is done or cancelled with its reason, and that every stop's ruling is recorded. List for the postmortem: the records (start, loader gaps, verdict, refusal probe, G7 timings), the rulings made during A, every reported red test off an issue's list, and the residuals B and C inherit. The orchestrator completes the milestone (`--state complete --timeout 900`, since `make test` and `make chart-ratchet` exceed the default per-criterion timeout).

**Conventions** (milestone Context, "Conventions that bind every issue"): `make test` at 100% before every non-docs commit, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` set; README first; every claim about perl names its version (5.42.0 is installed); test and golden in one commit with the reason, and no perl-recorded golden edited to match `infer`; mutation proofs for pinned properties; citations name symbols, never `file:line`; no workarounds, and any remedy outside the decision is a stop to perigrin.

## Steps

- [ ] Run each criterion and the resolution; record each result in the issue's close note.
- [ ] Check every issue's state and every stop's ruling; list the postmortem inputs in the close note.
- [ ] Close: run `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` (100% pass), then `git checkout -- test/e2e/.perl-version`.

## Acceptance Criteria

### Positive Scenarios
- [ ] The milestone's resolution passes (`git zhi milestone edit chart-consumer-api-a --resolve`)
- [ ] The whole suite passes with the corpus (`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test`)

### Negative Scenarios
- [ ] No acceptance criterion in the milestone is still prose: every checkbox line ends in a paren-wrapped command (`sh -c 'b=$(printf "\140"); git zhi milestone show chart-consumer-api-a | sed -n "/^## Acceptance Criteria/,/^## Context/p" | grep -E "^- \[" | grep -v "$b)\$" | grep -q . && exit 1; exit 0'`)
- [ ] No other issue in the milestone is still open (`sh -c 'git zhi list --milestone chart-consumer-api-a --format json | python3 -c "import json,sys; d=json.load(sys.stdin)[\"issues\"]; sys.exit(0 if all(i[\"title\"].startswith(\"Close chart-consumer-api-a\") for i in d) else 1)"'`)
- [ ] Every stop sent to perigrin has its own ruling recorded: each `stop <id>: perigrin` line in the start or loader-gap record has that stop's own heading in the rulings with perigrin's quoted words on the same line, so one stop's ruling cannot pass for another's; and perigrin's ruling on `parenpos_test.go` (`01a27252-eca6`) is recorded the same way (`sh -c 'a=docs/assessments/chart-consumer-api; r=docs/assessments/chart-precedence-v2/rulings.md; test -f $a/a-start.md && test -f $a/a-loader-gaps.md || exit 1; for p in "R2|A.s start: oracle-exact below the floor" "K-R10|A.s start: refused inputs and absent imports" "J-R14|A.s start: refused inputs and absent imports" "F23|A.s start: G7 projected over 100 ms" "K-R2|A.s start: chart-accepted-perl-refused rise" "R-P21|A: a loader gap that costs an oracle site"; do k=${p%%|*}; h=${p#*|}; grep -qhx "stop $k: perigrin" $a/a-start.md $a/a-loader-gaps.md || continue; grep -qE "$h.*perigrin: \"" $r || exit 1; done; grep -qE "A: parenpos_test.go without lower.*perigrin: \"" $r'`)
- [ ] The perl version file is restored after the runs (`git diff --quiet -- test/e2e/.perl-version`)

## Restored

The copy of this issue was lost with a machine on 2026-12-25. This is the text of 15 December 2026 (`docs/assessments/chart-consumer-api/chain/issues.json`); later changes to it are lost, except where it says so.
