S=/tmp/claude-0/s/688227450205/scratchpad/fu; git -C $S/wt checkout -q --detach feat/flow-reports; sed "s,/wt5,/wt,; s,pk5.txt,pkc.txt,g" $S/pk5.sh > $S/pkc2.sh; sh $S/pkc2.sh
