<!-- ABOUTME: Minute of the crochet:chain-review session on the two M1a milestones, chart-m1a-declarations and chart-m1a-branching, ending in a fixed point at round 7. -->
<!-- ABOUTME: Ledger of every finding (15 distinct blocking, with aliases, and the residuals), the rounds, the departures from the skill, and the residuals execute carries. -->

## Chain review: chart-m1a-declarations and chart-m1a-branching

**Outcome: fixed point at round 7.** No finding is both blocking and held. Round 7 raised none, and no participant promoted a residual. The two round-7 reports, K (resumed) and M (fresh), each recommend accept. Every earlier blocking finding carries a release by its own raiser (ledger below).

This minute was drafted from the reports after round 7. The drafter judges nothing. No participant has read the minute, so the outcome is read from the round-7 reports and not from a confirmation of this text.

- **Subject:** the two milestones `chart-m1a-declarations` (22 issues) and `chart-m1a-branching` (14 issues), under one decision, `docs/plans/2026-12-06-chart-m1a-declarations-design.md`, revision 4 (`64420d21`). perigrin's ruling "Two milestones, one decision" split the chain. Dependencies cross the milestones: no declarations issue depends on a branching issue, and the branching fix-up (B7) waits for the declarations close (C4).
- **Briefs, reports, repair diffs and dry-runs:** `chart-m1a-declarations/chain-review/` (`brief-r1..r7`, `r<round>-*.md`, `r1..r6-repair.diff`, `dryrun-*`).
- **Key map** (as the participants derived it): O1 `01a24d84-aacf`; A1 to A17 `01a24d84-bc40` to `-be15` in id order; C1 to C4 `01a24dbb-0068`, `-008b`, `-00a1`, `-00c0`; B1 to B9 `01a24d84-be2e` to `-bf19`; F1 to F5 `01a24d84-bf39` to `-bfb8`. Short ids below are the last four hex digits.
- **Revision.** The chain lives in `refs/zhi`, so a revision here is the worktree HEAD at which a round was read, with the repair diff that preceded it. Round 1 `3ae855b5`, round 2 `d07bf9af`, round 3 `e2cd8588`, round 4 `60ce774f`, round 5 `8eb2c12f`, round 6 `d6b52fb2`, round 7 `d6b52fb2` plus later docs commits (M read `b3c6403e`). The decision and the code (`100d59c8`) did not change.

## Participants

| Participant | Prefix | Model | Rounds | Final recommendation |
|---|---|---|---|---|
| alignment (coverage lens) | L | opus | 1 to 5 | accept (round 5) |
| pushback (plan-quality lens) | P | opus | 1 to 5 | accept (round 5) |
| fresh | F | opus | 2 to 5 | accept (round 5) |
| fresh | G | opus | 3 to 5 | accept (round 5) |
| fresh | H | opus | 4 to 5 | accept (round 5) |
| fresh | J | sonnet | 5 to 6 | accept (round 6) |
| fresh | K | sonnet | 6 to 7 | accept (round 7) |
| fresh | M | sonnet | 7 | accept (round 7) |

The orchestrating session wrote the chain's decision and directed its refinement, and holds no view here. Every repair between rounds answered named blocking findings only. A repair agent made them: opus after rounds 1 to 3, sonnet after rounds 4 and 6. The orchestrating session itself made the round-5 repair, for J1.

## Departures from the skill

- **Round 4 was interrupted by an API rate limit.** Its participants were resumed after it. P's, G's and H's reports say they kept the round lean: P did not re-run the extracted commands or re-read the round-3 residual rows in full; G did not re-walk every issue.
- **From round 5, at perigrin's request to lower usage ("Continue but let's lower our fable usage"), new participants and repairs ran on sonnet rather than opus.** J, K and M are sonnet. L, P, F, G and H, resumed, stayed on opus. The two models therefore did not judge the same text with the same rigour. Round 5 is the last round with the opus participants.
- **Rounds 6 and 7 resumed only the participant holding a finding, plus one fresh reader.** The change between rounds touched only A8 (round 6) or only criterion lines in six issues and one step line (round 7). L, P, F, G and H's round-5 accept stands on everything else, and they were not re-asked. J, whose finding round 6 settled, was likewise not resumed in round 7. Nothing in rounds 6 and 7 re-ran the opus participants' checks on the unchanged text.
- **The session ran 7 of the 8-round bound and was still raising blocking findings after round 3** (rounds 4, 5 and 6 each raised one distinct finding). It converged with one round to spare, and not by a wide margin.
- **Round 7 had no repair.** The round-6 repair is the last change to the chain.

## Rounds

| Round | Revision | Participants and recommendations | Blocking ids raised or promoted | Repair that followed |
|---|---|---|---|---|
| 1 | `3ae855b5` | L modify (5 blocking, 13 residual), P modify (5, 10) | L1 to L5, P1 to P5 (6 distinct) | `r1-repair.diff` |
| 2 | `d07bf9af` | L modify (2), P modify (2), F modify (2) | L19, L20, P16, F1, F2; P6 promoted from a round-1 residual | `r2-repair.diff` |
| 3 | `e2cd8588` | L modify (L20 held), P modify (1), F modify (1), G modify (2) | P19, F17, G1 (the L20 defect, newly caused), G2 | `r3-repair.diff` |
| 4 | `60ce774f` | L accept, P modify, F accept, G modify, H modify | P20, G3, H1 (one finding) | `r4-repair.diff` |
| 5 | `8eb2c12f` | L, P, F, G, H accept; J modify | J1 | `r5-repair.diff` |
| 6 | `d6b52fb2` | J accept; K modify | K1 | `r6-repair.diff` |
| 7 | `d6b52fb2` + docs | K accept; M accept | none | none |

25 blocking ids in all, 15 distinct findings.

## Ledger

Columns as the discernment skill sets them. Rows merge ids that two or more raisers found independently, the same way the assess minute does ("D1 = A1 = K1"). Each blocking row is a distinct finding. Each raiser releases only its own finding; the status column says who.

### Blocking

| id | raiser | round | blocking or residual | section of the subject | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| L1 = P2 | L, P | 1 | blocking | B7 `bed5`, C4 `00c0`; branching body "Where it joins" | The declarations close is measured after the branching fix-up may have landed, so a marked-site loss can turn it red, or it measures the wrong stream | L: graph from `blocks`, B7 not behind C3 or C4. P: `verify` re-runs C1, A14, A15 on the head at completion | Released round 2 by L and P. Repair: edge C4 to B7, B7 Context and the branching body say the orchestrator completes declarations first. The ordering remains prose (see P18) | `3ae855b5`, repaired `r1-repair.diff`, released `d07bf9af` |
| L2 | L | 1 | blocking | §5.4 library infix words; B1 `be2e`, B7 | A requirement of §5.4 has no issue | L: search of B and F bodies for `infix` found none | Released for coverage round 2: B1 row plus a B7 test. The repair caused L19 | `3ae855b5`, released `d07bf9af` |
| L3 = P1 | L, P | 1 | blocking | A14 `bdbd`, C4 `00c0`, F5 `bfb8` | Close and Records criteria passed today, before their work, because `milestone show` includes every issue's body | P: all nine greps exit 0 today. L: ran each against the live JSON | Released round 2 by L and P. Repair reads `.resolution`, `.state` or the text after `## Records` through `jq` | `3ae855b5`, released `d07bf9af` |
| L4 = P3 | L, P | 1 | blocking | A17 `be15`, F2 `bf59`; G7 lines in both milestones | `g7.sh` appended to a tracked file on every verify run, and F2's "after the fix-up" check could pass with no post-fix-up run | P: A17's own criteria re-run at completion append to the record | Released round 2. Repair: `g7.sh` prints by default and records only under `G7_RECORD=1`, each median line carries `branching=on or off`, A17 gained a negative. The repair caused L20 | `3ae855b5`, released `d07bf9af` |
| L5 = P4 | L, P | 1 | blocking | O1 `aacf`, A2 `bc66`, A3, B1 | Paths outside `internal/chart` were edited without being on the Isolation question, and two issues lacked the edge to O1 | L and P: README Isolation paragraph (§11) against each issue's paths | Released round 2. Repair: O1 lists every such path and blocks A2 and B1. Cost: O1 now gates every start except A1 (P17) | `3ae855b5`, released `d07bf9af` |
| P5 | P | 1 | blocking | A2, A5 `bcbd` | A5 moves A2's pinned statement counts (`sub` 2,920 to 2,947), says it moves no test, and names `CORE.tpm` entries that do not exist | P: recounted 2,920 / 381 / 55 / 27; no file-test entry in `CORE.tpm` | Released round 2 by P. A5 now says the 27 are added and lists `TestTPMStatementCounts` as moved | `3ae855b5`, released `d07bf9af` |
| L19 | L | 2 | blocking | B7 `bed5`, B1 | B7's `TestFixupLibraryInfixWord` could never pass under the outcome B1 allows (no library infix word decides a segmentation) | L: B1's conditional disposition against B7's unconditional test | Released round 3 by L. Repair removed the test; `TestFixupPerConstructRule` covers the row | `d07bf9af` (from the round-1 repair of L2), released `e2cd8588` |
| L20 = P16 = P19 = F17 = G1 | L, P (round 2); P, F, G (round 3) | 2, 3 | blocking | A17 `be15`, B6 `bebf`, B7, F2 `bf59`; branching G7 line | No issue made `cmd/g7` report `branching=on`, so F2 could pass only by typing the record. The first repair put the work in B6, which can run before A17 creates `cmd/g7` | L, P: no issue named `cmd/g7`. P, F, G: B6's blockers are B4 and B5, and `ls internal/chart/cmd/` shows only `ratchet` | Released round 4 by L, P, F and G. Repair: the step, paths and `TestG7ReportsBranchingOption` moved to B7, which descends from A17 through C4. L held it in round 3 | `d07bf9af` (from the round-1 repair of L4), re-raised `e2cd8588`, released `60ce774f` |
| P6 | P | 1 residual, promoted 2 | blocking | B7, C4, F5; branching body | `--state complete` for declarations, now B7's precondition, times out at `verify`'s 300 s default against a recorded 341 s `make test` and 455 s ratchet | P: `verify --help`, zero `--timeout` in any body | Released round 3 by P. Repair quotes `--timeout 900` in five places | raised `3ae855b5`, promoted `d07bf9af`, released `e2cd8588` |
| F1 | F | 2 | blocking | O1 `aacf`, "Isolation survives the edit" criterion | A guard red on the base and still red after the work done as written, because the README sentence wraps across a line | F: `grep` on one line fails today; bracketed pass and fail cases | Released round 3 by F. Repair joins the `awk` Isolation paragraph with `tr`; F re-ran base, edited and loosened cases | `d07bf9af` (cold read of unchanged text), released `e2cd8588` |
| F2 | F | 2 | blocking | B1 `be2e` census stop | The 0.42 per-thousand stop applied per corpus, where perl.git's spike rate (0.39) already sat at 94 percent of it, so a correct census would trip the stop on a known figure | F: spike per-corpus rates; K18's 287 sites in 1,337,093 tokens | Released round 3 by F. Repair states the stop on one `aggregate-rate` line over the three corpora; "1.14" corrected. P bracketed and accepted the new awk | `d07bf9af` (cold read of unchanged text), released `e2cd8588` |
| G2 | G | 3 | blocking | declarations body exit-bar line, A14 `bdbd`, C1 `0068`, F1 `bf39`; §3 | No runnable criterion compared the chart's own-scope exact figure with the start figure §3 and the ruling name; every command compared against a moving in-run arm | G: constructed case (an unrejoined branch marked under both scopes) passes every criterion | The hole was closed in round 4 by G (anchor criterion in A14, C1, F1 and the exit-bar line). The repair caused P20 | `e2cd8588` (cold read), repaired `r3-repair.diff`, closed `60ce774f` |
| P20 = G3 = H1 | P, G, H | 4 | blocking | A14, C1, F1, B8 `bef8`, declarations exit-bar line, branching floor line; §3 re-base clause | The anchor ignored §3's re-base, so a legal close (up to about 108 re-based `require` sites) could not pass, and F1 and B8 made it a stop | H and G reached it independently, H cold. P and G bracketed `o >= b` against re-based fixtures | Released round 5 by P, G and H. Repair subtracts `r` (listed re-based sites whose RD bucket is `exact`) in every aggregate criterion, and defines the `rebased-sites.txt` line format. All three judged the format addition within the finding | `60ce774f` (from the round-3 repair of G2), repaired `r4-repair.diff`, released `8eb2c12f` |
| J1 | J | 5 | blocking | A8 `bd10`; declarations milestone line and resolution for the hand-kept precedence table | The "hand-kept precedence table is gone" grep could never go green: `internal/chart/precedence_test.go` declares an unrelated test-local `var perlyPrecedence`, and no issue owned it. Red in the milestone, A8 and the resolution, so the close could not pass | J: `git grep` at HEAD printed `precedence_test.go:20,21,69,203` | Released round 6 by J. Repair (orchestrating session): A8's paths, "Tests this change moves" and deletion step rename the variable. J measured exit 0 with the rename, 1 without | `8eb2c12f` (cold read), repaired `r5-repair.diff`, released `d6b52fb2` |
| K1 | K | 6 | blocking | A17 `be15`, F2 `bf59`, A7 `bcf5`, B1, B5 `bea2`, B6 | Negative criteria on files or tests the chain creates passed before their work, and "the timing can go red" was satisfied by any failure of `g7.sh`, so it proved nothing about the bound | K: ran each in this worktree, rc 0 with the file missing | Released round 7 by K. Repair: `test -f` and `grep -q "func TestX("` guards, and the 1 ms criterion needs exit exactly 1 and the text `G7 bound exceeded`. K checked each against the tree; M found no other criterion of this shape | `d6b52fb2` (cold read), repaired `r6-repair.diff`, released round 7 |

### Residual

None of these was blocking when raised, and none was promoted. "Unrepaired" means no repair touched the row. A later report's statement is quoted where one exists.

| id | raiser | round | blocking or residual | section of the subject | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| L7 | L | 1 | residual | A11 `bd66`, A16 `bdf4`; G6 | A listed `parse.ParseWithLoader` or similar call in `load` or `tpm` passes every criterion | L: the milestone grep covers only `grammar`, `lex`, `forest` | Unrepaired. F (round 3) judged A16's list sufficient for review | `3ae855b5` |
| L8 | L | 1 | residual | A14, C1; §3 start figure | The own-scope exact sum was not compared with the start figure | L: gates are same-run only | Closed in substance by the G2 anchor (round 4) | `3ae855b5`, closed `60ce774f` |
| L9 = K4 | L, K | 1, 6 | residual | A14, A15 `bddd`, B9 `bf19`; ratchet `keys` comment | New and redefined ratchet keys: B9 puts its four to perigrin, A14 and A15 rest on §8. A builder following one asks, the other does not | L: `main.go` keys comment cites a ruling per key. K: README "output contract" | Unrepaired. M (round 7): §8 leaves it to the builder; "no text says perigrin has ruled" | `3ae855b5` |
| L10 = P15 | L, P | 1 | residual | A11, A12, A13, B1, B7, B8; the decomposer's and orchestrator's calls | "Chain-review to confirm" is not a disposition. B1's 0.42 and 1.25 decide whether a stop fires. G12 with A15 makes F1's `bar-lost 0` stop predictable and unsized | L, P: each call checked against the decision and rulings; none contradicts them | Calls confirmed as calls by L, P, F, G, J, K and M (see "Calls", below). The sizing of the F1 stop (count points after unread imports in B1's census) was not adopted | `3ae855b5` |
| L11 | L | 1 | residual | B1, F5 | D10 is named nowhere; D22's smaller form is not disposed | L | Unrepaired | `3ae855b5` |
| L12 | L | 1 | residual | C1, C4; G1 | The re-base sentence lives in branching F1 only | L | Unrepaired | `3ae855b5` |
| L13 | L | 1 | residual | B5 `bea2` | The replacement command omits RD's ratchet keys and convergence | L | Unrepaired | `3ae855b5` |
| L14 = F12 | L, F | 1, 2 | residual | O1; B4 `be81`; export README | Stale wording: O1's "under a split (D22, perigrin's, not asked here)" and "the F4 issue"; B4 names `internal/chart/cmd/ratchet/precedence.go`, which does not exist | L, F: grep | The "starts after the bar is met" wording was fixed in round 1; the rest unrepaired | `3ae855b5` |
| L15 = P8 = F14 = G-R2 = J8 | L, P, F, G, J | 1 to 5 | residual | A9 `bd30`, A7 `bcf5`, B1, B5, B6, A17, F2; preservation guards | Guards that pass vacuously: A9's `psc` grep passes until M1b; A7's file-name grep; `! env -u T1_CORPUS go test` greps; `! G7_BOUND_MS=1` | P: ran 102 commands; K: reran | Partly answered by `r6-repair.diff` (A7, A17, F2, B1, B5, B6 now guarded). A9's `psc` grep and the other preservation guards stay, and M (round 7) says A9's guard "records the anti-goal and cannot detect a failure of this milestone" | `3ae855b5`, partly `d6b52fb2` |
| L16 | L | 1 | residual | C4, F5 | F5's "declarations is completed" goes green only by an orchestrator act, which C4 says not to do there | L | Stated in three places and verified by F5 (M, round 7). Unrepaired otherwise | `3ae855b5` |
| L17 | L | 1 | residual | §4.2 "nothing injected mid-lex, nothing re-lexed"; B5, B7 | A decision line with no check | L: prose in the branching criteria | Unrepaired | `3ae855b5` |
| L18 | L | 1 | residual | branching milestone floor lines | `test -s bar-linear.txt` and `TestRebasedSitesListed` pass once declarations lands | L | Unrepaired; F1's oracle criteria carry the real check | `3ae855b5` |
| L21 = P18 = F16 = J6 | L, P, F, J | 2 | residual | B7, branching body, C4 | Completion before the fix-up is prose; `git zhi next` ignores prose, so B7 can enter the ready set before the milestone is completed | P: B7 has no step reading `.state`. J: noted | Unrepaired. M (round 7): stated in three places and `bfb8` verifies it. L21's second point (declarations postmortem versus F5's "covers both milestones") stands | `d07bf9af` |
| L22 | L | 2 | residual | branching G7 timing line | The line passes with branching off | L | Unrepaired; the preceding record line carries the `branching=on` check | `d07bf9af` |
| L24 | L | 3 | residual | B7 `cmd/g7` step | Nothing ties `cmd/g7`'s options to the flip | L | P (round 4): "settled in practice" by moving the work to B7. L (round 4): still residual, since no criterion asserts `branching=on` after the flip, and F2 catches it late | `e2cd8588` |
| L25 = F19 = P21 | L, F, P | 4 | residual | A14 step; declarations exit-bar line | A14's "replace the exit-bar line with this issue's commands" can drop the anchor from the milestone body | L, P, F: A14's and C1's own criteria still carry it | Unrepaired. P (round 5): whichever line survives, the completion gate runs the re-base-aware anchor | `60ce774f` |
| L26 | L | 5 | residual | anchors in A14, C1, F1, exit-bar line | `r` counts buckets in this run, `b` is the figure at `100d59c8`; a site RD-exact only after the start and then re-based loosens the anchor by one | L; P judged it not reachable because RD's scope is frozen | Unrepaired; per-site `bar-lost 0` is unaffected | `8eb2c12f` |
| P7 | P | 1 | residual | A8 `bd10`, A13 `bda3`, B2, B3, B6 | `make chart-ratchet` exit 0 does not gate `oracle-exact-*`, and nothing re-measures `lex-overhead` (1.202 against 1.3) once branching is on | P: `compare.go` `mayNotRise` and `mayNotFall` | Unrepaired. H (round 4): `Compare` never compares timing keys | `3ae855b5` |
| P9 = F6 = F15 | P, F | 1, 2 | residual | B9 `bf19`; A14 keys | B9's miss and absent gates read only the committed baseline; `measureTDT` skips perl.git; `oracle-bar-lost` and `loader-refused-unlisted` are not in `mayNotRise` | P, F: `tdt.go:438`, `compare.go` | Unrepaired | `3ae855b5` |
| P10 | P | 1 | residual | A11 `bd66` (20 criteria); A12, B7, B8 (12 to 14) | Sizing: A11 holds several deliverables | P | Unrepaired; P suggested a three-way split of A11 | `3ae855b5` |
| P11 | P | 1 | residual | critical chain | 12, 12 and, after the repairs, 20 issues across both milestones; C2's six interleaved ratchets and declarations' completion sit on it | P | No repair needed; for the execute plan | `3ae855b5` |
| P12 = F8 = G-R3 = M5 | P, F, G, M | 1 to 7 | residual | A9 `bd30` (`TestEmbeddedLoadWithinBudget`, 40 ms), A17 (100 ms median of seven), B1 | Wall-clock assertions inside `make test` on a shared 4-CPU machine can go red for load alone, against the 100 percent rule | P, F, G, J (as J7), M | A17's tree mutation was fixed in round 2. The 40 ms test remains. M: A17 "records the seven values and stops to perigrin" | `3ae855b5` |
| P13 = L6 = G-R1 = J3 | P, L, G, J | 1 | residual | both milestone bodies | No criterion checks that the "Command named by its issue" lines were replaced; three lines have no backtick span and yield no dry-run row | L: dry-run counts. M (round 7): every line has an issue step that replaces it (12 in declarations, 4 in branching) and C4 and F5 re-run every line | Unrepaired | `3ae855b5` |
| P14 = F3 = G-R4 = H2 | P, F, G, H | 1 to 4 | residual | A15 `bddd`; anchors in A14, C1, F1 | A15 does not say the oracle-mode subjects `chart` and `chart-ownscope` keep their meaning when baseline keys are renamed; a rename turns four anchors red at the issue's own gate | F (round 4): higher risk with the anchors added | Unrepaired. F (round 5): "the costliest of the residuals"; fails loud, not silent | `3ae855b5` |
| P17 | P | 2 | residual | O1; A2, B1 | The repair of L5 means every start except A1 waits for perigrin's O1 answer | P | Accepted as it stands; for the execute plan | `d07bf9af` |
| F4 | F | 2 | residual | A4, A6 `bcd8`; RFC 0001 | Class additions contradict an RFC 0001 passage ("those levels have no class") that A6's trigger does not name | F | Unrepaired | `d07bf9af` |
| F5 | F | 2 | residual | A13, B7, B8 | How RD-scope conversion maps `PrototypeKnown: false` once the fix-up runs is unstated; `bar-lost` can rise by construction (811 opaque imports of 60,126) | F | Unrepaired. L and P: the stop is designed in and goes to perigrin | `d07bf9af` |
| F7 = J2 | F, J | 2, 5 | residual | `oracle-wrong` criteria in A14, C1, branching body | `n < 3` passes with one scope; "under both scopes" is not enforced | F: six occurrences. J: still red-free today | Unrepaired. J (round 6): covered by the own-scope presence checks | `d07bf9af` |
| F9 | F | 2 | residual | B7 `{` rule | Prose does not say what the fix-up keeps at `{` when perl refuses both readings | F | Unrepaired; the table in `constructs.txt` wins | `d07bf9af` |
| F10 | F | 2 | residual | B7, A12 | "A module named only on a dead branch is not loaded" against build-then-load, which reads every `use` first | F; L judged B7's criterion holds either way | Unrepaired | `d07bf9af` |
| F11 = K7 | F, K | 2, 6 | residual | A11 `bd66`, `TestLoaderMatchesRDModuleFactsNonEmpty` | The floor of 69 modules with non-empty facts on both sides may be unmeetable by honest work | F, K | Unrepaired; K suggests "equals RD's count in the same run, and positive" | `d07bf9af` |
| F13 = J4 | F, J | 2, 5 | residual | milestone G1 and G6 greps; A13 | `git grep parse\.(Imports|…)` matches comments (`facts.go:294`, `:1189`, `resolve.go`), so the criterion is red for a comment | F, J | Unrepaired; one line in A13's steps would close it | `d07bf9af` |
| F18 | F | 3 | residual | B7 | If the census marks the library `:infix` row as branched, nothing tests its position half | F | Unrepaired | `e2cd8588` |
| G-R5 | G | 3 | residual | B7 | "A sub on a discarded branch does not apply" holds only if the branching lexer clones `subs` and `constSubs` per branch | G | Unrepaired; a fixture is suggested | `e2cd8588` |
| G-R7 | G | 5 | residual | A14 `rebased-sites.txt` format | `<site>` is not said to be one token; a two-token site shifts the bucket into field 3 and `r` reads 0 | G | Unrepaired. G and J: errs strict, never loose | `8eb2c12f` |
| J5 | J | 5 | residual | A10 `bd4c` | A mid-chain human ruling (derive-or-list) blocks C1 to C4 and all of branching, and its criterion is `grep -qi "perigrin"` | J | Unrepaired | `8eb2c12f` |
| K2 | K | 6 | residual | B1, B5, B6 | The `T1_CORPUS`-unset criteria cut against the repository's convention that an unset variable resolves to the in-tree copy, so a correct test reports PASS | K | Round 7 K: the guard now requires the test to exist, so it is no longer vacuous; a builder gets a visible red | `d6b52fb2` |
| K3 | K | 6 | residual | A7 `bcf5` | The spelling-keyed grep may fight "anchored by name" in the same issue, which does not say where the anchor table lives | K | Round 7 K: the anchors may sit in `perly.go`; a red surfaces at the issue's own commit | `d6b52fb2` |
| M4 | M | 7 | residual | A7 `bcf5` | The grep lists a handful of spellings; `..` and `++` written as literals would pass | M | Unrepaired | `b3c6403e` |
| K5 | K | 6 | residual | bcd8, 0068, bf9a, 00a1 greps over prose | A hard wrap inside the phrase turns each red | K | Unrepaired | `d6b52fb2` |
| K6 | K | 6 | residual | eight `make chart-ratchet` criteria and `g7.sh` | The real gate is the ratchet's load check (exit 2 above the CPU count), so the criteria go red on a busy machine | K: speed keys are never gated | Unrepaired; K suggests recording "run the gate on a quiet machine" | `d6b52fb2` |
| M1 | M | 7 | residual | `aacf`, `bd10`, `bd30`, `bd66`, `bda3`, `bf19`, `bfb8` | Seven regression guards lack the `guard:` label, so `criteria-lint.sh` exits 1 over the chain | M: the lint logic over both milestones | Unrepaired; sibling chain `chart-perly-w4` recorded the same (PB16) | `b3c6403e` |
| M2 | M | 7 | residual | declarations body, A6 `bcd8`; the RFC line | The bare path `docs/rfcs/0001-type-libraries.md` is a command until `bcd8` replaces the whole line, and no criterion checks it | M; also L6 and J | Unrepaired; C4 would catch it | `b3c6403e` |
| M3 | M | 7 | residual | A12 `bd83`, A13 `bda3` | "Whichever lands second writes the line" has no tie-break; the line can stay `unverifiable:` | M | Unrepaired; C4 would catch it | `b3c6403e` |
| M6 | M | 7 | residual | `bdbd`, `bddd`, `0068`, `bf39`; issue close gate | `issue edit` has no `--timeout`; if the oracle exceeds the default, those issues cannot close without `--force` | M: `--help`; the oracle takes about 15 s today | Unrepaired; record the loader's oracle time in `bdbd`'s PR | `b3c6403e` |

## Where the blocking findings came from

| Round | Raised | From the previous round's repair | From a cold read |
|---|---|---|---|
| 1 | L1 to L5, P1 to P5 (6 distinct) | none (nothing had been repaired) | all of them |
| 2 | L19, L20, P16, P6 (promoted), F1, F2 | L19 (repair of L2); L20 = P16 (repair of L4 = P3); P6 (made load-bearing by the repair of L1 = P2, raised a round earlier as a residual) | F1, F2: neither is in `r1-repair.diff`; both are defects in the original text |
| 3 | P19 = F17 = G1, G2 | P19 = F17 = G1 (the round-2 repair of L20) | G2 |
| 4 | P20 = G3 = H1 | P20 = G3 (the round-3 repair of G2); H found it cold, independently | H1, as a cold read |
| 5 | J1 | none | J1 |
| 6 | K1 | none | K1 |
| 7 | none | none | none |

Of the 15 distinct findings, 4 trace to a repair (L19, L20 and its family, P6, P20) and 11 came from cold reads: the six round-1 findings (the chain as refined, not a repair), F1, F2, G2, J1 and K1.

Two further points the reports show:

- **F1 and F2 are the exception to the brief's summary** that all but G2 came from the previous repair. Both were cold reads of unchanged text in round 2.
- **G2, J1 and K1 came from fresh readers reading cold** after rounds in which the opus participants had read the chain several times. The resumed participants did not raise them. G2 was caught in round 3 by a fresh reader constructing a case that passes and should fail.

## Clustering

Seven of the 15 findings (G2, P20, L4, L20, K1, L3, P6) sit in three areas, which is the signal that those parts of the chain carried the argument.

- **The bar anchor and its re-base** (A14, C1, F1, B8, the declarations exit-bar line, the branching floor line): G2, then P20 = G3 = H1, which the G2 repair caused. Two rounds, three readers.
- **The G7 record and `cmd/g7`** (A17, F2, B6, B7): L4 = P3, then L20 = P16 = P19 = F17 = G1, which the L4 repair caused, then the G7 half of K1. Three rounds.
- **The close gate and the criteria that read it** (A14, C4, F5, B7): L3 = P1 (Records and resolution greps over the whole milestone JSON) and P6 (the completion timeout), with L1 = P2 on the same C4-to-B7 gate.

Negative criteria that pass or fail by absence (A8, A7, A17, F2, B1, B5, B6) account for J1 and K1 and for the residual P8. The residual rows cluster in the same places: P13, P14, P8 and L25.

## Residuals standing at round 7

Execute carries these. Each is one line by id. None was blocking when raised, and K and M re-read them in round 7 and promoted none. "Unrepaired" is the usual case.

- **L7**: no gate on `load` or `tpm` calling RD's parser entry points. Unrepaired.
- **L9 = K4**: ratchet keys added with and without a ruling. Unrepaired; M: §8 leaves it to the builder.
- **L10 = P15**: the calls need an owner; the F1 stop is predictable and unsized. Calls confirmed; sizing not adopted.
- **L11**: D10 unnamed, D22's smaller form undisposed. Unrepaired.
- **L12**: G1 sentence only in branching F1. Unrepaired.
- **L13**: B5's replacement omits RD's ratchet keys and convergence. Unrepaired.
- **L14 = F12**: stale wording in O1; B4 names a nonexistent `precedence.go`. Unrepaired.
- **L15 = P8 = F14 = G-R2 = J8**: vacuous guards. Partly answered by round 6; A9's `psc` grep stays.
- **L16**: F5's "declarations completed" is an orchestrator act. Stated in three places and verified by F5.
- **L17**: §4.2's "nothing injected, nothing re-lexed" has no check. Unrepaired.
- **L18**: two branching floor lines satisfied by declarations' work. Unrepaired.
- **L21 = P18 = F16 = J6**: completion before the fix-up is prose, and the declarations postmortem is ambiguous. M: stated in three places, `bfb8` verifies.
- **L22**: the branching G7 timing line passes with branching off. Unrepaired.
- **L24**: no criterion asserts `branching=on` after the flip. L: residual; P: settled in practice.
- **L25 = F19 = P21**: A14's step can drop the anchor from the body. The completion gate still runs it.
- **L26**: `r` is this run's, `b` is the start figure. Per-site check unaffected.
- **P7**: ratchet exit 0 does not gate `oracle-exact-*`; `lex-overhead` is the only timing gate.
- **P9 = F6 = F15**: B9's gates read the baseline only; perl.git skipped; new keys not in `mayNotRise`.
- **P10**: A11 has 20 criteria and could be split.
- **P11**: critical chain of 20 across both milestones.
- **P12 = F8 = G-R3 = M5**: wall-clock tests inside `make test`.
- **P13 = L6 = G-R1 = J3**: no backstop that every "Command named by its issue" line was replaced.
- **P14 = F3 = G-R4 = H2**: A15 silent on the oracle-mode subject names; the costliest residual (F).
- **P17**: O1 gates every start except A1.
- **F4**: RFC 0001 "no class" passage against A4 and A6.
- **F5**: RD-scope mapping of `PrototypeKnown: false` once the fix-up runs.
- **F7 = J2**: `n < 3` passes with one scope. J: covered by presence checks.
- **F9**: the `{` case where perl refuses both readings.
- **F10**: "not loaded" against build-then-load.
- **F11 = K7**: A11's 69-module floor.
- **F13 = J4**: greps match comments.
- **F18**: no position test for a branched library `:infix` row.
- **G-R5**: a `sub` on a discarded branch needs a fixture.
- **G-R7**: `rebased-sites.txt` site token not pinned. Errs strict.
- **J5**: A10's human ruling mid-chain, checked by `grep -qi "perigrin"`.
- **K2**: unset `T1_CORPUS` falls back to the in-tree copy. K (round 7): no longer vacuous.
- **K3**: the spelling grep against by-name anchors. K (round 7): local to the issue.
- **M4**: the spelling list is short.
- **K5**: greps over prose that a builder may wrap.
- **K6**: ratchet-gated criteria need a quiet machine.
- **M1**: seven guards lack the `guard:` label.
- **M2**: the bare RFC path span depends on `bcd8` replacing the line.
- **M3**: no tie-break for the shared positional-facts line.
- **M6**: issue close has no `--timeout`.

Participants' own counts at their last report: K carried K2 to K7; M raised M1 to M6 (M5 merged into P12 above); L's round-5 report counted 18 residual; P's, 12.

## Calls that are not rulings

Judged by L, P, F, G, J, K and M. Each is presented in the chain as a call, and none was found to contradict the decision or a ruling.

- The orchestrator's: G11 (`{` by prototype and features), G12 (a site with both readings kept counts as not exact; drops listed and sent to perigrin), A15 (unread exports mean "cannot be known").
- The decomposer's: what "no cache" covers (once per parse), the file's own declarations staying in the lexer, a library operator's end staying file-wide (listed for perigrin), the census stops (0.42 per thousand tokens, now on the aggregate; cost ratio 1.25), and splitting the loader's entry point into build then load.
- F found the census stop's stated basis false for perl.git (F2), and it was repaired. The 1.25 basis was corrected in the same repair.
- New branching ratchet keys go to perigrin (B9). The declarations keys rest on §8 (L9 = K4).

## Rulings

None was asked during this review. The only perigrin words it relied on are in `docs/assessments/chart-precedence-v2/rulings.md`, the two 2026-12-06 sections, including "Two milestones, one decision" and "Strict bar". The request to lower usage quoted under the departures is not a ruling on the subject.
