# after run7: psc of pu against psc of the head over all8.lst
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; R=/tmp/claude-0/s/688227450205/scratchpad; until grep -q done $S/rr/old7.log 2>/dev/null; do sleep 5; done; while [ -e $R/ratchet.wait ]; do sleep 5; done
flock -o $R/cmp.lock sh $R/fu/cmprep.sh $S/pscpu/psc $S/pscnow/psc $R/fu/all8.lst $S/pscrep > $S/pscrep.out 2>&1; echo "exit=$?" >> $S/pscrep.out
