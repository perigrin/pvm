cd /tmp/claude-0/s/688227450205/scratchpad/fu/wt; export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
go test ./internal/flow ./internal/chart/load ./internal/chart/grammar ./internal/infer ./internal/psc -count=1 > /tmp/claude-0/s/688227450205/scratchpad/fu/pkb.txt 2>&1
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals -count=1 >> /tmp/claude-0/s/688227450205/scratchpad/fu/pkb.txt 2>&1; echo done >> /tmp/claude-0/s/688227450205/scratchpad/fu/pkb.txt
