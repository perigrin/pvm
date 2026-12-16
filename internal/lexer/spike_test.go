// ABOUTME: SPIKE (throwaway, never merged): correctness and timing of three arms of the branching lexer.
// ABOUTME: Merged mode (Branch), fixed fork-and-rejoin (BranchFixed) and on-demand (OnDemand), over the census corpora.

package lexer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// modeOnWith is modeOn with the branch function chosen.
func modeOnWith(src []byte, start State, br func(*Cursor, Token) (Point, bool)) ([]Token, []Point) {
	c := NewCursor(src, start)
	var pts []Point
	plain := Tokenize(src)
	for n := 0; n < len(plain); n = len(c.Tokens()) {
		if plain[n].Kind == Word {
			if p, ok := br(c, plain[n]); ok {
				pts = append(pts, p)
			}
		}
		if !c.Step() {
			break
		}
	}
	return c.Tokens(), pts
}

func merged(src []byte) []Point {
	_, p := modeOnWith(src, StartState(), (*Cursor).Branch)
	return p
}

func fixed(src []byte) []Point {
	_, p := modeOnWith(src, StartState(), (*Cursor).BranchFixed)
	return p
}

// odPoints reads the merged mode's points off an on-demand lattice: at each
// plain node where a word was read otherwise, each reading's path, followed
// in its own state, until it reaches a plain node (the rejoin) or closes.
func odPoints(g *ODLattice) []Point {
	var pts []Point
	for _, n := range g.Nodes {
		if !n.Plain || n.Next < 0 {
			continue
		}
		var p Point
		for _, r := range []Reading{ReadOperator, ReadList, ReadBlock} {
			id := n.ByReading[r]
			if id < 0 {
				continue
			}
			b := Branch{Reading: r, Toks: slices.Clone(n.ReadToks[r])}
			cur := g.Rep(id)
			for {
				m := g.Nodes[cur]
				if m.Plain {
					b.Rejoined = true
					b.Default = slices.Clone(g.Plain[n.TokIndex:m.TokIndex])
					break
				}
				if m.Next < 0 {
					b.Default = slices.Clone(g.Plain[n.TokIndex:min(len(g.Plain), n.TokIndex+len(b.Toks))])
					break
				}
				b.Toks = append(b.Toks, m.NextToks...)
				cur = g.Rep(m.Next)
			}
			if !b.Rejoined || !slices.Equal(b.Toks, b.Default) {
				p.Branches = append(p.Branches, b)
			}
		}
		if len(p.Branches) > 0 {
			p.Word = n.NextToks[0]
			pts = append(pts, p)
		}
	}
	return pts
}

func onDemand(src []byte, nested bool) *ODLattice {
	return OnDemand(src, StartState(), ODOptions{Nested: nested, Keep: true})
}

// spikeCorpora is the census corpora, with each file's bytes after a BOM.
type spikeFile struct {
	corpus, name string
	src          []byte
	bom          int
}

func spikeCorpora(t *testing.T) []spikeFile {
	var out []spikeFile
	for _, c := range modeOffCorpora(t) {
		for _, f := range c.files {
			src, err := os.ReadFile(filepath.Join(c.root, f))
			if err != nil {
				t.Fatal(err)
			}
			bom := 0
			if bytes.HasPrefix(src, []byte("\xef\xbb\xbf")) {
				bom = 3
			}
			out = append(out, spikeFile{c.name, f, src[bom:], bom})
		}
	}
	return out
}

// censusPoint is one points-file line: where, perl's reading and the
// rendered segmentation per reading.
type censusPoint struct {
	byte  int
	word  string
	perl  string
	cols  map[string]string // operator, term, block -> rendered
	found bool
}

func censusPoints(t *testing.T) map[string]map[string][]*censusPoint {
	out := map[string]map[string][]*censusPoint{}
	for _, c := range []string{"t1", "perlgit", "chalk"} {
		b, err := os.ReadFile(filepath.Join("..", "chart", "testdata", "branching", "points", c+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		out[c] = map[string][]*censusPoint{}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if strings.HasPrefix(l, "#") || l == "" {
				continue
			}
			f := strings.Split(l, "\t")
			var by int
			fmt.Sscan(f[1], &by)
			cp := &censusPoint{byte: by, word: f[2], perl: f[len(f)-2], cols: map[string]string{"operator": f[8], "term": f[9], "block": f[10]}}
			out[c][f[0]] = append(out[c][f[0]], cp)
		}
	}
	return out
}

// render is internal/chart's render: the first five significant tokens after
// the word, kind and text, + where a block opens or closes, > where a term
// follows.
func render(src []byte, ts []Token) string {
	var sig []Token
	for _, t := range ts {
		if !IsTrivia(t.Kind) {
			sig = append(sig, t)
		}
	}
	if len(sig) > 0 {
		sig = sig[1:]
	}
	var out []string
	for i, t := range sig {
		if i == 5 {
			out = append(out, "...")
			break
		}
		tx := string(src[t.Start:t.End])
		if len(tx) > 16 {
			tx = tx[:16] + "..."
		}
		s := fmt.Sprintf("%s%q", t.Kind, tx)
		if t.OpensBlock {
			s += "+"
		}
		if t.TermFollows {
			s += ">"
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return "(end)"
	}
	return strings.Join(out, " ")
}

// segment is reading r's tokens at p, from the word, with the plain lex
// after its rejoin up to the latest rejoin of any reading, as the census's
// BranchPoint.Seg has it.
func segment(plain []Token, p Point, r Reading) []Token {
	k := slices.IndexFunc(plain, func(t Token) bool { return t == p.Word })
	far := k + 1
	for _, b := range p.Branches {
		if b.Rejoined {
			far = max(far, k+len(b.Default))
		} else {
			far = len(plain)
		}
	}
	for _, b := range p.Branches {
		if b.Reading == r {
			seg := slices.Clone(b.Toks)
			if b.Rejoined {
				seg = append(seg, plain[k+len(b.Default):far]...)
			}
			return seg
		}
	}
	return plain[k:far]
}

var readingByName = map[string]Reading{"operator": ReadOperator, "term": ReadList, "block": ReadBlock}

// TestSpikeArmsAgree: on every census corpus file, fixed fork-and-rejoin
// and on-demand give the merged mode's points, and at every census point
// each arm's segmentation for each reading, perl 5.42.0's among them,
// renders as the census recorded it.
func TestSpikeArmsAgree(t *testing.T) {
	census := censusPoints(t)
	type tally struct{ points, unrejoined, fixedDiff, odDiff, odDiffNested int }
	tal := map[string]*tally{}
	perlBad := map[string]int{}
	perlChecked := map[string]int{}
	farOnly := map[string]int{}
	for _, f := range spikeCorpora(t) {
		ta := tal[f.corpus]
		if ta == nil {
			ta = &tally{}
			tal[f.corpus] = ta
		}
		plain := Tokenize(f.src)
		m := merged(f.src)
		fx := fixed(f.src)
		od := odPoints(onDemand(f.src, false))
		odn := odPoints(onDemand(f.src, true))
		ta.points += len(m)
		for _, p := range m {
			if slices.ContainsFunc(p.Branches, func(b Branch) bool { return !b.Rejoined }) {
				ta.unrejoined++
			}
		}
		if !reflect.DeepEqual(m, fx) {
			ta.fixedDiff++
			t.Errorf("fixed: %s/%s: %s", f.corpus, f.name, pointsDiff(f.src, m, fx))
		}
		if d := pointsDiff(f.src, m, od); d != "" {
			ta.odDiff++
			t.Errorf("on-demand: %s/%s: %s", f.corpus, f.name, d)
		}
		if d := pointsDiff(f.src, m, odn); d != "" {
			ta.odDiffNested++
			t.Errorf("on-demand nested: %s/%s: %s", f.corpus, f.name, d)
		}
		for _, cp := range census[f.corpus][f.name] {
			for arm, pts := range map[string][]Point{"merged": m, "fixed": fx, "on-demand": od, "on-demand-nested": odn} {
				i := slices.IndexFunc(pts, func(p Point) bool { return p.Word.Start+f.bom == cp.byte })
				if i < 0 {
					perlBad[arm]++
					t.Errorf("%s: %s/%s byte %d %s: the census point is missing", arm, f.corpus, f.name, cp.byte, cp.word)
					continue
				}
				perlChecked[arm]++
				for name, want := range cp.cols {
					if want == "-" {
						continue
					}
					got := render(f.src, segment(plain, pts[i], readingByName[name]))
					if got != want && strings.TrimSuffix(got, " ...") == strings.TrimSuffix(want, " ...") {
						// The same five tokens; only where the latest rejoin
						// falls differs (a late rejoin, reported above).
						farOnly[arm]++
						continue
					}
					if got != want {
						if name == cp.perl {
							perlBad[arm]++
						}
						t.Errorf("%s: %s/%s byte %d %s, %s reading (perl: %s): got %s, census %s", arm, f.corpus, f.name, cp.byte, cp.word, name, cp.perl, got, want)
					}
				}
			}
		}
	}
	for _, c := range []string{"t1", "perlgit", "chalk"} {
		ta := tal[c]
		t.Logf("%s: merged points %d unrejoined %d; files differing: fixed %d, on-demand %d, on-demand nested %d", c, ta.points, ta.unrejoined, ta.fixedDiff, ta.odDiff, ta.odDiffNested)
	}
	t.Logf("census points checked per arm: %v; perl-reading mismatches or missing: %v; readings whose census render differs only by a later rejoin: %v", perlChecked, perlBad, farOnly)
}

// pointsDiff describes where b's points differ from a's, or "". An
// unrejoined branch is compared on the tokens both arms lexed.
func pointsDiff(src []byte, a, b []Point) string {
	var out []string
	idx := map[int]Point{}
	for _, p := range b {
		idx[p.Word.Start] = p
	}
	for _, p := range a {
		q, ok := idx[p.Word.Start]
		delete(idx, p.Word.Start)
		w := string(src[p.Word.Start:p.Word.End])
		if !ok {
			out = append(out, fmt.Sprintf("byte %d %q: missing", p.Word.Start, w))
			continue
		}
		if len(p.Branches) != len(q.Branches) {
			out = append(out, fmt.Sprintf("byte %d %q: %d branches, want %d", p.Word.Start, w, len(q.Branches), len(p.Branches)))
			continue
		}
		for i, x := range p.Branches {
			y := q.Branches[i]
			if x.Reading != y.Reading || x.Rejoined != y.Rejoined {
				out = append(out, fmt.Sprintf("byte %d %q: reading %d rejoined %v, want %d %v", p.Word.Start, w, y.Reading, y.Rejoined, x.Reading, x.Rejoined))
				continue
			}
			if x.Rejoined {
				if !slices.Equal(x.Toks, y.Toks) || !slices.Equal(x.Default, y.Default) {
					late := ""
					if len(y.Toks) > len(x.Toks) && len(y.Default) > len(x.Default) && slices.Equal(y.Toks[:len(x.Toks)], x.Toks) &&
						slices.Equal(y.Default[:len(x.Default)], x.Default) && slices.Equal(y.Toks[len(x.Toks):], y.Default[len(x.Default):]) {
						late = fmt.Sprintf(" LATE-REJOIN by %d shared tokens", len(y.Toks)-len(x.Toks))
					}
					out = append(out, fmt.Sprintf("byte %d %q reading %d: tokens differ (%d/%d vs %d/%d)%s", p.Word.Start, w, x.Reading, len(y.Toks), len(y.Default), len(x.Toks), len(x.Default), late))
				}
				continue
			}
			n := min(len(x.Toks), len(y.Toks))
			if !slices.Equal(x.Toks[:n], y.Toks[:n]) {
				out = append(out, fmt.Sprintf("byte %d %q reading %d unrejoined: tokens differ within the shorter", p.Word.Start, w, x.Reading))
			}
		}
	}
	for at := range idx {
		out = append(out, fmt.Sprintf("byte %d: extra point", at))
	}
	return strings.Join(out, "; ")
}

// spikeInput is one timing row: a name and its files' bytes.
type spikeInput struct {
	name  string
	files [][]byte
}

func spikeInputs(t *testing.T) []spikeInput {
	byCorpus := map[string][][]byte{}
	for _, f := range spikeCorpora(t) {
		byCorpus[f.corpus] = append(byCorpus[f.corpus], f.src)
	}
	read := func(p string) [][]byte {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return [][]byte{b}
	}
	synth := func(n int) [][]byte {
		return [][]byte{bytes.Repeat([]byte("foo /1/; $x = 1;\n"), n)}
	}
	ins := []spikeInput{
		{"chalk (244 files)", byCorpus["chalk"]},
		{"T1 (1508 files)", byCorpus["t1"]},
		{"perl.git t/ (620 files)", byCorpus["perlgit"]},
		{"edit5k.pl", read("../psc/testdata/latency/edit5k.pl")},
		{"std5k.pl", read("../chart/testdata/std5k.pl")},
		{"Builder/Calls.pm (100 KB, 0 points)", read("/home/user/perigrin/chalk/lib/Chalk/Target/LLVM/Builder/Calls.pm")},
		{"synthetic 1,000 points", synth(1000)},
		{"synthetic 3,000 points", synth(3000)},
	}
	if only := os.Getenv("SPIKE_ONLY"); only != "" {
		ins = slices.DeleteFunc(ins, func(in spikeInput) bool { return !strings.Contains(in.name, only) })
	}
	return ins
}

// TestSpikeTiming times each arm over each input, median of SPIKE_RUNS
// (default 5), with the bytes allocated per run (TotalAlloc), and logs the
// on-demand memo's stats. Run only with SPIKE_TIMING=1.
func TestSpikeTiming(t *testing.T) {
	if os.Getenv("SPIKE_TIMING") == "" {
		t.Skip("SPIKE_TIMING is not set")
	}
	runs := 5
	fmt.Sscan(os.Getenv("SPIKE_RUNS"), &runs)
	arms := []struct {
		name string
		run  func([]byte)
	}{
		{"mode off (Tokenize)", func(s []byte) { Tokenize(s) }},
		{"merged", func(s []byte) { merged(s) }},
		{"fixed fork-and-rejoin", func(s []byte) { fixed(s) }},
		{"on-demand (plain-path readings)", func(s []byte) { OnDemand(s, StartState(), ODOptions{}) }},
		{"on-demand (readings on every path)", func(s []byte) { OnDemand(s, StartState(), ODOptions{Nested: true}) }},
	}
	skipArm := os.Getenv("SPIKE_SKIP_ARM")
	for _, in := range spikeInputs(t) {
		size := 0
		for _, f := range in.files {
			size += len(f)
		}
		for _, a := range arms {
			if skipArm != "" && strings.Contains(a.name, skipArm) {
				continue
			}
			var ds []time.Duration
			var als []uint64
			for range runs {
				var m0, m1 runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m0)
				t0 := time.Now()
				for _, f := range in.files {
					a.run(f)
				}
				ds = append(ds, time.Since(t0))
				runtime.ReadMemStats(&m1)
				als = append(als, m1.TotalAlloc-m0.TotalAlloc)
			}
			sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
			slices.Sort(als)
			fmt.Printf("TIMING\t%s\t%d\t%s\t%v\t%v\t%v\t%.1f MB\n", in.name, size, a.name, ds[len(ds)/2].Round(time.Microsecond), ds[0].Round(time.Microsecond), ds[len(ds)-1].Round(time.Microsecond), float64(als[len(als)/2])/1e6)
		}
		for _, nested := range []bool{false, true} {
			var s ODStats
			peak, keyMax := 0, 0
			for _, f := range in.files {
				g := OnDemand(f, StartState(), ODOptions{Nested: nested})
				x := g.Stats
				s.Requests += x.Requests
				s.Clones += x.Clones
				s.Candidates += x.Candidates
				s.Hits += x.Hits
				s.Closed += x.Closed
				s.Compares += x.Compares
				s.KeySum += x.KeySum
				s.Edges += x.Edges
				s.KeyFixed = x.KeyFixed
				peak = max(peak, x.PeakLive)
				keyMax = max(keyMax, x.KeyMax)
			}
			mean := 0
			if s.Compares > 0 {
				mean = s.KeySum / s.Compares
			}
			fmt.Printf("MEMO\t%s\tnested=%v\trequests %d\tcandidates %d\tclones %d\thits %d\thit-rate %.4f\tcompares %d\tclosed %d\tpeak-live %d\tkey-fixed %d B\tkey-mean %d B\tkey-max %d B\n",
				in.name, nested, s.Requests, s.Candidates, s.Clones, s.Hits, float64(s.Hits)/float64(max(1, s.Requests+s.Hits)), s.Compares, s.Closed, peak, s.KeyFixed, mean, keyMax)
		}
	}
}

// TestSpikePerFile logs, per census file, the arms' times, slowest first by
// SPIKE_PERFILE's arm (merged, fixed or ondemand). Run only with SPIKE_PERFILE set.
func TestSpikePerFile(t *testing.T) {
	by := os.Getenv("SPIKE_PERFILE")
	if by == "" {
		t.Skip("SPIKE_PERFILE is not set")
	}
	type row struct {
		name                 string
		size, pts            int
		merged, fixed, ondem time.Duration
	}
	timeIt := func(f func()) time.Duration {
		best := time.Duration(1 << 62)
		for range 3 {
			t0 := time.Now()
			f()
			best = min(best, time.Since(t0))
		}
		return best
	}
	var rows []row
	for _, f := range spikeCorpora(t) {
		r := row{name: f.corpus + "/" + f.name, size: len(f.src), pts: len(merged(f.src))}
		r.merged = timeIt(func() { merged(f.src) })
		r.fixed = timeIt(func() { fixed(f.src) })
		r.ondem = timeIt(func() { OnDemand(f.src, StartState(), ODOptions{Nested: true}) })
		rows = append(rows, r)
	}
	key := map[string]func(row) time.Duration{"merged": func(r row) time.Duration { return r.merged }, "fixed": func(r row) time.Duration { return r.fixed }, "ondemand": func(r row) time.Duration { return r.ondem }}[by]
	sort.Slice(rows, func(i, j int) bool { return key(rows[i]) > key(rows[j]) })
	for _, r := range rows[:15] {
		fmt.Printf("PERFILE\t%s\t%d B\t%d points\tmerged %v\tfixed %v\ton-demand %v\n", r.name, r.size, r.pts, r.merged.Round(time.Microsecond), r.fixed.Round(time.Microsecond), r.ondem.Round(time.Microsecond))
	}
}
