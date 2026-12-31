cd /home/user/pvm/.claude/worktrees/flow-reports-7
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=/tmp/claude-0/s/688227450205/scratchpad/w/tdt-attr GOFLAGS=-timeout=30m
git rev-parse HEAD
make test; e=$?
git checkout -- test/e2e/.perl-version
echo "exit=$e"
