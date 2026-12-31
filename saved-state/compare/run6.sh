S=/tmp/claude-0/s/688227450205/scratchpad/fu
sh $S/both.sh
cd /home/user/pvm/.claude/worktrees/flow-reports/internal/psc; ulimit -v 40000000
rm -f $S/chunk.*; split -l 300 $S/uniq.lst $S/chunk.; : > $S/ztree.txt
for c in $S/chunk.*; do GOMAXPROCS=1 GOGC=50 LST=$c timeout 2400 $S/ztree.test -test.run TestZTree -test.timeout 39m >> $S/ztree.txt 2>&1 || echo "FAILED $c" >> $S/ztree.txt; done
rm -f $S/chunk.*; echo done >> $S/ztree.txt
