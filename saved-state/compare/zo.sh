S=/tmp/claude-0/s/688227450205/scratchpad/fu; cd $S/dev1/internal/flow; export GOMAXPROCS=1 ZKLIST=$S/all.lst
$S/zo.dev1 -test.run 'TestZO$' -test.v -test.timeout 60m > $S/zo.new 2>&1; $S/zo.snap -test.run 'TestZO$' -test.v -test.timeout 60m > $S/zo.old 2>&1
tail -1 $S/zo.new $S/zo.old; diff $S/zo.old $S/zo.new | cut -c1-260 | head -60
