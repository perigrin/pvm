# chart-m1a-declarations and chart-m1a-branching: chain-review round 7, fresh reader M

Revision read: worktree HEAD `b3c6403e` (`git log -1` at the end of the review). The chain was read live through `git zhi milestone show <m> --format json` and `git zhi issue list --milestone <m> --all --format json` (22 + 14 issues). Decision at revision 4 (`64420d21`), the minute, the rulings and the umbrella were read. No r1 to r6 report, repair diff or later brief was read. The `dryrun-*` files were used only as mechanical output.

## What I checked, and how

1. **Dependency graph.** Built from the live `blocked_by` and `blocks` of all 36 issues.
   - The two fields agree in both directions: no asymmetric edge.
   - No cycle.
   - Every declarations issue reaches the sink `00c0`. Every branching issue reaches the sink `bfb8`.
   - Every edge from branching into declarations points at a declarations issue, and none points the other way. So declarations closes alone.
   - The fix-up `bed5` is blocked by `bddd`, `bd83`, `008b` and `00c0`. `bf39` (final bar run) is blocked by `00c0` and `bdf4`. `bf59` is blocked by `be15`.
   - `bed5` and the milestone body say the orchestrator completes `chart-m1a-declarations` (`--state complete --timeout 900`) before dispatching it, because an issue edge cannot order a milestone completion. That is stated in three places and `bfb8` verifies it.
2. **Completion mechanics, run against the live binary.** In a scratch repository (removed) I made a milestone with `--resolution true`, one issue whose criteria were `git zhi milestone edit m1 --resolve` and a `milestone show | jq .body | awk '/^## Records/,0' | grep -q foo` check, and ran `--state complete --timeout 30`.
   - Result: `3/3 acceptance criteria passing`, `state -> completed`.
   - So `00c0`'s and `bfb8`'s `--resolve` criterion, and their Records-reading criteria, are runnable inside the gate. The nested `--resolve` does not deadlock.
   - `issue edit --state done` runs the issue's criteria at the issue's own close (`2/2 acceptance criteria verified`), so every criterion must be green at its own commit. I checked the cross-issue cases (below).
3. **Milestone bodies.** Both end in an empty `## Records`, and nothing earlier matches `^## Records`. The declarations body has 12 "Command named by its issue" lines. Each is claimed by exactly one issue step that rewrites it (or by two cooperating issues for the positional-fact line). The branching body has 4, each claimed. So none is left `unverifiable:` at completion unless an issue skips its step, and `00c0` and `bfb8` re-run every line.
4. **Bar against §3.** Re-derived each §3 bullet and found its criterion:
   - own-scope exact at least the RD-scope figure: the `anchor` command, which the closing issues run;
   - `oracle-wrong` 0: present in the baseline and per run;
   - refused modules listed: `TestRefusedModulesListed` plus `refused-unlisted 0`;
   - re-base only for run-time `require` and each site listed: `TestRebasedSitesListed` and `TestRebasedSitesRejectsNonRequireCause`;
   - the stop for a needed refused module: written into `bdbd`, `0068`, `bf39`;
   - the table swap only if verdicts hold, differences listed with perl 5.42.0's reason: `bd10`.
   - The chain makes the bar per site (`bar-lost 0`) as well as per count. That is stricter than §3's count, and it follows minute residual D4. A site lost while another is gained becomes a stop to perigrin, not an unclosable milestone.
5. **Bar commands, bracketed.** I took the `anchor` and `bar` commands from `0068` verbatim, put them in a scratch repository with a stub `go` printing a synthetic `oracle` output (three `chart` and three `chart-ownscope` rows at NF 11, one 12-field per-marker row, `bar-lost`, `refused-unlisted`) and a synthetic `bar-rdscope.txt`. Results:
   - own = base, lost 0: anchor 0, bar 0;
   - own = base - 1 per corpus: anchor 1, bar 0;
   - lost 1: bar 1, anchor 0.
   So both commands pass and fail as written, and the NF == 11 filter excludes the per-marker rows. I read `oracle.go`: the real line is `oracle-grade: <subject> <corpus> exact N wider N wrong N no-answer N`, 11 fields, so field positions `$2`, `$4`, `$5`, `$9` are right.
6. **Criteria that pass before their work.** I ran the repo's own `internal/chart/offline/criteria-lint.sh` logic over both milestones, minus the heavy commands (`go run` ratchet, `make`, `g7.sh`, full RD test runs, which the brief bars). Every other criterion command ran against this tree with `T1_CORPUS` set. Findings are M1 to M3. All criteria that name a test that does not exist are red today, as expected.
7. **Tree claims.** Checked and true on this tree:
   - 55 `.tpm` files (`find internal/parse/declarations -name '*.tpm'`);
   - `sub - :infix(ADD)` and `sub - :prefix :equiv(!)` in `CORE.tpm`, and no file-test entries;
   - the 27 file-test letters listed in `bcbd` are perl's 27;
   - `perlyPrecedence` is in `perly.go`, `refuse.go`, `levels_test.go` and `precedence_test.go`, and `bd10` names all four;
   - `forest.Scope`'s `parse.Import` and `parse.LibraryOperator` fields, `plugop.go`'s `parse.InfixInfo`, and the `parse.Imports` comments in `facts.go` and `resolve.go` are what the two grep criteria match (so the criteria are red today, and comment mentions must go too);
   - baseline `oracle-exact-chart 8524` and `oracle-wrong 0`; chalk at `b425f55`; both corpora present.
8. **Calls that are not rulings.** I judged each against the decision and the rulings. None contradicts a ruling, and each is presented as a call to be confirmed, not as a ruling.
   - G11 (`{` by prototype and features) and G12 (both-kept sites not exact, drops listed and sent to perigrin): consistent with §4.2 and the "Strict bar" ruling, because a drop below the anchor stops the milestone for perigrin rather than being absorbed.
   - A15 (unread exports mean "cannot be known"): consistent with the decision's third anti-goal.
   - "No cache" meaning once per parse, the file's own declarations staying in the lexer, a library operator's end staying file-wide (named and sent to perigrin), the census thresholds, and splitting the loader into build then load: all are labelled "decomposer's reading; chain-review to confirm". This reading holds: the library-operator end is §5.5 territory only for where an import starts (K12), and the chain lists the end for perigrin rather than deciding it.
   - New ratchet keys: `bdbd` and `bddd` name them as §8 builder choices ("How the ratchet reports the two scope figures"), and §8 does leave that to the builder. The branching keys are described as new keys in the same way. I found no text that says perigrin has ruled on them.
9. **G7.** The `.tpm` grammar's tables are said to need no embedding because they build in 0.4 ms (K9). `bd30` embeds only the chart's tables and the recognizer derivation. The 40 ms embedded-load budget plus the loader leaves room under 100 ms by the issue's own arithmetic. `be15` builds a binary and times it from exec, and its negative criterion forces the script able to fail (`G7_BOUND_MS=1` exits 1 with `G7 bound exceeded`).

## Findings

None blocking. I looked for a way the chain strands work or cannot close, and did not find one. The nearest candidates were all repairable inside the issue that meets them, which is what makes them residual.

### M1 RESIDUAL: regression guards without the `guard:` label (lint exits 1)

Milestones: both. Issues: declarations `aacf` (Isolation rule survives), `bd10` (`oracle-wrong` stays 0 in the baseline), `bd30` (`grammar.Generate` not on psc's start-up path), `bd66` (forest never imports the loader), `bda3` (`oracle-wrong` stays 0 in the baseline); branching `bf19` (`lexer-rooted.txt` at most 122 lines), `bfb8` (resolution still carries `tdt-branch-miss`).

Evidence: `criteria-lint.sh` logic over both milestones (heavy commands skipped) printed these seven as "passes on the current tree". Each is a real regression guard, not a vacuous criterion. The sibling chain `chart-perly-w4` had the same finding (PB16, "legitimate guard, unlabelled") and recorded it as a residual. `bd30`'s guard is trivially true until M1b, because `psc` does not call the chart today, so it records the anti-goal and cannot detect a failure of this milestone.

Action: prefix those commands' lines with `guard:` so the lint exits 0 over the chain.

### M2 RESIDUAL: the declarations body's bare path span depends on `bcd8` rewriting its line

Line 159 of the declarations body contains `(`docs/rfcs/0001-type-libraries.md`)`, which the extractor takes as a command (dry-run row 8). It is harmless only if `bcd8` replaces the whole line. `bcd8`'s step says "replace the milestone criterion line", but none of its criteria checks that the path span is gone. If the line is kept and only the phrase is swapped, the gate runs the file path as a command and refuses completion.

`00c0`'s first step ("run every milestone criterion; any red one stops the close") catches it, and the fix is one body edit. Action: have `bcd8`'s step say the replacement drops the parenthesised path, or add a negative criterion that the body contains no bare-path command.

### M3 RESIDUAL: "whichever lands second writes the line" has no tie-break

Issues `bd83` and `bda3` share the positional-facts criterion line. Neither blocks the other, so both can finish believing they are first, and the line then stays `unverifiable:`. `00c0` would catch it (red criterion). Action: name the issue that writes the line, or make `bda3` block on `bd83`.

### M4 RESIDUAL: the generator's spelling check lists a handful of spellings

`bcf5`'s negative criterion greps `generate_core.go` for `<=>`, `~~`, `**`, `<<`, `>>`, `...`, `&&`, `||`, `//`, `cmp`, `isa` only. Undeclared-token anchors (`..`, `++`) written as literals in that file would not be caught. Where the anchors live (generator or `perly.go`) is the builder's call. Action: widen the pattern, or say the anchors live in `perly.go`.

### M5 RESIDUAL: wall-clock criteria on a shared machine

`TestEmbeddedLoadWithinBudget` (40 ms, inside `make test` via `bd30`) and `be15`'s median-of-seven 100 ms run are pass/fail on timing. On the 4-CPU shared machine they can go red for load alone. `be15` already records the seven values and stops to perigrin if the bound fails, so this is a note for the builder, not a strand.

### M6 RESIDUAL: issue-close gate timeout is not settable

`git zhi issue edit --help` has no `--timeout`; the gate runs an issue's criteria at its default. The oracle takes about 15 s today (README), so `bdbd`, `bddd`, `0068` and `bf39` are inside it. The loader reads modules uncached for every file, and its cost is unmeasured. If `go run ./internal/chart/cmd/ratchet oracle` ever exceeds the default, those issues cannot close without `--force`. `00c0` and `bfb8` already pass `--timeout 900` for the milestone gate. Action: record the loader's oracle time in `bdbd`'s PR; no chain change needed now.

## Recommendation (lens: fresh reader)

**Accept.** Both milestones can close in order. Declarations is a self-contained sink at `00c0` that leaves branching free to start its non-production work immediately. The fix-up is held back by an explicit orchestrator step that three texts state and `bfb8` verifies. The bar criteria implement §3 (count form, per-site form, wrong 0, refused listed, re-base rule, the stop). The resolution commands are red today for the right clauses, and the Records checks are runnable inside the gate, which I observed on the live binary. I found no step that, followed literally, strands work.

Not checked: I did not run `make test`, `make chart-ratchet`, the full `oracle`, `g7.sh` or the full RD test run, so criteria that depend on them (the `guard:` ratchet runs and `TestEmbedded*`) are judged by reading, not by running. I did not re-derive perl 5.42.0's segmentation claims in `constructs.txt`'s inputs; that is the census issue's job.
