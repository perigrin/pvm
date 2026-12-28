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

// against analyses src and runs it with perl, and says at which probes the type leaves out what perl had. ran is how
// many answers perl gave.
func against(t *testing.T, perl, src string, args ...string) (narrow []string, ran int) {
	t.Helper()
	var questions []Question
	for _, m := range probe.FindAllStringSubmatchIndex(src, -1) {
		questions = append(questions, Question{Byte: m[0], Expr: src[m[2]:m[3]]})
	}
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
	cmd := exec.CommandContext(ctx, perl, append([]string{"-Itestdata", file}, args...)...)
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
	setting := func(name string, otherwise int64) int64 {
		if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil {
			return n
		}
		return otherwise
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

// The parts of a random program. In each, V stands for a variable, E for an expression, C for a test, J for a jump out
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
		{"package P#;", "package P# {\nB}", "our V = E;", "{\nour V;\nB}", "{\nlocal our V = E;\nB}", "$main::g = E;", "local $main::g = E;", "push @main::a, V;", "{\nlocal $_ = E;\nB}"},
		{"my $o# = K->new(V);\n$o#->set(E);\nV = $o#->get;", "$ref = K->new(\\V);", "${ $ref->get } = E if ref $ref eq 'K' && ref $ref->get eq 'SCALAR';", "V = bless {}, 'K';", "V = V;\nbless V, 'K' if ref V;", "V = V;\nbless V, 'K' if ref V;"},
		{"eval {\nB 1 };", "eval q{V = E};", "try {\nB} catch ($e) {\nB}", "{\ndefer {\nV = E;\n}\nB}", "eval q{J} if C;"},
		{"goto M# if C;\nB\nM#: V = E;", "if (c()) { M#: V = E }\ngoto M# if c() && $main::n++ < 60;"},
	}
	tests = []string{"c()", "c()", "c()", "V", "defined V", "ref V", "!V", "(C && C)", "(C || C)", "(c() xor C)", "ref V eq 'ARRAY'", "(V = E)", "E", "not(C)"}
)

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
	src := "use v5.40; no warnings; no strict 'refs'; use feature qw(try defer);\n" +
		"my $c = " + strconv.Itoa(m.Intn(1<<30)) + "; sub c { $c = ($c * 1103515245 + 12345) % 2147483648; return $c & 65536 }\n" +
		"sub id { $_[0] } sub poke { $_[0] = c() ? [] : 'k' if c() } my $fn = sub { 1 }; my $re = 'a'; my $ref;\n"
	if m.Intn(3) == 0 {
		src += "use Unread " + m.pick([]string{"qw(time length)", "('time', 'lc')", "(qw(lc), 'length')", "1.0 qw(time lc)", "':all'", "'time', -as => ['x']", "map { $_ } 'length'"}) + ";\n"
	}
	body := m.fill("B", 3) + m.fill("B", 3)
	if strings.Contains(body, "'O'") {
		src += "package O { use overload map({ $_ => sub { ::c() ? [] : 'o' } } qw(-X sqrt sin cos exp log atan2 int abs neg + - * / % ** x . <=> cmp bool \"\" 0+)), fallback => 1 }\n"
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

var part = regexp.MustCompile(`\b[VECJB]\b|#`)

// fill puts something in each place of s, nested up to depth deep.
func (m *maker) fill(s string, depth int) string {
	m.fresh++
	own := strconv.Itoa(m.fresh)
	loop := strings.HasPrefix(s, "L#:")
	return part.ReplaceAllStringFunc(s, func(p string) string {
		switch p {
		case "V":
			return m.pick([]string{"$p", "$q", "$r", "$s"})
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
