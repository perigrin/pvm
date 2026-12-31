S=/tmp/claude-0/s/688227450205/scratchpad; cd $S/fu/tree/internal/flow; export GOMAXPROCS=2; ulimit -c 0
ZZ=part3 ZZROOT="/opt/perl-5.42.0/lib/5.42.0 /opt/corpora/perl5 /opt/corpora/PerlOnJava/src/test/resources/unit" timeout 3000 $S/fu/p3.test -test.run TestZZ -test.v -test.timeout 50m > $S/fu/p3.lib 2>&1
