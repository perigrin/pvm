#!/bin/sh
# ABOUTME: Prints perl's grouping of an expression at each pair of adjacent precedence levels, for the CORE.tpm sync test.
# ABOUTME: Offline only: make test never runs it. Usage: perl-levels.sh > grammar/testdata/perl-levels.txt; refuses any perl but 5.42.0.
set -eu
version=$(perl -e 'print $^V')
[ "$version" = v5.42.0 ] || { echo "perl-levels.sh: perl is $version, not v5.42.0" >&2; exit 1; }

# deparse prints perl -MO=Deparse,-p's reading of $1 under `use v5.36`, or `refused` when perl reports a syntax error and
# `error` for any other compile error.
deparse() {
	if out=$(timeout 10 perl -MO=Deparse,-p -e "use v5.36; no warnings; $1;" </dev/null 2>&1); then
		printf '%s' "$out"
	else
		case $out in *"syntax error"*) printf refused ;; *) printf error ;; esac
	fi
}

echo "# perl 5.42.0: perl -MO=Deparse,-p under \`use v5.36\`, captured by internal/chart/offline/perl-levels.sh."
echo "# first<TAB>second<TAB>expression<TAB>grouping: left when perl reads it as its first operator bound first, right as its"
echo "# second, refused on a syntax error, other otherwise. Operators are named as the sync test names them."

# One line per expression: its first and second operator, the expression, and it grouped left and grouped right.
# The pairs are perlop's adjacent rows, tightest first, each way round where both are infix.
while IFS='	' read -r first second expr left right; do
	got=$(deparse "$expr")
	case $got in
	refused) verdict=refused ;;
	"$(deparse "$left")") verdict=left ;;
	"$(deparse "$right")") verdict=right ;;
	*) verdict=other ;;
	esac
	printf '%s\t%s\t%s\t%s\n' "$first" "$second" "$expr" "$verdict"
done <<'EOF'
prefix ++	**	++$::a ** $::b	(++$::a) ** $::b	++($::a ** $::b)
prefix !	**	!$::a ** $::b	(!$::a) ** $::b	!($::a ** $::b)
prefix -	**	-$::a ** $::b	(-$::a) ** $::b	-($::a ** $::b)
prefix !	=~	!$::a =~ $::b	(!$::a) =~ $::b	!($::a =~ $::b)
prefix \	=~	\$::a =~ $::b	(\$::a) =~ $::b	\($::a =~ $::b)
=~	*	$::a =~ $::b * $::c	($::a =~ $::b) * $::c	$::a =~ ($::b * $::c)
*	=~	$::a * $::b =~ $::c	($::a * $::b) =~ $::c	$::a * ($::b =~ $::c)
*	+	$::a * $::b + $::c	($::a * $::b) + $::c	$::a * ($::b + $::c)
+	*	$::a + $::b * $::c	($::a + $::b) * $::c	$::a + ($::b * $::c)
+	<<	$::a + $::b << $::c	($::a + $::b) << $::c	$::a + ($::b << $::c)
<<	+	$::a << $::b + $::c	($::a << $::b) + $::c	$::a << ($::b + $::c)
prefix -e	<<	-e $::a << $::b	(-e $::a) << $::b	-e ($::a << $::b)
prefix -e	<	-e $::a < $::b	(-e $::a) < $::b	-e ($::a < $::b)
prefix -e	isa	-e $::a isa A	(-e $::a) isa A	-e ($::a isa A)
isa	<	$::a isa A < $::b	($::a isa A) < $::b	$::a isa (A < $::b)
<	isa	$::a < $::b isa A	($::a < $::b) isa A	$::a < ($::b isa A)
isa	isa	$::a isa A isa B	($::a isa A) isa B	$::a isa (A isa B)
isa	lt	$::a isa A lt $::b	($::a isa A) lt $::b	$::a isa (A lt $::b)
lt	isa	$::a lt $::b isa A	($::a lt $::b) isa A	$::a lt ($::b isa A)
<	==	$::a < $::b == $::c	($::a < $::b) == $::c	$::a < ($::b == $::c)
==	<	$::a == $::b < $::c	($::a == $::b) < $::c	$::a == ($::b < $::c)
<=>	isa	$::a <=> $::b isa A	($::a <=> $::b) isa A	$::a <=> ($::b isa A)
<=>	<=>	$::a <=> $::b <=> $::c	($::a <=> $::b) <=> $::c	$::a <=> ($::b <=> $::c)
==	&	$::a == $::b & $::c	($::a == $::b) & $::c	$::a == ($::b & $::c)
&	==	$::a & $::b == $::c	($::a & $::b) == $::c	$::a & ($::b == $::c)
&	|	$::a & $::b | $::c	($::a & $::b) | $::c	$::a & ($::b | $::c)
|	&	$::a | $::b & $::c	($::a | $::b) & $::c	$::a | ($::b & $::c)
|	&&	$::a | $::b && $::c	($::a | $::b) && $::c	$::a | ($::b && $::c)
&&	|	$::a && $::b | $::c	($::a && $::b) | $::c	$::a && ($::b | $::c)
&&	||	$::a && $::b || $::c	($::a && $::b) || $::c	$::a && ($::b || $::c)
||	&&	$::a || $::b && $::c	($::a || $::b) && $::c	$::a || ($::b && $::c)
||	..	$::a || $::b .. $::c	($::a || $::b) .. $::c	$::a || ($::b .. $::c)
..	||	$::a .. $::b || $::c	($::a .. $::b) || $::c	$::a .. ($::b || $::c)
=	..	$::a = $::b .. $::c	($::a = $::b) .. $::c	$::a = ($::b .. $::c)
=	,	$::a = $::b, $::c	($::a = $::b), $::c	$::a = ($::b, $::c)
prefix not	,	not $::a, $::b	(not $::a), $::b	not ($::a, $::b)
prefix not	and	not $::a and $::b	(not $::a) and $::b	not ($::a and $::b)
and	or	$::a and $::b or $::c	($::a and $::b) or $::c	$::a and ($::b or $::c)
or	and	$::a or $::b and $::c	($::a or $::b) and $::c	$::a or ($::b and $::c)
EOF
