cd /tmp/claude-0/s/688227450205/scratchpad/fu
I="-I /opt/perl-5.42.0/lib/5.42.0 -I /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi"
GOMAXPROCS=1 ./psc.infer check $I /opt/corpora/perl5/t > cnt.t.txt 2>&1
GOMAXPROCS=1 ./psc.infer check $I /opt/perl-5.42.0/lib/5.42.0 > cnt.lib.txt 2>&1
