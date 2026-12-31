// ABOUTME: Tests of what perl calls by itself: DESTROY, AUTOLOAD, the handlers in %SIG, and the class of a tied scalar.
// ABOUTME: With PVM_FLOW_PERL set, each program runs on perl too.

package flow

import (
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

func TestCallsOfPerl(t *testing.T) {
	holds(t, map[string]string{
		"DESTROY has the object":                   "my $x = 1;\npackage Q { sub DESTROY { $x = $_[0] } }\n{ my $q = bless [], \"Q\"; }\n#: $x  Undef | Int | Blessed[Ref[Array]]",
		"what DESTROY writes is seen after a test": "our $g = [];\nsub Q::DESTROY { $g = 1.5 }\nmy $o = bless [], \"Q\";\nmy $x = 1;\nif (ref $g) { $o = 1; $x = $g }\n#: $x  Num | ArrayRef",
		"the DESTROY of a class above":             "my $x = 1;\nsub R::DESTROY { $x = $_[0] }\n{ my $q = bless [], \"Q\"; @Q::ISA = \"R\"; }\n#: $x  Undef | Int | Blessed[Ref[Array]]",
		"the DESTROY of a qr":                      "my $x = 1;\nsub Regexp::DESTROY { $x = $_[0] }\n{ my $q = qr/a$$/; }\n#: $x  Undef | Int | Blessed[Ref]",
		"the DESTROY of UNIVERSAL":                 "my $x = 1;\nsub UNIVERSAL::DESTROY { $x = $_[0] }\n{ my $q = qr/a$$/; }\n#: $x  Scalar",
		"the DESTROY of a handle":                  "my $x = 1;\nsub IO::File::DESTROY { $x = $_[0] }\n{ open my $f, \"<\", \"/dev/null\"; }\n#: $x  Scalar",
		"a class that perl has":                    "my $x = 1;\npackage version { sub DESTROY { $x = $_[0] } }\nmy $y = 1;\n{ my $q = version->new(\"1.2\"); $y = \"$q\"; }\n#: $x  Scalar\n#: $y  Str",
		"AUTOLOAD in place of DESTROY":             "my $x = 1;\npackage Q { sub AUTOLOAD { $x = $_[0] } }\n{ my $q = bless [], \"Q\"; }\n#: $x  Undef | Int | Blessed[Ref[Array]]",
		"the DESTROY of a class":                   "my $x = 1;\nuse feature \"class\"; no warnings;\nclass Q { method DESTROY { $x = $self } }\n{ my $q = Q->new; }\n#: $x  Int | Object",
		"a warn handler has the message":           "my $x = 1;\n$SIG{__WARN__} = sub { $x = $_[0] };\nwarn \"a\";\n#: $x  Undef | Str",
		"a warn handler has the object":            "my $x = 1;\n$SIG{__WARN__} = sub { $x = $_[0] };\nwarn {};\n#: $x  Undef | Str | HashRef",
		"a warn of $@":                             "my $x = 1;\n$SIG{__WARN__} = sub { $x = $_[0] };\neval { die [] };\nwarn;\n#: $x  Scalar",
		"a die handler has the object":             "my $x = 1;\n$SIG{__DIE__} = sub { $x = $_[0] };\neval { die [] };\n#: $x  Undef | Str | ArrayRef",
		"a die handler has the message of perl":    "my $x = 1;\n$SIG{__DIE__} = sub { $x = [$_[0]] };\nmy $z = 0;\neval { $z = 1 % $z };\n$x = $x->[0];\n#: $x  Undef | Str | ArrayRef",
		"a signal handler has the name":            "my $x = 1.5;\n$SIG{USR1} = sub { $x = [@_] };\nkill USR1 => $$;\nmy $y = ref $x ? $x->[0] : 1;\n#: $x  Num | ArrayRef\n#: $y  Undef | Str",
		"a handler by its name":                    "my $x = 1;\nsub on { $x = $_[0] }\n$SIG{__WARN__} = \"main::on\";\nwarn \"a\";\n#: $x  Scalar",
		"handlers in a list":                       "my $x = 1;\n%SIG = (%SIG, __WARN__ => sub { $x = {} });\nwarn \"a\";\n#: $x  Int | HashRef",
		"a tied scalar":                            "package S { sub TIESCALAR { my ($c, $v) = @_; bless [], $c } sub FETCH { return @ARGV ? 1.5 : [] } sub STORE { } }\ntie my $t, \"S\", 1;\nmy $x = $t;\n#: $x  Undef | Num | ArrayRef | Blessed[Ref[Array]]",
		"STORE has the value":                      "my $x = 1;\npackage S { sub TIESCALAR { bless [] } sub FETCH { return 1 } sub STORE { $x = $_[1] } }\ntie my $t, \"S\";\n$t = {};\n#: $x  Undef | Int | HashRef | Blessed[Ref[Array]]",
		"UNTIE is called":                          "my $x = [];\npackage S { sub TIESCALAR { bless [] } sub FETCH { return 1 } sub UNTIE { $x = $_[1] } }\ntie my $t, \"S\";\nuntie $t;\n#: $x  Undef | Int | ArrayRef | Blessed[Ref[Array]]",
		"a tied scalar after a test":               "my $n = 0;\npackage S { sub TIESCALAR { bless [] } sub FETCH { return $n++ % 2 ? {} : 1.5 } }\ntie my $t, \"S\";\nmy $x = \"a\";\n$x = $t unless ref $t;\n$x = $t || 1;\n#: $x  Num | HashRef",
		"a tied scalar that is undef after a test": "my $n = 0;\npackage S { sub TIESCALAR { bless [] } sub FETCH { return $n++ % 2 ? undef : [] } }\ntie my $t, \"S\";\nmy $x = $t || 1;\n#: $x  Undef | Int | ArrayRef",
		"what is written by tied":                  "package S { sub TIESCALAR { bless [1] } sub FETCH { return $_[0][0] } }\ntie my $t, \"S\";\n(tied $t)->[0] = {};\nmy $x = $t;\n#: $x  Scalar",
		"a tied element":                           "package S { sub TIESCALAR { bless [] } sub FETCH { return [] } }\nmy @a = (1);\nfor my $e (@a) { tie $e, \"S\"; }\nmy $x = $a[0];\n#: $x  Scalar",
		"another name of a tied scalar":            "package S { sub TIESCALAR { bless [] } sub FETCH { return [] } }\nmy $s = 1;\nmy $x = 1;\nfor my $e ($s) { tie $s, \"S\"; $x = $e; }\n#: $x  Scalar",
		"a scalar that is a handle":                "package S { sub TIEHANDLE { bless [] } sub READLINE { return [] } }\nmy $h = *STDIN;\ntie $h, \"S\";\nmy $x = <$h>;\n#: $x  Scalar",
		"the object of a tied scalar":              "my $x = 1;\npackage S { sub TIESCALAR { bless [] } sub FETCH { return [] } }\ntie my $t, \"S\";\n$x = tied $t;\n(tied $t)->[0] = {};\nmy $y = (tied $t)->[0];\n#: $x  Scalar\n#: $y  Scalar",
	})
}

// TestKeptBetweenRounds: a function in C may run a sub again and again without leaving it, and then a `my` that is given
// nothing has what the last round left. A sub of the file that takes a block leaves it each time, as sort does.
func TestKeptBetweenRounds(t *testing.T) {
	const body = "{ my $d; $x = $d if defined $d; $d = []; 0 }"
	tests := map[string]string{
		"first":               "use List::Util 'first'; my $x; first " + body + " 1..3;\n#: $x  Undef | ArrayRef",
		"any, in a list":      "use List::Util 'any'; my $x; any { my ($d); $x = $d if defined $d; $d = []; 0 } 1..3;\n#: $x  Undef | ArrayRef",
		"reduce":              "use List::Util 'reduce'; my $x; my $r = reduce " + body + " 1..3;\n#: $x  Undef | ArrayRef",
		"pairmap":             "use List::Util 'pairmap'; my $x; my @r = pairmap " + body + " 1..6;\n#: $x  Undef | ArrayRef",
		"an array":            "use List::Util 'first'; my $x; first { my @d; $x = $d[0] if @d; @d = ([]); 0 } 1..3;\n#: $x  Undef | ArrayRef",
		"a hash":              "use List::Util 'first'; my $x; first { my %d; $x = $d{a} if %d; $d{a} = []; 0 } 1..3;\n#: $x  Undef | ArrayRef",
		"by its full name":    "use List::Util; my $x; List::Util::first(sub " + body + ", 1..3);\n#: $x  Undef | ArrayRef",
		"by a reference":      "use List::Util; my $x; my $f = \\&List::Util::first; $f->(sub " + body + ", 1..3);\n#: $x  Undef | ArrayRef",
		"by can":              "use List::Util; my $x; List::Util->can('first')->(sub " + body + ", 1..3);\n#: $x  Undef | ArrayRef",
		"one of two":          "use List::Util 'first'; my $x; &first(@ARGV < 9 ? sub " + body + " : sub { 0 }, 1..3);\n#: $x  Undef | ArrayRef",
		"in a block of it":    "use List::Util 'first'; my $x; first { if ($_) " + strings.Replace(body, "; 0", "", 1) + " 0 } 1..3;\n#: $x  Undef | ArrayRef",
		"a block of the file": "sub fr :prototype(&@) { my $c = shift; for (@_) { my $r = $c->(); return $r if $r } 0 } my $x; fr " + body + " 1..3;\n#: $x  Undef",
		"sort":                "my $x; my @l = sort " + body + " 1..3;\n#: $x  Undef",
		"one with a value":    "use List::Util 'first'; my $x; first { my $d = 1; $x = $d; $d = []; 0 } 1..3;\n#: $x  Undef | Int",
	}
	holds(t, tests)
	const from = "use strict; use List::Util 'first'; my ($x, @s); first { my $d; "
	for src, want := range map[string]string{
		from + "$x = $d + 1; $d = 5; 0 } 1..3;":                                                    "error", // the first round reads nothing
		from + "{ $x = $d + 1 } $d = 5; return 0 if $_; 0 } 1..3;":                                 "error",
		from + "$_ || die; $x = $d + 1; $d = 5; 0 } 1..3;":                                         "error", // and a round that dies has none after it
		from + "my @d; $x = $d[0] + 1; @d = (1); 0 } 1..3;":                                        "error",
		from + "if ($_ > 1) { $x = $d + 1 } $d = 5; 0 } 1..3;":                                     "info", // a round that comes by it may be the second
		from + "if ($_ < 2) { $d = 1; return 0 } $x = $d + 1; 0 } 1..3;":                           "info",
		from + "eval { die if $_ < 2; $x = $d + 1 }; $d = 1; 0 } 1..3;":                            "info",
		from + "eval { foo(); $x = $d + 1 }; $d = 1; 0 } 1..3; sub foo { 1 }":                      "info",
		from + "my $n = 1; eval { my $m = $n; $x = @$d }; $d = []; 0 } 1..3;":                      "error",
		from + "my $e = $_ > 1 ? [] : undef; eval { my @l = @$e; $x = $d + 1 }; $d = 1; 0 } 1..3;": "infoinfo", // of $e too
		"use strict; use List::Util 'first'; package T { my $n; sub TIESCALAR { bless [] } sub FETCH { $n++ or die; 7 } } my $x; tie my $t, 'T'; first { my $d; " +
			"eval { my $m = $t; $x = $d + 1 }; $d = 5; 0 } 1..3;": "info", // the FETCH may end the eval
		from + "eval { my @l = @$d }; $d = []; 0 } 1..3;":                             "error", // that is what ends the eval
		from + "eval { $x = @$d }; $d = []; 0 } 1..3;":                                "error",
		from + "eval { if ($_ > 1) { $x = $d + 1 } else { die } }; $d = 1; 0 } 1..3;": "info",
		from + "eval { eval { die }; $x = @$d }; $d = []; 0 } 1..3;":                  "error",
		from + "eval { my @l = sort @$d }; $d = []; 0 } 1..3;":                        "error",
		from + "for (1, 2) { $x = $d + 1; $d = 5 } 0 } 1..3;":                         "info",
		from + "$d = 5 if $_ > 1; $x = $d + 1; $d = 5; 0 } 1..3;":                     "info",
		from + "if (defined $d) { $x = $d + 1 } $d = 1; 0 } 1..3;":                    "",
		from + "if ($d) { $x = $d + 1 } $d = 1; 0 } 1..3;":                            "",
		from + "$x = $d + 1 if defined $d; $d = 1; 0 } 1..3;":                         "",
		from + "unless (defined $d) { $d = 1; return 0 } $x = $d + 1; 0 } 1..3;":      "",
		from + "defined $d or die; $x = $d + 1; $d = 1; 0 } 1..3;":                    "",
		from + "push @s, sub { $d = 1 }; defined $d or die; $x = $d + 1; 0 } 1..3;":   "",
		from + "$x = ref $d ? $$d : 0; $d = \\1; 0 } 1..3;":                           "",
		from + "$x = defined $d ? $d + 1 : 0; $d = 1; 0 } 1..3;":                      "",
	} {
		a, err := Analyze("x.pl", []byte(src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		said := ""
		for _, d := range a.Diagnostics {
			said += d.Severity.String()
		}
		if said != want {
			t.Errorf("%s: %v, want %q", src, a.Diagnostics, want)
		}
	}
}
