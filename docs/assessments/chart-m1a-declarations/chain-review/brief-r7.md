# crochet:chain-review: chart-m1a-declarations and chart-m1a-branching, round 7 brief

`brief-r1.md` still governs. Re-derive from the live chain (`git zhi`), not from this brief; name what you read.

## What changed since round 6

One repair, answering K1 (negative criteria on files or tests the chain creates passed before their work). The change is `r6-repair.diff`; read it **last**. Fresh dry-runs: `dryrun-declarations-r7.txt`, `dryrun-branching-r7.txt`.

- A17 (`be15`) and F2 (`bf59`): "the timing can go red" now requires `g7.sh` to exist, exit exactly 1, and print `G7 bound exceeded`. A17's step that writes `g7.sh` says so, and says any other failure exits with a status other than 1. A17's "no go run" check is guarded by `test -f`.
- A7 (`bcf5`): the spelling-keyed grep is guarded by `test -f internal/chart/grammar/generate_core.go`.
- B1 (`be2e`), B5 (`bea2`), B6 (`bebf`): each `! env -u T1_CORPUS go test …` is guarded by `grep -q "func TestX(" <pkg>/*_test.go`.
- A grep for other criteria of this shape found none; the remaining `!` criteria test files that already exist.

## Where the session stands

Round 6: J released J1 and recommended accept. K raised K1. Alignment, pushback and fresh readers F, G and H recommended accept in round 5 and are not resumed: this change touches only criterion lines in six issues and one step line. Round 7 resumes K and adds one fresh reader (M). The loop's bound is eight rounds.

## This round (keep it lean)

**K (resumed):** say whether K1 is settled (only you may release it; you are biased toward your own bar). Hunt for what the repair broke. Scan every residual row for promotion. Raise only blockers.

**M (fresh):** reads cold, per its dispatch.

Report as `brief-r1.md` says, to the path your dispatch names.
