#!/bin/bash
# rev.sh file [name part]
export GOMAXPROCS=2 PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH PVM_FLOW_PERL=${P:-/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl}
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow
REVIEW="$1" ONLY="$2" timeout 900 go test . -count=1 -run TestReview -v | grep -v "^===\|^ *---\|^PASS\|^ok\|^FAIL" | cut -c1-250
