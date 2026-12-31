S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export RLIB=/opt/perl-5.42.0/lib/5.42.0 RV=5.042000 GOMAXPROCS=1; ulimit -v 8000000; L="flock -o $S/../cmp.lock timeout 1200"
split -n l/4 -d $S/lib.list $S/lib.part.
for i in 00 01 02 03; do for b in tmpu tmcp; do while [ -e $S/../ratchet.wait ]; do sleep 5; done; (cd $S/t6b/internal/flow; RFILES=$S/lib.part.$i $L $S/tmp/$b.test -test.run 'TestTM$' -test.timeout 0 > $S/tm.$b.$i 2>&1; echo "$b $i exit=$?"); done; done
cat $S/tm.tm??.0? | grep "^[0-9.]* /" | sort -rn | awk '!s[$2]++{print $2} ' | head -10 > $S/slow.list
for b in tmpu tmcp; do (cd $S/t6b/internal/flow; BEST=1 RFILES=$S/slow.list $L $S/tmp/$b.test -test.run 'TestTM$' -test.timeout 0 > $S/best.$b 2>&1); done
paste $S/best.tmpu $S/best.tmcp | awk '/^[0-9]/{print $1,$3,$2}'
for b in tmpu tmcp; do cat $S/tm.$b.0? | awk '/^[0-9.]+ \//{s+=$1} END{print "sum",s}'; done
