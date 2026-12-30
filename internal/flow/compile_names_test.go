// ABOUTME: Tests of what is reported of names as perl compiles: prototypes, strict, and names that nothing declares.
// ABOUTME: Each program was tried with perl 5.42.0, whose verdict is what is wanted unless a comment says otherwise.

package flow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// refuses checks the codes of the errors that perl gives of each program as it compiles it, strict's too, on inc.
func refuses(t *testing.T, inc load.INC, programs map[string]string) {
	t.Helper()
	for src, want := range programs {
		a, err := Analyze("program.pl", []byte(src), cache, inc)
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		var got []string
		for _, d := range slices.Concat(a.Diagnostics, a.Strict) {
			if d.Severity == source.Error && d.Code != source.CodeTypeMismatch && d.Code != source.CodeCoercionMismatch {
				got = append(got, d.Code)
			}
		}
		if got := strings.Join(got, " "); got != want {
			t.Errorf("%q: %q, want %q", src, got, want)
		}
	}
}

func TestCarriedOverNames(t *testing.T) {
	t.Run("what perl was recorded to refuse", func(t *testing.T) {
		for _, f := range recorded(t, "refusal_codes.txt", 3) {
			src, err := strconv.Unquote(f[1])
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimPrefix(f[0], "-")
			if strings.HasPrefix(src, "use POSIX qw") && want == "" {
				continue // perl compiles it, and it dies as it runs: "Usage: POSIX::abs(x)"
			}
			refuses(t, load.INC{}, map[string]string{src: want})
		}
	})
	t.Run("what perl was recorded to compile", func(t *testing.T) {
		for _, f := range recorded(t, "compiled_calls.txt", 1) {
			a, err := Analyze("program.pl", []byte(f[0]+"\n"), cache, load.INC{})
			if err != nil && strings.HasSuffix(f[0], "{1};") { // a hash to perl, and no program to the parse
				continue
			} else if err != nil {
				t.Fatal(err)
			}
			for _, d := range a.Diagnostics {
				if d.Severity == source.Error && d.Code != source.CodeArityMismatch && d.Code != source.CodeTypeMismatch && d.Code != source.CodeCoercionMismatch && d.Code != source.CodeValueCount {
					t.Errorf("%q: %v", f[0], d)
				}
			}
		}
	})
	t.Run("how many values an argument is", func(t *testing.T) {
		for _, f := range recorded(t, "flattened_args.txt", 2) {
			want := ""
			if f[0] == "1" { // of a sub that takes two
				want = "arity-mismatch"
			}
			refuses(t, load.INC{}, map[string]string{"use Test::More;\nsub two { (1, 2) }\n&is(" + f[1] + ");\n": want})
		}
	})
	t.Run("a builtin that is replaced", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"each();\n":                                                  "call_arity",
			"use subs 'each'; each();\n":                                 "",
			"use subs 'each'; CORE::each();\n":                           "call_arity",
			"each(); use subs 'each';\n":                                 "call_arity",
			"use NoSuchModule; each();\n":                                "",
			"use NoSuchModule; CORE::each();\n":                          "call_arity",
			"each(); use NoSuchModule;\n":                                "call_arity",
			"use Test::More; each();\n":                                  "call_arity",
			"BEGIN { *{\"CORE::GLOBAL::$ENV{N}\"} = sub {1} } each();\n": "",
			// lock is a weak keyword: any sub of its name is called in its place, and no other builtin's.
			"lock();\n":                                                            "call_arity",
			"sub lock {1} lock();\n":                                               "",
			"sub lock; lock();\n":                                                  "",
			"sub lock {1} CORE::lock();\n":                                         "call_arity",
			"package Q; sub lock {1} lock();\n":                                    "",
			"package Q; sub lock {1} package main; lock();\n":                      "call_arity",
			"package CORE::GLOBAL; use subs 'lc'; package main; lc(1, 2);\n":       "",
			"package CORE::GLOBAL; use subs 'lc'; package main; CORE::lc(1, 2);\n": "call_arity",
			"lc(1, 2); package CORE::GLOBAL; use subs 'lc';\n":                     "call_arity",
			// perl calls no constant or sub of the package in the builtin's place, only one it marks imported or CORE::GLOBAL's.
			"use constant log => 5; my $x = log * 3; $x = log -3;\n":                                             "",
			"use constant { ref => 2 }; my $s; $s = ref $s; $s = ref +{a => 1};\n":                               "",
			"use constant hex => 5; my $x = hex \"ff\";\n":                                                       "",
			"BEGIN { *CORE::GLOBAL::exit = sub ($) {1} } exit(1, 2);\n":                                          "call_arity",
			"BEGIN { *CORE::GLOBAL::exit = sub ($$) {1} } exit(1, 2);\n":                                         "",
			"sub exit ($) {1} BEGIN { *CORE::GLOBAL::exit = sub ($$) {1} } exit(1, 2);\n":                        "",
			"BEGIN { *CORE::GLOBAL::exit = sub ($) {1} } use subs 'exit'; sub exit ($$) {1} exit(1, 2);\n":       "",
			"BEGIN { *CORE::GLOBAL::exit = sub ($) {1}; package Q; *main::exit = \\&F::g } exit(1, 2);\n":        "",
			"package Q; BEGIN { *CORE::GLOBAL::sleep = sub (;$) {1} } package main; sleep 3; sleep; sleep(1);\n": "",
			// CORE::GLOBAL's is called past the package's own sub or constant, before it or after.
			"use constant caller => 5; BEGIN { *CORE::GLOBAL::caller = sub ($) {7} } my $x = caller 3;\n":         "",
			"use constant caller => 5; BEGIN { *CORE::GLOBAL::caller = sub ($) {7} } my $x = caller +{a => 1};\n": "",
			"use constant hex => 5; BEGIN { *CORE::GLOBAL::hex = sub ($) {7} } my $x = hex +{a => 1};\n":          "",
			"BEGIN { *CORE::GLOBAL::hex = sub ($$) {7} } sub hex ($) {1} my $x = hex 3, 4;\n":                     "",
			"BEGIN { *CORE::GLOBAL::hex = sub ($) {7} } sub hex ($$) {1} my $x = hex(3, 4);\n":                    "call_arity",
			"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = sub ($) {7} } my $s; my $x = lock $s;\n":       "",
			"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = \\&foo } $_ = 1;\n":                            "",
			"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = sub ($) {5} } package R; $_ = lock(1, 2);\n":   "call_arity",
			// glob parses as itself, and calls the sub in its place all the same.
			"use subs 'glob'; sub glob {1} my @x = glob undef;\n":              "",
			"use subs 'glob'; sub glob {1} my @x = glob(undef);\n":             "",
			"BEGIN { package Q; *main::glob = sub {1} } my @x = glob undef;\n": "",
			"BEGIN { *CORE::GLOBAL::glob = sub {1} } my @x = glob undef;\n":    "",
			// A lexical import ends with its block.
			"{ use builtin 'trim'; } trim(1, 2);\n":                 "",
			"{ use builtin 'trim'; trim(1, 2); }\n":                 "call_arity",
			"use builtin 'trim'; { 1 } { trim(1, 2); }\n":           "call_arity",
			"new Foo (do { use builtin 'trim'; trim(1, 2) }), 2;\n": "call_arity", // walked once for each reading
			"sub g { use builtin 'trim'; 1 } trim(1, 2);\n":         "",
			"package P { use builtin 'trim'; } trim(1, 2);\n":       "",
			"BEGIN { builtin->import('trim') } trim(1, 2);\n":       "call_arity",
			// perl has no error of count for these three, which a feature makes builtins too.
			"use Test::More; sub evalbytes {1} evalbytes(1, 2);\n":         "",
			"use Test::More; sub __SUB__ {1} __SUB__(1);\n":                "",
			"use Test::More; sub __CLASS__ {1} __CLASS__(1);\n":            "",
			"use feature 'fc'; my $x; fc($x, $x);\n":                       "call_arity",
			"use feature 'fc'; use Test::More; my $x; fc($x, $x);\n":       "",
			"use feature 'fc'; use Test::More; my $x; CORE::fc($x, $x);\n": "call_arity",
		})
	})
	t.Run("how many arguments there are", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"pipe(my ($r, $w));\n":       "",
			"pipe my ($r, $w) or die;\n": "",
			"link((1, 2));\n":            "",
			"rename qw(a b) or die;\n":   "",
			"rename(qw(a b));\n":         "",
			"symlink qw(a b);\n":         "",
			"atan2(+(1, 2));\n":          "",
			"pipe(local ($p, $q));\n":    "",
			"atan2(1 ? (1, 2) : 3);\n":   "",
			"rename(qw(a));\n":           "call_arity",
			"my @a; atan2(@a);\n":        "call_arity",
			"my $x; atan2(+$x);\n":       "call_arity",
			"atan2(1 ? 2 : 3);\n":        "call_arity",
			"localtime((1), 2);\n":       "call_arity",
			"localtime((1, 2), 2);\n":    "",
			"my $x; do($x, $x);\n":       "call_arity",
			"my $x; do($x);\n":           "",
			"my $x = do { 1, 2 };\n":     "",
			"my @a = grep { 1 } ();\n":   "",
			"not();\n":                   "",
			"CORE::not();\n":             "",
			"!();\n":                     "",
			"do();\n":                    "",
			"CORE::do();\n":              "",
			"do {};\n":                   "",
			"do \"f\";\n":                "",
			"my $x; not($x, $x);\n":      "",
			"each();\n":                  "call_arity",
			"getprotobynumber();\n":      "call_arity",
		})
	})
	t.Run("when every reading is contradicted", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"sub f($$) {} f(new Foo (1), 2);\n":               "",
			"sub f($$$) {} f(1, new Foo (1), 2);\n":           "",
			"sub f($$$) {} f(new Foo (1), new Bar (2), 3);\n": "",
			"sub f(\\$$) {} f(new Foo (1), 2);\n":             "",
			"sub f($$$) {} f(new Foo (1), 2);\n":              "call_arity",
			"sub f($$) {} f(new Foo 1, 2);\n":                 "call_arity",
			"sub f($) {} f(new Foo 1, 2);\n":                  "",
			"sub f($$) {} f(new Foo (1), 2, 3);\n":            "call_arity",
		})
	})
	t.Run("a prototype that may be a signature", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"sub f ($$) {1} f(1);\n":                                                                        "call_arity",
			"sub f ($$) {1} use Test::More; f(1);\n":                                                        "call_arity",
			"sub f ($) {1} use Test::More; f(1, 2);\n":                                                      "call_arity",
			"use Test::More; sub f :prototype($) {1} f(1, 2);\n":                                            "call_arity",
			"use Test::More; my sub f :prototype($) {1} f(1, 2);\n":                                         "call_arity",
			"my sub f ($) {1} f(1, 2);\n":                                                                   "call_arity",
			"use strict; use warnings; sub f ($) {1} f(1, 2);\n":                                            "call_arity",
			"use Test::More; sub f ($) {1} f(1, 2);\n":                                                      "",
			"use Test::More; sub f ($,$) {1} f(1);\n":                                                       "",
			"use Test::More; sub f ($=) {1} f();\n":                                                         "",
			"use Test::More; sub f ($,@) {1} f();\n":                                                        "",
			"use Test::More; my sub f ($) {1} f(1, 2);\n":                                                   "",
			"use Test::More; sub f (\\$) {1} f(1);\n":                                                       "",
			"use NoSuchModule -signatures; sub f ($) {1} f(1, 2);\n":                                        "",
			"use if $^X, feature => 'signatures'; sub f ($) {1} f(1, 2);\n":                                 "",
			"BEGIN { my $x = 'signatures'; require feature; feature->import($x) } sub f ($) {1} f(1, 2);\n": "",
			"BEGIN { $^H{feature_signatures} = 1; $^H |= 0x1c020000 } sub f ($) {1} f(1, 2);\n":             "",
			"use feature 'signatures'; sub f ($x) {1} f(1, 2);\n":                                           "arity-mismatch",
			// a block that is not read cannot undefine a lexical sub
			"my sub f ($) {1} BEGIN { foo() if 0 } f(1, 2);\n": "call_arity",
		})
	})
	t.Run("a scalar that can be written", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"sub f (\\$); my $x; f(\"a$x\");\n":                                   "ref_scalar_slot",
			"sub f (\\$); f(<<\"X\");\na\nX\n":                                    "ref_scalar_slot",
			"sub f (\\$); my $r; f($r->@*);\n":                                    "ref_scalar_slot",
			"sub f (\\$); my $r; f($r->%*);\n":                                    "ref_scalar_slot",
			"sub f (\\$); my $r; f($r->$*);\n":                                    "",
			"sub f (\\$); my $r; f($#$r);\n":                                      "",
			"sub f (\\$); f(undef);\n":                                            "",
			"sub f (\\$); f(my ($q));\n":                                          "",
			"sub f ($;\\$) {} f(1, 2);\n":                                         "ref_scalar_slot",
			"sub f ($;\\$) {} my $x; f(1, $x);\n":                                 "",
			"my @a; @a ||= 1;\n":                                                  "ref_scalar_slot",
			"my @a; my $x = @a++;\n":                                              "ref_scalar_slot",
			"my $x; !$x += 1;\n":                                                  "ref_scalar_slot",
			"my $x = 1; -$x++;\n":                                                 "",
			"my ($x, $y); ($x ? $x : $y)++;\n":                                    "",
			"my $h = {}; $h->{x} //= 1; $$h{y}++;\n":                              "",
			"sub g; ++g();\n":                                                     "ref_scalar_slot",
			"sub g {} sub g :lvalue; ++g();\n":                                    "ref_scalar_slot",
			"sub g :lvalue; sub g {} ++g();\n":                                    "",
			"sub g :method :lvalue {my $x} ++g();\n":                              "",
			"BEGIN { *g = sub :lvalue { my $x } } sub g; ++g();\n":                "",
			"sub g {} BEGIN { undef *g; *g = sub :lvalue { my $x } } ++g();\n":    "",
			"sub g {} BEGIN { *{\"g$ENV{N}\"} = sub :lvalue { my $x } } ++g();\n": "",
			// perl refuses these too, and nothing is said
			"(1)++;\n":                            "",
			"my @a; (@a) x= 3;\n":                 "",
			"my $x; ($x++)++;\n":                  "",
			"__LINE__++;\n":                       "",
			"*x .= 1;\n":                          "",
			"my @a; %a[0]++;\n":                   "",
			"sub f (\\$); my $x; f(\\$x);\n":      "",
			"sub f (\\$); my $x; f(do { $x });\n": "",
			"sub f (\\$); f((1));\n":              "",
			"sub f (\\$); f(<STDIN>);\n":          "",
			"sub f (\\$); f(`ls`);\n":             "",
			"use constant PI => 3; ++PI;\n":       "",
			"use vars qw(&g); ++g();\n":           "",
		})
	})
	t.Run("a call with an ampersand", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"use Test::More; my $r = \\&is;\n":              "",
			"use Test::More; my $r = defined &is;\n":        "",
			"use Test::More; my $r = exists &is;\n":         "",
			"use Test::More; my @r = (\\&is, \\&like);\n":   "",
			"use Test::More; sub g { &is } g(1, 1);\n":      "",
			"use Test::More; sub g { goto &is } g(1, 1);\n": "",
			"use POSIX; my $r = defined &floor;\n":          "",
			"use POSIX; my $r = defined(&POSIX::floor);\n":  "",
			"use POSIX; my $r = exists &floor;\n":           "",
			"use POSIX; my $r = \\&floor;\n":                "",
			"use POSIX; sub g { goto &floor } g(1);\n":      "",
			"use POSIX; sub g { &floor; } g(1);\n":          "",
			"use POSIX; &floor();\n":                        "arity-mismatch",
			"sub f :prototype($$) {1} my $r = defined &f; $r = exists &f; $r = \\&f; &f; sub g { goto &f }\n": "",
			"sub f :prototype($$) {1} &f(1);\n":                        "",
			"sub f :prototype($$) {1} f(1);\n":                         "call_arity",
			"use Test::More; &is();\n":                                 "arity-mismatch",
			"use Test::More; my $x = 1; &is($x);\n":                    "arity-mismatch",
			"use Test::More; &is(<<\"X\");\na $x\nb\nX\n":              "arity-mismatch",
			"use Test::More; &is(<<`X`);\necho a; echo b\nX\n":         "", // a command's lines
			"use Test::More; &is(<<~`X`);\n  echo a; echo b\n  X\n":    "",
			"use POSIX qw(floor); &floor(Foo, 1);\n":                   "arity-mismatch",
			"use POSIX qw(floor); use NoSuchModule; &floor(Foo, 1);\n": "", // Foo may be a sub of its
		})
	})
	t.Run("a variable in the statement that declares it", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			`use strict; for my $x ($x) { 1 }`:                                "strict-vars",
			`use strict; my @y = (my $x = 1, $x);`:                            "strict-vars",
			`use strict; my $x = sub { $x };`:                                 "strict-vars",
			`use strict; my $x = $x;`:                                         "strict-vars",
			`use strict; if (my $x = 1) { $x } else { $x }`:                   "",
			`use strict; for (my $x = 0; $x; $x++) { $x }`:                    "",
			`use strict; print our $x = 1, $x;`:                               "",
			`use v5.40; try { die 5 } catch ($e) { $e }`:                      "",
			`use v5.40; try { die 5 } catch ($e) { 1 } $e;`:                   "strict-vars",
			`use v5.36; sub f($p, $q = $p) { $q } f(1);`:                      "",
			`use v5.36; sub f($p = $p) { 1 }`:                                 "strict-vars",
			`use v5.40; use experimental 'class'; class P { field $x = $x; }`: "strict-vars",
			// as 5.44.0 has it: 5.42.0 ends in a segmentation fault here, and a crash is no verdict
			`use strict; use feature 'class'; $x; class A { field $s :reader; }`: "strict-vars",
		})
	})
	t.Run("a class after a sub's name", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{ // each by both perls, which refuse the known misses too
			`sub f($$) {1} my $x = f foo;`:                                       "call_arity",
			`sub f($$) {1} my $x = f Foo::Bar;`:                                  "call_arity",
			`use warnings; sub f($$) {1} f Foo::Bar (1);`:                        "call_arity",
			`sub f($$) {1} my $x = f foo, 1, 2;`:                                 "call_arity",
			`sub f($$) {1} $foo = 1; my $x = f foo;`:                             "call_arity",
			`sub f($$) {1} my $y = foo->g; my $x = f foo;`:                       "call_arity",
			`sub f($$) {1} my $x = f foo; open foo, "x";`:                        "call_arity",
			`use strict; sub f {1} f foo;`:                                       "strict-subs",
			`use strict; sub new {} my $x = new Foo;`:                            "strict-subs",
			`sub f($$) {1} my $x = f foo::;`:                                     "",
			`sub f($$) {1} my $x = f IO;`:                                        "",
			`sub f($$) {1} my $x = f main;`:                                      "",
			`sub f($$) {1} my $x = f STDIN;`:                                     "",
			`sub f($$) {1} my $x = f stdin;`:                                     "",
			`sub f($$) {1} $foo::x = 1; my $x = f foo;`:                          "",
			`sub f($$) {1} my $x = "$foo::x"; $x = f foo;`:                       "",
			`sub f($$) {1} sub foo::g; my $x = f foo;`:                           "",
			`sub f($$) {1} open foo, "x"; my $x = f foo;`:                        "",
			`sub f($$) {1} -e foo; my $x = f foo;`:                               "",
			`sub f($$) {1} my $y = <foo>; my $x = f foo;`:                        "",
			`sub f($$) {1} BEGIN { ${"foo::x"} = 1 } my $x = f foo;`:             "",
			`sub f($$) {1} BEGIN { $n = "fo"; ${$n."o::x"} = 1 } my $x = f foo;`: "",
			// what runs as perl compiles, or loads what makes packages
			`sub f($$){1} BEGIN { my $n="f"."oo"; open $n,"<","/dev/null" } my $k = f foo;`:                                                    "",
			`sub f($$){1} BEGIN { my $n="f"."oo"; ${$n."::x"} = 1 } my $k = f foo;`:                                                            "",
			`sub f($$){1} BEGIN { my $n="f"."oo"; keys %{$n."::"} } my $k = f foo;`:                                                            "",
			`sub f($$){1} sub main::BEGIN { my $n="f"."oo"; open $n,"<","/dev/null" } my $k = f foo;`:                                          "",
			`sub f($$){1} sub A::BEGIN { my $n="f"."oo"; open $n,"<","/dev/null" } my $k = f foo;`:                                             "",
			`sub f($$){1} sub ::BEGIN { my $n="f"."oo"; open $n,"<","/dev/null" } my $k = f foo;`:                                              "",
			`sub f($$){1} sub main'BEGIN { my $n="f"."oo"; open $n,"<","/dev/null" } my $k = f foo;`:                                           "",
			`sub f($$){1} my $y = v102.111.111.58.58.120->[0]; my $k = f foo;`:                                                                 "",
			`sub f($$){1} my $y = 102.111.111.58.58.120->[0]; my $k = f foo;`:                                                                  "",
			`sub f($$){1} my $y = 102.111; my $k = f foo;`:                                                                                     "call_arity",
			`use v5.10; sub f($$){1} my $k = f foo;`:                                                                                           "call_arity",
			`sub f($$){1} package foo; package main; my $k = f main::main::foo;`:                                                               "",
			`sub f($$){1} my $k = f main::main::STDIN;`:                                                                                        "",
			`sub f($$){1} my $k = f main::main::foo;`:                                                                                          "call_arity",
			`sub f($$){1} use constant K => bless([],"f"."oo"); my $k = f foo;`:                                                                "",
			`sub f($$){1} use strict eval('$foo::x = 1; "refs"'); my $k = f foo;`:                                                              "",
			`sub f($$){1} my $z = $!{ENOENT}; my $k = f Errno;`:                                                                                "",
			`sub f($$){1} my $z = $!{ENOENT}; my $k = f Carp;`:                                                                                 "",
			`sub f($$){1} my $z = $!{ENOENT}; my $k = f strict;`:                                                                               "",
			`sub f($$){1} my @z = <*.c>; my $k = f File::Glob;`:                                                                                "",
			`sub f($$){1} my @z = glob("*.c"); my $k = f XSLoader;`:                                                                            "",
			`sub f($$){1} my $z = "\N{DIGIT ONE}"; my $k = f _charnames;`:                                                                      "",
			`sub f($$){1} my $z = "\N{DIGIT ONE}"; my $k = f overload;`:                                                                        "",
			`sub f($$){1} my $z : shared; my $k = f attributes;`:                                                                               "",
			`sub f($$){1} dbmopen(my %h, "x", 0); my $k = f AnyDBM_File;`:                                                                      "",
			`sub f($$){1} use constant Q=>1; my $k = f Carp;`:                                                                                  "",
			`sub f($$){1} use constant Q=>1; my $k = f strict;`:                                                                                "",
			`sub f($$){1} use constant Q=>1; my $k = f warnings;`:                                                                              "",
			`sub f($$){1} use strict; my $k = f Carp;`:                                                                                         "",
			`sub f($$){1} use feature 'say'; my $k = f Carp;`:                                                                                  "",
			`use utf8; use v5.36; use feature "say"; use warnings; no strict; sub f :prototype($$) { my ($x) = @_; return $x } my $x = f foo;`: "call_arity",
			// known misses: a builtin, or a string that is more than its text, is before it
			`sub f($$) {1} print "a"; my $x = f foo;`:     "",
			`sub f($$) {1} my $y = "a\n"; my $x = f foo;`: "",
			`sub f($$) {1} use v5.36; my $x = f strict;`:  "",
			// known misses: the word stands before, in a place that makes neither a package nor a handle
			`sub f($$) {1} my $y = "foo"->g; my $x = f foo;`:      "",
			`sub f($$) {1} if (0) { print foo 1 } my $x = f foo;`: "",
			`sub f($$) {1} my $y = foo::; my $x = f foo;`:         "",
		})
	})
	t.Run("a word for a handle or a glob", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			`use strict; print STDERR;`:                                    "",
			`use strict; print(Foo);`:                                      "",
			`use strict; sort Foo;`:                                        "",
			`use strict; my $f = sub { printf Foo::Bar };`:                 "",
			`use strict; *{FOO};`:                                          "",
			`use strict; my $x = \*{ FOO };`:                               "",
			`use strict; &{FOO}();`:                                        "",
			`use strict; BEGIN { strict->unimport } $x = 1;`:               "",
			`use strict; print Foo, 1;`:                                    "strict-subs", // perl: No comma allowed after filehandle
			`use strict; print {FOO} 1;`:                                   "strict-subs",
			`use strict; print STDERR (Foo);`:                              "strict-subs",
			`use strict; *{+FOO};`:                                         "strict-subs",
			`use strict; *{FOO . "x"};`:                                    "strict-subs",
			`use strict; warn Foo;`:                                        "strict-subs",
			`use strict; print STDERR usage;`:                              "strict-subs",
			`use strict; printf STDERR foo;`:                               "strict-subs",
			`use strict; print {*STDERR} foo;`:                             "strict-subs",
			`use strict; print $x::y foo;`:                                 "strict-subs",
			`use strict; my @x = sort +foo;`:                               "strict-subs",
			`use strict; print +foo;`:                                      "",
			`use strict; print((foo));`:                                    "",
			`use strict; my @x = sort((foo));`:                             "",
			`use strict; BEGIN { $^H = 0 } $x = 1;`:                        "",
			`use strict; BEGIN { "strict"->unimport } $x = 1;`:             "",
			`use strict; BEGIN { my $s = "strict"; $s->unimport } $x = 1;`: "",
			`BEGIN { strict->import } $x = 1;`:                             "",
			`use warnings; BEGIN { strict->import } $x = 1;`:               "",
			`BEGIN { require strict; strict->import } $x = 1;`:             "strict-vars",
			`use strict; no strict; BEGIN { strict->import } $x = 1;`:      "strict-vars",
			`use strict; BEGIN { $^H{foo} = 1 } $x = 1;`:                   "strict-vars",
			`use strict; BEGIN { $^H |= 1 } $x = 1;`:                       "strict-vars",
			`use strict; BEGIN { no strict 'refs' } $x = 1;`:               "strict-vars",
		})
	})
	t.Run("strict", func(t *testing.T) {
		refuses(t, load.INC{}, map[string]string{
			"use strict; my $x = Foo;": "strict-subs",
			"use strict; $y = 1;":      "strict-vars",
			"use strict; my $n = 'foo'; my $x = $$n; my @y = @{'foo'};":                                            "",
			"use strict; our $y; $y = $main::z; use vars qw(@v); $v[0] = $a <=> $b; print $ENV{A}, $1, $_, @ARGV;": "",
			"use strict; my (@l, %h); print $l[0], $h{a}, @h{qw(a b)}, %h{a}, @l[0, 1];":                           "",
			"use strict; my $x; $x[0] = 1;":                                                                        "strict-vars",
			"use strict; my $x; $x{a} = 1;":                                                                        "strict-vars",
			"use strict; my @x; my @y = @x{1, 2};":                                                                 "strict-vars",
			"use strict; { no strict 'vars'; $y = 1 }":                                                             "",
			"{ use strict; } $y = 1;":                                                                              "",
			"no strict 'vars'; use v5.12; $y = 1;":                                                                 "",
			"use v5.12; $y = 1;":                                                                                   "strict-vars",
			"use v5.10; $y = 1;":                                                                                   "",
			"use strict; use vars '$x'; package P; $x = 1;":                                                        "strict-vars",
			"use strict; if (0) { $y }":                                                                            "strict-vars",
			"use strict; use constant PI => 3; my $x = PI;":                                                        "",
			"use strict; sub PI() { 3 } my $x = PI;":                                                               "",
			"use strict; use builtin 'true'; my $x = true;":                                                        "",
			"use v5.40; my $x = true;":                                                                             "",
			"use strict; my $x = PI;":                                                                              "strict-subs",
			"use Unread::Module; my $v = bar;":                                                                     "",
			"use strict; use Unread::Module; my $v = bar;":                                                         "strict-subs",
			"use strict; my $x = time * STDIN;":                                                                    "strict-subs",
			"use strict; my $x = defined FH;":                                                                      "strict-subs",
			"use strict; open(my $f, '>', FH);":                                                                    "strict-subs",
			"use strict; my %h; my $x = $h{+foo};":                                                                 "strict-subs",
			"use strict; our $n = sub { $n };":                                                                     "strict-vars",
			"use strict; my $y = $n; our $n; my $z; $n;":                                                           "strict-vars",
			"use strict; package Foo; sub x {} package main; sub new($$) { 2 } my $o = new Foo;":                   "",
		})
		for _, place := range []string{
			"Foo->new", "$h{foo}", "$h{foo}{bar}", "@h{foo}", "my %g = (foo => 1)", "my $m = -foo", "my $p = Foo::",
			"my $i = $o isa Foo", "print STDOUT 1", "open(FH, 'x')", "binmode STDOUT", "close FH", "my $t = -t STDIN",
			"my $l = -l _", "untie *STDIN", "close *AutoSplit::IN if defined *AutoSplit::IN{IO}", "next L if 0",
			"select FH", "select(FH)", "chdir DH", "truncate FH, 0", "open(my $dup, '>&', STDOUT)", "open(FH, '<&=', DH)",
			"our $late = 1 unless defined $late", "our ($p1, $p2) = (1, $p1)", "my %p = (+foo => 1)", "my $q = -+foo",
			"close +FH", "my $s = $o isa +Foo",
		} {
			refuses(t, load.INC{}, map[string]string{"use strict; use feature 'isa'; my (%h, $o); L: { " + place + " }": ""})
		}
	})
	t.Run("a package and a sub of one name", func(t *testing.T) {
		for _, f := range recorded(t, "package_names.txt", 3) {
			form := strings.ReplaceAll(f[2], `\n`, "\n")
			if f[0] == "new" && f[1] == "object" {
				refuses(t, load.INC{}, map[string]string{
					"sub new ($$;$) {} " + form + " my $x = new Foo (1);":                                           "",
					"use strict; sub new ($$;$) {} no strict 'subs'; " + form + " use strict; my $x = new Foo (1);": "",
				})
			}
		}
	})
}

// TestSubsOfFiles: a sub that a module or a required file brings, by the name it has in perl's error.
func TestSubsOfFiles(t *testing.T) {
	dir := files(t, map[string]string{
		"dir/lib.pl": "sub tw ($) {1}\n1;\n",
		"dir/plain":  "sub tw ($) {1}\n1;\n",
		"lib.pl":     "sub tw ($) {1}\n1;\n",
		"Nop.pm":     "sub tw ($) {1}\n1;\n",
		"Ex.pm":      "package Ex; require Exporter; our @ISA = 'Exporter'; our @EXPORT = 'tw'; sub tw ($) {1}\n1;\n",
	})
	for src, want := range map[string]string{
		"BEGIN { require './lib.pl' } tw(1, 2);\n":            "main::tw",
		"BEGIN { require 'lib.pl' } tw(1, 2);\n":              "main::tw",
		"BEGIN { do './lib.pl' } tw(1, 2);\n":                 "main::tw",
		"package X; BEGIN { require './lib.pl' } tw(1, 2);\n": "X::tw",
		"package X; use Nop; tw(1, 2);\n":                     "X::tw",
		"use Ex; tw(1, 2);\n":                                 "Ex::tw",
		"BEGIN { require 'dir/lib.pl' } tw(1, 2);\n":          "main::tw",
	} {
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{Include: []string{dir}, Cwd: dir})
		if err != nil || len(a.Diagnostics) != 1 || a.Diagnostics[0].Message != "Too many arguments for "+want {
			t.Errorf("%q: %v, %v, want too many arguments for %s", src, a, err, want)
		}
	}
}

// TestPrototypeOfModule: whether what stands after a sub's name in a module is a prototype, by what the module does first.
func TestPrototypeOfModule(t *testing.T) {
	const (
		exports   = "our @ISA = 'Exporter'; our @EXPORT = 'tw'; require Exporter; "
		bits      = "BEGIN { $^H{feature_signatures} = 1; $^H |= 0x1c020000 } "
		lexically = "sub import { builtin::export_lexically(tw => \\&tw) } "
	)
	dir := files(t, map[string]string{
		"Sig.pm": "package Sig; sub import { my $f = 'signatures'; require feature; feature->import($f) }",
		"A.pm":   "package A; use Sig; " + exports + "sub tw () {1}",
		"B.pm":   "package B; BEGIN { my $x = 'signatures'; require feature; feature->import($x) } " + exports + "sub tw () {1}",
		"C.pm":   "package C; " + bits + exports + "sub tw () {1}",
		"D.pm":   "package D; use Mojo::Base -strict, -signatures; " + exports + "sub tw () {1}",
		"E.pm":   "package E; " + bits + exports + "our sub tw () {1}",
		"zs1.pl": bits + "sub tw () {1}",
		"F.pm":   "package F; " + bits + exports + "sub tw :prototype() {1}",
		"G.pm":   "package G; " + exports + "sub tw () {1} " + bits,
		"H.pm":   "package H; " + bits + lexically + "sub tw () {1}",
		"I.pm":   "package I; " + lexically + "sub tw () {1}",
		"J.pm":   "package J; " + bits + "sub tw () {1} BEGIN { *main::tw = \\&tw }",
		"K.pm":   "package K; sub tw () {1} BEGIN { *main::tw = \\&tw }",
		"L.pm":   "package L; use C; " + exports,
		"M.pm":   "package M; use G; " + exports,
		"P.pm":   "package P; use Exporter 'import'; our @EXPORT = 'tw'; sub tw () {1}",
		"N.pm":   "package N; " + bits + "if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} }",
		"O.pm":   "package O; if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} }",
		"Mojo/Base.pm": "package Mojo::Base; sub import { my ($class, @flags) = @_; require feature; " +
			"for (@flags) { if ($_ eq '-signatures') { my $f = substr $_, 1; feature->import($f) } } }",
	})
	refuses(t, load.INC{Include: []string{dir}, Cwd: dir}, map[string]string{
		"use A; tw(1);\n":                                 "",
		"use B; tw(1);\n":                                 "",
		"use C; tw(1);\n":                                 "",
		"use D; tw(1);\n":                                 "",
		"use E; tw(1);\n":                                 "",
		"BEGIN { require 'zs1.pl' } tw(1);\n":             "",
		"BEGIN { require './zs1.pl' } tw(1);\n":           "",
		"use F; tw(1);\n":                                 "call_arity",
		"use G; tw(1);\n":                                 "call_arity",
		"use H; tw(1);\n":                                 "",
		"use I; tw(1);\n":                                 "call_arity",
		"use J; tw(1);\n":                                 "",
		"use K; tw(1);\n":                                 "call_arity",
		"use L; tw(1);\n":                                 "",
		"use M; tw(1);\n":                                 "call_arity",
		"use C; C::tw(1);\n":                              "",
		"use G; G::tw(1);\n":                              "call_arity",
		"use C; BEGIN { *g = \\&tw } g(1);\n":             "",
		"use G; BEGIN { *g = \\&tw } g(1);\n":             "call_arity",
		bits + "sub f () {1} BEGIN { *g = \\&f } g(1);\n": "",
		"sub f () {1} BEGIN { *g = \\&f } g(1);\n":        "call_arity",
		bits + "BEGIN { *g = sub () {1} } g(1);\n":        "",
		"BEGIN { *g = sub () {1} } g(1);\n":               "call_arity",
		bits + "BEGIN { if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} } } g(1);\n": "",
		"BEGIN { if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} } } g(1);\n":        "call_arity",
		"use P; tw(1);\n": "call_arity",
		"use Exporter 'import'; sub f () {1} f(1);\n": "call_arity",
		"use N; N::g(1);\n":                           "",
		"use O; O::g(1);\n":                           "call_arity",
		bits + "sub f () {1} use subs 'f'; f(1);\n":   "",
		"sub f () {1} use subs 'f'; f(1);\n":          "call_arity",
	})
}

// TestWordAfterBuiltin: after each builtin, a word is the call or the handle that perl takes it for, so that a prototype
// that the call does not fit is reported where perl refuses the program by it, and nothing else is.
func TestWordAfterBuiltin(t *testing.T) {
	inc := load.INC{Default: []string{files(t, map[string]string{"feature.pm": "package feature; 1;\n"})}, Known: true}
	forms := []string{"%s bar 1;", "%s bar -1;", "%s bar(1);", "%s bar (1);", "%s(bar 1);", "%s(bar(1));",
		"%s bar(1), 2;", "%s(bar(1), 2);", "%s bar (undef);", "%s(bar (undef));", "%s bar(undef);"}
	refused, compiled := 0, 0
	for _, f := range recorded(t, "handle_oracle.txt", 1) {
		row, names, _ := strings.Cut(f[0], " | ")
		for decl, i := range map[string]int{"": 0, "sub bar { return undef } ": 1, "sub bar($$) { return undef } ": 2, "sub bar :prototype($) { return undef } ": 3} {
			for k, form := range forms {
				perl := strings.Fields(row)[i][k]
				for _, name := range strings.Fields(names) {
					if name == "sort" || name == "dump" { // the parse has bar as the sort's, and perl asks for CORE::dump
						continue
					}
					src := "use feature qw(say state fc evalbytes); " + decl + fmt.Sprintf(form, name)
					loaded := cache.LoadINC([]byte(src), inc)
					s, err := source.Parse("program.pl", []byte(src), loaded, nil)
					if err != nil {
						continue
					}
					bar := false
					ds := compile(s.Root(), []byte(src), loaded, nil, nil).diagnostics
					for _, d := range ds {
						bar = bar || d.Code == source.CodeCallArity && strings.HasSuffix(d.Message, "main::bar")
					}
					switch {
					case perl != 'x' && len(ds) > 0:
						t.Errorf("%q: %v, and perl compiles it", src, ds)
					case perl != 'x':
						compiled++
					case i == 2 && len(ds) == 0:
						t.Errorf("%q: nothing, and perl refuses it", src)
					case bar:
						refused++
					}
				}
			}
		}
	}
	if refused < 1000 || compiled < 1000 {
		t.Errorf("%d refused and %d compiled, too few to show anything", refused, compiled)
	}
}

// TestNotes: what may be changed by something that was not read is a note that names it.
// TestContainerSlots: what perl 5.42.0 and 5.44.0 say of an argument that is no array or hash where the builtin wants one,
// and of an array or a hash where `length` and `defined` want a value. Each is run after `our (@a, @b, %h, $x);`.
func TestContainerSlots(t *testing.T) {
	const forbidden = "Experimental %s on scalar is now forbidden"
	for _, x := range []struct{ src, want string }{
		{"push(@a, 1)", ""}, {"push((@a), 1)", ""}, {"push(my @c, 1)", ""}, {"push(our @d, 1)", ""}, {"push(local @a, 1)", ""},
		{"push(@$x, 1)", ""}, {"push(@{$x}, 1)", ""}, {"push($x->@*, 1)", ""}, {"push(1 ? @a : @b, 1)", ""}, {"push(+@a, 1)", ""},
		{"push((my @c), 1)", ""}, {"push @{foo()}, 1; sub foo { [] }", ""}, {"use constant L => (1, 2); push(L, 1)", ""},
		{"my $y = shift", ""}, {"keys %h", ""}, {"keys @a", ""}, {"keys %$x", ""}, {"keys $x->%*", ""}, {"keys @{$x}", ""},
		{"sub push { 1 } CORE::push(@a, 1)", ""},
		{"push($x, 1)", "error $x: " + fmt.Sprintf(forbidden, "push")},
		{"push $x, 1", "error $x: " + fmt.Sprintf(forbidden, "push")},
		{"push(($x), 1)", "error ($x): " + fmt.Sprintf(forbidden, "push")},
		{"push(my $c, 1)", "error my $c: " + fmt.Sprintf(forbidden, "push")},
		{"push($x[0], 1)", "error $x[0]: " + fmt.Sprintf(forbidden, "push")},
		{"push($x->{k}, 1)", "error $x->{k}: " + fmt.Sprintf(forbidden, "push")},
		{"push($$x, 1)", "error $$x: " + fmt.Sprintf(forbidden, "push")},
		{"push(@a[0, 1], 1)", "error @a[0, 1]: " + fmt.Sprintf(forbidden, "push")},
		{"push([1], 1)", "error [1]: " + fmt.Sprintf(forbidden, "push")},
		{"push(\\@a, 1)", "error \\@a: " + fmt.Sprintf(forbidden, "push")},
		{"push($x->m, 1)", "error $x->m: " + fmt.Sprintf(forbidden, "push")},
		{"CORE::push($x, 1)", "error $x: " + fmt.Sprintf(forbidden, "push")},
		{"my $y = pop $x", "error $x: " + fmt.Sprintf(forbidden, "pop")},
		{"my $y = shift($x)", "error $x: " + fmt.Sprintf(forbidden, "shift")},
		{"unshift $x, 1", "error $x: " + fmt.Sprintf(forbidden, "unshift")},
		{"splice($x, 0, 1)", "error $x: " + fmt.Sprintf(forbidden, "splice")},
		{"my @y = keys $x", "error $x: " + fmt.Sprintf(forbidden, "keys")},
		{"my @y = values $x->{k}", "error $x->{k}: " + fmt.Sprintf(forbidden, "values")},
		{"while (my ($k, $v) = each $x) { }", "error $x: " + fmt.Sprintf(forbidden, "each")},
		{"push(%h, 1)", "error %h: Type of arg 1 to push must be array (not hash dereference)"},
		{"push(%$x, 1)", "error %$x: Type of arg 1 to push must be array (not hash dereference)"},
		{"push($x->%*, 1)", "error $x->%*: Type of arg 1 to push must be array (not hash dereference)"},
		{"my %l; push(%l, 1)", "error %l: Type of arg 1 to push must be array (not private hash)"},
		{"push(my %l, 1)", "error my %l: Type of arg 1 to push must be array (not private hash)"},
		{"push('a', 1)", "error 'a': Type of arg 1 to push must be array (not constant item)"},
		{"keys 1", "error 1: Type of arg 1 to keys must be hash or array (not constant item)"},
		{"BEGIN { *CORE::GLOBAL::splice = sub { 1 } } splice($x, 0, 1)", ""},

		{"length($x)", ""}, {"length($x[0])", ""}, {"length(@a[0, 1])", ""}, {"no warnings 'syntax'; length(@a)", ""}, {"no warnings; length(@a)", ""},
		{"length(@a)", "warning @a: length() used on @a (did you mean \"scalar(@a)\"?)"},
		{"length((@a))", "warning (@a): length() used on @a (did you mean \"scalar(@a)\"?)"},
		{"length(1 ? @a :'x')", "warning 1 ? @a :'x': length() used on @a (did you mean \"scalar(@a)\"?)"},
		{"length('' ? 'x' :%h)", "warning '' ? 'x' :%h: length() used on %h (did you mean \"scalar(keys %h)\"?)"},
		{"length(0 ? @a : 'x')", ""}, {"length($x ? @a : 'x')", ""},
		{"length(my @l)", "warning my @l: length() used on @l (did you mean \"scalar(@l)\"?)"},
		{"length @$x", "warning @$x: length() used on @array (did you mean \"scalar(@array)\"?)"},
		{"length($x->@*)", "warning $x->@*: length() used on @array (did you mean \"scalar(@array)\"?)"},
		{"length(%h)", "warning %h: length() used on %h (did you mean \"scalar(keys %h)\"?)"},
		{"length(%$x)", "warning %$x: length() used on %hash (did you mean \"scalar(keys %hash)\"?)"},
		{"no warnings 'misc'; length(@a)", "warning @a: length() used on @a (did you mean \"scalar(@a)\"?)"},

		{"defined($x)", ""}, {"defined(@a[0, 1])", ""}, {"defined &f", ""},
		{"defined(@a)", "error @a: Can't use 'defined(@array)' (Maybe you should just omit the defined()?)"},
		{"defined @$x && 1", "error @$x: Can't use 'defined(@array)' (Maybe you should just omit the defined()?)"},
		{"defined((@a))", "error (@a): Can't use 'defined(@array)' (Maybe you should just omit the defined()?)"},
		{"defined(local @a)", "error local @a: Can't use 'defined(@array)' (Maybe you should just omit the defined()?)"},
		{"defined(%h)", "error %h: Can't use 'defined(%hash)' (Maybe you should just omit the defined()?)"},
	} {
		src, got := "our (@a, @b, %h, $x);\n"+x.src+";\n", ""
		for _, d := range reported(t, src) {
			if d.Code == source.CodeTypeMismatch && (strings.Contains(d.Message, "used on") || strings.Contains(d.Message, "forbidden") || strings.Contains(d.Message, "must be") || strings.Contains(d.Message, "'defined(")) {
				got += d.Severity.String() + " " + src[d.StartByte:d.EndByte] + ": " + d.Message
			}
		}
		if got != x.want {
			t.Errorf("%s:\n got %q\nwant %q", x.src, got, x.want)
		}
		perlSays(t, "no strict; use warnings; no warnings 'once', 'void'; "+src, x.want)
	}
}

// perlSays asks each perl of PVM_FLOW_PERL, if there is one, whether it says of src as it compiles what want ends with, or
// nothing.
func perlSays(t *testing.T, src, want string) {
	t.Helper()
	_, text, _ := strings.Cut(want, ": ")
	for _, perl := range filepath.SplitList(os.Getenv("PVM_FLOW_PERL")) {
		cmd := exec.Command(perl, "-c", "-")
		cmd.Stdin = strings.NewReader(src)
		out, _ := cmd.CombinedOutput()
		first, _, _ := strings.Cut(string(out), "\n")
		if text == "" && first != "- syntax OK" || !strings.HasPrefix(first, text) || (cmd.ProcessState.ExitCode() != 0) != strings.HasPrefix(want, "error") {
			t.Errorf("%s: %s says %q, want %q", perl, src, first, text)
		}
	}
}

func TestNotes(t *testing.T) {
	notes(t, map[string]string{
		"sub f ($) {1} f(1, 2);\n": "Too many arguments for main::f",
		"sub f ($$) {1} f(1);\n":   "Not enough arguments for main::f",
		"sub f (\\$) {1} f(1);\n":  "Type of arg 1 to main::f must be scalar (not constant item)",
	})
	for src, want := range map[string]source.Severity{
		"use Test::More; sub f ($) {1} f(1, 2);\n":                    source.Info, // it may turn signatures on
		"sub f ($) {1} use Test::More; f(1, 2);\n":                    source.Error,
		"use NoSuchModule; my @a; @a++;\n":                            source.Error,
		"use POSIX 'floor'; use NoSuchModule 'floor'; floor(1, 2);\n": source.Info,
	} {
		if got := reported(t, src); len(got) != 1 || got[0].Severity != want {
			t.Errorf("%q: %v, want one of severity %v", src, got, want)
		}
	}
}

// TestUndeclared: the names that nothing read declares, and what may bring each.
func TestUndeclared(t *testing.T) {
	for src, want := range map[string]string{
		"foo(1);":                                                       "main foo",
		"foo(1); sub foo {1}":                                           "",
		"sub foo {1} foo(1); &foo; P::bar();":                           "main P::bar",
		"package P; use strict; $x = 1; $y[0] = 1;":                     "P $x, P @y",
		"use NoSuchModule; foo(1);":                                     "main foo < NoSuchModule",
		"use NoSuchModule; use Other 'foo'; foo(1);":                    "main foo < Other",
		"foo(1); use NoSuchModule;":                                     "main foo",
		"use NoSuchModule; P::foo(1);":                                  "main P::foo",
		"defined &foo; exists &foo; print STDERR (1);":                  "",
		"require XSLoader; XSLoader::load(); foo(1);":                   "main XSLoader::load",
		"my sub f {1} f(1); { my sub g {1} } g(1);":                     "main g",
		"new Foo (1);":                                                  "",
		"sub is {1} is Foo::Bar(1), 2;":                                 "main Foo::Bar",
		"sub is {1} $Foo::Bar::x = 1; is Foo::Bar::f(1), 2;":            "main Foo::Bar::f",
		"sub is {1} package Foo::Bar { sub is {1} } is Foo::Bar(1), 2;": "",
		"sub new { 2 } new UNIVERSAL (1);":                              "",
		"use NoSuchModule; BEGIN { if ($x) { require Other; Other->import('foo') } } foo(1);": "main foo < BEGIN",
		"use NoSuchModule; BEGIN { require Other; Other->import(qw(foo bar)); } foo(1);":      "main foo < Other < Other",
		"use NoSuchModule; BEGIN { eval { require Other; import Other 'foo' }; } foo(1);":     "main foo < Other < BEGIN",
		"use NoSuchModule; BEGIN { eval { require Other; Other->import('foo'); 1 } } foo(1);": "main foo < Other < BEGIN",
	} {
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, u := range a.Undeclared {
			s := u.Package + " " + u.Name
			for _, f := range u.From {
				s += " < " + f.Module
			}
			got = append(got, s)
		}
		if got := strings.Join(got, ", "); got != want {
			t.Errorf("%q: %q, want %q", src, got, want)
		}
	}
}

// TestMethodWord: which call perl makes of `new Foo` and the like, as `perl -MO=Deparse` shows it. The sub of the file gives
// a number, or the name of the class where it is called as a method.
func TestMethodWord(t *testing.T) {
	dir := files(t, map[string]string{"RdE.pm": "package RdE; sub mine { 1 } package Cls; sub ok { [] } sub new { [] } 1;\n"})
	for src, want := range map[string]string{
		"use RdE; sub ok {1} my $r = ok Cls -1;":                               "Scalar",
		"sub ok {1} my $r = ok Cls -1;":                                        "Int",
		"use RdE; use strict; package My; sub new {1} my $r = new Cls || die;": "Scalar",
		"use RdE; package My; sub new {1} my $r = new Cls(1);":                 "Scalar",
		"sub ok {$_[0]} my $r = ok foo:: 1;":                                   "Str",
		"sub foo {1} sub ok {$_[0]} my $r = ok foo:: 1;":                       "Str",
		"sub mk($$) {1} my $r = mk CORE;":                                      "Scalar",
		"sub mk($$) {1} my $r = mk Regexp;":                                    "Scalar",
		"my $r = 3; $r = new Foo(1) && 2 ? 5 : 6;":                             "Int",
		"my $r = new Foo(1) ? 5 : 6;":                                          "Int",
		"my $r = new Foo (1) ? 5 : 6;":                                         "Int",
		"my $r = new Foo # the\n (1) ? 5 : 6;":                                 "Int",
		"package Foo; sub new {1} package main; my $r = new Foo(1) ? 5 : 6;":   "Int",
		"require Foo; my $r = new Foo(1) ? 5 : 6;":                             "Int",
		"my $r = new $c (1) ? 5 : 6;":                                          "None",
		"my $r = new Foo 1 ? 5 : 6;":                                           "Undef | Blessed[Ref]",
		"sub mk($$) {1} my $r = 'a' . mk CORE || [];":                          "Str | Blessed[Ref]",
		"use v5.36; sub ok {1} my $r = ok foo::;":                              "Scalar",
		"sub new {1} my $r = new Foo(1) || 2;":                                 "Int",
	} {
		q := Question{Byte: len(src), Expr: "$r"}
		a, err := Analyze("program.pl", []byte(src+"\n1;\n"), cache, load.INC{Include: []string{dir}, Cwd: dir}, q)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		if got := a.Type(0).String(); got != want {
			t.Errorf("%s: $r is %s, want %s", src, got, want)
		}
		for _, d := range slices.Concat(a.Diagnostics, a.Strict) {
			if d.Severity == source.Error {
				t.Errorf("%s: %s", src, d.Message)
			}
		}
	}
}

// TestLongLists: a list of calls that perl may read in two ways takes no more steps than the cube of its length, as many as the
// parser has nodes for it, and is not lowered for each reading and item.
func TestLongLists(t *testing.T) {
	size := func(before, item string, n int) (steps, ops int) {
		a, err := (Options{Stop: func() error { steps++; return nil }}).Analyze("a.pl", []byte(before+"my @x = ("+strings.Repeat(item, n)+"1);\n"), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		return steps, len(a.run.ops)
	}
	for _, before := range []string{"", "use Unread @l; "} {
		for _, item := range []string{"new Foo(1), ", "new Foo 1, ", "new Foo, ", "bar -1, ", "[new Foo(1), 2], ", "bar Foo, 1, "} {
			few, _ := size(before, item, 20)
			for _, n := range []int{40, 64, 70, 200} {
				if n == 200 && item == "new Foo 1, " { // the parser alone takes 12 s
					continue
				}
				if many, ops := size(before, item, n); many > few*n*n*n/8000 || ops > 100*n {
					t.Errorf("%s%s: %d steps for 20, and %d and %d operations for %d", before, item, few, many, ops, n)
				}
			}
		}
	}
}
