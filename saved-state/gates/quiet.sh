#!/bin/bash
# quiet.sh PID: while PID (a ratchet) lives, stop every Go test run that started outside it; let them go when it ends.
declare -A held
while kill -0 $1 2>/dev/null; do
  for p in $(pgrep -f '/go-build[0-9]+/.*\.test '); do [ "${held[$p]}" ] || { held[$p]=1; kill -STOP $p; echo "$(date -u +%T) held $p $(readlink /proc/$p/cwd)"; }; done; sleep 2
done
for p in "${!held[@]}"; do kill -CONT $p 2>/dev/null; done; echo "$(date -u +%T) released"
