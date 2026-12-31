#!/bin/bash
# code.sh perl tag shards: the real-code probe over ts.txt and pms.txt, in shards
F=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow
cat $F/${4:-ts.txt} $F/${5:-pms.txt} > $F/all.$2
for i in $(seq 0 $(($3-1))); do awk -v i=$i -v n=$3 'int(NR/20)%n==i' $F/all.$2 > $F/shard.$2.$i
 PVM_FLOW_FILES=$F/shard.$2.$i PVM_FLOW_PERL=$1 GOMAXPROCS=2 $F/real.test -test.run TestCodeAgainst -test.v -test.timeout 5h > $F/code.$2.$i.txt 2>&1 & done; wait
