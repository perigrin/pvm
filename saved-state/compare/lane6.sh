S=/tmp/claude-0/s/688227450205/scratchpad/fu; export GOMAXPROCS=1
cd $S/dev/internal/flow; ZKLIST=$S/all.lst timeout 6000 $S/zk6.test -test.timeout 100m -test.run 'TestZC$' -test.v > $S/zcall.txt 2>&1; grep "^TREE\|LOST\|NEW\|ERR\|panic\|files" $S/zcall.txt | cut -c1-200 | head -40
cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; export ZZ=part3
$S/zk6.test -test.run 'TestZZ$' -test.v -test.timeout 60m > $S/rec4.txt 2>&1
ZZROOT="/opt/perl-5.42.0/lib/5.42.0 /opt/corpora/perl5 /opt/corpora/PerlOnJava/src/test/resources/unit" $S/zk6.test -test.run 'TestZZ$' -test.v -test.timeout 90m > $S/lib4.txt 2>&1
for f in rec4 lib4; do grep "compared" $S/$f.txt; grep "LOST\|NEW\|panic" $S/$f.txt | wc -l; done
bash /tmp/claude-0/s/688227450205/scratchpad/fu/locked7.sh
