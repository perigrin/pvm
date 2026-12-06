# Round 1, codebase participant (K): "M1a: the chart reads its own declarations"

**Recommendation: modify.** Revision assessed: `f1c03773` (design revision 1).

The direction holds against the code. Two sentences say something false about perl and the lexer (K1, K2) and need rewording before acceptance. Nine residuals go to refinement; three of them (K3, K4, K6) are large enough that the decision may want a sentence each.

All commands ran in a scratch worktree at `f1c03773`, now removed. The scratch tests and logs are kept in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/k-notes/`. Perl is 5.42.0 (`/usr/local/bin/perl`). The machine was shared, so timings are single runs and rough.

## The five blind spots, tested

| Blind spot | Result |
|---|---|
| A second grammar runs on the engine without the perly.y-specific parts | **Holds.** A 34-rule declarations-shaped grammar accepted 55 of 55 `.tpm` files on `BuildTables`, `CompileTokens`, `lex.Map` over `lexer.TokenizeTyped`, `recognize.New` and `forest.Build`. See K9 for the two parts it must step round. |
| The pause at each `use` can be opt-in and leave RD's tokens identical | **Holds for RD; the pause needs new API.** See K5. Its extent is too narrow for the bar: see K6. |
| RD's loader does more than §5.4 lists | **Confirmed.** See K8. RD's scope is worth 5,557 of the 8,524 sites. |
| `CORE.tpm` can gain the facts without moving RD's verdicts | **Fails as an edit to the file alone.** Each of four trial edits made RD panic at start. See K4. |
| G7's 100 ms is achievable | **Plausible, but not by embedding the tables alone.** `recognize.New` costs a further 1.8 s cold. See K3. |

## Axis 1: codebase

Claims checked and found true at `f1c03773`:

- **The 8,524 figure.** A scratch run of `gradeOracle` gave chart exact 8,524, wrong 0; RD exact 8,345, wrong 4. `testdata/ratchet/baseline.txt` holds `oracle-exact-chart 8524`.
- **The scope source.** `cmd/ratchet/oracle.go:defaultSubjects` builds `forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)}`.
- **The `.tpm` counts.** 55 files; lines starting `sub` 2,920, `multi sub` 381, `package` 55, `our` 27; no other statement head.
- **The engine entry points.** `recognize.New`, `forest.Build`, `grammar.BuildLR0` exist and take tables as data. `forest/facts.go` names perly.y terminals (`PMFUNC`, `NOAMP`, `FUNC0SUB`, …).
- **RD's reader.** `readDeclaration` is in `internal/parse/declarations.go`; `moduleFacts` in `exports.go`; `XSSubs` in `xs.go`; `p.signatures`, `p.operators`, `p.relations`, `p.variables` exist.
- **The `CORE.tpm` gaps.** `&`, `|`, `^`, `<<`, `>>`, `..`, `...` are bare `:infix`. `~~` is `:infix(EQUALITY)`; `<=>` is `:infix(ORDERING) :equiv(==)`; `==` states `:assoc(chain_na)`. Stubs for `do`, `goto`, `dump`, `catch`, `method` exist. `any` and `all` have only a block candidate. No file test is declared today.
- **`grammar.Generate` costs about 5 s.** Measured 4.87 s, of which `CompileTokens` is 4.84 s; `BuildTables` is 18 ms and `Refuse` 15 ms.
- **The chart packages importing `internal/parse`** are `grammar`, `lex` and `forest`, as §5.4 says. `recognize` and `prectab` do not.
- **`tables-drift`** is a ratchet key; `make chart-tables` runs `grammar/cmd/gen`. `docs/rfcs/0001-type-libraries.md` exists; `2026-10-30-chart-parser-v2-design.md` is not in the tree.

Claims found false: K1 and K2 below.

## Axis 2: architecture

Nothing in the code contradicts the umbrella or a ruling. Two tensions are worth a sentence:

- **RFC 0001's vocabulary.** The ruling's examples for `CORE.tpm` ("classes on the bare `:infix` lines") go beyond the RFC, which takes operator classes from XS::Parse::Infix. `internal/parse/operators.go:classAnchors` says of those levels "no class names them". §7 lists one RFC amendment; this is a second (K4).
- **Order against the strict bar.** §1 says imports reach the lexer "as perl's compile order would give them". RD's scope, which sets the bar, is file-wide (`forest.Scope`'s own `shortcut:` comment) and includes run-time `require` (K6).

## Axis 3: direction

It is the right first step, and the exit can be checked: the scratch run that produced the three figures below took 23 s.

| Subject | in-tree | T1 | perl.git | Total exact |
|---|---|---|---|---|
| chart, RD's scope | 815 | 2,153 | 5,556 | 8,524 |
| chart, empty scope | 815 | 1,259 | 893 | 2,967 |
| RD | 809 | 2,139 | 5,397 | 8,345 |

With an empty scope `oracle-wrong` stays 0 and the lost sites become no-answer. So the loader is what M1a's bar is about, and it starts 5,557 sites short.

## Findings

### K1. BLOCKING: the `foo / 25` example is false (§4.2)

- **Where:** §4.2, "`foo / 25;` is division after an unprototyped `foo` and a pattern after `foo ($)`".
- **Evidence, perl 5.42.0** (`perl -MO=Deparse,-p -e '<decl> foo / 25; print 1 / 2;'`):

  | Declaration | perl reads `/` as |
  |---|---|
  | none | division (`'foo' / 25`) |
  | `sub foo;` | pattern (syntax error at the `2`) |
  | `sub foo($);` | pattern |
  | `sub foo();` | division (`&foo() / 25`) |

- **Evidence, `internal/lexer`:** `Tokenize` reads a pattern after `foo` when it is undeclared, declared plain, or `($)`. Only the empty prototype gives division (`sub foo()` or `use constant`). Being declared moves only the `*^R` and `*{` glob rule (`wordTakesTerm`, `scan.go`).
- **Grounds:** a false claim about perl, with no version named, which §7 requires. It also misstates what the lexer needs: the state holds `subs map[string]bool` (qualified name to "empty prototype") and `constSubs`, not prototypes.
- **Remedy:** replace the example with the table's fact: declared with a non-empty or no prototype reads a pattern; undeclared or `()` reads division, on perl 5.42.0. Say the lexer needs each import's name and whether its prototype is empty.

### K2. BLOCKING: library infix words do not go through the bareword-operator list (§5.4)

- **Where:** §5.4, "they reach the lexer through its bareword-operator list" (marked my call).
- **Evidence:** `lexer.barewordOps` (`BarewordOperators`, `StartStateBarewords`) is the operators whose *left operand* is read as a word, `=>`. Its one reader is `barewordOpFollows` (`quote.go`). Scratch test with `TokenizeBarewords(src, {"=>", "plus"})`:
  - `$x = s plus 2;` changes from an unterminated substitution to `Word(s) Word(plus) Number(2)`. perl reads `s plus 2` as a substitution with delimiter `p`.
  - `1 plus /2/` and `1 plus -1` do not change: the lexer already reads a term after any non-keyword word.
- **Grounds:** a false claim about what the list does. Using it as written would move tokens away from perl.
- **Remedy:** drop the named mechanism. Say a library infix word needs no lexer input today, or leave the mechanism to the builder with the anti-goal as the test.

### K3. RESIDUAL: G7 needs more than the tables embedded (§2, §4.3, §6)

- **Evidence** (scratch `TestG7`, `TestMods`, and a built `psc`):

  | Cost | Measured |
  |---|---|
  | `grammar.Generate` | 4.87 s |
  | `recognize.New`, first call on a tables value | 1.79 s |
  | Rest of the first parse of `1;`, cold | 0.3 ms |
  | Reading the eight committed table files (4.9 MB) | 9 ms |
  | Parsing their 85,514 integers as text | 44 ms |
  | `chart/grammar` package init (`GODEBUG=inittrace=1`) | 4.3 ms |
  | `psc --help`, whole process | 18 ms min |
  | `psc check` on `1;`, RD, whole process | 34 ms min |
  | Chalk median module (`IR/Node/SubDefined.pm`): chart parse of its 8-file, 114 KB import closure, warm tables, empty scope | 26 ms |
  | Same closure at the 25th and 75th percentile | 20 ms, 17 ms |
  | RD on the same module with its loader, fresh session, in-process | 24 ms |
  | Reading `CORE.tpm` on the toy `.tpm` grammar | 9 ms |

- **Grounds:** the anti-goal names only `grammar.Generate`. The precedence judgement `recognize.New` derives (`deriveJudgement`, `prectab.ParsePrecedence`) is a second start-up cost of 1.8 s and must be precomputed too. The committed text format alone would spend about half the budget. With both precomputed, imports and first parse fit in roughly 30 ms of the 80 ms left after process start, so the bound looks reachable.
- **Not reproduced:** "about 18 ms for RD's whole start". Here 18 ms is `psc --help`; a one-shot `psc check` is 34 to 40 ms.
- **Remedy:** widen the anti-goal to "no table or judgement derived at start-up", and have the first issue re-measure RD's figure on the benchmark machine.

### K4. RESIDUAL: every `CORE.tpm` edit the generator needs panics RD unless RD's reader changes with it (§5.3)

- **Evidence:** four trial edits, each followed by `go test ./internal/parse`. Each panicked in `readCore` or `derivePowers`, which every RD parse runs:

  | Edit | RD's response |
  |---|---|
  | `:assoc(nonassoc)` on `<=>` and `~~` (the ruling's example) | `== states :assoc(chain_na) and <=> :assoc(nonassoc), in one level` |
  | A class on `<<` (`:infix(SHIFT)`) | `sub +: :tighter(<<) names no declared operator` (the unknown class drops `<<`) |
  | A new attribute (`:chain(no)`) | `unknown attribute :chain(no)` |
  | `sub -e :prefix (Str $file) Boolean;` | `not a declaration` |

- **Grounds:** §5.3 says each edit "leaves RD's verdicts unchanged". An edit to the file alone leaves RD unable to start. Each needs a matching change in `internal/parse/operators.go` (`assocs`, `classAnchors`, `precedenceOrder`'s one-assoc-per-level rule), in the attribute check, and for file tests in the shared typed lexer (`scanOperatorName`). §5.4 says RD "keeps its own `.tpm` reader", which reads as untouched.
- **Remedy:** state that RD's reader learns each new fact in the same commit, and add the class and associativity vocabulary to §7's RFC 0001 amendment. Note that perly.y puts `NCEQOP` on the same `%left` line as `CHEQOP`, so non-chaining is a terminal class, not an associativity.

### K5. RESIDUAL: the pause is feasible and opt-in, but `Checkpoint` and `Resume` cannot express it (§4.2)

- **Evidence** (scratch tests in `internal/lexer`):
  - Stepping the lexer token by token gave the same tokens as `Tokenize` on all 2,574 files tried (chalk `lib`, perl.git `t` and `lib`, T1).
  - All 10,088 `use` statements ended at a `;` step boundary with no lookahead past it (`peekEnd <= pos`).
  - Writing `subs[qualify("foo")]` at that boundary moved the following tokens exactly as `sub foo;` or `sub foo();` does.
  - Only 8,157 of those boundaries were in a `safe()` state. In perl.git `t` it is 1,083 of 2,170: the rest are inside a block.
- **Grounds:** `State` already carries declared names and `Equal` compares them, so an input RD never calls leaves RD's tokens and convergence as they are. But `Checkpoints` records only at safe points 512 bytes apart, `State` has no setter, and nothing stops at a `use`. A stepping entry point and a way to add names are new API.
- **Remedy:** none to the decision; §8 already leaves the recording to the builder. Refinement should size it as new lexer API, with RD's token identity as its test.

### K6. RESIDUAL: "each `use`" does not cover the imports that earn most of the bar (§4.2 against §5.4 and §6)

- **Evidence:** with an empty scope perl.git falls from 5,556 exact to 893. 518 files under perl.git `t` bring `test.pl` in by `require`, about 421 inside a `BEGIN` block and about 57 at run time (regex count). RD reads these through `resolveRequiredFile` and `noteBeginEffects` (`use.go`), which also read `BEGIN { require M; M->import }` and `*name = \&other`.
- **Grounds:** option A pauses at `use` statements. §5.4 has the loader reach `require`d files, and §6 forbids an import that reaches resolve but not the lexer. So the pause must also fall at a `require FILE` and at a `BEGIN` block's end, or the anti-goal fails on the largest group of sites. For a run-time `require`, perl's compile order gives the lexer nothing while RD's scope is file-wide.
- **Remedy:** word option A as "each statement that imports at compile time". Decide, or send to perigrin, what a run-time `require` gives the lexer.

### K7. RESIDUAL: the fact list in §5.1 and the differential in §5.2 leave out what imports are resolved from

- **Evidence:** `readDeclarationWith` also yields exports, defaults and tags (`readExportMarks`: 1,509 `:export` and 1,176 `:export_ok` marks in the shipped files), prototypes (150 `:prototype`), declared syntax (`:sublike`, `:keyword`, `:statement`, one each), shapes from `:listop` (522) and `:unary` (9), `declared`, errors and warnings. `importsFrom` reads exports, defaults, tags, protos and `declared`.
- **Also:** `grammar.LibraryTerminal` places a library operator by RD's binding powers (`parse.InfixInfo`, `op.Info.BP`). The chart needs its own level order from the relations, the equivalent of `precedenceOrder`, not only a fact reader.
- **Remedy:** make §5.2's differential cover every field of `moduleFacts` a declaration file fills.

### K8. RESIDUAL: what RD's loader does that §5.4 does not list

§5.4 lists prototypes, `use constant`, `@EXPORT`, `@EXPORT_OK`, packages, `:DEFAULT`, `%EXPORT_TAGS`, `XSSubs`, `use if` and `require`d files. RD also does the following (`use.go:resolveImports`, `exports.go`, `module.go`):

- **Unknown, not guessed.** `opaque`, `dynamic` and `loadsXS` modules yield `PrototypeKnown: false`; 811 of the 60,126 non-local imports in the corpora are so marked. `forest/resolve.go` reads that as unknown. A loader that guessed "no prototype" there risks `oracle-wrong` above 0.
- **`use builtin`** and the version bundles (`importBuiltins`, `importBuiltinBundle`).
- **`BEGIN` effects:** `require M; M->import`, glob aliases, and literal glob assignments in a module (`globs`).
- **Inherited and custom `import`:** `noteBase`, a module's own `import`, Test::Builder::Module import lists (`builderImportList`), a `.tpm`'s `import` signature (`alteringKey`).
- **Search order:** the embedded `.tpm` first, then the directories, with a second `Foo-Bar/Bar.pm` layout and a 16 MB cap.
- **Cycles:** RD answers a cycle as not found (`resolver.seen`). The design's "as perl's compile order answers it" differs from the reference the bar is set by.
- **`use if`:** RD resolves it only under `useIfPasses`, which is false on every path the ratchet and `psc` use. Reaching it is more than RD's scope has.

Scale: RD loaded 69 distinct modules across the three corpora, 37 from a `.tpm` and 32 from source. Of the 28 source modules found on disk, the chart accepted all 28 under RD's scope and refused 5 under an empty scope (`Unicode::UCD`, `Tie::Array`, `Tie::Scalar`, `sigtrap`, `Benchmark`), as it did chalk's `experimental.pm`. So a module's own imports must be resolved before it is parsed, or §3's stop condition fires on modules the chart can read.

### K9. RESIDUAL: two engine parts the `.tpm` grammar must step round (§5.1)

- `grammar.Generate` refuses a grammar whose rules lack `perly.y:<line>` citations (`refuseCitations`). The toy went through `BuildTables`, `ResolveClasses`, `CompileTokens` and `FillTerminalSets` directly; its tables built in 0.4 ms, so the `.tpm` tables need no embedding.
- `lex.Map` drops a word after `our` that names an existing stash (`typedClass`). No shipped `our` line trips it today, but `our IO::Handle $x` after `package IO::Handle;` would lose its type. §5.1's "its own token mapping" covers this; refinement should name it.
- The zero-width `;` (`PERLY_SEMICOLON`) is looked up by name and switches off when absent, so it does not get in the way.

### K10. RESIDUAL: the ratchet builds scope in two places that already differ (§5.5)

`oracle.go:defaultSubjects` passes imports and library operators. `verdicts.go:chartInputs` sets `Imports` only. The swap in §5.5 should bring both to one builder.

### K11. RESIDUAL: chalk's typical import set depends on whether a perl is resolved (§2)

`psc check` searches `PERL5LIB` and the project's perl (`incRoots`, `check_command.go`). Chalk names no perl. With the perl library on the path the median module's closure is 8 source files and 114 KB; without it, 2 files and 28 KB, and `utf8` and `experimental` go unresolved. The G7 benchmark should fix which.

## Not checked

- Whether `recognize.New`'s judgement can be serialised, and what a binary table load costs; only the text-parse bound was measured.
- A real fact reader on the `.tpm` grammar; the toy recognises and builds a forest but extracts nothing.
- The chart's own-scope `oracle-exact`; no chart loader exists to measure.
- Whether order-correct imports score above or below RD's file-wide scope.
- `make test` and the full ratchet; only targeted tests ran.
- The `BEGIN` and run-time `require` counts are regex estimates.
