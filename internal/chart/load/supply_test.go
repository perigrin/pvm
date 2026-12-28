// ABOUTME: Words and features an import the loader did not read may have brought: taken as brought where the chart refuses the file.
// ABOUTME: Each comes with a gap at the word naming the import, and the refusal stands with no such import before it.

package load

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/recognize"
)

// attempt parses src, prelude before it, and gives whether it has a tree and the gaps at or after the prelude's end.
// Where the scope alone does not accept src, Retry with its refusal must give what Parse gives.
func attempt(t *testing.T, prelude, src string) (*Result, bool, []Unread) {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	full := prelude + src + "\n"
	res := Load([]byte(full))
	f, _ := res.Parse(tab, []byte(full))
	again := Load([]byte(full))
	if first, ref := forest.Parse(tab, []byte(full), again.Scope()); first == nil {
		if g, err := again.Retry([]byte(full), ref, nil); err != nil || (g == nil) != (f == nil) || !reflect.DeepEqual(again.Unread, res.Unread) {
			t.Errorf("%s: Retry gives a tree %v, gaps %v, %v; Parse a tree %v, gaps %v", full, g != nil, again.Unread, err, f != nil, res.Unread)
		}
	}
	var at []Unread
	for _, u := range res.Unread {
		if u.Pos >= len(prelude) {
			at = append(at, u)
		}
	}
	return res, f != nil, at
}

// TestWordFromUnreadImport: a file refused for an undeclared word is read again with the word a sub the import not read
// before it may have declared, a gap at the word naming the import, and nothing declared. Without the import perl
// 5.42.0 refuses each of them, and so does the chart.
func TestWordFromUnreadImport(t *testing.T) {
	for _, c := range []struct {
		src   string
		words []string
	}{
		{"has name => (is => 'ro');", []string{"has"}},
		{"extends 'Foo'; with 'Bar'; has name => (is => 'ro', default => sub { 1 });", []string{"extends", "with", "has"}},
		{"ok 1, 'x';", []string{"ok"}},
		{"foo \"a\";", []string{"foo"}},
		{"around run => sub { my $x = shift; 1 };", []string{"around"}},
		{"it 'works' => sub { is_deeply [1], [1]; };", []string{"it", "is_deeply"}},
		{"package P; use Missing; foo 'a'; package Q; use Missing; foo 'b';", []string{"foo", "foo"}},
		{"package P; ::ok 1, 'x'; Q::note 'y';", []string{"::ok", "Q::note"}},
	} {
		res, tree, gaps := attempt(t, "use Missing;\n", c.src)
		var got []string
		for _, u := range gaps {
			if u.Name != "" && u.Module == "Missing" && strings.Contains(u.Reason, u.Name+" is read as a sub that Missing") {
				got = append(got, u.Name)
			}
		}
		if !tree || !slices.Equal(got, c.words) || len(res.Decls) != 0 {
			t.Errorf("%s: tree %v, gaps %v, decls %+v; want a tree, gaps at %v and no decls", c.src, tree, got, res.Decls, c.words)
		}
		if _, tree, _ := attempt(t, "", strings.ReplaceAll(c.src, "use Missing; ", "")); tree {
			t.Errorf("%s: a tree with no use before it, want the refusal", c.src)
		}
	}
	// a word missing inside a sub refuses the sub too, whose signature reading then is no feature to turn on
	for src, hints := range map[string]int{
		"sub f ($$) { plan 1, 2 }": 0, "sub f { ok 1, 'x' } my $s = sub { ok 2 };": 0, "sub f { plan 1; say 'x' }": 1,
	} {
		res, tree, gaps := attempt(t, "use Missing;\n", src)
		if !tree || len(res.Hints) != hints || slices.ContainsFunc(gaps, func(u Unread) bool {
			return u.Name == "sub" || strings.Contains(u.Reason, "signatures")
		}) {
			t.Errorf("%s: tree %v, hints %+v, gaps %+v; want a tree, %d hints and nothing taken for sub", src, tree, res.Hints, gaps, hints)
		}
	}
	// a file the chart accepts is not read again, and an error that no word or feature explains stands
	if _, tree, gaps := attempt(t, "use Missing;\n", "foo(1); my $x = 1;"); !tree || len(gaps) != 0 {
		t.Errorf("an accepted file: tree %v, gaps %+v; want a tree and none", tree, gaps)
	}
	for _, src := range []string{"my $x = ;", "sub f ($) { 1 } f 1, 2 3;", "if (1) { foo 'a';"} {
		if _, tree, _ := attempt(t, "use Missing;\n", src); tree {
			t.Errorf("%s: a tree, want the refusal", src)
		}
	}
}

// TestFeatureFromUnreadImport: a file refused for a form a feature gates is read again with that feature on from the
// import not read before it, with a gap; one that parses with the feature off is read with it off. perl 5.42.0 refuses
// each of the first with the feature off, and reads the last ones as a call or a method of the word.
func TestFeatureFromUnreadImport(t *testing.T) {
	for _, c := range []struct{ src, feature string }{
		{"say 'x';", "say"}, {"try { 1 } catch ($e) { 2 }", "try"}, {"1 isa Foo;", "isa"},
	} {
		_, tree, gaps := attempt(t, "use Missing;\n", c.src)
		if !tree || !slices.ContainsFunc(gaps, func(u Unread) bool {
			return u.Name == "" && u.Module == "Missing" && strings.Contains(u.Reason, "the "+c.feature+" feature on")
		}) {
			t.Errorf("%s: tree %v, gaps %+v; want a tree and a gap for %s", c.src, tree, gaps, c.feature)
		}
		if _, tree, _ := attempt(t, "", c.src); tree {
			t.Errorf("%s: a tree with no use before it, want the refusal", c.src)
		}
	}
	// each word's feature is from the last import not read whose block is open at it; Outer is the prelude's
	for src, want := range map[string][]string{
		"{ package Foo; use Inner; has x => 1; } say 'x';":                                                    {"say Outer"},
		"package Foo { use Inner; } say 'x';":                                                                 {"say Outer"},
		"sub f { use Inner; 1 } say 'x';":                                                                     {"say Outer"},
		"{ use Inner; say 'x'; } say 'y';":                                                                    {"say Inner", "say Outer"},
		"package A { use In1; say 'x' } package B { use In2; say 'y' }":                                       {"say In1", "say In2"},
		"sub f { use In1; say 'x' } sub g { use In2; say 'y' }":                                               {"say In1", "say In2"},
		"class Foo; field $x; method m { $x } 1;":                                                             {"class Outer"},
		"sub class { 1 } class Foo => 1; $x isa Bar;":                                                         {"isa Outer"},
		"class Foo->bar; $x isa Bar;":                                                                         {"isa Outer"},
		"$x isa Foo; { use Inner; my @x = ($h{isa}, \\&isa, *isa, $x->isa('Foo'), isa => 1); } sub isa { 1 }": {"isa Outer"},
		"class Foo { method m ($y) { $y } } 1;":                                                               {"class Outer"},
	} {
		_, tree, gaps := attempt(t, "use Outer;\n", src)
		var got []string
		for _, u := range gaps {
			if f, _, ok := strings.Cut(u.Reason, " is read with the "); ok {
				got = append(got, f+" "+u.Module)
			}
		}
		if !tree || !slices.Equal(got, want) {
			t.Errorf("%s: tree %v, features %q; want a tree and %q", src, tree, got, want)
		}
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"say 'x';", "$x isa Foo;", "class Foo; field $x; method m { $x }"} {
		src := utf16Bytes("use Outer;\n{ use Inner; '\u00e9' } "+text+"\n", true, true)
		res := Load(src)
		if f, ref := res.Parse(tab, src); f == nil || !slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Module == "Outer" && u.Hints }) {
			t.Errorf("UTF-16 %s: tree %v, refusal %+v, unread %+v; want a tree and the feature from Outer", text, f != nil, ref, res.Unread)
		}
	}
	if _, tree, _ := attempt(t, "", "{ use Inner; 1 } say 'x';"); tree {
		t.Errorf("a tree for a say after the only import's block, want the refusal")
	}
	for _, src := range []string{"say(1);", "sub f ($$) { 1 }", "sub f ($x, $y = 1) { $x }", "state $n = 0;"} {
		if _, tree, gaps := attempt(t, "use Missing;\n", src); !tree || len(gaps) != 0 {
			t.Errorf("%s: tree %v, gaps %+v; want the reading with the feature off", src, tree, gaps)
		}
	}
}

// TestSupplyTakesWordsTogether: more words or features than maxParses, each of which refuses the file alone, are
// supplied, as one parse gives them all; the grammar refuses `isa` and a class's fields one at a time.
func TestSupplyTakesWordsTogether(t *testing.T) {
	for _, form := range []string{
		"w%d 'x';", "sub s%d { w 'x' }", "{ use F%d; say 'x' }", "{ use F%d; $z = $x isa Foo }",
		"package Q%d { use F; class C; field $x; method m { $x } }",
	} {
		var src strings.Builder
		for i := range 3 * maxParses {
			src.WriteString(strings.ReplaceAll(form, "%d", strconv.Itoa(i)) + "\n")
		}
		if _, tree, _ := attempt(t, "use Missing;\n", src.String()); !tree {
			t.Errorf("%d times %s: no tree", 3*maxParses, form)
		}
	}
}
