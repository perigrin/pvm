S=/tmp/claude-0/s/688227450205/scratchpad/fu; export GOMAXPROCS=1 ZKLIST=$S/all.lst
cd $S/old1/internal/flow; $S/zo.a -test.run 'TestZO$' -test.v -test.timeout 60m > $S/zo.old 2>&1
cd /home/user/pvm/.claude/worktrees/flow-reports-1/internal/flow; $S/zo.b -test.run 'TestZO$' -test.v -test.timeout 60m > $S/zo.new 2>&1
echo done >> $S/zo.new
