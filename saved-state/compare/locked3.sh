# One place in the lane. Edit this file until the lock is free: sh reads it then.
S=/tmp/claude-0/s/688227450205/scratchpad
bash $S/fu/locked4.sh
bash $S/fu/compare.sh
bash $S/fu/locked5.sh
bash $S/fu/locked4.sh
cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; GOMAXPROCS=1 ZZ=part3 $S/fu/p4.test -test.run TestZZ -test.v -test.timeout 60m > $S/fu/rec4.txt 2>&1; grep "compared" $S/fu/rec4.txt; grep -c "LOST\|NEW\|panic" $S/fu/rec4.txt
(cd $S/fu/dev/internal/flow; GOMAXPROCS=1 ZKLIST=$S/fu/all.lst timeout 5400 $S/fu/zk.test -test.timeout 80m -test.run 'TestZK$' -test.v > $S/fu/zkall.txt 2>&1); grep -c . $S/fu/zkall.txt
