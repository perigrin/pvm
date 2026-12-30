// ABOUTME: Tests of the reasons beside a type: for each program, where the undef or the text of $x came from, and how.
// ABOUTME: Each says the line and the reason, as a report would. Nothing reads them yet but these tests.

package flow

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

var reasonNames = [...]string{"written", "input", "declared", "computed", "absent", "unseen", "tested", "started", "cut"}

// whys is each cause of the members of that $x has at the end of src, as LINE REASON.
func whys(t *testing.T, src string, of Members) string {
	t.Helper()
	full := []byte(src + "\n$x;\n")
	a, err := Analyze("program.pl", full, cache, load.INC{}, Question{Byte: len(src) + 1, Expr: "$x"})
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	var got []string
	before := a.Type(0).String()
	for _, id := range a.asked[0] {
		for _, c := range a.run.why(a.run.ops[id].Args[0], id, of, false) {
			line := 0
			if c.end > 0 {
				line = 1 + bytes.Count(full[:c.start], []byte("\n"))
			}
			if s := fmt.Sprintf("%d %s", line, reasonNames[c.reason]); !slices.Contains(got, s) {
				got = append(got, s)
			}
		}
	}
	if after := a.Type(0).String(); after != before {
		t.Errorf("%s: asking why made %s of %s", src, after, before)
	}
	return strings.Join(got, ", ")
}

func TestWhy(t *testing.T) {
	const text = strLeaf
	for _, c := range []struct {
		src  string
		of   Members
		want string
	}{
		{"my $x;", Undef, "1 written"},
		{"my $x = 1;", Undef, ""},
		{"my $x = undef;", Undef, "1 written"},
		{"my $x = 'a';", text, "1 written"},
		{"my $x = 1;\n$x = undef if rand > 0.5;", Undef, "2 written"},
		{"my $x;\n$x = 1 if rand > 0.5;", Undef, "1 written"},
		{"my $y;\nmy $x = $y;", Undef, "1 written"},
		{"my $y = rand > 0.5 ? 1\n : undef;\nmy $x = $y;", Undef, "2 written"},
		{"my $x;\nfor my $i (1 .. 3) {\n  $x = undef if $i > 2;\n  $x = 1 }", Undef, "1 written"},
		// Which value of a list it is.
		{"my ($w, $x) = (undef,\n f());\nsub f { return 1 }", Undef, ""},
		{"my ($w, $x) = (1,\n undef);", Undef, "2 written"},
		{"my ($w, $x) = (f(),\n g());\nsub f { return undef }\nsub g { return undef }", Undef, "4 written"},
		{"my ($x) = @ARGV;", text, "0 input"},
		// Through a call, and a place.
		{"my $x = f();\nsub f { return if rand > 0.5; 1 }", Undef, "2 written"},
		{"my $x;\nf(undef);\nsub f { ($x) = @_ }\n$x = 1 if !$x;\nf(2);", Undef, "5 tested"},
		{"my %h;\n$h{a} = undef;\nmy $k = shift;\nmy $x = $h{$k};", Undef, "2 written, 4 absent"},
		{"my %h = (a => 1);\nmy $x = $h{b};", Undef, "2 absent"},
		{"my $r = [];\npush @$r, 'b';\nmy $x = $r->[$#ARGV];", text, "2 written"},
		// What others make.
		{"my $x = lc 'A';", text, "1 computed"},
		{"my $y = 1;\nmy $x = \"$y$y\";", text, "2 computed"},
		{"my $x = <STDIN>;", text, "1 input"},
		{"my $x = <STDIN>;", Undef, "1 declared"},
		{"my $x = `ls`;", text, "1 input"},
		{"my $x = shift @ARGV;", text, "0 input"},
		{"my $x = shift @ARGV;", Undef, "1 absent"},
		{"my $x = readline STDIN;", text, "1 input"},
		{"my $x = getc;", text, "1 input"},
		{"my $x = readlink 'a';", text, "1 input"},
		{"my $x = readpipe 'ls';", text, "1 input"},
		{"my $x = readdir D;", text, "1 input"},
		{"my $x = glob '*';", text, "1 input"},
		{"my ($x) = <*.c>;", text, "1 input"},
		{"my $n = (getpwuid 0)[6];\nmy ($w, $x) = getpwnam 'root';", text, "2 input"},
		{"my @l = getpwent;\nmy $x = getpwent;", text, "2 computed"}, // the name, which perl does not taint
		{"my $x;\nread STDIN, $x, 5;", text, "2 input"},
		{"my $x;\nsysread STDIN, $x, 5;", text, "2 input"},
		{"my $x;\nrecv S, $x, 5, 0;", text, "2 input"},
		{"my $x;\nshmread 1, $x, 0, 5;", text, "2 input"},
		{"my $x;\nmsgrcv 1, $x, 5, 0, 0;", text, "2 input"},
		{"my $x = recv S, my $b, 5, 0;", text, "1 computed"},
		{"my $x = 1;\n$x =~ s/1/a$x/;", text, "2 computed"},
		{"use NoSuchModule;\nmy $x = NoSuchModule::f();", Undef, "2 unseen"},
		// Groups.
		{"'ab' =~ /(a)|b/ or die;\nmy $x = $1;", Undef, "1 written"},
		{"'ab' =~ /(a)|b/ or die;\nmy $x = $1;", text, "1 input"},
		{"'ab' =~ /(a)/ or die;\nmy $x = $2;", Undef, "1 written"},
		{"my $p = shift;\n'ab' =~ $p or die;\nmy $x = $1;", Undef, "2 unseen"},
		// What a test had ruled out.
		{"my $o = { n => rand > 0.5 ? 1 : undef };\ndefined $o->{n} or die;\nf($o);\nmy $x = $o->{n};\nsub f { $_[0]{n} = undef }", Undef, "3 tested"},
		{"my $o = { n => rand > 0.5 ? 1 : undef };\ndefined $o->{n} or die;\nmy $x = $o->{n};", Undef, ""},
		{"my $y = 5;\nf();\nmy $x = $y;\nsub f { $y = undef }", Undef, "4 written"},
		{"my $y = 5;\n$SIG{ALRM} = sub { $y = undef };\ndefined $y or die;\nmy $x = $y;", Undef, "3 tested"},
		// The ninth value of a list.
		{"my @a = (1, 2, 3, 4, 5, 6, 7, 8,\n undef);\nmy $x = $a[8];", Undef, "1 cut, 3 absent"},
		{"my $x = (1, 2, 3, 4, 5, 6, 7, 8,\n undef, 3)[8];", Undef, "1 absent, 1 cut"},
		{"my @a;\npush @a, undef for 1 .. rand 3;\nmy $x = $a[0];", Undef, "2 written, 3 absent"},
		{"my ($x) = f();\nsub f { return if rand > 0.5;\n return undef }", Undef, "1 absent, 3 written"},
	} {
		if got := whys(t, c.src, c.of); got != c.want {
			t.Errorf("%s\n%q, want %q", c.src, got, c.want)
		}
	}
}

// TestWhyOfEach: each member that an operand of a wanted program has came from somewhere, and asking changes no type.
func TestWhyOfEach(t *testing.T) {
	asked := 0
	for _, p := range allPrograms(t) {
		a, err := Analyze("program.pl", []byte(p.src), cache, load.INC{})
		if err != nil {
			continue
		}
		r := a.run
		var before []Type
		var begun []bool // what nobody asked in the loop is worked out when somebody does
		for _, f := range r.facts {
			begun = append(begun, f.begun)
			before = append(before, f.typ)
		}
		for id := range r.ops {
			op := &r.ops[id]
			if !r.reached(op.block) {
				continue
			}
			for _, o := range op.Args {
				for _, of := range []Members{Undef, strLeaf, Ref} {
					if x := r.typeOf(o, OpID(id)); x.none() || r.scalar(x).Members&of == 0 {
						continue
					}
					asked++
					if len(r.why(o, OpID(id), of, false)) == 0 {
						t.Errorf("%s: %q: nothing gives it %s", p.name, p.src[op.Start:min(op.End, len(p.src))], of)
					}
				}
			}
		}
		for i, was := range before {
			if begun[i] && !same(was, r.facts[i].typ) {
				t.Errorf("%s: asking why made %s of %s", p.name, r.facts[i].typ, was)
			}
		}
	}
	if asked < 1000 {
		t.Errorf("%d members asked about, too few to show anything", asked)
	}
}

// TestWhyUncalled asks of what a sub was given that nothing in the file calls.
func TestWhyUncalled(t *testing.T) {
	for src, expr := range map[string]string{
		"sub f { 1; $_[0] }":          "$_[0]",
		"sub f { my ($y) = @_; $y }":  "$y",
		"sub f { my $y = shift; $y }": "$y",
	} {
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, Question{Byte: strings.LastIndex(src, expr), Expr: expr})
		if err != nil {
			t.Fatal(err)
		}
		if len(a.asked[0]) == 0 {
			t.Fatalf("%s: no answer", src)
		}
		for _, id := range a.asked[0] {
			for _, of := range []Members{Undef, strLeaf} {
				if got := a.run.why(a.run.ops[id].Args[0], id, of, false); !slices.ContainsFunc(got, func(c cause) bool { return c.reason == unseen || of == Undef && c.reason == absent }) {
					t.Errorf("%s: %v of %s, want that it is unseen, or not there", src, got, expr)
				}
			}
		}
	}
}
