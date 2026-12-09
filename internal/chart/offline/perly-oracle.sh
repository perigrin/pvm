#!/bin/sh
# ABOUTME: Prints the sync test's perly.y oracle from perly.go as it stood before the swap, pinned at a40fc1a4.
# ABOUTME: Offline only: make test never runs it. Usage: perly-oracle.sh precedence|terminals, inside the pvm repository.
#
# precedence: perly.y's 32 precedence declarations (perly.y:150-182) as perlyPrecedence transcribed them, one per line.
# terminals: each operator's or word's spelling with the terminals perly.go classed it under (toke.c's facts, each
# cited there), `spelling<TAB>T1 T2...`, sorted. Both lists were deleted when the tables came to be generated from
# CORE.tpm (M1a §5.3), so the pinned revision, on pu, is their only source; perigrin, "Keep perly.y oracle as test data
# (Recommended)". Write the output to grammar/testdata/perly/precedence.txt and operator-terminals.txt.
set -eu
pin=a40fc1a4
usage() { echo "usage: perly-oracle.sh precedence|terminals" >&2; exit 2; }
[ $# -eq 1 ] || usage
src=$(git show "$pin:internal/chart/grammar/perly.go")
case $1 in
precedence)
	printf '%s\n' "$src" | awk '/^const perlyPrecedence = `/ { on = 1; next } on && /^`/ { exit } on && NF { print }'
	;;
terminals)
	# A class keyed on an operator's or a word's text, in perlyOperatorClasses or perlyClasses: the classes the sync's
	# perly side read, whatever else the class is keyed on.
	printf '%s\n' "$src" | perl -ne '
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
