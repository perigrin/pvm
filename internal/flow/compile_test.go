// ABOUTME: Tests of what is reported as perl refuses it while it compiles, against what perl 5.42.0 was recorded to say.
// ABOUTME: TestCarriedOver holds what was found true of internal/infer's reports and has to stay so.

package flow

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// reported is what the analysis of src reports, on an empty @INC.
func reported(t *testing.T, src string) []source.Diagnostic {
	t.Helper()
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	return a.Diagnostics
}

// errorsIn is the codes of the errors among them.
func errorsIn(t *testing.T, src string) (out []string) {
	t.Helper()
	for _, d := range reported(t, src) {
		if d.Severity == source.Error {
			out = append(out, d.Code)
		}
	}
	return out
}

// recorded is the lines of a file perl recorded, each split at its tabs.
func recorded(t *testing.T, file string, fields int) (out [][]string) {
	t.Helper()
	text, err := os.ReadFile("../infer/testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(text)) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(f) != fields {
			t.Fatalf("%s: %q: %d fields, want %d", file, line, len(f), fields)
		}
		out = append(out, f)
	}
	return out
}

// files writes files, by their names, to a directory of the test.
func files(t *testing.T, texts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range texts {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCarriedOver(t *testing.T) {
	t.Run("the arity of a builtin", func(t *testing.T) {
		for _, f := range recorded(t, "builtin_arity.txt", 3) {
			name, args := f[0], []string{f[1], "$x", "$x", "$x", "$x", "$x"}
			for n, verdict := range f[2] {
				if verdict == 'x' { // perl has another error first
					continue
				}
				src := "no strict; use feature ':all'; my ($x, @a, %h); " + name + "(" + strings.Join(args[:n], ", ") + ");\n"
				got := ""
				for _, d := range reported(t, src) {
					if d.Code == source.CodeCallArity && d.Severity == source.Error {
						got += d.Message
					}
				}
				if want := map[rune]string{'y': "", '<': "Not enough arguments for " + name, '>': "Too many arguments for " + name}[verdict]; got != want {
					t.Errorf("%q: %q, want %q", src, got, want)
				}
			}
		}
	})
	t.Run("how many arguments there are", func(t *testing.T) {
		counts(t, map[string]int{
			"not();\n": 0, "CORE::not();\n": 0, "!();\n": 0, "do();\n": 0, "CORE::do();\n": 0, "do {};\n": 0,
			"do \"f\";\n": 0, "my $x; not($x, $x);\n": 0, "each();\n": 1, "my $x; do($x, $x);\n": 1, "getprotobynumber();\n": 1,
			"pipe(my ($r, $w));\n": 0, "pipe my ($r, $w) or die;\n": 0, "link((1, 2));\n": 0, "rename qw(a b) or die;\n": 0,
			"rename(qw(a b));\n": 0, "symlink qw(a b);\n": 0, "atan2(+(1, 2));\n": 0, "pipe(local ($p, $q));\n": 0,
			"atan2(1 ? (1, 2) : 3);\n": 0, "rename(qw(a));\n": 1, "my @a; atan2(@a);\n": 1, "my $x; atan2(+$x);\n": 1,
			"atan2(1 ? 2 : 3);\n": 1, "localtime((1), 2);\n": 1, "localtime((1, 2), 2);\n": 0, "my $x; do($x);\n": 0,
			"my $x = do { 1, 2 };\n": 0, "my @a = grep { 1 } ();\n": 0, "my $x; atan2(\"a$x\");\n": 1, "atan2(`ls`);\n": 0,
			"if (0) { each() }\n": 1, "exit; each();\n": 1, "sub f { each() }\n": 1,
		})
	})
	t.Run("a builtin that is replaced", func(t *testing.T) {
		counts(t, map[string]int{
			"use subs 'each'; each();\n": 0, "use subs 'each'; CORE::each();\n": 1, "each(); use subs 'each';\n": 1,
			"use NoSuchModule; each();\n": 0, "use NoSuchModule; CORE::each();\n": 1, "each(); use NoSuchModule;\n": 1,
			"use Test::More; each();\n":                                  1,
			"BEGIN { *{\"CORE::GLOBAL::$ENV{N}\"} = sub {1} } each();\n": 0,
			"lock();\n": 1, "sub lock {1} lock();\n": 0, "sub lock; lock();\n": 0, "sub lock {1} CORE::lock();\n": 1,
			"package Q; sub lock {1} lock();\n": 0, "package Q; sub lock {1} package main; lock();\n": 1,
			"package CORE::GLOBAL; use subs 'lc'; package main; lc(1, 2);\n":       0,
			"package CORE::GLOBAL; use subs 'lc'; package main; CORE::lc(1, 2);\n": 1,
			"lc(1, 2); package CORE::GLOBAL; use subs 'lc';\n":                     1,
			"use constant log => 5; my $x = log * 3; $x = log -3;\n":               0,
			"use constant { ref => 2 }; my $s; $s = ref $s; $s = ref +{a => 1};\n": 0,
			"use constant hex => 5; my $x = hex \"ff\";\n":                         0,
			"BEGIN { *CORE::GLOBAL::exit = sub ($$) {1} } exit(1, 2);\n":           0,
			"use Test::More; sub evalbytes {1} evalbytes(1, 2);\n":                 0,
			"use Test::More; sub __SUB__ {1} __SUB__(1);\n":                        0,
			"use feature 'fc'; my $x; fc($x, $x);\n":                               1,
			"use feature 'fc'; use Test::More; my $x; fc($x, $x);\n":               0,
			"use feature 'fc'; use Test::More; my $x; CORE::fc($x, $x);\n":         1,
			"{ package Q; use subs 'each'; } each();\n":                            1,
			"package Q { use subs 'each'; } each();\n":                             1,
			"{ package Q; sub lock {1} } lock();\n":                                1,
		})
	})
	t.Run("something that is not read", func(t *testing.T) {
		notes(t, map[string]string{
			"hex(1, 2);\n": "Too many arguments for hex",
		})
		for src, want := range map[string]string{
			"package A; use subs (map { $_ } 'hex'); package B; hex(1, 2);\n":                           "",
			"package A; use subs (map { $_ } 'hex'); hex(1, 2);\n":                                      "subs",
			"package A; use subs (map { $_ } 'foo'); package main; use if $ENV{X}, 'Named'; hex(1, 2);": "Named",
			"use Test::More; hex(1, 2);\n":                                                              "",
			"hex(1, 2); use NoSuchModule;\n":                                                            "",
		} {
			if got := reported(t, src); len(got) != 1 || got[0].Unread.Module != want || (got[0].Severity == source.Error) != (want == "") {
				t.Errorf("%q: %v, want one that rests on %q", src, got, want)
			}
		}
	})
}

// counts checks how many errors each program has.
func counts(t *testing.T, programs map[string]int) {
	t.Helper()
	for src, want := range programs {
		if got := errorsIn(t, src); len(got) != want {
			t.Errorf("%q: %v, want %d", src, got, want)
		}
	}
}

// notes checks that each program has the one error given, and a note after a module that is not found.
func notes(t *testing.T, programs map[string]string) {
	t.Helper()
	for src, message := range programs {
		for before, note := range map[string]bool{"": false, "use NoSuchModule; ": true, "use NoSuchModule 'foo'; ": true} {
			severity, want := source.Error, message
			if note {
				severity, want = source.Info, message+", unless NoSuchModule, which is not found, changes that"
			}
			if got := reported(t, before+src); len(got) != 1 || got[0].Severity != severity || got[0].Message != want {
				t.Errorf("%s%s: %v, want %v %q", before, src, got, severity, want)
			}
		}
	}
}

// TestResult: what an analysis has besides its types, and that a report is given once, at its place, in the file's order.
func TestResult(t *testing.T) {
	src := "use NoSuchModule;\nnew Foo (each()), 2;\nfor (1, 2) { CORE::each() }\nCORE::hex(1, 2);\n"
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	if a.SPPF == nil || a.Loaded == nil || len(a.Loaded.Unread) != 1 {
		t.Errorf("the parse is %v and what was loaded %v", a.SPPF, a.Loaded)
	}
	var got []string
	for _, d := range a.Diagnostics {
		got = append(got, d.Severity.String()+" "+src[d.StartByte:d.EndByte])
	}
	if want := []string{"info each()", "error CORE::each()", "error CORE::hex(1, 2)"}; !slices.Equal(got, want) {
		t.Errorf("reported at %q, want %q", got, want)
	}
	if d := a.Diagnostics[0]; d.Kept == "" || d.Unread.Module != "NoSuchModule" {
		t.Errorf("the note is %+v", d)
	}
}

// TestQuiet: which warnings are off at the last `here`.
func TestQuiet(t *testing.T) {
	both := quiet{uninitialized: true, numeric: true}
	for src, want := range map[string]quiet{
		"here":                                           {},
		"no warnings; here":                              both,
		"no warnings 'numeric'; here":                    {numeric: true},
		"no warnings qw(uninitialized io); here":         {uninitialized: true},
		"no warnings 'io'; here":                         {},
		"no warnings (); here":                           {},
		"no warnings $x; here":                           both,
		"no warnings; use warnings 'numeric'; here":      {uninitialized: true},
		"no warnings; use warnings; here":                {},
		"no warnings; use warnings FATAL => 'all'; here": {},
		"use warnings qw(all -numeric); here":            {numeric: true},
		"no warnings; use v5.36; here":                   {},
		"no warnings; use v5.30; here":                   both,
		"{ no warnings; } here":                          {},
		"{ no warnings; { here } }":                      both,
		"sub f { no warnings; } here":                    {},
		"no warnings; sub f { use warnings; } here":      both,
		"package P { no warnings; } here":                {},
		"if (1) { no warnings } here":                    {},
	} {
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		c := compile(a.SPPF.Root(), []byte(src), a.Loaded, nil, nil)
		if got := c.quietAt(strings.LastIndex(src, "here")); got != want {
			t.Errorf("%s: %+v, want %+v", src, got, want)
		}
	}
}

// TestStop: an analysis that is stopped anywhere gives the error it was stopped by, and what it leaves in the cache
// serves the next.
func TestStop(t *testing.T) {
	dir := files(t, map[string]string{
		"Mod.pm":   "package Mod;\nuse Exporter 'import';\nuse Other;\nour @EXPORT = 'f';\nsub f ($) { Other::g(1) }\n1;\n",
		"Other.pm": "package Other;\nsub g { [] }\n1;\n",
	})
	inc, stopped := load.INC{Include: []string{dir}}, errors.New("stopped")
	src := []byte("use Mod;\nmy $x = f(1);\nhex(1, 2);\n" + strings.Repeat("$x = f($x) + 1 if $x;\n", 200) + "#: $x\n")
	question := Question{Byte: len(src) - 6, Expr: "$x"}
	say := func(a *Analysis) string {
		return a.Type(0).String() + strconv.Itoa(len(a.Diagnostics)) + a.Diagnostics[0].Message
	}
	asked, at := 0, 0
	o := Options{Stop: func() error {
		if asked++; asked == at { // once: what is asked after it must not go on
			return stopped
		}
		return nil
	}}
	whole, err := o.Analyze("main.pl", src, load.NewModuleCache(), inc, question)
	if err != nil {
		t.Fatal(err)
	}
	all, kept := asked, load.NewModuleCache()
	if all < 50 {
		t.Fatalf("asked %d times, want more to stop at", all)
	}
	for at = 1; at <= all; at += max(1, all/80) {
		for _, cache := range []*load.ModuleCache{load.NewModuleCache(), kept} {
			asked = 0
			if a, err := o.Analyze("main.pl", src, cache, inc, question); asked >= at && (a != nil || !errors.Is(err, stopped)) {
				t.Fatalf("stopped at %d of %d: %v, %v", at, all, a, err)
			}
			a, err := Analyze("main.pl", src, cache, inc, question)
			if err != nil || say(a) != say(whole) || !reflect.DeepEqual(a.Loaded.Unread, whole.Loaded.Unread) {
				t.Fatalf("after a stop at %d of %d: %v, %v", at, all, a, err)
			}
		}
	}
}
