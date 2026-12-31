# ABOUTME: A module whose import gives a sub, `meta`, to each package that its list names, also in an array of it.
# ABOUTME: TestModuleThatFillsNamed and programs.md use it.
package FillsNamed;
use v5.40;

sub import {
    shift;
    no strict 'refs';
    *{"${_}::meta"} = sub { [] } for grep { /^(?:::)?[A-Z][\w:]*$/ } map { ref ? @$_ : $_ } @_;
}

1;
