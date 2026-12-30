// ABOUTME: Tests of what is reported as perl refuses it while it compiles, against what perl 5.42.0 was recorded to say.
// ABOUTME: TestCarriedOver holds what was found true of internal/infer's reports and has to stay so.

package flow

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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
	both := quiet{uninitialized: true, numeric: true, misc: true, syntax: true}
	since := both // a version turns `strict refs` on
	since.refs = true
	for src, want := range map[string]quiet{
		"here":                                           {},
		"no warnings; here":                              both,
		"no warnings 'numeric'; here":                    {numeric: true},
		"no warnings qw(uninitialized io); here":         {uninitialized: true},
		"no warnings 'io'; here":                         {},
		"no warnings (); here":                           {},
		"no warnings $x; here":                           both,
		"no warnings; use warnings 'numeric'; here":      {uninitialized: true, misc: true, syntax: true},
		"no warnings 'misc'; here":                       {misc: true},
		"no warnings 'syntax'; here":                     {syntax: true},
		"no warnings; use warnings; here":                {},
		"no warnings; use warnings FATAL => 'all'; here": {},
		"use warnings qw(all -numeric); here":            {numeric: true},
		"no warnings; use v5.36; here":                   {refs: true},
		"no warnings; use v5.30; here":                   since,
		"use strict; here":                               {refs: true, refsNamed: true},
		"use strict 'vars'; here":                        {},
		"use strict; no strict 'refs'; here":             {refsNamed: true},
		"use strict; no strict $x; here":                 {refsNamed: true},
		"use strict; { no strict; } here":                {refs: true, refsNamed: true},
		"no strict 'refs'; use v5.36; here":              {refsNamed: true},
		"use strict; BEGIN { strict->unimport } here":    {refsNamed: true},
		"BEGIN { warnings->unimport } here":              both,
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

// TestStopWhileReporting: what finds out whether a report is certain asks whether to stop as often as the rest.
func TestStopWhileReporting(t *testing.T) {
	src := "my %h = (k => 1); delete $h{k}; my $n = 0;\n" + strings.Repeat("if (exists $h{k}) { $n = $h{k} + 1 }\n", 400)
	asked := 0
	a, err := Options{Stop: func() error { asked++; return nil }}.Analyze("x.pl", []byte(src), nil, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	if a.run.walked < 400*400 {
		t.Errorf("walked %d, which does not count the look at each operation for each report", a.run.walked)
	}
	if asked < a.run.walked/1000 {
		t.Errorf("asked %d times, and walked %d", asked, a.run.walked)
	}
}

// TestStopInTime: a deadline ends the largest pieces of work soon after it has passed, wherever that is.
func TestStopInTime(t *testing.T) {
	late := errors.New("late")
	each := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	classes := func(n int) string {
		return each(n, "package C%[1]d; use overload '+' => sub { C%[1]d->new($_[0]{v}) }, '\"\"' => sub { $_[0]{v} };\nsub new { my ($c, $v) = @_; bless { v => $v }, $c }\nsub m { my $s = shift; $s->{v} = $_[0] + 1; $s->other(@_) }\n") +
			"package main;\nmy $o = shift; " + each(n, "$o = C%d->new($o); $o->m($o + 1);\n")
	}
	for name, src := range map[string]string{
		"13 keys":     "my $x = shift; print $x" + each(13, "->{k%d}") + ";",
		"200 keys":    "my $x = shift; print $x" + each(200, "->{k%d}") + ";",
		"300 classes": classes(300),
		"variables":   each(4000, "my $v%d = 1;\n") + each(4000, "if (@ARGV) { $v%[1]d = undef }\n") + each(4000, "print $v%d;\n"),
		"names":       each(1500, "my $v%[1]d = 1; my $r%[1]d = \\$v%[1]d;\n") + each(1500, "if (@ARGV) { ${$r%[1]d} = 'a' }\n") + each(1500, "print $v%d;\n"),
	} {
		t.Run(name, func(t *testing.T) {
			src, kept := []byte("use List::Util 'first';\nmy $z = first { 1 } @ARGV;\n"+src+"\n#"), load.NewModuleCache()
			say := func(a *Analysis, err error) string {
				if err != nil {
					t.Fatal(err)
				}
				return fmt.Sprint(a.Type(0), a.Type(1), a.GaveUp(), a.run.steps, len(a.Diagnostics))
			}
			questions := []Question{{Byte: len(src) - 1, Expr: "$x"}, {Byte: len(src) - 1, Expr: "$z"}}
			from := time.Now()
			asked := 0
			first, err := Options{Stop: func() error { asked++; return nil }}.Analyze("x.pl", src, load.NewModuleCache(), readFrom, questions...)
			all, whole := time.Since(from), say(first, err)
			if asked < first.run.steps/1000 {
				t.Errorf("asked %d times in %d steps", asked, first.run.steps)
			}
			for _, part := range []time.Duration{4, 2} {
				var end time.Time
				from := time.Now()
				a, err := Options{Stop: func() error {
					if time.Since(from) < all/part {
						return nil
					}
					if end.IsZero() {
						end = time.Now()
					}
					return late
				}}.Analyze("x.pl", src, kept, readFrom, questions...)
				if took := time.Since(from) - all/part; !end.IsZero() && (a != nil || !errors.Is(err, late) || took > time.Second) {
					t.Errorf("stopped after %v of %v: %v more, %v", all/part, all, took, err)
				}
			}
			if got := say(Analyze("x.pl", src, kept, readFrom, questions...)); got != whole {
				t.Errorf("after a stop %s, want %s", got, whole)
			}
		})
	}
}
