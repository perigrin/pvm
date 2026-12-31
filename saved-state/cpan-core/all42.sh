S=/tmp/claude-0/s/688227450205/scratchpad/fcore
for p in extlib dist cpan.00 cpan.01 cpan.02; do T=1200 flock -o $S/../single.lock bash $S/part.sh 42.$p /opt/perl-5.42.0/bin/perl $S/lists/$p; done; echo done > $S/out/42.done
