S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow
export GOMAXPROCS=1 PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
ulimit -v 16000000
for s in 5 6; do PVM_FLOW_SEED=$s PVM_FLOW_PROGRAMS=8 timeout 3000 $S/dc.test -test.run 'TestDeclaredAgainstPerl|TestDeclaredCalls|TestWrote|TestProgramsAgainstPerl' -test.v -test.timeout 49m; done > $S/dc.txt 2>&1
timeout 3000 $S/dc.test -test.run 'TestCodeAgainstPerl' -test.v -test.timeout 49m >> $S/dc.txt 2>&1
echo done >> $S/dc.txt
