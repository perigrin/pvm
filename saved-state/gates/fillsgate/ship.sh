# waits for the running make test; only on a pass and an unmoved clean tree: push, PR, merge when green
set -u; S=/tmp/claude-0/s/688227450205/scratchpad; W=$S/w/fillsgate; cd /home/user/pvm/.claude/worktrees/flow-reports-7; H=$(git rev-parse HEAD)
until tail -1 $W/mt.log 2>/dev/null | grep -q '^exit='; do sleep 10; done
[ "$(tail -1 $W/mt.log)" = exit=0 ] && grep -q "^$H" $W/mt.log || { echo "make test did not pass"; exit 1; }
[ "$(git rev-parse HEAD)" = $H ] && [ -z "$(git status --short)" ] && [ "$(git branch --show-current)" = gate/flow-fills ] || { echo "tree moved"; git status --short; exit 1; }
git push -q origin HEAD:refs/heads/fix/flow-fills || exit 1
gh api repos/perigrin/pvm/pulls -f title='fix(flow): open the packages that a call fills with subs' -f head=fix/flow-fills -f base=pu -F body=@$W/pr.md --jq .number > $W/prnum || exit 1
sleep 90; until tail -1 $W/merge.log 2>/dev/null | grep -q "^exit="; do sleep 20; done; bash $S/waitmerge.sh $(cat $W/prnum) $H $W/merge.log
