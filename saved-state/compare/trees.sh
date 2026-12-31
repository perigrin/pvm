S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/psc
rm -f $S/chunk.*; split -l 300 $S/uniq.lst $S/chunk.
for b in ztree ztree5; do : > $S/$b.txt; for c in $S/chunk.*; do LST=$c GOGC=50 timeout 1500 $S/$b.test -test.run TestZTree -test.timeout 24m >> $S/$b.txt 2>&1 || echo "FAILED $c" >> $S/$b.txt; done; done
rm -f $S/chunk.*
echo done >> $S/ztree5.txt
