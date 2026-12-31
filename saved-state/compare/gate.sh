# gate.sh DIR NAME: package tests without perl, the reports tests on both perls, the import test; exit 0 only if all pass
cd $1 || exit 1; S=/tmp/claude-0/s/688227450205/scratchpad/fu
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
go vet ./internal/flow; v=$?
go test ./internal/flow -count=1 -timeout 25m > $S/$2.log 2>&1; r=$?
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals -count=1 > $S/$2.cst 2>&1; c=$?
PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl go test ./internal/flow -run 'Report' -count=1 -timeout 25m -v > $S/$2.perl 2>&1; p=$?
echo "$2: vet $v package $r cst $c reports-on-both-perls $p ($(grep '^--- PASS' $S/$2.perl | awk '{print $3}' | tr '\n' ' '))"
grep -- "--- FAIL" $S/$2.log $S/$2.perl | head
[ $v = 0 ] && [ $r = 0 ] && [ $c = 0 ] && [ $p = 0 ]
