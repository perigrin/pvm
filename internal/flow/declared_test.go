// ABOUTME: Calls the subs that the shipped .tpm files declare, with arguments good and bad, and holds what perl gives
// ABOUTME: against the declared type, so that a declaration that leaves out a value fails.

package flow

import (
	"fmt"
	"io/fs"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

// notCalled is each module whose subs the test does not call, and why.
var notCalled = map[string]string{
	"CORE": "TestCallsAgainstPerl calls the builtins", "Config": "has variables, and subs that print",
	"Archive::Tar": "methods, and files", "Class::Struct": "makes classes", "Exporter": "installs names", "File::Spec": "methods", "File::Spec::Unix": "methods",
	"File::Copy": "files", "File::Find": "files", "File::Path": "files", "File::Temp": "files", "Storable": "files", "SDBM_File": "files",
	"ExtUtils::MakeMaker": "files", "ExtUtils::Manifest": "files", "FileHandle": "methods", "IO::File": "methods", "IO::Handle": "methods",
	"IO::Select": "methods", "IO::Socket": "methods, and the network", "IO::Socket::IP": "methods, and the network", "HTTP::Tiny": "the network", "Net::Ping": "the network",
	"DynaLoader": "loads libraries", "XSLoader": "loads libraries", "Term::ReadLine": "a terminal", "Tie::Hash": "methods", "Locale::Maketext::Simple": "its import makes its subs: TestDeclaredCalls",
	"Moose": "is no part of perl", "Moose::Role": "is no part of perl", "Mojolicious::Lite": "is no part of perl", "Future::AsyncAwait": "is no part of perl",
}

// notSafe is each sub of the others that would end, stop or change the process, or files.
var notSafe = strings.Fields(`
	POSIX::_exit POSIX::exit POSIX::abort POSIX::fork POSIX::pause POSIX::kill POSIX::raise POSIX::setuid POSIX::setgid POSIX::setpgid POSIX::tcsetpgrp
	POSIX::setsid POSIX::nice POSIX::chmod POSIX::chown POSIX::lchown POSIX::link POSIX::creat POSIX::rename POSIX::remove POSIX::unlink POSIX::rmdir
	POSIX::mkdir POSIX::mkfifo POSIX::utime POSIX::system POSIX::open POSIX::close POSIX::dup POSIX::dup2 POSIX::sigsuspend POSIX::sigprocmask
	POSIX::sigaction POSIX::write POSIX::read POSIX::chdir POSIX::sleep POSIX::alarm POSIX::wait POSIX::waitpid POSIX::exec POSIX::umask POSIX::fcntl
	POSIX::tcsendbreak POSIX::tcdrain POSIX::tcflow POSIX::tcflush POSIX::execl POSIX::printf POSIX::perror Cwd::chdir Test::More::BAIL_OUT Test::More::skip
	Test::More::todo_skip Time::HiRes::sleep Time::HiRes::usleep Time::HiRes::nanosleep Time::HiRes::clock_nanosleep Time::HiRes::alarm Time::HiRes::ualarm
	Time::HiRes::setitimer Time::HiRes::utime Getopt::Long::HelpMessage Getopt::Long::VersionMessage Socket::getaddrinfo Socket::getnameinfo
	Socket::inet_aton Socket::inet_pton`)

// given is what a parameter of a type is called with, odd what any is.
var given = []struct {
	of   types.Type
	with []string
}{
	{types.Int, []string{"0", "1", "3", "-1", "65", "'7'", "255"}}, {types.Num, []string{"1.5", "-2", "1e300", "'3.25'"}},
	{types.Str, []string{"'abc'", "'a.b.c'", "'/usr/bin/perl'", "'.'", "'/'", "'127.0.0.1'", "'UTF-8'", "''", "'12 xyz'", "'x=1'", `"\x{263a}"`, "'latin1'", "'/nope'"}},
	{types.CodeRef, []string{"sub { $_ }", "sub { 1 }", "sub { 0 }", "sub { ($a, $b) }"}}, {types.ArrayRef, []string{"[1, 2]", "[]", "['a', [1]]"}},
	{types.HashRef, []string{"{ a => 1 }", "{}"}}, {types.Undef, []string{"undef"}}, {types.Boolean, []string{"1", "0", "!!0"}},
	{types.GlobRef, []string{"$fh", "\\*STDIN"}}, {types.Glob, []string{"*STDIN"}}, {types.BlessedRef, []string{"$obj", "$fh"}}, {types.Regex, []string{"qr/a/"}},
}

var odd = []string{"undef", "''", "'abc'", "0", "-1", "2.5", "9**9**9", "-sin(9**9**9)", "[]", "{}", "\\1", "$obj", "$ov", "$fh", "!!0", "1e20", "$!", `"\x{100}"`, "18446744073709551615"}

// argument is one that a parameter of type t takes.
func argument(r *rand.Rand, t types.Type) string {
	var from []string
	for _, g := range given {
		if t&g.of == g.of {
			from = append(from, g.with...)
		}
	}
	if len(from) == 0 {
		from = odd
	}
	return from[r.Intn(len(from))]
}

// callsOf is some calls of a sub with the candidates sigs: what it declares to take, one odd value among it, and too few.
func callsOf(r *rand.Rand, sigs []types.Signature, count int) []string {
	calls := map[string]bool{}
	for _, sig := range sigs {
		if len(sig.Params) == 0 {
			calls[""] = true
			continue
		}
		for range count {
			var args []string
			for _, p := range sig.Params {
				switch {
				case p.Sigil == '&':
					args = append(args, argument(r, types.CodeRef))
				case p.Slurpy():
					for range r.Intn(5) {
						args = append(args, argument(r, p.Element))
					}
				case p.Required || r.Intn(2) == 0:
					args = append(args, argument(r, p.Type))
				}
			}
			calls[strings.Join(args, ", ")] = true
			if len(args) > 0 {
				calls[strings.Join(args[1:], ", ")] = true
				args[r.Intn(len(args))] = odd[r.Intn(len(odd))]
				calls[strings.Join(args, ", ")] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(calls))
}

const declaredStart = `use v5.40; no strict; no warnings; use %s ();
package Ov { use overload '0+' => sub { 5 }, '""' => sub { '5s' }, '==' => sub { 1 }, 'fallback' => 1; }
my $obj = bless {}, 'Obj'; my $ov = bless [], 'Ov'; open my $fh, '<', '/dev/null'; open STDIN, '<', '/dev/null'; open STDOUT, '>', '/dev/null';
`

// TestDeclaredAgainstPerl is slow: some minutes for each perl. PVM_FLOW_PROGRAMS is how many calls of each candidate.
func TestDeclaredAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	r, count := rand.New(rand.NewSource(setting("PVM_FLOW_SEED", 1))), int(setting("PVM_FLOW_PROGRAMS", 3))
	eachDeclared(t, func(module string, subs map[string][]types.Signature) {
		if notCalled[module] != "" {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(subs)) {
			sub := module + "::" + name
			sigs := subs[name]
			if name == "import" || slices.Contains(notSafe, sub) || sigs[0].Invocant != nil || !slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Returns != types.None }) {
				continue
			}
			answers, wrong := 0, 0
			for _, args := range callsOf(r, sigs, count) {
				call := sub + "(" + args + ")"
				src := fmt.Sprintf(declaredStart, module) + "eval { my $x = " + call + ";\n#? $x\n1 };\neval { my @l = (" + call + ", [7]);\n#? $l[0]\n#? $l[1]\n#? $l[-2]\n#? $#l\n1 };\n"
				for _, perl := range strings.Split(perls, ":") {
					narrow, ran := against(t, perl, src)
					if answers += ran; len(narrow) > 0 && wrong < 3 {
						wrong++
						t.Errorf("%s: %s", call, strings.Join(narrow, "\n"))
					}
				}
			}
			if answers == 0 {
				t.Logf("%s gives nothing", sub)
			}
		}
	})
}

// eachDeclared calls do with each package of the shipped .tpm files.
func eachDeclared(t *testing.T, do func(module string, subs map[string][]types.Signature)) {
	t.Helper()
	root := filepath.Join("..", "declarations")
	err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".tpm" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		facts, err := tpm.ReadFacts(src)
		if err != nil {
			return err
		}
		module := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(path, root+string(filepath.Separator)), ".tpm"), string(filepath.Separator), "::")
		for _, p := range facts.Packages {
			do(module, p.Signatures)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestDeclaredCalls: what a call of a declared sub gives, and how many values.
func TestDeclaredCalls(t *testing.T) {
	holds(t, map[string]string{
		"an import as it runs":  "use POSIX qw(isatty);\n{ package Mine; require Exporter; our @ISA = 'Exporter'; our @EXPORT_OK = 'isatty'; sub isatty { [] } }\nMine->import('isatty');\nmy $x = isatty(0);\n#: $x  Scalar",
		"an import of a module": "use POSIX qw(isatty);\nmy $x = isatty(0);\n#: $x  Undef | True | False",
		"a test of nothing":     "use Test::More;\nmy $u;\nmy $x = is($u, 2);\n#: $x  Int | False",
		"none in a list":        "use Encode;\nmy %h = (enc => find_encoding('nope'), b => 1);\nmy $x = find_encoding('nope');\n#: $h{enc}  Undef | Str | Blessed[Ref]\n#: $x  Undef | Blessed[Ref]",
		"no value":              "use Scalar::Util ();\nmy $r = [];\nmy @l = (Scalar::Util::unweaken($r), 2);\n#: $l[0]  Int\nmy $x = Scalar::Util::unweaken($r);\n#: $x  Undef",
		"a list of numbers":     "use POSIX ();\nmy ($x) = POSIX::strtol('a', 1);\n#: $x  Undef | Int",
		"a word that is no one": "use Locale::Maketext::Simple;\nmy $x = loc();\n#: $x  Undef | Str",
	})
}

// TestRenamedLists: the refaliases that are not followed leave any value in what they rename.
func TestRenamedLists(t *testing.T) {
	const start = "use feature qw(refaliasing declared_refs);\nno warnings;\n"
	holds(t, map[string]string{
		"a list declared so":      start + "my @q = (1);\nmy (\\@a) = (\\@q);\npush @a, [];\n#: $q[-1]  Scalar",
		"one after a plain one":   start + "my @q = (1);\nmy ($b, \\@a) = (2, \\@q);\npush @a, [];\n#: $q[-1]  Scalar",
		"a list in our":           start + "my $q = 1;\nour (\\$x) = (\\$q);\n$x = [];\n#: $q  Scalar",
		"a plain list":            start + "my ($x, $y) = (\"a\\n\", 2);\n#: $x  Str\n#: $y  Int",
		"a sub":                   start + "sub f { 1 }\n\\&f = sub { 'g' };\nmy $c = f();\n#: $c  Scalar",
		"a sub in a variable":     start + "sub f { 1 }\nmy $r = sub { 'g' };\n\\&f = $r;\nmy ($c, $d) = (f(), (\\&f)->());\n#: $c  Scalar\n#: $d  Scalar",
		"a sub in a list":         start + "sub f { 1 }\nmy $x;\n(\\$x, \\&f) = (\\2, sub { 'g' });\nmy $c = f();\n#: $c  Scalar",
		"a sub in a lexical name": start + "use feature 'lexical_subs';\nmy sub f { 1 }\n\\&f = sub { 'g' };\nmy $c = f();\n#: $c  Scalar",
	})
}

// TestDeclaredIsMonotone: what a declared sub gives is no narrower where its argument may be more, or the order in which
// the loop learns of the argument would show.
func TestDeclaredIsMonotone(t *testing.T) {
	kinds := []Members{Undef, False, Int, Num, Str, Glob, ScalarRef, ArrayRef, CodeRef, BlessedArray, DualVar, NaN}
	eachDeclared(t, func(module string, subs map[string][]types.Signature) {
		for name, sigs := range subs {
			for _, ctx := range []Context{ScalarContext, ListContext} {
				op := &Op{Context: ctx, declares: sigs, plain: true}
				gives := func(m Members) Type { return (&run{}).declared(op, []Type{one(m)}) }
				for _, a := range kinds {
					for _, b := range kinds {
						if few, more := gives(a), gives(a|b); !within(few, more) {
							t.Fatalf("%s::%s of %s is %s, and of %s %s", module, name, one(a), few, one(a|b), more)
						}
					}
				}
			}
		}
	})
}
