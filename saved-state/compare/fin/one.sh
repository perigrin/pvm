export GOMAXPROCS=1 PATH=/opt/perl-5.42.0/bin:$PATH; : > $2
while read -r f; do timeout 120 /tmp/claude-0/s/688227450205/scratchpad/fu/cnt8.fl91/f/psc check "$f" > $2.x 2>&1; c=$?; [ $c -gt 1 ] && echo "exit $c $f" >> /tmp/claude-0/s/688227450205/scratchpad/fu/fin/o/trouble; grep -a '^/.*\]$' $2.x >> $2; done < $1
