# the reports with the option for a possible undef: 1ed8e65f5 against the worktree
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export RWARN=1; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
for i in 1 2; do bash $S/rr.sh w$i $S/tmp/askw$i.test $S/rfiles; MORE="$M" bash $S/rr.sh cw$i $S/tmp/askw$i.test $S/rfcp; done
for l in w cw; do diff $S/rr/${l}1 $S/rr/${l}2 > $S/rr/d.$l; echo "$l: $(grep -c '^<' $S/rr/d.$l) lost, $(grep -c '^>' $S/rr/d.$l) new"; done
