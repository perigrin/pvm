// ABOUTME: Tests of what psc check says of imports that were not read in full.
// ABOUTME: Each file is checked with a lib directory of its own and no perl resolved.

package psc

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"weak"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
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
			"3: nothing psc read declares `foo` (or 1 more after it); it may come from Open or Other, not read in full: "},
		{"a call the parse rests on", both + "foo \"a\", 1;\n", "3: nothing psc read declares `foo`; it may come from Open or Other, not read in full: "},
		{"a word", both + "use strict;\nmy $x = FOO;\n", "4: nothing psc read declares `FOO`; it may come from Open or Other, not read in full: "},
		{"a variable", both + "use strict;\n$main = 1;\n", "4: nothing psc read declares `$main`; it may come from Open or Other, not read in full: "},
		{"one the list names", "use Open;\nuse Other qw(foo);\nfoo(1);\n", "3: nothing psc read declares `foo`; it may come from Other, not read in full: "},
		{"variables imports bring", "use strict;\nuse Config;\nuse Vars;\n" + both + "my $x = \"$Config{a} $v @w\";\nmy $y = $Config{a} . $v . $w[0];\n", ""},
		{"a sub of the file's C code", both + "require XSLoader;\nXSLoader::load('main');\nfoo(1);\n", ""},
		{"another package's C code", "package P;\nXSLoader::load();\npackage main;\n" + both + "foo(1);\n",
			"6: nothing psc read declares `foo`; it may come from Open or Other, not read in full: "},
		{"a sub asked for", both + "my $x = defined &foo;\nexists &foo;\nundef &foo;\n", ""},
		{"a string a => makes", both + "my @x = (a => 1, b =>);\n", ""},
		{"a builtin the file overrides everywhere", "BEGIN { *CORE::GLOBAL::exit = sub { die 'x' }; }\npackage P;\nexit 3;\n", ""},
		{"a builtin overridden after the word", "sleep 3;\nBEGIN { *CORE::GLOBAL::sleep = sub (;$) { 1 }; }\nsleep;\n", ""},
		{"a standard handle", both + "print STDERR (1);\n", ""},
		{"one before the import", "foo(1);\nuse Open;\n", ""},
		{"another package's", "package P;\nuse Open;\npackage main;\nfoo(1);\n", ""},
		{"another package's, the module's code unread", "package P;\nuse Nope;\npackage main;\nfoo(1);\n",
			"4: nothing psc read declares `foo`; it may come from Nope, not read in full: "},
		{"a sub of a package that is not the unread module's", "use Nope;\nUNIVERSAL::isa(1, 2);\nP::foo(1);\n", ""},
		{"a sub of the unread module", "use Nope;\nNope::foo(1);\n", "2: nothing psc read declares `Nope::foo`; it may come from Nope, not read in full: "},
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
		{"a module not read in full", "use My::Dyn;\nfoo(1);\n", CodeUnreadImport, "a declaration file, My/Dyn.tpm, would say what it brings; PVM does not read one of your own yet"},
		{"a condition", "use if $ENV{X}, 'My::Dyn' => 'a';\nfoo(1);\n", CodeUnreadImport, "load the module with a plain `use` and the names it is to bring"},
		{"the rest of a file", "use My::Dyn;\nfoo 'a', 1;\nmy $x = ;\n", "syntax", "a declaration file, My/Dyn.tpm, would say what it brings; PVM does not read one of your own yet"},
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
// error. With the whole @INC known, perl's error at a missing module comes first; one after the refusal is not reported.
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
		{"my $x = ;\nuse Nope::X;\n", "syntax error", true},
		{"use Nope::X;\nmy $x = ;\n", "syntax error", false},
		{"use Nope::X;\nfoo \"a\", 1;\nmy $x = ;\n", "syntax info", false},
		{"use Dyn;\nmy $x = ;\n", "syntax error", false},
		{"use Dyn;\nfoo \"a\", 1;\nmy $x = ;\n", "syntax info", false},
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

// TestFindingsOnOneImportAreGathered: what rests on one unread import is one note, at the first finding.
func TestFindingsOnOneImportAreGathered(t *testing.T) {
	k := &chartChecker{indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
	diags, err := k.check("a.pl", []byte("use Nope::X;\nhex(1, 2);\nhex(1, 2);\nclose({}); close({});\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range diags {
		if d.Unread.Module != "" {
			got = append(got, d.Message)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "Too many arguments for hex, unless Nope::X changes that") || !strings.HasSuffix(got[0], " (and 3 more, at lines 3 and 4)") {
		t.Errorf("%q, want one note for the four", got)
	}
}
