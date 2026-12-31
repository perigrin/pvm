S=/tmp/claude-0/s/688227450205/scratchpad/fcore; W=/home/user/pvm/.claude/worktrees/flow-core; cd $W; rm -f $S/three.out
cp internal/flow/code_test.go $S/code.new; cp internal/flow/README.md $S/readme.new
git show HEAD:internal/flow/code_test.go > internal/flow/code_test.go; git show HEAD:internal/flow/README.md > internal/flow/README.md
cat > $S/m.txt <<'M'
fix(flow): what comes before an exit that comes back is kept

Where a sub may stand in the place of exit or die, the block before the
call was not ended, so what follows did not see its writes. A sub that a
module puts there is seen too, by the globs that its facts name. A
string of undef is now held by a program.
M
bash $S/gate.sh; tail -1 $S/pk.out >> $S/three.out; tail -1 $S/pk.out | grep -q exit=0 || exit 1
cp $S/code.new internal/flow/code_test.go; cp $S/readme.new internal/flow/README.md
cat > $S/m.txt <<'M'
test(flow): count the answers of real code that prove something

Any value fits Scalar, so an answer to it is no proof. The test counts
the questions, those that perl refuses, the answers and those that are
not Scalar, and the tests that were cut off, for each file and in all.
PVM_FLOW_RECORD keeps them, with the files that gave nothing.
M
bash $S/gate.sh; tail -1 $S/pk.out >> $S/three.out
