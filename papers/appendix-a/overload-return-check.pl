#!/usr/bin/perl
# ABOUTME: Measures what perl does when an overload handler returns a value of the wrong type.
# ABOUTME: Perl applies the ordinary coercion to the result; addresses print as 0xADDR.
use v5.44;
use Scalar::Util qw(looks_like_number);
use warnings FATAL => "all";

package Liar {
    use overload
        '""' => sub { return [ 1, 2, 3 ] },   # stringify returns an ARRAYREF
        '0+' => sub { return {} },            # numify returns a HASHREF
        fallback => 1;
    sub new { bless {}, shift }
}

my $l = Liar->new;

# Addresses vary per run; print them as placeholders so the output is stable.
sub stable ($s) { $s =~ s/0x[0-9a-f]+/0xADDR/gr }

say "=== what does perl DO with a handler that returns a ref? ===";
my $s = "$l";
printf "  \"\$l\"        -> ref=%-6s value='%s'\n", ( ref($s) || 'none' ), stable($s);
printf "  is it a Str? %s\n", ( ref($s) ? 'NO' : 'YES -- perl stringified the ref' );

my $n = 0 + $l;
printf "  0 + \$l      -> ref=%-6s value=%s\n", ( ref($n) || 'none' ), ( $n =~ /\A[0-9]+\z/ ? '<addr>' : $n );
printf "  is it a Num? %s\n",
    ( !ref($n) && looks_like_number($n) ? 'YES -- the ref numified to its address' : 'no' );

say "";
say "=== so the coercion result IS of the target type ===";
say "  perl applies the ORDINARY coercion to whatever the handler returned.";
say "  The handler chooses the VALUE; perl still enforces the TYPE.";

say "";
say "=== which means the judgment shape is sound; only the VALUE is unconstrained ===";
printf "  ARRAY(0x...) is a legitimate Str: %s\n", ( $s =~ /^ARRAY\(0x[0-9a-f]+\)$/ ? 'yes' : 'no' );
printf "  the address is a legitimate Num : %s\n", ( looks_like_number($n) ? 'yes' : 'no' );

say "";
say "=== the real hazard, then ===";
say "  o (coerce Str) u  holds with u a Str -- the RELATION is well-formed.";
say "  What is unconstrained is WHICH Str, so no CONTRACT about the result";
say "  can be stated. That is a semantic-fulfilment problem, not a";
say "  well-formedness problem for the judgment.";
