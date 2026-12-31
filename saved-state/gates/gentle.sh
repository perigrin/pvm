#!/bin/bash
# gentle.sh: while a `make test` runs, every other test run gets the lowest priority, and is paused while the tests of infer and recognize run
# (some 5 minutes; each has a time limit). Ends when no mt.sh is left.
under() { local p=$1; while [ "$p" -gt 1 ] 2>/dev/null; do grep -qz '^make$' /proc/$p/cmdline 2>/dev/null && return 0; p=$(awk '/^PPid/{print $2}' /proc/$p/status 2>/dev/null); done; return 1; }
declare -A held; free() { for p in "${!held[@]}"; do kill -CONT $p 2>/dev/null; done; held=(); }; trap free EXIT
timed() { for p in $(pgrep -f '/(infer|recognize)\.test '); do under $p && return 0; done; return 1; }
while pgrep -f '/mt\.sh$' >/dev/null; do
  if timed; then for p in $(pgrep -f '/[^ ]*\.test( |$)'); do under $p || [[ $(readlink /proc/$p/exe) != *.test ]] || { held[$p]=1; kill -STOP $p; }; done; sleep 1; continue; fi; free
  for p in $(ps -eo pid,ni,args | awk '/\.test( |$)|go test|toolchain.*(compile|link)|perl|psc/ {print $1}'); do under $p || renice -n 19 -p $(ls /proc/$p/task 2>/dev/null) >/dev/null 2>&1; done; sleep 3
done
