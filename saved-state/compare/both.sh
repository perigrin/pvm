S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; export GOMAXPROCS=1 GOGC=50
rm -f $S/bch.*; split -l 400 $S/uniq.lst $S/bch.; : > $S/both.txt
for c in $S/ctl3.lst $S/bch.*; do L=$c timeout 2400 $S/both.test -test.run 'TestZN|TestZQ' -test.timeout 39m >> $S/both.txt 2>&1 || echo "FAILED $c" >> $S/both.txt; done
rm -f $S/bch.*; echo done >> $S/both.txt
