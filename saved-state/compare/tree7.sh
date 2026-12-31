S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd $S/wt5/internal/psc; export GOMAXPROCS=1 GOGC=50
rm -f $S/chunk.*; split -l 300 $S/uniq.lst $S/chunk.; : > $S/ztree7.txt
for c in $S/chunk.*; do LST=$c timeout 1500 $S/ztree7.test -test.run TestZTree -test.timeout 24m >> $S/ztree7.txt 2>&1 || echo "FAILED $c" >> $S/ztree7.txt; done
rm -f $S/chunk.*; echo done >> $S/ztree7.txt
