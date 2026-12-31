S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; export GOMAXPROCS=1 GOGC=50
D=$(mktemp -d $S/bch.XXXX); split -l 400 $S/all8.lst $D/b.; : > $S/rep8.txt
for c in $D/b.*; do L=$c timeout 2400 $S/q7.test -test.run 'TestZQ' -test.timeout 39m >> $S/rep8.txt 2>&1 || echo "FAILED $c" >> $S/rep8.txt; date +%T >> $S/rep8.txt; done
echo done >> $S/rep8.txt
