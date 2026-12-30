// ABOUTME: Tests of what the keyword `class` declares: fields, `new`, ADJUST blocks, methods, and the accessors of fields.
// ABOUTME: With PVM_FLOW_PERL set, each program runs on perl too.

package flow

import "testing"

func TestClasses(t *testing.T) {
	const use = "use v5.40;\nuse feature 'class';\nno warnings;\n"
	tests := map[string]string{
		"the initialisers of all run first": "my $l = [];\nclass A { field $x = 1; ADJUST { $l = $self } method l { $l } }\nclass B :isa(A) { field $y = $l; method y { $y } }\nmy $y = B->new->y;\n#: $y  Undef | ArrayRef | Object\nmy $o = B->new;\n#: $o  Object",
		"ADJUST is given the object":        "my ($n, $s);\nclass A { ADJUST { $n = [@_]; $s = $self } }\nA->new;\nmy $e = $n->[0];\n#: $e  Undef\n#: $s  Undef | Object",
		"the last of two values":            "class A { field $x :param :reader; }\nmy $x = A->new(x => {}, x => [])->x;\n#: $x  ArrayRef",
		"an odd number of values":           "class A { field $x :param :reader = 1; }\nmy $x = A->new('x')->x;\n#: $x  Undef",
		"names that are not known":          "class A { field $x :param :reader = []; }\nmy $x = A->new(@ARGV)->x;\n#: $x  Undef | Str | ArrayRef",
		"names in a list":                   "class A { field $x :param :reader = 1; }\nmy @l = ('x', []);\nmy $x = A->new(@l)->x;\n#: $x  Str | ArrayRef",
		"names in a hash":                   "class A { field $x :param :reader = 1.5; }\nmy %h = (x => []);\nmy $x = A->new(%h)->x;\n#: $x  Num | ArrayRef",
		"a name of its own":                 "class A { field $x :param(size) :reader(get); }\nmy $x = A->new(size => [])->get;\n#: $x  ArrayRef",
		"a default in place of undef":       "class A { field $x :param :reader //= []; field $y :param :reader ||= {}; }\nmy $o = A->new(x => undef, y => 0);\nmy ($x, $y) = ($o->x, $o->y);\n#: $x  ArrayRef\n#: $y  Int | HashRef",
		"a default beside what is given":    "class A { field $x :param :reader //= []; field $y :param :reader ||= {}; }\nmy $o = A->new(x => 1, y => 'a');\nmy ($x, $y) = ($o->x, $o->y);\n#: $x  Int\n#: $y  Str | HashRef",
		"a field of the class above":        "class A { field $x :param = 1; method x { $x } }\nclass B :isa(A) { field $x = []; method y { $x } }\nmy $o = B->new(x => 1.5);\nmy ($x, $y) = ($o->x, $o->y);\n#: $x  Num\n#: $y  ArrayRef",
		"a list in a field":                 "class A { field @l :reader = (1, 'x'); field %h :reader = (a => []); field @n :reader; }\nmy $o = A->new;\nmy @l = $o->l;\n#~ $l[1]  Undef | Str\nmy $n = $o->l;\n#: $n  Int\nmy %h = $o->h;\n#~ $h{a}  Undef | Str | ArrayRef\nmy $c = $o->h;\n#: $c  Int\nmy $e = ($o->n)[0];\n#: $e  Undef",
		"a method takes its object":         "class A { method m { return scalar(@_) ? $_[0] : {} } method s ($x, $y = 1.5) { return $x } method d ($x, $y = 1.5) { return $y } }\nmy $o = A->new;\nmy ($x, $y, $z, $u) = ($o->m([]), $o->m, $o->s([]), $o->d(1));\n#: $x  Undef | ArrayRef | HashRef\n#: $y  Undef | ArrayRef | HashRef\n#: $z  ArrayRef\n#: $u  Num",
		"what @_ has beside a signature":    "class A { method m ($x) { return $_[0] } }\nmy $x = A->new->m([]);\n#: $x  ArrayRef | Object",
		"a method of another's object":      "class A { method m { return $self } }\nclass B { method n { return 1 } }\nmy $x = 1;\n$x = eval { A::m(B->new) };\n#: $x  Undef\n$x = eval { A::m(bless [], 'A2') };\n#: $x  Undef\n#: $x  Undef",
		"a method of no object":             "class A { method m { return $self } }\nmy $x = 1;\n$x = eval { A->m };\n#: $x  Undef",
		"$self may be written":              "class A { field $x = []; method m { $self = 3; return $self } method x { return $x } ADJUST { $self = 1 } }\nmy $o = A->new;\nmy $x = $o->m;\n#: $x  Int\n#: $o  Object\n$x = $o->x;\n#: $x  ArrayRef",
		"a sub in a field":                  "class A { field $n = 1; field $c = sub { $n = [] }; method go { $c->(); return $n } }\nmy $x = A->new->go;\n#: $x  Int | ArrayRef",
		"a method without a name":           "class A { field $n = []; method m { return method { return $n } } }\nmy $o = A->new;\nmy $m = $o->m;\nmy $x = $o->$m;\n#: $x  ArrayRef",
		"a method of its own":               "class A { field $n = []; my method p ($x) { return [$x, $n] } method m { return $self->&p({}) } }\nmy $x = A->new->m;\n#: $x  ArrayRef",
		"__CLASS__ in an initialiser":       "class A { sub D { return 1 } field $x :reader = __CLASS__->D; method c { return __CLASS__ } }\nclass B :isa(A) { sub D { return [] } }\nmy ($x, $y, $c) = (A->new->x, B->new->x, B->new->c);\n#: $x  Int | ArrayRef\n#: $y  Int | ArrayRef\n#: $c  Str",
		"what is not given in an accessor":  "class A { field $x :reader :param = 1; }\nmy $x = eval { A->new->x(1) };\n#: $x  Undef | Int",
		"new is a sub":                      "class A { field $x :param; method x { return $x } }\nmy $new = A->can('new');\nmy $o = 'zork'->$new(x => []);\n#: $o  Object\nmy $x = $o->x;\n#: $x  ArrayRef\nmy $p = $o->new(x => []);\n#: $p  Object",
		"new of its own beside it":          "class A { field $x :param; sub make { my $c = shift; return $c->new(x => $_[0]) } method x { return $x } }\nmy $x = A->make([])->x;\n#: $x  ArrayRef",
		"no bless into it, nor of one":      "class A { }\nmy $x = eval { bless {}, 'A' };\n#: $x  Undef | Blessed[Ref[Hash]]\nmy $o = A->new;\n$x = eval { bless $o, 'Z' };\n#: $x  Undef | Object\n#: $o  Object",
		"a class to the end of the block":   "{\nclass A;\nfield $x = [];\nmethod x { return $x }\n}\nclass B 1.25;\nfield $x = 1;\nmethod x { return $x }\npackage main;\nmy ($x, $y) = (A->new->x, B->new->x);\n#: $x  ArrayRef\n#: $y  Int",
		"a variable of the class":           "class A { my $count = 0; field $id = ++$count; my $last; ADJUST { $last = $self } method id { return $id } sub last { return $last } }\nmy $id = A->new->id;\n#: $id  Int | Inf\nmy $l = A->last;\n#: $l  Undef | Object",
		"a field written by a method":       "class A { field $x; method x { return $x } method set { $x = shift; return $self } }\nmy $o = A->new;\nmy $x = $o->x;\n#: $x  Undef | ArrayRef\nmy $y = $o->set([])->x;\n#: $y  Undef | ArrayRef",
		"a field by a reference":            "class A { field $x = 1; field @l = (1); method r { return \\$x } method l { return \\@l } method x { return $x } method e { return $l[0] } }\nmy $o = A->new;\n${ $o->r } = [];\n$o->l->[0] = {};\nmy ($x, $e) = ($o->x, $o->e);\n#: $x  Int | ArrayRef\n#~ $e  Undef | Int | HashRef",
		"a class above that is not seen":    "BEGIN { eval q{class Up { field $x :param = 1; ADJUST { $main::seen = $self } method x { return [] } method y { return $self->x } } 1} or die }\nour $seen;\nclass A :isa(Up) { field $z :param = 1; method z { return $z } }\nmy $o = A->new(x => 2, z => []);\nmy ($x, $z) = ($o->x, $o->z);\n#: $x  Scalar\n#: $z  Scalar\n#: $seen  Scalar",
		"what is given where DESTROY finds": "my $s = 1;\nsub no { die \"no\\n\" }\nclass A { field $x = []; field $y = main::no(); field $z = {}; method DESTROY { $s = $z } }\neval { A->new };\nmy $t = $s;\n#: $t  Undef | Int",
		"AUTOLOAD has the object":           "class A { our $AUTOLOAD; method AUTOLOAD { return $self } }\nmy $x = A->new->nope;\n#: $x  Object",
		"a method in a string":              "class A { field $x = 1; method set { eval '$x = []'; return $x } }\nmy $x = A->new->set;\n#~ $x  Scalar",
	}
	for name, src := range tests {
		tests[name] = use + src
	}
	holds(t, tests)
}
