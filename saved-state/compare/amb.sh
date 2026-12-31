cd /tmp/claude-0/s/688227450205/scratchpad/fu
xargs -a loop.lst -n 1 timeout 60 nice ./psc.infer check 2>/dev/null | grep -F '[ambiguous]' > amb.infer
wc -l amb.infer
