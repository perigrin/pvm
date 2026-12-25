# ABOUTME: Records how many arguments perl compiles a call of each builtin of CORE.tpm with, from none to six.
# ABOUTME: TestBuiltinArityIsPerls holds AnalyzeNode's call_arity to builtin_arity.txt.

use v5.36;

# Usage: builtin_arity.pl CORE.tpm > builtin_arity.txt
#
# Each output line is a builtin, its first argument, and a letter for each count of arguments, the rest being $x: y
# where perl compiles the call, < where it says "Not enough arguments", > where it says "Too many arguments", and x where
# it refuses the call for another reason. The first argument is an array where the builtin takes one, and else $x.
open my $tpm, '<', $ARGV[0] or die "$ARGV[0]: $!";
my ( %first, @names );
while (<$tpm>) {
    my ( $name, $rest ) = /^(?:multi )?sub ([A-Za-z_]\w*)\b(.*)/ or next;
    push @names, $name unless exists $first{$name};
    $first{$name} //= '$x';
    $first{$name} = '@a' if $rest =~ /^[^(]*\(Array \\/;
    $first{$name} = '%h' if $rest =~ /^[^(]*\(Hash \\/ && $first{$name} eq '$x';
}
for my $name (@names) {
    my $row = join '', map { letter( "$name(" . join( ', ', ( $first{$name}, ('$x') x 5 )[ 0 .. $_ - 1 ] ) . ')' ) } 0 .. 6;
    say "$name\t$first{$name}\t$row";
}

sub letter ($call) {
    local $SIG{__WARN__} = sub { };
    no strict;
    eval "no strict; use feature ':all'; sub { my (\$x, \@a, %h); $call }" and return 'y';
    return $@ =~ /^Not enough arguments for / ? '<' : $@ =~ /^Too many arguments for / ? '>' : 'x';
}
