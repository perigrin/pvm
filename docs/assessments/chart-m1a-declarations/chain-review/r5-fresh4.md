# chart-m1a chain-review, round 5, fresh reader J (r5-fresh4)

Revision read: worktree HEAD `8eb2c12f`; chain read live through `git zhi milestone show` and `git zhi issue list --milestone <m> --all --format json` (22 + 14 issues, bodies, blocks edges, resolutions); decision rev 4, minute, rulings, tree at the base. Read before reporting: no r1 to r4 report, repair diff or brief-r2..r5. Scratch only under the session scratchpad; no chain edit, no commit.

Recommendation: **modify** (one blocking finding, a criterion that can never pass as written).

## Blocking

### J1 BLOCKING: "the hand-kept precedence table is gone" can never go green, so the declarations resolution and its close cannot pass
- Where: milestone `chart-m1a-declarations` body, "Tables from `CORE.tpm`" criterion; the milestone's **resolution** (first clause); issue `01a24d84-bd10` (Swap in the generated tables and delete perlyPrecedence...) positive criterion 1; transitively `01a24dbb-00c0` (close: `git zhi milestone edit chart-m1a-declarations --resolve` is its first criterion).
- The command: `sh -c 'if git grep -n perlyPrecedence -- "internal/chart/*.go"; then ... exit 1; fi'`. In a git pathspec `*` crosses `/`, so `internal/chart/*.go` is every `.go` file under `internal/chart/`, tests included.
- Evidence (run at HEAD): `git grep -n perlyPrecedence -- "internal/chart/*.go" ':!internal/chart/grammar/*'` prints `internal/chart/precedence_test.go:20,21,69,203`. That file declares an unrelated package-level `var perlyPrecedence = sync.OnceValues(func() (*prectab.Precedence, error) {...})` and calls it twice. Deleting `grammar/perly.go`'s `const perlyPrecedence` (and the uses in `levels_test.go`, `refuse.go`) leaves the criterion exiting 1 on that var.
- No issue owns the fix: `grep -l precedence_test` over all 36 issue bodies and both milestone bodies finds no mention. bd10's `paths:` lists `grammar/perly.go`, `levels.go`, `levels_test.go`, `plugop*.go`, `coreshapes.go`, `refuse.go` and no `internal/chart/precedence_test.go`. So it stays red after the work is done, and it is red in three places that all gate the close: milestone criterion, bd10, resolution. This is the "criterion that can never pass" class: it exits non-zero on day one, which looks like a correct red, and stays red after the work.
- Bracket: pass case, after the grammar deletion and a rename of the test-local var (any name), the grep finds nothing and the `if` falls through, exit 0. Fail case, as the chain stands, exit 1 with the four lines above. Today it also exits 1, as expected.
- Suggested action: either add `internal/chart/precedence_test.go` to bd10's paths with a step renaming the test-local var (and say why in its "Tests this change moves"), or scope all three greps to `internal/chart/grammar/*.go`. The second is cheaper but then a surviving table elsewhere would not be caught, so prefer renaming. The same edit goes to the resolution string.

## Residual

### J2 RESIDUAL: "oracle-wrong is 0 under both scopes" passes before the own-scope work exists
- Issues `01a24d84-bdbd` positive 5 and `01a24dbb-0068` positive 2; the branching milestone's criterion 2. Command: `awk '$1=="oracle-grade:" && $2 ~ /^chart/ && NF==11 { n++; if ($9 != 0) bad=1 } END { exit bad || n < 3 }'`.
- Today `ratchet oracle` prints three `chart` lines with `wrong 0`, so n=3 and this exits 0 with no `chart-ownscope` line existing. The own-scope half is unenforced by this line; it needs `n < 6` or an explicit `chart-ownscope` count. Not blocking: the same issues' anchor criterion requires `n == 3` own-scope lines, and own-scope `wrong > 0` would trip `bad`. Suggested: change `n < 3` to `n < 6`.

### J3 RESIDUAL: the declarations body line "Every module the chart refuses while loading is listed ... Command named by its issue." yields no dry-run row
- `git zhi verify chart-m1a-declarations --dry-run` gives 10 `unverifiable:` body rows; this line is not among them (the re-base, tables, differential, M6, hand-kept, sync, RD-verdicts, G7, start-up and positional lines are). Whatever the parser does with it, it is not verified at completion until bdbd replaces it. bdbd does ("refused-module ... criterion lines"), so the chain covers it, but a dropped line is silent. Suggested: after bdbd lands, check the dry-run still shows a command row for it.

### J4 RESIDUAL: the `parse.Imports` greps also hit comments
- `git grep -nE "parse\.(Imports|Import|LibraryOperators|LibraryOperator|InfixInfo)\b"` over forest/lex/grammar non-test files matches comments today: `forest/facts.go:294`, `facts.go:1189`, `forest/resolve.go:2,19,25,30,33,333,355`, besides the real uses (`resolve.go:28,34`, `grammar/plugop.go:32,39`). The work has to reword those comments or the criterion stays red. Only `facts.go:294` is named in the File Structure. A builder will see the red and fix it; worth one line in bda3's steps.

### J5 RESIDUAL: `01a24d84-bd4c` (lexer hand-kept tables) puts a human ruling mid-chain and checks it with `grep -qi "perigrin"`
- The step "Put derive-or-list to perigrin" is a stop that blocks bd4c, then 0068, 008b, 00a1, 00c0 and every branching issue. The decomposer says so openly. The criterion would pass on any header that merely contains the word. Suggested: the orchestrator asks perigrin before dispatching bd4c's worker, and the criterion checks a `ruling:` line.

### J6 RESIDUAL: the declarations-before-fix-up edge is an issue edge plus a prose rule
- `bed5` is blocked by issue `00c0` being done; "the orchestrator completes the milestone first" is prose in bed5. If the milestone's `--state complete` gate fails after 00c0 is closed, bed5 is still in the ready set. Not a defect while the orchestrator follows its own text; noted because `git zhi next` ignores prose.

### J7 RESIDUAL: guards that depend on the machine
- bd10 guard `make chart-ratchet` exit 0 and bd30's 40 ms embedded-load budget, be15's 100 ms median-of-seven (`g7.sh`), run at milestone completion on a shared 4-CPU box with a 900 s timeout: speed keys and wall-clock budgets can flip red without a regression. The 40 ms budget has headroom over the decision's ~9 ms; be15's bound is the decision's own number. Suggested: say at the close that a timing red is re-run once on an idle machine before it is reported as a stop.

### J8 RESIDUAL: negative guards that pass today by absence
- `! git grep ... generate_core.go` (bcf5), `! git grep "internal/chart/load\"" -- forest` (bd66), `! git grep grammar.Generate -- cmd internal/psc` (bd30; psc does not call the chart before M1b) and `lexer-rooted.txt <= 122` (122 today) all exit 0 now. Each is a preservation guard paired with positive criteria that fail today, so none is a false green for its issue. The `generate_core.go` one is pinned to a file name the builder may legitimately change (the decision leaves the home to the builder); bcf5 states the home, so fine as long as a change edits the line.

## What I bracketed and found sound

- **The exit bar** (milestone criterion 1, also in 00c0's neighbours bdbd/0068). Ran the exact command text from `--dry-run` against a fake `go` printing synthetic oracle output, in a scratch git repo: exact figures equal to `bar-rdscope.txt` exit 0; one own-scope corpus 1 below exit 1; own-scope lines for two corpora exit 1; the same shortfall with one listed `exact` re-based site exit 0. An empty or missing `bar-rdscope.txt` exits 1 (m must be 3). The `\$1`/`\"` escaping survives `sh -c`. Per-marker lines have NF 12 and cannot be miscounted as corpus lines.
- **Per-site, not netted.** bdbd defines `bar-lost` per site and has `TestOracleBarLostNotNetted`; the sum criterion alone could trade sites, and the chain pairs it with `bar-lost 0`. Sound.
- **Dependency edges between the milestones.** Declarations issues have no edge into branching (the declarations milestone can close alone). Branching edges in: `aacf` to `bea2` and `be2e`; `bd83`, `bddd`, `008b` and `00c0` to `bed5`; `bdf4` and `00c0` to `bf39`; `be15` to `bf59`; `00a1` to `bf9a`. Every declarations issue reaches `00c0` through `00a1`. `bf39` is behind `0068` through `00c0`, so branching's final bar run cannot land before `bar-linear.txt` is recorded. No cycle. bed5 cannot go green early: it needs `bar-linear.txt`.
- **Floor chain.** `bar-linear.txt` is written by 0068 and read by branching's `test -s` and 00c0's Records check; the `bar-lost 0` line in it is `grep -qx`, and `0068` writes it from its own run. Sound. The baseline rename (bddd: `oracle-exact-chart` becomes own scope, RD scope is `oracle-exact-chart-rdscope`) is consistent with 0068's and branching's baseline criteria.
- **Calls that are not rulings.** G11, G12, A15 and the five decomposer calls (what "no cache" covers, the file's own declarations staying in the lexer, a library operator's end staying file-wide, census stops 0.42 per thousand and 1.25, build-then-load) are each labelled as the orchestrator's or decomposer's call with "chain-review confirms" or a stop to perigrin. None contradicts the decision or a ruling. 0.42 is twice K18's 0.21 (287/1,337,093); the 1.25 bound sits above the spike's 1.14. New branching ratchet keys go to perigrin in bf19 as a first step.
- **Milestone-body lines "Command named by its issue".** Every one of the 10 unverifiable rows has an issue that replaces it (bc88, bca2, bcf5, bd10, bd30, bd83/bda3, bdf4, be15, bdbd, plus bcd8 for the RFC line, whose bare path `docs/rfcs/0001-type-libraries.md` is parsed as a command until bcd8 replaces it). Branching's one: be81, bea2, bef8, bf19.
- **Environment.** `/opt/corpora/PerlOnJava`, `/opt/corpora/perl5`, `/home/user/perigrin/chalk` exist; `100d59c8` is an ancestor of HEAD; `git zhi milestone edit` has `--resolve`, `--resolution`, `--timeout`.

## Not re-examined
Bodies of the ~100 named `go test` criteria (cannot be run before their work; only their shape was checked: `-run '^Test$' ... | grep -q -- "--- PASS: Test ("` fails when the test is missing, skipped or not built); bc66, bcbd, bca2 and the branching lexer and forest issues' steps beyond their criteria; the minute's residual rows other than those reached through the issues above.

recommendation: modify (J1)
