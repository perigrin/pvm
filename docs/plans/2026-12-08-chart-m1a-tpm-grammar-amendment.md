# M1a amendment: the `.tpm` grammar extends perly's

**Status:** accepted, 2026-12-08, at revision 7 (`6c3a694d`), the fixed point of crochet:assess round 7 (`docs/assessments/chart-m1a-tpm-grammar-amendment.md`).

**Amends:** `2026-12-06-chart-m1a-declarations-design.md` (accepted at `64420d21`, revision 4): §4.1 whole, §5.1, §6's first non-goal and §7's RFC 0001 line. And `2026-12-06-chart-replaces-rd-design.md` (accepted at `0664278b`): §5's paragraph "What parses `.tpm`", its sentences on a second grammar and on not depending on the tables generated from `CORE.tpm`. Each replacement is in §2. Nothing else in either changes.

**Rulings:** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` under "2026-12-06: M1a, declarations", in the entry after A3's fifth gate (on perigrin/pvm#729 until it merges). perigrin: "the tpm reader can grab the existing perl grammar and extend it ... that would pick up the differences I think". Then, asked whether to switch A3 to that grammar, with perly's tables read from a committed copy and a fixed-point drift check, which amends §5.1 and replaces the subset ruling: "Switch: extend perly (Recommended)". This supersedes the umbrella ruling K3 = D1's "perly.y's grammar is not extended", whose words the switch contradicts.

## 1. Why

M1a's chain read §4.1's "needs no operator table" as a rule that the `.tpm` grammar "must not call `grammar.Generate` or read `perly.go`'s classes" (issue "Recognise the 55 shipped .tpm files…"), so that `CORE.tpm` could be read before any table existed. That rule held, and it cost a second Perl expression reader. A signature default is a Perl expression. From A3's second gate on, each gate found default forms where the `.tpm` reader and RD disagreed: `\$x = g || 1`; then `= 1 2`, `= (1,)` and `= g->[0]`; then nine more classes (file tests, nested ternary, `&$c(1)`, `$v->$m`, `isa`, `sort {…}`, `print STDERR`, `sprintf "%d", 1`, `<FH>`). A third precedence table, `infixBP` in `internal/chart/tpm`, grew beside perly's and RD's. The subset ruling would have ended the gates by refusing those forms rather than reading them.

The chart already reads every one of those forms in code. If the `.tpm` grammar is perly's grammar plus the declaration forms, judged with perly's precedence and mapped by the same token mapping, a default is parsed as the same expression is in a `.pl` file. What still differs from RD is then the chart's ordinary disagreement with RD, which the oracle already measures.

## 2. What is decided

### 2.1 The `.tpm` grammar (replaces M1a §5.1)

The `.tpm` grammar is perly's rules plus what declarations add: typed signature parameters, return types, `multi sub`, typed `our`, subs named by operator spelling (`sub + …`) and the RFC 0001 attributes (`:infix(ADD)`, `:tighter(<<)`, `:prototype($;)`, …). These come in as added rules and added alternatives. No rule of perly's is edited for the `.tpm` grammar alone. It runs on the chart's engine. Today the engine's derived judgement covers only tables whose rules equal perly's (`recognize/judge.go`, `deriveJudgement`); its explicit form takes the precedence it is given. The `.tpm` grammar is judged with perly's levels and rule precedences given to it explicitly, so a default groups as it does in code. Its token mapping is `lex.Map`'s, adjusted for what declarations add (K9: the typed `our` word naming a stash, subs named by operator spelling), not a separate mapper. Its fact reader remains its own.

**What a `.tpm` file may say is unchanged.** The fact reader accepts the four statement forms §4.1 names (`sub`, `multi sub`, `package`, `our`) and refuses a file holding any other statement, as the `.tpm` reader does today (my call). The grammar's extent widens; the extent of a `.tpm` file does not.

### 2.2 Where perly's classes and precedence come from: the bootstrap

The `.tpm` grammar needs perly's builtin and operator classes and its precedence, and M1a §5.3 generates those *from* `CORE.tpm`. That is the cycle §4.1 avoided. It is broken by reading them from a committed derivation, one build behind, never from the generator:

| When | The `.tpm` reader takes perly's classes and precedence from |
|---|---|
| Before the hand-kept lists are deleted | `grammar/perly.go`'s lists, the source of the committed tables until then (my call) |
| After they are deleted | a committed derivation of the classes, the levels, each rule's precedence and the refused rules, written by `make chart-tables` beside the LR(0) tables, which hold the classes only compiled into terminal-id sets and none of the rest |
| Once the tables are embedded | the embedded copy of that derivation |

At no point does reading a `.tpm` file call the generator that derives classes and precedence from `CORE.tpm`.

**Fixed point.** `make chart-tables` reads `CORE.tpm` with the committed derivation, generates, and writes. The drift check in `make test` also requires that reading `CORE.tpm` with what was just written yields the same facts, and so the same derivation. A `CORE.tpm` edit whose effect on its own reading has not settled fails loudly, and never guesses a level. This is how perl's `regen` and a self-hosted parser generator bootstrap: the source is `CORE.tpm`, and the committed derivation is its last result, held to it by a check.

**Recovery.** A lost or corrupt committed derivation comes back from git history. Reading one that is missing or corrupt fails loudly and never falls back to the generator.

### 2.3 Cost (my call)

`Generate` refuses rules that carry no `perly.y:` citation, so the `.tpm` grammar's tables are built by the steps beneath it, as K9 already does. The cost per process is roughly perly's: token compilation (most of `Generate`'s 4.87 s) and the explicit precedence derivation (about 2 s, measured in this amendment's assessment). It is paid once per test process until the tables are embedded. The loader reads `.tpm` files on `psc`'s path, so the `.tpm` grammar's tables and derivation are embedded beside perly's, under the same drift check and within G7.

### 2.4 M1a §4.1 (replaces it whole: heading, table and the paragraph beneath)

M1a §4.1 reads:

> ### 4.1 The extent of a `.tpm` file (decided: declarations only)
>
> | Option | What it is | Trade-off |
> |---|---|---|
> | **Declarations only** | A `.tpm` file holds the four statement forms the shipped files use: `sub` (2,920 lines), `multi sub` (381), `package` (55), `our` (27), across the 55 files under `internal/parse/declarations`, with typed signatures and returns, attributes (`:infix(ADD)`, `:tighter(<<)`, `:prototype($;)`, …) and subs named by operator spelling (`sub + …`) | **Chosen.** perigrin: "Can we start with declarations only and do all of Perl + Types later?" |
> | All of Perl plus types | A `.tpm` file holds any Perl statement, with types where RFC 0001 allows them | Not adopted. Deferred to a later decision |
>
> The grammar that reads a `.tpm` file is §5.1's: perly's grammar extended with the declaration forms. `CORE.tpm` stays within the declarations subset because no `.tpm` file says more, and it is read with perly's classes and precedence in their committed form (`perly.go`'s lists until they are deleted, then the derivation committed one build behind), never with the generator, which breaks the cycle with the tables generated from it. RFC 0001 is amended to say so (§7).

M1a §6's first non-goal reads: **reading statements other than declarations from a `.tpm` file.**

### 2.5 §7's RFC 0001 line (replaces it)

RFC 0001 is amended to say that a shipped `.tpm` file holds declarations only, read by the chart's Perl grammar extended with types, until `.tpm` files may hold other statements.

### 2.6 The umbrella's "What parses `.tpm`" (replaces its two sentences)

"It is a second grammar run on the chart's engine, not an extension of perly.y's: perl arbitrates the Perl grammar, and RFC 0001 and pvm arbitrate the `.tpm` dialect. It must not depend on the tables it generates from `CORE.tpm` (§6), since it reads `CORE.tpm` first." now reads:

It is perly's grammar extended with the `.tpm` dialect's declaration forms, run on the chart's engine. perl arbitrates the Perl the two share; RFC 0001 and pvm arbitrate the declaration forms. It reads `CORE.tpm` with perly's classes and precedence in their committed form (`perly.go`'s lists until they are deleted, then the derivation generated from `CORE.tpm` one build behind, held by a fixed-point check), and never with the generator itself (M1a amendment §2.2).

## 3. The chain

What this changes in the chain is refinement's to edit. The assessment minute (`docs/assessments/chart-m1a-tpm-grammar-amendment.md`) lists the issues and criteria it touches.

## 4. Anti-goals

- A third Perl expression reader, a second token mapper for expressions, or a precedence table that is neither perly's nor generated from `CORE.tpm`.
- Reading a `.tpm` file through the generator, at build time or at run time.
- A `.tpm` file that holds statements other than declarations because the grammar can now parse them.
