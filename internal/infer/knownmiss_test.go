// ABOUTME: Holds the known-miss list, the three fixture lists and the goldens' checksums to one another and to infer.
// ABOUTME: TestAcceptedLostReports pins the true reports the old walk gives and AnalyzeNode is accepted not to.

package infer_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/infer/knownmiss"
)

// missLine is an entry for fixture with every field given.
func missLine(fixture string) string {
	return strings.Join([]string{fixture, "$x -1", "exprs-1", "a term", "an operator", "perl reads a minus"}, "\t") + "\n"
}

// parseMisses parses data, which must be a well-formed list.
func parseMisses(t *testing.T, data string) knownmiss.List {
	t.Helper()
	l, err := knownmiss.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// problems checks that got is one problem for each of want, which it contains.
func problems(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.EqualFunc(got, want, strings.Contains) {
		t.Errorf("problems %q, want %q", got, want)
	}
}

// TestKnownMissListTwoWay: a listed miss is excused, a listed one that matches fails, and so does a mismatch not
// listed; and the committed list holds of infer's own results.
func TestKnownMissListTwoWay(t *testing.T) {
	l := parseMisses(t, "# a comment\n\n"+missLine("flow/a.pl"))
	problems(t, l.Check(map[string]bool{"flow/a.pl": false, "flow/b.pl": true}))
	problems(t, l.Check(map[string]bool{"flow/a.pl": true, "flow/b.pl": false}),
		"flow/a.pl: listed as a known miss but matches", "flow/b.pl: does not match")

	matches, _ := loweredMatches(t)
	for fx := range readFixtureList(t, "never-matched.txt") {
		delete(matches, fx)
	}
	problems(t, readKnownMisses(t).Check(matches))
}

// TestKnownMissEntriesComplete: an entry that lacks any one of its six fields is refused, and the committed list has
// none that does.
func TestKnownMissEntriesComplete(t *testing.T) {
	fields := strings.Split(strings.TrimSuffix(missLine("flow/a.pl"), "\n"), "\t")
	for i, name := range []string{"fixture", "node", "rule", "reading kept", "perl's reading", "reason"} {
		blank := slices.Clone(fields)
		blank[i] = " "
		if _, err := knownmiss.Parse(strings.Join(blank, "\t")); err == nil || !strings.Contains(err.Error(), "no "+name) {
			t.Errorf("an entry with no %s: error %v", name, err)
		}
	}
	if _, err := knownmiss.Parse(strings.Join(fields[:5], "\t")); err == nil {
		t.Error("an entry of five fields is accepted")
	}
	readKnownMisses(t)
}

// TestKnownMissEntryForMissingFixtureFails: an entry for no fixture is a problem; one for a variable of the precision
// corpus is TestInferencePrecision's to check.
func TestKnownMissEntryForMissingFixtureFails(t *testing.T) {
	l := parseMisses(t, missLine("flow/gone.pl")+missLine(knownmiss.PrecisionPrefix+"22:$sum"))
	problems(t, l.Check(map[string]bool{"flow/b.pl": true}), "flow/gone.pl: listed as a known miss but no such fixture")
}

// TestKnownMissDuplicateEntryFails: a fixture is listed once.
func TestKnownMissDuplicateEntryFails(t *testing.T) {
	if _, err := knownmiss.Parse(missLine("flow/a.pl") + missLine("flow/a.pl")); err == nil || !strings.Contains(err.Error(), "listed twice") {
		t.Errorf("a fixture listed twice: error %v", err)
	}
}

// unlistedG8 is each fixture whose report has a G8 warning and that is no known miss. Readings that agree on perl's
// answer give no such warning, so none of those is here.
func unlistedG8(reports map[string]string, l knownmiss.List) []string {
	var out []string
	for fx, report := range reports {
		for _, line := range strings.Split(report, "\n") {
			f := strings.Fields(line)
			if _, listed := l[fx]; !listed && len(f) > 3 && f[0] == "diag" && f[3] == infer.CodeAmbiguous {
				out = append(out, fx)
				break
			}
		}
	}
	slices.Sort(out)
	return out
}

// TestKnownMissG8FixtureListed: a fixture that gains a G8 warning is a known miss.
func TestKnownMissG8FixtureListed(t *testing.T) {
	g8 := goldenReport([]infer.Diagnostic{{Code: infer.CodeAmbiguous, Message: "two readings"}}, infer.NewSymbolTable())
	l := parseMisses(t, missLine("flow/a.pl"))
	problems(t, unlistedG8(map[string]string{"flow/a.pl": g8, "flow/b.pl": g8, "flow/c.pl": "sym $x Str\n"}, l), "flow/b.pl")

	reports, err := loweredReports()
	if err != nil {
		t.Fatal(err)
	}
	problems(t, unlistedG8(reports, readKnownMisses(t)))
}

// partition is what is wrong with lists as a partition of fixtures: a fixture on none or on several, and a name that
// is no fixture.
func partition(fixtures []string, lists ...map[string]bool) []string {
	on := map[string]int{}
	for _, l := range lists {
		for fx := range l {
			on[fx]++
		}
	}
	var out []string
	for _, fx := range fixtures {
		if on[fx] != 1 {
			out = append(out, fmt.Sprintf("%s: on %d lists", fx, on[fx]))
		}
		delete(on, fx)
	}
	for fx := range on {
		out = append(out, fx+": no such fixture")
	}
	slices.Sort(out)
	return out
}

// matchedFloor is how many fixtures have matched their golden. Each is on matching.txt or known-miss.txt for good, so a
// regression cannot go to never-matched.txt and a fixture cannot be deleted. Raise it with each fixture that is added
// to matching.txt.
const matchedFloor = 227

// TestLoweredFixturesPartitioned: every fixture is on exactly one of matching.txt, known-miss.txt and
// never-matched.txt, every name on them is a fixture, and the first two hold at least matchedFloor between them.
func TestLoweredFixturesPartitioned(t *testing.T) {
	problems(t, partition([]string{"a", "b", "c"}, map[string]bool{"a": true, "b": true}, map[string]bool{"b": true, "d": true}),
		"b: on 2 lists", "c: on 0 lists", "d: no such fixture")

	misses := map[string]bool{}
	for fx := range readKnownMisses(t) {
		if !strings.HasPrefix(fx, knownmiss.PrecisionPrefix) {
			misses[fx] = true
		}
	}
	matching := readFixtureList(t, "matching.txt")
	problems(t, partition(loweredFixtures(t), matching, misses, readFixtureList(t, "never-matched.txt")))
	if n := len(matching) + len(misses); n < matchedFloor {
		t.Errorf("matching.txt and known-miss.txt hold %d fixtures, and %d have matched: one that no longer matches is a "+
			"regression or a known miss", n, matchedFloor)
	}
}

// goldenSums is goldens.sha256: each golden's checksum, by its path under loweredDir.
func goldenSums(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(loweredDir, "goldens.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	sums := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		sum, name, ok := strings.Cut(line, "  ")
		if _, dup := sums[name]; !ok || dup {
			t.Fatalf("goldens.sha256: %q is no checksum and golden, or a second one", line)
		}
		sums[name] = sum
	}
	return sums
}

// TestPerlRecordedGoldensUnedited: every golden has the bytes goldens.sha256 pins.
func TestPerlRecordedGoldensUnedited(t *testing.T) {
	sums := goldenSums(t)
	if len(sums) == 0 {
		t.Fatal("goldens.sha256 pins nothing")
	}
	for name, want := range sums {
		data, err := os.ReadFile(filepath.Join(loweredDir, filepath.FromSlash(name)))
		if err != nil {
			t.Error(err)
			continue
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != want {
			t.Errorf("%s was edited: its checksum is %s, pinned %s. A golden says what perl does; see golden_test.go", name, got, want)
		}
	}
}

// TestPerlRecordedGoldensManifestComplete: every golden is pinned, and every pin is of a golden.
func TestPerlRecordedGoldensManifestComplete(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(loweredDir, "*", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	var goldens []string
	for _, p := range paths {
		rel, err := filepath.Rel(loweredDir, p)
		if err != nil {
			t.Fatal(err)
		}
		goldens = append(goldens, filepath.ToSlash(rel))
	}
	pinned := map[string]bool{}
	for name := range goldenSums(t) {
		pinned[name] = true
	}
	problems(t, partition(goldens, pinned))
}

// TestAcceptedLostReports: one program for each kind of true report the walk over lower's kinds gives and AnalyzeNode
// does not. That each is accepted is the orchestrator's call of 2026-12-25 and no ruling of perigrin's. A row that
// starts to be reported fails: take it out, and correct the README's "Elements and captures". perl is what perl 5.42.0 -w
// says of the program, and dies whether it dies there or warns and goes on.
func TestAcceptedLostReports(t *testing.T) {
	reports := func(src string) []infer.Diagnostic {
		_, res, _ := indexed(t, load.INC{}, src)
		return res.Diagnostics
	}
	if len(reports("my $x = undef; print $x + 1;")) == 0 {
		t.Fatal("a plain undef in an addition is not reported, so silence below shows nothing")
	}
	for _, tc := range []struct {
		src, perl string
		dies      bool
		why       string
	}{
		{`use strict; my $h = "nope"; seek $h, 0, 0;`, "seek() on unopened filehandle", false,
			"a string names a handle, and no type says whether one of that name is open"},
		{`my @e = (undef); print $e[0] + 1;`, "Use of uninitialized value $e[0] in addition (+)", false,
			"an element's undef is not relied on, since a sub handed a reference mostly fills it"},
		{`use strict; my @h = (5); open($h[0], '<', '/dev/null') or die;`,
			`Can't use string ("5") as a symbol ref while "strict refs" in use`, true,
			"the walk cannot tell which element holds the 5, so it does not know what the slot written holds"},
		{`use strict; my %h = (a=>5); delete $h{a}; close $h{a};`, "Can't use an undefined value as a symbol reference", true,
			"after a delete the walk takes the slot as unknown, not as empty"},
		{`my $x = 5; ($x) = (undef); print $x + 1;`, "Use of uninitialized value $x in addition (+)", false,
			"a list assignment does not say which value each variable gets"},
		{`sub f { 1 } my @a = (5); f(@a); close $a[0];`, "close() on unopened filehandle 5", false,
			"what a container holds is forgotten once a reference to it is taken or a sub gets it, whatever the sub does"},
		{`my ($n) = sysread(NOFH, my $buf, 1); print $n + 1;`, "Use of uninitialized value $n in addition (+)", false,
			"a list assignment does not say which value each variable gets, and the undef is only possible"},
		{`use strict; seek("FH", 0, 0);`, "seek() on unopened filehandle FH", false,
			"a string names a handle, and no type says whether one of that name is open"},
	} {
		if got := reports(tc.src); len(got) != 0 {
			t.Errorf("%s\nis reported now: %+v\nperl 5.42.0 (dies: %v): %s\nit was accepted as lost because %s; take the row out",
				tc.src, got, tc.dies, tc.perl, tc.why)
		}
	}
}
