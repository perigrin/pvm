for p in /opt/perl-5.42.0/bin/perl /tmp/claude-0/s/688227450205/scratchpad/w/p544/bin/perl; do echo "== $p"; while IFS= read -r l; do printf '%s  =>  ' "$l"; $p -e "use strict; use warnings; no warnings 'void'; our @a=(1); our %a=(k=>1); our \$a=2; sub a { 7 } $l; print 'fine '" 2>&1 | head -2 | tr '\n' ' '; echo; done <<'X'
my $x = "a"->()
my $x = 'main::a'->()
my $x = &{"a"}()
my $x = &{"a"}
my $x = &{"main::a"}(1)
my @x = @{"a"}
my $x = "a"->[0]
my $x = "a"->{k}
my $x = ${"a"}
my $x = \&{"a"}
my $x = defined &{"a"}
my $n = "a"; my $x = $n->()
my $n = "a"; my $x = &$n()
use constant N => "a"; my $x = N->()
use constant N => "a"; my $x = &{+N}()
my $x = &{"a"."b"}()
my $x = ("a")->()
my $x = 1->()
my $x = "a b"->()
my $x = scalar((undef) x 7, 3)
my $x = scalar((undef) x 7)
sub f { ((undef) x 7, 5) } my $x = f()
sub f { ((undef) x 7, 5) } my @x = f()
sub nil {} my $x = scalar((nil) x 3, 1)
sub f { (undef) x 7 } my $x = f()
my ($u); my $x = (1, $u) x 2
my ($u); my $x; ($u) x 2; 1
X
done
