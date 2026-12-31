# after a passed make test: asks long runs to wait, takes every lane, runs the ratchet (the CPAN lanes, which write ratchet.held, are not running)
S=/tmp/claude-0/s/688227450205/scratchpad; G=$S/w/fillsgate; W=/home/user/pvm/.claude/worktrees/flow-reports-7; H=$(git -C $W rev-parse HEAD)
until tail -1 $G/mt.log | grep -q '^exit='; do sleep 10; done
[ "$(tail -1 $G/mt.log)" = exit=0 ] || { echo "make test failed"; exit 1; }
trap 'rm -f $S/ratchet.wait' EXIT
touch $S/ratchet.wait
flock -o $S/heavy.lock flock -o $S/single.lock flock -o $S/cmp.lock bash $S/w/rd/ratchet.sh $W $H $G/merge.log
