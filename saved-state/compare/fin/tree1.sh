: > $2
while read -r f; do
  a=$({ timeout 300 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/i/psc parse "$f" 2>/dev/null; echo "exit $?"; } | awk '{print} /^exit /{print NR, $0 > "/dev/stderr"}' 2>/tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/ia | md5sum)
  b=$({ timeout 300 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/f/psc parse "$f" 2>/dev/null; echo "exit $?"; } | awk '{print} /^exit /{print NR, $0 > "/dev/stderr"}' 2>/tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/fa | md5sum)
  s=same; [ "$a" = "$b" ] || s=DIFF
  echo "$s $(tail -1 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/ia) $(tail -1 /tmp/claude-0/s/688227450205/scratchpad/fu/fin/t/fa) $f" >> $2
done < $1
