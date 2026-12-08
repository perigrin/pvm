# chain-review round 4: pushback (plan quality), prefix P

**Recommendation: modify.** Blocking: 1. Residual: 12.

P19 is settled and I release it. The G2 repair introduces a new blocking finding, P20. Its anchor criterion ignores §3's re-base clause, so it can go red on the outcome the decision explicitly allows. That makes A14 and C1 unpassable whenever a site is legitimately re-based.

This round was kept lean after a rate-limit interruption. What I skipped is listed at the end.

## What I read

- **Tree:** `60ce774f`.
- **Chain:** read live through `git zhi milestone show` and `issue list --all --format json`. It has 36 issues, all pending.
- **Edges:** none changed since round 3, and the graph is still a DAG.
- **What changed since my round-3 JSON snapshot:**
  - bodies: A14, A17, B6, B7, B8, C1 and F1;
  - the declarations milestone body's exit-bar line, which is now runnable.
- **Order:** I read `r3-repair.diff` and the round-3 reports after these checks.

## P19: settled, released

I am releasing this against my own bar.

- **Prediction.** For the repair to work, the `cmd/g7` work had to move to an issue downstream of A17, and B6 had to stop naming `cmd/g7`.
- **Checks.**
  - B6 has no `cmd/g7` path, step or criterion.
  - B7 now carries `cmd/g7/main.go`, `main_test.go`, the step and `TestG7ReportsBranchingOption`.
  - B7 descends from A17 through the live edges A17 → C2 → C3 → C4 → B7, so `cmd/g7` exists when B7 starts.
  - F2's `branching=on` checks follow B7 through B8 → B9 → F2.
  - A17 now names the fix-up issue as the one that makes `cmd/g7` report the option.
- **What I hunted for.** Breakage from the move. I found none: B7 is also the issue that turns the option on, so the report and the flip land together.

## P20: BLOCKING, new. The G2 anchor ignores §3's re-base, so it fails on the case the decision allows

- **Where:**
  - declarations: A14 (`01a24d84-bdbd`), C1 (`01a24dbb-0068`), and the milestone's exit-bar line;
  - branching: F1 (`01a24d84-bf39`).
- **Evidence.**
  - The decision's §3 (line 42 of the design doc) says: "If the bar falls only because a run-time `require` no longer supplies facts that RD's file-wide scope gave, it is re-based on those sites, each listed".
  - A14 implements that clause in `bar-lost`, which is "less listed re-based sites", and C1 and F1 keep `TestRebasedSitesListed`.
  - The new anchor compares the live `chart-ownscope` exact sum against `bar-rdscope.txt`'s `chart` exact sum with no allowance: `o >= b`.
  - **Bracket**, using fixture files with three lines on each side:

    | Case | Result |
    |---|---|
    | equal sums | pass |
    | own-scope sum 1 below | fail |
    | own-scope sum above | pass |
    | one own-scope line only | fail |

    The failing case is exactly the outcome the clause covers. A single listed re-based site (an RD-scope exact site lost because a run-time `require` gives nothing) leaves `bar-lost` at 0 and the anchor red, unless positional gains elsewhere happen to cover it.
  - So A14 and C1 can be unpassable on a legitimate outcome. The milestone exit line and the declarations completion gate inherit the same contradiction.
  - F1 and B8 now call this anchor going red "the stop that goes to perigrin". That makes a decision-sanctioned re-base into a stop, which contradicts §3 rather than enforcing it.
- **Suggested action.**
  - Lower the anchor by the listed re-based sites, as `bar-lost` already is. Add the count of `rebased-sites.txt` entries whose RD-scope bucket is exact to the own-scope side: `o + r >= b`.
  - Or state in A14 and C1 that the anchor is reported, not gated, while `rebased-sites.txt` is non-empty.

  Whichever is chosen, F1 and B8's "anchor red is the stop" sentence should then say that a red anchor after re-base is the stop.

## Earlier releases: still hold

I re-checked P1 to P6 and P16 against the live chain:

- The Records, resolution and state checks are unchanged since round 3, still read `.body`, `.resolution` or `.state` through `jq`, and still have exactly one `## Records` heading.
- No criterion sets `G7_RECORD`.
- `--timeout 900` is still on every `--state complete` mention.
- C4 → B7 and O1 → A2, B1 are still in place.
- A2 and A5's statement counts are untouched since round 3.

I did not re-run the green-today sweep this round.

## The unedited A14 step, which the brief asked me to judge: residual (P21)

- **The problem.** A14 still says to replace the exit-bar line "with this issue's commands". That line now already carries the anchor command. verify runs only the last span on each line, so A14 putting its `bar-lost` command there would silently drop the anchor from the milestone body.
- **Why it is residual.** The anchor survives in A14's and C1's own criteria, and the completion gate runs those.
- **Suggested action.** Tell A14 to add its `bar-lost` command as a separate checkbox line and leave the anchor line as it is.

## Residuals: none promoted

I scanned the round-3 reports from alignment, fresh and fresh2:

- **L24** (nothing ties `cmd/g7`'s options to B7's flip): settled in practice by moving the work to B7.
- **F18** (nothing tests the position half for a library `:infix` word): residual.

My own residuals stand as in round 3:

| Id | Subject |
|---|---|
| P7 | ratchet exit 0 does not gate `oracle-exact`; `lex-overhead` |
| P8 | checks that cannot fail |
| P9 | baseline-only branch gates |
| P10 | A11 sizing |
| P11 | critical chain 20 |
| P12 | 40 ms test inside `make test` |
| P13 | no "Command named by its issue" backstop |
| P14 | oracle subject names after A15 |
| P15 | the calls, and a predictable F1 stop |
| P17 | O1 gates every start except A1 |
| P18 | B7's completion precondition is prose |

Together with P21 that makes 12 residual. P14 interacts with P20: if A15 renames the oracle subjects, the anchor's `chart` and `chart-ownscope` reads invert as well.

## What I did not re-examine

- I did not re-run the full set of extracted commands.
- I ran no `go test`, ratchet or `make`.
- I did not re-read the round-3 residual rows in full; I scanned their headings.
- I did not re-read issue bodies that are unchanged since round 3.
