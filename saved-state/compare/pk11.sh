S=/tmp/claude-0/s/688227450205/scratchpad/fu; L=$1; cd $S/wt5
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl
ulimit -v 16000000
{ git log --oneline -1; git status --short; } >> $L/exits.txt
go test ./internal/flow -skip 'TestCodeAgainstPerl' -count=1 -timeout 100m -v > $L/package.log 2>&1; echo "package exit $?" >> $L/exits.txt
echo done >> $L/exits.txt
