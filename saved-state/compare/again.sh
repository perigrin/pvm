#!/bin/bash
# the last part of commit.sh, where only the hooks said no
F=/tmp/claude-0/s/688227450205/scratchpad/fu; D=internal/flow; cd /home/user/pvm/.claude/worktrees/flow-use || exit 1
export GOMAXPROCS=2 PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
for f in dump_test.go gen_scratch_test.go mine_scratch_test.go; do [ -f $D/$f ] && mv $D/$f $F/$f.txt; done
back() { for f in dump_test.go gen_scratch_test.go mine_scratch_test.go; do cp $F/$f.txt $D/$f; done; }
[ "$(git branch --show-current)" = feat/flow-use ] || { back; exit 1; }
gofmt -w $D/*.go; git add $D docs/plans/2026-12-28-flow-analysis-design.md
{ echo "$1"; echo; [ -n "$2" ] && { echo "$2"; echo; }; echo "Claude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N"; } | git commit -q -F - > $F/hook.txt 2>&1 || { grep -A8 Failed $F/hook.txt; tail -5 $F/hook.txt; back; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-use 2>&1 | grep -i "reject\|error"
git log --oneline -1; head -2 $D/testdata/passing.txt; back
