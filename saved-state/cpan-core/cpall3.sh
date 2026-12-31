#!/bin/bash
# cpall.sh BIN TAG PERL PART...: parts of cp/lists in the box, one after another, each under the lock; out/cp.TAG.PART ends exit=N, tmp/rec.cp.TAG.PART is its record
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; B=$1; T=$2; P=$3; shift 3
for i; do while :; do bash $S/hold.sh; [ -e /tmp/claude-0/s/688227450205/scratchpad/ratchet.wait ] || break; done; n=cp.$T.$i; [ -s $S/out/$n ] && grep -q "^exit=[01]$" $S/out/$n && continue
cp $S/cp/lists/$i $S/tmp/l.$n; chmod 644 $S/tmp/l.$n; : > $S/tmp/rec.$n; chmod 666 $S/tmp/rec.$n
bash $S/hold.sh; GOMAXPROCS=1 flock -o /tmp/claude-0/s/688227450205/scratchpad/$LANE.lock bash $S/box.sh TMPDIR=/tmp/t$T PERL5LIB=/tmp/lib$T/lib/perl5 PVM_FLOW_RECORD=/tmp/rec.$n PVM_FLOW_PERL=$P PVM_FLOW_FILES=/tmp/l.$n GOMAXPROCS=1 timeout 1200 /tmp/$B -test.v -test.timeout 40m -test.run 'TestCodeAgainstPerl$' > $S/out/$n 2>&1; echo exit=$? >> $S/out/$n; done; touch $S/out/cp.$T.done
