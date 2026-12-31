# ABOUTME: A module that gives subs to packages that aren't its own: `filled` and `globbed` to Foo, `everywhere` to UNIVERSAL,
# ABOUTME: so to each class.
package fillsothers;

sub Foo::filled           { 1 }
sub UNIVERSAL::everywhere { 1 }
*Foo::globbed = sub { 1 };

1;
