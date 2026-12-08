# Round 2 — fresh reader 2 (prefix F)

**Recommendation: modify.** Revision assessed: `e3e9cd8a` (revision 2).

I read the subject cold, then round 1. The direction is right on all three axes, and round 1's four blocking rows are settled in substance. Four sentences still say something false about the code or the record (F1–F4). Two of them came in with the repair. Each is a one-sentence fix and none changes course. Six residuals follow, four of them about what the `.tpm` ruling and the "declarations must reach the lexer" repair now commit M1 to.

Blocking: 4 (F1–F4). Residual: 6 (F5–F10). Promoted: none.

## The three axes, read cold

**1. Codebase — aligned, with four false sentences.** Checked at `e3e9cd8a` and true:

| Claim | Evidence |
|---|---|
| The ratchet hands the chart RD's scope (§2) | `internal/chart/cmd/ratchet/oracle.go:69`, `forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)}` |
| `.tpm` is read by RD in typed mode; a module with no `.tpm` by a full RD parse (§5) | `internal/parse/declarations.go` `readDeclaration` → `newParser(src, res, true)`; `internal/parse/module.go` `(*resolver).read` |
| Ordinary source is never parsed as typed Perl, so perly.y covers every `.pm` and `.pl` | `internal/parse/parse.go:671`, `parseSource(src, res, false)`; the only `true` callers are `declarations.go`, `operators.go`, `precedence.go` |
| 36 differences: 5 + 27 + 2 + 1 + 1 (§6) | `grammar/testdata/core-shape-differences.txt`, 36 entries, 27 starting `-` |
| `isa :infix(ISA) :equiv(<)` is in the subject's tree (§6, K4) | `internal/parse/declarations/CORE.tpm:1044` |
| 28 node kinds; `forest.Tree` fields; the named tests, `perlyPrecedence`, `LevelDifferences`, `BenchmarkRepairTyping` | as K's table; re-checked by `git grep` at `e3e9cd8a` |
| README "Linear lattices only", "What it leaves" (rule 168, state 50, 3 files), "Not built" | `internal/chart/README.md` lines 2637, 2091–2098, 135 |
| The lexer reads a file's own `sub NAME` prototype | `internal/lexer/expect.go` `declaredNiladic` |

False: F1–F4 below.

**2. Architecture — aligned with the rulings; the supersessions are still unstated.** Every 2026-12-06 ruling is followed, the new `.tpm` ruling included. Rule 2 and V2's item stop are untouched. A2's table stands unanswered: the header still says "Follows" a governing design whose §11, rule 9 and §13 measure it reverses or relaxes, and that file is still not in the tree (`git show e3e9cd8a:docs/plans/2026-10-30-chart-parser-v2-design.md` fails; it is on `origin/docs/chart-parser-v2-design`).

**3. Direction — right.** RD's chalk refusal is a hand-kept case failing; the chart reads it from the grammar. RD stays until the last milestone. One goal with "no row worse" is a workable guard. The holes D2, D3 and D4 name in the goal rows are real and still open.

## Round 1's blocking rows

| Row | Settled? | Note |
|---|---|---|
| K1 | **Yes.** | 36 and 27, and the rows sum. |
| K2 | **Yes**, but the repair's own sentence is wrong: F2. | §1, §2, G1 and M1 now say whose scope it is and who must build it. |
| K3 = D1 | **Yes** as to direction: perigrin ruled, and §5, G6, M1 and §9 follow the ruling. | What the ruling commits M1 to is not sized: F6, F7, F8. |
| A1 | **Yes** as to the false claim: three places, the lexer named, `tdt-mismatch` qualified, the forest's limit stated. | The qualifying count is wrong: F1. The limit narrows a ruling on the author's word: F9. How a declaration reaches an up-front lexer is unsaid: F5. |

## Round 1's residual rows

I promote none. Against the blocking test each is answered by text or by refinement, and none shows the direction wrong.

- **D2, D3, D4, A2, A3: close them in the decision**, as D asked. They are about what the goal rows mean, and refinement cannot fix a goal row. D4 in particular: "all of these hold at once" cannot be evaluated after M6, because G4's ratio and G1's comparison need an RD that G6 deletes.
- **K10: measured.** `git -C /home/user/perigrin/chalk ls-files lib script` lists 244 at `b425f55`; 8 are extensionless `script/` files. I parsed those 8 with `forest.Parse` and an empty scope at `e3e9cd8a`: all 8 accepted. So "every file" holds; the count should read 244.
- **K4: closed** by the rebase.
- **K7, K11, K12, A4–A10, D5–D10, K5, K6, K8, K9: stand** as raised. K12's second half and A8 are still in the text: §4.2 "only what is declared before each point" beside §7's file-wide shortcut.

## Findings

### F1 — BLOCKING (factual, trivial; introduced by the repair) — §4.2 "Resolve, after the chart"

**Claim.** "`tdt-mismatch` 0, excluding the 122 lexer-rooted and 51 override tokens the README lists".

**Evidence.** `internal/chart/testdata/tdt/overrides.txt` has 51 lines, 3 of them comments: **48** entries (`grep -vc '^#'`). `lexer-rooted.txt` has 122 entries, and the skip also takes "the `}` closing a listed `{`" (README, ratchet contract), so the tokens skipped number more than 122. The README lists the two files, not these counts; the one count it gives for `lexer-rooted.txt` is 97, for its perl.git entries (line 892).

**Grounds.** Same class as K1: a count about the evidence that the file contradicts.

**Remedy.** "excluding the tokens `tdt/lexer-rooted.txt` (122 entries) and `tdt/overrides.txt` (48 entries) skip".

### F2 — BLOCKING (factual, trivial; introduced by the repair) — §2, and M1's row

**Claim.** "The chart does not yet find a file's own `use` statements or load a module".

**Evidence.** It finds them. `internal/chart/lex/lex.go`, in `Map`: `case n == 3 && w == "use" || n == 2 && w == "no": on = featuresAfter(raw, i, text, on)`, recorded as `Stream.Features`, which the subject itself cites in M2. The same pass reads `use`, `no` and `require` for package names (`lex.go:316`). What the chart does not do is resolve a `use` to the subs it imports, or load the module.

**Grounds.** A false statement about the code, and it misstates M1's work: the token-level `use` scan exists and is the natural place to hang imports (see F5).

**Remedy.** "The chart reads a file's `use` statements for features and package names (`lex.Map`, `Stream.Features`) but does not resolve one to its imports or load a module". Reword M1 to match: "the chart resolves a file's own `use` statements to imports".

### F3 — BLOCKING (factual) — §3, the paragraph under the table

**Claim.** "5× was the chart's own earlier speed ceiling."

**Evidence.** The ceiling was 3×, both times:
- first attempt, `docs/plans/2026-10-29-chart-parser-design.md` §9: "The aggregate ratio, or std5k.pl's, above 3× at any step";
- governing design §2 and §10: "within 3× of recursive descent", "a long-lived ratio above **3×**";
- README line 146: "against the limit of 3".

5.00× was the first attempt's worst measured ratio, the one that killed it (`docs/postmortems/chart-waypoint.md`: "aggregate 3.92–5.00× … against a 3× line"). perigrin then ruled on 2026-11-15 that "no speed ceiling stops it" (README, "Status: waypoint 2"). `git grep` for a 5× limit across `docs/` and `internal/chart` at `e3e9cd8a` finds only this design. K's round-1 report lists this as not traced.

**Grounds.** A false statement about the record, used to justify G4's number.

**Remedy.** "5× is my call: the earlier ceiling was 3× (governing design §10), lifted by perigrin on 2026-11-15." This also answers A3 for G4.

### F4 — BLOCKING (factual, one sentence) — §1, the reason

**Claim.** "The chart's correctness comes from perly.y and toke.c's rules, so a new perl release is followed by regenerating tables and correcting declarations. RD's correctness is kept by hand, case by case."

**Evidence.** The chart's grammar is not generated from perly.y. `internal/chart/grammar/perly.go` `perlyRules` is a hand port: 384 rule lines citing `# perly.y:N`, 63 of them marked `fitted:`, under governing rule 7 "Fitted, not faithful". README line 222: "`perly.y` at perl blead 94e50866 ported over `internal/lexer`'s own tokens". The lexer rules are hand ports of toke.c in `internal/lexer` and `internal/chart/lex`. §4.2 of the subject says so itself: "the grammar, ported from perly.y, and the chart lexer's rules, ported from toke.c". Only the LR(0) and precedence tables are regenerated, from the hand-kept file (`make chart-tables`, `tables-drift`).

**Grounds.** This sentence is the maintainability half of the decision's reason, and it is the half perigrin is trading speed for. After a new perl release the work is: move the pin, re-port each changed perly.y alternative and each changed toke.c rule by hand, then regenerate. What the chart has and RD lacks is that the port is held to perl's sources mechanically: `ledger-gaps`, the bison referee, the `-DT` token alignment. That is a real advantage and a smaller one than the sentence claims. The direction survives it.

**Remedy.** "The chart's grammar and lexer rules are ported from perly.y and toke.c by hand, each rule citing its source, and the port is checked against perl's own sources (`ledger-gaps`, the bison referee, the tdt alignment). A new perl release is followed by re-porting what changed, with those checks naming it. RD has no such check."

### F5 — RESIDUAL (the one to close before refinement) — §4.2 "The chart lexer, before the chart"

Two things the repair leaves unsaid.

- **Which lexer.** Segmentation (divide or pattern, block or hash) is decided by `internal/lexer`, RD's lexer, outside `internal/chart`; `internal/chart/lex` only classes its tokens. The subject calls both "the chart lexer". It matters three ways: "declarations must reach the lexer" changes a package RD shares while RD is the reference through M5; G6's "RD's parser" does not say the lexer survives retirement; and the surviving lexer is hand-kept (F4).
- **How a declaration reaches a lexer that runs before the parse.** An import is found by reading a `use` statement, and the lexer has finished before the chart starts. So either `use` is resolved at token level during lexing, as `featuresAfter` already does for features, with the module loaded there; or the file is lexed, parsed, and lexed again. §9 should list this as left to the builder, and say that if neither holds, §4.3 reopens.

Today the chart refuses these sites rather than choosing: `use Foo; foo / 25 ; # / ; die 1;` with an empty scope is refused, `scope`, byte 9, and Kegler's case is refused at byte 51 (my scratch test, matching A1's). M2's marked default replaces a refusal, not a silent choice.

### F6 — RESIDUAL (sequencing) — §5 M1: the module loader lands before the two things it needs

M1 "loads a module with no `.tpm` by parsing it with the chart". Until M3, "a file the chart refuses gets a `Refusal` and no forest, never a partial one" (README, "The forest"), so a module the chart refuses gives no declarations at all, where RD's `readModule(parseRoot(src, r))` reads them off a tree with `Unknown` nodes. Until M2, an accepted module is a forest of readings, and declarations must be read off it. Neither is measured: the corpora grade files, not the modules those files load. M1 should state its exit on measured figures: modules loaded across the corpora, how many the chart refuses that RD reads, and how many imports are lost. This sharpens D7.

### F7 — RESIDUAL — §5 "the `.tpm` parser replaces RD's typed mode" in M1, with RD running until M6

RD builds its own operator and precedence tables from `CORE.tpm` through typed mode (`internal/parse/operators.go:368`, `precedence.go:121`). So in M1 either:
- RD is rewired onto the new parser. Then `internal/parse` imports the chart engine while `internal/chart/grammar`, `lex` and `forest` import `internal/parse` (K8, D9): a Go import cycle until those are moved. Or
- typed mode stays in RD until M6, and two `.tpm` readers run for five milestones.

Say which. Either way add a differential: over every `.tpm` under `internal/parse/declarations` (55 files), the new parser's facts equal `readDeclaration`'s.

### F8 — RESIDUAL (may need perigrin) — §5 "What parses `.tpm`": the dialect's extent

The subject calls `.tpm` "typed Perl". RFC 0001 defines that as "Perl whose declarations carry types" (perigrin), and RD's typed mode accepts all of Perl. A second grammar for all of Perl plus types is perly.y copied and extended: two grammars to keep, and a lexer that needs the builtin classes §6 generates from `CORE.tpm`, which the subject forbids the `.tpm` parser to depend on.

The shipped files do not need it. Across the 55 `.tpm` files under `internal/parse/declarations`, every statement is one of four forms: `sub` (2,920 lines), `multi sub` (381), `package` (55), `our` (27). A grammar for those four is small, needs no operator table, and satisfies the bootstrap rule. But it narrows RFC 0001's sentence, so it is perigrin's to confirm. State the extent in the decision; do not leave it under §9's "the `.tpm` grammar's form".

### F9 — RESIDUAL — §4.2 "a stated limit on 'perl's parse is among the readings'"; §8

The repair is honest, and it narrows a ruling ("Perl's parse present, no bound", 2026-11-28) on the author's word. §8 still states the ruling without the limit. It is the status quo (README "Resolve", Limits), and it does not reach only undecidable code: an XS sub with a `($)` prototype and no `.tpm`, followed by `/`, has a definite perl parse that the forest will not hold. Mark the limit "(my call)", repeat it in §8, and count the lexer-fixed marked sites apart from the resolve-fixed ones in the grading bucket, since only the first can be missing perl's parse.

### F10 — RESIDUAL — §3 G5, G3

Two phrases that read as checks and are not, both raised by D3 and unrepaired; I list them so the next revision's diff can be read against them. "The `psc` latency suite pass on the chart": the suite is benchmarks that report (`internal/psc/latency_bench_test.go`), and `TestLatencyEditBudget`, which spec §6.10.1 says holds the gate, does not exist. G3's 100 ms p99 replaces that spec's 10 ms p99 without naming it. Fixing F3 leaves G3's two figures as the last unmarked numbers in §3.

## Method and what I did not check

- Read the subject and rulings at `e3e9cd8a`, the governing design from `origin/docs/chart-parser-v2-design`, the first-attempt design, RFC 0001's `.tpm` section, and the README passages the subject cites. Code claims checked with `git grep` and `git show` at `e3e9cd8a`.
- One scratch test, `forest.Parse` with an empty scope, in a throwaway worktree at `e3e9cd8a` (removed): `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/chart/forest -run '^TestZZFresh2$' -v`. It covered chalk's 8 extensionless scripts, Kegler's case and one `use`-then-`/` case.
- **Not checked:** no timing was re-measured (§2's speed rows, G3's margin); the ratchet and `make test` were not run; `readings-total`, the 60/35/4.5% split and "RD WRONG 4" are taken from K's reading; the sync test's buildability was not tried; chalk under RD was not re-run; I did not read the other round-2 reports.
