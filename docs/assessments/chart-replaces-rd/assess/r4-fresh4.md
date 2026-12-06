# Round 4 — fresh reader 4 (prefix H)

**Recommendation: accept.** Revision assessed: `0664278b` (revision 4).

I read the subject and the rulings cold, checked the code claims at the revision, then read rounds 1 to 3. The direction is right on all three axes. The D2 repair settles D2 and says nothing false. I hold no blocking finding and promote none. Three residual rows are new.

Blocking: 0. Residual (new): 3 (H1–H3). Promoted: none.

## The three axes, read cold

**1. Codebase: aligned.** Checked with `git show`/`git grep` at `0664278b`:

| Claim | Evidence |
|---|---|
| 8,524 / 8,345 exact, `oracle-wrong` 0, `readings-total` 232,577, 100 collapsed, `tdt-mismatch` 0 | `internal/chart/testdata/ratchet/baseline.txt` (recorded, not re-run) |
| The ratchet hands the chart RD's scope | `internal/chart/cmd/ratchet/oracle.go`: `forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)}` |
| 36 differences: 27 file tests, `do goto dump catch method`, `any all`, `isa`, `not` | `grammar/testdata/core-shape-differences.txt`: 36 entries, those names |
| 122 and 48 entries | non-comment lines of `testdata/tdt/lexer-rooted.txt` and `overrides.txt` |
| 28 node kinds | `internal/parse/parse.go`, the `Kind` block |
| `%left CHRELOP NCRELOP`; perly.y has no conflicts under bison 3.8.2 | `/opt/corpora/perl5/perly.y` line 167; `bison -o /dev/null` on it prints nothing, exit 0 |
| `isa :infix(ISA) :equiv(<)`; `not :prototype($;)` and `not :prefix`; `map`/`grep` have a block and an expression candidate, `any`/`all` only the block one | `internal/parse/declarations/CORE.tpm`. `sort` also has a non-block candidate, so §6's derivation rule classes exactly `any` and `all` as `BLKLSTOP` today |
| `readDeclaration`, `resolver.read`, `moduleFacts`, `perlyPrecedence`, `LevelDifferences`, `LevelsAccountedFor`, `TestCoreShapeDifferences`, `TestIsaPrecedenceMatchesPerl`, `TestCoreDerivedPrecedenceIsPerlops`, `BenchmarkRepairTyping` | each exists where cited |
| README "Not built", "Status: waypoint 2", "Linear lattices only", "What it leaves" (rule 168, state 50), "Scope-decided words" | present and say what the subject says |

**2. Architecture: aligned with every ruling.** Each 2026-12-06 ruling is followed. The two older-in-the-day rulings (".tpm are effectively cached inferences", "derivable from unannotated Perl") read against "inference never feeds a parse" only until the later "Declared, then inferred" ruling is read, which the subject quotes; A5 already asks for the first two to be quoted. The governing design is cited by filename but is not a file at this revision (K12): `git ls-tree 0664278b docs/plans/` has no `2026-10-30-chart-parser-v2-design.md`, so I did not check §10's 3× or rule 2.

**3. Direction: right.** perigrin's words order the move, B, the speed trade, `CORE.tpm` as source and the `.tpm` parser; RD stays until the last milestone; the arbiter is perl throughout.

## Round 3's blocking row

| Row | Settled? | Evidence at `0664278b` |
|---|---|---|
| D2 (narrowed) | **Yes** | G5 now reads "G3 gates the parse; the rest report", which matches G3's own words and `internal/psc/latency_bench_test.go` (eight benchmarks, `b.ReportMetric` only). M6's row names the work: `analyzeEdit` and `damageFromTreeDiff` are in `internal/psc/incremental_analyze.go`, and "re-lowering by damaged sub" is what `lower.Relower`'s comment says it does ("re-lowering only the top-level subs an edit damaged"). All take `*parse.Node`, so the port is real work and now has an owner. |

**Does the repair introduce anything?** Nothing false. Two wording leftovers, H1 and the "Moves" column (below).

## Promotions

None. I weighed four against the blocking test.

- **G1 (start-up of about 7 s in a one-shot process)** is the residual with the largest user-visible effect. It is an omission in the goal rows with an obvious build answer (ship the tables precomputed), not a false statement or a wrong direction. I support "close in the decision"; I did not re-measure it.
- **G2 / D3 / A3 (G3's 50 and 100 ms: unmarked, and looser than the rationale beside them)**: an unmarked call, not a false claim.
- **F5 = A12 = A13 = K15 (how a declaration reaches a lexer that runs before the parse)**: an omission; K's round-3 note (`lexer.Resume` from a checkpoint) shows a route that does not reopen §4.3.
- **K7 (2.75 against the committed 3.4309)**: §2 calls its figures single quiet runs to be re-measured, so it is a measurement beside a record, not a false claim. Worth one clause, since G4's 5× alarm has less room from 3.43 than from 2.75.

## New findings

### H1 — RESIDUAL — §3 G5 against §5 M4: one latency benchmark cannot run on the chart unless M4 is built

**Evidence.** `BenchmarkLatencyDamage` builds its trees with `parse.Repair` and has a `Region` case that times `damageFromRepair` over `root.Damage()`. G5 says "the `psc` latency benchmarks run on it". M4, the only milestone that would give the chart a re-parsed region, is optional, and M6's new clause names "the tree diff" only.

**Grounds.** The same shape as D2 at a fraction of the size: read literally, a goal row needs work the route makes optional. I class it residual, not blocking, because a benchmark of a retired mechanism retires with it, as M5 already says of the RD-comparing ratchet keys, and no reader is misled about the direction.

**Remedy.** In G5: "the `psc` latency benchmarks that do not time Repair run on it". Or leave it to M6's decision by name.

### H2 — RESIDUAL (wording) — header "Follows"

**Evidence.** "The chart README … lists what this decision builds under **Not built**: 'interleaved lexing beyond the `;` toke.c inserts where a scope ends, incremental reparse and convergence, and error recovery'." §4.3 and §7 make interleaved lexing a non-goal, M4 makes incremental reparse optional, and "convergence" appears nowhere else in the subject.

**Grounds.** The sentence contradicts §7 on its face. It is a claim about the decision's own scope, and §4.3 and §7 are explicit, so it does not mislead about the code, the evidence or a ruling.

**Remedy.** "Of what the README lists under **Not built**, this decision builds error recovery, and incremental reparse if G3 needs it; interleaved lexing stays unbuilt (§4.3)."

### H3 — RESIDUAL (trivial)

- M6's "Moves" column still reads G6 alone, though the row now delivers G5's editor half and is where G2 and G3 are met on the real path. §3 says a milestone "is judged by which rows it moves", so the column matters.
- M6's clause omits `damageFromRepair`, `analyzeEdit`'s other damage source. It belongs to M4 if M4 is built; say so there.
- §6's derivation rule says "starts with a block". `CORE.tpm` spells that two ways: `Code &block` (`map`, `grep`, `sort`) and `Code \&block` (`any`, `all`). The generator must read both as a block; M1's issue.

## Residual rows from rounds 1 to 3

All stand as their raisers left them; I add evidence to none beyond the table above. The ones I would close in the decision text before refinement, in order of weight: G1 (start-up), F5/A12/A13/K15 (declarations reaching the lexer), G2/D3/A3 (G3's figures marked "(my call)"), A2 (supersessions named).

## Method and what I did not check

- Read the subject and the rulings section at `0664278b`, then checked symbols, counts and README passages with `git show` and `git grep`. Ran `bison -o /dev/null` on the pinned perly.y. Then read the round-1 to round-3 reports. Round-4 reports by other participants were in the directory when I searched it; a grep showed me one-line fragments of them (the "Moves" column point), and I did not read them.
- **Not checked:** no test, ratchet or benchmark was run. Every timing in §2, the chalk rows, the 636,371-token width split, the 1.18 figure, fresh3's start-up and keystroke measurements, and perl's behaviour on `isa` and `any` are taken from the subject or earlier reports. The governing design was not read (not in the tree). `make test` was not run; nothing changed outside this report.
