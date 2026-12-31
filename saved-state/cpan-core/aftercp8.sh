#!/bin/bash
# aftercp8.sh TAG PERL LANE KIND: after the CPAN parts: KIND more (the files that need a built copy) or core
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; t0=$(date +%s); k=$4
case $k in more) L="$(echo $S/cp/more.?)" x=m;; core) L="$(echo $S/lists/t.0? $S/lists/e.0? $S/lists/d.0? $S/lists/f.0? $S/lists/c/p0?)" x=c;; esac
for f in $L; do n=$k.$1.$(basename $f); grep -qs "^exit=" $S/out/$n && continue
[ $(( $(date +%s)-t0 )) -gt 5700 ] && { echo "goes on at $n"; exit 3; }
bash $S/hold8.sh; bash $S/one8$x.sh $1 $2 $3 $n $f; done; echo "all $k parts of $1 are through"
