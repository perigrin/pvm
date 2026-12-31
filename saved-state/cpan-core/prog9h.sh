S=/tmp/claude-0/s/688227450205/scratchpad/fcore; R=/tmp/claude-0/s/688227450205/scratchpad; cd /home/user/pvm/.claude/worktrees/flow-core/internal/flow
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5 TDT_FIXTURES=$R/w/tdt-attr GOMAXPROCS=4
[ "$(git rev-parse --short=9 HEAD)" = $3 ] && [ -z "$(git status --short)" ] || { echo exit=moved > $S/prog.$1.out; exit; }
$2 -e1 || { echo exit=noperl > $S/prog.$1.out; exit; }
PVM_FLOW_PERL=$2 timeout 2400 $S/tmp/${PB:-flow9.test} -test.v -test.timeout 40m -test.skip 'TestCodeAgainstPerl|Random' > $S/prog.$1.out 2>&1; echo exit=$? >> $S/prog.$1.out
