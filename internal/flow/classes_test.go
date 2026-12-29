// ABOUTME: Tests of what a method call finds: the class an object has, what is over it, and what a test of them proves.
// ABOUTME: With PVM_FLOW_PERL set, each program runs on perl too.

package flow

import "testing"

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
		"above in the order of C3, or not":        above + "package Top { our @ISA; push @ISA, 'Other' if @ARGV }\npackage Wide { use mro 'c3'; use parent -norequire, 'Left', 'Right' }\nmy $x = Wide->new->m;\n#: $x  Int | ArrayRef | Blessed[Ref[Array]]",
		"no sub, unless a glob gives it one":      "package A { our $AUTOLOAD; sub m; sub AUTOLOAD { return [] } sub DESTROY { } BEGIN { no strict 'refs'; *{$ARGV[9]} = sub { return 1.5 } if $ARGV[9] } }\nmy $x = A->m;\n#: $x  Num | ArrayRef | Blessed[Ref[Array]]",
		"a lexical sub is no method":              "use feature 'signatures';\npackage A { my sub m { return 1 } sub n { return m() } }\nmy $x = eval { A->m };\n#: $x  Undef\nmy $y = A->n;\n#: $y  Int",
		"a method of a handle":                    "open my $fh, '<', $0;\nmy $x = $fh->fileno;\n#: $x  Undef | Int\nmy $l = $fh->getline;\n#: $l  Undef | Str\nmy $y = [];\n$fh->close;\n#: $y  ArrayRef\nmy $b;\nopen $fh, '<', $0;\n$fh->read($b, 3);\n#: $b  Undef | Str",
		"methods made in a loop":                  "package A { for my $n ('x', 'y') { no strict 'refs'; *{\"A::$n\"} = sub { return [] } } }\nmy $x = A->x;\n#: $x  ArrayRef",
		"a class that is not there":               "my $x = eval { Nowhere->new };\n#: $x  Undef | Blessed[Ref]\nmy $y = Nowhere->can('x');\n#: $y  Undef\nmy $z = Nowhere->import;\n#: $z  Undef",
		"above by another array":                  "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n\\@C::ISA = ['B'];\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"blessed where it may be again":           "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\nmy @o;\nfor my $c ('A', 'B') {\nmy $r = $o[0] // [];\nbless $r, $c;\npush @o, $r;\n}\nmy $x = $o[0]->m;\n#: $x  Int | ArrayRef",
		"above by another array, localised":       "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\nmy $x = 1;\n{ \\local @C::ISA = ['B']; $x = C->m }\n#: $x  Scalar",
		"above by the array of a glob":            "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n*C::ISA = ['B'];\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"above with another name for one of them": "use feature 'refaliasing';\nno warnings;\npackage A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = 'A' }\n\\$C::ISA[0] = \\'B';\nmy $x = C->m;\n#: $x  Int | ArrayRef",
	})
}

func TestOverloads(t *testing.T) {
	holds(t, map[string]string{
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
