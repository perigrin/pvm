# ABOUTME: Doctest harness for the papers: parses perl fences, claim tags and table excerpts out of markdown,
# ABOUTME: runs oracle fences under perl 5.44.0 and checks their annotated output, refusals and warnings.
package Doctest;
use v5.44;
use utf8;
use warnings FATAL => 'all';
use File::Temp ();

my $ID = qr/[a-z0-9]+(?:-[a-z0-9]+)*/;

# Splits a markdown document into perl fences, claim tags and table excerpts.
# Returns { fences, claims, tables, errors }; errors name the file and line.
sub parse ( $text, $file ) {
    my @lines = split /\n/, $text, -1;
    pop @lines if @lines && $lines[-1] eq '';
    my ( @fences, @claims, @tables, @errors, %seen );
    my $err = sub ( $n, $msg ) { push @errors, "$file line $n: $msg" };
    my $i = 0;
    while ( $i < @lines ) {
        my $n = $i + 1;
        my $line = $lines[$i];
        if ( $line =~ /^<!-- table: (\S+) -->\s*$/ ) {
            my $file_name = $1;
            if ( $i + 1 >= @lines || $lines[ $i + 1 ] !~ /^\s*```/ ) {
                $err->( $n, 'a table tag must be followed by a fence' );
                $i++;
                next;
            }
            my ( $body, $end ) = _fence_body( \@lines, $i + 1, length( $lines[ $i + 1 ] =~ s/```.*//r ) );
            if ( !defined $end ) { $err->( $n + 1, 'fence is never closed' ); last }
            push @tables, { file => $file_name, line => $n, body => $body };
            $i = $end + 1;
            next;
        }
        if ( $line =~ /^(\s*)```(\S*)\s*(.*?)\s*$/ ) {
            my ( $indent, $lang, $opts ) = ( length $1, $2, $3 );
            my ( $body, $end ) = _fence_body( \@lines, $i, $indent );
            if ( !defined $end ) { $err->( $n, 'fence is never closed' ); last }
            if ( $lang eq 'perl' ) {
                my ( $kind, @opt ) = split ' ', $opts;
                if ( !defined $kind || ( $kind ne 'oracle' && $kind ne 'illustrative' ) ) {
                    $err->( $n, 'a perl fence must say oracle or illustrative' );
                }
                else {
                    my %opt;
                    for my $o (@opt) {
                        if   ( $kind eq 'oracle' && ( $o eq 'nonfatal' || $o eq 'taint' ) ) { $opt{$o} = true }
                        else                                                               { $err->( $n, qq(unknown fence option "$o") ) }
                    }
                    if ( $kind eq 'oracle' ) {
                        my $k = 0;
                        for my $code_line ( split /\n/, $body ) {
                            $k++;
                            if ( $code_line =~ /^\s*use\s+v?5\.0*(\d+)/ && $1 != 44 ) {
                                $err->( $n + $k, 'an oracle fence runs under use v5.44; it may not ask for another bundle' );
                            }
                        }
                    }
                    push @fences, { kind => $kind, line => $n, code => $body, file => $file, %opt };
                }
            }
            $i = $end + 1;
            next;
        }
        while ( $line =~ /<!-- oracle: (.*?) -->/g ) {
            for my $id ( split /\s*,\s*/, $1 ) {
                if ( $id !~ /\A$ID\z/ ) { $err->( $n, qq(bad claim id "$id") ); next }
                if ( $seen{$id} ) { $err->( $n, qq(claim id "$id" already used at line $seen{$id}) ); next }
                $seen{$id} = $n;
                push @claims, { id => $id, line => $n };
            }
        }
        $i++;
    }
    return { fences => \@fences, claims => \@claims, tables => \@tables, errors => \@errors };
}

# The body of the fence opening at index $open, indented $indent columns, with that indent
# removed from each line; and the index of its closing line (undef if unclosed).
sub _fence_body ( $lines, $open, $indent ) {
    my $body = '';
    for my $j ( $open + 1 .. $#$lines ) {
        return ( $body, $j ) if $lines->[$j] =~ /^\s*```\s*$/;
        $body .= ( $lines->[$j] =~ s/^ {0,$indent}//r ) . "\n";
    }
    return ( $body, undef );
}

sub _q ($s) {
    $s =~ s/\\/\\\\/g;
    $s =~ s/\n/\\n/g;
    $s =~ s/"/\\"/g;
    return qq("$s");
}

# Strips perl's " at FILE line N." location suffix from a message.
sub _bare ($msg) { $msg =~ s/ at \S+ line \d+.*\z//sr =~ s/\n\z//r }

# Runs one oracle fence in its own perl and returns its failures (empty when the paper is right).
sub run_fence ($f) {
    my $where = "$f->{file} line $f->{line}";
    my ( @prints, @warns, $refused, @fail );
    my $k = 0;
    for my $code_line ( split /\n/, $f->{code} ) {
        $k++;
        push @prints, $1 // ''                if $code_line =~ /#\s*prints:(?: (.*?))?\s*$/;
        push @warns, { line => $k, text => $1 } if $code_line =~ /#\s*warns: (.*?)\s*$/;
        if ( $code_line =~ /#\s*refused(?:: (.*?))?\s*$/ ) {
            return "$where: more than one line is marked refused" if $refused;
            $refused = { line => $k, text => $1 };
        }
    }
    return "$where: warns: needs the nonfatal option" if @warns && !$f->{nonfatal};

    my $tmp = File::Temp->new( SUFFIX => '.pl' );
    binmode $tmp, ':encoding(UTF-8)';
    my $warnings = $f->{nonfatal} ? 'use warnings;' : q{use warnings FATAL => 'all';};
    print {$tmp} <<~"PRELUDE", qq{#line 1 "fence"\n}, $f->{code};
        use v5.44; $warnings
        use utf8;
        binmode STDOUT, ':encoding(UTF-8)';
        # Every death is recorded; END reports the last one, if it ended the program.
        our \$DOCTEST_DIED;
        END { print STDERR "\\0DIED \$DOCTEST_DIED\\n" if \$? && defined \$DOCTEST_DIED }
        BEGIN {
            my \$at = sub { for ( my \$i = 0; my \@c = caller(\$i); \$i++ ) { return \$c[2] if \$c[1] eq 'fence' } return 0 };
            \$SIG{__DIE__}  = sub { \$DOCTEST_DIED = join "\\t", \$at->(), \$_[0] =~ s/\\n/\\\\n/gr };
            \$SIG{__WARN__} = sub { print STDERR "\\0WARN ", \$at->(), "\\t", \$_[0] =~ s/\\n/\\\\n/gr, "\\n" };
        }
        PRELUDE
    close $tmp;
    my ( $out, $err ) = ( File::Temp->new, File::Temp->new );
    my @cmd = ( $^X, ( $f->{taint} ? '-T' : () ), $tmp->filename );
    system( join( ' ', map { quotemeta } @cmd ) . ' >' . quotemeta( $out->filename ) . ' 2>' . quotemeta( $err->filename ) );
    my $stdout = do { local $/; open my $fh, '<:encoding(UTF-8)', $out->filename or die $!; <$fh> };
    my @stderr = do { open my $fh, '<:encoding(UTF-8)', $err->filename or die $!; <$fh> };

    my ( $died, @warned );
    for (@stderr) {
        if ( my ( $kind, $line, $msg ) = /^\0(DIED|WARN) (\d+)\t(.*)$/ ) {
            my $rec = { line => $line, text => _bare( $msg =~ s/\\n/\n/gr ) };
            if   ( $kind eq 'DIED' ) { $died //= $rec }
            else                  { push @warned, $rec }
        }
    }

    my $want = join '', map {"$_\n"} @prints;
    push @fail, "$where: printed " . _q($stdout) . ', the paper says ' . _q($want) if $stdout ne $want;

    if ($refused) {
        if ( !$died ) {
            push @fail, "$where: the paper says line $refused->{line} is refused, but it ran to the end";
        }
        elsif ( $died->{line} != $refused->{line} ) {
            push @fail, "$where: died at line $died->{line}, the paper says line $refused->{line}: $died->{text}";
        }
        elsif ( defined $refused->{text} && $died->{text} ne $refused->{text} ) {
            push @fail, "$where: died with " . _q( $died->{text} ) . ', the paper says ' . _q( $refused->{text} );
        }
    }
    elsif ($died) {
        push @fail, "$where: died at line $died->{line}: $died->{text}";
    }
    elsif ( $? != 0 ) {
        push @fail, "$where: exited with status " . ( $? >> 8 ) . ': ' . join '', grep { !/^\0/ } @stderr;
    }

    my %expected;
    push $expected{"$_->{line}\t$_->{text}"}->@*, $_ for @warns;
    for my $w (@warned) {
        my $key = "$w->{line}\t$w->{text}";
        if   ( $expected{$key} && $expected{$key}->@* ) { shift $expected{$key}->@* }
        else                                            { push @fail, "$where: warned at line $w->{line}: $w->{text}" }
    }
    for my $w ( map { $_->@* } @expected{ sort keys %expected } ) {
        push @fail, "$where: the paper says line $w->{line} warns " . _q( $w->{text} ) . ', but it did not';
    }
    return @fail;
}

# Checks that a table excerpt's non-blank lines appear, in order, among the lines of $dir/$file.
sub check_table ( $t, $dir, $doc ) {
    my $path = "$dir/$t->{file}";
    return "$doc line $t->{line}: no such table $t->{file}" unless -f $path;
    my @have = map { s/\s+\z//r } do { open my $fh, '<:encoding(UTF-8)', $path or die "$path: $!"; <$fh> };
    my $j = 0;
    for my $want ( map { s/\s+\z//r } grep {/\S/} split /\n/, $t->{body} ) {
        $j++ while $j < @have && $have[$j] ne $want;
        return "$doc line $t->{line}: table line " . _q($want) . " is not in $t->{file} (in order)" if $j >= @have;
        $j++;
    }
    return;
}

# Collects the [[id]] markers on passing and failing TAP lines, subtests included.
sub claims_from_tap ($tap) {
    my %c = ( passed => {}, failed => {} );
    for ( split /\n/, $tap ) {
        next unless /^\s*(not )?ok\b/;
        my $bucket = $1 ? 'failed' : 'passed';
        $c{$bucket}{$1} = true while /\[\[($ID)\]\]/g;
    }
    return \%c;
}

1;
