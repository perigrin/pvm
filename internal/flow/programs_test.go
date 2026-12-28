// ABOUTME: Runs the programs of testdata/programs.md: how many have every type right, and that none is too narrow.
// ABOUTME: The counts, and the names of those that pass, are recorded in testdata/passing.txt.

package flow

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

var update = flag.Bool("update", false, "record the counts and the programs that pass in testdata/passing.txt")

// program is one of programs.md: its source, and what its comments say of types.
type sample struct {
	name, src string
	questions []Question
	want      []string
	reports   int
}

var typeComment = regexp.MustCompile(`(?m)^[ \t]*#([:~!])[ \t]+(\S.*?)[ \t]{2,}(\S.*?)[ \t]*$`)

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
		p := sample{name: name, src: code + "\n"}
		for _, m := range typeComment.FindAllStringSubmatchIndex(p.src, -1) {
			if p.src[m[2]] == '!' {
				p.reports++
				continue
			}
			want := p.src[m[6]:m[7]]
			p.questions = append(p.questions, Question{Byte: m[2], Expr: p.src[m[4]:m[5]], List: strings.HasPrefix(want, "List[")})
			p.want = append(p.want, want)
		}
		p.reports += strings.Count(p.src, "# certain:") + strings.Count(p.src, "# possible:")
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
			if got != w.String() {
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
	// shortcut: nothing is reported yet, so no program has its reports right; stage 3 counts them here
	got := fmt.Sprintf("types %d of %d\nwidest %d of %d\nreports 0\n\n%s\n", len(passing), typed, widest, answers, strings.Join(passing, "\n"))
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

// TestNothingTooNarrow: a type that leaves out what a run may have is where a false report comes from.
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
			if got := a.Type(i); !within(w, got) {
				t.Errorf("%s: %s is %s, and may be %s", p.name, p.questions[i].Expr, got, want)
			}
		}
	}
}

// TestOrderDoesNotMatter: the order in which the loop works does not show in the types.
func TestOrderDoesNotMatter(t *testing.T) {
	for _, p := range allPrograms(t) {
		low, asked, err := program("program.pl", []byte(p.src), cache, load.INC{}, p.questions)
		if err != nil {
			t.Errorf("%s: %v", p.name, err)
			continue
		}
		plain := newAnalysis(low, asked, p.questions, nil)
		for seed := range int64(5) {
			shuffled := newAnalysis(low, asked, p.questions, rand.New(rand.NewSource(seed+1)))
			for op := range low.ops {
				if a, b := plain.run.facts[op].typ, shuffled.run.facts[op].typ; !same(a, b) {
					t.Fatalf("%s: operation %d (%s of %q) is %s, and with seed %d %s", p.name, op, low.ops[op].Name,
						p.src[low.ops[op].Start:low.ops[op].End], a, seed+1, b)
				}
			}
		}
	}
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
		if p == "Scalar" {
			m, found = m|Scalar, true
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
