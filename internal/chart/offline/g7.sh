#!/bin/sh
# ABOUTME: G7's timing: builds cmd/g7, runs it seven times timed from exec as wall clock, prints the median against the bound.
# ABOUTME: Module, chalk commit and perl library come from testdata/m1a/g7-module.txt; exits 1 only for "G7 bound exceeded".
#
# Usage: sh internal/chart/offline/g7.sh
#   CHALK_DIR   chalk checkout (default /home/user/perigrin/chalk), which must be at the recorded commit
#   G7_BOUND_MS the bound in ms (default 100)
#   G7_RECORD=1 append the run to testdata/m1a/g7-timings.txt
# Wall time is read from `date +%s%N` around the binary, so it includes one date exec (about a millisecond) and is a
# slight overestimate. Run it with nothing else heavy on the machine.

die() { echo "g7.sh: $*" >&2; exit 2; }

cd "$(dirname "$0")/../../.." || exit 2
rec=internal/chart/testdata/m1a/g7-module.txt
out=internal/chart/testdata/m1a/g7-timings.txt
chalk=${CHALK_DIR:-/home/user/perigrin/chalk}
bound=${G7_BOUND_MS:-100}

[ -f "$rec" ] || die "missing record $rec"
module=$(sed -n 's/^module: \([^ ]*\) .*/\1/p' "$rec")
commit=$(sed -n 's/^chalk-commit: \([0-9a-f]*\).*/\1/p' "$rec")
perl_lib=$(sed -n 's/^perl-lib: //p' "$rec" | grep -o '/opt/[^ ]*' | tr '\n' ' ')
[ -n "$module" ] && [ -n "$commit" ] && [ -n "$perl_lib" ] || die "$rec lacks module, chalk-commit or perl-lib"

head=$(git -C "$chalk" rev-parse HEAD 2>/dev/null) || die "$chalk is not a git checkout"
case $head in "$commit"*) ;; *) die "chalk is at $head, the record says $commit" ;; esac
[ -f "$chalk/$module" ] || die "$chalk/$module does not exist"
for d in $perl_lib; do [ -d "$d" ] || die "perl library root $d does not exist"; done

tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/g7" ./internal/chart/cmd/g7 || die "go build failed"

cpu=$(sed -n 's/^model name[^:]*: //p' /proc/cpuinfo 2>/dev/null | head -n 1)
machine="nproc $(nproc), $cpu"
# shellcheck disable=SC2086
set -- "$chalk/lib" $perl_lib

times=
i=1
while [ $i -le 7 ]; do
	a=$(date +%s%N)
	"$tmp/g7" "$@" "$chalk/$module" > "$tmp/out.$i" 2> "$tmp/err" || { cat "$tmp/err" >&2; die "g7 failed"; }
	b=$(date +%s%N)
	times="$times $(( (b - a) / 1000 ))"
	i=$((i + 1))
done

# Microseconds, sorted; the median is the fourth.
sorted=$(for t in $times; do echo "$t"; done | sort -n)
mid=$(echo "$sorted" | sed -n 4p)
med=$(awk -v u="$mid" 'BEGIN { printf "%.1f", u / 1000 }')
all=$(for t in $times; do awk -v u="$t" 'BEGIN { printf "%.1f\n", u / 1000 }'; done | tr '\n' ' ' | sed 's/ $//')
# The split printed is that of the run whose time was the median.
n=1; for t in $times; do [ "$t" = "$mid" ] && break; n=$((n + 1)); done
branching=$(sed -n 's/^branching=//p' "$tmp/out.$n")

report() {
	echo "G7 $module chalk $commit"
	echo "machine: $machine"
	echo "seven wall times (ms, from exec): $all"
	sed -n '/^stage /p;/^tpm file /p' "$tmp/out.$n"
	echo "median $med branching=$branching"
}
report
if [ "$G7_RECORD" = 1 ]; then
	{ echo "# $(date -u +%Y-%m-%dT%H:%MZ) load $(cut -d' ' -f1 /proc/loadavg)"; report; } >> "$out"
fi
if awk -v m="$med" -v b="$bound" 'BEGIN { exit !(m > b) }'; then
	echo "G7 bound exceeded: median $med ms > $bound ms"
	exit 1
fi
