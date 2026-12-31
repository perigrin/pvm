// ABOUTME: Tests of what a method call finds: the class an object has, what is over it, and what a test of them proves.
// ABOUTME: With PVM_FLOW_PERL set, each program runs on perl too.

package flow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

func TestMethods(t *testing.T) {
	const animals = "package Animal { sub new { my $class = shift; return bless {}, $class } sub eat { return 1 } }\n" +
		"package Dog { our @ISA = 'Animal'; sub bark { return [] } }\npackage Cat { our @ISA = 'Animal'; sub purr { return {} } sub eat { return ['fish'] } }\n"
	const above = "package Top { sub new { return bless [], shift } sub m { return 1 } }\npackage Left { use parent -norequire, 'Top' }\n" +
		"package Right { use parent -norequire, 'Top'; sub m { return [] } }\n"
	// perl takes `is $x, 1` for a call of a sub that code it has run declared, and else for one of a method of $x.
	const unseen = "BEGIN { eval 'sub is { return $ARGV[0] } sub like { return [] }' }\n"
	holds(t, map[string]string{
		"a sub of unread code, with a my":         unseen + "my $x = 'a';\nis $x, 1, 'a name';\nmy $y = [];\n#: $y  ArrayRef",
		"a sub of unread code, with an our":       unseen + "our $x = 1;\nis $main::x, 1;\nmy $y = {};\n#: $y  HashRef",
		"a sub of unread code, with $@":           unseen + "eval { die \"no\\n\" };\nlike $@, qr/^no/, 'dies';\nmy $y = 1;\n#: $y  Int",
		"what a sub of unread code gives":         unseen + "my $x = 'a';\nmy $y = like $x, qr/^no/;\n#: $y  Scalar",
		"an inherited constructor":                animals + "package main;\nmy ($d, $c) = (Dog->new, Cat->new);\nmy ($x, $y) = ($d->eat, $c->eat);\n#: $x  Int\n#: $y  ArrayRef\nmy $z = eval { $d->purr };\n#: $z  Undef",
		"one of two classes":                      animals + "package main;\nmy $p = @ARGV ? Dog->new : Cat->new;\nmy $x = $p->eat;\n#: $x  Int | ArrayRef\nif ($p->can('bark')) {\nmy $y = $p->eat;\n#: $y  Int\n} else {\nmy $y = $p->eat;\n#: $y  ArrayRef\n}",
		"a class in a variable":                   animals + "package main;\nmy $class = 'Dog';\nmy $x = $class->new->bark;\n#: $x  ArrayRef\n$class = 'Cat';\n$x = $class->new->purr;\n#: $x  HashRef",
		"isa of what is above":                    animals + "package main;\nmy $p = @ARGV ? Dog->new : bless [], 'main';\nsub main::eat { return {} }\nif ($p isa Animal) {\nmy $x = $p->eat;\n#: $x  Int\n} else {\nmy $x = $p->eat;\n#: $x  Int | HashRef\n}\nif (ref $p ne 'Dog') {\nmy $x = $p->eat;\n#: $x  HashRef\n}",
		"isa is a method":                         animals + "package main;\nmy $p = @ARGV ? Dog->new : bless [], 'main';\nsub main::eat { return {} }\nif (!$p->isa('Animal')) {\nmy $x = $p->eat;\n#: $x  Int | HashRef\n}\nfor my $n ('Dog', 'Cat') {\nmy $x = $n->isa('Dog') ? $n->new->eat : {};\n#: $x  Int | HashRef\n}",
		"an object is a hash":                     "my $o = bless {}, 'Dog';\nmy $x = 1;\nif ($o isa HASH) { $x = [] }\n#: $x  Int | ArrayRef\nmy $y = 1;\nif ($o->isa('HASH')) { $y = [] }\n#: $y  Int | ArrayRef",
		"blessed again":                           "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\nmy $o = bless {}, 'A';\nmy $x = $o->m;\n#: $x  Int | ArrayRef\nbless $o, 'B';\nmy $y = $o->m;\n#~ $y  Int | ArrayRef",
		"ref or class":                            "package A { sub new { my $class = shift; return bless {}, ref($class) || $class } sub m { return 1 } }\npackage B { our @ISA = 'A'; sub m { return [] } }\nmy $x = B->new->new->m;\n#: $x  ArrayRef",
		"SUPER in a constructor":                  "package A { sub new { my ($class) = @_; my $self = bless {}, $class; return $self } }\npackage B { our @ISA = 'A'; sub new { my ($class) = @_; my $self = $class->SUPER::new; $self->{n} = 1; return $self } sub m { return [] } }\nmy $x = B->new->m;\n#: $x  ArrayRef",
		"the order of C3":                         above + "package Both { use mro 'c3'; use parent -norequire, 'Left', 'Right'; sub n { my $self = shift; return $self->SUPER::m } }\npackage Deep { use parent -norequire, 'Left', 'Right' }\nmy ($x, $y, $z) = (Both->new->m, Deep->new->m, Both->new->n);\n#: $x  ArrayRef\n#: $y  Int\n#: $z  ArrayRef",
		"next::method":                            above + "package Both { use mro 'c3'; use parent -norequire, 'Left', 'Right'; sub m { my $self = shift; return $self->next::method } sub o { my $self = shift; return $self->maybe::next::method } sub p { return $_[0]->next::can } }\nmy ($x, $y, $z) = (Both->new->m, scalar(Both->new->o), Both->new->p);\n#: $x  ArrayRef\n#: $y  Undef\n#: $z  Undef",
		"a method of a class by its name":         above + "package Kid { use parent -norequire, 'Right'; sub m { return 'x' } }\nmy $k = Kid->new;\nmy ($x, $y) = ($k->Top::m, $k->Right::m);\n#: $x  Int\n#: $y  ArrayRef",
		"AUTOLOAD stands in":                      "package A { our $AUTOLOAD; sub new { return bless {}, shift } sub AUTOLOAD { return [] } sub DESTROY { } sub m { return 1 } }\nmy ($x, $y) = (A->new->m, A->new->n);\n#: $x  Int\n#: $y  ArrayRef",
		"what is above is written as it runs":     "package A { sub new { return bless {}, shift } sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nmy $c = C->new;\nmy $x = $c->m;\n#~ $x  Int | ArrayRef\n@C::ISA = ('B');\nmy $y = $c->m;\n#: $y  Int | ArrayRef\nmy $n = 0;\neval { C->new; $n = {} };\n#~ $n  Int | HashRef",
		"above in two steps":                      "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\n@C::ISA = ('A') if @ARGV;\npush @C::ISA, 'B';\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"pushed to what is above":                 "package A { sub new { return bless {}, shift } }\npackage B { sub m { return [] } }\npackage C { our @ISA; push @ISA, 'A', 'B' }\nmy $x = C->new->m;\n#: $x  ArrayRef",
		"above by a reference":                    "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nmy $r = \\@C::ISA;\n$r->[0] = 'B';\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"a name that is worked out":               "package A { sub m { return 1 } sub n { return [] } }\nmy $x = 0;\nfor my $n ('m', 'n') { $x = A->$n }\n#: $x  Scalar",
		"code called as a method":                 "package A { sub m { return $_[0] } }\nmy $code = sub { return [$_[0]] };\nmy $x = A->$code;\n#: $x  ArrayRef\nmy $y = undef->$code;\n#: $y  ArrayRef\nmy $can = A->can('m');\nmy $z = 5->$can;\n#: $z  Int",
		"can finds none":                          "package A { sub m { return 1 } }\nmy ($x, $y) = (A->can('m'), A->can('n'));\n#: $x  CodeRef\n#: $y  Undef",
		"constants are methods":                   "package A { use constant { ONE => 1, REF => [] }; use constant LIST => (1, 'x', {}); use constant NONE => () }\nmy ($x, $y) = (A->ONE, A->REF);\n#: $x  Int\n#: $y  ArrayRef\nmy $n = A->LIST;\n#~ $n  Undef | Int\nmy @l = A->LIST;\n#: $l[2]  HashRef\nmy $e = A->NONE;\n#~ $e  Undef | Int",
		"a method proves its object":              "package A { sub m { return 1 } }\npackage B { sub n { return 1 } }\nmy $o = @ARGV > 5 ? undef : @ARGV ? bless([], 'A') : bless({}, 'B');\neval { $o->n; };\nmy $p = @ARGV > 5 ? undef : @ARGV ? bless([], 'A') : bless({}, 'B');\n$p->n;\n#: $p  Blessed[Ref[Hash]]",
		"a method writes its object":              "package A { sub m { $_[0] = 5; return } }\nmy $o = bless [], 'A';\n$o->m;\n#: $o  Int | Blessed[Ref[Array]]",
		"a sub of UNIVERSAL":                      "sub UNIVERSAL::m { return [] }\npackage A { sub n { return 1 } }\nmy $x = A->m;\n#: $x  ArrayRef",
		"a sub of UNIVERSAL for all":              "sub UNIVERSAL::m { return [$_[0]] }\nmy ($x, $y) = (1e20->m, 5->m);\n#: $x  ArrayRef\n#: $y  ArrayRef\nmy $n = 1e20;\n$x = $n->m;\n#: $x  ArrayRef\n#: $n  Int\nmy $can = 5->can('m');\n#: $can  Undef | CodeRef\nmy $z = 1;\n$z = eval { (!!1)->m };\n#: $z  Undef | ArrayRef",
		"perl's methods on a number":              "my ($s, $i) = (!!1, 9**9**9);\nmy ($x, $y, $z) = ($s->can('m'), $i->isa('X'), $i->can('can'));\n#: $x  Undef\n#: $y  Undef | True | False\n#: $z  Undef | CodeRef\n#: $i  Inf",
		"above by a name that is worked out":      "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nno strict 'refs';\npush @{'D::ISA'}, 'B';\nunshift @{'C::ISA'}, 'B';\nmy ($x, $y) = (C->m, eval { D->m });\n#: $x  Scalar\n#: $y  Scalar",
		"above in the order of C3, or not":        above + "package Top { our @ISA; push @ISA, 'Other' if @ARGV }\npackage Wide { use mro 'c3'; use parent -norequire, 'Left', 'Right' }\nmy $x = Wide->new->m;\n#: $x  Int | ArrayRef",
		"no sub, unless a glob gives it one":      "package A { our $AUTOLOAD; sub m; sub AUTOLOAD { return [] } sub DESTROY { } BEGIN { no strict 'refs'; *{$ARGV[9]} = sub { return 1.5 } if $ARGV[9] } }\nmy $x = A->m;\n#: $x  Num | ArrayRef | Blessed[Ref[Array]]",
		"a lexical sub is no method":              "use feature 'signatures';\npackage A { my sub m { return 1 } sub n { return m() } }\nmy $x = eval { A->m };\n#: $x  Undef\nmy $y = A->n;\n#: $y  Int",
		"a method of a handle":                    "open my $fh, '<', $0;\nmy $x = $fh->fileno;\n#: $x  Undef | Int\nmy $l = $fh->getline;\n#: $l  Undef | Str\nmy $y = [];\n$fh->close;\n#: $y  ArrayRef\nmy $b;\nopen $fh, '<', $0;\n$fh->read($b, 3);\n#: $b  Undef | Str",
		"methods made in a loop":                  "package A { for my $n ('x', 'y') { no strict 'refs'; *{\"A::$n\"} = sub { return [] } } }\nmy $x = A->x;\n#: $x  ArrayRef",
		"a class that is not there":               "my $x = eval { Nowhere->new };\n#: $x  Scalar\nmy $y = Nowhere->can('x');\n#: $y  Scalar\nmy $z = Nowhere->import;\n#: $z  Scalar",
		"above by another array":                  "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n\\@C::ISA = ['B'];\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"blessed where it may be again":           "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\nmy @o;\nfor my $c ('A', 'B') {\nmy $r = $o[0] // [];\nbless $r, $c;\npush @o, $r;\n}\nmy $x = $o[0]->m;\n#: $x  Int | ArrayRef",
		"above by another array, localised":       "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\nmy $x = 1;\n{ \\local @C::ISA = ['B']; $x = C->m }\n#: $x  Scalar",
		"above by the array of a glob":            "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n*C::ISA = ['B'];\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"above with another name for one of them": "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n\\$C::ISA[0] = \\'B';\nmy $x = C->m;\n#: $x  Int | ArrayRef",
	})
}

func TestOverloads(t *testing.T) {
	holds(t, map[string]string{
		"a list in a string is one text":            "package A { use overload '0+' => sub { 1 }, fallback => 1 }\nmy @p = (1, 2);\nmy $x = \"@p\";\n#: $x  Str\nmy @q = (1e20, undef);\nmy $y = \"@q\";\n#: $y  Str\nmy $z = \"@q[0, 1]\";\n#: $z  Str",
		"a DESTROY that writes by another name":     "use feature 'refaliasing'; no warnings;\nmy $p;\npackage H { sub DESTROY { $p = {} } }\n$p = bless [], 'H';\n\\my $w = \\$p;\n$w = \\1;\n#: $w  Undef | ScalarRef | HashRef | Blessed[Ref[Array]]",
		"the operands, and which way round":         "package A { use overload '-' => sub { [@_] } }\nmy $o = bless {}, 'A';\nmy ($x, $y) = ($o - 1.5, 'b' - $o);\n#: $x  ArrayRef\nmy ($s, $t, $u) = @$x;\nmy ($e, $f, $g) = @$y;\n#~ $s  Undef | Str | False | Blessed[Ref[Hash]]\n#~ $u  Undef | Str | False | Blessed[Ref[Hash]]",
		"a result that is not a number":             "package A { use overload '+' => sub { [] }, '*' => 'times'; sub times { return {} } }\nmy $o = bless [], 'A';\nmy ($x, $y, $z) = ($o + 1, 2 * $o, 3 + 4);\n#: $x  ArrayRef\n#: $y  HashRef\n#: $z  Int",
		"an overload that is inherited":             "package A { use overload '+' => 'plus'; sub new { return bless [], shift } sub plus { return 1 } }\npackage B { use parent -norequire, 'A'; sub plus { return [] } }\nmy ($x, $y) = (A->new + 1, B->new + 1);\n#: $x  Int\n#: $y  ArrayRef",
		"comparisons by one sub":                    "package A { use overload '<=>' => sub { return $_[2] ? 1 : -1 }, 'cmp' => sub { return [] } }\nmy $o = bless [], 'A';\nmy ($x, $y, $z, $c) = ($o < 1, $o == 2, $o lt 'a', $o cmp 'a');\n#: $x  True | False\n#: $y  True | False\n#: $z  True | False\n#: $c  ArrayRef",
		"a conversion stands in":                    "package A { use overload '\"\"' => sub { return 'a' }, fallback => 1 }\nmy $o = bless [], 'A';\nmy ($x, $y, $z, $n) = (\"<$o>\", $o . 'b', $o eq 'a', $o + 1);\n#: $x  Str\n#: $y  Str\n#: $z  True | False\n#: $n  Num | Inf | NaN",
		"a conversion writes the object":            "package A { use overload '\"\"' => sub { $_[0] = 5; return 'a' } }\nmy $o = bless [], 'A';\nmy $x = \"$o\";\n#: $x  Str\n#: $o  Int | Blessed[Ref[Array]]",
		"a truth":                                   "package A { use overload bool => sub { return 0 } }\nmy $o = bless [], 'A';\nmy ($x, $y, $z) = ($o ? 1 : [], $o || 'b', $o && 'b');\n#: $x  Int | ArrayRef\n#: $y  Str | Blessed[Ref[Array]]\n#: $z  Str | Blessed[Ref[Array]]",
		"a truth writes what is tested":             "package A { use overload bool => sub { $_[0] = 7; return 1 } }\nsub f { my $x = shift || 'a'; return $x }\nmy $x = f(bless [], 'A');\n#: $x  Str | Blessed[Ref[Array]]\nmy $o = bless [], 'A';\nif ($o) {\n#: $o  Int | Blessed[Ref[Array]]\n}",
		"what a sub of an overload writes":          "package A { use overload '+' => sub { $main::n = []; $_[1] = {}; return 1 } }\nour $n = 1;\nmy ($o, $p) = (bless([], 'A'), 2);\nmy $x = $o + $p;\n#: $n  Int | ArrayRef\n#: $p  Int | HashRef",
		"nomethod stands for the rest":              "package A { use overload nomethod => sub { return $_[3] } }\nmy $o = bless [], 'A';\nmy ($x, $y) = ($o * 2, $o == 2);\n#: $x  Str\n#: $y  Str",
		"steps of a number":                         "package A { use overload '+' => sub { return [] } }\nmy $o = bless {}, 'A';\n$o++;\n#: $o  ArrayRef\nmy $p = bless {}, 'A';\n$p += 1;\n#: $p  ArrayRef",
		"the old of an object":                      "package A { use overload '+' => sub { return [] } }\nmy $o = bless {}, 'A';\nmy $x = $o++;\n#~ $x  Blessed[Ref[Hash]]\n#: $o  ArrayRef",
		"steps in place":                            "package A { use overload '++' => sub { my ($s) = @_; $s->{n} = [] }, '=' => sub { return bless { n => 2 }, 'A' } }\nmy $o = bless { n => 1 }, 'A';\nmy $c = $o;\n$o++;\nmy ($x, $y) = ($o->{n}, $o);\n#~ $x  Undef | Int | ArrayRef\n#: $y  Blessed[Ref[Hash]]",
		"a copy of a scalar":                        "package A { use overload '++' => sub { my ($s) = @_; $$s = 'b' } }\nmy $v = 1;\nmy $o = bless \\$v, 'A';\nmy $c = $o;\n$o++;\nmy ($x, $y) = ($$o, $$c);\n#: $x  Str\n#: $y  Str",
		"an operator that assigns":                  "package A { use overload '-=' => sub { return [] }, '-' => sub { return {} } }\nmy ($o, $p) = (bless([], 'A'), bless([], 'A'));\n$o -= 1;\n#: $o  ArrayRef\n$p = $p - 1;\n#: $p  HashRef",
		"two objects in a string":                   "package A { use overload '.' => sub { return [@_] }, '\"\"' => sub { 's' } }\nmy ($o, $p) = (bless([], 'A'), bless({}, 'A'));\nmy $x = \"$o$p\";\nmy $y = $x->[1];\n#~ $y  Undef | True | False | Blessed[Ref[Array]] | Blessed[Ref[Hash]]\n$x = \"$o\";\n#: $x  Str\nmy @l = ($o, $p);\n$x = \"@l\";\n#: $x  Str",
		"looked into":                               "package A { my @l = (1); my %h = (k => []); use overload '@{}' => sub { return \\@l }, '%{}' => sub { return \\%h } }\nmy $v = 1;\nmy $o = bless \\$v, 'A';\nmy ($x, $y) = ($o->[0], $o->{k});\n#: $x  Undef | Int\n#: $y  Undef | ArrayRef",
		"called before it has the class":            "package F;\nuse overload '&{}' => sub { \\&F::one }, fallback => 1;\nmy $x = 1.5;\nsub one { $x = $_[0]; return 1 }\npackage main;\nmy $o = sub { 2 };\nsub go { return $o->(\"a\") }\nsub later { bless $o, \"F\" }\ngo(); later(); go();\n#: $x  Str",
		"called":                                    "package A { use overload '&{}' => sub { my $s = shift; return sub { return [$s, @_] } } }\nmy $o = bless {}, 'A';\nmy $x = $o->(5);\n#: $x  ArrayRef\nmy $y = &$o(5);\n#: $y  ArrayRef",
		"one overload after another":                "package A { use overload '@{}' => sub { return bless {}, 'B' } }\npackage B { use overload '@{}' => sub { return [{}] } }\nmy $o = bless {}, 'A';\nmy $x = $o->[0];\n#: $x  Undef | HashRef",
		"a file":                                    "package A { use overload '<>' => sub { return wantarray ? ([], []) : 1 }, '-X' => sub { return {} } }\nmy $o = bless [], 'A';\nmy $x = <$o>;\n#: $x  Int\nmy ($y) = <$o>;\n#: $y  ArrayRef\nmy $z = -e $o;\n#: $z  HashRef",
		"functions":                                 "package A { use overload abs => sub { return [] }, sqrt => sub { return {} }, neg => sub { return 'n' } }\nmy $o = bless [], 'A';\nmy ($x, $y, $z) = (abs $o, sqrt $o, -$o);\n#: $x  ArrayRef\n#: $y  HashRef\n#: $z  Str",
		"the key of a hash":                         "package A { use overload '\"\"' => sub { $main::n = []; return 'k' } }\nour $n = 1;\nmy %h = (k => {});\nmy $x = $h{ bless [], 'A' };\n#: $x  Undef | HashRef\n#: $n  Int | ArrayRef",
		"a value that may be no object":             "package A { use overload '+' => sub { return [] } }\nmy $o = @ARGV ? 1 : bless [], 'A';\nmy $x = $o + 1;\n#: $x  Int | Inf | ArrayRef",
		"none in the class":                         "package A { use overload '+' => sub { return [] } }\npackage B { sub new { return bless [], 'B' } }\nmy $x = B->new + 1;\n#: $x  Int | Inf",
		"a list that is worked out":                 "package A { my %o = ('+' => sub { return [] }); use overload; overload->import(%o) }\nmy $x = eval { bless([], 'A') + 1 };\n#~ $x  Scalar",
		"a minus by the sub of a subtraction":       "package A { use overload '-' => sub { $_[1] } }\nmy $x = -(bless [], 'A');\n#: $x  Undef | Int",
		"a number in place of the object":           "package A { use overload '0+' => sub { 5 }, fallback => 1 }\nmy $x = (bless [], 'A') + 1;\n#: $x  Int | Inf",
		"a copy of what is counted up":              "package A { use overload '++' => sub { ${ $_[0] } = []; $_[0] } }\nmy $v = 1;\nmy $o = bless \\$v, 'A';\nmy $c = $o;\n$c++;\nmy $x = $$c;\n#: $v  Int | ArrayRef\n#: $x  Int | ArrayRef",
		"a test that writes what it looks at":       "package A { use overload bool => sub { $_[0] = {}; 1 } }\nsub make { return bless [], 'A' }\nmy $x = make() || 5;\n#: $x  Int | HashRef | Blessed[Ref[Array]]\nmy $y = make();\nif ($y) {\n#: $y  HashRef | Blessed[Ref[Array]]\n}",
		"nomethod, and a string for a dot":          "package A { use overload nomethod => sub { [] }, '\"\"' => sub { 's' } }\nmy $x = (bless [], 'A') . 'a';\n#: $x  Str | ArrayRef",
		"what the sub of an operator writes":        "my $z = 1;\npackage A { use overload '+' => sub { $z = []; 1 } }\nsub f { return $_[0] + 1 }\nf(bless [], 'A');\n#: $z  Int | ArrayRef",
		"what a key of a hash runs":                 "my $z = 1;\npackage A { use overload '\"\"' => sub { $z = {}; 'k' } }\nmy %h = (bless([], 'A') => 1);\n#: $z  Int | HashRef",
		"a copy that is written to":                 "package A { use overload '++' => sub { $_[0] } }\nmy $v = 1;\nmy $o = bless \\$v, 'A';\nmy $c = $o;\n$c++;\n$v = {};\nmy $x = $$c;\n#: $x  Int | HashRef",
		"what a key runs, in a hash without a name": "my $z = 1;\npackage A { use overload '\"\"' => sub { $z = {}; 'k' } }\nmy $o = bless [], 'A';\n$z = 1;\nmy $h = { $o => 1 };\n#: $z  Int | HashRef",
		"what the ends of a range run":              "my $z = 1;\npackage A { use overload '0+' => sub { $z = {}; 1 }, fallback => 1 }\nmy $o = bless [], 'A';\n$z = 1;\nmy @l = ($o .. 2);\n#: $z  Int | HashRef",
		"what a key runs":                           "my $z = 1;\npackage A { use overload '\"\"' => sub { $z = {}; 'k' } }\nmy $o = bless [], 'A';\n$z = 1;\nmy %h = ($o, 1);\n#: $z  Int | HashRef",
		"a test that fails and writes":              "package A { use overload bool => sub { $_[0] = []; 0 } }\nmy $y = bless {}, 'A';\nmy $z = 1;\nif ($y) { $z = 2 } else {\n#: $y  ArrayRef | Blessed[Ref[Hash]]\n}",
		"what fails and is written":                 "package A { use overload bool => sub { $_[0] = []; 0 } }\nsub make { return bless {}, 'A' }\nmy $y = make();\nmy %h = (k => make());\nmy ($p, $q, $r) = ($y && 5, make() && 5, $h{k} && 5);\n#: $p  Int | ArrayRef | Blessed[Ref[Hash]]\n#: $q  Int | ArrayRef | Blessed[Ref[Hash]]\n#: $r  Undef | Int | ArrayRef | Blessed[Ref[Hash]]",
		"a test that writes by the name":            "my $o;\npackage A { use overload bool => sub { $o = {}; 1 } }\n$o = bless [], 'A';\nif ($o) {\n#: $o  HashRef | Blessed[Ref[Array]]\n}\n$o = bless [], 'A';\nmy $x = $o ? $o : 1;\n#: $x  Int | HashRef | Blessed[Ref[Array]]",
	})
}

// TestOverloadsByAWorkedOutName: a sub that is written to a glob by a name that is worked out may be any overload that perl
// has, and none by the name of another builtin.
func TestOverloadsByAWorkedOutName(t *testing.T) {
	const number = "Undef | Num | Inf | NaN | ArrayRef"
	tests := map[string]string{}
	for _, c := range []struct{ key, gives, code, is string }{
		{"abs", "[7]", "abs $o", number + " | Blessed[Ref[Array]]"},
		{"int", "[7]", "int $o", "Undef | Int | Inf | NaN | ArrayRef"},
		{"sqrt", "[7]", "sqrt $o", number},
		{"sin", "[7]", "sin $o", number},
		{"cos", "[7]", "cos $o", number},
		{"exp", "[7]", "exp $o", number},
		{"log", "[7]", "log $o", number},
		{"atan2", "[7]", "atan2 $o, 1", number},
		{"<>", "[7]", "scalar <$o>", "Scalar"},
		{"-X", "[7]", "-e $o", "Undef | Str | False | DualVar | Glob | ArrayRef"},
		{"qr", "qr/(b)/", "'ab' =~ $o; $1", "Undef | Str"}, // what it writes to $z shows that it ran, and so for bool
		{"bool", "0", "$o ? 1 : 2", "Undef | Int"},
		{"ref", "[7]", "ref $o", "Str"},
		{"length", "[7]", "length $o", "Undef | Int"},
	} {
		tests[c.key] = "no strict 'refs'; no warnings;\npackage P { use overload '+' => sub { 1 }; sub new { bless [], shift } }\n" +
			"my $z = 1; my $n = 'P::(' . '" + c.key + "'; *$n = sub { $z = {}; " + c.gives + " };\nmy $o = P->new;\nmy $x = eval { " + c.code + " };\n#: $x  " + c.is + "\n#: $z  Int | HashRef"
	}
	holds(t, tests)
}

// TestModuleInPlaceOfExit: a module that is read puts a sub there for every package.
func TestModuleInPlaceOfExit(t *testing.T) {
	was := readFrom
	readFrom = load.INC{Include: []string{"testdata"}}
	defer func() { readFrom = was }()
	for how, begin := range map[string]string{
		"use":                         "use NoExit;",
		"require in an eval":          "BEGIN { eval { require NoExit } }",
		"require in a text":           "BEGIN { eval 'require NoExit; 1' }",
		"require of a name in quotes": "BEGIN { eval q{require('NoExit.pm')} }",
		"no of a module in a text":    "BEGIN { eval 'no NoExit; 1' }",
		"require of $_ in a text":     "BEGIN { $_ = 'NoExit.pm'; eval 'require' }",
		"a parent in a text":          "BEGIN { eval 'use parent \"NoExit\"; 1' }",
		"a use if in a text":          "BEGIN { eval 'use if 1, \"NoExit\"; 1' }",
		"do of its file in a text":    "BEGIN { eval q{do 'NoExit.pm'} }",
	} {
		holds(t, map[string]string{"exit comes back by " + how: begin + " my $x = 1; if ($0) { $x = {}; exit(0) } my $y = $x;\n#: $y  Int | HashRef"})
	}
	holds(t, map[string]string{"a module whose name is a v": "BEGIN { eval 'require v' } my $x = 1; if ($0) { $x = {}; exit(0) } my $y = $x;\n#: $y  Int | HashRef"})
	for _, text := range []string{"my $n = do { 1 }", "require 5.006; 1", "require v5.6.1", "no v7.1", "{ require 5.006 }", "my $required = 1; # required here",
		"no strict; 1", "use strict; use warnings; no warnings; 1", `use utf8; use feature "say"; use integer; 1`, "1 # no X", `my $s = "no way"`,
		`use POSIX "floor"; 1`, "use constant A => 1; 1"} {
		holds(t, map[string]string{text + " loads nothing": "BEGIN { eval '" + text + "' } my $x = 1; if ($0) { $x = {}; exit(0) } my $y = $x;\n#: $y  Int"})
	}
}

// TestReportsBesideModules: what the file writes to a variable is certain beside a module or a file that is not read, and so
// is that a package has no such method where the module is loaded outside of it.
func TestReportsBesideModules(t *testing.T) {
	for _, loads := range []string{
		"use version;", "use bigint;", "use bytes;", "use re 'eval';", "use charnames ':full';", "use diagnostics;", "use autodie;", "use fields;",
		"use experimental 'class';", "use nothere;", "BEGIN { require './nothere.pl' }",
	} {
		a, err := Analyze("x.pl", []byte(loads+" package A { sub f { 1 } } eval { A->g }; $a1 = [1]; print $a1->{x};"), cache, readFrom)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != 2 {
			t.Errorf("beside %s it reports %v", loads, a.Diagnostics)
		}
	}
	a, err := Analyze("x.pl", []byte("package E { use version; sub import { 1 } } package A { sub f { 1 } use E } A->g;"), cache, readFrom)
	if err != nil || len(a.Diagnostics) != 1 {
		t.Errorf("beside an import of the file's own it reports %v, %v", a.Diagnostics, err)
	}
}

// TestModuleThatFillsOthers: a module that has a sub of another package in its own file gives it that one and no more.
func TestModuleThatFillsOthers(t *testing.T) {
	inc := load.INC{Include: []string{"testdata"}}
	for src, want := range map[string]int{
		"use FillsOthers; package Foo { sub f { 1 } } Foo->filled;":                                     0,
		"use FillsOthers; package Foo { sub f { 1 } } Foo->globbed;":                                    0,
		"use FillsOthers; package Foo { sub f { 1 } } Foo->other;":                                      1,
		"use FillsOthers; package Bar { sub f { 1 } } Bar->filled;":                                     1,
		"use FillsOthers; package Bar { sub f { 1 } } Bar->everywhere;":                                 0,
		"use FillsOthers; package Bar { sub f { 1 } } Bar->other;":                                      1,
		"use FillsOthers; package Bar { sub f { 1 } } bless({}, 'Bar')->everywhere;":                    0,
		"eval 'use FillsOthers; 1'; package Foo { sub f { 1 } } Foo->filled;":                           0,
		"package Foo { sub f { 1 } } Foo->filled;":                                                      1,
		"use FillsOthers; package Foo { sub f { 1 } } Foo->old; Foo->older;":                            0,
		"use FillsOthers; package Foo { sub f { 1 } } Foo->old; Foo->odl;":                              1,
		"use Test::More; sub UNIVERSAL::u { 1 } package Foo { sub f { 1 } } Foo->u;":                    0,
		"use Test::More; sub UNIVERSAL::u { 1 } package Foo { sub f { 1 } } Foo->v;":                    1,
		"package A'b { use List::Util 'max' } A::b->max;":                                               0,
		"package A'b { use List::Util 'max' } A::b->other;":                                             1,
		"use strict; package A'b { use List::Util 'max'; no warnings; sub max { [] } } A::b->max->{a};": 1, // its own sub is the later
		"package A'b { use brings } A::b->meta;":                                                        0,
	} {
		a, err := Analyze("x.pl", []byte(src), cache, inc)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, a.Diagnostics, want)
		}
	}
}

// TestPackageOfModule: a package of the file that has the name of a module gets the module's subs where code that is not
// followed loads it, but not in the module's own file. Other packages stay as they are.
func TestPackageOfModule(t *testing.T) {
	inc := load.INC{Include: []string{"testdata"}}
	for _, x := range []struct {
		file, src string
		want      int
	}{
		{"x.pl", "package NoExit { sub f { 1 } } use Test::More; use_ok('NoExit'); NoExit->other;", 0},
		{"x.pl", "package NoExit { sub f { 1 } } my $m = 'NoExit.pm'; require $m; NoExit->other;", 0},
		{"x.pl", "package NoExit { sub f { 1 } } eval { require Elsewhere }; NoExit->other;", 0},
		{"x.pl", "package NoExit { sub f { 1 } } package Mine { sub f { 1 } } require Elsewhere; NoExit->other; Mine->other;", 1},
		{"x.pl", "package NoExit { sub f { 1 } } do './rest.pl'; NoExit->other;", 0},
		{"x.pl", "package NoExit { sub f { 1 } } package Mine { sub f { 1 } } use Test::More; use_ok('NoExit'); Mine->other;", 1},
		{"x.pl", "package NoExit { sub f { 1 } } package Mine { sub f { 1 } } do './rest.pl'; Mine->other;", 1},
		{"x.pl", "use File::Spec; package Mine { sub f { 1 } } my ($x) = @File::Spec::ISA; Mine->other;", 1},
		{"lib/NoExit.pm", "package NoExit; sub f { 1 } require Elsewhere; NoExit->other;", 1},
		{"x.pl", "package Moose { sub f { 1 } } Moose->other;", 0}, // declared, and nobody knows where perl looks
		{"known.pl", "package Moose { sub f { 1 } } Moose->other;", 1},
		{"x.pl", "package Base { sub f { 1 } } @NoExit::ISA = 'Base'; NoExit->other;", 0},
		{"x.pl", "require Elsewhere; package Elsewhere::In { sub f { 1 } } Elsewhere::In->other;", 0},
		{"known.pl", "package NoExit { sub f { 1 } } NoExit->other;", 0},
	} {
		inc.Known = x.file == "known.pl"
		a, err := Analyze(x.file, []byte(x.src), cache, inc)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != x.want {
			t.Errorf("%s: %s: %v, want %d", x.file, x.src, a.Diagnostics, x.want)
		}
	}
}

// TestModuleThatFillsNamed: a package that the list of a `use` names may get subs of the module, and no other does. perl
// dies of each call that is to be reported, or of its `use` before.
func TestModuleThatFillsNamed(t *testing.T) {
	inc := load.INC{Include: []string{"testdata", t.TempDir()}, Version: "5.042000"}
	exports := "package Exports; use Exporter 'import'; our @EXPORT_OK = ('Foo'); sub Foo { 1 } 1;"
	for name, src := range map[string]string{"Exports": exports, "Kin": "package Kin; sub new { bless {}, shift } 1;"} {
		if err := os.WriteFile(filepath.Join(inc.Include[1], name+".pm"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const foo, bar = "package Foo { sub f { 1 } } ", "package Bar { sub b { 1 } } "
	for src, want := range map[string]int{
		foo + "use FillsNamed 'Foo'; Foo->meta;":                                                0,
		foo + "package Other { use FillsNamed 'Foo' } Foo->meta;":                               0,
		foo + "use FillsNamed qw(a Foo); Foo->meta;":                                            0,
		foo + "use FillsNamed (package => \"Foo\"); Foo->meta;":                                 0,
		foo + "use FillsNamed Foo => 1; Foo->meta;":                                             0,
		foo + "use FillsNamed (in => ['a', 'Foo']); Foo->meta;":                                 0,
		foo + "use FillsNamed '::Foo'; Foo->meta;":                                              0,
		foo + "use if $] > 5, 'FillsNamed', 'Foo'; Foo->meta;":                                  0,
		foo + "use if $] > 5, FillsNamed => 'Foo'; Foo->meta;":                                  0,
		foo + "eval q{use FillsNamed 'Foo'; 1}; Foo->meta;":                                     0,
		foo + "use NotThere 'Foo'; Foo->meta;":                                                  0,
		foo + bar + "use FillsNamed 'Foo'; Bar->mthod;":                                         1,
		foo + bar + "use FillsNamed (package => 'Foo'); Foo->meta; Bar->meta;":                  1,
		foo + "use FillsNamed 'Fooo'; Foo->mthod;":                                              1,
		foo + "use FillsNamed; my $x = 'Foo'; Foo->mthod;":                                      1,
		foo + "package Bar { use parent -norequire, 'Foo' } Foo->mthod;":                        1,
		foo + "package Bar { use parent -norequire, 'Foo' } Bar->mthod;":                        1,
		foo + "package Bar { use base 'Foo' } Foo->mthod;":                                      1,
		foo + "package Bar { use base 'Foo', 'Kin' } Foo->mthod;":                               1,
		foo + "use constant X => 'Foo'; Foo->mthod;":                                            1,
		foo + "use constant { X => 'Foo' }; Foo->mthod;":                                        1,
		foo + "use lib 'Foo'; Foo->mthod;":                                                      1,
		foo + "use if $] > 5, lib => 'Foo'; Foo->mthod;":                                        1,
		foo + "package Bar { use if $] > 5, base => 'Foo' } Foo->mthod;":                        1,
		foo + "use if $^O ne 'none', 'FillsNamed', 'Foo'; Foo->meta;":                           0,
		foo + "package Bar { use Exports 'Foo', 'nope' } Foo->mthod;":                           1,
		foo + "package Bar { use base 'Foo', 'NotThere' } Foo->mthod;":                          1,
		foo + "use if $] > 5, 'FillsNamed'; use if $] > 5, constant => X => 'Foo'; Foo->mthod;": 1,
		foo + "package Bar { use Exports 'Foo' } Foo->mthod;":                                   1,
		foo + bar + "use Class::Struct Foo => { a => my $b = 'Bar' }; Bar->mthod;":              1,
	} {
		a, err := Analyze("x.pl", []byte(src), cache, inc)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, a.Diagnostics, want)
		}
	}
}

// TestModuleOfUseLib: a module that only the file's own entries of @INC let perl find is one too. A
// folder that is worked out opens nothing: that would hide each misspelt method of the file.
func TestModuleOfUseLib(t *testing.T) {
	const more, class = "use Test::More; ", " package NoExit { sub f { 1 } } NoExit->other;"
	for src, want := range map[string]int{
		more + "use_ok('NoExit');" + class:                                                                                      1,
		"use lib 'testdata'; " + more + "use_ok('NoExit');" + class:                                                             0,
		"use lib 'testdata'; " + more + "require_ok('NoExit');" + class:                                                         0,
		"use lib 'testdata'; my $f = 'NoExit.pm'; require $f;" + class:                                                          0,
		"BEGIN { unshift @INC, 'testdata' } " + more + "use_ok('NoExit');" + class:                                              0,
		"use FindBin; use lib \"$FindBin::Bin/lib\"; " + more + "use_ok('NoExit'); package Mine { sub size { 1 } } Mine->szie;": 1,
		"use lib 'testdata'; " + more + "use_ok('NoExit');" + class + " package Mine { sub f { 1 } } Mine->ff;":                 1,
	} {
		a, err := Analyze("x.pl", []byte(src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, a.Diagnostics, want)
		}
	}
}

// TestModuleFromItsFolder: a module's own file is known as such where its path does not say the whole name.
func TestModuleFromItsFolder(t *testing.T) {
	dir, src := t.TempDir(), []byte("package My::Thing; sub f { 1 } My::Thing->other; 1;\n")
	if err := os.Mkdir(filepath.Join(dir, "My"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "My", "Thing.pm"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "My"))
	for file, want := range map[string]int{"Thing.pm": 1, "./Thing.pm": 1, filepath.Join(dir, "My", "Thing.pm"): 1, "OtherThing.pm": 0} {
		a, err := Analyze(file, src, cache, load.INC{Include: []string{dir}, Known: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", file, a.Diagnostics, want)
		}
	}
}

// TestModulesISA: the @ISA of a class that is not the file's is what its module makes it, so it may have anything.
func TestModulesISA(t *testing.T) {
	const asks = "\nmy ($x) = @File::Spec::ISA;\nmy $y = $File::Spec::ISA[0];\nmy $z = @File::Spec::ISA;\n#: $x  "
	holds(t, map[string]string{
		"a module that is loaded":        "use File::Spec;" + asks + "Scalar\n#: $y  Scalar\n#: $z  Int",
		"what it brings, unread":         "use Elsewhere;\nmy ($x) = @Other::ISA;\n#: $x  Scalar",
		"what a file brings, unread":     "do './rest.pl';\nmy ($x) = @Other::ISA;\n#: $x  Scalar",
		"what a pragma brings":           "use strict;\nmy ($x) = @Other::ISA;\n#: $x  Undef",
		"one that is written, unknown":   "@Nope::Gone::ISA = 'IO::File';\neval { require Nope::Gone };\nmy ($x) = @Nope::Gone::ISA;\n#: $x  Scalar",
		"another beside it":              "use File::Spec;\n@Kid::ISA = 'IO::File';\nmy ($x) = @Kid::ISA;\n#: $x  Str",
		"one that may be":                "require File::Spec;" + asks + "Scalar\n#: $y  Scalar\n#: $z  Int",
		"other variables of it":          "use File::Spec;\nmy ($x, $y, $z) = ($File::Spec::VERSION, $File::Spec::Any[0], $File::Spec::Any{a});\n#: $x  Scalar\n#: $y  Scalar\n#: $z  Scalar",
		"a package of the file too":      "use File::Temp;\npackage File::Temp { sub f { 1 } }\nmy ($x) = @File::Temp::ISA;\n#: $x  Scalar",
		"a class of the file":            "package Foo { our @ISA = 'IO::File' }\nmy ($x) = @Foo::ISA;\nmy $y = $Foo::ISA[0];\n#: $x  Str\n#: $y  Str",
		"a class of the file, with none": "package Foo { our @ISA }\nmy ($x) = @Foo::ISA;\n#: $x  Undef",
	})
}

// TestImportNotRead: where an import that is not read may bring `is`, `is $u[0]->m` may call it with an element, or be
// `$u->is([0]->m)`. Where all is read, or another package imports, it is the method.
func TestImportNotRead(t *testing.T) {
	inc := load.INC{Include: []string{"testdata"}}
	const start = "package Foo { sub new { bless [] } sub m { 1 } } package main; my ($u, $x, $h, $r) = (1) x 4; my @u = my @x = (Foo->new); my %h = (a => Foo->new); $h = { a => Foo->new }; "
	for src, want := range map[string]int{
		"use Test::More import => ['is']; " + start + "is $u[0]->m, 1;":                0,
		"use Test::More import => ['!pass']; " + start + "is $u[0]->m, 1;":             0,
		"use Test::More import => ['is']; " + start + "is $h{a}->m, 1;":                0,
		"use Test::More import => ['is']; " + start + "is $h->{a}->m, 1;":              0,
		"use Test::More import => ['is']; " + start + "$h{a} = [1]; is $h{a}->[0], 1;": 0,
		"use Test::More import => ['is']; " + start + "is $x, 1;":                      0,
		"use Test::More import => ['ok']; " + start + "$x = Foo->new; ok $x->m;":       0,
		"my @l; BEGIN { @l = 'max' } use List::Util @l; " + start + "max $u[0]->m;":    0,
		"use List::Util 'max'; " + start + "is $u[0]->m, 1;":                           1,
		start + "is $u[0]->m, 1;": 1,
		// what can only be a method's
		"use Test::More import => ['is']; " + start + "my $q; $r = new $h c => sub { $q + 1 };": 1,
		"use Test::More import => ['is']; " + start + "my $q; $r = new Foo [1 + $q];":           1,
		"use Test::More; " + start + "my $q; $h = 'Foo'; $r = new $h [1 + $q];":                 1,
		"use Test::More import => ['is']; " + start + "is $u[0]->m, 1; Foo->k;":                 1,
		start + "is $u[0]->m, 1; use Test::More import => ['is'];":                              1,
		"package Bar { use Test::More import => ['is'] } " + start + "is $u[0]->m, 1;":          1,
	} {
		a, err := Analyze("x.pl", []byte(src), cache, inc)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if len(a.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, a.Diagnostics, want)
		}
	}
}

// TestMisspeltBesideModule: a module that has a sub in UNIVERSAL, or in another package, does not hide that a class of the
// file has no such method.
func TestMisspeltBesideModule(t *testing.T) {
	if _, err := os.Stat(perlLib); err != nil {
		t.Skip("no ", perlLib)
	}
	for _, module := range []string{"version", "Module::Metadata", "Module::CoreList", "Module::Load::Conditional", "IPC::Cmd", "Test::More", "IO::File"} {
		src := "use strict; use warnings; use " + module + ";\npackage Foo { sub new { bless {} } sub size { 1 } }\nFoo->size; Foo->szie;"
		a, err := Analyze("x.pl", []byte(src), cache, load.INC{Default: []string{perlLib, perlLib + "/x86_64-linux-thread-multi"}, Version: "5.042000"})
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Diagnostics) != 1 || !strings.Contains(a.Diagnostics[0].Message, `"szie"`) {
			t.Errorf("%s: %v, want that it has no szie", module, a.Diagnostics)
		}
	}
}

// TestModuleThatBringsMethods: one that is read, and whose import gives its caller a sub, whatever its name starts with and
// however it is loaded. There is no fault to report, but for a method that another class of the file has not.
func TestModuleThatBringsMethods(t *testing.T) {
	inc := load.INC{Include: []string{"testdata"}}
	for _, src := range []string{
		"package Foo { use brings } my $x = Foo->meta; my $y = 1;",
		"package Foo { use if 1, 'brings' } my $x = Foo->meta; my $y = 1;",
		"package Foo { use if $^O, 'brings' } my $x = Foo->meta; my $y = 1;",
		"package Foo { BEGIN { require brings; import brings } } my $x = Foo->meta; my $y = 1;",
		"require brings; package Foo { import brings } my $x = Foo->meta; my $y = 1;",
		"require brings; my $c = 'brings'; package Foo { $c->import } my $x = Foo->meta; my $y = 1;",
		"package Foo { sub load { require brings; brings->import } BEGIN { load() } } my $x = Foo->meta; my $y = 1;",
		"package Foo { sub load { require brings; import brings } BEGIN { load() } } my $x = Foo->meta; my $y = 1;",
		"use brings (); package Foo { import brings 1 } my $x = Foo->meta; my $y = 1;",
		"require brings; package Foo { sub f { 1 } } my $m = 'fill'; brings->$m('Foo'); package main; my $x = Foo->meta; my $y = 1;",
		"require brings; my $m = 'import'; package Foo { brings->$m } my $x = Foo->meta; my $y = 1;",
		"package BB { sub meta { [] } } package Foo { sub f { 1 } } eval '@Foo::ISA = qw(BB); 1'; my $x = Foo->meta; my $y = 1;",
		"BEGIN { package E; require brings; brings->gives; $INC{'E.pm'} = 1 } package Foo { use E } my $x = Foo->meta; my $y = 1;",
		"BEGIN { package E; require brings; brings->gives } package Foo { BEGIN { E->import } } my $x = Foo->meta; my $y = 1;",
		"use brings; sub AUTOLOAD { 1 } my $x = meta(); my $y = 1;",
		"use brings (); package Foo::DB { sub connect { my $d = shift->SUPER::connect or return; $d } } brings->parent(qw(Foo DB)); my $x = Foo::DB->connect; my $y = 1;",
	} {
		a, err := Analyze("x.pl", []byte(src+" package Beside { sub b { 1 } } Beside->c;"), cache, inc, Question{Byte: len(src), Expr: "$x"}, Question{Byte: len(src), Expr: "$y"})
		if err != nil {
			t.Fatal(err)
		}
		faults := 1
		if strings.Contains(src, "eval '") { // which may give any class anything
			faults = 0
		}
		if x, y := a.Type(0), a.Type(1); x.String() != "Scalar" && !strings.Contains(x.String(), "Ref") || y.String() != "Int" || len(a.Diagnostics) != faults {
			t.Errorf("%s\n$x is %v, $y is %v, and it reports %v", src, x, y, a.Diagnostics)
		}
	}
}

func TestWhatIsFound(t *testing.T) {
	holds(t, map[string]string{
		"an import and what UNIVERSAL has by its full name":          "package A; my $z = 1.5; sub import { my $c = shift; $c->SUPER::import(@_); $z = $c; } package main; A->import(\"a\");\nmy $i = A->UNIVERSAL::isa(\"A\"); my $j = A->UNIVERSAL::can(\"import\"); my $k = eval { A->UNIVERSAL::VERSION }; my $l = A->UNIVERSAL::DOES(\"A\");\n#: $z  Str\n#: $i  True | False\n#: $j  CodeRef\n#: $k  Scalar\n#: $l  True | False",
		"an isa, a DOES and a VERSION over perl's":                   "package A; sub new { bless {}, shift } sub isa { my $s = shift; my $r = $s->SUPER::isa(@_); [$r] } sub DOES { my $s = shift; [$s->SUPER::DOES(@_)] } sub VERSION { my $s = shift; my @r = $s->SUPER::VERSION(@_); \\@r } package main; my $x = A->new->isa(\"B\"); my $y = A->DOES(\"A\"); my $z = A->VERSION;\n#: $x  ArrayRef\n#: $y  ArrayRef\n#: $z  ArrayRef",
		"a can over perl's":                                          "package A; sub new { bless {}, shift } sub can { my ($s,$m)=@_; $s->SUPER::can($m) || sub {\"auto\"} } package main; my $c = A->new->can(\"zip\"); my $d = A->new->can(\"new\");\n#: $c  CodeRef\n#: $d  CodeRef",
		"a sub that gives the class":                                 "sub KIND { \"Foo\" } sub ODD () { return $ARGV[0] ? \"Foo\" : \"Bar\" } package Foo; sub count { [] } package Bar; sub count { 1.5 } package main; my $n = KIND->count; my $m = ODD->count; my $k = KIND::->can(\"x\");\nuse constant { L => \"Foo\", M => ($ARGV[0] || \"Bar\") }; my $o = L->count; my $p = M->count;\n#: $n  ArrayRef | Blessed[Ref[Array]]\n#: $m  Num | ArrayRef | Blessed[Ref[Array]]\n#: $k  Scalar\n#: $o  ArrayRef | Blessed[Ref[Array]]\n#: $p  Scalar",
		"a constant that is the class":                               "use constant CLASS=>\"Foo\"; package Foo; sub count { my @l=@_; scalar @l } package main; my $n = CLASS->count; my $m = CLASS->can(\"count\");\n#: $n  Int\n#: $m  CodeRef",
		"a handle in an object":                                      "package G; use overload '*{}'=>sub { my $s=shift; $s->{opened}=\"yes\"; $s->{fh} }; package main; my $o = bless { opened => 1 }, \"G\"; open $o->{fh}, \">\", \"/dev/null\"; $o->{opened} = 1; print {$o} \"a\"; my $x = $o->{opened};\n#: $x  Undef | Str\n$o->{opened} = 1; my $e = eof($o); my $y = $o->{opened}; $o->{opened} = 1; binmode($o); my $z = $o->{opened}; $o->{opened} = 1; my $f = fileno $o; my $u = $o->{opened}; $o->{opened} = 1; my $t = tell $o; my $v = $o->{opened}; $o->{opened} = 1; close $o; my $w = $o->{opened};\n#: $y  Undef | Str\n#: $z  Undef | Str\n#: $u  Undef | Str\n#: $v  Undef | Str\n#: $w  Undef | Str",
		"an operator that assigns has an object on the right":        "package V; use overload '-'=>sub { bless [1],\"V\" }, '-='=>sub { $_[0][0]=5; \"self\" }, '+' => sub { [] }, '+=' => sub { \"p\" }, '.' => sub { {} }, '.=' => sub { 1 }; package main; my $t=10; $t -= bless [2],\"V\"; my $u = 10; $u += bless [2], \"V\"; my $v = \"a\"; $v .= bless [2], \"V\";\n#: $t  Blessed[Ref[Array]]\n#: $u  ArrayRef\n#: $v  HashRef",
		"can of a full name":                                         "sub B::m { 1 } package A; sub new { bless [] } package main; my $x = A->can(\"B::m\"); my $y = A->can(\"B'm\"); my $z = A->can(\"B::none\");\n#: $x  Undef | CodeRef\n#: $y  Undef | CodeRef\n#: $z  Undef | CodeRef",
		"an element of @ISA by the name $_":                          "sub A::m { 1.5 } sub B::m { [] } @C::ISA = (\"A\"); s/A/B/ for @C::ISA; my $x = C->m; @D::ISA = \"A\"; $_ = \"B\" for @D::ISA; my $y = D->m; @E::ISA = \"A\"; tr/A/B/ for @E::ISA; my $z = E->m; @F::ISA = \"Bx\"; sub Bx::m { 1.5 } chop for @F::ISA; my $u = F->m; @G::ISA = \"A\"; map { $_ = \"B\" } @G::ISA; my $v = G->m; @H::ISA = \"A\"; substr($_, 0, 1) = \"B\" for @H::ISA; my $w = H->m;\n#: $x  Num | ArrayRef\n#: $y  Num | ArrayRef\n#: $z  Num | ArrayRef\n#: $u  Num | ArrayRef\n#: $v  Num | ArrayRef\n#: $w  Num | ArrayRef",
		"an element of @ISA by another name":                         "sub A::m { 1.5 } sub B::m { [] } sub w { $_[0] = \"B\" } @C::ISA = \"A\"; w(@C::ISA); my $x = C->m; @D::ISA = \"A\"; my $r = \\$D::ISA[0]; $$r = \"B\"; my $y = D->m; @E::ISA = \"A\"; my @s = grep { $_ = \"B\" } @E::ISA; my $z = E->m; @F::ISA = \"A\"; $_ = \"B\" for sort @F::ISA; my $u = F->m; @G::ISA = \"A\"; $G::ISA[0] =~ s/A/B/; my $v = G->m; @H::ISA = \"A\"; for my $i (1, @H::ISA) { eval { $i = \"B\" } } my $w = H->m;\n#: $x  Num | ArrayRef\n#: $y  Num | ArrayRef\n#: $z  Num | ArrayRef\n#: $u  Num | ArrayRef\n#: $v  Num | ArrayRef\n#: $w  Num | ArrayRef",
		"a sort calls cmp":                                           "my $x = 1.5; package A; use overload 'cmp' => sub { $x = $_[1]; 0 }; package main; my @l = sort(bless([], \"A\"), bless([], \"A\"));\n#: $x  Undef | Num | Blessed[Ref[Array]]",
		"++ by a += keeps the object":                                "package A; use overload '+=' => sub { $_[0][0] = \"n\"; $_[0] }, '=' => sub { bless [@{$_[0]}], \"A\" }; package main; my $o = bless [1], \"A\"; my $old = $o++; my $p = bless [1], \"A\"; my $q = ++$p; my $n = $o->[0];\n#: $o  Blessed[Ref[Array]]\n#: $old  Blessed[Ref[Array]]\n#: $p  Blessed[Ref[Array]]\n#: $q  Blessed[Ref[Array]]\n#: $n  Undef | Str",
		"code in an object that is not called":                       "my $x = 1.5; package A; use overload '&{}' => sub { $x = \"ran\"; sub { 1 } }; package main; my $o = bless [], \"A\"; my $d = defined &$o;\n#: $x  Str\n$x = 1.5; my $r = \\&$o; my $y = $x;\n#: $r  CodeRef | Blessed[Ref[Code]]\n#: $y  Str\npackage B; use overload '&{}' => sub { $_[0] = [7]; sub { 1 } }; package main; my $p = bless {}, \"B\"; my $s = $p->(); \n#: $p  ArrayRef | Blessed[Ref[Hash]]\npackage main; $x = 1.5; my $t1 = defined $o->&*; my $w = $x; $x = 1.5; my $t2 = exists &$o; my $w2 = $x; $x = 1.5; if (defined &$o) { } my $w3 = $x;\n#: $w  Str\n#: $w2  Str\n#: $w3  Str",
		"overloads that come as it runs":                             "use overload ();package A; sub new { bless [], shift } sub ad { \"s\" } \"overload\"->import('+' => sub { [] }); package main; my $x = A->new + 1;\n#: $x  Scalar\npackage B; overload::->import('+' => sub { [] }); package main; my $y = bless([], \"B\") + 1;\n#: $y  Scalar\npackage C; import overload '+' => sub { [] }; package main; my $z = bless([], \"C\") + 1;\n#: $z  Scalar",
		"$self in an initialiser is another":                         "use feature 'class'; no warnings; class P { field $x = ref($self); field $y = ref $self ? 1.5 : []; method x { $x } method y { $y } } my $o = P->new; my $a = $o->x; my $b = $o->y;\n#: $a  False\n#: $b  ArrayRef",
		"BEGIN imports by a method before the name":                  "package M; sub import { no strict; *{\"main::hex\"} = sub { [] } } package main; BEGIN { $INC{\"M.pm\"} = 1; import M } my $x = hex(\"a\");\n#: $x  Scalar",
		"BEGIN gives a package subs by names that are worked out":    "BEGIN { package Z; no strict 'refs'; *{\"main::$_\"} = sub { [] } for qw(time sleep) } my $x = time;\n#: $x  Scalar",
		"BEGIN gives every package one":                              "BEGIN { no strict 'refs'; no warnings; *{'CORE::GLOBAL::ti' . 'me'} = sub { [] } } my $x = time;\n#: $x  Scalar",
		"BEGIN ties to a class that gives one":                       "package T; sub TIESCALAR { no strict 'refs'; my $n = 'hex'; *{\"main::$n\"} = sub { [] }; bless [] } package main; my $t; BEGIN { tie $t, 'T' } my $x = hex 'a';\n#: $x  Scalar",
		"BEGIN reads an object as a text":                            "package T; use overload '\"\"' => sub { no strict 'refs'; my $n = 'hex'; *{\"main::$n\"} = sub { [] }; 'q' }; package main; BEGIN { my $t = 'a' . bless([], 'T') } my $x = hex 'a';\n#: $x  Scalar",
		"can with the name of a class before it":                     "package B; our @ISA = 'C'; package C; sub m { 7 } package A; sub new { bless [] } package main; my $o = A->new; my $x = $o->can('B::m') ? [] : 1;\n#: $x  Int | ArrayRef",
		"write opens a handle in an object":                          "package A; use overload '*{}' => sub { $_[0]{v} = []; *STDOUT{IO} }; package main; my $o = bless { v => 1 }, 'A'; eval { write $o }; my $x = $o->{v};\n#: $x  Scalar",
		"a test of a file after another":                             "package A; use overload '-X' => sub { [] }; package main; my $o = bless [], 'A'; my $x = -d -r $o;\n#: $x  Undef | Str | False | DualVar | Glob | ArrayRef",
		"BEGIN ties to a class that gives one by a name in a string": "package T; sub TIESCALAR { no strict 'refs'; *{\"main::hex\"} = sub { [] }; bless [] } package main; my $t; BEGIN { tie $t, 'T' } my $x = hex 'a';\n#: $x  Scalar",
		"sort of what a sub of main gives":                           "sub f { ({}, $_[0]) } package Z; my $x = (sort(::f(5)))[0];\n#: $x  Int | HashRef",
		"BEGIN calls what a can gives":                               "package R; sub inst { no strict 'refs'; my $n = 'hex'; *{\"main::$n\"} = sub { [] } } package main; BEGIN { R->can('in' . 'st')->() } my $x = hex 'a';\n#: $x  Scalar",
		"exists of a sub by no name":                                 "my $f; my $x = exists &$f ? 1 : [];\n#: $x  Int | ArrayRef",
		"defined of what a sub gives":                                "our $z = 1; sub f { $z = []; { k => 1 } } my $x = defined &f->{k}; my $y = $z;\n#: $y  Int | ArrayRef",
		"BEGIN beside a method that is worked out":                   "BEGIN { my $z = 1 } my $f = sub :prototype($) { my $m = 'new'; A->$m } if $ARGV[0]; my $x = hex('a');\n#: $x  Scalar",
		"BEGIN imports by a name that is worked out":                 "package M; sub imp { *main::oct = sub { [] } } sub import { *main::hex = sub { [] } } package main; BEGIN { my $m = \"import\"; M->$m } my $x = hex(\"a\");\n#: $x  Scalar",
		"a scalar that is no longer tied":                            "package S; sub TIESCALAR { bless [] } sub FETCH { 1 } sub STORE { $_[1] = [] } package main; my $v = \"a\"; tie my $t, \"S\"; $t = $v; my $x = $v; my $t2; tie $t2, \"S\"; $t2 = \"b\"; untie $t2; my $y = $t2;\n#: $x  Str\n#: $y  Str | ArrayRef",
		"nomethod, += and cmp write the object":                      "package K; use overload 'nomethod' => sub { $_[0] = $_[3]; [] }, '\"\"' => sub { \"k\" }; package main; my $a = bless {}, \"K\"; my @s = sort $a, $a; my $b = bless {}, \"K\"; $b++; my $c = bless {}, \"K\"; my $d = 5; $d .= $c; my $e = bless {}, \"K\"; my $f = $e x 2;\npackage L; use overload '+=' => sub { $_[0] = \"w\"; [] }, '=' => sub { bless [], \"L\" }; package main; my $g = bless [], \"L\"; $g++; my $h = bless [], \"L\"; my $i = ++$h;\npackage Q; use overload 'cmp' => sub { $_[0] = \"w\"; 0 }; package main; my @q = (bless([], \"Q\"), bless([], \"Q\")); my @r = reverse sort @q; my $j = $q[0]; my @u = (bless([], \"Q\"), bless([], \"Q\")); @u = sort @u; my $k = $u[1];\n#: $a  Str | Blessed[Ref[Hash]]\n#: $b  Str | ArrayRef | Blessed[Ref[Hash]]\n#: $c  Str | Blessed[Ref[Hash]]\n#: $d  Str | ArrayRef\n#: $e  Str | Blessed[Ref[Hash]]\n#: $f  Str | ArrayRef\n#: $g  Str | Blessed[Ref[Array]]\n#: $h  Str | Blessed[Ref[Array]]\n#: $i  Str | Blessed[Ref[Array]]\n#: $j  Undef | Str | Blessed[Ref[Array]]\n#: $k  Str | Blessed[Ref[Array]]",
		"a method that no class here has":                            "sub two { my $b = shift; $b->mm; my $y = 1;\n#: $y  Int\n}\ntwo(shift(@ARGV) || 'main');\nmy $c = $ARGV[0] || 'main'; push @Foo::ISA, $c; package Foo { sub new { bless {}, shift } }\nmy $o = Foo->new; my $x = eval { $o->mm }; my $z = $o->can('mm') ? 1 : [];\n#: $x  Scalar\n#: $z  Int | ArrayRef",
		"a sub of main by a name that starts with colons":            "sub c { [] } sub P::c { {} } my $a = &::c(1); my $b = &{c}(1); my $d = &::P::c(); my $e = exists &::c; my ($f) = map { &::c } 1; my $g = &::c || 1; my $h = sub { goto &::c }->(); my $i = eval { my $s = $ARGV[0] ? 5 : \\&c; $s->() }; my $j = 1;\n#: $a  ArrayRef\n#: $b  ArrayRef\n#: $d  HashRef\n#: $e  True | False\n#: $f  Undef | ArrayRef\n#: $g  ArrayRef\n#: $h  ArrayRef\n#: $i  Undef | ArrayRef\n#: $j  Int",
		"nomethod beside ++ keeps the object":                        "package O; use overload nomethod => sub { \"o\" }; package main; my $o = bless {}, \"O\"; $o++;\n#: $o  Blessed[Ref[Hash]]",
		"what a conversion writes is what it is lent":                "package O; use overload '\"\"' => sub { $_[0] = []; \"o\" }, bool => sub { $_[0] = {}; 1 }; package main; my $n = sub { bless sub { }, \"O\" };\nmy $a = $n->(); my $z = \"a\" =~ $a; my $b = $n->(); $z = qr/$b/; my $c = $n->(); my %h = ($c => 1); my $d = $n->(); $z = main->can($d); my $e = $n->(); my @g = grep { $e } 1, 2; my $f = $n->(); $z = \"@{[$f]}\"; my $g = $n->(); $0 = $g; my $h = $n->(); @ENV{'a', 'b'} = ($h, 1); my $i = $n->(); my ($y, %i) = (1, $i, 2);\n#: $a  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $b  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $c  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $d  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $e  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $f  Blessed[Ref[Code]]\n#: $g  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $h  ArrayRef | HashRef | Blessed[Ref[Code]]\n#: $i  ArrayRef | HashRef | Blessed[Ref[Code]]",
		"a conversion that writes what chomp works on":               "package O; our $x; use overload '\"\"' => sub { $x = []; \"o\\n\" }; package main; $O::x = bless {}, \"O\"; chomp($O::x);\n#: $O::x  Str | ArrayRef | Blessed[Ref[Hash]]",
		"can of another class, a chain of tests, and write":          "package O; use overload '-X' => sub { [] }, '*{}' => sub { $_[0] = {}; \\*STDOUT }; sub new { bless [], $_[0] } package B { sub m { 1 } } package main; my $o = O->new; my $a = $o->can(\"B::m\") ? \"yes\" : []; my $b = -d -r $o; my $c = O->new; eval { write $c };\n#: $a  Str | ArrayRef\n#: $b  Scalar\n#: $c  Scalar",
		"a sub in the place of a class, and an empty name":           "no strict 'refs'; package Oth { sub CLASS { \"Oth\" } sub cnt { [] } } package CLASS { sub cnt { 1 } } BEGIN { *{\"main::CLASS\"} = \\&Oth::CLASS } my $x = CLASS->cnt; package F { sub AUTOLOAD { {} } } my $u; my $y = F->$u; my $z = F->${\\ 5};\n#: $x  Str | ArrayRef | Blessed[Ref[Array]]\n#: $y  Str | HashRef | Blessed[Ref[Hash]]\n#: $z  Scalar",
		"what the block of an s///e declares, and keys of several":   "use feature 'multidimensional'; my $q = 1; my $s = 'b'; $s =~ s{b}{my $q = undef; 'z'}e; my %h = (2 => 1); $h{1, 2} = []; my $a = $h{2}; my $b = 1; eval { require($b = \"strict.pm\") };\n#: $q  Int\n#: $a  Undef | Int | ArrayRef\n#: $b  Str",
		"an overload whose name is worked out":                       "package Q { sub new { bless [], $_[0] } use overload +($ENV{HOME} ? 'bool' : 'other') => sub { $_[0] = !!0; 1 } } my $x = Q->new || 1;\n#: $x  Scalar",
		"the variable that a block gives code of a module":           "package O; use overload '\"\"' => sub { $_[0] = []; \"o\" }, bool => sub { $_[0] = {}; 1 }; package main; my $n = sub { bless sub { }, \"O\" };\nuse List::Util 'first'; my $e = $n->(); my $g = first { $e } 1, 2;\n#: $e  Scalar",
		"a question of code dies of what is none":                    "my $f = {}; my $a = eval { exists &$f } // 'no'; my $b = eval { defined &$f } // 'no'; my $c = eval { defined $f->&* } // []; my $u; my $d = eval { defined((&$u)) };\n#: $a  Str | False\n#: $b  Str | False\n#: $c  True | False | ArrayRef\n#: $d  Undef | True | False",
		"can with an old name of a class before it":                  "package B; our @ISA = 'C'; package C; sub m { 7 } package A; sub new { bless [] } package main; my $o = A->new; my $x = $o->can(\"B'm\") ? [] : 1;\n#: $x  Int | ArrayRef",
		"a test of a file after one that is chosen":                  "package A; use overload '-X' => sub { [] }; package main; my $o = bless [], 'A'; my $x = -d (0 || -r $o); my $y = -d (1 ? -r $o : 1);\n#: $x  Undef | Str | False | DualVar | Glob | ArrayRef\n#: $y  Undef | Str | False | DualVar | Glob | ArrayRef",
		"the second of two joins assigns":                            "package A; sub c { bless [], 'A' } use overload '.=' => sub { [] }, '=' => sub { {} }, '.' => sub { c() }, '\"\"' => sub { 'z' }; package main; my $o = bless [], 'A'; my $p = 'p'; my $x = $o . 'b' . $o; my $y = \"$o$p$p\"; my $z = (1 && $o . $p) . $p;\n#: $x  ArrayRef | Blessed[Ref[Array]]\n#: $y  Str | ArrayRef | Blessed[Ref[Array]]\n#: $z  ArrayRef | Blessed[Ref[Array]]",
		"a string of two joins that is assigned":                     "package A; use overload '.' => sub { bless [], 'A' }, '\"\"' => sub { 'z' }; package main; my $o = bless [], 'A'; my ($x, $y); $x = \"a$o-b\"; $y = 'a' . $o . 'b';\n#: $x  Str | Blessed[Ref[Array]]\n#: $y  Blessed[Ref[Array]]",
		"joins that assign to nothing":                               "package A; sub c { bless [], 'A' } use overload '.=' => sub { [] }, '=' => sub { {} }, '.' => sub { c() }, '\"\"' => sub { 'z' }; package main; my $o = bless [], 'A'; my $p = 'p'; my $x = $p . ($o . $p); my $y = join '', $o, $p, $p; my $z = \"$o$p\";\n#: $x  Blessed[Ref[Array]]\n#: $y  Str\n#: $z  Blessed[Ref[Array]]",
		"a join that writes its copy":                                "my $h; package A; sub c { bless [], 'A' } use overload '.=' => sub { $h = $_[0]; 5 }, '=' => sub { bless {}, 'A' }, '.' => sub { our $k = c() }, '\"\"' => sub { 'z' }; package main; my $o = bless [], 'A'; my $x = $o . 'p' . 'q';\n#: $x  Int | Blessed[Ref[Array]]\n#: $h  Undef | Blessed[Ref[Array]] | Blessed[Ref[Hash]]",
		"BEGIN calls code in a hash":                                 "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { my %h = (c => R->can('in' . 'st')); $h{c}(1) } my $x = time;\n#: $x  Scalar",
		"BEGIN calls code in an array":                               "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { my @c = (R->can('in' . 'st')); $c[0](1) } my $x = time;\n#: $x  Scalar",
		"BEGIN calls code by an arrow and &*":                        "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { my $c = R->can('in' . 'st'); $c->&* } my $x = time;\n#: $x  Scalar",
		"BEGIN calls code by a glob":                                 "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { *x = R->can('in' . 'st'); x() } my $x = time;\n#: $x  Scalar",
		"BEGIN sorts by code":                                        "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { my $s = R->can('in' . 'st'); my @l = sort $s 1, 2 } my $x = time;\n#: $x  Scalar",
		"BEGIN warns to code":                                        "package R; sub inst { no strict 'refs'; *{\"main::\" . 'time'} = sub { [] }; 0 } package main; BEGIN { local $SIG{__WARN__} = R->can('in' . 'st'); warn 'a' } my $x = time;\n#: $x  Scalar",
		"BEGIN puts code from a variable in a glob":                  "package Z; BEGIN { my $c = sub { [] }; *main::time = $c } package main; my $x = time; my $y = length 'a';\n#: $x  Scalar\n#: $y  Int",
		"BEGIN writes a glob in parentheses":                         "package Z; BEGIN { (*main::time) = sub { [] } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN writes a glob by a reference":                         "package Z; BEGIN { my $g = \\*main::time; $$g = sub { [] } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN gives a sub the glob to write":                        "package Z; BEGIN { my $f = sub { my $r = $_[0]; $$r = sub { [] } }; $f->(\\*main::time) } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN writes a glob that a variable names":                  "package Z; BEGIN { no strict 'refs'; my $n = 'main::time'; (*$n) = sub { [] } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN writes a glob by an arrow":                            "package Z; BEGIN { no strict 'refs'; my $n = 'main::time'; $n->** = sub { [] } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN writes a glob by its own slot":                        "package Z; BEGIN { no strict 'refs'; my $n = 'main::time'; my $r = $n->*{GLOB}; $$r = sub { [] } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text that writes a glob":                       "package Z; BEGIN { eval '(*main::time) = sub { [] }' } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN only reads globs":                                     "BEGIN { no strict 'refs'; my $n = 'main::time'; my $z = ${*$n}{a}; $z = *$n{IO}; my $m = 2 *$ARGV[0]; } my $x = length 'a'; # *$n\n#: $x  Int",
		"BEGIN writes over a constant":                               "sub c :prototype() { 1 } BEGIN { package Z; my $g = \\*main::c; *$g = sub { [] } } my $x = c;\n#: $x  Scalar",
		"BEGIN gives a sub the glob itself":                          "package Z; BEGIN { my $f = sub { $_[0] = sub { [] } }; $f->(*main::time) } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN calls an import by its full name":                     "use Time::HiRes (); BEGIN { Time::HiRes::import('Time::HiRes', 'time') } my $x = time;\n#: $x  Scalar",
		"BEGIN calls the import that a can gives":                    "use Time::HiRes (); BEGIN { my %h = (a => Time::HiRes->can('import')); $h{a}('Time::HiRes', 'time') } my $x = time;\n#: $x  Scalar",
		"BEGIN calls what a can gives by a name in two":              "use Time::HiRes (); BEGIN { my %h = (a => Time::HiRes->can('imp' . 'ort')); $h{a}('Time::HiRes', 'time') } my $x = time;\n#: $x  Scalar",
		"ref is another sub":                                         "package Z; BEGIN { my $c = sub { 'A' }; *main::ref = $c } package B; sub new { bless [], shift } package main; my $p = B->new; my $x = 0; if (ref($p) eq 'A') { $x = [] }\n#: $x  Int | ArrayRef",
		"strings are objects with an eq":                             "package L; use overload 'eq' => sub { 1 }, '\"\"' => sub { 'B' }; package B; sub new { bless [], shift } package main; my $p = B->new; BEGIN { overload::constant(q => sub { bless [], L:: }) } my $x = 0; if (ref($p) eq \"A\") { $x = [] }\n#: $x  Scalar",
		"a warning goes to a variable":                               "my $b = 1; my $x; { local *STDERR; open(STDERR, '>', \\$b); $b = []; warn 'a'; $x = $b }\n#: $x  Scalar",
		"a warning goes to the handle of a variable":                 "my $b = 1; open(my $f, '+<', \\$b); { local *STDERR = $f; $b = []; warn 'a' } my $x = $b;\n#: $x  Scalar",
		"a loop over a part writes the whole elsewhere":              "my $q = 5; my $y = $q; my $z; for my $e (substr($q, 0, 1)) { for my $f ($e) { $f = 1 } } my $x = $q; for my $e (substr($q, 0, 1)) { $q = []; $z = $e }\n#: $x  Str\n#: $y  Int",
		"BEGIN imports in a text":                                    "BEGIN { eval \"use Time::HiRes qw(time); 1\" or warn \"no hires\" } my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text in parentheses":                           "BEGIN { eval('use Time::HiRes qw(time); 1') or warn } my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text that is in $_":                            "BEGIN { for ('use Time::HiRes qw(time); 1') { eval or warn } } my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text of the builtin's full name":               "BEGIN { CORE::eval('use Time::HiRes qw(time); 1') } my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text with the name of a glob in a variable":    "package Z; BEGIN { for my $n ('time') { eval \"*main::$n = sub { [] }; 1\" or die } } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text in two parts":                             "package Z; BEGIN { eval q(*main::).q(time = sub { [] }) } package main; my $x = time;\n#: $x  Scalar",
		"BEGIN runs a text with a glob by $_":                        "package Z; BEGIN { my $c = sub { [] }; eval \"*\\$_ = \\$c\" for \"main::length\" } package main; my $x = length 'a';\n#: $x  Scalar",
		"BEGIN runs a text that does nothing":                        "BEGIN { eval '1; $main::z = 2'; my %h = (eval => 1); my $y = $h{eval} } my $x = time;\n#: $x  Int",
		"BEGIN calls an export by its full name":                     "use Time::HiRes (); BEGIN { Exporter::export('Time::HiRes', 'main', 'time') } my $x = time;\n#: $x  Scalar",
		"BEGIN calls the export that a can gives":                    "use Time::HiRes (); BEGIN { Time::HiRes->can('export')->('Time::HiRes', 'main', 'time') } my $x = time;\n#: $x  Scalar",
		"BEGIN calls the export_to_level that a can gives":           "use Time::HiRes (); BEGIN { Time::HiRes->can('export_to_level')->('Time::HiRes', 0, 'x', 'time') } my $x = time;\n#: $x  Scalar",
		"BEGIN calls an import by a name in two":                     "use Time::HiRes (); BEGIN { \\&{\"Time::HiRes::im\".\"port\"}->('Time::HiRes', 'time') } my $x = time;\n#: $x  Scalar",
		"a sub in the place of exit comes back":                      "BEGIN { *CORE::GLOBAL::exit = sub { 1 } } use Test::More; my $x = 1; BAIL_OUT('a'); $x = [];\n#: $x  ArrayRef",
		"a sub in the place of die comes back":                       "BEGIN { *CORE::GLOBAL::die = sub { 1 } } use Carp; my $x = 1; croak('a'); $x = [];\n#: $x  ArrayRef",
		"an array made at an index leaves holes before it":           "my @r; my $i = @ARGV + 3; push @{$r[$i]}, 1; for my $c (@r) {\n#: $c  Undef | ArrayRef\n$c }",
		"a read that makes no array leaves none":                     "my @r = ([1]); my $i = @ARGV; my @l = @{$r[$i]}; for my $c (@r) {\n#: $c  ArrayRef\n$c }",
		"a sub that a text puts in the place of exit":                "BEGIN { no strict \"refs\"; *{\"CORE::GLOBAL::exit\"} = sub { 1 } } my $x = 1; if ($0) { $x = {}; exit(0) } my $y = $x;\n#: $y  Int | HashRef",
		"a sub that a loop puts in the place of die":                 "BEGIN { for (qw(die)) { *{\"CORE::GLOBAL::$_\"} = sub { 1 } } } my $x = 1; if ($0) { $x = {}; die(0) } my $y = $x;\n#: $y  Int | HashRef",
		"a sub that a loop puts in the place of die, for croak":      "BEGIN { for (qw(die)) { *{\"CORE::GLOBAL::$_\"} = sub { 1 } } } use Carp; my $x = 1; if ($0) { $x = {}; croak(0) } my $y = $x;\n#: $y  Int | HashRef",
		"an exit ends the path":                                      "my $x = 1; if ($0) { $x = {}; exit(0) } my $y = $x;\n#: $y  Int",
		"a string of undef is empty":                                 "my $x; my $y = \"$x\" ? 1 : {};\n#: $y  HashRef",
		"a croak ends the path":                                      "use Carp; my $x = 1; if (@ARGV) { $x = []; Carp::croak('a') } my $y = $x;\n#: $y  Int",
		"the main part writes a glob after the builtins":             "BEGIN { 1 } { package Z; no strict 'refs'; my $n = 'main::time'; *$n = sub { [] } } for (1, 2) { my $x = time;\n#: $x  Int\npackage Z; no strict 'refs'; my $n = 'main::time'; (*$n) = sub { [] }; my $r = $n->*{GLOB}; $$r = sub { [] } }",
		"the main part runs a text after the builtins":               "BEGIN { 1 } our $VERSION = '1.0'; $VERSION = eval $VERSION; package Foo { eval \"*main::time = sub { [] }; $_\" for 1 } my $x = time;\n#: $x  Int",
		"a text of the main part has its own builtins":               "BEGIN { 1 } { package Z; no strict 'refs'; my $n = 'main::time'; *$n = sub { [] } } my $x = eval 'my $t = time; $t';\n#: $x  Scalar",
		"BEGIN calls a sub in a block of the main part":              "package Foo { { sub f { no strict 'refs'; my $n = 'main::time'; *$n = sub { [] } } } } BEGIN { Foo::f() } my $x = time;\n#: $x  Scalar",
		"BEGIN calls a sub whose signature writes a glob":            "use v5.36; sub f ($c = do { no strict 'refs'; my $n = 'main::time'; *$n = sub { [] } }) { } BEGIN { f() } my $x = time;\n#: $x  Scalar",
		"a handler of attributes calls an anonymous sub":             "my $g; BEGIN { 1 } sub MODIFY_CODE_ATTRIBUTES { $_[1]->(); () } my $f = sub : Now { no strict 'refs'; my $n = 'main::time'; *$n = sub { [] } }; my $x = time;\n#: $x  Scalar",
		"BEGIN makes an object whose field writes a glob":            "use v5.38; no warnings; use feature 'class'; class F { field $e = do { no strict 'refs'; my $n = 'main::time'; *$n = sub { [] }; 1 }; } BEGIN { F->new } package main; my $x = time;\n#: $x  Scalar",
		"the arguments of a use write a glob beside a BEGIN":         "BEGIN { 1 } use lib do { my $n = 'main::time'; no strict 'refs'; *$n = sub { [] }; () }; my $x = time;\n#: $x  Scalar",
		"BEGIN writes a format that writes a glob":                   "format F =\n@<<\ndo { my $n = 'main::time'; *$n = sub { [] }; 1 }\n.\nBEGIN { open my $h, '>', '/dev/null'; my $o = select $h; $~ = 'F'; write; select $o }\nmy $x = time;\n#: $x  Scalar",
		"an open for writing empties its variable":                   "my $b = []; open(my $f, '>', \\$b); my $x = $b; my $c = []; open(my $g, '<', \\$c); my $y = $c; my $p = '/dev/null'; open(my $h, '>', $p) or die;\n#: $x  Scalar\n#: $y  ArrayRef\n#: $h  GlobRef",
		"a conversion in a file with code in a pattern":              "package O; use overload '\"\"' => sub { $_[0] = []; 'o' }; package main; my $z = 'b' =~ /b(?{ 1 })/; my $o = bless {}, 'O'; $z = 'a' =~ $o;\n#: $o  ArrayRef | Blessed[Ref[Hash]]",
		"what one call or death leaves":                              "my $x = 1; sub f { $x = []; my $y = $_[0]; 1;\n#: $y  Undef | Int | ArrayRef\n} f($x); my $u = 1; sub g { $_[0] = []; die } eval { g($u) }; my $w = $u; package O { use overload '=' => sub { bless [], 'Q' }, '++' => sub { die } } my $o = bless {}, 'O'; my $p = $o; eval { $p++ };\n#: $w  Int | ArrayRef\n#: $p  Blessed[Ref[Array]] | Blessed[Ref[Hash]]\n#: $o  Blessed[Ref[Hash]]",
		"a handler gets the one of a list":                           "sub e { return } my ($a, $b); { local $SIG{__WARN__} = sub { $a = ref $_[0] ? 1 : [] }; warn e(), [] }\n#: $a  Undef | Int | ArrayRef",
		"a sub by its full name":                                     "sub g { 1 } package P { sub g { [] } sub F::g { {} } my $x = ::g(); my $y = main::F::g(); my $z = g();\n#: $x  Int\n#: $y  HashRef\n#: $z  ArrayRef\n}",
	})
}
