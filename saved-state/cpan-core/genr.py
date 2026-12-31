P="use strict; use List::Util 'first'; my $x = 0; first { "
for b in ["my $d; if (defined $d) { $x = $d + 1 } $d = 1; 0","my $d; if ($d) { $x = $d + 1 } $d = 1; 0","my $d; $x = $d + 1 if defined $d; $d = 1; 0","my $d; if (!defined $d) { $d = 1; return 0 } $x = $d + 1; 0",
"my $d; unless (defined $d) { $d = 1; return 0 } $x = $d + 1; 0","my $d; $x = ref $d ? $$d : 0; $d = \\1; 0","my $d; $x = defined $d ? $d + 1 : 0; $d = 1; 0","my $d; if ($_ > 1) { $x = $d + 1 } $d = 5; 0",
"my $d; do { $d = 1; return 0 } if $_ < 2; $x = $d + 1; 0","my $d; $x = $d + 1; $d = 5; 0","my $d; $_ || die; $x = $d + 1; $d = 5; 0","my $d; my $q = $_ ? 1 : 2; $x = $d + 1; $d = 1; 0","my $d; eval { $x = @$d }; $d = []; 0",
"my @d; $x = $d[0] + 1; @d = (1); 0","my %d; $x = $d{a} + 1; %d = (a => 1); 0","my @d; $d[$_] = 5; $x = $d[1] + 1; 0","my @d; $x = $d[0] + 1 if @d; @d = (1); 0","my @d; push @d, 1; $x = $d[0] + 1; 0","my @d; $x = $d[0] + 1 if $_ > 1; @d = (1); 0",
"my %d; $d{$_} = 1; $x = $d{1} + 1; 0","my $d; for my $i (1, 2) { if ($i > 1) { $x = $d + 1 } $d = 1 } 0","my $d; { $x = $d + 1; } $d = 5; 0","my $d; if ($_) { $x = $d + 1 } else { $x = $d + 2 } $d = 5; 0"]:
    print(P+b+" } 1..3;\n---")
print("use strict; use warnings; use Test::More; subtest a => sub { my $d; ok 1 or diag 2; $d->foo; 1 };\n---\nuse strict; use Test::More; subtest a => sub { plan skip_all => 'x' if $ENV{X}; my $d; is $d->foo, 1; };")
