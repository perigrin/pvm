S=/tmp/claude-0/s/688227450205/scratchpad; cd $S/fu/dev; export GOMAXPROCS=1
ZPSTEP=40 ZPROOT=/opt/corpora/PerlOnJava/src/test/resources/unit timeout 110 nice go test ./internal/flow -count=1 -run TestZP -v > $S/fu/zp3.txt 2>&1
ZPSTEP=60 ZPROOT=/opt/perl-5.42.0/lib/5.42.0 timeout 110 nice go test ./internal/flow -count=1 -run TestZP -v > $S/fu/zp2.txt 2>&1
grep -h '^map' $S/fu/zp[23].txt; grep -h "^LOST" $S/fu/zp[23].txt | awk '{print $2}' | sort | uniq -c
