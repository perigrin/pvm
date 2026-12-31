S=/tmp/claude-0/s/688227450205/scratchpad/fcore
bash $S/rr.sh ref3 $S/rr/ref3.bin $S/rfiles; bash $S/rr.sh new4 $S/rr/new4.bin $S/rfiles
export MORE="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
bash $S/rr.sh cref3 $S/rr/ref3.bin $S/rfcp; bash $S/rr.sh cnew4 $S/rr/new4.bin $S/rfcp
