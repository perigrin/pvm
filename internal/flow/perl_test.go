// ABOUTME: Random programs against perl: each value that perl has at a probe is one that the type there allows.
// ABOUTME: It runs only where PVM_FLOW_PERL names one or more perls, with ':' between them.

package flow

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/load"
)

// probe is a line of a program that asks for the type of an expression, and has perl say what it is.
var probe = regexp.MustCompile(`(?m)^[ \t]*#\?[ \t]+(\S.*?)[ \t]*$`)

// probes is what perl runs before the program, on its first line. Probe::p writes the type of a value, once for each
// probe and type. It has the module Unread, which the analysis finds nowhere.
const probes = `BEGIN { package Probe; use builtin (); no warnings; my %seen; alarm 10;
my %plain = qw(ARRAY ArrayRef HASH HashRef CODE CodeRef GLOB GlobRef); my %object = qw(ARRAY Array HASH Hash CODE Code GLOB Glob);
sub p { my $n = shift; local ($@, $!); my $k;
if (!defined $_[0]) { $k = 'Undef' }
elsif (builtin::is_bool($_[0])) { $k = $_[0] ? 'True' : 'False' }
elsif (ref \$_[0] eq 'GLOB') { $k = 'Glob' }
elsif (defined(my $t = builtin::reftype($_[0]))) { my $c = builtin::blessed($_[0]);
$k = !defined $c ? $plain{$t} // 'ScalarRef' : $c eq 'Regexp' ? 'Regex' : $t eq 'OBJECT' ? 'Object' : 'Blessed[Ref[' . ($object{$t} // 'Scalar') . ']]' }
else { my $s = "$_[0]"; my $number = builtin::created_as_number($_[0]);
$k = $s =~ /\A-?Inf\z/ ? $number ? 'Inf' : 'Str' : $s eq 'NaN' ? $number ? 'NaN' : 'Str'
: !$number && ($s !~ /\A-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:e[-+][0-9]+)?\z/ || $s + 0 ne $s) ? 'Str' : $s == int $s ? 'Int' : 'Num' }
print STDERR "\nPROBE $n $k\n" unless $seen{"$n $k"}++ }
package Unread; our $VERSION = 2; $INC{'Unread.pm'} = 1; my $calls = 0;
sub import { my $to = caller; shift; for my $name (map { $_ eq ':all' ? qw(time length lc) : $_ } @_) {
*{"${to}::$name"} = sub { $calls++ & 1 ? 'u' : [] } if $name =~ /^\w/ } } } `

// asksOf is the question at each probe of src.
func asksOf(src string) (questions []Question) {
	for _, m := range probe.FindAllStringSubmatchIndex(src, -1) {
		questions = append(questions, Question{Byte: m[0], Expr: src[m[2]:m[3]]})
	}
	return questions
}

// against analyses src and runs it with perl, and says at which probes the type leaves out what perl had. ran is how
// many answers perl gave.
func against(t *testing.T, perl, src string) (narrow []string, ran int) {
	t.Helper()
	questions := asksOf(src)
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions...)
	if err != nil {
		return nil, 0 // the chart refuses some that perl takes; its own tests are about those
	}
	n := -1
	instrumented := probes + probe.ReplaceAllStringFunc(src, func(s string) string {
		n++
		return fmt.Sprintf(" Probe::p(%d, scalar(%s));", n, questions[n].Expr)
	})
	file := filepath.Join(t.TempDir(), "program.pl")
	if err := os.WriteFile(file, []byte(instrumented), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var out strings.Builder
	cmd := exec.CommandContext(ctx, perl, file)
	cmd.Stderr = &out
	_ = cmd.Run() // a program may die: what it had until then counts
	for _, m := range regexp.MustCompile(`(?m)^PROBE (\d+) (.*)$`).FindAllStringSubmatch(out.String(), -1) {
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

func setting(name string, otherwise int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil {
		return n
	}
	return otherwise
}

// TestAskingChangesNothing: in a random program each question has the same answer asked alone as with all the others, and
// in whatever order the loop works.
func TestAskingChangesNothing(t *testing.T) {
	seed := setting("PVM_FLOW_SEED", 1)
	for i := range setting("PVM_FLOW_PROGRAMS", 200) {
		src := randomProgram(rand.New(rand.NewSource(seed + i)))
		questions := asksOf(src)
		p, asked, err := program("program.pl", []byte(src), cache, load.INC{}, questions)
		if err != nil {
			continue // as in against
		}
		all := newAnalysis(p, asked, questions, nil)
		shuffled := newAnalysis(p, asked, questions, rand.New(rand.NewSource(seed+i)))
		for q := range questions {
			if a, b := all.Type(q), shuffled.Type(q); !same(a, b) {
				t.Fatalf("seed %d: question %d is %s, and in another order %s\n%s", seed+i, q, a, b, src)
			}
		}
		one := int(seed+i) % len(questions)
		alone, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions[one])
		if err != nil {
			t.Fatal(err)
		}
		if a, b := all.Type(one), alone.Type(0); !same(a, b) {
			t.Fatalf("seed %d: question %d is %s, and asked alone %s\n%s", seed+i, one, a, b, src)
		}
	}
}

// TestAgainstPerl makes PVM_FLOW_PROGRAMS random programs, 200 where it is not set, from PVM_FLOW_SEED on.
func TestAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	seed, runs, ran, silent := setting("PVM_FLOW_SEED", 1), 0, 0, 0
	for i := range setting("PVM_FLOW_PROGRAMS", 200) {
		src := randomProgram(rand.New(rand.NewSource(seed + i)))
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
	t.Logf("%d answers of perl; %d runs gave none", ran, silent)
	if silent*6 > runs {
		t.Error("too many programs say nothing: a part of the generator may be wrong")
	}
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

// The parts of a random program. In each, V stands for a variable, W for the one last put for a V, E for an expression, C for a test, J for a jump out
// of a loop around it, B for statements, # for a number of its own, and a ? that starts a line for a probe.
var (
	literals = strings.Split("1|'abc'|[]|{}|undef|sub { 1 }|1.5|!!0|!!1|''|0|\\1|'10'|*STDOUT|1e20|qr/a/|'a9'|'3abc'|9**9**9|-sin(9**9**9)", "|")
	// expressions and statements are in groups, of which a program uses some.
	expressions = [][]string{
		{"V", "V", "(E || E)", "(E // E)", "(E && E)", "(C ? E : E)", "(V = E)", "(V ||= E)", "(V //= E)", "(V &&= E)"},
		{"do { V = E; E }", "do { if (C) { E } else { E } }", "do { E if C }", "do { E unless C }", "do { if (C) { E } elsif (C) { E } }", "do { B; E }", "(E, E)[0]", "(E, E)[1]", "do { 1; { E } }"},
		{"V++", "V--", "++V", "--V", "(V++ + (V = 2))", "-V", "(V x 2)", "(V . 'x')", "!V", "ref(E)", "(V += 1)", "length(V)", "(V == V)", "(1.5 % 2)"},
		{"(grep { C } V, V)[0]", "(map { E } 1, 2)[1]", "scalar(map { $_ = E } V, V)", "(sort { V = E; 0 } 1, 2)[0]", "(reverse V, V)[0]", "(map { C && J; E } V)[0]"},
		{"\"a@{[ V = E ]}\"", "\"V\"", "('aab' =~ s/a/V = E; 'z'/er)", "('ab' =~ /a(?{ V = [] })b/)", "('ab' =~ $re)", "(V =~ s/a/b/)", "chop(V)", "('ab' =~ /a(*{ V = [] })b/)", "('ab' =~ m'a(?{ V = [] })b')"},
		{"$fn->(V)", "id(E)", "sub { E }->()", "sub { $_[0] = E; 1 }->(V)", "\\V", "${\\V}", "(C && J)"},
		{"\\(id(E))", "\\id(E)", "(\\(E, id(E)))[1]", "(\\(id(E), V))[1]", "\\(C ? @main::a : E)", "\\(C ? V : V)", "(\\((E, E) x 2))[1]", "(\\(sort V, V))[0]", "${\\(V)}"},
		{"(keys(%main::h))[0]", "(keys(@main::a))[0]", "scalar(keys(@main::a))", "scalar(keys(%main::h))", "(each(%main::h))[0]", "scalar(each(@main::a))", "(split(/(x)|b/, 'abaxb'))[1]", "scalar(split(/,/, 'a,b'))",
			"substr(V, 1, 1)", "substr('ab', 5)", "scalar(readline(STDIN))", "(readline(STDIN))[0]", "exec({'/nonexistent'} 'x')", "vec('abcdefgh', 0, 64)", "hex('f' x 20)"},
		{"(V + E)", "(V - E)", "(V * E)", "(V / (V || 1))", "(V % (V || 1))", "(V ** V)", "(V <=> E)", "(V cmp E)", "(V & E)", "(V | E)", "(V ^ E)", "~V", "(V << 2)", "(V >> 1)", "(V lt E)", "(V &&= 3)", "+V", "-E", "abs(V)", "int(E)",
			"(V xor E)", "(V == E)", "(1 < V < 3)", "(V *= 2)", "(V -= V)", "(V /= 2)", "(V %= 3)", "(V **= 2)", "(V |= 1)", "(V .= E)", "(V x= 2)", "(V <<= 1)", "(V ^= V)", "do { no feature 'bitwise'; V | V }", "do { no feature 'bitwise'; ~V }"},
		{"time()", "length(V)", "lc(V)", "lc(E)", "CORE::time()"},
		{"bless([], 'O')", "bless([], 'O')", "sqrt(V)", "sin(V)", "cos(E)", "exp(V)", "log(V || 2)", "atan2(V, E)", "atan2(E, V)", "(-e V)", "(-s V)", "int(V)", "(V . E)", "(V % 1e20)"},
		{"eval { V = E; E }", "eval { die if C; V = E }", "eval q{V = E}", "(eval { E } // E)", "eval { C && J; E }"},
		{"$main::g", "($main::g = E)", "$main::a[0]", "($main::h{k} = E)", "$main::h{k}", "shift(@main::a)", "(push @main::a, E)"},
		{"K->new(E)", "K->new(V)->get", "K->new->set(V)", "bless([E], 'K')", "(ref V && builtin::blessed(V) && V->isa('K') ? V->get : E)",
			"(ref V && bless(V, 'K'))"},
		{"(sort V, E)[0]", "(sort(V, E))[0]", "(sort { $a cmp $b } V, E)[0]", "(sort by V, E)[0]", "(sort { $a .= 'x'; 0 } map { $_ } V, E)[0]", "(sort { $b <=> $a } (E, V))[-1]", "(sort(lst(E)))[0]", "(sort(lst(E), V))[0]", "(sort +lst(E))[0]", "(sort lst E)[0]",
			"(sort keys %main::h)[0]", "(reverse sort @main::a)[0]", "(sort map { E } 1, 2)[0]", "(sort grep { C } V, E)[0]", "(sort split /a/, V)[0]", "scalar(reverse sort V, E)", "do { my ($t) = sort(V, E); $t }"},
		{"(V =~ s/a/b/r)", "(E =~ s/\\A/b/r)", "(V =~ tr/a/b/r)", "((V =~ s/a/E/er) // E)", "9007199254740993", "(E == 9007199254740992)", "1000000000000000", "(1e15 . '')", "(V + 9007199254740993)"},
		{"scalar(localtime 0)", "(localtime 0)[5]", "scalar(split /a/, V)", "(split /a/, V)[0]", "scalar(stat '/')", "(stat '/')[2]", "scalar(reverse V, E)", "(reverse V, E)[0]", "scalar(keys %main::h)", "(keys @main::a)[0]",
			"(values %main::h)[0]", "(each %main::h)[1]", "scalar(each @main::a)", "scalar(%main::h)", "delete($main::h{k})", "(delete @main::h{'k', 'l'})[0]", "scalar(splice @main::a, 0, 1)", "select()", "readline(DATA)"},
	}
	statements = [][]string{
		{"V = E;", "V = E;", "V = E if C;", "V = E unless C;", "(V, V) = (E, E);", "(C ? V : V) = E;", "(V ||= V) = E;", "E;", "my V = E;",
			"if (C) {\nB}", "if (C) {\nB} else {\nB}", "if (C) {\nB} elsif (C) {\nB} else {\nB}", "my (V, V) = (V, E);", "J if C;"},
		{"L#: while (C) {\nB}", "L#: until (C) {\nB} continue {\nB}", "L#: {\nB}", "L#: for (my $i = 0; $i < 3; $i++) {\nB}", "L#: while (1) {\nB}",
			"do {\nB} while c();", "V = E while c();", "J if C;", "J if C;"},
		{"L#: for (V, E) {\nB}", "L#: foreach my V (V, V) {\nB}", "$_ = E for V, V;", "$_ = E for reverse V, V;", "$_ = E for (V, V) x 2;",
			"$_ = E for grep { C } V, V;", "$_ = E for sort { 0 } V, V;", "L#: for my (V, V) (V, E, V) {\nB}", "$_ = E for map { $_ } V;", "J if C;"},
		{"my $f# = sub {\nB};\n$f#->();", "$fn = sub { V = E } if C;", "$fn->();", "poke(V);", "f#(V);\nsub f# {\nB}", "sub f# {\nB}\nf#();", "$ref = \\V;\n$$ref = E;", "$ref->$* = E if ref $ref;"},
		{"V .= 'x';", "chop V;", "V++;", "V--;", "V = V++;", "V =~ tr/a/b/;", "vec(V, 0, 8) = 65;", "substr(V, 0, 0) = 'a' if defined V;", "$re = qr/a(?{ V = E })/;", "$re = qr/a(*{ V = E })/;", "'ab' =~ $re;"},
		{"$_ = E for substr(V, 0, 1);", "$_ = E for vec(V, 0, 8), V;", "L#: for (substr(V, 0, 1), V) {\nB}", "for my $e# (reverse substr(V, 0, 1)) { $e# = E; V = $e# if C; }",
			"(C ? substr(V, 0, 1) : V) = E;"},
		{"L#: for my V (@main::a, V) {\nB}", "L#: for my V ($main::a[0], $main::g) {\nB}", "$main::a[0] = E;", "$main::a[0] = E;", "$main::g = E;", "$_ = E for reverse @main::a;", "(C ? $main::a[0] : V) = E;"},
		{"my $h# = <<H#;\na @{[ V = E ]} V\nH#", "my $h# = <<'H#' . <<~\"I#\";\n@{[ V = [] ]}\nH#\n  @{[ V = {} ]}\n  I#", "eval {\nV = <<H# . 'a';\n@{[ V = [] ]}\nH#\n};",
			"eval { my $t# = \"a@{[ <<H# ]}\"; 1 };\n@{[ V = E ]}\nH#", "my $t# = \"a@{[ <<H# ]}\";\n@{[ V = E ]}\nH#"},
		{"format F# =\n@<< @<<\nV = E, V\n.\n$~ = 'F#';\nwrite;", "format G# =\n@*\nV\n.\n$~ = 'G#';\nwrite;"},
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
		{"package P#;", "package P# {\nB}", "our V = E;", "{\nour V;\nB}", "{\nlocal our V = E;\nB}", "$main::g = E;", "local $main::g = E;", "push @main::a, V;", "{\nlocal $_ = E;\nB}"},
		{"my $o# = K->new(V);\n$o#->set(E);\nV = $o#->get;", "$ref = K->new(\\V);", "${ $ref->get } = E if ref $ref eq 'K' && ref $ref->get eq 'SCALAR';", "V = bless {}, 'K';", "V = V;\nbless V, 'K' if ref V;", "V = V;\nbless V, 'K' if ref V;"},
		{"eval {\nB 1 };", "eval q{V = E};", "try {\nB} catch ($e) {\nB}", "{\ndefer {\nV = E;\n}\nB}", "eval q{J} if C;"},
		{"for my $e# (E, (4, V)) {\n? $e#\nW = E;\n}", "for my $e# (0, do { V }) {\n? $e#\nW = E;\n}", "for my $e# (0, (V) x 2) {\n? $e#\nW = E;\n}", "for my $e# (0, my (V, V) = (E, E)) {\n? $e#\nW = E;\n}",
			"for my $e# (1, ((V, V), 2)) {\n? $e#\nB}", "for my ($d#, $e#) (1, (V, E), V) {\n? $d#\n? $e#\nB}", "(V, my $t#) = (E, (W = E));\n? $t#", "(V, my $t#) = (E, (W = undef));\n? $t#", "(V, V) = ((V = E), E);", "(V, V) = (E, (E, V));", "(V, V) = (undef W, V = E);", "my ($u#) = (undef V, W = E);\n? $u#"},
		{"sub ok# :prototype() { return E if C; 1 }\nif (ok#) {\nV = E\n} else {\nV = E\n}", "sub ok# :prototype() { V = E; 0 }\nif (!ok#) {\n? W\nB}", "sub ok# :prototype() { eval { die if C; 1 } or return 0; 1 }\nV = E if !ok#;",
			"sub ok# :prototype() { for my $d (1, 2) { return 0 if C } 1 }\nV = E if !ok#();", "sub ok# :prototype() { if (C) { return E } 1 }\nV = ok#;", "sub ok# :prototype() { do { return E if C }; 1 }\nV = ok#;", "sub ok# :prototype() { while (C) { return E } 'a' }\nV = ok#;",
			"sub ok# :prototype() { C or return E; 1 }\nV = ok#;", "sub ok# :prototype() { no warnings; 'x'; 0 }\nV = E if ok#;\nV = ok#;", "sub ok# :prototype() { { return E if C } 1 }\nV = ok#;", "sub ok# :prototype() { 1 ? 0 : 1 }\nV = E if ok#;"},
		{"my ($k#) = sort { s/\\d//g for $a, $b; $a cmp $b } V, V;\n? $k#", "my ($k#) = sort { for ($a, $b) { $_ .= 'q' } 1 } map { $_ } 1, 26;\n? $k#", "my ($k#) = sort { map { $_ = [] } $a, $b; 1 } 1, V;\n? $k#", "my ($k#) = sort { ($a, $b) = map { \"$_ \" } $a, $b; 1 } 1, 2;\n? $k#",
			"sub app# { $_ .= 'x' for $a, $b; $a cmp $b }\nmy ($k#) = sort app# 1, V;\n? $k#", "sub app# { $_[0] .= 'x'; 1 }\nmy ($k#) = sort { app#($a) } 1, V;\n? $k#"},
		{"formline('^<< @<<', V, V);\n? W", "formline('^<<', V);", "formline('^##', V);", "$re = '^*';\nformline($re, V);", "formline('@<<', V);", "tie *F#, 'T';\nread F#, V, 1;", "V = do { use integer; bless([], 'O') <=> E };"},
		{"for my $k# (sort V, E) {\n? $k#\nB}", "for my $k# (sort keys %main::h) {\n? $k#\n}", "for (sort { $a cmp $b } V, E) {\nV = $_;\n}", "my ($k#) = sort(V, E);\n? $k#", "for my ($k#, $j#) (sort by V, E, V) {\n? $k#\n? $j#\n}",
			"$main::h{E} = E;", "$_ = 'a' for sort V, V;", "my ($k#) = sort { $a .= 'x'; 0 } map { $_ + 1 } 1, V;\n? $k#", "sub app# { $b = [] if ::c(); 0 }\nmy ($k#) = sort app# map { $_ + 1 } 1, V;\n? $k#", "for my $k# (sort(lst(E))) {\n? $k#\n}"},
		{"sub out# :prototype() { return E }\nV = out#();", "sub out# :prototype() { return E if C; V = E }\nV = out#() if C;", "sub out# :prototype() { die 'a' }\nV = eval { out#() };", "sub out# :prototype() { exit 1 }\nexit out#() if C && C;",
			"L#: while (C) {\nsub out# :prototype() { return 1 while c(); 2 }\nV = E if out#();\nB}", "L#: for (V) {\nsub out# :prototype() { next }\nB}", "sub out# :prototype() { if (N1) { return E } else { return } }\nV = out#;", "sub out# :prototype() { do { return 0 } }\nV = E if out#;"},
		{"open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#>) {\n? W\n}\n? W", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#> // 0) {\n? W\n}\n? W", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (V = <$f#> && 0) {\n? W\n}\n? W",
			"open my $f#, '<', \\\"a\\n0\\n\";\nL#: while (<$f#> =~ /a/) {\nB}", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile (readline $f#) {\nV = $_;\n}", "open my $f#, '<', \\\"a\\n0\\n\";\n1 while V = <$f#>;\n? W",
			"open my $f#, '<', \\\"a\\n0\\n\";\nV = $_ while <$f#>;", "open my $f#, '<', \\\"a\\n0\\n\";\nwhile ((V = readline($f#)) ne \"0\\n\") {\n? W\n}\n? W", "open my $f#, '<', \\\"a\\n0\\n\";\nuntil (V = <$f#>) {\n? W\n}\n? W",
			"while (defined(V = shift @main::a)) {\n? W\n}", "for (; V = each %main::h;) {\n? W\n}\n? W", "while (V = (each @main::a) . 'a') {\n? W\nlast;\n}", "open my $f#, '<', \\\"a\\n0\\n\";\nmy ($t#) = <$f#>;\n? $t#\nV = <$f#>;"},
		{"V = E if 9007199254740993 != 9007199254740992;", "V = E if 1000000000000000 . '' eq '1e+15';", "V = E unless 1e15 + 1 eq '1e+15';", "V = E if 9223372036854775807 == 9223372036854775806;"},
		{"tie *F#, 'T';\nV = <F#>;", "tie *F#, 'T';\nV = E while V = <F#>;", "tie *F#, 'T';\nV = close(F#);", "tie *F#, 'T';\nV = (print F# E);", "tie *F#, 'T';\nV = eof(F#);", "tie my %h#, 'T';\nV = %h#;", "tie my %h#, 'T';\nV = E if %h#;"},
		{"goto M# if C;\nB\nM#: V = E;", "if (c()) { M#: V = E }\ngoto M# if c() && $main::n++ < 60;"},
	}
	tests = []string{"c()", "c()", "c()", "V", "defined V", "ref V", "!V", "(C && C)", "(C || C)", "(c() xor C)", "ref V eq 'ARRAY'", "(V = E)", "E", "not(C)",
		"builtin::reftype(V)", "builtin::reftype(V) eq 'HASH'", "builtin::blessed(V)", "defined builtin::blessed(V)", "builtin::is_bool(V)",
		"V isa K", "ref V eq 'K'", "ref V ne 'ARRAY'", "builtin::reftype(V) ne 'HASH'", "builtin::reftype(\\V) eq 'GLOB'"}
)

var constantName = regexp.MustCompile(`\bN[013SENU]\b`)

// maker makes one random program.
type maker struct {
	*rand.Rand
	exprs, stmts []string
	labels       []string
	fresh        int
}

func randomProgram(r *rand.Rand) string {
	m := &maker{Rand: r}
	some := func(groups [][]string) (out []string) { // few at a time, or what one of them does hides the others
		out = append(out, groups[0]...)
		for _, g := range groups[1:] {
			if m.Intn(3) == 0 {
				out = append(out, g...)
			}
		}
		return out
	}
	m.exprs, m.stmts = some(expressions), some(statements)
	src := "use v5.40; no warnings; no strict 'refs'; use feature qw(try defer bareword_filehandles);\n" +
		"my $c = " + strconv.Itoa(m.Intn(1<<30)) + "; sub c { $c = ($c * 1103515245 + 12345) % 2147483648; return $c & 65536 }\n" +
		"sub id { $_[0] } sub poke { $_[0] = c() ? [] : 'k' if c() } sub by { $a cmp $b } sub lst { (c() ? {} : 'l', $_[0]) } my $fn = sub { 1 }; my $re = 'a'; my $ref;\n"
	if m.Intn(3) == 0 {
		src += "use Unread " + m.pick([]string{"qw(time length)", "('time', 'lc')", "(qw(lc), 'length')", "1.0 qw(time lc)", "':all'", "'time', -as => ['x']", "map { $_ } 'length'"}) + ";\n"
	}
	body := m.fill("B", 3) + m.fill("B", 3)
	if constantName.MatchString(body) {
		src += "use constant { N0 => 0, N1 => 1, N3 => 3, NS => 'k', NE => '', NN => 'nan', NU => undef };\n"
	}
	if strings.Contains(body, "'O'") {
		src += "package O { use overload map({ $_ => sub { ::c() ? [] : 'o' } } qw(-X sqrt sin cos exp log atan2 int abs neg + - * / % ** x . <=> cmp bool \"\" 0+)), fallback => 1 }\n"
	}
	if strings.Contains(body, "'T'") {
		src += "package T { sub TIEHANDLE { bless [] } sub TIEHASH { bless [] } sub READLINE { ::c() ? [] : undef } sub CLOSE { [] } sub PRINT { {} } sub READ { $_[1] = [] if ::c(); 1 } sub EOF { \\1 } sub SCALAR { ::c() ? [] : 0 } }\n"
	}
	if strings.Contains(body, "'K'") || strings.Contains(body, "K->") {
		src += "package K { sub new { bless { v => $_[1] }, $_[0] } sub get { ref $_[0] && builtin::reftype($_[0]) eq 'HASH' ? $_[0]{v} : 1 } sub set { $_[0]{v} = $_[1]; $_[1] = [] if ::c(); 1 } }\n" + m.start() + body
	} else {
		src += m.start() + body
	}
	return src
}

func (m *maker) start() string {
	return "my ($p, $q, $r, $s) = (" + strings.Join([]string{m.pick(literals), m.pick(literals), m.pick(literals), m.pick(literals)}, ", ") + ");\n"
}

func (m *maker) pick(from []string) string { return from[m.Intn(len(from))] }

var part = regexp.MustCompile(`\b[VWECJB]\b|#|(?m:^\? )`)

// fill puts something in each place of s, nested up to depth deep.
func (m *maker) fill(s string, depth int) string {
	m.fresh++
	own := strconv.Itoa(m.fresh)
	loop, last := strings.HasPrefix(s, "L#:"), "$p"
	return part.ReplaceAllStringFunc(s, func(p string) string {
		switch p {
		case "V":
			last = m.pick([]string{"$p", "$q", "$r", "$s"})
			return last
		case "W":
			return last
		case "? ":
			return "#? "
		case "E":
			if depth <= 0 || m.Intn(3) == 0 {
				return m.pick(append([]string{"$p", "$q"}, literals...))
			}
			return m.fill(m.pick(m.exprs), depth-1)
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
		out := ""
		if loop || strings.HasPrefix(s, "do") {
			out = "exit if $main::n++ > 60;\n"
		}
		for range 1 + m.Intn(3) {
			if depth > 0 {
				out += m.fill(m.pick(m.stmts), depth-1) + "\n"
			} else {
				out += m.fill("V = E;\n", 0)
			}
			out += "#? " + m.fill("V", 0) + "\n"
		}
		return out
	})
}
