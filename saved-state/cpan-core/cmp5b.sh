S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new5b $S/tmp/askf2.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew5b $S/tmp/askf2.test $S/rfcp
CTREE=$S/t5b bash $S/cnt4.sh fills2
for l in new5b:new4d cnew5b:cnew4d; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.fills2.out
