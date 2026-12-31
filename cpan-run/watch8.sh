# ends at the first line that new8.py has and seen8 has not
S=/WORK; F=$S/seen8
while :; do for t in 42 44; do python3 -I $S/new8.py $t 2>/dev/null | grep "NEW\|PANIC\|DIED" | grep -v " cp\.4" | sed "s/^/$t /" | cut -c1-500; done | grep -vxFf $F > $S/seen.new && { cat $S/seen.new; cat $S/seen.new >> $F; exit; }; sleep 30; done
