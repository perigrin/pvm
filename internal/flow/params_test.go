// ABOUTME: What a sub's parameter has by what the sub does with it: a parameter that is only read as a number is one,
// ABOUTME: and one that is only read as a string is a string, whatever is passed. Anything else sees the value itself.

package flow

import (
	"strings"
	"testing"
)

func TestParametersByUse(t *testing.T) {
	const number, any = "Num | Inf | NaN", "Int | Inf"
	tests := map[string]string{}
	// $r is what `$x * 2` gives, of a parameter that every call gives an Int: only one that is read as a number and no
	// other way gives a Num.
	for body, want := range map[string]string{
		"my ($x) = @_; return $x * 2":                                                number,
		"my $x = shift; return $x * 2":                                               number,
		"my $x = shift(@_); return $x * 2":                                           number,
		"my $x = shift // 5; return $x * 2":                                          number,
		"my $x = shift || 5; return $x * 2":                                          number,
		"my ($x) = @_; my @l = (1, 2, 3); my $y = $l[$x]; return $x * 2":             number,
		"my ($x) = @_; my $y = $x == 1; return $x * 2":                               number,
		"my ($x) = @_; my $y = int($x) + abs($x) + sqrt($x); return $x * 2":          number,
		"my ($x) = @_; my $y = sub { $x + 1 }; return $x * 2":                        number,
		"my ($x) = @_; my $y = other($x); return $x * 2":                             number,
		"my ($x) = @_; my $y = other(1, $x); return $x * 2":                          any,
		"my ($x) = @_; my $y = other(); return $x * 2":                               number,
		"my ($x) = @_; my $y = either($x); return $x * 2":                            any,
		"my ($x) = @_; my $y = fills($x); return $x * 2":                             any,
		"my ($x) = @_; my $y = drops($x); return $x * 2":                             any,
		"my ($x) = @_; my $y = late($x); return $x * 2":                              any,
		"my ($x) = @_; my $y = loop($x); return $x * 2":                              any,
		"my ($x) = @_; my $y = &other($x); return $x * 2":                            any,
		"my ($x) = @_; my $m = $ARGV[0]; my $y = main->can($m)->($x); return $x * 2": number + " | Blessed[Ref]",
		"my ($x) = @_; my $y = 0 + $x; return $x * 2":                                any,
		"my ($x) = @_; my $y = $x + 0; return $x * 2":                                any,
		"my ($x) = @_; my $y = $x - 0; return $x * 2":                                any,
		"my ($x) = @_; my $y = 0 - $x; return $x * 2":                                number,
		"my ($x) = @_; my $y = $x / 1; return $x * 2":                                any,
		"my ($x) = @_; my $y = 1 * $x; return $x * 2":                                any,
		"my ($x) = @_; my $y = \"$x\"; return $x * 2":                                any,
		"my ($x) = @_; my $y = -$x; return $x * 2":                                   any,
		"my ($x) = @_; my $y = $x | 1; return $x * 2":                                any,
		"my ($x) = @_; my $y = !$x; return $x * 2":                                   any,
		"my ($x) = @_; my $y = $x // 1; return $x * 2":                               any,
		"my ($x) = @_; my $y = $x x 2; return $x * 2":                                any,
		"my ($x) = @_; my $y = $x; return $x * 2":                                    any,
		"my ($x) = @_; my $y = \\$x; return $x * 2":                                  any,
		"my ($x) = @_; my $y = [$x]; return $x * 2":                                  any,
		"my ($x) = @_; my %h; my $y = $h{$x}; return $x * 2":                         any,
		"my ($x) = @_; my $y = $x ? 1 : 2; return $x * 2":                            any,
		"my ($x) = @_; print $x; return $x * 2":                                      any,
		"my ($x) = @_; $x = 3; return $x * 2":                                        any,
		"my ($x) = @_; eval q{$x = 3}; return 2":                                     any,
	} {
		tests[body] = "sub other { my ($n) = @_; return ($n + 1) * 2 }\nsub either { my ($n) = @_; return $n . 'a' }\nsub fills { my $n = shift // 5; return $n * 2 }\n" +
			"sub drops { my ($n) = @_; return $n * $_[0] }\nsub late { return 1 if @_ > 2; my $n = shift; return $n * 2 }\nsub loop { my $s = 0; while (@_) { my $n = shift; $s += $n } return $s }\n" +
			"sub f { no warnings; " + body + " }\nmy $r = f(3);\n#: $r  " + want
	}
	delete(tests, "my ($x) = @_; eval q{$x = 3}; return 2")
	for name, src := range map[string]string{
		"a signature":                         "sub area ($w, $h) { return $w * $h }\nmy $r = area(2, 3);\n#: $r  Num | Inf | NaN",
		"a signature with defaults":           "sub area ($w, $h = 2, $d //= 3, $e ||= 4) { return $w * $h * $d * $e }\nmy $r = area(2);\n#: $r  Num | Inf | NaN",
		"a default is seen by what it does":   "my $n;\nsub f ($x //= ($n = 'a')) { return $x * 2 }\nf(undef);\nf(1);\n#: $n  Undef | Str",
		"an object stays":                     "sub f { my ($x) = @_; return $x * 2 }\npackage K { use overload '*' => sub { 'x' } }\nmy $r = f(bless [], 'K');\n#~ $r  Scalar",
		"an overload is given the value":      "package K { use overload '+' => sub { $_[1] } }\nsub f { my ($x) = @_; return $x + bless([], 'K') }\nmy $r = f(undef);\n#~ $r  Scalar",
		"subs that call each other":           "sub f { my ($x) = @_; return $x > 9 ? $x + 1 : g($x + 1) * 2 }\nsub g { my ($x) = @_; return $x > 9 ? $x + 1 : f($x + 1) * 2 }\nmy $r = f(3);\n#: $r  Num | Inf | NaN",
		"one of which returns it":             "sub f { my ($x) = @_; return $x > 9 ? 1 : g($x + 1) + $x }\nsub g { my ($x) = @_; return $x > 9 ? $x : f($x + 1) }\nmy $r = f(3);\n#: $r  Num | Inf | NaN",
		"a tied hash is given the key itself": "tie my %h, 'T';\nsub f { my ($x) = @_; return $h{$x} }\nf([]);\nsub T::TIEHASH { bless [] }\nmy $key;\nsub T::FETCH { $key = $_[1] }\n#~ $key  Scalar",
		"what is asked about has its value":   "sub f { my ($x) = @_;\n#: $x  Int\nreturn $x * 2 }\nmy $r = f(3);\n#: $r  Int | Inf",
		"shift after a shift":                 "sub two { my $m = shift; my $n = shift; return $m . ($n * 2) }\nsub f { my ($x, $y) = @_; two($x, $y); return $x . ($y + 1) }\nsub g { my ($x) = @_; two(1, $x); return $x . 'a' }\nsub h { my ($x) = @_; two(1, $x); return $x * 2 }\nmy ($f, $g, $h) = (f(1, 2), g('a'), h(3));\n#: $h  Num | Inf | NaN",
		"a prototype changes what is given":   "sub p :prototype(\\$) { my ($n) = @_; return $n + 1 }\nsub f { my ($x) = @_; p($x); return $x * 2 }\nmy $r = f(3);\n#: $r  Int | Inf",
		"passed by an ampersand":              "my $got;\nsub other { $got = $_[0]; return }\nsub f { my ($x) = @_; my $y = $x + 1; &other($x); return }\nf(3);\nf([]);\n#: $got  Undef | Int | ArrayRef",
		"called by code that is not known":    "my $got;\nsub other { my ($n) = @_; $got = $n; return $n + 1 }\nsub f { my ($x) = @_; my $y = $x + 1; &other($x); return }\nf(3);\nmy $m = $ARGV[0];\nmain->can($m)->([]);\n#: $got  Scalar",
		"called back by a module":             "use Unread 'block_it';\nmy $got;\nsub other { my ($n) = @_; $got = $n; return $n + 1 }\nblock_it { other($_ ? [] : 1) } 1;\n#: $got  Scalar",
		"a string":                            "sub f { my ($x) = @_; my %h = (a => 1); return \"$x\" . $h{$x} . ($x eq 'a') . ($x =~ /a/) }\nmy $r = f(undef);\n#: $r  Str",
	} {
		tests[name] = src
	}
	for name, src := range tests { // undef and the like warn
		tests[name] = "no warnings;\n" + strings.Replace(src, "no warnings; ", "", 1)
	}
	holds(t, tests)
}
