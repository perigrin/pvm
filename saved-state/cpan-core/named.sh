S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cd /home/user/pvm/.claude/worktrees/flow-core/internal/flow
while pgrep -f askpr.test >/dev/null; do sleep 3; done
RFILES=$S/named.pre RLIB=/opt/perl-5.42.0/lib/5.42.0 RV=5.042000 MORE="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi" GOMAXPROCS=1 flock -o $S/../cmp.lock bash -c "ulimit -v 8000000; timeout 1200 $S/askpr.test -test.run TestRR" > $S/named.out 2>&1; echo exit=$?
awk '/^FILE/{f=$2}/^OPENS/{print f,$2,$3,$4}' $S/named.out | sort -u > $S/named; wc -l $S/named; cut -d/ -f8- $S/named | head -90
