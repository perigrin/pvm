W=/home/user/pvm/.claude/worktrees/flow-reports; D=/tmp/claude-0/s/688227450205/scratchpad/fu/dev
for f in $W/internal/flow/*.go $W/internal/declarations/*.tpm $W/internal/chart/tpm/*.go; do t=$D/${f#$W/}; cmp -s $f $t || cp $f $t; done
