# chain-review round 3: pushback (plan quality), prefix P

**Recommendation: modify.** Blocking: 1. Residual: 11.

Both of my round-2 blocking findings, P6 and P16, are settled by their repairs. Re-run, the round-1 releases P1 to P5 still hold.

One new blocking finding, P19, comes from the P16 repair. B6 now edits and tests `internal/chart/cmd/g7`, but `cmd/g7` is created by A17, and no edge orders A17 before B6. The repair is one line.

## What I read

- **Tree:** `e2cd8588`.
- **Chain:** read live through `git zhi milestone show … --format json` and `git zhi issue list --milestone … --all --format json`. It has 36 issues, all pending.
- **What changed since my round-2 snapshot:**
  - bodies: O1, A17, B1, B6, B7, C4 and F5;
  - the branching milestone body;
  - edges: none.
- **Dry-runs:** my own `verify --dry-run` output equals `dryrun-*-r3.txt`, sorted: 320 rows, 12 of them `unverifiable:`.
- **Graph:** still a DAG. The critical chains are unchanged: 13 in declarations, 12 in branching, 20 across both.
- **Commands run:** every extracted command except `go test`, the ratchet, `make` and `milestone edit`. The tree was clean afterwards.
  - The green-today set is round 2's set plus O1's repaired Isolation guard. That guard is a regression guard, and its greenness is the point.
  - Every Records, resolution and state check is still red today.
  - Every G7 record check is still red today.
- **Order:** I read `r2-repair.diff` last. It accounts for every change I found.

## My blocking findings

I am biased toward finding my own bar met. For each repair I predicted the knock-on changes first, then hunted for breakage.

### P6: settled, released

- **Prediction.** Every quoted `--state complete` needs `--timeout 900`, and 900 s must cover the slowest criterion. The ratchet's record is 455 s, about 8 min under load.
- **Checks.**
  - All five mentions of `--state complete` carry `--timeout 900` with its reason: B7's Context, C4, F5, and the branching body twice. `grep -o` over every body finds no mention without it.
  - `git zhi milestone edit --help` lists `--timeout`.
- **Residual.** The gate's total wall time is large: about ten oracle runs, several `make test` runs and two full ratchets. See P11.

### P16: settled as stated, released; the repair introduced P19

- **What it fixed.** B6 now owns `cmd/g7/main.go` and `main_test.go`. It has a step to print `branching=` from the options passed to the entry point, and the criterion `TestG7ReportsBranchingOption`, which is red today. A17 prints `branching=off` until then.
- **What it does not fix.** Whether B6 can do that work at its own commit. See P19.

### P1 to P5: re-run, still hold

- **P1.** All Records and resolution checks in A14, C4 and F5 are red today. Each body still has exactly one `## Records` heading.
- **P2.** C4 → B7 is present.
- **P3.** No criterion sets `G7_RECORD`.
- **P4.** O1 still blocks A2 and B1. No new path outside `internal/chart` was introduced: `cmd/g7` is under `internal/chart`.
- **P5.** A2 and A5 are unchanged since round 2.

## Blocking

### P19: BLOCKING. B6 edits and tests `cmd/g7`, which A17 creates, and nothing orders A17 first

- **Where:**
  - branching: B6 (`01a24d84-bebf`);
  - declarations: A17 (`01a24d84-be15`).
- **Evidence.**
  - `internal/chart/cmd/` holds only `ratchet` today. A17's paths mark `internal/chart/cmd/g7/main.go` as new.
  - B6's blockers are B4 and B5 only. Neither A17 nor anything downstream of it reaches B6. I walked the reversed edges: B6's ancestors are B1–B5 and O1.
  - A17 sits late in declarations, after A15 and A9. The branching body says B1–B6 "may run in parallel with chart-m1a-declarations". So B6 is normally ready before `cmd/g7` exists.
  - Once B6 is ready, its criterion `go test ./internal/chart/cmd/g7 -run "^TestG7ReportsBranchingOption$"` names a package that does not exist. B6 cannot go green at its own commit. Its alternative is to create `cmd/g7` itself, which collides with A17's issue, which creates the same file.
- **Suggested action.** Move B6's `cmd/g7` step, its two paths and the criterion to B7.
  - B7 already waits for C4, and C4 is after C2, which is after A17. So `cmd/g7` exists by then.
  - B7 is also the issue that turns the option on.

  The alternative is an A17 → B6 edge. That serialises B6, which is off the critical path today, behind most of declarations.

## Residual

I re-read every residual in `r1-alignment.md`, `r1-pushback.md`, `r2-alignment.md`, `r2-pushback.md` and `r2-fresh.md`. I promote none:

- **F5 (fresh) and L10 (alignment):** RD's scope deciding the sites the own scope marks makes `bar-lost` rise by construction. This is the stop that G12 already sends to perigrin. The chain expects that stop; it does not contradict anything.
- **F11 (fresh):** `TestLoaderMatchesRDModuleFactsNonEmpty` may be unpassable if one of RD's 69 modules has empty facts. That is plausible but not shown. I did not enumerate RD's loads.
- **F3 (fresh) = P14:** the oracle-mode subject names remain a wording gap, now raised by two participants.

| Id | Status | What remains |
|---|---|---|
| **P7** | carried | A `make chart-ratchet` exit of 0 does not gate `oracle-exact-*`. `lex-overhead` (1.202 against ≤ 1.3) is the only timing gate, and nothing re-measures it once branching is on. |
| **P8** | carried | These still cannot fail: A9's `psc` grep (also F14 and L15); `! env -u T1_CORPUS …` in B1, B5 and B6; `! G7_BOUND_MS=1` in A17 and F2, which asserts an exit code rather than a message; A7's `generate_core.go` filename. |
| **P9** | carried, joined by F6 and F15 | B9's miss and absent gates read only the committed baseline. `measureTDT` skips perl.git (F6). The new keys are not in `mayNotRise` (F15). |
| **P10** | carried | A11 still has 20 criteria. |
| **P11** | carried | The cross-milestone critical chain is 20 long. Declarations' completion gate, now run with a per-criterion timeout of 900 s, sits on it. |
| **P12** | carried (F8) | A9's 40 ms wall-clock test still runs inside the parallel `make test`. |
| **P13** | carried (= L6) | Still 12 `unverifiable` rows, plus the lines that yield no row at all. C4 and F5 still do not check that no "Command named by its issue" remains in `.body`. |
| **P14** | carried (= F3) | A15 still does not name the oracle-mode subjects after the swap. |
| **P15** | carried | B1's repaired census stop now applies 0.42 to one `aggregate-rate` line, matching its stated basis of 287 sites in 1,337,093 tokens (bracket below). The 1.25 cost basis is corrected. I accept both. |
| **P17** | carried | O1 gates every start except A1. |
| **P18** | carried (= L21, F16) | B7's precondition that declarations is completed is still prose. B7 has no step reading `jq -r .state`. |

**B1 bracket.** I ran the repaired awk against fixtures:

| Fixture | Result |
|---|---|
| `aggregate-rate 0.21` | pass |
| `0.43` | fail |
| line missing | fail |
| line duplicated | fail |
| `2.1e-01` | pass |
| per-corpus 0.5 under an aggregate of 0.21 | pass, which is intended |

I also note fresh's F7: the `oracle-wrong` criteria use `n < 3`, so they pass while one scope is missing. That is residual and belongs to fresh.

## What I did not re-examine

- I ran no `go test`, ratchet or `make`.
- I did not judge L19's repair to B7 (removing `TestFixupLibraryInfixWord`) beyond confirming that the test and its criterion are gone and that `TestFixupPerConstructRule` remains.
- I did not re-read issue bodies the diff leaves untouched, beyond their extracted commands.
- I did not recount K18's per-corpus split behind fresh's F2.
