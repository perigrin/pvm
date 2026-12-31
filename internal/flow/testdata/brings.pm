# ABOUTME: A module with a small first letter that is no pragma: its import gives its caller a sub, `meta`.
# ABOUTME: `brings->parent` gives a class, whose name comes in parts, the parent that its SUPER:: calls ask for, and `fill` a sub.
package brings;
use v5.40;

sub import { my $to = caller; no strict 'refs'; *{"${to}::meta"} = sub { [] } }
sub fill   { no strict 'refs'; *{"$_[1]::meta"} = sub { [] } }
sub parent { my ( $me, @class ) = @_; no strict 'refs'; push @{ join '::', @class, 'ISA' }, 'brings::Base' }

package brings::Base { sub connect { {} } }

1;
