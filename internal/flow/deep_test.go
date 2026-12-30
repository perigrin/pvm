// ABOUTME: Tests that the work on a program that repeats one construct inside another, or after it, does not grow by a
// ABOUTME: factor for each time that it does.

package flow

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

// TestDepth counts steps, not time. In each program « » is what stands n times, and # the number of the time; what stands
// in « | » is the part before and the part after, n times each, around what follows it up to the next ¦.
func TestDepth(t *testing.T) {
	for name, src := range map[string]string{
		"equal keys":              "my $x = shift; print $x->«{a}»;",
		"different keys":          "my $x = shift; print $x->«{k#}»;",
		"indexes":                 "my $x = shift; print $x->«[1]»;",
		"keys and indexes":        "my $x = shift; print $x->«{a}[0]»;",
		"keys in a variable":      "my ($x, $i) = @_; print $x->«{$i}»;",
		"from a hash":             "my %x; $x«{a}» = 1; print $x«{a}»;",
		"a path is written":       "my $x = shift; $x->«{a}» = 1; print $x->«{a}»;",
		"another is written":      "my $x = shift; $x->«{b}» = 1; print $x->«{a}»;",
		"a path with indexes":     "my $x = shift; $x->«{a}[1]» = []; print $x->«{a}[1]»;",
		"a path of its own":       "my $x = {}; $x->«{k#}» = 1; print $x->«{k#}»;",
		"a push at a path":        "my $x = shift; push @{$x->«{a}»}, 1; print $x->«{a}»[0];",
		"a delete at a path":      "my $x = shift; delete $x->«{a}»; print $x->«{a}»;",
		"a test of a path":        "my $x = shift; if ($x->«{a}») { print $x->«{a}» }",
		"a path that a sub gets":  "sub f { shift } my $x = f(); $x->«{a}»++; f($x); print $x->«{a}»;",
		"a path in a loop":        "my $x = shift; for (@ARGV) { $x->«{a}» = $x->«{b}»; }",
		"a path in a key":         "my $x = shift; «$x->{|}»a¦ = 1; print «$x->{|}»a¦;",
		"derefs":                  "my $x = shift; print «$»$x;",
		"derefs in blocks":        "my $x = shift; print «${|}»$x¦;",
		"derefs of arrays":        "my $x = shift; print «@{|->[0]}»$x¦;",
		"derefs written":          "my $x = shift; «$»$x = 1; print «$»$x;",
		"references":              "my $v = 1; my $x = «\\»$v; print «$»$x;",
		"nested hashes":           "my $x = «{ a => | }»1¦; print $x->«{a}»;",
		"nested arrays":           "my $x = «[ 1, | ]»2¦; print $x->«[1]»;",
		"nested data, written":    "my $x = «{ a => [ | ], b => 1 }»1¦; $x«->{a}[0]» = 2; print $x«->{a}[0]»;",
		"copies":                  "my $x = shift; «my $y# = $x->{a}; $x = $y#; $x->{b}{c} = 1;» print $x;",
		"calls of code":           "my $x = shift; print $x->«(1)»;",
		"methods":                 "my $x = shift; print $x«->a»;",
		"methods that are known":  "package A; sub a { $_[0]{z} = $_[1]; return $_[0] } sub new { bless {} } package main; my $x = A->new; print $x«->a(1)»;",
		"calls in calls":          "sub a { return $_[0] } my $x = «a(|)»1¦;",
		"?: after ?:":             "my $x = shift; my $y = «$x == # ? 1 : »2; print $y;",
		"?: in ?:":                "my $x = shift; my $y = «($x ? | : [])»1¦; print $y;",
		"?: in a test":            "my $x = shift; my $y = «(| ? 1 : 0)»$x¦; print $y;",
		"//":                      "my $x = shift; my $y = «$x->{k#} // »2; print $y;",
		"&& and ||":               "my $x = shift; print 1 if «(ref $x || defined $x && |)»$x¦; print $x;",
		"map in map":              "my @x = @_; my @y = «map { | } @x»$_¦; print @y;",
		"map of map":              "my @y = «map { $_ => 1 } grep { defined } sort { $a <=> $b } »@_; print @y;",
		"subs in subs":            "my $v = 1; my $x = «sub { my $q = shift; $v = $q; return | }»$v¦; $x->(1); print $v;",
		"closures over closures":  "my $f = sub { 1 }; «my $g# = $f; $f = sub { $g#->($g#->(@_)) };» print $f->();",
		"joined strings":          "my $x = shift; my $y = «$x . $x->{k#} . »'a'; print $y;",
		"a string of many parts":  "my $x = shift; my $y = \"«$x->{a} $x->[1] »\"; print $y;",
		"strings in strings":      "my $x = shift; my $y = «qq{@{[|]}}»$x¦; print $y;",
		"groups":                  "my $x = shift; print $1 if $x =~ /«(a|b)»/;",
		"groups in groups":        "my $x = shift; print $1 if $x =~ /«(?:|*x)+»(a)¦/;",
		"matches":                 "my $x = shift; «if ($x =~ /(a)/) { print $1 }» print $1;",
		"lists assigned":          "my $x = shift; my («$a#,») = («$x,»); («$a#,») = reverse («$a#,»); print $a0;",
		"lists assigned in lists": "my ($a, $b); «(($a, $b) = |)»(1, [])¦; print $a;",
		"if in if":                "my $x = shift; my $y; «if ($x) { $y = 1; | } else { $y = {} }»$y = [];¦ print $y;",
		"loops in loops":          "my $x = shift; my $y; «while ($x) { $y = $x; | }»$x = [];¦ print $y;",
		"evals in evals":          "my $x = shift; my $y; «eval { $y = $x; | $y = 1; };»$x = [];¦ print $y;",
		"local in local":          "our $v = shift; «{ local $v = $v; | }»$v = [];¦ print $v;",
	} {
		t.Run(name, func(t *testing.T) {
			steps := func(n int) int {
				a, err := Analyze("program.pl", []byte(repeated(t, src, n)), cache, load.INC{})
				if err != nil {
					t.Fatalf("%v in %s", err, repeated(t, src, n))
				}
				return a.run.steps
			}
			six, eight := steps(6), steps(8)
			if eight > 4*six { // by the cube of the depth it is 2.4 times as much
				t.Fatalf("%d steps for 6 and %d for 8", six, eight)
			}
			if n := steps(20); n > 60*six {
				t.Errorf("%d steps for 6 and %d for 20", six, n)
			}
		})
	}
}

// TestManyClasses: where a class is not known, each operator may call a sub of each class. The work grows with these
// pairs, and each sub is not asked by each operator again whenever one of them gives more.
func TestManyClasses(t *testing.T) {
	src := `«package C# { use overload '+' => sub { my ($s, $o) = @_; bless [$s->[0] + 1], 'C#' }, '""' => sub { "c" }; sub new { my $c = shift; bless [@_], $c } }
»my @o = («C#->new(#), »); for my $o (@o) { my $x = $o + 1; my $s = "$o"; }`
	steps := func(n int) int {
		a, err := Analyze("program.pl", []byte(repeated(t, src, n)), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		return a.run.steps
	}
	if one, two := steps(50), steps(100); two > 5*one/2 {
		t.Errorf("%d steps for 50 classes and %d for 100", one, two)
	}
}

// TestDemandsOfManySubs: what the subs ask of their parameters is found with work that grows with the program, however
// long the way from a call to the read is, or the way through a sub.
func TestDemandsOfManySubs(t *testing.T) {
	for name, src := range map[string]string{
		"a chain of subs":        "«sub f# { my $x = shift; g($x) } »sub g { my $x = shift; $x + 1 } f0(1);",
		"a sub of many branches": "sub f { my ($x, $y) = @_; my $r = 0; if ($x eq 'k') { $r = $y } «elsif ($x eq 'k#') { $r = $y + # } »$r } f('a', 1);",
	} {
		t.Run(name, func(t *testing.T) {
			walked := func(n int) int {
				program := repeated(t, src, n)
				if name == "a chain of subs" { // each calls the next
					for i := range n - 1 {
						program = strings.Replace(program, "g($x)", "f"+strconv.Itoa(i+1)+"($x)", 1)
					}
				}
				a, err := Analyze("program.pl", []byte(program), cache, load.INC{})
				if err != nil {
					t.Fatal(err)
				}
				return a.run.walked
			}
			if one, two := walked(100), walked(200); one < 100 || two > 5*one/2 {
				t.Errorf("%d for 100 and %d for 200", one, two)
			}
		})
	}
}

// repeated is src with what it repeats standing there n times.
func repeated(t *testing.T, src string, n int) string {
	var out strings.Builder
	for {
		before, rest, some := strings.Cut(src, "«")
		out.WriteString(before)
		if !some {
			return out.String()
		}
		part, after, closed := strings.Cut(rest, "»")
		if !closed {
			t.Fatalf("no end in %s", src)
		}
		src = after
		inner, nests := "", false
		if first, _, _ := strings.Cut(after, "«"); strings.Contains(first, "¦") {
			inner, src, nests = strings.Cut(after, "¦")
		}
		if !nests {
			for i := range n {
				out.WriteString(strings.ReplaceAll(part, "#", strconv.Itoa(i)))
			}
			continue
		}
		cut := strings.LastIndex(part, "|") // `||` may stand before it
		out.WriteString(strings.Repeat(part[:cut], n) + inner + strings.Repeat(part[cut+1:], n))
	}
}

// TestModuleReadOnce: a module is read once for a file, and not for each call of its subs.
func TestModuleReadOnce(t *testing.T) {
	dir := t.TempDir()
	module := "package Mod;\nuse Exporter 'import'; our @EXPORT = 'f';\nsub f { 1 }\n" + strings.Repeat("BEGIN { $x .= 'a' }\n", 300) + "1;\n"
	if err := os.WriteFile(filepath.Join(dir, "Mod.pm"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	work := func(calls int) (asked int) {
		o := Options{Stop: func() error { asked++; return nil }}
		if _, err := o.Analyze("a.pl", []byte("use Mod;\n"+strings.Repeat("f();\n", calls)), load.NewModuleCache(), load.INC{Include: []string{dir}}); err != nil {
			t.Fatal(err)
		}
		return asked
	}
	if one, many := work(1), work(100); many > one*3/2 {
		t.Errorf("asked %d times for one call, %d for a hundred", one, many)
	}
}
