# Round 1, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `c1bdd2d9` (branch `docs/chart-consumer-api`, worktree rul-m1b). Code read at the worktree, which matches origin/pu `f4ed9662` in `internal/` (no diff); `git diff 31a74534 origin/pu -- internal/{lower,infer,psc,chart}` is empty, so the evidence's revision and pu agree on the code.

**Recommendation: modify.** The direction survives the codebase. Four findings are blocking under the brief's test (contradiction, false claim, wrong step, criterion that already passes); each has a small textual fix. None needs a ruling reopened.

## Blocking

### C1. The editor's incremental path contradicts where a CST comes from (§5.3 row A, §8 "Where a CST comes from")
- **What it says.** A: "The editor's incremental analysis (`Reanalyze` by damaged sub, the tree diff) runs on the CST." §8: "`infer` walks the SPPF and its choices produce the CST … The editor's incremental `Reanalyze` walks the CST."
- **Why it fails.** `Reanalyze` is `infer`. If `infer` produces the CST by walking the SPPF, the new buffer has no CST until `infer` has run, so neither the diff nor `Reanalyze` can run on it. Today damage is computed *before* inference, from two parse trees: `analyzeEdit` (`internal/psc/incremental_analyze.go:30-50`) calls `damageFromTreeDiff` / `damageFromRepair` over `*parse.Node` (`parse.TreeDiffShifted`, lines 109-221, 298-366), then `lower.Relower`, then `infer.Reanalyze`. Also `writes()` (line 382) lowers a subtree to get `AssignedNames`, and `lower` is gone.
- **Consequence if it ships.** Followed literally, A's editor row can't be built. The workable version is: the diff runs between the new SPPF and the old CST (or old SPPF), damaged subs are walked on the SPPF, and undamaged subs keep their CST and traces. That's a different statement from the one written.
- **Fix.** Say what the diff compares and what `Reanalyze` walks for damaged and for undamaged subs.

### C2. §5.2a says it replaces a sub-import shortcut that's already gone, and scopes exports lexically, which perl doesn't do
- **What it says.** The tags apply "from the end of that statement to the end of its scope … and replaces the file-wide imports shortcut (perigrin, earlier: "File-wide for now") for subs as well as features (my call: the same tag answers both)."
- **The code.** The chart's sub imports are already positional. `load.Decl.Pos` (`internal/chart/load/load.go:24-34`) feeds `forest.Import.Pos`, and `resolve` honours it (`internal/chart/forest/resolve.go:358, 387, 394`). M1a's declarations design lifted "File-wide for now" (`docs/plans/2026-12-06-chart-m1a-declarations-design.md:115`). The file-wide form survives only as the ratchet's `chart-rdscope` figure (`Import.Package ""`, resolve.go:33-36), which C retires anyway.
- **What perl does.** An exported sub is installed in the importing package's stash, so it doesn't end at the enclosing `}`. Only hints (`$^H`, `%^H`: features, strict, warnings) and `use builtin` imports are lexical. The chart's features are already block-scoped (`lex.go:136-189`, the `scopes` stack). Non-lexical imports correctly don't end; resolve.go:30-35 records only the *lexical* ones as a K12 shortcut.
- **Consequence if it ships.** Literally, "the same tag answers both" would end an imported sub at the block's `}`. That removes readings perl takes, and would push `oracle-wrong` above 0. The claim also credits A with work that's already done.
- **Fix.** Limit the lexical extent to hint tags. Say that exported subs keep today's positional, package-scoped application. Drop "replaces the file-wide imports shortcut".

### C3. G1's floor passes today and allows a regression (§3 G1, §8)
- **What it says.** "Chart `oracle-exact` does not fall below 8,345, RD's last recorded figure."
- **The code.** `internal/chart/testdata/ratchet/baseline.txt:41-42`: `oracle-exact-chart 8524`, `oracle-exact-rd 8345`. checkpoint3.txt:39 has `oracle-exact-chart 8538`. `oracle-exact-chart` is "reported", not gated (`internal/chart/README.md:628`).
- **Consequence.** The floor is met before any work. Through A and B the chart can lose about 180 EXACT sites and G1 stays green. That's a criterion that passes before its work exists. It's the orchestrator's call, not a ruling.
- **Fix.** Set the floor at the chart's own figure at the decision's start (8,524 baseline, or the current figure), or "does not fall" from now on.

### C4. §2 states several things the code contradicts (each a one-line fix; none changes direction)
1. **"`lower` is about 5,900 lines of non-test Go."** Non-test is **2,696** lines across 14 files. 5,864 is the total *including* tests (`find internal/lower -name '*.go' | xargs wc -l`). `infer`'s 6,800 is correct (6,812 non-test).
2. **"Three kinds dominate across every population."** The second kind, sub body signatured or traditional (`barestmt`), doesn't occur in chalk at all: its 8 kinds don't include it (evidence lines 111-122). In the static psc inputs it has 4 sites, behind `listop ::= LSTOP indirob …` with 45 (evidence lines 84-94).
3. **"The forest already collapses a statement past 2^10 readings."** It doesn't. `countReadings` counts such a statement as 1 *in the metric* (`internal/chart/forest/readings.go:31-58`). The forest keeps every reading. `infer` gets them unbounded. The design already asks for its own bound, so the risk is only that a reader trusts a cap that doesn't exist.
4. **The `conformance` row: "refusal codes and recorded skips."** It runs RD's parser: `parse.Parse` in `internal/conformance/run.go:139` and `ratchet.go:337`.
5. **The table leaves out RD consumers that C must remove.**
   - `internal/chart/cmd/g7/main.go` imports `parse` (`DeclarationFile`). That makes 6 files under `chart/cmd`, not 5.
   - `internal/parseoracle/subject.go:154` makes `internal/parse/cmd/subject` (RD) the oracle's default subject, built with `go build`. It doesn't import the package, so G6's "nothing imports one" could read green while that build breaks at C.

## Residual

### C5. The project index isn't used in production (§5.2, §5.2a)
`psc` passes `nil` for `*ProjectIndex` on both paths (`check_command.go:172`, `incremental_analyze.go:50`). `NewProjectIndex` is constructed only in `internal/infer` tests. §5.2's "declared fact … across the project index" and §5.2a's "`ProjectIndex` loads modules through `load.Load`" therefore describe code that production doesn't use. At A, the declared facts that rule out readings must reach `infer` from the loader's `load.Result` (Decls, Unread), and `infer` takes no such input today. `load.Load` also returns scope, not a parse tree, so "through `load.Load`" really means `load.Load` followed by `forest.Parse`.

### C6. The SPPF view needs the token lattice, which `forest.Parse` drops (§5.1)
`Forest` holds `Root`, `Nodes`, `Alts`, `Readings` (`forest.go:29-35`). `From`/`To` are lattice nodes, and byte offsets live in `lex.Lattice.Nodes[i].Offset` (`lex/lattice.go`). `parseStream` keeps the stream, but it's unexported, and `Parse` returns only `*Forest` (`forest.go:101-127`). "Byte span, never a lattice node" needs the lattice carried alongside. This is for the builder, but it's a change to the chart's exported surface.

### C7. "What `infer` keeps" understates the size of A (§5.2, §5.3 A)
- `infer`'s per-construct judgements are 137 `case *lower.X` arms (`grep -c 'case \*lower\.' internal/infer/*.go`).
- `SymbolTable.blockScopes`, `FileAnalysis.Annotations` and `Positions` are keyed by `lower.ID` (`infer/project.go:31-47`, `symbols.go:97`).
- Rules matched on roughly 350 perly.y alternatives in place of 47 lowered structs (`lower/node.go`) is a rewrite of about 9.5k non-test lines.
- Tests involved: lower 3,168 lines (deleted), infer 13,572 lines / 544 tests, psc 7,002.
- Some mitigation: infer's tests are mostly source-driven. Only 16 `lower.X{…}` literals, in 3 files, build trees by hand.

A carries all of this plus import tags, the API, G8, the move of `psc`, and re-keying. The design names no cost for any of it.

### C8. Unnamed churn and user-facing loss at A (G5)
- `TestPSCCheckLibBaseline` (`internal/psc/lib_baseline_test.go:224-249`) runs `psc check` over perl 5.42.0's privlib and fails on any diagnostic not in an 11-line baseline. The evidence measured 14 of 1,454 privlib files refused by the chart (scope only partly replicated) and 668 files with sites. At A, each refusal becomes a syntax diagnostic. Each disagreeing site becomes a G8 diagnostic.
  - A G8 diagnostic is an allowed golden change under G5.
  - A refusal of a file perl compiles isn't one of G5's two reasons, so A carries a chart fix for each that the design doesn't name.
- `psc parse --tree lowered` is documented (`README.md:96`, `docs/feature-parity-with-uv.md:85`; `internal/psc/parse_command.go`) and can't survive `lower`'s deletion. `psc parse`'s CST output changes shape. The design doesn't mention either.

### C9. Tagging an `import` is a new capability, not a change to what the loader reads (§5.2a)
Today a module with its own `sub import`, or a base other than Exporter, is `Dynamic`, so its imports are left unread (`load/exports.go:137-145, 254-255, 473-480`). Tagging a flag such as `-signatures` means reading the conditionals in `import`'s body (Mojo::Base), and resolving through inheritance and `Import::Into`. On ordering: `load.Load` already builds the file's forest to find its `use` statements (`load.go:73-76`, `Build(src).Load`), so "the lexer applies the tags at the `use`" means a second lex/parse with the tags, as scope works today. §9 rightly leaves this to the builder. Also, the loader caches only within one `Load` ("nothing outlives the call", `load.go:6-7`), while `psc check` shares a `parse.Session` across files. "Tagged once per run and cached" is new.

### C10. The largest multi-reading kind is a declaration fact, which by §8's own division belongs to `resolve` (§8, §5.2)
`subname ::= BAREWORD | PRIVATEREF` has 35,151 sites. `resolve` deliberately keeps both after `sub` (`resolve.go:457-460`). Whether a lexical `my sub`/`state sub` is in scope is something the file declares, which is the work §8 assigns to `resolve` ("removes readings a declaration … excludes"). Leaving it to `infer` multiplies `infer`'s work at every named sub. The same holds for the signatured-or-traditional body: typing each reading means typing a whole sub body twice. That's a G3 risk once the editor moves at A. §6 already allows this as a "bug fix" in the chart, so this is a sequencing note, not a conflict.

### C11. Identity must be stable across reparses, not only within one (§5.1)
`Reanalyze` replays per-sub traces keyed by anchor (`lower.ID{Anchor, Local, Role}`, `lower/id.go:35`; `infer/reanalyze.go:15-60`). Forest indices aren't stable between two parses. §5.1 asks for stable identity only for cursor-to-type. §9 leaves the representation open; it should be required to survive an edit outside the sub.

### C12. Between A and B the skipped set is larger than "the repair tests" (§5.3)
The evidence's inline capture found 1,374 chart grammar refusals among about 1,722 strings from the incremental, didChange and repair tests. Nine `internal/psc` test files touch `Repair`, `Damage`, `DidChange` or `Incremental`. Note too that `parse.IncrementalRepair` defaults to `false` (`internal/parse/incremental.go:17`), so today's editor already does a full reparse. What A gives up is recovery, not incrementality, which the design's framing gets right.

### C13. G1's "script/" is unmeasured
The evidence covers chalk `lib/` only (224 of 224). Nobody has run `script/`.

## Confirmed as stated
- §2's acceptance and site figures (267/270, 52, 110; 29/29, 19, 543; 11/11, 3, 5; 224/224, 163, 2,275; 95/224 and 39/307) all match the evidence.
- Production RD importers match the table: lower 13, infer 6, psc 8, conformance 5, ratchet 5, chart internals 5.
- `parse.Node` has exactly 52 references in psc.
- The symbols infer uses (`CoreBuiltin`, `CoreOperator`, `SlotAt`, `ParseFileFrom`) are as listed.
- `lower` has "about 45 kinds" (47 structs).
- `featuresAfter` / `mayBeOn` are as described (`lex.go:451-544`). `resolve` keeps both readings under `fs.Maybe` (`resolve.go:439-455`).
- `Hole` is typed `Any` (`infer.go:162`).
- `CoreBuiltin` / `CoreOperator` already read `CORE.tpm` (`parse/declarations.go:682-708`), so re-homing them is a move, not a rewrite.

## What I did not examine
- The open chain (§5.4). I didn't read `refs/zhi` or run `git zhi`.
- The rulings text against §4. That's the decisions lens.
- G3/G7 timings on the chart. I ran no benchmarks.
- Whether the 14 privlib and 6 T1 refusals are perl-refused.
- Whether `subname` PRIVATEREF readings are ever perl's without a lexical sub.
- `chart/cmd/ratchet` beyond its `parse` imports.
- `test/e2e` beyond counting its `lower` importers.
