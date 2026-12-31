#!/bin/bash
# close1.sh TOKEN ISSUE: close ISSUE from a detached worktree at origin/pu, criteria run by git zhi.
S=/tmp/claude-0/s/688227450205/scratchpad; cd /home/user/pvm/.claude/worktrees/issues; git fetch -q origin pu
W=$S/closewt-$1; git worktree add -q --detach $W origin/pu && cd $W || exit 1
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit GOMAXPROCS=1 GOMEMLIMIT=2GiB ZHI_ACTOR=agent:83bb085ccd05-$1
git rev-parse HEAD
git zhi issue edit $2 --assign $ZHI_ACTOR </dev/null; git zhi issue edit $2 --state start </dev/null
git zhi issue edit $2 --state done --force </dev/null; git zhi issue edit $2 --unassign </dev/null
git zhi issue show $2 </dev/null | grep -E '^State|^- \['
cd $S; git -C /home/user/pvm/.claude/worktrees/issues worktree remove --force $W
