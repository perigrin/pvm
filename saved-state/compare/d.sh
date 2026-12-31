#!/bin/sh
# d.sh name  (program by name) or d.sh -f file
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow
export GOMAXPROCS=2 PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
if [ "$1" = -f ]; then DUMP=$2 OPS=$3 go test . -run TestDump -count=1 -v; else DUMP=/dev/null DUMPNAME="$1" OPS=$2 go test . -run TestDump -count=1 -v; fi | grep -v -e '^=== ' -e '^---' -e '^ok' -e PASS
