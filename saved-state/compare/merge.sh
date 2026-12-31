F=/tmp/claude-0/s/688227450205/scratchpad/fu; cd /home/user/pvm/.claude/worktrees/flow-use || exit 1
export PATH=$F/../a3b6/bin:$PATH T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=$F/../w/tdt-attr GOMAXPROCS=2
[ "$(git branch --show-current)" = feat/flow-use ] || exit 1
go test ./internal/flow ./internal/psc/... ./internal/infer ./internal/types ./internal/declarations ./internal/chart/tpm ./internal/chart/load ./internal/chart/grammar/... > $F/m.txt 2>&1 || { grep "FAIL" $F/m.txt; exit 1; }
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals || exit 1
git add internal
printf 'chore: merge feat/flow-calls into feat/flow-use\n\nClaude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N\n' | git commit -q -F - > $F/hook.txt 2>&1 || { grep -A8 Failed $F/hook.txt; tail -5 $F/hook.txt; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-use; git log --oneline -1; git status --short
