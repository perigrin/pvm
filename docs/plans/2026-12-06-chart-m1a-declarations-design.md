# M1a: the chart reads its own declarations

**Status:** accepted, 2026-12-06, at revision 4 (`64420d21`), the fixed point of crochet:assess round 4 (`docs/assessments/chart-m1a-declarations.md`). Rounds 1 to 3 reached a fixed point on revision 3; perigrin then replaced §4.2's approach after a spike (`docs/assessments/chart-m1a-declarations/spike/`), and revision 4 was assessed afresh.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under "2026-12-06: the chart replaces recursive descent" and "2026-12-06: M1a, declarations". Each is quoted where it applies.

**Follows:** `2026-12-06-chart-replaces-rd-design.md` (the umbrella, accepted at `0664278b`, revision 5), whose §5 makes each milestone its own decision. M1 Bridge is split in two. perigrin: "Nope that looks right I think". This is **M1a, Declarations**. M1b, Lowering (`lower` reading the chart's tree, `psc`'s parser switch, chart refusal codes for `psc check`), is a later decision.

**Amended by:** `2026-12-08-chart-m1a-tpm-grammar-amendment.md` (accepted 2026-12-08; §4.1 whole, §5.1, §6's first non-goal, §7's RFC 0001 line: the `.tpm` grammar extends perly's). `2026-12-08-chart-m1a-isa-nonchaining-amendment.md` (accepted 2026-12-08; §5.3: `isa` does not chain, and a chaining level may hold `nonassoc` operators). `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` (accepted 2026-12-21; §1 item 3, §4.2's heading, row C and "What follows" bullets 1, 2 and 4, §8's third and fourth bullets: branch points are decided as the loader compiles, the decided path is re-parsed, one branch is kept per point). `2026-12-23-chart-lazy-lattice-amendment.md` (accepted 2026-12-23; §1 item 3 and the first sentence of row C as amended: a segmentation is lexed when it is first asked for). `2026-12-23-chart-feature-hook-amendment.md` (accepted 2026-12-23; the last bullet of §4.2: the file is lexed again where a module turns signatures or class on or off).

## 1. Intent

Today the chart's accuracy, 8,524 sites matching perl, rests on RD: the ratchet parses each file with RD first and hands the chart RD's imports and library operators (`forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)}`, `internal/chart/cmd/ratchet/oracle.go`). The chart's builtin and operator classes and its precedence are hand-kept in `grammar/perly.go`. And `.tpm` files are read only by RD's parser in typed mode.

M1a makes the chart stand on declarations it reads itself:

1. **A `.tpm` parser on the chart's engine** reads declarations.
2. **The chart's builtin, operator and precedence tables are generated from `CORE.tpm`**, with a sync test against perly.y and perl.
3. **The chart resolves a file's `use` statements to imports and loads modules itself**, and the chart's lexer emits every segmentation a name's declaration could decide, so the declarations pick among them after loading, at the positions perl's compile order gives them.

Every later milestone depends on these: M1b lowers a tree whose readings these facts decide, and M2 narrows by them.

## 2. Goal rows moved

The umbrella's single goal governs: `psc` runs on the chart parser alone, and nothing that matters gets worse. M1a moves:

| Row | M1a's part |
|---|---|
| **G1 Accuracy** | The chart's scope derived without RD, at no loss (§3). |
| **G6 Retirement** | The chart's imports, module loading and `.tpm` reading no longer come from RD's parser. RD keeps its own `.tpm` reader until M6 (§5.4). |
| **G7 Start-up** | A one-shot `psc check` on a typical module reaches its first parse result within 100 ms of process start. perigrin: "100ms". Today the chart's tables are built by `grammar.Generate` at start-up, about 5 s, against about 18 ms for RD's whole start. |

The other rows must be no worse at M1a's end. G2 to G5 are untouched by M1a, since `psc` still parses with RD.

**How G7 is measured in M1a** (my call). `psc` does not run the chart until M1b, so M1a times the chart's path directly: a benchmark from process start through loading the embedded tables, resolving and loading the imports, uncached and transitively, to the first parse result, on a named module from `perigrin/chalk` at a pinned commit, chosen at the first issue for its typical import set. The first parse's own cost counts. If the bound fails, a cache or another remedy goes to perigrin rather than being added. M1b re-measures through `psc check` itself.

## 3. The exit bar

perigrin: "Strict bar".

- With the scope the chart derives itself, the ratchet's `oracle-exact` is at least what the chart scores with RD's scope, measured on the same corpora at M1a's start (8,524 on pu `3ca8bc47`; re-measure at the start rather than quote this).
- `oracle-wrong` is 0 throughout.
- Every module the chart refuses while loading is listed with the reason.
- If the bar falls only because a run-time `require` no longer supplies facts that RD's file-wide scope gave, it is re-based on those sites, each listed (perigrin: "As perl compiles (Recommended)").
- If the bar cannot be met because a module the chart refuses is needed for its facts, M1a stops and reports it rather than closing on a regression. Error recovery is M3's, and the decision about what to do then is perigrin's.

The tables generated from `CORE.tpm` replace the hand-kept ones only if the ratchet's verdicts are unchanged by the swap, apart from differences perl's oracle settles in the generated tables' favour, each with its reason.

## 4. Approaches

### 4.1 The `.tpm` grammar's extent (decided: declarations only)

| Option | What it is | Trade-off |
|---|---|---|
| **Declarations only** | A grammar for the four statement forms the shipped `.tpm` files use: `sub` (2,920 lines), `multi sub` (381), `package` (55), `our` (27), across the 55 files under `internal/parse/declarations`, with typed signatures and returns, attributes (`:infix(ADD)`, `:tighter(<<)`, `:prototype($;)`, …) and subs named by operator spelling (`sub + …`) | **Chosen.** perigrin: "Can we start with declarations only and do all of Perl + Types later?" Small; needs no operator table, so it can read `CORE.tpm` before any table exists |
| All of Perl plus types | RFC 0001's "Perl whose declarations carry types" as written | A second copy of perly.y's grammar, and a lexer needing the classes generated from `CORE.tpm`: a bootstrap loop. Deferred |

**`CORE.tpm` stays within the declarations subset** permanently, since it is read before any table exists. A later full grammar may use the generated tables because `CORE.tpm` is not read by it. RFC 0001's description of `.tpm` is narrower in practice until then; the RFC is amended to say so (§7).

### 4.2 How declarations decide segmentation (decided: a branching token stream, decided after loading)

The lexer that fixes segmentation is `internal/lexer`, which RD shares and which survives RD's retirement; `internal/chart/lex` classes its tokens. Whether a name is declared, and whether its prototype is empty, decides segmentation in toke.c. On perl 5.42.0 (`perl -MO=Deparse,-p`), `foo / 25` reads `/` as division when `foo` is undeclared or declared `()`, and as a pattern when `foo` is declared with no prototype (`sub foo;`) or a non-empty one (`sub foo($);`). Today `internal/lexer` expects a term after any undeclared word (`expect.go`, the Word case), so it reads the pattern where perl reads division, and imported constants mis-lex the same way (T1 `fcntl_accmode.t`, `O_RDONLY & O_ACCMODE`).

| Option | What it is | Trade-off |
|---|---|---|
| A. Pause at each compile-time import | Lex to the end of each statement or `BEGIN` block that brings facts in, add its names to the lexer's state, resume | Ruled first ("A", then "Keep A (pause at each use)"), and superseded. It keeps the lexer choosing, so perl's parse can be missing wherever a declaration is unknowable |
| B. Lex twice, or fix up metadata after one lex | Re-lex with every import known, or correct the CST afterwards | Lexing twice gets order wrong; metadata fixed afterwards cannot change tokens the lexer already fixed |
| **C. Branch, then decide** | At each point where toke.c's choice depends on what a name is, the chart's lexer emits both segmentations and the token stream branches until they rejoin. The chart parses every branch. After every module is loaded, a fix-up pass applies each declaration from its position (§5.5) and keeps the branch perl's compile order gives | **Chosen.** perigrin, on A against a fix-up: "This decision feels like it was a false dichotomy … and that maybe we are allowing the current lexer implementation steer us into a local maximum"; then: "Adopt branching + fix-up (Recommended)" |

**What the spike measured** (`spike/report.md`, perl.git `t/`, T1 and chalk at the M1a revision's base; re-measure rather than quote):

- Branch points are rare: 259 in 1,337,093 tokens, 0.19 per thousand; 36 of about 2,400 files branch; chalk has none. They are `&` (sigil or bitwise-and), `{` (block or hash), `<<` (heredoc or shift), `/`, `<` and `%`.
- `recognize.Recognize` accepts a branching token stream already, and recognition cost is within noise on the aggregates; files that branch cost 9 to 14% more, and one heredoc branch 5×.
- Both branches parse at 194 of 228 tested points, so the branch defers the declaration's question to the fix-up; it does not answer it.

**What follows.**
- Perl's parse is among the readings at every such point, which lifts the umbrella §4.2's stated limit for lexer-fixed sites, Kegler's case included: both readings are held and the site is marked.
- With no declaration in force, the fix-up keeps the reading perl gives an undeclared word, which corrects today's lexer at those points. A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) keeps both branches and is marked, as the umbrella's marked default says.
- The branching is the chart's own: `internal/lexer` gains an opt-in mode that RD does not use, so RD's tokens, ratchet keys and incremental `State.Equal` convergence stay identical (my call). RD's tests are part of M1a's check.
- `forest.build`, `forest.Narrow`, resolve, `ChartRefusal` and the readings count read one linear token stream today (`TestForestLinearLatticesOnly`; README, "Linear lattices only"). M1a teaches them a branching one; the README changes first.
- Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed.

### 4.3 Build-time work for start-up

perigrin: "We can do an offline pass to embed the G7 tables rather than doing it at startup … ultimately it would be done during compilation". Everything that depends only on the grammar and `CORE.tpm` is computed at build time and embedded in the binary: the tables `grammar.Generate` builds (4.87 s today), as `make chart-tables` already writes them, and what `recognize.New` derives from them on its first call (1.79 s today). Both are held to the build by a drift check. Start-up loads data and computes nothing from the grammar; reading the committed tables takes about 9 ms. The format of what is embedded is the builder's, within G7's 100 ms.

## 5. What is decided

### 5.1 The `.tpm` parser

perigrin: "Make a new parser based on the existing chart parser to parse the tpm files". A second grammar run on the chart's engine, not an extension of perly.y's. The engine takes its grammar as data (`recognize.New`, `forest.Build`, `grammar.BuildLR0`). It needs its own token mapping and its own fact reader: what RD collects in `p.signatures`, `p.operators`, `p.relations` and `p.variables` has no chart counterpart today (`forest/facts.go` names perly.y terminals).

### 5.2 Its check against RD (my call)

While RD exists it is the reference. Over all 55 shipped `.tpm` files, the new parser yields the same signatures, operators, relations and variables as `readDeclaration` (`internal/parse/declarations.go`), every difference listed and each either fixed or ruled on. This is a differential test, and it retires with RD in M6.

### 5.3 Tables from `CORE.tpm`

As the umbrella's §6 decides: builtin and operator classes and precedence come from `CORE.tpm`; `do`, `goto`, `dump`, `catch` and `method` are grammar keywords and `CORE.tpm` keeps their stubs; the 27 file tests become `:prefix` operators at named-unary precedence; `any` and `all` are derived as `BLKLSTOP`; non-operator precedence tokens stay in the grammar. The hand-kept lists and `perlyPrecedence` in `grammar/perly.go` are deleted. `CORE.tpm` names RFC 0001 classes, not perly.y terminals, so the generator derives each terminal from the class, associativity and chaining `CORE.tpm` declares. Where `CORE.tpm` does not say enough today (`~~` and `<=>` are non-chaining in perl, `NCEQOP`, while `CORE.tpm` gives `EQUALITY` and `:equiv(==)` with `chain_na`; `&`, `|`, `^`, `<<`, `>>`, `..` and `...` carry no class), `CORE.tpm` gains the facts in its own terms. perigrin: "Add the facts to CORE.tpm (Recommended)". RD reads the same file, so each such edit leaves RD's verdicts unchanged or changes them only where perl agrees, golden and test together, and the §5.2 differential is re-run against the edited file. No spelling-keyed map survives in the generator.

The precedence tokens `CORE.tpm` does not declare stay in the grammar, as the umbrella's §6 says: `?:`, `->`, the list-operator and named-unary levels, `PREC_LOW`, and perly.y's level-mates `CORE.tpm` lacks, such as `POSTJOIN` beside `++`. `,` and `++`/`--` are declared in `CORE.tpm` and derive from it like any operator. The undeclared ones are each anchored in the grammar relative to a `CORE.tpm` operator by name (for example, `?:` looser than `..` and tighter than `=`), not by a level number, so the derived order has one source per token (my call). The sync test reports every operator where perly.y's terminal or level differs from what `CORE.tpm` derives, and the expressions perl groups or refuses at each pair of adjacent levels, on a named perl version.

### 5.4 Imports and module loading

The chart resolves a `use` to its imports from the module's `.tpm` where one exists (§5.1), and otherwise by parsing the module with the chart and reading its declarations: prototypes, `use constant`, `@EXPORT` and `@EXPORT_OK`, packages, as RD's `moduleFacts` does today (`internal/parse/exports.go`). Modules load in `use` order, a `use` cycle answered as perl's compile order answers it. Nothing is cached; a cache is raised only if G7 or the ratchet's time says so.

The loader reaches RD's facts in full where §3's bar needs them, including Exporter's import lists (`:DEFAULT`, `%EXPORT_TAGS`), XS prototypes (`XSSubs`), `use if` and `require`d files; any fact it does not reach is listed (my call). It may call `internal/parse`'s non-parser helpers (the embedded `.tpm` files, `XSSubs`, the loader's directory roots) in M1a; each such call is listed for M6, which moves them out before RD is deleted.

A library's infix words (`LibraryOperators` today, a `.tpm`'s `:infix` words) are imports for this purpose: they reach resolve through `forest.Scope`, from their position onward (§5.5). Where one decides a segmentation, it does so through the §4.2 branch and fix-up like any declaration (my call).

RD keeps its own `.tpm` reader and loader until M6. The chart packages that import `internal/parse` today (`grammar`, `lex`, `forest`) stop doing so for imports, operators and declarations; rewiring RD onto the new parser would be an import cycle and is not done.

### 5.5 Where the facts go

**Imports are positional.** perigrin: "Lift file-wide: positional (Recommended)". A fact applies from the end of the statement or `BEGIN` block that brings it in at compile time: a `use` or `no` statement, or a `BEGIN` block whose body requires a file or calls `import` (`BEGIN { require './test.pl' }`). Resolve and the §4.2 fix-up honour that position, so a call before it reads as perl reads it there. A run-time `require` gives nothing, as perl's compiler sees it. perigrin: "As perl compiles (Recommended)". This lifts the 2026-11-10 shortcut "File-wide for now" (`forest/resolve.go`; README, "Resolve") and the umbrella §7's non-goal that kept it; the README changes first.

`forest.Scope` keeps its role: the caller supplies it and the forest never loads a module. Its fields change from RD's types (`parse.Import`, `parse.LibraryOperator`) to the chart's own. The ratchet's `chartInputs` and `oracle.go` build the chart's scope from the chart's loader, and report the RD-scope figure beside it until §3's bar is met.

## 6. Goals, non-goals, anti-goals

**Goals:** §2's rows, judged by §3's bar.

**Non-goals:**
- A `.tpm` grammar for all of Perl plus types (§4.1).
- `lower` reading the chart's tree, `psc`'s parser switch, chart refusal codes: M1b.
- Choosing one reading (M2), error recovery (M3).
- Caching module facts.
- Rewiring RD onto the new `.tpm` parser.

**Anti-goals:**
- `oracle-exact` below the RD-scope figure at M1a's close, or `oracle-wrong` above 0 at any point.
- A hand-kept builtin, operator or precedence table surviving next to `CORE.tpm`.
- A branch point decided other than by the declaration in force at its position, or decided silently where no declaration can be known.
- Perl's reading missing from the token stream at a point whose segmentation a declaration decides.
- A module the chart refuses dropped silently.
- `grammar.Generate` on `psc`'s start-up path.

## 7. Constraints

- `CLAUDE.md`: `make test` passes 100% before every non-docs commit; `internal/chart/README.md` is test data and changes first in each PR; no workarounds.
- Earlier rulings bind: perl's parse is the arbiter; test and golden change together.
- Every claim about perl's behaviour names the perl version it was observed on.
- RFC 0001 (`docs/rfcs/0001-type-libraries.md`) is amended to say the shipped `.tpm` grammar is the declarations subset, until the full grammar exists.
- The governing chart design, `2026-10-30-chart-parser-v2-design.md`, is cited by the umbrella but is not in pu's tree; M1a's PRs cite only what is.

## 8. Left to the builder

- The `.tpm` grammar's rules and its token mapping, and where the `.tpm` parser lives.
- The embedded table format, within G7.
- How the chart's lexer emits a branch and finds where the branches rejoin, and how the forest stages index a branching stream.
- The order of issues, provided the `.tpm` parser and its differential land before tables are generated from `CORE.tpm`, tables before the scope swap, and the forest stages accept a branching stream before the lexer emits one.
- How the ratchet reports the two scope figures while both exist.
