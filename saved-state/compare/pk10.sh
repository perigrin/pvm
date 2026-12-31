S=/tmp/claude-0/s/688227450205/scratchpad/fu; L=$1; cd $S/wt5
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl PVM_FLOW_SEED=940000
ulimit -v 16000000
run() { n=$1; shift; "$@" > $L/$n.log 2>&1; echo "$n exit $?" >> $L/exits.txt; }
{ git log --oneline -1; git status --short; } > $L/exits.txt
run code go test ./internal/flow -run 'TestCodeAgainstPerl' -count=1 -timeout 39m -v
run random10000 env PVM_FLOW_PROGRAMS=10000 go test ./internal/flow -run 'TestAgainstPerl$' -count=1 -timeout 110m -v
run rest400 env PVM_FLOW_PROGRAMS=400 go test ./internal/flow -skip 'TestAgainstPerl$|TestCodeAgainstPerl' -count=1 -timeout 100m -v
echo done >> $L/exits.txt
