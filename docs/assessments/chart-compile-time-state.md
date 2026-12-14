# Assessment minute: chart compile-time state amendment

- **Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, status "proposed", revision 2. It amends `docs/plans/2026-12-13-chart-consumer-api-design.md` (§5.2a, §9).
- **Revision assessed:** c47575d4
- **Date:** 2026-12-14
- **Session:** crochet:assess (discernment), round 1. perigrin asked for the amendment to be written before eb47 and asked for it to be assessed. He has not ruled on its content.
- **Participants:** D (direction), A (architecture and rulings), P (perl semantics), L (loader codebase). Reports are in `docs/assessments/chart-compile-time-state/` as `r1-D.md`, `r1-A.md`, `r1-P.md` and `r1-L.md`.
- **Models:** all four participants ran on opus. The more capable model was not used, because perigrin asked to lower its usage.
- **Verdicts:** D modify, A modify, P modify, L modify.
- **Outcome of round 1:** no fixed point. The earliest possible fixed point is round 2. The bound is 8 rounds.

Blocking findings: 15 (D 4, A 4, P 5, L 2). Residual findings: 21.

## Ledger

| id | raiser | round | blocking/residual | section | consequence | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| D1 | D | 1 | blocking | §1.2, §1.3 | Refinement builds a restructuring aimed at the wrong lever, and reviews keep finding unlisted statement shapes that land as nothing. | `stmtReader.statement` and `expression` return nothing for an unlisted kind unless `mayDefine`, a denylist, matches. The eb21 `$flag` row and the eb32 `*nosuch` row are modelled routes evaluated wrongly. The Moose.tpm row was already ruled. | open | c47575d4 |
| D2 | D | 1 | blocking | §2 approach 2, §3.2 | Nothing enforces the goal "every entry it read was written by an effect the loader evaluated or by a `.tpm`", and the anti-goal stays reachable. | §3.2's five listed kinds have the shape of `mayDefine`. A route the loader does not see as an effect never reaches "cannot evaluate". The cost of an allowlist (`mk_accessors`, Moo's `has`, `->meta->add_method`) is unmeasured. | open | c47575d4 |
| D3 | D | 1 | blocking | §3.1, §6 | What an unwritten entry means, the default semantics of the whole state, is left contradictory. | §3.1: a `.tpm` declaring nothing "is not a statement that the entry is empty". §6: "Under §3.1 those names are absent, not unknown". | open | c47575d4 |
| D4 | D | 1 | blocking | §2 | A pays for a restructuring ahead of eb47 for a benefit that cheaper moves deliver. | §2 omits a default-gap rule in the reader folded into eb47, and a loader-versus-perl differential over T1 and chalk. A has 7 of 44 issues done, is due 2027-01-29, and G7 is projected at 99.1 to 113.2 ms. | open | c47575d4 |
| D5 | D | 1 | residual | §2.1 | The chalk analogy is given more weight than it carries, and the part worth borrowing, silence as unknown, is not named. | Chalk's `symbols_unknown` is filled by `declare_symbols` from perl's real stash, so it is observed, not predicted. `has_symbol` returns `undef` when no table is given. | open | c47575d4 |
| D6 | D | 1 | residual | §1.3 last paragraph, §3.1 | The amendment rests on evidence that does not justify it and omits the evidence that does; it implies rewriting merged eadc and eb21 code before eb47. | eb32's `N::f2` row comes from module-scoped facts. The module-wide `Dynamic` stands in for a more specific gap twice. Declared versus seeded generalises "Gap until RD retires". | open | c47575d4 |
| D7 | D | 1 | residual | §4 | A move of about 5,300 lines is gated by a criterion the §1.3 routes never tested, and a G7 overrun is not named as a stop. | "No existing test changes result" is met cheaply; the §1.3 routes were the ones no test pinned. "No extra cost is expected" is unmeasured, and G7 sits at the bound. | open | c47575d4 |
| D8 | D | 1 | residual | direction axis | Review rounds on agent-delivered loader work keep finding routes on constructed inputs and do not converge. | The rulings' done-condition "Detect more" is bounded by the corpora; constructed inputs are not. The report proposes that a constructed-input finding landing as a gap be residual and one landing as a wrong fact be blocking. | open | c47575d4 |
| D9 | D | 1 | residual | §3.5, §5, §6 | §3.5's claim that detection does not change conflicts with §5's second goal, and §6's `.tpm` question rides on an amendment about the loader's state. | The three open gaps (`no M`'s `unimport`, a same-file `%INC` package's hints, `*M'import`) give neither fact nor gap today. | open | c47575d4 |
| A1 | A | 1 | blocking | §4 "Order" | Refinement reads the restructuring issue's place ahead of eb47 as ruled, and the order cannot be questioned without seeming to reopen a ruling. | rulings.md, "Perl's compile-time state in the loader": "Yes, write up the amendment before eb47" orders the write-up, not when the restructuring lands. | open | c47575d4 |
| A2 | A | 1 | blocking | §3.1, §6 | The builder can satisfy §3.1 or §6's reading of it, not both, and the answer decides whether qualified calls into `.tpm`-backed packages become gaps (a G1 question). | (a) §3.1 and §6's fourth bullet disagree on whether undeclared `.tpm` entries are unknown or absent. (b) §3.1 decides where the hint scope is held; §6's second bullet leaves it open. (c) "Gap until RD retires (Recommended)" was offered for one case and was temporary; applying it generally is unlabelled. | open | c47575d4 |
| A3 | A | 1 | blocking | §3.5, Amends line | Goldens of `psc`'s diagnostics change in a way G5 does not list, and a reviewer holding §3.5 to its words blocks every later loader issue. | §2, §3.2 and goal 2 add gaps. `exports.go`'s `Opaque`/`Dynamic` arm emits an eager `Unread`, and `Dynamic` suppresses "does not export X". §3.3 does not say whether a gap is reported on write or on read. G5 permits only "gains". | open | c47575d4 |
| A4 | A | 1 | blocking | §3.2, anti-goal 2 | The restructuring criterion is unsatisfiable, or is met only by keeping the second table the anti-goal forbids. | `internal/parse/loader_differential_test.go` compares `f.flags(c.Opaque, c.Dynamic, …)` against RD. It sits there by "Move it into internal/parse (Recommended)", and the accepted design keeps RD comparisons until C. | open | c47575d4 |
| A5 | A | 1 | residual | §3.2 | "The whole stash is unknown" may become the whole state for most real modules, and the evaluator's reach is unstated. | "A helper it cannot read" implies readable helpers are evaluated. `__PACKAGE__->setup` and Moose's `init_meta` may touch any stash, `%INC` and `@INC`. §6's first bullet defers the count. | open | c47575d4 |
| A6 | A | 1 | residual (a finding that it should move) | §4, §3.5, §6, §1.2 | Implementation and process detail freezes at acceptance and can then change only by amending the decision. | §4's "Order", regression corpus and "Risk"; §3.5's last bullet; §6's third bullet; §1.2's "added by" column. A1 is one instance. | open | c47575d4 |
| A7 | A | 1 | residual | §1.1 | A claim about perl is not what perl 5.42.0 prints, against the accepted design's §7. | Without the `BEGIN` line, `use M` fails first: "Can't locate M.pm in @INC … BEGIN failed". The quoted message comes from `g 1, 2;` alone. The line distance is two, not three. | open | c47575d4 |
| A8 | A | 1 | residual | §5, §1.3 | Goal 1 and the anti-goals are checkable only by reading code, and §1.3's evidence has no durable record. | Goal 1 becomes checkable if each entry carries its writer. Anti-goal 2 needs "stored". eb32 has no PR. The eb21 Moose.tpm row was answered by a ruling, not a scanner route. | open | c47575d4 |
| A9 | A | 1 | residual | Amends line | A reader of the accepted design does not see every section the amendment changes. | It also replaces §5.2a's per-module hint records, places a gap at a `BEGIN`, adds the seal (§3.4), and partly decides §9's row on hint tags. | open | c47575d4 |
| P1 | P | 1 | blocking | §2 approach 2, §3.2 | The next review gate finds the next route the same way, and wrongly absent entries stay without a gap. | On 5.42.0: `$main::{PI} = \3`, a stash written through a reference, `%^H` through a reference and `$^H` bits, `delete $main::{f}`, `UNIVERSAL::import`, `CORE::GLOBAL::time`. None fits §3.2's five bullets. | open | c47575d4 |
| P2 | P | 1 | blocking | §3.2, §3.1 | Other stashes, `%INC` and the hints keep known or absent entries after an unbounded effect, and those are wrong facts with no gap. | A string `eval` creates `Foo::Bar`; a string `eval` at `BEGIN` writes the outer hints; a call through a variable writes `Other::f` and `%INC`. Per-entry statuses cannot mark names nobody has mentioned. The report proposes an open/closed status per stash. | open | c47575d4 |
| P3 | P | 1 | blocking | §6, §3.1 | The loader reads `Carp::caller_info->x` the way perl reads `Carp::nosuch->x`, a wrong fact. | §3.1 and §6 disagree. After `use Carp ()`, `Carp::` holds 31 defined subs. Deparse gives `Carp::caller_info()->x` and `'Carp::nosuch'->x`. | open | c47575d4 |
| P4 | P | 1 | blocking | §1.1, §3.1 | Lexical names either stay in today's records beside the state (an anti-goal) or are dropped (detection changes); the goal "every fact the loader states is read from the state" cannot pass. | `builtin::export_lexically` through `LX.pm`, `my sub`, and `our` under `strict` are read by the parse and are neither stash entries nor hints. The loader holds them in `Decl.Lexical`, `lexExport`, `builtins.go` and `forest.go`. | open | c47575d4 |
| P5 | P | 1 | blocking (a one-line fix) | §1.1 | A claim about perl is not what 5.42.0 prints, against accepted §7. | Without the `BEGIN` line: "Can't locate M.pm in @INC … BEGIN failed". Only without both the `BEGIN` line and the `use` is it "Number found where operator expected …" and "syntax error at -e line 3". | open | c47575d4 |
| P6 | P | 1 | residual | §3.1, §3.3 | A read of `import` as one stash entry misses the method resolution order, `UNIVERSAL` and `CORE::GLOBAL::`. | `@H::ISA=("Exporter")` makes `g 1, 2` a call with nothing written to `H::import`. A missing `import` with arguments is only a warning. | open | c47575d4 |
| P7 | P | 1 | residual | §3.2 | A `local` glob assignment applied as a write states `f` known where perl has it absent, and deletes are not modelled. | `BEGIN { local *main::f = sub {1} } f 1, 2;` is a syntax error. `delete $main::{f}` removes a declaration. | open | c47575d4 |
| P8 | P | 1 | residual | §3.2, §3.4 | The writer list and the seal misstate which scope and which phase a module's load writes. | `TL.pm`'s top-level `feature->import("say")` reaches the caller, and `TS.pm`'s `strict->import` does too. A module's `UNITCHECK` writes the user's state; its `CHECK` does not. | open | c47575d4 |
| P9 | P | 1 | residual | §3.1 | The statuses for `%INC` and `@INC` do not follow perl. | `%INC` keys are absent, true, or undef after a failed compile. A cyclic `use` sees its own key set. "Refused" conflates not found and failed. An `@INC` code ref supplies `hk`. | open | c47575d4 |
| L1 | L | 1 | blocking | §3.2, §3.5, §4, §5 anti-goals | The restructuring either keeps `Facts` filled beside the state (the anti-goal) or changes the RD differential (against a ruling and §4's stop). | `TestLoaderMatchesRDModuleFacts` and the `dynamic` line in `rd-differences.txt`; `TestLoaderModuleBeginUnreadMakesItDynamic`; the `noGaps` helper; eb47's `TestLoaderOldSeparatorGlobIsDynamic`. | open | c47575d4 |
| L2 | L | 1 | blocking | §1.3, §2 approach 2, §3.2 | The state becomes a new record with the old failure: anything the evaluator does not classify still writes nothing. | `*$n = sub {1}` was not seen as a glob before eb32's round 1. #783 says string `eval`, guarded `require` and accessor generators are still passed over. `mk_accessors` and `has` are not among the five. | open | c47575d4 |
| L3 | L | 1 | residual | §4 | "No test changes result" can pass but is a weak net for a move that touches 87% of the loader. | 3,288 of 3,790 non-test lines in five files; about 140 references to `Facts`; eb32 was +711/−59 and took two rounds; 1 of about 94 tests reads `Dynamic`; ten holes were unpinned. | open | c47575d4 |
| L4 | L | 1 | residual | §4 "Speed", §3.3, §3.6 | A G7 breach surfaces only after eb47 and eb70 are built on the state. | The `Facts` projection stays through A. A read at a position needs versioned entries or snapshots. G7 medians 94.6–108.7 ms, projected 99.1–113.2 ms; one `load.Load` is 34.1 ms; the re-time issue is blocked by eb70. | open | c47575d4 |
| L5 | L | 1 | residual | §1.2 hints row, §3.1 | An issue that reads §3.1 literally would delete the evaluator's model of `import`. | In `hints.go`, `tags` and `loadTags` are readings of a module's `import` and top level, resolved per use by `hintsOf`. The hint scope as state is `fileScope.hints` → `Result.Hints`. | open | c47575d4 |
| L6 | L | 1 | residual | §1.3 | "Every blocking finding … has this one shape" is unsupported, and the open set is understated. | #780: one-character install-hint wording, `Q'R`; #781 item 5: nested quotes; #783 item 4: phaser blocks recorded as subs. #783 sends items 6–7 to eb47 and the amendment. | open | c47575d4 |
| L7 | L | 1 | residual | §2 approach 1, §4 | eb70 and ebd4 are re-scoped as loader issues when neither adds a loader record. | eb70 changes `internal/chart/forest/resolve.go`. ebd4 is `internal/infer`, with `internal/chart/load/` read only, and may want `ModuleFacts` or the state exported. | open | c47575d4 |
| L8 | L | 1 | residual | §1.2 `%INC` and stashes rows | The move issue may map `session.read` to `%INC` one to one, and the `Subs`/`Protos` overlap is left in place. | `session.read` also holds unlocated modules and per-entry flags. `importsFrom` reads `Subs[qualified(module, name)]` and falls back to `Protos`. | open | c47575d4 |
| L9 | L | 1 | residual | header, §3.5, §3.3 | The wording of §3.5 conflicts with the gaps §5 adds, and `ProjectIndex` is cited as present. | §5's goals add `Unread` where there is none today. `internal/infer` does not import `chart/load` on pu. The report lists the callers of `Result` outside `load/`. | open | c47575d4 |

## Convergent findings

Each entry below names findings whose reports describe the same defect.

- **§3.2 does not make an unrecognised route land as unknown: D2, P1, L2.** All three say §3.2's list of unevaluable effects only covers statements already recognised as effects, and all three propose a rule in place of the list (D2 "allowlist", P1 "a rule, not a longer list", L2 "closed-world rule").
- **Measuring the cost of that rule: D2, A5, P1, L2.** All four name the count over chalk and T1 from §6's first bullet, with `mk_accessors` or `has` as examples. D2 and A5 place the measurement before acceptance. P1 places it in refinement. L2 calls it "the real one".
- **§3.1 against §6 on undeclared `.tpm` entries: D3, A2(a), P3.** All three quote the same two sentences and say they cannot both hold. P3 adds perl output; A2 says an "absent" answer needs perigrin's ruling.
- **Removing `Opaque`/`Dynamic` against the RD differential kept until C: A4, L1.** Both cite `TestLoaderMatchesRDModuleFacts` and the anti-goal on a second table. Both propose keeping per-module facts as a projection computed from the state.
- **§3.5's "does not change what the loader detects": A3, D9, L9.** All three say §5's goals add gaps where there are none today.
- **§1.1's quoted perl error: A7, P5.** Both report the same 5.42.0 output. A7 grades it residual; P5 grades it blocking (a one-line fix).
- **§1.3's single-shape claim: D1, A8, L6.** D1 and A8 both say the eb21 Moose.tpm row was answered by a ruling, not a scanner route. D1 and L6 both say not every listed finding has the stated shape (D1 cites `$flag` and `*nosuch`; L6 cites other review fixes, including phaser blocks recorded as subs).
- **"No existing test changes result" as a weak gate: D7, L3.** Both say the §1.3 routes were ones no test pinned.
- **G7 cost of the move: D7, L4.** Both say "no extra cost is expected" is unmeasured against a G7 with no headroom, and both propose a G7 overrun from this change as a stop.

## Direction questions

A, P and L each state that the amendment's direction is right. D's report does not say this. The following findings propose a direction other than the amendment's own:

- **D4:** in place of the state model, or before it, (1) a default-gap rule in the statement reader, folded into eb47, and (2) a loader-versus-perl differential at the fact level over T1 and chalk.
- **D7:** an order other than §4's: eb32 finishes as scoped; D2's default and D4's differential go to the front of eb47; the per-package state is introduced in eb47 or after A, measured by the differential.
- **D6:** the state is introduced by eb47 for its own writes, with existing writers moved beside them, not by a pure-restructuring issue ahead of eb47.
- **D8:** a review rule under which a constructed-input finding that lands as a gap is residual and one that lands as a wrong fact is blocking.
- **D1:** the failure is attributed to the reader's default, not to records versus state.

Findings that do not change the direction but that the reports say may need perigrin's ruling: A1 (the order of the restructuring is unruled), A2 (an "absent" answer to (a) is a permanent exception to "Gap until RD retires"), A4 (changing or retiring the RD differential before C), P2 and P3 (open and closed stash status, as part of the same question as A2(a)), L4 (a stop to perigrin on a material `load.Load` rise).

## Rulings cited

Only text the reports quote is listed, with the report that quotes it.

- "Do we need to pick up some of the compile time MOP from chalk to model application state?" (A, as perigrin's)
- "Yes, write up the amendment before eb47" (A, as perigrin's, rulings.md entry "Perl's compile-time state in the loader")
- "an amendment for perigrin to rule on before eb47 starts" (A, as the text of the same rulings.md entry, not as perigrin's words)
- "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope" (A, rulings.md entry "Features an imported module turns on")
- "Proceed; G7 at re-time" (A); "G7 at re-time" (L)
- "Gap until RD retires (Recommended)" (A, D, P); "Gap until RD retires" (D)
- "add the `:hint` lines at the cut-over when RD is gone" (A, rulings.md entry "Hints a shipped `.tpm` cannot yet carry")
- "Move it into internal/parse (Recommended)" (A, L)
- "Build it as if Unread brings nothing" (A)
- "Detect more" (A, D)
- "As perl compiles (Recommended)" (A)
