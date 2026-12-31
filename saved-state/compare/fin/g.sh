export GOMAXPROCS=1 PATH=/opt/perl-5.42.0/bin:$PATH
while read -r f; do for o in "" "-I /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi -I /opt/perl-5.42.0/lib/5.42.0"; do timeout 120 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/gu/psc check $o "$f" 2>&1 | grep -a "^GAVEUP" | sed "s/^/${#o} /"; done; done < $1 >> /tmp/claude-0/s/688227450205/scratchpad/fu/fin/g/out
