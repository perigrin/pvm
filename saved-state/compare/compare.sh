S=/tmp/claude-0/s/688227450205/scratchpad; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow; export GOMAXPROCS=1 ZZ=part3
$S/fu/p4.test -test.run TestZZ -test.v -test.timeout 60m > $S/fu/rec4.txt 2>&1
ZZROOT="/opt/perl-5.42.0/lib/5.42.0 /opt/corpora/perl5 /opt/corpora/PerlOnJava/src/test/resources/unit" $S/fu/p4.test -test.run TestZZ -test.v -test.timeout 90m > $S/fu/lib4.txt 2>&1
for f in rec4 lib4; do grep "compared" $S/fu/$f.txt; grep "LOST\|NEW\|panic" $S/fu/$f.txt | wc -l; done
