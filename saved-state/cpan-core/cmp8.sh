# reports and widest types of the worktree against 1ed8e65f5
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"; n=$1
bash $S/cnt4.sh lib$n; bash $S/rr.sh new$n $S/tmp/$2 $S/rfiles; MORE="$M" bash $S/rr.sh cnew$n $S/tmp/$2 $S/rfcp
for l in new cnew; do diff $S/rr/${l}7 $S/rr/$l$n > $S/rr/d.$l$n; echo "$l: $(grep -c '^<' $S/rr/d.$l$n) lost, $(grep -c '^>' $S/rr/d.$l$n) new"; done; tail -3 $S/cnt.lib$n.out $S/cnt.cpan4.out; diff $S/cnt.cpan4 $S/cnt.lib$n | grep -c '^[<>]'
