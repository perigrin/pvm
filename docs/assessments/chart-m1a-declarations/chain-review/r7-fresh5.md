# chain-review round 7, K (fresh5, resumed)

Recommendation: **accept**. Blocking: 0. Residual: 6 carried (K2 to K7, unchanged).

Read: live chain via `git zhi issue list --all --format json` (bodies of be15, bf59, bcf5, be2e carry the repaired text), `r6-repair.diff`, `brief-r7.md`. Revision `d6b52fb2` plus later docs commits.

## K1: released

Checked against the tree, where none of the named files or tests exist:
- be15/bf59 "can go red": `test -f g7.sh || exit 1; ...` exits 1 on the missing script, so the criterion is red before the work (run: rc 1). After the work it needs exit exactly 1 and the text `G7 bound exceeded`; 127, a build failure and a chalk mismatch cannot satisfy it, and be15's script description now says other failures exit non-1. Shell logic is sound (`s=$?` captured before the test; `[ $s -eq 1 ] && printf | grep -q`).
- be15 "no go run": `test -f ... && ! grep` is red before (rc 1).
- bcf5 spelling grep: `test -f generate_core.go && ! git grep` is red before (rc 1).
- be2e/bea2/bebf `T1_CORPUS` criteria: `grep -q "func TestX(" <pkg>/*_test.go && ! env -u ... go test ...` is red before (rc 1 for be2e, rc 1 for bea2's guard); the globs match existing `_test.go` files in `internal/chart` and `internal/lexer`.
- Nothing broke: no criterion lost its positive pair, and each edit is confined to one criterion line plus be15's script description.

I know of no other `!` criterion over a file the chain creates; the remaining ones (loader import in forest, `psc` start-up, `scope.go`, README phrases) test files that exist.

## Residuals re-read, none promoted

K2 (unset `T1_CORPUS` falls back to the in-tree copy): still residual. The guard now requires the test to exist, so it is no longer vacuous; a builder who follows the in-tree convention gets a visible red and can add the skip, so it does not strand work. K3 (spelling grep against by-name anchors): residual, the anchors may sit in `perly.go`; a red surfaces at the issue's own commit and the fix is local. K4 (key ruling asymmetry), K5 (wrapped phrase greps), K6 (quiet-machine gates), K7 (69-module floor): each fails visibly at its own issue and is repairable there; none changes whether the subject should proceed. No new finding from the repair.
