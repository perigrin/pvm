F=/tmp/claude-0/s/688227450205/scratchpad/fu; S=$F/..; export GOMAXPROCS=2; P=$S/w/p544/bin/perl; Q=/usr/local/bin/perl
bash $F/rnd-calls.sh u3 46000001 3000 $F/use3.test
cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow; ulimit -v 9000000
PVM_FLOW_PERL=$P:$Q timeout 3000 $F/use3.test -test.v -test.timeout 50m -test.run 'TestSort$|TestAsks$|TestDeclaredCalls|TestRenamed|TestWrittenLater|TestInteger|TestEveryWay|TestReferences|TestConstantSubs|TestTied|TestReads|TestReplaced|TestProofs|TestImports|TestObjectConstants|TestLists|TestParametersByUse|TestWhatAMatch|TestCallsAgainstPerl|TestProgramsAgainstPerl' > $F/holds3.out 2>&1
grep "^--- \|perl had" $F/holds3.out | cut -c1-200
awk 'NR%2==1' $F/ts6.txt > $F/ts12.txt; awk 'NR%2==1' $F/pm6.txt > $F/pm12.txt; awk 'NR%2==1' $F/t36.txt > $F/t312.txt; awk 'NR%2==1' $F/p36.txt > $F/p312.txt
$F/code3.sh $P main3 3 ts12.txt pm12.txt; $F/code3.sh $Q rest3 3 t312.txt p312.txt
grep -h "perl had\|answers" $F/code.main3.?.txt $F/code.rest3.?.txt | cut -c1-200; echo alldone
