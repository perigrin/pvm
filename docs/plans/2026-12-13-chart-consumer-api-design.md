# The chart's consumer API, and the route to retiring RD

**Status:** proposed, 2026-12-13. Approved by perigrin for assessment ("Do it?", after the orchestrator asked for approval); not yet through crochet:assess.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under the 2026-12-13 entries from "The chart's consumer API" onward.  The entries from "How readings reach inference" onward are in perigrin/pvm#769, #770 and #771. Each is quoted where it applies.

**Supersedes in part:** `2026-12-06-chart-replaces-rd-design.md` (accepted). This decision replaces its route (§5), its choice of how a reading is chosen (§4.2, option 1), its approach to how `lower` gets a tree (§4.1, B), the RD comparisons in its goal rows (§3, G1 and G5), and the anti-goal "RD deleted before G1 to G5 and G7 hold" (§7). Everything else in it stands: the intent (§1), the facts-and-syntax split and `.tpm` as forward declarations (§4.2's "Two kinds of fact" onward, except option 1), `CORE.tpm` as the source of the generated tables (§6), and G2, G3, G4 and G7.

## 1. Intent

`psc` analyses Perl through three stages: RD parses a file into `*parse.Node`, `lower` turns that into a vocabulary of about 45 kinds (`lower.File`), and `infer` types it. The accepted design moved this onto the chart one stage at a time, with RD as a safety net until M6.

Two things in the M1b design changed that.

**There was no API for anything outside the chart to read.** perigrin: "This sounds like we didn't design the api right". The chart's output is its internals: `forest.Forest`, int32 arrays of binarised nodes over lattice positions, and `forest.Tree`, one copied derivation. Nothing outside the chart has consumed either. perigrin: "The SPPF and the CST should have the same interface/API".

**A reading cannot be chosen before inference.** perigrin: "I don't think narrowing serves our purpose for psc/pvm", and "Yeah I don't think we can lower *without* inference …". Which of a site's readings is perl's often depends on what inference knows: what a name is, its prototype, what a call returns. So the reading is not chosen by the chart, by a narrowing step, or by `lower`. Inference walks the forest and chooses. perigrin: "Infer walks the forest". What it cannot settle it reports. perigrin: "Report things we can't infer as a diagnostic".

And RD stops being a safety net. perigrin: "No, let's drop RD entirely now".

## 2. Evidence at the start

Measured 2026-12-13 on origin/pu `31a74534`, one run per input, by the orchestrator's measurement (`docs/assessments/chart-consumer-api/evidence-multi-reading-sites.md`). The chart's scope came from `load.Load`, not RD.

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
| **G8 Uninferred sites** | Every node where the surviving readings disagree on the analysis (the types or diagnostics they produce) is a diagnostic naming the site and, where one decides it, the declaration to add to a `.tpm`. Survivors that agree are not a diagnostic: nothing depends on the choice. perigrin: "No diagnostic (Recommended)". |

## 4. Approaches

### 4.1 The route (decided)

| Route | Why or why not |
|---|---|
| The accepted M1 to M6, with RD until M6 | Built around RD as a safety net. Dropped with RD. |
| API, narrowing, cut over, recovery, the rest of M2, incremental | The orchestrator's first proposal. Narrowing was ruled out, and recovery after the cut-over regresses the editor. |
| **API, M3, cut over** | **Chosen.** perigrin: "Consumer API -> M3 -> cut over". Then, asked what `psc` runs on during the API milestone given no RD adapter, perigrin: "Move psc at A". So `psc` moves at A, the editor runs without recovery until B, and the cut-over that remains at C is RD's deletion. |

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

RD gets no adapter onto the API, no comparison at `lower.File`, and no switch in `psc`. perigrin: "No, let's drop RD entirely now". RD serves `psc` until milestone A moves it to the chart, and its parser is deleted at C; nothing new is built against it.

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
- **At a node with several readings**, `infer` types each reading and keeps those consistent with what it knows. Two things rule a reading out: a declared fact it contradicts (a name's declaration, prototype or import, a feature in force, across the project index), and a type error it produces where another reading produces none. perigrin: "Type errors too".
  - One left: that is the reading, and the analysis continues on it.
  - None left (every reading contradicts a declaration, or every one has a type error): the analysis continues on the readings that tie, and the type errors are reported as they would be with one reading.
  - More than one left: if they agree on the analysis, it continues with no diagnostic; if they disagree, a G8 diagnostic, and the node is typed as the join of the survivors.
- **The cost of "type errors too".** A genuine bug in the user's code can make `infer` prefer a reading perl would not take, and then the bug goes unreported. It arises only where declarations leave more than one reading, which §5.2a makes a small residue. This is accepted by ruling, with no extra note (my call: the residue is the case the ruling covers).

### 5.2a What an import declares

perl runs `use M LIST` as `BEGIN { require M; M->import(LIST) }` the moment the statement is parsed, and lexes the rest of the file with whatever hints `import` set in the compiling scope. perigrin: "`perl` handles this by parsing the import immediately no?", then "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope".

- **The loader tags a module's `import`.** It reads the module (its `.tpm` if one exists, else its chart parse) and records, on the module, each hint call its `import` makes on the caller's compiling scope: `feature->import(...)` and `->unimport(...)`, `strict` and `warnings` the same way, and those calls through `->import::into($target, ...)`; and the subs it exports. A flag argument (`use Mojo::Base -signatures`) is tagged by which flag selects which call. Nothing is run.
- **The lexer applies the tags at the `use`, in source order**, as toke.c sees them: from the end of that statement to the end of its scope, exactly as `use feature 'signatures'` is applied today. This replaces `featuresAfter`'s "every feature maybe on" after an unknown `use`, and replaces the file-wide imports shortcut (perigrin, earlier: "File-wide for now") for subs as well as features (my call: the same tag answers both).
- **A `.tpm` can declare the same tags**, and a `.tpm` governs where present, as with prototypes.
- **"Maybe" is left only where the text does not say**: an argument computed at run time (`feature->import(@list)`), a string `eval`, a call through a variable, a source filter. Those keep both readings and reach `infer`.
- A module is tagged once per run and cached. A `use` cycle is answered as perl's compile order answers it (accepted design §4.2).
- Measured at A's start: how much of the multi-reading width in §2 the tags remove.
- **Branching is bounded.** Readings multiply at nested sites, and the forest already collapses a statement past 2^10 readings (`readings-collapsed`). `infer` needs a bound of its own; its value is left to the builder, measured on chalk and T1, and a node cut by the bound is a G8 diagnostic, never a silent pick.
- **Inference never feeds a parse.** Unchanged from the accepted design: the parse produces every reading, `infer` only chooses among them afterwards, and nothing `infer` learns re-runs the chart.
- **What `infer` keeps:** its types, its type lattice, its symbol table, its project index and its per-construct judgements. `ProjectIndex` loads modules through the chart's loader (`load.Load`) instead of `parse.ParseFileFrom`. `CoreBuiltin` and `CoreOperator` come from `CORE.tpm`'s generated tables.

### 5.3 The milestones

Each is its own crochet decision and chain.

| Milestone | Delivers | Rows |
|---|---|---|
| **A. Consumer API, and `psc` moves** | §5.2a's import tags, applied by the lexer in source order; §5.1's interface and both types; `infer` rewritten on it, with `lower` and the old `infer` deleted; G8's diagnostics. `psc`'s batch and editor paths run on the chart and the new `infer`. perigrin: "Move psc at A". Refusal codes and the conformance corpus are re-keyed to the chart's. The editor's incremental analysis (`Reanalyze` by damaged sub, the tree diff) runs on the CST. | G5, G7, G8 |
| **B. Error recovery** (the accepted M3) | A broken buffer yields a tree with the damage marked, in the API's marks. RD's `Error` and `Missing` behaviour is the specification to reproduce, read from its tests, not a live comparison (my call). | G2, G3 |
| **C. Retire RD** | The ratchet's RD subject and comparisons retired; RD's helpers moved out of `internal/parse` and its parser deleted. | G1, G4, G6 |

**Between A and B, on a broken buffer** (my call): the editor reports the chart's refusal as a syntax error and keeps the analysis from the last version that parsed. `psc check` reports the refusal and no other diagnostic for that file. The repair tests that need recovery are skipped with the reason "error recovery, milestone B" and return in B. This is the regression the route ruling was ordered to avoid; "Move psc at A" accepts it.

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
- A reading chosen silently where the choice changes the analysis: by order, by the chart, or by `infer` without a G8 diagnostic or §5.2's note. Survivors that agree are not a choice that changes anything.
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
- **Where a CST comes from.** The parser emits the SPPF, broken buffers included (B's damage marks are marks on SPPF nodes). `infer` walks the SPPF and its choices produce the CST: each node with the one reading `infer` kept. Where survivors agree, the CST keeps any one of them, since nothing depends on which. At a G8 node, the CST node holds no chosen reading: it is marked unsettled, typed as the join, and opaque to later passes, as a `Hole` is today. The editor's incremental `Reanalyze` walks the CST.
- **The chart's `resolve` stays.** It removes readings a declaration, import or feature excludes, which perl cannot produce. That applies "declarations decide what names mean" (the accepted §4.2), not a choice among readings perl could take. Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and `infer` chooses.
- **Goldens recorded from RD.** G5's goldens were produced through RD. They are the expected behaviour, compared against as files, not by running RD, so they do not breach "RD compared against".

## 9. Left to the builder

- The API package's name and location.
- Whether children are reached by index only, or also through accessors named per rule.
- The representation of identity, and of marks.
- `infer`'s bound on branching, measured.
- How `infer`'s rules are organised against perly.y's roughly 350 rule alternatives.
- The order of A's issues, including when `be50`, `be66` and `be81` land.
- How the lexer reaches the loader at each `use` (whether `load.Load` is called per statement or restructured).
- The exact set of hint calls tagged, beyond those §5.2a names, judged against the corpora.
