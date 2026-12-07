# chain-review round 5: pushback (plan quality), prefix P

**Recommendation: accept.** Blocking: 0. Residual: 12.

P20 is settled, and I release it against my own bar. I found nothing that the repair broke. I promote no residual. On my side this round is the fixed point.

## What I read

- **Tree:** `8eb2c12f`.
- **Live chain:** read through `git zhi issue list --all --format json` and `git zhi milestone show <m> --format json`, for both milestones.
- **Dry-runs:** `dryrun-declarations-r5.txt` and `dryrun-branching-r5.txt`.
- **Repair:** I read `r4-repair.diff` last, as the brief asks. Its prose matches the live bodies.

## P20: settled, released

- **My prediction.** A complete repair had to do four things:
  1. lower every aggregate comparison against RD's scope by the listed exact re-based sites, covering the anchor in A14, C1, F1 and the declarations exit-bar line, and the baseline in C1, F1 and the branching floor line;
  2. make that count computable from a defined file format;
  3. keep the three-lines-each-side guards;
  4. reword the "anchor red is the stop" sentence in B8 and F1.
- **What I found.** The live chain does all four. Both milestone bodies carry the `r` term once each.
- **Brackets.** I ran the extracted anchor command against fixture files. The ratchet run was replaced by a fixed oracle file, and RD's side was 3 × 10.

  | Case | Exit |
  |---|---|
  | equal, no `rebased-sites.txt` | 0 |
  | own-scope 1 below, no file | 1 |
  | 1 below, one listed `exact` site | 0 |
  | 1 below, listed site's RD bucket `wider` | 1 |
  | 2 below, one listed `exact` site | 1 |
  | 1 below, tab-separated line | 0 |
  | 1 below, `#` comment line, indented or with `exact` as field 2 | 1 |

  So the anchor passes on exactly the case §3 allows. It still fails on an unexplained loss, and on a listed site that was not exact under RD's scope. The baseline form `a >= b - r`, with `l == 0` and `b > 0`, has the same shape, so I did not bracket it separately.
- **Can `r` be inflated to buy a pass?** No. The listed sites are bound to the run by A14's `TestRebasedSitesListed`. That test requires that each list equals the run's, and that each site is a run-time `require` site in the tree, with its bucket. Its mutation proof is still in place.

## The added line format: within the finding

A14 now defines the format as `<site> <rd-bucket> <cause>`, with `#` marking a comment. That is the least needed to make `r` computable, and it adds no obligation beyond what D18 already required: "each site with its bucket and cause". I judge it within the finding.

## What the repair might have broken

- **Exit-bar line versus A14's step.** A14's step still replaces the declarations exit-bar line with its own commands. The anchor in A14's own criterion now also carries `r`, so whichever line survives, the completion gate runs the re-base-aware anchor. P21 stays residual.
- **Missing file.** `r` falls back to 0, so before A14 writes the list the anchor is the plain round-4 comparison. That is correct.
- **When `b` is measured.** `b` comes from M1a's start, while `r` counts this run's RD-scope buckets. A site whose RD bucket changed between the two would skew `r` by one. RD's scope is frozen, so I judge this not reachable. I recorded it here and did not raise it.

## Earlier releases

The repair changed only the aggregate criteria and the B8 and F1 prose. P1 to P6, P16 and P19 rest on other lines, and those are unchanged, so I did not re-run them.

## Residuals: none promoted

I scanned every row again. Their subjects are untouched by the repair, so nothing moves.

| ID | Subject |
|---|---|
| P7 | ratchet exit 0 does not gate `oracle-exact` |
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
| P21 | A14's step replaces the exit-bar line |

## What I did not re-examine

- I ran no `go test`, ratchet or `make`. The brackets used a fixture oracle file.
- I did not bracket the baseline form `a >= b - r` separately.
- I did not re-read issue bodies the repair left untouched.
- I did not re-read the other lenses' round-4 reports.
