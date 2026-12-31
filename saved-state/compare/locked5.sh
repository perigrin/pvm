S=/tmp/claude-0/s/688227450205/scratchpad; export GOMAXPROCS=1 HOME=$S/fu/chk
for b in infer flow; do (echo $S/fu/lc.pl; cat $S/fu/loop.lst) | timeout 5400 xargs -d '\n' -n 1 timeout 60 $S/fu/psc.$b check 2>&1 | grep "loop-changes-array\|panic" > $S/fu/loops.$b; echo "$b ${PIPESTATUS[*]}"; done
wc -l $S/fu/loops.*; diff $S/fu/loops.infer $S/fu/loops.flow | head -40
(cd $S/fu/dev && go test -count=1 ./internal/psc -run 'Loop' 2>&1 | tail -5)
