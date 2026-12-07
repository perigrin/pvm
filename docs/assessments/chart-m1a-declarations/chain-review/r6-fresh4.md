# chain-review round 6: J (resumed, r6-fresh4)

Read: live chain through `git zhi` (bd10 body), HEAD `d6b52fb2`; then `r5-repair.diff` last; residual rows of r5-alignment (L26), r5-fresh2 (R7), r5-fresh3 (H2), r5-fresh (F3), r5-pushback.

## J1: settled, I release it
My bar: the grep `git grep -n perlyPrecedence -- "internal/chart/*.go"` must be able to exit 0 once the work is done, and someone must own the fix. Bias declared: it is my own bar.
- Owner: bd10's paths now list `internal/chart/precedence_test.go`; "Tests this change moves" names the rename; the deletion step says to rename the var at each use. Criterion, milestone line and resolution are unchanged, as the brief says.
- Measured, not read: scratch copy of `internal/chart` from HEAD, renamed the test-local var in `precedence_test.go` and the grammar's `perlyPrecedence` in `perly.go`, `levels_test.go`, `refuse.go`; the exact criterion command exits 0. Without the test-file rename it still exits 1 (my round-5 run). No other `.go` file outside `internal/chart` mentions the name.
- What it also had to change: the milestone line and resolution (same command, now satisfiable), and 00c0's `--resolve` (first clause is this grep). Nothing else mentions the test var. The new RFC-amendment step names `perlyPrecedence` in a `.md`, which the `*.go` pathspec does not read.
- Broke: nothing found. The rename is behaviour-neutral and the "digests must not move" sentence still holds.

## Residual rows scanned for promotion
L26 (anchor `r` from this run vs `b` from base; per-site `bar-lost 0` unaffected), R7 (re-based site format single token), H2 and F3 (oracle subject names `chart`/`chart-ownscope` keep meaning through the baseline rename), and my own J2 to J8: none promoted. R7 is the closest: if a builder writes a two-token site, `$2` is not `exact`, `r` is 0, and the anchor tightens, so it fails loudly rather than passing, and bdbd's per-site check is the authority. J2 (`n < 3`) remains covered by the own-scope presence checks.

## Not re-examined
Anything outside bd10's paths and steps; the branching milestone.

recommendation: accept
