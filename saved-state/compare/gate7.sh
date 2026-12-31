cd /home/user/pvm/.claude/worktrees/flow-reports-7; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr; F=/tmp/claude-0/s/688227450205/scratchpad/fu
P=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl
go vet ./internal/flow ./internal/psc; echo "vet $?"
go test ./internal/flow -count=1 -timeout 30m > $F/g7.pkg 2>&1; echo "package $?"
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals -count=1 > $F/g7.cst 2>&1; echo "cst $?"
go test ./internal/chart/tpm ./internal/chart/load ./internal/declarations ./internal/chart/grammar/... ./internal/psc ./internal/infer -count=1 -timeout 30m > $F/g7.oth 2>&1; echo "others $?"
PVM_FLOW_PERL=$P go test ./internal/flow -run 'Report|Errors|String|Slice|Declared' -count=1 -timeout 30m > $F/g7.rep 2>&1; echo "on both perls $?"
grep -h -A6 -- "--- FAIL" $F/g7.* | head -40; echo GATE DONE
