# the second halves, after cpq.sh
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; while pgrep -f cpq.sh >/dev/null; do sleep 20; done; L=$(cd $S/cp/lists; ls *b)
bash $S/cpall.sh flow2.test 44 /tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl $L; bash $S/cpall.sh flow2.test 42 /opt/perl-5.42.0/bin/perl $L; touch $S/out/cp.all.done
