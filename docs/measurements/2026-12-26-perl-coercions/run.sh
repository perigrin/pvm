#!/bin/sh
# ABOUTME: Runs every program in rows.txt with perl, strict on and off, and compares the result, warnings and death.
# ABOUTME: Prints a line per failure and exits 1 on any. `run.sh record` writes what perl did to rows.txt and README.md.
#
# PERL names the perl to run (default /opt/perl-5.42.0/bin/perl).
PERL=${PERL:-/opt/perl-5.42.0/bin/perl}
dir=$(cd "$(dirname "$0")" && pwd) || exit 1
work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT
unset PERL5LIB PERL5OPT PERL_UNICODE
ulimit -v 2000000
cd "$work" && LC_ALL=C TZ=UTC0 PERL_HASH_SEED=0 "$PERL" - "$dir" "${1:-check}" <<'PERL'
use strict; use warnings;
my ($dir, $mode) = @ARGV;
die "usage: run.sh [record]\n" unless $mode eq 'check' || $mode eq 'record';

sub slurp { open my $f, '<', $_[0] or die "$_[0]: $!\n"; local $/; scalar <$f> // '' }
sub spew  { open my $f, '>', $_[0] or die "$_[0]: $!\n"; print $f $_[1]; close $f or die "$_[0]: $!\n" }

# Addresses differ from run to run, and the place of a message says nothing about the coercion.
sub plain {
    my $s = shift;
    $s =~ s/0x[0-9a-f]{6,}/0xADDR/g;
    $s =~ s/ at (?:prog|\(eval \d+\)|\S+\.pm) line \d+(?:, <[^>]*>(?: line| chunk) \d+)?//g;
    $s =~ s/^(?:Execution of prog aborted|prog had compilation errors).*\n//mg;
    $s =~ s/\.?\n+\z//;
    $s =~ s/ +\z//;
    $s =~ s/([^\x20-\x7e\n])/sprintf '\x%02x', ord $1/ge;
    $s =~ s/\n/\\n/g;
    return $s;
}

# What perl did with one program: its output, then [warns: ...] for each warning and [dies: ...] if it died.
sub result {
    my ($strict, $code) = @_;
    -d $_ ? rmdir : unlink for glob '*';
    spew('prog', qq(BEGIN { \$SIG{__WARN__} = sub { print STDERR "\\0W\@_\\0E" } }\n)
        . "$strict strict; use warnings; use feature 'say';\n$code\n");
    system "timeout 5 '$^X' prog >out 2>err </dev/null";
    my $status = $? >> 8;
    my ($out, $err) = (plain(slurp('out')), slurp('err'));
    $out = '(prints nothing)' if $out eq '';
    while ($err =~ s/\0W(.*?)\0E//s) { $out .= ' [warns: ' . plain($1) . ']' }
    $out .= ' [dies: ' . plain($err) . ']' if $err ne '';
    $out .= " [exit $status]" if $status && $err eq '';
    return $out;
}

sub cell { my $s = shift; $s =~ s/\|/\\|/g; $s =~ s/\n/ /g; $s }
sub code { my $s = cell(shift); $s =~ /`/ ? "`` $s ``" : "`$s`" }

my ($text, $table, $rows, $bad) = ('', '', 0, 0);
for my $block (split /\n{2,}/, slurp("$dir/rows.txt")) {
    if ($block !~ /^@ /) {
        $text .= "$block\n\n";
        $table .= "\n### $1\n\n| Row | From | To | Kind | Asked for by | Program | Result | Loses | pvm |\n|" . '---|' x 9 . "\n"
            if $block =~ /^== (.+)/;
        next;
    }
    my ($head, @lines) = split /\n/, $block;
    my ($id, $from, $to, $kind, $loses) = split / \| /, substr $head, 2;
    my %f;
    for (@lines) { /^(by|run|pvm|got|loose) (.*)/ or die "$id: cannot read '$_'\n"; push @{$f{$1}}, $2 }
    defined $loses && $f{by} && $f{run} && $f{pvm} or die "$id: a field is missing\n";
    $rows++;
    my $run = join "\n", @{$f{run}};
    my ($got, $loose) = (result('use', $run), result('no', $run));
    if ($mode eq 'check') {
        my $want = $f{got} ? $f{got}[0] : '(not recorded)';
        my $wantloose = $f{loose} ? $f{loose}[0] : $want;
        for (['strict', $got, $want], ['no strict', $loose, $wantloose]) {
            next if $_->[1] eq $_->[2];
            print "FAIL $id ($_->[0]): perl gave $_->[1], recorded $_->[2]\n";
            $bad++;
        }
        ($got, $loose) = ($want, $wantloose);
    }
    $text .= join "\n", $head, "by $f{by}[0]", (map "run $_", @{$f{run}}), "pvm $f{pvm}[0]", "got $got",
        ($loose ne $got ? "loose $loose" : ()), "\n";
    $table .= "| $id | " . join(' | ', map(cell($_), $from, $to, $kind, $f{by}[0]), code($run),
        code($got) . ($loose ne $got ? '<br>no strict: ' . code($loose) : ''), cell($loses), cell($f{pvm}[0])) . " |\n";
}
die "rows.txt has no rows\n" unless $rows;

my $readme = slurp("$dir/README.md");
my $begin = "<!-- table: written by run.sh record -->\n";
my $end = "<!-- end of table -->\n";
my ($before, $old, $after) = $readme =~ /\A(.*?\Q$begin\E)(.*)(\Q$end\E.*)\z/s or die "README.md has no table markers\n";
if ($mode eq 'record') {
    $text =~ s/\n+\z/\n/;
    spew("$dir/rows.txt", $text);
    spew("$dir/README.md", "$before$table\n$after");
    print "recorded $rows rows\n";
    exit;
}
if ($old ne "$table\n") { print "FAIL the table in README.md is not the one rows.txt gives\n"; $bad++ }
print "$rows rows, ", $bad ? "$bad failures" : 'all as recorded', " (perl $^V)\n";
exit($bad ? 1 : 0);
PERL
