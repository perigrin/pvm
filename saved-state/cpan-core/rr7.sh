S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export MORE="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh cpu $S/askpu.test $S/rfcp; bash $S/rr.sh cnow $S/ask.test $S/rfcp; MORE= bash $S/rr.sh old7 $S/ask7.test $S/rfiles
