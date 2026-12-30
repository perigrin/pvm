// ABOUTME: Runs the programs of testdata/programs.md: how many have every type right, and that none is too narrow.
// ABOUTME: The counts, and the names of those that pass, are recorded in testdata/passing.txt.

package flow

import (
	"flag"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

var update = flag.Bool("update", false, "record the counts and the programs that pass in testdata/passing.txt")

// program is one of programs.md: its source, and what its comments say of types.
type sample struct {
	name, src string
	questions []Question
	want      []string
	atMost    []bool // a narrower type would be true too
	runs      []string
	reports   map[int]string // of the lines that need one: "certain", or "possible" where an option may have to ask for it
}

var typeComment = regexp.MustCompile(`(?m)^[ \t]*#([:~!])[ \t]+(\S.*?)[ \t]{2,}(\S.*?)[ \t]*$`)

var reportComment = regexp.MustCompile(`# (certain|possible):`)

var programs = sync.OnceValues(func() ([]sample, error) {
	src, err := os.ReadFile("testdata/programs.md")
	if err != nil {
		return nil, err
	}
	var out []sample
	for _, part := range strings.Split(string(src), "\n## ")[1:] {
		name, rest, _ := strings.Cut(part, "\n")
		_, code, _ := strings.Cut(rest, "```perl\n")
		code, _, ok := strings.Cut(code, "\n```")
		if !ok {
			return nil, fmt.Errorf("%s: no program", name)
		}
		p := sample{name: name, src: code + "\n", runs: []string{""}, reports: map[int]string{}}
		if _, runs, ok := strings.Cut(rest[:len(rest)-len(code)], "\nruns: "); ok {
			runs, _, _ = strings.Cut(runs, "\n")
			p.runs = strings.Split(runs, "|")
		}
		for _, m := range typeComment.FindAllStringSubmatchIndex(p.src, -1) {
			if p.src[m[2]] == '!' {
				p.reports[2+strings.Count(p.src[:m[2]], "\n")] = "possible"
				continue
			}
			want := p.src[m[6]:m[7]]
			p.questions = append(p.questions, Question{Byte: m[2], Expr: p.src[m[4]:m[5]], List: strings.HasPrefix(want, "List[")})
			p.want = append(p.want, want)
			p.atMost = append(p.atMost, p.src[m[2]] == '~')
		}
		for i, line := range strings.Split(p.src, "\n") {
			if m := reportComment.FindStringSubmatch(line); m != nil {
				p.reports[i+1] = m[1]
			}
		}
		out = append(out, p)
	}
	return out, nil
})

var cache = load.NewModuleCache()

func allPrograms(t *testing.T) []sample {
	t.Helper()
	ps, err := programs()
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

// program loads, parses and lowers.
func program(path string, src []byte, cache *load.ModuleCache, inc load.INC, questions []Question) (*Program, [][]OpID, error) {
	loaded := cache.LoadINC(src, inc)
	s, err := source.Parse(path, src, loaded, nil)
	if err != nil {
		return nil, nil, err
	}
	facts := func(module string) *load.Facts {
		if f, _, ok := cache.ModuleFacts(module, inc); ok {
			return f
		}
		return &load.Facts{}
	}
	p, asked := lower(path, s.Root(), src, questions, loaded, facts, nil, compile(s.Root(), src, loaded, facts, nil), nil)
	return p, asked, nil
}

// TestPrograms holds the counts to what is recorded: a change that makes one better or worse has to say so.
func TestPrograms(t *testing.T) {
	var passing []string
	typed, answers, widest := 0, 0, 0
	for _, p := range allPrograms(t) {
		if len(p.want) == 0 {
			continue
		}
		typed++
		a, err := Analyze("program.pl", []byte(p.src), cache, load.INC{}, p.questions...)
		if err != nil {
			t.Errorf("%s: %v", p.name, err)
			continue
		}
		right := true
		for i, want := range p.want {
			w, err := parseType(want) // so that the order of a union's members, and one under another, do not count
			if err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			got := a.Type(i).String()
			answers++
			if got == one(Scalar).String() || got == anyList.String() {
				widest++
			}
			if got != w.String() && !(p.atMost[i] && within(a.Type(i), w)) {
				right = false
				if testing.Verbose() {
					fmt.Printf("%s: %s is %s, want %s\n", p.name, p.questions[i].Expr, got, want)
				}
			}
		}
		if right {
			passing = append(passing, p.name)
		}
	}
	reported, reporting := 0, 0
	for _, p := range allPrograms(t) {
		if len(p.reports) == 0 {
			continue
		}
		reporting++
		if wrong := reportsOf(t, p); wrong == "" {
			reported++
			passing = append(passing, "reports: "+p.name)
		} else if testing.Verbose() {
			fmt.Printf("%s: %s\n", p.name, wrong)
		}
	}
	got := fmt.Sprintf("types %d of %d\nwidest %d of %d\nreports %d of %d\n\n%s\n", len(passing)-reported, typed, widest, answers, reported, reporting,
		strings.Join(passing, "\n"))
	fmt.Printf("%d of %d answers are the widest type\n", widest, answers)
	const file = "testdata/passing.txt"
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got == string(want) {
		return
	}
	before := strings.Split(string(want), "\n")
	for _, name := range passing {
		if !slices.Contains(before, name) {
			t.Errorf("now right, record it with -update: %s", name)
		}
	}
	for _, name := range before[min(4, len(before)):] {
		if name != "" && !slices.Contains(passing, name) {
			t.Errorf("no longer right: %s", name)
		}
	}
	t.Errorf("got %q, recorded %q", strings.Split(got, "\n")[:3], before[:min(3, len(before))])
}

// reportsOf is what is wrong with the reports of p: a line that needs one and has none, or an error at another.
func reportsOf(t *testing.T, p sample) string {
	lines := func(o Options, only source.Severity) map[int]bool {
		a, err := o.Analyze("program.pl", []byte(p.src), cache, load.INC{})
		if err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		out := map[int]bool{}
		for _, d := range a.Diagnostics {
			if d.Severity <= only {
				out[1+strings.Count(p.src[:d.StartByte], "\n")] = true
			}
		}
		return out
	}
	plain := lines(Options{}, source.Warning)
	all := lines(Options{WarnPossibleUndef: true, WarnPossibleMismatch: true, WarnLossyCoercion: true}, source.Info)
	for _, line := range slices.Sorted(maps.Keys(p.reports)) {
		if kind := p.reports[line]; kind == "certain" && !plain[line] || !all[line] {
			return fmt.Sprintf("line %d has no report, and needs a %s one", line, kind)
		}
	}
	for line := range lines(Options{}, source.Error) {
		if p.reports[line] == "" {
			return fmt.Sprintf("line %d has an error, and needs none", line)
		}
	}
	return ""
}

// TestNothingTooNarrow: a type that leaves out what a run may have is where a false report comes from. Where a narrower
// one may be true, TestProgramsAgainstPerl has to say.
func TestNothingTooNarrow(t *testing.T) {
	for _, p := range allPrograms(t) {
		a, err := Analyze("program.pl", []byte(p.src), cache, load.INC{}, p.questions...)
		if err != nil {
			t.Errorf("%s: %v", p.name, err)
			continue
		}
		for i, want := range p.want {
			w, err := parseType(want)
			if err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			got, err := parseType(a.Type(i).String()) // as it is written, which says nothing of a clean number
			if err != nil {
				t.Fatal(err)
			}
			if !within(w, got) && !p.atMost[i] {
				t.Errorf("%s: %s is %s, and may be %s", p.name, p.questions[i].Expr, got, want)
			}
		}
	}
}

// TestOrderDoesNotMatter: the order in which the loop works does not show in the types.
func TestOrderDoesNotMatter(t *testing.T) {
	shuffle := func(name, src string, questions []Question, times int64) {
		p, asked, err := program("program.pl", []byte(src), cache, load.INC{}, questions)
		if err != nil {
			return // TestPrograms says so, and of random ones some do not parse
		}
		plain := newAnalysis(p, asked, questions, nil)
		for seed := range times {
			shuffled := newAnalysis(p, asked, questions, rand.New(rand.NewSource(seed+1)))
			for op := range p.ops {
				if a, b := plain.run.facts[op].typ, shuffled.run.facts[op].typ; !same(plain.run.said(a), shuffled.run.said(b)) {
					t.Errorf("%s: operation %d (%s of %q) is %s of %x, and with seed %d %s of %x\n%s", name, op, p.ops[op].Name,
						src[p.ops[op].Start:p.ops[op].End], a, string(a.values().all().to), seed+1, b, string(b.values().all().to), src)
					return
				}
			}
		}
	}
	for _, p := range allPrograms(t) {
		shuffle(p.name, p.src, p.questions, 5)
	}
	for i := range setting("PVM_FLOW_PROGRAMS", 150) {
		seed := setting("PVM_FLOW_SEED", 1) + i
		src := randomProgram(rand.New(rand.NewSource(seed)))
		shuffle(fmt.Sprintf("seed %d", seed), src, probesOf(src), 3)
	}
}

// TestAskingDoesNotMatter: a type is the same whoever asks for others. An answer with one question alone is not narrower
// than with all of them and with every fact asked for, or something is only seen because somebody asks.
func TestAskingDoesNotMatter(t *testing.T) {
	alone := func(name, src string, questions []Question, some func(int) bool) {
		p, asked, err := program("program.pl", []byte(src), cache, load.INC{}, questions)
		if err != nil {
			return // TestPrograms says so, and of random ones some do not parse
		}
		all := newAnalysis(p, asked, questions, nil)
		all.run.askAll()
		for i, q := range questions {
			if !some(i) {
				continue
			}
			one, err := Analyze("program.pl", []byte(src), cache, load.INC{}, q)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if want, got := all.Type(i), one.Type(0); !within(want, got) {
				t.Errorf("%s: line %d: %s is %s, and %s where all is asked for\n%s", name, 1+strings.Count(src[:q.Byte], "\n"), q.Expr, got, want, src)
			}
		}
	}
	for _, p := range allPrograms(t) {
		alone(p.name, p.src, p.questions, func(int) bool { return true })
	}
	for i := range setting("PVM_FLOW_PROGRAMS", 150) {
		seed := setting("PVM_FLOW_SEED", 1) + i
		r := rand.New(rand.NewSource(seed))
		src := randomProgram(r)
		questions := slices.DeleteFunc(probesOf(src), func(q Question) bool { // a sub that is only asked for is called, and `ref` may be Unread's
			return strings.Contains(q.Expr, "c()") || strings.Contains(q.Expr, "(ref ") && strings.Contains(src, "use Unread")
		})
		alone(fmt.Sprintf("seed %d", seed), src, questions, func(int) bool { return r.Intn(5) == 0 })
	}
}

// TestLessCertainIsNotNarrower: a program that may do one thing more than another has no narrower type anywhere. If one
// has, a rule is not monotone, or something is known of the one that is not true of it.
func TestLessCertainIsNotNarrower(t *testing.T) {
	made := 0
	try := func(name, src string, questions []Question) {
		s, err := source.Parse("program.pl", []byte(src), cache.LoadINC([]byte(src), load.INC{}), nil)
		if err != nil {
			return
		}
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions...)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range lessCertain(s.Root(), src) {
			was, now := src[c.start:c.end], fmt.Sprintf(c.format, src[c.start:c.end], others[i%len(others)])
			moved := slices.Clone(questions)
			for k := range moved {
				if moved[k].Byte >= c.end {
					moved[k].Byte += len(now) - len(was)
				}
			}
			b, err := Analyze("program.pl", []byte(src[:c.start]+now+src[c.end:]), cache, load.INC{}, moved...)
			if err != nil {
				continue // it is no program any more
			}
			made++
			if !maps.EqualFunc(a.run.twice, b.run.twice, func(x, y []span) bool { return len(x) == len(y) }) {
				continue // where a test splits a statement that changes a variable twice, the order of the changes is known
			}
			for k, q := range questions {
				if !within(a.Type(k), b.Type(k)) {
					t.Errorf("%s: line %d, %s made %s: %s was %s and is %s\n%s", name, 1+strings.Count(src[:c.start], "\n"), was, now, q.Expr, a.Type(k), b.Type(k), src)
				}
			}
		}
	}
	for _, p := range allPrograms(t) {
		try(p.name, p.src, p.questions)
	}
	for i := range setting("PVM_FLOW_PROGRAMS", 10) {
		seed := setting("PVM_FLOW_SEED", 1) + i
		src := randomProgram(rand.New(rand.NewSource(seed)))
		try(fmt.Sprintf("seed %d", seed), src, probesOf(src))
	}
	t.Logf("%d programs were made", made)
	if made < 1000 {
		t.Errorf("only %d programs were made", made)
	}
}

var (
	others    = []string{"[]", "1", "2.5", "'s'", "undef", "{}", "!!0", "9**9**9"}
	plain     = regexp.MustCompile(`^(?:\d[\d.]*|'[^']*')$`)
	using     = regexp.MustCompile(`^(?:use|no)\s[^;]*;$`)
	declaring = regexp.MustCompile(`\b(?:my|our|state|local|goto)\b`)
)

// change is a part of a program and what it is made, with the part and another value to put in.
type change struct {
	start, end int
	format     string
}

// lessCertain is what may be changed below n so that the program may do more: a literal that may be another value, and a
// statement that may not run.
func lessCertain(n cst.SPPFNode, src string) (out []change) {
	start, end := n.Span().Start, n.Span().End
	switch text := src[start:end]; n.Symbol() {
	case "THING":
		if plain.MatchString(text) && !strings.HasPrefix(strings.TrimSpace(src[end:]), "=>") {
			return []change{{start, end, "($ARGV[9] ? %s : %s)"}}
		}
	case "sideff":
		if n.Children(0) == 1 && !declaring.MatchString(text) {
			out = append(out, change{start, end, "%s if $ARGV[9]%.0s"})
		}
	}
	if n.Readings() == 0 || using.MatchString(src[start:end]) {
		return out
	}
	for i := range n.Children(0) {
		out = append(out, lessCertain(n.Child(0, i), src)...)
	}
	return out
}

// askAll has every fact worked out that there may be.
func (r *run) askAll() {
	r.now = none
	for v := range r.Program.vars {
		for _, about := range []about{wholeFact, stirredFact, outFact, blessedFact} {
			r.start(r.about(question{about, 0, varID(v)}))
		}
		for _, key := range []keyID{allKeys, anyKey} {
			r.start(r.about(question{heldFact, int32(key), varID(v)}))
		}
		if r.vars[v].base == 0 && r.vars[v].sigil == '$' {
			for b := range r.bodies {
				r.start(r.about(question{othersFact, int32(b), varID(v)}))
			}
		}
	}
	for b := range r.bodies {
		if r.bodies[b].code == 0 {
			continue
		}
		for _, q := range []question{{argsFact, int32(b), 0}, {givenFact, int32(b), 0}, {returnFact, int32(b), varID(ListContext)}, {returnFact, int32(b), varID(ScalarContext)}} {
			r.start(r.about(q))
		}
	}
	r.loop()
}

// said is t with one way to say what it leads to: anywhere has each place that is out.
func (r *run) said(t Type) Type {
	r.shuffle = nil // what nobody asked for is worked out here
	cut := func(v value) value {
		if !v.anywhere() {
			return v
		}
		var kept []varID
		for i := range v.to.len() {
			if p := v.to.at(i); p > manyPlaces && !r.out(p) {
				kept = append(kept, p)
			}
		}
		return value{Members: v.Members, to: placeOf(append(kept, 0)...)}
	}
	if t.list == nil {
		return single(cut(t.value))
	}
	l := list{sure: t.list.sure, rest: cut(t.list.rest), loose: t.list.loose}
	for _, v := range t.list.at {
		l.at = append(l.at, cut(v))
	}
	return l.typ()
}

// within is whether each value of a is one of b.
func within(a, b Type) bool {
	if a.none() || a.list == nil && b.list == nil {
		return a.Members&^b.Members == 0
	}
	x, y := a.values(), b.values()
	if x.sure < y.sure || x.rest.Members&^y.rest.Members != 0 {
		return false
	}
	for i := range max(len(x.at), len(y.at)) {
		if x.position(i).Members&^y.position(i).Members != 0 {
			return false
		}
	}
	return true
}

// parseType reads a type as it is written.
func parseType(s string) (Type, error) {
	if in, ok := strings.CutPrefix(s, "List["); ok {
		l := list{}
		for _, p := range strings.Split(strings.TrimSuffix(in, "]"), ", ") {
			if p == "" {
				continue
			}
			t, err := parseType(strings.TrimRight(p, "?."))
			if err != nil {
				return Type{}, err
			}
			switch {
			case strings.HasSuffix(p, "..."):
				l.rest = t.value
			case strings.HasSuffix(p, "?"):
				l.at = append(l.at, t.value)
			default:
				l.at = append(l.at, t.value)
				l.sure++
			}
		}
		return l.typ(), nil
	}
	var m Members
	for _, p := range strings.Split(s, " | ") {
		found := p == "None"
		switch p {
		case "Scalar":
			m, found = m|Scalar, true
		case "Clean", "Dirty", "Empty": // no type is written so: the tests see by it what perl makes of a string as a number
			m, found = m|map[string]Members{"Clean": cleanLeaf, "Dirty": strLeaf, "Empty": emptyLeaf}[p], true
		}
		for _, n := range names {
			if n.name == p {
				m, found = m|n.m, true
			}
		}
		if !found {
			return Type{}, fmt.Errorf("no type is written %q", p)
		}
	}
	return one(m), nil
}
