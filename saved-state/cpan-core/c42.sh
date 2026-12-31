S=/tmp/claude-0/s/688227450205/scratchpad/fcore
for f in $S/lists/c/p*; do T=1200 flock -o $S/../single.lock bash $S/part.sh 42.c.${f##*/} /opt/perl-5.42.0/bin/perl $f; done; echo done > $S/out/42.c.done
