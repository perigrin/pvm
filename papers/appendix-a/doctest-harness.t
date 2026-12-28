#!/usr/bin/perl
# ABOUTME: Tests the doctest harness (Doctest.pm) against small fixture documents.
# ABOUTME: Each rule the harness enforces on the papers has a passing and a failing case here.
use v5.44;
use utf8;
use warnings FATAL => 'all';
use FindBin;
use lib $FindBin::Bin;
use Test::More;
use Doctest;

binmode Test::More->builder->$_, ':encoding(UTF-8)' for qw(output failure_output todo_output);

sub doc (@lines) { join "\n", @lines, '' }
sub fence (@lines) { doc( '```perl oracle', @lines, '```' ) }

# Runs the one fence in $md and returns its failures.
sub run_one ($md) {
    my $p = Doctest::parse( $md, 'fixture.md' );
    die "parse errors: @{ $p->{errors} }" if $p->{errors}->@*;
    die 'expected one fence' unless $p->{fences}->@* == 1;
    return [ Doctest::run_fence( $p->{fences}[0] ) ];
}

subtest 'parse: fences' => sub {
    my $p = Doctest::parse(
        doc( 'text', '```perl oracle', 'say 1; # prints: 1', '```', '```perl illustrative', 'process($x);', '```',
            '```', 'math, not perl', '```', '```sh', 'ls', '```' ),
        'f.md'
    );
    is_deeply $p->{errors}, [], 'no errors';
    is scalar $p->{fences}->@*, 2, 'only perl fences are collected';
    is $p->{fences}[0]{kind}, 'oracle', 'first is oracle';
    is $p->{fences}[0]{line}, 2, 'its line is the opening fence';
    is $p->{fences}[0]{code}, "say 1; # prints: 1\n", 'its code';
    is $p->{fences}[1]{kind}, 'illustrative', 'second is illustrative';

    my $bad = Doctest::parse( doc( '```perl', 'say 1;', '```' ), 'f.md' );
    is_deeply $bad->{errors}, ['f.md line 1: a perl fence must say oracle or illustrative'],
        'an unmarked perl fence is an error';
    my $odd = Doctest::parse( doc( '```perl oracle shiny', 'say 1;', '```' ), 'f.md' );
    is_deeply $odd->{errors}, ['f.md line 1: unknown fence option "shiny"'], 'an unknown option is an error';
    my $open = Doctest::parse( doc( '```perl oracle', 'say 1;' ), 'f.md' );
    is_deeply $open->{errors}, ['f.md line 1: fence is never closed'], 'an unclosed fence is an error';
    my $ver = Doctest::parse( fence( 'use v5.36;', 'say 1; # prints: 1' ), 'f.md' );
    is_deeply $ver->{errors}, ['f.md line 2: an oracle fence runs under use v5.44; it may not ask for another bundle'],
        'an oracle fence may not ask for another version bundle';
};

subtest 'parse: claims and tables' => sub {
    my $p = Doctest::parse(
        doc( 'A claim. <!-- oracle: undef-is-false -->', '<!-- oracle: two-ids, and-more -->',
            '<!-- table: t.txt -->', '```', 'row 1', '```' ),
        'f.md'
    );
    is_deeply $p->{errors}, [], 'no errors';
    is_deeply [ map { "$_->{id}:$_->{line}" } $p->{claims}->@* ], [ 'undef-is-false:1', 'two-ids:2', 'and-more:2' ],
        'claim ids with their lines, several per tag';
    is_deeply $p->{tables}, [ { file => 't.txt', line => 3, body => "row 1\n" } ], 'a table excerpt';
    my $bad = Doctest::parse( doc( '<!-- table: t.txt -->', 'not a fence' ), 'f.md' );
    is_deeply $bad->{errors}, ['f.md line 1: a table tag must be followed by a fence'], 'a table tag needs a fence';
    my $id = Doctest::parse( doc('<!-- oracle: Bad_Id -->'), 'f.md' );
    is_deeply $id->{errors}, ['f.md line 1: bad claim id "Bad_Id"'], 'ids are lower-case words joined by hyphens';
    my $dup = Doctest::parse( doc( '<!-- oracle: a -->', '<!-- oracle: a -->' ), 'f.md' );
    is_deeply $dup->{errors}, ['f.md line 2: claim id "a" already used at line 1'], 'ids are unique';
};

subtest 'run: prints' => sub {
    is_deeply run_one( fence( 'say 1 + 1; # prints: 2', 'say "a";   # prints: a' ) ), [], 'matching output passes';
    is_deeply run_one( fence( 'say $_ for 1, 2;', '# prints: 1', '# prints: 2' ) ), [], 'standalone prints lines';
    is_deeply run_one( fence( 'say "";  # prints:' ) ), [], 'an empty line';
    my $f = run_one( fence('say 3; # prints: 4') );
    like $f->[0], qr/fixture\.md line 1: printed "3\\n", the paper says "4\\n"/, 'a mismatch fails, naming both';
    my $g = run_one( fence('print 3;') );
    like $g->[0], qr/printed "3", the paper says ""/, 'unannounced output fails';
};

subtest 'run: refused' => sub {
    is_deeply run_one( fence( 'say "a"; # prints: a', 'my $n = 0 + "hello"; # refused' ) ), [],
        'death on the marked line passes';
    my $f = run_one( fence( 'my $n = 0 + "hello";', 'say 1;  # refused' ) );
    like $f->[0], qr/died at line 1, the paper says line 2/, 'death on another line fails';
    my $g = run_one( fence('my $n = 0 + "42"; # refused') );
    like $g->[0], qr/the paper says line 1 is refused, but it ran to the end/, 'no death fails';
    my $h = run_one( fence('my $n = 0 + "hello";') );
    like $h->[0], qr/died at line 1: Argument "hello" isn't numeric/, 'an unmarked death fails, with the message';
    is_deeply run_one( fence('die "custom\n"; # refused: custom') ), [], 'refused: TEXT matches the message';
    my $i = run_one( fence('die "custom\n"; # refused: other') );
    like $i->[0], qr/died with "custom", the paper says "other"/, 'and fails when it differs';
};

subtest 'run: nonfatal and warns' => sub {
    my $md = doc( '```perl oracle nonfatal', 'my $n = 0 + "hello"; # warns: Argument "hello" isn\'t numeric in addition (+)',
        'say $n; # prints: 0', '```' );
    is_deeply run_one($md), [], 'a warning on the marked line passes';
    my $f = run_one( doc( '```perl oracle nonfatal', 'my $n = 0 + "hello";', '```' ) );
    like $f->[0], qr/warned at line 1: Argument "hello" isn't numeric/, 'an unannounced warning fails';
    my $g = run_one( doc( '```perl oracle nonfatal', 'my $n = 0 + "42"; # warns: nothing', '```' ) );
    like $g->[0], qr/the paper says line 1 warns "nothing", but it did not/, 'a missing warning fails';
    my $h = run_one( fence('my $n = 1; # warns: x') );
    like $h->[0], qr/warns: needs the nonfatal option/, 'warns: in a fatal fence is an error';
};

subtest 'run: non-ASCII source' => sub {
    is_deeply run_one( fence( '# 42 → "42"', 'say length "→"; # prints: 1', 'say "é";  # prints: é' ) ), [],
        'a fence is UTF-8 source, and its output is compared as characters';
};

subtest 'parse: indented fences' => sub {
    my $p = Doctest::parse( doc( '1. A step:', '   ```perl oracle', '   say 1; # prints: 1', '   ```' ), 'f.md' );
    is_deeply $p->{errors}, [], 'no errors';
    is $p->{fences}[0]{code}, "say 1; # prints: 1\n", 'a fence inside a list item, its indent removed';
    is_deeply run_one( doc( '- item', '    ```perl oracle', '    say 2; # prints: 2', '    ```' ) ), [],
        'and it runs';
    my $bad = Doctest::parse( doc( '   ```perl', '   say 1;', '   ```' ), 'f.md' );
    is_deeply $bad->{errors}, ['f.md line 1: a perl fence must say oracle or illustrative'],
        'an unmarked indented perl fence is an error';
};

subtest 'run: taint' => sub {
    is_deeply run_one( doc( '```perl oracle taint', 'say ${^TAINT}; # prints: 1', '```' ) ), [], 'taint runs under -T';
};

subtest 'tables' => sub {
    my $dir = "$FindBin::Bin";
    is_deeply [ Doctest::check_table( { file => 'lvalue-table.txt', line => 7, body => '' }, $dir, 'f.md' ) ], [],
        'an empty excerpt is trivially a subsequence';
    my @file = do { open my $fh, '<:encoding(UTF-8)', "$dir/lvalue-table.txt" or die $!; <$fh> };
    my $excerpt = join '', grep { /\S/ } @file[ 1, 3 ];
    is_deeply [ Doctest::check_table( { file => 'lvalue-table.txt', line => 7, body => $excerpt }, $dir, 'f.md' ) ], [],
        'lines of the file, in order, pass';
    my $rev = join '', grep { /\S/ } @file[ 3, 1 ];
    like( ( Doctest::check_table( { file => 'lvalue-table.txt', line => 7, body => $rev }, $dir, 'f.md' ) )[0],
        qr/f\.md line 7: table line ".*" is not in lvalue-table\.txt \(in order\)/, 'out of order fails' );
    like( ( Doctest::check_table( { file => 'nope.txt', line => 7, body => 'x' }, $dir, 'f.md' ) )[0],
        qr/f\.md line 7: no such table nope\.txt/, 'a missing file fails' );
};

subtest 'claims from TAP' => sub {
    my $tap = doc( '# Subtest: s', '    ok 1 - [[a]] first', '    not ok 2 - [[b]] [[c]] second', '    ok 3 - [[c]] again',
        'ok 1 - s [[d]]', 'ok 2 - $arr[0] is not an id', 'not ok 3 - no id here' );
    my $c = Doctest::claims_from_tap($tap);
    is_deeply [ sort keys $c->{passed}->%* ], [qw(a c d)], 'ids on passing lines';
    is_deeply [ sort keys $c->{failed}->%* ], [qw(b c)], 'ids on failing lines';
};

done_testing;
