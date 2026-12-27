package M;
use Exporter 'import';
our @EXPORT_OK = qw(foo one nil first true false);
sub foo {}
sub one ($) {}
sub nil () { 1 }
sub first (&@) {}
sub true {1}
sub false () { 0 }
1;
