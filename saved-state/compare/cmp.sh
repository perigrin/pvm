#!/bin/bash
S=/tmp/claude-0/s/688227450205/scratchpad; F=$S/fu; ulimit -v 14000000; export GOMAXPROCS=3
timeout 7000 $F/compare $F/old/psc $F/new/psc /opt/perl-5.42.0/lib/5.42.0 /opt/corpora/perl5/t /opt/corpora/perl5/lib > $F/cmp.out 2> $F/cmp.err; echo "exit $?" >> $F/cmp.err
grep -c "^[-+~!]" $F/cmp.out; tail -12 $F/cmp.out | cut -c1-250; tail -5 $F/cmp.err | cut -c1-250
