# chain-review r2: pushback (plan quality), `chart-prune-at-recognition`

**Verdict: pass.** No blocking finding is held, promoted or new. PB2 to PB11 stand as round-1 residuals.

## PB1: released

**What I checked:**
- `git zhi verify chart-prune-at-recognition --dry-run` now extracts 102 commands. None of them contains `01a2` or `issue show`.
- 8390's `## Acceptance Criteria` has 9 checkbox lines, down from 11. Both criteria keyed on the issue id are gone.
- Its sequencing step is now a one-line pointer to the new edge. Nothing on it is runnable.
- On `01a2200c-112e`:
  - `blocked_by` is `["01a243c1-8390-…"]`;
  - its state is still `pending`;
  - its body ends with the "**Sequenced after `chart-prune-at-recognition`**" paragraph;
  - the "Every forest-equality differential … pass" criterion still sits above that paragraph.
- In the milestone's Records, the D5 and F2 rows name the edge and the note, and the repair bullet is present.

The order is now held by the chain rather than by a criterion, and no criterion reads another milestone's issue. That answers PB1.

## Residual rows from both round-1 reports: none promoted

- **AL3** (the rule-level record is written by `refuseRules`, not `refuseAll`, and nothing checks its removal). I confirmed this at origin/pu:
  - `recognize/judge.go:267` is `refuseRules`;
  - its comment cites `Chart.RuleRefused`;
  - `refuseAll` is at line 276.

  This is the row nearest to blocking. Text that names the wrong function could send a worker into `refuseAll`, whose per-parent records §3.3 keeps. I hold it residual for two reasons:
  - the decision, the prototype (which deletes `refuseRules`) and 7964's "take the prototype's form" all point the right way;
  - a `refuseAll` that lost its per-parent records would break `alt`, and with it `TestBuildKeepsAlternativeOfDeadContext` and the differentials.

  I endorse AL3's fix: add `-e refuseRules` to 7964's first criterion.
- **AL2, AL4, AL5, AL6, AL7.** I agree each is residual.
  - AL4 is covered at the issue boundary by 7964's six-test criterion.
  - AL6 is cheap to add and worth taking.
  - AL7 should be done before execute starts.
- **PB2 to PB11** (mine). Unchanged, and still residual.
  - PB3 is the most worth acting on. 7964's criteria named for the prune are green on pu. The one criterion that fails without the prune does so only indirectly: the "one commit" check needs `set-digest.golden` to move.

## New

- None blocking.
- **One note, not a finding.** The new edge crosses milestones. If the exit is unmet, 808c stops the milestone, so 8390 never closes and `01a2200c-112e` stays blocked until perigrin decides. That is what "Prune first" asks for, and the appended note says so.
