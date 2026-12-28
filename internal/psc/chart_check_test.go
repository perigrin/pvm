// ABOUTME: Tests of what psc check says of imports that were not read in full.
// ABOUTME: Each file is checked with a lib directory of its own and no perl resolved.

package psc

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"weak"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/perltest"
)

// TestUnreadImportNote: an import not read in full gets a note only where the file uses a name nothing read declares,
// at the first such name, and naming only the import whose list names it where one does.
func TestUnreadImportNote(t *testing.T) {
	lib := t.TempDir()
	for name, src := range map[string]string{
		"Open.pm":  "package Open;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
		"Vars.pm":  "package Vars;\nuse Exporter 'import';\nour @EXPORT = qw($v @w);\nour ($v, @w);\n1;\n",
		"Other.pm": "package Other;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'b' }\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const both = "use Open;\nuse Other;\n"
	for _, c := range []struct{ name, src, want string }{
		{"nothing used", both + "my $x = 1;\nsub own { 1 }\nown($x);\nlater();\nsub later { 1 }\n", ""},
		{"a call", both + "foo(1);\nfoo(2);\nbar(3);\n",
			"3: psc cannot tell what `foo` and `bar` are; they may come from Other, which psc cannot read in full"},
		{"a call the parse rests on", both + "foo \"a\", 1;\n", "3: psc cannot tell what `foo` is; it may come from Other, which psc cannot read in full"},
		{"a word", both + "use strict;\nmy $x = FOO;\n", "4: psc cannot tell what `FOO` is; it may come from Other, which psc cannot read in full"},
		{"a variable", both + "use strict;\n$main = 1;\n", "4: psc cannot tell what `$main` is; it may come from Other, which psc cannot read in full"},
		{"one the list names", "use Open;\nuse Other qw(foo);\nfoo(1);\n", "3: psc cannot tell what `foo` is; it may come from Other, which psc cannot read in full"},
		{"variables imports bring", "use strict;\nuse Config;\nuse Vars;\n" + both + "my $x = \"$Config{a} $v @w\";\nmy $y = $Config{a} . $v . $w[0];\n", ""},
		{"a sub of the file's C code", both + "require XSLoader;\nXSLoader::load('main');\nfoo(1);\n", ""},
		{"another package's C code", "package P;\nXSLoader::load();\npackage main;\n" + both + "foo(1);\n",
			"6: psc cannot tell what `foo` is; it may come from Other, which psc cannot read in full"},
		{"a sub asked for", both + "my $x = defined &foo;\nexists &foo;\nundef &foo;\n", ""},
		{"a string a => makes", both + "my @x = (a => 1, b =>);\n", ""},
		{"a builtin the file overrides everywhere", "BEGIN { *CORE::GLOBAL::exit = sub { die 'x' }; }\npackage P;\nexit 3;\n", ""},
		{"a builtin overridden after the word", "sleep 3;\nBEGIN { *CORE::GLOBAL::sleep = sub (;$) { 1 }; }\nsleep;\n", ""},
		{"a standard handle", both + "print STDERR (1);\n", ""},
		{"one before the import", "foo(1);\nuse Open;\n", ""},
		{"another package's", "package P;\nuse Open;\npackage main;\nfoo(1);\n", ""},
		{"another package's, the module's code unread", "package P;\nuse Nope;\npackage main;\nfoo(1);\n",
			"4: psc cannot tell what `foo` is; it may come from Nope, which is not found"},
		{"a sub of a package that is not the unread module's", "use Nope;\nUNIVERSAL::isa(1, 2);\nP::foo(1);\n", ""},
		{"a sub of the unread module", "use Nope;\nNope::foo(1);\n", "2: psc cannot tell what `Nope::foo` is; it may come from Nope, which is not found"},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check(c.name, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got []string
		for _, d := range diags {
			if d.Code == CodeUnreadImport {
				if d.Severity != infer.Info {
					t.Errorf("%s: %s is no note", c.name, d.Message)
				}
				line := 1 + strings.Count(c.src[:d.StartByte], "\n")
				got = append(got, string(rune('0'+line))+": "+d.Message)
			}
		}
		if c.want == "" && len(got) > 0 || c.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], c.want)) {
			t.Errorf("%s: notes\n%s\nwant %q", c.name, strings.Join(got, "\n"), c.want)
		}
	}
}

// TestNotesSayWhatSettlesThem: each kind of note says what the user can do about it.
func TestNotesSayWhatSettlesThem(t *testing.T) {
	lib := t.TempDir()
	for name, src := range map[string]string{
		"My/Dyn.pm": "package My::Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(lib, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ name, src, code, want string }{
		{"a missing module", "use Nope::X;\nfoo(1);\n", CodeUnreadImport, "install Nope::X, or name its directory with -I"},
		{"a module not read in full", "use My::Dyn;\nfoo(1);\n", CodeUnreadImport, "if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`"},
		{"a condition", "use if $ENV{X}, 'My::Dyn' => 'a';\nfoo(1);\n", CodeUnreadImport, "if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`"},
		{"the rest of a file", "use My::Dyn;\nfoo 'a', 1;\nmy $x = ;\n", "syntax", "if a sub is missing, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`; syntax that a module adds cannot be declared, and `perl -c` says whether perl accepts the file"},
		{"a BEGIN block", "BEGIN { eval compute() }\nfoo(1);\n", CodeUnreadImport, "if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`"},
		{"a variable", "use strict;\nuse My::Dyn;\n@w = 1;\n", CodeUnreadImport, "if `@w` does come from there, write `our @w;` before what brings it, in the same package"},
		{"a sub named as a word that needs a feature", "use My::Dyn;\nclass(1);\n", CodeUnreadImport, "if `class` does come from there, write `sub class;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub class($$);`"},
		{"a word that needs a feature", "use My::Dyn;\nclass Foo { }\n", CodeUnreadImport, "for `class`, write `use feature 'class';`"},
		{"each kind of name", "use strict;\nuse My::Dyn;\nfoo(@w);\nbar(1);\n", CodeUnreadImport, "if `foo` does come from there, write `sub foo;` before what brings it, in the same package, with the sub's prototype if it has one, as in `sub foo($$);`; if `@w` does come from there, write `our @w;` before what brings it, in the same package; likewise for the others"},
		{"a finding a module that is found may take back", "use My::Dyn;\nhex(1, 2);\n", infer.CodeCallArity, "correct the call; where it is meant for perl's own builtin, write that as `CORE::hex($x)` for `hex($x)`, and psc knows which sub is called"},
		{"a feature an import may turn on", "use Nope::X;\nclass Foo { }\n", CodeUnreadImport, "install Nope::X, or name its directory with -I"},
		{"a finding an import may take back", "use Nope::X;\nhex(1, 2);\n", infer.CodeCallArity, "install Nope::X, or name its directory with -I"},
		{"two readings", "map { sub :lvalue { $_ } } 1;\n", infer.CodeAmbiguous, "write it in a form that has one reading: `Foo->new(1)` for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and `(sub :lvalue { 1 })`"},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check(c.name, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		found := false
		for _, d := range diags {
			if d.Severity != infer.Info {
				t.Errorf("%s: %s is no note", c.name, d.Message)
			}
			found = found || d.Code == c.code && d.Suggestion == c.want
		}
		if !found {
			t.Errorf("%s: %+v, want a %s with %q", c.name, diags, c.code, c.want)
		}
	}
}

// TestCheckReadsModulesNotTheirSource: psc check types no call from a module's source, so it does not see the undef perl
// 5.42.0 -w warns of in the first file. What it reads of a module to load a file is checked all the same: perl refuses
// the others, for a missing module or for "Not enough arguments". In the last, `($$)` may be a signature that the
// missing module turned on, so its call is not counted.
func TestCheckReadsModulesNotTheirSource(t *testing.T) {
	lib := t.TempDir()
	const mod = "package Mod;\nuse Exporter 'import';\nour @EXPORT_OK = 'two';\nsub two($$) { 2 }\nsub none { return undef }\n1;\n"
	if err := os.WriteFile(filepath.Join(lib, "Mod.pm"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, src, want string }{
		{"a call into source", "use Mod;\nprint Mod::none() + 1;\n", ""},
		{"a missing module", "use Missing;\n", CodeMissingModule},
		{"an import's prototype", "use Mod 'two';\ntwo(1);\n", infer.CodeCallArity},
		{"no possible signature", "use Mod;\nsub f ($$) { 1 }\nf(1);\n", infer.CodeCallArity},
		{"a possible signature", "use Missing;\nsub f ($$) { 1 }\nf(1);\n", CodeMissingModule + " " + infer.CodeCallArity},
	} {
		k := &chartChecker{inc: load.INC{Default: []string{lib}, Known: true}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check(c.name, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got []string
		for _, d := range diags {
			got = append(got, d.Code)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %+v, want %q", c.name, diags, c.want)
		}
		for _, idx := range k.indexes {
			if _, ok := idx.Module("Mod"); ok {
				t.Errorf("%s: Mod's source is analysed", c.name)
			}
		}
	}
}

// TestCheckRefusedAfterUnreadImport: a file refused after an import that is missing or not read in full gives a note
// where a word between the two may have its meaning from the import, or the import installs a source filter, and else an
// error. With the whole @INC known, perl's error at a missing module is reported too, before the refusal or after.
func TestCheckRefusedAfterUnreadImport(t *testing.T) {
	lib := t.TempDir()
	for name, src := range map[string]string{
		"Dyn.pm":  "package Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
		"Filt.pm": "package Filt;\nuse Filter::Util::Call;\nsub import { filter_add(sub { 0 }) }\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		src, want string
		known     bool
	}{
		{"use Nope::X;\nmy $x = ;\n", "missing-module error, syntax error", true},
		{"use Nope::X;\nfun f($x) { 1 }\n", "missing-module error, syntax info", true},
		{"use Nope::X;\nsub f { 1 }\nf(1);\nmy %h = (a => $h{b});\nmy $x = Foo->new(;\n", "missing-module error, syntax error", true},
		{"use Nope::X;\nfoo \"a\", 1;\n", "missing-module error", true}, // no second note at foo
		{"my $x = ;\nuse Nope::X;\n", "syntax error, missing-module error", true},
		{"use Nope::X;\nmy $x = ;\n", "syntax error", false},
		{"use Nope::X;\nfoo \"a\", 1;\nmy $x = ;\n", "unread-import info, syntax info", false},
		{"use Dyn;\nmy $x = ;\n", "syntax error", false},
		{"use Dyn;\nfoo \"a\", 1;\nmy $x = ;\n", "unread-import info, syntax info", false},
		{"use Test::More;\nfoo \"a\", 1;\nmy $x = ;\n", "syntax error", false}, // it may only set hints
		{"use Filt;\nmy $x = ;\n", "syntax info", false},
		{"use Dyn;\nsub f {\nfoo a => hash { field a => hash { field b => 1; etc }; etc };\n}\n", "syntax info", false},
		{"sub f {\n  my $x = 1;\n  block 'a' => sub { };\n}\nuse Dyn;\n", "syntax error", false},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}, Known: c.known}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check("main.pl", []byte(c.src))
		if err != nil {
			t.Fatalf("%q: %v", c.src, err)
		}
		var got []string
		for _, d := range diags {
			severity := "info"
			if d.Severity == infer.Error {
				severity = "error"
			}
			got = append(got, d.Code+" "+severity)
		}
		if strings.Join(got, ", ") != c.want {
			t.Errorf("%q, @INC known %v: %v, want %s", c.src, c.known, got, c.want)
		}
	}
}

// TestCheckedFileLetGo: a run holds no file's analysis once it is done with it, though the index and the module cache
// the file was read with stay for the files after it.
func TestCheckedFileLetGo(t *testing.T) {
	lib := t.TempDir()
	if err := os.WriteFile(filepath.Join(lib, "Mod.pm"), []byte("package Mod;\nsub two { 2 }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
	res, err := k.analyze("main.pl", []byte("use Mod;\nmy $x = Mod::two();\n"))
	if err != nil {
		t.Fatal(err)
	}
	analysis, sppf, loaded := weak.Make(res), weak.Make(res.SPPF), weak.Make(res.Loaded)
	runtime.KeepAlive(res)
	res = nil
	runtime.GC()
	if analysis.Value() != nil || sppf.Value() != nil || loaded.Value() != nil {
		t.Errorf("held after the file: analysis %v, parse %v, load %v", analysis.Value() != nil, sppf.Value() != nil, loaded.Value() != nil)
	}
	runtime.KeepAlive(k)
}

// TestOneNotePerCause: the names one unread import, BEGIN block or required file may bring are one note, at the first,
// whatever kept psc from reading it; a finding that rests on it stays a note of its own.
func TestOneNotePerCause(t *testing.T) {
	lib := t.TempDir()
	const install = "sub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n"
	for name, src := range map[string]string{
		"Dyn.pm": "package Dyn;\n" + install, "Other.pm": "package Other;\n" + install, "Third.pm": "package Third;\n" + install,
		// what is unread of each of these is one name's prototype
		"Protos.pm": "package Protos;\nuse Exporter 'import';\nour @EXPORT = qw(a1 a2);\nmy $c = sub ($) { 1 };\n*a1 = $c;\n*a2 = $c;\n1;\n",
		"lib.pl":    "*{'main::' . $_} = sub { 1 } for names();\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const dyn = "Dyn, which psc cannot read in full"
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"one name", "use Dyn;\nfoo(1);\nfoo(2);\n", []string{"2: psc cannot tell what `foo` is; it may come from " + dyn}},
		{"five names", "use Dyn;\nfoo(1);\nbar(1);\nbaz(1);\nqux(1);\nquux(1);\n",
			[]string{"2: psc cannot tell what `foo`, `bar`, `baz` and 2 more are; they may come from " + dyn}},
		{"names whose prototypes alone are unread", "use Protos;\na1 1;\na2 1;\n",
			[]string{"2: psc cannot tell what `a1` and `a2` are; they may come from Protos, which psc cannot read in full"}},
		{"a sub, a word that needs its feature and a call the parse rests on", "use Dyn;\nfoo 'a', 1;\nclass Foo { }\nbar(1);\n",
			[]string{"2: psc cannot tell what `foo`, `class` and `bar` are; they may come from " + dyn}},
		{"the nearer of two modules", "use Dyn;\nfoo(1);\nuse Other;\nfoo(1);\nbar(1);\n", []string{"2: psc cannot tell what `foo` is; it may come from " + dyn,
			"5: psc cannot tell what `bar` is; it may come from Other, which psc cannot read in full, or another import above"}},
		{"one BEGIN block", "\nBEGIN {\n\teval compute();\n\teval compute();\n}\nfoo(1);\nbar(1);\n",
			[]string{"6: psc cannot tell what `foo` and `bar` are; they may come from the BEGIN block at line 2, which psc cannot follow"}},
		{"two modules in one BEGIN block", "BEGIN { require Dyn; Dyn->import; require Other; Other->import }\nfoo(1);\n",
			[]string{"2: psc cannot tell what `foo` is; it may come from Dyn or Other, which psc cannot read in full"}},
		{"more in one BEGIN block", "BEGIN { require Dyn; Dyn->import; require Other; Other->import;\nrequire Third; Third->import }\nfoo(1);\n",
			[]string{"3: psc cannot tell what `foo` is; it may come from the BEGIN block that ends on line 2, which psc cannot follow"}},
		{"a required file", "BEGIN { require 'lib.pl' }\nfoo(1);\nbar(1);\n",
			[]string{"2: psc cannot tell what `foo` and `bar` are; they may come from lib.pl, which psc cannot read in full"}},
		{"a condition", "use if $ENV{X}, 'Dyn';\nfoo(1);\n",
			[]string{"2: psc cannot tell what `foo` is; it may come from Dyn, which is loaded only on a condition psc cannot work out"}},
		{"a computed module", "use if 1, $ENV{X};\nfoo(1);\n", []string{"2: psc cannot tell what `foo` is; it may come from a `use if` that computes its module"}},
		{"findings", "use Dyn;\nhex(1, 2);\nhex(1, 2);\n", []string{"2: Too many arguments for hex, unless " + dyn + ", changes that",
			"3: Too many arguments for hex, unless " + dyn + ", changes that"}},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check("main.pl", []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got []string
		for _, d := range diags {
			got = append(got, fmt.Sprintf("%d: %s", 1+strings.Count(c.src[:d.StartByte], "\n"), d.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
		k.verbose = true
		if diags, err = k.check("main.pl", []byte(c.src)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for i, d := range diags {
			if d.Unread.Reason == "" || d.Message != strings.SplitN(c.want[i], ": ", 2)[1]+" ("+d.Unread.Reason+")" {
				t.Errorf("%s, verbose: %q, want the loader's reason after the note", c.name, d.Message)
			}
		}
	}
}

// TestOpenBracketAfterAMissingModule: a module that is not found may be a source filter, and the note says to install it.
func TestOpenBracketAfterAMissingModule(t *testing.T) {
	k := &chartChecker{indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
	diags, err := k.check("main.pl", []byte("use Nope::Filter;\nif (1) {\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 1 || diags[0].Severity != infer.Info || !strings.Contains(diags[0].Message, "unless Nope::Filter, which is not found, allows it") ||
		!strings.HasPrefix(diags[0].Suggestion, "install Nope::Filter") {
		t.Errorf("%+v, want a note that names Nope::Filter", diags)
	}
}

// TestMissingModuleIsNamed: of two imports that may bring a name, the note names the one that is not found, which the
// user can install, though another stands nearer.
func TestMissingModuleIsNamed(t *testing.T) {
	lib := t.TempDir()
	if err := os.WriteFile(filepath.Join(lib, "Dyn.pm"), []byte("package Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
	diags, err := k.check("main.pl", []byte("use strict; use Nope::Missing; use Dyn; my $x = foo; print $y;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 1 || !strings.HasSuffix(diags[0].Message, "they may come from Nope::Missing, which is not found, or another import above") ||
		!strings.HasPrefix(diags[0].Suggestion, "install Nope::Missing") {
		t.Errorf("%+v, want a note that names Nope::Missing", diags)
	}
}

// TestOpenBracketIsAnError: a file whose code ends in an open bracket is an error after an import that was not read in
// full (perigrin, 2026-12-26, asked "may a missing `}` be an error there?": "Yes"), and a note after a source filter.
// perl 5.42.0 accepts the source after Fil, which supplies the bracket, and refuses the others.
func TestOpenBracketIsAnError(t *testing.T) {
	p := perltest.Perl542(t)
	lib := t.TempDir()
	for name, src := range map[string]string{
		"Dyn.pm":      "package Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'foo' }\n1;\n",
		"Ev.pm":       "package Ev;\nsub import { eval 'require Fil; Fil->import; 1' or die $@ }\n1;\n",
		"Ev2.pm":      "package Ev2;\nsub import { my $f = 'F' . 'il'; require \"$f.pm\"; $f->import }\n1;\n",
		"Str.pm":      "package Str;\nsub import { my $c = caller; eval \"package $c; sub foo { 1 } 1\" or die $@ }\n1;\n",
		"Inherits.pm": "package Inherits;\nuse base 'Fil';\n1;\n",
		"Fil.pm":      "package Fil;\nuse Filter::Util::Call;\nsub import { my $d; filter_add(sub { my $s = filter_read(); if ($s <= 0 && !$d++) { $_ = \"}\\n\"; return 1 } $s }) }\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		src, want string
		runs      bool
	}{
		{"use Dyn;\nif (1) {\n  foo(1);\n", "syntax error: the code ends after `;`, and the `{` opened on line 2 is still open; the rest was checked as if a `}` stood at the end of line 3", false},
		{"use Dyn;\nfoo 'a', 1;\nmy @x = (1, 2\n", "syntax error: the code ends after `2`, and the `(` opened on line 3 is still open; line 3 was not checked", false},
		{"use Dyn;\nfoo 'a', 1;\nsub f { 1 }\nif (1) {\n__END__\n}\n", "syntax error: the code ends after `{`, and the `{` opened on line 4 is still open; line 4 was not checked", false},
		{"use Dyn;\nfoo 'a', 1;\nmy $x =\n", "psc cannot read the file past this point: the code ends after `=`, unless Dyn, which psc cannot read in full, allows it; line 3 was not checked", false},
		{"use Fil;\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless Fil, which psc cannot read in full, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use Inherits;\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless Inherits, which psc cannot read in full, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use Ev;\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless Ev, which psc cannot read in full, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use Ev2;\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless Ev2, which psc cannot read in full, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use if $] > 5, 'Fil';\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless Fil, which is loaded only on a condition psc cannot work out, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"BEGIN { my $m = 'Fil'; eval \"require $m\"; $m->import }\nif (1) {\n  print 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 2 is still open, unless the BEGIN block at line 1, which psc cannot follow, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use Str;\nsub f { 1;\n", "syntax error: the code ends after `;`, and the `{` opened on line 2 is still open; the rest was checked as if a `}` stood at the end of line 2", false},
		{"use Getopt::Long;\nsub f { 1;\n", "syntax error: the code ends after `;`, and the `{` opened on line 2 is still open; the rest was checked as if a `}` stood at the end of line 2", false},
		{"use Pod::Usage;\nsub f { 1;\n", "syntax error: the code ends after `;`, and the `{` opened on line 2 is still open; the rest was checked as if a `}` stood at the end of line 2", false},
		{"use Dyn;\nfoo <<EOT;\nif (x) {\nEOT\nprint 1;\n", "psc cannot read the file past this point: the code ends after `;`, and the `{` opened on line 3 is still open, unless Dyn, which psc cannot read in full, allows it; the rest was checked as if a `}` stood at the end of line 3", true},
		{"use Dyn;\nfoo /{/ # /\n", "psc cannot read the file past this point: the code ends after `/ # /`, and the `{` opened on line 2 is still open, unless Dyn, which psc cannot read in full, allows it; line 2 was not checked", true},
		{"use Dyn;\nsub n () { 8 }\nmy $x = n / 2 + time / 2 + Dyn->can('x') / 2 + Dyn->n / 2;\nif (1) {\n", "syntax error: the code ends after `{`, and the `{` opened on line 4 is still open; the rest was checked as if a `}` stood at the end of line 4", false},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}, Default: []string{p.Privlib, p.Archlib}, Known: true}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check("main.pl", []byte(c.src))
		if err != nil {
			t.Fatalf("%q: %v", c.src, err)
		}
		severity := infer.Error
		if !strings.HasPrefix(c.want, "syntax error") {
			severity = infer.Info
		}
		diags = slices.DeleteFunc(diags, func(d infer.Diagnostic) bool { return d.Code == CodeUnreadImport })
		if len(diags) != 1 || diags[0].Message != c.want || diags[0].Severity != severity {
			t.Errorf("%q: %+v, want %q", c.src, diags, c.want)
		}
		file := filepath.Join(t.TempDir(), "main.pl")
		if err := os.WriteFile(file, []byte(c.src), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(p.Path, "-I", lib, "-c", file).CombinedOutput(); (err == nil) != c.runs {
			t.Errorf("%q: perl -c says %s, want accepted %v", c.src, out, c.runs)
		}
	}
}

// aboutTypeLibraries is what no text a user sees says (perigrin, 2026-12-26: "there's no point in talking about it
// until we are ready to").
var aboutTypeLibraries = regexp.MustCompile(`(?i)\btpm\b|declaration file|type.?(librar|annotation)|typed.?perl`)

// TestNoTypeLibraryInUserText: no string in the code a user runs mentions what is not rolled out, so no hint, reason or
// help text can. The packages that read or generate the files have errors about them that only PVM's own tests meet.
func TestNoTypeLibraryInUserText(t *testing.T) {
	apart := []string{"../chart/cmd", "../chart/grammar", "../chart/tpm", "../declarations", "../parse", "../perltest"}
	// that the embedded CORE cannot be read is PVM's own build broken
	internal := map[string]bool{`"CORE.tpm is not embedded"`: true, `"CORE.tpm declares no package CORE"`: true}
	files := 0
	for _, root := range []string{"..", "../../cmd"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if slash := filepath.ToSlash(path); d.IsDir() && slices.Contains(apart, slash) {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ImportSpec:
					return false
				case *ast.BasicLit:
					if n.Kind == token.STRING && aboutTypeLibraries.MatchString(n.Value) && !internal[n.Value] {
						t.Errorf("%s: %s", fset.Position(n.Pos()), n.Value)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files < 100 {
		t.Errorf("read %d files, so this looks in the wrong place", files)
	}
}
