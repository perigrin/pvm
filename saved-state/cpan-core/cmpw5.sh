# the option over the CPAN files that have a package beside their own
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export RWARN=1 MORE="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
for i in 1 2; do [ -f $S/rr/wp$i ] || bash $S/rr.sh wp$i $S/tmp/askw$([ $i = 2 ] && echo 6 || echo 1).test $S/w.cp; done; diff $S/rr/wp1 $S/rr/wp2 > $S/rr/d.wp; echo "wp: $(grep -c '^<' $S/rr/d.wp) lost, $(grep -c '^>' $S/rr/d.wp) new"
