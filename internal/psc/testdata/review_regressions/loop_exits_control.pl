# Control: a variable one last leaves undefined, and another defined, may be either after the loop.
use strict;
use warnings;

my $len;
while (1) {
    $len = sysread(NOFH, my $buf, 1);
    last unless defined $len;
    last if $len == 0;
    print "read $len\n";
}
print $len + 1, "\n";
