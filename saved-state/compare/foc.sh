#!/bin/bash
# foc.sh seed count perl : focused random programs, two halves
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow; F=/tmp/claude-0/s/688227450205/scratchpad/fu
export FOCUS=${FOCUS:-'local *w# = \V|sub p# :proto|$y# = $x#;'} PVM_FLOW_PERL=${3:-/usr/local/bin/perl} PVM_FLOW_PROGRAMS=$2 GOMAXPROCS=2
go test -c -o $F/foc.test . || exit 1
for k in 0 1; do PVM_FLOW_SEED=$(($1+k*100000)) timeout 580 $F/foc.test -test.run 'TestAgainstPerl$' -test.v > $F/foc$k.out 2>&1 & done; wait
for k in 0 1; do awk '/seed [0-9]+,/{s=$3} /line .*perl had/{print s, substr($0,1,190)}' $F/foc$k.out; grep "answers of\|panic" $F/foc$k.out; done
