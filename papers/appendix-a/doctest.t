#!/usr/bin/perl
# ABOUTME: Holds the formal paper to its own text: runs every oracle fence, checks every table excerpt,
# ABOUTME: and requires every <!-- oracle: id --> claim to be proved by a passing [[id]] test, and the reverse.
use v5.44;
use utf8;
use warnings FATAL => 'all';
use FindBin;
use lib $FindBin::Bin;
use Test::More;
use Doctest;

binmode Test::More->builder->$_, ':encoding(UTF-8)' for qw(output failure_output todo_output);

BAIL_OUT("the papers are measured under perl 5.44.0, not $^V") unless $^V eq v5.44.0;

my $root   = "$FindBin::Bin/..";
my @papers = ('2-perl-types-formal.md');
my @tests  = ('paper-oracle.t');

my ( %claim_at, @parsed );
for my $paper (@papers) {
    my $text = do { local $/; open my $fh, '<:encoding(UTF-8)', "$root/$paper" or die "$paper: $!"; <$fh> };
    my $p = Doctest::parse( $text, $paper );
    push @parsed, [ $paper, $p ];
    is_deeply $p->{errors}, [], "$paper parses";
    for my $c ( $p->{claims}->@* ) {
        if ( my $other = $claim_at{ $c->{id} } ) {
            fail "claim id \"$c->{id}\" is used in $other and $paper line $c->{line}";
        }
        $claim_at{ $c->{id} } = "$paper line $c->{line}";
    }
}

for (@parsed) {
    my ( $paper, $p ) = @$_;
    my @oracle = grep { $_->{kind} eq 'oracle' } $p->{fences}->@*;
    note sprintf '%s: %d oracle fences, %d illustrative, %d tables, %d claims', $paper, scalar @oracle,
        $p->{fences}->@* - @oracle, scalar $p->{tables}->@*, scalar $p->{claims}->@*;
    subtest "$paper: oracle fences say what perl does" => sub {
        plan skip_all => 'no oracle fences' unless @oracle;
        for my $f (@oracle) {
            my @fail = eval { Doctest::run_fence($f) };
            @fail = ("the harness died: $@") if $@;
            is_deeply \@fail, [], "$paper line $f->{line}";
        }
    };
    subtest "$paper: table excerpts are in their tables" => sub {
        plan skip_all => 'no table excerpts' unless $p->{tables}->@*;
        is_deeply [ Doctest::check_table( $_, $FindBin::Bin, $paper ) ], [], "$paper line $_->{line}: $_->{file}"
            for $p->{tables}->@*;
    };
}

subtest 'every claim is proved, and every proof names a claim' => sub {
    my ( %passed, %failed );
    for my $t (@tests) {
        my $tap = `\Q$^X\E \Q$FindBin::Bin/$t\E 2>&1`;
        is $?, 0, "$t passes";
        my $c = Doctest::claims_from_tap($tap);
        $passed{$_} = $t for keys $c->{passed}->%*;
        $failed{$_} = $t for keys $c->{failed}->%*;
    }
    for my $id ( sort keys %claim_at ) {
        ok $passed{$id} && !$failed{$id}, "$claim_at{$id}: [[$id]] is proved"
            . ( $failed{$id} ? " (a test of it fails in $failed{$id})" : $passed{$id} ? '' : ' (no test names it)' );
    }
    for my $id ( sort grep { !$claim_at{$_} } keys %passed, keys %failed ) {
        fail "[[$id]] in " . ( $passed{$id} // $failed{$id} ) . ' names no claim in the paper';
    }
};

done_testing;
