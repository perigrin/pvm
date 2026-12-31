#!/bin/bash
cd /home/user/pvm/.claude/worktrees/flow-calls/internal/flow; F=/tmp/claude-0/s/688227450205/scratchpad/fu
export FOCUS=${FOCUS-'local *w# = \V|sub p# :proto|$y# = $x#;'} PVM_FLOW_PERL=${P:-/usr/local/bin/perl} GOMAXPROCS=2
for s in "$@"; do REDUCE=$s timeout 280 $F/focc.test -test.run TestReduceScratch -test.v | grep -v "^===\|^---\|PASS" | grep -v '^use v5.40; no warn\|^$'; done
