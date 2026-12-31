# cnto.sh NAME [FILE=REPLACEMENT...]: counts the widest types of the worktree with these files in place, into cnt.NAME; writes nothing to the tree
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=${CTREE:-/home/user/pvm/.claude/worktrees/flow-core}; cd $W; n=$1; shift; j="\"$W/internal/flow/zcnt_test.go\":\"$S/zcnt.go\""
for a in "$@"; do j="$j,\"$W/internal/flow/${a%%=*}\":\"${a#*=}\""; done; echo "{\"Replace\":{$j}}" > $S/ov.$n.json
while [ -e /tmp/claude-0/s/688227450205/scratchpad/ratchet.wait ]; do sleep 5; done; go test -c -overlay $S/ov.$n.json -o $S/cnt.$n.test ./internal/flow && cd internal/flow && DUMP=$S/cnt.$n GOMAXPROCS=1 flock -o /tmp/claude-0/s/688227450205/scratchpad/cmp.lock $S/cnt.$n.test -test.run TestCnt > $S/cnt.$n.out 2>&1; echo exit=$? >> $S/cnt.$n.out
