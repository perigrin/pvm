# ABOUTME: Reads flow-cases.md: each program, its marks, and a probe in place of each mark that asks for a type.
# ABOUTME: Shared by flow.t, which holds the cases to perl, and by the demo's tests, which hold the demo to the cases.
package FlowCases;
use v5.44;
use utf8;
use warnings FATAL => 'all';
use Exporter 'import';
our @EXPORT = qw(flow_cases);

# Each case is { name, runs, line, code, asks, says }: "line" is where its program starts in the file,
# "asks" has a { line, mark, expr, type, is_list } for each `#: EXPR  TYPE`, `#~` and `#!`, and "says" a
# { line, how, text } for each `# certain: TEXT` and `# possible: TEXT`. $probe->( N, ASK ) gives the
# statement that takes the place of mark N, on the same line.
sub flow_cases ($probe) {
    my $file = __FILE__ =~ s{[^/]+\z}{flow-cases.md}r;
    open my $fh, '<:encoding(UTF-8)', $file or die "$file: $!";
    my ( @case, $in );
    while ( my $line = <$fh> ) {
        if    ($in)                          { $line =~ /\A```\s*\z/ ? $in = 0 : ( $case[-1]{code} .= $line ) }
        elsif ( $line =~ /\A## (.+?)\s*\z/ ) { push @case, { name => $1, runs => [''], code => '', asks => [], says => [] } }
        elsif ( $line =~ /\Aruns:\s*(.+)/ )  { $case[-1]{runs} = [ map { s/\A\s+|\s+\z//gr } split /\|/, $1 ] }
        elsif ( $line =~ /\A```perl flow/ )  { $in = 1; $case[-1]{line} = $. + 1 }
    }
    for my $case (@case) {
        my @line = split /\n/, $case->{code};
        for my $k ( 0 .. $#line ) {
            if ( my ( $pad, $mark, $expr, $type ) = $line[$k] =~ /\A(\s*)#([:~!])\s+(\S+)\s{2,}(\S.*?)\s*\z/ ) {
                my $ask = { line => $k + 1, mark => $mark, expr => $expr, type => $type, is_list => !!( $type =~ /\AList\[/ ) };
                push $case->{asks}->@*, $ask;
                $line[$k] = "$pad " . $probe->( $case->{asks}->$#*, $ask );
            }
            elsif ( $line[$k] =~ /#\s*(certain|possible):\s*(\S.*?)\s*\z/ ) {
                push $case->{says}->@*, { line => $k + 1, how => $1, text => $2 };
            }
        }
        $case->{code} = join( "\n", @line ) . "\n";
    }
    return @case;
}

1;
