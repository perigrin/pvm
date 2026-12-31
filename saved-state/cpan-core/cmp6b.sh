S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new6b $S/tmp/askc2.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew6b $S/tmp/askc2.test $S/rfcp
CTREE=$S/t6b bash $S/cnt4.sh cpan2
for l in new6b:new5b cnew6b:cnew5b; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.cpan2.out
