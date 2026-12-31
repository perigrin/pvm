# the ten slowest, both binaries turn by turn, best of three rounds of the best of three
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export RLIB=/opt/perl-5.42.0/lib/5.42.0 RV=5.042000 GOMAXPROCS=1 BEST=1 RFILES=$S/slow.list; ulimit -v 8000000; cd $S/t6b/internal/flow
for i in 1 2 3; do for b in tmpu tmcp; do while [ -e $S/../ratchet.wait ]; do sleep 5; done; flock -o $S/../cmp.lock timeout 600 $S/tmp/$b.test -test.run 'TestTM$' -test.timeout 0 > $S/tm3.$b.$i 2>&1; done; done
for b in tmpu tmcp; do cat $S/tm3.$b.? | grep '^[0-9.]* /' | sort -n | awk '!s[$2]++{print $2,$1}' | sort > $S/tm3.$b; done; join $S/tm3.tmpu $S/tm3.tmcp | sort -k2 -rn
