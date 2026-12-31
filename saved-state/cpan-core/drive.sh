S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W; export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
gate() { rm -f $S/pk.out; flock -o $S/../heavy.lock bash $S/gate3.sh; tail -4 $S/pk.out; [ "$(tail -1 $S/pk.out)" = exit=0 ]; }
com() { [ "$(git branch --show-current)" = fix/flow-core-4 ] && git add internal && git commit -q -F $1 2>&1 | grep -i "fail\|error"; [ -z "$(git status --short)" ] && git log --oneline -1 || { echo "commit failed"; exit 1; }; git push -q origin fix/flow-core-4:wip/fix/flow-core-4; }
T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go test ./internal/flow -run 'TestPrograms$' -update | tail -2; git diff --stat | cat
gate || exit 1; com $S/mM.txt
for i in 1 2 3 4; do cp -r $S/st/$i/. internal/flow/; gate || { echo "step $i fails"; exit 1; }; com $S/st/m$i; done
diff -rq internal/flow $S/c4/internal/flow; echo all done
