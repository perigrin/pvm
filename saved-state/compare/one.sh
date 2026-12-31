#!/bin/bash
# one.sh seed count perl binary : random programs in the foreground, short
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow; ulimit -v 9000000; ulimit -c 0
GOMAXPROCS=2 PVM_FLOW_PERL=$3 PVM_FLOW_SEED=$1 PVM_FLOW_PROGRAMS=$2 timeout 560 $4 -test.run 'TestAgainstPerl$' -test.v 2>&1 | awk '/seed [0-9]+,/{s=$3} /perl had/{print s, substr($0,1,200)} /answers of|panic|syntax/{print substr($0,1,200)}'
