#!/bin/bash
# cpart.sh TAG PERL DIST SECONDS: one distribution in the box, all of its .pm and .t; out/cpan/TAG.DIST ends exit=N, tmp/rec.cpan.TAG.DIST is its record
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; mkdir -p $S/out/cpan; n=cpan.$1.$3$SUF
(cd $S/tmp/cpan/$3; find lib t *.pm -name '*.pm' -o -name '*.t') 2>/dev/null | sort -u | awk -v n=${EACH:-1} 'NR%n==0' | sed "s#^#/tmp/cpan/$3/#" > $S/tmp/l.$n
: > $S/tmp/rec.$n; chmod 666 $S/tmp/rec.$n; chmod 644 $S/tmp/l.$n
GOMAXPROCS=1 bash $S/box.sh PERL5LIB=/tmp/lib$1/lib/perl5 PVM_FLOW_RECORD=/tmp/rec.$n PVM_FLOW_PERL=$2 PVM_FLOW_FILES=/tmp/l.$n GOMAXPROCS=1 timeout ${4:-1200} /tmp/${BIN:-flow.test} -test.v -test.timeout 40m -test.run 'TestCodeAgainstPerl$' > $S/out/cpan/$1.$3$SUF 2>&1; echo exit=$? >> $S/out/cpan/$1.$3$SUF
