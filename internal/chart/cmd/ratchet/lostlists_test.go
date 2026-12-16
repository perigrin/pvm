// ABOUTME: Tests that every site the bar loses is on exactly one list: rebased-sites.txt or accepted-lost-sites.txt.
// ABOUTME: An accepted loss carries a perigrin ruling quoted verbatim; a listed site no longer lost, or listed twice, fails.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// acceptedEntry is one line of accepted-lost-sites.txt: the site, its bucket under RD's scope, the file as the oracle
// keys it, and the perigrin ruling that accepted the loss.
type acceptedEntry struct{ Site, Bucket, File, Reason string }

// ruling is a perigrin ruling quoted verbatim, dated, with what it accepted after it.
var ruling = regexp.MustCompile(`^perigrin, \d{4}-\d{2}-\d{2}: "[^"]+"`)

// readAcceptedLost reads accepted-lost-sites.txt at path, `#` lines comments. A line that is not four tab-separated
// fields, whose file is not its site's, whose bucket is none of the four, or whose reason quotes no dated perigrin
// ruling is an error.
func readAcceptedLost(path string) ([]acceptedEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []acceptedEntry
	for _, l := range strings.Split(string(b), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 4 {
			return nil, fmt.Errorf("%s: %q is not <site>\\t<rd-bucket>\\t<file>\\t<reason>", path, l)
		}
		e := acceptedEntry{f[0], f[1], f[2], f[3]}
		parts := strings.Split(e.Site, ":")
		if len(parts) < 3 || strings.Join(parts[:len(parts)-2], ":") != e.File {
			return nil, fmt.Errorf("%s: %q is not a site of %s", path, e.Site, e.File)
		}
		if !slices.Contains([]string{"exact", "wider", "wrong", "no-answer"}, e.Bucket) {
			return nil, fmt.Errorf("%s: %s: bucket %q", path, e.Site, e.Bucket)
		}
		if !ruling.MatchString(e.Reason) {
			return nil, fmt.Errorf("%s: %s: reason %q quotes no dated perigrin ruling", path, e.Site, e.Reason)
		}
		out = append(out, e)
	}
	return out, nil
}

// siteKey is a site's corpus key: <key>:<line>:<marker> less its last two fields.
func siteKey(site string) string {
	parts := strings.Split(site, ":")
	return strings.Join(parts[:max(len(parts)-2, 0)], ":")
}

// lostListed is each way the lists fail to name the lost sites exactly: a site on both lists, a listed site not lost
// in this run (as many times as listed), a listed site whose RD-scope bucket is not exact, and a lost site on neither.
// Only sites whose file graded holds count either way: a file not graded from its pinned tree in this run says nothing
// about whether its sites are lost.
func lostListed(lost []oracleSite, rebased []rebasedEntry, accepted []acceptedEntry, graded func(key string) bool) []string {
	left := map[string]int{}
	for _, s := range lost {
		if graded(s.Key) {
			left[s.String()]++
		}
	}
	var errs []string
	onRebased := map[string]bool{}
	for _, e := range rebased {
		onRebased[e.Site] = true
	}
	both := map[string]bool{}
	for _, e := range accepted {
		if onRebased[e.Site] && !both[e.Site] {
			both[e.Site] = true
			errs = append(errs, fmt.Sprintf("on both rebased-sites.txt and accepted-lost-sites.txt: %s", e.Site))
		}
	}
	take := func(list, site, bucket string) {
		if !graded(siteKey(site)) {
			return
		}
		if bucket != "exact" {
			errs = append(errs, fmt.Sprintf("%s: %s: RD-scope bucket %q, a lost site's is exact", list, site, bucket))
		}
		if left[site] == 0 {
			errs = append(errs, fmt.Sprintf("%s: listed and not lost in this run: %s", list, site))
			return
		}
		left[site]--
	}
	for _, e := range rebased {
		take("rebased-sites.txt", e.Site, e.Bucket)
	}
	for _, e := range accepted {
		take("accepted-lost-sites.txt", e.Site, e.Bucket)
	}
	for _, s := range lost {
		if graded(s.Key) && left[s.String()] > 0 {
			left[s.String()]--
			errs = append(errs, fmt.Sprintf("lost and not listed: %s", s))
		}
	}
	return errs
}

// TestLostListedExactly: lostListed passes the lists that name the lost sites exactly, and fails a site accepted and no
// longer lost, a site on both lists, a lost site on neither, and a site listed more times than it is lost. An entry
// whose file was not graded is not stale, and is not consumed.
func TestLostListedExactly(t *testing.T) {
	a, b := oracleSite{Key: "x.t", Line: 3, Marker: "rv2hv"}, oracleSite{Key: "x.t", Line: 9, Marker: "anonhash"}
	y := oracleSite{Key: "y.t", Line: 5, Marker: "rv2hv"}
	acc := func(s oracleSite) acceptedEntry {
		return acceptedEntry{s.String(), "exact", "x.t", `perigrin, 2026-12-16: "Accept the drop"`}
	}
	reb := func(s oracleSite) rebasedEntry {
		return rebasedEntry{s.String(), "exact", "run-time require at line 1"}
	}
	for _, c := range []struct {
		name     string
		lost     []oracleSite
		rebased  []rebasedEntry
		accepted []acceptedEntry
		ungraded string // a key whose file was not graded
		want     string
	}{
		{"each on one list", []oracleSite{a, b}, []rebasedEntry{reb(b)}, []acceptedEntry{acc(a)}, "", ""},
		{"accepted twice, lost twice", []oracleSite{a, a}, nil, []acceptedEntry{acc(a), acc(a)}, "", ""},
		{"accepted and no longer lost", []oracleSite{b}, []rebasedEntry{reb(b)}, []acceptedEntry{acc(a)}, "", "accepted-lost-sites.txt: listed and not lost in this run: x.t:3:rv2hv"},
		{"accepted, file not graded, so not stale", nil, nil, []acceptedEntry{acc(a)}, "x.t", ""},
		{"rebased, file not graded, so not stale", nil, []rebasedEntry{reb(a)}, nil, "x.t", ""},
		{"graded beside one not graded, still stale", nil, nil, []acceptedEntry{acc(a), acc(y)}, "x.t", "listed and not lost in this run: y.t:5:rv2hv"},
		{"on both lists", []oracleSite{a}, []rebasedEntry{reb(a)}, []acceptedEntry{acc(a)}, "", "on both"},
		{"on neither", []oracleSite{a, b}, nil, []acceptedEntry{acc(a)}, "", "lost and not listed: x.t:9:anonhash"},
		{"accepted more than lost", []oracleSite{a}, nil, []acceptedEntry{acc(a), acc(a)}, "", "listed and not lost in this run: x.t:3:rv2hv"},
	} {
		errs := lostListed(c.lost, c.rebased, c.accepted, func(k string) bool { return k != c.ungraded })
		if c.want == "" && len(errs) != 0 || c.want != "" && !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, c.want) }) {
			t.Errorf("%s: %q, want %q", c.name, errs, c.want)
		}
	}
}

// TestReadAcceptedLost: a well-formed line reads; one missing a field, naming another file, with no bucket, or with a
// reason that quotes no dated perigrin ruling is an error, never an empty list; a missing file is an error.
func TestReadAcceptedLost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accepted-lost-sites.txt")
	if _, err := readAcceptedLost(path); err == nil {
		t.Error("a missing list read")
	}
	const reason = `perigrin, 2026-12-16: "Accept the drop" (why)`
	for text, ok := range map[string]bool{
		"# c\nx.t:3:rv2hv\texact\tx.t\t" + reason + "\n": true,
		"x.t:3:rv2hv\texact\tx.t\n":                      false,
		"x.t:3:rv2hv\texact\ty.t\t" + reason + "\n":      false,
		"x.t:3:rv2hv\tlost\tx.t\t" + reason + "\n":       false,
		"x.t:3:rv2hv\texact\tx.t\tAccept the drop\n":     false,
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := readAcceptedLost(path); (err == nil) != ok || ok && len(got) != 1 {
			t.Errorf("%q: %v %v, want read %v", text, got, err, ok)
		}
	}
}
