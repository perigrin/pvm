# The chart replaces recursive descent

**Status:** accepted, 2026-12-06, at revision 4 (`0664278b`), the fixed point of crochet:assess round 4 (`docs/assessments/chart-replaces-rd.md`). Revision 5 applies perigrin's rulings at refinement on three residuals the assessment marked to settle before refinement: G3's budget, a start-up row (G7), and M5 and M6 in swapped order. Nothing else changed.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under "2026-12-06: the chart replaces recursive descent". Each is quoted where it applies.

**Follows:** `2026-10-30-chart-parser-v2-design.md` (the governing chart design), `2026-11-25-chart-precedence-v2-design.md` and the closed milestones `chart-prune-at-recognition` and `chart-string-token-class`. The chart README, `internal/chart/README.md`, lists what this decision builds under **Not built**: "interleaved lexing beyond the `;` toke.c inserts where a scope ends, incremental reparse and convergence, and error recovery".

**Amended by:** `2026-12-08-chart-m1a-tpm-grammar-amendment.md` (accepted 2026-12-08; §5's "What parses `.tpm`": the `.tpm` grammar extends perly's).

## 1. Intent

`psc` parses Perl with the hand-written recursive-descent parser in `internal/parse` (RD). The chart parser in `internal/chart` parses the same Perl from perly.y's own grammar, and is now more accurate than RD when RD supplies its imports (§2), but nothing outside its own ratchet consumes its output.

This decision moves `psc` onto the chart and then retires RD. perigrin: "Don't kill it yet. Let's fix the partial parse issues first", then "Yep, let's do all the work you cited to shift to Chart from RD".

The reason is accuracy and maintainability, bought with speed where it has to be. perigrin: "I'm willing to trade speed for accuracy and maintainability". The chart's grammar and lexer rules are ported from perly.y and toke.c by hand, each rule citing its source, and the port is checked against perl's own sources (`ledger-gaps`, the bison referee, the `-DT` token alignment). A new perl release is followed by re-porting what changed, with those checks naming it, then regenerating the tables. RD has no such check: its correctness is kept case by case.

## 2. Evidence at the start

Measured 2026-12-06 on pu `3ca8bc47`, single quiet runs unless stated. Re-measure rather than quote these at a gate.

| Area | Chart | RD |
|---|---|---|
| Sites matching perl exactly (ratchet `oracle-exact-*`) | 8,524 | 8,345 |
| Sites wrong (`oracle-wrong`, chart; RD WRONG) | 0 | 4 |
| `perigrin/chalk` at `b425f55`: 236 files, `lib/` and `script/` | all accepted | false syntax error on `lib/Chalk/Bootstrap/Perl/Target/Perl.pm`, which perl 5.42 accepts |
| Chalk, files parsed one at a time | 629 ms | 347 ms (chart 1.81×) |
| Chalk's largest modules, 2–4k lines | 17–42 ms | 8–27 ms (1.57× to 2.29×) |
| `edit5k.pl`, a full parse | ~42 ms | ~22 ms |
| `edit5k.pl`, a typing sequence (`BenchmarkRepairTyping`) | no incremental path; refuses at the first error | Repair p50 9.3 ms, p99 21.6 ms; 42% of edits fall back to a full parse |
| Ratchet `speed-ratio-aggregate-longlived` | 2.75 | — |

The chart timings used an empty `forest.Scope`. The accuracy rows did not: the ratchet parses each file with RD first and hands the chart RD's imports and library operators (`forest.Scope{Imports: parse.Imports(rd), …}`, `cmd/ratchet/oracle.go`). The chart reads a file's `use` statements for features and package names (`lex.Map`, `Stream.Features`) but does not resolve one to the subs it imports or load a module, so the 8,524 is the chart with RD's scope, not the chart alone.

## 3. The goal

perigrin: "I want a single goal for all the milestones though". Every milestone in §5 is judged by which rows it moves, and must leave the rest no worse.

**`psc` runs on the chart parser alone, and nothing that matters gets worse.** The goal is met when every row holds at the end of M6, each as judged at the point its row names. RD-relative figures are fixed at the milestone that retires the comparison, since nothing remains to compare with after M6.

| Row | Exit criterion |
|---|---|
| **G1 Accuracy** | At the start of M6, chart `oracle-exact` ≥ RD's last recorded figure, and it does not fall afterwards; the chart's scope derived without RD; `oracle-wrong` is 0 throughout; every file of `perigrin/chalk`'s `lib/` and `script/` is accepted. |
| **G2 Broken buffers** | Every edit in the typing sequence yields a tree, with the damage marked. |
| **G3 Keystroke latency** | The per-edit parse on `edit5k.pl`, broken buffers included, with real scope: p50 ≤ 50 ms, p99 ≤ 100 ms (my call, kept by perigrin at refinement: "Keep 50/100 ms (Recommended)"; it supersedes the governing spec §6.10.1's 10 ms p99). `lower` and `infer` are timed and reported, not gated (my call). |
| **G4 Batch speed** | No target. The ratchet reports it, and the alarm is at 5× RD's time, as recorded when M6 retires `speed-ratio-*`. |
| **G5 Behaviour** | `make test` and the conformance corpus pass on the chart, the `psc` latency benchmarks run on it (G3 gates the parse; the rest report), and analysis results are unchanged except where perl's oracle settles a difference in the chart's favour, the golden changing in the same commit with the reason (my call). `psc check`'s diagnostics, keyed by RD's refusal codes today, get chart refusal codes in M1. The conformance corpus keeps RD's recorded skips through M1 and has them re-judged against perl in M6. |
| **G7 Start-up** | A one-shot `psc check` reaches its first parse result within a bound set in M1's decision. Today the chart's tables take 5.04 s to generate at process start and the first parse 1.81 s, against 18 ms for RD (assessment, fresh4). perigrin at refinement: "Add a start-up row (Recommended)". |
| **G6 Retirement** | No production code imports RD's parser. Module loading and imports run on the chart, and `.tpm` files are read by the `.tpm` parser (§5). |

perigrin on G3 and G4: "as good as what we have now" was "a little too strict". G3 is a usability budget, not parity with RD: ~100 ms is roughly where typing starts to lag. G4 catches an accidental blow-up, not a deliberate trade; 5× is my call: the earlier ceiling was 3× (governing design §10), lifted by perigrin's ruling of 2026-11-15 that no speed ceiling stops the chart (README, "Status: waypoint 2").

## 4. Approaches

### 4.1 How `lower` gets a tree (decided: B)

| Approach | What it is | Why or why not |
|---|---|---|
| A. The chart emits RD's tree | Map perly.y's rules onto `parse.Node`'s 28 kinds | Keeps `lower`, `infer` and `psc` untouched and gives a tree differential, but keeps RD's coarse shape |
| **B. `lower` reads the chart's tree** | Rewrite `lower`'s case arms against perly.y's rules | **Chosen.** perigrin: "B Lowe reads the chart's tree … I think the chart is a more accurate representation of the parse than RD's tree" |
| C. A new shared tree | Both parsers produce a new tree | Most freedom, most work, no near-term gain |

B gives up A's tree-level differential. The differential moves one level down: `lower.File` and the analysis built from RD and from the chart are compared on the corpora (G5) while both parsers exist.

### 4.2 Choosing perl's reading (decided: option 1)

Three rules. perigrin, on them: "That sounds right".

- **Declarations decide what names mean**: the source, `.tpm` forward declarations included.
- **The grammar and the lexer rules decide how syntax reads.**
- **Anything still undecided is marked.**

The forest keeps every reading the grammar allows, as long as perl's is among them (earlier rulings: extras are a cost, not a stop). Across the corpora that is 232,577 readings, and 100 statements still exceed 2^10. `lower` needs one reading.

| Option | What it is | Trade-off |
|---|---|---|
| **1. The chart chooses, with a marked default** | Resolve picks perl's reading wherever the facts decide it; where they cannot, it takes the reading toke.c gives without the fact and marks the site "assumed" | **Chosen.** One tree for `lower`, honest about uncertainty |
| 2. `lower` reads the forest | `lower` and `infer` carry alternatives through | Most faithful; a much larger change to inference |
| 3. First reading wins | A fixed order | Cheapest; gives up the accuracy the switch is for |

**Where a reading is fixed.** perl never sees an ambiguity: perly.y with its precedence declarations has no conflicts (bison 3.8.2 reports none). The chart fixes a reading in three places, and each needs the declarations that decide it:

- **The chart lexer, before the chart.** The lattice is linear (README, "Linear lattices only"): the lexer decides segmentation up front: divide or pattern, `<` or `<>`, block or hash. It already reads a file's own `sub NAME` prototypes to do so. A sub declared by a `.tpm`, an import or a `BEGIN`-time glob assignment does not reach it today (README, "Scope-decided words"). Declarations must reach the lexer as well as resolve.
- **The chart, with precedence judged during recognition.** It leaves a few readings beyond token width: a rule refused in a state that still shifts stays (README, "What it leaves": `listexpr ::= term`, rule 168 in state 50, in 3 files).
- **Resolve, after the chart.** Most remaining readings come from a token the lexer left wider than toke.c would. The lexer admits 1.18 terminals per token where toke.c picks exactly one, and on the aligned tokens it compares (`tdt-mismatch` 0, excluding the tokens that `tdt/lexer-rooted.txt` (122 entries) and `tdt/overrides.txt` (48 entries) skip) never misses perl's class. Most of that width is killed by the grammar; what survives is where two classes both derive.

**Where the width comes from.** Measured over T1 and chalk's `lib/`, on the narrowed lattice with an empty scope (636,371 tokens; 13.6% admit more than one terminal):

| What decides it in toke.c | Share of the width | Examples |
|---|---|---|
| The parser's position (`PL_expect`) | 60% | `=` as `ASSIGNOP` or a signature default's `PERLY_EQUAL_SIGN`; `$` and quotes inside an attribute list; `:`; unary or binary `-` and `+`; `->new` against bare `new` |
| Declared or imported subs | 35% | `done_testing`, `plan`: `BAREWORD`, `FUNC0SUB`, `UNIOPSUB` |
| Features in force | 4.5% | `sub` with or without signatures; `class`, `method`, `field` |

The grouping is by terminal-set name and is approximate. Builtins contribute nothing beyond `ATTRLIST`, which is positional.

**Two kinds of fact, one source each.** perigrin: "The point of the tpm declarations is to give us as much compile time information as we can up front". Parsing reads declared facts and syntax rules only; inference never feeds a parse.

| Kind of fact | Example question | Its single source |
|---|---|---|
| What a name means | Is `plan` a sub, with what prototype? How tightly does `isa` bind? | **Declarations**: the source text's own (prototypes, `use constant`, `@EXPORT`, packages, feature pragmas; for the file being parsed, only what is declared before each point, as toke.c sees it), and every `.tpm` that exists. perigrin: "Once a .tpm holds something it becomes a declared entry … if someone writes a .tpm or if we are parsing a .tpm file we should be able to have all of its facts as declared (including types!)" |
| How Perl's syntax reads | Does `{` start a block or a hash? Is `-` unary or binary here? | **The grammar and the lexer rules**: the grammar, ported from perly.y, and the chart lexer's rules, ported from toke.c, each citing its function, applied using what the parser expected at that position, read from the chart's own state |

Precedence is a fact about names, in `CORE.tpm` (§6). toke.c's look-ahead heuristics are syntax, in the lexer rules.

**A `.tpm` is part of the source: forward declarations.** perigrin: ".tpm's are considered part of the source … they're effectively forward declarations of things that may have implementations define later or via XS or FFI". A `.tpm`'s facts apply from where they are declared, as `sub foo ($);` does: from the `use` that brings a module's `.tpm` in, or from the start for a `.tpm` describing the file itself. Where a declaration and a later Perl definition disagree, the declaration governs the parse up to the definition and the disagreement is a diagnostic, as perl warns "Prototype mismatch" (my call).

**Inference comes after the parse and fills the tree.** perigrin: "inference happens after the naive parse", and "It runs after any parse and fills in the missing data, and it doesn't write a .tpm but it fills in the CST with the missing data … which we could use to generate a .tpm if we wanted". An imported module with no `.tpm` is parsed for its declarations, in `use` order as perl compiles it (a `use` cycle answered as perl's compile order answers it), and its inferred data lives in its tree. RD already extracts some module declarations (`moduleFacts`, `internal/parse/exports.go`, `@EXPORT`/`@EXPORT_OK`); how much of a module's declarations the loader must read is measured in M1. Nothing is cached by default; a cache is a performance question, raised only if module loading is too slow.

**A `.tpm` generated from an annotated tree derives the prototypes perl gives.** RFC 0001 derives a prototype from a typed line (`sub foo (Str $x)` derives `($)`), so a generated line for a sub perl treats as unprototyped must use a form that derives none, or the generated `.tpm` would change the next parse. The check is a fixed point: parsing a file against a `.tpm` generated from its own tree gives the same tree, over every corpus file.

**The marked default** covers what no declaration can decide: XS subs with no `.tpm`, whose prototypes are set in C (a hand-written `.tpm`, measured against perl as `CORE.tpm` is, declares them); compile-time code that rewrites the symbol table, whose defining example is Kegler's (`BEGIN { *whatever = rand() > 0.5 ? sub () {} : sub ($) {} }`, then `whatever / 25 ; # / ; die …`: division or a regex depending on a branch taken at compile time, undecidable in general; others are `eval "sub foo (\$) {}"` in `BEGIN`, `Scalar::Util::set_prototype` at compile time, and a computed `import`); source filters and keyword plugins. The mark doubles as a diagnostic naming the sub to forward-declare in a `.tpm`, which decides the site by declaration; for Kegler's case that is the sub the `BEGIN` block installs. Where the undecided site is resolved after the chart, the forest keeps every reading there. Where the lexer fixed it, as in Kegler's case, the forest holds one segmentation only, so perl's parse may be absent from it; that is a stated limit on "perl's parse is among the readings", and the mark is what keeps it from being silent. Kegler's case is a test: it yields exactly one marked site, never a silent choice.

**Grading** (my call). An assumed site is graded in its own bucket, reported with how many disagree with perl, and expected to be near empty; `oracle-wrong` is 0 over every site the chart derives.

### 4.3 Interleaved lexing (not chosen now)

Asking the parser what it expects while lexing, as toke.c does, would remove the 60% positional width at its source. It reopens the recognizer, which has just stabilised, and governing-design rule 2 keeps dynamic context out of Earley items. It is recorded as a possible later step, worth re-examining if error recovery (M3) turns out to need lexer state.

## 5. The route

Each milestone is its own crochet decision and chain. RD keeps running until M6.

**What parses `.tpm`.** Today RD's own parser reads `.tpm` in typed mode (`readDeclaration`, `internal/parse/declarations.go`), and a module with no `.tpm` by a full RD parse (`resolver.read`, `internal/parse/module.go`). `.tpm` is typed Perl (`multi sub`, typed parameters and returns, `sub + :infix(ADD) …`), which perly.y does not derive. perigrin: "Make a new parser based on the existing chart parser to parse the tpm files". It is a second grammar run on the chart's engine, not an extension of perly.y's: perl arbitrates the Perl grammar, and RFC 0001 and pvm arbitrate the `.tpm` dialect. It must not depend on the tables it generates from `CORE.tpm` (§6), since it reads `CORE.tpm` first. It is built in M1, because M2's declarations come from it.

| Milestone | Moves | What it delivers |
|---|---|---|
| **M1 Bridge** | G5 (batch), G6 (part) | `lower` reads the chart's tree (§4.1); `psc`'s batch path can parse with either parser behind a switch; the `.tpm` parser (below) replaces RD's typed mode; the chart resolves a file's own `use` statements to imports, and loads a module with no `.tpm` by parsing it with the chart, so its scope no longer comes from RD; builtin and operator classes are generated from `CORE.tpm` (§6). Starts with files that have one reading. |
| **M2 One reading** | G1 | Option 1 (§4.2). Its first issue measures which kinds of ambiguity make up `readings-total` and how many need a marked default, and sizes the rest. Early cheap steps: narrow by features (`Stream.Features`) and by `.tpm` imports before recognition, as library operators already are. |
| **M3 Error recovery** | G2 | A broken buffer yields a tree with the damage marked, as RD's `Error` and `Missing` nodes mark it today. |
| **M4 Incremental reparse** *(optional)* | G3 | Reuse the chart before an edit and stop where the new parse rejoins the old. Built only if G3 fails without it: a full chart parse of `edit5k.pl` (~42 ms) already meets the p50. |
| **M5 Editor path** | G3, G5 | `psc`'s editor path moves to the chart, including the incremental analysis path (`analyzeEdit`, the tree diff, re-lowering by damaged sub) on the chart's tree, while RD can still be diffed against. |
| **M6 New reference, retire RD** | G5, G6 | The ratchet keys and differentials that compare against RD (`speed-ratio-*`, `chart-beats-rd`, the RD differentials) compare against perl or retire; then RD's parser is deleted once nothing imports it. perigrin at refinement, on the order: "M6 before M5 (Recommended)", that is, move the editor path before retiring the RD comparisons. |

## 6. Builtins, operators and keywords from `CORE.tpm`

perigrin: "The generated tables should be generated from CORE.tpm anyway". Today the chart's builtin classes are hand-written in `grammar/perly.go`, cross-checked against `CORE.tpm` by `TestCoreShapeDifferences` with 36 reviewed differences in `grammar/testdata/core-shape-differences.txt`. Generating from `CORE.tpm` resolves all 36 as follows:

| Difference | Count | Resolution |
|---|---|---|
| `do`, `goto`, `dump`, `catch`, `method` | 5 | **Grammar keywords.** perigrin: "Do, goto,dump,catch,method shouldn't be in CORE.tpm they should be in the grammar I think along with the other keywords". The generator classes a word from `CORE.tpm` only where the grammar does not claim it. `CORE.tpm` keeps its entries for them. perigrin: "Have CORE.tpm keep the stubs". |
| File tests `-e`, `-f`, … | 27 | **`:prefix` operators in `CORE.tpm`**, at named-unary precedence. perigrin: "We moved infix operators out of the grammar into the builtins I think … + should have an entry in CORE.tpm". toke.c lexes them as `FTST` → `UNIOP`. |
| `any`, `all` | 2 | **Derived.** A list builtin whose every candidate starts with a block is `BLKLSTOP`; one that also takes an expression is `LSTOP`. `CORE.tpm` already says this: `map` and `grep` are multis with a block and an expression candidate; `any` and `all` have only the block one. perl 5.42 agrees: `any $_, @l` is a syntax error. The rule matches perl's grammar, not toke.c's reasoning (toke.c names the keyword), so the generation test reports any future builtin that breaks it. |
| `isa` | 1 | **Operator class from `CORE.tpm`**, its `:infix(ISA)` declaration. toke.c: `NCRop(OP_ISA)` → `NCRELOP`. |
| `not` | 1 | **`CORE.tpm`'s `:prefix` declaration and its `:prototype($;)` form.** Confirm during M1 that the `(` form follows the general unary rule (`FUNC1` before `(`), not a special case. |

**Operator classes and precedence from `CORE.tpm`, with a sync test.** perigrin: "Ok I want CORE.tpm to be the source of truth, but let's make a test that checks CORE.tpm against perly.y/perl so we can see if it slips out of sync".

- **Source.** The generator reads `CORE.tpm`'s operator declarations (`sub + :infix(ADD) :tighter(<<) :assoc(left) …`) for both which spelling is which terminal and the precedence levels. The hand-written operator lists and `perlyPrecedence` in `grammar/perly.go` are deleted. Today `perlyPrecedence` is the source: a port of perly.y's declarations, cited by line, cross-checked by `LevelDifferences` against chapter 4 and, for presence only, `parse.LevelsAccountedFor()`.
- **Non-operator precedence tokens stay in the grammar** (my call, by the keyword rule above): `PREC_LOW`, `%prec` placeholders, parentheses and brackets, `->` and `?:`, which `CORE.tpm` does not declare.
- **The sync test** reports where `CORE.tpm` slips from perl, two ways:
  - against **perly.y**, read from the perl source pinned in the corpus (`/opt/corpora/perl5`): each operator's terminal and level as perly.y and toke.c give them, compared with what `CORE.tpm` derives, every difference listed;
  - against **perl's behaviour**, measured on a named version: for each pair of adjacent levels, the expressions perl groups or refuses, as `TestIsaPrecedenceMatchesPerl` does for `isa`.
  `TestCoreDerivedPrecedenceIsPerlops`, which holds `CORE.tpm` to perlop's table, is replaced: perlop was wrong about `isa`.

**Correction: `isa`'s precedence.** `CORE.tpm` declares `isa :infix(ISA) :tighter(<)`, from perlop, which lists `isa` on its own level above the relational operators. perl 5.42 disagrees, and perly.y and toke.c are unchanged for `isa` in 5.44.0. perly.y has `%left CHRELOP NCRELOP`, and perl refuses both `0 < $o isa F` and `$o isa F < 1` while accepting `$o isa F == 1`. `CORE.tpm` was corrected to perl's behaviour in perigrin/pvm#720: `isa :infix(ISA) :equiv(<)`, a non-chaining member of the relational level, measured on 5.42.0 and 5.44.0. RD's verdicts did not change; its non-chaining rule already refused every mixed form.

## 7. Goals, non-goals, anti-goals

**Goals:** §3's seven rows.

**Non-goals:**
- Interleaved lexing (§4.3).
- Rewriting `infer` beyond what reading the chart's tree requires.
- Speed beyond G3 and G4. perigrin: "I'm willing to trade speed for accuracy and maintainability".
- Changing the file-wide imports shortcut (`forest.Scope`, perigrin "File-wide for now") unless it costs `oracle-exact`.

**Anti-goals** (failures even if every row is green):
- A reading chosen silently. A guess is marked, never presented as fact.
- `oracle-wrong` above 0 at any point, on any milestone.
- RD deleted before G1 to G5 and G7 hold.
- A hand-kept builtin or operator table surviving next to `CORE.tpm`.

## 8. Constraints

- `CLAUDE.md`: `make test` passes 100% before every commit; `internal/chart/README.md` is test data; no workarounds.
- Earlier rulings bind: perl's parse is the arbiter and must be among the readings; extras are a cost; test and golden change together.
- Every claim about perl's behaviour names the perl version it was observed on.
- Each milestone goes through crochet: assess, refinement, chain-review, execute, review, postmortem.

## 9. Left to the builder

- The shape of the chart tree `lower` reads in M1: the forest's `Tree` (`Sym`, `Rule`, `From`, `To`, `Kids`) or a thin view over it.
- How `psc` switches parsers during M1 to M5.
- The marked default's representation in the tree and in `infer`.
- Error recovery's mechanism in M3. Earley keeps every set before the error, and can model inserting or deleting tokens; RD's `Error`/`Missing` nodes are the behaviour to match.
- The `.tpm` grammar's form and where the `.tpm` parser lives.
