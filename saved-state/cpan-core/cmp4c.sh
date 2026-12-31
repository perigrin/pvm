S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new4c $S/tmp/ask5d.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew4c $S/tmp/ask5d.test $S/rfcp
CTREE=$S/c5 bash $S/cnt4.sh core4c
for l in new4c:new4b cnew4c:cnew4; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.core4c.out
