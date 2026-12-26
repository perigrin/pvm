// ABOUTME: Tests that AnalyzeNode reports the calls perl 5.42.0 refuses and the chart accepts, by code, and no valid one.
// ABOUTME: testdata/refusal_codes.pl and testdata/builtin_arity.pl recorded perl's verdicts.
package infer_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// refusalSource is a line of testdata/refusal_codes.txt: a source, and the code of perl's error, "-" where it compiles.
type refusalSource struct{ code, src string }

// refusalSources reads testdata/refusal_codes.txt.
func refusalSources(t *testing.T) []refusalSource {
	t.Helper()
	var out []refusalSource
	for _, f := range recorded(t, "testdata/refusal_codes.txt", 3) {
		src, err := strconv.Unquote(f[1])
		if err != nil {
			t.Fatalf("refusal_codes.txt: %s: %v", f[1], err)
		}
		out = append(out, refusalSource{f[0], src})
	}
	return out
}

// recorded is the lines of a file perl recorded, each split at its tabs into fields.
func recorded(t *testing.T, file string, fields int) [][]string {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != fields {
			t.Fatalf("%s: %q: %d fields, want %d", file, line, len(f), fields)
		}
		out = append(out, f)
	}
	return out
}

// errorsIn is the Error diagnostics of src.
func errorsIn(t *testing.T, src string) []infer.Diagnostic {
	t.Helper()
	res, _ := analyzeLoaded(t, src)
	var out []infer.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Severity == infer.Error {
			out = append(out, d)
		}
	}
	return out
}

// TestRefusalCodesNotOnValidInput: a source perl 5.42.0 compiles has no error. One a declaration's signatures refuse
// is exempt, `use POSIX qw(abs); abs(1, 2)`: perl compiles it, and it dies when it runs, "Usage: POSIX::abs(x)".
func TestRefusalCodesNotOnValidInput(t *testing.T) {
	for _, s := range refusalSources(t) {
		if s.code != "-" {
			continue
		}
		for _, d := range errorsIn(t, s.src) {
			if d.Code != infer.CodeArityMismatch || !strings.HasPrefix(s.src, "use POSIX qw") {
				t.Errorf("%q: %s %s; perl compiles it", s.src, d.Code, d.Message)
			}
		}
	}
}

// TestRefusalCodesAsInferDiagnostics: a source perl 5.42.0 refuses has one error, of the code of perl's.
func TestRefusalCodesAsInferDiagnostics(t *testing.T) {
	for _, s := range refusalSources(t) {
		if s.code == "-" {
			continue
		}
		if got := codes(errorsIn(t, s.src)); !slices.Equal(got, []string{s.code}) {
			t.Errorf("%q: %v, want one %s", s.src, got, s.code)
		}
	}
}

// TestBuiltinArityIsPerls: a call of a builtin is refused for its count of arguments where perl 5.42.0 refuses it so, and
// for the same reason, for none to six arguments. Where perl has another error first, "x", nothing is asked. CORE.tpm
// marks `:extra_args` each builtin perl compiles with six where its signature takes fewer, and no other, but for one
// whose prototype is a handle or a reference, which says it: the walk counts no arguments of goto, one of those marked.
func TestBuiltinArityIsPerls(t *testing.T) {
	core, err := tpm.CORE()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range recorded(t, "testdata/builtin_arity.txt", 3) {
		sigs, proto := core.Signatures[f[0]], strings.Trim(core.Protos[f[0]], "(;)")
		if want := f[2][6] == 'y' && len(sigs) > 0 && !types.Accepts(sigs, 6) && !strings.HasPrefix(proto, "*") && !strings.HasPrefix(proto, `\`); core.ExtraArgs[f[0]] != want {
			t.Errorf("%s: marked :extra_args is %v, want %v: perl says %s", f[0], !want, want, f[2])
		}
		name, args := f[0], []string{f[1], "$x", "$x", "$x", "$x", "$x"}
		for n, verdict := range f[2] {
			if verdict == 'x' {
				continue
			}
			src := "no strict; use feature ':all'; my ($x, @a, %h); " + name + "(" + strings.Join(args[:n], ", ") + ");\n"
			got := ""
			for _, d := range errorsIn(t, src) {
				if d.Code == infer.CodeCallArity {
					got += d.Message
				}
			}
			want := map[rune]string{'y': "", '<': "Not enough arguments for " + name, '>': "Too many arguments for " + name}[verdict]
			if got != want {
				t.Errorf("%q: %q, want %q", src, got, want)
			}
		}
	}
}

// TestEmptyListIsAnOperand: `()` is an operand, an empty list, so perl 5.42.0 -c compiles `not()`, `!()` and `do()`,
// where `each()` is "Not enough arguments for each" and `do($x, $x)` "Too many arguments for do "file"". A do block and
// a file are operands too. With nothing written, `not;` and `do;` are syntax errors, which the chart refuses.
func TestEmptyListIsAnOperand(t *testing.T) {
	for src, want := range map[string][]string{
		"not();\n":              nil,
		"CORE::not();\n":        nil,
		"!();\n":                nil,
		"do();\n":               nil,
		"CORE::do();\n":         nil,
		"do {};\n":              nil,
		"do \"f\";\n":           nil,
		"my $x; not($x, $x);\n": nil,
		"each();\n":             {infer.CodeCallArity},
		"my $x; do($x, $x);\n":  {infer.CodeCallArity},
		"getprotobynumber();\n": {infer.CodeCallArity},
	} {
		if got := codes(errorsIn(t, src)); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", src, got, want)
		}
	}
	for _, src := range []string{"not;\n", "do;\n"} {
		if s, _, err := cst.Parse([]byte(src), load.Load([]byte(src)).Scope()); err != nil || s != nil {
			t.Errorf("%q: the chart accepts it (%v); perl does not", src, err)
		}
	}
}

// TestBuiltinArityOverridden: a builtin's count is judged only where the word certainly is the builtin. What may bring
// a sub of its name in its place holds the error: an import that names it, and one, or a BEGIN block, whose names are
// not read. An import whose hints alone are not read, `use Test::More`, may only turn off the feature that makes fc,
// any or all a builtin. CORE::each is always the builtin.
func TestBuiltinArityOverridden(t *testing.T) {
	for src, want := range map[string]int{
		"each();\n":                                                  1,
		"use subs 'each'; each();\n":                                 0,
		"use subs 'each'; CORE::each();\n":                           1,
		"each(); use subs 'each';\n":                                 1,
		"use NoSuchModule; each();\n":                                0,
		"use NoSuchModule; CORE::each();\n":                          1,
		"each(); use NoSuchModule;\n":                                1,
		"use Test::More; each();\n":                                  1,
		"BEGIN { *{\"CORE::GLOBAL::$ENV{N}\"} = sub {1} } each();\n": 0,
		// lock is a weak keyword: any sub of its name is called in its place, and no other builtin's.
		"lock();\n":                                                            1,
		"sub lock {1} lock();\n":                                               0,
		"sub lock; lock();\n":                                                  0,
		"sub lock {1} CORE::lock();\n":                                         1,
		"package Q; sub lock {1} lock();\n":                                    0,
		"package Q; sub lock {1} package main; lock();\n":                      1,
		"package CORE::GLOBAL; use subs 'lc'; package main; lc(1, 2);\n":       0,
		"package CORE::GLOBAL; use subs 'lc'; package main; CORE::lc(1, 2);\n": 1,
		"lc(1, 2); package CORE::GLOBAL; use subs 'lc';\n":                     1,
		// perl calls no constant or sub of the package in the builtin's place, only one it marks imported or CORE::GLOBAL's.
		"use constant log => 5; my $x = log * 3; $x = log -3;\n":                                             0,
		"use constant { ref => 2 }; my $s; $s = ref $s; $s = ref +{a => 1};\n":                               0,
		"use constant hex => 5; my $x = hex \"ff\";\n":                                                       0,
		"BEGIN { *CORE::GLOBAL::exit = sub ($) {1} } exit(1, 2);\n":                                          1,
		"BEGIN { *CORE::GLOBAL::exit = sub ($$) {1} } exit(1, 2);\n":                                         0,
		"sub exit ($) {1} BEGIN { *CORE::GLOBAL::exit = sub ($$) {1} } exit(1, 2);\n":                        0,
		"BEGIN { *CORE::GLOBAL::exit = sub ($) {1} } use subs 'exit'; sub exit ($$) {1} exit(1, 2);\n":       0,
		"BEGIN { *CORE::GLOBAL::exit = sub ($) {1}; package Q; *main::exit = \\&F::g } exit(1, 2);\n":        0,
		"package Q; BEGIN { *CORE::GLOBAL::sleep = sub (;$) {1} } package main; sleep 3; sleep; sleep(1);\n": 0,
		// CORE::GLOBAL's is called past the package's own sub or constant, before it or after.
		"use constant caller => 5; BEGIN { *CORE::GLOBAL::caller = sub ($) {7} } my $x = caller 3;\n":         0,
		"use constant caller => 5; BEGIN { *CORE::GLOBAL::caller = sub ($) {7} } my $x = caller +{a => 1};\n": 0,
		"use constant hex => 5; BEGIN { *CORE::GLOBAL::hex = sub ($) {7} } my $x = hex +{a => 1};\n":          0,
		"BEGIN { *CORE::GLOBAL::hex = sub ($$) {7} } sub hex ($) {1} my $x = hex 3, 4;\n":                     0,
		"BEGIN { *CORE::GLOBAL::hex = sub ($) {7} } sub hex ($$) {1} my $x = hex(3, 4);\n":                    1,
		"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = sub ($) {7} } my $s; my $x = lock $s;\n":       0,
		"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = \\&foo } $_ = 1;\n":                            0,
		"use constant lock => 5; BEGIN { *CORE::GLOBAL::lock = sub ($) {5} } package R; $_ = lock(1, 2);\n":   1,
		// A sub the package's own code assigns, which perl does not mark imported, is called for no builtin.
		"BEGIN { *rand = sub {5} } my $x = rand(undef);\n": 1,
		// glob parses as itself, and calls the sub in its place all the same.
		"use subs 'glob'; sub glob {1} my @x = glob undef;\n":                  0,
		"use subs 'glob'; sub glob {1} my @x = glob(undef);\n":                 0,
		"BEGIN { package Q; *main::glob = sub {1} } my @x = glob undef;\n":     0,
		"BEGIN { *CORE::GLOBAL::glob = sub {1} } my @x = glob undef;\n":        0,
		"BEGIN { *CORE::GLOBAL::glob = sub {1} } my @x = CORE::glob(undef);\n": 1,
		"use constant glob => 5; my @x = glob undef;\n":                        1,
		// A lexical import ends with its block.
		"{ use builtin 'trim'; } trim(1, 2);\n":                 0,
		"{ use builtin 'trim'; trim(1, 2); }\n":                 1,
		"use builtin 'trim'; { 1 } { trim(1, 2); }\n":           1,
		"new Foo (do { use builtin 'trim'; trim(1, 2) }), 2;\n": 1, // walked once for each reading
		"sub g { use builtin 'trim'; 1 } trim(1, 2);\n":         0,
		"package P { use builtin 'trim'; } trim(1, 2);\n":       0,
		"BEGIN { builtin->import('trim') } trim(1, 2);\n":       1,
		// perl has no error of count for these three, which a feature makes builtins too.
		"use Test::More; sub evalbytes {1} evalbytes(1, 2);\n":         0,
		"use Test::More; sub __SUB__ {1} __SUB__(1);\n":                0,
		"use Test::More; sub __CLASS__ {1} __CLASS__(1);\n":            0,
		"use feature 'fc'; my $x; fc($x, $x);\n":                       1,
		"use feature 'fc'; use Test::More; my $x; fc($x, $x);\n":       0,
		"use feature 'fc'; use Test::More; my $x; CORE::fc($x, $x);\n": 1,
	} {
		if got := errorsIn(t, src); len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestFindingOnUnreadIsANote: a finding that something unread may take back is a note that names it, and an error where
// everything was read. One perl gives whatever the import does stays an error.
func TestFindingOnUnreadIsANote(t *testing.T) {
	const arity, slot = "Too many arguments for hex", "call to close: argument 1 expects Glob, got HashRef"
	for finding, call := range map[string]string{
		arity:                              "hex(1, 2);\n",
		slot:                               "close({});\n",
		"Too many arguments for main::f":   "sub f ($) {1} f(1, 2);\n",
		"Not enough arguments for main::f": "sub f ($$) {1} f(1);\n",
		"Type of arg 1 to main::f must be scalar (not constant item)": "sub f (\\$) {1} f(1);\n",
	} {
		for before, note := range map[string]bool{"": false, "use NoSuchModule; ": true, "use NoSuchModule 'foo'; ": true} {
			res, _ := analyzeLoaded(t, before+call)
			if len(res.Diagnostics) != 1 {
				t.Errorf("%s%s: %v, want one finding", before, call, res.Diagnostics)
				continue
			}
			d := res.Diagnostics[0]
			want := infer.Diagnostic{Severity: infer.Error, Message: finding}
			if note {
				want.Severity, want.Message = infer.Info, finding+", unless NoSuchModule changes that; it was not read in full: "+d.Unread.Reason
				want.Unread.Module = "NoSuchModule"
			}
			if d.Severity != want.Severity || d.Message != want.Message || d.Unread.Module != want.Unread.Module {
				t.Errorf("%s%s: %v %q, want %v %q", before, call, d.Severity, d.Message, want.Severity, want.Message)
			}
		}
	}
	for _, src := range []string{"use NoSuchModule; CORE::close({});\n", "close({}); use NoSuchModule;\n", "use NoSuchModule; my @a; @a++;\n"} {
		if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != infer.Error {
			t.Errorf("%s: %v, want an error", src, res.Diagnostics)
		}
	}
}

// TestFindingRestsOnWhatMayReachIt: a finding is a note only for an import that may bring the name into the package of
// the call, whatever sub of the name the file has, and none where the import decides which of two readings perl takes.
func TestFindingRestsOnWhatMayReachIt(t *testing.T) {
	const computed = "BEGIN { my $n = 'CORE::GLOBAL::close'; no strict 'refs'; *{$n . ''} = sub { 1 } } "
	for src, want := range map[string]string{
		"package A; use subs (map { $_ } 'close'); package B; close({});\n":                           "",
		"package A; use subs (map { $_ } 'close'); close({});\n":                                      "subs",
		"package A; use subs (map { $_ } 'foo'); package main; use if $ENV{X}, 'Named'; close({});\n": "Named",
		"package A; " + computed + "package B; close({});\n":                                          "BEGIN",
		"use if $ENV{X}, 'Named'; sub close { 1 } close({});\n":                                       "Named",
		"use feature 'fc'; package A; no feature (map { $_ } 'fc'); package B; fc('a', 1);\n":         "feature",
		"sub close { 1 } close({});\n":                                                                "",
	} {
		res, _ := analyzeLoaded(t, src)
		if len(res.Diagnostics) != 1 || res.Diagnostics[0].Unread.Module != want || (res.Diagnostics[0].Severity == infer.Error) != (want == "") {
			t.Errorf("%s: %v, want one finding, resting on %q", src, res.Diagnostics, want)
		}
	}
	const object = "package P; use NoSuchModule; sub new ($$;$) { 1 } sub f { require Foo::Bar; my $o = new Foo::Bar; }\n"
	if res, _ := analyzeLoaded(t, object); slices.Contains(codes(res.Diagnostics), infer.CodeCallArity) {
		t.Errorf("%s: %v, but perl reads Foo::Bar->new", object, res.Diagnostics)
	}
}

// TestUnreadHintsLeaveNamesKnown: an import whose hints alone are unread replaces no builtin and declares no sub, so what
// is found of one is an error. It may turn signatures on, so of a sub's own `($)` it is a note.
func TestUnreadHintsLeaveNamesKnown(t *testing.T) {
	for src, want := range map[string]infer.Severity{
		"use Test::More; hex(1, 2);\n":             infer.Error,
		"use Test::More; close({});\n":             infer.Error,
		"use Test::More; sub f ($) {1} f(1, 2);\n": infer.Info,
		"sub f ($) {1} use Test::More; f(1, 2);\n": infer.Error,
	} {
		if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != want {
			t.Errorf("%s: %v, want severity %v alone", src, res.Diagnostics, want)
		}
	}
}

// TestBuiltinArityAfterCompileError: perl stops at a module it does not find, so a builtin after it gives no error, and one
// before it does.
func TestBuiltinArityAfterCompileError(t *testing.T) {
	for src, want := range map[string]int{
		"use NoSuchModule; each();\n":                0,
		"each(); use NoSuchModule;\n":                1,
		"use NoSuchModule; sub f ($) {1} f(1, 2);\n": 0, // a prototype, or a signature
		"sub f ($) {1} f(1, 2); use NoSuchModule;\n": 1,
	} {
		l := load.LoadINC([]byte(src), load.INC{Known: true})
		if l.Error == nil {
			t.Fatalf("%q: the loader finds no error", src)
		}
		got := slices.DeleteFunc(nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: l}).Diagnostics,
			func(d infer.Diagnostic) bool { return d.Severity != infer.Error })
		if len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestBuiltinArityCountsArguments: only what certainly is one argument is counted. perl 5.42.0 takes a list as the items
// it holds for some builtins, `pipe(my ($r, $w))`, and as one for others, `localtime((1, 2))`, which it refuses, so
// neither is judged. An array is one argument as it is written, and a list of one item is that item.
func TestBuiltinArityCountsArguments(t *testing.T) {
	for src, want := range map[string]int{
		"pipe(my ($r, $w));\n":       0,
		"pipe my ($r, $w) or die;\n": 0,
		"link((1, 2));\n":            0,
		"rename qw(a b) or die;\n":   0,
		"rename(qw(a b));\n":         0,
		"symlink qw(a b);\n":         0,
		"atan2(+(1, 2));\n":          0,
		"pipe(local ($p, $q));\n":    0,
		"atan2(1 ? (1, 2) : 3);\n":   0,
		"rename(qw(a));\n":           1,
		"my @a; atan2(@a);\n":        1,
		"my $x; atan2(+$x);\n":       1,
		"atan2(1 ? 2 : 3);\n":        1,
		"localtime((1), 2);\n":       1,
		"localtime((1, 2), 2);\n":    0,
		"my $x; do($x, $x);\n":       1,
		"my $x; do($x);\n":           0,
		"my $x = do { 1, 2 };\n":     0,
		"my @a = grep { 1 } ();\n":   0,
	} {
		if got := errorsIn(t, src); len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestNoRefusalOfCompiledCalls: a call of a builtin, or of a sub with a prototype, that perl 5.42.0 compiles has neither
// refusal code, however its arguments are written. Those that end in `{1}`, a hash to perl, the chart may refuse.
func TestNoRefusalOfCompiledCalls(t *testing.T) {
	for _, f := range recorded(t, "testdata/compiled_calls.txt", 1) {
		src := f[0] + "\n"
		if s, _, err := cst.Parse([]byte(src), load.Load([]byte(src)).Scope()); (err != nil || s == nil) && strings.HasSuffix(src, "{1};\n") {
			continue
		}
		for _, d := range errorsIn(t, src) {
			if d.Code == infer.CodeCallArity || d.Code == infer.CodeRefScalarSlot {
				t.Errorf("%q: %s %s; perl compiles it", src, d.Code, d.Message)
			}
		}
	}
}

// TestAmpersandNameArity: `&is(ARG)` calls is past its prototype, so ARG is as many arguments as it has values. The call
// is reported where ARG certainly is one, as testdata/flattened_args.pl recorded of perl 5.42.0, and no other. `&is` with
// no parentheses passes on the caller's @_, as `goto &is` does, and calls nothing in `\&is`, `defined &is` and
// `exists &is`; a command is as many arguments as it prints lines. perl compiles each row but f(1), and passes the
// others reported a count their subs do not take.
func TestAmpersandNameArity(t *testing.T) {
	for _, f := range recorded(t, "testdata/flattened_args.txt", 2) {
		src := "use Test::More;\nsub two { (1, 2) }\n&is(" + f[1] + ");\n"
		want := 0
		if f[0] == "1" {
			want = 1
		}
		if got := errorsIn(t, src); len(got) != want || want == 1 && got[0].Code != infer.CodeArityMismatch {
			t.Errorf("%q: %v, want %d arity-mismatch: perl passes %s", src, got, want, f[0])
		}
	}
	for src, want := range map[string]int{
		"use Test::More; my $r = \\&is;\n":              0,
		"use Test::More; my $r = defined &is;\n":        0,
		"use Test::More; my $r = exists &is;\n":         0,
		"use Test::More; my @r = (\\&is, \\&like);\n":   0,
		"use Test::More; sub g { &is } g(1, 1);\n":      0,
		"use Test::More; sub g { goto &is } g(1, 1);\n": 0,
		"use POSIX; my $r = defined &floor;\n":          0,
		"use POSIX; my $r = defined(&POSIX::floor);\n":  0,
		"use POSIX; my $r = exists &floor;\n":           0,
		"use POSIX; my $r = \\&floor;\n":                0,
		"use POSIX; sub g { goto &floor } g(1);\n":      0,
		"use POSIX; sub g { &floor; } g(1);\n":          0,
		"use POSIX; &floor();\n":                        1,
		"sub f :prototype($$) {1} my $r = defined &f; $r = exists &f; $r = \\&f; &f; sub g { goto &f }\n": 0,
		"sub f :prototype($$) {1} &f(1);\n":                        0,
		"sub f :prototype($$) {1} f(1);\n":                         1,
		"use Test::More; &is();\n":                                 1,
		"use Test::More; my $x = 1; &is($x);\n":                    1,
		"use Test::More; &is(<<\"X\");\na $x\nb\nX\n":              1,
		"use Test::More; &is(<<`X`);\necho a; echo b\nX\n":         0, // a command's lines
		"use Test::More; &is(<<~`X`);\n  echo a; echo b\n  X\n":    0,
		"use POSIX qw(floor); &floor(Foo, 1);\n":                   1,
		"use POSIX qw(floor); use NoSuchModule; &floor(Foo, 1);\n": 0, // Foo may be a sub of its
	} {
		if got := errorsIn(t, src); len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestSocketCallsPerlRuns: perl 5.42.0's Socket runs getaddrinfo with no argument, giving an error value, and
// sockaddr_in's old form with six; it dies "Usage: Socket::getaddrinfo(host, service, hints)" with four, and "usage:"
// with five.
func TestSocketCallsPerlRuns(t *testing.T) {
	for call, want := range map[string]int{
		"getaddrinfo()":                    0,
		"getaddrinfo(1, 2, {}, 4)":         1,
		"sockaddr_in(2, 80, 127, 0, 0, 1)": 0,
		"sockaddr_in(2, 80, 127, 0, 0)":    1,
		// an eval gives a list
		`pack_sockaddr_in(eval q{80, inet_aton("127.0.0.1")})`: 0,
	} {
		for _, module := range []string{"Socket", "IO::Socket"} {
			src := "use " + module + " ':all';\nmy $x = " + call + ";\n"
			if got := errorsIn(t, src); len(got) != want {
				t.Errorf("%q: %v, want %d", src, got, want)
			}
		}
	}
}

// TestRefusalCodeDiagnosticsAreErrors: every diagnostic of a refusal's code is an Error, as perl's is.
func TestRefusalCodeDiagnosticsAreErrors(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range refusalSources(t) {
		res, _ := analyzeLoaded(t, s.src)
		for _, d := range res.Diagnostics {
			if d.Code != infer.CodeCallArity && d.Code != infer.CodeRefScalarSlot {
				continue
			}
			seen[d.Code] = true
			if d.Severity != infer.Error {
				t.Errorf("%q: %s has severity %v", s.src, d.Code, d.Severity)
			}
		}
	}
	if len(seen) != 2 {
		t.Errorf("codes reported: %v, want both", seen)
	}
}

// wantCodes reports each source whose errors are not of the one code given, or not none where that is "".
func wantCodes(t *testing.T, sources map[string]string) {
	t.Helper()
	for src, code := range sources {
		var want []string
		if code != "" {
			want = []string{code}
		}
		if got := codes(errorsIn(t, src)); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", src, got, want)
		}
	}
}

// TestCallArityOnlyWhenEveryReadingContradicts: `new Foo (1), 2` is two arguments, or one where `new` takes the 2, so
// only a prototype that takes neither count is an error. perl 5.42.0 compiles those with none, but for the last, which
// it refuses and the walk misses, since it does not know which reading is perl's.
func TestCallArityOnlyWhenEveryReadingContradicts(t *testing.T) {
	wantCodes(t, map[string]string{
		"sub f($$) {} f(new Foo (1), 2);\n":               "",
		"sub f($$$) {} f(1, new Foo (1), 2);\n":           "",
		"sub f($$$) {} f(new Foo (1), new Bar (2), 3);\n": "",
		"sub f(\\$$) {} f(new Foo (1), 2);\n":             "",
		"sub f($$$) {} f(new Foo (1), 2);\n":              infer.CodeCallArity,
		"sub f($$) {} f(new Foo 1, 2);\n":                 infer.CodeCallArity,
		"sub f($) {} f(new Foo 1, 2);\n":                  "",
		"sub f($$) {} f(new Foo (1), 2, 3);\n":            "",
	})
}

// TestParenthesizedPrototypeMayBeSignature: what is in parentheses after a sub's name says nothing of its arguments
// where something before it that was not read may have turned signatures on: an import, a condition, a BEGIN block, a
// module that is not there. perl 5.42.0 compiles each source with no error here where it does turn them on, and
// refuses the others.
func TestParenthesizedPrototypeMayBeSignature(t *testing.T) {
	const no = infer.CodeCallArity
	wantCodes(t, map[string]string{
		"sub f ($$) {1} f(1);\n":                                                                        no,
		"sub f ($$) {1} use Test::More; f(1);\n":                                                        no,
		"sub f ($) {1} use Test::More; f(1, 2);\n":                                                      no,
		"use Test::More; sub f :prototype($) {1} f(1, 2);\n":                                            no,
		"use Test::More; my sub f :prototype($) {1} f(1, 2);\n":                                         no,
		"my sub f ($) {1} f(1, 2);\n":                                                                   no,
		"use strict; use warnings; sub f ($) {1} f(1, 2);\n":                                            no,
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
		"use feature 'signatures'; sub f ($x) {1} f(1, 2);\n":                                           "",
		// a block that is not read cannot undefine a lexical sub
		"my sub f ($) {1} BEGIN { foo() if 0 } f(1, 2);\n": no,
		// a sub of a node past the bound, after a block that is not read
		nestedPrints(7, "do { sub f :prototype($) {1} 1 }") + " f(1, 2);\n": no,
		nestedPrints(7, "do { sub f ($) {1} 1 }") + " f(1, 2);\n":           "",
	})
}

// TestArityOfRequiredFilesSub: the error names a sub of a required file in the package that requires the file, and an
// imported sub in its module, as perl 5.42.0 has each row.
func TestArityOfRequiredFilesSub(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"dir/lib.pl": "sub tw ($) {1}\n1;\n",
		"dir/plain":  "sub tw ($) {1}\n1;\n",
		"lib.pl":     "sub tw ($) {1}\n1;\n",
		"Nop.pm":     "sub tw ($) {1}\n1;\n",
		"Ex.pm":      "package Ex; require Exporter; our @ISA = 'Exporter'; our @EXPORT = 'tw'; sub tw ($) {1}\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for src, want := range map[string]string{
		"BEGIN { require './lib.pl' } tw(1, 2);\n":            "main::tw",
		"BEGIN { require 'lib.pl' } tw(1, 2);\n":              "main::tw",
		"BEGIN { do './lib.pl' } tw(1, 2);\n":                 "main::tw",
		"package X; BEGIN { require './lib.pl' } tw(1, 2);\n": "X::tw",
		"package X; use Nop; tw(1, 2);\n":                     "X::tw",
		"use Ex; tw(1, 2);\n":                                 "Ex::tw",
		"BEGIN { require 'dir/lib.pl' } tw(1, 2);\n":          "main::tw",
	} {
		l := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Cwd: dir})
		got := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: l}).Diagnostics
		if len(got) != 1 || got[0].Message != "Too many arguments for "+want {
			t.Errorf("%q: %v, want too many arguments for %s", src, got, want)
		}
	}
	// perl names this one main::tw too, but the loader reads no file but a `.pl`.
	src := "BEGIN { require 'dir/plain' } tw(1, 2);\n"
	l := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Cwd: dir})
	if got := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: l}).Diagnostics; len(got) > 0 {
		t.Errorf("%q: %v, want nothing", src, got)
	}
}

// TestModulePrototypeMayBeSignature: a sub of a module or a required file has no known prototype where it stands in
// parentheses and something before it there that was not read may have turned signatures on for itself. perl 5.42.0
// compiles every call that has no error here, and refuses the others.
func TestModulePrototypeMayBeSignature(t *testing.T) {
	const (
		exports = "our @ISA = 'Exporter'; our @EXPORT = 'tw'; require Exporter; "
		bits    = "BEGIN { $^H{feature_signatures} = 1; $^H |= 0x1c020000 } "

		lexically = "sub import { builtin::export_lexically(tw => \\&tw) } "
	)
	dir := t.TempDir()
	for name, text := range map[string]string{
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
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text+"\n1;\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for src, want := range map[string]string{
		"use A; tw(1);\n":                                 "",
		"use B; tw(1);\n":                                 "",
		"use C; tw(1);\n":                                 "",
		"use D; tw(1);\n":                                 "",
		"use E; tw(1);\n":                                 "",
		"BEGIN { require 'zs1.pl' } tw(1);\n":             "",
		"BEGIN { require './zs1.pl' } tw(1);\n":           "",
		"use F; tw(1);\n":                                 infer.CodeCallArity,
		"use G; tw(1);\n":                                 infer.CodeCallArity,
		"use H; tw(1);\n":                                 "",
		"use I; tw(1);\n":                                 infer.CodeCallArity,
		"use J; tw(1);\n":                                 "",
		"use K; tw(1);\n":                                 infer.CodeCallArity,
		"use L; tw(1);\n":                                 "",
		"use M; tw(1);\n":                                 infer.CodeCallArity,
		"use C; C::tw(1);\n":                              "",
		"use G; G::tw(1);\n":                              infer.CodeCallArity,
		"use C; BEGIN { *g = \\&tw } g(1);\n":             "",
		"use G; BEGIN { *g = \\&tw } g(1);\n":             infer.CodeCallArity,
		bits + "sub f () {1} BEGIN { *g = \\&f } g(1);\n": "",
		"sub f () {1} BEGIN { *g = \\&f } g(1);\n":        infer.CodeCallArity,
		bits + "BEGIN { *g = sub () {1} } g(1);\n":        "",
		"BEGIN { *g = sub () {1} } g(1);\n":               infer.CodeCallArity,
		bits + "BEGIN { if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} } } g(1);\n": "",
		"BEGIN { if ($ENV{N}) { *g = sub () {1} } else { *g = sub () {2} } } g(1);\n":        infer.CodeCallArity,
		"use P; tw(1);\n": infer.CodeCallArity,
		"use Exporter 'import'; sub f () {1} f(1);\n": infer.CodeCallArity,
		"use N; N::g(1);\n":                           "",
		"use O; O::g(1);\n":                           infer.CodeCallArity,
		bits + "sub f () {1} use subs 'f'; f(1);\n":   "",
		"sub f () {1} use subs 'f'; f(1);\n":          infer.CodeCallArity,
	} {
		l := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Cwd: dir})
		got := codes(slices.DeleteFunc(nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: l}).Diagnostics,
			func(d infer.Diagnostic) bool { return d.Severity != infer.Error }))
		if want == "" && len(got) > 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%q: %v, want %q", src, got, want)
		}
	}
}

// TestRefScalarSlot: what perl 5.42.0 refuses as no scalar lvalue, and what it takes.
func TestRefScalarSlot(t *testing.T) {
	const no = infer.CodeRefScalarSlot
	wantCodes(t, map[string]string{
		"sub f (\\$); my $x; f(\"a$x\");\n":                                   no,
		"sub f (\\$); f(<<\"X\");\na\nX\n":                                    no,
		"sub f (\\$); my $r; f($r->@*);\n":                                    no,
		"sub f (\\$); my $r; f($r->%*);\n":                                    no,
		"sub f (\\$); my $r; f($r->$*);\n":                                    "",
		"sub f (\\$); my $r; f($#$r);\n":                                      "",
		"sub f (\\$); f(undef);\n":                                            "",
		"sub f (\\$); f(my ($q));\n":                                          "",
		"sub f ($;\\$) {} f(1, 2);\n":                                         no,
		"sub f ($;\\$) {} my $x; f(1, $x);\n":                                 "",
		"my @a; @a ||= 1;\n":                                                  no,
		"my @a; my $x = @a++;\n":                                              no,
		"my $x; !$x += 1;\n":                                                  no,
		"my $x = 1; -$x++;\n":                                                 "",
		"my ($x, $y); ($x ? $x : $y)++;\n":                                    "",
		"my $h = {}; $h->{x} //= 1; $$h{y}++;\n":                              "",
		"sub g; ++g();\n":                                                     no,
		"sub g {} sub g :lvalue; ++g();\n":                                    no,
		"sub g :lvalue; sub g {} ++g();\n":                                    "",
		"sub g :method :lvalue {my $x} ++g();\n":                              "",
		"BEGIN { *g = sub :lvalue { my $x } } sub g; ++g();\n":                "",
		"sub g {} BEGIN { undef *g; *g = sub :lvalue { my $x } } ++g();\n":    "",
		"sub g {} BEGIN { *{\"g$ENV{N}\"} = sub :lvalue { my $x } } ++g();\n": "",
	})
}

// TestRefScalarSlotMissed: perl 5.42.0 refuses each of these as no scalar lvalue, and the walk reports none.
func TestRefScalarSlotMissed(t *testing.T) {
	wantCodes(t, map[string]string{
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
}
