# The chart's consumer API, and the route to retiring RD

**Status:** proposed, 2026-12-13. Not yet through crochet:assess.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under the 2026-12-13 entries from "The chart's consumer API" onward. Each is quoted where it applies.

**Supersedes in part:** `2026-12-06-chart-replaces-rd-design.md` (accepted). This decision replaces its route (§5), its choice of how a reading is chosen (§4.2, option 1), its approach to how `lower` gets a tree (§4.1, B), the RD comparisons in its goal rows (§3, G1 and G5), and the anti-goal "RD deleted before G1 to G5 and G7 hold" (§7). Everything else in it stands: the intent (§1), the facts-and-syntax split and `.tpm` as forward declarations (§4.2's "Two kinds of fact" onward, except option 1), `CORE.tpm` as the source of the generated tables (§6), and G2, G3, G4 and G7.

## 1. Intent

`psc` analyses Perl through three stages: RD parses a file into `*parse.Node`, `lower` turns that into a vocabulary of about 45 kinds (`lower.File`), and `infer` types it. The accepted design moved this onto the chart one stage at a time, with RD as a safety net until M6.

Two things in the M1b design changed that.

**There was no API for anything outside the chart to read.** perigrin: "This sounds like we didn't design the api right". The chart's output is its internals: `forest.Forest`, int32 arrays of binarised nodes over lattice positions, and `forest.Tree`, one copied derivation. Nothing outside the chart has consumed either. perigrin: "The SPPF and the CST should have the same interface/API".

**A reading cannot be chosen before inference.** perigrin: "I don't think narrowing serves our purpose for psc/pvm", and "Yeah I don't think we can lower *without* inference …". Which of a site's readings is perl's often depends on what inference knows: what a name is, its prototype, what a call returns. So the reading is not chosen by the chart, by a narrowing step, or by `lower`. Inference walks the forest and chooses. perigrin: "Infer walks the forest". What it cannot settle it reports. perigrin: "Report things we can't infer as a diagnostic".

And RD stops being a safety net. perigrin: "No, let's drop RD entirely now".

## 2. Evidence at the start

Measured 2026-12-13 on origin/pu `31a74534`, one run per input, by the orchestrator's measurement (`scratchpad/m1b-measure/report.md`, not committed). The chart's scope came from `load.Load`, not RD.

| Inputs | Accepted | With a node holding more than one reading | Such nodes |
|---|---|---|---|
| Conformance cases (`mdtest/*.md`) | 267 of 270 (the 3 refused are refused by perl too) | 52 | 110 |
| `internal/psc/testdata` | 29 of 29 | 19 | 543 |
| `test/e2e/testdata/check` | 11 of 11 | 3 | 5 |
| chalk `lib/` (224 `.pm`) | 224 of 224 | 163 | 2,275 |

Three kinds dominate across every population: a `sub` name read as `BAREWORD` or `PRIVATEREF`; a `sub` body read as signatured or traditional; and a bare word read as `BAREWORD`, `FUNC0SUB`, `NOAMP` or `UNIOPSUB`. Without the first two, 95 of 224 chalk files and 39 of 307 static test inputs still hold one.

What reads RD's parser today (`internal/parse`), production code only:

| Package | Files | What it uses |
|---|---|---|
| `lower` | 13 | `*parse.Node` throughout |
| `infer` | 6 | `parse.Node`, `parse.CoreBuiltin`, `parse.CoreOperator`, `parse.SlotAt`; `project.go` parses whole files with `parse.ParseFileFrom` |
| `psc` | 8 | `parse.Node` (52 references), the session and module cache, and the editor path: `IncrementalRepair`, `TreeDiffShifted`, `Damage`, `Edit` |
| `conformance` | 5 | refusal codes and recorded skips |
| `chart/cmd/ratchet` | 5 | the RD subject and its comparisons |
| `chart` itself (`load`, `tpm`, `lex`, `forest`) | 5 | helpers that live in the package: `DeclarationFile`, `DirLoader`, `ReadSource`, `XSSubs`, `Shape*`, `IsReadlineTerm`, `InterpolatesCode`, `PerlLines` |

`lower` is about 5,900 lines of non-test Go; `infer` about 6,800.

## 3. The goal

**`psc` runs on the chart alone, `infer` chooses each reading, and nothing that matters gets worse.**

| Row | Exit criterion |
|---|---|
| **G1 Accuracy** | `oracle-wrong` is 0 throughout. Chart `oracle-exact` does not fall below 8,345, RD's last recorded figure, at the cut-over, and does not fall afterwards (my call: with RD gone, its last figure is the floor). Every file of chalk's `lib/` and `script/` is accepted. |
| **G2 Broken buffers** | Unchanged from the accepted design: every edit in the typing sequence yields a tree, with the damage marked. Met before the cut-over. |
| **G3 Keystroke latency** | Unchanged: p50 ≤ 50 ms, p99 ≤ 100 ms on `edit5k.pl`, with `infer` timed and reported, not gated. |
| **G4 Batch speed** | No target; the alarm moves from 5× RD's time to 5× the chart's time at the cut-over, fixed then (my call). |
| **G5 Behaviour** | `make test` and the conformance corpus pass on the chart. Analysis results change only where perl's oracle settles a difference in the chart's favour, or where a node `infer` cannot settle becomes a diagnostic; each changed golden changes in the same commit as the reason. |
| **G6 Retirement** | `internal/parse` holds no parser; nothing imports one. `lower` is deleted. |
| **G7 Start-up** | Unchanged: a one-shot `psc check` reaches its first parse result within 100 ms. |
| **G8 Uninferred sites** | Every node where more than one reading stays consistent with what `infer` knows is a diagnostic naming the site and, where one decides it, the declaration to add to a `.tpm`. None is resolved silently. |

## 4. Approaches

### 4.1 The route (decided)

| Route | Why or why not |
|---|---|
| The accepted M1 to M6, with RD until M6 | Built around RD as a safety net. Dropped with RD. |
| API, narrowing, cut over, recovery, the rest of M2, incremental | The orchestrator's first proposal. Narrowing was ruled out, and recovery after the cut-over regresses the editor. |
| **API, M3, cut over** | **Chosen.** perigrin: "Consumer API -> M3 -> cut over". With error recovery before the cut-over, the editor never loses RD's repair. |

### 4.2 How a reading is chosen (decided: inference)

| Option | Why or why not |
|---|---|
| The chart chooses with a marked default (the accepted §4.2 option 1) | Needs facts only inference has. Superseded. |
| Narrowing by features and declarations before `psc` switches | perigrin: "I don't think narrowing serves our purpose for psc/pvm". |
| `lower` refuses a node with several readings | It would refuse something in 163 of 224 chalk files. Superseded by the ruling that lowering needs inference. |
| `lower` emits an `Alternatives` node that `infer` filters | The orchestrator's pick. Not chosen. |
| **`infer` walks the forest** | **Chosen.** perigrin: "Infer walks the forest". `lower` dissolves into `infer`. |

### 4.3 The API's shape (decided: an interface over two types)

| Option | Why or why not |
|---|---|
| One generic view, a CST being a view with one reading per node | Least machinery. Not chosen. |
| Accessors generated per rule over that view | The orchestrator's pick, for compile-time breakage on a re-port. Not chosen. |
| **A Go interface with separate SPPF and CST types** | **Chosen.** perigrin: "3". |

### 4.4 RD (decided: dropped)

RD gets no adapter onto the API, no comparison at `lower.File`, and no switch in `psc`. perigrin: "No, let's drop RD entirely now". RD keeps serving `psc` only until the cut-over deletes it; nothing new is built against it.

## 5. The design

### 5.1 The consumer API

A package outside the chart's internals (name left to the builder) defines one interface, `Node`, implemented by two types:

- **The SPPF.** A view over `forest.Forest`'s arrays. It allocates no node per read and keeps the forest's no-pointer layout.
- **The CST.** A tree in which every node has exactly one reading. It can outlive the forest it came from: the editor keeps one between keystrokes, and incremental reparse (if built) reuses one.

What every node gives a consumer:

- its **symbol** and **rule**, named from the committed grammar (perly.y's, or the `.tpm` grammar's);
- its **children** as a flat list in source order. The forest's binarised rule-position nodes never appear;
- its **byte span** in the source, never a lattice node;
- a **stable identity**, so `psc` maps a cursor to a type with no separate position map;
- its **readings**: one for a CST node; one or more for an SPPF node. A reading is a rule and its children;
- its **marks**: a damaged region (M3) and anything else the parse knows it does not know.

No consumer sees a lattice node, an Earley item, an `Alt`, or a rule-position node. The branching work (`be50`, `be66`, `be81`) changes what sits behind the interface, never the interface.

Whether children are reached only by index, or also through accessors named per rule, is left to the builder (§9). The interface is the same either way.

### 5.2 `infer` on the API

`infer` reads `Node` directly; `lower` is deleted.

- **Rules match on the grammar's symbols and rules**, not on `lower`'s kinds. What `lower` did besides translating moves with it: dropping trivia, carrying parentheses as a fact on a node, and treating a damaged region as opaque, typed `Any`, as `Hole` is today.
- **At a node with several readings**, `infer` types each reading and keeps those consistent with what it knows. One left: that is perl's reading, and the analysis continues on it. None left: a diagnostic, since the forest is required to hold perl's reading. More than one left: a G8 diagnostic, and the node is typed as the join of the survivors.
- **Branching is bounded.** Readings multiply at nested sites, and the forest already collapses a statement past 2^10 readings (`readings-collapsed`). `infer` needs a bound of its own; its value is left to the builder, measured on chalk and T1, and a node cut by the bound is a G8 diagnostic, never a silent pick.
- **Inference never feeds a parse.** Unchanged from the accepted design: the parse produces every reading, `infer` only chooses among them afterwards, and nothing `infer` learns re-runs the chart.
- **What `infer` keeps:** its types, its type lattice, its symbol table, its project index and its per-construct judgements. `ProjectIndex` loads modules through the chart's loader (`load.Load`) instead of `parse.ParseFileFrom`. `CoreBuiltin` and `CoreOperator` come from `CORE.tpm`'s generated tables.

### 5.3 The milestones

Each is its own crochet decision and chain.

| Milestone | Delivers | Rows |
|---|---|---|
| **A. Consumer API** | §5.1's interface and both types; `infer` rewritten on it, with `lower` deleted; G8's diagnostics. `infer` is exercised against the chart on the conformance corpus and chalk, while `psc` itself still runs on RD. | G5 (on the chart, measured), G8 |
| **B. Error recovery** (the accepted M3) | A broken buffer yields a CST with the damage marked, in the API's marks. Matches RD's `Error` and `Missing` behaviour. | G2 |
| **C. Cut over** | `psc` batch and editor paths on the chart; the editor's incremental analysis (`Reanalyze` by damaged sub, the tree diff) on the CST; refusal codes and the conformance corpus re-keyed to the chart; the ratchet's RD subject and comparisons retired; RD's helpers moved out of `internal/parse` and its parser deleted. | G1, G3, G4, G5, G6, G7 |

Incremental reparse stays optional, built after C only if G3 fails without it.

### 5.4 What happens to the open chain

- **chart-m1a-branching** (13 open issues). `be50`, `be66` and `be81` change the forest that §5.1's SPPF type views; they run before or within A. The marks issue (`bef8`) becomes a mark on the API. The issues that measure against RD (the bar run `bf39`, and the `chart-rdscope` row) are re-scoped by A's refinement. The rest stand.
- **`01a2678e`** (K12, library operator lexical end) is unaffected.

## 6. Goals, non-goals, anti-goals

**Goals:** §3's rows.

**Non-goals:**
- Interleaved lexing (accepted design §4.3).
- Narrowing as a step on the way to `psc` (ruled out). The chart may still remove readings perl cannot produce where a lexer rule is wrong, as a bug fix.
- Speed beyond G3 and G4.

**Anti-goals** (failures even if every row is green):
- A reading chosen silently: by order, by the chart, or by `infer` without a diagnostic.
- `oracle-wrong` above 0 at any point.
- A consumer reading a lattice node, an `Alt` or a rule-position node.
- RD extended, adapted or compared against after this decision.
- A hand-kept builtin or operator table surviving next to `CORE.tpm`.

## 7. Constraints

- `CLAUDE.md`: `make test` passes 100% before every commit; `internal/chart/README.md` is test data; no workarounds.
- Earlier rulings bind: perl's parse is the arbiter and must be among the readings; extras are a cost; test and golden change together.
- Every claim about perl's behaviour names the perl version it was observed on.
- Each milestone goes through crochet: assess, refinement, chain-review, execute, review, postmortem.

## 8. Calls made by the orchestrator

- G1's floor is RD's last recorded `oracle-exact`, 8,345.
- G4's alarm re-bases onto the chart at the cut-over.
- G8's "the declaration to add to a `.tpm`" is named only where one would decide the site.
- A node whose readings all fail is a diagnostic, not a crash.
- The CST's ability to outlive its forest is the reason for two types, read from the ruling for option 3, which was offered on exactly that ground.

## 9. Left to the builder

- The API package's name and location.
- Whether children are reached by index only, or also through accessors named per rule.
- The representation of identity, and of marks.
- `infer`'s bound on branching, measured.
- How `infer`'s rules are organised against perly.y's roughly 350 rule alternatives.
- The order of A's issues, including when `be50`, `be66` and `be81` land.
