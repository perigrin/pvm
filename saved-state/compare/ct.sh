cd /home/user/pvm/.claude/worktrees/flow-reports/internal/flow
export PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl
for s in ${*:-1 2 3}; do PVM_FLOW_SEED=$s go test . -run "${T:-TestCountsAgainstPerl}" -count=1 -v 2>&1 | grep -v '^=== \|"my" variable' | cut -c1-240 | head -34; done
