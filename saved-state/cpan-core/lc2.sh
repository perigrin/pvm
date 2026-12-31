S=/tmp/claude-0/s/688227450205/scratchpad/fcore; M=$S/tmp/noexit
while IFS= read -r b; do for c in m M; do p="${b//@/$c}"; echo "$(printf "%s\n#? \$x\n" "$p" | MORE=$M bash $S/ask.sh | sed 's/ [01]*$//' | tr '\n' ' ') perl: $(printf "%s\nprint ref \$x;" "$p" | /opt/perl-5.42.0/bin/perl -I$M - 2>&1 | head -1)  <= $p"; done; done <<'F'
{ package Foo; use if 1, '@etao'; } my $x = Foo->meta;
{ package Foo; use if $^O, '@etao'; } my $x = Foo->meta;
{ package Foo; require @etao; import @etao; } my $x = Foo->meta;
{ package Foo; require @etao; @etao->import; } my $x = Foo->meta;
{ package Foo; BEGIN { require @etao; import @etao } } my $x = Foo->meta;
{ package Foo; eval "use @etao; 1"; } my $x = Foo->meta;
{ package Foo; BEGIN { eval { require @etao; import @etao; 1 } } } my $x = Foo->meta;
require @etau; sub foo { 1 } import @etau; my $x = foo();
{ package Foo; use @etao (); } package main; { package Foo; import @etao 1; } my $x = Foo->meta;
{ package Foo; no @etao; } my $x = eval { Foo->meta; 1 };
F
