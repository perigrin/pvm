# c2.sh "header" "body" files... : tests the tree, commits the files, pushes
F=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-reports || exit 1
export GOMAXPROCS=2 T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
unset PVM_FLOW_PERL
[ "$(git branch --show-current)" = feat/flow-reports ] || exit 1
H=$1; B=$2; shift 2; git add "$@"
{ echo "$H"; echo; echo "$B"; echo; echo "Claude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N"; } | git commit -q -F - > $F/hook.txt 2>&1 || { tail -20 $F/hook.txt; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-reports 2>&1 | grep -i "reject\|error"; git log --oneline -1
