# gate4.sh: removes the last result, waits for the lock, tests, and names the tree it tested
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; [ -e $S/pk.out ] && mv $S/pk.out $S/pk.old.out
setsid nohup flock -o $S/../heavy.lock bash $S/gate3.sh >/dev/null 2>&1 &
