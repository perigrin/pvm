#!/bin/bash
# one8.sh TAG PERL LANE NAME LIST: one part in the box, once; out/NAME ends exit=N, tmp/rec.NAME is its record
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; T=$1 P=$2 L=$3 n=$4
grep -qs "^exit=[01]$" $S/out/$n && exit 0
cp $5 $S/tmp/l.$n; chmod 644 $S/tmp/l.$n; : > $S/tmp/rec.$n; chmod 666 $S/tmp/rec.$n
GOMAXPROCS=1 flock -o $S/../$L.lock bash $S/box8.sh TMPDIR=/tmp/t$T PERL5LIB=/tmp/lib$T/lib/perl5:t PERL_USE_UNSAFE_INC=1 PVM_FLOW_RECORD=/tmp/rec.$n PVM_FLOW_PERL=$P PVM_FLOW_FILES=/tmp/l.$n GOMAXPROCS=1 timeout 1200 /tmp/flowp.test -test.v -test.timeout 40m -test.run 'TestCodeAgainstPerl$' > $S/out/$n 2>&1; echo exit=$? >> $S/out/$n
