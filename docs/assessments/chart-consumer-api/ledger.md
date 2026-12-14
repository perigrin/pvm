# Ledger: chart-consumer-api assessment

**Subject:** `docs/plans/2026-12-13-chart-consumer-api-design.md`. Round 1 read revision `c1bdd2d9`; round 2 reads `4e6aca8f`.

**Participants:** A (architecture), C (codebase) and P (perl semantics), each dispatched on `opus`. The skill names `fable`; the orchestrator used `opus` because perigrin asked to "lower our fable usage". The author (the orchestrator) does not sit.

## Round 1: blocking findings and the author's answers

The raiser releases each finding. "Answered" means only that the author edited the subject.

| id | raiser(s) | section | finding | answer at 4e6aca8f | status |
|---|---|---|---|---|---|
| A1 / C2 / P1 | A, C, P | §5.2a | Imported subs were scoped like hints, ending at the block's end. perl keeps a package export after the block. C2 adds that the claim to replace the file-wide shortcut for subs is false, because the chart's sub imports are already positional. | §5.2a splits hints (lexical, applied by the lexer as `featuresAfter` applies them) from exports (package globs, by position and package through the loader's declarations, resolved by M1a's branching and fix-up). The file-wide claim is removed. | answered |
| A2 | A | §5.2a, §9 | Having the lexer apply tags at each `use` brings back M1a's superseded option A, and M1a is not named as superseded. | The lexer applies only hint tags, as `featuresAfter` already does. Subs are not consulted by the lexer, so M1a's branching and fix-up stand. M1a is named in "Supersedes in part". | answered |
| A3 | A | header | "Supersedes in part" is incomplete: G4 is said to stand but is changed; G6, the `infer` non-goal, "nothing cached" and M1a are left out. | List rewritten. The caching line is removed from §5.2a. | answered |
| A4 | A | §5.4 | "The rest stand" is false: `bf77`, `bfb8`, `bef8` and the milestone floor depend on RD, M2 or M6. | §5.4 now says that A's refinement disposes of every open issue in both milestones, and that none stands by default. | answered |
| A6 / C3 | A, C | §3 G1, §8 | G1's floor, 8,345, is below the chart's 8,524, so it passes before any work is done. | The floor is the chart's own `oracle-exact` at acceptance (8,524 on today's baseline). | answered |
| A7 / P2 | A, P | §6 | The anti-goal cites "§5.2's note", but §5.2 says "no extra note". | The anti-goal now exempts the choices §5.2's rules make, as ruled. | answered |
| A8 / P3 | A, P | §3 | Nothing grades `infer`'s chosen reading against perl. | G1 now requires `oracle-wrong` 0 over the reading `infer` keeps at multi-reading oracle sites. | answered |
| C1 | C | §5.3 A, §8 | The editor path contradicts itself: the CST is produced by `infer`, yet `Reanalyze` and the diff "run on the CST". | The damage is found by diffing the previous and new parses before inference, as today. `Reanalyze` walks the damaged subs on the new forest. The CST is not what the diff compares. | answered |
| C4 | C | §2, §5.2 | False claims: `lower`'s size; the kinds said to dominate "every population"; the forest said to "collapse"; `conformance` described as using only codes; `g7` and parseoracle missing. | Each corrected from the evidence and the code. | answered |
| P4 | P | §5.2 | "Across the project index" ignores compile order: a later `sub foo` does not decide `foo $x`. | Declared facts are those perl has at that point in compile order. | answered |

## Round 1: residual findings

Each row is recorded here and carried to refinement. None changes the subject.

| id | raiser | finding | goes to |
|---|---|---|---|
| A5 | A | The 12 chart-perly-w4-followups issues have no disposition; `01a2612a` (`use subs`) overlaps §5.2a. | A's refinement (§5.4 now covers it) |
| A9 | A | The 2026-11-28 ruling that a CST may differ only where it is "more accurate to the actual source" sits uneasily with a CST built from `infer`'s choices. | **perigrin** |
| A10 | A | The RD differentials still in `make test` run until C, which strains "RD compared against". | A's refinement |
| A11 | A | Stale "File-wide for now" wording. | answered incidentally by the A1 edit |
| A12 | A | M6's obligations (the lexer's hand-kept tables, `parse-calls-m6.txt`) have no named home in C. | C's decision |
| A13 | A | The accepted G5's re-judging of RD's recorded skips against perl is dropped. | A's refinement |
| C5 | C | `psc` passes a `nil` project index in production, so declared facts must reach `infer` from the loader. | A's refinement |
| C6 | C | `forest.Parse` returns no byte offsets; the spans live in the lattice it drops. | A's refinement |
| C7 | C | A is a rewrite of about 9.5k lines; `infer` has 137 type-switch cases on `lower`'s types, keyed by `lower.ID`. | A's sizing |
| C8 | C | `TestPSCCheckLibBaseline` fails on any new diagnostic; `psc parse --tree lowered` cannot survive `lower`'s deletion. | A's refinement |
| C9 | C | Today the loader leaves a module with its own `import` unread, so tagging it is new work. | A's refinement |
| C10 | C | The largest kind, a sub name read as `BAREWORD` or `PRIVATEREF`, depends on lexical subs the file declares, which `resolve` could settle; leaving it to `infer` costs G3. | A's refinement |
| C11 | C | Identity must survive an edit for `Reanalyze`'s per-sub replay. | A's refinement |
| C12 | C | Between A and B the incremental and didChange tests are skipped as well as the repair tests. | A's refinement |
| C13 | C | Chalk's `script/` is unmeasured. | A's first measurement |
| P5 | P | Hints also arrive through transitive `import`, module bodies (first load only, even under `use M ()`), `BEGIN { X->import }` and `builtin::export_lexically`. | A's refinement |
| P6 | P | "Nothing is run" still needs a small evaluator: `experimental.pm` (202 chalk files) and `use if $] >= …`. | A's refinement |
| P7 | P | The lexer does not track `indirect`, `bareword_filehandles`, `say`, `smartmatch`, `apostrophe_as_package_separator` or the `utf8` hint, and the first two decide §2's indirect-object sites. | A's refinement |
| P8 | P | Chalk's largest kind (812, `Class->new`) is decided by whether a sub exists, not by an import, so §5.2's "small residue" is unsupported. | open to promotion: it concerns a claim in the subject |
| P9 | P | When every reading is ruled out and the survivors disagree, G8 does not fire and the text does not say what the tree keeps. A site decided by declaration order is fixed by a forward declaration in the file, not a `.tpm`. | open to promotion |
| P10 | P | Under `strict`, perl's bareword reading is a compile error, not another reading, so `infer` should not use it to prefer the other reading. | **perigrin**: it bears on "Type errors too" |

## Round 2 (read 4e6aca8f; answered at 43449354)

Participants: A, C, P resumed; F fresh. All four reported. Every participant recommended modify.

**Released in round 2:** A1, A3, A4, A6, A7, A8 (overtaken by A15); C1, C2, C3, C4; P1, P2, P3, P4.

| id | raiser(s) | section | finding | answer at 43449354 | status |
|---|---|---|---|---|---|
| A2 (narrowed) | A | §5.2a | Applying a module's hint tags in the lexer at the `use` needs the loader mid-lex or a re-lex, which M1a §4.2 excludes. | The lexer marks an unreadable hint "maybe" as today; after loading, the tags settle each "maybe" in `resolve`. Nothing is injected mid-lex or re-lexed. | answered |
| A14 / A10 / C | A, C (promoted) | §6 | The anti-goal "RD … compared against after this decision" fails from acceptance until C. | The anti-goal now forbids only new comparisons; the existing ones retire at C. | answered |
| P9 | A (promoted) | §5.2 | In "none left", tied readings that disagree get no G8 diagnostic and no stated choice. | Tied readings are treated as survivors, so G8 applies when they disagree. | answered |
| A15 / P12 | A, P | §3, §6 vs §5.2 | Gating `oracle-wrong` at 0 over `infer`'s pick forbids the cost "Type errors too" accepts. | perigrin, at the measured size: "Keep, report the misses". New row G1a reports `infer`'s wrong picks as their own figure, not gated; G1 and the anti-goal apply to the forest. | answered (ruling) |
| F1 | F | §3, §5.3 | G1's grading of `infer`'s pick is assigned to C, and no milestone delivers it, so it passes before its work exists. | G1a's grading is delivered in A; G1 and G1a are listed under A. | answered |
| P8 / F2 | P (promoted), F, C | §5.2 | "Which §5.2a makes a small residue" is false by §2's own figures. | Replaced by the measured size, with perigrin's ruling at that size. | answered |
| P11 | P | §5.2a | Lexical exports (`use builtin`, the version bundle's builtins, `export_lexically`) end at `}` and belong to no package. | §5.2a distinguishes package exports from lexical ones; a lexical export's declaration ends with its block. | answered |
| P13 | P | §5.2a | The closed "maybe" list leaves out a module the loader cannot read, dropping perl's reading. | The list now opens with any module the loader cannot find or read, and any `import` it cannot tag. | answered |
| N1 | C | §2 | "812, most of them a class name before `->new`" is false. | Now "mostly class names, before `->new` or after `isa`". | answered |

**perigrin's rulings during round 2** (perigrin/pvm#773): "Keep, report the misses"; strict barewords "No, report it (Recommended)", now in §5.2; and the CST built from `infer`'s choices, "Yes, it's our best reading", now in §8. The last answers residuals A9 and N3.

| id | raiser | residual | goes to |
|---|---|---|---|
| R1 | A | Stale caching clause and "§5" scope in the header. | refinement (N2 duplicates the caching part) |
| R2 | A | Whether `infer`'s graded pick counts toward the 8,524 floor, given `bef8`'s marked sites. | answered by the G1/G1a split |
| R3 | A | Name `bed5` as standing. | A's refinement |
| R4 | A | §5.1's "incremental reparse reuses a CST" is stale since the editor now diffs forests. | A's refinement |
| N2 | C | The header still supersedes "Nothing is cached by default". | refinement |
| N3 | C | Diffing forests weakens §8's reason for two types. | answered by perigrin's CST ruling |
| R-P14 | P | G1 was listed only under C. | answered with F1 |
| R-P15 | P | "Before the site" should count files compiled earlier into the same package. | A's refinement |
| F3 | F | G3 is gated at B, but incremental reparse comes after C. | A's refinement |
| F4 | F | §8's "all fail is a diagnostic" against §5.2's "none left". | answered with P9 |
| F5 | F | §5.1 gives an SPPF node one rule and one list of children. | A's refinement |
| F6 | F | The header points at merged PRs. | refinement |
| P10 | P | strict barewords | answered by perigrin's ruling |

## Round 3 (read 43449354; answered at the next commit)

Participants: A, C, P, F resumed; G fresh. All five reported. Every participant recommended modify. Every blocking finding was one of three defects, each fixed with one sentence.

**Released in round 3:** A14, A15, P9 (A); N1, A10, P8 (C); P8, P12, P13 and P11 except its version (P); F1, F2 (F).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| A2 (at §9) / N5 / P16 / G2 | A, C, P, G | §9 | §9 still leaves "how the lexer gets a module's hint tags from the loader at a `use`", which §5.2a and M1a §4.2 exclude. | Now "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)". | answered |
| A17 / F7 / N4 / P11 (narrowed) | A, F, C, P | §5.2a | The builtin bundle comes with `use v5.39`, not `v5.36`: on 5.42.0, `use v5.36; true` and `use v5.38; true` fail with "Bareword not allowed". `load/builtins.go` already says 39. | Now "`use v5.39` and later import (observed on 5.42.0)". | answered |
| F5 (promoted) | A | §5.1 | A node's rule and children are given per node, but an SPPF node has several readings, each with its own. | Rule and children now belong to a reading; a node gives symbol, span, identity, readings and marks. | answered |
| G1 | G | §5.1 vs §8 | §5.1's CST node has "exactly one reading"; §8's G8 CST node holds none. | A CST node has at most one reading, none only at a G8 node, marked unsettled (§8). | answered |

| id | raiser | residual | goes to |
|---|---|---|---|
| R2 (reopened) | A | The fix-up may push the forest's `oracle-exact` below the absolute 8,524 floor at marked sites; consider re-basing listed sites. | A's refinement |
| R5 | A | §8 quotes RD-era wording. | refinement |
| R6 / F8 / N6 / G4 / P18 | A, F, C, G, P | Settling in `resolve` covers "maybe on" only. It misses `isa` and `class`, which the lexer decides from `On` alone (lex.go), an import turning a feature off, and `no Module`'s unimport. Raised independently by all five. | A's refinement; strongest candidate for promotion |
| R7 | A | §8 gives no reason for two types now that the editor diffs forests. | refinement |
| F9 | F | §9 lexer bullet | answered with A2 |
| F10 / P17 | F, P | The strict-subs report at a node with several readings after an unreadable import can be a false error. Scopes perigrin's ruling, does not overturn it. | A's refinement |
| F11 / G6 | F, G | G1a's grading is undefined where survivors agree and at G8 nodes. | A's refinement |
| F12 | F | The header does not name perigrin/pvm#773. | refinement |
| N7 | C | Ending a lexical export at its block is unassigned work; `TestResolveLexicalImportEndLimit` pins the opposite. | A's refinement |
| N8 | C | G1's gloss "always among the forest's readings" claims more than `oracle-wrong` measures. | refinement |
| N9 | C | Keeping the loader differential test current is not a new RD comparison; say so in A's refinement. | A's refinement |
| G3 | G | builtin bundle version | answered with A17 |
| G5 | G | G5's allowed golden changes omit G1a misses; the oracle corpora do not cover psc testdata or mdtest. | A's refinement |

## Round 4 (read 42329567; answered at 0b36e0d1 and the next commit)

Participants: A, C, P, F, G resumed; H fresh. All six reported. C, P, F and G recommended accept; A and H recommended modify.

**Released in round 4:** A2, A17, F5 (A); N4, N5 (C); P11, P16 (P); F7 (F); G1, G2 (G).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| R6 / F8 / N6 / G4 / P18 (promoted) | A (promoted); raised by all five in round 3 | §5.2a | "As `featuresAfter` does today" leaves the lexer unchanged, but today's "maybe" is one-way (`mayBeOn` only adds "maybe on") and `isa` and `class` are decided from `On` alone, so perl's reading can be missing from the forest. | At 0b36e0d1: "maybe" runs both ways, and while a feature is "maybe" the lexer emits both readings of every token it decides by it, `isa` and `class` included; lifting the `On`-only shortcut is A's work. | answered |
| H1 | H | §5.3 A vs G5 | `call_arity` and `ref_scalar_slot` are perl compile errors on input the chart accepts (probed: `push();`, `each()`, `f(1)` under `($$)`, `++1`, `sref(1)` under `(\$)`). Re-keying to the chart's codes drops them; `TestPSCCheckDiagnostics` and `TestRefusalIsReported` break. | Any refusal code whose input perl refuses but the chart accepts moves to `infer` as a diagnostic with its code; A's refinement probes every code. A reading a declared prototype contradicts is ruled out per §5.2; where every reading is, the error is reported, as strict subs is. That last clause is the orchestrator's call, following perigrin's "No, report it (Recommended)". | answered |

| id | raiser | residual | goes to |
|---|---|---|---|
| R2 / H-R2 | A, H | `oracle-exact` may fall below the 8,524 floor at marked sites and, after 0b36e0d1, at sites a two-way "maybe" widens. Measure at A's start; if it falls, re-base the floor on listed sites. | A's refinement |
| N2 | C | Stale caching clause in the header, third round. | refinement |
| F13 | F | Say whether the cursor inside an unsettled G8 node reports the node's join type. | A's refinement |
| H-R1 | H | The damage step uses `infer.AssignedNames` and call names; over a forest take the union over readings. | A's refinement |
| H-R3 | H | "Survivors agree" should cover symbol-table effects (`subname ::= BAREWORD | PRIVATEREF`). | A's refinement |
| H-R4 | H | The loader reads hint calls from a forest; a call in only some readings is tagged "maybe". | A's refinement |
| H-R5 | H | `TestCheckCommandOnBrokenFile` and `TestTypeDiagnosticsGatedOnParseErrors` belong on the skipped-until-B list. | A's refinement |

## Round 5 (read e6e5db29; answered at the next commit)

Participants: A, C, P, F, G, H resumed; I fresh. All seven reported. A, C, P, F, G and H recommended accept; I recommended modify.

**Released in round 5:** R6/F8/N6/G4/P18 (A); H1 (H). H: the orchestrator's call in H1 applies existing rulings and does not need perigrin, though he may want to see it.

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| I1 (promotes G5) | I | §3 G5 vs G1a, §5.3 A | G5 lets a golden change for two reasons only, so it forbids a golden changing for a G1a miss (accepted by "Keep, report the misses") and for A's own refusal-code changes. Refinement cannot relax an exit row. | G5 now also allows a change where `infer`'s pick is a G1a miss and where A re-keys a refusal code or moves one into `infer`; each golden changes in the same commit as its reason. | answered |

| id | raiser | residual | goes to |
|---|---|---|---|
| H-R6 | H | Also probe the codes `perlRefuses` leaves out (`missing_operand`, `ambiguous_sigil`). | A's refinement |
| P-H-R4 | P | A hint call tagged "maybe" from only some readings may be an unimport, so it carries "maybe off" too. | A's refinement |
| F14 | F | After a `use` the loader cannot read, features that were on become "maybe off", and every later signatured sub can become a G8 diagnostic. Correct about perl, costly for a `psc` user whose dependencies are not on the loader's path. Measure with R2 at A's start. | **perigrin**, after measurement |
| N10 | C | `hashScopes` (facts.go) tests `On` before `Maybe`; A names the representation of "maybe off" and audits every `FeaturesAt` reader. | A's refinement |
| N11 | C | For `class`, "both readings" is a stash note, not a terminal set; A chooses a maybe-stash or an unconditional add. `++1` is an lvalue check, not a prototype error. | A's refinement |
| I-R1 | I | A constant's BAREWORD reading (613 chalk sites) is its value, not a strict-subs bareword. | A's refinement |
| I-R2 | I | In the mixed rule-out case, apply declared facts before type errors. | A's refinement |
| I-R3 | I | The indirect-object extras (138 chalk sites) will show as G8 noise. | A's refinement |
| I-R4 | I | §5.1's no-allocation and flat-children claims for the SPPF need care in the build. | A's refinement |
| G5-oracle | G, I | Where the oracle does not cover a golden (psc testdata, mdtest), a G1a miss cannot be told from a correct change; A's refinement says how such a golden is justified. | A's refinement |

## Round 6 (read 3b5ec2f2; answered at 52a18bb4)

Participants: A, C, P, F, G, H, I resumed; J fresh. All eight reported. A, P, F, G, H, I and J recommended accept; C recommended modify.

**Released in round 6:** I1 (I).

| id | raiser | section | finding | answer at 52a18bb4 | status |
|---|---|---|---|---|---|
| N12 (folds in G5-oracle) | C | §3 G5 vs `TestLoweredGoldenRatchet` | The 227 infer goldens record perl's answer and are "never edited to make a fixture match"; `matching.txt` only grows. G5's G1a-miss clause would have a builder rewrite perl's answer to `infer`'s wrong pick, and the first miss has no legal place to go. | A G1a miss never edits a golden that records perl's answer: the fixture leaves `matching.txt` and is listed as a known miss with its reason, the one way that list may shrink. Goldens that record what `psc` reports change with the reason. | answered |

| id | raiser | residual | goes to |
|---|---|---|---|
| H-R7 | H | A criterion that every input RD refused where perl refuses too still gets a diagnostic after A. | A's refinement |
| J-R1 | J | Every `()`-prototype call (builtin `true`/`false` included) keeps BAREWORD and FUNC0SUB after `resolve`; read literally, §5.2 reports false strict-subs errors there. Extends I-R1. | A's refinement |
| J-R2 | J | `subname ::= BAREWORD | PRIVATEREF` survives in files with no `use` and no lexical sub, where perl cannot produce PRIVATEREF. Strengthens C10, H-R3. | A's refinement |
| J-R3 | J | By I1's own precedent, refinement cannot relax G1's `oracle-exact` floor either, yet R2/H-R2 sends "re-base on listed sites" to refinement. Unmeasured. | **perigrin**, if A's start measurement shows a fall |
| J-R4 | J | `load.Load` returns declarations, not a tree; `ProjectIndex`'s replacement is larger than §5.2a says. | A's refinement |
| J-R5 | J | `infer`'s typed signatures come from the `.tpm` reader, not `CORE.tpm`'s generated tables. | A's refinement |
| J-R6 | J | Only Error-severity diagnostics should rule a reading out; a Warning gated by an option must not change the CST. | A's refinement |
| J-R7 | J | "Maybe strict" is given no effect; whether strict-subs is reported under it is unsaid. Adjacent to F10/P17. | A's refinement |
| J-R8 | J | Warnings live in `${^WARNING_BITS}`, not `$^H`/`%^H`. | refinement (wording) |
| C13 | J | Answered: all 20 chalk `script/` files are accepted today. | closed |

## Round 7 (read 52a18bb4; answered at ca1d59e8 and the next commit)

Participants: A, C, P, F, G, H, I, J resumed; K fresh. All nine reported. A, C, P, F, G, H and I recommended accept; J and K recommended modify.

**Released in round 7:** N12 (C).

| id | raiser | section | finding | answer | status |
|---|---|---|---|---|---|
| J9 | J | §3 G5 | `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `calls/imported_block.pl` pin (`internal/psc/check_command_test.go`) read every lowered golden with no `matching.txt` filter, so a miss that changes a diagnostic leaves `make test` red with every way out forbidden. | At ca1d59e8: the known-miss list governs every test that reads those goldens; each skips a listed miss and fails if it starts matching. | answered |
| K1 | K | §5.2, G8, §5.1 marks | The design does not say whether `infer` chooses per node or per unknown fact. Per node gives combinations perl cannot produce: `use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}` is accepted by the chart, refused by perl 5.42.0 with signatures on and off, and would be reported clean. | Put to perigrin as per node or per fact. perigrin: "Neither seems correct", then, of "The guess is the wrong frame": "We just discussed how we aren't guessing we need to parse the use line and detect the facts it brings". §5.2 now says `infer` never chooses a fact: facts a `use` brings are detected and settled in `resolve` once per fact; one the loader cannot detect is a diagnostic at the `use`, and the sites resting on it are unsettled together. | answered (ruling) |

| id | raiser | residual | goes to |
|---|---|---|---|
| R8 | A | A lowered fixture that gains a G8 diagnostic: known miss, golden edited with a trailer, or settled? | A's refinement |
| R12a / H-R8 / I-R5 / J-R9 / G7-R1 | C, H, I, J, G | The known-miss list is new: give it a home and a format, check it both ways, and keep never-matched fixtures apart from misses. | A's refinement |
| R12b / H-R9 / I-R6 / G7-R2 | C, H, I, G | The golden directory and test are tied to `lower`; repoint them when A deletes it, and keep G5's path current. Counts differ (227 vs 229); A's refinement settles the count. | A's refinement |
| P19 / F15 / J-R10 | P, F, J | No lowered fixture is an oracle site, so "a G1a miss" there is judged against the perl-written golden; each entry records the reading kept and perl's. | A's refinement |
| F16 | F | Each known-miss entry names the node and the rule that picked the reading. | A's refinement |
| J-R11 | J | The ratchet's comment says `matching.txt` only grows. | A's refinement |
| K-R1 | K | Strict vars and strict refs are not covered by the strict-subs carve-out. | A's refinement |
| K-R2 | K | The two-way "maybe" raises chart-accepted-perl-refused; measure at A's start. | A's refinement |
| K-R3 | K | §5.2 says "barely reduce" before §5.2a measures it. | refinement (wording) |

## Round 8, the bound (read 779af97f; L read c0089005; answered at 08042ed3, c0089005, d92f7d76, 8eaac0ee and ac3e083b)

Participants: A, C, P, F, G, H, I, J, K resumed; L fresh. All ten reported. K recommended accept; the other nine recommended modify. The bound of 8 rounds is reached without a fixed point.

**Released in round 8:** K1 (K); J9 (J).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| A18 / G8-1 / I2 / H2 / J10 / F17 / N13 / P20 | A, G, I, H, J, F, C, P | §8, §5.2, §5.2a, G8 | K1's answer was not carried through: §8 still said "`infer` chooses" at `fs.Maybe`; §5.2a said such sites "reach `infer`"; the type-error bullet was unscoped; unsettled sites were unclassified against G8. | Fixed at 08042ed3, c0089005 and d92f7d76, then superseded by perigrin's round-8 ruling at 8eaac0ee: what the loader cannot detect is taken as absent, with a diagnostic at its source, so no reading rests on an undetected fact and no site is unsettled by one. | answered (ruling); not re-read |
| L1 | L | §5.2 vs §5.2a | The loader tags exported subs only, so `resolve` cannot settle whether a qualified name is a sub (chalk's 812 sites), leaving it to per-node choice by type error. | At ac3e083b: the loader tags every sub a module defines, in any package (on 5.42.0, `Foo::Bar->new` is `'Foo::Bar'->new` before `sub Foo::Bar` and `Foo::Bar()->new` after), and A lifts `resolve`'s qualified-name shortcut. | answered; not re-read |

**perigrin's rulings during round 8** (perigrin/pvm#774): "We aren't guessing we are building the SPPF based on our best understanding of the code"; asked, for an unreadable `use Unread`, whether to build as if it brings nothing or keep both readings: "Build it as if Unread brings nothing", and: "We can't "keep both" since one reading is nonexistent". The orchestrator applied the same rule to the loader's other undetectable cases.

| id | raiser | residual | goes to |
|---|---|---|---|
| K-R4..K-R7, G8-R1, G8-R2, I-R8, H-R12, J-R12, F19, N15, R-P22, L-R1 | many | How sites resting on an undetected fact relate to G8. | moot after 8eaac0ee |
| R9, H-R11, F20 | A, H, F | §1 and §3 wording on what `infer` decides. | refinement (wording) |
| I-R7, H-R10, N14, F20 | I, H, C, F | §5.2's 2,275-site cost of "type errors too" is overstated; re-measure. | A's start |
| H-R13, R-P21, L-R3 | H, P, L | Facts from `BEGIN { require; import }`, `no Module`, `require`, `do FILE`, globs assigned in `BEGIN`, and subs defined into other packages: where their diagnostic sits and whether the ruling covers them. | A's refinement, or perigrin |
| N16, J-R13 | C, J | Settling sub-ness in `resolve` is new work row A should name. | A's refinement |
| J-R14 | J | F14's cost under the new frame. | A's start |
| F18 | F | `TestInferencePrecision` has a perl floor with no known-miss route. | A's refinement |
| L-R2 | L | A `use` the loader cannot read gets a diagnostic even when nothing depends on it; G5 does not name that golden change. | A's refinement |
| L-R4 | L | Participants judged different revisions during round 8. | noted |

## Round 9, first confirmation past the bound (read `git diff 779af97f ac3e083b`; answered at f739ed3f and e3dd4f0a)

perigrin authorised a confirmation round past the bound ("Yes"). All ten resumed. C, F, G, I and K recommended accept; A, H, J, L and P recommended modify.

**Released in round 9:** A18 (A), N13 (C), F17 (F), G8-1 (G), H2 (H), I2 (I), L1 (L), P20 (P).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| A19 / H3 / P23 | A, H, P | header, G1, §7 | Taking an undetected fact as absent drops perl's reading where the source is real, against G1's `oracle-wrong` 0; the header still said M1a's keep-both-and-mark stands. | perigrin: "Detect more". At f739ed3f: the header supersedes M1a §4.2's keep-both-and-mark; G1 holds unchanged; A closes loader gaps until none costs an oracle site; a gap it cannot close is a stop to perigrin. | released round 10 |
| L2 | L | §5.2a | An absent export makes the chart refuse a file at its first call (`use Carp; croak "bad";`). | perigrin: "What does Perl do? My guess it assumes it's got the default prototype", then "That's the answer to all of these questions … "what does Perl do?"". At e3dd4f0a: each case is answered by what perl does (unlocatable module refuses; readable export takes its prototype or the list-operator default). | released round 10 |
| J11 | J | G5 | G5 did not admit the new `use` diagnostic (`TestPSCCheckLibBaseline`; 119 of 300 privlib `.pm` leave something unreadable). | At e3dd4f0a: G5 admits a golden change where a `use` gains §5.2a's diagnostic. | released round 10 |

## Round 10, second confirmation (read `git diff ac3e083b e3dd4f0a`; answered at 7034dc0d)

perigrin authorised a second confirmation round ("Yes"). All ten resumed. A, C, G, K and L recommended accept; F, H, I, J and P recommended modify.

**Released in round 10:** A19 (A), H3 (H), L2 (L), J11 (J), P23 (P).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| F24 / H4 / I3 / J12 | F, H, I, J | §5.2a | "Searching perl's own `@INC`" refuses files perl compiles or `psc` must keep: `psc` often has no perl (the e2e harness runs with none); it searches the file's directory (`calls/imported_block.pl`); `.tpm`-only modules (`My::Lib`, Moose stubs) would be "Can't locate"; chalk `script/` uses `use lib` and FindBin. | perigrin: "Yes, .tpm locates (Recommended)" and "Invocation's @INC (Recommended)". At 7034dc0d: the loader searches `psc`'s roots, then `use lib` and `BEGIN { unshift @INC }`, then perl's default; a `.tpm` locates; "Can't locate" only when the loader knows the whole `@INC`, otherwise a loader gap. | round 11 |
| P25 | P (also A's R10, C's N20, F's F25) | §5.2a | "A name nothing declares is perl's error" is false in general (`foo(1)`, `Foo->new`, `foo $x` compile). | At 7034dc0d: read as perl reads an undeclared word, an error only where perl's grammar has no reading or under strict subs. | round 11 |

| id | raiser | residual | goes to |
|---|---|---|---|
| R11, G10-R1, K-R9, N19, R-P26 | A, G, K, C, P | Name the perl and modules environment the tests and ratchet measure in; wire each corpus's `@INC` into the ratchet's scope (`verdicts.go` `corpusRoots`). | A's refinement |
| K-R10, G10-R2, J-R17, F26, L-R7 | K, G, J, F, L | A missing module or an export gap refuses the whole file until B; count the affected `psc` testdata, mdtest, chalk and T1 inputs. | A's start, then perigrin if large |
| I-R10 | I | Detecting hints set inside a `BEGIN` block is new loader work. | A's refinement (size it) |
| J-R18 | J | "A string `eval` or `BEGIN` block" vs the run-time `eval` sentence. | answered at 7034dc0d |
| L-R3 | L | Subs from `require`, `do FILE` or a `BEGIN` glob. | A's refinement |

## Round 11, third confirmation (read `git diff e3dd4f0a 7034dc0d`; C read to d261df6d; answered at d261df6d)

All ten resumed. A, C, F, G, H, I, J and K recommended accept; L and P recommended modify.

**Released in round 11:** F24 (F), H4 (H), I3 (I), J12 (J), P25 (P), R10 (A), N20 (C).

| id | raiser(s) | section | finding | answer | status |
|---|---|---|---|---|---|
| P27 / L3 | P, L (also K's K-R12) | §5.2a | The `@INC` order put `psc`'s roots before `use lib` and `BEGIN { unshift @INC }`; perl prepends them, so with a module in two places the loader would read a copy perl never loads. | At d261df6d: in-file additions first, most recent first, then `psc`'s roots, then the default (on 5.42.0 the cited probe prints `/s /u /i /p5`). The orchestrator's fix, applying "Invocation's @INC" as perl orders it. | released round 12 |

## Round 12, confirmation of d261df6d (P and L)

P and L released P27 and L3 and accept. With C's round-11 accept on d261df6d, all ten participants accept and none holds a blocking finding: **fixed point at round 12**, past the bound of 8 with perigrin's authorisation for each extra round.

| id | raiser | residual | goes to |
|---|---|---|---|
| R-P28, F27, G11-R1, K-R11, L-R8 | P, F, G, K, L | `foo $x` compiles undeclared only while `indirect` is on. | answered at d261df6d |
| R-P29, G11-R2, L-R9, R11-b, J-R20 | P, G, L, C, J | The file's directory and the project's `lib` are `psc`'s roots, not perl's; `psc` can find a module perl cannot. Within the "Invocation's @INC" ruling as offered; define "project"; an `@INC` code hook is a loader gap. | A's refinement; perigrin if he meant otherwise |
| L-R10 | L | ".tpm locates" is a ruled exception to "what does perl do?"; record it so it is not graded as a miss. | A's refinement |
| R11-a, R11-c | C | `psc` has no `-I` flag or project-lib root today; the project's `lib` should precede `PERL5LIB` as `-Ilib` would. | A's refinement |
| H-R15, J-R19 | H, J | Count `use lib` arguments the loader cannot compute in chalk and T1; relative `use lib` resolves against the invocation's cwd, so measure chalk from its root. | A's start |
| I-R11 | I | With no perl resolved, `strict` and `warnings` have no `.tpm`; say natively detected pragmas count as located, or ship stubs. | A's refinement |
| L-R11 | L | `no lib`, `shift @INC`, `push @INC` follow perl, or are a loader gap. | A's refinement |
