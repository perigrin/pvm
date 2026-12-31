S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new7 $S/tmp/askd2.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew7 $S/tmp/askd2.test $S/rfcp
CTREE=$S/t7 bash $S/cnt4.sh cpan4
for l in new7:new5c cnew7:cnew5c; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.cpan4.out
