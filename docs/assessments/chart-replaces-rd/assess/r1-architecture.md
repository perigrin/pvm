# assess round 1 — architecture (prefix A)

**Recommendation: modify.** Revision assessed: `3395df69` (design unchanged since the `4de0423c` perigrin approved: `git log 4de0423c..3395df69 -- docs/plans/2026-12-06-chart-replaces-rd-design.md` is empty).

One blocking finding (A1): §4.2's argument that perl's reading is always decidable from token width rests on a factual claim the code and the chart README contradict, and the design's own defining example (Kegler's) is the counter-example. The direction (psc on the chart, RD retired, CORE.tpm as source) is sound and is what the rulings say; A1 is answered by rewording §4.2 and naming the lexer as a reader of declarations, not by changing course. Nine residuals follow.

## Axis 1 — Codebase

Checked only where my lens needed it.

- **True:** README "Not built" quote (`internal/chart/README.md`, end of "Status: waypoint 2"); `%left <ival> CHRELOP NCRELOP` (`/opt/corpora/perl5/perly.y:167`); `TestIsaPrecedenceMatchesPerl` (`internal/parse/expr_test.go`), `TestCoreDerivedPrecedenceIsPerlops` (`internal/parse/precrelations_test.go`), `parse.LevelsAccountedFor`, `parse.CoreShapes`, `parse.Imports`, `parse.LibraryOperators` exist; `core-shape-differences.txt` holds 36–37 entries; #720 is on `origin/pu` (`c7846c0d`, `isa :infix(ISA) :equiv(<)`). Note the subject's own tree (base `3ca8bc47`) still reads `:tighter(<)`; the sentence is true of pu, not of the revision.
- **Resolve already does most of option 1's mechanism.** README "Resolve: `forest/resolve.go`": for a scope-decided word it "keeps the readings toke.c's yyl_just_a_word and intuit_method give it there, then drops from the token after it the readings PL_expect rules out". An XS import with no known prototype "keeps every reading" today; option 1 turns that into a marked default. Coherent.
- **False as written:** §4.2 "Every remaining reading therefore comes from a token the chart lexer left wider than toke.c would" and "The forest keeps every reading at a marked site". See A1.

## Axis 2 — Architecture

- **Rulings quoted:** every quotation in the design matches `rulings.md` word for word, with honest ellipses (checked all 14). No ruling is misquoted.
- **Rulings not quoted though the header says "each is quoted where it applies":** "Modules with no `.tpm`" and "What a `.tpm` is: cached inferences" (A5).
- **Unmarked author's calls:** G3's 50/100 ms, G4's 5× alarm, three of §6's five resolutions, M2's "narrow by features and `.tpm` imports before recognition" (A3, A4).
- **Supersession is not stated.** The header says "Follows" the governing design while reversing its §11, §2 out-of-scope line, rule 9 and (M2) rule 12's scope clause, and relaxing the 10 ms p99 measure §13 names (A2). V2 handled the same situation with a ruling: "Supersede, bounded".
- **Rule 2 and V2's item stop are not touched**, provided precedence stays a generation-time fact (A6).
- **Option 1 against the forest:** coherent for name-decided words and for PL_expect drops after them, which is resolve today. Not coherent for what the up-front lexer decides before the chart (A1), nor stated for collapsed statements (A7).

## Axis 3 — Direction

Aligned. perigrin's words cover the move, the tree (B), the trade of speed, CORE.tpm as source and the sync test. "Perl's parse present, no bound" (2026-11-28) is kept: the forest stays, the tree is a choice over it. The one place the direction's own rule is at risk is A1: at a lexer-decided site perl's reading may not be among the readings at all.

## Findings

### A1 — BLOCKING — §4.2 "Why the reading is decidable", "The marked default"

**Claim.** "Every remaining reading therefore comes from a token the chart lexer left wider than toke.c would. The chart lexer never misses perl's class (`tdt-mismatch` 0)". And: "The forest keeps every reading at a marked site, so nothing is lost to the choice. Kegler's case … yields exactly one marked site".

**Evidence it is false.**

1. *The lattice is linear; segmentation is decided before the chart.* README "The forest", "Linear lattices only": "`Build` refuses any other lattice … Index the edges by node … when interleaved lexing branches". `internal/lexer` picks divide or pattern, `<` or `<>`, `?`, block or hash, up front. Scratch test at `3395df69` (`forest.Parse`, empty `Scope`, leaves of every derivation):

   | Source | Result |
   |---|---|
   | `sub whatever () {} whatever / 25 ; # / ; die "this dies!";` | accepted; `… FUNC0SUB MULOP THING ;` (and `BAREWORD MULOP`), no pattern reading |
   | `sub whatever ($) {} whatever / 25 ; # / ; die "this dies!";` | accepted; `… UNIOPSUB PMFUNC ; LSTOP THING ;`, no division reading |
   | `BEGIN { *whatever = rand() > 0.5 ? sub () {} : sub ($) {} } whatever / 25 ; # / ; die "this dies!";` | **refused**, `scope`, byte 51 |

   So the lexer already reads a declaration (the file's own `sub NAME` prototype) and commits to one segmentation; each forest holds one of Kegler's two readings, never both. README "Resolve" Limits says the same of imports: "after a call toke.c's XTERM reads `<` as a `<>`, `**` as two glob sigils and `?` and `/` as a pattern, which the token table gives no reading after a word, so `sub foo {} foo < 3;` … are accepted". A sub declared by a `.tpm`, an import or a `BEGIN` glob does not reach `internal/lexer` today (README "Scope-decided words": "a sub declared any other way (an import, `use subs`, a glob assignment or an eval at BEGIN time) is undeclared there").
2. *Precedence leaves readings too.* README "The judged recognizer", "What it leaves": a rule refused in a state that still shifts stays, "`listexpr ::= term`, rule 168 in state 50, is the known case … 3 files carry an extra alternative". Those are not token width.
3. *`tdt-mismatch` 0 is narrower than "never misses".* It skips `testdata/tdt/lexer-rooted.txt` (122 tokens) and `overrides.txt` (51: "a builtin the file overrides through CORE::GLOBAL, `use subs` or an import, which toke.c resolves as the sub", exactly §4.2's subject), counts aligned tokens only, and "perl.git `t/` is not among their corpora" (README, ratchet contract).

**Grounds.** A factual claim about the code is false, and two things hang on it: the ruling that perl's parse is among the readings (at a lexer-decided site it may not be), and the anti-goal "a reading chosen silently" (the lexer's choice is silent today). §4.3 then declines the one mechanism the README names for holding both segmentations.

**Remedy.** Reword, do not redirect. Say there are three places a reading is fixed: `internal/lexer` before the chart (segmentation), the chart (grammar and precedence, with the prune's counted extras), resolve after it. State that declarations must reach the lexer as well as resolve, that a lexer-decided site with an undecidable name is marked but holds one segmentation (a stated limit on "perl's parse present"), and drop or qualify "the forest keeps every reading at a marked site". Kegler's test then asserts the mark, not both readings. Cite `tdt-mismatch` with its exclusions.

### A2 — RESIDUAL — header "Follows", §7, §8

The design reverses or relaxes clauses of decisions in force without naming them:

| Clause | Where | What the design does |
|---|---|---|
| "Only `internal/chart` changes"; out of scope "changes to any package outside `internal/chart`" | governing §11, §2 | M1 rewrites `lower`, moves the `.tpm` reader and loader out of `internal/parse` |
| Rule 9: "The grammar file is the only place a rule, precedence level or token class is stated" | governing §3 | §6 makes `CORE.tpm` the source |
| Rule 12: scope "collapses what remains, after the chart"; V2 reversed it "for library operators" only | governing §3; README opening | M2 narrows by features and `.tpm` imports before recognition |
| "judged on M2's measure (an edit to a re-parsed tree under 10 ms at p99)" | governing §13; `docs/specs/perl-parser/06-incremental-lsp.md` | G3: p99 ≤ 100 ms |
| "A file the chart refuses gets a `Refusal` and no forest, never a partial one"; rule 5 "refuse, never misparse" | README "The forest"; governing §3 | M3 |
| "no key is added, renamed or retired" without perigrin | README ratchet contract | M5 retires `speed-ratio-*`, `chart-beats-rd` |

Each is covered in spirit by a 2026-12-06 ruling; none is stated. Remedy: a "Supersedes, bounded" paragraph as V2 has, and say that rule 2 and V2's "any other fact in an item is a stop" still bind. The governing design is not on pu (only on `origin/docs/chart-parser-v2-design`); cite the branch as the README does.

### A3 — RESIDUAL — §3 G3, G4; §6 table

Author's calls not marked "(my call)": G3's p50 ≤ 50 ms and p99 ≤ 100 ms; G4's "alarm at 5× RD"; file tests as `:prefix` operators (the quoted ruling is about infix operators and `+`); the `any`/`all` derivation rule; `not`. perigrin's ruling gives the trade, not the numbers. Mark them.

### A4 — RESIDUAL — §5 M2 "early cheap steps"

Narrowing by features and imports before recognition is implementation detail inside the decision, unmarked, and beyond the "Narrow before recognition" ruling (library operators). It moves `set-digest.golden` and `forest-digest.golden`, whose README text forbids regenerating "to make a change pass", and refusal bytes. Move it to M2's own decision, where it needs the ruling the prune got ("Regenerate, with reason").

### A5 — RESIDUAL — §4.2, header

Two binding rulings are not quoted: "The argument of the type system is that the .tpm is derivable from unannotated Perl…" (recorded consequence: "A missing `.tpm` is derived from the module's source") and ".tpm are effectively cached inferences". The design narrows them to "parsed for its declarations" and "inference never feeds a parse". That reading is defensible under the later "Once a .tpm holds something it becomes a declared entry … otherwise that squares the circle", but say so: quote both and state that the later ruling orders them.

### A6 — RESIDUAL — §4.2 table, "How tightly does `isa` bind?"

The row sources precedence from "every `.tpm` that exists". If a library `.tpm`'s `:tighter` could set a level per file, precedence becomes dynamic context and hits V2's stop (items carry the canonical spine top "and nothing else"; README: that top "is a fact of the grammar"). Say that levels are generation-time facts from `CORE.tpm` alone and that library operators stay in perl's eleven `PLUGIN_*` buckets (ruling A, 2026-11-10; README "Library operators").

### A7 — RESIDUAL — §4.2 "100 statements still exceed 2^10"

README "Readings": a collapsed statement has "no reading of it … enumerated or chosen". Option 1 must choose one. Say what happens to `CollapseAbove` and `collapse-over-limit` (governing §10's stop), or leave it to M2 by name.

### A8 — RESIDUAL — §4.2 forward declarations vs §7 non-goals

§4.2: a `.tpm`'s facts apply "from the `use` that brings a module's `.tpm` in", and the file's own "only what is declared before each point". §7 keeps "the file-wide imports shortcut (… 'File-wide for now')". Both cannot hold for imports. Pick one, or say the positional rule is the target and file-wide the stated limit.

### A9 — RESIDUAL — §6 "Non-operator precedence tokens stay in the grammar"

The list omits lines of `perly.y:150-182` that are neither `CORE.tpm` operators nor listed: `PLUGIN_*` (11), `LOOPEX`, `LSTOP LSTOPSUB BLKLSTOP`, `UNIOP UNIOPSUB`, `KW_REQUIRE`. Several share a line with a `CORE.tpm` operator (`%left ADDOP PLUGIN_ADD_OP`). The order between a grammar-kept line and a `CORE.tpm` level is then stated somewhere; name where, so it is not the "hand-kept … operator table surviving next to `CORE.tpm`" the anti-goals forbid. Also name the existing bison referee (`TestPrecedenceReferee`, `precedence-disagree`): once `CORE.tpm` is the source it is already a sync check against perly.y.

### A10 — RESIDUAL — §4.2 "Grading (my call)", §4.3

- An "assumed" bucket takes sites out of `oracle-wrong` by definition, and "expected to be near empty" has no pass condition. Report assumed-and-disagreeing per milestone and make growth a stop to perigrin.
- §4.3 cites rule 2 against interleaved lexing. Rule 2 forbids context in items; governing §13 keeps interleaving open through ruby slippers. The real costs are "Linear lattices only" and V2's open lookahead-0 question (README "Not built"). Cite those.

## Method

Read the design and rulings at `3395df69`, the governing design from `origin/docs/chart-parser-v2-design`, V2, the prune decision's README record, and `internal/chart/README.md`. One scratch test under `internal/chart/forest` in a throwaway worktree (removed): `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -run '^TestZZAssessA$' -v`.

Not checked: `internal/lower` and `psc` against B, the measurements in §2, bison's "no conflicts", the 37 differences one by one, perl 5.44 behaviour.
