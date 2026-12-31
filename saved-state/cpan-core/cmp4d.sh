S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh new4d $S/tmp/ask5e.test $S/rfiles; MORE="$M" bash $S/rr.sh cnew4d $S/tmp/ask5e.test $S/rfcp
CTREE=$S/c5 bash $S/cnt4.sh core4d
for l in new4d:new4b cnew4d:cnew4; do a=${l%:*} b=${l#*:}; diff $S/rr/$b $S/rr/$a > $S/rr/d.$a; echo "$a: $(grep -c '^<' $S/rr/d.$a) lost, $(grep -c '^>' $S/rr/d.$a) new"; done; tail -3 $S/cnt.core4d.out
