# chain-review round 1: alignment (coverage) lens, prefix L

**Recommendation: modify.** Blocking: 5. Residual: 13.

## What I read

- Tree: worktree `s-m1a` at `3ae855b5` (base `100d59c8`).
- Chain, live, through `git zhi`: both `milestone show --format json` outputs, `issue list --milestone <m> --all --format json`, and `issue show <id> --format json` for all 36 issues. All 36 issues are `pending` and both milestones are `open`. The live declarations issues and milestone body diff clean against `chain/issues.json` and `chain/milestone.json`.
- Decision `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (revision 4); minute `docs/assessments/chart-m1a-declarations.md`; `rulings.md`, both 2026-12-06 sections, including the split ruling added at `3d55979c`; the chain README; and the dry-run files.
- Key map. I derived it from the cross-edges the README names (B5 on O1, B7 on A12, A15 and C2, and so on):

| Key | Issue prefix |
|---|---|
| O1 | `01a24d84-aacf` |
| A1 to A17 | `01a24d84-bc40` to `-be15`, in id order |
| C1 to C4 | `01a24dbb-0068`, `-008b`, `-00a1`, `-00c0` |
| B1 to B9 | `01a24d84-be2e` to `-bf19` |
| F1 to F5 | `01a24d84-bf39` to `-bfb8` |

## Coverage, quantitatively

- **Decision requirements.** I enumerated 63 requirements:
  - §2: 4. §3: 6. §4.1: 2. §4.2: 9. §4.3: 3.
  - §5.1: 2. §5.2: 1. §5.3: 10. §5.4: 10. §5.5: 5.
  - §6 anti-goals: 6. §7: 5.

  62 of the 63 are carried by at least one issue. One has no issue at all (L2). Four are carried, but their check is weak or missing (L7, L8, L15, L17). None of the five non-goals is delivered by any issue.
- **Scope.** All 36 issues trace to a decision section, to a residual, or to the split ruling. There are 0 phantom features.
- **Minute residuals.** "Residuals for refinement" holds 83 distinct ids. Excluding the moot ones (K5, A11, D16, D17, F2, F3) and G7, which is a goal row, leaves 76 standing:
  - 74 are named in at least one issue body;
  - H8 is answered by the split ruling, which cites it;
  - D10 is named nowhere, though the split answers it in substance (L11);
  - D22's "smaller form" is left undisposed (L11).
- **Dependencies.** I computed them from `blocks`:
  - Every declarations issue is an ancestor of C4, and every branching issue is an ancestor of F5.
  - No declarations issue has a branching ancestor.
  - B7's ancestors include A12, A15, C1 and C2, so the fix-up cannot land before the linear bar is recorded.
  - §8's three orders hold: A3 before A4 to A7, A8 before A15, and B2 to B4 before B6.

## Findings

### L1: BLOCKING. Declarations cannot close on its own: its close is measured after branching may have landed
- **Where:** chart-m1a-declarations C4 (`01a24dbb-00c0`); chart-m1a-branching B7 (`01a24d84-bed5`).
- **Evidence.**
  - B7 depends on A12, A15, B6 and C2 only. C3 and C4 are not its ancestors.
  - C4's text: "Every milestone criterion line names a command by now; run each", then `git zhi milestone edit chart-m1a-declarations --resolve`.
  - After A14, that resolution and the milestone criteria include the `oracle` run grepping `bar-lost 0` at HEAD. After A17 they also include `sh internal/chart/offline/g7.sh`.
  - So B7, and B8 after it, can merge between C2 and C4. B7 turns branching on and flips the undeclared default. B8 grades marked sites as not exact.
  - C4 then measures the declarations exit on the branching stream, and a marked-site loss can turn the declarations close red.
  - The ruling says: "The declarations track closes on its own with the bar measured on a linear stream". C1 alone honours this, by recording the bar at a pre-fix-up head. The milestone's own close does not.
- **Suggested action:** make B7 depend on C4. B1 to B6 still run in parallel. F1's C4 edge then becomes redundant but harmless. The alternative is to pin every declarations oracle and G7 criterion to the commit `bar-linear.txt` names. Update the branching body's "waits for … final bar run and verdict reading" to match.

### L2: BLOCKING. §5.4's library infix words deciding segmentation have no issue
- **Where:** chart-m1a-branching, B1 (`-be2e`) and B7 (`-bed5`).
- **Evidence.**
  - §5.4: "A library's infix words … reach resolve through `forest.Scope`, from their position onward (§5.5). Where one decides a segmentation, it does so through the §4.2 branch and fix-up like any declaration (my call)."
  - The first half is in A13. For the second half, a search of every B and F body for `infix`, `library operator` or `LibraryOperator` finds only a README section name in F4.
  - B1's construct rows and B7's rules cover declared and undeclared subs only.
- **Suggested action:** add a library `:infix` word (a `.tpm`-declared one) as a row in `constructs.txt` and a fix-up test in B7. If the census shows on perl 5.42.0 that no library infix word decides a segmentation, record that in B1 as the disposition.

### L3: BLOCKING. Close and record criteria pass today, before their work
- **Where:**
  - declarations A14 (`-bdbd`): "The milestone resolution carries the bar check";
  - declarations C4 (`-00c0`): all four body and resolution greps;
  - branching F5 (`-bfb8`): `marked-sites.txt`, `bar-linear.txt`, and the declarations `parse-calls-m6.txt`.
- **Evidence.** I ran each grep against `git zhi milestone show … --format json` today.
  - Declarations: `parse-calls-m6.txt`, `bar-linear.txt`, `rebased-sites.txt` and `bar-lost 0` all pass today.
  - Branching: `marked-sites.txt` and `bar-linear.txt` pass today.
  - The declarations `resolution` field does not yet contain `bar-lost`. The criteria match it anyway, because they grep the whole JSON and the body's own criteria and File Structure already name these strings.
- **Suggested action:** narrow each one. Read `.resolution` for the resolution checks. For the Records checks, read the text after `## Records` in `.body`, for example `jq -r .body | sed -n '/^## Records/,$p' | grep -q …`.

### L4: BLOCKING. The G7 criteria rewrite the committed record, and F2's "after the fix-up" check can pass without a post-fix-up run
- **Where:** declarations A17 (`-be15`) and the G7 milestone line it writes; branching F2 (`-bf59`) and the branching milestone's G7 lines.
- **Evidence.**
  - A17 specifies that `offline/g7.sh` "appends the seven wall times, the machine and a `median <ms>` line to `g7-timings.txt`" on every run. The `G7_BOUND_MS=1` negative run appends too.
  - So each verify of A17, C4, F2 and F5 dirties a tracked file. That is a step that does the wrong thing when followed literally.
  - F2's positive criterion only counts `^median ` lines (≥2). Its negative only greps `fix-up|branching` anywhere in the file.
  - Verify-run appends that a later commit sweeps in can therefore satisfy F2 with no run taken after the fix-up. C1 commits under `testdata/m1a/`.
- **Suggested action:** have `g7.sh` print by default and append only under an explicit flag (for example `G7_RECORD=1`) that the steps use. Have F2 check for a record line tagged with branching on and a head at or after the fix-up.

### L5: BLOCKING. The chain edits paths outside `internal/chart` that the Isolation question does not list, and two issues lack the edge to it
- **Where:** O1 (`-aacf`); A2 (`-bc66`), A3, A8 and A9; B1 (`-be2e`).
- **Evidence.**
  - README Isolation (§11, line 444): "a chart issue changes only `internal/chart/` unless perigrin rules another path in for it".
  - O1's list includes `docs/rfcs/0001-type-libraries.md`, so the chain treats docs as covered by this rule.
  - The technical-writer steps edit paths that are not on O1's list:
    - `internal/parse/declarations/README.md` (A2, A3, A8);
    - `docs/contributing/core-module-declarations.md` (A3);
    - `docs/contributing/development-workflow.md` (A9).
  - A2 has no dependency at all, and O1 is not its ancestor.
  - B1 says a census hook in `internal/lexer` is "under the Isolation ruling", but B1 has no edge to O1.
- **Suggested action:** add the three doc paths to O1's question. Add the edges A2 → O1 and B1 → O1.

### L6: RESIDUAL. Three milestone criterion lines are invisible to the verify gate
- **Where:**
  - the declarations line "Every module the chart refuses while loading is listed … Command named by its issue." (A14 replaces it);
  - the branching lines "Perl's reading is in the token stream …" (B9) and "Every branch point is decided …" (B8).
- **Evidence.**
  - `dryrun-declarations.txt` has 19 milestone-body rows, and none is the refused-module line.
  - `dryrun-branching.txt` has 16, and neither anti-goal line is among them.
  - Lines with no backtick span produce no row at all. So the brief's "12 unverifiable" is really 15 lines without a command, and three of them would vanish silently if their issue forgot to replace them.
  - Separately, the RFC 0001 line's parenthesised path is read as a command, `docs/rfcs/0001-type-libraries.md`.
- **Suggested action:** have C4 and F5 check that no "Command named by its issue" text remains in either body. Tell A6 to rewrite the whole RFC line.

### L7: RESIDUAL. G6 has no gate on the loader or `tpm` calling RD's parser
- **Where:** declarations, A11 (`-bd66`) and A16 (`-bdf4`).
- **Evidence.**
  - G6: "The chart's imports, module loading and `.tpm` reading no longer come from RD's parser."
  - The milestone's grep covers only `grammar`, `lex` and `forest`.
  - A16 lists `parse.` calls, but a listed `parse.ParseWithLoader` or `parse.ParseFileFrom` in `internal/chart/load` would pass every criterion.
- **Suggested action:** add a negative grep over `internal/chart/load` and `internal/chart/tpm` for RD's parser entry points: `Parse`, `ParseWithLoader`, `ParseFileFrom`, `DirLoader`, `readDeclaration`.

### L8: RESIDUAL. §3's figure "measured … at M1a's start" is reported, not gated
- **Where:** declarations A14 (`-bdbd`) and C1 (`-0068`).
- **Evidence.**
  - The gates are `bar-lost 0` against RD's scope in the same run, and `oracle-exact-chart >= oracle-exact-chart-rdscope` in the baseline.
  - Neither compares the own-scope exact sum with `bar-rdscope.txt`'s `chart` sum. A14 says it is "reported beside it".
  - The two coincide only if the same-run RD-scope figure never drops below the start figure.
- **Suggested action:** add one awk line to C1 comparing `bar-linear.txt`'s `chart-ownscope` exact sum with `bar-rdscope.txt`'s `chart` exact sum.

### L9: RESIDUAL. Ratchet keys are added with and without a ruling
- **Where:** declarations A14 and A15 (`-bddd`); branching B9 (`-bf19`).
- **Evidence.**
  - Every key in `cmd/ratchet/main.go`'s `keys` comment cites a perigrin ruling (lines 35–40).
  - B9 puts its four keys to perigrin.
  - A14 adds `oracle-exact-chart-ownscope`, `oracle-bar-lost` and `loader-refused-unlisted` on §8's authority.
  - A15 adds `oracle-exact-chart-rdscope` and redefines the ruled key `oracle-exact-chart` to mean own scope.
- **Suggested action:** ask once for all M1a keys, or record in both places that §8 is the authority.

### L10: RESIDUAL. The non-ruling calls are consistent with the decision, but none has an owner that can close it
- **Where:** A11 (D11), A12 (A4), A13 (K12), B1 (thresholds) and B7 (own declarations). Also the orchestrator's G11, G12 and A15 calls, in B7, B8, A11 and A12.
- **Evidence.** None contradicts the decision or a ruling, and each is labelled as a call:
  - D11's per-parse "no cache" fits §5.4.
  - The build-then-load split fits §8.
  - The library operator's end is a point the decision leaves open (K12).
  - Own declarations: `internal/lexer/proto.go` `noteConstSub` records subs as they are lexed, so they are positional, as B7 says.
  - The G11 rule matches the minute's perl table.

  Three things are still open:
  - "chain-review to confirm" is not a disposition, because chain-review cannot rule.
  - B1's 0.42 and 1.25 thresholds decide whether a perigrin stop fires.
  - G12 combined with A15 makes every RD-exact site after an unread import a marked, lost site. That makes F1's stop predictable, but nothing sizes it before B7.
- **Suggested action:** record each call in Records with its owner. Put B1's thresholds and K12's end to perigrin. Have B1's census count the points that follow an unread import.

### L11: RESIDUAL. D10 is not named, and D22's smaller form is undisposed
- **Where:** B1 and F5.
- **Evidence.**
  - The split ruling cites D22, F12, G15 and H8, but not D10.
  - B1 says of D22's "prune decidable points … before recognition" that it "is perigrin's; … decide nothing", and no question is put.
- **Suggested action:** have F5 record D10 as answered by the split. Have B1 put D22's smaller form to perigrin, or record it as not taken in M1a.

### L12: RESIDUAL. G1 is carried only by branching
- **Where:** declarations C1 and C4.
- **Evidence:** only F1 says "§6's first anti-goal reads against §3's bar, re-base included". The re-base itself lives in the declarations milestone (A14), which closes first.
- **Suggested action:** carry the G1 sentence in C1 as well.

### L13: RESIDUAL. B5's replacement command omits RD's ratchet keys and convergence
- **Where:** branching B5 (`-bea2`).
- **Evidence:**
  - The milestone line reads "RD's tokens, ratchet keys and incremental `State.Equal` convergence are identical."
  - B5's criteria check tokens against a golden and RD's package tests.
  - Convergence tests run only in a step.
  - No RD ratchet key (`oracle-exact-rd`, `alloc-per-token-rd`) is checked.
- **Suggested action:** name the convergence tests, and an RD oracle check against `bar-rdscope.txt` like A4's.

### L14: RESIDUAL. Wording left over from one milestone, and stale cross-references
- The branching body says "It starts after chart-m1a-declarations' bar is met" and, in the next sentence, that B1 to B6 run in parallel.
- O1 says "under a split (D22, perigrin's, not asked here) it goes with whichever chain starts first".
- O1 says "see the F4 issue": F4 is now the README close-out key, while A10 carries residual F4.
- The export README's cross-edge list omits F4 → C3.

### L15: RESIDUAL. Two guards pass trivially
- A9's `! git grep "grammar\.Generate" -- cmd/ internal/psc/` passes today, and must, because `psc` does not run the chart in M1a.
- A11's "no file in `forest` imports the loader" passes before `load` exists.
- Both are acceptable as guards. The real start-up check is `TestStartupComputesNothingFromGrammar`.

### L16: RESIDUAL. F5 needs an orchestrator act, not a commit
- F5's "`chart-m1a-declarations` is completed" goes green only after the orchestrator completes declarations, and C4 says not to do that there.
- **Suggested action:** name in C4 that completion, review and postmortem of declarations precede F5.

### L17: RESIDUAL. "Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed" (§4.2) has no check
- It is a prose line in the branching criteria, with no checkbox and no test in B5 or B7.
- **Suggested action:** add a structural guard. For example, `forest/fixup.go` neither imports `internal/lexer` nor calls `Checkpoint` or `Resume`.

### L18: RESIDUAL. Two branching floor criteria are satisfied by declarations' work alone
- The branching milestone's `test -s bar-linear.txt` and `TestRebasedSitesListed` pass as soon as C1 and A14 land. They assert nothing about the branching run.
- F1's oracle criteria carry the real check, so these two are weak but not wrong.

## Not checked

- I ran no tests and no ratchet.
- I did not sample named tests against a constructed done-tree. That is pushback's lens.
- Noisy speed keys under `make chart-ratchet` guards: not judged.
- My 63-item enumeration of the decision is my own reading, and another split would change the denominator.
