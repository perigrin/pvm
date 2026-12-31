// ABOUTME: Random programs against perl: each value that perl has at a probe is one that the type there allows.
// ABOUTME: It runs only where PVM_FLOW_PERL names one or more perls, with ':' between them.

package flow

import (
	"context"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// probe is a line of a program that asks for the type of an expression, and has perl say what it is.
var probe = regexp.MustCompile(`(?m)^[ \t]*#\?[ \t]+(\S.*?)[ \t]*$`)

// probes is what perl runs before the program, on its first line. Probe::p writes the type of a value, once for each
// probe and type. It has the module Unread, which the analysis finds nowhere.
const probes = `BEGIN { package Probe; use builtin (); no warnings; my %seen; my $out = \*STDERR;
if ($ENV{PROBES}) { open my $to, ">>", $ENV{PROBES} =~ m{(.+)}s or die; $out = $to } else { alarm 10 }
my %plain = qw(ARRAY ArrayRef HASH HashRef CODE CodeRef GLOB GlobRef); my %object = qw(ARRAY Array HASH Hash CODE Code GLOB Glob);
sub p { my $n = shift; local ($@, $!); my $k;
if (!defined $_[0]) { $k = 'Undef' }
elsif (builtin::is_bool($_[0])) { $k = $_[0] ? 'True' : 'False' }
elsif (ref \$_[0] eq 'GLOB') { $k = 'Glob' }
elsif (defined(my $t = builtin::reftype($_[0]))) { my $c = builtin::blessed($_[0]);
$k = !defined $c ? $plain{$t} // 'ScalarRef' : $c eq 'Regexp' && $t eq 'REGEXP' ? 'Regex' : $t eq 'OBJECT' ? 'Object' : 'Blessed[Ref[' . ($object{$t} // 'Scalar') . ']]' }
else { my $s = "$_[0]"; my $number = builtin::created_as_number($_[0]);
$k = $s =~ /\A-?Inf\z/ ? $number ? 'Inf' : 'Str' : $s eq 'NaN' ? $number ? 'NaN' : 'Str'
: !$number && ($s !~ /\A-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:e[-+][0-9]+)?\z/ || $s + 0 ne $s) ? 'Str' : $s == int $s ? 'Int' : 'Num';
if ($k eq 'Str') { $k = $s eq '' ? 'Empty' : 'Dirty'; use warnings FATAL => 'numeric'; $k = 'Numeric' if eval { my $x = "$s"; my $y = $x + 0; 1 } } }
syswrite $out, "\nPROBE $n $k\n" unless $seen{"$n $k"}++ }
package Unread; our $VERSION = 2; $INC{'Unread.pm'} = 1; my $calls = 0;
sub import { my $to = caller; shift; for my $name (map { $_ eq ':all' ? qw(time length lc) : $_ } @_) {
*{"${to}::$name"} = $name =~ /^block/ ? sub (&@) { my $code = shift; my @got = map { eval { $code->($_) } } 1, 2; $got[0] } : sub { $calls++ & 1 ? 'u' : [] } if $name =~ /^\w/ } } } `

// probesOf is the questions of the probes in src.
func probesOf(src string) (questions []Question) {
	for _, m := range probe.FindAllStringSubmatchIndex(src, -1) {
		questions = append(questions, Question{Byte: m[0], Expr: src[m[2]:m[3]]})
	}
	return questions
}

// setting is a number from the environment.
func setting(name string, otherwise int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil {
		return n
	}
	return otherwise
}

// readFrom is where the modules are that programs may load, for the analysis and in PERL5LIB for perl.
var readFrom load.INC

// against analyses src and runs it with perl, and says at which probes the type leaves out what perl had. ran is how
// many answers perl gave.
func against(t *testing.T, perl, src string, args ...string) (narrow []string, ran int) {
	t.Helper()
	questions := probesOf(src)
	a, err := Analyze("program.pl", []byte(src), cache, readFrom, questions...)
	if err != nil {
		return nil, 0 // the chart refuses some that perl takes; its own tests are about those
	}
	return leftOut(t, a, src, questions, probed(t, perl, src, questions, args...))
}

// probed is what perl prints of src with a Probe::p for each of questions.
func probed(t *testing.T, perl, src string, questions []Question, args ...string) string {
	t.Helper()
	n := -1
	instrumented := probes + probe.ReplaceAllStringFunc(src, func(s string) string {
		n++
		// not as an argument itself: a call with `$a[-2]` where that is missing makes perl drop the element before it
		return fmt.Sprintf(" Probe::p(%d, scalar(do { %s }));", n, questions[n].Expr)
	})
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(instrumented), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var out strings.Builder
	cmd := exec.CommandContext(ctx, perl, append([]string{"-Itestdata", file}, args...)...)
	cmd.Stderr = &out
	_ = cmd.Run() // a program may die: what it had until then counts
	return out.String()
}

// knownIn is how many types src asks for, and how many of them are not the widest: those that nothing tests are.
func knownIn(src string) (asked, known int) {
	questions := probesOf(src)
	a, err := Analyze("program.pl", []byte(src), cache, readFrom, questions...)
	if err != nil {
		return 0, 0
	}
	for i := range questions {
		if a.Type(i).Members != Scalar {
			known++
		}
	}
	return len(questions), known
}

// leftOut is at which questions the type leaves out what perl had, as out, which Probe::p wrote, says it. ran is how many
// answers are in it.
func leftOut(t *testing.T, a *Analysis, src string, questions []Question, out string) (narrow []string, ran int) {
	t.Helper()
	for _, m := range regexp.MustCompile(`(?m)^PROBE (\d+) (.*)$`).FindAllStringSubmatch(out, -1) {
		ran++
		i, _ := strconv.Atoi(m[1])
		had, err := parseType(m[2])
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Type(i); !within(had, got) {
			narrow = append(narrow, fmt.Sprintf("line %d: %s is %s, and perl had %s", 1+strings.Count(src[:questions[i].Byte], "\n"), questions[i].Expr, got, had))
		}
	}
	return narrow, ran
}

// TestProgramsAgainstPerl runs the programs of programs.md, on the perls that take them.
func TestProgramsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	ran := 0
	for _, p := range allPrograms(t) {
		src := typeComment.ReplaceAllStringFunc(p.src, func(s string) string {
			m := typeComment.FindStringSubmatch(s)
			if m[1] == "!" || strings.HasPrefix(m[3], "List[") {
				return ""
			}
			return "#? " + m[2]
		})
		for _, perl := range strings.Split(perls, ":") {
			for _, run := range p.runs {
				narrow, n := against(t, perl, src, strings.Fields(run)...)
				ran += n
				if len(narrow) > 0 {
					t.Errorf("%s, %s:\n%s", p.name, perl, strings.Join(narrow, "\n"))
				}
			}
		}
	}
	t.Logf("%d answers of perl", ran)
}

// TestAgainstPerl makes PVM_FLOW_PROGRAMS random programs, 200 where it is not set, from PVM_FLOW_SEED on. Each has the
// groups of parts with the text PVM_FLOW_PART in them, where that is set, and few of the others.
func TestAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	seed, runs, ran, silent := setting("PVM_FLOW_SEED", 1), 0, 0, 0
	asked, known, objects, ofObjects := 0, 0, 0, 0
	for i := range setting("PVM_FLOW_PROGRAMS", 200) {
		src := randomProgram(rand.New(rand.NewSource(seed + i)))
		n, narrow := knownIn(src)
		asked, known = asked+n, known+narrow
		if manyClasses.MatchString(src) {
			objects, ofObjects = objects+n, ofObjects+narrow
		}
		for _, perl := range strings.Split(perls, ":") {
			narrow, n := against(t, perl, src)
			ran += n
			runs++
			if n == 0 { // it died first, or it is no program for perl or for the chart
				silent++
			}
			if len(narrow) > 0 {
				t.Errorf("seed %d, %s:\n%s\n%s", seed+i, perl, strings.Join(narrow, "\n"), src)
			}
		}
	}
	t.Logf("%d answers of perl; %d runs gave none; %d of %d types are not the widest, and %d of %d where there are methods", ran, silent, known, asked, ofObjects, objects)
	if silent*6 > runs {
		t.Error("too many programs say nothing: a part of the generator may be wrong")
	}
}

// TestEachPart: perl gets to the end of each part of the random programs in one of some tries, and to each probe in it, or
// that shows nothing.
func TestEachPart(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	parts, groups := 0, slices.Clone(statements)
	for _, g := range expressions {
		var used []string
		for _, e := range g {
			used = append(used, "V = "+e+";")
		}
		groups = append(groups, used)
	}
	asks, named := regexp.MustCompile(`(?m)^\? .*$`), regexp.MustCompile(`sub \S+\(.*:\$`)
	byName, out := slices.ContainsFunc(strings.Split(perls, ":"), func(perl string) bool { return exec.Command(perl, "-e", "use v5.44").Run() == nil }), 0
	for _, g := range groups {
		for _, s := range g {
			if named.MatchString(s) && !byName { // no perl here has parameters that are given by name
				out++
				continue
			}
			parts++
			heard := "the parser refuses it"
			missing := map[string]bool{"'end'": true}
			marked := asks.ReplaceAllStringFunc(s, func(ask string) string {
				mark := fmt.Sprintf("'probe %d'", len(missing))
				missing[mark] = true
				return ask + "\n? " + mark
			}) + "\n? 'end'\n"
			try := func(seed int64) {
				m := &maker{Rand: rand.New(rand.NewSource(seed)), fresh: 3, exprs: expressions[0], stmts: statements[0]}
				src := m.program(m.fill(marked, 2))
				questions := probesOf(src)
				if _, err := Analyze("program.pl", []byte(src), cache, readFrom, questions...); err != nil {
					return
				}
				for _, perl := range strings.Split(perls, ":") { // the older one may not know it
					heard = probed(t, perl, src, questions)
					for i, q := range questions {
						if strings.Contains(heard, fmt.Sprintf("PROBE %d ", i)) {
							delete(missing, q.Expr)
						}
					}
					if len(missing) == 0 {
						return
					}
				}
			}
			seed := setting("PVM_FLOW_SEED", 1)
			for end := seed + 200; seed < end && len(missing) > 0; seed++ {
				try(seed)
			}
			if len(missing) > 0 {
				t.Errorf("no try gets to %v:\n%s\n%s", missing, s, heard)
			}
		}
	}
	t.Logf("%d parts, and %d left out that need perl 5.44", parts, out)
}

// calls is each builtin as it succeeds, as it fails, and with the rarer operands. $o is an object, %h has a key, @a two
// values, $f is a file that is open to read and $d a directory.
var calls = strings.Split(strings.TrimSpace(`
__FILE__
__LINE__
__PACKAGE__
__SUB__
sub { __SUB__ }->()
abs(-1); abs(-1.5); abs('x'); abs('-inf'); abs(undef); abs('nan')
alarm(0)
atan2(1, 2); atan2(9**9**9, 1); atan2('nan', 1); atan2(0, 1)
bind($f, 'x')
binmode($f); binmode(my $n, ':raw')
bless([]); bless({}, 'X'); bless(\my $n, 'X'); bless(sub { 1 }, 'X'); bless(qr/a/, 'X'); bless(\*STDOUT, 'X'); bless(\\1, 'X')
caller(); caller(0); sub { caller }->(); sub { caller(0) }->(); sub { (caller(0))[5] }->(); (sub { caller(0) }->())[4]
chdir('.'); chdir('/nonexistent')
chmod(0644, '/nonexistent'); chown(0, 0, '/nonexistent')
chomp(my $n = "a\n"); chomp(my @l = ("a\n", 'b')); chop(my $n = 'ab'); chop(my $n = ''); chop(my @l = ('a', 'b')); chop(my @l = ()); chop(my $n = undef)
chr(65); chr(-1)
chroot('/nonexistent')
close($f); close(my $n); close(STDIN)
closedir($d); closedir(my $n)
connect($f, 'x')
cos(1); cos(0)
crypt('a', 'bc'); crypt('a', '')
defined($o); defined($n::x)
delete($h{k}); delete($h{no}); delete(@h{'k', 'no'}); delete(local $h{k}); delete($a[0]); delete(%h{'k', 'no'})
do('/nonexistent')
each(%h); each(@a); each(%n::h)
endgrent(); endhostent(); endnetent(); endprotoent(); endpwent(); endservent()
eof($f); eof(); eof(my $n)
exists($h{k}); exists($h{no}); exists(&f)
exp(1); exp(1000); exp('nan'); exp(0)
fc('A')
fcntl($f, 1, 0); fcntl($f, 3, 0); fcntl(my $n, 1, 0)
fileno($f); fileno(my $n); fileno(STDIN); fileno($d)
flock($f, 8); flock(my $n, 8)
formline('@<<', 'a')
getc($f); getc(my $n)
getgrent(); getgrgid(0); getgrgid(99999); getgrnam('root'); getgrnam('nope')
gethostbyaddr("\x7f\0\0\1", 2); gethostbyname('localhost'); gethostbyname('no.invalid')
getlogin()
getnetbyname('loopback'); getnetent()
getpeername($f); getsockname($f); getsockopt($f, 1, 1); setsockopt($f, 1, 1, 1); listen($f, 1); shutdown($f, 1); send($f, 'a', 0)
getpgrp(0); getpgrp(99999999); getppid(); getpriority(0, 0); getpriority(0, 99999999)
getprotobyname('tcp'); getprotobyname('nope'); getprotobynumber(6); getprotobynumber(999); getprotoent()
getpwent(); getpwnam('root'); getpwnam('nope'); getpwuid(0); getpwuid(99999)
getservbyname('ssh', 'tcp'); getservbyname('nope', 'tcp'); getservbyport(22, 'tcp'); getservent()
glob('/et[c]'); glob('/nonexist*'); glob('{1,2}'); glob('')
gmtime(0); gmtime(9e99); gmtime('nan'); localtime(0); localtime(9e99)
hex('ff'); hex('zz'); hex('f' x 20); hex('f' x 400); hex(''); oct('17'); oct('0x1f'); oct('7' x 30); oct('7' x 400); oct('9')
index('abc', 'c'); index('abc', 'd'); rindex('abc', 'c')
int(1.5); int('inf'); int('nan'); int(-0.5); int(1e300); int('x'); int(undef)
ioctl($f, 1, 0)
join(',', 1, 2); join('', 1)
keys(%h); keys(@a); values(%h); values(@a); keys(%n::h)
kill(0, $$); kill(0, 99999999)
lc('A'); lcfirst('AB'); uc('a'); ucfirst('ab'); quotemeta('a-b')
length('ab'); length(undef); length($o)
link('/nonexistent', '/nonexistent2'); symlink('/a', '/nonexistent/x'); rename('/nonexistent', '/nonexistent2'); unlink('/nonexistent'); mkdir('/etc'); rmdir('/nonexistent'); utime(1, 1, '/nonexistent')
log(2); log(1); log('inf'); log('nan'); sqrt(4); sqrt(2); sqrt('inf'); sqrt('nan'); sin(1); sin(0); sin('nan')
lstat('/etc'); lstat('/nonexistent'); stat('/etc'); stat('/nonexistent'); stat($f)
map { $_ } 1, 2; map { undef } 1; map { () } 1; grep { $_ } 0, 1; grep { 0 } 1
msgget(0, 0); msgget(1234567, 0); msgctl(-1, 0, 0); msgrcv(-1, my $n, 1, 0, 0); msgsnd(-1, 'x', 0); semget(1234567, 1, 0); semctl(-1, 0, 0, 0); semop(-1, ''); shmget(1234567, 1, 0); shmctl(-1, 0, 0); shmread(-1, my $n, 0, 1); shmwrite(-1, 'x', 0, 1)
open(my $n, '<', '/etc/passwd'); open(my $n, '<', '/nonexistent'); open(my $n, '-|', 'true'); opendir(my $n, '/etc'); opendir(my $n, '/nonexistent')
ord('a'); ord('')
pack('n', 1); pack('')
pipe(my $m, my $n); socket(my $n, 1, 1, 0); socket(my $n, 99, 99, 99); socketpair(my $m, my $n, 1, 1, 0); accept(my $n, $f)
pop(@a); shift(@a); pop(@n::a); shift(@n::a)
pos($h{k}); pos(my $n)
prototype('CORE::abs'); prototype('CORE::print'); prototype(sub { 1 })
push(@a, 1); unshift(@a, 1); splice(@a, 0, 1); splice(@a, 0, 0); splice(@n::a, 0); splice(@a, 0, 2, 5)
rand(); rand(5); srand(); srand(5); srand(0); srand(5.5)
read($f, my $n, 1); read(my $m, my $n, 1); sysread($f, my $n, 1); sysread(my $m, my $n, 1); recv($f, my $n, 1, 0)
readdir($d); readdir(my $n); rewinddir($d); rewinddir(my $n); seekdir($d, 0); seekdir(my $n, 0); telldir($d); telldir(my $n)
readline($f); readline(my $n); <$f>; <STDIN>
readlink('/proc/self'); readlink('/nonexistent')
readpipe('echo a'); readpipe('true'); readpipe('/nonexistent'); qx(echo a); qx(false)
ref($o); ref([]); ref(1); ref(undef); ref(\1); ref(bless [], '0')
reset('X'); reset()
reverse('ab', 'c'); reverse(); reverse(undef, 1); sort(2, 1); sort(@n::a); sort { $a <=> $b } 2, 1
scalar(@a); scalar(%h); scalar(1, 2)
seek($f, 0, 0); seek(my $n, 0, 0); tell($f); tell(my $n); tell(); sysseek($f, 0, 0); sysseek($f, 1, 0); sysseek(my $n, 0, 0); truncate($f, 0); truncate('/nonexistent', 0); syswrite($f, 'a'); syswrite(STDOUT, ''); syswrite(STDOUT, 'a')
select(); select(STDOUT); select($f); select((select($f))[0]); select(undef, undef, undef, 0); (select($f), select())[1]; (select(STDERR), select())[1]; (select($n::x), select())[1]
setpgrp(0, 0); setpriority(0, 0, 0); setpriority(0, 99999999, 0); setpwent(); setgrent()
sleep(0)
split(/,/, 'a,b'); split(/(x)|,/, 'a,b'); split(/,/, ''); split(//, 'ab'); split(' ', ' a b')
sprintf('%d', 1); sprintf('%s', 'a'); sprintf('')
study('a'); study(undef)
substr('abc', 1); substr('abc', 5); substr('abc', 5, 1); substr('abc', 3); substr(my $n = 'abc', 0, 1, 'x'); substr(undef, 0)
syscall(39); syscall(3, 999)
sysopen(my $n, '/etc/passwd', 0); sysopen(my $n, '/nonexistent', 0)
system('true'); system('false'); system({ '/nonexistent' } 'x'); exec({ '/nonexistent' } 'x')
tied($o); tied(@a); untie(my $n)
time(); times()
umask(); umask(022)
undef(my $n); undef(@a); undef
unpack('A n', 'ab '); unpack('n', ''); unpack('A', ''); unpack('d', pack('d', 1.5)); unpack('%32C*', 'abc'); unpack('p', pack('p', undef))
vec('abc', 0, 8); vec('abc', 9, 8); vec("\xff" x 8, 0, 64)
wait(); waitpid(-1, 1); waitpid(99999999, 0)
wantarray(); sub { wantarray }->(); scalar(sub { wantarray }->())
warn('x'); warn()
write(STDOUT)
print(''); printf(''); say(''); print {$f} 'x'
lock($o); lock($n::x)
-e '/etc'; -e '/nonexistent'; -s '/etc/passwd'; -s '/dev/null'; -s '/nonexistent'; -M '/etc'; -d '/etc'; -d '/etc/passwd'; -t STDIN; -e $f; -l '/nonexistent'
1 <=> 2; 1 <=> 'nan'; 'a' cmp 'b'; 1 == 2; 'a' eq 'a'; !1; !0; not 1; 1 xor 1; $o isa X; [] isa X
7 % 3; -7 % 3; 7.5 % 2; 1e300 % 7; 7 % 1e300; 2 ** 3; 2 ** 0.5; 2 ** -1; 9 ** 9 ** 9; (-1) ** 0.5; 1 / 3; 6 / 3; 1e300 * 1e300; 9**9**9 - 9**9**9; 0 * 9**9**9; 1e308 + 1e308; 1.5 + 1.5; 1 - 1.5; 2 * 1.5; 1.5 - 0.5
-'abc'; -'-abc'; -5; -1.5; -'5'; -undef; -''; -'inf'; -[]; +'a'; -'+x'; -'10x'
~5; ~'ab'; ~1.5; ~-1; 5 & 3; '12' & '3'; 5 | '3'; 5 ^ 3; 'a' ^ 'b'; 1 << 3; 1 << -1; 8 >> 1; 1 << 70; 1.7 | 0; 'inf' + 0 & 1
'a' . 1; 'a' x 3; 'a' x -1; (1, 2) x 2; 'a' x 'inf'
1 .. 3; 'a' .. 'c'; '1' .. '3'; 'x' .. 'ab'; 3 .. 1; 1.5 .. 3.5; undef .. 2; '01' .. '03'; '-2' .. 1; '' .. ''
\$o; \@a; \%h; \&f; \*STDOUT; \'a'; \qr/a/; qr/a/; *STDOUT; *STDOUT{IO}; *STDOUT{CODE}; *f{CODE}; *a{ARRAY}; *STDOUT{NAME}; *STDOUT{PACKAGE}; *STDOUT{SCALAR}; \substr('ab', 1); \pos; \vec('a', 0, 1); \v1.2
'ab' =~ /b/; 'ab' =~ /c/; 'ab' =~ /(b)|(c)/; 'ab' =~ /b/g; 'ab' !~ /b/; 'ab' =~ tr/a//; ($h{k} =~ tr/a-z//cdr); ($h{k} =~ s/v/w/); ($h{k} =~ s/v/w/r); ($h{k} =~ s/x/w/); ($h{k} =~ tr/v/w/)
1_000; 0x1f; 0b11; 0o17; 1e3; 1.0; .5; 1e999; 0xFFFFFFFFFFFFFFFF; 18446744073709551616; v1.2; 1.2.3; 'a'; "a$h{k}"; qw(a b)
@a; %h; $#a; $#{[]}; @a[0, 5]; @h{'k', 'no'}; %a[0, 5]; %h{'k', 'no'}; (1, undef)[1]; (1, 2)[5]; (4, 5)[0, 1]
${^GLOBAL_PHASE}; $0; $$; $@; $!; $,; $/; $;; $^W; $^T; $^X; $]; $^V; $&; $1; $^O; @ARGV; %ENV; @INC; $0 + 1; $< ; $(; $|; $%; $=; $-; $~; $^; $:; $^A; $^L; $^H; $^S; $^R; $+; $^N; $"; $.
`), "\n")

// TestCallsAgainstPerl holds each of calls to what perls give of it alone, first in a list, and last.
func TestCallsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	start := "use v5.40; no strict; no warnings; use feature qw(class); use utf8;\nopen(my $f, '<', '/etc/passwd'); opendir(my $d, '/etc'); my %h = (k => 'v'); my @a = (3, []); my $o = bless [], 'X'; sub f { 1 }\n"
	for _, line := range calls {
		for _, call := range strings.Split(line, "; ") {
			for _, perl := range strings.Split(perls, ":") {
				for _, rest := range []string{"my $x = %s;\n#? $x\n", "my ($x, $y, $z) = %s;\n#? $x\n#? $y\n#? $z\n", "$_ = 'topic';\nfor my $x (%s) {\n#? $x\n}\n", "if (%s) { $_ = 1 } else { $_ = [] }\n#? $_\n"} {
					narrow, ran := against(t, perl, start+fmt.Sprintf(rest, call))
					if len(narrow) > 0 {
						t.Errorf("%s: %s", call, strings.Join(narrow, "\n"))
					} else if ran == 0 {
						t.Logf("%s gives nothing", call)
					}
				}
			}
		}
	}
}

// TestOperatorsAgainstPerl holds each operator to what perls give for each two of literals, in variables and as constants.
func TestOperatorsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	start := "use v5.40; no warnings; no strict; my ($x, $y, $z);\n"
	for _, how := range []string{"", "use integer;\n", "use v5.26;\n"} {
		for _, name := range strings.Fields("+ - * ** / % <=> cmp == != < > <= >= eq ne lt gt le ge . & | ^ << >> xor isa ! - ~ abs ++ --") {
			unary := slices.Contains([]string{"!", "~", "abs", "++", "--"}, name)
			src := start + how
			for _, a := range literals {
				for _, b := range literals {
					asked := fmt.Sprintf("($x, $y) = (%s, %s);\n$z = $x %s $y;\n#? $z\n$z = (%[1]s) %[3]s (%[2]s);\n#? $z\n$x %[3]s= $y;\n#? $x\n", a, b, name)
					switch {
					case unary && b != literals[0], name == "isa" && b != "'abc'":
						continue
					case unary:
						asked = fmt.Sprintf("$x = %s;\n$z = %s $x;\n#? $z\n#? $x\n$x = %[1]s;\n$z = -$x;\n#? $z\n", a, name)
						if name == "++" || name == "--" {
							asked += fmt.Sprintf("$z = $x%s;\n#? $z\n", name)
						}
					case name == "isa":
						asked = fmt.Sprintf("$x = %s;\n$z = $x isa C;\n#? $z\n", a)
					case !slices.Contains([]string{"+", "-", "*", "**", "/", "%", ".", "&", "|", "^", "<<", ">>"}, name):
						asked = asked[:strings.LastIndex(asked, "$x ")]
					case name == "/" || name == "%": // either may die
						for _, one := range strings.SplitAfter(asked, "#? $z\n") {
							held(t, perls, start+how+fmt.Sprintf("($x, $y) = (%s, %s);\n", a, b)+one)
						}
						continue
					}
					src += asked
				}
			}
			held(t, perls, src)
		}
	}
}

func held(t *testing.T, perls, src string) {
	for _, perl := range strings.Split(perls, ":") {
		if narrow, _ := against(t, perl, src); len(narrow) > 0 {
			t.Errorf("%s: %s", perl, strings.Join(narrow, "\n"))
		}
	}
}

// The parts of a random program. In each, V stands for a variable, W for the one last put for a V, P for an element, A for an array, E for an
// expression, C for a test, J for a jump out of a loop around it, B for statements, # for a number of its own, and a ? that starts a line for a probe.
var (
	literals = strings.Split("1|'abc'|[]|{}|undef|sub { 1 }|1.5|!!0|!!1|''|0|\\1|'10'|*STDOUT|1e20|qr/a/|'a9'|'3abc'|'007'|9**9**9|-sin(9**9**9)", "|")
	// expressions and statements are in groups, of which a program uses some.
	expressions = [][]string{
		{"V", "V", "(E || E)", "(E // E)", "(E && E)", "(C ? E : E)", "(V = E)", "(V ||= E)", "(V //= E)", "(V &&= E)"},
		{"do { V = E; E }", "do { if (C) { E } else { E } }", "do { E if C }", "do { E unless C }", "do { if (C) { E } elsif (C) { E } }", "do { B; E }", "(E, E)[0]", "(E, E)[1]", "do { 1; { E } }"},
		{"V++", "V--", "++V", "--V", "(V++ + (V = 2))", "-V", "(V x 2)", "(V . 'x')", "!V", "ref(E)", "(V += 1)", "length(V)", "(V == V)", "(1.5 % 2)"},
		{"(grep { C } V, V)[0]", "(map { E } 1, 2)[1]", "scalar(map { $_ = E } V, V)", "(sort { V = E; 0 } 1, 2)[0]", "(reverse V, V)[0]", "(map { C && J; E } V)[0]"},
		{"\"a@{[ V = E ]}\"", "\"V\"", "('aab' =~ s/a/V = E; 'z'/er)", "('ab' =~ /a(?{ V = [] })b/)", "('ab' =~ $re)", "(V =~ s/a/b/)", "chop(V)", "('ab' =~ /a(*{ V = [] })b/)", "('ab' =~ m'a(?{ V = [] })b')"},
		{"(C && V)", "(C || V)", "(C && C && V)", "(C || C || V)", "((C || C) && V)", "(!(C && C) || V)", "(C && (V = E) && V)", "(C && ref V)", "(C ? C && V : V)"},
		{"$fn->(V)", "id(E)", "sub { E }->()", "sub { $_[0] = E; 1 }->(V)", "\\V", "${\\V}", "(C && J)"},
		{"\\(id(E))", "\\id(E)", "(\\(E, id(E)))[1]", "(\\(id(E), V))[1]", "\\(C ? @main::a : E)", "\\(C ? V : V)", "(\\((E, E) x 2))[1]", "(\\(sort V, V))[0]", "${\\(V)}"},
		{"(keys(%main::h))[0]", "(keys(@main::a))[0]", "scalar(keys(@main::a))", "scalar(keys(%main::h))", "(each(%main::h))[0]", "scalar(each(@main::a))", "(split(/(x)|b/, 'abaxb'))[1]", "scalar(split(/,/, 'a,b'))",
			"substr(V, 1, 1)", "substr('ab', 5)", "scalar(readline(STDIN))", "(readline(STDIN))[0]", "exec({'/nonexistent'} 'x')", "vec('abcdefgh', 0, 64)", "hex('f' x 20)"},
		{"(V + E)", "(V - E)", "(V * E)", "(V / (V || 1))", "(V % (V || 1))", "(V ** V)", "(V <=> E)", "(V cmp E)", "(V & E)", "(V | E)", "(V ^ E)", "~V", "(V << 2)", "(V >> 1)", "(V & 10)", "(3 | E)", "(V ^ 1)", "(split /b/, V)[1]", "(V lt E)", "(V &&= 3)", "+V", "-E", "abs(V)", "int(E)",
			"(V xor E)", "(V == E)", "(1 < V < 3)", "(V *= 2)", "(V -= V)", "(V /= 2)", "(V %= 3)", "(V **= 2)", "(V |= 1)", "(V .= E)", "(V x= 2)", "(V <<= 1)", "(V ^= V)", "do { no feature 'bitwise'; V | V }", "do { no feature 'bitwise'; ~V }"},
		{"time()", "length(V)", "lc(V)", "lc(E)", "CORE::time()"},
		{"bless([], 'O')", "bless([], 'O')", "sqrt(V)", "sin(V)", "cos(E)", "exp(V)", "log(V || 2)", "atan2(V, E)", "atan2(E, V)", "(-e V)", "(-s V)", "int(V)", "(V . E)", "(V % 1e20)"},
		{"eval { V = E; E }", "eval { die if C; V = E }", "eval q{V = E}", "(eval { E } // E)", "eval { C && J; E }"},
		{"$main::g", "($main::g = E)", "$main::a[0]", "($main::h{k} = E)", "$main::h{k}", "shift(@main::a)", "(push @main::a, E)"},
		{"K->new(E)", "K->new(V)->get", "K->new->set(V)", "bless([E], 'K')", "(ref V && builtin::blessed(V) && V->isa('K') ? V->get : E)",
			"(ref V && bless(V, 'K'))"},
		{"P", "P", "P", "(P = E)", "(P ||= E)", "(P //= E)", "exists P", "P++", "ref(P)", "\\P", "scalar(P)"},
		{"shift(A)", "pop(A)", "scalar(A)", "(A)[0]", "(A)[1]", "(A)[-1]", "(splice A, 0, 1)[0]", "(splice A, 1)[0]", "(push A, E, E)", "(unshift A, V)", "(reverse A)[0]",
			"(sort { 0 } A)[0]", "(grep { C } A)[0]", "(map { $_ } A)[1]", "(map { ($_, E) } A)[1]", "(E, A)[1]", "(A, E)[0]", "(A = (E, V))", "(my @t# = (E, A))[1]"},
		{"delete $h{k}", "delete $h{l}", "delete $a[0]", "delete $a[-1]", "(%h)[1]", "(values %h)[0]", "(each %h)[1]", "(keys %h)[0]", "(@h{'k', 'l'})[1]", "(@a[1, 0])[0]",
			"(delete @h{'k', 'l'})[1]", "(%a[0, 1])[1]", "(%h{'l'})[1]"},
		{"(grep { $_ = E; 1 } split /,/, 'a,b')[0]", "(sort { $a = E; 0 } split /,/, 'a,b')[0]", "K->$sub(E)", "K->${\\sub { V = $_[1]; E }}(E)", "KK->(E)", "KK->(V)",
			"(qw(a b) x 2)[3]", "('a_b' =~ s\\_\\-\\r)", "(%h{ E })[0]", "scalar(keys %{ (V = undef) || {} })", "push(@{ V || [] }, 1)", "${ qr/a/ }"},
		{"(ref V && bless(V, 'K'))", "(undef V)", "\\(undef $h{k})", "(sort { V = (sort { $a = E; 0 } split /,/, 'a,b')[0]; 0 } 1, 2)[0]", "(delete local $h{k})", "sub { $_[0] = E }->(undef V)"},
		{"\\A", "[E, E]", "[A]", "[A, E]->[0]", "[E, E]->[1]", "[E]->[-1]", "{ k => E, l => V }->{k}", "{ %h }", "{ %h, k => E }->{l}", "\\%h", "$d", "$$ref", "$ref->$*", "(\\(A))[0]", "(\\(V, A))[1]"},
		{"$d->[0][0]", "$d->[1]{k}", "$$d[0]", "$d->[-1]", "$d->@*", "${$d}[1]", "($d->[1]{l} = E)", "($d->[2][1] = E)", "(map { ref $_ eq 'ARRAY' ? @$_ : $_ } @$d)[1]"},
		{"$sub->(E, V)", "$sub->(P, A)", "($sub->(V, P))[1]", "(id(E, E))[0]", "two(E, V)", "(two(E, V))[0]", "(two(V, P))[1]", "(two(A))[1]", "swap(P, V)", "rec(E, 2)", "sub { shift }->(E, V)",
			"sub { $_[1] }->(A)", "sub { my ($x, @y) = @_; $y[0] }->(E, A)", "sub { @_ = (E); $_[0] }->(V)", "sub { return E if C; V = E; return }->()", "sub ($x, $y = E) { $y }->(V)"},
		{"(sort V, E)[0]", "(sort(V, E))[0]", "(sort { $a cmp $b } V, E)[0]", "(sort by V, E)[0]", "(sort { $a .= 'x'; 0 } map { $_ } V, E)[0]", "(sort { $b <=> $a } (E, V))[-1]", "(sort(lst(E)))[0]", "(sort(lst(E), V))[0]", "(sort +lst(E))[0]", "(sort lst E)[0]",
			"(sort keys %main::h)[0]", "(reverse sort @main::a)[0]", "(sort map { E } 1, 2)[0]", "(sort grep { C } V, E)[0]", "(sort split /a/, V)[0]", "scalar(reverse sort V, E)", "do { my ($t) = sort(V, E); $t }"},
		{"(V =~ s/a/b/r)", "(E =~ s/^/b/r)", "(V =~ tr/a/b/r)", "((V =~ s/a/E/er) // E)", "9007199254740993", "(E == 9007199254740992)", "1000000000000000", "(1e15 . '')", "(V + 9007199254740993)"},
		{"(grep { E } none())[0]", "(grep { C } split /,/, '')[0]", "(sort { $a cmp $b } none())[0]", "(sort by none())[0]", "scalar(grep { E } none())", "(grep { C } map { V } none())[0]", "(map { E } none())[0]", "(P =~ s/zz//)", "chomp(P)"},
		{"scalar(localtime 0)", "(localtime 0)[5]", "scalar(split /a/, V)", "(split /a/, V)[0]", "scalar(stat '/')", "(stat '/')[2]", "scalar(reverse V, E)", "(reverse V, E)[0]", "scalar(keys %main::h)", "(keys @main::a)[0]",
			"(values %main::h)[0]", "(each %main::h)[1]", "scalar(each @main::a)", "scalar(%main::h)", "delete($main::h{k})", "(delete @main::h{'k', 'l'})[0]", "scalar(splice @main::a, 0, 1)", "select()", "readline(DATA)"},
		// what a match leaves
		{"$1", "$2", "$1", "$2", "(V =~ /(a)|(.)/ ? $1 : $2)", "do { V =~ /(a)?(.)/; $1 }", "(V =~ /(.)(b)?/)[1]", "(V =~ /(.)/g)[0]", "(map { /(a)|(.)/; $1 } V, V)[1]", "(grep { /(a)|(.)/ && C } V, V)[0]", "id($1)", "sub { V =~ /(a)|(.)/; $2 }->()",
			"(V =~ s{(a)|(.)}{$1 // 'q'}er)", "(V =~ /(.)/ && $1)", "(V !~ /(a)|b/ || $1)", "scalar(my ($x, $y) = V =~ /(.)(b)?/)", "eval { V =~ /(a)|(.)/; die if C; $2 }", "\"$1\"", "(V =~ /a/)[0]", "${\\$1}", "('ab' =~ //)", "rem(V)"},
		// methods of classes with others over them
		{"M1->new(E)", "M3->new(V)", "M1->new(E)->m", "M3->new(V)->m(E)", "eval { V->m }", "eval { V->n(E) }", "eval { V->get }", "eval { V->new(E) }", "eval { V->$mm(V) }", "(M1->both(V))[0]", "scalar(M2->both(V))", "(C ? 'M1' : 'M2')->new(E)", "M2->KR", "scalar(M1->KL)", "(M1->KL)[1]",
			"M1->can('n')", "eval { V->can('m') }", "eval { V->isa('M0') }", "(M1->can('m') || E)", "eval { V->SUPER::new }", "eval { V->M0::m }", "eval { (map { $_->m } V, V)[1] }", "eval { M3->nope(E) }", "(V isa M1 ? V : E)", "M1->$sub(E)"},
		// objects of the keyword `class`
		{"F0->new(v => E)", "F0->new(v => E, u => V)", "F1->new(v => E, v1 => E)", "F1->new(C ? (v => E) : (v1 => V))", "eval { F0->new(E) }", "eval { F2->new }", "F2->new(z => E)", "F1->new->m", "F1->new(v => E)->m(V)", "(F0->new->l)[0]",
			"scalar(F0->new->l)", "(F0->new->g)[1]", "F0->new(v => E)->set(V)", "F0->make(E)", "eval { V->m }", "eval { V->set(E) }", "eval { V->w }", "eval { V->set_x(E) }", "eval { V->get }", "(V isa F0 ? V->w : E)", "F1->new(v1 => E)->me",
			"(F0->new->sig(E))[0]", "F0->new(v => 1, v => E)->m", "eval { F0::m(V) }", "eval { F1::m(F0->new) }", "eval { bless V, 'F0' }", "F0->can('new')->(V, v => E)", "${ F0->new(v => E)->at }", "eval { V->new(v => E) }", "F1->new(v => E)->inner"},
		// operators on objects
		{"Q1->new(E)", "Q2->new(E)", "Q3->new(E)", "Q4->new(E)", "Q5->new(E)", "Q6->new(E)", "(Q1->new(E) + V)", "(V + Q1->new(E))", "(Q4->new(E) - V)", "eval { V + E }", "eval { V - V }", "eval { E * V }", "eval { \"V\" }", "eval { \"aV\" }", "eval { \"VV\" }", "eval { V . V }", "eval { E . V }", "eval { V x 2 }", "eval { V == E }", "eval { V < V }", "eval { V <=> E }", "eval { V lt V }", "eval { V eq E }", "eval { V cmp E }", "eval { !V }", "eval { -V }", "eval { abs(V) }", "eval { int(V) }", "eval { sqrt(V) }", "eval { atan2(V, E) }", "eval { atan2(1, V) }", "(eval { -e V })", "eval { V->[0] }", "eval { V->{v} }", "eval { (@{V})[1] }", "eval { V->(E) }", "eval { ${V} }", "eval { (%{V})[1] }", "eval { $h{V} }", "eval { $a[V] }", "eval { join(V, V, V) }", "eval { V ? E : E }", "eval { V && E }", "eval { V || E }", "eval { (map { \"$_\" } V, V)[0] }", "eval { (sort { $a <=> $b } V, V)[0] }", "eval { (sort V, V)[0] }", "eval { 'ab' =~ V }", "eval { +{ V => E }->{E} }", "eval { V | V }", "eval { ~V }", "eval { V & E }", "eval { sprintf('%s', V) }", "eval { lc(V) }", "eval { length(V) }", "eval { V += E }", "eval { V -= V }", "eval { V++ }", "eval { ++V }", "eval { V-- }", "eval { V .= V }", "eval { V x= 2 }", "eval { P += E }", "eval { P . V }", "eval { ++P }", "eval { my $i = V; <$i> }", "eval { my $i = V; (<$i>)[0] }", "Q1->can('(+')", "eval { Q3->can('(\"\"')->(V) }", "overload::StrVal(V)", "eval { overload::Method(V, '+')->(V, E) }", "$main::ov", "(V isa Q1 ? V + 1 : E)", "eval { V->plain }"},
	}
	statements = [][]string{
		{"V = E;", "V = E;", "V = E if C;", "V = E unless C;", "(V, V) = (E, E);", "(C ? V : V) = E;", "(V ||= V) = E;", "E;", "my V = E;",
			"if (C) {\nB}", "if (C) {\nB} else {\nB}", "if (C) {\nB} elsif (C) {\nB} else {\nB}", "my (V, V) = (V, E);", "J if C;"},
		{"L#: while (C) {\nB}", "L#: until (C) {\nB} continue {\nB}", "L#: {\nB}", "L#: for (my $i = 0; $i < 3; $i++) {\nB}", "L#: while (1) {\nB}",
			"do {\nB} while c();", "V = E while c();", "J if C;", "J if C;"},
		{"L#: for (V, E) {\nB}", "L#: foreach my V (V, V) {\nB}", "$_ = E for V, V;", "$_ = E for reverse V, V;", "$_ = E for (V, V) x 2;",
			"$_ = E for grep { C } V, V;", "$_ = E for sort { 0 } V, V;", "L#: for my (V, V) (V, E, V) {\nB}", "$_ = E for map { $_ } V;", "J if C;"},
		{"my $f# = sub {\nB};\n$f#->();", "$fn = sub { V = E } if C;", "$fn->();", "poke(V);", "f#(V);\nsub f# {\nB}", "sub f# {\nB}\nf#();", "$ref = \\V;\n$$ref = E;", "$ref->$* = E if ref $ref;"},
		{"push A => E;", "A = (V => E);", "bless V => 'K' if ref V;", "{\nmy $t# = V;\nif (!defined builtin::blessed($t#)) {\nmy @t# = ($t#);\nbless V => 'K' if ref V;\n? $t#\n? $t#[0]\n}\n}", "pipe(my ($p#, $q#));\nV = $q#;", "pipe(V, V);", "pipe((V, P));", "my %b#;\nBEGIN { $b#{k} = E }\nV = $b#{k};", "BEGIN { V = E }",
			"V = b#();\nmy (@b#, $b#);\nsub b# { $b#[0] = E; $b# = E }\nV = $b#[0];\nV = $b#;", "for my $o# (pos(V), V) { $o# = E; V = $o# }"},
		{"G#:\nmy $g#;\nmy @g#;\nV = $g#;\nV = $g#[0];\n$g# = E;\n$g#[0] = E;\ngoto G# if C && $main::n++ < 60;", "G#:\nmy V;\nB goto G# if C && $main::n++ < 60;"},
		{"V = block_it { V = E; return E if C; E } V;", "block_it { V = E; die if C; V = E } 1;", "my @l# = block_it { V = $_[0]; E } V, E;\nV = $l#[1];"},
		{"$_ = E for bless(V, 'K');", "$_ = E for undef V;", "$_ = E for delete local $h{k};", "use feature 'refaliasing';\n(\\my $n#) = \\V;\n$n# = E;"},
		{"tie my %t#, 'S';\n$t#{k} = \\V;\nV = $t#{k};\nV = (keys %t#)[0];", "tie my $t#, 'S';\n$t# = \\V;\n($t#, V) = (\\V, E);\nV = $t#;"},
		{"V .= 'x';", "chop V;", "V++;", "V--;", "V = V++;", "V =~ tr/a/b/;", "vec(V, 0, 8) = 65;", "substr(V, 0, 0) = 'a' if defined V;", "$re = qr/a(?{ V = E })/;", "$re = qr/a(*{ V = E })/;", "'ab' =~ $re;"},
		{"$_ = E for substr(V, 0, 1);", "$_ = E for vec(V, 0, 8), V;", "L#: for (substr(V, 0, 1), V) {\nB}", "for my $e# (reverse substr(V, 0, 1)) { $e# = E; V = $e# if C; }",
			"(C ? substr(V, 0, 1) : V) = E;"},
		{"L#: for my V (@main::a, V) {\nB}", "L#: for my V ($main::a[0], $main::g) {\nB}", "$main::a[0] = E;", "$main::a[0] = E;", "$main::g = E;", "$_ = E for reverse @main::a;", "(C ? $main::a[0] : V) = E;"},
		{"my $h# = <<H#;\na @{[ V = E ]} V\nH#", "my $h# = <<'H#' . <<~\"I#\";\n@{[ V = [] ]}\nH#\n  @{[ V = {} ]}\n  I#", "eval {\nV = <<H# . 'a';\n@{[ V = [] ]}\nH#\n};",
			"eval { my $t# = \"a@{[ <<H# ]}\"; 1 };\n@{[ V = E ]}\nH#", "my $t# = \"a@{[ <<H# ]}\";\n@{[ V = E ]}\nH#"},
		{"format F# =\n@<< @<<\nV = E, V\n.\n$~ = 'F#';\nwrite;", "format G# =\n@*\nV\n.\n$~ = 'G#';\nwrite;"},
		{"package X#;", "package X# {\nB}", "our V = E;", "{\nour V;\nB}", "{\nlocal our V = E;\nB}", "$main::g = E;", "local $main::g = E;", "push @main::a, V;", "{\nlocal $_ = E;\nB}"},
		{"my $o# = K->new(V);\n$o#->set(E);\nV = $o#->get;", "$ref = K->new(\\V);", "${ $ref->get } = E if ref $ref eq 'K' && ref $ref->get eq 'SCALAR';", "V = bless {}, 'K';", "V = V;\nbless V, 'K' if ref V;", "V = V;\nbless V, 'K' if ref V;"},
		{"eval {\nB 1 };", "eval q{V = E};", "try {\nB} catch ($e) {\nB}", "{\ndefer {\nV = E;\n}\nB}", "eval q{J} if C;",
			"try {\nB} catch ($e) {\nB} finally {\nV = V;\nV = E;\n}", "L#: while (C) {\ndefer {\nV = V;\nP = E;\n}\nB}", "eval {\ndefer {\nV = V;\nV = E;\n}\nB 1 };", "V = do {\ndefer {\nV = E;\n}\nV };"},
		{"P = E;", "P = E;", "P = E if C;", "V = P;", "V = P;", "(P, V) = (V, P);", "(P, P) = (E, V);", "P ||= E;", "P .= 'x';", "P++;", "(C ? P : V) = E;", "undef P;"},
		{"A = (E, E);", "A = (V, E, P);", "A = ();", "A = (A, E);", "A = (E) x 3;", "A = A;", "(V, A) = (E, V, E);", "(A, V) = (E, E);", "push A, E;", "push A, E, V if C;", "unshift A, E;", "V = shift A;", "V = pop A;",
			"splice A, 1, 1, E, V;", "V = splice A, 0, 1;", "(C ? V : V) = A;", "((C ? V : P), V) = A;", "(V ||= V) = A;", "(P //= E) = A;", "(C ? @a : @b) = (E, V);", "@a[0, 1] = (E, E);", "@a[1, 0] = @a[0, 1];", "(@a[0, 1], V, A) = (E, V, E, E);", "((V, A), V) = (E, V, E, E);", "(V, (V), (V, P)) = (E, V, E, E);", "(my ($x#, @y#), V) = (E, V, E);\nV = $x#;\nV = $y#[1];", "$#a = 0;", "$#a = 3 if C;", "undef A;", "V = A;", "V = (A)[0];", "V = any { $_ = E; C } V, A;", "V = given { V = E; $_[0] = E if C; return V if C; V } V, A;", "V = List::Util::first { V = $_; $_ = E; C } V, A;", "V = all { V = $_; C } V, V;", "my @t# = A;\n$t#[0] = E;\nV = $t#[1];"},
		{"%h = (k => E, l => V);", "%h = ();", "%h = (%h, k => E);", "@h{'k', 'l'} = (E, E);", "delete $h{k};", "delete @h{'k', 'l'} if C;", "delete local $h{k};", "my (undef, V) = %h;", "$_ = E for values %h;",
			"while (my ($k, $v) = each %h) {\nV = $v;\nexit if $main::n++ > 60;\n}", "for my ($k, $v) (%h) {\nV = $v;\n$v = E;\n}", "$h{$_} = E for 'k', 'l';", "V = $h{lc 'K'};", "{\nlocal $h{k} = E;\nB}", "{\nlocal $a[0] = E;\nB}", "V = \\%h;"},
		{"$h{k} = E;\n$h{c() ? 'k' : 'l'} = E;\nV = $h{k};", "my $r# = \\%h;\n$h{k} = E;\n$r#->{k} = E;\nV = $h{k};", "my $r# = \\%h;\n$r#->{l} = E;\n$h{l} = E;\nV = $r#->{l};", "$h{k} = E;\n$_ = E for values %h;\nV = $h{k};",
			"my $r# = \\$h{k};\n$h{k} = E;\n$$r# = E;\nV = $h{k};", "$h{l} = E;\nsub { $_[0] = E }->(@h{'k', 'l'});\nV = $h{l};", "my ($x#, $y#) = ({ k => E }, { k => V });\nmy $z# = C ? $x# : $y#;\n$x#->{k} = E;\n$z#->{k} = E;\nV = $x#->{k};\nV = $y#->{k};",
			"my $x# = [E, E];\nmy $y# = $x#;\n$y#->[0] = E;\nshift @$x#;\nV = $y#->[0];\n$y# = [V];\nV = $x#->[0];", "$a[0] = E;\n$a[c() ? 0 : 1] = E;\nV = $a[0];", "if (ref $h{k}) {\nB} else {\n$ref = \\$h{k};\n$$ref = E;\nV = $h{k};\n}"},
		{"L#: for (A) {\nB}", "L#: for my V (A, V) {\nB}", "$_ = E for A;", "for my $e# (A) { $e# = E; P = V if C; V = $e#; }", "$_ = E for P, V;", "$_ = E for map { $_ } A;", "$_ = E for grep { C } A;", "for my ($e#, $f#) (A) { V = $f#; $e# = E; }",
			"for my $e# (P) { P = E; V = $e#; }", "for my $e# (@a[0, 1]) { $e# = E }", "for my $e# (reverse A) { V = $e#; $e# = E }", "sub { $_[0] = E }->($_) for A;", "for my $e# (A) { poke($e#); substr($e#, 0, 0) = 'a' if C; }", "my @t# = map { poke($_); $_ } A;", "J if C;"},
		{"$ref = \\P;", "$ref = \\V;", "$$ref = E;", "$$ref = E if ref $ref eq 'SCALAR';", "V = $$ref;", "my $r# = \\A;\n$r#->[0] = E;\nV = $$r#[1];", "my $r# = \\A;\npush @$r#, E;", "V = \\A;", "my $r# = \\%h;\n$r#->{k} = E;\nV = $r#->{l};",
			"my ($r#, $s#) = \\(V, P);\n$$r# = E;\n$$s# = V;", "my @r# = \\(A);\n${ $r#[0] } = E if @r#;", "my $r# = \\V;\nmy $s# = $r#;\n$$s# = E;"},
		{"$d = [[E, E], { k => E }, E];", "$d = [V, { k => \\V }];", "$d->[0][1] = E;", "$d->[1]{k} = E;", "$d->[3]{x}[1] = E;", "V = $d->[0][0];", "V = $d->[1]{k};", "V = $d->[3];", "my $z#;\n$z#->{a}[1] = E;\nV = $z#->{a}[0];\nV = $z#->{a}[1];",
			"my %z#;\npush @{ $z#{x} }, E, V;\nV = $z#{x}[1];\nV = $z#{x};", "my @z# = ([E, V], [V, E]);\n$_->[0] = E for @z#;\nV = $z#[1][1];\nV = $z#[0][0];", "my @z# = map { [$_, E] } A;\nV = $z#[0][0] if @z#;", "V = [@{ $d->[0] }];", "$d->[4] = $d;\nV = $d->[4][4][0];"},
		{"my $sub# = sub {\nmy ($x, @y) = @_;\nB$_[0] = E if C;\nreturn E if C;\n(V, E)\n};\nV = $sub#->(P, V);\n(V, V) = $sub#->(V, E);", "V = two(V, P);", "(V, V) = two(E, V);", "A = two(A);", "swap(V, V);", "swap(P, V);", "V = rec(E, 3);",
			"$sub = sub { $_[0] = E if C; $_[1] };", "$sub->(V, P);", "V = $sub->(P, V);", "my $g# = sub { push A, E; P };\n$g#->();\nV = $g#->();", "sub ($x, $y = E, @z) { V = $y; V = $z[0]; $x = E }->(V, A);", "sub e# {\nreturn if C;\nB(E, V) }\nV = e#();\nA = e#();",
			"sub { $_ = E for @_ }->(A, V);", "sub { &id }->(E);", "sub { shift; $_[0] = E }->(V, P);", "sub { my $x = \\@_; $x->[0] = E }->(P);"},
		{"my @k# = (E, V);\nmy $k# = sub { push @k#, E if C; 1 };\n$k#->();\nV = $k#[0];", "my @k# = (E, V);\nmy $k# = \\@k#;\nsub { my $r = shift; shift @$r if C; $r->[0] = E if C }->($k#);\nV = $k#[0];", "my @k# = (E, V);\nsub { $_ = E for @_ }->(@k#) if C;\nV = $k#[1];",
			"my @k# = (E, V);\nsub { my @x = @_; $x[0] = E }->(@k#);\nV = $k#[0];", "my $k# = [E, V];\nV = pop @$k#;\nbless $k#, 'K' if C;\nV = $k#->[0];\nV = $k#;", "(V, @main::a) = (E, V, V);\nV = $main::a[0];"},
		{"use feature 'state';\nfor (1, 2, 3) {\nstate $k# = E;\nV = $k#;\n$k# = E if C;\n}", "for (1, 2, 3) {\nstate $k# = [E, [E]];\nV = $k#->[0];\nV = $k#->[1][0] if ref $k#->[1] eq 'ARRAY';\n(V, V) = @$k#;\n$k#->[0] = E;\npush @$k#, E if C;\n}", "sub s# {\nstate $k#;\n$k# //= { k => E };\nV = $k#->{k};\n$k#->{k} = E;\n$k# = { k => E } if C;\nV }\nV = s#();\nV = s#();", "for (1, 2) {\nstate @k# = (E, E);\nV = $k#[0];\n$k#[1] = V;\n}", "eval {\nP = E;\ndie E if C;\nP = E;\n};", "eval {\ndie E if C;\nB 1 } or V = E;", "V = eval { P = E; die if C; V };",
			"try {\nP = E;\ndie V if C;\nB} catch ($e) {\nV = P;\nB}", "{\nlocal $main::a[0] = E;\nB}", "{\nlocal @main::a = (E, V);\nB}", "{\nlocal $main::h{k} = E;\nB}", "die V if C && C && C;", "A = sort { V = $a; 0 } A;"},
		{"{\nuse integer;\nB}", "V = do { use integer; E + E };", "V = do { use integer; E / E };", "V = do { use integer; -V };", "V = do { use integer; V % E };", "V = do { use integer; V <=> E };",
			"use integer;\nB\nno integer;", "{\nuse integer;\nV *= E;\nV -= 1.5;\nV = 1.5 < 1.7;\nV += 1.5;\nV++;\n}"},
		{"use constant N# => E;\nV = N#;", "V = E if N0;", "V = N1 && E;", "V = N0 || E;", "V = N1 || E;", "V = N0 // E;", "V = NU // E;", "V = N0 ? E : E;", "if (N1) {\nB} else {\nB}", "if (!N1 || C) {\nB}",
			"if (N0) {\nB} elsif (C) {\nB}", "B\nV = N3 / 2;", "V = (N3 << 2) / 4;", "V = (N3 <=> E);", "V = NS;", "L#: while (N1) {\nB}", "until (N1) {\nB}", "my V = E if N0;", "V = E unless NE;",
			"sub one# :prototype() { N3 % 2 }\nV = E if one#;\nV = one#();", "V = do { E if N0 };", "V = do { if (N1) { E } };", "V = NN <=> 1;", "V = -N3;", "V = E if NS eq 'k';", "V = N3 | 4;", "V = NS | '4';"},
		{"V = do { E if V };", "V = do { E unless V };", "V = do { E if !V };", "V = do { E if defined V };", "V = do { E unless defined V };", "V = do { if (V) { E } elsif (V) { E } };",
			"V = bless {}, 'K' if c();\nif (W isa K) {\n? W\nB} else {\n? W\nB}", "V = bless [], 'K' if c();\nif (ref W eq 'K') {\n? W\nB} else {\n? W\nB}",
			"if (builtin::reftype(\\V) eq 'GLOB') {\n? W\nB} else {\n? W\nB}", "if (builtin::reftype(V) ne 'ARRAY') {\n? W\nB} else {\n? W\nB}", "if (ref V ne 'HASH') {\n? W\n} else {\n? W\n}",
			"if (ref V eq 'CODE') {\n? W\n} else {\n? W\n}", "if (defined V) {\n? W\n} else {\n? W\n}", "unless (V) {\n? W\n} else {\n? W\n}", "if (!ref V) {\n? W\n} else {\n? W\n}",
			"if (builtin::blessed(V)) {\n? W\n} else {\n? W\n}", "if (defined builtin::blessed(V)) {\n? W\n} else {\n? W\n}", "if (builtin::is_bool(V)) {\n? W\n} else {\n? W\n}", "if (builtin::reftype(V)) {\n? W\n} else {\n? W\n}",
			"if (defined V && !ref W) {\n? W\n} else {\n? W\n}", "if (!defined V || ref W eq 'ARRAY' || C) {\n? W\n} else {\n? W\n}", "if (not(V and C)) {\n? W\n} else {\n? W\n}", "my V = E if c();\nmy $f# = sub {\n? W\nB};\n$f#->();", "c() && (my V = E);\nmy $f# = sub {\n? W\nW = E if c();\n};\n$f#->();", "c() ? 1 : (my V = E);\nmy $f# = sub {\n? W\n};\n$f#->();",
			"my V = E for 1 .. N0;\nmy $f# = sub {\n? W\n};\n$f#->();", "V = ref V ? W : E;\n? W",
			"if (ref V and W = E) {\n? W\n} else {\n? W\n}"},
		{"for my $e# (E, (4, V)) {\n? $e#\nW = E;\n}", "for my $e# (0, do { V }) {\n? $e#\nW = E;\n}", "for my $e# (0, (V) x 2) {\n? $e#\nW = E;\n}", "for my $e# (0, my (V, V) = (E, E)) {\n? $e#\nW = E;\n}",
			"for my $e# (1, ((V, V), 2)) {\n? $e#\nB}", "for my ($d#, $e#) (1, (V, E), V) {\n? $d#\n? $e#\nB}", "(V, my $t#) = (E, (W = E));\n? $t#", "(V, my $t#) = (E, (W = undef));\n? $t#", "(V, V) = ((V = E), E);", "(V, V) = (E, (E, V));", "(V, V) = (undef W, V = E);", "my ($u#) = (undef V, W = E);\n? $u#"},
		{"sub ok# :prototype() { return E if C; 1 }\nif (ok#) {\nV = E\n} else {\nV = E\n}", "sub ok# :prototype() { V = E; 0 }\nif (!ok#) {\n? W\nB}", "sub ok# :prototype() { eval { die if C; 1 } or return 0; 1 }\nV = E if !ok#;",
			"sub ok# :prototype() { for my $d (1, 2) { return 0 if C } 1 }\nV = E if !ok#();", "sub ok# :prototype() { if (C) { return E } 1 }\nV = ok#;", "sub ok# :prototype() { do { return E if C }; 1 }\nV = ok#;", "sub ok# :prototype() { while (C) { return E } 'a' }\nV = ok#;",
			"sub ok# :prototype() { C or return E; 1 }\nV = ok#;", "sub ok# :prototype() { no warnings; 'x'; 0 }\nV = E if ok#;\nV = ok#;", "sub ok# :prototype() { { return E if C } 1 }\nV = ok#;", "sub ok# :prototype() { 1 ? 0 : 1 }\nV = E if ok#;"},
		{"my ($k#) = sort { s/\\d//g for $a, $b; $a cmp $b } V, V;\n? $k#", "my ($k#) = sort { for ($a, $b) { $_ .= 'q' } 1 } map { $_ } 1, 26;\n? $k#", "my ($k#) = sort { map { $_ = [] } $a, $b; 1 } V, V;\n? $k#", "my ($k#) = sort { ($a, $b) = map { \"$_ \" } $a, $b; 1 } V, V;\n? $k#",
			"sub app# { $_ .= 'x' for $a, $b; $a cmp $b }\nmy ($k#) = sort app# V, V;\n? $k#", "sub app# { $_[0] .= 'x'; 1 }\nmy ($k#) = sort { app#($a) } V, V;\n? $k#"},
		{"formline('^<< @<<', V, V);\n? W", "formline('^<<', V);", "formline('^##', V);", "$re = '^*';\nformline($re, V);", "formline('@<<', V);", "tie *F#, 'T';\nread F#, V, 1;", "V = do { use integer; bless([], 'O') <=> E };"},
		// lists with nothing in them, and texts that nothing is changed in
		{"if (grep { E } values %main::h) {\nB} else {\nB}", "my @e# = sort { $a cmp $b } map { E } none();\nV = $e#[0];", "sub e# { return grep { E } @_[1 .. $#_], none() }\nV = e#(V);\nmy ($k#) = e#(V, E);\n? $k#", "V = E if !grep { $_ = E } none();"},
		{"my @e# = sort { V = E; 0 } E;", "my @o# = (E);\nmy @e# = sort { V = E; 0 } @o#;", "@a = (V, E);\nV = $a[2] =~ tr/z//;\n? $a[-1]", "@a = (V, E);\nV = pos($a[2]);\n? $a[-1]", "@a = (V, E);\nmy @e# = sort { E; 0 } $a[2], 1;\n? $a[-1]", "@a = (V, E);\nV = $a[2] =~ tr/a-b/ab/;\n? $a[-1]", "P =~ tr/z//;"},
		// other names, by a glob, a refalias or a call
		{"our $w#;\n*w# = \\V;\n$w# = E;\n? $w#\nW = E;\n? $w#\nB\n? $w#", "our @w#;\n*w# = \\A;\n$w#[0] = E;\n? $w#[1]\nP = E;\n? $w#[0]\nshift A;\n? $w#[0]\n? $w#[-1]", "our %w#;\n*w# = \\%h;\n$h{k} = E;\n$w#{k} = E if C;\n? $h{k}\n? $w#{l}", "our ($w#, @w#) = (E, E);\n{\nlocal *w# = \\V;\n$w# = E;\n? $w#[0]\nB}\n? $w#\n? $w#[0]", "our @w#;\nsub w# { local *w# = \\@_; $w#[0] = E; $w#[1] = E if C; V = E; $w#[0] }\nV = w#(V, V);\nV = w#(P, A);", "our $w# = E;\nsub w# { $w# = E if C; $w# }\nV = w#();\n*w# = \\V;\nV = w#();\n? $w#", "no warnings;\n*w# = sub { $_[0] = E if C; E };\nV = w#(V);\n*w# = \\&id if C;\nV = w#(P);", "no warnings;\nsub w# { E }\nmy $w# = \\&w#;\nV = w#();\n{\nlocal *w# = sub { V = E; $_[0] };\nV = w#(E);\n}\nV = $w#->(E);", "use feature 'refaliasing';\nno warnings;\n\\$a[0] = \\V;\n$a[0] = E;\n? W\nW = E;\n? $a[0]\nB\n? $a[0]\n? W", "use feature 'refaliasing';\nno warnings;\n\\$a[0] = \\V;\n\\$a[1] = \\V;\n$a[c() ? 0 : 1] = E;\n? $a[0]\npush @a, E;\n? $a[1]\nV = shift @a;\n? $a[0]", "use feature 'refaliasing';\nno warnings;\n\\$h{k} = \\P;\n$h{k} = E;\n? $a[0]\n? $h{l}\nP = E;\n? $h{k}\n$_ = E for values %h;\n? $a[1]\n? $a[0]", "use feature 'refaliasing';\nno warnings;\n\\$h{k} = \\$h{l};\n$h{l} = E;\n? $h{k}\n$h{k} = E;\n? $h{l}\ndelete $h{k};\n$h{k} = E if C;\n? $h{l}", "use feature 'refaliasing';\nno warnings;\n\\my $w# = \\V;\n$w# = E;\n? W\nW = E;\n? $w#\n\\$w# = \\P if C;\n$w# = E;\n? $w#\nB\n? $w#", "use feature 'refaliasing';\nno warnings;\n\\my @w# = \\A;\n$w#[0] = E;\npush A, E if C;\n? $w#[-1]\nP = E;\n? $w#[0]\n? $w#[1]", "use feature 'refaliasing';\nno warnings;\nmy $w# = E;\nmy $f# = sub { \\$a[1] = \\V; $a[1] = E; $w# = $a[1] };\n$f#->();\n? $w#\n? $a[1]\nV = E;\n? $a[1]", "my $w# = E;\nmy @w# = (E, V);\nsub w# { $w# = E; $_[0] = E if C;\n? $w#\n$w#[0] = E; $_[1] = E if C;\n? $w#[0]\n$_[0] = E for 1; my $r = \\$_[1]; $$r = E;\n? $w#\n? $w#[0]\n}\nw#($w#, $w#[0]);\nw#($w#[0], $w#);\nw#(V, $w#);"},
		// subs that a module declares
		{"V = Scalar::Util::refaddr(E);\n? W", "V = Scalar::Util::dualvar(E, '5');\n? W", "V = POSIX::access('/', 0);\n? W", "V = Scalar::Util::blessed(V);\n? W", "V = List::Util::sum(E, V);\n? W", "V = List::Util::uniq(E, V);\n? W", "my ($w#) = List::Util::uniqint(E, V);\n? $w#", "V = Scalar::Util::refaddr(@a);\nV = Scalar::Util::reftype(P);\n? W"},
		// calls that a prototype shapes, that a sort makes, and of what is no name
		{"sub p# :prototype(\\$) { my ($x) = @_; $$x = E; V }\nV = p#(V);\nV = p#(P);\nV = p# W;", "sub p# :prototype($;$) { $_[0] = E if C; $_[1] }\nV = p#(V, A);\nV = p#(E, P);\nV = p#(A);", "sub p# :prototype(\\@;\\%) { push @{ $_[0] }, E; $_[1]{k} = E if $_[1]; $_[0][0] }\nV = p#(A, %h);\nV = p#(A);\n? W", "sub p# :prototype(_) { my $t = $_[0]; $_[0] = E if C; $t }\n$_ = E;\nV = p#;\nV = $_;\nV = p#(V);", "sub p# :prototype(+@) { V = $_[0]; $_[1] = E if C; $_[1] }\nV = p#(A, V);\nV = p#([E], A);\nV = p#(%h, P);", "sub p# :prototype(\\[$@%]) { ref $_[0] eq 'ARRAY' ? $_[0][0] : ${ $_[0] } }\nV = p#(A);\nV = p#(V);", "sub p# :prototype(&@) { my $f = shift; V = $f->(E); $_[0] = E if C; $_[0] }\nV = p# { V = $_[0]; E } V, A;\nV = p#(sub { E }, V);", "V = p#(A);\nsub p# :prototype($) { $_[0] }\nV = p#(A);\nV = &p#(A);", "sub p# :prototype(\\@);\nV = p#(A);\nsub p# :prototype(\\@) { shift @{ $_[0] } }\nV = p#(A);", "sub p# :prototype($$) { V = $_[0]; $_[1] = E if C; 0 }\nmy ($k#) = sort p# V, E, V;\n? $k#\nmy @l# = sort p# A;\nV = $l#[0];", "my $k# = C ? sub :prototype($$) { V = $_[0]; V = $a; 0 } : sub { V = $_[0]; V = $a; 0 };\nmy ($t#) = sort $k# V, E;\n? $t#", "sub p# { V = $_[0]; V = $a; $b = E if C; 0 }\nsub q# { my ($t) = sort p# E, V; $t }\nV = q#(E);", "sub g# { $_[0] = E if C; E }\nmy $g# = C ? *g# : *id;\nV = $g#->(V);\nV = *g#->(P);", "my $s# = sub { my ($n, $x) = @_; V = $x; return E if !$n; __SUB__->(0, E) };\nV = $s#->(1, E);", "sub s# { return E if C; my $c = __SUB__; V = $c->() if $main::n++ < 60; E }\nV = s#();"},
		// two names for what one reference leads to
		{"V = V;", "V = V;", "V = V if C;", "V = { k => E };", "V = [E, V];", "V->{k} = E if ref W eq 'HASH';", "V->{k} = E if ref W eq 'HASH';", "V->[0] = E if ref W eq 'ARRAY';", "push @{ V }, E if ref W eq 'ARRAY';", "shift @{ V } if ref W eq 'ARRAY';", "@{ V } = (E, V) if ref W eq 'ARRAY';", "delete V->{k} if ref W eq 'HASH';", "(V, W->{k}) = ({ k => E }, E) if ref W eq 'HASH';", "? (ref V eq 'HASH' ? W->{k} : 0)\n? (ref V eq 'HASH' ? W->{k} : 0)", "? (ref V eq 'ARRAY' ? W->[0] : 0)\n? (ref V eq 'ARRAY' ? W->[-1] : 0)", "my $x# = { k => E };\nmy $y# = $x#;\nB$x#->{k} = E;\n$y#->{k} = E if C;\n? $x#->{k}\n$x# = { k => E } if C;\n$y#->{k} = E;\n? $x#->{k}\n? $y#->{k}", "my ($x#, $y#) = ([E], [E]);\nL#: while (C) {\n$x#->[0] = E;\n$y# = $x# if C;\n$y#->[0] = E;\n? $x#->[0]\n$x# = [E, V] if C;\npush @$y#, E;\n? $x#->[1]\n? $y#->[1]\nB}", "my $x# = { k => E };\nmy $y# = $x#;\nmy $f# = sub { $x#->{k} = E;\n? $y#->{k}\n$y# = { k => E } if C; };\n$f#->();\n? $x#->{k}\n$y#->{k} = E;\n? $x#->{k}\n$f#->();\n? $y#->{k}", "my $x# = \\V;\nmy $y# = $x#;\n$$y# = E;\n? $$x#\nV = E;\n? $$y#", "my ($x#, $y#) = ({ k => E }, { k => E });\nmy $z# = $x#;\n($x#, $y#) = ($y#, $x#);\n$z#->{k} = E;\n? $y#->{k}\n? $x#->{k}\n$y# = $x#;\n$x#->{k} = E;\n? $y#->{k}\n? $z#->{k}"},
		{"P =~ s/zz//;", "chomp(P);", "P =~ tr/~//d;", "P = E;\nP =~ s/zz//;\nV = P;", "$h{k} = E;\nchomp $h{k};\nV = $h{k};", "$a[0] = E;\n$a[0] =~ s/zz//;\nV = $a[0];", "@h{'k', 'l'} = (E, E);\nchomp(@h{'k', 'l'});\nV = $h{l};",
			"my $r# = { k => [E], l => E };\n$r#->{k}[0] =~ s/zz//;\nchomp $r#->{l};\nV = $r#->{k}[0];\nV = $r#->{l};", "V = E;\nmy $r# = \\V;\n$$r# =~ s/zz//;\nV = $$r#;", "sub { $_[0] =~ s/zz// }->(P);", "P &&= E;", "$h{k} = E;\n$h{k} ||= E;\nV = $h{k};",
			"for my $e# (P) { chomp $e# }", "$a[0] = E;\nopen my $f#, '<', '/';\nread($f#, $a[0], 1);\nV = $a[0];"},
		// objects of classes with others over them, that a test, a bless or a new method changes
		{"V = C ? M1->new(E) : M2->new(E);\n? W\nV = eval { W->m };\n? W", "V = C ? M1->new(E) : E;\nif (W isa M1) {\n? W\nV = W->get;\n? W\n} else {\n? W\nB}", "V = C ? M2->new(E) : [];\nif (ref W && builtin::blessed(W) && W->isa('M0')) {\n? W\nV = W->m;\n? W\n} else {\n? W\n}",
			"V = C ? M2->new(E) : M1->new(E);\nif (W->can('n')) {\n? W\nV = W->n;\n? W\n} else {\nV = W->m;\n? W\n}", "V = C ? M2->new(E) : M1->new(E);\nV = W->can(\"M2'n\") ? E : W;\n? W", "V = C ? M2->new(E) : M3->new(E);\nif (ref W eq 'M2') {\nV = W->m;\n? W\n} else {\nV = W->m;\n? W\n}",
			"my $o# = M3->new(E);\nV = $o#->m;\n? W\nbless $o#, 'M2' if C;\nV = $o#->m;\n? W\n? $o#", "my $o# = M1->new(V);\n$o#->set(V);\n? W\nV = $o#->get;\n? W\n? $o#", "M1->both(V);\n? W\nmy @l# = M3->both(V);\n? W\n? $l#[0]\nV = M2->both(V);\n? W",
			"@M1::ISA = ('M2') if C;\nV = eval { M1->new(E)->m };\n? W", "{\nlocal @M3::ISA = 'M2';\nV = eval { M3->new(E)->m };\n? W\nB}\nV = eval { M3->new(E)->m };\n? W", "my $i# = \\@M1::ISA;\n$i#->[0] = 'M2' if C;\nV = eval { M1->new(E)->m };\n? W", "no strict 'refs';\npush @{'M2::ISA'}, 'M4' if C;\nV = eval { M2->far(E) };\n? W", "@N#::ISA = 'M2' if C;\npush @N#::ISA, 'M1';\nV = eval { N#->new(E)->m };\n? W", "use feature 'refaliasing';\n\\@M1::ISA = ['M2'] if C;\nV = eval { M1->new(E)->m };\n? W", "use feature 'refaliasing';\n\\$M1::ISA[0] = \\(my $i# = 'M2') if C;\nV = eval { M1->new(E)->m };\n? W", "local *M3::ISA = ['M2'];\nV = eval { M3->new(E)->m };\n? W", "push @M2::ISA, 'M4' if C;\nV = eval { M2->far(V) };\n? W\nV = eval { M2->m };\n? W", "@N#::ISA = 'M1';\nsub N#::w# { $_[0]{v} = E if C; $_[1] = E; $_[0]{v} }\nmy $o# = N#->new(E);\nV = $o#->w#(V);\n? W\nV = $o#->m;\n? W",
			"no warnings;\n*M2::m = sub { $_[0] = E if C; E };\nV = eval { M2->new(V)->m };\n? W\nV = eval { M3->m };\n? W", "no strict 'refs';\nfor my $n# ('x#', 'y#') { *{\"M0::$n#\"} = sub { $_[1] = E; $_[0]{v} } }\nmy $o# = M1->new(E);\nV = $o#->x#(V);\n? W", "no strict 'refs';\n*{'M0::' . (C ? 'x#' : 'y#')} = \\&two;\nV = eval { M1->x#(E) };\n? W", "eval q{sub M1::z# { [] }};\nV = eval { M3->z# };\n? W",
			"my $n# = C ? 'm' : 'n';\nV = eval { M1->$n#(V) };\n? W", "my $c# = eval { V->can('m') };\nV = $c# ? $c#->(V) : E;\n? W", "sub UNIVERSAL::u# { $_[0] = E if C; E }\nV = eval { V->u# };\n? W", "V = eval { V->m; 1 } ? V : E;\n? W", "my $o# = C ? E : M1->new(E);\neval { $o#->m; $o#->n;\n? $o#\n};\n? $o#",
			"package N# { our @ISA = 'M1'; sub new { my ($c, $v) = @_; my $s = $c->SUPER::new($v); $s->{w} = $v; return $s } sub w { my $s = shift; $s->{w} = {} if ::c(); return $s->{w} } sub m { my $x = shift->SUPER::m(@_); $_[0] = [] if ::c(); $x } }\nmy $o# = N#->new(E);\nV = $o#->w;\n? W\nV = $o#->m(V);\n? W\nV = $o#->n;\n? W",
			"package N# { use mro 'c3'; use parent -norequire, C ? 'M1' : 'M2'; sub m { my $s = shift; $s->maybe::next::method(@_) } }\nV = eval { N#->new(E)->m(V) };\n? W", "my $k# = 'M1';\n$k# = 'M2' if C;\nmy $o# = $k#->new(V);\nV = $o#->m;\n? W\n? $o#\nV = ref $o#;\nV = W->new(E)->m;\n? W", "V = M1->new(E);\nwhile (my $x# = shift @{ [ W->sons ] }) {\n? $x#\nV = $x#->get;\n? W\nlast }"},
		{"V = C ? F0->new(v => E) : F1->new(v1 => E);\n? W\nV = eval { W->m };\n? W", "V = F0->new(v => V);\nV = eval { W->set(V)->w };\n? W", "my $o# = F1->new(v1 => V);\n$o#->set(V);\n? W\nV = $o#->m;\n? W\n$o#->set_x(E);\nV = $o#->x;\n? W\n? $o#",
			"my %o# = (v => E, u => E);\nV = F0->new(%o#)->w;\n? W\nV = F0->new(%o#)->m;\n? W", "my @o# = ('v', E);\npush @o#, 'u', E if C;\nV = eval { F0->new(@o#)->m };\n? W", "my $o# = F0->new(v => E);\n${ $o#->at } = E;\nV = $o#->m;\n? W",
			"my $o# = F1->new;\nfor my $e# ($o#->l) {\n? $e#\n}\npush @{ $o#->both }, E;\nV = ($o#->l)[-1];\n? W\nV = ($o#->g)[-1];\n? W", "V = C ? F0->new : E;\nif (ref W eq 'F0') {\n? W\nV = W->me;\n? W\n} else {\n? W\n}", "V = C ? F2->new(z => E) : F0->new;\nV = W->can('z') ? W->z : W->w;\n? W",
			"class N# { field $a1 :param(q) = E; field $b1 = V; ADJUST { V = $a1; $b1 = $self if C;\nB\n} method g# {\n? $a1\n? $b1\nB\nreturn $b1 } }\nmy $o# = N#->new(C ? (q => V) : ());\n? W\nV = $o#->g#;\n? W",
			"class N# :isa(F0) { field $a1 :param //= E; field @b1 = (E, V); field $c1 = sub { $a1 = E if C; @b1 }; method g#($x, $y = V) {\n? $x\n? $y\n? $self\npush @b1, $x;\nreturn $a1, $c1->() } method m { V = $self if C; $self->SUPER::m } }\nmy $o# = N#->new(a1 => E, C ? (v => E) : ());\nV = ($o#->g#(E))[C ? 0 : 1];\n? W\nV = $o#->m;\n? W",
			"class N# { field $a1 = E; my $l1; ADJUST { $l1 = [$self, V] } my method h# ($x) { $a1 = $x; V } method g# { $self->&h#(E);\n? $a1\nreturn $l1 } sub last# { $l1 } }\nV = N#->new->g#;\n? W\nV = N#->last#;\n? W", "V = eval { F1->new(v => E, v1 => V) } // E;\n? W\nV = eval { F1::x(W) };\n? W"},
		{"V = Q2->new(E) || E;\n? W", "V = Q2->new(E) && E;\n? W", "V = Q2->new(E);\nmy $t# = (V &&= E);\n? W\n? $t#", "V = Q2->new(E);\nV = V && E;\n? W", "$h{k} = Q2->new(E);\nV = $h{k} && E;\n? W\n? $h{k}", "sub t#($x ||= E) { $x }\nV = t#(Q2->new(E));\n? W", "V = Q2->new(E);\nmy $t# = do { if (V) { E } };\n? $t#\n? W", "V = (C ? Q2->new(E) : E) || (V ? V : E);\n? W", "my $z# = E;\nmy $h# = { Q3->new(E), E, ($z# = E) => $z# };\n? $z#", "my $o# = Q4->new(E);\nmy $c# = $o#;\neval { $o#++ };\n? $o#\n? $c#\nV = eval { $o#->{v} };\n? W", "my $o# = Q4->new(E);\nmy $c# = $o#;\neval { $c# += E };\n? $o#\n? $c#\nV = eval { ++$c# };\n? W\n? $c#", "V = C ? Q2->new(E) : E;\nif (W) {\n? W\n} else {\n? W\n}\n? $main::ov", "V = C ? Q2->new(E) : E;\nwhile (!W) {\n? W\nV = E;\nlast }\n? W", "my $o# = Q2->new(E);\nV = E if eval { $o# > V };\n? $o#\n? $main::ov\nV = $main::ov;\n? W", "V = Q3->new(E);\nV = eval { V . V };\n? W\n? $p\n? $q\n? $r\n? $s\n? $main::ov", "V =~ /(.)/;\nV = eval { V . V };\nV = $1;\n? W", "my $z# = E;\npackage N# { use overload '+' => sub { $z# = E if ::c(); $_[1] = E if ::c(); $z# }, '\"\"' => 'str'; sub str { $_[0] = E if ::c(); 't' } }\nmy $o# = bless [], 'N#';\nV = $o# + V;\n? W\n? $z#\n? $p\n? $q\nV = \"$o#\";\n? $o#\n? W", "package N# { use parent -norequire, 'Q1', 'Q2'; use overload '-' => sub { [@_] }, 'x' => sub { $_[2] ? E : V } }\nmy $o# = N#->new(E);\nV = eval { $o# - V };\n? W\nV = eval { $o# + E };\n? W\nV = eval { $o# <=> E };\n? W\nV = eval { $o# x 3 };\n? W", "my $o# = bless [], C ? 'Q1' : 'Q6';\nV = eval { $o# + E };\n? W\nbless $o#, 'Q4' if C;\nV = eval { $o# * E };\n? W\nV = eval { \"$o#\" };\n? W", "my $r# = [E];\nV = eval { $r# + 0 };\n? W\nbless $r#, 'Q1' if C;\nV = eval { $r# + 0 };\n? W", "my $o# = Q5->new(E);\nV = $o#->[1];\n? W\n$o#->[0] = E;\nV = $o#->[0];\n? W\npush @$o#, E;\nfor my $e# (@$o#) {\n? $e#\n$e# = E;\n}\n? $o#\nV = $o#->(E);\n? W\n$$o# = E;\n? $o#", "my $o# = Q5->new(E);\nV = eval { local $_ = $o#; $_->[0] };\n? W\nif ('ab' =~ $o#) {\nV = $1;\n? W\n}\nwhile (defined(my $l# = <$o#>)) {\n? $l#\nlast }", "my %o# = (Q3->new(E), E);\nV = (keys %o#)[0];\n? W\n? $main::ov\nmy $k# = Q6->new(E);\n$o#{$k#} = E;\nV = $o#{$k#};\n? W\n? $k#", "sub o# { my ($x, $y) = @_; return $x + $y }\nV = eval { o#(V, Q1->new(E)) };\n? W\nV = eval { o#('3.0', E) };\n? W", "sub o# { my $x = shift || E; $x }\nV = eval { o#(Q2->new(E)) };\n? W\nV = Q2->new(E);\neval { o#(W) };\n? W", "no strict 'refs';\n*{'Q1::(-'} = sub { E };\nV = eval { Q1->new(E) - 1 };\n? W", "package N#;\noverload->import('+' => sub { E });\npackage main;\nV = eval { bless([], 'N#') + 1 };\n? W", "@Q6::ISA = 'Q1' if C;\nV = eval { Q6->new(E) + E };\n? W"},
		{"package H# { sub new { bless [$_[1], V], $_[0] } sub DESTROY { V = $_[0][0];\n? $_[0][0]\n$_[0] = E if ::c(); } }\n{ my $o# = H#->new(E); }\n? W",
			"package H# { sub new { bless { k => $_[1] }, $_[0] } sub DESTROY { my $s# = shift;\n? $s#->{k}\nV = $s#; $s#->{k} = E } }\n$h{k} = H#->new(E);\ndelete $h{k};\n? W\nV = [H#->new(E)];\nV = E;\n? W",
			"sub H#::DESTROY { V = E; $h{k} = E }\nV = C ? bless([E], \"H#\") : E;\n? $h{k}\nmy $o# = V;\nundef V;\n? W\n$o# = 1;\n? W\n? $h{k}",
			"sub H#::DESTROY { my ($x) = @_;\n? $x\npush @a, $x if ::c(); V = E }\nsub m# { my $o# = bless {}, \"H#\"; my $l# = V; return $l# }\nmy $r# = m#();\n? $r#\n? W",
			"sub H#::DESTROY { V = $_[0] }\n@H#b::ISA = \"H#\";\nmy $o# = bless [E], \"H#b\";\nbless $o#, \"Z#\" if C;\n$o# = E;\n? W",
			"our $g# = E;\nsub H#::DESTROY { $g# = E }\nmy $o# = bless [], \"H#\";\nif (ref $g#) {\n$o# = 1;\n? $g#\n}\nmy $t# = $g# // E;\n? $t#",
			"sub Regexp::DESTROY { V = $_[0] }\n{ my $q# = qr/a$p/; }\n? W",
			"class N# { field $a1 = E; method DESTROY { V = $a1;\n? $self\n? $a1\n} }\n{ my $o# = N#->new; }\n? W",
			"{ local $SIG{__WARN__} = sub { V = $_[0];\n? $_[0]\n};\nwarn +E;\n? W\nwarn +E, V;\nwarn \"x\" }\n? W",
			"$SIG{__WARN__} = sub ($m) { V = [$m, E] };\nmy $o# = V;\nwarn C ? E : V;\n? W\n? $o#",
			"{ local $SIG{__DIE__} = sub { V = $_[0];\n? $_[0]\n};\neval { die +E };\n? W\neval { my $z# = 0; my $y# = 1 % $z# };\n? W\neval { die +E, \"x\" } }\n? W",
			"$SIG{__DIE__} = sub { V = E };\neval { die [V] };\n? $@\n? W",
			"$SIG{USR1} = sub { V = E; $h{k} = $_[0] };\nkill USR1 => $$ if C;\n? W\n? $h{k}\nmy $t# = V // E;\n? $t#",
			"sub n# { V = $_[0];\n? $_[0]\n}\n$SIG{USR2} = \"main::n#\";\nkill USR2 => $$;\n? W",
			"%SIG = (%SIG, USR1 => sub { V = E });\nif (defined V) {\nkill USR1 => $$;\n? W\n}\n$SIG{USR1} = \"IGNORE\";",
			"package H# { our $AUTOLOAD; sub AUTOLOAD { my ($s, @r) = @_;\n? $s\n? $r[0]\nV = $s; return $r[0] } }\nmy $r# = (bless [E], \"H#\")->zip(E);\n? $r#\n? W",
			"package H# { sub TIESCALAR { my ($c, $x) = @_;\n? $x\nbless [$x], $c } sub FETCH { V = $_[0][0];\nreturn ::c() ? E : $_[0][0] } sub STORE {\n? $_[1]\n$_[0][0] = $_[1]; V = E } sub UNTIE {\n? $_[1]\n} }\ntie my $t#, \"H#\", E;\nmy $x# = $t#;\n? $x#\n$x# = ($t# = E);\n? $x#\n$x# = $t# // E;\n? $x#\nif (ref $t#) {\n$x# = $t#;\n? $x#\n}\n? W\nuntie $t# if C;\n$x# = $t#;\n? $x#",
			"package H# { sub TIESCALAR { bless [] } sub FETCH { ::c() ? E : V } sub STORE { V = $_[1] } }\ntie my $t#, \"H#\";\nmy $x# = ($t# .= E);\n? $x#\n$x# = $t#++;\n? $x#\nmy @l# = ($t#, E);\n? $l#[0]\nmy $r# = \\$t#;\n$x# = $$r#;\n? $x#\n$$r# = E;\n? W\n$x# = $t# && E;\n? $x#\n$x# = m#($t#);\nsub m# { my $y = $_[0]; $_[0] = E; $y }\n? $x#\n? $t#",
			"package H# { sub TIESCALAR { bless [] } sub FETCH { E } sub STORE { V = $_[1] } }\nour $t# = E;\nmy $x# = $t#;\ntie $t#, \"H#\" if C;\n? $x#\n$x# = $t#;\n? $x#\n$t# ||= E;\n$x# = $t#;\n? $x#\n? W",
			"package H# { sub TIEHASH { bless {}, $_[0] } sub FETCH { E } sub STORE { V = $_[2] } sub EXISTS { 1 } sub DELETE { E } }\ntie my %t#, \"H#\";\n$t#{a} = E;\nmy $x# = $t#{a};\n? $x#\n$x# = delete $t#{a};\n? $x#\n? W",
			"package H# { sub TIEARRAY { bless [E], $_[0] } sub FETCH { $_[0][0] } sub STORE { V = $_[2] } sub FETCHSIZE { 2 } sub POP { E } sub EXTEND { } }\ntie my @t#, \"H#\";\n$t#[0] = E;\nmy $x# = $t#[0];\n? $x#\n$x# = pop @t#;\n? $x#\n? W",
			"package H# { sub TIEHANDLE { bless [], $_[0] } sub PRINT { V = $_[1]; 1 } sub READLINE { E } }\ntie *T#, \"H#\";\nprint T# E;\n? W\nV = <T#>;\n? W"}, // what perl calls by itself
		{"for my $k# (sort V, E) {\n? $k#\nB}", "$main::h{k} = E;\nfor my $k# (sort keys %main::h) {\n? $k#\n}", "for (sort { $a cmp $b } V, E) {\nV = $_;\n}", "my ($k#) = sort(V, E);\n? $k#", "for my ($k#, $j#) (sort by V, E, V) {\n? $k#\n? $j#\n}",
			"$main::h{E} = E;", "$_ = 'a' for sort V, V;", "my ($k#) = sort { $a .= 'x'; 0 } map { $_ + 1 } 1, V;\n? $k#", "sub app# { $b = [] if ::c(); 0 }\nmy ($k#) = sort app# map { $_ + 1 } 1, V;\n? $k#", "for my $k# (sort(lst(E))) {\n? $k#\n}"},
		{"sub out# :prototype() { return E }\nV = out#();", "sub out# :prototype() { return E if C; V = E }\nV = out#() if C;", "sub out# :prototype() { die 'a' }\nV = eval { out#() };", "sub out# :prototype() { exit 1 }\nexit out#() if C && C;",
			"L#: while (C) {\nsub out# :prototype() { return 1 while c(); 2 }\nV = E if out#();\nB}", "L#: for (V) {\nsub out# :prototype() { next }\nB}", "sub out# :prototype() { if (N1) { return E } else { return } }\nV = out#;", "sub out# :prototype() { do { return 0 } }\nV = E if out#;"},
		{"open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#>) {\n? W\n}\n? W", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#> // 0) {\n? W\n}\n? W", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#> && C) {\n? W\n}\n? W",
			"open my $f#, '<', \\\"a\\n0\\n\";\nL#: while (<$f#> =~ /a/) {\nB}", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (readline $f#) {\nV = $_;\n}", "open my $f#, '<', \\\"a\\n0\\n\";\n1 while V = <$f#>;\n? W",
			"open my $f#, '<', \\\"a\\n0\\n\";\nV = $_ while <$f#>;", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile ((V = readline($f#)) ne \"0\\n\") {\n? W\n}\n? W", "open my $f#, '<', \\\"0\";\nuntil (V = <$f#>) {\n? W\nlast;\n}\n? W",
			"push @main::a, E, V;\nwhile (defined(V = shift @main::a)) {\n? W\n}", "$main::h{k} = E;\nfor (; V = each %main::h;) {\n? W\n}\n? W", "while (V = (each @main::a) . 'a') {\n? W\nlast;\n}", "open my $f#, '<', \\\"a\\n0\\n\";\nmy ($t#) = <$f#>;\n? $t#\nV = <$f#>;"},
		{"V = E if 9007199254740993 != 9007199254740992;", "V = E if 1000000000000000 . '' eq '1e+15';", "V = E unless 1e15 + 1 eq '1e+15';", "V = E if 9223372036854775807 == 9223372036854775806;"},
		{"tie *F#, 'T';\nV = <F#>;", "tie *F#, 'T';\nV = E while V = <F#>;", "tie *F#, 'T';\nV = close(F#);", "tie *F#, 'T';\nV = (print F# E);", "tie *F#, 'T';\nV = eof(F#);", "tie my %h#, 'T';\nV = %h#;", "tie my %h#, 'T';\nV = E if %h#;"},
		// what a test proves of a string that reads as a number
		{"if (Scalar::Util::looks_like_number(V)) {\n? W\nB} else {\n? W\n}\n? W", "if (V =~ /^[0-9]+$/) {\n? W\nW .= 'a' if C;\n? W\n} else {\n? W\n}\n? W", "if (V =~ /^-?\\d+(\\.\\d+)?$/a) {\n? W\n? $1\nB}\n? W", "V = $1 if V =~ /(\\d+)/a;\n? W", "my ($k#, $l#) = V =~ /(\\d)(\\d+)?/a or V = E;\n? $k#\n? $l#",
			"V = 7 unless Scalar::Util::looks_like_number(W);\n? W", "V = '007';\nV = W;\nif (Scalar::Util::looks_like_number(W) && C) {\nV = W;\n? W\n}\n? W", "V = ' 3';\nV = 'x' if W =~ /^\\d+$/a || !Scalar::Util::looks_like_number(W);\n? W", "@a = (V, E);\nif (Scalar::Util::looks_like_number($a[0])) {\n? $a[0]\nV = $a[0];\n? W\n}\n? $a[0]",
			"V = join '', grep { Scalar::Util::looks_like_number($_) } V, E;", "my @k# = map { /^(\\d+)$/a ? $1 : 0 } V, '012';\n? $k#[0]\n? $k#[1]"},
		// what a match, a test and a string prove for the reports, and whose warnings are off
		{"if (my ($n#) = V =~ /(\\d+)/) {\n? $n#\nV = $n# + 1;\n}", "for my $l# (V, 'a1') {\nmy ($n#) = $l# =~ /(\\d+)/ or next;\nV = $n# * 2;\n}", "for my $e# (E, V) {\nnext unless $e#;\n? $e#\nV = $e# * 2;\n}", "unless (V) {\n? W\nV = W + 1;\n}",
			"V = \"V\";\n? W\nV = W + 1;", "V = \"$$\" + 1;", "V = V ? W + 5 : 0;", "my %n# = (n => E);\nV = $n#{n} ? $n#{n} + 1 : 0;", "sub no# { my ($x) = @_; no warnings; $x + 1 }\nV = no#(E);\nV = no#();", "sub no# { my ($x) = @_; $x + 1 }\n{\nno warnings;\nV = no#(V);\n}"},
		// subs that only read what they are given, or nearly: a probe in one would be another use of it
		{"sub ar# { my ($x, $y) = @_; return $x * $y + 1 }\nV = ar#(V, E);\nV = ar#(E, P);", "sub ar# ($x, $y = E) { ($x - 1) . ($y == 1) }\nV = ar#(V);\nV = ar#(E, V);", "sub ar# ($x, $y //= E) { $x ** 2 + abs($y) }\nV = ar#(V, E);", "sub ar# { my $x = shift; my $y = shift // E; return $x + $y }\nV = ar#(V, V);\nV = ar#(E);",
			"sub ar# { my ($x) = @_; return $x % 7 + 1.5 * $x }\nV = ar#(V);", "sub ar# { my ($x) = @_; my $y = 0 + $x; return C ? $x : $y }\nV = ar#(V);", "sub ar# { my ($x) = @_; return abs($x) . ($x <=> 2) }\nsub ot# { my ($x, $y) = @_; return ar#($x) + $x . $y }\nV = ot#(V, E);", "sub ar# { my ($x) = @_; $x - 1 }\nsub ot# { my ($x) = @_; ar#($x); $x }\nV = ot#(V);",
			"sub ar# { my ($x) = @_; my %t = (a => E, 1 => V); ($t{$x} // 0) . ($x eq 'a') . ($x =~ /(.)/ ? $1 : 2) }\nV = ar#(V);", "sub ar# { my ($x) = @_; $a[int(abs($x) % 3)] }\nV = ar#(E);", "sub ar# { my $x = shift; my $s = 1; while (@_) { my $y = shift; $s = $y } $s . ($x + 1) }\nV = ar#(V, E, V);",
			"sub ar# { my ($x) = @_; my $f = sub { $x + 1 }; $x = E if C; $f->() + $x }\nV = ar#(V);", "sub ar# { my $x = shift; my $y = shift; $x . 'a' . ($y + 1) }\nsub ot# { my ($x, $y) = @_; my $r = ar#($y, $x); return $x + 1 if C; $r }\nV = ot#(V, E);", "sub ar# { my ($x, $y) = @_; push @main::a, $y; \"$x\" }\nV = ar#(V, V);", "sub ar# { my ($x) = @_; $x = $x + 1; $x }\nV = ar#(E);",
			"sub ar# { my ($x, $n) = @_; $n > 0 ? ar#($x, $n - 1) : $x + 1 }\nV = ar#(V, 2);", "sub ar# { my ($x, $n) = @_; $n > 0 ? ar#($x, $n - 1) : $x }\nV = ar#(V, 2);", "sub ar# { my ($x) = @_; $x + 1 }\nV = bless [], 'O' if C;\nV = ar#(V);", "sub ar# { my ($x) = @_; my $s = 0; $s += $x for 1, 2; $s }\nV = ar#(V);"},
		// what a match leaves, and where perl puts back what was there
		{"V =~ /(a)|(.)/;\n? $1\n? $2", "V = E;\nif (V =~ /(.)(b)?/) {\n? $1\n? $2\nB\n? $1\n} else {\n? $1\n}\n? $1\n? $2", "V =~ /(a)?(.)/ or V = $2;\n? $1\n? $2", "V = $1;\nV = $2;", "L#: while (C) {\n? $1\nV =~ /(a)|(.)/ and C and J;\n? $2\nB}\n? $1",
			"L#: while (V =~ /(a)|(.)/ && C) {\n? $1\nB} continue {\n? $1\nV =~ /(.)/;\n}\n? $2", "L#: for my $i# (V, E, V) {\n? $1\nJ if $i# =~ /(a)|(.)/ && C;\n? $1\nB}\n? $1", "L#: for (my $i# = 0; $i# < 3 && V =~ /(.)/; $i#++) {\n? $1\nV =~ /(b)|./;\nB}\n? $1", "{\nV =~ /(a)|(.)/;\nB\n? $1\n}\n? $1\n? $2",
			"L#: {\n? $1\nV =~ /(a)|(.)/;\nredo if C && $main::n++ < 60;\nJ if C;\nB}\n? $1", "eval {\nV =~ /(a)|(.)/;\ndie if C;\nB};\n? $1\n? $2", "V =~ /(a)|(.)/ for V, E;\n? $1", "V =~ /(a)|(.)/ while C && $main::n++ < 60;\n? $1", "do {\n? $1\nV =~ /(a)|(.)/;\nB} while C && $main::n++ < 60 && V =~ /(.)/;\n? $1",
			"my ($k#, $l#) = V =~ /(.)(b)?/ or V = E;\n? $k#\n? $l#", "if (my ($k#, @l#) = V =~ /(a)|(.)/) {\n? $k#\n? $l#[0]\n? $l#[1]\n} else {\n? $k#\n? $l#[0]\n}", "unless ((V, V) = V =~ /(.)(.)/) {\n? W\n} else {\n? W\n}", "V = 'xy';\nwhile (V =~ /(x)|(.)/g) {\n? $1\n? $2\nlast if $main::n++ > 60;\n}\n? $1",
			"sub m# {\n? $1\nV =~ /(a)|(.)/;\nB\n? $1\n$1 }\nV = m#();\n? $1\nV =~ /(.)/;\nV = m#();\n? $1", "V = rem(V);\n? $1", "sub r# {\nmy ($x, $n) = @_;\nif ($x =~ /(a)|(.)/) {\nr#(V, $n - 1) if $n;\n? $1\n? $2\n}\n}\nr#(V, 2);", "sub r# {\nmy ($x, $n) = @_;\nif ($x =~ /(a)|(.)/) {\nst#($n - 1) if $n;\n? $1\n}\n}\nsub st# {\nif (defined $1) {\nr#(V, $_[0]) if C;\n? $1\n? $2\n}\n}\nr#(V, 2);", "sub r# { $_[0] =~ /(a|b)|(.)/ }\nsub D#::DESTROY { r#(V) }\nsub s# {\nmy $o = bless [], 'D#';\nif ($_[0] =~ /(a|1)|(.)/ && r#(V) && defined $1 && $1 =~ /^\\w/) {\nundef $o;\n? $1\n? $2\n}\n}\ns#(V);",
			"sub r# {\nmy ($x, $n) = @_;\nmy $o = bless [], 'Ed#';\nif ($x =~ /(a|1)|(.)/ && defined $1) {\nundef $o if $n && C;\n? $1\n? $2\n}\n}\nsub Ed#::DESTROY { r#(V, 0) if $main::n++ < 60 }\nr#(V, 2);", "sub r# {\nmy ($x, $n) = @_;\nif ($x =~ /(a)|(.)/ && defined $1) {\nmain->can('r#')->(V, $n - 1) if $n;\n? $1\n? $2\n}\n}\nr#(V, 2);", "try {\nV =~ /(a)|(.)/;\ndie if C;\n} catch ($e) {\n? $1\nB}\n? $1",
			"for my $k# ($1, $2) {\n? $k#\nV =~ /(a)|(.)/;\n? $k#\n}", "my $k# = \\$1;\nV =~ /(a)|(.)/;\n? $$k#", "sub { V =~ /(a)|(.)/;\nV = $_[0];\n? $1\n}->($1);\n? $2", "V = 'ab';\nV =~ s{(a)|(.)}{B$2 // 'z'}e;\n? $1\n? $2", "V =~ $re;\n? $1", "V =~ //;\n? $1", "{\ndefer {\nV =~ /(a)|(.)/;\n? $1\n}\nV =~ /(.)/;\n? $1\n}\n? $1",
			"my $k# = 'x1, y2';\nwhile ($k# =~ s/(\\w)(\\d)?//) {\n? $1\n? $2\n}\n? $1", "my @k# = map { /(a)|(.)/; $1 } V, V;\n? $k#[0]\n? $1", "my ($k#) = sort { V =~ /(a)|(.)/; $1 ? 1 : 0 } 1, 2;\n? $1", "eval q{V =~ /(a)|(.)/};\n? $1", "V .= 'b' if (V =~ /(a)|(.)/)[1];\n? $1\n? $2"},
		{"goto M# if C;\nB\nM#: V = E;", "if (c()) { M#: V = E }\ngoto M# if c() && $main::n++ < 60;"},
		{"our $u# = E;\n{\nlocal $u# = E;\nB\nV = $u#;\n}\nV = $u#;", "our $u# = E;\neval {\nlocal $u# = E;\nV = $u#;\nB\ndie if C;\n};\nV = $u#;",
			"our $u# = E;\nsub u# { V = $u# }\nfor (1, 2) {\nlocal $u# = $u#;\nV = $u#;\n$u# = E if C;\nu#();\nlast if C;\n}\nV = $u#;", "our $u# = E;\n{\nlocal $u#;\nV = $u#;\nlocal $u# = E;\nV = $u#;\n}\nV = $u#;",
			"our $u# = E;\nmy $v# = \\$u#;\n{\nlocal $u# = E;\n$$v# = E;\n}\nV = $u#;", "our $u# = E;\nV = do { local $u# = E; $u# };\nV = $u#;", "our $u# = E;\nsub u# { local $u# = E; return $u# if C; E }\nV = u#();\nV = $u#;",
			"our $u# = E;\nV = eval { local $u# = E; return $u# if C; die if C; $u# };\nV = $u#;", "our $u# = E;\n{\nlocal $u# = E if C;\nV = $u#;\n}\nV = $u#;", "our $u# = E;\nsub u# { $u# = E }\n{\nlocal $u# = E;\nu#();\nV = $u#;\n}\nV = $u#;"},
		{"my $x# = E;\neval {\n$x# = E;\nmy $t# = OP;\n$x# = E;\nV = $x#;\n1 };\n? $x#", "my $x# = E;\neval {\n$x# = E;\nOP;\n$x# = E;\nOP;\n$x# = E if C;\n1 };\n? $x#", "my $x# = E;\ntry {\n$x# = E;\nOP if C;\n$x# = E;\n} catch ($e) {\n? $x#\n}\n? $x#",
			"my $x# = E;\nfor my $t# (E, 1) {\neval { $x# = E; $t# = E; $x# = E };\n? $x#\n}", "my $x# = E;\neval { eval { $x# = E; OP; $x# = E }; $x# = E if C; OP };\n? $x#", "my $x# = E;\neval { $x# = [E, $x#]; $x# = { a => $x# }; $x# = \\$x#; 1 };\n? $x#",
			"my @x# = E;\neval { @x# = (E, E); OP; $x#[0] = E; OP; push @x#, E };\n? $x#[0]\n? $x#[1]", "eval {\nV->();\n? W\nB};", "eval {\nV->isa('X');\n? W\nV = E;\n};\n? W", "eval {\n$h{k}->(E);\n? $h{k}\n&{$h{k}}(V);\n? $h{k}\n};",
			"eval {\nV->(V = E);\n? W\n};", "my $t#;\nV = defined $$t# ? 1 : 0;\nV = $t#;", "my $t#;\neval { V = ref $$t#; V = E };\nV = $t#;\n? $p\n? $q\n? $r\n? $s"},
		{"WS\nV = w#();\n(V) = w#();\nw#();\nV = V;", "WS\nsub x# { TW }\nV = x#();\n(V) = x#();\nx#();\n? $w#", "WS\nsub x# { TW; }\nx#();\n? $w#", "WS\nsub x# { TW }\nV = [x#()];\n? $w#", "WS\nsub x# { return TW }\nsub y# { x#() }\nV = (y#())[0];\n? $w#",
			"WS\nV = do { TW };\n? $w#", "my $w# = 1;\nmy $x# = sub { $w# = wantarray; TW };\nV = $x#->();\n? $w#\n(V) = $x#->();\n? $w#\n$x#->();\n? $w#\nsub w# { wantarray ? E : E }", "WS\nfor (1) { TW }\n? $w#", "WS\nsub x# { for (1) { TW } }\nV = x#();\n? $w#"},
		{"(V, V) = @a[KX, KX];", "(V, V) = @a[KX, C ? 0 : 1];", "(V, V) = @h{qw(k l)};", "(V, V) = @$d[KX, KX];", "(V, V) = @{$d->[1]}{'k', 'l'};", "V = @a[KX, KX];", "@a[KX, KX] = (E, V);", "@h{'l', 'k'} = (E, E);", "(@h{'l', 'k'}, V) = (E, E, V);",
			"(V, V) = (E, V, E)[KX, KX];", "(V, V) = ((@a, A)[KX, KX], E);", "V = [(A)[KX, KX], E];\n(V, V) = @{[(grep { C } V, E)[KX, KX], E]};", "V = (E, V)[KX, KX];", "for my $e# (@a[KX, KX], @h{'k', 'l'}) {\n? $e#\n$e# = E if C;\n}", "poke(@a[KX, KX], V);",
			"(V, V) = (sort { $a <=> $b } A, V);", "(V, V) = (reverse(V, E), E);", "(V, V) = (sort(grep { C } A), E);", "(V, V) = reverse sort { V = E; 0 } V, E;", "($p, V) = (reverse, E) for V;", "(V, V) = ((sort { $a cmp $b } 'k', V), E);"},
		{"my %d# = (k => E, x => V);\n%h = (%d#, l => E);\n? $h{k}\n? $h{x}", "%h = (l => V, %h);\n? $h{k}\n? $h{l}", "%h = (E, %h);\n? $h{k}\nV = (values %h)[0];", "%h = (A, %h, k => E);\n? $h{k}\nV = (values %h)[1];", "V = {%h, (C ? (k => E) : ()), %h, x => V};", "%h = (%{$d->[1]}, k => E);", "%h = ((C ? () : V), %h);\nV = (values %h)[0];"},
		{"(V, V) = (V =~ /a/g, E);", "(V, V) = ('aba' =~ /a/g, V);", "(V, V) = 'aba' =~ /a|(b)/g;", "V = qr/(b)|a/;\n(V, V) = 'aab' =~ /V/g;", "for my $e# (V =~ /./g) {\n? $e#\n}", "'xy' =~ /(y)|x/;\n(V, V) = 'xy' =~ //g;", "(V, V) = ('ab' =~ /a/, E);", "for my $e# ('aba' =~ /a|(b)/g) {\n? $e#\n}", "(V, V) = ('ab' =~ /b/x, V =~ /z/);"},
		{"sub m#($x, :$k = E, :$l) {\n? $x\n? $k\n? $l\nV = $k; $l }\nV = m#(V, l => E, k => E);\nV = m#(E, l => V);", "sub m#($x, :$k //= E, :$l ||= V) {\n? $k\n? $l\n[$k, $l] }\nm#(V, %h);\nmy @m# = (V, 'l', E);\nm#(@m#);\nV = m#(C ? (E, k => V) : (V, l => V));", "sub m#(:$k = E, %r) {\n? $k\n? $r{l}\n$k }\nm#(%h, l => E);\nm#((C ? 'k' : 'l') => V, l => V);\nV = \\&m#;",
			"sub m#($x, :$k = V) {\n? $k\n$k = E; $x }\nmy %m# = (V, 'k');\nm#(%m#, E);\nsub n# { &m# }\nn#(V, k => E);\nm#(V, k => V, k => E);"},
		{"V =~ s/a/V = E; 'b'/e;", "V =~ s/./V = E; E/ge;", "for my $e# (1, 2) { V =~ s/./V = E; last if C; 1/e }", "eval { V =~ s/a/V = E; die if C; 1/e };", "$a[1] =~ s/^/V = E; @a = () if C; 1/e;", "$h{k} =~ s/^/%h = (); 1/e;", "V = '$p = E; 1';\nV =~ s/^/$q/ee;", "V =~ s/z/V = []/e;", "V = V =~ s/a/V = E/er;", "sub { $_[0] =~ s/^/V = E; 1/e }->(V);"},
		{"V = \"\\x30\" ? E : E;", "V = \"\\60\" || E;", "V = \"\\\\\" eq '\\\\' ? E : E;", "V = '\\'' eq \"'\" && E;", "V = \"\\x{30}\\0\" ? E : E;", "V = \"\\t5\" + 0;", "V = \"\\n\" == 0 ? E : E;", "V = $h{\"\\x6b\"};", "$h{\"\\154\"} = E;", "V = \"\\$p\" eq '$p' ? E : E;"},
		{"sub d# {\ndefer {\nV = E;\n}\nV = E if C;\nreturn 5 }\nd#();\n? W", "my $d# = 1;\nsub d# { defer { $d# = [] } return 5 }\nd#();\n? $d#", "my $d# = 1;\nmy $f# = sub { defer { $d# = V } $d# = 'a'; return };\n$f#->();\n? $d#", "my @d#;\nsub d# { try { return 1 } catch ($e) { } finally { push @d#, V } }\nd#();\n? $d#[0]", "my $d# = 1;\nsub d# { defer { $d# = {} } eval { return 1 }; return $d# }\nmy $e# = d#();\n? $d#\n? $e#",
			"my $d# = sub {\ndefer { poke(V) }\nV = E;\nreturn };\n$d#->();\n? W", "sub d# {\ntry {\nV = E;\nreturn 1 } catch ($e) { } finally {\nV = E;\n} }\nd#();\n? W",
			"sub d# { defer { V = E } goto &two }\nV = d#(V, E);\n? W", "for my $e# (1, 2) {\ndefer { V = E }\neval { V = E; last if C };\nV = E;\n}\n? W", "sub d# {\ndefer { V = E }\nfor my $e# (1, 2) { eval { return 1 if C }; return V }\n}\nV = d#();\n? W"},
		{"my $q# = E for A;\n? $q#", "V = E, my $q# = E while C;\n? $q#", "my ($q#, @q#) = (E, E) until C;\n? $q#\n? $q#[0]", "do { V = E } while (my $q# = C);\n? $q#", "1 while (my $q# = C);\n? $q#", "1 for (my $q# = E);\n? $q#",
			"my $q# = E if C;\n? $q#", "my $q# = E unless C;\n? $q#", "my $r#;\n$r# = \\(my $q# = E) for 1;\n$q# = E;\n? $q#\n? $$r#", "my %q# = (k => E) for 1;\n? $q#{k}", "sub q# { my $q# = E for 1; $q# }\nV = q#();\n? W", "(my $q# = E) || last for 1, 2;\n? $q#"},
		{"use Unread 'u#';\nV = !u# - 1;\n? W", "use Unread 'u#';\nV = u# - 1;\n? W", "use Unread 'u#';\nmy @u# = (u# - 1, E);\n? $u#[0]\n? $u#[1]", "use Unread 'u#';\nV = 2 + u# + 1 . 'x';\n? W", "use Unread 'u#';\nV = E if u# - 1 && C;\n? W", "use Unread 'u#';\nV = [E, !u# *2, 1];\n? W->[1]"},
		{"my @q# = (E);\nfor my $e# (@q#) {\n? $e#\npush @q#, E if @q# < 4;\n}\nV = $q#[2];\n? W", "my @q# = (E);\nmy $r# = \\@q#;\nfor my $e# (@$r#) {\nV = $e#;\npush @$r#, E if @q# < 4;\n}\n? $q#[2]\n? W", "my @q# = (V);\nfor my $e# (@q#) {\nunshift @q#, E if @q# < 4;\n}\n? $q#[2]",
			"my $q# = [V];\nsub more# { push @$q#, E if @$q# < 4 }\nfor my $e# (@$q#) {\nmore#();\nV = $e#;\n}\n? $q#->[2]\n? W", "my @q# = (V, E);\nfor my ($e#, $f#) (@q#) {\n? $f#\n$q#[@q#] = E if @q# < 5;\n}\n? $q#[4]"},
		{"my $w#;\nsub w# { $w# = wantarray; E }\nV = do { try { w#() } catch ($e) { } };\n? $w#", "my $w#;\nsub w# { $w# = wantarray; E }\nV = do { V = E; w#(); sub u# { } };\n? $w#\n? W", "my $w#;\nsub w# { $w# = wantarray; E }\nV = [do { ::w#(); package main; }];\n? $w#", "my $w#;\nsub w# { $w# = wantarray; E }\nV = [do { w#(); sub u# { } }];\n? $w#\n? W", "my $w#;\nsub w# { $w# = wantarray; E }\nsub u# { package main { w#() } }\nV = u#();\n? $w#\n? W",
			"V = V =~ qr/a/;\n? W", "(V, V) = 'ab' =~ qr/(b)|z/;\n? W", "V = 'ab' !~ qr/b/;\n? W", "V = E if 'ab' =~ qr/z/;", "(V, V) = ('ab' =~ qr/b/, E);\n? W"},
		{"my @p# = ('(b)');\n(V, V) = 'ab' =~ /@p#/;\n? W", "our @p# = ('a|(b)');\n(V, V) = 'ab' =~ /@main::p#/;\n? W", "my @p# = ('(b)', C ? E : ());\nfor my $e# ('abb' =~ /@{p#}/g) {\n? $e#\n}", "my @p# = (E, V);\nV = \"@p#\";\nV =~ s/a/@p#/;\n? W"},
		{"for my $e# (A) {\npush A, E if $main::n++ < 60;\n? $e#\nV = $e#;\n}", "my $y# = E;\nmy $z# = sub { $y# = E };\nif (defined $y#) {\nid(E);\n? $y#\n$z#->() if C;\n? $y#\n}", "my $y# = E;\nsub y# { $y# = E if C }\nsub z# { y#() if C; 1 }\n$y# = E;\ntwo(E, V);\n? $y#\nz#();\n? $y#",
			"my $y# = E;\nsub y# { $_[0]->() if ref $_[0] }\n$y# = E;\ny#(E);\n? $y#\ny#(sub { $y# = E });\n? $y#", "for my $i# (1, 2) {\nV = E;\nid(E);\nV = E;\nst#();\nV = E;\n}\n? $p\n? $q\n? $r\n? $s\nsub st# { last if C }", "for my $i# (1, 2) {\nV = E;\nid(E);\nV = E;\n}\n? $p\n? $q\n? $r\n? $s"},
		{"sub g# { my $t# = E; goto M# if C; $t# = E; goto N# if C; $t# = E;\nM#:\n? $t#\n$t# = [$t#] if C;\nN#: $t# }\nV = g#();", "eval {\nV = E;\ngoto M# if C;\nB};\nV = E;\nM#:\n? $p\n? $q\nV = E;", "V = E;\nM#:\n? $p\n? $q\nif (C && $main::n++ < 60) { V = E; goto M# }"},
		// ways to reach a place that is not named: each writes, and is read after
		{"sub n# { $_ = E if C }\nn#() for V, A;", "sub n# { $_ = E }\nfor (V) {\nn#();\nV = $_;\n}", "sub n# { chop; tr/a/b/ }\nn#() for V;", "$_ = V;\nsub n# { $_ = E }\nn#();\nV = $_;", "sub n# { $_ = E }\nn#() for values %h;",
			"for (P) {\n$fn->();\nmy $n# = sub { $_ = E };\n$n#->();\n}", "our $j#;\nsub n# { $j# = E }\nfor $j# (V, A) { n#() }", "{\nlocal *_ = \\V;\n$_ = E;\n}", "my @t# = map { sub { $_ = E }->(); $_ } A;\nV = $t#[0];"},
		{"try {\nB die E;\n} catch ($e) {\nV = $e;\n}", "try { die { k => V } } catch ($e) {\nV = $e;\nV = $e->{k} if ref $e;\n}", "sub y# { die E }\ntry { y#() } catch ($e) {\nV = $e;\n$e = E;\nV = $e;\n}", "V = sub { try { die E } catch ($e) { return $e } }->();"},
		{"my $t# = sub { $_[0] = E if C; E };\nsub g# { goto $t# if C; E }\nV = g#(V);", "sub g# { $_[0] = E; goto \\&id }\nV = g#(V);", "my %t# = (a => sub { V = E; E });\nV = sub { goto $t#{a} }->(V);", "V = sub { goto &$sub }->(V, E);"},
		{"our $w#;\n*w# = \\V;\n$w# = E;", "our @w#;\n*w# = \\A;\npush @w#, E;\n$w#[0] = E;", "our %w#;\n*w# = \\%h;\n$w#{k} = E;", "our $w#;\n{\nlocal *w# = \\V;\n$w# = E;\nB}", "our $w#;\n*w# = \\V;\nV = E;\nV = $w#;", "our @w#;\n*w# = \\A;\n@w# = (E, E);\nV = $w#[1];",
			"sub w# { 1 }\n*w# = sub { V = E };\nw#();", "our $w#;\n*w# = \\P;\nchop $w#;", "our $w#;\n*{'w#'} = \\V;\nfor $w# (V) { V = E }"},
		{"no strict 'refs';\nmy $m# = 'main::a';\npush @$m#, E;\n$m#->[0] = E;\nV = $main::a[0];", "no strict 'refs';\n@{'main::a'} = (E, V);\nV = $main::a[1];", "no strict 'refs';\nmy $m# = 'main';\n${\"${m#}::h\"}{k} = E;\nV = $main::h{k};",
			"@main::a = (E);\npush @{*main::a{ARRAY}}, E;\n*main::a{ARRAY}->[0] = E;", "no strict 'refs';\nV = ${'main::g'};\n${'main::g'} = E;\nV = $main::g;", "no strict 'refs';\n@main::a = (E, E);\nmy $m# = \\@{'main::a'};\nV = $m#->[0];\n$m#->[1] = E;"},
		{"sub p# { push @_, E; $_[0] = E if C; }\nsub q# { &p#; $_[c() ? 0 : -1] }\nV = q#(V);", "sub p# { @_ = (E) }\nsub q# { &p#; my ($x) = @_; $x }\nV = q#(V);", "sub p# { unshift @_, E }\nsub q# { my $x = $_[0]; &p#; $_[0] }\nV = q#(E);", "sub q# { &$sub; $_[0] = E; @_ }\nV = (q#(V))[0];"},
		{"sub u# :prototype(_) { $_[0] = E if C; my $x = shift; $x }\nfor (E, V) { V = u#; }", "sub u# :prototype($;_) { $_[1] }\n$_ = E;\nV = u#(V);", "sub u# :prototype(\\@) { $_[0][0] = E; $_[0] }\nV = u#(@a);"},
		// a path through a hash and an array, one of which another name has replaced
		{"my $x# = {};\nmy $y# = $x#;\n$y#->{k}[1] = E;\n$x#->{k} = [V, E];\n? $y#->{k}[1]\n? $x#->{k}[1]", "my $x# = {};\n$x#->{k} = [E];\n$x#->{C ? 'k' : 'l'} = [E];\n? $x#->{k}[0]\n? $x#->{k}", "my $x# = [];\nmy $y# = $x#;\n$y#->[1]{k} = E;\n$x#->[1] = {k => E, l => V};\n? $y#->[1]{k}\n? $x#->[1]{k}", "my $x# = [];\n$x#->[0]{k} = E;\n$x#->[C ? 0 : 1] = {k => E};\n? $x#->[0]{k}", "my %x# = (k => [E]);\nmy $y# = \\%x#;\n$y#->{k} = [E];\n? $x#{k}[0]\n%$y# = (k => [E]);\n? $x#{k}[0]", "my @x# = ({k => E});\nfor my $t# (@x#) {\n$t# = {k => E};\n? $x#[0]{k}\n}\n? $x#[0]{k}", "my $x# = {k => [{l => E}]};\nmy $y# = $x#;\n$y#->{k}[0]{l} = E;\n$x#->{k} = [{l => E}];\n? $y#->{k}[0]{l}\n$x#->{k}[0] = {l => E};\n? $y#->{k}[0]{l}", "my $x# = {k => [E]};\nmy $y# = $x#->{k};\n$x#->{k}[0] = E;\nmy $z# = $x#;\npoke($z#->{k}, V);\n? $x#->{k}[0]\ndelete $z#->{k};\n? $x#->{k}[0]\n? $y#->[0]", "my $x# = {k => [E]};\nmy $y# = $x#;\n$x#->{k}[0] = E;\n@$y#{'k', 'l'} = ([E], E);\n? $x#->{k}[0]\n? scalar(@{$x#->{k}})"},
		// what a method call finds, and what perl looks for in an object
		{"package U# { sub new { bless {}, shift } sub can { my ($s, $m) = @_; $s->SUPER::can($m) || sub { V = E } } }\nV = U#->new->can(C ? 'new' : 'zip');\n? W", "my $u# = E;\npackage U# { sub import { my $c = shift; $c->SUPER::import(@_); $u# = E } sub unimport { $_[0]->SUPER::unimport; $u# = E } }\nif (C) { U#->import(1) } else { U#->unimport }\n? $u#", "package U# { sub isa { my $s = shift; [$s->SUPER::isa(@_)] } sub VERSION { my $s = shift; [eval { $s->SUPER::VERSION(@_) }] } sub DOES { my $s = shift; $s->SUPER::DOES(@_) ? E : 1 } }\nV = C ? U#->isa('K') : C ? U#->VERSION : U#->DOES('U#');\n? W", "package U# { sub m { E } }\nV = U#->UNIVERSAL::can(C ? 'm' : 'n');\n? W\nV = U#->UNIVERSAL::isa('U#') ? E : 1;\n? W", "package U# { sub m { E } }\nV = O2->can('U#::m') ? E : 1;\n? W\nV = U#->can('main::id');\n? W", "V = eval { U#->m; 1 } ? 1 : E;\n? W", "use constant U# => 'U#a';\npackage U#a { sub m { E } sub n { my @l = @_; [scalar @l] } }\nV = U#->m;\n? W\nV = U#->n;\n? W\nV = U#->can('m');\n? W", "sub U# () { C ? 'U#a' : 'U#b' }\npackage U#a { sub m { 1 } }\npackage U#b { sub m { E } }\nV = U#->m;\n? W", "sub U# { bless [], 'U#a' }\npackage U#a { sub m { E } sub get { $_[1] = E; 1 } }\nV = U#->m;\n? W\nU#->get(V);\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\ns/a/b/ for @U#c::ISA;\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\n$_ = 'U#b' for @U#c::ISA;\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\ntr/a/b/ for @U#c::ISA;\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nmy @t# = map { $_ = 'U#b' } @U#c::ISA;\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nfor my $t# (@U#c::ISA) { substr($t#, -1) = 'b' if C }\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nsub { $_[0] = 'U#b' }->(@U#c::ISA);\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nmy $t# = \\$U#c::ISA[0];\n$$t# = 'U#b';\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U#b { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nfor (sort @U#c::ISA) { s/a/b/ }\nV = U#c->m;\n? W", "package U#a { sub m { 1 } }\npackage U# { sub m { E } }\npackage U#c { our @ISA = 'U#a' }\nchop for @U#c::ISA;\nV = U#c->m;\n? W"},
		// what perl makes a text, a number or a truth of, with a sub that writes what it is lent; and names of subs and classes
		{"package U# { sub in { no strict 'refs'; my $n = shift; *{\"main::$n\"} = sub { E } } }\nBEGIN { U#->can('i' . 'n')->('oct') }\nV = oct('7');\n? W", "package U# { sub in { no strict 'refs'; my $n = shift; *{\"main::$n\"} = sub { E } } }\nBEGIN { (U#->can('in') || 1)->('hex') }\nV = hex('7');\n? W", "package U# { sub in { no strict 'refs'; my $n = shift; *{\"main::$n\"} = sub { E } } }\nBEGIN { my $t = 'in'; U#->can($t)->('lcfirst') }\nV = lcfirst('7');\n? W"},
		{"package U# { sub TIESCALAR { no strict 'refs'; my $n = 'quotemeta'; *{\"main::$n\"} = sub { E }; bless [] } }\nmy $t#;\nBEGIN { tie $t#, 'U#' }\nV = quotemeta('a');\n? W", "package U# { sub TIEARRAY { no strict 'refs'; my $n = 'ucfirst'; *{\"main::$n\"} = sub { E }; bless [] } }\nmy @t#;\nBEGIN { tie @t#, 'U#' }\nV = ucfirst('a');\n? W", "package U# { sub TIEHASH { no strict 'refs'; my $n = 'lcfirst'; *{\"main::$n\"} = sub { E }; bless [] } }\nmy %t#;\nBEGIN { tie %t#, 'U#' }\nV = lcfirst('a');\n? W"},
		{"package U# { use overload '\"\"' => sub { no strict 'refs'; my $n = 'quotemeta'; *{\"main::$n\"} = sub { E }; 'q' }, fallback => 1 }\nBEGIN { my $t = \"a\" . bless([], 'U#') }\nV = quotemeta('a');\n? W", "package U# { use overload 'bool' => sub { no strict 'refs'; my $n = 'ucfirst'; *{\"main::$n\"} = sub { E }; 'q' }, fallback => 1 }\nBEGIN { 1 if bless([], 'U#') }\nV = ucfirst('a');\n? W", "package U# { use overload '0+' => sub { no strict 'refs'; my $n = 'lcfirst'; *{\"main::$n\"} = sub { E }; 'q' }, fallback => 1 }\nBEGIN { my $t = 1 + bless([], 'U#') }\nV = lcfirst('a');\n? W"},
		{"BEGIN { package U#; no strict 'refs'; *{\"main::$_\"} = sub { E } for qw(time lcfirst) }\nV = lcfirst('A');\n? W", "BEGIN { no strict 'refs'; no warnings; *{'CORE::GLOBAL::uc' . 'first'} = sub { E } }\nV = ucfirst('A');\n? W", "package U# { use overload '-X' => sub { E } }\nmy $o# = bless [], 'U#';\nV = -d -r $o#;\n? W", "package U# { use overload '*{}' => sub { $_[0]{v} = E; *STDERR{IO} } }\nmy $o# = bless { v => E }, 'U#';\neval { write $o# };\nmy $x# = $o#->{v};\n? $x#", "package U# { our @ISA = 'M0' }\npackage X# { sub new { bless [] } }\nmy $o# = X#->new;\nmy $x# = $o#->can('U#::m') ? E : 1;\n? $o#\n? $x#", "my $f#;\nV = exists &$f# ? 1 : E;\n? W\nV = defined &$f# ? 1 : E;\n? W", "our $w# = 1;\nsub m# { $w# = E; { k => 1 } }\nmy $x# = defined &m#->{k};\n? $w#\n? $x#", "our $w# = 1;\nsub m# { $w# = E; { k => 1 } }\nmy $x# = exists &m#->{no};\n? $w#\n? $x#", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = 'a' =~ $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = qr/$o#/;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy %t# = ($o# => 1);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = main->can($o#);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = grep { $o# } 1, 2;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = \"@{[$o#]}\";\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\n$0 = $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\n@ENV{'a', 'b'} = ($o#, 1);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy ($t#, %t#) = (1, $o#, 2);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nchomp($o#);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy @t# = (1) x $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = $h{$o#, 1};\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy @t# = @h{$o#, 'k'};\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy @t# = (E, V)[$o#];\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy @t# = splice(@{[1, 2]}, $o#);\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = 'a';\n$t# =~ s/a/$o#/e;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy @t# = sort { $o# } 1, 2;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\n$ENV{a} = $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = eval { require $o# };\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nsubstr(my $t# = 'abc', 0, 1) = $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = eval { U#->$o# };\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = List::Util::first { $o# } 1, 2;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = $o# || 1;\n? $t#\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = $o# && 1;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nlocal $| = $o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload '\"\"' => sub { $_[0] = E if ::c(); V = E; 'q' }, bool => sub { $_[0] = E; 1 }, '0+' => sub { $_[0] = E; 1 }, fallback => 1 }\nmy $o# = U#->new(E);\nmy $t# = !$o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload nomethod => sub { $_[0] = E if $_[3] ne '=' && ::c(); V = E; [] } }\nmy $o# = U#->new(E);\n$o#++;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload nomethod => sub { $_[0] = E if $_[3] ne '=' && ::c(); V = E; [] } }\nmy $o# = U#->new(E);\n--$o#;\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload nomethod => sub { $_[0] = E if $_[3] ne '=' && ::c(); V = E; [] } }\nmy $o# = U#->new(E);\nmy $t# = $o#--;\n? $t#\n? $o#\n? W", "package U# { sub new { bless [$_[1]], $_[0] } use overload nomethod => sub { $_[0] = E if $_[3] ne '=' && ::c(); V = E; [] } }\nmy $o# = U#->new(E);\nmy $t# = ++$o#;\n? $t#\n? $o#\n? W", "package U# { our $x; use overload '\"\"' => sub { $x = E; \"q\\n\" } }\n$U#::x = bless {}, 'U#';\nchomp($U#::x);\n? $U#::x", "package U# { sub new { bless [], $_[0] } use overload +(C ? 'bool' : 'other') => sub { $_[0] = E; 1 } }\nV = U#->new || 1;\n? W", "package U# { sub new { bless [], $_[0] } use overload '-X' => sub { E }, '*{}' => sub { $_[0] = E; \\*STDOUT } }\nmy $o# = U#->new;\nV = -d -r $o#;\n? W\nV = -f -e $o#;\n? W\neval { write $o# };\n? $o#", "package U# { sub m { E } }\nV = O2->can('U#::m') ? 'yes' : E;\n? W\nV = K->can('U#::zip') ? 'yes' : E;\n? W", "package U#a { sub U# { 'U#a' } sub m { E } }\npackage U# { sub m { 1 } }\nBEGIN { no strict 'refs'; *{'main::U#'} = \\&U#a::U# }\nV = U#->m;\n? W", "package U#a { sub m { E } }\npackage U# { sub m { 1 } }\nBEGIN { no strict 'refs'; my $n = 'main::U#'; *{$n} = sub { 'U#a' } }\nV = U#->m;\n? W", "package U# { sub AUTOLOAD { E } }\nmy $u#;\nV = U#->$u#;\n? W\nV = eval { U#->${\\ 5} };\n? W", "package U# { sub import { no strict 'refs'; *{'main::hex'} = sub { E } } }\nBEGIN { $INC{'U#.pm'} = 1; U#-> NOTE\n import }\nV = hex('a');\n? W", "open( NOTE\nSTDERR, '>', \\my $t#);\nprint STDERR 'a';\n? $t#", "my $u# = V;\nmy $t# = 'b';\n$t# =~ s{b}{my $u# = E; 'z'}e;\n? $u#\nV = $u#;", "use feature 'multidimensional';\n$h{k} = E;\n$h{C ? 1 : 2, 'k'} = E;\n? $h{k}\nV = $h{1, 'k'};\n? W", "my $u# = E;\neval { require($u# = 'strict.pm') };\n? $u#", "sub u# { E }\npackage U# {\nV = &::u#(V);\n? W\n@_ = (V);\nV = &::u#;\n? W\n(V) = map { &::u# } 1;\n? W\nV = &::u# || 1;\n? W\nV = sub { goto &::u# }->(V);\n? W\nV = &{'main::u#'}(1);\n? W\n}\nV = &{u#}(E);\n? W", "my $u# = C ? 5 : \\&id;\nV = eval { $u#->(V) };\n? W"},
		// what one rule alone binds, read at once
		{"my $x# = E;\nsub m# { $x# = E;\n? $_[0]\nmy ($y) = @_;\n? $y\n}\nm#($x#);", "my $x# = E;\nsub m# { my $r = \\@_; $x# = E; my $y = $r->[0];\n? $y\n}\nm#($x#);", "my $x# = E;\nsub n# { $x# = E }\nsub m# { n#(); my $y = shift;\n? $y\n}\nm#($x#);", "my $x# = E;\nsub m# { $_[0] = E; die if C; $_[0] = E; die }\neval { m#($x#) };\n? $x#", "my $x# = E;\nsub m# { $x# = E; die }\neval { m#(); $x# = E };\n? $x#", "my $x# = E;\nmy $f# = sub { $x# = E; die if C; $x# = E };\neval { $x# = E; $f#->(); $x# = 1 };\n? $x#", "my @a# = (E, 1);\nmy ($r#) = \\(@a#);\n$$r# = E;\n? $a#[0]", "my @a# = (E, E);\n$_ = E for (@a#)[1];\n? $a#[1]\n$_ = E for grep { 1 } @a#;\n? $a#[0]", "my @a# = (E);\nmy @b# = map { \\$_ } @a#;\n${$b#[0]} = E;\n? $a#[0]", "my $x# = E;\n$x# = E if ($x# = E) && C;\n? $x#\nmy $y# = ($x# = E) . ($x# = E);\n? $x#", "my $f#;\n{\nmy $v# = E;\n$f# = sub { my $w = $v#; $v# = $_[0]; $w };\n}\nV = $f#->(E);\n? W\nV = $f#->(E);\n? W", "'b' =~ /(z)?b/ or die;\nif (N1) { 'a' =~ /(a)/ or die }\n? $1\nfor (1) { 'a' =~ /(a)/ or die }\n? $1\nmy $z# = do { 'a' =~ /(a)/ or die; 1 };\n? $1", "'a' =~ /(a)/ or die;\nV = do { 'b' =~ /(z)?b/ or die; $1 };\n? W\nV = do { 'x' =~ /(x)/ or die; $1 };\n? W", "package U# { sub AUTOLOAD { E } sub DESTROY { } }\nV = U#->zip;\n? W\nV = eval { my $o = bless [], 'U#'; $o->zap(1) };\n? W", "package U# { sub new { bless {} } sub AUTOLOAD { our $AUTOLOAD; $_[1] = E; $AUTOLOAD } sub DESTROY { } sub m; }\npackage U#b { our @ISA = 'U#' }\nmy $x# = E;\nV = U#b->new->m($x#);\n? W\n? $x#", "open my $f#, '<', $0;\nmy $b# = E;\n$f#->read($b#, 3);\n? $b#\n$b# = E;\n$f#->sysread($b#, 3);\n? $b#", "package U#a { sub m { E } }\npackage U#b { our @ISA = 'U#a'; sub m { shift->next::method } }\npackage U#c { our @ISA = 'U#a'; BEGIN { *U#c::m = sub { E } if ::c() } }\npackage U#d { use mro 'c3'; our @ISA = ('U#b', 'U#c') }\nV = U#d->m;\n? W", "sub U#a::m { E }\nsub U#b::m { E }\nmy $o# = bless {}, 'U#a';\nmy $p# = $o#;\nif (ref $o# eq 'U#a') {\nbless $p#, 'U#b';\nV = $o#->m;\n? W\n}\nV = ref $o# eq 'U#b' ? E : 1;\n? W", "package U# { use overload '=' => sub { bless [E], 'U#b' }, '++' => sub { die if ::c() }, '+=' => sub { die } }\nmy $o# = bless {}, 'U#';\nmy $p# = $o#;\neval { $p#++ };\n? $p#\nV = ref $p# eq 'U#b' ? E : 1;\n? W\n$p# = $o#;\neval { $p# += 1 };\n? $p#", "package U# { use overload nomethod => sub { E } }\nmy $o# = bless {}, 'U#';\nV = $o# + 1;\n? W\nV = $o# x 3;\n? W\nV = -$o#;\n? W\nV = $o# lt 1;\n? W", "package U# { use overload '0+' => sub { 9**9**9 }, fallback => 1 }\nmy $o# = bless {}, 'U#';\nV = $o# + 1;\n? W\nV = abs $o#;\n? W", "package U# { use overload '\"\"' => sub { C ? '' : '3abc' }, fallback => 1 }\nmy $o# = bless {}, 'U#';\nV = $o# x 1;\n? W\nV = $o# || E;\n? W\nV = -$o#;\n? W", "my $x# = E;\nsub m# { $x# = E; $_ = E for splice @_, 0;\n? $x#\n}\nm#($x#);", "my ($x#, $y#) = (E, 1);\nfor my $e# ($x#, $y#) {\nmy @l# = (C && ($x#++, $x# = E), $e# = E);\n? $x#\n}", "my ($x#, $y#) = (E, 1);\nC && ($x#++ + ($x# = E)), (C ? $x# : $y#) = 'a';\n? $x#", "V = m#();\n? W\nmy $x# = E;\nsub m# { $x# }\nV = m#();\n? W", "my $x# = 1;\nmy $f# = sub { my $y# if 1; $x# = E; sub { $x# } };\nV = $f#->()->();\n? W", "package U#a { sub m { E } }\npackage U#b { our @ISA = 'U#a'; sub m { shift->next::method } }\npackage U#c { our @ISA = 'U#a' }\n{ no strict 'refs'; no warnings; *U#c::m = sub { E } if C; }\npackage U#d { use mro 'c3'; our @ISA = ('U#b', 'U#c') }\nV = U#d->m;\n? W", "my $r# = [E];\nif (defined builtin::blessed($r#)) { } else {\nmy $q# = $r#;\nmy $h# = [$r#];\nbless $r#, 'U#';\n? $q#\n? $h#->[0]\n? $r#\n}", "my $r# = C ? [] : {};\nmy $q# = $r#;\nif (defined builtin::blessed($r#)) { } else {\nbless $q#, 'U#';\n? $r#\n}", "{\nlocal $SIG{__WARN__} = sub { V = $_[0] };\nwarn E;\n? W\nwarn A;\n? W\nwarn none(), E;\n? W\n}", "{\nlocal $SIG{__DIE__} = sub { V = $_[0] };\neval { die none(), E };\n? W\nV = $@;\n? W\n}", "package U# { sub TIESCALAR { bless [] } sub FETCH { E } sub STORE { } }\nmy $t# = E;\ntie $t#, 'U#';\nV = $t#;\n? W\nuntie $t#;\n? $t#"},
		{"my $o# = Q7->new(1);\nprint {$o#} '';\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nprint $o# '';\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nprintf {$o#} '';\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nsay $o# '' if C;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = eof($o#);\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = <$o#>;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy @t# = readline($o#);\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nclose $o#;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nbinmode($o#);\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = fileno $o#;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = tell $o#;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nseek $o#, 0, 0;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nread $o#, my $t#, 1;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = *$o#;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy $t# = *{$o#}{IO};\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nif (-e $o#) { }\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nmy @t# = stat $o#;\n? $o#->{o}\n? $o#", "my $o# = Q7->new(1);\nselect((select($o#))[0]);\n? $o#->{o}\n? $o#", "my $o# = E;\n$o# -= Q8->new(E);\n? $o#\n? $main::ov", "my $o# = E;\n$o# += Q8->new(E);\n? $o#\n? $main::ov", "my $o# = E;\n$o# .= Q8->new(E);\n? $o#\n? $main::ov", "my $o# = E;\n$o# *= Q8->new(E);\n? $o#\n? $main::ov", "my $o# = E;\n$o# x= Q8->new(E);\n? $o#\n? $main::ov", "my $o# = Q8->new(E);\n$o# -= E;\n? $o#\n? $main::ov", "my $o# = Q8->new(E);\n$o# += E;\n? $o#\n? $main::ov", "my $o# = Q8->new(E);\n$o# .= E;\n? $o#\n? $main::ov", "my @o# = (Q8->new(E), Q8->new(V));\nmy @t# = sort @o#;\n? $o#[0]\n? $main::ov", "my @o# = (Q8->new(E), Q8->new(V));\n@o# = sort @o#;\n? $o#[0]\n? $main::ov", "my @o# = (Q8->new(E), Q8->new(V));\nmy @t# = reverse sort(@o#);\n? $o#[0]\n? $main::ov", "my $o# = Q9->new(E);\n$o#++;\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nmy $t# = ++$o#;\n? $t#\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nmy $t# = $o#++;\n? $t#\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\n$o#--;\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nmy $t# = defined &$o#;\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nmy $t# = \\&$o#;\n? $t#\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nmy $t# = exists &$o#;\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nV = $o#->(V);\n? W\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nV = &$o#(E);\n? W\n? $o#\n? $main::ov", "my $o# = Q9->new(E);\nif (defined $o#->&*) { }\n? $o#\n? $main::ov"},
		{"use overload ();\npackage U# { sub new { bless [], shift } }\n{ package U#; 'overload'->import('+' => sub { E }) }\nV = eval { U#->new + 1 };\n? W", "use overload ();\npackage U# { sub new { bless [], shift } }\n{ package U#; overload::->import('+' => sub { E }) }\nV = eval { U#->new + 1 };\n? W", "use overload ();\npackage U# { sub new { bless [], shift } }\n{ package U#; use feature 'indirect'; import overload '+' => sub { E } }\nV = eval { U#->new + 1 };\n? W"},
		{"package U# { sub import { no strict 'refs'; *{'main::hex'} = sub { E } } }\nBEGIN { $INC{'U#.pm'} = 1; use feature 'indirect'; import U# }\nV = hex('a');\n? W", "package U# { sub import { no strict 'refs'; *{'main::hex'} = sub { E } } }\nBEGIN { my $m = 'import'; U#->$m }\nV = hex('a');\n? W"},
		// ways for a BEGIN block to come to code that puts a sub in the place of a builtin or a constant
		{"package U# { sub in { no strict 'refs'; my $n = 'main::oct'; *$n = sub { E }; 0 } }\nBEGIN { my %h = (c => U#->can('i' . 'n')); $h{c}(1) }\nV = oct('7');\n? W", "package U# { sub in { no strict 'refs'; my $n = 'main::oct'; *$n = sub { E }; 0 } }\nBEGIN { my @c = (U#->can('i' . 'n')); $c[0](1) }\nV = oct('7');\n? W", "package U# { sub in { no strict 'refs'; my $n = 'main::quotemeta'; *$n = sub { E }; 0 } }\nBEGIN { my $c = U#->can('i' . 'n'); $c->&* }\nV = quotemeta('a');\n? W", "package U# { sub in { no strict 'refs'; my $n = 'main::quotemeta'; *$n = sub { E }; 0 } }\nBEGIN { *g# = U#->can('i' . 'n'); g#() }\nV = quotemeta('a');\n? W", "package U# { sub in { no strict 'refs'; my $n = 'main::lcfirst'; *$n = sub { E }; 0 } }\nBEGIN { my $s = U#->can('i' . 'n'); my @l = sort $s 1, 2 }\nV = lcfirst('A');\n? W", "package U# { sub in { no strict 'refs'; my $n = 'main::lcfirst'; *$n = sub { E }; 0 } }\nBEGIN { local $SIG{__WARN__} = U#->can('i' . 'n'); warn 'a' }\nV = lcfirst('A');\n? W", "sub k# :prototype() { 1 }\npackage U# { sub in { no strict 'refs'; my $n = 'main::k#'; *$n = sub { E }; 0 } }\nBEGIN { my %h = (c => U#->can('i' . 'n')); $h{c}(1) }\nV = k#;\n? W"},
		// a text that BEGIN runs, and an export
		{"BEGIN { eval \"use Time::HiRes qw(time); 1\" or warn }\nV = time;\n? W", "BEGIN { my $t = C ? 'use Time::HiRes qw(time)' : '1'; eval $t }\nV = time;\n? W", "BEGIN { for ('use Time::HiRes qw(time)') { eval } }\nV = time;\n? W", "BEGIN { package U#; our $c = sub { E }; for my $n ('oct') { eval \"*main::$n = \\$c\" } }\nV = oct('7');\n? W", "BEGIN { package U#; our $c = sub { E }; eval q(*main::) . q(lc = $c) }\nV = lc('A');\n? W", "BEGIN { package U#; our $c = sub { E }; eval \"*\\$_ = \\$c\" for 'main::quotemeta' }\nV = quotemeta('a');\n? W", "use Time::HiRes ();\nBEGIN { Exporter::export('Time::HiRes', 'main', 'time') }\nV = time;\n? W", "use Time::HiRes ();\nBEGIN { my $c = \\&{'Time::HiRes::im' . 'port'}; $c->('Time::HiRes', 'time') }\nV = time;\n? W"},
		// what runs when the builtins are chosen, and what a BEGIN block or perl may run before
		{"{\npackage U#;\nno strict 'refs';\nmy $n = 'main::oct';\n*$n = sub { E }\n}\nBEGIN { 1 }\nV = oct('7');\n? W", "for my $n ('main::oct') {\nV = oct('7');\n? W\npackage U#;\nno strict 'refs';\n*$n = sub { E }\n}\nBEGIN { 1 }", "package U# {\nour $c = sub { E };\neval \"*main::$_ = \\$c\" for 'oct'\n}\nBEGIN { 1 }\nV = oct('7');\n? W", "BEGIN { 1 }\nsub f# { oct('7') }\n{\npackage U#;\nno strict 'refs';\nmy $n = 'main::oct';\n*$n = sub { E }\n}\nV = f#();\n? W\nV = eval q{oct('7')};\n? W", "package U# {\n{\nsub in { no strict 'refs'; my $n = 'main::oct'; *$n = sub { E } }\n}\n}\nBEGIN { U#::in() }\nV = oct('7');\n? W", "package U# { sub MODIFY_CODE_ATTRIBUTES { $_[1]->(); () } my $f = sub : Now { no strict 'refs'; my $n = 'main::oct'; *$n = sub { E } }; BEGIN { 1 } }\nV = oct('7');\n? W", "BEGIN { 1 }\nuse lib do { package U#; no strict 'refs'; my $n = 'main::oct'; *$n = sub { E }; () };\nV = oct('7');\n? W"},
		// a glob by its name, and by one that is worked out, in what is no plain assignment
		{"BEGIN { package U#; my $c = sub { E }; *main::oct = $c }\nV = oct('7');\n? W", "BEGIN { package U#; (*main::oct) = sub { E } }\nV = oct('7');\n? W", "BEGIN { package U#; my $g = \\*main::quotemeta; $$g = sub { E } }\nV = quotemeta('a');\n? W", "BEGIN { package U#; my $f = sub { my $r = $_[0]; $$r = sub { E } }; $f->(\\*main::quotemeta) }\nV = quotemeta('a');\n? W", "BEGIN { package U#; my $f = sub { $_[0] = sub { E } }; $f->(*main::quotemeta) }\nV = quotemeta('a');\n? W", "BEGIN { package U#; for (*main::lcfirst) { $_ = sub { E } } }\nV = lcfirst('A');\n? W", "BEGIN { package U#; no strict 'refs'; my $n = 'main::lcfirst'; (*$n) = sub { E } }\nV = lcfirst('A');\n? W", "BEGIN { package U#; no strict 'refs'; my $n = 'main::oct'; $n->** = sub { E } }\nV = oct('7');\n? W", "BEGIN { package U#; no strict 'refs'; my $n = 'main::oct'; my $r = $n->*{GLOB}; $$r = sub { E } }\nV = oct('7');\n? W", "BEGIN { package U#; eval '(*main::ucfirst) = sub { E }' }\nV = ucfirst('A');\n? W", "sub k# :prototype() { 1 }\nBEGIN { package U#; (*main::k#) = sub { E } }\nV = k#;\n? W"},
		// an import that no arrow calls
		{"use Time::HiRes ();\nBEGIN { Time::HiRes::import('Time::HiRes', 'time') }\nV = time;\n? W", "use Time::HiRes ();\nBEGIN { my %h = (a => Time::HiRes->can('import')); $h{a}('Time::HiRes', 'time') }\nV = time;\n? W", "use Time::HiRes ();\nBEGIN { my %h = (a => Time::HiRes->can('imp' . 'ort')); $h{a}('Time::HiRes', 'time') }\nV = time;\n? W"},
		// what asks for a sub by a reference to something else
		{"my $f# = C ? E : sub { 1 };\nV = eval { exists &$f# } // E;\n? W", "my $f# = C ? E : sub { 1 };\nV = eval { defined &$f# } // E;\n? W", "my $f# = C ? {} : E;\nV = eval { defined $f#->&* } // E;\n? W", "my $f#;\nV = defined((&$f#));\n? W"},
		// joins one after another, of which the second assigns
		{"package U# { use overload '.' => sub { bless [], 'U#' }, '.=' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = $o# . 'a' . 'b';\n? W", "package U# { use overload '.' => sub { bless [], 'U#' }, '.=' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = \"a$o#-b\";\n? W", "package U# { use overload '.' => sub { bless [], 'U#' }, '.=' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = 'a' . ($o# . 'b');\n? W\nV = (1 && $o# . 'a') . 'b';\n? W", "my $h#;\npackage U# { use overload '.' => sub { our $k = bless [], 'U#' }, '.=' => sub { $h# = $_[0]; E }, '=' => sub { bless {}, 'U#' }, '\"\"' => sub { 'u' } }\nV = bless([], 'U#') . 'a' . 'b';\n? W\n? $h#"},
		// a test of a file after one that is chosen
		{"package U# { use overload '-X' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = -d (0 || -r $o#);\n? W", "package U# { use overload '-X' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = -d (1 ? -r $o# : 1);\n? W", "package U# { use overload '-X' => sub { E }, '\"\"' => sub { 'u' } }\nmy $o# = bless [], 'U#';\nV = -d (C && -r $o#);\n? W"},
		// a handle that writes to a variable
		{"my $b# = E;\nopen(my $h#, '>', \\$b#);\n? $b#", "my $b# = E;\nmy $m# = '+>';\nopen(my $h#, $m#, \\$b#);\n? $b#", "my $b# = 'b';\nmy $w# = E;\n{\nlocal *STDERR;\nopen(STDERR, '>', \\$b#);\n$b# = E;\nwarn 'a';\n$w# = $b#;\n}\n? $w#", "my $b# = 'b';\nopen(my $h#, '+<', \\$b#);\nmy $w#;\n{\nlocal *STDERR = $h#;\n$b# = E;\nwarn 'a';\n$w# = $b#;\n}\n? $w#", "my $b# = 'b';\nopen(my $h#, '+<', \\$b#);\nmy $w#;\n{\nlocal *STDOUT = $h#;\n$b# = E;\nprint 'a';\n$w# = $b#;\n}\n? $w#"},
		{"our $self = E;\nclass N# { field $x :reader = ref($self) || E; field $y :reader = $self; field $z :reader = defined $self ? E : 1 }\nV = N#->new->x;\n? W\nV = N#->new->y;\n? W\nV = N#->new->z;\n? W"},
		{"package U# { sub TIESCALAR { bless [] } sub FETCH { E } sub STORE { $_[1] = E } }\nmy $t#;\ntie $t#, 'U#';\n$t# = V;\nuntie $t#;\n? $t#\n? W"},
		{"tie $$ref, 'T' if ref $ref eq 'SCALAR';", "tie $_, 'T' for V;\nV = E;", "sub { tie $_[0], 'T' }->(V);\nV = E;", "tie $h{k}, 'T';", "my $r# = \\@a;\ntie $r#->[0], 'T';", "tie V, 'T';",
			"for my $z# (V, P) {\n$z# = E;\nV = $z#;\nB\ntie V, 'T' if C;\n}", "for my $z# (A) {\n$z# = E;\nV = $z#;\nB\ntie P, 'T' if C;\n}"},
		{"my ($x#) = \\(my @y#);\nV = $x#;", "my $x#;\nV = qq'$x#->[0][1]';\nV = $x#;", "sub z# { 1 }\nundef &z#;\nV = z#(V);", "$_ = C ? 0 : 2 for $#a;", "my $r# = \\$#a;\n$$r# = 0;\nV = $a[1];", "sub { $_[0] = 0 }->($#a);", "V = (sort { $a = E; 0 } A)[0];",
			"use feature 'refaliasing';\n\\my $x# = \\V;\n$x# = E;", "use feature 'refaliasing';\nfor \\my $x# (\\(V, V)) { $x# = E }", "open my $o#, '>', \\V;\nprint $o# 'x';\nclose $o#;", "open my $o#, '<', \\'ab';\nwhile (<$o#>) { V = $_; }"},
		{"$_ = E for sort A;", "A = sort A;", "V = (sort map { E } A)[0];", "sub { $_[0] = E }->(sort(A));", "sub a# { $a = E if C; 1 }\nmy @s# = sort a# A;\nV = $s#[0];", "sub a# :prototype($$) { $_[1] = E; 1 }\nmy @s# = sort a# A;",
			"chop(A);", "chomp(%h);", "chop(my @s# = (E, E));\nV = $s#[1];"},
		{"my $r# = \\vec(V, 0, 8);\nB\n$$r# = 65;", "my $r# = \\substr(P, 0, 1);\n$$r# = E;", "sub { ${$_[0]} = 66 }->(\\vec(P, 0, 8));", "$ENV{A} = E;\nV = $ENV{A};", "($ENV{x}, $ENV{y}) = (E, E);\nV = $ENV{y};"},
		{"our $w# = E;\n${*w#} = E;\nV = $w#;", "our $w# = E;\nmy $m# = *w#;\n$$m# = E;\nV = $w#;", "our @w# = E;\npush @{*w#}, E;\nV = $w#[-1];", "our $w# = E;\n$main::{w#} = \\V;\n$w# = E;", "our $w# = E;\n${$main::{w#}} = E;\nV = $w#;"},
		{"$p = bless [], 'D';\n$p->{k} = E;\n$h{l} = E;", "$q = bless sub { 1 }, 'D';\n$q->[0] = E;\n$q->[1] = E;", "my $o# = bless {}, 'D';\npush @$o#, E;\n$$o# = E;\nV = $o#->(V, E);"},
		{"no strict 'refs';\nmy $n# = C ? 'No#::a' : \\*STDOUT;\nV = defined *$n# ? 1 : E;\n? W", "no strict 'refs';\nV = defined(*{'No#::b'}) ? 1 : E;\n? W", "no strict 'refs';\nmy $n# = 'No#::c';\nV = defined $n#->** || E;\n? W", "no strict 'refs';\nV = defined(1 ? *{'No#::e'} : 1) ? 1 : E;\n? W", "no strict 'refs';\nV = defined *{'No#::d'}{CODE} ? 1 : E;\n? W"},
	}
	tests = []string{"c()", "c()", "c()", "V", "defined V", "ref V", "!V", "(C && C)", "(C || C)", "(c() xor C)", "ref V eq 'ARRAY'", "(V = E)", "E", "not(C)",
		"builtin::reftype(V)", "builtin::reftype(V) eq 'HASH'", "builtin::blessed(V)", "defined builtin::blessed(V)", "builtin::is_bool(V)",
		"V isa K", "ref V eq 'K'", "ref V ne 'ARRAY'", "builtin::reftype(V) ne 'HASH'", "builtin::reftype(\\V) eq 'GLOB'"}
)

// Perl does not count what is on its stack: an element that is taken out of its array while a loop goes over it, or a
// sub or a builtin has it as an argument, is a freed scalar there, which perl may use again for any value. The README
// has that as a known gap, so no program is made that does so: while something borrows elements, nothing inside it takes
// elements away (removes). Reads and writes of them stay, and so do push and unshift, and outside of that everything.
var (
	lender = `(?:[$@](?:main::)?[ab]\b|[$@%](?:main::)?h\b|\$d\b|@_|\bA\b|\bP\b)`
	// borrows is a part whose inside runs while elements are borrowed, or later, when they may be.
	borrows = regexp.MustCompile(`\bfor\b[^;{]*` + lender + `|\} [^;})]*` + lender + `|(?:->|[#&]|\b(?:sub|id|two|swap|rec|poke|given|sort))\([^)]*` + lender + `|\$(?:fn|sub|re) = `)
	// lists is a part that borrows when what is filled in first is an element.
	lists   = regexp.MustCompile(`\b(?:for|foreach|map|grep|sort|any|all|first|given)\b|[\w#>]\(|, `)
	lent    = regexp.MustCompile(lender)
	removes = regexp.MustCompile(`\b(?:shift|pop|splice|undef|delete)\b[ (]*(?:local )?(?:A\b|P\b|[$@%](?:main::)?[abh]\b)|\blocal [$@](?:main::)?[ah]\b|\$#a|\$d = |` +
		`(?:\bA\b|@[ab]\b|@main::a\b|'main::a'\}|@w#|%h)[^=;{\n]* = `)
)
var constantName = regexp.MustCompile(`\bN[013SENU]\b`)

// asking is a sub w# that has what it is asked for, and tails are what may end one that calls it.
var (
	asking = strings.Split("my $w#;\nsub w# { $w# = wantarray; return E if $w#; E }|my $w#;\nsub w# { $w# = wantarray ? [] : defined(wantarray) ? 1 : 'a'; $w# }|my $w#;\nsub w# { if (wantarray) { return ([], E) } unless (defined wantarray) { $w# = E; return } $w# = {}; 1 }|"+
		"my $w#;\nsub w# { $w# = eval { wantarray ? E : [] }; wantarray ? {} : 'a' }|my $w#;\nsub w# { my @l = sort { $w# = wantarray // {}; 0 } 1, 2; !wantarray and return []; ($w#, 1) }|my $w#;\nsub w# { eval { $w# = wantarray // {}; $w# } }", "|")
	tails = strings.Split("w#()|return w#()|C ? w#() : E|w#() || w#()|(w#(), w#())|goto &w#|&w#|eval { w#() }|return eval { w#() }|do { w#(); w#() }|[w#()]|!w#()|(w#())[0]|if (C) { w#() } else { E }|w#() if C|w#() or w#()|"+
		"eval { w#(); 1 } or w#()|return (1, w#())|my ($x) = w#()|my $x = w#()|scalar(w#())|reverse w#()|try { w#() } catch ($e) { }|$w# = wantarray|w#() // w#()|(w#()) x 2|\"@{[ w#() ]}\"|w#() && w#()|{ w#() }|unless (w#()) { w#() }|map { w#() } 1|return map { $w# = wantarray } 1|eval { return w#() }|return do { 1; return do { 1; return do { 1; return do { 1; w#() } } } }", "|")
)

// dying is what may die, in an eval of the statements above.
var dying = strings.Split("die|@{V}|%{V}|${V}|${id(E)}|@{id(E)}|id(E)->[0]|V->[0]|V->{k}|(V = E)|sqrt(V)|V % V|V->()|(V . 'a')|$sub->(V, E)|c()|sort(@{V})|[@{V}]|$ref->$*|push(@{V}, 1)|(P = E)|(local $_ = E)", "|")

// maker makes one random program.
type maker struct {
	*rand.Rand
	exprs, stmts []string
	labels       []string
	fresh        int  // the last number that a name has; N0 to N3 are constants
	borrowed     bool // elements are, by a part around this one
}

func randomProgram(r *rand.Rand) string {
	m, always, others := &maker{Rand: r, fresh: 3}, os.Getenv("PVM_FLOW_PART"), 3
	if always != "" {
		others = 9
	}
	alone := 0
	if always == "" && m.Intn(2) == 0 { // one group and hardly another: what most programs have opens too much for some rules
		alone, others = 1+m.Intn(len(statements)-1), 20
	}
	some := func(groups [][]string, alone int) (out []string) { // few at a time, or what one of them does hides the others
		out = append(out, groups[0]...)
		for i, g := range groups[1:] {
			if m.Intn(others) == 0 || always != "" && strings.Contains(strings.Join(g, " "), always) || i+1 == alone {
				out = append(out, g...)
			}
		}
		return out
	}
	m.exprs, m.stmts = some(expressions, 0), some(statements, alone)
	body := m.fill("B", 3) + m.fill("B", 3)
	for range m.Intn(3) {
		body += m.fill("B", 1+m.Intn(2))
	}
	return m.program(body)
}

// program is body with what it needs before it.
func (m *maker) program(body string) string {
	src := "use v5.40; no warnings; " + m.pick([]string{"no strict 'refs'; ", ""}) + "use feature qw(try defer keyword_any keyword_all bareword_filehandles multidimensional);\n" +
		"my $c = " + strconv.Itoa(m.Intn(1<<30)) + "; sub c { $c = ($c * 1103515245 + 12345) % 2147483648; return $c & 65536 }\n" +
		"my $fn = sub { 1 }; my $re = 'a'; my $ref; my $sub = sub { $_[0] };\n"
	if m.Intn(3) == 0 {
		src += "use Unread " + m.pick([]string{"qw(time length)", "('time', 'lc')", "(qw(lc), 'length')", "1.0 qw(time lc)", "':all'", "'time', -as => ['x']", "map { $_ } 'length'"}) + ";\n"
	}
	all := m.Intn(4) == 0 // a module that is read may bless, or set a handler, so in most programs there is none
	for _, module := range []string{"List::Util", "Scalar::Util", "POSIX"} {
		if all || strings.Contains(body, module) {
			src += "use " + module + " ();\n"
		}
	}
	if strings.Contains(body, "block_it") {
		src += "use Unread qw(block_it);\n"
	}
	if strings.Contains(body, "overload::StrVal") {
		src += "use overload ();\n"
	}
	if strings.Contains(body, "KK->") {
		src += "use constant KK => sub { $_[0] };\n"
	}
	if manyClasses.MatchString(body) {
		src += "my $mm = c() ? 'm' : 'get';\n" +
			"package M0 { use constant { KR => [], KL => 5 }; sub new { my $c = shift; my $s = bless { v => $_[0] }, ref($c) || $c; $s } sub m { 1 } sub get { $_[0]{v} } sub set { my $s = shift; $s->{v} = $_[0]; $_[0] = [] if ::c(); $s } sub both { wantarray ? ([], 1) : defined wantarray ? {} : ($_[1] = \\1) } sub sons { my $s = shift; map { ref($s)->new($_) } 'a', [] } }\n" +
			"package M1 { our @ISA = 'M0'; sub m { my $s = shift; my $x = $s->SUPER::m(@_); ::c() ? [$x] : $x } sub n { my ($s, $x) = @_; $x // 'n' } }\n" +
			"package M2 { use parent -norequire, 'M0'; sub m { {} } }\n" +
			"package M3 { use mro 'c3'; our @ISA = ('M1', 'M2'); sub m { my $s = shift; $s->next::method(@_) } }\n" +
			"package M4 { sub m { sub { 1 } } sub far { $_[1] = {}; 1.5 } }\n"
	}
	if strings.Contains(body, "'S'") {
		src += "package S { sub TIEHASH { bless [] } sub TIESCALAR { bless [] } sub STORE { ${$_[-1]} = [] if ref $_[-1] eq 'SCALAR' } sub FETCH { ::c() ? [] : 'f' } sub FIRSTKEY { [] } sub NEXTKEY { } }\n"
	}
	if strings.Contains(body, "'T'") {
		src += "package T { sub TIEHANDLE { bless [] } sub TIEHASH { bless [] } sub READLINE { ::c() ? [] : undef } sub CLOSE { [] } sub PRINT { {} } sub READ { $_[1] = [] if ::c(); 1 } sub EOF { \\1 } sub SCALAR { ::c() ? [] : 0 } sub TIESCALAR { bless [] } sub FETCH { ::c() ? [] : 'f' } sub STORE { } }\n"
	}
	if strings.Contains(body, "undef &") {
		src += "our $AUTOLOAD; sub AUTOLOAD { ::c() ? [] : 1 }\n"
	}
	if constantName.MatchString(body) {
		src += "use constant { N0 => 0, N1 => 1, N3 => 3, NS => 'k', NE => '', NN => 'nan', NU => undef };\n"
	}
	if strings.Contains(body, "'O'") {
		src += "package O { use overload map({ $_ => sub { ::c() ? [] : 'o' } } qw(-X sqrt sin cos exp log atan2 int abs neg + - * / % ** x . <=> cmp bool \"\" 0+)), fallback => 1 }\n"
	}
	start := m.start()
	if manyOverloads.MatchString(body) {
		for _, p := range strings.SplitAfter(`package Q1 { sub new { bless { v => $_[1] }, $_[0] } use overload '+' => sub { my ($s, $o, $w) = @_; $main::ov = $w; ::c() ? E : [$o] }, '""' => sub { 's' . (::c() ? 1 : 'x') }, '==' => sub { $_[1] }; sub plain { 1 } }
package Q2 { sub new { bless [$_[1]], $_[0] } sub minus { $main::ov = $_[0]; E } use overload '<=>' => sub ($s, $o, $w) { $main::ov = $o; $w ? 1 : -1 }, cmp => 'compared', '-' => \&minus, '0+' => sub { 1.5 }, bool => sub { $_[0] = E if ::c(); $main::ov = E; ::c() }; sub compared { $main::ov = $_[1]; 0 } }
package Q3 { our @ISA = 'Q1'; use overload '.' => sub { $_[1] = E if ::c(); 'ab' =~ /(b)/; [@_] }, '""' => 'name'; sub name { $main::ov = $_[1]; ::c() ? 'n' : 5 } }
package Q4 { our @ISA = 'Q1'; use overload nomethod => sub { $main::ov = $_[3]; E }, '=' => sub { bless { v => E }, 'Q4' }, '+=' => sub { $_[0]{v} = $_[1]; $_[0] }, '++' => sub { $_[0]{v} = E; $_[0] = E if ::c() }, bool => sub { 1 }, fallback => 1 }
package Q5 { sub new { my $x = $_[1]; bless \$x, $_[0] } my @in = (E, 1); use overload '@{}' => sub { ::c() ? \@in : [E, V] }, '&{}' => sub { my $s = shift; sub { $main::ov = \@_; $s } }, '<>' => sub { wantarray ? (E, 1) : ::c() ? E : undef }, '-X' => sub { $_[1] }, qr => sub { qr/a|(b)/ }, abs => sub { E }, atan2 => sub { [@_] }, fallback => 1 }
package Q6 { sub new { bless [$_[1]], $_[0] } use overload '<=>' => sub { $_[0] }, '|' => sub { [@_] }, '~' => sub { E }, neg => sub { $_[0] }, '""' => sub { ::c() ? overload::StrVal($_[0]) : 7 }, '*' => sub { return } }
package Q7 { sub new { open my $h, '<', '/dev/null'; bless { h => $h, o => $_[1] }, $_[0] } use overload '*{}' => sub { my $s = shift; $s->{o} = E; $s->{h} }, bool => sub { 1 }, '""' => sub { 'q' }, fallback => 1 }
package Q8 { sub new { bless [$_[1]], $_[0] } use overload '-' => sub { $main::ov = $_[2]; ::c() ? E : [] }, '-=' => sub { $_[0][0] = $_[1]; 1 }, '+' => sub { {} }, '+=' => sub { $main::ov = E; 1 }, '.' => sub { [@_] }, '.=' => sub { 'a' }, cmp => sub { $main::ov = $_[1]; $_[0] = E if ::c(); 0 }, '*' => sub { E }, x => sub { E }, bool => sub { 1 } }
package Q9 { sub new { bless [$_[1]], $_[0] } use overload '+=' => sub { $main::ov = E; $_[0] = E if ::c(); 1.5 }, '-=' => sub { $_[0][0] = E; $_[0] }, '=' => sub { bless [E], 'Q9' }, '&{}' => sub { $main::ov = E; $_[0] = E if ::c(); sub { $_[0] = E if ::c(); E } }, bool => sub { 1 }, '""' => sub { 'q' } }
`, "\n") { // but for those it does not use, or what they do hides the others
			if len(p) > 10 && strings.Contains(body, p[8:10]) || strings.HasPrefix(p, "package Q1") && basedOnQ1.MatchString(body) {
				start += m.fill(p, 0)
			}
		}
	}
	if fieldClasses.MatchString(body) {
		start += m.fill(`use feature 'class';
class F0 { field $v :param = E; field $w :reader :param(u) //= E; field @l :reader = (E, V); field %g :reader = (k => E, l => V); field $e; my $n = E; ADJUST { $n = $v; $e = E if ::c(); $v = V if ::c();
? $v
? $w
? $e
? $self
} method m { return ::c() ? $v : $e } method set { $v = shift; $_[0] = [] if ::c(); $w = $n if ::c(); return $self } method sig ($x, $y = E) { $e = $x if ::c(); return ($y, $v) } method me { return ::c() ? $self : __CLASS__ }
method both { return wantarray ? @l : \@l } method at { return \$v } sub make { my $c = shift; return $c->new(v => @_) } }
class F1 :isa(F0) { field $v :param(v1) :reader(get) ||= E; field $x :writer :reader = $v; field $c = sub { $x = E if ::c(); $v }; method m { my $r = $self->SUPER::m(@_); return ::c() ? $r : $c->() } ADJUST {
? $x
? $v
$x = $self->w if ::c(); } method inner { my $m = method { return $x }; return $self->$m } }
class F2 { field $z :param; field $k :reader = __CLASS__; field $s = \$z; method z { $$s = E if ::c();
? $z
return $z } }
`, 0)
	}
	if strings.Contains(body, "'D'") {
		start += "package D { use overload '@{}' => sub { \\@a }, '%{}' => sub { \\%h }, '${}' => sub { \\$r }, '&{}' => sub { sub { $_[0] = $_[1] } } }\n"
	}
	for _, sub := range strings.Split(`sub id { $_[0] }
sub none { return }
sub poke { $_[0] = c() ? [] : 'k' if c() }
sub by { $a cmp $b }
sub lst { (c() ? {} : 'l', $_[0]) }
sub rem { $_[0] =~ /(a)|(.)/; $1 }
sub two { ($_[1], $_[0]) }
sub given :prototype(&@) { my $b = shift; local $_ = $_[0]; $b->(@_) }
sub swap { @_[0, 1] = @_[1, 0]; $_[0] }
sub rec { my ($x, $n) = @_; return $n > 0 ? rec($n > 1 ? $x : [], $n - 1) : $x }`, "\n") { // one that is there does something to all, @_ by another name
		if name := strings.Fields(sub)[1]; regexp.MustCompile(`\b` + name + `\b`).MatchString(start + body) {
			src += sub + "\n"
		}
	}
	if strings.Contains(body, "'K'") || strings.Contains(body, "K->") {
		src += "package K { sub new { bless { v => $_[1] }, $_[0] } sub get { ref $_[0] && builtin::reftype($_[0]) eq 'HASH' ? $_[0]{v} : 1 } sub set { $_[0]{v} = $_[1]; $_[1] = [] if ::c(); 1 } }\n" + start + body
	} else {
		src += start + body
	}
	return qualified(src)
}

// qualified has the blocks of the packages of src call the frame's subs by their full names, as main has them.
func qualified(src string) string {
	var out strings.Builder
	for {
		at := inPackage.FindStringIndex(src)
		if at == nil {
			return out.String() + src
		}
		end, open := at[1], 1
		for ; end < len(src) && open > 0; end++ {
			switch src[end] {
			case '{':
				open++
			case '}':
				open--
			}
		}
		out.WriteString(src[:at[0]] + ofFrame.ReplaceAllString(src[at[0]:end], "$1::$2"))
		src = src[end:]
	}
}

var (
	inPackage = regexp.MustCompile(`(?m)^(?:package|class) \w+ (?::isa\(\w+\) )?\{`)
	ofFrame   = regexp.MustCompile(`(^|[^\w:$@%&>*'\\-])((?:c|id|none|poke|lst|rem|two|swap|rec)\()`)
)

func (m *maker) start() string {
	return "my ($p, $q, $r, $s) = (" + strings.Join([]string{m.pick(literals), m.pick(literals), m.pick(literals), m.pick(literals)}, ", ") + ");\n" +
		m.fill("my @a = (E, V, E); my @b = (V, E); my %h = (k => E, l => V); my $d = [[E, V], { k => V, l => E }, E];\n", 0)
}

func (m *maker) pick(from []string) string { return from[m.Intn(len(from))] }

// part is one of from that may stand here.
func (m *maker) part(from []string) string {
	for {
		if s := m.pick(from); !m.borrowed || !removes.MatchString(s) {
			return s
		}
	}
}

// manyClasses is in a program that needs the classes M0 to M4, manyOverloads in one that needs Q1 to Q9, and
// fieldClasses in one that needs F0 to F2.
var (
	manyOverloads = regexp.MustCompile(`\bQ\d\b`)
	basedOnQ1     = regexp.MustCompile(`\bQ[34]\b`)
	fieldClasses  = regexp.MustCompile(`\bF\d\b|\bclass N`)
	manyClasses   = regexp.MustCompile(`\bM\d\b|\$mm\b`)
)

var part = regexp.MustCompile(`\b(?:[VWPAECJB]|OP|KX|WS|TW|NOTE)\b|\$#[a_]|#|(?m:^\? )`)

// fill puts something in each place of s, nested up to depth deep.
func (m *maker) fill(s string, depth int) string {
	m.fresh++
	own := strconv.Itoa(m.fresh)
	loop, last := strings.HasPrefix(s, "L#:"), "$p"
	around := m.borrowed
	defer func() { m.borrowed = around }()
	m.borrowed = around || borrows.MatchString(s)
	return part.ReplaceAllStringFunc(s, func(p string) (out string) {
		defer func() { m.borrowed = m.borrowed || lists.MatchString(s) && lent.MatchString(out) }()
		switch p {
		case "V":
			last = m.pick([]string{"$p", "$q", "$r", "$s"})
			return last
		case "W":
			return last
		case "? ":
			return "#? "
		case "$#a", "$#_":
			return p
		case "P":
			return m.pick([]string{"$a[0]", "$a[0]", "$a[1]", "$a[-1]", "$a[-2]", "$a[4]", "$a[c() ? 0 : 1]", "$b[0]", "$b[-1]", "$h{k}", "$h{k}", "$h{l}", "$h{c() ? 'k' : 'l'}", "$main::a[0]", "$main::h{k}"})
		case "A":
			return m.pick([]string{"@a", "@a", "@b", "@main::a"})
		case "E":
			if depth <= 0 || m.Intn(3) == 0 {
				return m.pick(append([]string{"$p", "$q"}, literals...))
			}
			return m.fill(m.part(m.exprs), depth-1)
		case "NOTE": // a comment
			return "# c"
		case "KX":
			return m.pick([]string{"0", "1", "0", "1", "2", "-1", "7"})
		case "WS":
			return strings.ReplaceAll(m.fill(strings.ReplaceAll(m.pick(asking), "#", "~"), 1), "~", own)
		case "TW":
			return strings.ReplaceAll(m.fill(strings.ReplaceAll(m.pick(tails), "#", "~"), 1), "~", own)
		case "OP":
			return m.fill(m.part(dying), 0)
		case "C":
			if depth <= 0 {
				return "c()"
			}
			return m.fill(m.pick(tests), depth-1)
		case "J":
			if len(m.labels) == 0 {
				return "1"
			}
			return m.pick([]string{"last", "next", "last", "next", "redo"}) + m.pick([]string{"", " " + m.pick(m.labels)})
		case "#":
			return own
		}
		labels := m.labels
		if loop {
			m.labels = slices.Concat(labels, []string{"L" + own})
		}
		defer func() { m.labels = labels }()
		if loop || strings.HasPrefix(s, "do") {
			out = "exit if $main::n++ > 60;\n"
		}
		for range 1 + m.Intn(3) {
			if depth > 0 {
				out += m.fill(m.part(m.stmts), depth-1) + "\n"
			} else {
				out += m.fill("V = E;\n", 0)
			}
			out += "#? " + m.fill("V", 0) + "\n#? " + m.fill("P", 0) + "\n"
		}
		return out
	})
}

// The forms of TestReportsAgainstPerl: X is what is read, # a number of its own.
var (
	readers = strings.Split("X + 1;2 - X;X * 2;X / 2;X % 3;X ** 2;-X;X . 'a';'a' . X;\"a X\";X x 2;'' x X;X == 1;1 < X;X <=> 2;X eq 'a';'b' lt X;X cmp 'a';"+
		"X =~ /a/;lc(X);uc X;length(X);ord(X);chr(X);abs(X);int(X);sqrt(X);substr(X, 0, 1);substr('abc', X);index(X, 'a');index('a', X);join(X, 1, 2);sprintf('%s', 1), X . '';"+
		"sprintf('%d', X);$h{X};$a[X];X->[0];X->{a};X->();@{X};%{X};${X};scalar(@{X});my @m = X .. -9e18;my @m = @{X};my %m = %{X};hex(X);oct(X);ucfirst(X);quotemeta(X);"+
		"reverse(X) . '';X ? 1 : 2;!X;defined(X);ref(X);X // 1;X || 1;X & 1;X << 1;~X;my $y = X;X + 0;'' . X;0 + X;X . '';sin(X);pack('N', X);unpack('a', X);vec(X, 0, 1);splice(@a, X);exists &{X};defined &{X};my %y = (X, 1);my $y = {1, 2, X, 1};my %y = ($h{z} ? (1, 2) : (), X, 1);my %y = (1, X);bless([])->X;X->foo;X->isa('A');bless([], 'A')->foo(X);X isa A;fileno(X)", ";")
	callForms = []string{
		"my $x = V; R{$x};",
		"R{V};",
		"sub f# { my ($p) = @_; R{$p}; 1 } f#(V);",
		"sub f# { my $p = shift; R{$p}; 1 } my $x = V; f#($x);",
		"sub f# { my ($q, $p) = @_; R{$p}; 1 } sub g# { my ($p) = @_; f#(1, $p); 1 } g#(V);",
		"my $s = sub { my ($p) = @_; R{$p}; 1 }; $s->(V);",
		"sub f# { my ($p) = @_; if (defined $p) { R{$p} } 1 } f#(V);",
		"sub f# { my ($p) = @_; if (ref $p) { R{$p} } 1 } f#(V);",
		"sub f# { my ($p) = @_; $p = 1 unless $p; R{$p}; 1 } f#(V);",
		"sub f# { my ($q, $p) = @_; R{$p}; 1 } f#(V);",
		"{ package P#; sub new { bless {}, shift } sub m { my ($s, $p) = @_; R{$p}; 1 } } P#->new->m(V);",
		"{ package P#; sub m { my $s = shift; my $p = shift; R{$p}; 1 } } P#->m(V);",
		"{ package P#; sub m { my ($s) = @_; R{$s}; 1 } } P#->m; my $x = V; P#::m($x);",
		"my @l = (1, V); my $x = $l[1]; R{$x};",
		"sub f# { my ($q, $p) = @_; R{$p}; 1 } my @l = (1, V); f#(@l);",
		"sub f# { my ($q, $p) = @_; R{$p}; 1 } sub g# { return (1, V) } f#(g#());",
		"sub f# { my ($q, $p) = @_; R{$p}; 1 } sub g# { return 1 } f#(g#(), V);",
		"my %l = (a => V); my $x = $l{a}; R{$x};",
		"use feature 'signatures'; sub f# ($p, $q = 1) { R{$p}; 1 } f#(V);",
		"use feature 'signatures'; sub f# ($q, $p = 1) { R{$p}; 1 } f#(1, V);",
		// what a match or a test proves, and what is made a string
		"for my $l (V, 'a1') { if (my ($x) = $l =~ /(\\d+)/) { R{$x} } }",
		"for my $l (V, 'a1') { my ($x) = $l =~ /(\\d+)/ or next; R{$x} }",
		"sub f# { my ($p) = @_; my ($x, $y) = $p =~ /(\\d+)(b)?/ or return; R{$x}; 1 } f#(V);",
		"for my $x (V, 5) { next unless $x; R{$x} }",
		"for my $x ('', V) { if ($x) { R{$x} } }",
		"my $x = V; $x ? do { R{$x} } : 0;",
		"my $x = V; unless ($x) { R{$x} }",
		"my %l = (a => V, b => 1); my $x = $l{a}; $x && do { R{$x} };",
		"sub f# { my %l = @_; if ($l{a}) { my $x = $l{a}; R{$x} } 1 } f#(a => V); f#();",
		"no warnings; my $v = V; my $x = \"$v\"; use warnings; R{$x};",
		"no warnings; my $v = V; my $x = \"$v\"; my $y = \"$x\"; use warnings; R{$y};",
		// the operator that reads has the scope that counts
		"sub f# { my ($p) = @_; no warnings; R{$p}; 1 } f#(V);",
		"sub f# { my ($p) = @_; R{$p}; 1 } no warnings; f#(V);",
	}
	// moreValues are strings that perl has made of a number, and those that a test tells apart.
	moreValues = []string{"\"$]\"", "\"$$\"", "\"$^T\"", "\"$0\"", "sprintf('%d', 3.5)", "'0.0'", "'00'", "\"3\"", "' '", "$^V", "v1.2"}
)

// TestOverloadsAgainstPerl: a conversion that is said to give a reference is what perl calls there.
func TestOverloadsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	src, n := "no warnings; my ($c, @l, %h); $c = '';\n", 0
	for _, has := range []string{`'""'`, "'0+'", `'""', '0+'`, `'""', 'bool'`, "'0+', 'bool'", `'""', '-'`, `'""', 'nomethod'`, "'0+', 'nomethod'"} {
		for _, back := range []string{"", ", fallback => undef", ", fallback => 0", ", fallback => 1"} {
			n++
			var subs []string
			for _, name := range strings.Split(has, ", ") {
				subs = append(subs, name+" => sub { $c .= "+name+" . ' '; [] }")
			}
			src += fmt.Sprintf("package P%d { use overload %s%s }\n", n, strings.Join(subs, ", "), back)
			for _, run := range []string{"$m + 1", "1 - $m", "$m == 1", "$m <=> 1", "$m eq 'a'", "$m lt 'a'", "$m . 'x'", "'x' . $m", `"x$m"`, `"$m"`, "$m x 2", "'' x $m", "abs $m", "int $m",
				"sqrt $m", "-$m", "$l[$m]", "$h{$m}", "length $m", "uc $m", "substr($m, 0, 1)", "chr $m", "join(',', $m, 1)", "$m & 1", "$m ** 2", "$m =~ /a/", "sprintf('%s', $m)"} {
				src += fmt.Sprintf("{ my $m = bless [], 'P%d'; $c = ''; eval { my $x = %s; 1 }; print 'L', __LINE__, \" $c\\n\"; }\n", n, run)
			}
		}
	}
	a, err := Options{WarnLossyCoercion: true}.Analyze("program.pl", []byte(src), cache, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(src, "\n")
	for _, perl := range strings.Split(perls, ":") {
		out, err := exec.CommandContext(t.Context(), perl, file).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", perl, err, out)
		}
		called := map[string]string{}
		for _, m := range regexp.MustCompile(`(?m)^L(\d+) (.*)$`).FindAllStringSubmatch(string(out), -1) {
			called[m[1]] = m[2]
		}
		said := 0
		for _, d := range a.Diagnostics {
			m := regexp.MustCompile("^the overload of `(.*?)`").FindStringSubmatch(d.Message)
			if m == nil {
				continue
			}
			said++
			if n := 1 + strings.Count(src[:d.StartByte], "\n"); strings.TrimSpace(called[strconv.Itoa(n)]) != m[1] {
				t.Errorf("%s calls %q: %s\n\tsays %s", perl, called[strconv.Itoa(n)], lines[n-1], d.Message)
			}
		}
		if t.Logf("%d said", said); said < 100 {
			t.Errorf("only %d said", said)
		}
	}
}

// TestConstructorsAgainstPerl: each constructor of a class that is said to be refused is refused by perl, in the same
// words, and each that perl refuses is said to be.
func TestConstructorsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	random := rand.New(rand.NewSource(1))
	names := []string{"a", "b", "c"}
	field := func(i int) string {
		return fmt.Sprintf("field $f%d %s; ", i, []string{"", "= 1", ":param(" + names[i%3] + ")", ":param(" + names[i%3] + ") = 1", ":param(" + names[i%3] + ") //= 1"}[random.Intn(5)])
	}
	src := "use v5.36; use feature 'class'; no warnings;\n"
	for n := 1; n <= 300; n++ {
		var args []string
		for _, i := range random.Perm(4)[:random.Intn(4)] {
			args = append(args, string("abcz"[i])+" => 1")
		}
		src += fmt.Sprintf("class A%d { %s%s} class B%d :isa(A%d) { %s} eval { %s%d->new(%s); 1 } or print 'L', __LINE__, ' ', $@;\n",
			n, field(0), field(1), n, n, field(2), []string{"A", "B"}[random.Intn(2)], n, strings.Join(args, ", "))
	}
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]string{}
	for _, d := range a.Diagnostics {
		got[1+strings.Count(src[:d.StartByte], "\n")] += d.Message
	}
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	same := func(said string) string { // perl names them in the order of a hash, and 5.42 spells the word otherwise
		head, tail, _ := strings.Cut(strings.Replace(said, "Unrecognised", "Unrecognized", 1), ": ")
		unknown := strings.Split(tail, ", ")
		slices.Sort(unknown)
		return head + strings.Join(unknown, " ")
	}
	for _, perl := range strings.Split(perls, ":") {
		out, err := exec.CommandContext(t.Context(), perl, file).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", perl, err, out)
		}
		want := map[int]string{}
		for _, m := range regexp.MustCompile(`(?m)^L(\d+) (.*) at \S+program\.pl line \d+\.$`).FindAllStringSubmatch(string(out), -1) {
			n, _ := strconv.Atoi(m[1])
			want[n] = m[2]
		}
		for i, line := range strings.Split(src, "\n") {
			if n := i + 1; same(got[n]) != same(want[n]) {
				t.Errorf("%s: %s\n\tsaid %s\n\tperl %s", perl, line, got[n], want[n])
			}
		}
		t.Logf("%s: %d refused", perl, len(want))
	}
}

// TestReportsAgainstPerl: each fault that is reported without an option is one that perl complains of on that line, if
// it gets there. What perl complains of alone is counted.
func TestReportsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	var lines []string
	for _, call := range callForms {
		for _, r := range readers {
			if call == "R{V};" && (strings.Contains(r, "{X}") || strings.HasPrefix(r, "X->") || strings.HasSuffix(r, "->X")) { // perl refuses `@{'abc'}` as it compiles
				continue
			}
			for _, v := range slices.Concat(literals, moreValues) {
				if strings.Contains(r, `"`) && strings.Contains(v+call, `"`) && call == "R{V};" {
					continue
				}
				line := regexp.MustCompile(`R\{([^}]*)\}`).ReplaceAllStringFunc(call, func(s string) string {
					x := s[2 : len(s)-1]
					if x == "V" {
						return "{ my $z = do { " + strings.ReplaceAll(r, "X", "(V)") + " } }"
					}
					return "{ my $z = do { " + strings.ReplaceAll(r, "X", x) + " } }"
				})
				line = strings.ReplaceAll(strings.ReplaceAll(line, "V", v), "#", strconv.Itoa(len(lines)))
				lines = append(lines, "{ my (%h, @a); eval { "+line+" 1 } or print STDERR $@; }")
			}
		}
	}
	missed := map[string]int{}
	for from := 0; from < len(lines); from += 100 {
		src := "use strict; use warnings; use feature 'isa'; no warnings qw(once void recursion);\n" + strings.Join(lines[from:min(from+100, len(lines))], "\n") + "\n"
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
		if err != nil || a.GaveUp() {
			t.Errorf("%v, gave up %v:\n%s", err, a != nil, src)
			continue
		}
		said := map[int]string{}
		for _, d := range a.Diagnostics {
			if d.Severity != source.Info {
				said[strings.Count(src[:d.StartByte], "\n")] += "\n\t" + d.Message
			}
		}
		file := filepath.Join(t.TempDir(), "program.pl")
		marked := strings.ReplaceAll(src, "{ my $z = do {", "{ warn 'came here'; my $z = do {")
		if err := os.WriteFile(file, []byte(marked), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, perl := range strings.Split(perls, ":") {
			out, err := exec.CommandContext(t.Context(), perl, file).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", perl, err, out)
			}
			ran, perlSaid := map[int]bool{}, map[int]string{}
			for _, m := range regexp.MustCompile(`(?m)^(.*) at \S+program\.pl line (\d+)\.`).FindAllStringSubmatch(string(out), -1) {
				n, _ := strconv.Atoi(m[2])
				if m[1] == "came here" {
					ran[n-1] = true
				} else {
					perlSaid[n-1] += "\n\t" + m[1]
				}
			}
			for n, line := range strings.Split(src, "\n") {
				if said[n] != "" && perlSaid[n] == "" && ran[n] {
					t.Errorf("%s says nothing of\n%s%s", perl, line, said[n])
				}
				if said[n] == "" && perlSaid[n] != "" {
					missed[line+perlSaid[n]]++
				}
			}
		}
	}
	t.Logf("%d programs; perl alone complains of %d", len(lines), len(missed))
	if os.Getenv("PVM_FLOW_MISSED") != "" {
		for line := range missed {
			t.Log(line)
		}
	}
}

// TestRandomReportsAgainstPerl: the programs of TestAgainstPerl under `use warnings`. What is reported without an option of
// a line that perl comes to, and complains of nothing on, is counted, as a part of the line may not have run.
func TestRandomReportsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	t.Setenv("PERL5DB", `BEGIN { $^P = 0x22; $SIG{__DIE__} = sub { print STDERR $_[0] } } sub DB::DB { my (undef, $f, $l) = caller; print STDERR "came here at program.pl line $l.\n" if $f =~ /program\.pl/ && !$DB::came{$l}++ }`)
	seed, said, alone := setting("PVM_FLOW_SEED", 1), 0, 0
	for i := range setting("PVM_FLOW_PROGRAMS", 200) {
		src := randomProgram(rand.New(rand.NewSource(seed + i)))
		src = strings.Replace(probe.ReplaceAllString(src, ""), "no warnings; ", "use warnings; no warnings qw(once void recursion redefine experimental); ", 1)
		a, err := Analyze("program.pl", []byte(src), cache, readFrom)
		if err != nil {
			continue
		}
		file := filepath.Join(t.TempDir(), "program.pl")
		if err := os.WriteFile(file, []byte(strings.ReplaceAll(probes, "\n", " ")+src), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, perl := range strings.Split(perls, ":") {
			ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
			out, _ := exec.CommandContext(ctx, perl, "-d", file).CombinedOutput() // it may die, or be ended
			stop()
			ran, perlSaid := map[int]bool{}, map[int]bool{}
			for _, m := range regexp.MustCompile(`(?m)(came here)? at \S*program\.pl line (\d+)\b`).FindAllStringSubmatch(string(out), -1) {
				n, _ := strconv.Atoi(m[2])
				if m[1] != "" {
					ran[n] = true
				} else {
					perlSaid[n] = true
				}
			}
			for _, d := range a.Diagnostics {
				n := 1 + strings.Count(src[:d.StartByte], "\n")
				if d.Severity == source.Info || d.Code == source.CodeValueCount || !ran[n] { // perl never says how many values are lost
					continue
				}
				if m := regexp.MustCompile(`; line (\d+) reads it`).FindStringSubmatch(d.Message); m != nil {
					if n, _ = strconv.Atoi(m[1]); !ran[n] {
						continue
					}
				}
				if said++; !perlSaid[n] {
					alone++
					t.Logf("seed %d, %s says nothing of line %d, %q: %s\n%s", seed+i, perl, n, src[d.StartByte:d.EndByte], d.Message, strings.Split(src, "\n")[n-1])
				}
			}
		}
	}
	t.Logf("%d reports of lines that perl came to; it complains of nothing on %d", said, alone)
}

// TestSignaturesAgainstPerl: each call that a signature refuses is reported in perl's words, and no other. The parts are
// put together at random; with named parameters only a perl that has them is asked.
func TestSignaturesAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	seed, _ := strconv.ParseInt(os.Getenv("PVM_FLOW_SEED"), 10, 64)
	random := rand.New(rand.NewSource(seed + 1))
	pick := func(of ...string) string { return of[random.Intn(len(of))] }
	for _, perl := range strings.Split(perls, ":") {
		byName := exec.CommandContext(t.Context(), perl, "-e", "use v5.44").Run() == nil
		said := 0
		for range 20 {
			src := "use strict; use feature 'signatures'; no warnings;\n"
			if byName {
				src = "use v5.44; no warnings;\n"
			}
			src += "my @two = (1, 2); my %nil; sub none { return } sub pair { return (7, 8) } sub A::f0 ($x) { 1 }\n"
			for n := 1; n <= 60; n++ {
				var params, args []string
				for i := range random.Intn(3) {
					params = append(params, pick(fmt.Sprintf("$p%d", i), "$"))
				}
				for i := range random.Intn(2) {
					params = append(params, pick(fmt.Sprintf("$q%d = 1", i), "$=", fmt.Sprintf("$q%d //= 1", i)))
				}
				if byName {
					for i := range random.Intn(3) {
						how := pick("", " = 1")
						if strings.Contains(strings.Join(params, ""), "=") { // perl wants what must be given first
							how = " = 1"
						}
						params = append(params, fmt.Sprintf(":$n%d%s", i, how))
					}
				}
				params = append(params, pick("", "", "", "@r", "%h", "@", "%"))
				for range random.Intn(5) {
					args = append(args, pick("1", "undef", "'a'", "n0 => 1", "n1 => 2", "z => 3", "@two", "none()", "pair()", "[]", "()", "%nil"))
				}
				sig, given := strings.Trim(strings.Join(params, ", "), ", "), strings.Join(args, ", ")
				src += "eval { " + strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(pick(
					"sub f# (SIG) { 1 } f#(ARGS)", "f#(ARGS); sub f# (SIG) { 1 }", "my $c = sub (SIG) { 1 }; $c->(ARGS)", "my $c = sub (SIG) { 1 }; &$c(ARGS)",
					"sub f# (SIG) { 1 } &f#(ARGS)", "my sub g (SIG) { 1 } g(ARGS)", "sub f# { 1 } f#(ARGS)", "sub f# (SIG) { 1 } my $c = \\&f#; $c->(ARGS)", "sub f# (SIG) { 1 } my %h = (a => \\&f#); $h{a}->(ARGS)"),
					"SIG", sig), "ARGS", given), "#", strconv.Itoa(n)) + "; 1 } or print 'L', __LINE__, ' ', $@;\n"
			}
			a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
			if err != nil {
				t.Errorf("%v:\n%s", err, src)
				continue
			}
			got, want := map[int]string{}, map[int]string{}
			for _, d := range a.Diagnostics {
				if d.Code == source.CodeArityMismatch {
					got[1+strings.Count(src[:d.StartByte], "\n")] += d.Message
				}
			}
			file := filepath.Join(t.TempDir(), "program.pl")
			if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.CommandContext(t.Context(), perl, file).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s\n%s", perl, err, out, src)
			}
			for _, m := range regexp.MustCompile(`(?m)^L(\d+) (.*) at \S+program\.pl line \d+\.$`).FindAllStringSubmatch(string(out), -1) {
				n, _ := strconv.Atoi(m[1])
				want[n] = m[2]
			}
			for i, line := range strings.Split(src, "\n") {
				switch n := i + 1; {
				case got[n] != "" && got[n] != want[n]:
					t.Errorf("%s: %s\n\tsaid %s\n\tperl %s", perl, line, got[n], want[n])
				case got[n] != "":
					said++
				case want[n] != "" && !strings.ContainsAny(line, "@%"):
					t.Errorf("%s: %s\n\tnothing said, and perl %s", perl, line, want[n])
				}
			}
		}
		t.Logf("%s: %d calls refused alike", perl, said)
	}
}

// TestCountsAgainstPerl: each list of a wrong length for a hash that is reported is one that perl warns of in the same
// words, and perl warns of no other; and what is said of a value or an argument has the number of values that it has.
func TestCountsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	seed, _ := strconv.ParseInt(os.Getenv("PVM_FLOW_SEED"), 10, 64)
	random := rand.New(rand.NewSource(seed + 1))
	many := map[string]int{"1": 1, "undef": 1, "'a'": 1, "[]": 1, "{}": 1, "\\1": 1, "bless({}, 'C')": 1, "sub { 1 }": 1, "$one": 1, "()": 0, "none()": 0, "@none": 0, "one()": 1,
		"@two": 2, "two()": 2, "(1, 2)": 2, "qw(x y z)": 3, "three()": 3, "@{[1, 2]}": 2, "scalar(two())": 1, "scalar(@two)": 1, "lc('A')": 1, "%pair": 2, "%$pair": 2,
		"(1) x 3": 3, "(@two, 1)": 3, "(map { $_ } 1, 2)": 2, "'ab' =~ /c/": 0, "'ab' =~ /(a)(b)/": 2, "(1 ? 1 : 2)": 1, "@two[0, 1]": 2}
	items := slices.Sorted(maps.Keys(many))
	pick := func(of ...string) string { return of[random.Intn(len(of))] }
	src := "use strict; use warnings; no warnings qw(once void uninitialized redefine);\nmy $one = 5; my @none; my @two = (1, 2); my %pair = (a => 1); my $pair = {a => 1}; my ($h, %h);\n" +
		"sub none { return } sub one { return 1 } sub two { return (1, 2) } sub three { my @l = (1, 2, 3); return @l } sub f { my ($x, $y, $z) = @_; return [$x, $y, $z] }\n"
	const before = 3
	const lines = 1500
	for range lines {
		var list []string
		for i := range random.Intn(4) {
			list = append(list, fmt.Sprintf("k%d => %s", i, pick(items...)))
		}
		if random.Intn(3) == 0 {
			list = append(list, pick(items...))
		}
		src += "{ " + strings.ReplaceAll(pick("%h = (L);", "my %g = (L);", "$h = {L};", "my ($x, %g) = (0, L);", "my $r = {}; %$r = (L);", "my $l = f(L);"), "L", strings.Join(list, ", ")) + " }\n"
	}
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	perlsWords := regexp.MustCompile(`^(Odd number|Reference found)`)
	unknown := regexp.MustCompile(`=~|map|%\$?pair|@\{|x 3|my \(\$x`)
	number := regexp.MustCompile(`is (an empty list|\d+ values) here`)
	said, item := map[int]string{}, map[int]bool{}
	for _, d := range a.Diagnostics {
		if d.Code != source.CodeValueCount {
			continue
		}
		line := strings.Count(src[:d.StartByte], "\n")
		if perlsWords.MatchString(d.Message) {
			said[line] = d.Message
			continue
		}
		if m := number.FindStringSubmatch(d.Message); m != nil {
			n, _ := strconv.Atoi(strings.TrimSuffix(m[1], " values"))
			if want, ok := many[src[d.StartByte:d.EndByte]]; !ok || want != n {
				t.Errorf("%s: %s", src[d.StartByte:d.EndByte], d.Message)
			}
			item[line] = true
		}
	}
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, perl := range strings.Split(perls, ":") {
		out, err := exec.CommandContext(t.Context(), perl, file).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", perl, err, out)
		}
		perlSaid := map[int]string{}
		for _, m := range regexp.MustCompile(`(?m)^(.*) at \S+program\.pl line (\d+)\.`).FindAllStringSubmatch(string(out), -1) {
			n, _ := strconv.Atoi(m[2])
			perlSaid[n-1] = m[1]
		}
		alike := 0
		for n, line := range strings.Split(src, "\n")[:before+lines] {
			switch {
			case said[n] == perlSaid[n]:
				if said[n] != "" {
					alike++
				}
			case said[n] == "" && item[n]: // the value that is at fault is told instead
			case said[n] == "" && unknown.MatchString(line): // how many that gives is not known
			default:
				t.Errorf("%s: %s\n\tsaid %q\n\tperl %q", perl, line, said[n], perlSaid[n])
			}
		}
		t.Logf("%s: %d lists alike, %d by the value", perl, alike, len(item))
	}
}

// TestMethodWordsAgainstPerl: a word, a name that may be a class, and what is after it, under all that says which call perl
// makes of them. A sub gives a number and a method an array, so a reading that perl does not take shows.
func TestMethodWordsAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	dir := files(t, map[string]string{"RdE.pm": "package RdE; sub mine { 1 } package Cls; sub ok { [] } sub mm { [] } 1;\n"})
	defer func(was load.INC) { readFrom = was }(readFrom)
	readFrom = load.INC{Include: []string{dir}, Cwd: dir}
	t.Setenv("PERL5LIB", dir+":"+files(t, map[string]string{"Hid.pm": "package Hid; sub import { } package Cls; sub ok { [] } sub mm { [] } 1;\n"})) // which is not found for the analysis
	each := make(chan string)
	go func() {
		defer close(each)
		for _, before := range []string{"", "use RdE; ", "use strict; ", "use strict; use RdE; ", "use RdE; use v5.36; no strict; ", "use RdE; no feature 'indirect'; ", "package My; ", "use RdE; package My; ", "use Unread 'bar'; ", "sub Cls { 2 } ", "use Unread 'Cls'; ", "use Unread 'mm'; ", "use Unread 'mm', 'foo'; ", "use Hid; ", "use Hid 'x'; ", "use Hid @main::l; ", "use Unread 'mm'; package Cls; sub ok { 1 } package main; "} {
			for _, sub := range []string{"", "sub mm { 1 } ", "sub mm($$) { 1 } ", "sub mm($) { 1 } "} {
				for _, class := range []string{"Cls", "foo::", "CORE", "Regexp", "Foo", "foo", "$c"} {
					for _, after := range []string{"", "(1)", " (1)", "(1) || 'a'", " (1) ? 5 : 6", " -1", " 1 . 'a'", " 1, 2", ", 2", "(1), 2", " || 2", " && 'a'", " . 'x'", " -1, 2", " ? 5 : 6", " (1) . 'a' eq 'a'", " or 1", " {1}", " {1}, 2", " { a => 1 }", " {1} || 2", " [1]", " {1}, {2}"} {
						each <- before + "sub UNIVERSAL::mm { [] } my $c = 'Cls'; " + sub + "my @r = (mm " + class + after + ");\n#? $r[0]\n#? $r[-1]\nmy $r = mm " + class + after + ";\n#? $r\n"
					}
				}
			}
		}
	}()
	var wait sync.WaitGroup
	var ran, took atomic.Int64
	for range runtime.GOMAXPROCS(0) {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for src := range each {
				for _, perl := range strings.Split(perls, ":") {
					narrow, n := against(t, perl, src)
					ran.Add(int64(n))
					for _, s := range narrow {
						t.Errorf("%s: %s\n%s", perl, s, src)
					}
					if n == 0 {
						continue
					}
					a, _ := Analyze("program.pl", []byte(src), cache, readFrom)
					if a == nil {
						continue
					}
					took.Add(1)
					for _, d := range slices.Concat(a.Diagnostics, a.Strict) {
						if d.Severity == source.Error && !strings.HasPrefix(d.Message, "Odd number") { // which perl says too, and goes on
							t.Errorf("%s takes what is refused: %s\n%s", perl, d.Message, src)
						}
					}
				}
			}
		}()
	}
	wait.Wait()
	t.Logf("%d answers of perl, %d programs that it takes", ran.Load(), took.Load())
}
