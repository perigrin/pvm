#!/bin/bash
# par.sh tag seed count perls : random programs in 2 parts side by side
F=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow; ulimit -v 9000000; ulimit -c 0
half=$(($3/2))
for k in 0 1; do GOMAXPROCS=2 PVM_FLOW_PERL=$4 PVM_FLOW_SEED=$(($2+k*half)) PVM_FLOW_PROGRAMS=$half timeout 3400 ${T:-$F/code.test} -test.run 'TestAgainstPerl$' -test.timeout 60m -test.v > $F/$1.$k.out 2>&1 & done; wait
for k in 0 1; do awk '/seed [0-9]+,/{s=$3} /line .*perl had/{print s, substr($0,1,190)}' $F/$1.$k.out; grep "answers of\|too many\|panic" $F/$1.$k.out; done > $F/$1.txt
