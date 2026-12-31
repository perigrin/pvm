for p in $(ls /tmp/claude-0/s/688227450205/scratchpad/fu/fin/p); do
  [ -s /tmp/claude-0/s/688227450205/scratchpad/fu/fin/r/$p/end ] && continue
  while [ -e /tmp/claude-0/s/688227450205/scratchpad/ratchet.wait ]; do sleep 60; done
  flock -o /tmp/claude-0/s/688227450205/scratchpad/cmp.lock sh /tmp/claude-0/s/688227450205/scratchpad/fu/cmprep.sh /tmp/claude-0/s/688227450205/scratchpad/fu/fin/i/psc /tmp/claude-0/s/688227450205/scratchpad/fu/fin/f/psc /tmp/claude-0/s/688227450205/scratchpad/fu/fin/p/$p /tmp/claude-0/s/688227450205/scratchpad/fu/fin/r/$p > /tmp/claude-0/s/688227450205/scratchpad/fu/fin/r/$p.log 2>&1 && date > /tmp/claude-0/s/688227450205/scratchpad/fu/fin/r/$p/end
  echo "$p $(date +%T) $(tail -1 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/r/$p.log)"
  sleep 5
done
