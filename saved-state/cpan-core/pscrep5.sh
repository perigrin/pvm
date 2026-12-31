S=/tmp/claude-0/s/688227450205/scratchpad/fcore; R=/tmp/claude-0/s/688227450205/scratchpad
for i in 00 01 02 03; do while [ -e $R/ratchet.wait ]; do sleep 5; done
flock -o $R/cmp.lock sh $R/fu/cmprep.sh $S/psc5/old/psc $S/psc5/new/psc $S/psc5/l.$i $S/psc5/o$i > $S/psc5/log.$i 2>&1; done; echo done > $S/psc5/done
M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
until [ -f $S/rr/cnew4 ]; do sleep 10; done
bash $S/rr.sh new5 $S/rr/new5.bin $S/rfiles; MORE="$M" bash $S/rr.sh cnew5 $S/rr/new5.bin $S/rfcp
CTREE=$S/t5 bash $S/cnt4.sh fills5
