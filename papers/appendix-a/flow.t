#!/usr/bin/perl
# ABOUTME: Runs every program of flow-cases.md under perl and holds its expected types to the values
# ABOUTME: perl has there: each value must be in the type, and each member of the type must be needed.
use v5.44;
use utf8;
use warnings FATAL => 'all';
use FindBin;
use lib $FindBin::Bin;
use File::Temp qw(tempfile);
use Test::More;
use FlowCases;
use Membership;

BAIL_OUT("the cases are measured under perl 5.44.0, not $^V") unless $^V eq v5.44.0;

# The program runs in its own perl. A probe reports, for each type it was asked
# about, whether the values it saw are in it.
sub run_case ( $code, $want, $args ) {
    my ( $fh, $file ) = tempfile( SUFFIX => '.pl', UNLINK => 1 );
    binmode $fh, ':encoding(UTF-8)';
    print $fh $code;
    close $fh;
    local $ENV{FLOW_WANT} = join "\n", map { $_->{type} } @$want;
    my @cmd = ( $^X, "-I$FindBin::Bin", "-I$FindBin::Bin/flow-lib", "$FindBin::Bin/flow.t", '--run', $file, @$args );
    open my $out, '-|', @cmd or die "cannot run perl: $!";
    my @event = map { chomp; [ split /\t/, $_, 3 ] } grep { s/\A\x01// } <$out>;
    close $out;
    return @event;
}

if ( @ARGV && $ARGV[0] eq '--run' ) {
    ( undef, my $file, @ARGV ) = @ARGV;
    my @want = split /\n/, $ENV{FLOW_WANT};
    open my $report, '>&', \*STDOUT or die $!;
    $report->autoflush;
    my $tell = sub (@field) { print {$report} "\x01", join( "\t", @field ), "\n" };
    no warnings 'once';
    *main::PROBE = sub {
        my ( $n, @v ) = @_;
        my @part = cut( '|', $want[$n] );
        my @in   = $want[$n] eq 'None' ? () : grep { holds( $part[$_], @v ) } 0 .. $#part;
        $tell->( 'saw', $n, join ',', @in );
    };
    my $said = sub ( $kind, $msg ) {
        $msg =~ s/\n.*//s;
        my ($at) = $msg =~ / line (\d+)\.?/;
        $tell->( $kind, $at // 0, $msg );
    };
    local $SIG{__WARN__} = sub { $said->( 'warn', $_[0] ) };
    {
        package main;
        no strict;
        no warnings;
        defined( do $file ) or !$@ or $said->( 'die', "$@" );
    }
    exit 0;
}

# A probe is asked in the context that its type is of.
for my $case ( flow_cases( sub ( $n, $ask ) { "main::PROBE($n, " . ( $ask->{is_list} ? $ask->{expr} : "scalar($ask->{expr})" ) . ');' } ) ) {
    subtest $case->{name} => sub {
        my ( $code, $want, $say ) = @$case{qw(code asks says)};
        ok @$want + @$say, 'the program expects something' or return;
        my ( %seen, %count, %out, %told );
        for my $run ( 0 .. $#{ $case->{runs} } ) {
            for my $e ( run_case( $code, $want, [ split ' ', $case->{runs}[$run] ] ) ) {
                my ( $kind, $at, $rest ) = @$e;
                if ( $kind eq 'saw' ) {
                    $count{$at}++;
                    $out{$at}++ unless length $rest;
                    $seen{$at}{$_} = 1 for split /,/, $rest;
                    next;
                }
                my ($known) = grep { $_->{line} == $at && index( $rest, $_->{text} ) >= 0 } @$say;
                $known ? $told{$at}{$run} = 1 : fail "run \"$case->{runs}[$run]\" says: $rest";
            }
        }
        for my $n ( 0 .. $#$want ) {
            my $w    = $want->[$n];
            my $what = sprintf 'line %d: %s is %s', $case->{line} + $w->{line} - 1, $w->{expr}, $w->{type};
            if ( $w->{type} eq 'None' ) { ok !$count{$n}, "$what: perl never gets there"; next }
            if ( $w->{mark} eq '!' ) {
                ok $count{$n} && !$seen{$n}, sprintf 'line %d: %s never fits %s, and perl does not say so',
                    $case->{line} + $w->{line} - 1, $w->{expr}, $w->{type};
                next;
            }
            ok $count{$n} && !$out{$n}, "$what: every value perl has is in it";
            my @part = cut( '|', $w->{type} );
            my $spare = join( ' | ', @part[ grep { !$seen{$n}{$_} } 0 .. $#part ] );
            $w->{mark} eq '~'
                ? isnt( $spare, '', "$what: wider than perl shows, as marked" )
                : is( $spare, '', "$what: perl shows each member is needed" );
        }
        for my $s (@$say) {
            my $n    = keys %{ $told{ $s->{line} } // {} };
            my $runs = $case->{runs}->@*;
            my $what = sprintf 'line %d: %s "%s"', $case->{line} + $s->{line} - 1, $s->{how}, $s->{text};
            $s->{how} eq 'certain' ? is( $n, $runs, "$what: in every run" ) : ok( $n && $n < $runs, "$what: in some runs" );
        }
    };
}

done_testing;
