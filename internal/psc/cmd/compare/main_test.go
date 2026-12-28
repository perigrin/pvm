// ABOUTME: Tests compare over psc itself: a build holds to its record, and whatever is changed in the record is shown.
// ABOUTME: Also the marks: which are refused, which hold, and that each is used once. The test binary is the psc.

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/cli"
	"tamarou.com/pvm/internal/perltest"
	"tamarou.com/pvm/internal/platform"
	"tamarou.com/pvm/internal/psc"
)

// TestMain is psc where the binary is called by that name.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == platform.ExecutableName("psc") {
		cli.GlobalRegistry.Register(cli.ComponentPSC, psc.NewCommand)
		cli.Execute(cli.CreateRootCommand(cli.DetectComponent()))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// compare is run's output and exit status, for args.
func compare(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out strings.Builder
	status := run(&out, &out, args)
	return out.String(), status
}

func TestCompare(t *testing.T) {
	dir := t.TempDir()
	build := filepath.Join(dir, platform.ExecutableName("psc"))
	self, err := os.Executable()
	if err == nil {
		err = os.Symlink(self, build)
	}
	if err != nil {
		t.Skipf("no psc to run: %v", err)
	}
	write := func(name, text string) string {
		t.Helper()
		name = filepath.Join(dir, name)
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return name
	}
	// The é is two bytes, and the last is no UTF-8, of which an editor has none.
	bad := write("bad.pl", "my $s = \"é\"; 42 + \"x\"; 1 + undef; # \xff\nmy $n = 5; print $n;\n")
	broken := write("broken.pl", "my $x = 1;\nmy $y = ;\n$x + 1;\n")

	rec := filepath.Join(dir, "old.gz")
	if out, status := compare(t, "-record", rec, build, bad, broken); status != 0 || !strings.HasPrefix(out, "OLD: 0 files asked again") {
		t.Fatalf("-record: status %d\n%s", status, out)
	}
	if out, status := compare(t, rec, build, bad, broken); status != 0 || !strings.Contains(out, "\n2 files\nhover: no difference\ndefinition: no difference\nplaces: 75 asked of, 0 not") {
		t.Fatalf("a build and its record: status %d\n%s", status, out)
	}
	for _, args := range [][]string{{"-opt", "--strict", rec, build, bad}, {"-I", dir, rec, build, bad}, {"-most", "9", rec, build, bad}, {rec, build, t.TempDir()}} {
		if out, status := compare(t, args...); status != 2 {
			t.Errorf("%q: status %d, want 2\n%s", args, status, out)
		}
	}

	with := settings{Most: 10000}
	for _, name := range []string{"PERL5LIB", "PVM_PERL_VERSION", "PVM_PERL_REGISTRY"} {
		with.Env = append(with.Env, name+"="+os.Getenv(name))
	}
	// differ is what compare says of bad.pl and a record of it that change has changed.
	differ := func(change func(*finding), args ...string) (string, int) {
		t.Helper()
		s, err := openSide(rec, with)
		if err != nil {
			t.Fatal(err)
		}
		f := s.record[strconv.Quote(bad)]
		change(&f)
		changed := filepath.Join(dir, "changed.gz")
		if err := writeRecord(changed, with, [][]finding{{f}}); err != nil {
			t.Fatal(err)
		}
		return compare(t, append(args, changed, build, bad)...)
	}
	set := func(list []string, was, now string) {
		for i := range list {
			if list[i] == was {
				list[i] = now
			}
		}
	}
	for name, c := range map[string]struct {
		change func(*finding)
		want   string // a line of the output that needs a mark, "" for none
	}{
		"hover gone":         {func(f *finding) { set(f.Hover, "", "Str") }, "! " + bad + ": the hover is gone at "},
		"hover neither":      {func(f *finding) { set(f.Hover, "Int", "CodeRef") }, "! " + bad + ": the hover is neither wider nor narrower at "},
		"definition new":     {func(f *finding) { clear(f.Definition) }, ""},
		"hover wider":        {func(f *finding) { set(f.Hover, "Int", "Undef|Int") }, ""},
		"definition gone":    {func(f *finding) { set(f.Definition, "", "1:1-1:2") }, "! " + bad + ": the definition is gone at "},
		"definition another": {func(f *finding) { f.Definition[2] = "9:9-9:9" }, "! " + bad + ": the definition is another at 1 places"},
		"order":              {func(f *finding) { slices.Reverse(f.Reports) }, "! " + bad + ": the order of the reports: another"},
		"order beside a lost report": {func(f *finding) {
			slices.Reverse(f.Reports)
			f.Reports = append(f.Reports, "9:9: error: something else [type-mismatch]")
		}, "! " + bad + ": the order of the reports: another"},
		"outline":   {func(f *finding) { f.Outline = f.Outline[1:] }, "! " + bad + ": the outline: another"},
		"range":     {func(f *finding) { f.Sent[1] = strings.Replace(f.Sent[1], `"end":{"line":0`, `"end":{"line":7`, 1) }, "! " + bad + ": the editor's reports: another"},
		"tree":      {func(f *finding) { f.Tree++ }, "! " + bad + ": psc parse prints another tree"},
		"hint gone": {func(f *finding) { f.Reports[0] += "\n  hint: x" }, "~ " + bad + ":1:"},
		"type":      {func(f *finding) { f.Reports[0] = strings.Replace(f.Reports[0], "got Str", "got Any", 1) }, "~ " + bad + ":1:"},
		"added":     {func(f *finding) { f.Reports = nil }, "+ " + bad + ":1:"},
		"failed":    {func(f *finding) { f.Failed = []string{"it crashed"} }, "failed: " + bad + ": OLD: it crashed"},
	} {
		out, status := differ(c.change)
		if want := min(1, len(c.want)); status != want || !strings.Contains("\n"+out, "\n"+c.want) {
			t.Errorf("%s: status %d, want %d and %q\n%s", name, status, want, c.want, out)
		}
	}

	// A mark of another kind of line is for that very difference.
	gone := func(as string) func(*finding) { return func(f *finding) { set(f.Hover, "", as) } }
	out, _ := differ(gone("Str"))
	marked := write("gone.txt", strings.TrimSuffix(strings.SplitN(out, "\n", 2)[0], "  (no mark)")+"\taccepted by perigrin\n")
	for as, want := range map[string]int{"Str": 0, "Int": 1} {
		if out, status := differ(gone(as), "-marks", marked); status != want {
			t.Errorf("status %d for a hover of %s gone, want %d\n%s", status, as, want, out)
		}
	}

	// A mark is for one line, so that a second one like it needs a second.
	const gave = "9:9: error: something else [type-mismatch]"
	twice := func(f *finding) { f.Reports = append(f.Reports, gave, gave) }
	for n, want := range []int{1, 1, 0, 1} {
		marked := write("marks.txt", "# why\n"+strings.Repeat("- "+bad+":"+gave+"\tfalse\n", n))
		if out, status := differ(twice, "-marks", marked); status != want || !strings.Contains(out, "error [type-mismatch]: 2 lost, 0 added") {
			t.Errorf("status %d with %d marks of 2 lines, want %d\n%s", status, n, want, out)
		}
	}

	if err := os.WriteFile(bad, []byte("1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, status := compare(t, rec, build, bad); status != 2 {
		t.Errorf("status %d for a record of another text, want 2\n%s", status, out)
	}
}

func TestParseReports(t *testing.T) {
	const ok = "a\tb.pl:1:2: info: x [unread-import]"
	for line, want := range map[string]string{
		"a.pl:1:2: error: x [syntax]":       "1:2: error: x [syntax]",
		ok:                                  ok,
		"psc: note: x":                      "",
		"  hint: of nothing":                "",
		"a.pl:1:2: error: x [e2]":           "odd",
		"a.pl:1:2: fatal: x [syntax]":       "odd",
		"a.pl:1:2: error: x":                "odd",
		"panic: x":                          "odd",
		"a.pl:1:2: error: x\nmore [syntax]": "odd",
	} {
		reports, odd := parseReports(line+"\n", "a.pl")
		if len(odd) > 0 != (want == "odd") || len(odd) == 0 && strings.Join(reports, "") != want {
			t.Errorf("%q: reports %q, odd %q", line, reports, odd)
		}
	}
}

func TestMarks(t *testing.T) {
	const undef = "Use of uninitialized value in addition (+) at -e line 1."
	for _, bad := range []string{
		"a.pl:1:1: error: x [syntax]\tfalse", "- a", "- a\tto be fixed", "+ a\tfalse", "- a\tperl\t1\t" + undef, "+ a\tperl\t1", "+ a\tperl\t1\t",
		"+ a\tperl\tmy $x = 1 + undef\te", "+ a\tperl\twarn 'x'\tx at -e line 1.", "+ a\tperl\tprint STDERR 'x at -e line 1.'\tx at -e line 1.",
	} {
		if _, err := parseMarks(bad); err == nil {
			t.Errorf("%q is taken for marks", bad)
		}
	}
	perl := perltest.Perl542(t).Path
	const text = "+ a\tperl\tmy $x = 1 + undef\t" + undef + "\n+ b\tperl\tmy $x = 1 + 1\t" + undef + "\n+ c\tperl\tmy $x = 1 + undef\tvalue in addition (+) at -e line 1.\n"
	m, err := parseMarks(text)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		line string
		want bool
	}{{"+ a", true}, {"+ a", false}, {"+ b", false}, {"+ c", false}, {"+ d", false}} {
		if got := m.holds(c.line, perl); got.ok != c.want {
			t.Errorf("%q: %v, want %v: %s", c.line, got.ok, c.want, got.said)
		}
	}
	if m, _ := parseMarks(text); m.holds("+ a", filepath.Join(t.TempDir(), "perl")).ok {
		t.Error("a mark holds with no perl to run it")
	}
}

func TestWay(t *testing.T) {
	for _, c := range [][3]string{
		{"Int", "Int", ""}, {"Undef|Int", "Int|Undef", ""}, {"Undef|Int", "Int", "narrower"}, {"Int", "Num", "wider"},
		{"Int", "ArrayRef", "neither"}, {"Undef|Int", "Int|ArrayRef", "neither"}, {"Int", "", "gone"}, {"", "Int", "new"},
	} {
		if got := way(c[0], c[1]); got != c[2] {
			t.Errorf("%q to %q is %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestReworded(t *testing.T) {
	was := `1:2: error: call to lc: argument 1 expects Str, got Undef|Int; line 1 gives the undef [type-mismatch]`
	now := `1:2: error: call to lc: argument 1 expects Str, got Undef; line 1 gives the undef [type-mismatch]`
	lost, added, reworded := diffReports([]string{was}, []string{now + "\n  hint: x"})
	if len(lost)+len(added) != 0 || len(reworded) != 1 {
		t.Errorf("lost %q, added %q, reworded %q", lost, added, reworded)
	}
	if lost, added, _ := diffReports([]string{was}, []string{strings.Replace(was, "error", "info", 1)}); len(lost) != 1 || len(added) != 1 {
		t.Errorf("another severity: lost %q, added %q", lost, added)
	}
}

func TestPlaces(t *testing.T) {
	got, skipped := placesOf("ab = 𝄞c;\n", 99)
	if len(got) != 8 || skipped != 0 || got[0].start != 0 || got[0].end != 2 || got[0].col > 1 || got[5] != (place{9, 10, 0, 7}) {
		t.Errorf("the places are %v", got)
	}
	const mostPlaces = 10000
	// Every step of a pattern is met: a line is six places, and as many of each are asked of, by and large.
	text := strings.Repeat("$a+ b;", mostPlaces)
	got, skipped = placesOf(text, mostPlaces)
	if len(got) != mostPlaces || skipped != 5*mostPlaces {
		t.Fatalf("%d places and %d skipped", len(got), skipped)
	}
	n := map[int]int{}
	for _, p := range got {
		n[p.start%6]++
	}
	for at, n := range n {
		if n < mostPlaces/8 {
			t.Errorf("only %d places at %d of a line", n, at)
		}
	}
	if len(n) != 6 {
		t.Errorf("places at %v only", n)
	}
	if again, _ := placesOf(text, mostPlaces); !slices.Equal(got, again) {
		t.Error("another choice the second time")
	}
}

func TestGaveUp(t *testing.T) {
	for _, c := range []struct {
		f    finding
		want bool
	}{
		{finding{Reports: []string{"1:1: error: x; " + unread + " [syntax]"}}, true},
		{finding{shown: shown{Sent: []string{"published", "x; " + unread, "published", "y"}}}, false},
		{finding{shown: shown{Sent: []string{"published", "x", "published", "y; " + unread + ", and"}}}, true},
	} {
		if got := c.f.gaveUp(); got != c.want {
			t.Errorf("%+v: %v", c.f, got)
		}
	}
}
