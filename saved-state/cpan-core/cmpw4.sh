# the option: run the new binary only over files that have a report by the option alone, as the change can only take such ones away
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; export RWARN=1; M="$S/tmp/lib42/lib/perl5 $S/tmp/lib42/lib/perl5/x86_64-linux-thread-multi"
only() { diff $S/rr/$1 $S/rr/$2 | grep '^[<>]' | grep -o '/[^ ]*:[0-9]*:' | sed 's/:[0-9]*:$//' | sort -u > $S/w.$1; wc -l $S/w.$1; }
cmpo() { diff <(sort $S/rr/$1) <(awk 'NR==FNR{f[$1]=1;next}{n=$1;sub(/:[0-9]+:$/,"",n); if(n in f)print}' $S/w.$1 $S/rr/$2 | sort); }
only w1 new9; bash $S/rr.sh w2 $S/tmp/askw6.test $S/w.w1; diff <(awk 'NR==FNR{f[$1]=1;next}{n=$1;sub(/:[0-9]+:$/,"",n); if(n in f)print}' $S/w.w1 $S/rr/w1 | sort) <(sort $S/rr/w2) > $S/rr/d.w; echo "w: $(grep -c '^<' $S/rr/d.w) lost, $(grep -c '^>' $S/rr/d.w) new"
