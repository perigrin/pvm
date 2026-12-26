// ABOUTME: The golden-diagnostics ratchet: AnalyzeNode over testdata/lowered fixtures, against their committed goldens.
// ABOUTME: Each fixture matches, is a known miss with its reason, or never matched, and the test fails in both directions.

package infer_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/infer/knownmiss"
)

var updateLoweredRatchet = flag.Bool("infer.ratchet.update", false,
	"rewrite testdata/lowered/matching.txt with the fixtures infer matches")

// The golden ratchet holds what PSC reports for each fixture.
//
// A fixture is testdata/lowered/<slice>/<name>.pl, one directory per rule
// slice. Beside it, <name>.golden holds what PSC must report for it, in
// goldenReport's format. Nothing regenerates a golden: each is committed,
// and is edited only by hand.
//
// A new fixture's golden is written by hand, from what perl does with the
// fixture. Record what now matches with
//
//	go test ./internal/infer/ -run '^TestLoweredGoldenRatchet$' -infer.ratchet.update -count=1
//
// and run the ratchet without the flag to green.
//
// A fixture whose golden is right and which infer does not match yet goes on
// never-matched.txt. A fixture that stops matching is a regression, unless
// infer picked a reading perl does not have: then it moves to known-miss.txt,
// with its reason, which is the only way matching.txt shrinks.
//
// A golden is never edited to make a fixture match: goldens.sha256 holds each
// to its checksum. One that perl disagrees with is changed only by a ruling
// of perigrin's, and the commit that modifies it re-pins the checksum under a
// comment naming the ruling and carries one trailer per changed golden,
// naming the cause,
//
//	Diagnostics-changed: decl/our.golden: <why the old answer was wrong>
//
// Adding a new golden needs its line in goldens.sha256 and no trailer.

// loweredDir holds the fixtures, their goldens, their checksums and the three lists.
const loweredDir = "testdata/lowered"

// loweredFixtures returns every fixture, as a path relative to loweredDir
// with forward slashes ("decl/my.pl"), sorted. matching.txt lists the same
// spelling.
func loweredFixtures(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(loweredDir, "*", "*.pl"))
	if err != nil {
		t.Fatalf("globbing %s: %v", loweredDir, err)
	}
	var out []string
	for _, m := range matches {
		rel, err := filepath.Rel(loweredDir, m)
		if err != nil {
			t.Fatalf("%s: %v", m, err)
		}
		out = append(out, filepath.ToSlash(rel))
	}
	sort.Strings(out)
	return out
}

// goldenPath is the golden file beside the fixture fixture names.
func goldenPath(fixture string) string {
	return filepath.Join(loweredDir, filepath.FromSlash(strings.TrimSuffix(fixture, ".pl")+".golden"))
}

// goldenReport renders what an analysis reports, in the format the goldens
// hold: a line per diagnostic, its span, code and message, and a line per
// symbol, its name and type, sorted. Annotations are not in it: they are
// keyed by node id, which a golden cannot spell, and what PSC reports is the
// diagnostics and the symbol table.
func goldenReport(diags []infer.Diagnostic, st *infer.SymbolTable) string {
	var lines []string
	for _, d := range diags {
		lines = append(lines, fmt.Sprintf("diag %d %d %s %s", d.StartByte, d.EndByte, d.Code, d.Message))
	}
	for _, s := range st.AllSymbols() {
		lines = append(lines, fmt.Sprintf("sym %s %s", s.Name, s.Type))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

// loweredInc is the -I every fixture is analysed with: calls/imported_block.pl
// uses My::Block from calls/My/Block.pm, which perl 5.42.0 finds only when
// a -I names calls.
var loweredInc = filepath.Join(loweredDir, "calls")

// loweredReports is each fixture's report from AnalyzeNode, as goldenReport
// renders it: loaded, parsed and analysed through a project index with
// loweredInc as its only -I and no perl resolved.
var loweredReports = sync.OnceValues(func() (map[string]string, error) {
	paths, err := filepath.Glob(filepath.Join(loweredDir, "*", "*.pl"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, path := range paths {
		rel, err := filepath.Rel(loweredDir, path)
		if err != nil {
			return nil, err
		}
		res, err := infer.NewNodeProjectIndex(load.INC{Include: []string{loweredInc}}).AnalyzeFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out[filepath.ToSlash(rel)] = goldenReport(res.Diagnostics, res.Symbols)
	}
	return out, nil
})

// loweredMatches is whether each fixture's report is its golden, and the two
// side by side where it is not.
func loweredMatches(t *testing.T) (matches map[string]bool, diffs map[string]string) {
	t.Helper()
	reports, err := loweredReports()
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) == 0 {
		t.Fatalf("no fixtures under %s/*/*.pl", loweredDir)
	}
	matches, diffs = map[string]bool{}, map[string]string{}
	for fx, got := range reports {
		want, err := os.ReadFile(goldenPath(fx))
		if err != nil {
			t.Fatalf("%s: no golden; write one beside the fixture: %v", fx, err)
		}
		if matches[fx] = got == string(want); !matches[fx] {
			diffs[fx] = fmt.Sprintf("--- golden\n%s--- infer\n%s", want, got)
		}
	}
	return matches, diffs
}

// readFixtureList reads matching.txt or never-matched.txt: one fixture per
// line, blank lines and #-comments ignored.
func readFixtureList(t *testing.T, name string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(loweredDir, name))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			listed[line] = true
		}
	}
	return listed
}

// readKnownMisses reads known-miss.txt.
func readKnownMisses(t *testing.T) knownmiss.List {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(loweredDir, "known-miss.txt"))
	if err != nil {
		t.Fatal(err)
	}
	misses, err := knownmiss.Parse(string(data))
	if err != nil {
		t.Fatalf("known-miss.txt: %v", err)
	}
	return misses
}

// TestLoweredGoldenRatchet fails in both directions: a fixture that does not
// match its golden and is neither a known miss nor on never-matched.txt is a
// regression, and one that matches must be on matching.txt and on neither
// other list.
func TestLoweredGoldenRatchet(t *testing.T) {
	matches, diffs := loweredMatches(t)
	fixtures := loweredFixtures(t)

	if *updateLoweredRatchet {
		body := "# Fixtures under testdata/lowered whose analysis by infer matches its golden.\n" +
			"# Rewritten by -infer.ratchet.update; TestLoweredGoldenRatchet holds it in both directions.\n"
		for _, fx := range fixtures {
			if matches[fx] {
				body += fx + "\n"
			}
		}
		if err := os.WriteFile(filepath.Join(loweredDir, "matching.txt"), []byte(body), 0o644); err != nil {
			t.Fatalf("writing matching.txt: %v", err)
		}
		return
	}

	listed, never := readFixtureList(t, "matching.txt"), readFixtureList(t, "never-matched.txt")
	for _, fx := range fixtures {
		switch {
		case never[fx] && matches[fx]:
			t.Errorf("%s: on never-matched.txt but matches its golden; move it to matching.txt", fx)
		case never[fx]:
			delete(matches, fx) // not for the known-miss list to judge
		case matches[fx] && !listed[fx]:
			t.Errorf("%s: matches its golden but is not listed; record it with -infer.ratchet.update", fx)
		}
	}
	for _, problem := range readKnownMisses(t).Check(matches) {
		fx, _, _ := strings.Cut(problem, ":")
		t.Errorf("%s\n%s", problem, diffs[fx])
	}
}
