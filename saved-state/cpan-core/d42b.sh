# the rest of 5.42.0 again, with the test that 5.44.0 had
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; p5=/opt/perl-5.42.0/bin/perl
until [ -e $S/out/44.done ]; do sleep 5; done; cp $S/out/42.* $S/old42/
for f in t.00 t.01 t.02 t.03 t.04 t.05 f.00 f.01 f.02 c/p00 c/p01 c/p02 c/p03 c/p05 c/p06 c/p07 c/p08; do flock -o $S/../single.lock bash $S/part.sh 42.${f/\//.} $p5 $S/lists/$f; done; echo done > $S/out/42b.done
