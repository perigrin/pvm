# M1a amendment: the `.tpm` grammar extends perly's

**Status:** proposed, 2026-12-08.

**Amends:** `2026-12-06-chart-m1a-declarations-design.md` (accepted at `64420d21`, revision 4), §4.1's reason for keeping `CORE.tpm` in a separate grammar, §5.1 and §7's RFC 0001 line. Nothing else in it changes.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under "2026-12-06: M1a, declarations", in the entry after A3's fifth gate (on perigrin/pvm#729 until it merges). After five gates on A3's default expressions, perigrin: "the tpm reader can grab the existing perl grammar and extend it ... that would pick up the differences I think". Then, asked whether to switch A3 to that grammar, with perly's tables read from a committed copy and a fixed-point drift check, which amends §5.1 and replaces the subset ruling: "Switch: extend perly (Recommended)".

## 1. Why

§5.1 made the `.tpm` grammar a second grammar that "must not call `grammar.Generate` or read `perly.go`'s classes", so that `CORE.tpm` could be read before any table exists (§4.1). The constraint held, and it cost a second Perl expression reader. A signature default is a Perl expression. A3 has run five gates, and each one found default forms where the `.tpm` reader and RD disagreed: `= 1 2`, `= (1,)`, `= g->[0]`, then nine more classes (file tests, nested ternary, `&$c(1)`, `$v->$m`, `isa`, `sort {…}`, `print STDERR`, `sprintf "%d", 1`, `<FH>`). A third precedence table, `infixBP` in `internal/chart/tpm`, grew alongside perly's and RD's. The subset ruling would have ended the gates by refusing those forms, not by reading them.

The chart already reads every one of those forms in code. If the `.tpm` grammar is perly's grammar plus the declaration forms, a default is parsed exactly as the same expression is parsed in a `.pl` file. What still differs from RD is then the chart's ordinary disagreement with RD, which the oracle already measures, not a defect of a second reader.

## 2. What is decided

### 2.1 The `.tpm` grammar (replaces §5.1)

The `.tpm` grammar is the chart's Perl grammar extended with what declarations add: typed signature parameters, return types, `multi sub`, typed `our`, subs named by operator spelling (`sub + …`) and the RFC 0001 attributes (`:infix(ADD)`, `:tighter(<<)`, `:prototype($;)`, …). It is built from the same rules as perly's grammar, with rules added or widened, never a copy. It runs on the chart's engine, and the engine takes its grammar as data (`recognize.New`, `forest.Build`, `grammar.BuildLR0`). Its token mapping and fact reader remain its own, as §5.1 said; K9's reasons for a separate token mapping still bind (`lex.Map` drops the word after `our` that names a stash).

**What a `.tpm` file may say is unchanged:** the fact reader accepts the four statement forms §4.1 names (`sub`, `multi sub`, `package`, `our`), and refuses a file holding any other statement, as it does today (my call). The grammar's extent widens; the extent of a `.tpm` file does not. §4.1's "declarations only" still decides what files say, and a full Perl-plus-types reading of other statements is still a later decision.

### 2.2 Where perly's classes and precedence come from: the bootstrap

The extended grammar needs perly's builtin and operator classes and its precedence, and A7 to A9 generate those *from* `CORE.tpm`. That is the cycle §4.1 avoided. It is broken by reading each table from its committed form, one build behind, never from the generator:

| Until | The `.tpm` reader takes perly's classes and precedence from |
|---|---|
| A8 (the swap) | `grammar/perly.go`'s hand-kept lists, which are the committed truth until then |
| A9 (embedding) | the committed tables `make chart-tables` writes |
| after A9 | the embedded copy |

At no point does reading a `.tpm` file call the generator that derives classes and precedence from `CORE.tpm`.

**Fixed point.** `make chart-tables` reads `CORE.tpm` with the committed tables, generates, and writes. The drift check in `make test` (A9's) also requires that reading `CORE.tpm` with the tables just written yields the same facts, and therefore the same tables. A `CORE.tpm` edit whose effect on its own reading has not settled fails loudly, never by guessing a level. This is how perl's `regen` and a self-hosted parser generator bootstrap: the source is `CORE.tpm`, and the committed tables are its last derivation, held to it by a check.

**Recovery.** If the committed tables are lost or corrupt, they come back from git history. A9's corrupt-data criterion already fails loudly rather than falling back to the generator.

### 2.3 Cost (my call)

Until A9 embeds them, the extended grammar's tables are built at run time, at roughly the cost of perly's (`BuildTables`; `Generate` takes 4.87 s and `recognize.New` 1.79 s on the M1a base). That cost is paid once per test process. The loader reads `.tpm` files on `psc`'s path, so A9 embeds the `.tpm` grammar's tables and derivation beside perly's, under the same drift check and within the same 40 ms load criterion.

### 2.4 §7's RFC 0001 line (replaces it)

RFC 0001 is amended to say that a shipped `.tpm` file holds declarations only, read by the chart's Perl grammar extended with types, until the full grammar exists.

## 3. What this changes in the chain

- **A2** (done) built a declarations-only grammar. A3's redo replaces that grammar; A2's criteria are re-run, and any that pinned the separate grammar are edited in A3's pull request, each with its reason.
- **A3** is redone on the extended grammar. Two things go: the hand-written default reader, with `infixBP`, and `TestTPMReadsNoPerlyClasses`. In their place: a test that the `.tpm` grammar's rules include perly's, and a test that reading `CORE.tpm` never calls the class-and-precedence generator. The generated default-shape differential against `readDeclaration` stays. Differences that remain are listed under the existing rulings ("List: chart matches perl (Recommended)" where the chart matches perl 5.42.0). The subset ruling's class-refusal is withdrawn.
- **The RFC 0001 issue** writes §2.4's wording. Its criterion `grep -q "declarations subset"` changes to match.
- **A7** is unchanged. Before the swap, its generator reads `CORE.tpm` through a reader whose classes are `perly.go`'s, which is the committed truth.
- **A8** gains a step: when the hand-kept lists go, the `.tpm` reader switches to the committed tables. It also gains a criterion: reading `CORE.tpm` with tables generated from it yields the same facts (`TestCOREReadIsFixedPoint`).
- **A9's** embedded data and drift check also cover the `.tpm` grammar's tables and derivation, and its fixed point.

## 4. Anti-goals

- A third Perl expression reader, or a precedence table that is neither perly's nor generated from `CORE.tpm`.
- Reading a `.tpm` file through the generator, at build time or at run time.
- A `.tpm` file that holds statements other than declarations because the grammar can now parse them.
