# merges core-4 into flow-fills with t5b's tree, gates, commits, pushes
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W || exit 1
[ -z "$(git status --porcelain)" ] && git switch -q fix/flow-fills && [ "$(git branch --show-current)" = fix/flow-fills ] || { echo wrong state; exit 1; }
git merge --no-commit --no-ff fix/flow-core-4 > $S/m5.out 2>&1; git diff --name-only --diff-filter=U
cp $S/t5b/internal/flow/*.go $S/t5b/internal/flow/README.md internal/flow/; diff -r internal/flow $S/t5b/internal/flow || { echo tree differs; exit 1; }
flock -o $S/../heavy.lock bash $S/gatef.sh; tail -1 $S/pkf.out | grep -qx exit=0 || { tail -30 $S/pkf.out; echo gate failed; exit 1; }
git add internal/flow && printf 'Merge fix/flow-core-4 into fix/flow-fills\n\nOne condition is taken from both. Each load that opens a package has a\nmisspelt method of another one beside it, which is still reported.\n\nClaude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N\n' | PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH git commit -q -F - || { echo commit failed; exit 1; }
git push -q origin HEAD:wip/fix/flow-fills 2>&1 | tail -2; git log --oneline -1; go test -c -o $S/tmp/flowf2.test ./internal/flow; echo done
