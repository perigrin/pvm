// ABOUTME: Tests of what a method call finds: the class an object has, what is over it, and what a test of them proves.
// ABOUTME: With PVM_FLOW_PERL set, each program runs on perl too.

package flow

import "testing"

func TestMethods(t *testing.T) {
	const animals = "package Animal { sub new { my $class = shift; return bless {}, $class } sub eat { return 1 } }\n" +
		"package Dog { our @ISA = 'Animal'; sub bark { return [] } }\npackage Cat { our @ISA = 'Animal'; sub purr { return {} } sub eat { return ['fish'] } }\n"
	const above = "package Top { sub new { return bless [], shift } sub m { return 1 } }\npackage Left { use parent -norequire, 'Top' }\n" +
		"package Right { use parent -norequire, 'Top'; sub m { return [] } }\n"
	holds(t, map[string]string{
		"an inherited constructor":            animals + "package main;\nmy ($d, $c) = (Dog->new, Cat->new);\nmy ($x, $y) = ($d->eat, $c->eat);\n#: $x  Int\n#: $y  ArrayRef\nmy $z = eval { $d->purr };\n#: $z  Undef",
		"one of two classes":                  animals + "package main;\nmy $p = @ARGV ? Dog->new : Cat->new;\nmy $x = $p->eat;\n#: $x  Int | ArrayRef\nif ($p->can('bark')) {\nmy $y = $p->eat;\n#: $y  Int\n} else {\nmy $y = $p->eat;\n#: $y  ArrayRef\n}",
		"a class in a variable":               animals + "package main;\nmy $class = 'Dog';\nmy $x = $class->new->bark;\n#: $x  ArrayRef\n$class = 'Cat';\n$x = $class->new->purr;\n#: $x  HashRef",
		"isa of what is above":                animals + "package main;\nmy $p = @ARGV ? Dog->new : bless [], 'main';\nsub main::eat { return {} }\nif ($p isa Animal) {\nmy $x = $p->eat;\n#: $x  Int\n} else {\nmy $x = $p->eat;\n#: $x  Int | HashRef\n}\nif (ref $p ne 'Dog') {\nmy $x = $p->eat;\n#: $x  HashRef\n}",
		"isa is a method":                     animals + "package main;\nmy $p = @ARGV ? Dog->new : bless [], 'main';\nsub main::eat { return {} }\nif (!$p->isa('Animal')) {\nmy $x = $p->eat;\n#: $x  Int | HashRef\n}\nfor my $n ('Dog', 'Cat') {\nmy $x = $n->isa('Dog') ? $n->new->eat : {};\n#: $x  Int | HashRef\n}",
		"an object is a hash":                 "my $o = bless {}, 'Dog';\nmy $x = 1;\nif ($o isa HASH) { $x = [] }\n#: $x  Int | ArrayRef\nmy $y = 1;\nif ($o->isa('HASH')) { $y = [] }\n#: $y  Int | ArrayRef",
		"blessed again":                       "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\nmy $o = bless {}, 'A';\nmy $x = $o->m;\n#: $x  Int | ArrayRef\nbless $o, 'B';\nmy $y = $o->m;\n#~ $y  Int | ArrayRef",
		"ref or class":                        "package A { sub new { my $class = shift; return bless {}, ref($class) || $class } sub m { return 1 } }\npackage B { our @ISA = 'A'; sub m { return [] } }\nmy $x = B->new->new->m;\n#: $x  ArrayRef",
		"SUPER in a constructor":              "package A { sub new { my ($class) = @_; my $self = bless {}, $class; return $self } }\npackage B { our @ISA = 'A'; sub new { my ($class) = @_; my $self = $class->SUPER::new; $self->{n} = 1; return $self } sub m { return [] } }\nmy $x = B->new->m;\n#: $x  ArrayRef",
		"the order of C3":                     above + "package Both { use mro 'c3'; use parent -norequire, 'Left', 'Right'; sub n { my $self = shift; return $self->SUPER::m } }\npackage Deep { use parent -norequire, 'Left', 'Right' }\nmy ($x, $y, $z) = (Both->new->m, Deep->new->m, Both->new->n);\n#: $x  ArrayRef\n#: $y  Int\n#: $z  ArrayRef",
		"next::method":                        above + "package Both { use mro 'c3'; use parent -norequire, 'Left', 'Right'; sub m { my $self = shift; return $self->next::method } sub o { my $self = shift; return $self->maybe::next::method } sub p { return $_[0]->next::can } }\nmy ($x, $y, $z) = (Both->new->m, scalar(Both->new->o), Both->new->p);\n#: $x  ArrayRef\n#: $y  Undef\n#: $z  Undef",
		"a method of a class by its name":     above + "package Kid { use parent -norequire, 'Right'; sub m { return 'x' } }\nmy $k = Kid->new;\nmy ($x, $y) = ($k->Top::m, $k->Right::m);\n#: $x  Int\n#: $y  ArrayRef",
		"AUTOLOAD stands in":                  "package A { our $AUTOLOAD; sub new { return bless {}, shift } sub AUTOLOAD { return [] } sub DESTROY { } sub m { return 1 } }\nmy ($x, $y) = (A->new->m, A->new->n);\n#: $x  Int | ArrayRef\n#: $y  ArrayRef",
		"what is above is written as it runs": "package A { sub new { return bless {}, shift } sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nmy $c = C->new;\nmy $x = $c->m;\n#~ $x  Int | ArrayRef\n@C::ISA = ('B');\nmy $y = $c->m;\n#: $y  Int | ArrayRef\nmy $n = 0;\neval { C->new; $n = {} };\n#~ $n  Int | HashRef",
		"pushed to what is above":             "package A { sub new { return bless {}, shift } }\npackage B { sub m { return [] } }\npackage C { our @ISA; push @ISA, 'A', 'B' }\nmy $x = C->new->m;\n#: $x  ArrayRef",
		"above by a reference":                "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nmy $r = \\@C::ISA;\n$r->[0] = 'B';\nmy $x = C->m;\n#: $x  Int | ArrayRef",
		"a name that is worked out":           "package A { sub m { return 1 } sub n { return [] } }\nmy $x = 0;\nfor my $n ('m', 'n') { $x = A->$n }\n#: $x  Scalar",
		"code called as a method":             "package A { sub m { return $_[0] } }\nmy $code = sub { return [$_[0]] };\nmy $x = A->$code;\n#: $x  ArrayRef\nmy $y = undef->$code;\n#: $y  ArrayRef\nmy $can = A->can('m');\nmy $z = 5->$can;\n#: $z  Int",
		"can finds none":                      "package A { sub m { return 1 } }\nmy ($x, $y) = (A->can('m'), A->can('n'));\n#: $x  CodeRef\n#: $y  Undef",
		"constants are methods":               "package A { use constant { ONE => 1, REF => [] }; use constant LIST => (1, 'x', {}); use constant NONE => () }\nmy ($x, $y) = (A->ONE, A->REF);\n#: $x  Int\n#: $y  ArrayRef\nmy $n = A->LIST;\n#~ $n  Undef | Int\nmy @l = A->LIST;\n#: $l[2]  HashRef\nmy $e = A->NONE;\n#~ $e  Undef | Int",
		"a method proves its object":          "package A { sub m { return 1 } }\npackage B { sub n { return 1 } }\nmy $o = @ARGV > 5 ? undef : @ARGV ? bless([], 'A') : bless({}, 'B');\neval { $o->n; };\nmy $p = @ARGV > 5 ? undef : @ARGV ? bless([], 'A') : bless({}, 'B');\n$p->n;\n#: $p  Blessed[Ref[Hash]]",
		"a method writes its object":          "package A { sub m { $_[0] = 5; return } }\nmy $o = bless [], 'A';\n$o->m;\n#: $o  Int | Blessed[Ref[Array]]",
		"a sub of UNIVERSAL":                  "sub UNIVERSAL::m { return [] }\npackage A { sub n { return 1 } }\nmy $x = A->m;\n#: $x  ArrayRef",
		"a sub of UNIVERSAL for all":          "sub UNIVERSAL::m { return [$_[0]] }\nmy ($x, $y) = (1e20->m, 5->m);\n#: $x  ArrayRef\n#: $y  ArrayRef\nmy $n = 1e20;\n$x = $n->m;\n#: $x  ArrayRef\n#: $n  Int\nmy $can = 5->can('m');\n#: $can  Undef | CodeRef\nmy $z = 1;\n$z = eval { (!!1)->m };\n#: $z  Undef | ArrayRef",
		"perl's methods on a number":          "my ($s, $i) = (!!1, 9**9**9);\nmy ($x, $y, $z) = ($s->can('m'), $i->isa('X'), $i->can('can'));\n#: $x  Undef\n#: $y  Undef | True | False\n#: $z  Undef | CodeRef\n#: $i  Inf",
		"above by a name that is worked out":  "package A { sub m { return 1 } }\npackage B { sub m { return [] } }\npackage C { our @ISA = ('A') }\nno strict 'refs';\npush @{'D::ISA'}, 'B';\nunshift @{'C::ISA'}, 'B';\nmy ($x, $y) = (C->m, eval { D->m });\n#: $x  Scalar\n#: $y  Scalar",
		"above in the order of C3, or not":    above + "package Top { our @ISA; push @ISA, 'Other' if @ARGV }\npackage Wide { use mro 'c3'; use parent -norequire, 'Left', 'Right' }\nmy $x = Wide->new->m;\n#: $x  Int | ArrayRef | Blessed[Ref[Array]]",
		"no sub, unless a glob gives it one":  "package A { our $AUTOLOAD; sub m; sub AUTOLOAD { return [] } sub DESTROY { } BEGIN { no strict 'refs'; *{$ARGV[9]} = sub { return 1.5 } if $ARGV[9] } }\nmy $x = A->m;\n#: $x  Num | ArrayRef | Blessed[Ref[Array]]",
		"a lexical sub is no method":          "use feature 'signatures';\npackage A { my sub m { return 1 } sub n { return m() } }\nmy $x = eval { A->m };\n#: $x  Undef\nmy $y = A->n;\n#: $y  Int",
		"a method of a handle":                "open my $fh, '<', $0;\nmy $x = $fh->fileno;\n#: $x  Undef | Int\nmy $l = $fh->getline;\n#: $l  Undef | Str\nmy $y = [];\n$fh->close;\n#: $y  ArrayRef\nmy $b;\nopen $fh, '<', $0;\n$fh->read($b, 3);\n#: $b  Undef | Str",
		"methods made in a loop":              "package A { for my $n ('x', 'y') { no strict 'refs'; *{\"A::$n\"} = sub { return [] } } }\nmy $x = A->x;\n#: $x  ArrayRef",
		"a class that is not there":           "my $x = eval { Nowhere->new };\n#: $x  Undef | Blessed[Ref]\nmy $y = Nowhere->can('x');\n#: $y  Undef\nmy $z = Nowhere->import;\n#: $z  Undef",
	})
}
