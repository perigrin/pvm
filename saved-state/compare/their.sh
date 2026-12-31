F=/tmp/claude-0/s/688227450205/scratchpad/fu; W=/tmp/claude-0/s/688227450205/scratchpad/w/typesrev; ulimit -c 0
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow
[ "$1" = -b ] && { shift; GOMAXPROCS=2 go test -c -o $F/mine.test . || exit 1; }
GOMAXPROCS=2 MINE="${*:-$(ls $W/prog/*.pl)}" MINE_INC=/opt/perl-5.42.0/lib/site_perl/5.42.0/x86_64-linux-thread-multi:/opt/perl-5.42.0/lib/site_perl/5.42.0:/opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi:/opt/perl-5.42.0/lib/5.42.0 MINE_TMP=$F/mtmp PVM_FLOW_PERL=${P:-/usr/local/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl} $F/mine.test -test.run '^TestMine$' -test.v 2>&1 | grep -v '^=== \|^---\|^PASS'
