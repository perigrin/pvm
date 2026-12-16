#!/bin/sh
# ABOUTME: G1's chalk measurement: runs the chart over every .pm under chalk's lib/ and every file under script/, from chalk's root with -Ilib.
# ABOUTME: Prints `chalk-accept: <accepted> of <total>` and each refused file; exits 0 only if all are accepted, or always with --report.
#
# Usage: sh internal/chart/offline/chalk-accept.sh [--report]
#   CHALK  chalk checkout (default /home/user/perigrin/chalk)
# The working directory is chalk's root and `-Ilib` is the only @INC entry given, as perl would be invoked there, so a
# relative `use lib` resolves against it. It also prints the chalk commit measured and the roots the loader was given. A missing chalk exits 2, with --report too.

die() { echo "chalk-accept.sh: $*" >&2; exit 2; }

chalk=${CHALK:-/home/user/perigrin/chalk}
[ -d "$chalk/lib" ] && [ -d "$chalk/script" ] || die "chalk is not at $chalk (no lib/ and script/ there)"
[ $# -le 1 ] || die "usage: chalk-accept.sh [--report]"
case $1 in "" | --report) ;; *) die "usage: chalk-accept.sh [--report]" ;; esac

root=$(cd "$(dirname "$0")/../../.." && pwd) || exit 2
tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT
(cd "$root" && go build -o "$tmp/chalkaccept" ./internal/chart/cmd/chalkaccept) || die "go build failed"

cd "$chalk" || die "cannot enter $chalk"
# Which tree was measured: chalk's commit and whether its working tree has changes (untracked files included).
if sha=$(git rev-parse HEAD 2>/dev/null); then
	if [ -z "$(git status --porcelain 2>/dev/null)" ]; then state=clean; else state=dirty; fi
	echo "chalk-accept: chalk at $sha ($state)"
else
	echo "chalk-accept: chalk at unknown (not a git checkout)"
fi
{ find lib -name '*.pm' -type f; find script -type f; } | LC_ALL=C sort > "$tmp/files"
[ -s "$tmp/files" ] || die "no files under $chalk/lib or $chalk/script"
# shellcheck disable=SC2046
"$tmp/chalkaccept" $1 -Ilib $(cat "$tmp/files")
