S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W; export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
gate() { : > $S/pk.out; flock -o $S/../heavy.lock bash $S/gate3.sh; tail -qn4 $S/pk.out; [ "$(tail -qn1 $S/pk.out)" = exit=0 ]; }
com() { [ "$(git branch --show-current)" = fix/flow-cpan ] && git add internal && git commit -q -F $1 2>&1 | grep -i "fail\|error"; [ -z "$(git status --short)" ] && git log --oneline -1 || { echo "commit failed"; exit 1; }; git push -q origin fix/flow-cpan:wip/fix/flow-cpan; }
[ -z "$(git status --short)" ] && git checkout -q -B fix/flow-cpan fix/flow-fills || exit 1
for i in 1 2 3 4 5 6; do cp $S/st6b/$i/* internal/flow/; [ $i = 6 ] || gate || { echo "step $i fails"; exit 1; }; com $S/st6b/m$i; done
diff -rq internal/flow $S/t6b/internal/flow; echo all done
