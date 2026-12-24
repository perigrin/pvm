# ABOUTME: Records how perl reads the word bar after each builtin of CORE.tpm: a call of the sub bar, a filehandle,
# ABOUTME: or neither, the source refused. TestHandleGridKeepsPerlsReading holds AnalyzeNode to handle_oracle.txt.

use v5.36;

# Usage: handle_oracle.pl CORE.tpm > handle_oracle.txt
#
# Each output line is a row of letters and the builtins that have it, a group of eleven letters for each of @decls and a
# letter for each of @forms: c a call, h a handle, x refused, - a source perl reads some other way.
# handle_oracle_test.go has the same two lists.
my @decls = (
    '%s',
    'sub bar { return undef } %s',
    'sub bar($$) { return undef } %s',
    'sub bar :prototype($) { return undef } %s',
    'use Exports; %s',
    'package P; sub bar { return undef } package main; %s',
    '%s sub bar { return undef }',
);
my @forms = ( '%s bar 1;', '%s bar -1;', '%s bar(1);', '%s bar (1);', '%s(bar 1);', '%s(bar(1));',
    '%s bar(1), 2;', '%s(bar(1), 2);', '%s bar (undef);', '%s(bar (undef));', '%s bar(undef);' );

open my $tpm, '<', $ARGV[0] or die "$ARGV[0]: $!";
my %seen;
my @names = grep { !$seen{$_}++ } map { /^(?:multi )?sub ([a-z]\w*)\b/ ? $1 : () } <$tpm>;

my $lib = "/tmp/handle_oracle.$$";
mkdir $lib or die "$lib: $!";
open my $pm, '>', "$lib/Exports.pm" or die $!;
print $pm "package Exports; use Exporter 'import'; our \@EXPORT = 'bar'; sub bar { return undef } 1;\n";
close $pm;

my %rows;
for my $name (@names) {
    my @groups;
    for my $decl (@decls) {
        push @groups, join '', map { reading( sprintf $decl, sprintf $_, $name ) } @forms;
    }
    push $rows{"@groups"}->@*, $name;
}
unlink "$lib/Exports.pm";
rmdir $lib;
say "$_ | $rows{$_}->@*" for sort keys %rows;

# reading is how perl reads the bar of src.
sub reading ($src) {
    open my $out, '-|', $^X, "-I$lib", '-e', <<'RUN', $^X, "-I$lib", $src or die $!;
open STDERR, '>', '/dev/null'; my ($perl, $inc, $src) = @ARGV;
exec $perl, $inc, '-Mfeature=say,state,fc,evalbytes', '-MO=Deparse,-p', '-e', $src;
RUN
    my $text = do { local $/; <$out> } // '';
    return 'x' unless close $out;
    $text =~ s/^sub bar\b.*?^\}//msg;
    $text =~ s/^use .*$//mg;
    return 'c' if $text =~ /\bbar\(/;
    return 'h' if $text =~ /\bbar \(?(?:-?1|undef)|\*bar\b/;
    return '-';
}
