S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd $S/wt5; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
git log --oneline -1 > $S/pk5.txt
git status --short >> $S/pk5.txt
go test ./internal/flow ./internal/chart/load ./internal/chart/tpm ./internal/chart/grammar ./internal/declarations ./internal/infer ./internal/psc -count=1 >> $S/pk5.txt 2>&1
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals -count=1 >> $S/pk5.txt 2>&1
for s in 21 22; do (ulimit -v 16000000; PVM_FLOW_SEED=$s PVM_FLOW_PROGRAMS=400 PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl timeout 1200 go test ./internal/flow -run 'AgainstPerl' -count=1 -timeout 20m) >> $S/pk5.txt 2>&1; done
echo done >> $S/pk5.txt
