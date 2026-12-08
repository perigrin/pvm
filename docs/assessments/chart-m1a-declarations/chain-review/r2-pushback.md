# chain-review round 2: pushback (plan quality), prefix P

**Recommendation: modify.** Blocking: 2. Residual: 11.

The repairs settle all five of my round-1 blocking findings. Two blocking findings remain:

- **P6**, promoted from residual. Completing the declarations milestone is now a stated precondition of B7, and the completion command as quoted will time out.
- **P16**, new, introduced by the P3 repair. Nothing ever makes `cmd/g7` report the branching option. So F2's `branching=on` cannot go green except by typing it.

Both are one-line repairs.

## What I read

- **Tree:** `d07bf9af`.
- **Chain:** read live through `git zhi milestone show … --format json` and `git zhi issue list --milestone … --all --format json`. It has 36 issues, all pending, with the same key map as round 1.
  - I diffed each live body against my round-1 snapshot before opening `r1-repair.diff`, which I read last.
  - The diff accounts for every change I found.
- **Fresh dry-runs:** my own `git zhi verify <m> --dry-run` output equals `dryrun-*-r2.txt`, sorted: 194 rows in declarations and 124 in branching (the `wc` counts of 195 and 125 include a trailing line). 12 rows are still `unverifiable:`.
- **Dependency graph:** still a DAG. Exactly two edges changed:
  - C4 → B7 was added;
  - O1 now also blocks A2 and B1.
- **Critical chain:**

  | Scope | Length | Path |
  |---|---|---|
  | declarations | 13 | O1 A2 A3 A4 A5 A7 A8 A15 A16 C1 C2 C3 C4 |
  | branching | 12 | unchanged |
  | across both | 20 | was 17 |

- **Commands run:** every extracted command except `go test`, the ratchet, `make` and `milestone edit` (103 of 318), with `sh -c` from the repo root. The tree was clean before and after. 13 are green today:
  - **regression guards:** the `oracle-wrong 0` greps and `lexer-rooted ≤ 122`;
  - **F5's resolution grep** (`jq -r .resolution | grep tdt-branch-miss`): a legitimate guard, since the resolution has carried that clause since creation;
  - **round 1's P8 shapes, unchanged:** A7, A9, `G7_BOUND_MS=1`;
  - **A11's `load`-import guard.**

  None of the repaired checks is green today.

## My round-1 blocking findings

I am biased toward finding my own bar met. Before checking each repair, I wrote down what else it would have to change, and then hunted for what it broke.

### P1: settled, released

- **Prediction.** The new form must:
  - read a field and not the document;
  - survive the copied minute above `## Records`;
  - not pick up issue bodies;
  - still go green once Records is written.
- **Checks.**
  - Each body has exactly one `## Records` heading, and nothing follows it today.
  - All seven Records and resolution checks in A14, C4 and F5 are red today.
  - I bracketed the passing case. The live body with a Records line appended, piped through `jq -r .body | awk "/^## Records/,0" | grep -q parse-calls-m6.txt`, gives rc 0; today it gives rc 1.
  - F5's `jq -r .state | grep -qx completed` reads `open` today.
  - The `sh -c '…awk "/^## Records/,0"…'` quoting has no `$` inside the double quotes, so it survives the shell.

### P2: settled, released, with a residual (P18)

- **Prediction.** The fix must:
  - add C4 → B7 without creating a cycle;
  - add the ordering that no edge can express, namely completion before B7;
  - drop the branching body's "waits for the bar run and verdict reading" wording.
- **Checks.**
  - C4 → B7 is present, and the graph is acyclic.
  - B7's Context and the branching body, both in the opening paragraph and in "Where it joins", now say that the orchestrator completes chart-m1a-declarations before dispatching B7.
  - B1–B6 still run in parallel. They change nothing in production, so the completion gate's linear-stream criteria still measure the linear stream.
- **What remains.** The ordering is still prose aimed at the orchestrator (rung 4), and B7's steps do not check it. See P18.
- **What the repair exposed.** The quoted completion command is now on the critical path. See P6.

### P3: settled for what it named, released; the repair introduced P16

- **Prediction.** If `g7.sh` stops writing by default, then:
  - every criterion must call it bare;
  - only the Steps may set `G7_RECORD=1`;
  - F2 must key on something a re-run cannot produce;
  - the `branching=` value has to come from somewhere real.
- **Checks.**
  - No criterion sets `G7_RECORD`. Every `sh internal/chart/offline/g7.sh` row is bare.
  - A17's added cksum criterion fails if the record changes.
  - F2 and the branching body key on `^median .* branching=on`.
  - A re-run of A17's criteria, whether at A17's close or at the completion gate, can no longer satisfy F2.
- **What it broke.** The `branching=` value. A17 says it is "read from the binary … (`off` until chart-m1a-branching adds the option)". That is P16.

### P4: settled, released

- **Prediction.**
  - O1's list must cover every non-`internal/chart` path that any body edits.
  - Every issue that edits one must be downstream of O1.
- **Checks.** I grepped every `- paths:` line for paths outside `internal/chart`. Every one is on O1's list, or falls under "their tests" (`internal/lexer/branch_test.go`, `testdata/mode-off-tokens.golden`) or "a differential test in `internal/parse`". The issues that edit those paths, and how they reach O1:

  | Issues | Route from O1 |
  |---|---|
  | A2, B1, B5 | direct |
  | A3, A4, A5, A9, A10, A11 | through A3 |
  | C2, F3 | through the chain |

- **The extra paths beyond my two.** These are three `docs/` files, `tpm-differences.txt` and the two verdict readings. They stay within the finding: L5 and P4 both asked for one complete question. Widening the question now is cheaper than a second question later.
- **Cost of the repair.** O1 now gates every start except A1. See P17.

### P5: settled, released

- **Checks.**
  - A5's entrypoint now says `CORE.tpm` holds no file-test entry and that the 27 are added as new statements.
  - A5's moved tests name `TestTPMStatementCounts` going from 2,920 to 2,947. I recounted the base: 2,920 / 381 / 55 / 27.
  - A2's criterion is the same test name, so re-running it at completion checks the moved count and stays green. A5's added guard duplicates A2's criterion, which does no harm.

## Blocking

### P6: BLOCKING, promoted from residual. The completion command B7 quotes as its precondition will time out

- **Where:** branching B7 (`01a24d84-bed5`, Context), C4 (`01a24dbb-00c0`), F5 (`01a24d84-bfb8`).
- **Evidence.**
  - B7 now requires "`git zhi milestone edit chart-m1a-declarations --state complete` passing" before it is dispatched.
  - `git zhi verify --help` gives a per-command timeout of 300 s by default.
  - Declarations' completion gate runs `make test` criteria: the milestone body, C3, and C4's `--resolve`. This repository's records give `make test` 341 s.
  - It also runs `make chart-ratchet` criteria in A8 and A13. The ratchet takes 455 s, or about 8 min under load.
  - Each of those times out. The command as quoted therefore fails, and B7 cannot be dispatched.
  - `grep -c -- --timeout` over every issue body and both milestone bodies returns 0.
  - In round 1 this was residual, because completion was nobody's precondition. Now it gates the whole branching fix-up.
- **Suggested action.**
  - Quote `--timeout 900` in B7's Context, and in C4's and F5's close text.
  - Or name the timeout once in each milestone's Context and refer to it.

### P16: BLOCKING, new. No issue makes `cmd/g7` report the branching option, so F2 can only go green by typing

- **Where:**
  - branching F2 (`01a24d84-bf59`), B6 (`01a24d84-bebf`), B7 (`01a24d84-bed5`), and the branching milestone's G7 line;
  - declarations A17 (`01a24d84-be15`).
- **Evidence.**
  - A17 writes `cmd/g7` before the option exists: "`branching=` … read from the binary and never typed into the script (`off` until chart-m1a-branching adds the option)". At A17, the binary can only print a fixed `off`.
  - B6 adds the option. Its paths are `lex/…` and "the chart's parse entry point".
  - B7 turns the option on. Its paths are `forest/fixup.go`, `resolve.go`, the entry point, `port_*_test.go` and the baseline.
  - F2's only path is `g7-timings.txt`.
  - No issue's paths, steps or criteria include `internal/chart/cmd/g7`. A `grep` for `cmd/g7` across all bodies outside A17 and F2 finds nothing.
  - So after B7, `G7_RECORD=1 sh g7.sh` still records `branching=off`, and F2's `grep -q "^median .* branching=on"` cannot pass. The cheapest path to green is hand-editing the committed record, which is check 8's fabrication shape. The repair moved P3's cheap path from re-running the script to typing into the record.
- **Suggested action.**
  - Add `internal/chart/cmd/g7/main.go` to B6's paths, with a step: `cmd/g7` reports the option from the options it passes to the entry point.
  - Add a criterion that is red until that is done, for example `TestG7ReportsBranchingOption`.
  - Or have A17 report the entry point's resolved options generically, so that the option's arrival changes the report without an edit.

## Residual

Carried from round 1, unchanged unless noted. I also read every row of `r1-alignment.md`; none is promoted here.

### P7: residual, carried

`make chart-ratchet` exiting 0 does not gate `oracle-exact-*`. Its only timing gate is `lex-overhead` at ≤ 1.3, against a baseline of 1.202. Nothing re-measures `lex-overhead` once branching is on.

### P8: residual, carried

The checks that cannot fail are still present:

- A9's `psc` grep (which L15 also raised);
- `! env -u T1_CORPUS …` in B1, B5 and B6;
- `! G7_BOUND_MS=1 …` in A17 and F2, which asserts an exit code rather than the message;
- A7's `generate_core.go` filename.

### P9: residual, carried

B9's miss and absent gates read only the committed baseline.

### P10: residual, carried

A11 has 20 criteria. Split it.

### P11: residual, updated

The critical chains are now 13 in declarations, 12 in branching, and 20 across both. C2's six interleaved full ratchets and declarations' completion (with P6's timeout) both sit on the cross-milestone path.

### P12: residual, partly settled

A17's tree mutation is gone. `TestEmbeddedLoadWithinBudget` (40 ms) still runs inside the parallel `make test`.

### P13: residual, carried; alignment's L6 sharpens it

- The 12 `unverifiable` rows, plus the lines with no backtick at all that L6 found, are still replaced only by their owners' Steps.
- C4 and F5 still have no criterion that no "Command named by its issue" remains in `.body`.
- Now that the `jq -r .body` form is established in C4 and F5, the check costs one line:
  `sh -c '! git zhi milestone show <m> --format json | jq -r .body | grep -q "Command named by its issue"'`.

### P14: residual, carried

A15 is still silent on the oracle-mode subject names. A14 and C1 depend on `chart` and `chart-ownscope`.

### P15: residual, carried

My view of the calls is unchanged. I endorse alignment's L10 point that G12 plus A15 makes F1's `bar-lost 0` stop predictable. The cheapest place to size it is B1's census: count the points that follow an unread import. Then the stop fires before B2–B9 rather than at F1. This is not promoted, because the stop is designed in and goes to perigrin.

### P17: residual, new

- **What the repair did.** It routed O1 to A2 and B1. As a result, every start except A1 now waits for perigrin's answer to O1, and the cross-milestone chain grew from 17 to 20.
- **Why it matters.**
  - A2 needed O1 only for one technical-writer step on `internal/parse/declarations/README.md`.
  - B1 needed O1 only for a conditional lexer hook.
- **Suggested action.** Moving A2's docs step into A3, which is already after O1, would have kept A2 parallel. This is acceptable as it stands; flagged for the execute plan.

### P18: residual, new

- **The gap.** B7's "completes chart-m1a-declarations before dispatching" is prose only. A worker dispatched on B7 after C4 has no step that checks the precondition.
- **Suggested action.** Make B7's first step:
  `git zhi milestone show chart-m1a-declarations --format json | jq -r .state` reads `completed`; if not, stand down and report.

## What I did not re-examine

- I did not re-bracket A1's, A4's, C1's or B1's awk. Their rows are unchanged from round 1.
- I did not run any `go test`, the ratchet or `make`.
- I did not judge alignment's L2 repair (B1's library-infix row and `TestFixupLibraryInfixWord`) beyond checking that its criterion is well formed and red.
- I did not re-read issue bodies the diff does not touch, beyond the extracted commands.
