// ABOUTME: Runs the programs of testdata/programs.md: how many have every type right, and that none is too narrow.
// ABOUTME: The counts, and the names of those that pass, are recorded in testdata/passing.txt.

package flow

import (
	"flag"
	"fmt"
	"maps"
	"math"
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

var (
	cache   = load.NewModuleCache()
	perl542 = load.INC{Version: "5.042000"} // of which the loader knows what `use experimental` does
)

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
		a, err := Analyze("program.pl", []byte(p.src), cache, perl542, p.questions...)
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
		a, err := Analyze("program.pl", []byte(p.src), cache, perl542, p.questions...)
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
		p, asked, err := program("program.pl", []byte(src), cache, perl542, questions)
		if err != nil {
			return // TestPrograms says so, and of random ones some do not parse
		}
		p.most = 1000 // where a value reaches it, the types depend on the order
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
	late := "my $x = [undef, {a => undef, b => 1}]; my $y = [{a => !!0, b => !!0}, $g]; ($x->[0], $x->[0]) = ($y->[0], $x->[$i]); $x->[1]{a} = $g->{b}; $y->[0]{b} = !!0;\n#? $x->[1]\n"
	shuffle("an undef that comes late", late, probesOf(late), 20)
	there := `my ($p, $q) = (0, 0); my @a = ($q, $q, 1); package Q9 { use overload bool => sub { 1 } }
$a[1] =~ s/^/@a = () if 0; 1/e; for my $r ($p, $q) { $s = [@a, eval { bless $p, 'F0' }] }`
	shuffle("an element that is there", there, nil, 20)
	for i := range setting("PVM_FLOW_PROGRAMS", 150) {
		seed := setting("PVM_FLOW_SEED", 1) + i
		src := randomProgram(rand.New(rand.NewSource(seed)))
		shuffle(fmt.Sprintf("seed %d", seed), src, probesOf(src), 3)
	}
}

// TestTwoRunsAreTheSame: the numbers of the places and the order of the work are those of the source, and of no Go map.
// Where a value reaches maxPlaces, the types depend on them.
func TestTwoRunsAreTheSame(t *testing.T) {
	twice := func(name, src string, questions []Question) {
		var runs [2][]string
		for i := range runs {
			p, asked, err := program("program.pl", []byte(src), cache, perl542, questions)
			if err != nil {
				return // of random ones some do not parse
			}
			p.most = 3
			a := newAnalysis(p, asked, questions, nil)
			for _, f := range a.run.facts {
				v := f.typ.values().all()
				runs[i] = append(runs[i], fmt.Sprint(f.question, " is ", f.typ, " at ", v.to.all(), " of ", v.is.all()))
			}
		}
		for i := range min(len(runs[0]), len(runs[1])) {
			if a, b := runs[0][i], runs[1][i]; a != b {
				t.Errorf("%s: fact %d: %s, and the second time %s\n%s", name, i, a, b, src)
				return
			}
		}
		if len(runs[0]) != len(runs[1]) {
			t.Errorf("%s: %d facts, and the second time %d\n%s", name, len(runs[0]), len(runs[1]), src)
		}
	}
	for _, p := range allPrograms(t) {
		twice(p.name, p.src, p.questions)
	}
	for i := range setting("PVM_FLOW_PROGRAMS", 150) / 3 {
		seed := setting("PVM_FLOW_SEED", 1) + i
		src := randomProgram(rand.New(rand.NewSource(seed)))
		twice(fmt.Sprintf("seed %d", seed), src, probesOf(src))
	}
	src, err := os.ReadFile("../psc/testdata/latency/edit5k.pl")
	if err != nil {
		t.Fatal(err)
	}
	twice("edit5k.pl", string(src), nil)
}

// TestAskingDoesNotMatter: a type is the same whoever asks for others. An answer with one question alone is not narrower
// than with all of them and with every fact asked for, or something is only seen because somebody asks.
func TestAskingDoesNotMatter(t *testing.T) {
	alone := func(name, src string, questions []Question, some func(int) bool) {
		p, asked, err := program("program.pl", []byte(src), cache, perl542, questions)
		if err != nil {
			return // TestPrograms says so, and of random ones some do not parse
		}
		all := newAnalysis(p, asked, questions, nil)
		own := func(a *Analysis) (out []string) { // what each operation gives that is no question
			for i, op := range a.run.ops {
				if !op.looks {
					out = append(out, fmt.Sprintf("%s of %q: %s", op.Name, src[min(op.Start, len(src)):min(op.End, len(src))], a.run.facts[i].typ))
				}
			}
			return out
		}
		q, _, err := program("program.pl", []byte(src), cache, perl542, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if a, b := own(newAnalysis(q, nil, nil, nil)), own(all); !slices.Equal(a, b) {
			i := 0
			for i < min(len(a), len(b)) && a[i] == b[i] {
				i++
			}
			t.Errorf("%s: %d operations, and %d with questions; at %d %v, and %v\n%s", name, len(a), len(b), i, a[i:min(i+1, len(a))], b[i:min(i+1, len(b))], src)
		}
		all.run.askAll()
		for i, q := range questions {
			if !some(i) {
				continue
			}
			p, asked, err := program("program.pl", []byte(src), cache, perl542, []Question{q})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			one := newAnalysis(p, asked, []Question{q}, nil)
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
		alone(fmt.Sprintf("seed %d", seed), src, quietProbes(src), func(int) bool { return r.Intn(5) == 0 })
	}
}

// quietProbes is the questions of src that call nothing: a sub that is only asked for is called, and `ref` may be Unread's, or
// one that a BEGIN imports. The answer to another question may then depend on them.
func quietProbes(src string) []Question {
	return slices.DeleteFunc(probesOf(src), func(q Question) bool {
		return strings.Contains(q.Expr, "c()") || strings.Contains(q.Expr, "(ref ") && (strings.Contains(src, "use Unread") || strings.Contains(src, "BEGIN"))
	})
}

// TestLimitIsNotNarrower: maxPlaces only makes types wider. Where a value reaches it depends on the order of the work and
// on what is asked, so the types may differ among themselves, but each has all that the one without the limit has.
func TestLimitIsNotNarrower(t *testing.T) {
	cut, compared, skipped := 0, 0, 0
	limited := func(name, src string, questions []Question, most int) {
		solved := func(questions []Question, most int, seed int64, everything bool) *Analysis {
			p, asked, err := program("program.pl", []byte(src), cache, perl542, questions)
			if err != nil {
				return nil
			}
			p.most = most
			var shuffle *rand.Rand
			if seed > 0 {
				shuffle = rand.New(rand.NewSource(seed))
			}
			a := newAnalysis(p, asked, questions, shuffle)
			if everything {
				a.run.askAll()
			}
			return a
		}
		free := solved(questions, math.MaxInt, 0, true)
		if free == nil {
			return // of random ones some do not parse
		}
		wider := func(i, at int, how string, a *Analysis) {
			compared++
			if len(a.run.uncalled) < len(free.run.uncalled) { // as in TestLessCertainIsNotNarrower
				skipped++
				return
			}
			if want, got := free.Type(i), a.Type(at); !within(want, got) {
				t.Errorf("%s, %s, no more than %d places: %s is %s, and %s without the limit\n%s", name, how, most, questions[i].Expr, got, want, src)
			}
		}
		for seed := range int64(4) {
			a := solved(questions, most, seed, seed == 3)
			if slices.ContainsFunc(a.run.facts, func(f fact) bool { to := f.typ.values().all().to; return to.len() > 1 && to.at(1) == manyPlaces }) {
				cut++
			}
			for i := range questions {
				wider(i, i, fmt.Sprintf("order %d", seed), a)
			}
		}
		for i := 0; i < len(questions); i += max(1, len(questions)/4) {
			wider(i, 0, "asked alone", solved(questions[i:i+1], most, 0, false))
		}
	}
	for n := maxPlaces - 2; n <= maxPlaces+2; n++ { // near the limit as it is
		src := "my @all;\n"
		for i := range n {
			src += fmt.Sprintf("my $r%d = [1];\npush @all, $r%d;\n", i, i)
		}
		src += "my $x = $all[@ARGV];\n$x->[0] = {};\nbless $x, 'A' if @ARGV;\nmy $y = $r0->[0];\nmy $z = $r7;\n"
		var questions []Question
		for _, x := range []string{"$y", "$z", "$r1->[0]", "$x"} {
			questions = append(questions, Question{Byte: len(src), Expr: x})
		}
		limited(fmt.Sprintf("%d places", n), src, questions, maxPlaces)
	}
	for most := 1; most < 4; most++ { // where a class may be any, so may what is over the known ones
		src := "{ {n} @{\"D::ISA\"} }\n{ { *{$nm} = sub { [] } } }\nmy $o = bless({}, \"A\");\n{ sub A::set { $_[0] } $o->set; $x = $o->m }\n#? $x\n"
		limited("any class", src, probesOf(src), most)
	}
	for i := range setting("PVM_FLOW_PROGRAMS", 150) / 3 {
		seed := setting("PVM_FLOW_SEED", 1) + i
		r := rand.New(rand.NewSource(seed))
		src := randomProgram(r)
		limited(fmt.Sprintf("seed %d", seed), src, quietProbes(src), 1+r.Intn(4)) // which such a program reaches
	}
	if cut < 20 {
		t.Errorf("only %d runs reached the limit", cut)
	}
	t.Logf("%d runs reached the limit, and %d of %d types were not compared", cut, skipped, compared)
	if skipped > compared/10 {
		t.Errorf("%d of %d types were not compared", skipped, compared)
	}
}

// TestLessCertainIsNotNarrower: a program that may do one thing more than another has no narrower type anywhere. If one
// has, a rule is not monotone, or something is known of the one that is not true of it. A program is not compared where it may
// call a sub that nothing in the other calls. Such a sub is analysed as if it were given anything, so that it has types at
// all, and one that is called only with what its calls give it. The first call that may be there so makes the types in it
// narrower, and rightly: both hold for each run. As it is the count of such subs that tells, a program where one sub is no
// longer called and another one now is compared, and would be reported.
func TestLessCertainIsNotNarrower(t *testing.T) {
	made, skipped := 0, 0
	try := func(name, src string, questions []Question) {
		s, err := source.Parse("program.pl", []byte(src), cache.LoadINC([]byte(src), perl542), nil)
		if err != nil {
			return
		}
		a, err := Analyze("program.pl", []byte(src), cache, perl542, questions...)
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
			b, err := Analyze("program.pl", []byte(src[:c.start]+now+src[c.end:]), cache, perl542, moved...)
			if err != nil {
				continue // it is no program any more
			}
			made++
			if !maps.EqualFunc(a.run.twice, b.run.twice, func(x, y []span) bool { return len(x) == len(y) }) {
				continue // where a test splits a statement that changes a variable twice, the order of the changes is known
			}
			if len(b.run.uncalled) < len(a.run.uncalled) {
				skipped++
				continue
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
	t.Logf("%d programs were made, and %d of them not compared", made, skipped)
	if skipped > made/20 {
		t.Errorf("%d of %d programs were not compared", skipped, made)
	}
	if made < 1000 {
		t.Errorf("only %d programs were made", made)
	}
}

var (
	others    = []string{"[]", "1", "2.5", "'s'", "undef", "{}", "!!0", "9**9**9"}
	plain     = regexp.MustCompile(`^(?:\d[\d.]*|'[^']*')$`)
	using     = regexp.MustCompile(`^(?:use|no)\s[^;]*;$`)
	calledIt  = regexp.MustCompile(`^sub\s+([\w:]+)\s*\{`)
	declaring = regexp.MustCompile(`\b(?:my|our|state|local|goto)\b`)
)

// change is a part of a program and what it is made, with the part and another value to put in.
type change struct {
	start, end int
	format     string
}

// lessCertain is what may be changed below n so that the program may do more: a literal that may be another value, and a
// statement that may not run, a named sub that another may stand in for, and a package with one more class over it.
func lessCertain(n cst.SPPFNode, src string) (out []change) {
	start, end := n.Span().Start, n.Span().End
	switch text := src[start:end]; n.Symbol() {
	case "THING":
		if plain.MatchString(text) && !strings.HasPrefix(strings.TrimSpace(src[end:]), "=>") {
			return []change{{start, end, "($ARGV[9] ? %s : %s)"}}
		}
	case "BAREWORD":
		if strings.HasPrefix(strings.TrimSpace(src[end:]), "=>") && !strings.Contains(text, ":") {
			return []change{{start, end, "($ARGV[9] ? '%s' : 'other')%.0s"}}
		}
	case "bare_statement_sub_signature", "bare_statement_sub_traditional":
		if m := calledIt.FindStringSubmatch(text); m != nil {
			out = append(out, change{start, end, "%s BEGIN { *" + m[1] + " = sub { %s } if $ARGV[9] }"}, change{start, end, "%s BEGIN { no strict 'refs'; *{$ARGV[9]} = sub { %s } if $ARGV[9] }"})
		}
	case "bare_statement_package_definition":
		out = append(out, change{end - 1, end, "our @ISA; push @ISA, 'Another' if $ARGV[9]; }%.0s%.0s"})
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
	r.empty()
}

// said is t with one way to say what it leads to: anywhere has each place that is out.
func (r *run) said(t Type) Type {
	r.shuffle = nil // what nobody asked for is worked out here
	cut := func(v value) value {
		v = r.settled(v)
		if !v.anywhere() {
			return v
		}
		var kept []varID
		for i := range v.to.len() {
			if p := v.to.at(i); p > manyPlaces && !r.out(p) {
				kept = append(kept, p)
			}
		}
		return value{Members: v.Members, to: placeOf(append(kept, 0)...), is: v.is}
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
