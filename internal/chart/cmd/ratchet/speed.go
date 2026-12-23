// ABOUTME: The §9.3 speed protocol: alternating chart/reference passes, GC outside the timed span, medians of pairs.
// ABOUTME: Also the aggregate's file set: std5k.pl, edit5k.pl and any file above 10% of RD's population time left out.

package main

import (
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"slices"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// Runner parses one file. Side makes a fresh one: once per pass long-lived,
// once per file cold.
type (
	Runner func(path string)
	Side   func() Runner
)

// File is one file of the population and the corpus it came from.
type File struct{ Path, Corpus string }

// Protocol times Chart against Ref (recursive descent, or lexer.Tokenize for
// lex-overhead). Now and GC are injected so tests can run it on a fake clock.
// lex-overhead is measured only when the 1-minute load read from LoadPath is
// at most LoadLimit (lexOverheadKeys); tests point LoadPath at a file.
// Prepare, where set, is the chart side's per-pass preparation hook: it runs
// before each chart pass, after its GC and before its clock starts.
type Protocol struct {
	Chart, Ref Side
	Prepare    func()
	Now        func() time.Duration
	GC         func()
	Stderr     io.Writer
	LoadPath   string
	LoadLimit  float64
}

const (
	warmupPairs  = 2
	timedPairs   = 9
	measurements = 3
)

// pass times one side over every file once, after a GC and prepare (nil for none) outside the span.
func (p Protocol) pass(side Side, prepare func(), files []string, cold bool) time.Duration {
	p.GC()
	if prepare != nil {
		prepare()
	}
	start := p.Now()
	var run Runner
	for _, f := range files {
		if run == nil || cold {
			run = side()
		}
		run(f)
	}
	return p.Now() - start
}

// Ratio is the median of three measurements of chart over Ref on files.
func (p Protocol) Ratio(name string, files []string, cold bool) float64 {
	ms := make([]float64, measurements)
	for m := range ms {
		ratios := make([]float64, 0, timedPairs)
		for i := range warmupPairs + timedPairs {
			c := p.pass(p.Chart, p.Prepare, files, cold)
			r := p.pass(p.Ref, nil, files, cold)
			if i >= warmupPairs {
				ratios = append(ratios, float64(c)/float64(r))
			}
		}
		slices.Sort(ratios)
		ms[m] = ratios[timedPairs/2]
		fmt.Fprintf(p.Stderr, "chart-ratchet: %s measurement %d: median %.4g min %.4g max %.4g\n",
			name, m+1, ms[m], ratios[0], ratios[timedPairs-1])
	}
	slices.Sort(ms)
	return ms[measurements/2]
}

// Aggregate returns timed less std5k.pl, edit5k.pl and every file whose
// recursive-descent time alone is more than 10% of recursive descent's over
// the whole population. rd is passed explicitly, not taken from p.Ref, so
// lex-overhead-aggregate and the speed ratios get one aggregate. A timed file outside
// the population is a caller bug, so it panics.
func (p Protocol) Aggregate(rd Side, population []File, timed []string) []string {
	rdTime := make(map[string]time.Duration, len(population))
	corpus := make(map[string]string, len(population))
	var total time.Duration
	for _, f := range population {
		rdTime[f.Path] = p.pass(rd, nil, []string{f.Path}, true)
		total += rdTime[f.Path]
		corpus[f.Path] = f.Corpus
	}
	var kept []string
	share := map[string]time.Duration{}
	var keptTotal time.Duration
	for _, f := range timed {
		if _, ok := rdTime[f]; !ok {
			panic("chart-ratchet: aggregate: timed file " + f + " is not in the population")
		}
		if b := filepath.Base(f); b == "std5k.pl" || b == "edit5k.pl" || rdTime[f]*10 > total {
			fmt.Fprintf(p.Stderr, "chart-ratchet: aggregate excludes %s (%.1f%% of RD's population time)\n",
				f, 100*float64(rdTime[f])/float64(total))
			continue
		}
		kept = append(kept, f)
		share[corpus[f]] += rdTime[f]
		keptTotal += rdTime[f]
	}
	for _, c := range slices.Sorted(maps.Keys(share)) {
		fmt.Fprintf(p.Stderr, "chart-ratchet: aggregate share %s %.1f%%\n", c, 100*float64(share[c])/float64(keptTotal))
	}
	return kept
}

// pipelineParse is the whole pipeline as the speed ratios time it; tests fake it on the protocol's clock.
var pipelineParse = forest.ParseWith

// pipelineSide is the chart as the speed ratios time it, checkpoint 3's
// definition: chart/lex, recognition judging precedence, the forest,
// resolve and the readings count (forest.ParseWith) over srcs. Side makes a
// recognizer per pass (long-lived) or per file (per-file), so the lifetimes
// live in the protocol. Every file's scope facts are obtained here, from in,
// before any timed span, as recursive descent's speed side resolves nothing
// (perigrin, 2026-11-10, "Leave it out"). A pipeline error panics: the verdict
// keys have already run the pipeline, so one here is a bug, not a slow file.
func pipelineSide(tab *grammar.Tables, files []File, in verdictInputs, srcs map[string][]byte) Side {
	scopes := make(map[string]forest.Scope, len(files))
	for _, f := range files {
		scopes[f.Path] = in.Scope(f.Path)
	}
	return func() Runner {
		r := recognize.New(tab, recognize.Options{})
		return func(path string) {
			if _, ref := pipelineParse(tab, r, srcs[path], scopes[path]); !pipelineReason[ref.Reason] {
				panic("chart-ratchet: speed: " + ref.Reason)
			}
		}
	}
}

// allocsPer is side's heap allocations per token over files, one cold pass
// after a GC (§9.3: a run too short to trigger a collection would hide it).
func allocsPer(side Side, files []string, tokens int) float64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for _, f := range files {
		side()(f)
	}
	runtime.ReadMemStats(&after)
	return float64(after.Mallocs-before.Mallocs) / float64(tokens)
}

const (
	gcCPUMetric    = "/cpu/classes/gc/total:cpu-seconds"
	totalCPUMetric = "/cpu/classes/total:cpu-seconds"
)

// cpuSeconds reads the two named runtime/metrics; one this runtime does not
// support is an error, never a zero.
func cpuSeconds(gcName, totalName string) (gc, total float64, err error) {
	s := []metrics.Sample{{Name: gcName}, {Name: totalName}}
	metrics.Read(s)
	for _, m := range s {
		if m.Value.Kind() != metrics.KindFloat64 {
			return 0, 0, fmt.Errorf("runtime/metrics does not support %s", m.Name)
		}
	}
	return s[0].Value.Float64(), s[1].Value.Float64(), nil
}

// gcShare is collector CPU-seconds over total CPU-seconds across one
// long-lived pass of side over files. The /cpu/classes metrics move only when
// a collection ends, so a forced one (gc) precedes each read: the window is
// the pass, its own last garbage collected. A total that did not move is an
// error, never 0 or NaN.
func gcShare(side Side, files []string, gc func(), read func() (gc, total float64, err error)) (float64, error) {
	gc()
	g0, t0, err := read()
	if err != nil {
		return 0, err
	}
	run := side()
	for _, f := range files {
		run(f)
	}
	gc()
	g1, t1, err := read()
	if err != nil {
		return 0, err
	}
	if t1 <= t0 {
		return 0, fmt.Errorf("the total CPU-seconds did not move over the pass")
	}
	return (g1 - g0) / (t1 - t0), nil
}

// measureSpeed adds the five speed and allocation keys to measured: p's Chart
// against its Ref (recursive descent) on std5k.pl alone long-lived, and on the
// aggregate agg long-lived and cold; allocations are per lexer token (tokens)
// over agg.
func measureSpeed(p Protocol, agg []string, tokens int, measured map[string]string) {
	one := []string{std5k}
	for _, r := range []struct {
		key   string
		files []string
		cold  bool
	}{
		{"speed-ratio-std5k-longlived", one, false},
		{"speed-ratio-aggregate-longlived", agg, false}, {"speed-ratio-aggregate-perfile", agg, true},
	} {
		measured[r.key] = fmt.Sprintf("%.4f", p.Ratio(r.key, r.files, r.cold))
	}
	measured["alloc-per-token-chart"] = fmt.Sprintf("%.3f", allocsPer(p.Chart, agg, tokens))
	measured["alloc-per-token-rd"] = fmt.Sprintf("%.3f", allocsPer(p.Ref, agg, tokens))
}

// measureStages adds the three speed-stage-*-aggregate-longlived keys: chart
// lex, recognition and the forest each timed alone against p's Ref (recursive
// descent) on agg, long-lived, each stage's inputs prepared outside its span
// (lattices for recognition, charts for the forest). They are in RD units, so
// their sum, printed on stderr and not a key, is the whole chart side's. It
// also adds alloc-per-token-recognize and alloc-per-token-forest: one pass of
// that stage alone over agg, its inputs and its recognizer made outside the
// count, per lexer token (tokens).
func measureStages[L, C any](p Protocol, agg []string, tokens int, lexOf func(path string) L, recognizer func() func(L) C,
	forestOf func(C, L), measured map[string]string) {
	ls, cs := make(map[string]L, len(agg)), make(map[string]C, len(agg))
	rec := recognizer()
	for _, f := range agg {
		ls[f] = lexOf(f)
		cs[f] = rec(ls[f])
	}
	sum := 0.0
	for _, s := range []struct {
		key, alloc string
		side       Side
	}{
		{"speed-stage-lex-aggregate-longlived", "", func() Runner { return func(f string) { lexOf(f) } }},
		{"speed-stage-recognize-aggregate-longlived", "alloc-per-token-recognize",
			func() Runner { rec := recognizer(); return func(f string) { rec(ls[f]) } }},
		{"speed-stage-forest-aggregate-longlived", "alloc-per-token-forest",
			func() Runner { return func(f string) { forestOf(cs[f], ls[f]) } }},
	} {
		p.Chart = s.side
		r := p.Ratio(s.key, agg, false)
		sum += r
		measured[s.key] = fmt.Sprintf("%.4f", r)
		if s.alloc != "" {
			run := s.side() // long-lived: one runner for the pass, made before the count
			measured[s.alloc] = fmt.Sprintf("%.3f", allocsPer(func() Runner { return run }, agg, tokens))
		}
	}
	fmt.Fprintf(p.Stderr, "chart-ratchet: speed-stage sum lex+recognize+forest %.4f\n", sum)
}

// narrowedLattice is src's token stream, lexed as forest.Parse lexes it (lexOnDemand), and the lattice forest.Narrow
// narrows it to under scope, which is what forest.ParseWith recognizes; recognition's timed lattices and the stages'
// forests are both made here.
func narrowedLattice(tab *grammar.Tables, src []byte, scope forest.Scope) (*lex.Stream, *lex.Lattice[lex.None]) {
	s := lexOnDemand(src, tab.Tokens, scope.Hints...)
	return s, forest.Narrow(tab, s, src, scope)
}

// stageFuncs are the three stages measureStages times: lexOf narrows as forest.ParseWith narrows (so recognizer is
// handed narrowed lattices), recognizer recognizes a lattice, forestOf builds its forest. A recognizer error panics.
func stageFuncs(tab *grammar.Tables, scopes map[string]forest.Scope, srcs map[string][]byte) (
	lexOf func(string) *lex.Lattice[lex.None], recognizer func() func(*lex.Lattice[lex.None]) *recognize.Chart,
	forestOf func(*recognize.Chart, *lex.Lattice[lex.None])) {
	lexOf = func(path string) *lex.Lattice[lex.None] { // narrowed as forest.ParseWith narrows it
		_, l := narrowedLattice(tab, srcs[path], scopes[path])
		return l
	}
	recognizer = func() func(*lex.Lattice[lex.None]) *recognize.Chart {
		r := recognize.New(tab, recognize.Options{})
		return func(l *lex.Lattice[lex.None]) *recognize.Chart {
			c, err := recognize.Recognize(r, l)
			if err != nil {
				panic("chart-ratchet: speed: " + err.Error())
			}
			return c
		}
	}
	forestOf = func(c *recognize.Chart, l *lex.Lattice[lex.None]) { forest.Build(tab, c, l) }
	return lexOf, recognizer, forestOf
}

// chartStages times the chart's stages (measureStages, then
// measurePipelineStages under scope) over tab, and adds
// gc-cpu-share-chart (lex, recognize and forest) and gc-cpu-share-rd (p's
// Ref), each over one pass of agg, taken before measureStages prepares its
// lattices and charts so they are not live. Like pipelineSide, a recognizer
// error panics; a refused file has no forest, so forest.Build returns at once
// and its forest stage does almost nothing.
func chartStages(p Protocol, tab *grammar.Tables, agg []string, tokens int, srcs map[string][]byte, scope func(string) forest.Scope,
	measured map[string]string) error {
	scopes := make(map[string]forest.Scope, len(agg)) // read outside every span, as pipelineSide reads them
	for _, path := range agg {
		scopes[path] = scope(path)
	}
	lexOf, recognizer, forestOf := stageFuncs(tab, scopes, srcs)
	chart := func() Runner {
		rec := recognizer()
		return func(f string) { l := lexOf(f); forestOf(rec(l), l) }
	}
	read := func() (float64, float64, error) { return cpuSeconds(gcCPUMetric, totalCPUMetric) }
	for _, g := range []struct {
		key  string
		side Side
	}{{"gc-cpu-share-chart", chart}, {"gc-cpu-share-rd", p.Ref}} {
		share, err := gcShare(g.side, agg, p.GC, read)
		if err != nil {
			return fmt.Errorf("%s: %w", g.key, err)
		}
		measured[g.key] = fmt.Sprintf("%.4f", share)
	}
	measureStages(p, agg, tokens, lexOf, recognizer, forestOf, measured)
	return measurePipelineStages(p, tab, agg, srcs, scope, measured)
}

// stageInput is one file's input to a stage after the forest: f, nil where the chart or an earlier stage refused the
// file, and what Resolve reads.
type stageInput struct {
	path  string
	f     *forest.Forest
	s     *lex.Stream
	src   []byte
	scope forest.Scope
}

// pipelineStage is one of forest.ParseWith's stages after the forest: its key, and run, false where it refuses the
// file.
type pipelineStage struct {
	key string
	run func(*grammar.Tables, stageInput) bool
}

// pipelineStages are ParseWith's stages after the forest, in its order; tests wrap them to see their inputs.
var pipelineStages = []pipelineStage{
	{"speed-stage-resolve-aggregate-longlived", func(tab *grammar.Tables, in stageInput) bool {
		return forest.Resolve(tab, in.f, in.s, in.src, in.scope) < 0
	}},
	{"speed-stage-readings-aggregate-longlived", func(tab *grammar.Tables, in stageInput) bool {
		in.f.CountReadings(tab)
		return true
	}},
}

// measurePipelineStages adds the two stage keys after the forest: resolve and the
// readings count each timed alone against p's Ref (recursive descent) on agg, long-lived. Each stage's input is
// prepared outside every span: the forest of the lattice narrowed under scope(path), the scope the speed ratios'
// pipeline runs under, then after resolve; each pass times a fresh copy (stageSide). A file the chart
// or an earlier stage refused stays in the timed population and the stage does nothing for it; each
// stage prints how many such files it had. Library operators have no key, so the stage keys do not sum to the pipeline.
func measurePipelineStages(p Protocol, tab *grammar.Tables, agg []string, srcs map[string][]byte, scope func(string) forest.Scope,
	measured map[string]string) error {
	ins, err := stageInputs(tab, agg, srcs, scope)
	if err != nil {
		return err
	}
	for _, st := range pipelineStages {
		refused := 0
		for _, in := range ins {
			if in.f == nil {
				refused++
			}
		}
		fmt.Fprintf(p.Stderr, "%s%s: %d of %d files refused before the stage\n", linePrefix, st.key, refused, len(agg))
		p.Prepare, p.Chart = stageSide(tab, st, ins)
		measured[st.key] = fmt.Sprintf("%.4f", p.Ratio(st.key, agg, false))
		advance(tab, st, ins)
	}
	return nil
}

// stageInputs is each file's input to the first stage after the forest: forest.Build's forest of the lattice
// narrowedLattice makes under scope(path), as ParseWith recognizes it, nil where the chart refuses the file.
func stageInputs(tab *grammar.Tables, files []string, srcs map[string][]byte, scope func(string) forest.Scope) (map[string]stageInput, error) {
	r := recognize.New(tab, recognize.Options{})
	ins := make(map[string]stageInput, len(files))
	for _, path := range files {
		in := stageInput{path: path, src: srcs[path], scope: scope(path)}
		s, l := narrowedLattice(tab, in.src, in.scope)
		in.s = s
		c, err := recognize.Recognize(r, l)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		in.f = forest.Build(tab, c, l)
		ins[path] = in
	}
	return ins, nil
}

// stageSide is st over ins as a Protocol's chart side: prepare, its per-pass hook, copies every input forest, and the
// runner runs st on its file's copy and drops it, so one pass's copies are held at a time and the next GC collects
// them. A file with no input costs a map lookup.
func stageSide(tab *grammar.Tables, st pipelineStage, ins map[string]stageInput) (prepare func(), side Side) {
	copies := make(map[string]*forest.Forest, len(ins))
	prepare = func() {
		for path, in := range ins {
			if in.f != nil {
				copies[path] = in.f.Copy()
			}
		}
	}
	side = func() Runner {
		return func(path string) {
			if f := copies[path]; f != nil {
				delete(copies, path)
				in := ins[path]
				in.f = f
				st.run(tab, in)
			}
		}
	}
	return prepare, side
}

// advance runs st once on each input in place, outside every span, leaving the next stage's input: nil where st
// refuses the file.
func advance(tab *grammar.Tables, st pipelineStage, ins map[string]stageInput) {
	for path, in := range ins {
		if in.f != nil && !st.run(tab, in) {
			in.f = nil
			ins[path] = in
		}
	}
}

// measureBench runs chart's BenchLex, BenchRecognize and BenchExpected, and forest's Bench as BenchForest, on std5k.pl
// (spec §9.3: benchmarks run in the ratchet, not in make test) and writes one measurement line each to stderr. They are
// not keys.
//
// A b.Fatal inside testing.Benchmark panics here, outside a test binary, so the one step that can fail,
// recognizing src, is checked first, and a failure, or a source the chart refuses, is returned naming the benchmarks
// that run it.
func measureBench(tab *grammar.Tables, src []byte, stderr io.Writer) error {
	s, _ := lex.Lex(src, tab.Tokens)
	c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), lex.Linear(s))
	if err != nil {
		return fmt.Errorf("BenchRecognize, BenchExpected and BenchForest: %w", err)
	}
	if !c.Accepted() { // BenchForest would time nothing and report it as a figure
		return fmt.Errorf("BenchForest: the chart refuses the source, so it has no forest to time")
	}
	for _, b := range []struct {
		name string
		f    func(*testing.B, *grammar.Tables, []byte)
	}{{"BenchLex", chart.BenchLex}, {"BenchRecognize", chart.BenchRecognize}, {"BenchExpected", chart.BenchExpected}, {"BenchForest", forest.Bench}} {
		r := testing.Benchmark(func(tb *testing.B) { b.f(tb, tab, src) })
		fmt.Fprintf(stderr, "%s%s %d ns/op %d allocs/op\n", linePrefix, b.name, r.NsPerOp(), r.AllocsPerOp())
	}
	return nil
}
