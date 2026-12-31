#!/bin/bash
# waitmerge.sh PR SHA RATCHETLOG: merge once the ratchet log (of SHA) ends with exit=0 and GitHub's checks are in.
S=/tmp/claude-0/s/688227450205/scratchpad
until tail -1 "$3" 2>/dev/null | grep -q '^exit='; do sleep 15; done
tail -1 "$3" | grep -q '^exit=0$' && grep -q "tree $2" "$3" || { echo "ratchet: $(tail -1 $3)"; grep -aiE 'worse|fail|error' "$3" | head; exit 1; }
for i in $(seq 1 160); do
  o=$(DRY=1 $S/merge.sh $1 $2 2>&1); case $o in
    *"would merge"*) $S/merge.sh $1 $2; exit;;
    *failure*|*cancelled*|*timed_out*|*"head is not"*|*ancestor*) echo "$o"; exit 1;; esac; sleep 45
done; echo "gave up: $o"; exit 1
