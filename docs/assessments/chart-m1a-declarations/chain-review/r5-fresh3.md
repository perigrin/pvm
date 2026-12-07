# chain-review round 5: fresh reader H (fresh3), resumed

I read the live chain through `git zhi` on 2026-12-07: `milestone show` and `issue list --all --format json` for both milestones. I also read `brief-r5.md`, the `r5` dry-runs and, last, `r4-repair.diff`.

**Recommendation: accept.** Nothing is blocking. I release H1, and H2 stays residual.

## H1: settled. I release it.

**What I said the repair had to change.** Every aggregate `own >= RD` criterion: the bar issue's anchor (`bdbd`), C1's anchor and baseline line (`0068`), the declarations exit-bar line, the branching milestone's floor line, and the branching final bar run's anchor and baseline line (`bf39`).

**What it changed.** All seven, which I found in the live chain:
- declarations milestone: 1;
- `bdbd`: 1;
- `0068`: 2;
- branching milestone: 1;
- `bf39`: 2.

Each now subtracts `r`. A grep of `dryrun-*-r5.txt` finds no aggregate `>= b` left without `- r`. The diff touches only these criteria, the matching prose and the format definition in `bdbd`.

**Against my own bar.** I bracketed the baseline form in scratch with `oracle-exact-chart 8416`, `oracle-exact-chart-rdscope 8524` and `oracle-bar-lost 0`. The case is round 4's 108 re-based sites against 8,524.
- 108 listed `exact` lines: the criterion exits 0. The legal close now passes.
- 107 lines: it exits 1. An under-listed re-base still fails.

**How the count reads the file.** I ran the snippet on a sample file.
- `#` lines, blank lines, a one-field line and a `wider` line are not counted: the sample gives `r=1`.
- A missing file gives `r=0`, so before any re-base the criterion is the old one.
- Only sites whose RD-scope bucket is `exact` lower the bar, which is right: only those could have been lost.

**The format addition** (`<site> <rd-bucket> <cause>`, `#` comments) stays within H1. It narrows D18's "bucket and cause" into something a command can count, and it changes no other criterion. `TestRebasedSitesListed` still holds each line to a run-time `require` cause, so the subtraction cannot be padded with arbitrary sites.

## What the repair might have broken

I found nothing.
- The anchor's three-lines-per-side guards (`m == 3 && n == 3`) and the `b + 0 > 0` guards are kept.
- The `oracle-bar-lost 0` term is unchanged.
- Quoting survives `sh -c`: `!~` inside double quotes in a non-interactive shell is not history-expanded. The bracket above ran these commands verbatim.

## Residuals

- **H2 (round 4) stands as residual.** `bddd` still does not say that the oracle-mode subjects `chart` and `chart-ownscope` keep their meaning through the key rename. The later criteria would go red, so this is caught rather than silent.
- **Promotion.** I scanned the residual rows for promotion and promote none.

## Not re-examined

- No test or ratchet run.
- The rest of the issues, beyond the criteria the repair touched.
- The other participants' released findings.
