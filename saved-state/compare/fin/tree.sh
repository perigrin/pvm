export GOMAXPROCS=1 PATH=/opt/perl-5.42.0/bin:$PATH
for p in $(ls /tmp/claude-0/s/688227450205/scratchpad/fu/fin/p); do
  [ -s /tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/$p.end ] && continue
  while [ -e /tmp/claude-0/s/688227450205/scratchpad/ratchet.wait ]; do sleep 60; done
  flock -o /tmp/claude-0/s/688227450205/scratchpad/cmp.lock sh /tmp/claude-0/s/688227450205/scratchpad/fu/fin/tree1.sh /tmp/claude-0/s/688227450205/scratchpad/fu/fin/p/$p /tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/$p
  date > /tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/$p.end; sleep 5
done
echo done
