#!/bin/bash
F=/tmp/claude-0/s/688227450205/scratchpad/fu; S=$F/..; P=$S/w/p544/bin/perl; Q=/usr/local/bin/perl; cd /home/user/pvm/.claude/worktrees/flow-use/internal/flow; ulimit -c 0
export GOMAXPROCS=2 PATH=$S/a3b6/bin:$PATH; T=$F/code.test
[ "$1" = skip ] || T=$F/oldgen.test $F/par.sh o544 31000001 1000 $P; unset T
T=$F/code.test $F/par.sh k544 31000001 5000 $P & T=$F/code.test $F/par.sh k542 32000001 5000 $Q & wait
echo done > $F/mix5a.done; T=$F/code.test
(for p in $P $Q; do for f in $F/../fa/m1.txt $S/w/framerev/s2/{a,b,c,d,e,f,g1,g11,h,i,j,m,n,o2,o11,q,r,t,u,v,w,y,z}.txt $F/../fa/n*.txt $F/../fa/p?.txt $F/../fa/j1.txt $F/../fa/k?.txt $F/../fa/q?.txt $F/../fa/s1.txt; do case $f in */now.txt|*/new.txt) continue;; esac; echo "== $f"; REVIEW=$f PVM_FLOW_PERL=$p timeout 1500 $T -test.run TestReview -test.v | grep "perl had\|answers" | cut -c1-250; done; done > $F/revg.txt 2>&1) &
(PVM_FLOW_PERL=$P:$Q $T -test.v -test.timeout 90m -test.run 'TestSort$|TestAsks$|TestDeclared|TestWrittenLater|TestInteger|TestEveryWay|TestConstantSubs|TestTied|TestReads|TestReplaced|TestProofs|TestImports|TestObjectConstants|TestLists|TestCallsAgainstPerl|TestProgramsAgainstPerl' > $F/holds.out 2>&1) & wait
awk 'NR%6==1' $F/../fa/ts.txt > $F/ts6.txt; awk 'NR%6==1' $F/../fa/pms.txt > $F/pm6.txt; awk 'NR%6==2' $F/../fa/t3.txt > $F/t36.txt; awk 'NR%6==2' $F/../fa/p3.txt > $F/p36.txt
$F/code.sh $P main 3 ts6.txt pm6.txt; $F/code.sh $Q rest 3 t36.txt p36.txt; bash $F/their.sh -b > $F/their.out 2>&1; echo done > $F/mix5.done
