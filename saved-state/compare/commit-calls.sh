#!/bin/bash
# commit.sh "header" ["body"]
F=/tmp/claude-0/s/688227450205/scratchpad/fu
cd /home/user/pvm/.claude/worktrees/flow-calls || exit 1
export GOMAXPROCS=2 T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
unset PVM_FLOW_PERL
D=internal/flow
back() { :; }
[ "$(git branch --show-current)" = feat/flow-calls ] || { back; exit 1; }
gofmt -w $D/*.go; go test ./$D -run 'TestPrograms$' -update >/dev/null
go test ./$D ./internal/psc/... ./internal/infer ./internal/types ./internal/declarations ./internal/chart/tpm ./internal/chart/load ./internal/chart/grammar/... > $F/commit.txt 2>&1 || { tail -15 $F/commit.txt | cut -c1-250; back; exit 1; }
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals >/dev/null || { echo consumer; back; exit 1; }
git add ${ADD:-$D}
{ echo "$1"; echo; [ -n "$2" ] && { echo "$2"; echo; }; echo "Claude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N"; } | git commit -q -F - > $F/hook.txt 2>&1 || { grep -A8 Failed $F/hook.txt; tail -5 $F/hook.txt; back; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-calls 2>&1 | grep -i "reject\|error"
git log --oneline -1; head -2 $D/testdata/passing.txt; back
