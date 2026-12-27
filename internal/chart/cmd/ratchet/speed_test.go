// ABOUTME: Tests the §9.3 speed protocol on a fake clock: alternation, GC outside the timed span, pairs, medians.
// ABOUTME: Also the aggregate's exclusions: std5k.pl, edit5k.pl and the strict 10%-of-the-lexer's-time rule over the whole population.

package main

import (
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
)

// fakeWorld is a deterministic clock that only moves when a side runs a
// file: ref costs cost[path], the chart cost[path] times chartMult(pair),
// where pair counts pairs from pass starts (a pass reads Now twice, a pair
// four times), so a stray GC shows in the event log rather than in pair.
type fakeWorld struct {
	t         time.Duration
	nows      int
	log       []string
	cost      map[string]time.Duration
	chartMult func(pair int) float64
	stderr    strings.Builder
}

func (w *fakeWorld) side(name string) Side {
	return func() Runner {
		w.log = append(w.log, "new "+name)
		return func(path string) {
			w.log = append(w.log, name+" "+path)
			c := w.cost[path]
			if name == "chart" {
				c = time.Duration(float64(c) * w.chartMult(w.nows/4))
			}
			w.t += c
		}
	}
}

func (w *fakeWorld) protocol() Protocol {
	return Protocol{
		Chart:  w.side("chart"),
		Ref:    w.side("ref"),
		Now:    func() time.Duration { w.log = append(w.log, "now"); w.nows++; return w.t },
		GC:     func() { w.log = append(w.log, "gc") },
		Stderr: &w.stderr,
	}
}

// aggregate runs Aggregate on w's protocol, whose Ref the 10% rule times.
func (w *fakeWorld) aggregate(pop []File, timed []string) []string {
	return w.protocol().Aggregate(pop, timed)
}

func TestSpeedProtocol(t *testing.T) {
	files := []string{"a.pl", "b.pl"}
	// 3 measurements of 2 warm-up + 9 timed pairs. Warm-ups are absurd so
	// a protocol that times them shows. Each row has one outlier, so its
	// mean is not its median; the measurement medians 9.5, 0.5, 1.5 have a
	// mean (3.83) and a first value (9.5) that both differ from their median.
	timed := [][]float64{
		{9.9, 9.1, 9.8, 9.2, 9.5, 99, 9.3, 9.7, 9.4},
		{0.9, 0.1, 5, 0.2, 0.5, 0.7, 0.3, 0.6, 0.4},
		{1.1, 1.9, 1.2, 1.5, 1.7, 1.3, 1.6, 1.4, 20},
	}
	mult := func(pair int) float64 {
		m, i := pair/11, pair%11
		if m >= len(timed) {
			return 1 // a pair beyond the protocol's 33; the event log reports it
		}
		if i < 2 {
			return 0.01
		}
		return timed[m][i-2]
	}

	for _, cold := range []bool{false, true} {
		w := &fakeWorld{cost: map[string]time.Duration{"a.pl": 1000, "b.pl": 3000}, chartMult: mult}
		got := w.protocol().Ratio("test", files, cold)
		if math.Abs(got-1.5) > 1e-9 {
			t.Errorf("cold=%v: ratio %v, want the median of the three measurement medians, 1.5", cold, got)
		}

		// Alternation, chart first; a GC before each pass, outside the
		// timed span; one parser per pass long-lived, one per file cold.
		pass := func(name string) []string {
			l := []string{"gc", "now"}
			for i, f := range files {
				if cold || i == 0 {
					l = append(l, "new "+name)
				}
				l = append(l, name+" "+f)
			}
			return append(l, "now")
		}
		var want []string
		for range 3 * 11 {
			want = append(want, pass("chart")...)
			want = append(want, pass("ref")...)
		}
		if !slices.Equal(w.log, want) {
			t.Errorf("cold=%v: event log\n%q\nwant\n%q", cold, w.log, want)
		}

		for _, s := range []string{"median 9.5 min 9.1 max 99", "median 0.5 min 0.1 max 5", "median 1.5 min 1.1 max 20"} {
			if !strings.Contains(w.stderr.String(), s) {
				t.Errorf("cold=%v: stderr %q does not report %q", cold, w.stderr.String(), s)
			}
		}
	}

	// RefFiles is what the reference's passes run over instead: 4000 of chart over 2 passes of 500.
	w := &fakeWorld{cost: map[string]time.Duration{"a.pl": 1000, "b.pl": 3000, "ref.go": 500}, chartMult: func(int) float64 { return 1 }}
	p := w.protocol()
	p.RefFiles = []string{"ref.go", "ref.go"}
	if got := p.Ratio("test", files, false); got != 4 {
		t.Errorf("with RefFiles: ratio %v, want 4", got)
	}

	// The aggregate: std5k.pl, edit5k.pl and code_too_large.t always out, a file above 10%
	// of the reference's time over the population out, the rest in, shares printed.
	w = &fakeWorld{cost: map[string]time.Duration{
		"t/std5k.pl": 10, "x/edit5k.pl": 10, "t1/big.t": 300, "t1/code_too_large.t": 1,
		"t1/a.t": 50, "t1/b.t": 50, "g/c.pl": 50, "g/d.pl": 50, "g/e.pl": 40,
	}}
	pop := []File{
		{"t/std5k.pl", "std5k"}, {"x/edit5k.pl", "edit5k"}, {"t1/big.t", "T1"},
		{"t1/code_too_large.t", "T1"},
		{"t1/a.t", "T1"}, {"t1/b.t", "T1"}, {"g/c.pl", "guacamole"}, {"g/d.pl", "guacamole"}, {"g/e.pl", "guacamole"},
	}
	var all []string
	for _, f := range pop {
		all = append(all, f.Path)
	}
	got := w.aggregate(pop, all)
	want := []string{"t1/a.t", "t1/b.t", "g/c.pl", "g/d.pl", "g/e.pl"}
	if !slices.Equal(got, want) {
		t.Errorf("aggregate %q, want %q", got, want)
	}
	for _, s := range []string{"excludes t/std5k.pl", "excludes x/edit5k.pl", "excludes t1/big.t", "excludes t1/code_too_large.t", "share T1 41.7%", "share guacamole 58.3%"} {
		if !strings.Contains(w.stderr.String(), s) {
			t.Errorf("stderr %q does not report %q", w.stderr.String(), s)
		}
	}
	// The reference's per-file times are taken one file at a time, a GC before each.
	for i := 0; i < len(w.log); i++ {
		if strings.HasPrefix(w.log[i], "ref ") && (i < 3 || w.log[i-3] != "gc") {
			t.Fatalf("reference timing of %s not preceded by a GC outside its span: %q", w.log[i], w.log)
		}
	}
}

// TestProtocolPrepareOutsideSpan: the chart side's hook runs once per chart pass, after its GC and before its clock
// starts, never on the reference side; preparing costs 1000 on the fake clock, yet the ratio reads the chart's 2 over
// the reference's 1; and each pass sees only the copies made for it.
func TestProtocolPrepareOutsideSpan(t *testing.T) {
	files := []string{"a.pl", "b.pl"}
	w := &fakeWorld{cost: map[string]time.Duration{"a.pl": 1, "b.pl": 1}, chartMult: func(int) float64 { return 2 }}
	p := w.protocol()
	prepared, copies := 0, map[string]int{}
	p.Prepare = func() {
		w.log = append(w.log, "prepare")
		w.t += 1000
		prepared++
		if len(copies) != 0 {
			t.Errorf("pass %d's hook found %v left from an earlier pass", prepared, copies)
		}
		for _, f := range files {
			copies[f] = prepared
		}
	}
	chart := p.Chart
	p.Chart = func() Runner {
		run := chart()
		return func(path string) {
			if copies[path] != prepared {
				t.Errorf("a pass ran %s on pass %d's copy, want pass %d's", path, copies[path], prepared)
			}
			delete(copies, path)
			run(path)
		}
	}
	if r := p.Ratio("test", files, false); r != 2 {
		t.Errorf("ratio %v, want 2: the hook outside the span", r)
	}
	if want := 3 * (warmupPairs + timedPairs); prepared != want {
		t.Errorf("the hook ran %d times, want once per chart pass (%d)", prepared, want)
	}
	var want []string
	for range 3 * (warmupPairs + timedPairs) {
		want = append(want, "gc", "prepare", "now", "new chart", "chart a.pl", "chart b.pl", "now",
			"gc", "now", "new ref", "ref a.pl", "ref b.pl", "now")
	}
	if !slices.Equal(w.log, want) {
		t.Errorf("event log\n%q\nwant\n%q", w.log, want)
	}
}

func TestSpeedProtocolExclusionBoundary(t *testing.T) {
	// Population total 1000: "edge" at exactly 10% stays, "over" just above is out.
	for _, tc := range []struct {
		cost    time.Duration
		wantOut bool
	}{{100, false}, {101, true}} {
		w := &fakeWorld{cost: map[string]time.Duration{"edge": tc.cost, "rest": 1000 - tc.cost}}
		pop := []File{{"edge", "T1"}, {"rest", "T1"}}
		got := w.aggregate(pop, []string{"edge", "rest"})
		if out := !slices.Contains(got, "edge"); out != tc.wantOut {
			t.Errorf("%d of 1000: excluded=%v, want %v", tc.cost, out, tc.wantOut)
		}
	}

	// Over the whole population, not the timed subset: "sub" is half the
	// subset's reference time but 5% of the population's, so it stays.
	w := &fakeWorld{cost: map[string]time.Duration{"sub": 50, "mate": 50}}
	pop := []File{{"sub", "T1"}, {"mate", "T1"}}
	for i := range 9 {
		p := fmt.Sprintf("other%d", i)
		w.cost[p] = 100
		pop = append(pop, File{p, "T1"})
	}
	if got := w.aggregate(pop, []string{"sub", "mate"}); !slices.Equal(got, []string{"sub", "mate"}) {
		t.Errorf("subset aggregate %q, want both files: the 10%% rule reads the whole population", got)
	}
}

// A timed path outside the population has no reference time to test against the
// 10% rule, so keeping it would skew the aggregate silently: it is refused.
func TestSpeedProtocolRefusesUnknownTimedPath(t *testing.T) {
	w := &fakeWorld{cost: map[string]time.Duration{"a": 1, "b": 1, "huge": 1000}}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "huge") {
			t.Fatalf("Aggregate with a timed path outside the population: recovered %v, want a refusal naming huge", r)
		}
	}()
	w.aggregate([]File{{"a", "T1"}, {"b", "T1"}}, []string{"a", "b", "huge"})
}

// TestSpeedLifetimes: the chart side makes one recognizer per pass
// long-lived and one per file per-file, and every pass visits every file
// exactly once.
func TestSpeedLifetimes(t *testing.T) {
	files := []string{"a.pl", "b.pl", "c.pl"}
	srcs := map[string][]byte{"a.pl": []byte("a"), "b.pl": []byte("b"), "c.pl": []byte("c")}
	passes := 3 * (warmupPairs + timedPairs) // chart passes of one Ratio
	in := verdictInputs{Scope: func(string) forest.Scope { return forest.Scope{} }}
	for _, cold := range []bool{false, true} {
		var tick time.Duration
		recognizers, visits := map[*recognize.Recognizer]bool{}, map[string]int{}
		fakePipeline(t, &tick, func(r *recognize.Recognizer, src []byte, _ forest.Scope) {
			recognizers[r] = true
			visits[string(src)]++
		})
		chart := pipelineSide(committedTables(t), []File{{"a.pl", "x"}, {"b.pl", "x"}, {"c.pl", "x"}}, in, srcs)
		p := Protocol{Chart: chart, Ref: func() Runner { return func(string) {} },
			Now: func() time.Duration { tick++; return tick }, GC: func() {}, Stderr: io.Discard}
		p.Ratio("test", files, cold)
		wantBuilt := passes
		if cold {
			wantBuilt = passes * len(files)
		}
		if len(recognizers) != wantBuilt {
			t.Errorf("cold=%v: %d recognizers constructed, want %d", cold, len(recognizers), wantBuilt)
		}
		for _, f := range files {
			if visits[string(srcs[f])] != passes {
				t.Errorf("cold=%v: %s visited %d times, want once per pass (%d)", cold, f, visits[string(srcs[f])], passes)
			}
		}
	}
}

var allocSink [][]byte

// TestAllocsPer: the figure is heap allocations over tokens, measured around the side's run.
func TestAllocsPer(t *testing.T) {
	side := func() Runner {
		return func(string) {
			for range 1000 {
				allocSink = append(allocSink[:0], make([]byte, 64)) // one allocation each, kept alive
			}
		}
	}
	got := allocsPer(side, []string{"a", "b"}, 100)
	if got < 20 || got > 25 { // 2000 allocations over 100 tokens, plus the runtime's own
		t.Errorf("allocations per token %v, want about 20", got)
	}
}

// A benchmark body that fails must surface as a ratchet error naming the
// benchmark: b.Fatal outside a test binary panics on a nil pointer inside testing.
// Tables with one terminal set make every lattice edge fall outside it, so recognizing fails.
func TestMeasureBenchReportsFailure(t *testing.T) {
	tab := *committedTables(t)
	tab.TerminalSets = tab.TerminalSets[:1]
	var out strings.Builder
	err := measureBench(&tab, []byte("my $x = 1;\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "BenchRecognize") {
		t.Fatalf("measureBench = %v; want an error naming BenchRecognize", err)
	}
	if out.Len() != 0 {
		t.Errorf("measureBench wrote %q before failing; want nothing", out.String())
	}
}

// TestMeasureBenchNeedsAcceptance: a source the chart refuses has no forest
// to time, so BenchForest on it is an error, not a figure of about 0 ns/op.
func TestMeasureBenchNeedsAcceptance(t *testing.T) {
	var out strings.Builder
	err := measureBench(committedTables(t), []byte("my $x = ;\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "BenchForest") || !strings.Contains(err.Error(), "refuses") {
		t.Fatalf("measureBench = %v; want an error naming BenchForest and the refusal", err)
	}
	if out.Len() != 0 {
		t.Errorf("measureBench wrote %q before failing; want nothing", out.String())
	}
}

// TestSpeedStagesTimed: on the fake clock lexing costs 1, recognition 2 and
// the forest 4 per file against the reference's 10, so each stage key
// reads its own stage alone (0.1, 0.2, 0.4) only if its inputs are prepared
// outside the span; recognition is long-lived, one recognizer per pass.
func TestSpeedStagesTimed(t *testing.T) {
	files := []string{"a.pl", "b.pl"}
	var now time.Duration
	recognizers := 0
	var stderr strings.Builder
	p := Protocol{
		Ref: func() Runner { return func(string) { now += 10 } },
		Now: func() time.Duration { return now }, GC: func() {}, Stderr: &stderr,
	}
	m := map[string]string{}
	measureStages(p, files, 1,
		func(path string) string { now++; return "lattice " + path },
		func() func(string) string {
			recognizers++
			return func(l string) string { now += 2; return "chart of " + l }
		},
		func(c, l string) {
			now += 4
			if c != "chart of "+l {
				t.Errorf("forest built from %q with %q, want that lattice's chart", c, l)
			}
		}, m)
	for k, want := range map[string]string{
		"speed-stage-lex-over-goparser-aggregate-longlived": "0.1000", "speed-stage-recognize-over-goparser-aggregate-longlived": "0.2000",
		"speed-stage-forest-over-goparser-aggregate-longlived": "0.4000",
	} {
		if m[k] != want {
			t.Errorf("%s = %q, want %s: the stage alone over the reference", k, m[k], want)
		}
	}
	if want := 3*(warmupPairs+timedPairs) + 2; recognizers != want { // one per timed pass, one to prepare the charts, one to count allocations
		t.Errorf("%d recognizers constructed, want %d (long-lived)", recognizers, want)
	}
	if s := stderr.String(); !strings.Contains(s, "speed-stage sum lex+recognize+forest 0.7") {
		t.Errorf("stderr %q does not print the stages' sum", s)
	}
}

// TestAllocPerStage: on fake stages allocating known counts per file (lexing
// 3000, recognition 1000, the forest 2000, a recognizer 5000 when made), each
// stage key counts its own stage alone over 100 tokens, so 20 and 40; and a
// GC share is collector over total CPU-seconds between the two reads that
// bracket one long-lived pass, each read after a forced collection.
func TestAllocPerStage(t *testing.T) {
	files := []string{"a.pl", "b.pl"}
	alloc := func(n int) {
		for range n {
			allocSink = append(allocSink[:0], make([]byte, 64))
		}
	}
	var now time.Duration
	p := Protocol{Ref: func() Runner { return func(string) { now += 10 } },
		Now: func() time.Duration { return now }, GC: func() {}, Stderr: io.Discard}
	m := map[string]string{}
	measureStages(p, files, 100,
		func(path string) string { now++; alloc(3000); return path },
		func() func(string) string {
			alloc(5000)
			return func(l string) string { now += 2; alloc(1000); return l }
		},
		func(string, string) { now += 4; alloc(2000) }, m)
	for k, want := range map[string]float64{"alloc-per-token-recognize": 20, "alloc-per-token-forest": 40} {
		got, err := strconv.ParseFloat(m[k], 64)
		if err != nil || got < want || got > want+5 { // plus the runtime's own
			t.Errorf("%s = %q, want about %v: its own stage's allocations alone", k, m[k], want)
		}
	}

	if gcCPUMetric != "/cpu/classes/gc/total:cpu-seconds" || totalCPUMetric != "/cpu/classes/total:cpu-seconds" {
		t.Fatalf("GC share reads %s over %s, not the named metrics", gcCPUMetric, totalCPUMetric)
	}
	if _, _, err := cpuSeconds(gcCPUMetric, totalCPUMetric); err != nil {
		t.Fatalf("this runtime does not support the named metrics: %v", err)
	}
	reads := [][2]float64{{1, 10}, {3, 20}}
	var events []string
	side := func() Runner { events = append(events, "side"); return func(f string) { events = append(events, f) } }
	share, err := gcShare(side, files, func() { events = append(events, "gc") }, func() (float64, float64, error) {
		events = append(events, "read")
		r := reads[0]
		reads = reads[1:]
		return r[0], r[1], nil
	})
	if err != nil || share != 0.2 {
		t.Errorf("gcShare = %v, %v; want (3-1)/(20-10) = 0.2", share, err)
	}
	if want := []string{"gc", "read", "side", "a.pl", "b.pl", "gc", "read"}; !slices.Equal(events, want) {
		t.Errorf("gcShare ran %q, want %q: one long-lived pass between collected reads", events, want)
	}
}

// A GC share is an error, never a figure, when a metric is unsupported or
// the total CPU-seconds did not move.
func TestGCShareMissingMetricIsError(t *testing.T) {
	if _, _, err := cpuSeconds(gcCPUMetric, "/no/such:cpu-seconds"); err == nil || !strings.Contains(err.Error(), "/no/such:cpu-seconds") {
		t.Errorf("an unsupported metric read as %v; want an error naming it", err)
	}
	side := func() Runner { return func(string) {} }
	missing := func() (float64, float64, error) { return 0, 0, fmt.Errorf("unsupported") }
	if s, err := gcShare(side, []string{"a"}, func() {}, missing); err == nil {
		t.Errorf("a failed read gave the share %v; want an error", s)
	}
	still := func() (float64, float64, error) { return 1, 10, nil }
	if s, err := gcShare(side, []string{"a"}, func() {}, still); err == nil || !strings.Contains(err.Error(), "total") {
		t.Errorf("zero total CPU gave the share %v (%v); want an error naming the total", s, err)
	}
}

// fakePipeline puts the whole pipeline (pipelineParse) on the fake clock now: a chart file costs
// recognition 1, the forest 2, the precedence constraint 4 and resolve 8,
// 15 in all. check sees each call.
func fakePipeline(t *testing.T, now *time.Duration, check func(r *recognize.Recognizer, src []byte, scope forest.Scope)) {
	t.Helper()
	old := pipelineParse
	t.Cleanup(func() { pipelineParse = old })
	pipelineParse = func(_ *grammar.Tables, r *recognize.Recognizer, src []byte, scope forest.Scope) (*forest.Forest, forest.Refusal) {
		check(r, src, scope)
		*now += 1 + 2 + 4 + 8
		return nil, forest.Refusal{}
	}
}

// TestSpeedChartSideIsPipeline: on the fake clock, the time the forest, the
// precedence constraint and resolve take lands on the chart side of every
// speed ratio, long-lived and per-file, so each reads 15/10; a chart side
// that timed recognition alone would read 0.1.
func TestSpeedChartSideIsPipeline(t *testing.T) {
	if reflect.ValueOf(pipelineParse).Pointer() != reflect.ValueOf(forest.ParseWith).Pointer() {
		t.Fatal("the speed ratios' chart side is not forest.ParseWith")
	}
	var now time.Duration
	fakePipeline(t, &now, func(*recognize.Recognizer, []byte, forest.Scope) {})
	srcs := map[string][]byte{std5k: []byte("1;"), "a.pl": []byte("2;"), "b.pl": []byte("3;")}
	files := []File{{std5k, "std5k"}, {"a.pl", "x"}, {"b.pl", "x"}}
	in := verdictInputs{Scope: func(string) forest.Scope { return forest.Scope{} }}
	p := Protocol{Chart: pipelineSide(committedTables(t), files, in, srcs), Ref: func() Runner { return func(string) { now += 10 } },
		Now: func() time.Duration { return now }, GC: func() {}, Stderr: io.Discard}
	m := map[string]string{}
	measureSpeed(p, []string{"a.pl", "b.pl"}, 1, m)
	for _, k := range []string{"speed-over-goparser-std5k-longlived", "speed-over-goparser-aggregate-longlived", "speed-over-goparser-aggregate-perfile"} {
		if m[k] != "1.5000" {
			t.Errorf("%s = %q, want 1.5000: the whole pipeline over the reference", k, m[k])
		}
	}
}

// TestSpeedChartSideExcludesScopeFacts: obtaining a file's scope facts costs
// 1000 on the fake clock, yet the ratios read the pipeline's 15 over
// the reference's 10, long-lived and per-file: the facts are obtained
// once per file, outside every timed span, and reach the pipeline.
func TestSpeedChartSideExcludesScopeFacts(t *testing.T) {
	var now time.Duration
	fakePipeline(t, &now, func(_ *recognize.Recognizer, src []byte, scope forest.Scope) {
		if len(scope.Imports) != 1 || scope.Imports[0].Name != string(src) {
			t.Errorf("the pipeline ran %q under %v, not its own scope facts", src, scope)
		}
	})
	srcs := map[string][]byte{"a.pl": []byte("a.pl"), "b.pl": []byte("b.pl")}
	files := []File{{"a.pl", "x"}, {"b.pl", "x"}}
	asked := map[string]int{}
	in := verdictInputs{Scope: func(path string) forest.Scope {
		now += 1000
		asked[path]++
		return forest.Scope{Imports: []forest.Import{{Name: path}}}
	}}
	p := Protocol{Chart: pipelineSide(committedTables(t), files, in, srcs), Ref: func() Runner { return func(string) { now += 10 } },
		Now: func() time.Duration { return now }, GC: func() {}, Stderr: io.Discard}
	for _, cold := range []bool{false, true} {
		if r := p.Ratio("test", []string{"a.pl", "b.pl"}, cold); r != 1.5 {
			t.Errorf("cold=%v: ratio %v, want 1.5: the pipeline over the reference, the scope facts on neither side", cold, r)
		}
	}
	if asked["a.pl"] != 1 || asked["b.pl"] != 1 {
		t.Errorf("scope facts obtained %v, want once per file", asked)
	}
}
