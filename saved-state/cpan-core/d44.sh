# dist again on 5.42.0, then all of it on 5.44.0
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; p5=/opt/perl-5.42.0/bin/perl; p4=/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl
until [ -e $S/out/42.done ]; do sleep 5; done
one() { flock -o $S/../single.lock bash $S/part.sh $1 $2 $3; }
one 42.d.00 $p5 $S/lists/d.00; one 42.d.01 $p5 $S/lists/d.01; one 42.c.p04 $p5 $S/lists/c/p04
for f in t.00 t.01 t.02 t.03 t.04 t.05 extlib d.00 d.01 f.00 f.01 f.02 c/p00 c/p01 c/p02 c/p03 c/p04 c/p05 c/p06 c/p07 c/p08; do one 44.${f/\//.} $p4 $S/lists/$f; done; echo done > $S/out/44.done
