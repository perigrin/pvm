cd /home/user/pvm/.claude/worktrees/flow-reports-7; S=/tmp/claude-0/s/688227450205/scratchpad/fu
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr
go test ./internal/flow -count=1 -timeout 25m > $S/r7.log 2>&1; r=$?; echo "package exit $r"
go test ./internal/chart/cst -run TestNoConsumerImportsChartInternals -count=1 > $S/cst.log 2>&1; c=$?; echo "cst exit $c"
PVM_FLOW_PERL=/opt/perl-5.42.0/bin/perl:/tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl go test ./internal/flow -run 'TestNumericStrings$|TestCodeInStrings$' -count=1 -v > $S/r7p.log 2>&1; p=$?; echo "with perl exit $p, $(grep -c '^--- PASS' $S/r7p.log) tests"
if [ $r != 0 ] || [ $c != 0 ] || [ $p != 0 ] || [ "$(git branch --show-current)" != feat/flow-reports-7 ]; then grep -- "--- FAIL\|want" $S/r7.log $S/r7p.log | head; exit 1; fi
export PATH=/tmp/claude-0/s/688227450205/scratchpad/a3b6/bin:$PATH
git add internal/flow; git commit -q -F $S/mn > $S/c.log 2>&1; k=$?; echo "commit $k"; [ $k = 0 ] || { tail -5 $S/c.log; exit 1; }
git push -q origin HEAD:refs/heads/wip/feat/flow-reports-7; echo "push $?"; git log --oneline -1; git status --short
