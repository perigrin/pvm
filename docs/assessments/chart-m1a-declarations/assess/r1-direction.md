# M1a assessment, round 1 — direction (prefix D)

**Recommendation: modify.** Revision assessed: `f1c03773` (design revision 1).

The move is right and the order is nearly right. One finding blocks (D1): the design keeps the file-wide scope and adds a compile-order lexer, and its own anti-goal forbids the gap between them. Thirteen residuals follow, most about an exit that no command can yet check.

Lens: paad:pushback's lenses applied inline (scope, contradictions, feasibility, vagueness, omissions).

## What I measured

All at `f1c03773`, in a scratch worktree (removed), `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit`, one machine, one run each.

| Measure | Result |
|---|---|
| `go run ./internal/chart/cmd/ratchet oracle`, chart with RD's scope | exact 815 + 2,153 + 5,556 = **8,524**, wrong 0 (the design's figure reproduces) |
| The same with a third subject, `forest.Scope{}` | exact 815 + 1,259 + 893 = **2,967**, wrong 0, no-answer 5,624 |
| Modules RD loads over the 2,280 oracle files (`parse.LoadedModules`) | 3,003 loads, 69 distinct: 37 have a shipped `.tpm`, 32 do not |
| Those 32, parsed by the chart with an empty scope | 27 accepted; 5 refused, all `Reason:scope` (`Tie::Array`, `Tie::Scalar`, `Unicode::UCD`, `sigtrap`, `Benchmark`; 19 users together) |
| Heaviest users | `Test::More` (`.tpm`) 783 files; `./test.pl` (a `require`d file, 22 ms on the chart) 434; `strict` 356; `warnings` 274 |
| `grammar.Generate` | 5.41 s |
| First `forest.Parse` of `my $x = 1;` after it | **1.67 s**; second 64 µs |
| chalk `b425f55`, 244 files: chart parse of the file plus every non-`.tpm` module RD loads for it (empty scope, best of 3, no table load, no process start) | p50 5.2 ms, p75 5.7 ms, p90 53.2 ms, max 214 ms; 15 files over 100 ms |
| `.tpm` statement forms over the 55 files | `sub` 2,920, `multi sub` 381, `package` 55, `our` 27; no other line form (the design's counts are exact) |

## The three axes

**1. Codebase.** Mostly aligned. `oracle.go:defaultSubjects` builds the scope as §1 says. `grammar/refuse.go:Generate` is the only route to tables; `make chart-tables` writes text under `grammar/testdata/tables` (4.8 MB) and nothing reads it back, so §4.3's embedded loader is new work, not a switch. `forest.Scope` (`forest/resolve.go`) is a name-keyed map with no positions, marked `shortcut: imports are file-wide`. The start-up cost has a second part the design does not name (D5).

**2. Architecture.** Consistent with the umbrella's §5 and §6 and with the M1a rulings, except where it meets "File-wide for now" (README line 113; `forest/resolve.go`; umbrella §7 non-goal). See D1.

**3. Direction.** Right first step: 5,557 of the 8,524 exact sites (65%) exist only because of the scope RD supplies, so the chart cannot stand alone until M1a's third deliverable lands. The scope is large but separable (D2, D3). The exit is strict in intent and not yet checkable by a command (D6 to D9).

## Findings

### D1 — BLOCKING — §4.2, §5.5, §6: the compile-order lexer and the file-wide scope contradict the anti-goal

- **Evidence.** §4.2 rejects option B because "a name imported on line 200 would change line 10". §5.5 says "`forest.Scope` keeps its role". `forest.Scope` is file-wide by ruling: `forest/resolve.go`, "shortcut: imports are file-wide, so a call before its use reads as imported (perigrin, 2026-11-10, 'File-wide for now')"; README line 113 states it as an invariant; the umbrella's §7 makes changing it a non-goal "unless it costs `oracle-exact`". §6's third anti-goal: "An import that reaches resolve but not the lexer, or the lexer but not resolve."
- **Grounds.** For a name called before its `use`, the lexer (positional) does not have the import and resolve (file-wide) does. That is the anti-goal, met by construction, in the case the design used to reject B. Either the design lifts "File-wide for now" without saying so, or M1a cannot close without tripping its own anti-goal. A lexer that segments for an unknown bareword while resolve picks the prototype's reading is also a route to `oracle-wrong` above 0. The umbrella's assessment left this as A8 for M1's decision; this is that decision and it does not answer it.
- **Remedy.** One sentence, and it needs perigrin's word because a ruling moves either way. Either (a) the chart's own import type carries the position of its `use` and resolve honours it, lifting the shortcut as its comment says ("upgrade when it carries each import's position"), README first; or (b) the anti-goal is narrowed to "from its `use` onward", and the design states what a call before its `use` reads as and adds a test for it.

### D2 — RESIDUAL — §8: the order puts the part that carries the bar last

- **Evidence.** §8 fixes "tables before the scope swap". The scope carries 65% of the bar (table above); the tables swap must by §3 leave verdicts unchanged. Nothing in §5.4 needs the generated tables: the loader needs the `.tpm` parser only.
- **Grounds.** The stop rule (§3) fires in the scope swap. Under §8's order it fires after the hand-kept tables are deleted and `CORE.tpm` is edited. The unknown should come first, while everything is still reversible.
- **Remedy.** Drop the constraint or reverse it: `.tpm` parser and differential, then loader with the own-scope figure reported beside RD's, then tables. If a reason for tables-first exists, state it.

### D3 — RESIDUAL — §3, §4.2: the bar does not measure the lexer change

- **Evidence.** Today's 8,524 is reached with imports that reach resolve only; the lexer knows the file's own subs (§4.2). So "own scope ≥ RD-scope" is reachable with option C's behaviour.
- **Grounds.** Option A is the riskiest change (a package RD shares) and no exit line shows what it bought or cost. A site it loses could be hidden by one the loader gains.
- **Remedy.** Land the loader at resolve-only parity first and record the figure. Then the pause-at-`use` change is judged alone: no site lost, the gained sites counted, plus a port test (`foo / 25` after an imported `foo ($)`).

### D4 — RESIDUAL — §3: "at least" is a count, so sites can trade

- **Grounds.** 8,524 own-scope could be 8,500 kept, 24 gained and 24 lost. `oracle-wrong` 0 does not catch exact becoming wider or no-answer.
- **Remedy.** State the bar per site: every site exact under RD's scope is exact under the chart's own, in the same run, each exception listed with perl's reason. Compare in one run, not against the figure frozen at the start: M1a's own table and `CORE.tpm` changes can move the RD-scope figure.

### D5 — RESIDUAL — §2, §4.3: start-up has a second cost, and G7's verdict turns on the module picked

- **Evidence.** §2 names `grammar.Generate` (5.41 s here). The first parse then spends 1.67 s deriving precedence once per tables value (umbrella G7 row names it; M1a does not). On chalk, parse cost alone is 5 ms at the median and 53 ms at p90; 15 of 244 files exceed 100 ms before any table is loaded.
- **Grounds.** Embedding the tables leaves 1.67 s unless the judged tables ship precomputed too. And "a named module … chosen at the first issue for its typical import set" lets the pick decide pass or fail.
- **Remedy.** Say that everything derived once per tables value is precomputed. Fix the selection rule in the decision (for example the median file by import-closure size, named with its commit), and name the machine and the command. A Go benchmark cannot time from process start; say it is a built binary timed from exec.

### D6 — RESIDUAL — §3, §5.5, §8: no command checks the bar

- **Evidence.** The ratchet has one chart key, `oracle-exact-chart`; "how the ratchet reports the two scope figures" is left to the builder. The ratchet is advisory (`Makefile`: "Mainline does not gate on it").
- **Remedy.** Name the two keys and the command (`go run ./internal/chart/cmd/ratchet oracle`) in §3, so the bar reads as "key A ≥ key B in one run".

### D7 — RESIDUAL — §3, §5.3: "verdicts unchanged by the swap" has no stated check

- **Remedy.** The lazy one: the generated files under `grammar/testdata/tables` are byte-identical before and after the swap, apart from listed lines each with perl's reason. Say whether the sync test gates or reports, and against what reviewed list (as `core-shape-differences.txt` is today).

### D8 — RESIDUAL — §3, §5.4: "listed" has no home

- **Grounds.** Refused modules, facts the loader does not reach, and calls into `internal/parse` are each "listed". Where is not said, so no command can check that the list is complete.
- **Remedy.** A committed file per list, held by a test, as `testdata/lex-unmapped-known.txt` is.

### D9 — RESIDUAL — §3: the stop rule covers one failure cause

- **Evidence.** The only stop is "a module the chart refuses is needed for its facts". The five refusals I found are all `Reason:scope`, which a real scope may cure; they touch 19 files. The larger exposure is RD's loader logic that lives inside its parser: `resolveImports`, `noteBeginEffects`, `aliasTarget`, `builderImportList`, `importBuiltins`, `useIfTarget` in `internal/parse/use.go` (1,279 lines), beyond §5.4's list.
- **Grounds.** A miss from an unported fact, from the lexer change, or from G7 has no rule; nor is there a rollback statement.
- **Remedy.** Generalise: any cause that leaves the bar unmet stops and goes to perigrin. State what stays in the tree at a stop (the RD-scope path stays until the bar is met, which §5.5 already implies; the hand-kept tables do not, see D2).

### D10 — RESIDUAL — §2, §6: scope is still seven deliverables; the embedded tables are separable

- **Evidence.** `.tpm` grammar, token mapping and fact reader; the differential; `CORE.tpm` edits, generator and sync test; loader; shared-lexer change; `forest.Scope` retyping and ratchet rewiring; embedded loadable tables with a start-up benchmark; RFC amendment.
- **Grounds.** Nothing in production loads the chart's tables until M1b. In M1a G7 is a proxy, as §2 admits. It shares no code with declarations beyond the generator's input.
- **Remedy.** Keep the ruling's 100 ms here, but let refinement cut G7's build as an independent tail of the chain, or move it to M1b where `psc check` can measure it. Not a reason to hold the decision.

### D11 — RESIDUAL — §5.4: "nothing is cached" needs one more word

- **Evidence.** RD memoises within a run (`resolver.keep`; the ratchet uses `parse.NewSession()`). `./test.pl` costs 22 ms on the chart and 434 oracle files require it: about 10 s more per ratchet run if parsed each time.
- **Remedy.** Say a module is read once per parse (cycles need that anyway) and whether one process may share across files; "cache" then means only what outlives the process.

### D12 — RESIDUAL — §4.2, §5.3: what RD's consumers are owed is asserted, not checked

- **Grounds.** `CORE.tpm` edits ship to `psc` users at once through RD; the lexer change sits in RD's package. "RD's tests are part of M1a's check" names no test.
- **Remedy.** Name them: a token-stream differential with the imported-names input off over the corpora; `psc`'s latency benchmarks no worse (G3); goldens that move listed with perl's reason (G5).

### D13 — RESIDUAL — §4.1: a `.tpm` outside the subset

- **Grounds.** RD's typed mode reads all of typed Perl; the new parser reads four forms. A user's `.tpm` beyond them would give the chart and RD different facts until the full grammar exists.
- **Remedy.** Say the `.tpm` parser refuses and lists such a file (it falls under §3's list), never reads it in part.

### D14 — RESIDUAL — §5.4, §2 (G6): what still imports `internal/parse` afterwards

- **Evidence.** Besides imports and operators, the chart's non-test code calls `parse.InterpolatesCode`, `parse.IsReadlineTerm`, `parse.PerlLines` and `parse.CoreShapes` (`lex/lex.go`, `forest/facts.go`, `grammar/coreshapes.go`).
- **Remedy.** Add them to the M6 list in §5.4 so G6's "part" is exact.

## Does M1a's exit leave the umbrella's rows no worse?

G1: yes if D1 and D4 are answered. G2: untouched. G3 and G5: yes in intent; D12 makes it checkable. G4: reported only; D11 bears on the ratchet's run time. G6: moves as claimed, less D14. G7: moved by proxy only (D5, D10).

## Not checked

`make test`; the full ratchet; any of the `.tpm` grammar on the chart's engine; whether the opt-in lexer input keeps RD's tokens and `State.Equal` identical; whether `CORE.tpm` can gain the facts without moving RD's verdicts; table load time in any embedded format; the five scope refusals under a real scope; perl's own behaviour on any case; the RFC text. The chalk timings exclude table load and process start and use an empty scope.
