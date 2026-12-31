S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd $S/wt5; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
git log --oneline -1 > $S/pk6.txt; git status --short >> $S/pk6.txt
for s in 71 72; do (ulimit -v 16000000; PVM_FLOW_SEED=$s PVM_FLOW_PROGRAMS=400 PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl timeout 2400 go test ./internal/flow -run 'AgainstPerl|TestWhatAMatchLeaves|TestEachPart' -count=1 -timeout 39m -v) 2>&1 | grep -v "^=== " >> $S/pk6.txt; done
echo done >> $S/pk6.txt
