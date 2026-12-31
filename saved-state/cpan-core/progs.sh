# progs.sh TAG BIN HEAD: the program tests on both perls
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; R=/tmp/claude-0/s/688227450205/scratchpad
( while [ -e $R/ratchet.wait ]; do sleep 5; done; PB=$2 flock -o $R/cpan.lock bash $S/prog9.sh $1.42 /opt/perl-5.42.0/bin/perl $3 ) & a=$!
PB=$2 flock -o $R/heavy.lock bash $S/prog9h.sh $1.44 /tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl $3
wait $a; for v in 42 44; do echo "$1.$v pass $(grep -c '^--- PASS' $S/prog.$1.$v.out) fail $(grep -c '^--- FAIL' $S/prog.$1.$v.out) $(tail -n1 $S/prog.$1.$v.out)"; done
