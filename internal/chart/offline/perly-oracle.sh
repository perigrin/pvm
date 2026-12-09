#!/bin/sh
# ABOUTME: Prints the sync test's perly.y oracle: perly.y's precedence lines, and perly.go's toke.c terminals at a40fc1a4.
# ABOUTME: Offline only: make test never runs it. Usage: perly-oracle.sh precedence <perl5-tree> | terminals, in pvm.
#
# precedence: perly.y's precedence declarations, perly.y:150-182 of the pinned tree (perly-tokens.sh's pin and checks),
# `<type>` tags stripped, one per line, `%<assoc> TOKEN... # perly.y:N`.
# terminals: each operator's or word's spelling with the terminals perly.go classed it under (toke.c's facts, each
# cited there), `spelling<TAB>T1 T2...`, sorted. The lists were deleted when the tables came to be generated from
# CORE.tpm (M1a §5.3), so the pinned pvm revision, on pu, is their only record; perigrin, "Keep perly.y oracle as test
# data (Recommended)". Write the output to grammar/testdata/perly/precedence.txt and operator-terminals.txt.
set -eu
pin=a40fc1a4
perlypin=94e50866
usage() { echo "usage: perly-oracle.sh precedence <perl5-tree> | terminals" >&2; exit 2; }
[ $# -ge 1 ] || usage
case $1 in
precedence)
	[ $# -eq 2 ] || usage
	head=$(git -C "$2" rev-parse HEAD)
	case $head in
	$perlypin*) ;;
	*) echo "perly-oracle.sh: $2 is at $head, not the pinned perly.y revision $perlypin" >&2; exit 1 ;;
	esac
	[ -z "$(git -C "$2" status --porcelain)" ] || { echo "perly-oracle.sh: $2 has uncommitted changes; the pinned tree must be clean" >&2; exit 1; }
	awk 'NR >= 150 && NR <= 182 && /^%(left|right|nonassoc)[ \t]/ {
		gsub(/<[A-Za-z_0-9]+>/, " "); $1 = $1; print $0 " # perly.y:" NR
	}' "$2/perly.y"
	;;
terminals)
	[ $# -eq 1 ] || usage
	# A class keyed on an operator's or a word's text, in perlyOperatorClasses or perlyClasses: the classes the sync's
	# perly side read, whatever else the class is keyed on.
	git show "$pin:internal/chart/grammar/perly.go" | perl -ne '
		$on = 1 if /^var perly(Operator)?Classes = \[\]ClassDecl\{/;
		$on = 0 if $on && /^\}/;
		next unless $on && /^\t\{"([A-Za-z_0-9]+)", TokenClass\{/;
		my $t = $1;
		next unless /Kind: ptr\(lexer\.(?:Operator|Word)\)/ && /Text: ptr\("((?:[^"\\]|\\.)*)"\)/;
		(my $s = $1) =~ s/\\(.)/$1/g;
		$ts{$s}{$t} = 1;
		END { print "$_\t", join(" ", sort keys %{$ts{$_}}), "\n" for sort keys %ts }'
	;;
*) usage ;;
esac
