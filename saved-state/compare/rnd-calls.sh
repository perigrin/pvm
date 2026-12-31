#!/bin/bash
# rnd.sh tag seed count binary : random programs on both perls; run it behind the lock, in the background
F=/tmp/claude-0/s/688227450205/scratchpad/fu; S=$F/..
export GOMAXPROCS=2 T=$4
$F/par.sh $1p $2 $3 $S/w/p544/bin/perl & $F/par.sh $1q $(($2+500000)) $3 /usr/local/bin/perl & wait
cat $F/$1p.txt $F/$1q.txt | cut -c1-200; rm -f $F/$1?.?.out; echo done
