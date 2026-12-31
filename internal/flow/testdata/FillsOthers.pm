# ABOUTME: A module that gives subs to packages that aren't its own: `filled`, `old`, `older` and `globbed` to Foo, `everywhere` to
# ABOUTME: UNIVERSAL, so to each class.
package FillsOthers;

sub Foo::filled           { 1 }
sub Foo'old               { 1 }
sub UNIVERSAL::everywhere { 1 }
*Foo::globbed = sub { 1 };
*Foo'older    = sub { 1 };

1;
