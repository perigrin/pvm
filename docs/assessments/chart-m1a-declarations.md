<!-- ABOUTME: Minute of the crochet:assess session on M1a, the chart reading its own declarations: the `.tpm` parser, tables from `CORE.tpm`, and the chart's own imports and loader. -->
<!-- ABOUTME: Covers rounds 1 to 4 and revisions f1c03773 to 64420d21, including the reopening after round 3's fixed point, ending in a fixed point at round 4: outcome, blocking findings and repairs, rulings, the spike, and the residual list for refinement. -->

## Assessment: M1a, the chart reads its own declarations

**Recommendation: accept**, at revision `64420d21`. This is the fixed point of round 4: all six participants recommended accept, and no blocking finding was held or raised.

- **Subject:** `docs/plans/2026-12-06-chart-m1a-declarations-design.md`
- **Briefs and every participant's report, by round:** `chart-m1a-declarations/assess/`
- **Spike evidence:** `chart-m1a-declarations/spike/` (`report.md` first)
- **Revision 1** was `f1c03773`. That commit recorded perigrin's approval before assessment; the design text is the one committed at `542deb4d`.

Round 3 also reached a fixed point, on revision 3 (`8f4504fa`), and it was not recorded as the outcome. perigrin then reopened §4.2's approach, a spike was run, and revision 4 went to round 4 as a direction change. See "Rounds".

## The three axes, as the participants found them

1. **Codebase.** Revision 1 made two false claims, one about perl's reading of `foo / 25` (K1) and one about the lexer's bareword-operator list (K2), and kept two `CORE.tpm`-declared tokens in the grammar (A1). All were repaired. At round 4 every code claim in the new §4.2 held: the lexer reads a term after any undeclared word (`expect.go`), `recognize` accepts a branching stream (`TestRecognizeToyLatticeRejoin`), and `forest.build`, `Narrow`, resolve and `ChartRefusal` read a linear stream (`TestForestLinearLatticesOnly`). Codebase reran the spike and its counts reproduced (codebase, round 4). The `.tpm` counts and the 8,524 figure were reproduced independently by several participants.
2. **Architecture.** No conflict with a ruling in force. Every quote of perigrin matches `rulings.md` word for word (architecture, every round; at round 4, both new quotes). Revision 4 names the umbrella §4.2 limit it lifts and the README's "Linear lattices only". It is not interleaved lexing: the lexer still runs up front and asks the parser nothing (architecture, fresh2, fresh3, codebase, round 4). What it leaves unnamed is residual: the README's set-1626 claim and other facts that hold only on linear lattices, and the umbrella's "Declarations must reach the lexer as well as resolve" (A13, A16, F12, H4, H7, D25).
3. **Direction.** The right first step. With an empty scope the chart scores 2,967 exact against 8,524 with RD's scope, so the loader carries 5,557 sites (codebase, direction, round 1). Branch-then-decide removes the pause API the shared lexer would have needed (K5). It also keeps perl's reading where a declaration cannot be known (direction, round 4). The spike is enough for the direction and not for the size (D21). Four participants found M1a large with the branching work in it (D22, F12, G15, H8). §3's bar has no line that measures branching (D23, F9, G12, H3).

## Participants

All six ran on `fable`, the model assess calls for.

| Participant | Prefix | Rounds | Final recommendation |
|---|---|---|---|
| codebase | K | 1–4 | accept |
| architecture | A | 1–4 | accept |
| direction (ran `paad:pushback`'s lenses inline; the skill is interactive) | D | 1–4 | accept |
| fresh2 | F | 2–4 | accept |
| fresh3 | G | 3–4 | accept |
| fresh4 | H | 4 | accept |

No participant authored the subject. The orchestrating session wrote the design and every revision, through dialogue with perigrin. This minute was drafted by a separate agent, which judged nothing.

## Rounds

| Round | Revision | Recommendations | Blocking raised or promoted | Repair or ruling |
|---|---|---|---|---|
| 1 | `f1c03773` | 3 × modify | K1: §4.2's `foo / 25` example was false. K2: library infix words do not go through the bareword-operator list. A1: `,` and `++`/`--` kept in the grammar though `CORE.tpm` declares them. D1: the compile-order lexer and the file-wide scope trip §6's anti-goal | perigrin ruled imports positional (below). `39ba09a6` |
| 2 | `39ba09a6` | 2 accept (A, D), 2 modify (K, F) | K6 = F1, promoted by codebase and fresh2: an import had a position only through `use`, and most of the bar's facts arrive by `BEGIN { require … }` | perigrin ruled on G7, the fix-up pass and `require` (below). `8f4504fa` |
| 3 | `8f4504fa` | 5 × accept | none | **A fixed point, not recorded as the outcome.** perigrin judged the choice it rested on "a false dichotomy"; a throwaway spike was run; perigrin ruled "Adopt branching + fix-up (Recommended)". `64420d21`, a direction change in §4.2, not a repair |
| 4 | `64420d21` | **6 × accept** | none | none |

`39ba09a6` answered round 1's blocking rows by applying the positional ruling. `8f4504fa` answered K6 = F1. It also applied perigrin's G7 ruling, which answered residual K3, and recorded the declined fix-up pass. `64420d21` replaced §4.2 by ruling. Round 4's brief asked each participant to judge §4.2 afresh, along with everything that depends on it.

## Blocking ledger

| Id | Raiser | Round | Section | Consequence | Evidence | Status | Answered in |
|---|---|---|---|---|---|---|---|
| K1 | codebase | 1 | §4.2 | False claim about perl, with no version; misstated what the lexer needs | perl 5.42.0 `-MO=Deparse,-p`: undeclared and `sub foo();` read division, `sub foo;` and `sub foo($);` a pattern; the lexer holds `subs` and `constSubs`, not prototypes | settled | `39ba09a6` |
| K2 | codebase | 1 | §5.4 | False claim about what the list does; used as written, tokens move away from perl | `lexer.barewordOps` is for `=>`-like operators; `TokenizeBarewords` with `plus` turns `s plus 2` from a substitution into words | settled | `39ba09a6` |
| A1 | architecture | 1 | §5.3 | Two sources for one level, against "I want CORE.tpm to be the source of truth", umbrella §6 and M1a's own anti-goal | `CORE.tpm` line 1098 (`,`), lines 1141–1144 (`++`, `--`) | settled | `39ba09a6` |
| D1 (= A3, residual) | direction | 1 | §4.2, §5.5, §6 | A call before its `use`: the import reaches resolve and not the lexer, by construction | `forest/resolve.go` "shortcut: imports are file-wide"; README "File-wide for now"; umbrella §7 non-goal | settled, by perigrin's ruling | `39ba09a6` |
| K6 = F1 | codebase, fresh2 (promoted) | 2 | §1, §3, §4.2, §5.5, §6 | The bar and the anti-goal could not both hold, and §3 could neither close nor stop | Codebase: run-time `require` giving nothing takes exact from 8,524 to 8,416 (regex selection). Fresh2: up to 4,656 of 8,524 sites sit in files whose facts arrive by `BEGIN { require './test.pl' }` | settled, by perigrin's ruling | `8f4504fa` |

## Rulings made during the session

Recorded at the end of `docs/assessments/chart-precedence-v2/rulings.md`, under "2026-12-06: M1a, declarations". The entries above these in that section were made before assessment and are quoted in the design. These were made during the session, verbatim:

- **Imports positional, not file-wide** (M1a assessment round 1, D1): asked whether to keep the 2026-11-10 "File-wide for now" shortcut and narrow M1a's anti-goal, or make the chart's imports positional, perigrin: "Lift file-wide: positional (Recommended)". The chart's import records where its `use` is and resolve honours it, as the lexer does under ruling A. This lifts the 2026-11-10 shortcut and the umbrella's non-goal that kept it.
- **Build-time work for G7:** "We can do an offline pass to embed the G7 tables rather than doing it at startup … ultimately it would be done during compilation". Everything that depends only on the grammar and `CORE.tpm`, the tables and what `recognize.New` derives from them, is computed at build time and embedded.
- **A fix-up pass considered:** perigrin proposed "we are just building a cst not a IR (yet) so we can do a fix up pass after everything is loaded to make sure the CST metadata is correct after each use". Asked to choose between that fix-up (with or without re-lexing where an import flips segmentation) and ruling A, perigrin: "Keep A (pause at each use)".
- **Where a `require` takes effect** (M1a assessment round 2, K6 = F1): "As perl compiles (Recommended)", to: a fact applies from the end of the statement or `BEGIN` block that brings it in at compile time, and the pause falls there; a run-time `require` gives nothing, as perl's compiler sees it; if the bar falls for that reason alone, it is re-based on those sites, each listed.
- **A branching token stream, decided after loading** (after M1a assessment round 3): perigrin, on the choice between pausing the lexer and a fix-up pass: "This decision feels like it was a false dichotomy … and that maybe we are allowing the current lexer implementation steer us into a local maximum". A throwaway spike was run ("Yes run the spike"; report in the M1a assessment's `spike/`). Then, asked whether M1a should have the chart lexer emit both readings at name-dependent points and a fix-up pass after loading pick the branch by positional declarations, replacing ruling A: "Adopt branching + fix-up (Recommended)". This supersedes "Keep A (pause at each use)" and ruling A.

Architecture notes (round 4) that the first entry's closing gloss, "as the lexer does under ruling A", is the record's wording, not perigrin's, and is now stale. The design does not repeat it (A16).

## The spike

Throwaway, against `100d59c8`, measuring a branching token lattice (`spike/report.md`). With every undeclared word flipped to "empty prototype", the lexer forked at 259 points in 1,337,093 tokens, 0.19 per thousand, none in chalk. The constructs were `&` 122, `{` 51, `<<` 30, `/` 14, `<` 9 and `%` 2. `recognize.Recognize` accepted the branched stream unchanged. Recognition cost was within noise on aggregates, 1.14 on perl.git's forked files and up to 5.1 on one heredoc file. Both branches parsed at 194 of 228 tested points, so a branch defers the declaration question rather than answering it. Its own "not checked" list included the forks themselves, which came from diffing two whole-file lexes, plus the excluded constructs, perl run on no site, and the forest stages, which were read and not run. Codebase reran it at round 4 and the counts reproduced. Fresh3, fresh4, direction and codebase found that its toggle is not perl's rule for `{` (G11, H1, D20, K16).

## Residuals for refinement

None of these is blocking. Each is answered in refinement or chain-review. The decision is not edited for them. The full text of each is in its raiser's report. The list is every residual still standing at round 4.

**Settle before refinement decomposes**, as the participants marked them:

- **G11, H1, K16, F8, D20: the undeclared reading is per construct, and `{` does not follow the empty-prototype rule.** On perl 5.42.0, for `&`, `/`, `<`, `%` and `<<` an undeclared word reads as `sub foo();` does, with an operator following. For `{` an undeclared word reads a block, the indirect-object form, under the `indirect` feature, and a syntax error without it. `()` refuses it. A declared sub gives a hash, or a block under a leading `&`. Today's lexer already reads perl's block there. The fix-up needs the features in force as well as the declarations. D20 is not marked to settle before.
- **G12, H3, F9: the undeclared default's effect on the bar.** Revision 4 flips the default from term to operator. A site kept both ways has two readings and is not `oracle-exact`. A site whose fact the loader misses silently gets a reading perl does not have. §3 re-bases only for run-time `require` and stops only for a refused module. G12 widens G2 (round 3, also marked to settle before).
- **A15, H2: where "no declaration in force" ends and "cannot be known" begins.** After a `use` whose exports were not read (not found, refused, opaque, dynamic), a following word is not provably undeclared. 122 of the 259 sites are `is &my…(…)` in `op/coreamp.t`, with `is` from `BEGIN { require './test.pl' }` (H2). K8 adds the same point.
- **A13, F12, H4: linear-only claims not on §4.2's list.** These are the README's set-1626 claim ("holds on linear lattices"), the recognizer's lookahead union at a fork, the slipper's `;`, `internal/chart/lex`'s neighbour-reading classes and the tdt alignment. H4 gives a static argument that the six constructs' unions are safe; it is not a test.
- **D21: the spike sizes recognition and nothing else.** The first issue is a census with the real toggles, a state-equal rejoin and perl's segmentation beside each point. It carries a stop that goes to perigrin if the count or the forest's cost leaves the spike's range.
- **D22, F12: the branching work is separable, and M1a is too large with it.** Two chains or two decisions; the split is perigrin's to confirm. D22 also offers a smaller form: prune decidable points on the token stream before recognition. G15 and H8 make the same sizing point, unmarked.
- **A2 = K4: every `CORE.tpm` edit the generator needs panics RD unless RD's reader changes in the same commit.** It adds work in `internal/parse/operators.go` and the shared typed lexer, and a second RFC 0001 amendment.
- **F4: the lexer's hand-kept builtin tables** (`niladic`, `unidor`, `xterm`, `blockTaking`, `handleTakers`) sit inside the anti-goal on hand-kept tables, which names no package.
- **D2 with D3, D4 with D6, and D9**, as direction marked them in round 3: put the loader before the tables; judge the lexer change on its own; state the bar per site, under a named command; add a general stop for any cause that leaves the bar unmet.

**The branching stream and the fix-up:**

- **K15:** more readers are linear than §4.2's five, chiefly `forest/facts.go:SubjectFacts`, which is the oracle's answer, and `lex.Map`.
- **K17:** the spike did not fork the lexer. `State.Equal` alone is not a rejoin test, because scanners read tokens behind the cursor. Bound branch length.
- **K18, H6, F10:** the branch set comes from one toggle on three corpora, not from toke.c. A full field comparison gives 287 sites. Undeclared words before `*`, `.5`, `x`, `//`, `-e`, `[` and `<$fh>`, and before a handle slot, are also decided by the name.
- **H5, F11, G14, D24:** a `use`, a `sub` or a pragma can sit inside a branch. The fix-up runs in compile order, and a declaration on a discarded branch does not apply. Nesting is unstated, and one perl.git site never rejoined. Do the file's own declarations still decide in the lexer?
- **A14, G13, D25 (first half):** the fix-up is resolve's lookup applied to branches, not a second port of `yyl_just_a_word`. The mark arrives in M1a; say what it is in M1a and what M2 still owns. Say what M1b's `lower` meets at a marked site.
- **D23:** the two new anti-goals have no check. Use the tdt keys: count branch points, have perl's segmentation equal the kept branch with 0 misses, count marked points, and keep `lexer-rooted.txt` from growing.
- **F13, G16:** "files that branch cost 9 to 14% more" covers aggregates and recognition only; single files reach 5×. "Lifts the limit for lexer-fixed sites" holds only where a declaration decides the site.
- **A16, H7, D25 (second half):** texts superseded without being named. These are the umbrella's "Declarations must reach the lexer as well as resolve", a clause that branching is not interleaved lexing, the umbrella's option-1 wording, the README's linearity passages, and module-enabled features and keywords.

**The position rule and the loader:**

- **K8:** what RD's loader does that §5.4 omits: unknown-not-guessed for opaque, dynamic and XS modules, `use builtin`, `BEGIN` effects, inherited and custom `import`, search order, cycles, `use if`. At round 4 the fix-up must tell "cannot be known" from "not declared".
- **A12 = D19:** "a run-time `require` gives nothing" holds of the file being parsed, not of a module loaded at compile time.
- **G3:** a guarded `require` in `BEGIN` is unknown, not given. §4.2 now keeps both readings there; §5.5's predicate should point to it.
- **G4:** a fact's position includes the package in force.
- **F7:** which `BEGIN` forms are read. The mid-lex half is moot.
- **F5 = K12 = A10:** which README passages and pinned tests change when "File-wide for now" lifts, and whether a library operator ends at a block's `}`.
- **F6:** the run-time `require` re-base is sized by regexes that disagree: about 108 sites (codebase) against 0 (fresh2). Decide run-time against `BEGIN` from a tree.
- **D18:** each re-based site carries its bucket and cause, and the list goes to M2.
- **A4, remainder:** the loader must know the file's `use` and `BEGIN` statements before the fix-up. Either the caller scans first or the entry point splits.
- **K7:** the fact list and §5.2's differential omit exports, tags, prototypes, declared syntax and shapes, and the chart needs its own level order.
- **K10:** the ratchet builds scope in two places that already differ.
- **K11:** chalk's import set depends on whether a perl is resolved.
- **D11:** "nothing is cached" needs a scope: per parse, per process.
- **D13:** a `.tpm` outside the declarations subset is refused and listed, never read in part.
- **D14:** the chart's other calls into `internal/parse` belong on G6's list.

**The exit and its measures:**

- **G1:** §6's first anti-goal contradicts §3's re-base. Word it "below §3's bar".
- **G2:** the re-base and the stop cover one of the losses position causes. Widened by G12.
- **D4, D6, D7, D8:** the bar per site, in one run, by a named command and keys; "verdicts unchanged" by a byte comparison of the generated tables; a committed home for each "listed".
- **D3:** the bar does not measure the lexer change. Its remedy is now D23.
- **D9:** no stop for causes other than a refused module. D21 adds one.
- **D12:** what RD's consumers are owed. The check is identical tokens with the opt-in mode off.
- **D5:** G7's module, machine and command are not fixed.
- **A8:** M1a bounds the chart's share of G7; it does not meet G7.
- **A7:** the drift check gates nothing outside the ratchet, and the anti-goal names only `grammar.Generate`.
- **K13, G6:** 9 ms is the file read, not the load. The loader, the embedded judgement and its drift check are new work.

**Tables, `CORE.tpm` and wording:**

- **G5:** `<=>` is `ORDERING` with `:equiv(==)`, not `EQUALITY`.
- **K9:** two engine parts the `.tpm` grammar must step round: `refuseCitations`, and `lex.Map`'s `typedClass` after `our`.
- **D10:** M1a's scope. Stronger at round 4; see D22.
- **A5:** RD keeping its `.tpm` reader until M6 narrows the umbrella's M1 row, unmarked.
- **A6:** the paths outside `internal/chart` for README Isolation §11, now including the lexer's branching mode.
- **A9:** "permanently" is unmarked; "changes first" is attributed to `CLAUDE.md`; there is no stop if the table swap moves verdicts.

**Moot or answered at round 4:** K5 (nothing pauses; K17 takes its place). A11 and D16 (the anti-goal they concerned is replaced). D17, F2 and F3 (withdrawn, answered by §4.2). Most of A4, and the mid-lex half of F7.

**Released earlier:** K1, K2, A1, D1 (and with it A3) at round 2; K6 = F1 and D15 at round 3. K3 was withdrawn at round 3, answered by the G7 ruling. K14 was folded into K8.

## What no participant re-measured

- `make test` and the full ratchet: run by nobody. Only the ratchet's `oracle` step and targeted tests ran, in rounds 1 and 2.
- At revision 4: no test or ratchet run in the tree. Codebase reran the spike's three steps at `100d59c8` and one count at `64420d21`. The other round-4 evidence is perl one-liners.
- Any forest stage on a branching stream: `forest.build`, `Narrow`, resolve, `ChartRefusal` and the readings count. Leo and allocations on branches. Tried by nobody.
- Whether set 1626 can be reached on a branching lattice: H4's argument is static.
- perl on the spike's 259 sites themselves. Every perl table in round 4 uses constructed cases.
- The constructs the spike excluded, through the lexer. Fresh2 and fresh4 ran some of them under perl only.
- Whether marked sites, the flipped default, or positional imports before their statement cost any `oracle-exact` site: no loader or fix-up exists. The chart's own-scope figure is unmeasured.
- The true size of the run-time `require` re-base: two regex estimates, which disagree.
- A serialised form of what `recognize.New` derives, and a binary table load. Only the text parse (44 ms) was timed.
- A real `.tpm` fact reader: the round-1 toy recognised and built forests and extracted nothing.
- perl's behaviour for a glob or sub in `BEGIN`, and for a loaded module's top-level `require`, was reasoned, not run.
- The governing design, `2026-10-30-chart-parser-v2-design.md`: not in the tree, and not read by architecture or fresh4.
- Every timing quoted above is one machine and one session, shared with other participants.

## Outcome

**Accepted**, at the fixed point of round 4, revision `64420d21`. Refinement records the acceptance and carries the residuals above.
