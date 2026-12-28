// ABOUTME: Tests compare over psc itself: a build holds to itself, and a report or a type changed in a record is shown.
// ABOUTME: Also the marks: which are refused, which hold, and that one of nothing fails. The test binary is the psc.

package main

import (
	"os"
	"path/filepath"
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
	bad := write("bad.pl", "my $s = \"é\"; 42 + \"x\"; # \xff\nmy $n = 5; print $n;\n")
	broken := write("broken.pl", "my $x = ;\n")

	const none = "2 files, 1 of them with a syntax error, where no hover is compared\nhover: no difference, of "
	if out, status := compare(t, build, build, bad, broken); status != 0 || !strings.Contains(out, none) {
		t.Fatalf("a build and itself: status %d\n%s", status, out)
	}

	rec := filepath.Join(dir, "old.gz")
	if out, status := compare(t, "-record", rec, build, bad, broken); status != 0 {
		t.Fatalf("-record: status %d\n%s", status, out)
	}
	old, err := openSide(rec)
	if err != nil {
		t.Fatal(err)
	}
	f := old.record[bad]
	if len(f.Reports) != 1 || kind(f.Reports[0]) != "warning [coercion-mismatch]" {
		t.Fatalf("the reports of bad.pl: %q", f.Reports)
	}
	gave := f.Reports[0]
	f.Reports = []string{"9:9: error: something else [type-mismatch]"}
	changed := map[string]int{}
	for i, was := range f.Hover {
		if was == "Int" {
			f.Hover[i] = []string{"Num", "Undef", ""}[changed["Int"]%3]
			changed["Int"]++
		}
	}
	if changed["Int"] < 3 {
		t.Fatalf("only %d words of bad.pl are Int: %q", changed["Int"], f.Hover)
	}
	if err := writeRecord(rec, [][]finding{{f}}); err != nil {
		t.Fatal(err)
	}
	lost, added := "- "+bad+":9:9: error: something else [type-mismatch]", "+ "+bad+":"+gave
	out, status := compare(t, rec, build, bad)
	for _, want := range []string{lost + "  (no mark)", added + "  (no mark)", ": narrower: ", "Num, now Int", ": neither: ", ": new: ",
		"error [type-mismatch]: 1 lost, 0 added, 0 reworded, 1 without", "warning [coercion-mismatch]: 0 lost, 1 added, 0 reworded, 1 without"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if status != 1 {
		t.Errorf("status %d with two reports unmarked, want 1", status)
	}

	marked := write("marks.txt", "# why\n"+lost+"\tfalse\n"+added+"\taccepted by perigrin\n")
	if out, status := compare(t, "-marks", marked, rec, build, bad); status != 0 {
		t.Errorf("status %d with both marked, want 0\n%s", status, out)
	}
	stale := write("stale.txt", "- gone.pl:1:1: error: no [syntax]\tfalse\n"+lost+"\tfalse\n"+added+"\taccepted by perigrin\n")
	if out, status := compare(t, "-marks", stale, rec, build, bad); status != 1 || !strings.Contains(out, "not lost or added: - gone.pl") {
		t.Errorf("status %d with a mark of nothing, want 1\n%s", status, out)
	}
	if err := os.WriteFile(bad, []byte("1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, status := compare(t, rec, build, bad); status != 2 {
		t.Errorf("status %d for a record of another text, want 2\n%s", status, out)
	}
}

func TestMarks(t *testing.T) {
	for _, bad := range []string{
		"a.pl:1:1: error: x [syntax]\tfalse", "- a", "- a\tto be fixed", "+ a\tfalse", "- a\tperl\t1\tx", "+ a\tperl\t1", "+ a\tperl\t1\t",
		"- a\tfalse\n- a\tfalse",
	} {
		if _, err := parseMarks(bad); err == nil {
			t.Errorf("%q is taken for marks", bad)
		}
	}
	perl := perltest.Perl542(t).Path
	m, err := parseMarks("+ a\tperl\tmy $x = 1 + undef\tUse of uninitialized value\n+ b\tperl\tmy $x = 1 + 1\tUse of uninitialized value\n")
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]bool{"+ a": true, "+ b": false, "+ c": false} {
		if got := m.holds(line, perl); got.ok != want {
			t.Errorf("%q: %v, want %v: %s", line, got.ok, want, got.said)
		}
	}
	if m.holds("+ a", filepath.Join(t.TempDir(), "perl")).ok {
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
	if got := placesOf("ab = 𝄞c;"); len(got) != 5 || got[0] != (place{0, 2, 0, 0}) || got[3] != (place{9, 10, 0, 7}) {
		t.Errorf("the places are %v", got)
	}
	got := placesOf(strings.Repeat("a\n", 3*mostPlaces-1))
	if len(got) != mostPlaces || got[len(got)-1].line != 3*mostPlaces-3 {
		t.Errorf("%d places of a long text, the last at %v", len(got), got[len(got)-1])
	}
}
