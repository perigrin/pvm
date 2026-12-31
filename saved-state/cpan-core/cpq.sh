S=/tmp/claude-0/s/688227450205/scratchpad/fcore; until [ -e $S/out/42.done ]; do sleep 20; done; L=$(ls $S/cp/lists)
bash $S/cpall.sh flow2.test 44 /tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl $L; bash $S/cpall.sh flow2.test 42 /opt/perl-5.42.0/bin/perl $L
