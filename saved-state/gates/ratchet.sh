#!/bin/bash
# ratchet.sh WORKTREE SHA LOG
S=/tmp/claude-0/s/688227450205/scratchpad; R=$3; end() { echo "$1; exit=1" >> $R; echo exit=1 >> $R; exit 1; }
export PATH=$S/a3b6/bin:$PATH TDT_FIXTURES=$S/w/tdt-attr PERL5_CORPUS=/opt/corpora/perl5 T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit GOFLAGS=-timeout=30m GOMEMLIMIT=5GiB GOMAXPROCS=3
cd $1 || exit 1; : > $R
[ "$(git rev-parse HEAD)" = $2 ] && [ -z "$(git status --short)" ] || end "tree not as expected"
echo "tree $2" >> $R
bash $S/quiet.sh $$ > $R.quiet 2>&1 &
for i in 1 2 3 4 5; do
  until [ "$(cut -d. -f1 /proc/loadavg)" -lt 2 ]; do sleep 5; done; echo "load $(cat /proc/loadavg)" >> $R
  make chart-ratchet > $R.run 2>&1; r=$?; cat $R.run >> $R
  grep -q 'too busy' $R.run || break
done
echo "exit=$r" >> $R; exit $r
