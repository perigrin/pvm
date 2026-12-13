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
