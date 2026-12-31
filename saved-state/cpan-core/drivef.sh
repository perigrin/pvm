S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W; export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
: > $S/pkf.out; flock -o $S/../heavy.lock bash $S/gatef.sh; tail -qn9 $S/pkf.out; [ "$(tail -qn1 $S/pkf.out)" = exit=0 ] || exit 1
[ "$(git branch --show-current)" = fix/flow-fills ] && git add internal && git commit -q -F $S/mf1 2>&1 | grep -i "fail\|error"; [ -z "$(git status --short)" ] && git log --oneline -1 && git push -q origin fix/flow-fills:wip/fix/flow-fills
