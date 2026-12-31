# cnt.sh NAME: counts the worktree as it is into cnt.NAME
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cd /home/user/pvm/.claude/worktrees/flow-core
cp $S/zcnt.go internal/flow/zcnt_test.go; go test -c -o $S/cnt.test ./internal/flow; rm internal/flow/zcnt_test.go; cd internal/flow; DUMP=$S/cnt.$1 GOMAXPROCS=1 $S/cnt.test -test.run TestCnt | grep ops
