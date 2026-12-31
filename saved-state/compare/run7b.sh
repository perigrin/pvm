S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; export GOMAXPROCS=1 GOGC=50
rm -f $S/bch.*; split -l 400 $S/poj.lst $S/bch.; : > $S/rep7b.txt
for c in $S/bch.*; do L=$c timeout 2400 $S/q7.test -test.run 'TestZQ' -test.timeout 39m >> $S/rep7b.txt 2>&1 || echo "FAILED $c" >> $S/rep7b.txt; date +%T >> $S/rep7b.txt; done
rm -f $S/bch.*; echo done >> $S/rep7b.txt
