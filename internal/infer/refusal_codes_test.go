// ABOUTME: Tests that AnalyzeNode reports the calls perl 5.42.0 refuses and the chart accepts, by code, and no valid one.
// ABOUTME: testdata/refusal_codes.pl and testdata/builtin_arity.pl recorded perl's verdicts.
package infer_test

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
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
// for the same reason, for none to six arguments. Where perl has another error first, "x", nothing is asked.
func TestBuiltinArityIsPerls(t *testing.T) {
	for _, f := range recorded(t, "testdata/builtin_arity.txt", 3) {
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

// TestBuiltinArityOverridden: a builtin's count is judged only where the word certainly is the builtin. What may bring
// a sub of its name in its place holds the error: an import that names it, and one, or a BEGIN block, whose names are
// not read. An import whose hints alone are not read, `use Test::More`, may only turn off the feature that makes fc,
// any or all a builtin. CORE::each is always the builtin.
func TestBuiltinArityOverridden(t *testing.T) {
	for src, want := range map[string]int{
		"each();\n":                                                    1,
		"use subs 'each'; each();\n":                                   0,
		"use subs 'each'; CORE::each();\n":                             1,
		"each(); use subs 'each';\n":                                   1,
		"use NoSuchModule; each();\n":                                  0,
		"use NoSuchModule; CORE::each();\n":                            1,
		"each(); use NoSuchModule;\n":                                  1,
		"use Test::More; each();\n":                                    1,
		"BEGIN { *{\"CORE::GLOBAL::$ENV{N}\"} = sub {1} } each();\n":   0,
		"use feature 'fc'; my $x; fc($x, $x);\n":                       1,
		"use feature 'fc'; use Test::More; my $x; fc($x, $x);\n":       0,
		"use feature 'fc'; use Test::More; my $x; CORE::fc($x, $x);\n": 1,
	} {
		if got := errorsIn(t, src); len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestBuiltinArityAfterCompileError: perl stops at a module it does not find, so a builtin after it is not judged, and one
// before it is.
func TestBuiltinArityAfterCompileError(t *testing.T) {
	for src, want := range map[string]int{
		"use NoSuchModule; each();\n": 0,
		"each(); use NoSuchModule;\n": 1,
	} {
		l := load.LoadINC([]byte(src), load.INC{Known: true})
		if l.Error == nil {
			t.Fatalf("%q: the loader finds no error", src)
		}
		got := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: l}).Diagnostics
		if len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// TestBuiltinArityCountsArguments: perl 5.42.0 counts what a parenthesized list that is the whole list of some builtins
// holds, `pipe(my ($r, $w))`, and as one that of others, `localtime((1, 2))`, which it refuses, so neither is judged;
// a list of one item is that item.
func TestBuiltinArityCountsArguments(t *testing.T) {
	for src, want := range map[string]int{
		"pipe(my ($r, $w));\n":       0,
		"pipe my ($r, $w) or die;\n": 0,
		"link((1, 2));\n":            0,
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

// TestAmperCallCountsOneValue: `&is(ARG)` calls is past its prototype, so ARG is as many arguments as it has values.
// The call is reported where ARG certainly is one, as testdata/flattened_args.pl recorded of perl 5.42.0, and no other.
func TestAmperCallCountsOneValue(t *testing.T) {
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
}

// TestBareAmperIsNotCounted: `&is` with no parentheses passes on the caller's @_, and calls nothing in `\&is`,
// `defined &is` and `exists &is`; a command is as many arguments as it prints lines. perl 5.42.0 compiles each, and
// passes those reported a count their subs do not take.
func TestBareAmperIsNotCounted(t *testing.T) {
	for src, want := range map[string]int{
		"use Test::More; my $r = \\&is;\n":                         0,
		"use Test::More; my $r = defined &is;\n":                   0,
		"use Test::More; my $r = exists &is;\n":                    0,
		"use Test::More; my @r = (\\&is, \\&like);\n":              0,
		"use Test::More; sub g { &is } g(1, 1);\n":                 0,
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
	} {
		for _, module := range []string{"Socket", "IO::Socket"} {
			src := "use " + module + " ':all';\nmy $x = " + call + ";\n"
			if got := errorsIn(t, src); len(got) != want {
				t.Errorf("%q: %v, want %d", src, got, want)
			}
		}
	}
}
