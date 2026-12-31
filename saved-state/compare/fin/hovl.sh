export GOMAXPROCS=1 PATH=/opt/perl-5.42.0/bin:$PATH
for p in $(cd /tmp/claude-0/s/688227450205/scratchpad/fu/fin/h; ls $1*); do
  [ -s /tmp/claude-0/s/688227450205/scratchpad/fu/fin/hl/$p.end ] && continue
  while [ -e /tmp/claude-0/s/688227450205/scratchpad/ratchet.wait ]; do sleep 60; done
  flock -o /tmp/claude-0/s/688227450205/scratchpad/cmp.lock sh -c "tr '\n' '\0' < /tmp/claude-0/s/688227450205/scratchpad/fu/fin/h/$p | xargs -0 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/compare -j 1 -I /opt/perl-5.42.0/lib/5.42.0/x86_64-linux-thread-multi -I /opt/perl-5.42.0/lib/5.42.0 -most 150000 -places 100000 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/i/psc /tmp/claude-0/s/688227450205/scratchpad/fu/fin/f/psc 2>&1 | grep -av ': \(neither\|wider\|new\): hover' > /tmp/claude-0/s/688227450205/scratchpad/fu/fin/hl/$p"
  date > /tmp/claude-0/s/688227450205/scratchpad/fu/fin/hl/$p.end; sleep 5
done
echo done
