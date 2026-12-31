S=/tmp/claude-0/s/688227450205/scratchpad; F=$S/fu; cd /home/user/pvm/.claude/worktrees/flow-calls || exit 1
export PATH=$S/a3b6/bin:$PATH T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=$S/w/tdt-attr GOMAXPROCS=2
[ "$(git branch --show-current)" = feat/flow-calls ] || exit 1
[ -z "$(gofmt -l internal/flow)" ] || { gofmt -l internal/flow; exit 1; }
go test ./internal/flow ./internal/psc/... ./internal/infer ./internal/types ./internal/declarations ./internal/chart/tpm ./internal/chart/load ./internal/chart/grammar/... > $F/m.txt 2>&1 || { grep -A5 "FAIL" $F/m.txt | head -30; exit 1; }
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals || exit 1
git add -A internal
printf 'chore: merge pu into feat/flow-calls\n\nClaude-Session: https://claude.ai/code/session_01YDSkrXBzd3pd6nDkewof8N\n' | git commit -q -F - > $F/hook.txt 2>&1 || { grep -A8 Failed $F/hook.txt; tail -5 $F/hook.txt; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-calls; git log --oneline -1; git status --short
