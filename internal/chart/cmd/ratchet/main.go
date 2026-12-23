// ABOUTME: The chart ratchet: measures the chart spike against recursive descent and prints the contract lines.
// ABOUTME: Run by `make chart-ratchet`; exits 1 on a regression against testdata/ratchet/baseline.txt, 2 on an error.

// Command ratchet is the chart spike's ratchet. Its output contract is in
// internal/chart/README.md. It reads the working tree, from the repository
// root (T1 is in the tree; T1_CORPUS overrides it), perl.git t/
// (PERL5_CORPUS) and the tdt fixtures (TDT_FIXTURES) outside it: no commit,
// no refs/zhi, no network.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
)

var (
	testdata      = filepath.Join("internal", "chart", "testdata")
	baselineFile  = filepath.Join(testdata, "ratchet", "baseline.txt")
	knownFile     = filepath.Join(testdata, "lex-unmapped-known.txt")
	defectsFile   = filepath.Join(testdata, "lexer-defects.txt")
	tablesDir     = filepath.Join("internal", "chart", "grammar", "testdata", "tables")
	precedenceDir = filepath.Join(testdata, "precedence")
)

// keys is spec §9.5's key set in its fixed print order. It was fixed at the
// reset; added since are lex-overhead-aggregate (spec §9.3, fdb2ece2), the
// speed-stage-*, alloc-per-token-{recognize,forest} and gc-cpu-share-* keys
// (the Chart Parser Recovery Plan, perigrin's D2 and D5), waypoint 2's
// ten from oracle-wrong on (perigrin, 2026-11-10, "Yes, in one issue"), and the
// resolve and readings stage keys (perigrin, 2026-11-23, "Rule them in"; the
// precedence stage key it also ruled in is retired, as ParseWith no longer runs
// Constrain), and readings-total (perigrin, 2026-12-05, "Add a reported key
// (Recommended)"), and M1a's scope figures before oracle-wrong, oracle-exact-chart-rdscope (oracle-exact-chart-ownscope's
// slot until the scope swap made oracle-exact-chart the own scope's figure), oracle-bar-lost and
// loader-refused-unlisted (M1a design §8: "How the ratchet reports the two scope figures" is the builder's; D4, D6),
// and lex-overhead-ondemand, reported with no limit (perigrin, 2026-12-23, "Report only for now (Recommended)");
// std5k's cold speed ratio is retired (perigrin, 2026-11-14).
var keys = []string{
	"tables-drift", "leo-disagree", "ledger-gaps", "rd-accepted-chart-refused", "chart-accepted-both-refused",
	"lex-unmapped", "tdt-aligned", "tdt-mismatch", "tdt-unseen", "terminals-per-token",
	"tdt-unseen-unlisted", "tdt-unaligned-unlisted", "lex-overhead", "lex-overhead-std5k", "lex-overhead-aggregate", "lex-overhead-ondemand",
	"speed-ratio-std5k-longlived", "speed-ratio-aggregate-longlived", "speed-ratio-aggregate-perfile",
	"speed-stage-lex-aggregate-longlived", "speed-stage-recognize-aggregate-longlived", "speed-stage-forest-aggregate-longlived",
	"speed-stage-resolve-aggregate-longlived", "speed-stage-readings-aggregate-longlived",
	"alloc-per-token-chart", "alloc-per-token-rd", "alloc-per-token-recognize", "alloc-per-token-forest",
	"gc-cpu-share-chart", "gc-cpu-share-rd", "items-per-token", "set-reuse", "ledger-excluded",
	"superset-population", "superset-recognized", "rd-accepted-perl-refused", "chart-accepted-perl-refused",
	"oracle-exact-chart-rdscope", "oracle-bar-lost", "loader-refused-unlisted", "oracle-wrong", "oracle-exact-chart", "oracle-exact-rd", "precedence-disagree", "precedence-covered",
	"precedence-uncovered-unlisted", "readings-collapsed", "readings-total", "collapse-over-limit", "superset-population-perlgit", "chart-beats-rd",
}

func main() {
	g, ref, err := grammar.Committed()
	if err != nil {
		fmt.Fprintf(os.Stderr, "chart-ratchet: %v\n", err)
		os.Exit(2)
	}
	if len(os.Args) == 2 && os.Args[1] == "oracle" { // the grading measure alone, per corpus
		os.Exit(printOracle(g, ref))
	}
	// skip-tdt is for CI, which has no tdt fixtures (perigrin, 2026-12-08); README "Mainline".
	skipTDT := len(os.Args) == 2 && os.Args[1] == "skip-tdt"
	measured, _, err := measure(g, ref, os.Stderr)
	var tab *grammar.Tables
	if err == nil {
		// The chart's entry point: the embedded tables, which make test holds to what measure generated (M1a §4.3).
		tab, err = recognize.Embedded()
	}
	var files []File
	var srcs map[string][]byte
	if err == nil {
		files, srcs, err = corpus()
	}
	if err == nil {
		var pg []File
		pg, err = perlGit(perl5Root(), srcs)
		files = append(files, pg...)
	}
	if err == nil {
		err = measureLeo(tab, files, srcs, measured)
	}
	var in verdictInputs
	if err == nil {
		in, err = realInputs(tab, srcs)
	}
	var unmapped []string
	if err == nil {
		unmapped, err = measureLex(tab, files, in, srcs, measured)
	}
	if err == nil && !skipTDT {
		err = measureTDT(fixturesDir(os.Getenv("TDT_FIXTURES"), defaultTDT), g, tab, files, srcs, measured)
	}
	var rises map[string][]string
	if err == nil {
		rises, err = measureVerdicts(files, in, measured)
	}
	if err == nil {
		var lists barLists
		var corpora []oracleCorpus
		if lists, err = readBarLists(filepath.Join(testdata, "m1a")); err == nil {
			if corpora, err = oracleCorpora(); err == nil {
				err = measureOracle(corpora, defaultSubjects(tab), lists, measured, os.Stderr)
			}
		}
	}
	if err == nil {
		err = measurePrecedence(g, tab, precedenceDir, measured)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "chart-ratchet: %v\n", err)
		os.Exit(2)
	}
	if err := measureBench(tab, srcs[std5k], os.Stderr); err != nil { // last, so no key's timing follows it
		fmt.Fprintf(os.Stderr, "chart-ratchet: %v\n", err)
		os.Exit(2)
	}
	ms := report(measured)
	fmt.Print(Format(ms))

	baseline, err := os.ReadFile(baselineFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chart-ratchet: reading the baseline: %v\n", err)
		os.Exit(2)
	}
	known, err := os.ReadFile(knownFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chart-ratchet: %v\n", err)
		os.Exit(2)
	}
	listRises(os.Stderr, string(baseline), ms, rises)
	if skipTDT {
		fmt.Fprintf(os.Stderr, "chart-ratchet: skip-tdt: %s not measured and not compared\n", strings.Join(tdtKeyNames, ", "))
		ms = withoutTDT(ms)
	}
	os.Exit(check(ms, unmapped, string(baseline), string(known), os.Stderr))
}

// check compares one run with the baseline text and returns the exit code:
// 0, 1 on a regression, 2 when the baseline is malformed or its key set is
// not exactly the printed one.
func check(ms []Measure, unmapped []string, baselineText, known string, stderr io.Writer) int {
	baseline, err := Parse(baselineText)
	if err == nil {
		err = checkBaseline(baseline)
	}
	if err != nil {
		fmt.Fprintf(stderr, "chart-ratchet: %s: %v\n", baselineFile, err)
		return 2
	}
	regressions := Compare(baseline, ms, unmapped, known)
	for _, r := range regressions {
		fmt.Fprintf(stderr, "chart-ratchet: %s\n", r)
	}
	if len(regressions) > 0 {
		return 1
	}
	return 0
}

// report lays measured values out in the fixed order, na for every key
// nothing measured yet. A measured key with no slot is a bug, so it panics.
func report(measured map[string]string) []Measure {
	for k := range measured {
		if !slices.Contains(keys, k) {
			panic("chart-ratchet: measured key " + k + " has no place in the print order")
		}
	}
	ms := make([]Measure, len(keys))
	for i, k := range keys {
		v, ok := measured[k]
		if !ok {
			v = na
		}
		ms[i] = Measure{k, v}
	}
	return ms
}

// measure takes the measurements that read the grammar alone, naming each
// drifted table on stderr, and returns the generated tables for the corpus
// measurements (lex.go). It measures nothing from a grammar the generator
// refuses: that is an error, not a smaller count.
func measure(g *grammar.Grammar, ref []grammar.Entry, stderr io.Writer) (map[string]string, *grammar.Tables, error) {
	tab, err := grammar.Generate(g, ref)
	if err != nil {
		return nil, nil, fmt.Errorf("the generator refuses the grammar:\n%w", err)
	}
	gaps, excluded, err := grammar.LedgerCounts()
	if err != nil {
		return nil, nil, fmt.Errorf("the port ledger: %w", err)
	}
	dir, err := os.MkdirTemp("", "chart-tables-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	if err := grammar.WriteTables(dir, tab.Files()); err != nil {
		return nil, nil, fmt.Errorf("tables-drift: %w", err)
	}
	drift, err := grammar.TablesDrift(tablesDir, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("tables-drift: %w", err)
	}
	for _, d := range drift {
		fmt.Fprintf(stderr, "chart-ratchet: tables-drift: %s\n", d)
	}
	return map[string]string{"ledger-gaps": strconv.Itoa(gaps), "ledger-excluded": strconv.Itoa(excluded),
		"tables-drift": strconv.Itoa(len(drift))}, tab, nil
}

// measurePrecedence adds the precedence referee's keys over the fixture in dir (spec §8), naming each disagreement
// and each unlisted uncovered resolution on stderr. A fixture it cannot read is an error, never a 0.
func measurePrecedence(g *grammar.Grammar, tab *grammar.Tables, dir string, measured map[string]string) error {
	c, err := chart.CountPrecedence(g, tab, dir)
	if err != nil {
		return fmt.Errorf("the precedence fixture: %w", err)
	}
	for _, d := range c.Disagree {
		fmt.Fprintf(os.Stderr, "%sprecedence-disagree: %s\n", linePrefix, d)
	}
	for _, u := range c.UncoveredUnlisted {
		fmt.Fprintf(os.Stderr, "%sprecedence-uncovered-unlisted: %s\n", linePrefix, u)
	}
	measured["precedence-disagree"] = strconv.Itoa(len(c.Disagree))
	measured["precedence-covered"] = strconv.Itoa(c.Covered)
	measured["precedence-uncovered-unlisted"] = strconv.Itoa(len(c.UncoveredUnlisted))
	return nil
}
