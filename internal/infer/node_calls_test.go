// ABOUTME: Tests AnalyzeNode's call, sub, package and method rules, and NodeProjectIndex, which loads modules through load.
// ABOUTME: Modules are written to a temporary @INC; every claim about what perl does names perl 5.42.0.

package infer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// writeFiles writes each file, by its path under dir, and returns dir.
func writeFiles(t testing.TB, dir string, files map[string]string) string {
	t.Helper()
	for rel, src := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// indexed analyses src, written as main.pl in a directory of its own, through a NodeProjectIndex on inc, and returns
// the index, the analysis and its root.
func indexed(t testing.TB, inc load.INC, src string, opts ...infer.Options) (*infer.NodeProjectIndex, *infer.NodeFileAnalysis, cst.SPPFNode) {
	t.Helper()
	path := filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": src}), "main.pl")
	idx := infer.NewNodeProjectIndex(inc)
	idx.FollowSource = true
	for _, o := range opts {
		idx.Options = o
	}
	res, err := idx.AnalyzeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return idx, res, res.SPPF.Root()
}

// TestNodeProjectIndexSharedCache: indexes on two @INCs that hold another module of the same name give through one
// cache what each gives with none, in either order.
func TestNodeProjectIndexSharedCache(t *testing.T) {
	const src = "use Mod;\nuse Other;\nmy $x = f(1);\nmy $y = undef;\nprint $y + 1;\n"
	lib := func(body string) load.INC {
		return load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
			"Mod.pm":   "package Mod;\nuse Exporter 'import';\nuse Other;\nour @EXPORT = 'f';\n" + body + "\n1;\n",
			"Other.pm": "package Other;\nsub g { 1 }\n1;\n",
		})}}
	}
	incs := []load.INC{lib("sub f { 5 }"), lib("sub f { [] }")}
	report := func(inc load.INC, cache *load.ModuleCache) string {
		idx := infer.NewNodeProjectIndex(inc)
		idx.Cache, idx.FollowSource = cache, true
		res, err := idx.AnalyzeSource("main.pl", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		return goldenReport(res.Diagnostics, res.Symbols)
	}
	if report(incs[0], nil) == report(incs[1], nil) {
		t.Fatal("the two modules give the same report, so a cache that mixed them up would not show")
	}
	shared := load.NewModuleCache()
	for _, i := range []int{0, 1, 1, 0} {
		if got, want := report(incs[i], shared), report(incs[i], nil); got != want {
			t.Errorf("@INC %d through the shared cache:\n%swithout one:\n%s", i, got, want)
		}
	}
}

// callType is the type of the first node whose bytes are text, in an analysis through the index.
func callType(t testing.TB, res *infer.NodeFileAnalysis, root cst.SPPFNode, src, text string) ptypes.Type {
	t.Helper()
	return typeText(t, res.NodeAnalysis, root, src, text)
}

// TestNodeInferModuleSubs: which return of another file's sub a call takes, its arguments say, so an undef there is only
// possible; `defined &f` calls nothing; a method called as a sub is given its invocant first; and a
// string names a handle. perl 5.42.0 -w is silent on those that want 0, warns of the 5 and dies on the other two.
func TestNodeInferModuleSubs(t *testing.T) {
	lib := load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Foo.pm": "package Foo;\nsub hex2 { my $n = shift; return $n ? \"<$n>\" : undef }\nsub none { return; }\n1;\n",
	})}}
	for src, want := range map[string]int{
		"use Foo;\nprint Foo::hex2(5) . 'x';\n":                                                            0,
		"use Scalar::Util ();\nprint defined(&Scalar::Util::weaken) ? 1 : 0;\n":                            0,
		"use IO::Handle;\nmy $io = IO::Handle->new;\nmy @a = (1, 'w');\nIO::Handle::fdopen($io, @a);\n":    0,
		"use strict;\nfor my $h (qw(STDIN STDOUT)) { binmode($h, ':raw') }\nmy $n = 'STDIN';\nclose $n;\n": 0,
		"use strict;\nmy $o = {fh => ''};\nopen($o->{fh}, '<', '/dev/null');\n":                            1,
		"use strict;\nmy $n = 5;\nclose $n;\n":                                                             1,
		"use IO::Handle;\nmy $io = IO::Handle->new;\nIO::Handle::fdopen($io);\n":                           1,
	} {
		if _, res, _ := indexed(t, lib, src); len(res.Diagnostics) != want {
			t.Errorf("%s%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestNodeInferCallsThroughIndex: a call to a sub of a module on @INC, by its qualified name or as a class method, is
// typed from the index's analysis of the module. perl 5.42.0 prints 42 and x for the module below.
func TestNodeInferCallsThroughIndex(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"Foo.pm": "package Foo;\nsub bar { return 42 }\nsub name { return \"x\" }\n1;\n",
	})
	src := "use Foo;\nmy $n = Foo::bar();\nmy $s = Foo->name;\n"
	_, res, root := indexed(t, load.INC{Include: []string{lib}}, src)
	if got := callType(t, res, root, src, "Foo::bar()"); got != ptypes.Int {
		t.Errorf("Foo::bar() is %v, want Int", got)
	}
	if got := callType(t, res, root, src, "Foo->name"); got != ptypes.Str {
		t.Errorf("Foo->name is %v, want Str", got)
	}
}

// TestNodeProjectIndexFollowSourceOff: without FollowSource a call into a module that has no .tpm has no type and the
// module is not analysed, one into a module that has a .tpm is typed from it, and an import's prototype still counts:
// perl 5.42.0 refuses `two(1)` below, "Too many arguments for Foo::two".
func TestNodeProjectIndexFollowSourceOff(t *testing.T) {
	lib := load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Foo.pm": "package Foo;\nuse Exporter 'import';\nour @EXPORT_OK = 'two';\nsub bar { return 42 }\nsub two() { 2 }\n1;\n",
	})}}
	src := "use Foo 'two';\nuse File::Basename;\nmy $n = Foo::bar();\nmy $b = basename('a/b');\ntwo(1);\n"
	idx := infer.NewNodeProjectIndex(lib)
	res, err := idx.AnalyzeFile(filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": src}), "main.pl"))
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]ptypes.Type{"Foo::bar()": ptypes.Unknown, "basename('a/b')": ptypes.Str} {
		if got := callType(t, res, res.SPPF.Root(), src, text); got != want {
			t.Errorf("%s is %v, want %v", text, got, want)
		}
	}
	if _, ok := idx.Module("Foo"); ok {
		t.Error("Foo is analysed")
	}
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Code != infer.CodeCallArity {
		t.Errorf("diagnostics %+v, want two(1)'s call_arity alone", res.Diagnostics)
	}
}

// TestNodeProjectIndexFollowSourceOffLeavesReadings: `make Foo ({...})` has a reading with its parentheses around the
// arguments and one with them around a term. Foo's source types both alike, so one is settled on; without it nothing
// tells whether they agree, so the node keeps both, settled on neither, and nothing is reported.
func TestNodeProjectIndexFollowSourceOffLeavesReadings(t *testing.T) {
	lib := load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Foo.pm": "package Foo;\nsub make { my $c = shift; return bless {}, $c }\n1;\n",
	})}}
	src := "require Foo;\nmy $x = make Foo ({a => 1});\n"
	for _, on := range []bool{true, false} {
		idx := infer.NewNodeProjectIndex(lib)
		idx.FollowSource = on
		res, err := idx.AnalyzeSource("main.pl", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		call := nodeText(t, res.SPPF.Root(), src, "make Foo ({a => 1})")
		for call.Readings() == 1 {
			call = call.Child(0, 0)
		}
		if _, settled := res.Settled[call.ID()]; call.Readings() != 2 || settled != on || len(res.Diagnostics) != 0 {
			t.Errorf("FollowSource %v: %d readings, settled %v, diagnostics %v; want 2, %v and none", on, call.Readings(), settled, res.Diagnostics, on)
		}
	}
}

// TestNodeInferUnknownOperand: `?:`, `||` and `//` have no type where one of the operands they may give has none, so
// nothing is said of the other's. perl 5.42.0 -w is silent on those that want 0 and says "Use of uninitialized value"
// of the rest, or "tell() on unopened filehandle".
func TestNodeInferUnknownOperand(t *testing.T) {
	lib := load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Foo.pm": "package Foo;\nsub five { return 5 }\nsub fh { return \\*STDOUT }\nsub none { return }\n1;\n",
	})}}
	for body, want := range map[string]int{
		"my $x = !@ARGV ? Foo::five() : undef; print $x + 1;":             0,
		"my $x = @ARGV ? undef : Foo::five(); print $x + 1;":              0,
		"my $x = Foo::five() // undef; print $x + 1;":                     0,
		"my $x = Foo::five() || undef; print $x + 1;":                     0,
		"my $x = !@ARGV ? Foo::fh() : 5; print tell($x);":                 0,
		"my $x = eval { Foo::five() } // undef; print $x + 1;":            0,
		"my $x = !@ARGV ? undef : 5; print $x + 1;":                       1,
		"my $x = undef // undef; print $x + 1;":                           1,
		"my $x = 0 || undef; print $x + 1;":                               1,
		"my $x = !@ARGV ? Foo::five() : undef; $x = undef; print $x + 1;": 1,
		"my $x = eval { 0 } || undef; print $x + 1;":                      1,
		"my $x = !@ARGV ? 5 : 6; print tell($x);":                         1,
	} {
		src := "use Foo;\n" + body + "\n"
		res, err := infer.NewNodeProjectIndex(lib).AnalyzeSource("main.pl", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Diagnostics) != want {
			t.Errorf("%s%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestNodeProjectIndexLoadsThroughLoader: the index reads a module as the loader loads it, on the invocation's @INC,
// and parses it under the scope the loader gives: Mod imports two from Dep, found only on that @INC, and two's `()`
// prototype gives `two` in Mod a reading as a call (perl 5.42.0 deparses `two + 2` there to 4), typed from Dep's two.
func TestNodeProjectIndexLoadsThroughLoader(t *testing.T) {
	mod := "package Mod;\nuse Dep qw(two);\nsub four { return two + 2 }\n1;\n"
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"Dep.pm": "package Dep;\nuse Exporter 'import';\nour @EXPORT_OK = qw(two);\nsub two() { 2 }\n1;\n",
		"Mod.pm": mod,
	})
	idx, _, _ := indexed(t, load.INC{Include: []string{lib}}, "use Mod;\nmy $x = Mod::four();\n")
	res, ok := idx.Module("Mod")
	if !ok {
		t.Fatal("Mod is not indexed")
	}
	if !slices.Contains(res.Loaded.Loaded, "Dep") {
		t.Errorf("Mod's load read %v, want Dep among them", res.Loaded.Loaded)
	}
	two := nodeText(t, res.SPPF.Root(), mod, "two")
	if !slices.Contains(res.Readings[two.ID()], ptypes.Int) {
		t.Errorf("two's readings in Mod are %v, want one an Int", res.Readings[two.ID()])
	}
}

// TestNodeInferDeclaredFactsFromLoader: an import the loader declares reaches infer. two's `()` prototype gives `two`
// a reading as a call of no arguments, and that reading is typed from Dep's two, an Int (perl 5.42.0 folds `two + 1`
// to 3).
func TestNodeInferDeclaredFactsFromLoader(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"Dep.pm": "package Dep;\nuse Exporter 'import';\nour @EXPORT_OK = qw(two);\nsub two() { 2 }\n1;\n",
	})
	src := "use Dep qw(two);\nmy $x = two + 1;\n"
	_, res, root := indexed(t, load.INC{Include: []string{lib}}, src)
	if len(res.Loaded.Decls) != 1 || res.Loaded.Decls[0].Prototype != "()" {
		t.Fatalf("the loader declares %+v, want two with the prototype ()", res.Loaded.Decls)
	}
	two := nodeText(t, root, src, "two")
	if !slices.Contains(res.Readings[two.ID()], ptypes.Int) {
		t.Errorf("two's readings are %v, want one an Int", res.Readings[two.ID()])
	}
}

// TestNodeInferTypedSignaturesFromTpm: a sub a `.tpm` types is typed from its signature: File::Basename.tpm gives
// basename a Str.
func TestNodeInferTypedSignaturesFromTpm(t *testing.T) {
	src := "use File::Basename;\nmy $b = basename(\"a/b\");\n"
	_, res, root := indexed(t, load.INC{}, src)
	if got := callType(t, res, root, src, "basename(\"a/b\")"); got != ptypes.Str {
		t.Errorf("basename(\"a/b\") is %v, want Str", got)
	}
}

// TestNodeInferDeclaredMethodPossibleUndef: a method declared to return Str|Undef may give undef, so nothing is said where
// its value is used as a string: File::Spec->catfile gives undef only without parts.
func TestNodeInferDeclaredMethodPossibleUndef(t *testing.T) {
	src := "use File::Spec;\nmy $p = File::Spec->catfile('a', 'b');\nopendir(my $d, $p);\nprint 'in ' . $p;\n"
	_, res, root := indexed(t, load.INC{}, src)
	if got := callType(t, res, root, src, "File::Spec->catfile('a', 'b')"); got != ptypes.Str|ptypes.Undef {
		t.Errorf("the call is %v, want Str|Undef", got)
	}
	if len(res.Diagnostics) != 0 {
		t.Errorf("diagnostics %v, want none", res.Diagnostics)
	}
}

// TestNodeInferPossibleUndefThroughReturn: the undef of a value a .tpm file declares Str|Undef stays only possible
// through a return of the file's own sub, from a variable and a ternary too, and one the sub gives itself, by `return
// undef` or a bare return, is reported. perl 5.42.0 -w is silent on the first seven and says "Use of uninitialized
// value" of the rest.
func TestNodeInferPossibleUndefThroughReturn(t *testing.T) {
	for _, tc := range []struct {
		body   string
		report bool
	}{
		{"return File::Spec->catfile('a', 'b')", false},
		{"my $x = File::Spec->catfile('a', 'b'); return $x", false},
		{"my $x = File::Spec->catfile('a', 'b'); $x", false},
		{"my $x = File::Spec->catfile('a', 'b'); return $_[0] ? $x : 'b'", false},
		{"if ($_[0]) { File::Spec->catfile('a', 'b') } else { 'b' }", false},
		{"return fileno STDOUT", false},
		{"return $1 if $_[0] =~ /(\\d)/; my $n = fileno STDOUT; return $_[0] ? $n : 7", false},
		{"return File::Spec->catfile('a', 'b') if $_[0]; return undef", true},
		{"return fileno STDOUT if $_[0]; return undef", true},
		{"return File::Spec->catfile('a', 'b') if $_[0]; return", true},
		{"return $_[0] ? File::Spec->catfile('a', 'b') : undef", true},
	} {
		src := "use File::Spec;\nsub p { " + tc.body + " }\nsub q2 { return p(@_) }\nprint 'in ' . p(0);\nprint 'in ' . q2(0);\n"
		_, res, _ := indexed(t, load.INC{}, src)
		if want := map[bool]int{true: 2}[tc.report]; len(res.Diagnostics) != want {
			t.Errorf("%s\n%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestNodeInferWarnPossibleUndefPaths: what the possible-undef mark silences, WarnPossibleUndef reports, by each way the
// value takes to an operand or an argument: the call itself, a sub's return, a variable, a ternary and scalar(). perl
// 5.42.0 -w is silent on each with STDIN open and says "Use of uninitialized value" of each with it closed.
func TestNodeInferWarnPossibleUndefPaths(t *testing.T) {
	for _, call := range []string{"fileno(STDIN)", "sysread(STDIN, my $buf, 1)"} {
		for path, src := range map[string]string{
			"direct":            "print 'a' if %s == 0;\n",
			"scalar":            "print 'a' if scalar(%s) == 0;\n",
			"parentheses":       "print 'a' if (%s) == 0;\n",
			"variable":          "my $n = %s;\nprint 'a' if $n == 0;\n",
			"my operand":        "print 'a' if (my $n = %s) == 0;\n",
			"assigned operand":  "my $n;\nprint 'a' if ($n = %s) == 0;\n",
			"copied":            "my $n = %s;\nmy $m = $n;\nprint 'a' if $m == 0;\n",
			"assigned":          "my $n;\n$n = %s;\nprint 'a' if $n == 0;\n",
			"ternary":           "print 'a' if (@ARGV ? %s : 1) == 0;\n",
			"return":            "sub f { return %s }\nprint 'a' if f() == 0;\n",
			"last value":        "sub f { %s }\nprint 'a' if f() == 0;\n",
			"variable returned": "sub f { my $n = %s; return $n }\nprint 'a' if f() == 0;\n",
			"return kept":       "sub f { return %s }\nmy $n = f();\nprint 'a' if $n == 0;\n",
			"direct argument":   "print chr(%s);\n",
			"variable argument": "my $n = %s;\nprint chr($n);\n",
			"return argument":   "sub f { return %s }\nprint chr(f());\n",
			"ternary argument":  "print chr(@ARGV ? %s : 1);\n",
		} {
			src = fmt.Sprintf(src, call)
			for on, want := range map[bool]int{false: 0, true: 1} {
				idx := infer.NewNodeProjectIndex(load.INC{})
				idx.Options = infer.Options{WarnPossibleUndef: on}
				res, err := idx.AnalyzeFile(filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": src}), "main.pl"))
				if err != nil {
					t.Fatal(err)
				}
				if got := messages(res.Diagnostics); len(got) != want {
					t.Errorf("%s, WarnPossibleUndef %v: %q reports %q, want %d", path, on, src, got, want)
				}
			}
		}
	}
}

// TestNodeInferDeclaredSubNeverReturns: Carp.tpm declares croak to return nothing, so what follows a croak runs only
// where its condition went the other way.
func TestNodeInferDeclaredSubNeverReturns(t *testing.T) {
	for _, src := range []string{
		"use Carp;\nmy $pid = fork;\ncroak 'no' unless defined $pid;\nwaitpid $pid, 0;\n",
		"use Carp;\nmy $pid = fork;\nif (!defined $pid) { croak('no'); 1 }\nwaitpid $pid, 0;\n",
	} {
		if _, res, _ := indexed(t, load.INC{}, src); len(res.Diagnostics) != 0 {
			t.Errorf("%s\n%v, want nothing", src, res.Diagnostics)
		}
	}
}

// TestNodeProjectIndexNoImplicitRoots: the index searches the invocation's @INC and nothing else, neither the file's
// directory nor a lib beside it, as perl 5.42.0 does: in that directory `perl -e 'require Foo'` dies "Can't locate
// Foo.pm in @INC", and `perl -Ilib -e 'require Foo; print Foo::bar()'` prints 1.
func TestNodeProjectIndexNoImplicitRoots(t *testing.T) {
	src := "my $x = Foo::bar();\n"
	dir := writeFiles(t, t.TempDir(), map[string]string{
		"main.pl":    src,
		"Foo.pm":     "package Foo;\nsub bar { return 1 }\n1;\n",
		"lib/Foo.pm": "package Foo;\nsub bar { return 1 }\n1;\n",
	})
	for _, tc := range []struct {
		inc  load.INC
		want ptypes.Type
	}{
		{load.INC{}, ptypes.Unknown},
		{load.INC{Include: []string{filepath.Join(dir, "lib")}}, ptypes.Int},
	} {
		idx := infer.NewNodeProjectIndex(tc.inc)
		idx.FollowSource = true
		res, err := idx.AnalyzeFile(filepath.Join(dir, "main.pl"))
		if err != nil {
			t.Fatal(err)
		}
		if got := callType(t, res, res.SPPF.Root(), src, "Foo::bar()"); got != tc.want {
			t.Errorf("@INC %v: Foo::bar() is %v, want %v", tc.inc.Include, got, tc.want)
		}
	}
}

// TestNodeInferCallIntoMissingModule: a call into a module no @INC entry holds has no type, a method on an object of
// its class has none, and nothing is reported or crashes.
func TestNodeInferCallIntoMissingModule(t *testing.T) {
	src := "use Missing;\nmy $x = Missing::f(1);\nmy $o = Missing->new;\nmy $y = $o->m;\nprint $x + 1;\n"
	_, res, root := indexed(t, load.INC{Include: []string{t.TempDir()}}, src)
	for _, text := range []string{"Missing::f(1)", "$o->m"} {
		if got := callType(t, res, root, src, text); got != ptypes.Unknown {
			t.Errorf("%s is %v, want no type", text, got)
		}
	}
	if len(res.Diagnostics) != 0 {
		t.Errorf("diagnostics %+v, want none", res.Diagnostics)
	}
}

// TestNodeInferPastMissingModule: a file using a module missing from the whole @INC is analysed, with perl's error in
// its Loaded.Errors: what does not hang on the module is typed and checked. After a pragma of too low a version, which is
// no gap, that is a prototype in parentheses too, which the missing module may have made a signature.
func TestNodeInferPastMissingModule(t *testing.T) {
	src := "use Missing;\nsub f :prototype($$) { return 1 }\nmy $x = f(1, 2);\nf(1);\n"
	_, res, root := indexed(t, load.INC{Default: []string{t.TempDir()}, Known: true}, src)
	if errs := res.Loaded.Errors; len(errs) != 1 || errs[0].Module != "Missing" || errs[0].Line != 1 {
		t.Errorf("errors %+v, want Missing's at line 1", errs)
	}
	if got := callType(t, res, root, src, "f(1, 2)"); got != ptypes.Int {
		t.Errorf("f(1, 2) is %v, want Int", got)
	}
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Code != infer.CodeCallArity {
		t.Errorf("diagnostics %+v, want f(1)'s call_arity alone", res.Diagnostics)
	}
	lib := writeFiles(t, t.TempDir(), map[string]string{"strict.pm": "package strict;\nour $VERSION = '1.13';\n1;\n"})
	for src, want := range map[string]int{"use Missing;\nsub f ($$) { 1 }\nf(1);\nrename 1;\n": 0, "use strict 99;\nsub f ($$) { 1 }\nf(1);\nrename 1;\n": 2} {
		_, res, _ := indexed(t, load.INC{Default: []string{lib}, Known: true}, src)
		got := 0
		for _, d := range res.Diagnostics {
			if d.Code == infer.CodeCallArity && d.Severity == infer.Error {
				got++
			}
		}
		if len(res.Loaded.Errors) != 1 || got != want {
			t.Errorf("%q: errors %+v, diagnostics %+v, want one and %d call_arity errors", src, res.Loaded.Errors, res.Diagnostics, want)
		}
	}
}

// TestNodeInferWordFromMissingModule: a file refused but for a word a missing module may have declared is analysed, with
// a gap for the word.
func TestNodeInferWordFromMissingModule(t *testing.T) {
	src := "use Missing;\nhas name => (is => 'ro');\nsub f :prototype($$) { return 1 }\nf(1);\n"
	_, res, _ := indexed(t, load.INC{Default: []string{t.TempDir()}, Known: true}, src)
	if !slices.ContainsFunc(res.Loaded.Unread, func(u load.Unread) bool { return u.Name == "has" && u.Module == "Missing" }) {
		t.Errorf("unread %+v, want has from Missing", res.Loaded.Unread)
	}
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Code != infer.CodeCallArity {
		t.Errorf("diagnostics %+v, want f(1)'s call_arity alone", res.Diagnostics)
	}
}

// TestNodeProjectIndexCycle: modules that use each other are each analysed once, and indexing ends. Cyc::A's a calls
// into Cyc::B while A is being analysed, and B's b calls back into A, which is not yet known.
func TestNodeProjectIndexCycle(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"Cyc/A.pm": "package Cyc::A;\nuse Cyc::B;\nsub a { return Cyc::B::b() }\nsub c { return 1 }\n1;\n",
		"Cyc/B.pm": "package Cyc::B;\nuse Cyc::A;\nsub b { return Cyc::A::c() }\nsub d { return Cyc::A::a() }\n1;\n",
	})
	src := "use Cyc::A;\nmy $x = Cyc::A::a();\nmy $y = Cyc::B::d();\n"
	idx, _, _ := indexed(t, load.INC{Include: []string{lib}}, src)
	got := infer.NodeIndexAnalysed(idx)
	for _, path := range []string{filepath.Join(lib, "Cyc", "A.pm"), filepath.Join(lib, "Cyc", "B.pm")} {
		n := 0
		for _, p := range got {
			if p == path {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s analysed %d times, want once: %v", path, n, got)
		}
	}
}

// TestNodeInferUndetectedExportAbsent: an import the loader cannot read is taken as absent: Opq's export list is
// computed, so `frob()` is read as main's undeclared frob and has no type, though perl 5.42.0 imports it, and Opq's
// own frob, called by its qualified name, is typed.
func TestNodeInferUndetectedExportAbsent(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"Opq.pm": "package Opq;\nuse Exporter 'import';\nour @EXPORT = map { $_ } qw(frob);\nsub frob { return 2 }\n1;\n",
	})
	src := "use Opq;\nmy $x = frob();\nmy $y = Opq::frob();\n"
	_, res, root := indexed(t, load.INC{Include: []string{lib}}, src)
	if len(res.Loaded.Unread) == 0 {
		t.Fatal("the loader reads Opq's computed export list; the test needs one it cannot")
	}
	if got := callType(t, res, root, src, "frob()"); got != ptypes.Unknown {
		t.Errorf("frob() is %v, want no type", got)
	}
	if got := callType(t, res, root, src, "Opq::frob()"); got != ptypes.Int {
		t.Errorf("Opq::frob() is %v, want Int", got)
	}
}

// TestNodeInferTpmGovernsModuleParse: where a module has a `.tpm`, its signatures type the call, not the module's own
// source: a File/Basename.pm on @INC whose basename returns an Int does not change basename's Str, imported or called
// by its qualified name.
func TestNodeInferTpmGovernsModuleParse(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{
		"File/Basename.pm": "package File::Basename;\nsub basename { return 42 }\n1;\n",
	})
	src := "use File::Basename;\nmy $b = basename(\"x\");\nmy $c = File::Basename::basename(\"y\");\n"
	_, res, root := indexed(t, load.INC{Include: []string{lib}}, src)
	for _, text := range []string{"basename(\"x\")", "File::Basename::basename(\"y\")"} {
		if got := callType(t, res, root, src, text); got != ptypes.Str {
			t.Errorf("%s is %v, want Str", text, got)
		}
	}
}

// TestNodeProjectIndexFirstINCMatch: a module two @INC entries hold is read from the earlier, as perl 5.42.0's require
// takes the first it finds.
func TestNodeProjectIndexFirstINCMatch(t *testing.T) {
	a := writeFiles(t, t.TempDir(), map[string]string{"Foo.pm": "package Foo;\nsub bar { return 1 }\n1;\n"})
	b := writeFiles(t, t.TempDir(), map[string]string{"Foo.pm": "package Foo;\nsub bar { return \"s\" }\n1;\n"})
	src := "use Foo;\nmy $x = Foo::bar();\n"
	for _, tc := range []struct {
		dirs []string
		want ptypes.Type
	}{
		{[]string{a, b}, ptypes.Int},
		{[]string{b, a}, ptypes.Str},
	} {
		_, res, root := indexed(t, load.INC{Include: tc.dirs}, src)
		if got := callType(t, res, root, src, "Foo::bar()"); got != tc.want {
			t.Errorf("@INC %v: Foo::bar() is %v, want %v", tc.dirs, got, tc.want)
		}
	}
}

// portCase is a source, a call in it, and the type the call has; ptypes.Unknown for none.
type portCase struct {
	src, call string
	want      ptypes.Type
}

// checkPort runs each case through AnalyzeNode with no loader and no index, and checks the call's type and that
// nothing is reported.
func checkPort(t *testing.T, cases []portCase) {
	t.Helper()
	for _, tc := range cases {
		res, root := analyzeNode(t, tc.src)
		if got := typeText(t, res, root, tc.src, tc.call); got != tc.want {
			t.Errorf("%q: %s is %v, want %v", tc.src, tc.call, got, tc.want)
		}
		if len(res.Diagnostics) != 0 {
			t.Errorf("%q: diagnostics %+v, want none", tc.src, res.Diagnostics)
		}
	}
}

// TestNodeInferPortSubs: a sub's return type is the join of its returns and its last statement, a list returning its
// last value, as perl 5.42.0 gives a list in scalar context; a last statement that is a return in each of its
// readings (`return $o + 1` is also `return $o (+1)` to the chart) gives no value of its own; a return in an
// anonymous sub is that sub's; a lexical sub
// and `&name` are called like any other; and the body runs when called, so what it assigns is not kept where it is
// written: perl 5.42.0 -w prints 2 for the last case's `$n + 1`.
func TestNodeInferPortSubs(t *testing.T) {
	checkPort(t, []portCase{
		{"sub f { return 1 }\nmy $x = f();\n", "f()", ptypes.Int},
		{"sub g { \"s\" }\nmy $y = g();\n", "g()", ptypes.Str},
		{"sub r { return (\"a\", 2) }\nmy $v = r();\n", "r()", ptypes.Int},
		{"sub u { if ($_[0]) { return 1 } return \"s\" }\nmy $w = u(1);\n", "u(1)", ptypes.Int | ptypes.Str},
		{"sub k { my $c = sub { return \"s\" }; return 1 }\nmy $z = k();\n", "k()", ptypes.Int},
		{"sub f { return 1 }\nmy $a = &f;\nmy $b = &f(1);\n", "&f(1)", ptypes.Int},
		{"sub f { return 1 }\nmy $a = &f;\n", "&f", ptypes.Int},
		{"use v5.36;\nmy sub m2 { return 2 }\nmy $q = m2();\n", "m2()", ptypes.Int},
		{"use v5.36;\nsub add($x, $y) { $x + $y }\nmy $s = add(1, 2);\n", "add(1, 2)", ptypes.Num | ptypes.Inf},
		{"my $c = sub { 1 };\nmy $r = $c->(3);\n", "$c->(3)", ptypes.Unknown},
		{"my $o = 1;\nsub e { return $o + 1 }\nmy $j = e();\n", "e()", ptypes.Num | ptypes.Inf},
	})
	src := "my $n = 1;\nsub s1 { $n = \"x\"; return 1 }\nmy $t = $n + 1;\n"
	if got := coercions(t, src); len(got) != 0 {
		t.Errorf("%q: %+v, want nothing reported", src, got)
	}
}

// TestNodeInferPortPackages: a sub is its package's, the package a `package` statement puts in force to the end of
// its block or a package block within it, so an unqualified call in main does not reach it. perl 5.42.0 prints 1 for
// `Bar::g()` and dies "Undefined subroutine &main::g" for `g()`.
func TestNodeInferPortPackages(t *testing.T) {
	checkPort(t, []portCase{
		{"package Foo;\nsub f { return 1 }\npackage main;\nmy $a = Foo::f();\n", "Foo::f()", ptypes.Int},
		{"package Foo;\nsub f { return 1 }\npackage main;\nmy $b = f();\n", "f()", ptypes.Unknown},
		{"package Foo;\nsub f { return 1 }\nmy $b = f();\n", "f()", ptypes.Int},
		{"{ package Bar; sub g { return 1 } }\nmy $c = g();\n", "g()", ptypes.Unknown},
		{"{ package Bar; sub g { return 1 } }\nmy $d = Bar::g();\n", "Bar::g()", ptypes.Int},
		{"package Baz { sub h { return \"s\" } }\nmy $e = Baz::h();\n", "Baz::h()", ptypes.Str},
		{"package Baz { sub h { return \"s\" } }\nmy $f = h();\n", "h()", ptypes.Unknown},
		{"package P;\nour sub f { return 1 }\npackage main;\nmy $g = f();\n", "f()", ptypes.Int},
		{"package P;\nour sub f { return 1 }\npackage main;\nmy $h = P::f();\n", "P::f()", ptypes.Int},
		{"package P;\nour sub f;\npackage main;\nsub f { return 1 }\nmy $i = f();\n", "f()", ptypes.Int},
	})
}

// TestNodeInferPortMethods: `Class->new` and `new Class` are blessed references, and a method of a class this file
// defines is typed as its sub, named by the class or through a variable holding one of its objects; a method named by
// a variable is not typed. A class's field is a variable its methods read, and `$self` an object: perl 5.42.0 prints 1
// for the last case.
func TestNodeInferPortMethods(t *testing.T) {
	foo := "package Foo;\nsub new { return bless {}, shift }\nsub name { return \"n\" }\npackage main;\n"
	checkPort(t, []portCase{
		{foo + "my $o = Foo->new;\n", "Foo->new", ptypes.BlessedRef},
		{foo + "my $o = new Foo;\n", "new Foo", ptypes.BlessedRef},
		{foo + "my $o = Foo->new;\nmy $n = $o->name;\n", "$o->name", ptypes.Str},
		{foo + "my $m = Foo->name;\n", "Foo->name", ptypes.Str},
		{foo + "my $o = Foo->new;\nmy $meth = \"name\";\nmy $d = $o->$meth;\n", "$o->$meth", ptypes.Unknown},
		{"use v5.40;\nuse experimental 'class';\nclass Pt { field $x = 1; method get { return $x } }\nmy $p = Pt->new;\nmy $v = $p->get;\n",
			"$p->get", ptypes.Scalar},
	})
}

// TestNodeInferPortTrailingIf: a sub whose last statement is an if with an else returns what each branch's last
// statement gives, an elsif chain too; one with no else falls off with its condition's value, which is not known.
// perl 5.42.0 -w prints 1,s,2.5,s,s,1 for f(1), f(0), g(0,1), g(0,0), k(0), k(1), and h(0) is 0, the condition.
func TestNodeInferPortTrailingIf(t *testing.T) {
	checkPort(t, []portCase{
		{"sub f { if ($_[0]) { 1 } else { \"s\" } }\nmy $x = f(1);\n", "f(1)", ptypes.Join(ptypes.Int, ptypes.Str)},
		{"sub g { if ($_[0]) { 1 } elsif ($_[1]) { 2.5 } else { \"s\" } }\nmy $x = g(0, 1);\n", "g(0, 1)",
			ptypes.Join(ptypes.Join(ptypes.Int, ptypes.Num), ptypes.Str)},
		{"sub h { if ($_[0]) { 1 } }\nmy $x = h(0);\n", "h(0)", ptypes.Unknown},
		{"sub k { if ($_[0]) { return 1 } else { \"s\" } }\nmy $x = k(0);\n", "k(0)", ptypes.Join(ptypes.Int, ptypes.Str)},
		{"sub u { unless ($_[0]) { 1 } else { \"s\" } }\nmy $x = u(0);\n", "u(0)", ptypes.Join(ptypes.Int, ptypes.Str)},
	})
}

// TestNodeInferPortBlockReturns: a return in an eval block or a sort block returns from that block, not the sub around
// it; one in a map block returns from the sub. perl 5.42.0 -w prints 2 for `f() + 1` silently, ARRAY for `ref g()`
// and "early" for h.
func TestNodeInferPortBlockReturns(t *testing.T) {
	checkPort(t, []portCase{
		{"sub f { my $x = eval { return undef }; return 1 }\nmy $z = f() + 1;\n", "f()", ptypes.Int},
		{"sub g { my @s = sort { return 0 } 3, 1; return [] }\nmy $y = g();\n", "g()", ptypes.ArrayRef},
		{"sub h { my @m = map { return [] } 1; return 1 }\nmy $w = h();\n", "h()", ptypes.Join(ptypes.ArrayRef, ptypes.Int)},
	})
}

// TestNodeInferPortWidenWritten: a sub reads a variable from around it at the value it has when called, which any
// assignment to it in the file may have set, so the sub reads it at its sigil's type; and after a sub, or an anonymous
// sub, that writes it, the variable holds what it held or what the sub wrote. perl 5.42.0 -w prints 1, 6 and 6 for
// the first three silently, and warns "Use of uninitialized value $p in string eq" for the last, where nothing but the
// declaration assigns $p.
func TestNodeInferPortWidenWritten(t *testing.T) {
	checkPort(t, []portCase{
		{"my $p = undef;\nsub r { $p eq \"n\" }\nsub w { $p = \"n\" }\nw();\nmy $b = r();\n", "w()", ptypes.Str},
		{"my $p = undef;\nsub w { $p = 5 }\nw();\nmy $q = $p + 1;\n", "w()", ptypes.Int},
		{"my $p = undef;\nmy $f = sub { $p = 5 };\n$f->();\nmy $q = $p + 1;\n", "$f->()", ptypes.Unknown},
	})
	src := "my $p = undef;\nsub r { $p eq \"n\" }\nmy $b = r();\n"
	if got := coercions(t, src); len(got) != 1 {
		t.Errorf("%q: %+v, want the Undef in eq reported", src, got)
	}
}

// TestNodeInferPortSubLocals: a variable a sub's body declares keeps the type the body gives it; only what the body
// does to variables around it is not kept where the sub is written. perl 5.42.0 -MO=Deparse keeps `my $x = 1` and
// `$x + 1` as written; the symbols are what testdata/reports's decl/sub_named and calls/param_usage goldens hold.
func TestNodeInferPortSubLocals(t *testing.T) {
	for _, tc := range []struct {
		src, name string
		want      ptypes.Type
	}{
		{"sub greet { my $x = 1; }\n", "$x", ptypes.Int},
		{"sub calc { my $x = shift; my $result = $x + 1; }\n", "$result", ptypes.Num | ptypes.Inf},
		{"my $f = sub { my $inner = 1; };\n", "$inner", ptypes.Int},
	} {
		res, _ := analyzeNode(t, tc.src)
		got := ptypes.Unknown
		for _, s := range res.Symbols.AllSymbols() {
			if s.Name == tc.name {
				got = s.Type
			}
		}
		if got != tc.want {
			t.Errorf("%q: %s is %v, want %v", tc.src, tc.name, got, tc.want)
		}
	}
}

// TestNodeInferPortForwardDecl: `sub f;` declares a sub and defines none, so it puts no symbol, as decl/sub_named's
// golden holds; perl 5.42.0 prints "" for `sub forward; print defined &forward`.
func TestNodeInferPortForwardDecl(t *testing.T) {
	res, _ := analyzeNode(t, "sub forward;\nsub answer { 42 }\n")
	for _, s := range res.Symbols.AllSymbols() {
		if s.Name == "forward" || s.Name == "main::forward" {
			t.Errorf("sub forward; put %+v", s)
		}
	}
}

// TestNodeInferPortParamTypes: a named sub's parameters -- its signature's scalars, else what `my (...) = @_` unpacks
// as its first statement, else the `my $v = shift` statements it opens with, else $_[0] where it reads that -- are
// typed by what the operators and builtins they are handed expect of them, every constraint intersected; a parameter
// nothing constrains is Unknown, and a sub none of whose parameters is constrained records none.
func TestNodeInferPortParamTypes(t *testing.T) {
	for _, tc := range []struct {
		src, sub string
		names    []string
		want     []ptypes.Type
	}{
		{"sub calc { my $x = shift; my $result = $x + 1; }\n", "calc", []string{"$x"}, []ptypes.Type{ptypes.Num}},
		{"sub cat { my ($x, $y) = @_; $x . $y }\n", "cat", []string{"$x", "$y"}, []ptypes.Type{ptypes.Str, ptypes.Str}},
		{"use v5.36;\nsub mul($x, $y) { $x * $y }\n", "mul", []string{"$x", "$y"}, []ptypes.Type{ptypes.Num, ptypes.Num}},
		{"sub size { length($_[0]) }\n", "size", []string{"$_[0]"}, []ptypes.Type{ptypes.Undef | ptypes.Str}},
		{"sub two { my $a1 = shift; my $b1 = shift; $b1 + 1 }\n", "two", []string{"$a1", "$b1"}, []ptypes.Type{ptypes.Unknown, ptypes.Num}},
		{"sub passthrough { my $x = shift; return $x; }\n", "passthrough", nil, nil},
	} {
		res, _ := analyzeNode(t, tc.src)
		sym, ok := res.Symbols.Lookup("main::" + tc.sub)
		if !ok {
			t.Fatalf("%q: no main::%s", tc.src, tc.sub)
		}
		if !slices.Equal(sym.ParamNames, tc.names) || !slices.Equal(sym.ParamTypes, tc.want) {
			t.Errorf("%q: params %v %v, want %v %v", tc.src, sym.ParamNames, sym.ParamTypes, tc.names, tc.want)
		}
	}
}

// TestNodeInferPortQualifiedMethod: a method name written qualified, `Foo->Bar::baz()`, names the sub it calls
// whatever the invocant's class, known or not: perl 5.42.0 prints 1 for both below.
func TestNodeInferPortQualifiedMethod(t *testing.T) {
	checkPort(t, []portCase{
		{"package Bar;\nsub baz { 1 }\npackage Foo;\nsub new { bless {}, shift }\npackage main;\nmy $x = Foo->Bar::baz();\n",
			"Foo->Bar::baz()", ptypes.Int},
		{"package Bar;\nsub baz { 1 }\npackage main;\nmy $o = bless {}, \"Q\";\nmy $y = $o->Bar::baz();\n", "$o->Bar::baz()", ptypes.Int},
	})
}

// TestNodeInferFailureUndef: a builtin's Undef that CORE.tpm writes Maybe[T], one it gives only when it fails, is not
// held against its result in an operand: perl 5.42.0 -w prints "1>" for both of the first two silently. Nor is the undef
// of normal use that it writes T|Undef, as prototype's: perl warns "Use of uninitialized value in concatenation" on the
// last, and WarnPossibleUndef alone reports it.
func TestNodeInferFailureUndef(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"my $s = fileno(STDOUT) . \">\";\n", 0},
		{"my $s = scalar(fileno(STDOUT)) . \">\";\n", 0},
		{"my $p = prototype(sub {}) . \"x\";\n", 0},
	} {
		if got := coercions(t, tc.src); len(got) != tc.want {
			t.Errorf("%q: %+v, want %d reported", tc.src, got, tc.want)
		}
	}
}

// diagCase is a source and the messages of what it reports, in order; none for a source perl is silent on.
type diagCase struct {
	src  string
	want []string
}

// messages is the code and message of each diagnostic, as goldenReport prints them.
func messages(ds []infer.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code+" "+d.Message)
	}
	return out
}

// checkDiags runs each case through the index on an empty @INC, so a module is one a declaration file types, with
// opts, and checks what it reports.
func checkDiags(t *testing.T, opts infer.Options, cases []diagCase) {
	t.Helper()
	for _, tc := range cases {
		path := filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": tc.src}), "main.pl")
		idx := infer.NewNodeProjectIndex(load.INC{})
		idx.Options = opts
		res, err := idx.AnalyzeFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := messages(res.Diagnostics); !slices.Equal(got, tc.want) {
			t.Errorf("%q: reports %q, want %q", tc.src, got, tc.want)
		}
	}
}

// TestNodeInferPortArgChecks: a builtin's arguments are checked against CORE.tpm's slots, and a call with fewer than
// any candidate takes is reported. perl 5.42.0 refuses `keys("x")`, `push $x, 1`, `join()` and `substr("a")` at
// compile time, as it refuses `exists(%h)` ("not a HASH or ARRAY element") and `defined(@a)` ("Can't use
// 'defined(@array)'"), and -w warns "Use of uninitialized value in die" on `die undef` and "length() used on @a" on both
// length calls. It is silent on the rest: an array in rand's `$` slot is its count, print takes an array's elements,
// open takes a string naming the handle, and fileno's Undef is only a closed handle's.
func TestNodeInferPortArgChecks(t *testing.T) {
	checkDiags(t, infer.Options{}, []diagCase{
		{"my $k = keys(\"x\");\n", []string{"type-mismatch call to keys: argument 1 expects Array|Hash, got Str"}},
		{"my $x = 1;\npush $x, 1;\n", []string{"type-mismatch call to push: argument 1 expects Array, got Int"}},
		{"eval { die undef };\n", []string{"type-mismatch call to die: argument 1 expects Boolean|Str|DualVar|Ref, got Undef"}},
		{"my @a = (1, 2);\nmy $l = length(@a);\n", []string{"type-mismatch call to length: argument 1 expects Undef|Str, got Array"}},
		{"my @a = (1, 2);\nmy $l = length(1 ? @a : \"x\");\n", []string{"type-mismatch call to length: argument 1 expects Undef|Str, got Str|Array"}},
		{"my %h = (a => 1);\nmy $e = exists(%h);\n", []string{"type-mismatch call to exists: argument 1 expects Scalar, got Hash"}},
		{"my @a = (1, 2);\nmy $d = defined(@a);\n", []string{"type-mismatch call to defined: argument 1 expects Scalar, got Array"}},
		{"my $j = join();\n", []string{"call_arity Not enough arguments for join"}},
		{"my $s = substr(\"a\");\n", []string{"call_arity Not enough arguments for substr"}},
		{"my @a = (1);\nmy $n = int(rand(@a));\n", nil},
		{"my @a = (1);\nprint @a;\n", nil},
		{"my $f = \"F\";\nopen($f, '<', 'x');\n", nil},
		{"my $s = length(fileno(STDOUT));\n", nil},
	})
}

// TestNodeInferPortDeclaredCalls: a call to a sub a declaration file types selects its candidate by the arguments, and
// one no candidate takes is reported; an array argument flattens, so the call has at least its other arguments. perl
// 5.42.0 dies "Usage: POSIX::floor(x)" on `floor(1, 2)` and `floor(1, 2, @a)`, warns "isn't numeric" on
// `floor("abc")`, and prints 1 for `floor(@a)`. blessed's Undef is possible, not certain, so it is reported only
// under WarnPossibleUndef: perl prints "c" for `lc($b)` of a blessed reference, and -w warns "Use of uninitialized
// value $u in lc" when blessed gives undef. length's slot takes Undef, so it is not the probe here.
func TestNodeInferPortDeclaredCalls(t *testing.T) {
	floor := "use POSIX qw(floor);\nmy @a = (1);\n"
	blessed := "use Scalar::Util qw(blessed);\nmy $b = blessed(bless {}, \"C\");\nmy $l = lc($b);\n"
	checkDiags(t, infer.Options{}, []diagCase{
		{floor + "my $f = floor(1, 2);\n", []string{"arity-mismatch call to floor: no declared candidate takes 2 argument(s)"}},
		{floor + "my $f = floor(1, 2, @a);\n", []string{"arity-mismatch call to floor: no declared candidate takes at least 2 argument(s)"}},
		{floor + "my $f = floor(@a);\n", nil},
		{floor + "my $f = floor(\"abc\");\n", []string{"coercion-mismatch call to floor: argument 1 expects Num, got Str"}},
		{blessed, nil},
	})
	checkDiags(t, infer.Options{WarnPossibleUndef: true}, []diagCase{
		{blessed, []string{"type-mismatch call to lc: argument 1 expects Str, got Undef|Str"}},
	})
}

// TestNodeInferEmptyListReturn: a call in list context of a sub that gives an empty list, by `()` or a bare `return`,
// adds no element; in scalar context it is undef. perl 5.42.0 -w is silent on those that want 0 and says "Use of
// uninitialized value" of each that wants 1.
func TestNodeInferEmptyListReturn(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{`sub e { () } print "a", e();`, 0},
		{`sub e { return } print "a", e();`, 0},
		{`sub e { return () } print "a", e();`, 0},
		{`my sub e { return } print "a", e();`, 0},
		{`package Foo; sub e { return } package main; print "a", Foo->e, Foo::e();`, 0},
		{`sub e { return } for my $x (e()) { print $x }`, 0},
		{`sub e { return } for my $x (e(), 5) { print "a" . $x }`, 0},
		{`sub e { return } my @a = e(); print "a", @a;`, 0},
		{`sub e { return } my @a = (e(), 5); print "a" . $a[0];`, 0},
		{`sub e { return } my $r = [e(), 5]; print "a" . $r->[0];`, 0},
		{`sub e { return } my ($x) = (e(), 5); print "a" . $x;`, 0},
		{`sub e { return } print "a", ("x" ? e() : 1);`, 0},
		{`sub e { return } print "a", $0 && e();`, 0},
		{`sub e { return } sub g { e() } print "a", g();`, 0},
		{`sub e { return } sub g { return $_[0] ? e() : 1 } print "a", g(1);`, 0},
		{`sub e { return } sub g { return $_[0] && e() } print "a", g(1);`, 0},
		{`sub c { return 1 if $_[0]; return } print "a", c();`, 0},
		{`sub c { return fileno STDOUT if $_[0]; return } print "a", c(1), c();`, 0},
		{`sub e { if ($_[0]) { 1 } else { () } } print "a", e();`, 0},

		{`sub e { return } sub g { return ("a", e()) } print "a", g();`, 0},
		{`sub e { return } sub g { return ("a", e()) } for my $x (g()) { print "a" . $x }`, 0},
		{`sub e { return } sub g { return (e(), e()) } print "a", g();`, 0},

		{`sub e { () } print "a" . e();`, 1},
		{`sub e { return } sub g { return ("a", e()) } print "a" . g();`, 1},
		{`sub e { return } print "a" . e();`, 1},
		{`sub e { return } my $x = e(); print "a" . $x;`, 1},
		{`sub e { return } my ($x) = e(); print "a" . $x;`, 1},
		{`sub e { return } sub g { e() } print "a" . g();`, 1},
		{`sub e { return } sub g { return $_[0] ? e() : 1 } print "a" . g(1);`, 1},
		{`sub e { return undef } print "a", e();`, 1},
		{`sub e { return undef } print "a", ("x" ? e() : 1);`, 1},
		{`sub c { return 1 if $_[0]; return undef } print "a", c();`, 1},
	} {
		if _, res, _ := indexed(t, load.INC{}, tc.src+"\n"); len(res.Diagnostics) != tc.want {
			t.Errorf("%s\n%v, want %d", tc.src, res.Diagnostics, tc.want)
		}
	}
}

// TestPossibleUndefInPrintList: the undef of a builtin CORE.tpm declares T|Undef is possible, so WarnPossibleUndef alone
// reports it, in print's list, an operand, another builtin's argument, a variable and a sub's return, and one that is
// all a call gives is reported by default. perl 5.42.0 -w is silent on each of the first and says "Use of uninitialized
// value" of each of the others.
func TestPossibleUndefInPrintList(t *testing.T) {
	const one = `sub one ($) { return $_[0] } `
	const b = `use Scalar::Util qw(blessed); my $r = bless {}, "F"; `
	possible := []string{
		one + `print prototype(\&one), "\n";`,
		one + `print "a" . prototype(\&one);`,
		one + `print uc(prototype(\&one));`,
		one + `my $p = prototype(\&one); print $p, "\n";`,
		one + `print scalar(prototype(\&one)), "\n";`,
		one + `sub k { return prototype(\&one) } print k(), "\n";`,
		`my %h = (a => 1); print "a" . each(%h);`,
		`sub w { return "a" . wantarray } my $v = w();`,
		one + `print uc($_ = prototype(\&one));`,
		one + `my @a; print uc($a[0] = prototype(\&one));`,
		b + `my $x = blessed($r); print lc($x);`,
		b + `my $x = 1; if (!@ARGV) { $x = blessed($r) } print lc($x);`,
		one + `my $p = prototype(\&one); if (!defined $p) { print "none" } print lc($p);`,
		`my $x = undef; for (1, 2) { print $x + 1 if $_ == 2; $x = 5 }`,
		b + `my $x = undef; for (1) { $x = blessed($r) } print lc($x);`, // what a loop leaves
		`use feature "try"; ` + b + `my $x = blessed($r); try { 1 } catch ($e) { $x = undef } print lc($x);`,
	}
	certain := []string{
		`print undef, "\n";`,
		`sub e { return undef } print e(), "\n";`,
		`print "a" . scalar(undef);`,
		one + `my $p = prototype("CORE::print"); if (!defined $p) { print $p . "a" }`,
		one + `my $p = prototype("CORE::print"); unless (defined $p) { print lc $p }`,
		`my $n = fileno(STDIN); close STDIN; $n = fileno(STDIN); if (!defined $n) { print $n + 1 }`,
		`my $w = wantarray; if (!defined $w) { print $w + 1 }`,
		one + `my $p = prototype(\&one); if (defined $p) { $p = undef } print $p . "a";`,
		`my $n = fileno(STDIN); if (defined $n) { $n = undef } print $n + 1;`,
		`for (1, 2) { my $p = prototype("CORE::print"); if (!defined $p) { print $p . "a" } }`,
	}
	for _, warn := range []bool{false, true} {
		for i, src := range append(slices.Clone(possible), certain...) {
			want := 1
			if i < len(possible) && !warn {
				want = 0
			}
			idx := infer.NewNodeProjectIndex(load.INC{})
			idx.Options.WarnPossibleUndef = warn
			res, err := idx.AnalyzeFile(filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": src + "\n"}), "main.pl"))
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Diagnostics) != want {
				t.Errorf("warn %v: %s\n%v, want %d", warn, src, res.Diagnostics, want)
			}
		}
	}
}

// TestUndefOnOnePathIsANote: an undef that one path of several gives, by a return of a sub of the file, an arm of a
// ternary or a branch, is a note that says which line gives it (perigrin, 2026-12-26: "Give a note"), and one that every
// path gives is an error. WarnPossibleUndef changes neither. perl 5.42.0 -w is silent on each of the first, run with no
// argument or with one, and says "Use of uninitialized value" of each of the others in both runs.
func TestUndefOnOnePathIsANote(t *testing.T) {
	const m2 = "sub m2 {\n return undef unless $_[0]; return 'x' }\n"
	const line2 = "; line 2 gives the undef, on one path of several"
	const b = "use Scalar::Util qw(blessed); my $r = bless {}, 'F'; "
	const lc = "type-mismatch call to lc: argument 1 expects Str, got Undef|Str"
	for _, warn := range []bool{false, true} {
		for _, tc := range []struct {
			src  string
			note string
		}{
			{m2 + "print m2(1);", "type-mismatch call to print: argument 1 expects Str, got Undef|Str" + line2},
			{m2 + "print 'a' . m2(1);", `coercion-mismatch right operand of ".": expected Str, got Undef|Str` + line2},
			{m2 + "my $v = m2(1); print uc($v);", "type-mismatch call to uc: argument 1 expects Str, got Undef|Str" + line2},
			{m2 + "sub k { my $r = m2(1); return $r }\nprint k();", "type-mismatch call to print: argument 1 expects Str, got Undef|Str" + line2},
			{m2 + "print uc($_ = m2(1));", "type-mismatch call to uc: argument 1 expects Str, got Undef|Str" + line2},
			{m2 + "print '' || m2(1);", "type-mismatch call to print: argument 1 expects Str, got Undef|Str" + line2},
			{"sub c { return 1 if $_[0];\n return }\nprint 1 + c(1);", `coercion-mismatch right operand of "+": expected Num, got Undef|Int` + line2},
			{"print !@ARGV ? 'x' :\n undef;", "type-mismatch call to print: argument 1 expects Str, got Undef|Str" + line2},
			{"my $x = 'a'; if (@ARGV) {\n $x = undef } print uc($x);", "type-mismatch call to uc: argument 1 expects Str, got Undef|Str" + line2},
			{"my $x =\n undef; $x = 'a' if !@ARGV; print uc($x);", "type-mismatch call to uc: argument 1 expects Str, got Undef|Str" + line2},
			// The other path gives a possible one, or none.
			{b + "my $x =\n undef; if (@ARGV) { $x = blessed($r) } print lc($x);", lc + line2},
			{b + "my $x = blessed($r); if (!@ARGV) {\n $x = undef } print lc($x);", lc + line2},
			{b + "my $x; if (@ARGV) { $x = blessed($r) } else {\n $x = undef } my $y = $x; print lc($y);", lc + line2},
			{b + "my $x; if (!@ARGV) {\n $x = undef } else { $x = blessed($r) } print lc($x);", lc + line2},
			{b + "my $x = @ARGV ? 'a' :\n undef; eval { defined $x or die; $x = blessed($r) }; print lc($x);", lc + line2},
			{"my $p = prototype('CORE::print'); if (!@ARGV) {\n $p = undef } print lc($p);", lc + line2},
			{"my $p =\n undef; $p = prototype('CORE::lc') if @ARGV; print lc($p);", lc + line2},
			{"my $x = @ARGV ? 'a' :\n undef; eval { defined $x or die; $x = 'b' }; print lc($x);", lc + line2},
			{"sub e { return undef } print e();", ""},
			{"sub e { return undef if $_[0]; return } print 'a' . e();", ""},
			{"print @ARGV ? undef : undef;", ""},
			{"my $x = 'a'; if (@ARGV) { $x = undef } else { $x = undef } print uc($x);", ""},
		} {
			idx := infer.NewNodeProjectIndex(load.INC{})
			idx.Options.WarnPossibleUndef = warn
			res, err := idx.AnalyzeFile(filepath.Join(writeFiles(t, t.TempDir(), map[string]string{"main.pl": tc.src + "\n"}), "main.pl"))
			if err != nil {
				t.Fatal(err)
			}
			severity := infer.Info
			if tc.note == "" {
				severity = infer.Error
			}
			if ds := res.Diagnostics; len(ds) != 1 || ds[0].Severity != severity || tc.note != "" && messages(ds)[0] != tc.note {
				t.Errorf("warn %v: %s\n%v, want one %v %q", warn, tc.src, ds, severity, tc.note)
			}
		}
	}
}

// TestNodeEachOnce holds each to preorder, which notes every node: the same nodes, each once, in the same order, also
// under a node of several readings and where empty nodes share their place.
func TestNodeEachOnce(t *testing.T) {
	check := func(src string, got, want []cst.ID) {
		if !slices.Equal(got, want) {
			t.Errorf("%q: each passes %d nodes, want %d", src, len(got), len(want))
		}
	}
	for _, src := range []string{
		"my ($x, @y) = (1, [2, {}], sub { return $_[0] });\n",
		"sub f {} f(); ;; {;} {;} for (;;) { last } if (1) {} else {}\n",
		"my @r = map { +{ a => $_ } } 1 .. 3; print {*STDOUT} <<E, \"$r[0]{a} @{[ 1 ]}\";\nx $r[1]\nE\n",
	} {
		root := nodeSPPF(t, src).Root()
		check(src, infer.NodeEach(root), nodeIDs(preorder(root)))
	}
	src, root, print := printFh(t, "my $fh = \\*STDOUT; ")
	if print.Readings() != 2 {
		t.Fatalf("%q: %d readings, want 2", src, print.Readings())
	}
	check(src, infer.NodeEach(root), nodeIDs(preorder(root)))
}

func nodeIDs[N cst.Node[N]](ns []N) (ids []cst.ID) {
	for _, n := range ns {
		ids = append(ids, n.ID())
	}
	return ids
}
