S=/tmp/claude-0/s/688227450205/scratchpad/fcore
for v in 44:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl 42:/opt/perl-5.42.0/bin/perl; do
for f in t.00 t.01 t.02 t.03 t.04 t.05 e.00 e.01 d.00 d.01 f.00 f.01 f.02 c/p00 c/p01 c/p02 c/p03 c/p04 c/p05 c/p06 c/p07 c/p08; do flock -o $S/../single.lock bash $S/part.sh ${v%%:*}.${f/\//.} ${v#*:} $S/lists/$f; done; echo done > $S/out/${v%%:*}.done; done
