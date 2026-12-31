# full.sh worktree tag seed : all checks of one tree
W=$1; S=/tmp/claude-0/s/688227450205/scratchpad; F=$S/fu; T=$F/$2.test; P=$S/w/p544/bin/perl; Q=/usr/local/bin/perl
cd /home/user/pvm/.claude/worktrees/$W/internal/flow; ulimit -v 9000000; ulimit -c 0; export GOMAXPROCS=2 PERL5_CORPUS=/opt/corpora/perl5 T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit
r() { PVM_FLOW_PERL=$1 PVM_FLOW_SEED=$2 PVM_FLOW_PROGRAMS=$3 timeout 6500 $T -test.run "$4" -test.v -test.timeout 105m > $F/$5.out 2>&1; }
half=2500
S0=$SEED
r $P $S0 $half 'TestAgainstPerl$' $TAG.a & r $P $((S0+half)) $half 'TestAgainstPerl$' $TAG.b & r $Q $((S0+500000)) $half 'TestAgainstPerl$' $TAG.c & r $Q $((S0+500000+half)) $half 'TestAgainstPerl$' $TAG.d & wait
r "" $S0 3000 'TestLessCertainIsNotNarrower|TestOrderDoesNotMatter' $TAG.e &
r $P:$Q $S0 5 'TestDeclaredAgainstPerl' $TAG.f &
r $P:$Q $S0 20 'TestCallsAgainstPerl|TestOperatorsAgainstPerl|TestProgramsAgainstPerl|TestEveryWay|TestSort$|TestContext|TestImports|TestReferences|TestDeclaredCalls|TestRenamed|TestLists|TestReads|TestValues|TestTied|TestProofs' $TAG.g & wait
for k in main rest; do p=$P; l="ts6.txt pm6.txt"; [ $k = rest ] && { p=$Q; l="t36.txt p36.txt"; }
 for f in $l; do cat $F/$f; done > $F/$TAG.files; for i in 0 1 2; do awk -v i=$i 'int(NR/20)%3==i' $F/$TAG.files > $F/$TAG.s$i; PVM_FLOW_FILES=$F/$TAG.s$i PVM_FLOW_PERL=$p timeout 6500 $T -test.run TestCodeAgainst -test.v -test.timeout 105m > $F/$TAG.$k$i.out 2>&1 & done; wait; done
for f in $F/$TAG.?.out $F/$TAG.main?.out $F/$TAG.rest?.out; do echo "== ${f##*/}"; awk '/seed [0-9]+/{s=$0} /perl had|narrower|panic/{print substr(s,1,80), substr($0,1,230)}' $f | head -20; grep "^--- \|^ *--- FAIL\|answers\|too many" $f | cut -c1-160 | head -40; done; echo alldone
