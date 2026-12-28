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
: !$number && ($s !~ /\A-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:e[-+][0-9]+)?\z/ || $s + 0 ne $s) ? 'Str' : $s == int $s ? 'Int' : 'Num' }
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
	return leftOut(t, a, src, questions, out.String())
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

// TestAgainstPerl makes PVM_FLOW_PROGRAMS random programs, 200 where it is not set, from PVM_FLOW_SEED on.
func TestAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	seed, ran, silent := setting("PVM_FLOW_SEED", 1), 0, 0
	for i := range setting("PVM_FLOW_PROGRAMS", 200) {
		src := randomProgram(rand.New(rand.NewSource(seed + i)))
		for _, perl := range strings.Split(perls, ":") {
			narrow, n := against(t, perl, src)
			ran += n
			if n == 0 { // it died first, or it is no program for perl or for the chart
				silent++
			}
			if len(narrow) > 0 {
				t.Errorf("seed %d, %s:\n%s\n%s", seed+i, perl, strings.Join(narrow, "\n"), src)
			}
		}
	}
	t.Logf("%d answers of perl; %d runs gave none", ran, silent)
	if ran < 10*silent {
		t.Error("too few programs run")
	}
}

// The parts of a random program. In each, V stands for a variable, P for an element, A for an array, E for an expression, C for a test, J for a jump out
// of a loop around it, B for statements, and # for a number of its own.
var (
	literals = strings.Split("1|'abc'|[]|{}|undef|sub { 1 }|1.5|!!0|!!1|''|0|\\1|'10'|*STDOUT|1e20|qr/a/", "|")
	// expressions and statements are in groups, of which a program uses some.
	expressions = [][]string{
		{"V", "V", "(E || E)", "(E // E)", "(E && E)", "(C ? E : E)", "(V = E)", "(V ||= E)", "(V //= E)", "(V &&= E)"},
		{"do { V = E; E }", "do { if (C) { E } else { E } }", "do { E if C }", "do { B; E }", "(E, E)[0]", "(E, E)[1]", "do { 1; { E } }"},
		{"V++", "V--", "++V", "--V", "(V++ + (V = 2))", "-V", "(V x 2)", "(V . 'x')", "!V", "ref(E)", "(V += 1)", "length(V)", "(V == V)", "(1.5 % 2)"},
		{"(grep { C } V, V)[0]", "(map { E } 1, 2)[1]", "scalar(map { $_ = E } V, V)", "(sort { V = E; 0 } 1, 2)[0]", "(reverse V, V)[0]", "(map { C && J; E } V)[0]"},
		{"\"a@{[ V = E ]}\"", "\"V\"", "('aab' =~ s/a/V = E; 'z'/er)", "('ab' =~ /a(?{ V = [] })b/)", "('ab' =~ $re)", "(V =~ s/a/b/)", "chop(V)", "('ab' =~ /a(*{ V = [] })b/)", "('ab' =~ m'a(?{ V = [] })b')"},
		{"$fn->(V)", "id(E)", "sub { E }->()", "sub { $_[0] = E; 1 }->(V)", "\\V", "${\\V}", "(C && J)"},
		{"\\(id(E))", "\\id(E)", "(\\(E, id(E)))[1]", "(\\(id(E), V))[1]", "\\(C ? @main::a : E)", "\\(C ? V : V)", "(\\((E, E) x 2))[1]", "(\\(sort V, V))[0]", "${\\(V)}"},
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
	}
	statements = [][]string{
		{"V = E;", "V = E;", "V = E if C;", "V = E unless C;", "(V, V) = (E, E);", "(C ? V : V) = E;", "(V ||= V) = E;", "E;", "my V = E;",
			"if (C) {\nB}", "if (C) {\nB} else {\nB}", "if (C) {\nB} elsif (C) {\nB} else {\nB}", "my (V, V) = (V, E);", "J if C;"},
		{"L#: while (C) {\nB}", "L#: until (C) {\nB} continue {\nB}", "L#: {\nB}", "L#: for (my $i = 0; $i < 3; $i++) {\nB}", "L#: while (1) {\nB}",
			"do {\nB} while c();", "V = E while c();", "J if C;", "J if C;"},
		{"L#: for (V, E) {\nB}", "L#: foreach my V (V, V) {\nB}", "$_ = E for V, V;", "$_ = E for reverse V, V;", "$_ = E for (V, V) x 2;",
			"$_ = E for grep { C } V, V;", "$_ = E for sort { 0 } V, V;", "L#: for my (V, V) (V, E, V) {\nB}", "$_ = E for map { $_ } V;", "J if C;"},
		{"my $f# = sub {\nB};\n$f#->();", "$fn = sub { V = E } if C;", "$fn->();", "poke(V);", "f#(V);\nsub f# {\nB}", "sub f# {\nB}\nf#();", "$ref = \\V;\n$$ref = E;", "$ref->$* = E if ref $ref;"},
		{"push A => E;", "A = (V => E);", "bless V => 'K' if ref V;", "pipe(my ($p#, $q#));\nV = $q#;", "pipe(V, V);", "pipe((V, P));", "my %b#;\nBEGIN { $b#{k} = E }\nV = $b#{k};", "BEGIN { V = E }",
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
		{"goto M# if C;\nB\nM#: V = E;", "if (c()) { M#: V = E }\ngoto M# if c() && $main::n++ < 60;"},
		// ways to reach a place that is not named: each writes, and is read after
		{"sub n# { $_ = E if C }\nn#() for V, A;", "sub n# { $_ = E }\nfor (V) {\nn#();\nV = $_;\n}", "sub n# { chop; tr/a/b/ }\nn#() for V;", "$_ = V;\nsub n# { $_ = E }\nn#();\nV = $_;", "sub n# { $_ = E }\nn#() for values %h;",
			"for (P) {\n$fn->();\nmy $n# = sub { $_ = E };\n$n#->();\n}", "our $j#;\nsub n# { $j# = E }\nfor $j# (V, A) { n#() }", "{\nlocal *_ = \\V;\n$_ = E;\n}", "my @t# = map { sub { $_ = E }->(); $_ } A;\nV = $t#[0];"},
		{"try {\nB die E;\n} catch ($e) {\nV = $e;\n}", "try { die { k => V } } catch ($e) {\nV = $e;\nV = $e->{k} if ref $e;\n}", "sub y# { die E }\ntry { y#() } catch ($e) {\nV = $e;\n$e = E;\nV = $e;\n}", "V = sub { try { die E } catch ($e) { return $e } }->();"},
		{"my $t# = sub { $_[0] = E if C; E };\nsub g# { goto $t# if C; E }\nV = g#(V);", "sub g# { $_[0] = E; goto \\&id }\nV = g#(V);", "my %t# = (a => sub { V = E; E });\nV = sub { goto $t#{a} }->(V);", "V = sub { goto &$sub }->(V, E);"},
		{"our $w#;\n*w# = \\V;\n$w# = E;", "our @w#;\n*w# = \\A;\npush @w#, E;\n$w#[0] = E;", "our %w#;\n*w# = \\%h;\n$w#{k} = E;", "our $w#;\n{\nlocal *w# = \\V;\n$w# = E;\nB}", "our $w#;\n*w# = \\V;\nV = E;\nV = $w#;", "our @w#;\n*w# = \\A;\n@w# = (E, E);\nV = $w#[1];",
			"sub w# { 1 }\n*w# = sub { V = E };\nw#();", "our $w#;\n*w# = \\P;\nchop $w#;", "our $w#;\n*{'w#'} = \\V;\nfor $w# (V) { V = E }"},
		{"no strict 'refs';\nmy $m# = 'main::a';\npush @$m#, E;\n$m#->[0] = E;\nV = $main::a[0];", "no strict 'refs';\n@{'main::a'} = (E, V);\nV = $main::a[1];", "no strict 'refs';\nmy $m# = 'main';\n${\"${m#}::h\"}{k} = E;\nV = $main::h{k};",
			"push @{*main::a{ARRAY}}, E;\n*main::a{ARRAY}->[0] = E;", "no strict 'refs';\nV = ${'main::g'};\n${'main::g'} = E;\nV = $main::g;", "no strict 'refs';\n@main::a = (E, E);\nmy $m# = \\@{'main::a'};\nV = $m#->[0];\n$m#->[1] = E;"},
		{"sub p# { push @_, E; $_[0] = E if C; }\nsub q# { &p#; $_[c() ? 0 : -1] }\nV = q#(V);", "sub p# { @_ = (E) }\nsub q# { &p#; my ($x) = @_; $x }\nV = q#(V);", "sub p# { unshift @_, E }\nsub q# { my $x = $_[0]; &p#; $_[0] }\nV = q#(E);", "sub q# { &$sub; $_[0] = E; @_ }\nV = (q#(V))[0];"},
		{"sub u# :prototype(_) { $_[0] = E if C; my $x = shift; $x }\nfor (E, V) { V = u#; }", "sub u# :prototype($;_) { $_[1] }\n$_ = E;\nV = u#(V);", "sub u# :prototype(\\@) { $_[0][0] = E; $_[0] }\nV = u#(@a);"},
		{"tie $$ref, 'T' if ref $ref eq 'SCALAR';", "tie $_, 'T' for V;\nV = E;", "sub { tie $_[0], 'T' }->(V);\nV = E;", "tie $h{k}, 'T';", "my $r# = \\@a;\ntie $r#->[0], 'T';", "tie V, 'T';",
			"for my $z# (V, P) {\n$z# = E;\nV = $z#;\nB\ntie V, 'T' if C;\n}", "for my $z# (A) {\n$z# = E;\nV = $z#;\nB\ntie P, 'T' if C;\n}"},
		{"my ($x#) = \\(my @y#);\nV = $x#;", "my $x#;\nV = qq'$x#->[0][1]';\nV = $x#;", "sub z# { 1 }\nundef &z#;\nV = z#(V);", "$_ = C ? 0 : 2 for $#a;", "my $r# = \\$#a;\n$$r# = 0;\nV = $a[1];", "sub { $_[0] = 0 }->($#a);", "V = (sort { $a = E; 0 } A)[0];",
			"use feature 'refaliasing';\n\\my $x# = \\V;\n$x# = E;", "use feature 'refaliasing';\nfor \\my $x# (\\(V, V)) { $x# = E }", "open my $o#, '>', \\V;\nprint $o# 'x';\nclose $o#;", "open my $o#, '<', \\'ab';\nwhile (<$o#>) { V = $_; }"},
		{"$_ = E for sort A;", "A = sort A;", "V = (sort map { E } A)[0];", "sub { $_[0] = E }->(sort(A));", "sub a# { $a = E if C; 1 }\nmy @s# = sort a# A;\nV = $s#[0];", "sub a# :prototype($$) { $_[1] = E; 1 }\nmy @s# = sort a# A;",
			"chop(A);", "chomp(%h);", "chop(my @s# = (E, E));\nV = $s#[1];"},
		{"my $r# = \\vec(V, 0, 8);\nB\n$$r# = 65;", "my $r# = \\substr(P, 0, 1);\n$$r# = E;", "sub { ${$_[0]} = 66 }->(\\vec(P, 0, 8));", "$ENV{A} = E;\nV = $ENV{A};", "($ENV{A}, $ENV{B}) = (E, E);\nV = $ENV{B};"},
		{"our $w# = E;\n${*w#} = E;\nV = $w#;", "our $w# = E;\nmy $m# = *w#;\n$$m# = E;\nV = $w#;", "our @w# = E;\npush @{*w#}, E;\nV = $w#[-1];", "our $w# = E;\n$main::{w#} = \\V;\n$w# = E;", "our $w# = E;\n${$main::{w#}} = E;\nV = $w#;"},
		{"$p = bless [], 'D';\n$p->{k} = E;\n$h{l} = E;", "$q = bless sub { 1 }, 'D';\n$q->[0] = E;\n$q->[1] = E;", "my $o# = bless {}, 'D';\npush @$o#, E;\n$$o# = E;\nV = $o#->(V, E);"},
	}
	tests = []string{"c()", "c()", "c()", "V", "defined V", "ref V", "!V", "(C && C)", "(C || C)", "(c() xor C)", "ref V eq 'ARRAY'", "(V = E)", "E", "not(C)"}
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

// maker makes one random program.
type maker struct {
	*rand.Rand
	exprs, stmts []string
	labels       []string
	fresh        int
	borrowed     bool // elements are, by a part around this one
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
	src := "use v5.40; no warnings; " + m.pick([]string{"no strict 'refs'; ", ""}) + "use feature qw(try defer keyword_any keyword_all);\n" +
		"my $c = " + strconv.Itoa(m.Intn(1<<30)) + "; sub c { $c = ($c * 1103515245 + 12345) % 2147483648; return $c & 65536 }\n" +
		"sub id { $_[0] } sub poke { $_[0] = c() ? [] : 'k' if c() } my $fn = sub { 1 }; my $re = 'a'; my $ref; my $sub = sub { $_[0] };\n" +
		"sub two { ($_[1], $_[0]) } use List::Util (); sub given :prototype(&@) { my $b = shift; local $_ = $_[0]; $b->(@_) } sub swap { @_[0, 1] = @_[1, 0]; $_[0] } sub rec { my ($x, $n) = @_; return $n > 0 ? rec($n > 1 ? $x : [], $n - 1) : $x }\n"
	if m.Intn(3) == 0 {
		src += "use Unread " + m.pick([]string{"qw(time length)", "('time', 'lc')", "(qw(lc), 'length')", "1.0 qw(time lc)", "':all'", "'time', -as => ['x']", "map { $_ } 'length'"}) + ";\n"
	}
	body := m.fill("B", 3) + m.fill("B", 3)
	for range m.Intn(3) {
		body += m.fill("B", 1+m.Intn(2))
	}
	if strings.Contains(body, "block_it") {
		src += "use Unread qw(block_it);\n"
	}
	if strings.Contains(body, "KK->") {
		src += "use constant KK => sub { $_[0] };\n"
	}
	if strings.Contains(body, "'S'") {
		src += "package S { sub TIEHASH { bless [] } sub TIESCALAR { bless [] } sub STORE { ${$_[-1]} = [] if ref $_[-1] eq 'SCALAR' } sub FETCH { ::c() ? [] : 'f' } sub FIRSTKEY { [] } sub NEXTKEY { } }\n"
	}
	if strings.Contains(body, "'T'") {
		src += "package T { sub TIESCALAR { bless [] } sub FETCH { ::c() ? [] : 'f' } sub STORE { } }\n"
	}
	if strings.Contains(body, "undef &") {
		src += "our $AUTOLOAD; sub AUTOLOAD { ::c() ? [] : 1 }\n"
	}
	if strings.Contains(body, "'O'") {
		src += "package O { use overload map({ $_ => sub { ::c() ? [] : 'o' } } qw(-X sqrt sin cos exp log atan2 int abs neg + - * / % ** x . <=> cmp bool \"\" 0+)), fallback => 1 }\n"
	}
	start := m.start()
	if strings.Contains(body, "'D'") {
		start += "package D { use overload '@{}' => sub { \\@a }, '%{}' => sub { \\%h }, '${}' => sub { \\$r }, '&{}' => sub { sub { $_[0] = $_[1] } } }\n"
	}
	if strings.Contains(body, "'K'") || strings.Contains(body, "K->") {
		src += "package K { sub new { bless { v => $_[1] }, $_[0] } sub get { ref $_[0] && builtin::reftype($_[0]) eq 'HASH' ? $_[0]{v} : 1 } sub set { $_[0]{v} = $_[1]; $_[1] = [] if ::c(); 1 } }\n" + start + body
	} else {
		src += start + body
	}
	return src
}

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

var part = regexp.MustCompile(`\b[VPAECJB]\b|\$#a|#`)

// fill puts something in each place of s, nested up to depth deep.
func (m *maker) fill(s string, depth int) string {
	m.fresh++
	own := strconv.Itoa(m.fresh)
	loop := strings.HasPrefix(s, "L#:")
	around := m.borrowed
	defer func() { m.borrowed = around }()
	m.borrowed = around || borrows.MatchString(s)
	return part.ReplaceAllStringFunc(s, func(p string) (out string) {
		defer func() { m.borrowed = m.borrowed || lists.MatchString(s) && lent.MatchString(out) }()
		switch p {
		case "V":
			return m.pick([]string{"$p", "$q", "$r", "$s"})
		case "$#a":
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
