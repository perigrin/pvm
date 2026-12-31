# the package tests of what flow-fills touches, chart and flow
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cd /home/user/pvm/.claude/worktrees/flow-core; ulimit -v 16000000
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr GOMAXPROCS=3 PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
go vet ./internal/chart/tpm ./internal/chart/load ./internal/flow && go test -count=1 -timeout 30m ./internal/chart/tpm ./internal/chart/load ./internal/chart/cst ./internal/chart/forest ./internal/chart/grammar ./internal/declarations ./internal/flow > $S/pkf.out 2>&1; echo exit=$? >> $S/pkf.out
