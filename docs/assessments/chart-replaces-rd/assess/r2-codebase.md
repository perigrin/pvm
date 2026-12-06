# Round 2 — codebase participant (K)

**Recommendation: modify.** Subject: `docs/plans/2026-12-06-chart-replaces-rd-design.md` at `e3e9cd8a` (revision 2).

All four round-1 blocking rows are settled by the repair. One new blocking row (K13) is a miscount the repair introduced; it is a one-number fix. Nothing else in the code stands against acceptance.

Checked read-only with `git show e3e9cd8a:<path>`; no tests were run this round.

## Round 1's blocking rows

| Row | Settled? | Evidence at `e3e9cd8a` |
|---|---|---|
| K1 | **Yes** | §6 now says 36 and 27. `grammar/testdata/core-shape-differences.txt` has 36 entries, 27 starting with `-`. The table's rows sum to 36. |
| K2 | **Yes** | §1 is qualified, §2 names `forest.Scope{Imports: parse.Imports(rd), …}` in `cmd/ratchet/oracle.go`, G1 requires scope derived without RD, and M1 owns the work. The text matches the code. |
| K3 = D1 | **Yes** | The ruling decides it, and "What parses `.tpm`" describes the code correctly (`readDeclaration`, `resolver.read`). The route is buildable: `recognize.New` is documented as grammar-neutral ("perly.y's precedence where tab's rules are perly.y's, nothing otherwise"), `grammar.Generate` takes any grammar, and `internal/lexer` already has `TokenizeTyped` for `.tpm`. Sizing goes to K14. |
| A1 | **Yes, but for one number** | Each cited README passage exists and says what the repair says: "Linear lattices only" (line 2637), "What it leaves" with rule 168 in state 50 and 3 files (line 2091), "Scope-decided words" on a file's own `sub NAME` (line 1516). `lexer-rooted.txt` has 122 entries. The override count is wrong: K13. |

## New this round

### K13 — BLOCKING (factual, trivial) — §4.2 "Resolve, after the chart": "51 override tokens the README lists"

`internal/chart/testdata/tdt/overrides.txt` is 51 lines, of which 3 are `#` comments: **48** entries. (`lexer-rooted.txt` is 122 lines with no comments, so 122 is right.) The README does not state either count; the only figure it gives is 97, for the perl.git entries of `lexer-rooted.txt` (line 892). The number came from round 1's A1, so the architecture participant may want to correct it there too.
**Remedy:** "122 lexer-rooted and 48 override tokens", cited to the two files, not the README.
I class it blocking for the same reason as K1: a false count about the code, fixed in the text.

### K14 — RESIDUAL (sizing) — §5 M1 after the repair

M1 now carries five deliverables: `lower` on the chart's tree, the parser switch, the `.tpm` parser, the chart's own imports and module loading, and tables generated from `CORE.tpm`. D7 already flagged four. Three code facts for refinement:
- The chart's engine is reusable, but its token table and `forest`'s facts and resolve name perly.y symbols (25 literal terminal names in `forest/facts.go`; `scopeGrammar.ok` is false for another grammar). The `.tpm` parser needs its own token mapping and its own fact reader; what RD collects in `p.signatures`, `p.operators`, `p.relations` and `p.variables` has no chart counterpart.
- Loading a module "by parsing it with the chart" happens before M2 and M3. RD's module read recovers and still returns exports from a file it partly refuses; the chart refuses the whole file. Until M3, a module the chart refuses gives no facts.
- `readModule` and its helpers (`internal/parse/exports.go`) walk an RD tree. They are rewritten, not moved.

### K15 — RESIDUAL — §4.2, §5: "declarations must reach the lexer" has no owner

The repair states the requirement and no row of §5 names it. M2's row is unchanged. It also orders the work: the lexer needs imports before it segments, and M1 has the chart find imports by parsing, so a file's `use` statements must be read before the file is lexed in full.

## Round 1's residual rows

- **K4: withdrawn.** #720 is in the tree (`CORE.tpm` line 1044: `isa :infix(ISA) :equiv(<)`).
- **K5 to K12 stand, unchanged in the text.** §2 still shows the Repair row with no note that `IncrementalRepair` is off in shipped `psc` (K5), "already meets the p50" at ~42 ms where I measured 50–52 (K6), 2.75 against a committed 3.4309 (K7), "236 files" of 244 (K10), and "RD WRONG 4" with no key behind it (K11).
- **No promotions.** I considered promoting K5 and K6 with D3. They are misleading rather than false: the benchmark figures are real, and my timing was on a shared machine. I agree with the direction participant that D2, D3 and D4 should be closed in the decision text, since each is a sentence or a dated row, and D2 matches what I found in `psc/incremental_analyze.go` and `lower/relower.go` (K8).

## Not checked

No timing or test was rerun. The other participants' residual rows were read but their evidence was not re-verified, apart from A1's README citations and list counts.
