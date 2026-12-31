S=/tmp/claude-0/s/688227450205/scratchpad/fcore
until [ -e $S/out/42.c.done ]; do sleep 5; done
for f in t.00 t.01 t.02 t.03 t.04 t.05 f.00 f.01 f.02 extlib; do [ -e $S/lists/$f ] && T=1200 flock -o $S/../single.lock bash $S/part.sh 42.$f /opt/perl-5.42.0/bin/perl $S/lists/$f; done; echo done > $S/out/42.done
