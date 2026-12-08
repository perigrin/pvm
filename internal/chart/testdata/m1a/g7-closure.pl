#!/usr/bin/env perl
# Run from pvm: perl internal/chart/testdata/m1a/g7-closure.pl <chalk checkout> (perl 5.42.0, default @INC).
# Import-closure size of every lib/ module in a chalk checkout: follow
# `use`/`require`/`use parent|base` names through lib/ then perl's @INC.
use v5.40;
use File::Find;

my $root = shift // '.';
my @roots = ("$root/lib", grep { !ref && -d } @INC);

my %path;
sub resolve ($mod) {
    return $path{$mod} if exists $path{$mod};
    (my $rel = $mod) =~ s{::}{/}g;
    for my $r (@roots) { return $path{$mod} = "$r/$rel.pm" if -f "$r/$rel.pm" }
    return $path{$mod} = undef;
}

my %deps;
sub deps ($file) {
    return @{ $deps{$file} } if $deps{$file};
    open my $fh, '<', $file or die "$file: $!";
    my @d;
    while (<$fh>) {
        last if /^__(?:END|DATA)__/;
        next unless /^\s*(use|require|no)\s+([A-Za-z_][\w:]*)(.*)/;
        my ($kw, $m, $rest) = ($1, $2, $3);
        next if $kw eq 'no';
        push @d, $m;
        push @d, $rest =~ /([A-Za-z_]\w*(?:::\w+)+|[A-Z]\w+)/g if $m eq 'parent' || $m eq 'base';
    }
    $deps{$file} = [grep { defined } map { resolve($_) } @d];
    return @{ $deps{$file} };
}

my @mods;
find(sub { push @mods, $File::Find::name if /\.pm\z/ }, "$root/lib");
my @rows;
for my $m (sort @mods) {
    my %seen = ($m => 1);
    my @q = ($m);
    while (my $f = shift @q) { for (deps($f)) { push @q, $_ unless $seen{$_}++ } }
    my $bytes = 0;
    $bytes += -s $_ for keys %seen;
    (my $name = $m) =~ s{^\Q$root\E/lib/}{};
    push @rows, [$name, scalar keys %seen, $bytes];
}
@rows = sort { $a->[2] <=> $b->[2] || $a->[0] cmp $b->[0] } @rows;
my $mid = $rows[ $#rows / 2 ];    # lower median for an even count
printf "modules %d\nmedian %s files %d bytes %d\n", scalar @rows, @$mid;
