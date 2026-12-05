#!/bin/sh
# Verdict reading for chart-prune-at-recognition (perigrin, 2026-12-05, "Aggregate and forest stage
# (Recommended)"): decision §6.6's protocol, interleaved B A B A B A in one quiet session.
# Usage: drive.sh <after-commit> <out-dir>
# Before is 2992548e, pu at refinement. Each side is built once, then run in turn.
# The exit: on speed-ratio-aggregate-longlived and speed-stage-forest-aggregate-longlived, the median of
# the three after runs is below the minimum of the three before runs.
# It refuses before any build: an out-dir that already holds a run file, an after commit that still has
# forest/bycontext.go, and (later, before each run) a session that does not go quiet by the deadline.
set -u
after=$1
out=$2
repo=/home/user/pvm
corpus=/opt/corpora/PerlOnJava/src/test/resources/unit
deadline=1800
for f in "$out"/run*; do
	[ -e "$f" ] || continue
	echo "drive.sh: refusing to overwrite an earlier run: $f" >&2
	exit 3
done
before=$(git -C "$repo" rev-parse 2992548e) || exit 2
after=$(git -C "$repo" rev-parse "$after") || exit 2
if git -C "$repo" cat-file -e "$after:internal/chart/forest/bycontext.go" 2>/dev/null; then
	echo "drive.sh: after commit $after still contains internal/chart/forest/bycontext.go" >&2
	exit 3
fi
mkdir -p "$out"
for side in before after; do
	eval c=\$$side
	wt=$out/wt-$side
	[ -d "$wt" ] || git -C "$repo" worktree add -q --detach "$wt" "$c" || exit 2
	(cd "$wt" && go build -o "$out/ratchet-$side" ./internal/chart/cmd/ratchet) || exit 2
done
# The ratchet reads its corpora relative to the module root, so each side runs from its own checkout.
n=0
for side in before after before after before after; do
	n=$((n + 1))
	eval c=\$$side
	waited=0
	while [ "$(cut -d' ' -f1 /proc/loadavg | awk '{print ($1 < 1.0)}')" != 1 ]; do
		if [ $waited -ge $deadline ]; then
			echo "drive.sh: the session was not quiet: load1 stayed at or above 1.0 for ${deadline}s before run $n" >&2
			exit 4
		fi
		sleep 15
		waited=$((waited + 15))
	done
	la=$(cat /proc/loadavg)
	start=$(date -u +%Y-%m-%dT%H:%M:%SZ)
	echo "quiet: load1 ${la%% *}" >"$out/run$n-$side.stderr"
	(cd "$out/wt-$side" && T1_CORPUS=$corpus "$out/ratchet-$side") >"$out/run$n-$side.stdout" 2>>"$out/run$n-$side.stderr"
	rc=$?
	end=$(date -u +%Y-%m-%dT%H:%M:%SZ)
	git -C "$out/wt-$side" checkout -q -- test/e2e/.perl-version 2>/dev/null
	cat >"$out/run$n-$side.meta" <<META
run: $n
state: $side
commit: $c
loadavg-before: $la
load1: ${la%% *}
cores: $(nproc)
kernel: $(uname -r)
waited-for-quiet-s: $waited
start: $start
end: $end
exit: $rc
META
done
echo done
