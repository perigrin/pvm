# ABOUTME: Code the analysis has to do without: the programs of programs.md load it.
# ABOUTME: The first argument of a run chooses what its value() gives.
package Unseen;
use v5.44;

my %VALUE = (
    int   => sub { 7 },
    undef => sub { undef },
    array => sub { [ 1, 2 ] },
    glob  => sub { *STDOUT },
    object => sub { bless [7], 'Unseen::Number' },
);

package Unseen::Number { use overload '""' => sub { $_[0][0] }, fallback => 1, '+' => sub { bless [ $_[0][0] + 1 ] }, '==' => sub { $_[0][0] == $_[1] }, '.' => sub { bless [] } }

sub value         { ( $VALUE{ $main::ARGV[0] // 'int' } // $VALUE{int} )->() }
sub poke          { $_[0] = value() if @_; return }
sub same          { return $_[0] }
sub poke_referent { $_[0]->$* = value(); return }

1;
