S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cd /home/user/pvm/.claude/worktrees/flow-core; F="demands.go reports_test.go flow_test.go classes_test.go testdata/NoExit.pm"; : > $S/four.out; mkdir -p $S/hold/testdata
for f in $F; do cp internal/flow/$f $S/hold/$f; git show :internal/flow/$f > internal/flow/$f; done
printf 'chore: merge pu into fix/flow-core\n\nIt brings the reports on operands, arguments and signatures.\n' > $S/m.txt
bash $S/gate.sh; tail -1 $S/pk.out >> $S/four.out; tail -1 $S/pk.out | grep -q exit=0 || exit 1
for f in $F; do cp $S/hold/$f internal/flow/$f; done
cat > $S/m.txt <<'M'
fix(flow): a sub in the place of exit may still end the program

`BEGIN { *CORE::GLOBAL::exit = sub { CORE::exit(0) } }` leaves an exit
that comes back or not. What follows it is not reached by each run, so
a report there is a note and no error.
M
bash $S/gate.sh; tail -1 $S/pk.out >> $S/four.out
GOMAXPROCS=2 go test ./internal/psc ./internal/chart/load ./internal/infer > $S/psc.out 2>&1; echo psc=$? >> $S/four.out
