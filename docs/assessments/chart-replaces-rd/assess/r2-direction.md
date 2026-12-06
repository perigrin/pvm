# Round 2 — direction (prefix D)

**Recommendation: modify.** Revision assessed: `e3e9cd8a` (revision 2).

Round 1's four blocking rows are settled. I promote two of my own residual
rows, D3 (in part) and D4, because each is a statement in the goal table that
is wrong as written, by the standard round 1 applied to K1. Both are
one-sentence repairs. The direction is sound and I would accept once they are
made.

Blocking: 2 (D3c, D4). Residual: 11 (D2, D3 remainder, D5–D10, D11–D13 new).

## Round 1's blocking rows

| Row | Settled? | Grounds |
|---|---|---|
| K1 | Yes | §6 now reads 36 and 27; 5+27+2+1+1 = 36. Not re-counted against the file; K's to confirm. |
| K2 | Yes | §1 qualifies "when RD supplies its imports"; §2 says the 8,524 is the chart with RD's scope; G1 requires scope "derived without RD"; M1 delivers it. |
| K3 = D1 | Yes | perigrin's ruling chooses a separate parser on the chart's engine. §5 states it, places it in M1, forbids the bootstrap cycle with the generated tables, and G6 and §9 match. The citations hold: `readDeclaration` (`internal/parse/declarations.go`), `resolver.read` (`internal/parse/module.go`). The engine takes its grammar as data (`recognize.New(tab *grammar.Tables, …)`, `forest.Build(tab, …)`, `grammar.BuildLR0(start, rules, terminals)`), so a second grammar is feasible. The repair is honest that perl does not arbitrate this grammar. D1 is withdrawn as blocking; what it leaves is D11 and D12. |
| A1 | Yes, from this lens | §4.2 now names the three places a reading is fixed and states the limit for a lexer-fixed marked site. Whether the README citations are exact is A's to confirm. |

## Promoted

### D3c — BLOCKING (factual, small) — §3 G5: "the `psc` latency suite pass on the chart"

**Evidence.** `internal/psc/latency_bench_test.go` is eight benchmarks that
report `ms/p50` and `ms/p99` (`timeEach`, `b.ReportMetric`); the tests beside
them check the fixture and the edit set. `git grep EditBudget e3e9cd8a --
'*.go'` is empty: the gate tests spec §6.10.1 names do not exist.

**Grounds.** G5 is an exit criterion that names something to pass, and there
is nothing that passes or fails. It is a claim about the code that is false,
the same class as K1. Unchanged in revision 2.

**Remedy.** Either drop the clause, or say M-something builds the gate and
name the test and its figure. One sentence.

### D4 — BLOCKING (the goal statement is unsatisfiable as written) — §3

**Evidence.** §3: "The goal is met when all of these hold at once." G1 holds
"at the switch, chart `oracle-exact` ≥ RD's". G4's alarm "is at 5× RD", and
M5 retires `speed-ratio-*`. G6 and M6: "RD's parser is deleted".

**Grounds.** Once G6 holds there is no RD to form G1's comparison or G4's
ratio, so the rows cannot hold at once. "The switch" is also undefined: M1
has a batch switch, M6 the editor's. The single goal is the one thing this
decision gives every later milestone decision to be judged by, so it is the
decision's content, not an implementation detail refinement can fix later:
each milestone has its own refinement and none of them owns §3.

**Remedy.** Date the rows. For example: G1 "at M6's start, against RD's last
recorded figure; `oracle-exact-chart` may not fall afterwards"; G4 "against
RD's time recorded when M5 retires the ratio".

## My round-1 residuals, as they stand

- **D2** (incremental analysis has no milestone and no gate) — stays
  RESIDUAL, still "close in the decision". Unchanged in revision 2: G3 gates
  the parse only, and `analyzeEdit` / `damageFromTreeDiff` / `lower.Relower` /
  `infer.Reanalyze` have no owner in §5. This is the row that decides whether
  psc's editor path is no worse, and K8 reaches the same code from the sizing
  side. I do not promote it because nothing the design says is false; the
  hole is an omission, and M6's own decision can carry it if §5's M6 row says
  so.
- **D3 a, b, d, e** — RESIDUAL. Shipped baseline is a full RD parse
  (`IncrementalRepair` false; K5 agrees); G3's figures are the author's and
  unmarked, and replace spec §6.10.1's 10 ms p99 target without naming it
  (A3 touches the same rows); G3 names no machine or command; the pending
  flip is not said to be dropped.
- **D5** (chalk not pinned; K10 agrees), **D6** (M5 retires the RD
  comparisons before M6 moves the editor path), **D8** (no stall rule; two
  lowerings M1–M6), **D9** (per-keystroke scope with "nothing cached";
  G6's reach over the chart's own imports of `internal/parse`), **D10** (G2
  on one sequence) — RESIDUAL, unchanged.
- **D7** (M1 bundles too much) — RESIDUAL, worse; see D11.

## New, from the repair

### D11 — RESIDUAL (sizing) — §5 M1

M1 now delivers six things: the `lower` rewrite; psc's switch and chart
refusal codes; a second grammar and the `.tpm` parser; `use`/import discovery
on the chart; module loading by chart parse; generation from `CORE.tpm` with
the sync test. Three of those (the `.tpm` parser, discovery and loading,
generation) touch no consumer of RD's tree and are what M2 needs; the other
three are the bridge. Suggest M1 splits along that line, declarations first.
K2's repair also moves a G1 dependency into M1, so M1's "Moves" column should
list G1 (part).

### D12 — RESIDUAL — §5 "What parses `.tpm`", §3 G5

The new `.tpm` grammar has no outside arbiter ("RFC 0001 and pvm arbitrate"),
and its only working reference is RD's typed mode, which M6 deletes. No row
says the new parser must yield the same declared facts as `readDeclaration`
over the 55 `.tpm` files under `internal/parse/declarations/` before RD goes.
Add that to G5, or to M1's exit. Without it the anti-goal "RD deleted before
G1 to G5 hold" does not protect the declarations.

### D13 — RESIDUAL — §5 M1 against M2

M1 loads a module with no `.tpm` "by parsing it with the chart" and reads its
declarations; one reading per file arrives in M2. So M1's loader reads
declarations out of forests that may hold many readings. `forest/resolve.go`
already reads a file's own declared subs that way, so this is feasible, but
the design should say the loader reads declarations that every reading
shares, and what it does where they differ (mark, by §4.2's third rule).

## Other participants' rows

I promote none of K4–K12 or A2–A10. K5, K6 and K8 support D2 and D3; A3
overlaps D3 and D4. No row of theirs conflicts with this lens.

## Not checked

- K1's corrected counts against the file, A1's README citations, and every
  timing and reading count: not re-measured.
- `make test` not run; nothing changed outside this report.
