#!/bin/bash
# cp8.sh TAG PERL LANE: the parts of cp/lists8, one after another; starts no part after 95 minutes, so that the task ends by itself
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; t0=$(date +%s)
for f in $S/cp/lists8/*; do n=cp8.$1.$(basename $f); grep -qs "^exit=" $S/out/$n && continue
[ $(( $(date +%s)-t0 )) -gt 5700 ] && { echo "goes on at $n"; exit 3; }
bash $S/hold8.sh; bash $S/one8.sh $1 $2 $3 $n $f; done; echo "all parts of $1 are through"
