# The chart's consumer API, and the route to retiring RD

**Status:** accepted, 2026-12-14, by crochet:assess fixed point at round 12 on revision d261df6d (minute `docs/assessments/chart-consumer-api.md`). Amended the same day in §5.2a by perigrin's ruling on `@INC`: "It should follow Perl". Approved by perigrin for assessment ("Do it?", after the orchestrator asked for approval). Amended in §5.2a by `2026-12-14-chart-compile-time-state-amendment.md`, accepted at round 7 on `5917614a`. Amended in §5.2a, §5.3, §8 and §9 by `2026-12-22-chart-features-known-amendment.md`, accepted by perigrin 2026-12-23 on `8e1d9690` (every feature is known when a token is classed, none is "maybe"). Amended in §5.2a by `2026-12-25-chart-missing-module-amendment.md`, accepted by perigrin 2026-12-25 on `7bf128af6` (the rest of a file is read past a missing module). Amended in §5.3 by `2026-12-26-chart-editor-amendment.md`, accepted by perigrin 2026-12-26 (the editor checks the whole file after each edit, and moves the analysis it keeps along with the text). Amended in §3 and §5.3 by `2026-12-26-chart-inferred-readings-amendment.md`, accepted by perigrin 2026-12-26 (row G1a, the figure for the readings `infer` picks, is dropped).

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under the 2026-12-13 entries from "The chart's consumer API" onward.  The entries from "How readings reach inference" onward are in perigrin/pvm#769, #770 and #771. Each is quoted where it applies.

**Supersedes in part:**
- `2026-12-06-chart-replaces-rd-design.md` (accepted): its route (§5); its choice of how a reading is chosen (§4.2, option 1); how `lower` gets a tree (§4.1, B); goal rows G1, G4, G5 and G6 (§3); the non-goal "Rewriting `infer` beyond what reading the chart's tree requires" (§7); the anti-goal "RD deleted before G1 to G5 and G7 hold" (§7); and "Nothing is cached by default" only as far as §5.2a reads a module's hint tags. Everything else in it stands: the intent (§1), the facts-and-syntax split and `.tpm` as forward declarations (§4.2's "Two kinds of fact" onward, except option 1), `CORE.tpm` as the source of the generated tables (§6), and G2, G3 and G7.
- `2026-12-06-chart-m1a-declarations-design.md` (accepted): what it hands to M1b, M2 and M6, which become milestones A to C here (§5.3), and its RD-scope comparisons, which retire with RD. Its mechanism for imported subs, branching and fix-up, stands, except that a site whose declaration cannot be known is no longer kept both ways and marked (its §4.2 and `bef8`): it is taken as absent (§5.2 here).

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

The largest kinds differ by population. In the static test inputs: a `sub` name read as `BAREWORD` or `PRIVATEREF` (597 nodes), then a list operator read with or without an indirect object (45). In chalk: a bare word read as `BAREWORD`, `FUNC0SUB`, `NOAMP` or `UNIOPSUB` (812, mostly class names, before `->new` or after `isa`), the `sub` name kind (689), and a bare word read as `BAREWORD` or `FUNC0SUB` (613). A `sub` body read as signatured or traditional is a minor kind in the test inputs and absent from chalk.

What reads RD's parser today (`internal/parse`), production code only:

| Package | Files | What it uses |
|---|---|---|
| `lower` | 13 | `*parse.Node` throughout |
| `infer` | 6 | `parse.Node`, `parse.CoreBuiltin`, `parse.CoreOperator`, `parse.SlotAt`; `project.go` parses whole files with `parse.ParseFileFrom` |
| `psc` | 8 | `parse.Node` (52 references), the session and module cache, and the editor path: `IncrementalRepair`, `TreeDiffShifted`, `Damage`, `Edit` |
| `conformance` | 5 | RD's parser (`parse.Parse`), its refusal codes and recorded skips |
| `chart/cmd/ratchet` | 5 | the RD subject and its comparisons |
| `chart/cmd/g7` | 1 | RD's helpers |
| `parseoracle` | — | its default subject builds RD |
| `chart` itself (`load`, `tpm`, `lex`, `forest`) | 5 | helpers that live in the package: `DeclarationFile`, `DirLoader`, `ReadSource`, `XSSubs`, `Shape*`, `IsReadlineTerm`, `InterpolatesCode`, `PerlLines` |

`lower` is about 2,700 lines of non-test Go; `infer` about 6,800.

## 3. The goal

**`psc` runs on the chart alone, `infer` chooses each reading, and nothing that matters gets worse.**

| Row | Exit criterion |
|---|---|
| **G1 Accuracy** | `oracle-wrong` is 0 throughout over the forest: perl's reading is always among the forest's readings. Chart `oracle-exact` does not fall below its figure when this decision is accepted (8,524 on the baseline today). Every file of chalk's `lib/` and `script/` is accepted. |
| **G1a Inferred readings** | From milestone A, at every oracle site where the forest holds more than one reading, the reading `infer` keeps is graded against perl's, and the wrong picks are reported as their own figure, not gated. perigrin, on "Type errors too" at its measured size: "Keep, report the misses". |
| **G2 Broken buffers** | Unchanged from the accepted design: every edit in the typing sequence yields a tree, with the damage marked. Met before the cut-over. |
| **G3 Keystroke latency** | Unchanged: p50 ≤ 50 ms, p99 ≤ 100 ms on `edit5k.pl`, with `infer` timed and reported, not gated. |
| **G4 Batch speed** | No target; the alarm moves from 5× RD's time to 5× the chart's time at the cut-over, fixed then (my call). |
| **G5 Behaviour** | `make test` and the conformance corpus pass on the chart. Analysis results change only where perl's oracle settles a difference in the chart's favour, where a node `infer` cannot settle becomes a diagnostic, where `infer`'s pick is a G1a miss (reported, not gated: perigrin, "Keep, report the misses"), where A re-keys a refusal code or moves one into `infer` (§5.3 A), or where a `use` gains §5.2a's diagnostic (perl's "Can't locate", or a loader gap); each changed golden changes in the same commit as the reason. A G1a miss never edits a golden that records perl's answer (`internal/infer/testdata/lowered`, whose goldens are written from what perl does): the fixture leaves `matching.txt` and is listed as a known miss with its reason, the one way that list may shrink. The known-miss list governs every test that reads those goldens: the infer ratchet, and `psc`'s `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `calls/imported_block.pl` pin, each of which skips a listed miss and fails if it starts matching. Goldens that record what `psc` reports change with the reason, as above. |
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
- **The CST.** A tree in which every node has at most one reading: none only at a G8 node, which is marked unsettled (§8). It can outlive the forest it came from: the editor keeps one between keystrokes, and incremental reparse (if built) reuses one.

What every node gives a consumer:

- its **symbol**, named from the committed grammar (perly.y's, or the `.tpm` grammar's);
- its **byte span** in the source, never a lattice node;
- a **stable identity**, so `psc` maps a cursor to a type with no separate position map;
- its **readings**: at most one for a CST node; one or more for an SPPF node. A reading is a **rule**, named from the committed grammar, and its **children** as a flat list in source order; the forest's binarised rule-position nodes never appear;
- its **marks**: a damaged region (M3) and anything else the parse knows it does not know.

No consumer sees a lattice node, an Earley item, an `Alt`, or a rule-position node. The branching work (`be50`, `be66`, `be81`) changes what sits behind the interface, never the interface.

Whether children are reached only by index, or also through accessors named per rule, is left to the builder (§9). The interface is the same either way.

### 5.2 `infer` on the API

`infer` reads `Node` directly; `lower` is deleted.

- **Rules match on the grammar's symbols and rules**, not on `lower`'s kinds. What `lower` did besides translating moves with it: dropping trivia, carrying parentheses as a fact on a node, and treating a damaged region as opaque, typed `Any`, as `Hole` is today.
- **`infer` never chooses a fact.** What a `use` brings (hints, exports, whether a name is a sub) is detected by parsing the `use` line and loading the module (§5.2a) and settled in `resolve` before `infer` runs, once per fact, so every site that rests on one fact gets the same answer. perigrin: "we aren't guessing we need to parse the use line and detect the facts it brings". A module perl cannot locate is perl's own compile error at the `use`; what the loader fails to detect that perl would is taken as absent (§5.2a): the forest is built as if that `use` brings nothing undetected, and the `use` gets a diagnostic saying what could not be read. perigrin: "Build it as if Unread brings nothing", and: "We can't 'keep both' since one reading is nonexistent". No reading rests on an undetected fact, so neither a type error nor any site picks a value for one.
- **At a node with several readings** left after `resolve`, `infer` types each reading and keeps those consistent with what it knows. Two things rule a reading out: a declared fact it contradicts, as perl has it at that point in compile order (a name's declaration, prototype or import made before the site, a feature in force there; a declaration later in the file does not count), and a type error it produces where another reading produces none. perigrin: "Type errors too". A strict-subs error ("Bareword not allowed") is not such a type error: it is perl's own compile error, so `infer` reports it and does not use it to prefer another reading. perigrin: "No, report it (Recommended)".
  - One left: that is the reading, and the analysis continues on it.
  - None left (every reading contradicts a declaration, or every one has a type error): the readings that tie are treated as survivors, as below, and their type errors are reported.
  - More than one left: if they agree on the analysis, it continues with no diagnostic; if they disagree, a G8 diagnostic, and the node is typed as the join of the survivors.
- **The cost of "type errors too".** A genuine bug in the user's code can make `infer` prefer a reading perl would not take, and then the bug goes unreported. It arises wherever declarations leave more than one reading: on §2's figures, 2,275 sites in 163 of 224 chalk files, which §5.2a's tags barely reduce. perigrin, asked at that size: "Keep, report the misses". G1a reports the misses.

### 5.2a What an import declares

perl runs `use M LIST` as `BEGIN { require M; M->import(LIST) }` the moment the statement is parsed, and lexes the rest of the file with whatever hints `import` set in the compiling scope. perigrin: "`perl` handles this by parsing the import immediately no?", then "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope".

- **The loader tags a module's `import`.** It reads the module (its `.tpm` if one exists, else its chart parse) and records, on the module, each hint call its `import` makes on the caller's compiling scope: `feature->import(...)` and `->unimport(...)`, `strict` and `warnings` the same way, and those calls through `->import::into($target, ...)`; the subs it exports; and every sub it defines, in any package, since perl reads a qualified name as a call once such a sub exists (on 5.42.0, `Foo::Bar->new` deparses to `'Foo::Bar'->new` before `sub Foo::Bar` is loaded and to `Foo::Bar()->new` after). A lifts `resolve`'s shortcut that keeps every reading of a qualified name. A flag argument (`use Mojo::Base -signatures`) is tagged by which flag selects which call. Nothing is run.
- **Hints and exports are scoped differently, as in perl.** A hint (`$^H`, `%^H`: features, `strict`, `warnings`) is lexical, from the end of the `use` statement to the end of its enclosing block. The lexer marks a hint it cannot read as "maybe", as `featuresAfter` does today; after loading, the module's hint tags settle each "maybe" in `resolve`, over the same span. Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2). "Maybe" runs both ways: a hint that may turn a feature off is marked "maybe" as one that may turn it on is, and while a feature is "maybe" the lexer emits both readings of every token it decides by that feature (`isa` and `class` included), so the shortcut that decides them from `On` alone (`internal/chart/lex/lex.go`) is lifted in A. A package export is a glob in the importing package, in force from the `use` onward in that package and not ended by a block (on 5.42.0, `{ use List::Util qw(max); } max 1,2` deparses to `&max`). A lexical export (`use builtin`, the builtin bundle `use v5.39` and later import (observed on 5.42.0), `builtin::export_lexically`) ends with its block and is bound to no package. Both reach the chart through the loader's declarations by position, resolved by M1a's branching and fix-up; a lexical export's declaration ends with its block.
- **A `.tpm` can declare the same tags**, and a `.tpm` governs where present, as with prototypes.
- **Each case is answered by what perl does.** perigrin, of each such question: "That's the answer to all of these questions … 'what does Perl do?'". A module perl cannot locate is perl's compile error at the `use` (on 5.42.0, "Can't locate M.pm in @INC … BEGIN failed--compilation aborted"), so the loader reports that error there and the file is refused as perl refuses it; until B's recovery that is the file's only diagnostic. The loader searches `@INC` as perl would have it for this invocation (perigrin: "Invocation's @INC (Recommended)"), in perl's order: `use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, the most recent first, since they prepend; then `-I` as the invocation passes it, then `PERL5LIB`; then the resolved perl's default. Nothing perl would not search is added: not the file's directory, which perl has not searched since 5.26, nor a project `lib` the invocation does not name (perigrin, 2026-12-14: "It should follow Perl") (on 5.42.0, `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN { unshift @INC, "/s" } print "@INC"'` prints `/s /u /i /p5` before the defaults). A module is located if its `.pm` is found there or a `.tpm` declares it (perigrin: "Yes, .tpm locates (Recommended)"); "Can't locate" applies only when neither holds and the loader knows that whole `@INC`. Where it does not (no perl resolved, or a `use lib` argument it cannot compute), a module it does not find is a loader gap, below, not a refusal. A module perl can read, perl imports exactly what its `import` brings, so the loader must detect it: an export is a sub with the prototype the module gives it, the default (a list operator) where it gives none (on 5.42.0, an imported `frob` with no prototype makes `frob "bad", 2` read as `frob('bad', 2)`), and a name nothing declares is read as perl reads an undeclared word, which is an error only where perl's grammar has no reading for it (`croak "bad"` undeclared is "String found where operator expected") or under strict subs; `foo(1)` and `Foo->new` compile undeclared, and so does `foo $x` while the `indirect` feature is on (under `use v5.36` it is "Scalar found where operator expected"). Where the loader fails to detect what perl would (an `import` it cannot tag, an argument computed at `BEGIN` time, a string `eval` run at compile time or a `BEGIN` block, a call through a variable, a source filter), that is the loader's gap, not a fact about the code: the forest is built as if the source brings nothing undetected and the `use` gets a diagnostic naming the gap (perigrin: "Build it as if Unread brings nothing"), and A closes gaps until none costs an oracle site ("Detect more"). A string `eval` at run time brings nothing, as in perl. A `maybe` a `BEGIN` block leaves follows the same rules. G1 holds unchanged; a gap A cannot close that costs an oracle site is a stop to perigrin, as M1a treats a refused module.
- A `use` cycle is answered as perl's compile order answers it (accepted design §4.2).
- Measured at A's start: how much of the multi-reading width in §2 the tags remove.
- **Branching is bounded.** Readings multiply at nested sites. The forest keeps every reading; only its count of a statement's readings stops past 2^10 (`readings-collapsed`). `infer` needs a bound of its own; its value is left to the builder, measured on chalk and T1, and a node cut by the bound is a G8 diagnostic, never a silent pick.
- **Inference never feeds a parse.** Unchanged from the accepted design: the parse produces every reading, `infer` only chooses among them afterwards, and nothing `infer` learns re-runs the chart.
- **What `infer` keeps:** its types, its type lattice, its symbol table, its project index and its per-construct judgements. `ProjectIndex` loads modules through the chart's loader (`load.Load`) instead of `parse.ParseFileFrom`. `CoreBuiltin` and `CoreOperator` come from `CORE.tpm`'s generated tables.

### 5.3 The milestones

Each is its own crochet decision and chain.

| Milestone | Delivers | Rows |
|---|---|---|
| **A. Consumer API, and `psc` moves** | §5.2a's import tags, settling hints in `resolve`; G1a's grading of `infer`'s picks; §5.1's interface and both types; `infer` rewritten on it, with `lower` and the old `infer` deleted; G8's diagnostics. `psc`'s batch and editor paths run on the chart and the new `infer`. perigrin: "Move psc at A". Refusal codes and the conformance corpus are re-keyed to the chart's, except any whose input perl refuses at compile time but the chart accepts (`call_arity` and `ref_scalar_slot` at least: the chart accepts `push();`, `each()`, `f(1)` under `($$)`, `++1` and `sref(1)` under `(\$)`): those move to `infer` as diagnostics with their codes, and A's refinement probes every code to find them. A reading a declared prototype contradicts is ruled out as §5.2 says; where every reading is, the error is reported with its code, as strict subs is (my call, following perigrin's "No, report it (Recommended)"). The editor's incremental analysis keeps its shape: the damaged subs are found by diffing the previous parse against the new one, before inference, as they are today; `Reanalyze` walks the damaged subs on the new forest and reuses the previous analysis for the rest. | G1, G1a, G5, G7, G8 |
| **B. Error recovery** (the accepted M3) | A broken buffer yields a tree with the damage marked, in the API's marks. RD's `Error` and `Missing` behaviour is the specification to reproduce, read from its tests, not a live comparison (my call). | G2, G3 |
| **C. Retire RD** | The ratchet's RD subject and comparisons retired; RD's helpers moved out of `internal/parse` and its parser deleted. | G1, G4, G6 |

**Between A and B, on a broken buffer** (my call): the editor reports the chart's refusal as a syntax error and keeps the analysis from the last version that parsed. `psc check` reports the refusal and no other diagnostic for that file. The repair tests that need recovery are skipped with the reason "error recovery, milestone B" and return in B. This is the regression the route ruling was ordered to avoid; "Move psc at A" accepts it.

Incremental reparse stays optional, built after C only if G3 fails without it.

### 5.4 What happens to the open chain

A's refinement disposes of every open issue in chart-m1a-branching and chart-perly-w4-followups. None stands by default: an issue that measures against RD's scope, or hands work to M2 or M6, is re-scoped or cancelled with the reason recorded. `be50`, `be66` and `be81` change the forest that §5.1's SPPF type views, so they land before or within A.

## 6. Goals, non-goals, anti-goals

**Goals:** §3's rows.

**Non-goals:**
- Interleaved lexing (accepted design §4.3).
- Narrowing as a step on the way to `psc` (ruled out). The chart may still remove readings perl cannot produce where a lexer rule is wrong, as a bug fix.
- Speed beyond G3 and G4.

**Anti-goals** (failures even if every row is green):
- A reading chosen silently where the choice changes the analysis: by order, by the chart, or by `infer` other than by §5.2's rules (a declared fact, or a type error one reading has and another lacks, as ruled), and never for a fact a `use` brings, which is detected or taken as absent (§5.2). Survivors that agree are not a choice that changes anything.
- `oracle-wrong` above 0 over the forest at any point.
- A consumer reading a lattice node, an `Alt` or a rule-position node.
- RD extended or adapted after this decision, or a new comparison against it added. The existing RD comparisons (the ratchet's RD subject, the RD differentials in `make test`) retire at C.
- A hand-kept builtin or operator table surviving next to `CORE.tpm`.

## 7. Constraints

- `CLAUDE.md`: `make test` passes 100% before every commit; `internal/chart/README.md` is test data; no workarounds.
- Earlier rulings bind: perl's parse is the arbiter and must be among the readings; extras are a cost; test and golden change together.
- Every claim about perl's behaviour names the perl version it was observed on.
- Each milestone goes through crochet: assess, refinement, chain-review, execute, review, postmortem.

## 8. Calls made by the orchestrator

- G1's floor is the chart's own `oracle-exact` at acceptance.
- G4's alarm re-bases onto the chart at the cut-over.
- G8's "the declaration to add to a `.tpm`" is named only where one would decide the site.
- A node whose readings all fail is a diagnostic, not a crash.
- The CST is the analysis's record of what `infer` chose; that it is `infer`'s best reading, which may differ from perl's where G1a counts a miss, satisfies the 2026-11-28 ruling "Even the CST differing isn't bad as long as our CST is more accurate to the actual source". perigrin: "Yes, it's our best reading".
- **Where a CST comes from.** The parser emits the SPPF, broken buffers included (B's damage marks are marks on SPPF nodes). `infer` walks the SPPF and its choices produce the CST: each node with the one reading `infer` kept. Where survivors agree, the CST keeps any one of them, since nothing depends on which. At a G8 node, the CST node holds no chosen reading: it is marked unsettled, typed as the join, and opaque to later passes, as a `Hole` is today. The CST is the analysis's record of what was chosen; it is not what the editor's diff compares.
- **The chart's `resolve` stays.** It removes readings a declaration, import or feature excludes, which perl cannot produce. That applies "declarations decide what names mean" (the accepted §4.2), not a choice among readings perl could take. Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2).
- **Goldens recorded from RD.** G5's goldens were produced through RD. They are the expected behaviour, compared against as files, not by running RD, so they do not breach "RD compared against".

## 9. Left to the builder

- The API package's name and location.
- Whether children are reached by index only, or also through accessors named per rule.
- The representation of identity, and of marks.
- `infer`'s bound on branching, measured.
- How `infer`'s rules are organised against perly.y's roughly 350 rule alternatives.
- The order of A's issues, including when `be50`, `be66` and `be81` land.
- How `resolve` receives a module's hint tags from the loader after loading (§5.2a).
- The exact set of hint calls tagged, beyond those §5.2a names, judged against the corpora.
