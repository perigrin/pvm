#!/bin/bash
# part.sh NAME PERL LISTFILE: one part in the box; out/NAME ends exit=N, tmp/rec.NAME is its record
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; cp $3 $S/tmp/l.$1; chmod 644 $S/tmp/l.$1; : > $S/tmp/rec.$1; chmod 666 $S/tmp/rec.$1
GOMAXPROCS=1 bash $S/box.sh PVM_FLOW_RECORD=/tmp/rec.$1 PVM_FLOW_PERL=$2 PVM_FLOW_FILES=/tmp/l.$1 GOMAXPROCS=1 timeout 1200 /tmp/flow.test -test.v -test.timeout 40m -test.run 'TestCodeAgainstPerl$' > $S/out/$1 2>&1; echo exit=$? >> $S/out/$1
