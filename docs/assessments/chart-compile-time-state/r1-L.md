**Recommendation: modify** — revision c47575d420e36e0b43620d65d37571502dbbdd06

Participant L (loader codebase), round 1. I read the subject at `c47575d4` (worktree HEAD, the file's last commit). I read the loader on origin/pu at `c6909bfa` and eb32's branch at `fbe43440`, with its uncommitted work read only. I read the bodies of PRs #780, #781 and #783, and issues `01a27252-eb47`, `-eb70` and `-ebd4` through `git zhi issue show`.

The direction is right. Per-entry known/unknown/absent, with provenance and a seal, fits what the review gates kept finding. Two things stop it as written. First, it claims to replace a module-wide surface that an accepted decision keeps alive until C. Second, its central benefit ("a route the loader does not model lands as unknown by default") is not delivered by the mechanism §3.2 specifies.

## L1 — BLOCKING — §3.2, §3.5, §4, §5 (anti-goals)

**Claim.** §3.2: "This replaces the module-wide `Dynamic` and `Opaque`." §3.5 lists only `Result`'s exported shape as kept. §4: "no change to any test's result", and the state "replaces records rather than adding a layer". The anti-goal is "A second table of the same facts kept beside the state."

**What the code says.** `load.Facts` and `load.ModuleFacts` are exported. Two places outside `Result` pin the module-wide flags:

- `internal/parse/loader_differential_test.go` (`TestLoaderMatchesRDModuleFacts`). It diffs `ModuleFacts` against RD's `moduleFacts` over every module RD loads for the three corpora, with `f.flags(c.Opaque, c.Dynamic, ...)`, `f.names("package", c.Packages)`, `f.names("glob", c.Globs)` and `Protos` keyed bare, as RD keys nothing by package. `internal/chart/load/testdata/rd-differences.txt` carries a `dynamic` line, and its header says "a listed one the run does not produce fails the test". The design §6 keeps "the RD differentials in `make test`" until C, and perigrin's ruling "Move it into internal/parse (Recommended)" put it there. So throughout A, `ModuleFacts` must keep producing RD-shaped, per-module `Opaque` and `Dynamic`.
- In-package tests: `TestLoaderModuleBeginUnreadMakesItDynamic` (`begin_test.go`) asserts `ModuleFacts("R", dir)`'s `f.Dynamic`. The `noGaps` helper (`hints_test.go`) accepts only `Unread` reasons containing "may define subs in its caller", which is `Dynamic`'s text in `session.use` (`exports.go`).
- eb47's own criterion is `TestLoaderOldSeparatorGlobIsDynamic` ("makes M dynamic as `*M::import` does").

**Consequence if it ships.** The restructuring issue cannot both "replace" `Dynamic`/`Opaque` and keep every test's result. It will either keep `Facts` filled beside the state, which hits the anti-goal and is the "second structure during migration" risk, or change the RD differential, which goes against a ruling and §4's stop. §5's goal "No module-wide 'may define subs'" changes `noGaps`, the `Dynamic` test and eb47's criterion, and no issue or protocol is named for that.

**Fix.** Add `Facts`/`ModuleFacts` to §3.5 as an exported projection read from the state, kept RD-shaped until the RD differentials retire at C. A projection computed from the state is not a table kept beside it; say so. Name the issue where `Result`'s module-wide gap text becomes per-entry (eb47's re-read, presumably), and give it the behaviour-change protocol eb70 already uses, with the tests above on its "tests this change moves" list.

## L2 — BLOCKING — §1.3/§2 (approach 2) against §3.2

**Claim.** §2: "A route the loader does not model then lands as unknown by default instead of as nothing." §3.2: "An effect the loader cannot evaluate writes unknown … a computed glob name; a call through a variable; a string `eval`; a guard the loader cannot decide; a helper it cannot read."

**What the code says.** §3.2's list is again a list of routes, recognised and then found unevaluable. The misses in §1.3 were statements the scanner never recognised as effects at all. Before eb32's round 1, `*$n = sub {1}` was not seen as a glob; eb32 now finds globs through the forest's `star` symbol (`forestReader.globs`). #783 still says "Top-level string `eval`, guarded `require`, and accessor generators called at load time are still passed over with no gap." A module top level's `__PACKAGE__->mk_accessors(...)`, `has x => ...`, or any call into another package's sub is none of §3.2's five items. "A helper it cannot read" covers it only if every unevaluated call counts as a helper.

**Consequence if it ships.** The state becomes a new record with the old failure: anything the evaluator does not classify still writes nothing. That is exactly §1.2's diagnosis ("A route the scanner does not recognise changes nothing").

**Fix.** State the closed-world rule in §3.2. Every statement perl runs at compile time must be evaluated or must write unknown to the stashes it may reach (all of them where unbounded). That covers `BEGIN` bodies, a loaded module's top level, and `import` and the helpers it calls. It includes any sub or method call the loader does not evaluate. Name the statement forms known to write nothing (`my`/lexical assignment, `1;`, a `package` statement, ...) as the evaluated exceptions. §6's first question then becomes the real one: how often that rule degrades to "whole stash" on chalk and T1.

## L3 — residual — §4 (size of the restructuring issue)

**Claim.** "An issue ahead of eb47 that introduces the state and moves eadc's, eb21's and eb32's facts onto it with no change to any test's result."

**Evidence.** At eb32's tip the loader has 3,790 non-test lines. The move touches `begin.go` (1,000), `exports.go` (693), `hints.go` (687), `forest.go` (472) and `load.go` (436), which is 3,288 lines or 87%. Only `scan.go` and `builtins.go` are untouched. Those five files reference `Facts` and `facts` about 140 times and `fileScope` about 60 times; `session.read`, `written`, `lib` and `partial` add 19 more. For comparison, eb32 was +711/−59 over 7 files and took two review rounds.

On the other side, the in-package tests are black-box over `Result`. Of about 94 `Test` functions, only one reads `ModuleFacts().Dynamic`. So "no test changes result" can pass, but as a net it is weak: the three gates found ten holes that the tests did not pin. The strong preservation nets are the RD differential (L1) and `make chart-ratchet`'s baseline. The criterion should name both.

**Suggestion.** Split the move. Stashes and `%INC` go first. Hints follow, or stay, per §6's second question. That is for refinement, not this amendment.

## L4 — residual — §4 ("Speed") and §3.3/§3.6

**Claim.** "The state replaces records rather than adding a layer, so no extra cost is expected."

**Evidence.**

- Through A it is a layer added. The `Facts` projection stays (L1).
- §3.3's "read from the state at a position" needs either versioned entries or snapshots, and that is new work. Today `Result`'s `Decls`, `Unread` and `Hints` are already the position-stamped log of writes, which is what a read at a position folds. §3.6 leaves the structure open, which is right.
- G7 has no headroom. `a-start.md` puts G7 medians at 94.6–108.7 ms before any A work, with 3 of 6 over 100 ms. eb32's tagging is projected to add up to 4.5 ms, giving 99.1–113.2 ms. One `load.Load` is 34.1 ms of the total.
- The re-time issue is blocked by eb70, so a breach would surface only after eb47 and eb70 are built on the state.

**Suggestion.** The move issue records in-process `load.Load` time on the G7 module before and after. `cmd/g7` already prints `stage import load … ms`. It stops to perigrin on a material rise, without waiting for the re-time issue. "G7 at re-time" stands as ruled.

## L5 — residual — §1.2 (hints row) and §3.1

**Claim.** The hint state is "held as `tags` and `loadTags` per module"; under §3.1 it "is held here rather than in each module's `tags`."

**Evidence.** In `hints.go`, `tags` (`calls`, `gaps`, `lexical`) is the loader's reading of a module's `import` code. It is a function of the use list, resolved per use by `hintsOf` with flags and transitive calls. `loadTags` is the same reading of the module's top level. These are effects, not state. The hint scope as state is already `fileScope.hints` → `Result.Hints`, stamped with position.

**Consequence.** An issue that reads §3.1 literally would try to delete what is the evaluator's model of `import`. Under §3.1's own terms, `tags` is the value of the stash's `import` entry. Say so.

## L6 — residual — §1.3 ("Every blocking finding … has this one shape")

The rows I could check against the PR records are accurate:

- #780: round 1 export-list mentions; round 2 `*M::EXPORT` and `*M::import`.
- #781: round 1 items 1, 2 and 3.
- #783: round 1 items 1, 2, 3 and 5.

The PR records also show review-round fixes that are not of that shape:

- #780 round 1: the install-hint wording for one-character module names.
- #780 round 2: `Q'R` read as `Q::R`.
- #781 round 1 item 5: nested quotes in `:hint`.
- #783 round 1 item 4: phaser blocks recorded as subs. That is a wrong fact from over-recognition, which a state model does nothing about.

I could not find the gate reports themselves, so whether each of these was graded blocking is unverified. "Every" needs either support or to become "the findings below".

"Of the review gaps still open, all three are routes" understates the open set. #783 sends items 6–7 (string `eval`, `require` by path, guarded or `eval {}` `require`) "to eb47 and the amendment", and eb32's finding 6 is now §6's last bullet.

## L7 — residual — §2 (approach 1) and §4 (re-scoping)

"A's remaining loader issues (eb47, eb70, ebd4) each add a slice beside the others." Only eb47 is a loader issue:

- eb70 changes `internal/chart/forest/resolve.go` and reads `Result` through `forest.Scope` (`cmd/ratchet/scope.go`).
- ebd4 is `internal/infer`, with `internal/chart/load/` "(read only)".

Neither adds a loader record, and with `Result` kept neither needs re-reading for the state. The open question for ebd4 is different: its "per-module analysis it can index" may want `ModuleFacts`, or the state itself, exported. That touches L1.

## L8 — residual — §1.2 (`%INC` row) and §1.2 (stashes row)

- The `%INC` row: `session.read` is the session's module cache, not `%INC`. It also holds modules not located (`facts == nil` with a reason), modules read only through `ModuleFacts`, and per-entry flags (`loaded`, and eb32's `ran`). `%INC` proper is the located entries plus `session.written`. Close enough for a "held as" table, but the move issue should not map `read` to `%INC` one to one.
- The stashes row: eb32 already holds subs per package. `Facts.Subs` is keyed by qualified name; `Result.Defined` and `subGaps` carry gaps transitively. But it adds `Subs` beside `Protos` and `Globs`, and `importsFrom` reads `Subs[qualified(module, name)]` and falls back to `Protos`. That overlap is the first thing the move collapses.

## L9 — residual — header and §3.5 ("does not change what the loader detects") against §5

§5's goals and the §1.3 corpus add gaps (`Unread`) where today there are none, and replace module-wide gap text. Facts detected may be unchanged; the diagnostics are not. Reword. §3.3's "`ProjectIndex`" is future (ebd4); `internal/infer` does not import `chart/load` on pu. Callers of `Result` outside `load/` on pu: `cmd/g7` (`Decls`, `Operators`, `Loaded`), `cmd/ratchet` (`Decls`, `Operators`, `Refused`, `Unread`, `Skipped`), `grammar/plugop_test.go` and the parse differential (`ModuleFacts`). `psc` and `infer` have none.
