#!/bin/bash
# merge.sh PR SHA: merge only if pu is an ancestor of SHA, SHA is the PR's head, and the Linux and Windows checks both succeeded.
set -euo pipefail
cd /home/user/pvm; R=repos/perigrin/pvm; git fetch -q origin pu
[ "$(gh api $R/pulls/$1 --jq .head.sha)" = "$2" ] || { echo "REFUSED: head is not $2"; exit 1; }
# pu is in SHA, or merging it in would change no file of the tree that was tested
git merge-base --is-ancestor origin/pu "$2" || [ "$(git merge-tree --write-tree "$2" origin/pu)" = "$(git rev-parse "$2^{tree}")" ] || { echo "REFUSED: pu is not an ancestor"; exit 1; }
for os in Linux Windows; do
  c=$(gh api "$R/commits/$2/check-runs?per_page=100" --jq "[.check_runs[]|select(.name==\"Test & Build ($os)\")|.conclusion]|unique|join(\",\")")
  [ "$c" = success ] || { echo "REFUSED: $os is '${c:-missing}'"; exit 1; }
done
[ "${DRY:-}" ] && { echo "would merge"; exit 0; }
gh api -X PUT $R/pulls/$1/merge -f merge_method=merge -f sha=$2 --jq '"merged \(.merged) \(.sha)"'
