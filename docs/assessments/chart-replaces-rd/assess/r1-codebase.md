# Round 1 — codebase participant (K)

**Recommendation: modify.** Subject: `docs/plans/2026-12-06-chart-replaces-rd-design.md` at `3395df69`.

The direction survives the code: the chart accepts what the design says it accepts, the RD false error on chalk reproduces, and the 2× speed cost reproduces. Three statements about the code or the evidence are wrong as written (K1–K3), and each is fixed in the text, not by changing course. Nine residual findings go to refinement.

All commands ran in a scratch worktree at `3395df69` (removed afterwards), with `T1_CORPUS` set. Nothing was committed.

## What I verified and it held

| Claim (section) | Evidence |
|---|---|
| `oracle-exact` 8,524 / 8,345, `oracle-wrong` 0, `readings-total` 232,577, 100 statements above 2^10, `tdt-mismatch` 0, ~1.18 terminals per token (§2, §4.2) | `internal/chart/testdata/ratchet/baseline.txt`: `oracle-exact-chart 8524`, `oracle-exact-rd 8345`, `oracle-wrong 0`, `readings-total 232577`, `readings-collapsed 100`, `tdt-mismatch 0`, `terminals-per-token 1.189` |
| RD false error on chalk `lib/Chalk/Bootstrap/Perl/Target/Perl.pm`; chart accepts (§2) | Re-measured. `parse.ParseFileFrom` refuses at line 67, code `trailing_tokens`, on `my %PREC_TERM = (… list_op => 35, not => 30);` (`not` before `=>`). `forest.Parse` accepts with an empty scope and with RD's scope. `perl -Ilib -c` on 5.42.0: `syntax OK`; `perl -ce 'my %h = (list_op => 35, not => 30);'`: `syntax OK` |
| Chart about 2× RD per file (§2) | Re-measured, median of 9, shared machine: Perl.pm 26.4 ms vs 11.8 (2.23×); Actions.pm 54.7 vs 28.4 (1.93×); `edit5k.pl` 51.6 vs 24.8 (2.08×). Ratios match; absolutes ran ~20% above the design's (see K6) |
| perly.y has no conflicts under bison 3.8.2 (§4.2) | `bison -Wall -o /dev/null /opt/corpora/perl5/perly.y`: no conflict lines |
| `parse.Node` has 28 kinds, `Error` and `Missing` among them (§4.1, M3) | `internal/parse/parse.go`, `Kind` const block: 28 names |
| `forest.Tree` is `Sym, Rule, From, To, Kids` (§9) | `internal/chart/forest/forest.go`, `type Tree` |
| `moduleFacts` in `exports.go` reads `@EXPORT`/`@EXPORT_OK` (§4.2) | `internal/parse/exports.go`: `moduleFacts`, `readExportAssignment`, `readExportTags` |
| `perlyPrecedence` is the precedence source, checked by `LevelDifferences` and `parse.LevelsAccountedFor()` (§6) | `grammar/perly.go` `perlyPrecedence`; `grammar/levels.go` `LevelDifferences(grammar, chapter4, parse)` |
| `CORE.tpm` has `sub + :infix(ADD) :tighter(<<) :assoc(left)`, `map`/`grep` as block-and-expression multis, `any`/`all` block only, `not` as `:prefix` and `:prototype($;)` (§6) | `internal/parse/declarations/CORE.tpm` lines 972, 923–926, 108–110, 532, 1114 |
| `TestIsaPrecedenceMatchesPerl`, `TestCoreDerivedPrecedenceIsPerlops`, `TestCoreShapeDifferences`, `BenchmarkRepairTyping`, `Stream.Features` exist (§5, §6) | `parse/expr_test.go`, `parse/precrelations_test.go`, `chart/grammar/coreshapes_test.go`, `parse/repair_bench_test.go`, `chart/lex/lex.go` |
| `psc check` diagnostics and the conformance corpus are keyed by RD refusal codes (G5) | `psc/diagfilter.go` (`parse.RefusalSites[n.Refusal]`), `conformance/file.go` (`RefusalCode parse.RefusalCode`) |
| README "Not built" quote (header) | `internal/chart/README.md` line 135 |

## The three axes

**1. Codebase — partly.** The chart side is described accurately. The RD side is under-described in the way the brief predicted: the `.tpm` reader and the module loader are not components beside the RD parser, they are the RD parser (K3); the chart's graded accuracy already leans on an RD parse (K2); and `lower`, `infer` and `psc` read parse-time facts from `parse.Node` that the chart's tree does not carry (K8).

**2. Architecture — no conflict found from the code.** The chart judges precedence at recognition (README line 241), narrows library operators before recognition (`forest.Narrow`), and keeps scope out of the recognizer, as the design assumes. One tension for the architecture participant: §6 wants the grammar's tables generated from `CORE.tpm`, and `CORE.tpm` is typed Perl that perly.y's grammar cannot read (K3).

**3. Direction — yes.** RD's chalk refusal is a hand-kept special case failing (`not =>`); the chart gets it from the grammar. That is the design's argument, and it reproduces.

## Findings

### K1 — BLOCKING (factual, trivial) — §6: "37 reviewed differences", "File tests … 28"

`internal/chart/grammar/testdata/core-shape-differences.txt` has **36** entries, **27** of them file tests (`grep -vc '^#\|^$'` → 36; `grep -c '^-'` → 27). Same on `origin/pu`. perl has 27 file-test operators. The table's rows sum to 37 only with the wrong 28.
**Remedy:** 36 and 27.

### K2 — BLOCKING (evidence) — §1, §2, G1: the chart's accuracy figure is measured with RD supplying its scope

The 8,524 is not the chart alone. The ratchet parses each file with RD first and hands the chart RD's import facts:
- `internal/chart/cmd/ratchet/oracle.go:69`: `forest.SubjectFacts(tab, src, path, forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)})`
- `internal/chart/cmd/ratchet/verdicts.go`, `chartInputs`: "Recursive descent follows `use` as psc does, and its tree gives the scope facts".
- `forest.Scope`'s fields are `map[string]parse.Import` and `[]parse.LibraryOperator`; its doc says "the forest never loads a module".

§2 says only that the *timings* used an empty scope. So §1's "more accurate than RD" is true of chart-plus-RD, and G1 ("at the switch, chart `oracle-exact` ≥ RD's") cannot be met until something other than RD produces a file's imports. RD produces them as a side effect of parsing (`parser.resolveImports`, `importConstants`, `noteBeginEffects` in `internal/parse/use.go`), not in a loader that can be moved. No row of §5 names this work.
**Remedy:** say in §2 that the accuracy rows use RD-derived scope; name the milestone that makes the chart find a file's own `use` statements and imports without RD, and require G1 to be measured that way.

### K3 — BLOCKING (codebase) — §5 M1, G6, §9: "the `.tpm` reader and module loading leave `internal/parse`"

Neither can leave by moving:
- The `.tpm` reader is the RD parser in typed mode: `readDeclaration` is `readDeclarationWith(newParser(src, res, true))` (`internal/parse/declarations.go`). Signatures, operators, relations and variables are collected by the parser while it parses (`p.signatures`, `p.operators`, `p.relations`, `p.variables`).
- A module with no `.tpm` is read by a full RD parse: `resolver.read` → `readModule(parseRoot(src, r))` (`internal/parse/module.go`).
- `.tpm` is typed Perl (`sub + :infix(ADD) :tighter(<<) (Num $x, Num $y) Num|Inf;`, `multi sub`, typed parameters). perly.y's grammar does not derive it, so the chart cannot read a `.tpm` without grammar that is not perl's.
- §6 has the chart's own tables generated from `CORE.tpm`, so whatever reads `CORE.tpm` must work before the chart's tables exist.

G6 ("no production code imports RD's parser") therefore needs a typed-Perl reader that is neither RD nor the perly.y chart, or an explicit decision to keep RD's parser for `.tpm` only. The design treats this as a relocation ("Where the `.tpm` reader goes", §9) and no milestone builds it.
**Remedy:** state the fact, and decide at design level which it is: a new reader, a chart grammar extended for `.tpm`, or RD kept for declarations with G6 reworded. Move M1's "leave `internal/parse`" to the milestone that can deliver it.

### K4 — RESIDUAL — §6 "Correction: `isa`'s precedence"

`3395df69` does not contain #720 (`git merge-base --is-ancestor c7846c0d 3395df69` fails). At the assessed revision `CORE.tpm` still reads `isa :infix(ISA) :tighter(<) :assoc(nonassoc)`. The claim is true on `origin/pu` (`c7846c0d`: `:equiv(<)`, `<<` now `:tighter(<)`). Rebase the branch before acceptance.

### K5 — RESIDUAL — §2 typing row, G3, M4: Repair is off in shipped `psc`

`parse.IncrementalRepair` is `false` (`internal/parse/incremental.go`) and only tests set it. With it off, `LSPServer.analyze` (`internal/psc/lsp.go`) takes no cache and no previous tree, so every edit is a full RD parse with module resolution. The "Repair p50 9.3 ms, 42% fall back" row is a benchmark of a path users do not run. Today's real baseline is the full parse, ~22–25 ms. This supports M4 being optional, but the table should say so.

### K6 — RESIDUAL — §5 M4: "a full chart parse of `edit5k.pl` (~42 ms) already meets the p50"

I measured 50–52 ms (median of 9, machine shared with other participants) against the 50 ms p50. That figure is `forest.Parse` only: no single reading chosen, no module loading, no `lower`. There is no margin to call G3 met. Real scope did not cost extra in my runs (50.1 ms with RD's 490 imports vs 51.6 empty), so "treat them as lower bounds" is not shown either way.

### K7 — RESIDUAL — §2: `speed-ratio-aggregate-longlived` 2.75

The committed `baseline.txt` says 3.4309. The README records 2.7416 for a quiet run (line 94). Cite which.

### K8 — RESIDUAL (sizing) — §4.1, M1: what "`lower` reads the chart's tree" must rebuild

- `parse.Node` carries about twenty parse-time facts beyond shape: `Resolved`, `Override`, `Signatures`, `Prototype`, `Indirect`, `Handle`, `Comparator`, `NamedUnary`, `RefSlot`, `Fat`, `Refusal`, and more. `lower` (2,696 non-test lines) and `infer` read them. `forest.Tree` has none.
- M1 names `lower` only. `infer` imports `parse` in 6 production files (`AnalyzeParsed(root *parse.Node, …)`, `ProjectIndex` calling `parse.ParseFileFrom`, `parse.CoreBuiltin`/`CoreOperator` for types); `psc` in 8; `conformance` in 5.
- `psc`'s incremental analysis (`internal/psc/incremental_analyze.go`, `lower.Relower`) is built on Repair's `Damage` and `parse.TreeDiffShifted`. No milestone says whether it is rebuilt or dropped.
- The chart itself imports `parse` in production code: `forest` (`InterpolatesCode`, `IsReadlineTerm`, `PerlLines`), `lex` (`IsReadlineTerm`), `grammar` (`InfixInfo`, `CoreShapes`, `LibraryOperator`). G6 needs these moved.

### K9 — RESIDUAL — §6: what `CORE.tpm` supplies today

- Its operator classes are the RFC's (`ADD`, `EQUALITY`, `ORDERING`, `RELATION`, `ISA`, …), not perly.y terminals (`ADDOP`, `CHEQOP`, `NCEQOP`, `CHRELOP`, `NCRELOP`). 16 of 73 `:infix` lines, all 10 `:prefix` and both `:postfix` carry no class. "Which spelling is which terminal" needs a class-to-terminal mapping, and where it lives touches the anti-goal on hand-kept tables.
- It has no file-test entries (0 lines match `sub -X`); they are all to be added.
- `dump` is `sub dump :equiv(=) () None;`, not a prototype-only stub as the ruling's gloss says.
- RD already derives levels from `CORE.tpm`'s relations (`internal/parse/operators.go`). That code is prior art for the generator and must leave `internal/parse` too.

### K10 — RESIDUAL — §2, G1: "236 files, `lib/` and `script/`", "every file"

`git ls-files lib script` at `b425f55` lists 244. The 236 are the `.pm` and `.pl` files; 8 extensionless `script/` files were not measured. Say "every `.pm` and `.pl`", or measure the rest.

### K11 — RESIDUAL — §2, §4.2, §6: figures I could not reproduce from committed data

- "RD WRONG 4": there is no ratchet key for it. The scratch logs I found name 3 distinct `oracle-grade: rd WRONG` sites.
- 636,371 tokens, 13.6%, and the 60 / 35 / 4.5% split come from an uncommitted scratch tool. M2's first issue re-measures them; the design should say they are unreviewed.
- The corpus perl is blead `v5.45.0-68-g94e5086608`, not a release. The sync test's perly.y side and its "named version" behaviour side will be different perls unless pinned.

### K12 — RESIDUAL — header, §4.2, §7

- "Follows: `2026-10-30-chart-parser-v2-design.md`" is not in the tree at `3395df69`; the README says it lives on `origin/docs/chart-parser-v2-design`.
- §4.2 says declarations apply "only what is declared before each point", while §7 keeps the file-wide imports shortcut as a non-goal. One of them needs a qualifier.

## Not checked

The full ratchet and `make test` were not rerun (one heavy job limit; baseline file read instead). The 5.44.0 `isa` verdicts and "RD's verdicts did not change" in #720 were read from the diff, not re-run. The 5× "earlier speed ceiling" was not traced.
