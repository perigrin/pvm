// ABOUTME: Calls the subs that the shipped .tpm files declare, with arguments good and bad, and holds what perl gives
// ABOUTME: against the declared type, so that a declaration that leaves out a value fails.

package flow

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

// notCalled is each module whose subs the test does not call, and why.
var notCalled = map[string]string{
	"CORE":         "TestCallsAgainstPerl calls the builtins",
	"Archive::Tar": "methods, and files", "Class::Struct": "makes classes", "Exporter": "installs names", "File::Spec": "methods", "File::Spec::Unix": "methods",
	"File::Copy": "files", "File::Find": "walks directories: TestDeclaredCalls", "File::Path": "files", "File::Temp": "files", "SDBM_File": "files",
	"ExtUtils::MakeMaker": "files", "ExtUtils::Manifest": "files", "FileHandle": "methods", "IO::File": "methods", "IO::Handle": "methods",
	"IO::Select": "methods", "IO::Socket": "methods, and the network", "IO::Socket::IP": "methods, and the network", "HTTP::Tiny": "the network", "Net::Ping": "the network",
	"XSLoader": "loads libraries", "Term::ReadLine": "a terminal", "Tie::Hash": "methods", "Locale::Maketext::Simple": "its import makes its subs: TestDeclaredCalls",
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
	Time::HiRes::setitimer Time::HiRes::utime Getopt::Long::HelpMessage Getopt::Long::VersionMessage Pod::Usage::pod2usage Socket::getaddrinfo Socket::getnameinfo
	Socket::inet_aton Config::config_vars DynaLoader::bootstrap DynaLoader::bootstrap_inherit DynaLoader::dl_load_file DynaLoader::dl_find_symbol
	DynaLoader::dl_install_xsub DynaLoader::dl_unload_file Storable::store Storable::nstore Storable::lock_store Storable::lock_nstore Storable::store_fd
	Storable::nstore_fd Storable::retrieve Storable::lock_retrieve Storable::retrieve_fd Storable::fd_retrieve Storable::file_magic`)

// working is arguments that a sub takes that dies of most others.
var working = map[string][][]string{
	"Encode::bytes2str": {{"'UTF-8'", "'abc'"}}, "Encode::str2bytes": {{"'UTF-8'", "'abc'"}}, "Encode::decode": {{"'UTF-8'", "'abc'"}}, "Encode::encode": {{"'UTF-8'", "'abc'"}},
	"Encode::from_to":   {{"my $s = 'abc'", "'UTF-8'", "'latin1'"}, {"my $s = \"\\xff\"", "'UTF-8'", "'latin1'", "Encode::FB_QUIET()"}},
	"Encode::perlio_ok": {{"'UTF-8'"}}, "Compress::Raw::Zlib::adler32": {{"'abc'"}}, "Compress::Raw::Zlib::crc32": {{"'abc'"}}, "Getopt::Long::Configure": {{"'default'"}},
	"Symbol::delete_package": {{"'Nope'"}}, "POSIX::assert": {{"1"}}, "POSIX::log": {{"2"}}, "POSIX::setpayload": {{"my $p", "1"}}, "POSIX::setpayloadsig": {{"my $p", "1"}},
	"POSIX::sigpending": {{"POSIX::SigSet->new"}},
	"Socket::inet_ntoa": {{"'abcd'"}}, "Socket::inet_ntop": {{"Socket::AF_INET()", "'abcd'"}, {"Socket::AF_INET6()", "'a' x 16"}},
	"Socket::inet_pton":    {{"Socket::AF_INET()", "'127.0.0.1'"}, {"Socket::AF_INET6()", "'::1'"}},
	"Socket::pack_ip_mreq": {{"'abcd'", "'efgh'"}}, "Socket::pack_ip_mreq_source": {{"'abcd'", "'efgh'", "'ijkl'"}}, "Socket::pack_ipv6_mreq": {{"'a' x 16", "1"}},
	"Socket::pack_sockaddr_in": {{"80", "'abcd'"}}, "Socket::pack_sockaddr_in6": {{"80", "'a' x 16", "1", "2"}},
	"Socket::sockaddr_in":     {{"80", "'abcd'"}, {"Socket::pack_sockaddr_in(80, 'abcd')"}},
	"Socket::sockaddr_in6":    {{"80", "'a' x 16"}, {"Socket::pack_sockaddr_in6(80, 'a' x 16)"}},
	"Socket::sockaddr_un":     {{"'/a'"}, {"Socket::pack_sockaddr_un('/a')"}},
	"Socket::sockaddr_family": {{"Socket::pack_sockaddr_un('/a')"}},
	"Socket::unpack_ip_mreq":  {{"Socket::pack_ip_mreq('abcd', 'efgh')"}}, "Socket::unpack_ip_mreq_source": {{"Socket::pack_ip_mreq_source('abcd', 'efgh', 'ijkl')"}},
	"Socket::unpack_ipv6_mreq": {{"Socket::pack_ipv6_mreq('a' x 16, 1)"}}, "Socket::unpack_sockaddr_in": {{"Socket::pack_sockaddr_in(80, 'abcd')"}},
	"Socket::unpack_sockaddr_in6": {{"Socket::pack_sockaddr_in6(80, 'a' x 16)"}}, "Socket::unpack_sockaddr_un": {{"Socket::pack_sockaddr_un('/a')"}},
	"Storable::freeze": {{"[1]"}}, "Storable::nfreeze": {{"[1]"}},
	"Getopt::Long::GetOptionsFromArray": {{"['--a']", "'a'", "\\my $a"}, {"['--b']", "'a'", "\\my $a"}}, "Getopt::Long::GetOptionsFromString": {{"'--a x'", "'a'", "\\my $a"}, {"'--b'", "'a'", "\\my $a"}},
	"Storable::thaw": {{"Storable::freeze([1])"}, {"Storable::freeze(\\1)"}}, "Storable::read_magic": {{"Storable::freeze([1])"}, {"Storable::nfreeze({ a => 1 })", "0"}},
	"Storable::dclone":   {{"[1]"}, {"\\'a'"}},
	"Test::More::eq_set": {{"[1, 2]", "[2, 1]"}, {"[1]", "[2]"}}, "Test::More::subtest": {{"'a'", "sub { Test::More::ok(1) }"}, {"'a'", "sub { Test::More::ok(0) }"}},
	"DynaLoader::dl_findfile": {{"'-L/lib'", "'-lc'"}, {"'/bin/sh'"}},
	"Time::Local::timegm":     localTime, "Time::Local::timelocal": localTime, "Time::Local::timegm_nocheck": localTime, "Time::Local::timelocal_nocheck": localTime,
	"Time::Local::timegm_modern": localTime, "Time::Local::timelocal_modern": localTime, "Time::Local::timegm_posix": localTime, "Time::Local::timelocal_posix": localTime,
}

var localTime = [][]string{{"1", "2", "3", "4", "5", "2001"}, {"1.5", "2", "3", "4", "5", "101"}}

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

var odd = []string{"undef", "''", "'abc'", "0", "-1", "2.5", "9**9**9", "-sin(9**9**9)", "[]", "{}", "\\1", "$obj", "$ov", "$fh", "!!0", "1e20", "$!", `"\x{100}"`, "18446744073709551615", "*STDOUT"}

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

// callsOf is some calls of a sub with the candidates sigs: what it declares to take, one odd value among it, and too few;
// and with undef, a false one and a glob in the place of each argument.
func callsOf(r *rand.Rand, sigs []types.Signature, count int, works [][]string) []string {
	calls := map[string]bool{}
	add := func(args []string) { calls[strings.Join(args, ", ")] = true }
	each := func(args []string) {
		add(args)
		for i := range args {
			for _, x := range []string{"undef", "!!0", "*STDOUT"} {
				with := slices.Clone(args)
				with[i] = x
				add(with)
			}
		}
	}
	for _, args := range works {
		each(args)
	}
	for _, sig := range sigs {
		if len(sig.Params) == 0 {
			calls[""] = true
			continue
		}
		var all []string
		for _, p := range sig.Params {
			switch {
			case p.Sigil == '&':
				all = append(all, argument(r, types.CodeRef))
			case p.Slurpy():
				add(all) // a constant may be declared so
				all = append(all, argument(r, p.Element))
			default:
				all = append(all, argument(r, p.Type))
			}
		}
		each(all)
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
			add(args)
			if len(args) > 0 {
				add(args[1:])
				args[r.Intn(len(args))] = odd[r.Intn(len(odd))]
				add(args)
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
	eachDeclared(t, func(module string, p *tpm.Package) {
		subs := p.Signatures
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
			for _, args := range callsOf(r, sigs, count, working[sub]) {
				call := sub + "(" + args + ")"
				src := fmt.Sprintf(declaredStart, module) + "eval { my $x = " + call + ";\n#? $x\n1 };\neval { my @l = (" + call + ", [7]);\n#? $l[0]\n#? $l[1]\n#? $l[-2]\n#? $#l\n1 };\n"
				for _, perl := range strings.Split(perls, ":") {
					narrow, ran := against(t, perl, src)
					if answers += ran; len(narrow) > 0 && wrong < 3 {
						wrong++
						t.Errorf("%s: %s", call, strings.Join(narrow, "\n"))
					}
					if slots, said := p.Writes[name]; said && len(slots) == 0 {
						if out := wrote(t, perl, module, sub, args); out != "" {
							t.Errorf("%s is marked :writes(none): %s", call, out)
						}
					}
				}
			}
			if answers == 0 {
				t.Errorf("%s gives nothing: name arguments that it takes in working", sub)
			}
		}
	})
}

// wrote is each argument that a call of sub with args changes, "" for none.
func wrote(t *testing.T, perl, module, sub, args string) string {
	t.Helper()
	// a call with an & passes the elements of @v themselves, whatever the prototype
	src := fmt.Sprintf(declaredStart, module) + `use overload (); use Scalar::Util ();
sub seen { map { !defined ? 'undef' : join '|', overload::StrVal($_), ref, ref \$_, builtin::is_bool($_) || 0, builtin::created_as_number($_) || 0 } @_ }
my @v = (` + args + `); my @was = seen(@v);
eval { &` + sub + `(@v) }; my @is = seen(@v);
for (0 .. $#was) { print STDERR "WROTE $_: $was[$_], then $is[$_]\n" if $was[$_] ne $is[$_] }
print STDERR "COMPARED\n";
`
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, perl, file).CombinedOutput() // a test that fails exits so
	if !strings.Contains(string(out), "COMPARED\n") {
		t.Errorf("%s(%s): compared nothing: %s", sub, args, out)
	}
	return strings.Join(regexp.MustCompile(`(?m)^WROTE .*`).FindAllString(string(out), -1), "\n")
}

// TestWrote: the comparison finds an argument that a call writes.
func TestWrote(t *testing.T) {
	perl, _, _ := strings.Cut(os.Getenv("PVM_FLOW_PERL"), ":")
	if perl == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	if out := wrote(t, perl, "Symbol", "{ sub { chomp($_[1]) } }", `1, "a\n"`); !strings.Contains(out, "WROTE 1: a") {
		t.Errorf("a chomp of the second argument is not found: %q", out)
	}
}

// eachDeclared calls do with each package of the shipped .tpm files.
func eachDeclared(t *testing.T, do func(module string, p *tpm.Package)) {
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
			do(module, p)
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
		"an import as it runs":          "use POSIX qw(isatty);\n{ package Mine; require Exporter; our @ISA = 'Exporter'; our @EXPORT_OK = 'isatty'; sub isatty { [] } }\nMine->import('isatty');\nmy $x = isatty(0);\n#: $x  Scalar",
		"an import of a module":         "use POSIX qw(isatty);\nmy $x = isatty(0);\n#: $x  Undef | True | False",
		"a test of nothing":             "use Test::More;\nmy $u;\nmy $x = is($u, 2);\n#: $x  Int | False",
		"none in a list":                "use Encode;\nmy %h = (enc => find_encoding('nope'), b => 1);\nmy $x = find_encoding('nope');\n#: $h{enc}  Undef | Str | Blessed[Ref]\n#: $x  Undef | Blessed[Ref]",
		"a glob comes back":             "use Symbol;\nmy $x = qualify(*STDOUT);\n#: $x  Str | Glob | Ref\nmy $y = qualify('x');\n#: $y  Str | Glob | Ref",
		"no value":                      "use Scalar::Util ();\nmy $r = [];\nmy @l = (Scalar::Util::unweaken($r), 2);\n#: $l[0]  Int\nmy $x = Scalar::Util::unweaken($r);\n#: $x  Undef",
		"a list of numbers":             "use POSIX ();\nmy ($x) = POSIX::strtol('a', 1);\n#: $x  Undef | Int",
		"a walk of nothing":             "use File::Find;\nmy @l = (find(sub { }), 2);\n#: $l[0]  Undef | Int | False\nmy $x = find(sub { });\n#: $x  Undef | True | False",
		"a walk":                        "use File::Find;\nmy @l = (finddepth(sub { }, '/dev/null'), [2]);\n#: $l[0]  Undef | True | False | ArrayRef",
		"what never comes back":         "use Carp;\nmy $x = shift;\ncroak 'a' unless defined $x;\n#: $x  Str\nmy $y = [];\nif (@ARGV) { $y = 1; croak 'a' }\n#: $y  ArrayRef\n$y = 5;\neval { $y = []; croak 'a' };\n#: $y  Int | ArrayRef",
		"what may be on another system": "use Fcntl ();\nmy $x = Fcntl::O_ALIAS();\n#: $x  Scalar",
		"what is given a body":          "use Carp;\nno warnings;\n*croak = sub { 5 };\nmy $x = croak('a');\n#: $x  Scalar",
		"a skip":                        "use Test::More;\nmy $y = [];\nSKIP: { $y = 1; skip 'a', 1 if @ARGV; $y = {} }\n#: $y  Int | HashRef",
		"what a test is given":          "use Test::More;\nmy ($x, $y, $z) = ('a', 1, [1]);\nis($x, 'a');\n#: $x  Str\nok($y);\n#: $y  Int\nis_deeply($z, [1]);\n#: $z  ArrayRef | Blessed[Ref[Array]]\n#: $z->[0]  Scalar\ndiag($x);\n#: $x  Scalar",
		"another sub is":                "use Test::More;\nno warnings;\nmy $x = 'a';\n*is = sub { $_[0] = [] };\nis($x, 'a');\n#: $x  Scalar",
		"a list for a test":             "use Test::More;\nmy @x = ('a', 1);\nis_deeply(@x);\n#: $x[0]  Scalar",
		"an overload in a test":         "package O { use overload '\"\"' => sub { $n = []; 'a' } }\nuse Test::More;\nour $n = 1;\nmy $x = bless [], 'O';\nis($x, 'a');\n#: $n  Scalar",
		"a word that is no one":         "use Locale::Maketext::Simple;\nmy $x = loc();\n#: $x  Undef | Str",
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
		"a lexical sub":           start + "no feature 'signatures';\nmy sub f { 1 }\n\\&f = sub { 'g' };\nmy $c = f();\n#: $c  Scalar",
		"a lexical sub in a list": start + "no feature 'signatures';\nmy sub f { 1 }\nmy $x;\n(\\$x, \\&f) = (\\2, sub { 'g' });\nmy $c = f();\n#: $c  Scalar",
		"a lexical sub in a loop": start + "no feature 'signatures';\nmy sub f { 1 }\nmy $c;\nfor \\&f (sub { 'g' }) {\n$c = f();\n#: $c  Scalar\n}",
		"a sub in a loop":         start + "sub f { 1 }\nmy $c;\nfor \\&f (sub { 'g' }) {\n$c = f();\n#: $c  Scalar\n}",
		"a sub in a lexical name": start + "use feature 'lexical_subs';\nmy sub f { 1 }\n\\&f = sub { 'g' };\nmy $c = f();\n#: $c  Scalar",
	})
}

// TestDeclaredIsMonotone: what a declared sub gives is no narrower where its argument may be more, or the order in which
// the loop learns of the argument would show.
func TestDeclaredIsMonotone(t *testing.T) {
	kinds := []Members{Undef, False, Int, Num, Str, Glob, ScalarRef, ArrayRef, CodeRef, BlessedArray, DualVar, NaN}
	eachDeclared(t, func(module string, p *tpm.Package) {
		subs := p.Signatures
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
