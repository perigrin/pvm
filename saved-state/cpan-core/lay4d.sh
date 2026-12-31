S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W || exit 1
for n in 1 2; do
 [ "$(git branch --show-current)" = fix/flow-core-4 ] || { echo wrong branch; exit 1; }
 cp $S/st4d/$n/* internal/flow/
flock -o $S/../heavy.lock bash $S/gate3.sh; tail -1 $S/pk.out | grep -qx exit=0 || { tail -30 $S/pk.out; echo gate failed at $n; exit 1; }
 git add internal/flow && { cat $S/st4d/m$n; printf '\nClaude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N\n'; } | PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH git commit -q -F - || { echo commit failed at $n; exit 1; }
 git push -q origin HEAD:wip/fix/flow-core-4 2>&1 | tail -2; git log --oneline -1
done
diff -r internal/flow $S/c5/internal/flow && echo same as c5; git status --short
(cd $W && go test -c -o $S/tmp/flow4d.test ./internal/flow); echo done
