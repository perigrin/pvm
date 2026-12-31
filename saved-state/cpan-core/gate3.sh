S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cd /home/user/pvm/.claude/worktrees/flow-core
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr GOMAXPROCS=2 PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
go test ./internal/flow -count=1 -timeout 30m > $S/pk.out 2>&1 && go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals >> $S/pk.out 2>&1; echo exit=$? >> $S/pk.out
