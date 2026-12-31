S=/tmp/claude-0/s/688227450205/scratchpad/fcore
for v in 42:/opt/perl-5.42.0/bin/perl 44:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl; do
flock -o $S/../single.lock bash $S/box.sh PVM_FLOW_PERL=${v#*:} PVM_FLOW_FILES=/tmp/l.all GOMAXPROCS=1 timeout 1200 /tmp/zparse.test -test.v -test.run TestZParse$ > $S/out/zparse.${v%%:*} 2>&1; echo exit=$? >> $S/out/zparse.${v%%:*}; done
