S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd $S/wt5; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl
git log --oneline -1 > $S/pk8.txt; git status --short >> $S/pk8.txt; ulimit -v 16000000
for s in 81 82; do PVM_FLOW_SEED=$s PVM_FLOW_PROGRAMS=400 timeout 2400 go test ./internal/flow -run 'AgainstPerl|TestWhatAMatchLeaves|TestEachPart' -skip TestDeclaredAgainstPerl -count=1 -timeout 39m -v 2>&1 | grep -v "^=== " >> $S/pk8.txt; done
PVM_FLOW_SEED=81 timeout 2400 go test ./internal/flow -run TestDeclaredAgainstPerl -count=1 -timeout 39m -v 2>&1 | grep -v "^=== " >> $S/pk8.txt
echo done >> $S/pk8.txt
