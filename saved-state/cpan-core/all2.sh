#!/bin/bash
# all2.sh: goes on with core on 5.42.0 where all.sh was stopped; the part that runs then is let to its end
S=/tmp/claude-0/s/688227450205/scratchpad/fcore
for f in t.00 t.01 t.02 t.03 t.04 t.05 e.00 e.01 d.00 d.01 f.00 f.01 f.02 c/p00 c/p01 c/p02 c/p03 c/p04 c/p05 c/p06 c/p07 c/p08; do n=42.${f/\//.}
while pgrep -f "part.sh $n " >/dev/null; do sleep 2; done
grep -q "^exit=" $S/out/$n 2>/dev/null && continue
bash $S/hold.sh
# the file may have come while this waited for the lane
flock -o $S/../single.lock bash $S/part.sh $n /opt/perl-5.42.0/bin/perl $S/lists/$f; done; echo done > $S/out/42.done
