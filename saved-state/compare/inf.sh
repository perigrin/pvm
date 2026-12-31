S=/tmp/claude-0/s/688227450205/scratchpad/fu; export GOMAXPROCS=1; : > $S/inf.txt
while read f; do timeout 60 $S/psc.now check "$f" > $S/inf.1 2>&1; r=$?; [ $r = 124 ] && echo "LATE $f" >> $S/inf.txt;  grep "^/.*\]$" $S/inf.1 >> $S/inf.txt; done < $S/rep.files; rm -f $S/inf.1
