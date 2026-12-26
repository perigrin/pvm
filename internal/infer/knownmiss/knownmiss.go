// ABOUTME: Reads the known-miss list: the perl-recorded goldens infer misses because it picked a reading perl does not.
// ABOUTME: Every test that reads those goldens holds them through Check, so a listed miss is excused and nothing else is.

// Package knownmiss is the list of known misses and the check its readers share. internal/infer/README.md, "Goldens",
// says what may be on it.
package knownmiss

import (
	"fmt"
	"sort"
	"strings"
)

// PrecisionPrefix starts the name of an entry about a variable of testdata/precision_corpus.pl and not a fixture:
// "precision_corpus.pl:22:$sum".
const PrecisionPrefix = "precision_corpus.pl:"

// Miss is one entry: the fixture, the node infer picked a reading of, the rule that picked, the reading kept and the
// one perl has, and why.
type Miss struct{ Fixture, Node, Rule, Kept, Perl, Reason string }

// List is the entries by fixture.
type List map[string]Miss

// Parse reads a list: an entry a line, its six fields separated by tabs; blank lines and #-comments are skipped. An
// entry that lacks a field, and a fixture listed twice, is an error.
func Parse(data string) (List, error) {
	l := List{}
	for i, line := range strings.Split(data, "\n") {
		if line = strings.TrimSuffix(line, "\r"); strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			return nil, fmt.Errorf("line %d: %d fields, want fixture, node, rule, reading kept, perl's reading, reason", i+1, len(f))
		}
		for j, name := range []string{"fixture", "node", "rule", "reading kept", "perl's reading", "reason"} {
			if strings.TrimSpace(f[j]) == "" {
				return nil, fmt.Errorf("line %d: no %s", i+1, name)
			}
		}
		if _, dup := l[f[0]]; dup {
			return nil, fmt.Errorf("line %d: %s is listed twice", i+1, f[0])
		}
		l[f[0]] = Miss{f[0], f[1], f[2], f[3], f[4], f[5]}
	}
	return l, nil
}

// Check holds matches, whether each fixture matches its golden, to the list both ways, and returns what is wrong: a
// listed miss that matches, a mismatch not listed, and an entry for no fixture. Precision entries are not looked at.
func (l List) Check(matches map[string]bool) []string {
	var out []string
	for fx, ok := range matches {
		switch _, listed := l[fx]; {
		case listed && ok:
			out = append(out, fx+": listed as a known miss but matches its golden; move it back to matching.txt")
		case !listed && !ok:
			out = append(out, fx+": does not match its golden and is no known miss")
		}
	}
	for fx := range l {
		if _, ok := matches[fx]; !ok && !strings.HasPrefix(fx, PrecisionPrefix) {
			out = append(out, fx+": listed as a known miss but no such fixture")
		}
	}
	sort.Strings(out)
	return out
}
