S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W; export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
[ "$(git branch --show-current)" = fix/flow-cpan ] && [ "$(git rev-parse --short=9 HEAD)" = bd5bab052 ] || exit 1
git checkout -q -- internal
for i in 1 2 3 4; do cp -r $S/st7/$i/* internal/; while [ -e $S/../ratchet.wait ]; do sleep 5; done
  g=gate3.sh o=pk.out; [ $i = 1 ] && g=gatef.sh o=pkf.out; : > $S/$o; flock -o $S/../heavy.lock bash $S/$g; tail -qn3 $S/$o
  [ "$(tail -qn1 $S/$o)" = exit=0 ] || { echo "step $i fails"; exit 1; }
  git add internal && git commit -q -F $S/st7/m$i 2>&1 | grep -i "fail\|error"; [ -z "$(git status --short)" ] && git log --oneline -1 || { echo "commit failed"; exit 1; }
  git push -q origin fix/flow-cpan:wip/fix/flow-cpan 2>/dev/null; done
diff -rq internal/flow $S/t7/internal/flow; diff -rq internal/chart $S/t7/internal/chart; echo all done
