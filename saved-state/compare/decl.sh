#!/bin/bash
# decl.sh seed count : the declared subs on both perls
S=/tmp/claude-0/s/688227450205/scratchpad; cd /home/user/pvm/.claude/worktrees/flow-calls/internal/flow; ulimit -v 9000000
GOMAXPROCS=3 PVM_FLOW_SEED=$1 PVM_FLOW_PROGRAMS=$2 PVM_FLOW_PERL=/usr/local/bin/perl:$S/w/p544/bin/perl timeout 6000 $S/fu/decl.test -test.run 'TestDeclaredAgainstPerl' -test.v -test.timeout 100m > $S/fu/decl.out 2>&1
grep -c "gives nothing" $S/fu/decl.out; grep -v "gives nothing" $S/fu/decl.out | cut -c1-260 | head -80
