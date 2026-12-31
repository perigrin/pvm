# rr.sh NAME BIN LIST: the reports of each file, in $S/rr/NAME, one part of 1200 files at a time under cmp.lock
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; R=/tmp/claude-0/s/688227450205/scratchpad; cd /home/user/pvm/.claude/worktrees/flow-core/internal/flow; cp $2 $S/rr/$1.test
split -l 1200 -d $3 $S/rr/$1.part.; :> $S/rr/$1.new
for p in $S/rr/$1.part.*; do while [ -e $R/ratchet.wait ]; do sleep 5; done
RFILES=$p RLIB=${RLIB:-/opt/perl-5.42.0/lib/5.42.0} RV=${RV:-5.042000} GOMAXPROCS=1 flock -o $R/cmp.lock bash -c "ulimit -v 8000000; timeout 1200 $S/rr/$1.test -test.run TestRR -test.timeout 30m" >> $S/rr/$1.new 2>&1; echo "exit=$? $p" >> $S/rr/$1.log; done; mv $S/rr/$1.new $S/rr/$1; echo done >> $S/rr/$1.log
