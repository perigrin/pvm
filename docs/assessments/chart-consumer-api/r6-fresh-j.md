# Round 6, fresh participant J

**Revision read:** `3b5ec2f2` (branch `docs/chart-consumer-api`), `docs/plans/2026-12-13-chart-consumer-api-design.md`, with the brief, the ledger for rounds 1 to 5, and the rulings (pu's file plus the 2026-12-13 entries on `origin/docs/rulings-assess-r2`).

## Recommendation: accept

A competent builder can plan milestone A from this design without building the wrong thing. I found no false claim, no internal contradiction and no missing author-only decision that the ledger has not already recorded and routed. What is left is about how to build A, or about measuring it, and the ledger already holds most of it.

## Blocking findings

None.

## Claims checked and found true at 3b5ec2f2

- §2 importer table: the non-test importers of `internal/parse` are exactly `lower` (13 files), `infer` (6), `psc` (8, with 52 `parse.Node` references), `conformance` (5), `ratchet` (5), `g7` (1), `parse/cmd/subject` (parseoracle), and the chart's `load` (2), `forest`, `lex` and `tpm` (1 each). The chart's helper list matches its `parse.*` uses exactly. `lower` has 2,696 non-test lines and `infer` 6,812.
- §5.2a: on perl 5.42.0, `{ use List::Util qw(max); } max 1,2` deparses to `&max(1, 2)`. A lexical `use builtin qw(ceil)` inside a block is gone after the `}` ("Undefined subroutine &main::ceil").
- §5.2a: the `isa`/`class` shortcut is in `internal/chart/lex/lex.go`, where `plainIsa` reads only `On`. Its own `shortcut:` comment says that a "maybe" `isa` is refused where perl accepts it. Today's "maybe" is one-way (`mayBeOn`, `featuresAfter`).
- §5.2 / P4: `resolve` is positional for the file's own subs (`latest(ds, k)` with `d.from <= k`). On 5.42.0, `foo $x; sub foo {}` deparses to `$x->foo`, so a later declaration does not count, as the design says.
- C13 (chalk `script/` unmeasured): I measured it. I scoped each file with `load.Load` from its own directory plus `chalk/lib`, using a throwaway probe in a scratch copy. The chart accepts all 20 files under chalk `script/`, so G1's "every file of chalk's `lib/` and `script/`" holds today on the acceptance half.

## Residuals

| id | section | finding | evidence | goes to |
|---|---|---|---|---|
| J-R1 | §5.2 (strict subs), extends I-R1 | Every call to a `()`-prototype sub keeps both BAREWORD and FUNC0SUB after `resolve` by design. That covers builtin `true` and `false` from a version bundle, not only `use constant`. If §5.2 is read literally, each BAREWORD reading would carry a strict-subs error that `infer` "reports", so there would be a false "Bareword not allowed" at each one. Chalk's 613 `true`/`false` sites are this case. The BAREWORD of a declared `()` sub is its value, and it agrees with FUNC0SUB. | `resolve.go` `called`: `p == ""` returns `{bareword, func0sub}` ("a constant, or a sub of no arguments"). Probed: `use v5.40; my $x = true;` leaves `term ::= BAREWORD \| FUNC0SUB` at `true`, even though the loader declares `true` lexically with `()` known. Chalk's `Bootstrap/Bindings.pm` (`use 5.42.0`) shows the same at `true` and `false`. | A's refinement |
| J-R2 | §5.2, §8 (`resolve` stays), strengthens C10 and H-R3 | The `sub` name kind (`subname ::= BAREWORD \| PRIVATEREF`) is not import uncertainty. It occurs in a file with no `use` and no lexical sub, where perl cannot produce PRIVATEREF. It reaches `infer` at every named sub, and H-R3 ("agree" includes symbol-table effects) would make each one a G8 diagnostic. §6's "bug fix" clause lets `resolve` drop PRIVATEREF where no lexical sub of that name is in scope and no unread import precedes. A should decide this before it builds the agree test. | Probed: the whole file `sub foo { 1 }` leaves `subname ::= BAREWORD \| PRIVATEREF` at `foo`. | A's refinement |
| J-R3 | §3 G1 vs §5.2a, R2/H-R2 under I1's precedent | Round 5 accepted I1 on the ground that "refinement cannot relax an exit row". The same holds for G1's `oracle-exact` floor, but R2/H-R2 still sends "if it falls, re-base on listed sites" to refinement. Oracle sites are call sites (`SubjectFacts.CallSites`). So a two-way "maybe" reaches them through any sub whose prototype becomes uncertain, for example `use v5.36; use Unread; sub f ($x) {...}; f ...`. I could not show that it falls without running the oracle, so this is not blocking. If A's start measures a fall, it should go back as an amendment, not as a re-base in refinement. | `ratchet/oracle.go` `measureOracle`: exact, wider and wrong buckets over `CallSites`. | A's first measurement, then the author or perigrin if it falls |
| J-R4 | §5.2a, last bullet | "`ProjectIndex` loads modules through `load.Load` instead of `parse.ParseFileFrom`" undersells the replacement. `load.Load` returns declarations (`load.Result`), not a tree. `AnalyzeFile` runs inference over the module, so the replacement is `load.Load` for scope plus a chart parse with that scope, as `psc check` parses a file. | `infer/project.go` `AnalyzeFile` calls `parse.ParseFileFrom` and then `AnalyzeParsed`. `load.Result` has `Decls`, `Operators`, `Unread`, `Loaded`, `Refused` and `Skipped`, with no forest. | refinement wording |
| J-R5 | §5.2a, last bullet | "`CoreBuiltin` and `CoreOperator` come from `CORE.tpm`'s generated tables": the generated tables are the grammar's classes and levels. The typed signatures `infer` reads come from the chart's `.tpm` reader (`internal/chart/tpm`, `types.Signature` in `facts.go`). | `parse.CoreBuiltin` and `parse.CoreOperator` return `[]types.Signature`. | refinement wording |
| J-R6 | §5.2, "a type error it produces" | `infer` emits Error and Warning severities, and `lossy-coercion` is a Warning gated by `Options.WarnLossyCoercion`. If a warning counted as a type error, the chosen reading, and so the CST, would depend on a user flag. Only option-independent, Error-severity type diagnostics should rule a reading out. | `infer/diagnostics.go`. `infer/ops.go` emits `CodeLossyCoercion` only when `a.opts.WarnLossyCoercion` is set. | A's refinement |
| J-R7 | §5.2a, hints | `strict` is tagged, but "maybe strict" (an unread `Mojo::Base`-style import) is not given an effect. Whether `infer` reports a strict-subs error under maybe-strict is unsaid. It is adjacent to F10/P17. | §5.2a lists `strict` among the tagged hints. §5.2 reports strict-subs errors. | A's refinement |
| J-R8 | §5.2a, parenthetical | "(`$^H`, `%^H`: features, `strict`, `warnings`)": warnings live in `${^WARNING_BITS}`, not `$^H`/`%^H`. The lexical-scope claim is still right. | perlvar | wording |

## What I did not examine

- I ran no `make test`, oracle, ratchet or census, as the brief directs. So J-R3's effect on `oracle-exact` is unmeasured.
- The editor tests between A and B (C12, H-R5), and G3 latency.
- The conformance corpus's refusal codes beyond what H1 and H-R6 cover.
- My probe was a throwaway `forest.JProbe` and `cmd/jprobe` in a scratch copy of the tree (`scratchpad/j6/repo`). Nothing in the worktree was modified.
