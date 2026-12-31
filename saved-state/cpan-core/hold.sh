#!/bin/bash
# hold.sh: waits, between two parts, while ratchet.wait is there; ratchet.held is there once every runner that lives waits
R=/tmp/claude-0/s/688227450205/scratchpad
[ -e $R/ratchet.wait ] || exit 0
me=$R/ratchet.held.$PPID; touch $me
while [ -e $R/ratchet.wait ]; do [ $(ls $R/ratchet.held.* | wc -l) -ge $(pgrep -fc 'bash [^ ]*cpall3.sh ') ] && touch $R/ratchet.held; sleep 3; done; rm -f $me $R/ratchet.held
