# cmprep.sh OLD_PSC NEW_PSC LIST OUTDIR: the reports of two builds of psc over the files of LIST, turn by turn, then the diff.
export GOMAXPROCS=1 PATH=/opt/perl-5.42.0/bin:$PATH; mkdir -p "$4"; : > "$4/old"; : > "$4/new"; : > "$4/trouble"
one() { timeout 120 "$1" check "$2" > "$4/out" 2>&1; c=$?; [ $c -gt 1 ] && echo "$1 exit $c $2" >> "$4/trouble"; grep -a '^/.*\]$' "$4/out" >> "$3"; }
while read -r f; do one "$1" "$f" "$4/old" "$4"; one "$2" "$f" "$4/new" "$4"; done < "$3"
wc -l "$4/old" "$4/new" "$4/trouble"; diff "$4/old" "$4/new" > "$4/diff"; echo "diff $?"
