S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new6 $S/tmp/ask6.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew6 $S/tmp/ask6.test $S/rfcp
CTREE=$S/t6 bash $S/cnt4.sh cpan6
for l in new6:new5 cnew6:cnew5; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.cpan6.out
