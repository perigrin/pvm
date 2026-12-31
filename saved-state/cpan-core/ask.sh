#!/bin/bash
# ask.sh: reads a program with "#? EXPR" lines, prints each type, with $S/ask.test, which mkask.sh builds without touching the tree
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cat > $S/ask.pl; cd ${ASKTREE:-/home/user/pvm/.claude/worktrees/flow-core}/internal/flow
$S/ask.test -test.run TestZZ -test.v 2>&1 | grep -a " = \|zz_test\|^DIAG"
