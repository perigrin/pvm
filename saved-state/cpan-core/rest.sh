# rest.sh TAG PERL LANE: the rest of 013b in 4 parts, then the files with a cut-off test, each alone
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; T=$1; P=$2; L=$3
one() { n=$1; [ -s $S/out/$n ] && grep -q "^exit=[01]$" $S/out/$n && return; : > $S/tmp/rec.$n; chmod 666 $S/tmp/rec.$n; bash $S/hold.sh
flock -o $S/../$L.lock bash $S/box.sh TMPDIR=/tmp/t$T PERL5LIB=/tmp/lib$T/lib/perl5 PVM_FLOW_RECORD=/tmp/rec.$n PVM_FLOW_PERL=$P PVM_FLOW_FILES=/tmp/$2 GOMAXPROCS=1 timeout 1200 /tmp/flowc4.test -test.v -test.timeout 40m -test.run 'TestCodeAgainstPerl$' > $S/out/$n 2>&1; echo exit=$? >> $S/out/$n; }
for i in 0 1 2 3; do one rest.$T.$i l.rest.$T.$i; done
i=0; while read -r f; do echo "$f" > $S/tmp/l.cut.$T.$i; chmod 644 $S/tmp/l.cut.$T.$i; one cut.$T.$i l.cut.$T.$i; i=$((i+1)); done < $S/cp/cut.$T
cd $S/out; grep -H "^exit=" rest.$T.* cut.$T.*; grep -ah "answers not Scalar.*tests cut off" cut.$T.* | grep -a cpan | cut -c1-200; grep -ah -A6 "bin/perl:$" rest.$T.* cut.$T.* | cut -c1-200
